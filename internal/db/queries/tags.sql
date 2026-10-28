-- name: ListTags :many
SELECT tg.id, tg.name, tg.name_key, tg.default_importance, tg.created_at, tg.updated_at,
       CAST((SELECT COUNT(*) FROM task_tags WHERE tag_id = tg.id) AS INTEGER) AS task_count,
       CAST((SELECT COUNT(*) FROM day_rules WHERE tag_id = tg.id) AS INTEGER) AS day_rule_count,
       CAST(EXISTS (SELECT 1 FROM settings AS s WHERE s.id = 1 AND (s.cycle_period_tag_id = tg.id OR s.cycle_pre_tag_id = tg.id)) AS INTEGER) AS used_by_cycle
FROM tags AS tg
ORDER BY tg.name_key, tg.id;

-- name: GetTagTaskCount :one
SELECT CAST(COUNT(*) AS INTEGER) AS task_count FROM task_tags WHERE tag_id = ?;

-- The Cycle mapping uses the Tag (P-23, P-29), whatever the switch.
-- name: GetTagUsedByCycle :one
SELECT CAST(EXISTS (
  SELECT 1 FROM settings AS s JOIN tags AS tg ON s.cycle_period_tag_id = tg.id OR s.cycle_pre_tag_id = tg.id
  WHERE s.id = 1 AND tg.id = ?
) AS INTEGER) AS used_by_cycle;

-- name: ListTagIncompatibilities :many
SELECT ti.tag_id, ti.incompatible_tag_id
FROM tag_incompatibilities AS ti
JOIN tags AS other ON other.id = ti.incompatible_tag_id
ORDER BY ti.tag_id, other.name_key, other.id;

-- name: ListTagIncompatibleIDs :many
SELECT ti.incompatible_tag_id
FROM tag_incompatibilities AS ti
JOIN tags AS other ON other.id = ti.incompatible_tag_id
WHERE ti.tag_id = ?
ORDER BY other.name_key, other.id;

-- name: GetTag :one
SELECT * FROM tags WHERE id = ?;

-- name: GetTagIDByNameKey :one
SELECT id FROM tags WHERE name_key = ?;

-- name: InsertTag :one
INSERT INTO tags (name, name_key, default_importance, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateTag :one
UPDATE tags
SET name = ?, name_key = ?, default_importance = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = ?;

-- name: DeleteTagIncompatibilities :exec
DELETE FROM tag_incompatibilities WHERE tag_id = ?;

-- name: InsertTagIncompatibility :exec
INSERT INTO tag_incompatibilities (tag_id, incompatible_tag_id) VALUES (?, ?);

-- name: ListTagIDs :many
SELECT id FROM tags WHERE id IN (sqlc.slice(ids));
