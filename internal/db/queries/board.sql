-- name: ListBoardCards :many
SELECT t.id, t.project_id, t.column_id, t.position, t.title, t.deadline_date, t.deadline_time,
       t.deadline_at, t.estimate_minutes, t.checklist_total, t.checklist_done, t.muted,
       t.completed_at, t.version
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE t.project_id = ? AND t.archived_at IS NULL
ORDER BY c.position, t.position;

-- name: ListColumnTaskCounts :many
SELECT column_id,
       CAST(SUM(CASE WHEN archived_at IS NULL THEN 1 ELSE 0 END) AS INTEGER) AS task_count,
       CAST(SUM(CASE WHEN archived_at IS NOT NULL THEN 1 ELSE 0 END) AS INTEGER) AS archived_count
FROM tasks WHERE project_id = ?
GROUP BY column_id;
