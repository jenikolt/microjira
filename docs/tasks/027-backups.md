# 027 — Backups

## Context

P-21 asks for three things: an automatic daily copy of the database at 03:00 in the **Owner time zone** with the 7 newest kept, a full archive (database + **Attachment** files) from the CLI `microjira backup --out <file>`, and the same archive from Settings «Скачать архив». Earlier tasks provide the parts around it: 002 opens SQLite with the A-6 pragmas, holds the `.lock`, creates `backups/` and writes `pre-migrate-*.db` copies with `VACUUM INTO` (keep 3); 006 left `downloadBackup` as a 501 stub; 009 returns `settings.last_backup_at` as `Settings.lastBackupAt`, provides `tz.LoadOwnerLocation` and the `/settings` page; 017 stores files as `attachments/<taskId>/<attachmentId>.<ext>` under the data-dir `os.Root` and uses `tmp/` for staging; 001 provides `cmd/microjira/main.go` (subcommands), `internal/config` and `internal/clock`. This task adds `internal/backup`, the `backup` subcommand, the `downloadBackup` handler, the Settings «Резервные копии» section and the README backup/restore section. Later: 028 adds `seed`, 029 adds Docker and the README deploy section, 032 the e2e and screenshot specs.

## Goal

The Instance makes a daily database copy at 03:00 Owner time (7 kept), and the Owner can get a full tar archive from the CLI and from Settings.

## Dependencies

- 017 is `done` (and through it 016, 015, 013, 011, 010, 009, 008, 007, 006, 002, 001). Assumed facts:
  - 002: `db.Open(path) (*sql.DB, error)` opens a database file with the A-6 DSN (no lock, no migrations) and `db.FileName` = `microjira.db`; `db.OpenDataDir(ctx, dataDir, clk, logger) (*db.Handle, error)` is the full startup function (writable check → `.lock` → open → downgrade guard → pre-migrate copy → migrate → settings row); `internal/db/queries/settings.sql` with `GetSettings`.
  - 006: `internal/httpapi/stubs.go` holds the `DownloadBackup` stub (the last one once 018–024 have deleted theirs; 027 does not depend on them, so other stubs may still be there, see Step 10); `internal/httpapi/pipeline_test.go` `TestStubReturns501` requests `GET /api/v1/backup/archive` and expects 501; `internal/httpapi/handler.go` `NewHandler(s *Server)` builds the API handler (strict server, validator, `ResponseErrorHandlerFunc` = `WriteProblem`, no-store); `internal/httpapi/server.go` has `Deps` and `New`; Problem helpers in `internal/httpapi/problem.go`; the harness `newTestAPI(t)` in `internal/httpapi/harness_test.go` (package `httpapi_test`; fields `clock *clock.Fake`, `db *sql.DB`; logged in since 007) builds the root handler through the same `internal/app` function as `serve`.
  - 007: `internal/app` wraps the API handler with the session middleware (401 `unauthorized`) and the whole mux with `security` CSRF and headers; `internal/app/services.go` has `Services` and `NewServices(ctx, cfg, db, clk, logger)`; `serve` tracks every background loop in one `sync.WaitGroup` and calls `wg.Wait()` before the DB closes (D8).
  - 009: `tz.LoadOwnerLocation` (UTC while `settings.time_zone` is NULL); `GET /api/v1/settings` returns `lastBackupAt`; `web/src/features/settings/SettingsPage.tsx` renders the sections.
  - 004: `formatDeadline(date, time, tz, now)` in `web/src/lib/dates.ts` (P-7 display: «Сегодня, 03:00», «Вчера, 03:00», «12 окт., 03:00»), tested in `web/src/lib/dates.test.tsx`. 015 added `formatMomentDate(ms, tz, now)` there (date only, no time).
  - 017: `NewServices` opens one data-dir `*os.Root` and keeps it in `Services` (with `Services.Attachments`); `NewHandler` (`internal/app/handler.go`) passes `Services.Attachments` as `httpapi.Deps.Attachments`; `attachments.Store.Stage` creates `tmp/` only on the first upload, so `tmp/` may be missing; the startup `Sweep` deletes Attachment files without a row (older than 1 h).
  - 001: `cmd/microjira/main.go` dispatches subcommands and prints usage with exit 2 for unknown ones; `config.Load` reads A-5 variables and fails without `MICROJIRA_PASSWORD(_FILE)`; `clock.Real{}`; the access-log middleware's `statusRecorder` (`internal/app/middleware.go`) wraps `http.ResponseWriter` and already has `Unwrap() http.ResponseWriter` (001 AC-11).
  - 003: `web/src/test/render.tsx` (A-15 providers) for component tests.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `internal/backup`: archive preparation and streaming, the daily copy with rotation, cleanup of stale temporary snapshots.
