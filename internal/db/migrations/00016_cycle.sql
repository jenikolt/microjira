-- +goose Up
-- The Cycle (P-29, ADR 0007). «Удалить все данные цикла» deletes every cycle_periods and plan_conflicts
-- row and resets these columns to their defaults.
ALTER TABLE settings ADD COLUMN cycle_enabled INTEGER NOT NULL DEFAULT 0 CHECK (cycle_enabled IN (0, 1));
ALTER TABLE settings ADD COLUMN cycle_usual_length_days INTEGER NOT NULL DEFAULT 28 CHECK (cycle_usual_length_days BETWEEN 15 AND 99);
ALTER TABLE settings ADD COLUMN cycle_usual_period_days INTEGER NOT NULL DEFAULT 5 CHECK (cycle_usual_period_days BETWEEN 1 AND 14);
ALTER TABLE settings ADD COLUMN cycle_period_tag_id INTEGER REFERENCES tags(id) ON DELETE SET NULL;
ALTER TABLE settings ADD COLUMN cycle_pre_tag_id INTEGER REFERENCES tags(id) ON DELETE SET NULL;
ALTER TABLE settings ADD COLUMN cycle_pre_days INTEGER CHECK (cycle_pre_days IS NULL OR cycle_pre_days BETWEEN 1 AND 14);

CREATE TABLE cycle_periods (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  start_date TEXT    NOT NULL UNIQUE, -- local date the period started
  end_date   TEXT,                    -- local date of its last day; NULL = not recorded
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE TABLE plan_conflicts (
  task_id    INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
  plan_date  TEXT    NOT NULL, -- the Plan date that stopped suiting the Task's Tags when the Cycle changed
  created_at INTEGER NOT NULL
);
