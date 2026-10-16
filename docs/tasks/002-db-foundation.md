# 002 — Database foundation

## Context

Every later feature stores its data in one SQLite file in the data directory (A-5, A-6). A-6 fixes the startup sequence: writable check, an exclusive `.lock`, open with the WAL pragmas, a downgrade guard, a pre-migration copy, goose migrations, then the single `settings` row that later tasks read (instance id for the cookie name, password salt). Task 001 provides `internal/config` (`config.Load`, the `DataDir` field from `MICROJIRA_DATA_DIR`), `internal/clock` (`Clock`, `Real`, `Fake`, `NewFake`), `internal/app/app.go` (`Serve(ctx, cfg, logger, version)`, `serveOn`, `NewServer`), `internal/app/handler.go` (`HandlerDeps`, `NewHandler`, `healthz` returning 200 `{"status":"ok","version":"…"}`, `apiNotFound`, `writeProblem`), `internal/app/middleware.go` (request id + access log), `cmd/microjira/main.go` (`runServe` logs `server failed` once and exits 1 when `Serve` returns an error), the `sqlc` tool in `go.mod`, and `Taskfile.yml` (`setup`, `lint`, `test`, `test:go:one`, `build`, `verify`). This task adds the `internal/db` package, migration `00001_settings`, `sqlc.yaml` with the first queries, the Taskfile `gen` task (sqlc only), and wires the database into `serve` and `/healthz`. Later tasks add: 006 oapi-codegen, orval and `gen:check` to the Taskfile; 007 the password fingerprint check (A-8) and migration `00002_sessions`; 009 `UpdateSettings`; 017 the Attachment sweep and the data-dir `os.Root`; 027 the daily backup and the `backup` CLI; 028 the `seed` CLI.

## Goal

`serve` starts only on a writable, unlocked data directory with a database migrated to the newest embedded version and one `settings` row, and `/healthz` reports database health.

## Dependencies

- 001 is `done`. Assumed facts:
  - `config.Load(os.Getenv)` returns `config.Config` with the data directory in `DataDir` (A-5 default `./data`).
  - `clock.Clock` has `Now() time.Time`; callers pass `clock.Real{}` or `clock.NewFake(t)` (`*clock.Fake` with `Set`, `Advance`; A-9).
  - `internal/app/handler.go`: `type HandlerDeps struct { Config config.Config; Clock clock.Clock; Logger *slog.Logger; Version string }`, `func NewHandler(d HandlerDeps) http.Handler`, the `healthz` handler, `writeProblem(w, status, code)` (Problem with `type` `about:blank`, `title` = `http.StatusText(status)`, `status`, `code`).
  - `internal/app/app.go`: `Serve(ctx, cfg, logger, version) error` calls `net.Listen`, builds `NewHandler(HandlerDeps{Config: cfg, Clock: clock.Real{}, Logger: logger, Version: version})`, then `serveOn(ctx, srv, ln, logger)` (graceful shutdown ≤ 8 s).
  - `cmd/microjira/main.go`: `runServe` logs `server failed` with `error=<err>` once and returns 1 when `Serve` returns an error (A-5 one clear log line).
  - Tests: `internal/app/handler_test.go` builds the handler through `newTestHandler(t) http.Handler`; `cmd/microjira/main_test.go` `TestRunServe` first sets every `MICROJIRA_*` variable to `""`.
  - `go tool sqlc` runs sqlc v1.31.1 (declared with `go get -tool` in 001).

## In scope

- `internal/db`: `Open` (A-6 DSN, `SetMaxOpenConns(4)`, no lock, no migrations) and the startup function `OpenDataDir` (writable check → `.lock` → network-filesystem warning → open → downgrade guard → pre-migrate copy (keep 3) → migrate → ensure the settings row), returning a `*Handle` whose `Close` closes the DB and releases the lock.
- Exclusive lock on `<data dir>/.lock`: `flock` on unix, `LockFileEx` on Windows, through `golang.org/x/sys`.
- Best-effort NFS/CIFS warning on Linux (parsed from `/proc/self/mountinfo`; no build tags).
- goose v3 Provider with embedded SQL migrations; migration `internal/db/migrations/00001_settings.sql`.
- `sqlc.yaml`; `internal/db/queries/settings.sql` with `GetSettings` and `InsertSettings`; generated `internal/db/store`.
- Taskfile task `gen` running only `go tool sqlc generate`.
- `internal/app`: `Serve` calls `OpenDataDir` before `net.Listen` and closes the handle after shutdown; `HandlerDeps` gets `DB *sql.DB`; `/healthz` runs `SELECT 1` → 200 as before or 503 Problem.
- `cmd/microjira` tests run `serve` on a temp data dir and prove the lock (a second process exits 1).
- Tests for all of the above.

## Out of scope

- Password fingerprint check and the `sessions` table (007).
- Any other table or query (010 and later); the hand-written `internal/db/store/store.go` (020 creates it).
- oapi-codegen, orval and `gen:check` in the Taskfile; `verify` keeps 001's steps (006 adds `gen:check`).
- The data-dir `os.Root` and the Attachment startup sweep (017).
- Daily backups, `backup --out` and their rotation (027); `seed` (028).
- Background loops (007, 025, 027); Telegram (024).
- Dockerfile, compose `user:` example and README update text (029); 002 only prints the hint in the error.

## Files

