-- The Day plan reads of P-24 (phase C1). Each list is one query, never one per
-- Task; the Tags of the listed Tasks come from one more query per list. The
-- order, the Slack and the warnings are built in Go (internal/planning).
-- Archived Tasks are in no Day plan.

-- The Tasks whose Plan date is the date, Completed ones included.
-- name: ListDayPlanTasks :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.color AS project_color,
       t.column_id, c.name AS column_name, t.plan_date, t.completed_at,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       t.importance, t.version
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.archived_at IS NULL
  AND t.plan_date = sqlc.arg(plan_date);

-- The Tasks from any Column that are not Completed and have a Plan date before
-- today (the group of earlier Plan dates).
-- name: ListNotDoneTasks :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.color AS project_color,
       t.column_id, c.name AS column_name, t.plan_date, t.completed_at,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       t.importance, t.version
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.archived_at IS NULL
  AND t.completed_at IS NULL
  AND t.plan_date < sqlc.arg(today);

-- The Tasks of every Pool column that are not Completed and have no Plan date,
-- in the sidebar order of their Projects, then by Position (the Pool dialog).
-- name: ListPoolTasks :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.color AS project_color,
       t.column_id, c.name AS column_name,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       t.importance, t.version
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE c.is_pool = 1
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND t.plan_date IS NULL
ORDER BY p.position, t.position;

-- The Tags of the ListDayPlanTasks and ListNotDoneTasks rows, by Task, each in
-- name order. An empty `not_done_before` reads no ListNotDoneTasks row.
-- name: ListTaskTagsForPlan :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN tasks AS t ON t.id = tt.task_id
WHERE t.archived_at IS NULL
  AND (t.plan_date = sqlc.arg(plan_date)
       OR (t.completed_at IS NULL AND t.plan_date < sqlc.arg(not_done_before)))
ORDER BY tt.task_id, tg.name_key, tg.id;

-- The Tags of the ListPoolTasks rows, by Task, each in name order.
-- name: ListPoolTaskTags :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN tasks AS t ON t.id = tt.task_id
JOIN columns AS c ON c.id = t.column_id
WHERE c.is_pool = 1
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND t.plan_date IS NULL
ORDER BY tt.task_id, tg.name_key, tg.id;

-- name: SetTaskPlanDate :exec
UPDATE tasks SET plan_date = ?, version = version + 1, updated_at = ? WHERE id = ?;
