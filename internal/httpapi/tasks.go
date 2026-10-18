// tasks.go implements the Task operations of P-4, P-6, P-7 and P-13 on the
// tasks table: the create at the end of a Column, the read of the full Task,
// the autosave merge of updateTask and the delete that leaves dense Positions.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
	"microjira/internal/tz"
)

// The P-4 limits of a Task; both are counted in Unicode code points after
// trimming (data-model.md Conventions).
const (
	taskTitleMaxLength       = 200
	taskDescriptionMaxLength = 100000
)

// taskView reads one Task the way every operation that answers a Task answers
// it (A-7): the fields of the Task, the Project and Column names with the two
// taskView reads one Task the way every operation that answers a Task answers
// it (A-7): the fields of the Task, the Project and Column names with the two
// derived flags, and the three derived counts. attachmentCount is the number of
// Attachment rows (017) and spentMinutes and timeEntryCount come from
// taskTimeTotals (P-9). An unknown id is the 404 of A-7.
func taskView(ctx context.Context, q *store.Queries, id int64) (apigen.Task, error) {
	row, err := q.GetTaskView(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apigen.Task{}, NotFound()
		}

		return apigen.Task{}, err
	}

	totals, err := taskTimeTotals(ctx, q, id)
	if err != nil {
		return apigen.Task{}, err
	}

	attachments, err := q.CountAttachmentsByTask(ctx, id)
	if err != nil {
		return apigen.Task{}, err
	}

	return apigen.Task{
		Id:              row.ID,
		ProjectId:       row.ProjectID,
		ProjectName:     row.ProjectName,
		ProjectColor:    apigen.ProjectColor(row.ProjectColor),
		ColumnId:        row.ColumnID,
		ColumnName:      row.ColumnName,
		ColumnIsFinal:   row.ColumnIsFinal != 0,
		HasFinalColumn:  row.HasFinalColumn != 0,
		Position:        int32(row.Position),
		Title:           row.Title,
		Description:     row.Description,
		DeadlineDate:    nullableString(row.DeadlineDate),
		DeadlineTime:    nullableString(row.DeadlineTime),
		DeadlineAt:      nullableInt64(row.DeadlineAt),
		EstimateMinutes: nullableInt32(row.EstimateMinutes),
		SpentMinutes:    totals.spent,
		ChecklistTotal:  int32(row.ChecklistTotal),
		ChecklistDone:   int32(row.ChecklistDone),
		AttachmentCount: int32(attachments),
		TimeEntryCount:  totals.count,
		Muted:           row.Muted != 0,
		CompletedAt:     nullableInt64(row.CompletedAt),
		ArchivedAt:      nullableInt64(row.ArchivedAt),
		Version:         row.Version,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}, nil
}

