-- +goose Up
CREATE TABLE attachments (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id      INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  file_name    TEXT    NOT NULL,          -- original name, sanitized for display only
  content_type TEXT    NOT NULL CHECK (content_type IN ('image/png','image/jpeg','image/gif','image/webp')),
  ext          TEXT    NOT NULL CHECK (ext IN ('png','jpg','gif','webp')),
  size_bytes   INTEGER NOT NULL,
  width        INTEGER NOT NULL,
  height       INTEGER NOT NULL,
  created_at   INTEGER NOT NULL
);
CREATE INDEX attachments_task ON attachments(task_id);
