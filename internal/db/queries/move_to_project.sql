-- name: GetTaskForProjectMove :one
SELECT t.id, t.project_id, t.column_id, t.position, t.completed_at, t.archived_at,
       c.is_final AS column_is_final
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE t.id = ?;

-- name: MoveTaskToProjectRow :exec
UPDATE tasks
SET project_id = sqlc.arg(project_id), column_id = sqlc.arg(column_id), position = sqlc.arg(position),
    completed_at = sqlc.arg(completed_at), archived_at = sqlc.arg(archived_at),
    version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: ShiftTasksAfterPosition :exec
UPDATE tasks SET position = position - 1
WHERE column_id = sqlc.arg(column_id) AND position > sqlc.arg(position);