- sqlc queries `ListAttachmentFiles`, `SetLastBackupAt`.
- Daily loop wiring in `internal/app` (30 s tick, A-1; its own goroutine, A-6).
- CLI `microjira backup --out <file.tar>` (A-5, P-21); it works while `serve` runs.
- Operation `downloadBackup`, with the 120 s server write timeout lifted for this route.
- Settings section «Резервные копии» (brief 10.5).
- README section "Backup and restore" (P-21).

## Out of scope

- `seed` subcommand — 028.
- Dockerfile, compose file, README deploy section — 029.
- Screenshot spec of frame `80-settings` — 032 (this task attaches manual screenshots).
- Pre-migration copies — done in 002; do not change their naming or the keep-3 rule.
- Restoring from the UI or the CLI: P-21 restores by hand (README only).
- Telegram and «Уведомления» sections — 024, 025.
- The Reminders loop in `internal/reminders` — 025; this task never edits it (A-6).
- Demo data — 028; screenshots here use hand-entered data.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/backup.sql` | create | `ListAttachmentFiles`, `SetLastBackupAt` |
| `internal/backup/archive.go` | create | `Service`, `New`, `Prepare`, `Archive.WriteTo`, `Archive.Close`, `ArchiveFileName`, `CleanupStale` |
| `internal/backup/daily.go` | create | `Tick`, `Loop`, rotation |
| `internal/backup/archive_test.go` | create | archive tests |
| `internal/backup/daily_test.go` | create | daily copy tests (fake clock) |
| `internal/app/services.go` | modify | `NewServices` builds `Services.Backup = backup.New(db, root, cfg.DataDir, clk, logger)` with 017's data-dir `*os.Root` (Part B) |
| `internal/app/app.go` | modify | in `serve`: `CleanupStale`, then start `Services.Backup.Loop(ctx)` with `wg.Add(1)` / `defer wg.Done()` on 007's WaitGroup (its `wg.Wait()` before the DB closes covers it, D8) (Part B) |
| `internal/app/handler.go` | modify | `NewHandler` passes `Services.Backup` as `httpapi.Deps.Backup` (Part C) |
| `internal/httpapi/backup.go` | create | `(*Server).DownloadBackup`, the hand-written `downloadBackupResponse`, `clearWriteDeadline` |
| `internal/httpapi/backup_test.go` | create | `TestDownloadBackup` (package `httpapi_test`, harness) |
| `internal/httpapi/backup_internal_test.go` | create | `TestClearWriteDeadline`, `TestDownloadBackupResponse` (package `httpapi`, unexported names) |
| `internal/httpapi/server.go` | modify | `Deps.Backup *backup.Service`, kept on `Server` |
| `internal/httpapi/handler.go` | modify | `NewHandler` wraps its result with `clearWriteDeadline` |
| `internal/httpapi/stubs.go` | modify (delete if empty) | delete `DownloadBackup`; delete the file only when no method is left (Step 10) |
| `internal/httpapi/pipeline_test.go` | modify | delete `TestStubReturns501` when `stubs.go` is gone, else point it at a remaining stub (Step 10) |
| `internal/httpapi/harness_test.go` | modify | expose the data-dir path (`dataDir string`) and the root handler (`handler http.Handler`) if it does not yet |
| `internal/app/middleware.go` | check only | `statusRecorder.Unwrap` exists (001 AC-11); add `Unwrap() http.ResponseWriter` to any 007 wrapper of the root chain that lacks it |
| `cmd/microjira/backup.go` | create | `runBackup` |
| `cmd/microjira/backup_test.go` | create | CLI tests |
| `cmd/microjira/main.go` | modify | dispatch `backup`; usage line |
| `README.md` | modify | "Backup and restore" |
| `web/src/lib/dates.ts` | modify | `formatMoment` (date + time), next to 015's `formatMomentDate` |
| `web/src/lib/dates.test.tsx` | modify | `formatMoment` cases |
| `web/src/features/settings/BackupSection.tsx` | create | «Резервные копии» |
| `web/src/features/settings/BackupSection.test.tsx` | create | component tests |
| `web/src/features/settings/SettingsPage.tsx` | modify | place the section |
| `web/src/i18n/ru.ts` | modify | four strings |

Generated (do not edit): `internal/db/store/backup.sql.go` (sqlc), `internal/db/store/models.go` if sqlc rewrites it.

## Contracts

### API

`downloadBackup` — `GET /api/v1/backup/archive` (P-21). Response: `api/openapi.yaml#/paths/~1backup~1archive` (200 `application/x-tar`, binary).

