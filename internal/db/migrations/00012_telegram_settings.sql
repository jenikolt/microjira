-- +goose Up
-- «Задачи из Telegram» (P-26.1): the Column quick capture writes to; NULL = the default, the Pool
-- column of the first Project, else its first Column. A deleted Column falls back to the default.
ALTER TABLE settings ADD COLUMN capture_column_id INTEGER REFERENCES columns(id) ON DELETE SET NULL;
-- «Кнопки в напоминаниях» (P-26.3): button ids in order, comma-separated, at most 6; '' = no buttons.
-- Ids: done, tomorrow, plus_hour, week, mute, plan_today, next_column, open. Defaults: the P-16.3 sets.
ALTER TABLE settings ADD COLUMN reminder_buttons_before TEXT NOT NULL DEFAULT 'done,open';
ALTER TABLE settings ADD COLUMN reminder_buttons_due TEXT NOT NULL DEFAULT 'done,tomorrow,open';
-- Quick capture (P-26.1): Telegram message_id of the last message of the Linked chat that became a Task; a message
-- with an id not above it is a redelivery and creates nothing. NULL = none yet; a new link clears it.
ALTER TABLE telegram_link ADD COLUMN last_capture_message_id INTEGER;
