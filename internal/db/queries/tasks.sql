-- name: GetTaskView :one
SELECT t.id, t.project_id, t.column_id, t.position, t.title, t.description, t.deadline_date,
       t.deadline_time, t.deadline_at, t.estimate_minutes, t.muted, t.checklist_total,
       t.checklist_done, t.completed_at, t.archived_at, t.version, t.created_at, t.updated_at,
       t.importance, t.plan_date,
       p.name AS project_name, p.color AS project_color,
       c.name AS column_name, c.is_final AS column_is_final,
       CAST(EXISTS (SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1 AND f.final_kind = 'completion') AS INTEGER) AS has_final_column
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.id = ?;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = ?;

-- name: InsertTask :one
INSERT INTO tasks (project_id, column_id, position, title, search_text, completed_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: InsertCapturedTask :one
INSERT INTO tasks (project_id, column_id, position, title, description, search_text, checklist_total,
                   checklist_done, completed_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateTaskFields :exec
UPDATE tasks SET title = ?, description = ?, search_text = ?, deadline_date = ?, deadline_time = ?,
       deadline_at = ?, deadline_set_at = ?, estimate_minutes = ?, muted = ?, checklist_total = ?,
       checklist_done = ?, importance = ?, plan_date = ?, version = version + 1, updated_at = ?
WHERE id = ?;

-- name: ListTaskTagIDs :many
SELECT tt.tag_id, tg.default_importance
FROM task_tags AS tt JOIN tags AS tg ON tg.id = tt.tag_id
WHERE tt.task_id = ?
ORDER BY tg.name_key, tg.id;

-- name: DeleteTaskTags :exec
DELETE FROM task_tags WHERE task_id = ?;

-- name: InsertTaskTag :exec
INSERT INTO task_tags (task_id, tag_id) VALUES (?, ?);

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = ?;

-- name: ListColumnTaskIDs :many
SELECT id FROM tasks WHERE column_id = ? ORDER BY position;

-- name: SetTaskPosition :exec
UPDATE tasks SET position = ? WHERE id = ?;

-- name: GetLeftmostFinalColumn :one
SELECT * FROM columns WHERE project_id = ? AND is_final = 1 AND final_kind = 'completion' ORDER BY position LIMIT 1;

-- name: ListTaskDeadlines :many
SELECT id, deadline_date, deadline_time FROM tasks WHERE deadline_date IS NOT NULL;

-- name: SetTaskDeadlineAt :exec
UPDATE tasks SET deadline_at = ? WHERE id = ?;

-- name: InsertRecurrenceCopy :one
INSERT INTO tasks (project_id, column_id, position, title, description, search_text,
                   deadline_date, deadline_time, deadline_at, deadline_set_at, estimate_minutes, muted,
                   checklist_total, checklist_done, completed_at, importance, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: SetCopiedDescription :exec
UPDATE tasks SET description = ?, search_text = ?, checklist_total = ?, checklist_done = ? WHERE id = ?;
