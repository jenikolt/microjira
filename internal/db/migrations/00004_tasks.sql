-- +goose Up
CREATE TABLE tasks (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id       INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  column_id        INTEGER NOT NULL REFERENCES columns(id),  -- no cascade: Column delete moves Tasks first
  position         INTEGER NOT NULL,
  title            TEXT    NOT NULL,
  description      TEXT    NOT NULL DEFAULT '',
  search_text      TEXT    NOT NULL DEFAULT '',
  deadline_date    TEXT,                -- local date, NULL = no Deadline
  deadline_time    TEXT,                -- local time, NULL = date-only; must be NULL when deadline_date is NULL
  deadline_at      INTEGER,             -- derived UTC ms: timed = that moment; date-only = 00:00 of the next local day
  deadline_set_at  INTEGER,             -- when the Deadline value last changed (Reminder rule P-16.2)
  estimate_minutes INTEGER CHECK (estimate_minutes IS NULL OR estimate_minutes BETWEEN 1 AND 59940),
  muted            INTEGER NOT NULL DEFAULT 0 CHECK (muted IN (0, 1)),
  checklist_total  INTEGER NOT NULL DEFAULT 0,  -- derived from description on every write
  checklist_done   INTEGER NOT NULL DEFAULT 0,
  completed_at     INTEGER,             -- non-NULL iff the Task is in a Final column
  archived_at      INTEGER,             -- non-NULL only if completed_at is non-NULL
  version          INTEGER NOT NULL DEFAULT 1, -- +1 when this Task changes: its own fields, its own moves, its Completed/Archived state,
                                               -- or the Description rewrite by deleteAttachment. NOT on position shifts caused by
                                               -- other Tasks, Time entry changes or uploads (api/openapi.yaml Task.version).
  created_at       INTEGER NOT NULL,
  updated_at       INTEGER NOT NULL,
  CHECK (deadline_time IS NULL OR deadline_date IS NOT NULL),
  CHECK (archived_at IS NULL OR completed_at IS NOT NULL)
);
CREATE INDEX tasks_column   ON tasks(column_id, position);
CREATE INDEX tasks_project  ON tasks(project_id);
CREATE INDEX tasks_deadline ON tasks(deadline_at) WHERE deadline_at IS NOT NULL AND completed_at IS NULL;
CREATE INDEX tasks_archived ON tasks(project_id, archived_at) WHERE archived_at IS NOT NULL;