| Path | Create or modify | Purpose |
|---|---|---|
| `internal/db/db.go` | create | `DSN`, `Open`, `Handle`, `(*Handle).Close` |
| `internal/db/startup.go` | create | `OpenDataDir`, `openDataDir`, error values, writable check, `networkFS` (reads `/proc/self/mountinfo`), ensure settings row |
| `internal/db/migrate.go` | create | embedded migrations, goose Provider, downgrade guard, pre-migrate copy and keep-3 rotation |
| `internal/db/lock_unix.go` | create | `//go:build unix`: `lockFile` / `unlockFile` with `unix.Flock` |
| `internal/db/lock_windows.go` | create | `//go:build windows`: `lockFile` / `unlockFile` with `windows.LockFileEx` / `UnlockFileEx` |
| `internal/db/migrations/00001_settings.sql` | create | goose annotation + settings DDL verbatim |
| `internal/db/queries/settings.sql` | create | `GetSettings`, `InsertSettings` |
| `internal/db/startup_test.go` | create | startup, lock, guard, snapshot, settings tests |
| `sqlc.yaml` | create | sqlc config (engine sqlite) |
| `Taskfile.yml` | modify | add `gen` (sqlc only) |
| `internal/app/app.go` | modify | `Serve`: `OpenDataDir` before `net.Listen`, `DB: h.DB` in `HandlerDeps`, `Close` after `serveOn` returns |
| `internal/app/handler.go` | modify | `HandlerDeps.DB *sql.DB`; `healthz`: `SELECT 1` → 200 or 503 Problem |
| `internal/app/handler_test.go` | modify | helper `newTestDB(t) *db.Handle`; `newTestHandler` passes `DB: newTestDB(t).DB` |
| `internal/app/healthz_db_test.go` | create | `TestHealthzDatabase` |
| `cmd/microjira/main_test.go` | modify | `TestRunServe` sets `MICROJIRA_DATA_DIR` to `t.TempDir()` and checks the lock is released; new `TestRunServeLocked` |
| `go.mod`, `go.sum` | modify | modernc.org/sqlite v1.60.1, goose v3.29.0 (golang.org/x/sys comes in through them) |

Generated (do not edit): `internal/db/store/db.go`, `internal/db/store/models.go`, `internal/db/store/settings.sql.go` (sqlc).

Hand-written files: 15 (plus `go.mod`/`go.sum`), about 720 lines: over one commit budget, so the task has two Parts (see Parts).

## Contracts

### API

No `api/openapi.yaml` operation. `GET /healthz` is outside the contract (`api/openapi.yaml` says so) and follows A-17:

- Run `SELECT 1` through the `*sql.DB` with a 2 s context timeout (`context.WithTimeout(r.Context(), 2*time.Second)`, `QueryRowContext(ctx, "SELECT 1").Scan(&n)`).
- Success: unchanged 001 answer, 200 `{"status":"ok","version":"<version>"}`.
- Failure (any error, including a closed DB): log one `d.Logger.Warn("healthz: database check failed", "err", err)` (the `HandlerDeps.Logger`, never the package-level `slog`) and answer `writeProblem(w, http.StatusServiceUnavailable, "internal")`: 503, `Content-Type: application/problem+json`, body exactly `{"type":"about:blank","title":"Service Unavailable","status":503,"code":"internal"}` (A-7 error format; `internal` is the A-7 code for a server-side failure).
- `GET /healthz` stays public (A-8); 001's `healthcheck` subcommand already exits 1 on any non-200.

### Database

`internal/db/migrations/00001_settings.sql` — the goose annotation, then the DDL copied verbatim from docs/spec/data-model.md "settings" (no Down section; A-6 forward-only):

```sql
-- +goose Up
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

`sqlc.yaml` (repo root, exactly):

```yaml
version: "2"
sql:
  - engine: sqlite
    schema: internal/db/migrations
    queries: internal/db/queries
    gen:
      go:
        package: store
        out: internal/db/store
```

`internal/db/queries/settings.sql` (checked with sqlc v1.31.1; it generates `store.Setting` with `InstanceID string`, `TimeZone`/`PublicUrl`/`PasswordFingerprint`/`LastDigestDate sql.NullString`, `PasswordSalt []byte`, `LastBackupAt sql.NullInt64`, the other columns `int64` or `string`):

```sql
-- name: GetSettings :one
SELECT * FROM settings WHERE id = 1;

-- name: InsertSettings :exec
INSERT INTO settings (id, instance_id, password_salt, updated_at)
VALUES (1, ?, ?, ?)
ON CONFLICT (id) DO NOTHING;
```

| Query | Kind | Does |
|---|---|---|
| `GetSettings` | `:one` | the single row; `sql.ErrNoRows` before it exists |
| `InsertSettings` | `:exec` | inserts row 1 with `InstanceID`, `PasswordSalt`, `UpdatedAt` (`store.InsertSettingsParams`); other columns take their DDL defaults; does nothing when row 1 exists |

### Go API of `internal/db` (later tasks call these names)

```go
const FileName = "microjira.db"

var (
	ErrDataDirNotWritable = errors.New("data directory is not writable")
	ErrLocked             = errors.New("data directory is locked by another microjira process")
	ErrDatabaseNewer      = errors.New("database is newer than this binary")
)

// DSN: path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)&_txlock=immediate"
func DSN(path string) string
// Open: sql.Open("sqlite", DSN(path)), SetMaxOpenConns(4), Ping (close and return the error on failure);
// no lock, no migrations, no existence check (027 uses it).
func Open(path string) (*sql.DB, error)

type Handle struct {
	DB *sql.DB
	// unexported: lock file, sync.Once, close error
}
// Close: DB.Close, then unlockFile + lock file Close; errors.Join; a second call returns the first result.
func (h *Handle) Close() error

