# Data model (SQLite)

Source of truth for the database schema. Each migration task copies the DDL of its tables from here verbatim into a new goose migration (`internal/db/migrations/NNNNN_<slug>.sql`). Behavior rules: `docs/spec/product.md`. Conventions: `docs/spec/architecture.md` A-6.

## Conventions

- Primary keys: `INTEGER PRIMARY KEY AUTOINCREMENT`. Ids are never reused after a delete (Bot buttons carry ids).
- Timestamps: `INTEGER` Unix milliseconds, UTC. Column names end with `_at`.
- Local dates: `TEXT` `YYYY-MM-DD`. Local times: `TEXT` `HH:MM` (24 h).
- Booleans: `INTEGER NOT NULL` with `CHECK (x IN (0, 1))`.
- Foreign keys: `ON DELETE CASCADE` unless stated. `PRAGMA foreign_keys = ON` on every connection.
- Text lengths are validated in Go in Unicode code points after trimming; SQL has no length checks.
- `name_key` columns hold the Go-normalized form of a name for case-insensitive uniqueness: `strings.ToLower(strings.TrimSpace(name))`. SQLite `lower()` folds ASCII only, so never use it for this.
- `search_text` holds the Go-normalized search form: lower-case, `ё` → `е`, of `title + "\n" + description`. It is updated on every write of either field.
- Positions are dense integers `0..n-1` inside their scope (Projects: global; Columns: per Project; Tasks: per Column, Archived Tasks included). Every move rewrites the positions of the affected scopes in one transaction.

## Tables

### settings (single row)

```sql
CREATE TABLE settings (
  id                    INTEGER PRIMARY KEY CHECK (id = 1),
  instance_id           TEXT    NOT NULL,             -- 8 lower-case hex chars, random at first start; cookie name suffix
  time_zone             TEXT,                         -- IANA name; NULL until the first login sets it
  public_url            TEXT,                         -- e.g. http://192.168.1.10:8080; NULL until the first login sets it
  notifications_enabled INTEGER NOT NULL DEFAULT 1 CHECK (notifications_enabled IN (0, 1)),
  digest_time           TEXT    NOT NULL DEFAULT '09:00',
  reminder_lead_minutes INTEGER NOT NULL DEFAULT 60 CHECK (reminder_lead_minutes IN (0, 15, 60, 180, 1440)), -- 0 = «Нет»
  quiet_enabled         INTEGER NOT NULL DEFAULT 1 CHECK (quiet_enabled IN (0, 1)),
  quiet_from            TEXT    NOT NULL DEFAULT '23:00',
  quiet_to              TEXT    NOT NULL DEFAULT '08:00',
  password_fingerprint  TEXT,                         -- argon2id(password, instance salt), base64; change => all sessions deleted
  password_salt         BLOB    NOT NULL,             -- 16 random bytes, set at first start
  last_digest_date      TEXT,                         -- local date of the last sent Digest
  last_backup_at        INTEGER,
  updated_at            INTEGER NOT NULL
);
```

The first start inserts the row with a random `instance_id` and `password_salt`.

### sessions

```sql
CREATE TABLE sessions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  token_hash   BLOB    NOT NULL UNIQUE,   -- SHA-256 of the 32-byte random token
  created_at   INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,          -- updated at most once per hour
  expires_at   INTEGER NOT NULL           -- last_seen_at + 30 days
);
```

