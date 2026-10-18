-- name: GetTaskArchivedAt :one
SELECT archived_at FROM tasks WHERE id = ?;

-- name: ListTimeEntriesByTask :many
SELECT * FROM time_entries
WHERE task_id = ?
ORDER BY work_date DESC, created_at DESC, id DESC;

-- name: GetTimeEntryForWrite :one
SELECT te.id, te.task_id, te.work_date, te.minutes, te.note, te.created_at, te.updated_at,
       t.archived_at AS task_archived_at
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
WHERE te.id = ?;

-- name: InsertTimeEntry :one
INSERT INTO time_entries (task_id, work_date, minutes, note, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateTimeEntry :one
UPDATE time_entries
SET work_date = ?, minutes = ?, note = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteTimeEntry :exec
DELETE FROM time_entries WHERE id = ?;

-- name: GetTaskTimeTotals :one
SELECT CAST(COALESCE(SUM(minutes), 0) AS INTEGER) AS spent_minutes,
       COUNT(*) AS time_entry_count
FROM time_entries
WHERE task_id = ?;

-- name: ListProjectTimeTotals :many
SELECT te.task_id,
       CAST(SUM(te.minutes) AS INTEGER) AS spent_minutes,
       COUNT(*) AS time_entry_count
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
WHERE t.project_id = ?
GROUP BY te.task_id;
