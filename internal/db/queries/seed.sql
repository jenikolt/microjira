-- name: SeedCountProjects :one
SELECT COUNT(*) FROM projects;

-- name: SeedGetTimeZone :one
SELECT time_zone FROM settings WHERE id = 1;

-- name: SeedUpdateSettings :exec
UPDATE settings
SET time_zone = ?, notifications_enabled = 1, digest_time = '09:00',
    reminder_lead_minutes = 60, quiet_enabled = 1, quiet_from = '23:00',
    quiet_to = '08:00', auto_archive_days = 7, day_capacity_minutes = 240, updated_at = ?
WHERE id = 1;

-- name: SeedInsertProject :one
INSERT INTO projects (name, name_key, description, color, position, created_at, updated_at)
VALUES (?, ?, '', ?, ?, ?, ?)
RETURNING id;

-- name: SeedInsertColumn :one
INSERT INTO columns (project_id, name, name_key, is_final, final_kind, is_pool, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: SeedInsertTask :one
INSERT INTO tasks (project_id, column_id, position, title, description, search_text,
                   deadline_date, deadline_time, deadline_at, deadline_set_at,
                   estimate_minutes, muted, completed_at, archived_at,
                   created_at, updated_at)
VALUES (?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: SeedSetTaskDescription :exec
UPDATE tasks SET description = ?, search_text = ?, checklist_total = ?, checklist_done = ?
WHERE id = ?;

-- name: SeedInsertTimeEntry :exec
INSERT INTO time_entries (task_id, work_date, minutes, note, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: SeedInsertAttachment :one
INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
VALUES (?, ?, 'image/png', 'png', ?, 1200, 800, ?)
RETURNING id;

-- name: SeedInsertTag :one
INSERT INTO tags (name, name_key, default_importance, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: SeedInsertTagIncompatibility :exec
INSERT INTO tag_incompatibilities (tag_id, incompatible_tag_id) VALUES (?, ?);

-- name: SeedInsertTaskTag :exec
INSERT INTO task_tags (task_id, tag_id) VALUES (?, ?);

-- name: SeedSetTaskImportance :exec
UPDATE tasks SET importance = ? WHERE id = ?;

-- name: SeedInsertDayRule :exec
INSERT INTO day_rules (tag_id, weekdays, start_date, end_date, capacity_minutes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: SeedSetTaskPlanDate :exec
UPDATE tasks SET plan_date = ? WHERE id = ?;

-- name: SeedInsertTaskRecurrence :exec
INSERT INTO task_recurrences (task_id, kind, weekdays, interval_days, month_day, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);
