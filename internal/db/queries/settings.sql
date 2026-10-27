-- name: GetSettings :one
SELECT * FROM settings WHERE id = 1;

-- name: InsertSettings :exec
INSERT INTO settings (id, instance_id, password_salt, updated_at)
VALUES (1, ?, ?, ?)
ON CONFLICT (id) DO NOTHING;

-- name: UpdatePasswordFingerprint :exec
UPDATE settings SET password_fingerprint = ?, updated_at = ? WHERE id = 1;

-- name: UpdateSettings :exec
UPDATE settings
SET time_zone = ?, public_url = ?, notifications_enabled = ?, digest_time = ?,
    reminder_lead_minutes = ?, quiet_enabled = ?, quiet_from = ?, quiet_to = ?,
    auto_archive_days = ?, day_capacity_minutes = ?, capture_column_id = ?,
    reminder_buttons_before = ?, reminder_buttons_due = ?, updated_at = ?
WHERE id = 1;

-- The local date of the last morning Plan draft check (P-25).
-- name: SetLastMorningDraftDate :exec
UPDATE settings SET last_morning_draft_date = ?, updated_at = ? WHERE id = 1;
