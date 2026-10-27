-- +goose Up
CREATE TABLE plan_draft_items (
  draft_date TEXT    NOT NULL, -- local date of the Plan draft (P-25); one draft per date
  task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  position   INTEGER NOT NULL, -- draft order; gaps after a removal are allowed
  placed     INTEGER NOT NULL CHECK (placed IN (0, 1)), -- 0 = larger than the whole Day capacity: listed, never accepted
  created_at INTEGER NOT NULL, -- when the draft was built
  PRIMARY KEY (draft_date, task_id)
);

-- Local date of the last morning Plan draft check at «Время дайджеста» (P-25); NULL = none yet.
ALTER TABLE settings ADD COLUMN last_morning_draft_date TEXT;
