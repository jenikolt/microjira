-- The single row of telegram_link (P-16.1). Every write sets updated_at, and
-- every statement targets id = 1.

-- name: EnsureTelegramLink :exec
INSERT OR IGNORE INTO telegram_link (id, state, updated_at) VALUES (1, 'none', ?);

-- name: GetTelegramLink :one
SELECT * FROM telegram_link WHERE id = 1;

-- name: SetTelegramPending :exec
UPDATE telegram_link
SET state = 'pending', pending_code_hash = ?, pending_expires_at = ?, updated_at = ?
WHERE id = 1;

-- name: LinkTelegramChat :execrows
UPDATE telegram_link
SET chat_id = ?, user_id = ?, display_name = ?, linked_at = ?, state = 'linked',
    pending_code_hash = NULL, pending_expires_at = NULL, last_capture_message_id = NULL, updated_at = ?
WHERE id = 1
  AND state = 'pending'
  AND pending_code_hash = sqlc.arg(code_hash)
  AND pending_expires_at > sqlc.arg(now);

-- name: UnlinkTelegram :exec
UPDATE telegram_link
SET chat_id = NULL, user_id = NULL, display_name = NULL, linked_at = NULL,
    pending_code_hash = NULL, pending_expires_at = NULL, state = 'none', updated_at = ?
WHERE id = 1;

-- name: SetTelegramBlocked :execrows
UPDATE telegram_link
SET state = 'blocked', updated_at = ?
WHERE id = 1 AND chat_id = ? AND state <> 'pending';

-- name: SetTelegramUnblocked :execrows
UPDATE telegram_link
SET state = 'linked', updated_at = ?
WHERE id = 1 AND chat_id = ? AND state = 'blocked';

-- name: SetLastCaptureMessageID :exec
UPDATE telegram_link SET last_capture_message_id = ?, updated_at = ? WHERE id = 1;
