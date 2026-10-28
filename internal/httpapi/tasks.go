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

	"github.com/oapi-codegen/nullable"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// The P-4 limits of a Task; both are counted in Unicode code points after
// trimming (data-model.md Conventions).
const (
	taskTitleMaxLength       = 200
	taskDescriptionMaxLength = 100000
	// taskTagsMax is the P-23 limit of the Tag set of one Task.
	taskTagsMax = 10
)

// taskView reads one Task the way every operation that answers a Task answers
// it (A-7): the fields of the Task, the Project and Column names with the two
// derived flags, the three derived counts and the Tags with the effective
// Importance. attachmentCount is the number of Attachment rows (017),
// spentMinutes and timeEntryCount come from taskTimeTotals (P-9), and the Tag
// ids come in name order (P-23). An unknown id is the 404 of A-7.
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

	tagRows, err := q.ListTaskTagIDs(ctx, id)
	if err != nil {
		return apigen.Task{}, err
	}

	recurrence, err := taskRecurrence(ctx, q, id)
	if err != nil {
		return apigen.Task{}, err
	}

	// make, never nil: a Task without a Tag answers `tagIds: []` (A-7).
	tagIDs := make([]int64, 0, len(tagRows))
	tags := make(planning.Tags, len(tagRows))

	for _, tag := range tagRows {
		tagIDs = append(tagIDs, tag.TagID)
		tags[tag.TagID] = planning.TagInfo{Default: planning.Importance(tag.DefaultImportance.String)}
	}

	return apigen.Task{
		Id:                  row.ID,
		ProjectId:           row.ProjectID,
		ProjectName:         row.ProjectName,
		ProjectColor:        apigen.ProjectColor(row.ProjectColor),
		ColumnId:            row.ColumnID,
		ColumnName:          row.ColumnName,
		ColumnIsFinal:       row.ColumnIsFinal != 0,
		HasFinalColumn:      row.HasFinalColumn != 0,
		Position:            int32(row.Position),
		Title:               row.Title,
		Description:         row.Description,
		DeadlineDate:        nullableString(row.DeadlineDate),
		DeadlineTime:        nullableString(row.DeadlineTime),
		DeadlineAt:          nullableInt64(row.DeadlineAt),
		EstimateMinutes:     nullableInt32(row.EstimateMinutes),
		SpentMinutes:        totals.spent,
		ChecklistTotal:      int32(row.ChecklistTotal),
		ChecklistDone:       int32(row.ChecklistDone),
		AttachmentCount:     int32(attachments),
		TimeEntryCount:      totals.count,
		Muted:               row.Muted != 0,
		CompletedAt:         nullableInt64(row.CompletedAt),
		ArchivedAt:          nullableInt64(row.ArchivedAt),
		Version:             row.Version,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		TagIds:              tagIDs,
		Importance:          importanceOf(row.Importance),
		EffectiveImportance: effectiveImportance(row.Importance, tagIDs, tags),
		PlanDate:            nullableString(row.PlanDate),
		Recurrence:          recurrenceOf(recurrence),
	}, nil
}

// importanceOf maps a nullable Importance column to the pointer the Task
// schema uses: NULL is `null` («По тегам», P-23).
func importanceOf(value sql.NullString) *apigen.Importance {
	if !value.Valid {
		return nil
	}

	importance := apigen.Importance(value.String)

	return &importance
}

