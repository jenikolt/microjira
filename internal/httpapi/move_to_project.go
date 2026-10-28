// move_to_project.go implements moveTaskToProject (P-6, P-11, P-14): the one
// move that changes the Project of a Task, so the Title, the Description, the
// Deadline, the Estimate, the Time entries and the Attachments stay as they are
// and only the Board, the Column, the Position and the Completed state follow.
package httpapi

import (
	"context"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
)

// MoveTaskToProject answers POST /api/v1/tasks/{taskId}/move-to-project (P-14)
// with the moved Task: it goes to the end of the chosen Column of the target
// Project, and its Completed state follows P-6 (ADR 0002). The checks keep the
// order of the contract — the Task (404), its Archived state (409), the target
// Project (404), the target Column (404) and a Column of another Project (400
// `errors.columnId = invalid_format`, D6) — and every read and write of the move
// runs inside one transaction (A-6).
//
// The target may be the Task's own Project: a request always writes and bumps
// `version` (api/openapi.yaml Task.version). Time entries and Attachments keep
// their `task_id` (P-11), so no row of theirs and no file (A-5) is touched.
func (s *Server) MoveTaskToProject(ctx context.Context, request apigen.MoveTaskToProjectRequestObject) (apigen.MoveTaskToProjectResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	now := s.clock.Now().UnixMilli()

	err = s.inTx(ctx, func(q *store.Queries) error {
		return moveTaskToProjectRow(ctx, q, copies, request.TaskId, body, now)
	})
	if err != nil {
		copies.discard()

		return nil, s.tasksError(ctx, err)
	}

	task, err := taskView(ctx, s.q, request.TaskId)
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.MoveTaskToProject200JSONResponse(task), nil
}

// moveTaskToProjectRow is the body of the one transaction of MoveTaskToProject:
// it reads the Task, the target Project and the target Column, counts the target
// Column, closes the gap the Task leaves in its source Column and writes the
// moved row with the Completed state of P-6. A Task that becomes Completed here
// gets its one Recurrence copy through copies (P-27), in its new Project.
//
// The count comes before the shift, so a Task that stays in its own Column is
// one of the counted rows and lands on `n − 1`: the last place of that Column,
// with dense Positions (data-model.md Conventions). The two statements then
// touch different rows of different Columns, and no row is read back after the
// shift, which is what the contract's step order asks for.
func moveTaskToProjectRow(
	ctx context.Context,
	q *store.Queries,
	copies *recurrenceCopies,
	taskID int64,
	body apigen.MoveTaskToProjectRequest,
	now int64,
) error {
	row, err := q.GetTaskForProjectMove(ctx, taskID)
	if err != nil {
		return err
	}

	// An Archived Task is not on any Board, so it cannot be moved (P-14).
	if row.ArchivedAt.Valid {
		return Conflict(apigen.ErrorCodeTaskArchived)
	}

	if _, err := q.GetProject(ctx, body.ProjectId); err != nil {
		return err
	}

	target, err := q.GetColumn(ctx, body.ColumnId)
	if err != nil {
		return err
	}

	if target.ProjectID != body.ProjectId {
		return Validation(map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})
	}

	// The end of the target counts its Archived Tasks too (P-13).
	position, err := q.CountColumnTasks(ctx, target.ID)
	if err != nil {
		return err
	}

	// The source Column is the target Column: the Task is one of the counted
	// rows, so the place it takes after the gap closes is one lower.
	if target.ID == row.ColumnID {
		position--
	}

	if err := q.ShiftTasksAfterPosition(ctx, store.ShiftTasksAfterPositionParams{
		ColumnID: row.ColumnID,
		Position: row.Position,
	}); err != nil {
		return err
	}

	completedAt, archivedAt := completionOnMove(
		row.ColumnIsFinal != 0, target.IsFinal != 0, row.CompletedAt, row.ArchivedAt, now)

	if err := q.MoveTaskToProjectRow(ctx, store.MoveTaskToProjectRowParams{
		ProjectID:   body.ProjectId,
		ColumnID:    target.ID,
		Position:    position,
		CompletedAt: completedAt,
		ArchivedAt:  archivedAt,
		UpdatedAt:   now,
		ID:          taskID,
	}); err != nil {
		return err
	}

	if row.CompletedAt.Valid || !completedAt.Valid {
		return nil
	}

	// A Completed Task ends its Conflict at once (P-29).
	if err := q.DeletePlanConflict(ctx, taskID); err != nil {
		return err
	}

	return copies.spawn(ctx, q, taskID, now, 0)
}
