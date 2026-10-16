// columns.go implements the Board Columns of P-3 and their Completed state per
// P-6, on the columns and tasks tables.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
)

// The P-3 limits of a Column: the name is counted in Unicode code points after
// trimming (data-model.md Conventions), and a Board holds at most 20 Columns.
const (
	columnNameMaxLength  = 40
	maxColumnsPerProject = 20
)

// columnsWithCounts reads the Columns of one Project by Position, each with its
// Task counts (P-3): `taskCount` counts the non-Archived Tasks, `archivedCount`
// the Archived ones. A Column without a Task gets 0 and 0. The counts of the
// Project come in one query, so the Board read stays two queries wide.
func columnsWithCounts(ctx context.Context, q *store.Queries, projectID int64) ([]apigen.Column, error) {
	rows, err := q.ListColumnsByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	counts, err := q.ListColumnTaskCounts(ctx, projectID)
	if err != nil {
		return nil, err
	}

	byColumn := make(map[int64]store.ListColumnTaskCountsRow, len(counts))

	for _, count := range counts {
		byColumn[count.ColumnID] = count
	}

	columns := make([]apigen.Column, 0, len(rows))

	for _, row := range rows {
		count := byColumn[row.ID]
		columns = append(columns, toAPIColumn(row, int32(count.TaskCount), int32(count.ArchivedCount)))
	}

	return columns, nil
}

// toAPIColumn maps a columns row and its counts to the Column schema (A-7).
func toAPIColumn(row store.Column, taskCount, archivedCount int32) apigen.Column {
	return apigen.Column{
		Id:            row.ID,
		ProjectId:     row.ProjectID,
		Name:          row.Name,
		IsFinal:       row.IsFinal != 0,
		Position:      int32(row.Position),
		TaskCount:     taskCount,
		ArchivedCount: archivedCount,
	}
}