// CreateTask answers POST /api/v1/tasks (P-4, P-6): the Task goes to the end of
// the Column, and a Task created in a Final column is Completed at once. The
// checks keep the order of the contract: the Project (404), the Column (404), a
// Column of another Project (400 `errors.columnId = invalid_format`, D6) and the
// Title. The count of the Column, the row and its `search_text` are one
// transaction (A-6).
func (s *Server) CreateTask(ctx context.Context, request apigen.CreateTaskRequestObject) (apigen.CreateTaskResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	if _, err := s.q.GetProject(ctx, body.ProjectId); err != nil {
		return nil, s.tasksError(ctx, err)
	}

	column, err := s.q.GetColumn(ctx, body.ColumnId)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	if column.ProjectID != body.ProjectId {
		return nil, Validation(map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})
	}

	title := strings.TrimSpace(body.Title)
	fields := make(map[string]apigen.FieldCode)

	checkTaskTitle(&title, fields)

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	now := s.clock.Now().UnixMilli()

	var id int64

	err = s.inTx(ctx, func(q *store.Queries) error {
		// The end of the Column counts its Archived Tasks too (P-13).
		position, err := q.CountColumnTasks(ctx, column.ID)
		if err != nil {
			return err
		}

		completedAt := sql.NullInt64{}
		if column.IsFinal != 0 {
			completedAt = sql.NullInt64{Int64: now, Valid: true}
		}

		id, err = q.InsertTask(ctx, store.InsertTaskParams{
			ProjectID:   body.ProjectId,
			ColumnID:    column.ID,
			Position:    position,
			Title:       title,
			SearchText:  markdown.SearchText(title, ""),
			CompletedAt: completedAt,
			CreatedAt:   now,
			UpdatedAt:   now,
		})

		return err
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	task, err := taskView(ctx, s.q, id)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.CreateTask201JSONResponse(task), nil
}

// GetTask answers GET /api/v1/tasks/{taskId} (P-4, P-13, P-15) with the full
// Task of the modal; Archived Tasks open read-only, so they answer 200 too.
func (s *Server) GetTask(ctx context.Context, request apigen.GetTaskRequestObject) (apigen.GetTaskResponseObject, error) {
	task, err := taskView(ctx, s.q, request.TaskId)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.GetTask200JSONResponse(task), nil
}

// UpdateTask answers PATCH /api/v1/tasks/{taskId} (P-4, P-7, P-9, P-10, P-13,
// P-15, P-16.2, A-7): the autosave merge of the Task modal. The checks keep the
// order of the contract — the Task (404), its Archived state (409), the fields
// (400) and the `version` of a changed Title or Description (409) — and the
// merge, the derived `deadline_at` and the write are one transaction (A-6).
func (s *Server) UpdateTask(ctx context.Context, request apigen.UpdateTaskRequestObject) (apigen.UpdateTaskResponseObject, error) {
	var patch apigen.TaskPatch

	if request.Body != nil {
		patch = *request.Body
	}

	// The Owner time zone is only needed when a Deadline may move. It is read
	// before the transaction, so the one write transaction stays one statement
	// per row (A-6, A-9).
	var location *time.Location

	if patch.DeadlineDate.IsSpecified() || patch.DeadlineTime.IsSpecified() {
		loaded, err := s.ownerLocation(ctx)
		if err != nil {
			return nil, s.tasksError(ctx, err)
		}

		location = loaded
	}

	now := s.clock.Now().UnixMilli()

	var task apigen.Task

	err := s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetTask(ctx, request.TaskId)
		if err != nil {
			return err
		}

		// An Archived Task is read-only (P-13).
		if row.ArchivedAt.Valid {
			return Conflict(apigen.ErrorCodeTaskArchived)
		}

		fields, changed, err := mergeTaskPatch(&patch, row, location, now)
		if err != nil {
			return err
		}

		if changed {
			if err := q.UpdateTaskFields(ctx, fields); err != nil {
				return err
			}
		}

		task, err = taskView(ctx, q, row.ID)

		return err
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.UpdateTask200JSONResponse(task), nil
}

// mergeTaskPatch merges the fields a PATCH carries into the stored Task (A-7)
// and answers the row to write plus whether it differs from the stored one. It
// reports every bad field together as the 400 of A-7 and applies the version
// rule: only a changed Title or Description needs the `version` the client last
// saw. location is the Owner time zone, and it is required as soon as the
// Deadline pair may change.
func mergeTaskPatch(
	patch *apigen.TaskPatch,
	row store.Task,
	location *time.Location,
	now int64,
) (store.UpdateTaskFieldsParams, bool, error) {
	fields := make(map[string]apigen.FieldCode)

	var title *string

	if patch.Title != nil {
		trimmed := strings.TrimSpace(*patch.Title)
		title = &trimmed

		checkTaskTitle(&trimmed, fields)
	}

	if patch.Description != nil && utf8.RuneCountInString(*patch.Description) > taskDescriptionMaxLength {
		fields["description"] = apigen.FieldCodeTooLong
	}

	deadlineDate := row.DeadlineDate
	deadlineTime := row.DeadlineTime

	if patch.DeadlineDate.IsSpecified() {
		if patch.DeadlineDate.IsNull() {
			// `null` clears the whole Deadline, the time with it (P-7).
			deadlineDate = sql.NullString{}
			deadlineTime = sql.NullString{}
		} else {
			value := patch.DeadlineDate.MustGet()

			// The pattern of the contract accepts `2026-02-30`; a real date does
			// not (P-7).
			if _, err := time.Parse(tz.LocalDateLayout, value); err != nil {
				fields["deadlineDate"] = apigen.FieldCodeInvalidFormat
			}

			deadlineDate = sql.NullString{String: value, Valid: true}
		}
	}

	if patch.DeadlineTime.IsSpecified() {
		if patch.DeadlineTime.IsNull() {
			// `null` makes the Deadline date-only.
			deadlineTime = sql.NullString{}
		} else {
			value := patch.DeadlineTime.MustGet()

			// A time needs a date, in the request or already stored (P-7).
			if !deadlineDate.Valid {
				fields["deadlineTime"] = apigen.FieldCodeInvalidFormat
			}

			deadlineTime = sql.NullString{String: value, Valid: true}
		}
	}

	if len(fields) > 0 {
		return store.UpdateTaskFieldsParams{}, false, Validation(fields)
	}

	nextTitle := row.Title
	if title != nil {
		nextTitle = *title
	}

	nextDescription := row.Description
	if patch.Description != nil {
		nextDescription = *patch.Description
	}

	// Only a changed Title or Description is guarded by the version (A-7).
	if (nextTitle != row.Title || nextDescription != row.Description) && patch.Version != row.Version {
		return store.UpdateTaskFieldsParams{}, false, VersionConflict(row.Version)
	}

	estimate := row.EstimateMinutes

	if patch.EstimateMinutes.IsSpecified() {
		if patch.EstimateMinutes.IsNull() {
			estimate = sql.NullInt64{}
		} else {
			estimate = sql.NullInt64{Int64: int64(patch.EstimateMinutes.MustGet()), Valid: true}
		}
	}

	muted := row.Muted
	if patch.Muted != nil {
		muted = boolColumn(*patch.Muted)
	}

	// A changed Deadline pair recomputes the absolute moment and marks the
	// Deadline as set now (P-7, P-16.2); a Deadline in the past is accepted.
	deadlineAt := row.DeadlineAt
	deadlineSetAt := row.DeadlineSetAt

	if deadlineDate != row.DeadlineDate || deadlineTime != row.DeadlineTime {
		if deadlineDate.Valid {
			moment, err := tz.DeadlineAt(deadlineDate.String, deadlineTime.String, location)
			if err != nil {
				return store.UpdateTaskFieldsParams{}, false, err
			}

			deadlineAt = sql.NullInt64{Int64: moment.UnixMilli(), Valid: true}
		} else {
			deadlineAt = sql.NullInt64{}
		}

		deadlineSetAt = sql.NullInt64{Int64: now, Valid: true}
	}

	changed := nextTitle != row.Title || nextDescription != row.Description ||
		deadlineDate != row.DeadlineDate || deadlineTime != row.DeadlineTime ||
		estimate != row.EstimateMinutes || muted != row.Muted

	total, done := markdown.CountChecklist(nextDescription)

	return store.UpdateTaskFieldsParams{
		Title:           nextTitle,
		Description:     nextDescription,
		SearchText:      markdown.SearchText(nextTitle, nextDescription),
		DeadlineDate:    deadlineDate,
		DeadlineTime:    deadlineTime,
		DeadlineAt:      deadlineAt,
		DeadlineSetAt:   deadlineSetAt,
		EstimateMinutes: estimate,
		Muted:           muted,
		ChecklistTotal:  int64(total),
		ChecklistDone:   int64(done),
		UpdatedAt:       now,
		ID:              row.ID,
	}, changed, nil
}

// DeleteTask answers DELETE /api/v1/tasks/{taskId} (P-4, P-13) with 204: the row
// goes (its Time entries and Attachments cascade from 018 and 017) and the
// remaining Tasks of its Column keep their order with dense Positions (P-5).
// Archived Tasks can be deleted. The delete and the Positions are one
// transaction (A-6); no Task that stays changes its `version`.
func (s *Server) DeleteTask(ctx context.Context, request apigen.DeleteTaskRequestObject) (apigen.DeleteTaskResponseObject, error) {
	err := s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetTask(ctx, request.TaskId)
		if err != nil {
			return err
		}

		if err := q.DeleteTask(ctx, request.TaskId); err != nil {
			return err
		}

		ids, err := q.ListColumnTaskIDs(ctx, row.ColumnID)
		if err != nil {
			return err
		}

		return renumber(ctx, q, ids)
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	// The rows are gone with the Task; the files go now (P-11, A-12). A failure
	// is logged by the store and does not change the 204.
	s.attachments.RemoveTaskDir(request.TaskId)

	return apigen.DeleteTask204Response{}, nil
}

// checkTaskTitle adds the field errors of a Title a request carries (A-7, D5):
// nil means "not in the request". The length is counted in Unicode code points
// after trimming. The request validator of 006 answers the line-break pattern
// and the empty string already; this check covers the trimmed Title.
func checkTaskTitle(title *string, fields map[string]apigen.FieldCode) {
	if title == nil {
		return
	}

	switch count := utf8.RuneCountInString(*title); {
	case count == 0:
		fields["title"] = apigen.FieldCodeRequired
	case count > taskTitleMaxLength:
		fields["title"] = apigen.FieldCodeTooLong
	}
}

// tasksError maps err to the API error of a Task operation: the *Error a handler
// already built, `sql.ErrNoRows` as the 404 of A-7, anything else as a logged
// 500 that carries no database details.
func (s *Server) tasksError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "tasks failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