- Before the first byte: `Service.Prepare(ctx)` makes the snapshot and the file list. Any error → 500 `internal` (Problem, logged).
- 200 headers: `Content-Type: application/x-tar`; `Content-Disposition: attachment; filename="<name>"` with `name` from `s.Backup.ArchiveFileName(ctx)`, for example `attachment; filename="microjira-backup-20261014-1100.tar"` (Owner local time of `clock.Now()`); `Cache-Control: no-store` (A-7, from the existing API middleware); no `Content-Length` (chunked).
- Body: the tar of Archive format below, streamed through `io.Pipe` by a goroutine that calls `arc.WriteTo(pw)`, then `arc.Close()`, then `pw.CloseWithError(err)` (`err` = the first error of the two, or nil). Register `context.AfterFunc(ctx, func() { pr.CloseWithError(context.Canceled) })` so a client that disconnects unblocks the goroutine and the snapshot is removed.
- Response object: `DownloadBackup` returns a hand-written `downloadBackupResponse{name string; body io.ReadCloser; log *slog.Logger}` that implements `apigen.DownloadBackupResponseObject`. Do not return the generated 200 type: its `Visit` returns the `io.Copy` error to the strict `ResponseErrorHandlerFunc` (006 `WriteProblem`), which appends a Problem JSON to the 200 tar body, and the browser saves a corrupt archive as a successful download. `VisitDownloadBackupResponse(w)`: set `Content-Type` and `Content-Disposition`, `w.WriteHeader(200)`, `io.Copy(w, body)`, close `body`; on a copy error log it at error level and `panic(http.ErrAbortHandler)`, so `net/http` drops the connection without the final chunk, the client read fails, and no Problem is written. It returns nil only after a complete copy.
- 401 `unauthorized` without a session (007 middleware). 500 `internal` as above.
- This operation never changes `settings.last_backup_at` (data-model.md: it records the last automatic copy only).
- `clearWriteDeadline(next http.Handler) http.Handler`: for `GET /api/v1/backup/archive` it calls `http.NewResponseController(w).SetWriteDeadline(time.Time{})` before `next`; on error it logs at warn and continues. `NewHandler` (`handler.go`) wraps its result with it, so it runs inside the 007 session middleware. Without it the 001 `WriteTimeout` of 120 s cuts large archives. It works only when every `ResponseWriter` wrapper of the root chain has `Unwrap() http.ResponseWriter`: 001's `statusRecorder` already has it (001 AC-11); add it to any 007 wrapper that lacks it.

Archive format (same for the CLI and the API; built by `Archive.WriteTo` with `archive/tar`, default format):

1. `microjira.db` — the snapshot file; mode `0o600`; ModTime = `clock.Now()`.
2. For each Attachment row of the snapshot, ordered by `task_id`, then `id`: a directory entry `attachments/` (once, first), a directory entry `attachments/<task_id>/` (before the first file of that Task; mode `0o700`), then `attachments/<task_id>/<id>.<ext>` (mode `0o600`, size and ModTime from `Stat`).
3. A row whose file is missing (deleted after the snapshot) is skipped with a warn log naming the path; the archive stays valid.
4. Files on disk without a row in the snapshot are not included.

Snapshot (`Service.Prepare`): first `root.MkdirAll("tmp", 0o700)` (`tmp/` may not exist yet, and `VACUUM INTO` then fails with "unable to open database file"); then `VACUUM INTO ?` with the absolute path `filepath.Join(dataDir, "tmp", "backup-<unix ms>-<8 lower-case hex>.db")` (SQLite opens it by path, outside `os.Root`; 002 does the same for pre-migrate copies). Then open the snapshot with `sql.Open("sqlite", snapshotPath+"?_pragma=query_only(1)")`, run `store.New(snap).ListAttachmentFiles(ctx)`, close the handle, and remove `<snapshot>-wal` and `<snapshot>-shm` if they exist. `Archive.Close` removes the snapshot file; it is safe to call twice.

### Database

No migration (data-model.md "backups": no table). `internal/db/queries/backup.sql`:

```sql
-- name: ListAttachmentFiles :many
SELECT id, task_id, ext FROM attachments ORDER BY task_id, id;

-- name: SetLastBackupAt :exec
UPDATE settings SET last_backup_at = ? WHERE id = 1;
```

`SetLastBackupAt` does not touch `updated_at` (that column tracks Owner edits).

Daily copy (`Service.Tick(ctx) (ran bool, err error)`), P-21, data-model.md "backups":

