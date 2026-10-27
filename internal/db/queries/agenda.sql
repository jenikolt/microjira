-- The Agenda reads every Task that can appear on `/` (P-6, P-8, P-13): a
-- Deadline is set, the Task is neither Completed nor Archived, and the Deadline
-- moment has passed or its date falls into the next seven local days. Muted
-- Tasks are included on purpose (P-8 has no exception). `now_ms` is the clock of
-- the Instance and `last_date` is today + 7 in the Owner time zone, so both are
-- computed by the caller; `deadline_date` is a local date and the two
-- comparisons against it are plain strings (A-9). The grouping and the order are
-- built in Go: SQLite `lower()` folds ASCII only and `project_name_key` is the
-- Go-lower-cased name of data-model.md.
-- name: ListAgendaCandidates :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.name_key AS project_name_key,
       p.color AS project_color, t.column_id, c.name AS column_name,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes, t.version,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       CAST((SELECT COUNT(*) FROM columns AS fc WHERE fc.project_id = t.project_id AND fc.is_final = 1 AND fc.final_kind = 'completion') AS INTEGER) AS final_column_count
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.deadline_date IS NOT NULL
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND (t.deadline_at <= sqlc.arg(now_ms) OR t.deadline_date <= sqlc.arg(last_date));
