-- name: GetTaskForArchive :one
SELECT id, project_id, column_id, position, completed_at, archived_at
FROM tasks WHERE id = ?;

-- name: ArchiveTaskRow :exec
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: ArchiveColumnTasks :execrows
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE column_id = sqlc.arg(column_id) AND archived_at IS NULL;

-- name: ShiftTasksAfterPosition :exec
UPDATE tasks SET position = position - 1
WHERE column_id = sqlc.arg(column_id) AND position > sqlc.arg(position);

-- name: AutoArchiveTasks :execrows
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE completed_at IS NOT NULL AND archived_at IS NULL AND updated_at < sqlc.arg(cutoff);

-- name: SetLastAutoArchiveDate :exec
UPDATE settings SET last_auto_archive_date = ?, updated_at = ? WHERE id = 1;