// OpenDataDir: the A-6 startup sequence up to "ensure the settings row" (serve, 006 harness, 027, 028).
func OpenDataDir(ctx context.Context, dataDir string, clk clock.Clock, logger *slog.Logger) (*Handle, error)
```

`OpenDataDir` calls the unexported `openDataDir(ctx, dataDir, clk, logger, migrations fs.FS)` with the embedded migrations; tests pass a `testing/fstest.MapFS`. Order inside `openDataDir`, each step exactly once:

1. `abs, err := filepath.Abs(dataDir)`.
2. Writable check: `os.MkdirAll(abs, 0o700)`, then `os.CreateTemp(abs, ".write-check-*")`, close and remove it. Any error → `fmt.Errorf("%w: %s (process uid %d): give this uid write access to the directory, or set user: in compose.yaml to the owner of the directory, for example user: \"1026:100\": %v", ErrDataDirNotWritable, abs, os.Getuid(), err)`.
3. Lock: `os.OpenFile(filepath.Join(abs, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)`, then `lockFile(f)`. `errLockHeld` → close `f`, return `fmt.Errorf("%w: %s", ErrLocked, lockPath)`. Any other `OpenFile` or `lockFile` error (for example `ENOLCK` on some NAS filesystems) → close `f` if open, return `fmt.Errorf("lock %s: %w", lockPath, err)`. The file is never deleted.
4. Network filesystem: `if fsType, ok := networkFS(abs); ok { logger.Warn("data directory is on a network filesystem; SQLite needs a local disk", "dir", abs, "fs", fsType) }`.
5. `Open(filepath.Join(abs, FileName))`.
6. `migrate(ctx, db, abs, clk, logger, migrations)` (below).
7. `ensureSettings(ctx, db, clk)` (below).
8. Return `&Handle{DB: db, …}`. On an error in steps 5–7: close the DB if open, unlock and close the lock file, return the error (wrapped with `%w`).

`migrate` (`internal/db/migrate.go`):

- `//go:embed migrations/*.sql` into `migrationFiles embed.FS`; `embeddedMigrations()` returns `fs.Sub(migrationFiles, "migrations")` (panic on error: it cannot fail for a constant path).
- `p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)`. Never call `p.Close()`: it closes the `*sql.DB`.
- `current, target, err := p.GetVersions(ctx)` (creates `goose_db_version` on a fresh DB; `current` is 0 there).
- Downgrade guard: `current > target` → `fmt.Errorf("%w: database version %d, newest migration %d", ErrDatabaseNewer, current, target)`.
- `pending, err := p.HasPending(ctx)`; not pending → return nil (no copy, no log).
- Pre-migrate copy: `os.MkdirAll(filepath.Join(dataDir, "backups"), 0o700)`; `name := fmt.Sprintf("pre-migrate-%d-%d-%s.db", current, target, clk.Now().UTC().Format("20060102-1504"))`; `db.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(dataDir, "backups", name))`; an error stops the start.
- Rotation `rotatePreMigrate(backupsDir string) error`: names matching `^pre-migrate-(\d+)-(\d+)-(\d{8}-\d{4})\.db$`; sort descending by the timestamp group, then by the `to` number, then by the `from` number; `os.Remove` every file after the first 3. A rotation error is logged with `logger.Warn("pre-migrate rotation failed", "err", err)` and the start goes on. Other names in `backups/` are never touched.
- `p.Up(ctx)`; then `logger.Info("database migrated", "from", current, "to", target, "copy", name)`.

`ensureSettings` (`internal/db/startup.go`): `store.New(db).GetSettings(ctx)`; found → return nil; `sql.ErrNoRows` → 4 bytes and 16 bytes from `crypto/rand.Read`, `InsertSettings` with `InstanceID: hex.EncodeToString(4 bytes)` (8 lower-case hex chars), `PasswordSalt: 16 bytes`, `UpdatedAt: clk.Now().UnixMilli()`. `password_fingerprint` stays NULL (007 sets it).

`networkFS(dir string) (string, bool)` (`internal/db/startup.go`, no build tags): open `/proc/self/mountinfo` (any open error → `"", false`, so Windows and macOS never warn) and return `parseMountinfo(f, dir)`. `parseMountinfo(r io.Reader, dir string) (string, bool)`: for each line take field 5 (mount point, unescape `\040` → space) and the first field after the ` - ` separator (fs type); pick the longest mount point that equals `dir` or is a path prefix of `dir + "/"`; return its type and true when it is one of `nfs`, `nfs4`, `cifs`, `smb3`, `smbfs`.

`lockFile(f *os.File) error` / `unlockFile(f *os.File) error` and the shared sentinel `errLockHeld = errors.New("lock held")` (declared in `internal/db/db.go`):

- `lock_unix.go` (`//go:build unix`): `unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)`; `errors.Is(err, unix.EWOULDBLOCK)` → `errLockHeld`. Unlock: `unix.Flock(int(f.Fd()), unix.LOCK_UN)`.
- `lock_windows.go` (`//go:build windows`): `windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped))`; `errors.Is(err, windows.ERROR_LOCK_VIOLATION)` → `errLockHeld`. Unlock: `windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, new(windows.Overlapped))`.

### `serve` wiring (`internal/app/app.go`, `internal/app/handler.go`)

- In `app.Serve`, first statement, before `net.Listen`: `h, err := db.OpenDataDir(ctx, cfg.DataDir, clock.Real{}, logger)`; on error `return fmt.Errorf("open data dir: %w", err)`. `runServe` then logs the one `server failed` line with the wrapped text (for example `open data dir: database is newer than this binary: database version 2, newest migration 1`) and returns 1. Do not log inside `Serve`.
- Right after a successful open: `defer` a func that calls `h.Close()` and, on error, `logger.Warn("close database", "err", err)`. The deferred call runs after `serveOn` has returned (server drained, ≤ 8 s) and also when `net.Listen` fails, so the lock is always released.
- `HandlerDeps` becomes `{Config config.Config; DB *sql.DB; Clock clock.Clock; Logger *slog.Logger; Version string}`; `Serve` passes `DB: h.DB`. `NewHandler` stays the only builder of the root handler.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — `internal/db` | 1–13 | AC-1–AC-9 | 10 (9 new, `Taskfile.yml` modified), about 550 lines |
| B — app wiring | 14–20 | AC-10–AC-12 | 5 (1 new, 4 modified), about 170 lines |

- After A: `internal/db` opens, locks and migrates a data dir and ensures the settings row; `go tool task gen` regenerates `internal/db/store`; `internal/app` and `cmd/microjira` are untouched; `go tool task verify` is green. Commit: `feat(db): sqlite startup, lock, migrations and settings row [task-002]` (with `internal/db/store`, `go.mod`, `go.sum`).
- After B: `serve` opens the data dir before listening and releases the lock on shutdown; `/healthz` runs `SELECT 1`; `go tool task verify` is green. Commit: `feat(server): open database on serve, healthz SELECT 1 [task-002]`, together with the Report and the status `review`.

## Steps

Part A

1. Run `go get modernc.org/sqlite@v1.60.1` and `go get github.com/pressly/goose/v3@v3.29.0` (`GOTOOLCHAIN=auto` is already in effect through `go.mod`); do not `go get golang.org/x/sys`.
2. Create `sqlc.yaml` with the block in Contracts → Database.
3. Create `internal/db/migrations/00001_settings.sql` with the block in Contracts → Database.
4. Create `internal/db/queries/settings.sql` with the two queries.
5. In `Taskfile.yml`, add task `gen` with `desc: Generate code (sqlc; 006 adds oapi-codegen and orval)` and one command `go tool sqlc generate`; leave `verify` unchanged.
6. Run `go tool task gen`; confirm that it writes `internal/db/store/db.go`, `models.go`, `settings.sql.go` and nothing else.
7. Create `internal/db/db.go` (`FileName`, `errLockHeld`, `DSN`, `Open`, `Handle`, `Close`).
8. Create `internal/db/lock_unix.go` and `internal/db/lock_windows.go`.
9. Create `internal/db/migrate.go` (embed, `embeddedMigrations`, `migrate`, `rotatePreMigrate`).
10. Create `internal/db/startup.go` (error values, `OpenDataDir`, `openDataDir`, `checkWritable`, `networkFS`, `parseMountinfo`, `ensureSettings`).
11. Create `internal/db/startup_test.go` with the tests of AC-1 to AC-8; run Verify (Part A) line 1 until it passes.
12. Run `go mod tidy`; run Verify (Part A) lines 2 to 5 until they pass.
13. Commit Part A: `feat(db): sqlite startup, lock, migrations and settings row [task-002]` (hand-written files, `internal/db/store`, `go.mod`, `go.sum`).

Part B

14. In `internal/app/handler.go`, add `DB *sql.DB` to `HandlerDeps` and change `healthz` to the `SELECT 1` check (Contracts → API).
15. In `internal/app/handler_test.go`, add `newTestDB(t *testing.T) *db.Handle` (`db.OpenDataDir(context.Background(), t.TempDir(), clock.NewFake(time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)), slog.New(slog.DiscardHandler))`, `t.Fatal` on error, `Close` in `t.Cleanup`) and make `newTestHandler` pass `DB: newTestDB(t).DB`. Run `git grep -n "NewHandler(" -- "internal/app/*_test.go"`: every other test call of `NewHandler` also gets `DB: newTestDB(t).DB` (record it under Decisions if one exists).
16. Create `internal/app/healthz_db_test.go` with `TestHealthzDatabase` (AC-10, AC-11); run Verify (Part B) line 1.
17. In `internal/app/app.go`, open the data dir in `Serve` before `net.Listen`, pass `DB: h.DB`, close the handle after `serveOn` returns (Contracts → `serve` wiring).
18. In `cmd/microjira/main_test.go`, make `TestRunServe` set `MICROJIRA_DATA_DIR` to its own `t.TempDir()` (after the loop that blanks every `MICROJIRA_*` variable) and, after `run` has returned 0, check that `db.OpenDataDir` on that dir succeeds (close it in `t.Cleanup`); add `TestRunServeLocked` (AC-12). Run Verify (Part B) line 2.
19. Run `go mod tidy` (expect no change); run Verify (Part B) line 3 until it passes.
20. Write the Report (AGENTS.md step 6), commit Part B `feat(server): open database on serve, healthz SELECT 1 [task-002]`, set the status to `review`.

## Acceptance criteria

Part A

All `internal/db` tests live in `internal/db/startup_test.go` (package `db`, so they can pass a `fstest.MapFS` to `openDataDir`), use `t.TempDir()`, a `clock.Fake`, `slog.New(slog.DiscardHandler)`, and close every `*Handle` and `*sql.DB` in `t.Cleanup`. "MapFS{1,2}" means `fstest.MapFS` with `00001_settings.sql` (bytes read from `embeddedMigrations()`) plus `00002_test.sql` = `-- +goose Up\nCREATE TABLE extra (id INTEGER PRIMARY KEY);\n`.

- AC-1: `OpenDataDir` on an empty temp dir with the clock at `2026-10-14T08:00:00Z` returns a handle; `SELECT MAX(version_id) FROM goose_db_version` = 1; `GetSettings` returns `ID` 1, `InstanceID` matching `^[0-9a-f]{8}$`, `len(PasswordSalt)` = 16, `UpdatedAt` = 1791964800000, `TimeZone`, `PublicUrl`, `PasswordFingerprint`, `LastDigestDate`, `LastBackupAt` invalid (NULL), `NotificationsEnabled` 1, `DigestTime` `09:00`, `ReminderLeadMinutes` 60, `QuietEnabled` 1, `QuietFrom` `23:00`, `QuietTo` `08:00`; `PRAGMA journal_mode` = `wal`, `PRAGMA foreign_keys` = 1, `PRAGMA busy_timeout` = 5000, `PRAGMA synchronous` = 1; `<dir>/.lock` and `<dir>/backups/pre-migrate-0-1-20261014-0800.db` exist. Proof: `TestOpenDataDir/fresh`.
- AC-2: after `Close`, a second `OpenDataDir` on the same dir with the clock advanced 1 h returns the same `InstanceID`, `PasswordSalt` and `UpdatedAt` 1791964800000, exactly one settings row, version 1, and `backups/` still holds exactly one file; a second `Close` call returns the same result as the first and does not panic. Proof: `TestOpenDataDir/restart_is_idempotent`.
- AC-3: while one handle is open, a second `OpenDataDir` on the same dir returns an error with `errors.Is(err, ErrLocked)` whose text contains the absolute `.lock` path; after the first handle is closed, `OpenDataDir` succeeds. Proof: `TestOpenDataDir/lock_contention`.
- AC-4: a dir migrated with `openDataDir(…, MapFS{1,2})` and closed, then opened with `OpenDataDir` (embedded, newest 1), fails with `errors.Is(err, ErrDatabaseNewer)` and text containing `database is newer than this binary: database version 2, newest migration 1`; no new file appears in `backups/`; the lock is released (a following `openDataDir(…, MapFS{1,2})` succeeds). Proof: `TestOpenDataDir/downgrade_guard`.
- AC-5: a dir first opened with the embedded migrations at `2026-10-01T03:00:00Z` (creates `pre-migrate-0-1-20261001-0300.db`), plus files `pre-migrate-0-1-20261002-0300.db`, `pre-migrate-0-1-20261003-0300.db`, `microjira-20261001-0300.db` and `notes.txt` written into `backups/`, then opened at `2026-10-14T08:00:00Z` with `MapFS{1,2}`: `backups/pre-migrate-1-2-20261014-0800.db` exists, and opened with `Open` it has `MAX(version_id)` = 1 and no table `extra`; the `pre-migrate-*` files are exactly `pre-migrate-1-2-20261014-0800.db`, `pre-migrate-0-1-20261003-0300.db`, `pre-migrate-0-1-20261002-0300.db`; `microjira-20261001-0300.db` and `notes.txt` still exist; the main DB is at version 2 and has table `extra`. Proof: `TestOpenDataDir/pre-migrate_copy_keeps_3`.
- AC-6: `OpenDataDir` with `dataDir` = the path of an existing regular file fails with `errors.Is(err, ErrDataDirNotWritable)`; the text contains `uid` and `user:`. Proof: `TestOpenDataDir/not_writable`.
- AC-7: `parseMountinfo` on a fixed text with mount points `/` (`ext4`), `/mnt/nas` (`nfs4`), `/mnt/nas2` (`cifs`) and `/mnt/my\040share` (`smb3`) returns `nfs4, true` for `/mnt/nas/data`, `cifs, true` for `/mnt/nas2`, `smb3, true` for `/mnt/my share/data`, `"", false` for `/mnt/nas2x/data` and for `/home/owner`. Proof: `TestParseMountinfo`.
- AC-8: with an `OpenDataDir` handle open on dir, `Open(filepath.Join(dir, "other.db"))` succeeds (it takes no lock) and returns a DB with `PRAGMA journal_mode` = `wal`, `PRAGMA foreign_keys` = 1 and no `goose_db_version` table. Proof: `TestOpen`.
- AC-9: after `git add internal/db/store`, `go tool task gen` leaves the worktree equal to the index under `internal/db/store`: every line of `git status --porcelain -- internal/db/store` starts with `A  ` (none with ` M`, `AM`, `??` or ` D`); after the Part A commit the command prints nothing. Proof: Verify (Part A) lines 2–4.

Part B

- AC-10: through `NewHandler` built with a DB from `OpenDataDir`, `GET /healthz` answers 200 JSON with `status` `ok`. Proof: `internal/app/healthz_db_test.go` `TestHealthzDatabase/ok`.
- AC-11: through the same handler after the DB is closed, `GET /healthz` answers 503, `Content-Type: application/problem+json`, body decoded into `map[string]any` and compared with `reflect.DeepEqual` to `{"type":"about:blank","title":"Service Unavailable","status":503,"code":"internal"}`. Proof: `TestHealthzDatabase/database_down`.
- AC-12: while a `db.OpenDataDir` handle holds a temp dir, `run` with no argument, `MICROJIRA_PASSWORD=p`, `MICROJIRA_DATA_DIR` = that dir and `MICROJIRA_LISTEN_ADDR=127.0.0.1:0` returns 1 and stdout contains `server failed` and `locked by another microjira process` exactly once each; after `TestRunServe`'s `run` has returned 0, `db.OpenDataDir` on its data dir succeeds (the lock was released). Proof: `cmd/microjira/main_test.go` `TestRunServeLocked`, `TestRunServe`.

## Verify

From the repo root, in this order.

After Part A:

```
go tool task test:go:one PKG=./internal/db "RUN=TestOpenDataDir|TestParseMountinfo|TestOpen"
git add internal/db/store
go tool task gen
git status --porcelain -- internal/db/store
go tool task verify
```

After Part B:

```
go tool task test:go:one PKG=./internal/app "RUN=TestHealthz|TestAPINotFound"
go tool task test:go:one PKG=./cmd/microjira RUN=TestRunServe
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `internal/db/store/*.go` come from `go tool task gen` only; `internal/db/store/store.go` does not exist yet.
- `go.mod` requires `modernc.org/sqlite v1.60.1` and `github.com/pressly/goose/v3 v3.29.0` exactly; `golang.org/x/sys` is whatever `go mod tidy` resolves.
- `00001_settings.sql` matches the data-model.md DDL character for character after the `-- +goose Up` line.
- `go tool task --list` shows `gen` with its `desc`; `verify` is unchanged.
- Two commits, one per Part, with the messages in Parts; the second holds the Report and the status `review`.
- No test writes into the repo: after `go tool task verify` no `data` directory exists in the repo root, `cmd/microjira/` or `internal/app/` (`.gitignore` may hide it, so check the paths, not `git status`).
- The Report lists the names of Contracts → Go API, so 006, 007, 027 and 028 can call them.

## Notes for the worker

- **No `p.Close()`** on the goose Provider: it closes the `*sql.DB` passed to it.
- `GetVersions` creates `goose_db_version` on a fresh DB and returns `current` 0. A fresh DB therefore has a pending migration, and A-6 asks for a copy whenever migrations are pending: the first start writes `pre-migrate-0-1-<ts>.db` (AC-1). This is intended; record it under Decisions.
- `VACUUM INTO` fails when the target exists and cannot run inside a transaction; call it with `db.ExecContext` and a bound absolute path. SQLite opens the target by path, outside any `os.Root` (A-5's `os.Root` arrives with 017; 027 uses the same pattern).
- Timestamps in `pre-migrate-*` names use UTC (`clk.Now().UTC()`): the Owner time zone may not exist before migrations run. Record under Decisions. Daily copies (027) use Owner local time; that is 027's concern.
- DSN without the `file:` prefix: modernc then cuts the query off the path, so a Windows path with backslashes works. `busy_timeout` comes first so the WAL switch waits for a busy file. Driver name is `sqlite` (not `sqlite3`); import `_ "modernc.org/sqlite"` in `db.go` only.
- `Open` does not check that the file exists; modernc creates an empty database for a missing path. 027 checks `os.Stat` itself.
- Lock semantics: `flock` locks belong to the open file description and `LockFileEx` to the handle, so two `OpenFile` calls in one test process conflict on Linux, macOS and Windows; the in-process test of AC-3 is valid. Never delete `.lock`; the OS releases the lock when the process dies (005 relies on that with air).
- Windows: close the DB before the lock file, and close both in `t.Cleanup`, or `t.TempDir()` cleanup fails on open files; WAL leaves `-wal`/`-shm` files only while a connection is open.
- `golang.org/x/sys` is already a dependency of modernc.org/sqlite; import `golang.org/x/sys/unix` and `golang.org/x/sys/windows` and let `go mod tidy` record it (A-2). Do not `go get` it.
- sqlc names the model `store.Setting` (singular) and the field `PublicUrl` (not `PublicURL`); 007 and 009 use these spellings. sqlc reads goose files and ignores the annotations.
- `crypto/rand.Read` never fails since Go 1.24 but still returns an `error`; check it (errcheck).
- After Part B, `serve` with an unset `MICROJIRA_DATA_DIR` creates `./data` in the current directory: every test that runs `serve` (001's `TestRunServe`, the new `TestRunServeLocked`) sets `MICROJIRA_DATA_DIR` to a `t.TempDir()` after blanking the `MICROJIRA_*` variables. `run` returns only after the deferred `h.Close()`, so `t.TempDir()` cleanup on Windows finds no open file.
- `Serve` returns the error; `runServe` logs it. A second log line inside `Serve` breaks A-5's one-line rule (AC-12 counts it).
- `parseMountinfo(r io.Reader, dir string) (string, bool)` holds the parsing; `networkFS(dir)` opens `/proc/self/mountinfo` and calls it. Compare with `/` separators (mountinfo is Linux-only).
- Tempting out-of-scope work: the password fingerprint (007), an `os.Root` (017), `gen:check` (006), `internal/db/store/store.go` (020), a `backup` subcommand (027). Leave them.

### Names later tasks use

002 defines `db.OpenDataDir(ctx, dataDir, clk, logger) (*db.Handle, error)`, `(*db.Handle).Close()`, `db.Handle.DB`, `db.Open(path)`, `db.DSN`, `db.FileName`, `db.ErrLocked`, `db.ErrDatabaseNewer`, `db.ErrDataDirNotWritable`, `store.Queries.GetSettings`, `store.Queries.InsertSettings`, `internal/db/queries/settings.sql`, Taskfile `gen` running `go tool sqlc generate`. Other spellings in later task files (they mean these names):

- 006: "the function its tests use to open and migrate a database in a directory" = `db.OpenDataDir`; `NewHandler(HandlerDeps{Config, DB, Clock, Version})` = `app.NewHandler(app.HandlerDeps{Config, DB, Clock, Logger, Version})` (001's struct plus this task's `DB`; no extraction needed); "002's sqlc command" = `go tool sqlc generate`.
- 007: "open and migrate a DB with 002's function; ensure the settings row as 002 does" = `db.OpenDataDir` (it already ensures the row); "writable check, lock, open, migrate, ensure settings" = `db.OpenDataDir`.
- 027: "a function that opens microjira.db with the A-6 DSN" = `db.Open(path)`; its fallback name `OpenExisting(path string)` is not needed; "the full startup function" = `db.OpenDataDir`; "an open 002 handle" = `*db.Handle`.
- 028: "the startup function that serve uses up to ensure the settings row" = `db.OpenDataDir`; "close the DB (releasing the lock)" = `(*db.Handle).Close()`.
- 005: "001/002 tests build that handler on a temp data dir" = `newTestHandler(t)` in `internal/app/handler_test.go`, which after this task passes `DB: newTestDB(t).DB`.

## Report

### What changed

Part A (commit `feat(db): sqlite startup, lock, migrations and settings row [task-002 part A]`):

- `internal/db/db.go` — `FileName`, `errLockHeld`, `DSN(path)`, `Open(path)`, `Handle`, `(*Handle).Close` (sync.Once, `errors.Join`).
- `internal/db/startup.go` — `ErrDataDirNotWritable`, `ErrLocked`, `ErrDatabaseNewer`, `OpenDataDir(ctx, dataDir, clk, logger)`, the unexported `openDataDir(ctx, dataDir, clk, logger, migrations fs.FS)`, `checkWritable`, `networkFS`, `parseMountinfo`, `covers`, `ensureSettings`.
- `internal/db/migrate.go` — `migrationFiles embed.FS`, `embeddedMigrations()`, `migrate` (goose Provider, downgrade guard, `VACUUM INTO` copy, rotation), `rotatePreMigrate`.
- `internal/db/lock_unix.go` (`unix.Flock`), `internal/db/lock_windows.go` (`windows.LockFileEx`).
- `internal/db/migrations/00001_settings.sql` (DDL copied verbatim from data-model.md, byte-identical after the `-- +goose Up` line), `internal/db/queries/settings.sql`, `sqlc.yaml`, generated `internal/db/store/{db,models,settings.sql.go}`.
- `Taskfile.yml` — new `gen` task (`go tool sqlc generate` + desc); `verify` untouched.
- `internal/db/startup_test.go` — `TestOpenDataDir/{fresh,restart_is_idempotent,lock_contention,downgrade_guard,pre-migrate_copy_keeps_3,not_writable}` (AC-1–AC-6), `TestParseMountinfo` (AC-7), `TestOpen` (AC-8).

Part B (commit `feat(server): open database on serve, healthz SELECT 1 [task-002 part B]`):

- `internal/app/handler.go` — `HandlerDeps.DB *sql.DB`; `healthz` runs `SELECT 1` under a 2 s context timeout, answers 001's 200 body or logs `healthz: database check failed` and writes `writeProblem(w, 503, "internal")`.
- `internal/app/app.go` — `Serve` calls `db.OpenDataDir` first, defers `h.Close()` (warn `close database`), passes `DB: h.DB`.
- `internal/app/handler_test.go` — `newTestDB(t) *db.Handle`; `newTestHandler` passes `DB: newTestDB(t).DB` (the only `NewHandler` call in the package's tests).
- `internal/app/healthz_db_test.go` — `TestHealthzDatabase/{ok,database_down}` (AC-10, AC-11).
- `cmd/microjira/main_test.go` — `TestRunServe` keeps its own `t.TempDir()` data dir and reopens it after `run` returns 0 (lock released); new `TestRunServeLocked` (AC-12).

### Contracts → Go API for later tasks

`db.FileName`, `db.DSN(path)`, `db.Open(path) (*sql.DB, error)`, `db.OpenDataDir(ctx, dataDir, clk, logger) (*db.Handle, error)`, `db.Handle` (field `DB *sql.DB`), `(*db.Handle).Close() error`, `db.ErrDataDirNotWritable`, `db.ErrLocked`, `db.ErrDatabaseNewer`, `store.New(db)`, `store.Queries.GetSettings`, `store.Queries.InsertSettings(store.InsertSettingsParams)`, `store.Setting` (fields `InstanceID`, `TimeZone`, `PublicUrl`, `PasswordFingerprint`, `PasswordSalt`, `LastBackupAt`, `UpdatedAt`, …), `app.HandlerDeps{Config, DB, Clock, Logger, Version}`, `newTestDB(t)` and `newTestHandler(t)` in `internal/app`, Taskfile `gen` = `go tool sqlc generate`.

### Review-fix pass (commit `fix(db): address review findings [task-002]`)

- `internal/db/migrate.go` — `rotatePreMigrate` collapses the two unreachable `strconv.Atoi` error branches into `from, _ := strconv.Atoi(match[1])` / `to, _ := …` (`preMigrateName` matches ASCII digits only); `preMigrateName`'s doc comment now cites A-6 and `docs/spec/data-model.md:207` instead of A-5 for the copy-name format.
- `internal/db/db.go` — `(*Handle).Close` drops the `h.lock != nil` check, which can never be false (`openDataDir` always builds `&Handle{lock: lock}`); the `h.DB != nil` check stays for the pre-`Open` failure path.
- `internal/db/startup.go` — `networkFS` passes `dir` to `parseMountinfo` unchanged, so the code matches its own contract line; the doc comment now states the slash-separated input. `path/filepath` stays used (lines 39, 48, 71).
- `internal/db/startup_test.go` — the `count` middle man is gone; `tableCount` and the settings-row assertion call `queryInt` directly.
- `cmd/microjira/main_test.go` — the helper is `reopenDataDir`, renamed from `openDataDir` (it shadowed the unexported `internal/db` function for a different job) with a doc comment naming its intent: the reopen fails while the A-6 `.lock` is still held.
- No behaviour change in any of the five code fixes; `go tool task verify` is green (Evidence).

### Second review-fix pass (commit `c4777c9`)

- `internal/db/migrate.go` — supersedes the first pass on two points. `preMigrateName` bounds both numeric groups to `(\d{1,9})`, so `999999999` is the largest value `strconv.Atoi` ever sees and `ErrRange` cannot overwrite it with `MaxInt`; a hand-made name such as `pre-migrate-99999999999-1-20261013-1936.db` is no rotation candidate at all, so rotation cannot delete on it. The doc comment now cites the stable `### backups` heading of `docs/spec/data-model.md` instead of the drifting `:207` line number.
- `internal/db/db.go` — one doc line on `(*Handle).Close`: it is valid only for a `Handle` that `OpenDataDir` returned. The exported `DB` field made `(&db.Handle{DB: x}).Close()` reachable, so the removed `h.lock != nil` guard needed the contract written down instead.
- `cmd/microjira/main_test.go` — the `reopenDataDir` doc comment names both intents of the helper: proving a released `.lock` (`TestRunServe`) and keeping it held until cleanup (`TestRunServeLocked`, which the first pass's wording alone did not cover).
- `internal/db/startup_test.go` — new `TestOpenDataDir/pre-migrate_out_of_range_name_kept`: an out-of-range hand-made name with the newest timestamp stays, and no in-range neighbour is deleted. Negative control on the same tree with `(\d+)` restored: the subtest fails with `got [pre-migrate-0-1-20261003-0300.db pre-migrate-0-2-20261014-0800.db pre-migrate-99999999999-1-20261020-2359.db]`, i.e. rotation deleted `pre-migrate-0-1-20261002-0300.db` because the out-of-range entry entered the keep-3 sort.
- No behaviour change outside the set of names `rotatePreMigrate` treats as candidates; `go tool task verify` is green on the clean tree at `c4777c9` (Evidence).

### Decisions

- AC-1, AC-2, AC-3 and AC-6 exercise `db.OpenDataDir` (embedded migrations, target 1) because their expected copy name is `pre-migrate-0-1-…`; AC-4 and AC-5 use the `fstest.MapFS{1,2}` form, as the acceptance criteria word them.
- The first start of a fresh Instance is a pending migration, so it writes `backups/pre-migrate-0-1-<ts>.db` before migrating (A-6 asks for a copy whenever migrations are pending). Intended; AC-1 asserts the file.
- `pre-migrate-*` names use `clk.Now().UTC()` (`20060102-1504`): the Owner time zone may not exist before migrations run. Daily copies (027) stay local-time; that is 027's concern.
- `.lock` is never deleted; `Handle.Close` only unlocks and closes the file. The OS releases the lock when the process dies.
- `go get` of the two pinned modules recomputed indirect requirements, so `go.mod`/`go.sum` also move transitive packages of the `tool` entries (hugo, pgx, x/tools, genproto, …). Every A-2 pin is unchanged: `modernc.org/sqlite v1.60.1`, `github.com/pressly/goose/v3 v3.29.0`, `golang.org/x/sys v0.49.0` (direct now, resolved by `go mod tidy`) and `golang.org/x/crypto` 0.57.0 → 0.58.0 (now equals A-2); x/sys v0.49.0 resolved next to it.
- Commit trailers: the Parts table names `[task-002]`, AGENTS.md names `[task-NNN part X]`; each Part commit uses the Parts-table subject with `[task-002 part A]` / `[task-002 part B]`.
- `networkFS` opens `/proc/self/mountinfo` with no build tags (any open error is `"", false`), so Windows and macOS never warn; the parser is unit-tested directly (`TestParseMountinfo`).

### Deviations

None from In scope. `internal/app/handler.go`'s `healthz` timeout lives in a small `healthzTimeout` const instead of an inline literal; behavior is the one A-17 asks for.

Part A (`ce49e5e`) adds ~1091 hand-written lines (`startup_test.go` 514, `startup.go` 238, `migrate.go` 146, `db.go` 90, `lock_windows.go` 34, `lock_unix.go` 30, `migrations/00001_settings.sql` 18, `sqlc.yaml` 9, `queries/settings.sql` 7, `Taskfile.yml` 5) against the task's own Parts estimate of "about 550" and AGENTS.md's "at most about 500 hand-written lines" per commit; the file count is inside the Files table.

### Follow-ups

- 006 adds `gen:check` and oapi-codegen/orval to the Taskfile `gen` task and extracts `httpapi.WriteProblem`.
- 007 reads `settings.password_salt`, sets `password_fingerprint` and adds `00002_sessions`.
- 017 adds the data-dir `os.Root` and the Attachment sweep; 027 the daily backup and `backup --out`; 028 `seed`.
- `golang.org/x/sys` in `go.mod` is a direct requirement now; 007's argon2 will make `golang.org/x/crypto` direct in the same way.

### Evidence

- `go tool task test:go:one PKG=./internal/db "RUN=TestOpenDataDir|TestParseMountinfo|TestOpen"` — ok (7/7 `TestOpenDataDir` subtests, 5/5 `TestParseMountinfo` cases).
- `git add internal/db/store && go tool task gen && git status --porcelain -- internal/db/store` — three `A  ` lines, i.e. `gen` is deterministic (AC-9); after the Part A commit it prints nothing.
- `go tool task test:go:one PKG=./internal/app "RUN=TestHealthz|TestAPINotFound"` — ok.
- `go tool task test:go:one PKG=./cmd/microjira RUN=TestRunServe` — ok (`TestRunServe`, `TestRunServeLocked`, `TestRunServeInvalidConfig`).
- `go tool task verify` — green: lint 0 issues, all packages ok, build ok. Output of this command on the clean tree at the tip `c4777c9` (the second review-fix pass; `git status --porcelain` was empty), verbatim:

```
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [test] go test ./...
ok  	microjira/cmd/microjira	(cached)
ok  	microjira/internal/app	(cached)
ok  	microjira/internal/clock	(cached)
ok  	microjira/internal/config	(cached)
ok  	microjira/internal/db	(cached)
?   	microjira/internal/db/store	[no test files]
task: [build] go build -trimpath -ldflags "-X main.version=c4777c9" -o bin/microjira.exe ./cmd/microjira
```

The `cached` lines are Go's own content-keyed results for exactly this tree: `go tool task test` ran `./cmd/microjira`, `./internal/app` and `./internal/db` fresh (0.636 s / 0.772 s / 0.750 s) on the identical files immediately before the `c4777c9` commit, and `go tool task lint` re-ran there. This output replaces the earlier paste, which was stamped `-X main.version=4a493d9-dirty` and so was captured on a tree that did not contain `2c9df17`.
- No visual criteria, so no screenshots. Manual two-process smoke check on Windows (`bin/microjira.exe serve`, uncommitted tool output in a temp dir): first process answered `200 {"status":"ok","version":"ce49e5e-dirty"}` and wrote `.lock` plus `backups/pre-migrate-0-1-20261013-1936.db`; the second process exited 1 with exactly one line: `level=ERROR msg="server failed" error="open data dir: data directory is locked by another microjira process: C:\…\.lock"`.
