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

## Migration order

Each table is created by the first task that needs it (`docs/tasks/README.md`). Migrations are numbered `00001`, `00002`, … in merge order; a task that finds its number taken renumbers its own file before review.
