-- name: InsertAttachment :one
INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetAttachment :one
SELECT * FROM attachments WHERE id = ?;

-- name: ListAttachmentsByTask :many
SELECT * FROM attachments WHERE task_id = ? ORDER BY created_at, id;

-- name: CountAttachmentsByTask :one
SELECT COUNT(*) FROM attachments WHERE task_id = ?;

-- name: DeleteAttachment :exec
DELETE FROM attachments WHERE id = ?;

-- name: ListProjectAttachmentCounts :many
SELECT a.task_id, COUNT(*) AS attachment_count
FROM attachments AS a
JOIN tasks AS t ON t.id = a.task_id
WHERE t.project_id = ?
GROUP BY a.task_id;

-- name: ListAllAttachmentRefs :many
SELECT id, task_id, ext FROM attachments;

-- name: GetTaskForAttachment :one
SELECT id, title, description, archived_at FROM tasks WHERE id = ?;

-- name: RewriteTaskDescription :exec
UPDATE tasks
SET description = ?, search_text = ?, checklist_total = ?, checklist_done = ?,
    version = version + 1, updated_at = ?
WHERE id = ?;

-- name: ListTaskIDsByProject :many
SELECT id FROM tasks WHERE project_id = ?;
