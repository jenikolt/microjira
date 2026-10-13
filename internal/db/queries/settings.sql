-- name: GetSettings :one
SELECT * FROM settings WHERE id = 1;

-- name: InsertSettings :exec
INSERT INTO settings (id, instance_id, password_salt, updated_at)
VALUES (1, ?, ?, ?)
ON CONFLICT (id) DO NOTHING;
