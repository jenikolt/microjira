-- name: ListDayRules :many
SELECT * FROM day_rules ORDER BY id;

-- name: GetDayRule :one
SELECT * FROM day_rules WHERE id = ?;

-- name: InsertDayRule :one
INSERT INTO day_rules (tag_id, weekdays, start_date, end_date, capacity_minutes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateDayRule :one
UPDATE day_rules
SET tag_id = ?, weekdays = ?, start_date = ?, end_date = ?, capacity_minutes = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteDayRule :execrows
DELETE FROM day_rules WHERE id = ?;

-- name: GetTagDayRuleCount :one
SELECT CAST(COUNT(*) AS INTEGER) AS day_rule_count FROM day_rules WHERE tag_id = ?;
