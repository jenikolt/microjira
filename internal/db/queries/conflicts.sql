-- The Conflicts of P-29 (phase D): Tasks that stopped suiting their Plan date
-- when the Cycle changed. Each list is one query, never one per Task; the
-- detection, the ending rule and the order are built in Go (internal/planstore).

-- The Tasks a Cycle write may put in conflict: not Completed, not Archived,
-- with a Plan date today or later.
-- name: ListConflictCandidates :many
SELECT id, plan_date
FROM tasks
WHERE completed_at IS NULL
  AND archived_at IS NULL
  AND plan_date >= sqlc.arg(today);

-- The Tags of the ListConflictCandidates rows, by Task, each in name order.
-- name: ListConflictCandidateTags :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN tasks AS t ON t.id = tt.task_id
WHERE t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND t.plan_date >= sqlc.arg(today)
ORDER BY tt.task_id, tg.name_key, tg.id;

-- name: UpsertPlanConflict :exec
INSERT OR REPLACE INTO plan_conflicts (task_id, plan_date, created_at) VALUES (?, ?, ?);

-- The input of the ending rule: every Conflict row with the state of its Task.
-- name: ListPlanConflictStates :many
SELECT pc.task_id, pc.plan_date AS conflict_date, t.plan_date, t.completed_at, t.archived_at
FROM plan_conflicts AS pc
JOIN tasks AS t ON t.id = pc.task_id;

-- The Tags of the Tasks with a Conflict row, by Task, each in name order.
-- name: ListPlanConflictTaskTags :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN plan_conflicts AS pc ON pc.task_id = tt.task_id
ORDER BY tt.task_id, tg.name_key, tg.id;

-- name: DeletePlanConflict :exec
DELETE FROM plan_conflicts WHERE task_id = ?;

-- The Conflicts with their Task, Project and Column; the order is built in Go.
-- name: ListPlanConflicts :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.color AS project_color,
       t.column_id, c.name AS column_name, t.plan_date, t.importance, t.deadline_at, t.version
FROM plan_conflicts AS pc
JOIN tasks AS t ON t.id = pc.task_id
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id;

-- name: CountPlanConflicts :one
SELECT CAST(COUNT(*) AS INTEGER) FROM plan_conflicts;
