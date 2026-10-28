-- name: UpdateCycleSettings :exec
UPDATE settings
SET cycle_enabled = ?, cycle_usual_length_days = ?, cycle_usual_period_days = ?,
    cycle_period_tag_id = ?, cycle_pre_tag_id = ?, cycle_pre_days = ?, updated_at = ?
WHERE id = 1;

-- The defaults of migration 00016; change both together (F-2).
-- name: ResetCycleSettings :exec
UPDATE settings
SET cycle_enabled = 0, cycle_usual_length_days = 28, cycle_usual_period_days = 5,
    cycle_period_tag_id = NULL, cycle_pre_tag_id = NULL, cycle_pre_days = NULL, updated_at = ?
WHERE id = 1;

-- Newest start first; the prediction sorts them itself.
-- name: ListCyclePeriods :many
SELECT * FROM cycle_periods ORDER BY start_date DESC;

-- name: GetCyclePeriod :one
SELECT * FROM cycle_periods WHERE id = ?;

-- name: GetCyclePeriodIDByStart :one
SELECT id FROM cycle_periods WHERE start_date = ?;

-- name: InsertCyclePeriod :one
INSERT INTO cycle_periods (start_date, end_date, created_at, updated_at)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: UpdateCyclePeriod :one
UPDATE cycle_periods
SET start_date = ?, end_date = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteCyclePeriod :execrows
DELETE FROM cycle_periods WHERE id = ?;

-- name: DeleteAllCyclePeriods :exec
DELETE FROM cycle_periods;

-- name: DeleteAllPlanConflicts :exec
DELETE FROM plan_conflicts;
