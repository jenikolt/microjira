-- name: GetTaskRecurrence :one
SELECT * FROM task_recurrences WHERE task_id = ?;

-- name: UpsertTaskRecurrence :exec
INSERT INTO task_recurrences (task_id, kind, weekdays, interval_days, month_day, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (task_id) DO UPDATE SET
    kind = excluded.kind, weekdays = excluded.weekdays, interval_days = excluded.interval_days,
    month_day = excluded.month_day, updated_at = excluded.updated_at;

-- name: DeleteTaskRecurrence :exec
DELETE FROM task_recurrences WHERE task_id = ?;

-- name: SetRecurrenceMonthDay :exec
UPDATE task_recurrences SET month_day = ?, updated_at = ? WHERE task_id = ?;

-- name: ListProjectRecurrenceTaskIDs :many
SELECT r.task_id
FROM task_recurrences AS r
JOIN tasks AS t ON t.id = r.task_id
WHERE t.project_id = ?;

-- name: SetRecurrenceCopied :exec
UPDATE tasks SET recurrence_copied_at = ? WHERE id = ?;
