-- +goose Up
CREATE TABLE time_entries (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  work_date  TEXT    NOT NULL,           -- local date, <= today in the Owner time zone at write time
  minutes    INTEGER NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
  note       TEXT    NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX time_entries_task ON time_entries(task_id, work_date);
CREATE INDEX time_entries_date ON time_entries(work_date);