### projects

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT    NOT NULL,
  name_key    TEXT    NOT NULL UNIQUE,
  description TEXT    NOT NULL DEFAULT '',
  color       TEXT    NOT NULL DEFAULT 'blue'
              CHECK (color IN ('blue','cyan','teal','green','yellow','orange','red','grape')),
  position    INTEGER NOT NULL,
  created_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL
);
```

### columns

```sql
CREATE TABLE columns (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name       TEXT    NOT NULL,
  name_key   TEXT    NOT NULL,
  is_final   INTEGER NOT NULL DEFAULT 0 CHECK (is_final IN (0, 1)),
  position   INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE (project_id, name_key)
);
CREATE INDEX columns_project ON columns(project_id, position);
```

### tasks

```sql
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
```

`deadline_at` is recomputed for every Task when `settings.time_zone` changes (same transaction).

### time_entries

```sql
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
```

### attachments

```sql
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
```

File path: `<data dir>/attachments/<task_id>/<id>.<ext>`. Rows are deleted by cascade; files are deleted by the application after the transaction commits, and a startup sweep removes files without rows.

### telegram_link (single row)

```sql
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
```

Token health («Бот не настроен», «Токен недействителен») is runtime state in memory, not stored.

### reminder_log

```sql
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
```

`dedupe_key` formats:

- before: `before:<taskId>:<deadline_at>:<lead minutes>`
- due: `due:<taskId>:<deadline_at>`
- digest: `digest:<local date>`
- missed: `missed:<startup unix ms>`

A row is inserted with status `sending` before the send call (at-most-once). A changed Deadline gives a new key, so Reminders re-arm.

### backups

No table. Automatic copies live in `<data dir>/backups/` as `microjira-YYYYMMDD-HHMM.db`; pre-migration copies as `pre-migrate-<from>-<to>-YYYYMMDD-HHMM.db`. `settings.last_backup_at` records the last automatic copy.

## Planned changes (phases A–D)

The schema of the planned phases A–D (product.md P-1). The v1 tables above do not change. Each phase that changes the schema adds one migration. The phase's first server task creates it, and the numbers follow the phase order ("Migration order"). Phase R has no migration.

Rules for these migrations:

- The SQL block of each subsection is byte-identical to its migration file below the `-- +goose Up` line. Oracle: `diff`, as task 011 did for the v1 tables.
- Each migration subsection says "Status: planned (task NNN Part X)". The task that writes the migration replaces it with "Status: built (task NNN)". The two summary subsections at the end hold rows of several migrations; task 061 marks them built with the last one.
- Physical column order: the v1 columns, then the added columns in migration order. `SELECT *` and the sqlc structs follow it.
- `ALTER TABLE … ADD COLUMN … NOT NULL` has a non-NULL `DEFAULT`. A `REFERENCES` column defaults to NULL.
- A column CHECK may name columns added earlier; SQLite checks it against the existing rows. A cross-column CHECK that needs columns of one ALTER goes into a new table instead.
- Never rebuild `tasks`, `columns`, `projects` or `settings`. Foreign keys are on inside goose's transaction, so a `DROP TABLE` would cascade.
- A comment stands on its own line above its ALTER.

Planned conventions:

- Link tables (`task_tags`, `tag_incompatibilities`) have no timestamps: they are relations, not records.
- An ordered list of enum ids in the single `settings` row is a comma-separated `TEXT`, validated in Go (`reminder_buttons_*`).
- `plan_draft_items.position` may have gaps: a removal leaves one, and the positions are never rewritten.

`version` and `updated_at` of a Task for the new fields (the `tasks.version` rule above):

- A change of Tags, Importance, Plan date or Recurrence through `updateTask` is a change of the Task's own fields: `version` + 1 and `updated_at` = now, once per request. The `task_tags` and `task_recurrences` rows are rewritten in the same transaction. Only Title and Description are guarded by `version` (A-7).
- A single-purpose write bumps once: the Plan date write (`planTasks`, a Plan draft accept, the Bot «В план на сегодня»), a Bot action, auto-archive. A Bot action that edits fields writes through `UpdateTaskFields` and copies every other field from the row.
- No bump: a Tag delete (the Tag leaves every Task), setting `recurrence_copied_at` (it rides with the completion move), the `month_day` capture, Conflict rows, Plan draft rows.
- So `tasks.updated_at` stays "the last change of the Task" of P-13 (phase A).

### 00009 auto_archive (phase A)

Status: built (task 051). File: `internal/db/migrations/00009_auto_archive.sql`.

```sql
-- «Архивировать выполненные задачи» (P-13): days without a change; 0 = «Никогда».
ALTER TABLE settings ADD COLUMN auto_archive_days INTEGER NOT NULL DEFAULT 7 CHECK (auto_archive_days IN (0, 3, 7, 14, 30));
-- Local date of the last auto-archive check; NULL = no check yet (the first check only records the date).
ALTER TABLE settings ADD COLUMN last_auto_archive_date TEXT;
```

### 00010 tags (phase B)

Status: built (task 052). File: `internal/db/migrations/00010_tags.sql`.

```sql
CREATE TABLE tags (
  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
  name               TEXT    NOT NULL,
  name_key           TEXT    NOT NULL UNIQUE,
  default_importance TEXT    CHECK (default_importance IS NULL OR default_importance IN ('low', 'normal', 'high')), -- NULL = none
  created_at         INTEGER NOT NULL,
  updated_at         INTEGER NOT NULL
);

CREATE TABLE tag_incompatibilities (
  tag_id              INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- the Tag of a date
  incompatible_tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- a Task with this Tag does not suit such a date
  PRIMARY KEY (tag_id, incompatible_tag_id),
  CHECK (incompatible_tag_id <> tag_id)
);
CREATE INDEX tag_incompatibilities_incompatible ON tag_incompatibilities(incompatible_tag_id);

CREATE TABLE task_tags (
  task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (task_id, tag_id)
);
CREATE INDEX task_tags_tag ON task_tags(tag_id);

