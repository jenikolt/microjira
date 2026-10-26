-- +goose Up
-- Pool column (P-3): at most one per Project (columns_pool), never a Final column (CHECK).
ALTER TABLE columns ADD COLUMN is_pool INTEGER NOT NULL DEFAULT 0 CHECK (is_pool IN (0, 1) AND NOT (is_pool = 1 AND is_final = 1));
CREATE UNIQUE INDEX columns_pool ON columns(project_id) WHERE is_pool = 1;

-- Plan date (P-24): a local date; NULL = not planned. It never changes by itself.
ALTER TABLE tasks ADD COLUMN plan_date TEXT;
CREATE INDEX tasks_plan ON tasks(plan_date) WHERE plan_date IS NOT NULL;

-- «Время на задачи в день» (P-24): the Day capacity setting in minutes, 1 мин to 24 ч.
ALTER TABLE settings ADD COLUMN day_capacity_minutes INTEGER NOT NULL DEFAULT 240 CHECK (day_capacity_minutes BETWEEN 1 AND 1440);

CREATE TABLE day_rules (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  tag_id           INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- deleting the Tag deletes the rule (P-23)
  weekdays         INTEGER NOT NULL DEFAULT 0 CHECK (weekdays BETWEEN 0 AND 127), -- bit 0 = Monday … bit 6 = Sunday; 0 = none
  start_date       TEXT,    -- local date; NULL = no date range
  end_date         TEXT,    -- local date; NULL with a start_date = an open range
  capacity_minutes INTEGER CHECK (capacity_minutes IS NULL OR capacity_minutes BETWEEN 0 AND 1440), -- «Своё время на задачи»; NULL = the setting
  created_at       INTEGER NOT NULL,
  updated_at       INTEGER NOT NULL,
  CHECK (weekdays <> 0 OR start_date IS NOT NULL),
  CHECK (end_date IS NULL OR (start_date IS NOT NULL AND end_date >= start_date))
);
CREATE INDEX day_rules_tag ON day_rules(tag_id);
