-- The Timesheet reads one ISO week of Time entries across every Project, or of
-- one Project (P-9). `from_date` and `to_date` are local dates, so the range is
-- a string comparison and needs no time zone math; `time_entries_date` serves
-- it. The order is the one `TimesheetDay.entries` requires: `work_date` first,
-- then oldest `created_at`, then lowest `id` (api/openapi.yaml).

-- name: ListTimesheetEntries :many
SELECT te.id, te.task_id, te.work_date, te.minutes, te.note,
       t.title AS task_title, t.archived_at AS task_archived_at,
       p.id AS project_id, p.name AS project_name, p.color AS project_color
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
JOIN projects AS p ON p.id = t.project_id
WHERE te.work_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date)
  AND (t.project_id = sqlc.narg(project_id) OR sqlc.narg(project_id) IS NULL)
ORDER BY te.work_date, te.created_at, te.id;
