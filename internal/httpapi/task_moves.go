// task_moves.go implements the two moves that keep a Task on its own Board
// (P-5, P-6): moveTask into a Column of the same Project, and completeTask into
// the leftmost Final column. Both rewrite Positions in one transaction (A-6).
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
)

// renumber writes 0..n-1 into the Position of every Task of one Column, in the
// order it gets (P-5, data-model.md Conventions). It runs inside a transaction
// and changes no `version`: a Position shift caused by another Task is no change
// of the row (api/openapi.yaml Task.version).
func renumber(ctx context.Context, q *store.Queries, ids []int64) error {
	for index, id := range ids {
		if err := q.SetTaskPosition(ctx, store.SetTaskPositionParams{
			Position: int64(index),
			ID:       id,
		}); err != nil {
			return err
		}
	}

	return nil
}

// withoutTask answers ids without one Task: the anchor of a move is never the
// moved Task itself (A-7), and a renumber never walks the row it moves.
func withoutTask(ids []int64, id int64) []int64 {
	out := make([]int64, 0, len(ids))

	for _, held := range ids {
		if held != id {
			out = append(out, held)
		}
	}

	return out
}

// anchorError maps the two failures of placeID to the errors of a Task move: a
// missing anchor id is the 400 of the contract, an anchor outside the target
// Column the 409 `anchor_not_found` (A-7, A-14.3).
func anchorError(err error) *Error {
	if errors.Is(err, errAnchorRequired) {
		return Validation(map[string]apigen.FieldCode{"afterTaskId": apigen.FieldCodeRequired})
	}

	return Conflict(apigen.ErrorCodeAnchorNotFound)
}

// MoveTask answers POST /api/v1/tasks/{taskId}/move (P-5, P-6) with the Task at
// its new place. The checks keep the order of the contract: the Task (404), its
// Archived state (409), `after` without an `afterTaskId` (400), the target
// Column (404), a Column of another Project (400 `invalid_format`, D6) and the
// anchor (409). Then the Positions of the source and of the target are rewritten
// in one transaction (A-6) and only the moved Task changes its `version`.
func (s *Server) MoveTask(ctx context.Context, request apigen.MoveTaskRequestObject) (apigen.MoveTaskResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(map[string]apigen.FieldCode{"placement": apigen.FieldCodeRequired})
	}

	body := *request.Body

	row, err := s.q.GetTask(ctx, request.TaskId)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	if row.ArchivedAt.Valid {
		return nil, Conflict(apigen.ErrorCodeTaskArchived)
	}

	if body.Placement == apigen.PlacementAfter && body.AfterTaskId == nil {
		return nil, Validation(map[string]apigen.FieldCode{"afterTaskId": apigen.FieldCodeRequired})
	}

	target, err := s.q.GetColumn(ctx, body.ColumnId)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	if target.ProjectID != row.ProjectID {
		return nil, Validation(map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})
	}

	// The anchor must be another Task of the target Column; Archived Tasks count
	// (P-13).
	held, err := s.q.ListColumnTaskIDs(ctx, target.ID)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	if _, err := placeID(withoutTask(held, row.ID), row.ID, body.Placement, body.AfterTaskId); err != nil {
		return nil, anchorError(err)
	}

	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	now := s.clock.Now().UnixMilli()

	err = s.inTx(ctx, func(q *store.Queries) error {
		return moveTaskRow(ctx, q, copies, row, target, body, now)
	})
	if err != nil {
		copies.discard()

		return nil, s.tasksError(ctx, err)
	}

	task, err := taskView(ctx, s.q, row.ID)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.MoveTask200JSONResponse(task), nil
}

// moveTaskRow moves one Task inside the one transaction of MoveTask: it reads
// the target Column again, places the Task, renumbers the source Column when it
// differs, rewrites the Positions of the target and writes the moved Task with
// the Completed state of P-6 and `version + 1`. A move that changes neither the
// Column nor the index writes nothing. A Task that becomes Completed here gets
// its one Recurrence copy through copies (P-27).
func moveTaskRow(
	ctx context.Context,
	q *store.Queries,
	copies *recurrenceCopies,
	row store.Task,
	target store.Column,
	body apigen.MoveTaskRequest,
	now int64,
) error {
	targetIDs, err := q.ListColumnTaskIDs(ctx, target.ID)
	if err != nil {
		return err
	}

	order, err := placeID(withoutTask(targetIDs, row.ID), row.ID, body.Placement, body.AfterTaskId)
	if err != nil {
		return anchorError(err)
	}

	index := int64(slices.Index(order, row.ID))

	if row.ColumnID == target.ID && row.Position == index {
		return nil
	}

	source, err := q.GetColumn(ctx, row.ColumnID)
	if err != nil {
		return err
	}

	if row.ColumnID != target.ID {
		sourceIDs, err := q.ListColumnTaskIDs(ctx, row.ColumnID)
		if err != nil {
			return err
		}

		if err := renumber(ctx, q, withoutTask(sourceIDs, row.ID)); err != nil {
			return err
		}
	}

	if err := renumber(ctx, q, order); err != nil {
		return err
	}

	completedAt, archivedAt := completionOnMove(
		source.IsFinal != 0, target.IsFinal != 0, row.CompletedAt, row.ArchivedAt, now)

	if err := q.MoveTaskRow(ctx, store.MoveTaskRowParams{
		ColumnID:    target.ID,
		Position:    index,
		CompletedAt: completedAt,
		ArchivedAt:  archivedAt,
		UpdatedAt:   now,
		ID:          row.ID,
	}); err != nil {
		return err
	}

	if row.CompletedAt.Valid || !completedAt.Valid {
		return nil
	}

	// A Completed Task ends its Conflict at once (P-29).
	if err := q.DeletePlanConflict(ctx, row.ID); err != nil {
		return err
	}

	return copies.spawn(ctx, q, row.ID, now, 0)
}

