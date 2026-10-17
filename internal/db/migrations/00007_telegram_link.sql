-- +goose Up
CREATE TABLE telegram_link (
  id                 INTEGER PRIMARY KEY CHECK (id = 1),
  chat_id            INTEGER,           -- NULL = not linked
  user_id            INTEGER,
  display_name       TEXT,              -- first name or @username for Settings
  state              TEXT    NOT NULL DEFAULT 'none'
                     CHECK (state IN ('none','pending','linked','blocked')),
  pending_code_hash  BLOB,              -- SHA-256 of the one-time code while pending
  pending_expires_at INTEGER,
  linked_at          INTEGER,
  updated_at         INTEGER NOT NULL
);