- `loc` = `tz.LoadOwnerLocation` result; `now` = `clock.Now()`; `local` = `now.In(loc)`.
- Due when all hold: `local.Hour() >= 3`; `settings.last_backup_at` is NULL or its local date (`time.UnixMilli(v).In(loc).Format("2006-01-02")`) differs from `local.Format("2006-01-02")`; `now` is not before `retryAt` (in-memory, zero at start). So a server that was down at 03:00 makes the copy at its first tick later that local day (same-day catch-up, like the Digest in A-10).
- Not due → return `(false, nil)` without touching disk or DB.
- Due: `root.MkdirAll("tmp", 0o700)`; `root.MkdirAll("backups", 0o700)`; `VACUUM INTO` the absolute path of `tmp/daily-<unix ms>-<8 hex>.db`; `root.Rename` it to `backups/microjira-<local.Format("20060102-1504")>.db` (replaces a file of the same name); `SetLastBackupAt(now ms)`; rotate; return `(true, nil)`.
- Rotation: list `backups/`; take names matching `^microjira-\d{8}-\d{4}\.db$`; sort descending by name; delete all after the first 7. Never touch `pre-migrate-*` or any other name.
- Failure at any step: remove the temp file if it exists, set `retryAt = now + 1 h`, log at error level, return `(true, err)`; `last_backup_at` stays.
- `Service.Loop(ctx)`: call `Tick` once, then on every tick of a 30 s `time.Ticker` until `ctx` is done. Errors are already logged by `Tick`. `serve` runs it in its own goroutine with the serve context, tracked by 007's `sync.WaitGroup` (`wg.Add(1)` / `defer wg.Done()`), so the existing `wg.Wait()` before the DB closes covers it, like the 007 session cleanup and the 025 Reminders loop (A-6, D8); it shares no scheduler type with them.
- `Service.CleanupStale()`: delete files in `tmp/` named `backup-*.db` or `daily-*.db` (plus their `-wal`/`-shm`) whose ModTime is more than 1 h before `clock.Now()`; called once at startup before `Loop`.

### UI

Route `/settings`, frame `80-settings` (brief 10.5, row «Резервные копии»). Section order per P-18: «Общие», «Telegram», «Уведомления», «Резервные копии», «Безопасность», «О программе»; place `BackupSection` right before «Безопасность».

Strings (`web/src/i18n/ru.ts`; reuse an existing key with the same text and meaning):

| Key | String | Source |
|---|---|---|
| `settings.backup.title` | «Резервные копии» | P-18 |
| `settings.backup.lastCopy` | «Последняя копия: {value}» | brief 10.5, §12.2 («Последняя копия») |
| `settings.backup.never` | «нет» | brief 10.5, §12.2 |
| `settings.backup.download` | «Скачать архив» | P-18, P-21 |

`BackupSection` props `{ lastBackupAt: number | null; timeZone: string }` (SettingsPage passes `settings.lastBackupAt` and `settings.timeZone ?? 'UTC'`):

- h2 «Резервные копии» (16/24 600), 12 px, then the controls (brief 10.5 section layout).
- A `Text` 13/20, always shown: «Последняя копия: {value}».
  - `lastBackupAt !== null`: `value` = `formatMoment(lastBackupAt, timeZone, Date.now())` with its first letter lower-cased (`s.charAt(0).toLocaleLowerCase('ru') + s.slice(1)`): brief 10.5 writes the value lower case after the colon, as P-16.3 does: «Последняя копия: сегодня, 03:00», «Последняя копия: вчера, 03:00», «Последняя копия: 12 окт., 03:00».
  - `lastBackupAt === null`: `value` = «нет» («Последняя копия: нет»; A-15 expects it on a fresh Instance). Never hide the line.
- Mantine `Button` `component="a"`, `href` = orval's `getDownloadBackupUrl()` (generated in `web/src/api/gen/endpoints/backup/backup.ts`; it returns `/api/v1/backup/archive`), attribute `download`, `variant="default"`, size sm, `leftSection` Lucide `Download` 16: «Скачать архив». The browser downloads the stream; do not `fetch` it into memory.

`formatMoment(ms: number, tz: string, now: number): string` in `web/src/lib/dates.ts`, next to 015's `formatMomentDate` (date only): `formatDeadline(todayLocal(tz, ms), hhmm, tz, now)`, where `hhmm` comes from `new Intl.DateTimeFormat('en-GB', { timeZone: tz, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(ms)` (or from 004's private wall-clock helper, reused); never `dayjs(...).tz()` or `dayjs.tz()` (004: `.tz()` re-parses in the runtime zone). It keeps `formatDeadline`'s capital letter («Сегодня, 03:00»); the lower-casing belongs to `BackupSection`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — archive core | 1–4 | AC-1–AC-3, AC-8 | 3 (~330 lines) |
| B — daily copy and wiring | 5–8 | AC-4–AC-7 | 5 (~310 lines) |
| C — `downloadBackup` | 9–15 | AC-9–AC-12 | 10 (~350 lines) |
| D — CLI, README, Settings section | 16–24 | AC-13–AC-16 | 10 (~410 lines) |

