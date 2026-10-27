-- name: InsertColumn :one
INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListColumnsByProject :many
SELECT * FROM columns WHERE project_id = ? ORDER BY position;

-- name: GetColumn :one
SELECT * FROM columns WHERE id = ?;

-- name: CountColumnsByProject :one
SELECT COUNT(*) FROM columns WHERE project_id = ?;

-- name: GetColumnIDByNameKey :one
SELECT id FROM columns WHERE project_id = ? AND name_key = ?;

-- name: UpdateColumn :one
UPDATE columns SET name = ?, name_key = ?, is_final = ?, final_kind = ?, is_pool = ?, updated_at = ? WHERE id = ? RETURNING *;

-- name: GetLeftmostCancellationColumn :one
SELECT * FROM columns WHERE project_id = ? AND is_final = 1 AND final_kind = 'cancellation' ORDER BY position LIMIT 1;

-- name: ClearProjectPool :exec
UPDATE columns SET is_pool = 0, updated_at = ? WHERE project_id = ? AND is_pool = 1 AND id <> ?;

-- name: SetColumnPosition :exec
UPDATE columns SET position = ? WHERE id = ?;

-- name: DeleteColumn :exec
DELETE FROM columns WHERE id = ?;

-- name: CompleteColumnTasks :exec
UPDATE tasks SET completed_at = ?, version = version + 1, updated_at = ? WHERE column_id = ? AND completed_at IS NULL;

-- name: UncompleteColumnTasks :exec
UPDATE tasks SET completed_at = NULL, archived_at = NULL, version = version + 1, updated_at = ? WHERE column_id = ?;

-- name: CountColumnTasks :one
SELECT COUNT(*) FROM tasks WHERE column_id = ?;

-- name: ListColumnTasksForMove :many
SELECT id, completed_at, archived_at FROM tasks WHERE column_id = ? ORDER BY position;

-- name: MoveTaskRow :exec
UPDATE tasks SET column_id = ?, position = ?, completed_at = ?, archived_at = ?, version = version + 1, updated_at = ? WHERE id = ?;

-- name: ListColumnTasksToComplete :many
SELECT id FROM tasks WHERE column_id = ? AND completed_at IS NULL ORDER BY position;
