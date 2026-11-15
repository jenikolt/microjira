-- name: ListAgentTokens :many
SELECT * FROM agent_tokens ORDER BY id;

-- name: CountAgentTokens :one
SELECT COUNT(*) FROM agent_tokens;

-- name: InsertAgentToken :one
INSERT INTO agent_tokens (name, name_key, token_hash, created_at, last_used_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: DeleteAgentToken :execrows
DELETE FROM agent_tokens WHERE id = ?;

-- name: DeleteAllAgentTokens :exec
DELETE FROM agent_tokens;

-- name: GetAgentTokenByHash :one
SELECT * FROM agent_tokens WHERE token_hash = ?;

-- name: TouchAgentToken :exec
UPDATE agent_tokens SET last_used_at = ?
WHERE id = ? AND (last_used_at IS NULL OR last_used_at <= ?);