- After A: `internal/backup` prepares, streams and cleans up archives; nothing calls it yet; verify is green.
- After B: `serve` makes the daily copy at 03:00 Owner time, keeps 7, and cleans stale snapshots at start; verify is green.
- After C: `GET /api/v1/backup/archive` streams the archive; `DownloadBackup` is no longer a stub; verify is green.
- After D: `microjira backup --out` works, the README documents backup and restore, and Settings shows «Резервные копии»; verify is green.

## Steps

Part A — archive core

1. Create `internal/db/queries/backup.sql` with the two queries; run `go tool task gen`.
2. Create `internal/backup/archive.go`: `type Service struct` (fields: `db *sql.DB`, `q *store.Queries`, `root *os.Root`, `dataDir string`, `clock clock.Clock`, `log *slog.Logger`; Part B adds `retryAt`, so no field is unused at the end of Part A); `func New(db *sql.DB, root *os.Root, dataDir string, clk clock.Clock, log *slog.Logger) *Service`; `func (s *Service) Prepare(ctx context.Context) (*Archive, error)` (starts with `root.MkdirAll("tmp", 0o700)`); `type Archive struct`; `func (a *Archive) WriteTo(w io.Writer) (int64, error)`; `func (a *Archive) Close() error`; `func (s *Service) ArchiveFileName(ctx context.Context) (string, error)` (`microjira-backup-<local 20060102-1504>.tar`); `func (s *Service) CleanupStale() error`; constant `staleAge = time.Hour`. Random hex from `crypto/rand`.
3. Create `internal/backup/archive_test.go` with `TestArchive` and `TestCleanupStale` (AC-1–AC-3, AC-8). Build the data dir with the 002 startup function (migrations run; no `tmp/` exists, which also proves the `MkdirAll`), insert one Project, one Column, one Task and Attachment rows with plain SQL, write their files with `os.WriteFile`, and close every handle in `t.Cleanup`.
4. Run the Part A lines of Verify, then `go tool task verify`.

Part B — daily copy and wiring

5. Create `internal/backup/daily.go` and add the fields `retryAt time.Time` and a `sync.Mutex` guarding it to `Service`: `func (s *Service) Tick(ctx context.Context) (bool, error)`, `func (s *Service) Loop(ctx context.Context)`, unexported `rotate() error`, constants `dailyHour = 3`, `keepDaily = 7`, `retryDelay = time.Hour`, `tickInterval = 30 * time.Second`.
6. Create `internal/backup/daily_test.go` with `TestDaily` (AC-4–AC-7), same data-dir setup as Step 3, fake clock from `internal/clock`.
7. In `internal/app/services.go`, `NewServices` builds `Services.Backup = backup.New(db, root, cfg.DataDir, clk, logger)` with 017's data-dir `*os.Root`. In `serve` (`internal/app/app.go`) only: call `Services.Backup.CleanupStale()` once (log an error, do not stop the start), then start `Services.Backup.Loop(ctx)` with the serve context in its own goroutine with `wg.Add(1)` / `defer wg.Done()` on 007's WaitGroup; the existing `wg.Wait()` before the DB closes covers it (A-6, D8). Do not touch `internal/reminders`.
8. Run the Part B lines of Verify, then `go tool task verify`.

Part C — `downloadBackup`

9. Create `internal/httpapi/backup.go` with `DownloadBackup`, `downloadBackupResponse` and `clearWriteDeadline` (Contracts → API); add `Backup *backup.Service` to `Deps` in `internal/httpapi/server.go` and keep it on `Server`; in `NewHandler` (`internal/app/handler.go`) pass `Services.Backup` (Step 7) as `httpapi.Deps.Backup`, so `serve` and the harness share it.
10. Delete the `DownloadBackup` method from `internal/httpapi/stubs.go`. If the file has no method left, delete it and delete `TestStubReturns501` from `internal/httpapi/pipeline_test.go`. Otherwise (a task among 018–024 is not `done`) keep the file, point `TestStubReturns501` at a remaining stub (e.g. `GET /api/v1/telegram`) and record this under Deviations. Keep `ErrNotImplemented` and its mapping in `problem.go`.
11. In `internal/httpapi/handler.go`, wrap the handler that `NewHandler` returns with `clearWriteDeadline`.
12. Check the `http.ResponseWriter` wrappers of the root chain: 001's `statusRecorder` (`internal/app/middleware.go`) already has `Unwrap()` (001 AC-11); add `Unwrap() http.ResponseWriter` to any 007 wrapper that lacks one; list them under Decisions. If a recover middleware exists, it must re-panic `http.ErrAbortHandler`.
13. In `internal/httpapi/harness_test.go`, expose the data-dir path (`dataDir string`) and the root handler (`handler http.Handler`) if the harness does not have them yet.
14. Create `internal/httpapi/backup_test.go` (package `httpapi_test`, harness `newTestAPI`; Owner zone Europe/Moscow through `PATCH /api/v1/settings`) with `TestDownloadBackup` (AC-9, AC-12), and `internal/httpapi/backup_internal_test.go` (package `httpapi`) with `TestDownloadBackupResponse` (AC-10) and `TestClearWriteDeadline` (AC-11).
15. Run the Part C lines of Verify, then `go tool task verify`.

