-- The Plan draft of P-25 (phase C2). A draft exists for a date while it has a
-- row of plan_draft_items. Each list is one query, never one per Task; the
-- order, the placement, the Slack and the reason chips are built in Go
-- (internal/planning). The read filter of a draft row (a Task that is neither
-- Completed nor Archived and has no Plan date of today or later) runs in Go
-- (internal/planstore), so the counts below count rows.

-- The draft candidates: the Tasks that are neither Completed nor Archived and
-- either have a Plan date before today (any Column) or sit in a Pool column
-- without a Plan date.
-- name: ListDraftCandidates :many
SELECT t.id, t.plan_date, t.deadline_date, t.deadline_at, t.estimate_minutes,
       t.importance, t.created_at,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes
FROM tasks AS t
JOIN columns AS c ON c.id = t.column_id
WHERE t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND (t.plan_date < sqlc.arg(today) OR (c.is_pool = 1 AND t.plan_date IS NULL))
ORDER BY t.id;

-- The Tags of the ListDraftCandidates rows, by Task, each in name order.
-- name: ListDraftCandidateTags :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN tasks AS t ON t.id = tt.task_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND (t.plan_date < sqlc.arg(today) OR (c.is_pool = 1 AND t.plan_date IS NULL))
ORDER BY tt.task_id, tg.name_key, tg.id;

-- Every row of one draft date.
-- name: DeleteDraft :exec
DELETE FROM plan_draft_items WHERE draft_date = ?;

-- name: InsertDraftItem :exec
INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at)
VALUES (?, ?, ?, ?, ?);

-- The rows of one draft date in draft order, with their Tasks.
-- name: ListDraftItems :many
SELECT d.task_id, d.position, d.placed,
       t.title, t.project_id, p.name AS project_name, p.color AS project_color,
       t.column_id, c.name AS column_name, t.plan_date, t.completed_at, t.archived_at,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       t.importance, t.created_at, t.version
FROM plan_draft_items AS d
JOIN tasks AS t ON t.id = d.task_id
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE d.draft_date = sqlc.arg(draft_date)
ORDER BY d.position, d.task_id;

-- The Tags of the Tasks of one draft date, by Task, each in name order.
-- name: ListDraftItemTags :many
SELECT tt.task_id, tt.tag_id
FROM task_tags AS tt
JOIN tags AS tg ON tg.id = tt.tag_id
JOIN plan_draft_items AS d ON d.task_id = tt.task_id
WHERE d.draft_date = sqlc.arg(draft_date)
ORDER BY tt.task_id, tg.name_key, tg.id;

-- name: DeleteDraftItem :execrows
DELETE FROM plan_draft_items WHERE draft_date = ? AND task_id = ?;

-- name: CountPlacedDraftItems :one
SELECT COUNT(*) FROM plan_draft_items WHERE draft_date = ? AND placed = 1;

-- name: CountDraftItems :one
SELECT COUNT(*) FROM plan_draft_items WHERE draft_date = ?;

-- The drafts of past dates (the morning draft, P-25).
-- name: DeleteDraftsBefore :exec
DELETE FROM plan_draft_items WHERE draft_date < sqlc.arg(today);
