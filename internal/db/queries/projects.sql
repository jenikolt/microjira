-- name: ListProjects :many
SELECT * FROM projects ORDER BY position;

-- name: GetProject :one
SELECT * FROM projects WHERE id = ?;

-- name: GetProjectIDByNameKey :one
SELECT id FROM projects WHERE name_key = ?;

-- name: CountProjects :one
SELECT COUNT(*) FROM projects;

-- name: InsertProject :one
INSERT INTO projects (name, name_key, description, color, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateProject :one
UPDATE projects
SET name = ?, name_key = ?, description = ?, color = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: SetProjectPosition :exec
UPDATE projects SET position = ? WHERE id = ?;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id = ?;

-- name: ListOverdueCounts :many
SELECT project_id, COUNT(*) AS overdue_count
FROM tasks
WHERE completed_at IS NULL AND archived_at IS NULL AND deadline_at IS NOT NULL AND deadline_at <= ?
GROUP BY project_id;
