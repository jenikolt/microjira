-- +goose Up
CREATE TABLE reminder_log (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id      INTEGER,                 -- NULL for Digest and for the "missed" summary; no FK: rows outlive deleted Tasks
  kind         TEXT    NOT NULL CHECK (kind IN ('before','due','digest','missed')),
  dedupe_key   TEXT    NOT NULL UNIQUE, -- see below
  fire_at      INTEGER NOT NULL,        -- planned moment
  status       TEXT    NOT NULL CHECK (status IN ('sending','sent','skipped','failed')),
  attempts     INTEGER NOT NULL DEFAULT 0,
  message_id   INTEGER,                 -- Telegram message id, used to edit after a button press
  created_at   INTEGER NOT NULL,
  updated_at   INTEGER NOT NULL
);
