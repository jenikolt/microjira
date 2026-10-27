-- +goose Up
CREATE TABLE task_recurrences (
  task_id       INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
  kind          TEXT    NOT NULL CHECK (kind IN ('daily', 'weekdays', 'monthly', 'after_completion')),
  weekdays      INTEGER CHECK (weekdays IS NULL OR weekdays BETWEEN 1 AND 127),           -- «По дням недели»: bit 0 = Monday … bit 6 = Sunday
  interval_days INTEGER CHECK (interval_days IS NULL OR interval_days BETWEEN 1 AND 365), -- «Через N дней после выполнения»
  month_day     INTEGER CHECK (month_day IS NULL OR month_day BETWEEN 1 AND 31),         -- «Каждый месяц»: the day number every copy keeps; NULL until a Deadline gives it
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER NOT NULL,
  CHECK ((kind = 'weekdays') = (weekdays IS NOT NULL)),
  CHECK ((kind = 'after_completion') = (interval_days IS NOT NULL)),
  CHECK (month_day IS NULL OR kind = 'monthly')
);

-- When the Task made its one Recurrence copy (P-27); non-NULL = it never makes another.
ALTER TABLE tasks ADD COLUMN recurrence_copied_at INTEGER;
