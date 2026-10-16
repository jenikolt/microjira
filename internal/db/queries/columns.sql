-- name: InsertColumn :one
INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;