// effectiveImportance answers the effective Importance of a Task (P-23) from
// its own column, its Tag ids and the defaults of those Tags.
func effectiveImportance(own sql.NullString, tagIDs []int64, tags planning.Tags) apigen.Importance {
	return apigen.Importance(planning.EffectiveImportance(planning.Importance(own.String), tagIDs, tags))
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
// P-15, P-16.2, P-23, P-29, A-7): the autosave merge of the Task modal. The checks
// keep the order of the contract — the Task (404), its Archived state (409), the
// fields (400), the unknown Tag ids (404) and the `version` of a changed Title
// or Description (409) — and the merge, the derived `deadline_at`, the write
// and the rewrite of the Tag set are one transaction (A-6).
func (s *Server) UpdateTask(ctx context.Context, request apigen.UpdateTaskRequestObject) (apigen.UpdateTaskResponseObject, error) {
	var patch apigen.TaskPatch

	if request.Body != nil {
		patch = *request.Body
	}

	// The Owner time zone is only needed when a Deadline may move or a Plan
	// date is set (its "today", P-24). It is read before the transaction, so
	// the one write transaction stays one statement per row (A-6, A-9).
	var location *time.Location

	if patch.DeadlineDate.IsSpecified() || patch.DeadlineTime.IsSpecified() || patch.PlanDate.IsSpecified() {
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

		tags, err := readTagPatch(ctx, q, patch.TagIds, row.ID)
		if err != nil {
			return err
		}

		recurrence, err := taskRecurrence(ctx, q, row.ID)
		if err != nil {
			return err
		}

		fields, changed, err := mergeTaskPatch(&patch, row, tags, recurrenceChanged(patch.Recurrence, recurrence), location, now)
		if err != nil {
			return err
		}

		if changed {
			if err := q.UpdateTaskFields(ctx, fields); err != nil {
				return err
			}
		}

		if tags.setChanged {
			if err := writeTaskTags(ctx, q, row.ID, *patch.TagIds); err != nil {
				return err
			}
		}

		// A new Plan date or Tag set ends the Task's Conflict at once (P-29);
		// the row is derived state and bumps no `version`.
		if tags.setChanged || fields.PlanDate != row.PlanDate {
			if err := q.DeletePlanConflict(ctx, row.ID); err != nil {
				return err
			}
		}

		// The Recurrence lives in its own row (data-model.md 00013); its change
		// rode with the one UpdateTaskFields write above.
		if err := writeRecurrence(ctx, q, row.ID, patch.Recurrence, recurrence, fields.DeadlineDate, now); err != nil {
			return err
		}

		task, err = taskView(ctx, q, row.ID)

		return err
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.UpdateTask200JSONResponse(task), nil
}

// tagPatch is what UpdateTask reads from the database about the Tag set a
// PATCH carries, so mergeTaskPatch stays pure: whether one id names no Tag and
// whether the set differs from the stored one.
type tagPatch struct {
	unknownID  bool
	setChanged bool
}

// readTagPatch reads the tagPatch of ids (nil = not in the request) for the
// Task taskID. A list that fails the field checks (too long, a repeat) is not
// looked up: mergeTaskPatch answers its 400 first.
func readTagPatch(ctx context.Context, q *store.Queries, ids *[]int64, taskID int64) (tagPatch, error) {
	if ids == nil {
		return tagPatch{}, nil
	}

	fields := make(map[string]apigen.FieldCode)

	checkTaskTags(*ids, fields)

	if len(fields) > 0 {
		return tagPatch{}, nil
	}

	var result tagPatch

	if err := requireTags(ctx, q, *ids); err != nil {
		var apiErr *Error
		if !errors.As(err, &apiErr) {
			return tagPatch{}, err
		}

		result.unknownID = true
	}

	stored, err := q.ListTaskTagIDs(ctx, taskID)
	if err != nil {
		return tagPatch{}, err
	}

	storedIDs := make([]int64, 0, len(stored))

	for _, tag := range stored {
		storedIDs = append(storedIDs, tag.TagID)
	}

	result.setChanged = !sameIDSet(storedIDs, *ids)

	return result, nil
}

// writeTaskTags replaces the Tag set of one Task (P-23).
func writeTaskTags(ctx context.Context, q *store.Queries, taskID int64, ids []int64) error {
	if err := q.DeleteTaskTags(ctx, taskID); err != nil {
		return err
	}

	for _, id := range ids {
		if err := q.InsertTaskTag(ctx, store.InsertTaskTagParams{TaskID: taskID, TagID: id}); err != nil {
			return err
		}
	}

	return nil
}

// checkTaskTags adds the field error of a Tag set (P-23): more than 10 ids is
// `too_long`, an id given twice is `duplicate`.
func checkTaskTags(ids []int64, fields map[string]apigen.FieldCode) {
	if len(ids) > taskTagsMax {
		fields["tagIds"] = apigen.FieldCodeTooLong

		return
	}

	checkIDList("tagIds", ids, 0, fields)
}

// mergeTaskPatch merges the fields a PATCH carries into the stored Task (A-7)
// and answers the row to write plus whether it differs from the stored one. It
// reports every bad field together as the 400 of A-7, then an unknown Tag id as
// the 404 (tags), and applies the version rule: only a changed Title or
// Description needs the `version` the client last saw. A changed Tag set,
// Importance or Recurrence (recurrenceChanged, P-27) is a change of the Task's
// own fields that `version` does not guard (P-23). location is the Owner time zone, and it is required as soon as
// the Deadline pair may change.
func mergeTaskPatch(
	patch *apigen.TaskPatch,
	row store.Task,
	tags tagPatch,
	recurrenceChanged bool,
	location *time.Location,
	now int64,
) (store.UpdateTaskFieldsParams, bool, error) {
	fields := make(map[string]apigen.FieldCode)

	if patch.TagIds != nil {
		checkTaskTags(*patch.TagIds, fields)
	}

	importance := row.Importance

	if patch.Importance.IsSpecified() {
		importance = sql.NullString{}

		if !patch.Importance.IsNull() {
			importance = sql.NullString{String: patch.Importance.MustGet(), Valid: true}
		}

		checkImportance("importance", importance, fields)
	}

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

	planDate := mergePlanDate(patch.PlanDate, row.PlanDate, location, now, fields)

	if patch.Recurrence.IsSpecified() && !patch.Recurrence.IsNull() {
		checkRecurrence(patch.Recurrence.MustGet(), fields)
	}

	if len(fields) > 0 {
		return store.UpdateTaskFieldsParams{}, false, Validation(fields)
	}

	if tags.unknownID {
		return store.UpdateTaskFieldsParams{}, false, NotFound()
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
		estimate != row.EstimateMinutes || muted != row.Muted ||
		importance != row.Importance || tags.setChanged || planDate != row.PlanDate ||
		recurrenceChanged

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
		Importance:      importance,
		PlanDate:        planDate,
		UpdatedAt:       now,
		ID:              row.ID,
	}, changed, nil
}

// mergePlanDate merges the Plan date a PATCH carries over the stored one
// (P-24) and adds its field error: `null` clears it, a value must be a real
// date (`invalid_format`; the contract pattern accepts `2026-02-30`), and a
// value that differs from the stored one must be today or later in the Owner
// time zone (`out_of_range`, A-9). The stored value passes unchanged, also when
// it lies in the past, so a past Plan date never blocks other edits. location
// is required as soon as the field is specified.
func mergePlanDate(
	value nullable.Nullable[string],
	stored sql.NullString,
	location *time.Location,
	now int64,
	fields map[string]apigen.FieldCode,
) sql.NullString {
	if !value.IsSpecified() {
		return stored
	}

	if value.IsNull() {
		return sql.NullString{}
	}

	date := value.MustGet()
	merged := sql.NullString{String: date, Valid: true}

	if _, err := time.Parse(tz.LocalDateLayout, date); err != nil {
		fields["planDate"] = apigen.FieldCodeInvalidFormat

		return merged
	}

	// Both sides are `YYYY-MM-DD`, so the string order is the date order.
	if merged != stored && date < tz.LocalToday(location, time.UnixMilli(now)) {
		fields["planDate"] = apigen.FieldCodeOutOfRange
	}

	return merged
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