-- The Task's own Importance (P-23); NULL = «По тегам», inherited from its Tags.
ALTER TABLE tasks ADD COLUMN importance TEXT CHECK (importance IS NULL OR importance IN ('low', 'normal', 'high'));
```

### 00011 day_plan (phase C1)

Status: built (task 053). File: `internal/db/migrations/00011_day_plan.sql`.

```sql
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
```

The Pool CHECK sits on the added column and names `is_final`; together with `columns_pool` it gives both P-3 guarantees in the database. Weekday bitmask: bit (n − 1) for ISO weekday n (Monday = bit 0 = 1, Sunday = bit 6 = 64; Mon–Fri = 31, Sat–Sun = 96).

### 00012 telegram_settings (phase T)

Status: built (task 055). File: `internal/db/migrations/00012_telegram_settings.sql`.

```sql
-- «Задачи из Telegram» (P-26.1): the Column quick capture writes to; NULL = the default, the Pool
-- column of the first Project, else its first Column. A deleted Column falls back to the default.
ALTER TABLE settings ADD COLUMN capture_column_id INTEGER REFERENCES columns(id) ON DELETE SET NULL;
-- «Кнопки в напоминаниях» (P-26.3): button ids in order, comma-separated, at most 6; '' = no buttons.
-- Ids: done, tomorrow, plus_hour, week, mute, plan_today, next_column, open. Defaults: the P-16.3 sets.
ALTER TABLE settings ADD COLUMN reminder_buttons_before TEXT NOT NULL DEFAULT 'done,open';
ALTER TABLE settings ADD COLUMN reminder_buttons_due TEXT NOT NULL DEFAULT 'done,tomorrow,open';
-- Quick capture (P-26.1): Telegram message_id of the last message of the Linked chat that became a Task; a message
-- with an id not above it is a redelivery and creates nothing. NULL = none yet; a new link clears it.
ALTER TABLE telegram_link ADD COLUMN last_capture_message_id INTEGER;
```

The `telegram_link` column is created with the other phase T columns, so phase T has one migration. Task 056 Part A is its first user (`SetLastCaptureMessageID`; the link write of task 024 clears it).

### 00013 recurrence (phase P)

Status: built (task 057). File: `internal/db/migrations/00013_recurrence.sql`.

```sql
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
```

The Recurrence lives in a 1:1 side table because its cross-column CHECKs need one CREATE TABLE (rules above). The marker lives on `tasks` because "one copy per Task, ever" (P-27) must survive clearing and setting the Recurrence again.

The `interval_days` range 1–365 is F-1 (a), settled by the Owner (`docs/spec/api-planned.md`, "Open decisions").

### 00014 plan_drafts (phase C2)

Status: built (task 058). File: `internal/db/migrations/00014_plan_drafts.sql`.

```sql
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
```

A draft exists for a date while it has at least one row. The accept or remove that takes out the last `placed = 1` row deletes every row of that date. A draft built by the Owner with only `placed = 0` rows lives until it is rebuilt, its date passes, or its last row is removed (F-12 (a), settled: `docs/spec/api-planned.md`, "Open decisions"). The morning build inserts no rows when it places no Task.

### 00015 final_kind (phase E)

Status: built (task 059). File: `internal/db/migrations/00015_final_kind.sql`.

```sql
-- The kind of a Final column (P-6): 'cancellation' only on a Final column; every other Column keeps 'completion'.
ALTER TABLE columns ADD COLUMN final_kind TEXT NOT NULL DEFAULT 'completion' CHECK (final_kind IN ('completion', 'cancellation') AND (final_kind = 'completion' OR is_final = 1));
```

`UpdateColumn` writes `is_final` and `final_kind` in one statement: clearing the Final flag of a cancellation column also sets `final_kind = 'completion'`, and the CHECK passes. A Column that is not Final always holds `completion`, so a Column that becomes Final gets the kind completion (P-6).

### 00016 cycle (phase D)

Status: built (task 061). File: `internal/db/migrations/00016_cycle.sql`.

```sql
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
```

No CHECK ties `cycle_pre_tag_id` to `cycle_pre_days`: a Tag delete sets the Tag NULL and must not fail on such a CHECK. The pre mapping is active only when both are set.

The defaults 28 / 5 and the ranges 15–99, 1–14, 1–14 are F-2 (a); what «Удалить все данные цикла» deletes (the comment at the top of the block) is F-4 (a); the Owner settled both (`docs/spec/api-planned.md`, "Open decisions").

### ON DELETE (planned)

Status: built (task 061).

| Deleted | Effect |
|---|---|
| Tag | `task_tags` rows (CASCADE: the Tag leaves every Task, Archived ones too, no `version` bump), `tag_incompatibilities` rows on both sides (CASCADE), `day_rules` that give it (CASCADE), `settings.cycle_period_tag_id` / `cycle_pre_tag_id` (SET NULL) — P-23 delete rule complete |
| Task | `task_tags`, `task_recurrences`, `plan_draft_items`, `plan_conflicts` (CASCADE), besides the v1 Time entries and Attachments |
| Column | `settings.capture_column_id` (SET NULL → the default target, P-26.1); its Tasks move first (v1 rule) |
| Project | cascades Columns and Tasks, hence everything above |
| Recurrence cleared | the `task_recurrences` row; `recurrence_copied_at` stays |

### Stored versus derived (planned)

Status: built (task 061).

| Stored | Derived on read (never stored) |
|---|---|
| Tags, incompatibilities, Task Tags, Task Importance | effective Importance (P-23) |
| Pool flag, Plan date, Day rules, Day capacity setting | date Tags, Day capacity of a date, binding set, suitability, warnings |
| — | Slack (P-23, ADR 0006: never stored), capacity totals, `workMinutes`, Overdue |
| Plan draft items: order and `placed`, per date (P-25 "one draft per date") | reason chips and Slack shown in the draft (recomputed; placement stays frozen) |
| Recurrence rule, `month_day`, `recurrence_copied_at` | next Deadline (computed at completion) |
| Final column kind | Statistics (aggregated per request) |
| Cycle settings and periods | prediction, band, Cycle date Tags |
| Conflicts (`plan_conflicts`): cause and Owner-driven end need storage | `suggestedDate`, `cancelColumnId`, which Conflicts have ended (evaluated on read and in writes) |
| markers `last_auto_archive_date`, `last_morning_draft_date`, `telegram_link.last_capture_message_id` | — |

## Planned changes (phase M)

Agent access (product.md P-30, ADR 0009) adds one table. The migration rules of "Planned changes (phases A–D)" apply.

### 00017 agent_tokens (phase M)

Status: planned (task 081 Part A). File: `internal/db/migrations/00017_agent_tokens.sql`.

```sql
CREATE TABLE agent_tokens (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  name         TEXT    NOT NULL,          -- 1–100 characters (P-30)
  name_key     TEXT    NOT NULL UNIQUE,   -- Go-normalized name (Conventions)
  token_hash   BLOB    NOT NULL UNIQUE,   -- SHA-256 of the 32 random bytes of the token
  created_at   INTEGER NOT NULL,
  last_used_at INTEGER                    -- NULL until the first /mcp request; updated at most once per minute
);
```

- The token value is never stored: only `token_hash`, as for `sessions` (A-8).
- Revoke deletes the row. A password change (the fingerprint check at start, A-8) deletes every row in the same transaction that deletes the sessions.
- At most 20 rows, checked in Go inside the insert transaction.
- No foreign key: an Agent's writes carry no author (P-30).

## Migration order

Each table is created by the first task that needs it (`docs/tasks/README.md`). Migrations are numbered `00001`, `00002`, … in merge order; a task that finds its number taken renumbers its own file before review.

Planned migrations (phases A–D and M, "Planned changes"):

| # | File | Phase | Task Part | Adds |
|---|---|---|---|---|
| 00009 | `00009_auto_archive.sql` | A | 051 Part A | `settings.auto_archive_days`, `settings.last_auto_archive_date` |
| 00010 | `00010_tags.sql` | B | 052 Part A | `tags`, `tag_incompatibilities`, `task_tags`, `tasks.importance` |
| 00011 | `00011_day_plan.sql` | C1 | 053 Part A | `columns.is_pool` + `columns_pool`, `tasks.plan_date` + `tasks_plan`, `settings.day_capacity_minutes`, `day_rules` |
| 00012 | `00012_telegram_settings.sql` | T | 055 Part A | `settings.capture_column_id`, `settings.reminder_buttons_before`, `settings.reminder_buttons_due`, `telegram_link.last_capture_message_id` (used from 056 Part A) |
| 00013 | `00013_recurrence.sql` | P | 057 Part A | `task_recurrences`, `tasks.recurrence_copied_at` |
| 00014 | `00014_plan_drafts.sql` | C2 | 058 Part B | `plan_draft_items`, `settings.last_morning_draft_date` |
| 00015 | `00015_final_kind.sql` | E | 059 Part A | `columns.final_kind` |
| 00016 | `00016_cycle.sql` | D | 061 Part B | `settings.cycle_*` (6 columns), `cycle_periods`, `plan_conflicts` |
| 00017 | `00017_agent_tokens.sql` | M | 081 Part A | `agent_tokens` |

The server tasks of the phases chain through their dependencies in this order, so each migration gets the number listed here.