// CreateColumn answers POST /api/v1/projects/{projectId}/columns (P-3): the new
// Column goes to the end of the Board, its name is trimmed and unique within the
// Project ignoring case, and a Board holds at most 20 Columns. The count, the
// name_key and the row are one transaction (A-6); the checks keep the order of
// the contract, so the Project is answered before the name.
func (s *Server) CreateColumn(ctx context.Context, request apigen.CreateColumnRequestObject) (apigen.CreateColumnResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	if _, err := s.q.GetProject(ctx, request.ProjectId); err != nil {
		return nil, s.projectsError(ctx, err)
	}

	name := strings.TrimSpace(body.Name)
	fields := make(map[string]apigen.FieldCode)

	checkColumnName(&name, fields)

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	isFinal := false
	if body.IsFinal != nil {
		isFinal = *body.IsFinal
	}

	now := s.clock.Now().UnixMilli()
	nameKey := projectNameKey(name)

	var created store.Column

	err := s.inTx(ctx, func(q *store.Queries) error {
		count, err := q.CountColumnsByProject(ctx, request.ProjectId)
		if err != nil {
			return err
		}

		if count >= maxColumnsPerProject {
			return Conflict(apigen.ErrorCodeTooManyColumns)
		}

		_, err = q.GetColumnIDByNameKey(ctx, store.GetColumnIDByNameKeyParams{
			ProjectID: request.ProjectId,
			NameKey:   nameKey,
		})

		switch {
		case err == nil:
			return Conflict(apigen.ErrorCodeNameTaken)
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}

		created, err = q.InsertColumn(ctx, store.InsertColumnParams{
			ProjectID: request.ProjectId,
			Name:      name,
			NameKey:   nameKey,
			IsFinal:   boolColumn(isFinal),
			Position:  count,
			CreatedAt: now,
			UpdatedAt: now,
		})

		return err
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.CreateColumn201JSONResponse(toAPIColumn(created, 0, 0)), nil
}

// DeleteColumn answers DELETE /api/v1/columns/{columnId} (P-3, P-6): an empty
// Column goes at once, a Column that holds Tasks (Archived ones count) needs the
// target Column that receives them, and the last Column of a Project never goes.
// The checks keep the order of the contract; the move of the Tasks, the delete
// and the dense Positions of the remaining Columns are one transaction (A-6).
func (s *Server) DeleteColumn(ctx context.Context, request apigen.DeleteColumnRequestObject) (apigen.DeleteColumnResponseObject, error) {
	column, err := s.q.GetColumn(ctx, request.ColumnId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	count, err := s.q.CountColumnsByProject(ctx, column.ProjectID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	if count == 1 {
		return nil, Conflict(apigen.ErrorCodeLastColumn)
	}

	var target *store.Column

	if request.Params.TargetColumnId == nil {
		held, err := s.q.CountColumnTasks(ctx, column.ID)
		if err != nil {
			return nil, s.projectsError(ctx, err)
		}

		if held > 0 {
			return nil, Conflict(apigen.ErrorCodeColumnNotEmpty)
		}
	} else {
		target, err = s.deleteColumnTarget(ctx, column, *request.Params.TargetColumnId)
		if err != nil {
			return nil, err
		}
	}

	now := s.clock.Now().UnixMilli()

	err = s.inTx(ctx, func(q *store.Queries) error {
		if target != nil {
			if err := moveColumnTasks(ctx, q, column, *target, now); err != nil {
				return err
			}
		}

		if err := q.DeleteColumn(ctx, column.ID); err != nil {
			return err
		}

		return rewriteColumnPositions(ctx, q, column.ProjectID)
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.DeleteColumn204Response{}, nil
}

// deleteColumnTarget reads and checks the target Column of deleteColumn: the
// Column itself and a Column of another Project are the 400 `invalid_format` of
// the contract, an unknown id is the 404 of A-7.
func (s *Server) deleteColumnTarget(ctx context.Context, column store.Column, targetID int64) (*store.Column, error) {
	if targetID == column.ID {
		return nil, invalidColumnTarget()
	}

	target, err := s.q.GetColumn(ctx, targetID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	if target.ProjectID != column.ProjectID {
		return nil, invalidColumnTarget()
	}

	return &target, nil
}

// invalidColumnTarget is the 400 the contract names for a target Column that is
// not another Column of the same Project (D6).
func invalidColumnTarget() *Error {
	return Validation(map[string]apigen.FieldCode{"targetColumnId": apigen.FieldCodeInvalidFormat})
}

// moveColumnTasks moves every Task of source, Archived ones included, to the end
// of target in its Position order and gives each of them the Completed and
// Archived state of P-6 (steps 1 to 3 of deleteColumn). It runs inside the one
// transaction of the delete.
func moveColumnTasks(ctx context.Context, q *store.Queries, source, target store.Column, now int64) error {
	tasks, err := q.ListColumnTasksForMove(ctx, source.ID)
	if err != nil {
		return err
	}

	// The end of the target counts its Archived Tasks too (data-model.md).
	position, err := q.CountColumnTasks(ctx, target.ID)
	if err != nil {
		return err
	}

	for _, task := range tasks {
		completedAt, archivedAt := completionOnMove(
			source.IsFinal != 0, target.IsFinal != 0, task.CompletedAt, task.ArchivedAt, now)

		if err := q.MoveTaskRow(ctx, store.MoveTaskRowParams{
			ColumnID:    target.ID,
			Position:    position,
			CompletedAt: completedAt,
			ArchivedAt:  archivedAt,
			UpdatedAt:   now,
			ID:          task.ID,
		}); err != nil {
			return err
		}

		position++
	}

	return nil
}

// rewriteColumnPositions writes 0..n-1 into the Position of every Column of one
// Project in its current order (P-5, data-model.md Conventions). It runs inside a
// transaction and changes no `updated_at`.
func rewriteColumnPositions(ctx context.Context, q *store.Queries, projectID int64) error {
	rows, err := q.ListColumnsByProject(ctx, projectID)
	if err != nil {
		return err
	}

	for index, row := range rows {
		if row.Position == int64(index) {
			continue
		}

		if err := q.SetColumnPosition(ctx, store.SetColumnPositionParams{
			Position: int64(index),
			ID:       row.ID,
		}); err != nil {
			return err
		}
	}

	return nil
}

// checkColumnName adds the field errors of a name a request carries (A-7, D5):
// nil means "not in the request". The length is counted in Unicode code points
// after trimming.
func checkColumnName(name *string, fields map[string]apigen.FieldCode) {
	if name != nil {
		switch count := utf8.RuneCountInString(*name); {
		case count == 0:
			fields["name"] = apigen.FieldCodeRequired
		case count > columnNameMaxLength:
			fields["name"] = apigen.FieldCodeTooLong
		}
	}
}
