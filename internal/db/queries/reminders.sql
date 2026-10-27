-- The reminder_log rows of 025 (data-model.md `reminder_log`): one row per
-- planned message, inserted with status `sending` before the send (at-most-once),
-- and the reads the reminders engine plans from (A-10). `dedupe_key` is the
-- identity of a planned message: `before:<task>:<deadline_at>:<lead>`,
-- `due:<task>:<deadline_at>`, `digest:<local date>` or `missed:<startup ms>`.

-- name: ReminderKeyExists :one
SELECT CAST(EXISTS(SELECT 1 FROM reminder_log WHERE dedupe_key = ?) AS INTEGER) AS found;

-- name: InsertReminderLog :one
INSERT INTO reminder_log (task_id, kind, dedupe_key, fire_at, status, attempts, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: MarkReminderSent :exec
UPDATE reminder_log SET status = 'sent', message_id = ?, attempts = ?, updated_at = ? WHERE id = ?;

-- name: MarkReminderStatus :exec
UPDATE reminder_log SET status = ?, attempts = ?, updated_at = ? WHERE id = ?;

-- name: FailStaleSending :exec
UPDATE reminder_log SET status = 'failed', updated_at = ? WHERE status = 'sending';

-- name: ListReminderCandidates :many
SELECT t.id, t.title, t.deadline_date, t.deadline_time, t.deadline_at, t.deadline_set_at,
       p.name AS project_name, c.name AS column_name,
       CAST(EXISTS (SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1 AND f.final_kind = 'completion') AS INTEGER) AS has_final_column,
       CAST(EXISTS (SELECT 1 FROM columns AS n WHERE n.project_id = t.project_id AND n.position > c.position) AS INTEGER) AS has_next_column
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.deadline_time IS NOT NULL
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND t.muted = 0
  AND t.deadline_at <= sqlc.arg(horizon);

-- name: GetReminderTask :one
SELECT t.id, t.title, t.deadline_date, t.deadline_time, t.deadline_at, t.deadline_set_at,
       p.name AS project_name, c.name AS column_name,
       CAST(EXISTS (SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1 AND f.final_kind = 'completion') AS INTEGER) AS has_final_column,
       CAST(EXISTS (SELECT 1 FROM columns AS n WHERE n.project_id = t.project_id AND n.position > c.position) AS INTEGER) AS has_next_column,
       t.completed_at, t.archived_at, t.muted
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.id = ?;

-- name: ListDigestTasks :many
SELECT t.id, t.title, t.deadline_date, t.deadline_time, t.deadline_at, t.deadline_set_at,
       p.name AS project_name, p.name_key AS project_name_key, c.name AS column_name,
       CAST(EXISTS (SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1 AND f.final_kind = 'completion') AS INTEGER) AS has_final_column
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.deadline_date IS NOT NULL
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND t.deadline_date <= sqlc.arg(tomorrow);

-- name: SetLastDigestDate :exec
UPDATE settings SET last_digest_date = ?, updated_at = ? WHERE id = 1;