Part D — CLI, README, Settings section

16. The CLI needs the DB without the `.lock` and without migrations: open it with 002's `db.Open(filepath.Join(dataDir, db.FileName))` (no lock, no migrations). Do not add another open function.
17. Create `cmd/microjira/backup.go`: `func runBackup(ctx context.Context, args []string, stderr io.Writer) int`. Flags via `flag.NewFlagSet("backup", flag.ContinueOnError)` with `--out` (required). Missing `--out` or extra arguments → usage on stderr, exit 2. Config via `config.Load` exactly as `serve` does (A-5; the password is required too; `docker exec` inherits the container env). No `microjira.db` in the data dir → stderr `no database at <path>`, exit 1. Open with `db.Open` (Step 16; no lock, no migrations), open the `os.Root`, write to `<out>.partial` (`os.Create`), `Prepare` → `WriteTo` → `Close`, `Sync` and close the file, rename to `<out>` (replaces an existing file); on any error remove `<out>.partial`, print the error, exit 1. Success: print `backup written to <out>` on stderr, exit 0.
18. In `cmd/microjira/main.go`, dispatch `backup` to `runBackup` and add `backup --out <file.tar>` to the usage text.
19. Create `cmd/microjira/backup_test.go` with `TestRunBackup` (AC-13): every case calls `t.Setenv("MICROJIRA_DATA_DIR", t.TempDir())` and `t.Setenv("MICROJIRA_PASSWORD", "test-password-1")`.
20. Add the README section "Backup and restore": automatic copies (03:00 Owner time zone, 7 kept, `backups/microjira-YYYYMMDD-HHMM.db`, database only, no Attachment files); full archive from Settings «Скачать архив» or `microjira backup --out backup.tar` (it works while the server runs; the Docker form is 029's); archive layout (`microjira.db`, `attachments/`); restore a full archive (P-21: stop the Instance; move the old data directory away; create an empty one; `tar -xf backup.tar -C <data dir>`; make it owned by the UID that runs microjira; start); restore a daily copy (stop; replace `microjira.db` with the copy; delete `microjira.db-wal` and `microjira.db-shm`; start; Attachment files uploaded after the copy have no row and the startup sweep deletes them; images deleted after the copy are missing; use a full archive to restore files too).
21. Add the four strings to `web/src/i18n/ru.ts`; add `formatMoment` to `web/src/lib/dates.ts` and its cases (AC-14) to `web/src/lib/dates.test.tsx`.
22. Create `web/src/features/settings/BackupSection.tsx`; place it in `web/src/features/settings/SettingsPage.tsx` right before «Безопасность».
23. Create `web/src/features/settings/BackupSection.test.tsx` (AC-15) with the 003 helper `web/src/test/render.tsx`; `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))`, `timeZone` `Europe/Moscow`.
24. Run the Part D lines of Verify, then `go tool task verify`; take the screenshots of AC-16; write the Report.

## Acceptance criteria

Part A:

- AC-1: the archive holds `microjira.db` first, then `attachments/`, `attachments/1/`, `attachments/1/1.png`, `attachments/1/2.png` with the exact bytes on disk; the extracted `microjira.db` opens and has 2 `attachments` rows. Proof: `internal/backup/archive_test.go` `TestArchive/contains_snapshot_and_attachment_files`.
- AC-2: a file without a row (`attachments/1/99.png`) is not in the archive; a row whose file is missing is skipped and `WriteTo` returns nil. Proof: `TestArchive/orphan_files_excluded_and_missing_files_skipped`.
- AC-3: `Prepare` works on a data dir without `tmp/`; after `Close`, `tmp/` holds no `backup-*` file. Proof: `TestArchive/close_removes_snapshot`.
- AC-8: `CleanupStale` deletes `tmp/backup-1.db` with ModTime 2 h ago and keeps one 10 min old and `tmp/upload-x`. Proof: `internal/backup/archive_test.go` `TestCleanupStale`.

Part B:

- AC-4: Owner zone Europe/Moscow, `last_backup_at` = 2026-10-13T00:00:00Z; at 2026-10-13T23:59:00Z `Tick` returns `false`; at 2026-10-14T00:00:00Z it returns `true`, `backups/microjira-20261014-0300.db` exists and `last_backup_at` = that clock's ms; at 2026-10-14T00:00:30Z it returns `false`. Proof: `internal/backup/daily_test.go` `TestDaily/runs_at_0300_owner_time_once_per_day`.
- AC-5: `last_backup_at` NULL, clock 2026-10-14T07:00:00Z (10:00 Moscow) → `backups/microjira-20261014-1000.db`; time zone unset, 2026-10-14T02:59:00Z → `false`, 03:00:00Z → `microjira-20261014-0300.db`. Proof: `TestDaily/same_day_catch_up`, `TestDaily/utc_until_time_zone_set`.
- AC-6: with `microjira-20261001-0300.db` … `microjira-20261008-0300.db`, `pre-migrate-1-2-20261001-0300.db` and `notes.txt` in `backups/`, a daily copy on 2026-10-14 leaves exactly 7 `microjira-*` files (20261014, 1008 … 1003) and keeps the other two. Proof: `TestDaily/keeps_seven_newest`.
- AC-7: when `backups` is replaced by a regular file (`os.RemoveAll`, then `os.WriteFile`), `Tick` returns `(true, err)`, `last_backup_at` stays NULL, `tmp/` holds no `daily-*` file; 30 s later `Tick` returns `(false, nil)`; 1 h later it tries again. Proof: `TestDaily/failure_retries_after_one_hour`.

Part C:

- AC-9: `GET /api/v1/backup/archive` with a session → 200, `Content-Type: application/x-tar`, `Content-Disposition: attachment; filename="microjira-backup-20261014-1100.tar"` (clock 2026-10-14T08:00:00Z, Europe/Moscow), `Cache-Control: no-store`, first tar entry `microjira.db`, the tar reads to `io.EOF` without error; after the body is read, `<dataDir>/tmp/` holds no `backup-*` file and `lastBackupAt` is unchanged. Without a session → 401 `unauthorized`. Proof: `internal/httpapi/backup_test.go` `TestDownloadBackup/streams_archive`, `TestDownloadBackup/needs_session`.
- AC-10: a `downloadBackupResponse` whose body returns 1 KiB and then an error, served by an `httptest` server through `VisitDownloadBackupResponse`, makes the client's `io.ReadAll` of the body return a non-nil error (not a clean end), and the bytes received contain no `"code"` Problem field; with a body that ends cleanly the client reads every byte and gets nil. Proof: `internal/httpapi/backup_internal_test.go` `TestDownloadBackupResponse/stream_error_aborts`, `TestDownloadBackupResponse/complete`.
- AC-11: behind an `httptest` server with `WriteTimeout` 100 ms, a handler that sleeps 300 ms and then writes succeeds when wrapped with `clearWriteDeadline` and fails without it. Proof: `internal/httpapi/backup_internal_test.go` `TestClearWriteDeadline`.
- AC-12: the harness root handler (the full 001/007 chain) served by `httptest.NewUnstartedServer` with `Config.WriteTimeout = time.Millisecond`, then `Start()`, answers `GET /api/v1/backup/archive` (harness session cookies from `a.client.Jar`) with a complete tar that reads to `io.EOF`. Proof: `TestDownloadBackup/write_timeout_lifted`.

Part D:

- AC-13: `backup` without `--out` exits 2; with an empty data dir exits 1 and names the path; on a migrated data dir whose `.lock` is held by an open 002 handle it exits 0 and the file is a tar starting with `microjira.db`; no `.partial` file remains. Proof: `cmd/microjira/backup_test.go` `TestRunBackup`.
- AC-14: at `REF` = `2026-10-14T08:00:00Z` in Moscow, `formatMoment` gives «Сегодня, 03:00» for `2026-10-14T00:00:00Z`, «Вчера, 03:00» for `2026-10-13T00:00:00Z` and «12 окт., 03:00» for `2026-10-12T00:00:00Z`; the same three results under `vi.stubEnv('TZ', 'America/New_York')` (runtime zone ignored; `vi.unstubAllEnvs()` after, as in 004 AC-7). Proof: `web/src/lib/dates.test.tsx` "formatMoment".
- AC-15: `BackupSection` shows «Резервные копии», «Последняя копия: сегодня, 03:00» for `lastBackupAt` = 2026-10-14T00:00:00Z, «Последняя копия: вчера, 03:00» for 2026-10-13T00:00:00Z, «Последняя копия: нет» for `null`, and a link «Скачать архив» with `href="/api/v1/backup/archive"` and a `download` attribute. Proof: `web/src/features/settings/BackupSection.test.tsx` "shows the last copy and the download link".
- AC-16 (visual): the Report contains screenshots of `/settings` matching frame `80-settings` (desktop light and dark, mobile light and dark) showing the «Резервные копии» section (`go tool task dev` with hand-entered data, after one daily copy), plus one desktop light screenshot of «Последняя копия: нет» on a fresh data dir.

## Verify

```
# after Part A
go tool task gen:check
go tool task test:go:one PKG=./internal/backup RUN='TestArchive|TestCleanupStale'
go tool task verify
# after Part B
go tool task test:go:one PKG=./internal/backup RUN=TestDaily
go tool task verify
# after Part C
go tool task test:go:one PKG=./internal/httpapi RUN='TestDownloadBackup|TestDownloadBackupResponse|TestClearWriteDeadline'
go tool task verify
# after Part D
go tool task test:go:one PKG=./cmd/microjira RUN=TestRunBackup
go tool task test:web:one FILE=src/lib/dates.test.tsx
go tool task test:web:one FILE=src/features/settings/BackupSection.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `downloadBackup` no longer returns 501.
- No code path outside the daily copy writes `settings.last_backup_at`.
- `pre-migrate-*` files and their keep-3 rule from 002 are unchanged.
- README has the "Backup and restore" section with both restore procedures.
- `DownloadBackup` is gone from `internal/httpapi/stubs.go`; the file and `TestStubReturns501` are gone when no stub is left (else Step 10's Deviation); a failed stream never ends with a Problem body.
- Settings always shows «Последняя копия: …», with «нет» before the first copy.
- `internal/reminders` is unchanged.

## Notes for the worker

- Work the Parts in order and commit each one (AGENTS.md budget); do not ask before starting.
- `VACUUM INTO` cannot run inside a transaction and fails when the target exists; that is why the target is a fresh name in `tmp/` and the daily copy is renamed afterwards. `tmp/` and `backups/` are on the same filesystem, so the rename is atomic.
- Go on Windows: `os.Rename` (and `os.Root.Rename`) replaces an existing target; a file still open cannot be deleted, so close the snapshot `*sql.DB` and every `*os.File` before removing them, also in tests (`t.Cleanup`).
- `http.NewResponseController(w).SetWriteDeadline` walks `Unwrap() http.ResponseWriter` through every wrapper; one wrapper without it gives `http.ErrNotSupported`, only a warn line, and real downloads cut at 120 s while `httptest` (no `WriteTimeout`) still passes. AC-12 catches that through the real chain.
- The strict server's request context is cancelled when `ServeHTTP` returns, which is what `context.AfterFunc` relies on; after `panic(http.ErrAbortHandler)` it is cancelled too, so the goroutine ends and the snapshot is removed.
- oapi-codegen v2.8.0 generates `DownloadBackupResponseObject` (method `VisitDownloadBackupResponse(w http.ResponseWriter) error`) and a 200 type for `application/x-tar`; check the exact names in `internal/apigen/apigen.gen.go`. Implement the interface with the hand-written type (Contracts → API) and leave the generated 200 type unused.
- `net/http` recovers `http.ErrAbortHandler` silently and closes the connection without the terminating chunk; that is the only way to tell the client a streamed 200 failed.
- AC-12: the cookie jar of the harness client is keyed by host, not port; read the session cookies with `a.client.Jar.Cookies(<harness server URL>)` and set them on the request to the second server explicitly.
- The CLI must not take the `.lock` (the server holds it) and must not migrate; `VACUUM INTO` is a read, safe next to a running server in WAL mode. modernc creates an empty database for a missing path, so check `os.Stat` first.
- Never call `time.Now()` outside `internal/clock` (A-9); the `time.Ticker` in `Loop` only paces ticks, the moments come from the clock.
- Do not add a backup table, UI restore, archive compression or an upload endpoint. Do not move the daily copy into the 025 Reminders loop.
- `BackupSection.test.tsx` renders through `web/src/test/render.tsx` (A-15); no per-test providers. The value is lower-cased in code; the dictionary keeps «нет» and the template only, and no Cyrillic goes into `.tsx` sources outside tests (A-14.9).
- `formatMomentDate` (015) formats the date only; do not change it, add `formatMoment` beside it.
