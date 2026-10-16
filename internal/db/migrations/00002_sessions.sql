-- +goose Up
CREATE TABLE sessions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  token_hash   BLOB    NOT NULL UNIQUE,   -- SHA-256 of the 32-byte random token
  created_at   INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,          -- updated at most once per hour
  expires_at   INTEGER NOT NULL           -- last_seen_at + 30 days
);