// CompleteTask answers POST /api/v1/tasks/{taskId}/complete (P-6, P-8, P-16.4)
// with the Task at the end of the leftmost Final column of its Project. The
// checks keep the order of the contract: the Task (404), its Archived state
// (409, checked first), an already Completed Task (200 unchanged) and a Project
// without a Final column (409 `no_final_column`). The move, the Completed state
// and the Positions of the source are one transaction (A-6); completeTaskTx is
// that body, shared with the Bot button of 026.
func (s *Server) CompleteTask(ctx context.Context, request apigen.CompleteTaskRequestObject) (apigen.CompleteTaskResponseObject, error) {
	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	now := s.clock.Now().UnixMilli()

	err = s.inTx(ctx, func(q *store.Queries) error {
		_, err := completeTaskTx(ctx, q, copies, request.TaskId, now)

		return err
	})
	if err != nil {
		copies.discard()

		return nil, s.tasksError(ctx, err)
	}

	return s.completedTask(ctx, request.TaskId)
}

// completeTaskTx is the one completion of a Task (P-6, P-16.4): it reads the
// Task, applies the checks of the contract and, unless the Task is already
// Completed, moves it to the end of the leftmost Final column of its Project and
// sets the Completed state, all through q inside one transaction. It returns
// the *Error of the contract for a missing Task (`not_found`), an Archived one
// (`task_archived`) and a Project without a Final column (`no_final_column`);
// changed is false with a nil error when the Task is already Completed and
// nothing was written. A completed Task gets its one Recurrence copy through
// copies (P-27).
func completeTaskTx(ctx context.Context, q *store.Queries, copies *recurrenceCopies, taskID, now int64) (bool, error) {
	row, err := q.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, NotFound()
		}

		return false, err
	}

	if row.ArchivedAt.Valid {
		return false, Conflict(apigen.ErrorCodeTaskArchived)
	}

	source, err := q.GetColumn(ctx, row.ColumnID)
	if err != nil {
		return false, err
	}

	if source.IsFinal != 0 {
		// Already Completed: the Task stays unchanged (P-6).
		return false, nil
	}

	target, err := q.GetLeftmostFinalColumn(ctx, row.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, Conflict(apigen.ErrorCodeNoFinalColumn)
	}

	if err != nil {
		return false, err
	}

	// The end of the Final column counts its Archived Tasks too (P-13).
	position, err := q.CountColumnTasks(ctx, target.ID)
	if err != nil {
		return false, err
	}

	sourceIDs, err := q.ListColumnTaskIDs(ctx, source.ID)
	if err != nil {
		return false, err
	}

	if err := renumber(ctx, q, withoutTask(sourceIDs, row.ID)); err != nil {
		return false, err
	}

	completedAt, archivedAt := completionOnMove(
		source.IsFinal != 0, target.IsFinal != 0, row.CompletedAt, row.ArchivedAt, now)

	err = q.MoveTaskRow(ctx, store.MoveTaskRowParams{
		ColumnID:    target.ID,
		Position:    position,
		CompletedAt: completedAt,
		ArchivedAt:  archivedAt,
		UpdatedAt:   now,
		ID:          row.ID,
	})
	if err != nil {
		return false, err
	}

	// A Completed Task ends its Conflict at once (P-29).
	if err := q.DeletePlanConflict(ctx, row.ID); err != nil {
		return false, err
	}

	if err := copies.spawn(ctx, q, row.ID, now, 0); err != nil {
		return false, err
	}

	return true, nil
}

// completedTask is the one 200 of completeTask: the Task as it stands now.
func (s *Server) completedTask(ctx context.Context, id int64) (apigen.CompleteTaskResponseObject, error) {
	task, err := taskView(ctx, s.q, id)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.CompleteTask200JSONResponse(task), nil
}
