-- name: ListAttachmentFiles :many
SELECT id, task_id, ext FROM attachments ORDER BY task_id, id;

-- name: SetLastBackupAt :exec
UPDATE settings SET last_backup_at = ? WHERE id = 1;
