-- name: ListStatisticsTimeEntries :many
SELECT te.task_id, te.work_date, te.minutes, t.project_id
FROM time_entries AS te JOIN tasks AS t ON t.id = te.task_id
WHERE te.work_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date);

-- name: ListStatisticsCompletions :many
SELECT t.id, t.completed_at, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE c.is_final = 1 AND c.final_kind = 'completion'
  AND t.completed_at >= sqlc.arg(from_ms) AND t.completed_at < sqlc.arg(to_ms);

-- name: ListAllTaskTags :many
SELECT task_id, tag_id FROM task_tags;
