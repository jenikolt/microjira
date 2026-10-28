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

// toAPIColumn maps a columns row and its counts to the Column schema (A-7). The
// kind of a Final column (P-6, phase E) is `null` on a Column that is not Final,
// although the row stores `completion` there.
func toAPIColumn(row store.Column, taskCount, archivedCount int32) apigen.Column {
	var finalKind *apigen.FinalKind

	if row.IsFinal != 0 {
		kind := apigen.FinalKind(row.FinalKind)
		finalKind = &kind
	}

	return apigen.Column{
		Id:            row.ID,
		ProjectId:     row.ProjectID,
		Name:          row.Name,
		IsFinal:       row.IsFinal != 0,
		IsPool:        row.IsPool != 0,
		FinalKind:     finalKind,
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

	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	now := s.clock.Now().UnixMilli()

	err = s.inTx(ctx, func(q *store.Queries) error {
		if target != nil {
			if err := moveColumnTasks(ctx, q, copies, column, *target, now); err != nil {
				return err
			}
		}

		if err := q.DeleteColumn(ctx, column.ID); err != nil {
			return err
		}

		return rewriteColumnPositions(ctx, q, column.ProjectID)
	})
	if err != nil {
		copies.discard()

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
// transaction of the delete. Every Task that becomes Completed here gets its
// one Recurrence copy (P-27) after all of them moved, so the copies never
// share a Position with a moved Task and never go into source.
func moveColumnTasks(ctx context.Context, q *store.Queries, copies *recurrenceCopies, source, target store.Column, now int64) error {
	tasks, err := q.ListColumnTasksForMove(ctx, source.ID)
	if err != nil {
		return err
	}

	// The end of the target counts its Archived Tasks too (data-model.md).
	position, err := q.CountColumnTasks(ctx, target.ID)
	if err != nil {
		return err
	}

	var completed []int64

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

		if !task.CompletedAt.Valid && completedAt.Valid {
			completed = append(completed, task.ID)
		}

		position++
	}

	for _, id := range completed {
		// A Completed Task ends its Conflict at once (P-29).
		if err := q.DeletePlanConflict(ctx, id); err != nil {
			return err
		}

		if err := copies.spawn(ctx, q, id, now, source.ID); err != nil {
			return err
		}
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

// UpdateColumn answers PATCH /api/v1/columns/{columnId} (P-3, P-6): a merge of the
// fields the body carries. A body without fields answers the stored Column and
// writes nothing; a name another Column of the Project holds is a 409
// `name_taken`, while a change of the case of its own name is allowed. A change
// of the Final flag applies P-6 to every Task of the Column in the same
// transaction as the write of the row (A-6). The Pool flag (P-3, phase C1)
// moves to this Column in the same transaction, and a Column is never a Pool
// and a Final column at once (checkColumnPool). The kind of a Final column
// (P-6, phase E) needs a Final column and follows columnFinalKind; a kind
// change alone changes no Task, since both kinds are Completed.
func (s *Server) UpdateColumn(ctx context.Context, request apigen.UpdateColumnRequestObject) (apigen.UpdateColumnResponseObject, error) {
	row, err := s.q.GetColumn(ctx, request.ColumnId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	var patch apigen.ColumnPatch

	if request.Body != nil {
		patch = *request.Body
	}

	var trimmedName *string

	if patch.Name != nil {
		trimmed := strings.TrimSpace(*patch.Name)
		trimmedName = &trimmed
	}

	fields := make(map[string]apigen.FieldCode)

	checkColumnName(trimmedName, fields)

	isFinal := row.IsFinal
	if patch.IsFinal != nil {
		isFinal = boolColumn(*patch.IsFinal)
	}

	isPool := row.IsPool
	if patch.IsPool != nil {
		isPool = boolColumn(*patch.IsPool)
	}

	checkColumnPool(patch, isFinal, isPool, fields)

	// The kind of a Final column (P-6, phase E) needs a Final column after the
	// request, also for {isFinal: false, finalKind: …}.
	if patch.FinalKind != nil && isFinal == 0 {
		fields["finalKind"] = apigen.FieldCodeInvalidFormat
	}

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	if trimmedName == nil && patch.IsFinal == nil && patch.IsPool == nil && patch.FinalKind == nil {
		stored, err := s.updatedColumn(ctx, row.ProjectID, row.ID)
		if err != nil {
			return nil, s.projectsError(ctx, err)
		}

		return apigen.UpdateColumn200JSONResponse(stored), nil
	}

	name := row.Name
	if trimmedName != nil {
		name = *trimmedName
	}

	finalKind := columnFinalKind(row, patch, isFinal)

	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	now := s.clock.Now().UnixMilli()
	nameKey := projectNameKey(name)

	err = s.inTx(ctx, func(q *store.Queries) error {
		holder, err := q.GetColumnIDByNameKey(ctx, store.GetColumnIDByNameKeyParams{
			ProjectID: row.ProjectID,
			NameKey:   nameKey,
		})

		switch {
		case err == nil && holder != row.ID:
			return Conflict(apigen.ErrorCodeNameTaken)
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}

		// The Tasks the new Final flag completes are listed first: after the
		// write the copies cannot tell them apart (P-27).
		var completed []int64

		if isFinal != 0 && row.IsFinal == 0 {
			completed, err = q.ListColumnTasksToComplete(ctx, row.ID)
			if err != nil {
				return err
			}
		}

		if isFinal != row.IsFinal {
			if err := completeColumnTasks(ctx, q, row, isFinal, now); err != nil {
				return err
			}
		}

		// The other Pool column loses its flag first: columns_pool refuses a
		// second one in the Project (data-model.md 00011).
		if isPool != 0 && row.IsPool == 0 {
			if err := q.ClearProjectPool(ctx, store.ClearProjectPoolParams{
				UpdatedAt: now,
				ProjectID: row.ProjectID,
				ID:        row.ID,
			}); err != nil {
				return err
			}
		}

		// One statement writes the Final flag and the kind, so the CHECK of
		// data-model 00015 holds when a cancellation column stops being Final.
		_, err = q.UpdateColumn(ctx, store.UpdateColumnParams{
			Name:      name,
			NameKey:   nameKey,
			IsFinal:   isFinal,
			FinalKind: finalKind,
			IsPool:    isPool,
			UpdatedAt: now,
			ID:        row.ID,
		})
		if err != nil {
			return err
		}

		// After the flag is written, so a copy whose target is this Column
		// sees it Final and is created Completed.
		for _, id := range completed {
			// A Completed Task ends its Conflict at once (P-29).
			if err := q.DeletePlanConflict(ctx, id); err != nil {
				return err
			}

			if err := copies.spawn(ctx, q, id, now, 0); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		copies.discard()

		return nil, s.projectsError(ctx, err)
	}

	updated, err := s.updatedColumn(ctx, row.ProjectID, row.ID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.UpdateColumn200JSONResponse(updated), nil
}

// checkColumnPool adds the field errors of the Pool rule of P-3 (phase C1) on
// the merged Column (the request over the stored row): a Column is never a Pool
// and a Final column at once. The field the request sets to `true` against the
// merged other flag is `invalid_format`; a request that sets both on a plain
// Column names both fields.
func checkColumnPool(patch apigen.ColumnPatch, isFinal, isPool int64, fields map[string]apigen.FieldCode) {
	if patch.IsPool != nil && *patch.IsPool && isFinal != 0 {
		fields["isPool"] = apigen.FieldCodeInvalidFormat
	}

	if patch.IsFinal != nil && *patch.IsFinal && isPool != 0 {
		fields["isFinal"] = apigen.FieldCodeInvalidFormat
	}
}

// columnFinalKind is the stored kind of a Column after an updateColumn request
// (P-6, phase E), given the merged Final flag: a Column that is not Final holds
// `completion`, a given kind wins, a Column that becomes Final gets
// `completion`, and otherwise the stored kind stays.
func columnFinalKind(row store.Column, patch apigen.ColumnPatch, isFinal int64) string {
	switch {
	case isFinal == 0:
		return string(apigen.FinalKindCompletion)
	case patch.FinalKind != nil:
		return string(*patch.FinalKind)
	case row.IsFinal == 0:
		return string(apigen.FinalKindCompletion)
	default:
		return row.FinalKind
	}
}

// updatedColumn answers one Column of a Project with the counts it holds now
// (P-3); the Board read and both answers of updateColumn use it.
func (s *Server) updatedColumn(ctx context.Context, projectID, columnID int64) (apigen.Column, error) {
	columns, err := columnsWithCounts(ctx, s.q, projectID)
	if err != nil {
		return apigen.Column{}, err
	}

	for _, column := range columns {
		if column.Id == columnID {
			return column, nil
		}
	}

	// Unreachable: the caller read the Column before the write and nothing of
	// this task deletes one outside DeleteColumn.
	return apigen.Column{}, sql.ErrNoRows
}

// completeColumnTasks applies a new Final flag to every Task of a Column (P-6):
// setting it makes the not yet Completed Tasks Completed, clearing it clears
// `completedAt` and sends the Archived Tasks back to the Board. It runs inside
// the one transaction of the Column write.
func completeColumnTasks(ctx context.Context, q *store.Queries, column store.Column, isFinal int64, now int64) error {
	if isFinal != 0 {
		return q.CompleteColumnTasks(ctx, store.CompleteColumnTasksParams{
			CompletedAt: sql.NullInt64{Int64: now, Valid: true},
			UpdatedAt:   now,
			ColumnID:    column.ID,
		})
	}

	return q.UncompleteColumnTasks(ctx, store.UncompleteColumnTasksParams{
		UpdatedAt: now,
		ColumnID:  column.ID,
	})
}

// MoveColumn answers POST /api/v1/columns/{columnId}/move (P-3, P-5). The checks
// run in the order of the contract: the Column must exist (404), `after` needs an
// `afterColumnId` (400 `errors.afterColumnId = required`) and that anchor must be
// another Column of the same Project (409 `anchor_not_found`; the moved Column
// itself is never an anchor). Then every Position of the Board is rewritten to
// 0..n-1 in one transaction, and a move never touches `updated_at`.
func (s *Server) MoveColumn(ctx context.Context, request apigen.MoveColumnRequestObject) (apigen.MoveColumnResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(map[string]apigen.FieldCode{"placement": apigen.FieldCodeRequired})
	}

	column, err := s.q.GetColumn(ctx, request.ColumnId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	rows, err := s.q.ListColumnsByProject(ctx, column.ProjectID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// The target scope is every other Column of the Project in its current order
	// (A-7: the anchor of a move is never the moved Column itself).
	ids := make([]int64, 0, len(rows))

	for _, row := range rows {
		if row.ID != column.ID {
			ids = append(ids, row.ID)
		}
	}

	order, err := placeID(ids, column.ID, request.Body.Placement, request.Body.AfterColumnId)
	if err != nil {
		if errors.Is(err, errAnchorRequired) {
			return nil, Validation(map[string]apigen.FieldCode{"afterColumnId": apigen.FieldCodeRequired})
		}

		return nil, Conflict(apigen.ErrorCodeAnchorNotFound)
	}

	err = s.inTx(ctx, func(q *store.Queries) error {
		for index, id := range order {
			if err := q.SetColumnPosition(ctx, store.SetColumnPositionParams{
				Position: int64(index),
				ID:       id,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	columns, err := columnsWithCounts(ctx, s.q, column.ProjectID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.MoveColumn200JSONResponse(columns), nil
}
