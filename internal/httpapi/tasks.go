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
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
)

// The P-4 limits of a Task; both are counted in Unicode code points after
// trimming (data-model.md Conventions).
const (
	taskTitleMaxLength       = 200
	taskDescriptionMaxLength = 100000
)

// taskView reads one Task the way every operation that answers a Task answers
// it (A-7): the fields of the Task, the Project and Column names with the two
// derived flags, and the three derived counts. spentMinutes, attachmentCount and
// timeEntryCount are 0 here; 017 and 018 make them real. An unknown id is the
// 404 of A-7.
func taskView(ctx context.Context, q *store.Queries, id int64) (apigen.Task, error) {
	row, err := q.GetTaskView(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return apigen.Task{}, NotFound()
	}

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
		SpentMinutes:    0,
		ChecklistTotal:  int32(row.ChecklistTotal),
		ChecklistDone:   int32(row.ChecklistDone),
		AttachmentCount: 0,
		TimeEntryCount:  0,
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

		for index, id := range ids {
			if err := q.SetTaskPosition(ctx, store.SetTaskPositionParams{
				Position: int64(index),
				ID:       id,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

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
