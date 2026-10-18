# 028 — Demo data (`microjira seed`)

## Context

P-22 and `docs/spec/seed.md` define one fixed Russian dataset that `microjira seed` writes into an empty database: three Projects, 13 Columns, 20 Tasks, 10 Time entries and 6 generated PNG Attachments, with dates relative to the moment of seeding. The e2e and screenshot specs (032) and every design frame (brief §13) rely on it. Earlier tasks provide all the tables and helpers: migrations up to `attachments` and `time_entries` (010, 011, 017, 018); `tz.LoadOwnerLocation` and `tz.DeadlineAt` (009); `markdown.SearchText` and `markdown.CountChecklist` (013); the Attachment file layout `attachments/<taskId>/<id>.<ext>` (017); Archived Tasks and `listArchive` (021); `getAgenda` (023) and `getTimesheet` (019), which the derived-value test calls; the 002 startup function (writable check, `.lock`, migrations, settings row) and `cmd/microjira/main.go` (001). This task adds `internal/seed`, the `seed` subcommand and the tests that pin seed.md's "Expected derived values". 032 later calls `microjira seed` in the Playwright global setup.

## Goal

`microjira seed` fills an empty database with the seed.md dataset, and a test proves the seed.md derived values at the reference now.

## Dependencies

- 017, 018, 019, 021 and 023 are `done` (019 and 023 because the derived-value test calls `getTimesheet` and `getAgenda`). Assumed facts:
  - Tables `settings`, `projects`, `columns`, `tasks`, `time_entries`, `attachments` exist with the data-model.md DDL.
  - `tz.LoadOwnerLocation` and `tz.DeadlineAt(date, time, loc)` (009, A-9 rules); `markdown.SearchText(title, desc)` and `markdown.CountChecklist(md) (total, done int)` (013, A-13).
  - The 006 harness `newTestAPI(t)` in `internal/httpapi/harness_test.go` (package `httpapi_test`; logged in since 007; fields `clock *clock.Fake` at `2026-10-14T08:00:00Z` and `db *sql.DB`) builds the root handler of `internal/app` on a temp data dir; 017 wires the data-dir `*os.Root` inside `internal/app`. The harness may not expose the data-dir path (027 adds `dataDir` when it is done; 027 is not a dependency).
  - 002: the startup function that `serve` uses up to "ensure the settings row"; 001: `config.Load`, `clock.Real{}`, subcommand dispatch with usage and exit 2.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `internal/seed`: dataset transcription, PNG generation, `Run`.
- sqlc queries in `internal/db/queries/seed.sql`.
- CLI `microjira seed` (A-5, P-22): refuses when any Project exists.
- Tests: unit tests of `internal/seed`, the derived-value test through the real API, the CLI test.

## Out of scope

- Playwright global setup that runs `seed` — 032.
- Screenshots of the seeded frames — 032.
- Docker usage of `seed` — 029 (README deploy section may mention it).
- Any "reset" or "re-seed" mode: P-22 allows only an empty database.
- Changing seed.md content: report a needed change instead (AGENTS.md, Ambiguity).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/seed.sql` | create | sqlc queries below |
| `internal/seed/data.go` | create | the dataset of seed.md as Go values |
| `internal/seed/image.go` | create | `gradientPNG` |
| `internal/seed/seed.go` | create | `Run`, `ErrNotEmpty`, `Summary`, date helpers |
| `internal/seed/seed_test.go` | create | unit tests |
| `internal/httpapi/seed_test.go` | create | `TestSeedDerivedValues` through the real router |
| `internal/httpapi/harness_test.go` | modify if needed | expose the data-dir path (`dataDir string`) when the harness has none |
| `cmd/microjira/seed.go` | create | `runSeed` |
| `cmd/microjira/seed_test.go` | create | CLI tests |
| `cmd/microjira/main.go` | modify | dispatch `seed`; usage line |

Generated (do not edit): `internal/db/store/seed.sql.go` (sqlc).

## Contracts

### API

No new operation. The derived-value test reads `listProjects`, `getBoard`, `getTask`, `listAttachments`, `getAttachmentFile`, `listArchive`, `getAgenda`, `getTimesheet` and `getSettings` exactly as the contract defines them (`api/openapi.yaml`).

### Database

No migration. `internal/db/queries/seed.sql`:

```sql
-- name: SeedCountProjects :one
SELECT COUNT(*) FROM projects;

-- name: SeedGetTimeZone :one
SELECT time_zone FROM settings WHERE id = 1;

-- name: SeedUpdateSettings :exec
UPDATE settings
SET time_zone = ?, notifications_enabled = 1, digest_time = '09:00',
    reminder_lead_minutes = 60, quiet_enabled = 1, quiet_from = '23:00',
    quiet_to = '08:00', updated_at = ?
WHERE id = 1;

-- name: SeedInsertProject :one
INSERT INTO projects (name, name_key, description, color, position, created_at, updated_at)
VALUES (?, ?, '', ?, ?, ?, ?)
RETURNING id;

-- name: SeedInsertColumn :one
INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: SeedInsertTask :one
INSERT INTO tasks (project_id, column_id, position, title, description, search_text,
                   deadline_date, deadline_time, deadline_at, deadline_set_at,
                   estimate_minutes, muted, completed_at, archived_at,
                   created_at, updated_at)
VALUES (?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: SeedSetTaskDescription :exec
UPDATE tasks SET description = ?, search_text = ?, checklist_total = ?, checklist_done = ?
WHERE id = ?;

-- name: SeedInsertTimeEntry :exec
INSERT INTO time_entries (task_id, work_date, minutes, note, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: SeedInsertAttachment :one
INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
VALUES (?, ?, 'image/png', 'png', ?, 1200, 800, ?)
RETURNING id;
```

`version`, `checklist_total` and `checklist_done` keep their DDL defaults on insert (1, 0, 0).

Value rules for `Run` (seed.md; `now` = `clock.Now()`, `ms(t)` = Unix ms):

| Item | Rule |
|---|---|
| Owner time zone | `SeedGetTimeZone`; NULL → `Europe/Moscow`; `loc` = `time.LoadLocation` of it; then `SeedUpdateSettings(tz, ms(now))`. Public URL and `telegram_link` stay untouched. |
| `D+n` / `D-n` | `l := now.In(loc)`; `time.Date(l.Year(), l.Month(), l.Day()+n, 12, 0, 0, 0, loc).Format("2006-01-02")` |
| `created_at` (Projects, Columns, Tasks) | `ms(now − 240 h)` |
| `updated_at` | Projects, Columns: `created_at`. Tasks: the latest of `created_at`, `completed_at`, `archived_at`. |
| `completed_at`, `archived_at` | `ms(now − H h)` with H from seed.md ("completedAt now−48 h" → H = 48); NULL when not given |
| `name_key` | `strings.ToLower(strings.TrimSpace(name))` (data-model.md) |
| Positions | Projects 0–2 in sidebar order; Columns 0..n−1 left to right; Tasks 0..k−1 per Column in seed.md row order, Archived Tasks included («Готово» of «Дом»: «Заменить лампочку в коридоре» 0, «Вызвать мастера по стиральной машине» 1) |
| `deadline_date`, `deadline_time` | from the Deadline cell; "no time" → `deadline_time` NULL; "—" → both NULL |
| `deadline_at` | `tz.DeadlineAt(date, time, loc)` in Unix ms; NULL without a Deadline |
| `deadline_set_at` | `ms(now)` for every Task with a Deadline (so past moments never fire Reminders, P-16.2), NULL otherwise |
| `estimate_minutes` | the Estimate cell; "—" → NULL |
| `muted` | 1 only for «Купить краску» |
| `search_text` | `markdown.SearchText(title, description)`; at insert with an empty Description |
| Description | A, B, C byte-exact from seed.md (no trailing newline after the last line); `{name}` → the id of the Attachment created for that file name; then `SeedSetTaskDescription(desc, SearchText(title, desc), total, done, id)` with `CountChecklist(desc)` |
| Time entries | in seed.md table order (Project, Task row, entry order); `work_date` = `D±n`; note "—" → `''`; `created_at = updated_at = ms(now)` (equal stamps keep id order = table order, brief 10.4) |
| Attachments | per Task in seed.md order; `file_name` as written («кран.png»); `size_bytes` = PNG length; `created_at = ms(now)`; file at `attachments/<taskId>/<id>.png` |

Image rule (`gradientPNG(top, bottom color.RGBA) ([]byte, error)`, seed.md "Images"): RGBA 1200×800; row `y` gets each channel `round(top + (bottom − top) × y / 799)`, alpha 255; then three circles drawn with `draw.DrawMask(img, img.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 89}), image.Point{}, mask, image.Point{}, draw.Over)` where `mask` is a circle `image.Image` (alpha 255 inside, 0 outside): centers and radii (300, 400, 150), (650, 300, 110), (950, 520, 170); encode with `png.Encode`. Colors (`top → bottom`): «кран.png» `#4dabf7 → #1864ab`, «макет-лендинга.png» `#da77f2 → #862e9c`, «схема.png» `#69db7c → #2b8a3e`, «плитка-1.png» `#ffd43b → #e67700`, «плитка-2.png» `#ced4da → #495057`, «плитка-3.png» `#ffa8a8 → #c92a2a`.

`Run` flow (`func Run(ctx context.Context, db *sql.DB, root *os.Root, clk clock.Clock) (Summary, error)`):

1. Generate the 6 PNGs in memory.
2. `BeginTx` (IMMEDIATE through the A-6 DSN). `SeedCountProjects` > 0 → roll back, return `ErrNotEmpty`.
3. Settings, then per Project: the Project, its Columns, its Tasks; per Task its Time entries, then its Attachments (insert row → `root.MkdirAll("attachments/<taskId>", 0o700)` → `root.WriteFile("attachments/<taskId>/<id>.png", data, 0o600)`), then its Description.
4. Commit. On any error: roll back and remove every `attachments/<taskId>` directory written in this run; return the error.
5. `Summary{Projects: 3, Columns: 13, Tasks: 20, TimeEntries: 10, Attachments: 6}`.

### UI

None. The seeded data feeds every frame of brief §13; screenshots are 032.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — `internal/seed` | 1–6 | AC-1–AC-5 | 5 (~600 lines, ~190 of them the transcribed dataset) |
| B — derived values and CLI | 7–12 | AC-6–AC-12 | 5 (~380 lines) |

- After A: `seed.Run` fills an empty database (unit-tested); nothing calls it yet; verify is green.
- After B: the derived values of seed.md are pinned through the real API, and `microjira seed` works; verify is green.

## Steps

Part A — `internal/seed`

1. Create `internal/db/queries/seed.sql`; run `go tool task gen`. If sqlc rejects `RETURNING id` or a statement, hand-write it in `internal/db/store/store.go` per A-6.
2. Create `internal/seed/data.go`: types `projectSpec{Name, Color string; Columns []columnSpec; Tasks []taskSpec}`, `columnSpec{Name string; Final bool}`, `taskSpec{Column, Title string; DeadlineDays *int; DeadlineTime string; Estimate int; Entries []entrySpec; Description string; Images []imageSpec; CompletedHoursAgo, ArchivedHoursAgo int; Muted bool}`, `entrySpec{Days, Minutes int; Note string}`, `imageSpec{Name string; Top, Bottom color.RGBA}`, constants `descriptionA`, `descriptionB`, `descriptionC` and `var dataset = []projectSpec{...}`. Transcribe seed.md exactly: Project order «Дом», «Работа», «Ремонт»; colors `teal`, `blue`, `orange`; every Column, Title, Deadline, Estimate, Time entry, note, Attachment and flag. `0` in `Estimate` / `…HoursAgo` means "not set".
3. Create `internal/seed/image.go` with `gradientPNG` and the unexported `circle` mask type.
4. Create `internal/seed/seed.go` with `var ErrNotEmpty = errors.New("seed: the database already has projects")`, `type Summary struct`, `Run`, and the unexported helpers `localDate(now time.Time, loc *time.Location, days int) string` and `hoursAgo(now time.Time, h int) int64`. Write the files with `root.MkdirAll` + `root.WriteFile` (same layout as 017); do not use 017's `attachments.Store.Stage`/`Commit`, which serve uploads.
5. Create `internal/seed/seed_test.go` with `TestRun` and `TestGradientPNG` (AC-1–AC-5; data dir from the 002 startup function; close the DB and the root in `t.Cleanup`).
6. Run the Part A lines of Verify, then `go tool task verify`.

Part B — derived values and CLI

7. If `internal/httpapi/harness_test.go` exposes no data-dir path, add `dataDir string` to it; record that.
8. Create `internal/httpapi/seed_test.go` with `TestSeedDerivedValues`: keep the harness fake clock at `2026-10-14T08:00:00Z` (Wed 11:00 Europe/Moscow), leave the time zone unset, open `os.OpenRoot(a.dataDir)` (closed in `t.Cleanup`), call `seed.Run` with the harness `db`, that root and the harness `clock`, then assert AC-6 to AC-11 through the logged-in client. Find ids by name or Title, never by number.
9. Create `cmd/microjira/seed.go`: `func runSeed(ctx context.Context, args []string, stderr io.Writer) int`. Any argument → usage on stderr, exit 2. `config.Load` (A-5); run the 002 startup function (it takes the `.lock`, migrates and ensures the settings row; a running server makes it exit 1); open the data-dir `os.Root`; `seed.Run` with `clock.Real{}`. `ErrNotEmpty` → stderr `seed: the database already has projects; nothing changed`, exit 1. Other error → print it, exit 1. Success → stderr `seeded 3 projects, 13 columns, 20 tasks, 10 time entries, 6 attachments`, exit 0. Close the root and the DB (releasing the lock) before returning.
10. In `cmd/microjira/main.go`, dispatch `seed` to `runSeed` and add `seed` to the usage text.
11. Create `cmd/microjira/seed_test.go` with `TestRunSeed` (AC-12; every case calls `t.Setenv("MICROJIRA_DATA_DIR", t.TempDir())` and `t.Setenv("MICROJIRA_PASSWORD", "test-password-1")`).
12. Run the Part B lines of Verify, then `go tool task verify`; write the Report.

## Acceptance criteria

Part A:

- AC-1: on an empty database `Run` returns the Summary 3/13/20/10/6; the tables hold exactly those row counts; 6 files `attachments/<taskId>/<id>.png` exist with sizes equal to `size_bytes`. Proof: `internal/seed/seed_test.go` `TestRun/fills_an_empty_database`.
- AC-2: positions are dense per scope; every Task in a Final column has `completed_at`, no other Task has it; `deadline_set_at` = clock ms exactly for the 16 Tasks with a Deadline (NULL for the other 4); `created_at` = clock − 240 h for every Project, Column and Task. Proof: `TestRun/derived_columns`.
- AC-3: with one Project present, `Run` returns `ErrNotEmpty` (`errors.Is`) and changes nothing (no Task row, no `attachments/` directory, settings unchanged); a second `Run` after a successful one also returns `ErrNotEmpty`. Proof: `TestRun/refuses_when_a_project_exists`, `TestRun/second_run_refused`.
- AC-4: clock `2026-10-13T21:30:00Z` (Moscow 14 Oct 00:30, Berlin 13 Oct 23:30), time zone `Europe/Berlin` and public URL `http://192.168.1.10:8080` set before: both stay; Deadline dates follow Berlin's today: «Оплатить коммунальные услуги» `deadline_date` = `2026-10-12`, «Починить кран на кухне» = `2026-10-13` `18:00`; notifications on, digest `09:00`, lead 60, quiet hours on `23:00`–`08:00`. Proof: `TestRun/keeps_time_zone_and_public_url`.
- AC-5: `gradientPNG(#4dabf7, #1864ab)` decodes to 1200×800, pixel (0, 0) = `#4dabf7`, pixel (0, 799) = `#1864ab`, pixel (650, 300) differs from pixel (0, 300). Proof: `internal/seed/seed_test.go` `TestGradientPNG`.

Part B:

- AC-6: at the reference now, `listProjects` returns «Дом» (teal), «Работа» (blue), «Ремонт» (orange) in this order, each with `overdueCount` 1; `getSettings.timeZone` = `Europe/Moscow`. Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/projects_and_settings`.
- AC-7: `getAgenda`: `overdue` = «Купить краску», «Обновить презентацию для клиента», «Оплатить коммунальные услуги»; `overdueTotal` 3; `today` = «Починить кран на кухне» (18:00), «Созвон с подрядчиком»; `upcoming` = «Написать ТЗ на лендинг» (2026-10-15 10:00), «Купить продукты на неделю» (2026-10-15), «Выбрать плитку для ванной» (2026-10-16), «Подготовить отчёт за квартал» (2026-10-17 12:00), «Покрасить стены в спальне» (2026-10-18), «Разобрать балкон» (2026-10-19), «Настроить резервное копирование ноутбука» (2026-10-21). Proof: `TestSeedDerivedValues/agenda`.
- AC-8: `getBoard` «Дом»: Columns «Сделать», «В работе», «Готово» (only the last Final), `taskCount` 4/1/1, `archivedCount` 0/0/1; «Купить продукты на неделю» checklist 2/5; «Починить кран на кухне» checklist 1/3, `spentMinutes` 30, `estimateMinutes` 60, `attachmentCount` 1. «Работа»: six Columns in seed.md order with «Готово» and «Отменено» Final; «Обновить презентацию для клиента» 180 / 120; «Написать ТЗ на лендинг» `attachmentCount` 2. «Ремонт»: «Купить краску» `muted`; «Выбрать плитку для ванной» `attachmentCount` 3; «Демонтаж старой плитки» 330 / 300, `completedAt` = now − 144 h. Proof: `TestSeedDerivedValues/boards`.
- AC-9: `listArchive` «Дом» returns `items` with only «Вызвать мастера по стиральной машине» (`completedAt` now − 96 h, `archivedAt` now − 24 h) and `nextCursor` `null`; «Работа» and «Ремонт» return `{"items":[],"nextCursor":null}` (`ArchivePage`). Proof: `TestSeedDerivedValues/archive`.
- AC-10: `getTask` «Починить кран на кухне» has Description B with `/api/v1/attachments/<id of «кран.png»>`, `createdAt` = now − 240 h; `listAttachments` marks it `usedInDescription`; `getAttachmentFile` answers 200 `image/png` decoding to 1200×800. Proof: `TestSeedDerivedValues/description_and_attachment`.
- AC-11: `getTimesheet?week=2026-W42`: `totalMinutes` 655; Mon 310, Tue 225, Wed 120, other days 0; Monday's entries in order «Заменить лампочку в коридоре», «Обновить презентацию для клиента», «Покрасить стены в спальне» (brief 10.4). Proof: `TestSeedDerivedValues/timesheet`.
- AC-12: `seed` with an argument exits 2; on a fresh data dir exits 0 and the DB has 3 Projects; a second run exits 1 with `already has projects` on stderr. Proof: `cmd/microjira/seed_test.go` `TestRunSeed`.

## Verify

```
# after Part A
go tool task gen:check
go tool task test:go:one PKG=./internal/seed RUN='TestRun|TestGradientPNG'
go tool task verify
# after Part B
go tool task test:go:one PKG=./internal/httpapi RUN=TestSeedDerivedValues
go tool task test:go:one PKG=./cmd/microjira RUN=TestRunSeed
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- Every value of seed.md is in `internal/seed/data.go`; no binary image fixture is committed (images are generated in code).
- `microjira seed` refuses a database with any Project and changes nothing then (P-22).

## Notes for the worker

- Write rows with the seed queries, not through the API handlers: the handlers stamp `created_at` with the clock and cannot set `completed_at` in the past. The derived columns must still come from the shared helpers (`tz.DeadlineAt`, `markdown.SearchText`, `markdown.CountChecklist`) so the seed matches what the app writes.
- Reference now: Wed 2026-10-14 11:00 Europe/Moscow = `2026-10-14T08:00:00Z`; `D-1` = 2026-10-13, `D+7` = 2026-10-21. A date-only Deadline's `deadline_at` is 00:00 of the next local day (A-9), which is why «Купить краску» (D-3) sorts before «Обновить презентацию для клиента» (D-1 15:00).
- Description constants: copy the fenced blocks of seed.md byte for byte; keep `.gitattributes` LF (the machine has `core.autocrlf=true`). Go source may contain Cyrillic; the A-14.9 rule covers only `web/src`.
- sqlc maps nullable columns to `sql.NullString` / `sql.NullInt64`; `muted` and `is_final` are `int64` 0/1.
- `os.Root.MkdirAll` and `os.Root.WriteFile` exist since Go 1.25. Close every DB handle and the root in `t.Cleanup` (Windows cannot delete open files).
- Time entry `created_at` = seeding moment: the Timesheet and the Time entry list order by `created_at`, then `id`, so the table order holds.
- Never call `time.Now()` outside `internal/clock` (A-9); the CLI passes `clock.Real{}`.
- Do not add a reset flag, an API endpoint or UI for seeding.
- Work the Parts in order and commit each one (AGENTS.md budget); do not ask before starting. Part A is above 500 lines only because `data.go` transcribes the dataset; do not split it further.
- AC-4 runs at `2026-10-13T21:30:00Z` on purpose: Moscow and Berlin are on different dates then, so the test shows that dates follow the stored zone, not the Moscow default.
- 029 documents the Docker form of `seed` (server stopped, `docker compose run --rm microjira seed`); do not edit the README here.

## Report

### What changed

- `internal/db/queries/seed.sql` (new) + generated `internal/db/store/seed.sql.go`: the nine `Seed*`
  queries of the Contracts, copied verbatim. sqlc v1.31.1 parsed every one of them, including the
  `RETURNING id` inserts, so no hand-written fallback in `internal/db/store/store.go` was needed.
- `internal/seed` (new, Part A):
  - `data.go`: `projectSpec`, `columnSpec`, `taskSpec`, `entrySpec`, `imageSpec`, the `days`/`rgb`
    helpers and `var dataset` — the whole of `docs/spec/seed.md`: «Дом» (teal, 3 Columns, 7 Tasks),
    «Работа» (blue, 6 Columns, 8 Tasks), «Ремонт» (orange, 4 Columns, 5 Tasks), every Deadline,
    Estimate, Time entry, note, Attachment and the Muted flag, with the three Descriptions as the
    constants `descriptionA`/`descriptionB`/`descriptionC` (byte-exact, no trailing newline).
  - `image.go`: `gradientPNG(top, bottom color.RGBA)` — RGBA 1200×800, per-row channels
    `round(top + (bottom − top) × y / 799)`, alpha 255, then the three circles at (300, 400, 150),
    (650, 300, 110) and (950, 520, 170) drawn with `draw.DrawMask` and a `circle` mask
    (alpha 255 inside, 0 outside), encoded with `png.Encode`.
  - `seed.go`: `ErrNotEmpty`, `Summary`, `Run` and the helpers `datasetImages`, `seedSettings`,
    `writeDataset`, `insertTask`, `insertAttachments`, `setDescription`, `replaceAttachmentRefs`,
    `removeTaskDirs`, `localDate`, `hoursAgo`, `nullableHoursAgo`, `nullableInt`, `latestStamp`,
    `nameKey`, `boolInt`, `attachmentDir`, `attachmentFile`. `Run` generates the six PNGs in memory,
    opens one transaction, refuses a database with a Project, writes the P-16 settings, inserts
    Projects → Columns → Tasks → Time entries → Attachments → Description, commits, and on any
    failure rolls back and removes the `attachments/<taskId>/` directories it wrote. The derived
    columns come from `tz.LoadOwnerLocation`, `tz.DeadlineAt`, `markdown.SearchText` and
    `markdown.CountChecklist`; every file goes through the `os.Root` (`MkdirAll` 0o700,
    `WriteFile` 0o600).
  - `seed_test.go`: `TestRun` (`fills_an_empty_database`, `derived_columns`,
    `refuses_when_a_project_exists`, `second_run_refused`, `keeps_time_zone_and_public_url`) and
    `TestGradientPNG`, on a data directory from the 002 `db.OpenDataDir`, with the root and the
    handle closed in `t.Cleanup`.
- `internal/httpapi/seed_test.go` (new, Part B): `TestSeedDerivedValues` seeds the harness database
  through its own `os.OpenRoot(a.dataDir)` and proves AC-6 to AC-11 in six subtests
  (`projects_and_settings`, `agenda`, `boards`, `archive`, `description_and_attachment`, `timesheet`)
  with the logged-in client; ids are found by name or Title.
- `cmd/microjira/seed.go` (new): `runSeed` — any argument is the usage error of A-5 (exit 2),
  `config.Load`, the 002 startup sequence (so the `.lock` of a running server gives exit 1), the
  data-dir `os.Root`, `seed.Run` with `clock.Real{}`, `ErrNotEmpty` → the P-22 line on stderr and
  exit 1, success → `seeded 3 projects, 13 columns, 20 tasks, 10 time entries, 6 attachments` and
  exit 0. The root and the handle (and so the lock) are closed before it returns.
- `cmd/microjira/main.go`: dispatches `seed` and lists it in the usage text.
- `cmd/microjira/seed_test.go` (new): `TestRunSeed` (AC-12).
- `docs/tasks/README.md`: the 028 status cell, `in-progress` in the Part A commit, `review` here.

### Decisions

- `Summary` is counted from `dataset` (`len(dataset)`, the sums of Columns, Tasks, Entries and
  Images) instead of the literal `3/13/20/10/6` of the task file. The numbers are the same, and a
  later dataset edit cannot leave the Summary lying; the CLI message and AC-1 still read the
  documented five numbers.
- Internal names: the value rule's `time.LoadLocation` is the repo's `tz.LoadOwnerLocation` (009,
  A-9), which rejects `Local` and answers UTC for an empty name. `seedSettings` therefore treats an
  empty stored `time_zone` like NULL and writes `Europe/Moscow` for both (only NULL can occur today,
  but a blank value would otherwise seed UTC dates). The other helpers keep the names the task file
  gives them (`localDate`, `hoursAgo`, `defaultTimeZone`, `createdHoursAgo`).
- `internal/seed/seed_test.go` is `package seed`, not `package seed_test`, because AC-5 proves the
  unexported `gradientPNG`; `TestRun` lives in the same file and calls `Run` directly.
- `internal/httpapi/harness_test.go` already exposes `dataDir string` (017/027), so Part B step 7
  changed nothing; the derived-value test opens its own root on that path and closes it in
  `t.Cleanup` before the harness closes its own.
- `runSeed` keeps the A-6 startup logger on stderr, so a fresh data directory prints the
  `database migrated` line before the summary; the summary line is asserted as the last line of
  stderr rather than the whole of it.
- `image.go` draws the gradient row by row with `draw.Draw` (`draw.Src`) and then all three circles
  with one `draw.DrawMask` call each over the whole image; the `circle` mask answers the full image
  bounds, so mask coordinates are destination coordinates exactly as the image rule states.
- The attachment count of the Summary comes from the ids map `insertAttachments` returns, so a Task
  without images contributes nothing and no separate counter can drift.
- `datasetImages` draws each distinct file name once and the six images are shared by the Tasks that
  name them; seed.md names six files for six Attachments, so the map has one entry per row.

### Deviations from the task file

- Size: Part A is 1112 hand-written lines (`data.go` 268, `seed.go` 355, `seed_test.go` 377,
  `image.go` 77, `seed.sql` 35) where the Parts table estimates ~600, and Part B is 504
  (`internal/httpapi/seed_test.go` 375, `cmd/microjira/seed.go` 51, `seed_test.go` 75) where it
  estimates ~380. The file sets are exactly the Files table's five per Part and no file was added
  beyond it; the overage is the repo's comment style plus the dataset transcription, which the task
  file says not to split further.
- The brief names a design spec (`.dsh/.state/design/028-seed.md`) only "when it exists"; that file
  does not exist for 028 and the task has no UI, so no frame spec was read. `docs/design/brief.md`
  §10.4 and §13 were read as text for the Timesheet order and the frame data (the frames themselves
  are 032's).
- No change to `internal/httpapi/harness_test.go` (see Decisions) and no test-file change beyond the
  two new files in the Files table.
- `docs/tasks/028-seed.md` and `docs/tasks/README.md` are edited (the Report and the status cell), as
  the worker rules require; they are not in the Files table.

### Acceptance criteria and their oracle

| AC | Proving test | Oracle |
|---|---|---|
| AC-1 | `internal/seed/seed_test.go` › `TestRun/fills_an_empty_database` | the Summary and the row counts of the task file's `Run` flow step 5, the five tables of `docs/spec/data-model.md`, and the file layout of A-5/A-12 (`attachments/<taskId>/<id>.png`, size = `size_bytes`) |
| AC-2 | `TestRun/derived_columns` | the Positions rule of `data-model.md` «Conventions», P-6 (`completed_at` iff Final), the `deadline_set_at` rule of P-16.2 and the task file's value rules table (`created_at` = now − 240 h) |
| AC-3 | `TestRun/refuses_when_a_project_exists`, `TestRun/second_run_refused` | P-22 («refuses to run when any Project exists»); the settings row and the Tasks/Columns tables are read back with plain SQL, and the attachments directory is checked through the root |
| AC-4 | `TestRun/keeps_time_zone_and_public_url` | seed.md «Settings written by the command» (time zone kept, public URL unchanged, notifications/digest/lead/quiet values) plus A-9/P-7: Moscow and Berlin are on different dates at `2026-10-13T21:30:00Z` |
| AC-5 | `TestGradientPNG` | seed.md «Images» and the task file's image rule: 1200×800, `#4dabf7` at (0, 0), `#1864ab` at (0, 799), the circle at (650, 300) differs from (0, 300) |
| AC-6 | `internal/httpapi/seed_test.go` › `TestSeedDerivedValues/projects_and_settings` | `api/openapi.yaml` `listProjects`/`getSettings` and seed.md «Expected derived values» (sidebar order, colors, per-Project Overdue 1); the Owner time zone written by the command |
| AC-7 | `TestSeedDerivedValues/agenda` | seed.md «Expected derived values» + P-8 ordering (overdue oldest first, today by time with date-only last, upcoming by date, timed before date-only) through `getAgenda` |
| AC-8 | `TestSeedDerivedValues/boards` | seed.md table rows and «Expected derived values» (checklists, Spent/Estimate, Attachment counts, `completedAt` now − 144 h) + `api/openapi.yaml` `Board`/`Card`/`Column` |
| AC-9 | `TestSeedDerivedValues/archive` | seed.md «Expected derived values» (Archive of «Дом») and the `ArchivePage` shape of `api/openapi.yaml`; the raw body of the two empty Projects is compared to `{"items":[],"nextCursor":null}` |
| AC-10 | `TestSeedDerivedValues/description_and_attachment` | seed.md Description B, transcribed independently in the test (`descriptionBWith`), the A-13 `usedInDescription` rule of `api/openapi.yaml#/components/schemas/Attachment`, and A-12 for the 200 `image/png` of 1200×800 |
| AC-11 | `TestSeedDerivedValues/timesheet` | brief §10.4 (the week table: 10 ч 55 мин total, 5 ч 10 мин Monday, the row order) and seed.md's Time entry table through `getTimesheet?week=2026-W42` |
| AC-12 | `cmd/microjira/seed_test.go` › `TestRunSeed` | A-5 (subcommand, usage error exit 2) and P-22; the Project count is read back through `store.CountProjects` |

Every criterion is proven by a test that reads either the API contract (`api/openapi.yaml` and the
generated models), the specs (seed.md, data-model.md, product.md, A-5/A-9/A-12/A-13) or the task
file's own value rules — not by the implementation's own constants. Description B is transcribed a
second time in the httpapi test so `data.go` cannot grade itself.

There is no visual criterion in this task (no UI), so the Report names no screenshot.

### Verification

`go tool task verify` on this tree, exit code 0:

```
task: [gen:check] … git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen   (clean)
task: [gen:check] … test -z "$(… git ls-files --others --exclude-standard -- …)"                      (clean)
task: [lint] golangci-lint run                 → 0 issues
task: [lint:web] biome ci .                    → Checked 168 files. No fixes applied.
task: [lint:web] tsc -b                        (clean)
task: [lint:web] node scripts/check-cyrillic.mjs  (clean)
task: [test] go test ./...                     → cmd/microjira, app, attachments, auth, backup, clock,
                                                 config, db, httpapi, markdown, reminders, security, seed,
                                                 spa, telegram, tz: ok
task: [test:web] vitest run                    → Test Files 53 passed (53), Tests 310 passed (310)
task: [build:web] vite build                   → built in 990ms
task: [build] go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version=c8eeeb1-dirty" \
              -o bin/microjira.exe ./cmd/microjira
```

The Part lines were run on their own as well:

```
# after Part A
go tool task gen:check                                                   clean
go tool task test:go:one PKG=./internal/seed RUN='TestRun|TestGradientPNG'   ok (5 subtests + TestGradientPNG)
go tool task verify                                                      exit 0 (third run, see below)
# after Part B
go tool task test:go:one PKG=./internal/httpapi RUN=TestSeedDerivedValues    ok (6 subtests)
go tool task test:go:one PKG=./cmd/microjira RUN=TestRunSeed                 ok (2 subtests)
go tool task verify                                                      exit 0
```

`TestSeedDerivedValues` was checked against a deliberately wrong expectation (the «Просрочено»
order flipped): the test failed with `overdue[0].title = "Купить краску", want "Оплатить
коммунальные услуги"`, so it reads live seeded data and is not vacuous; the flip was reverted.

Two verify runs before that one failed, and neither failure belongs to 028: `internal/backup/TestDaily`,
`internal/httpapi/TestListAttachments` and `internal/telegram/TestStartLinking` (run 1) and
`internal/telegram/TestRunSupervisor` + `TestStatusPrecedence` (run 2) failed during
`t.TempDir()` cleanup with `TempDir RemoveAll cleanup: unlinkat …: The directory is not empty`.
The same flakiness reproduces on the base ref with none of this branch's code:
`go test ./internal/telegram ./internal/backup -count=1` run three times on `main` failed run 3 in
`internal/backup/TestCleanupStale`, and the two affected packages pass on their own in this worktree
(`go test ./internal/httpapi -run TestListAttachments`, `go test ./internal/telegram -run
TestStartLinking`). The gate passes on re-run, on `main` and here.

### Follow-ups

- 032 calls `microjira seed` in the Playwright global setup and captures the brief §13 frames; 029
  documents `docker compose run --rm microjira seed` with the server stopped. The README was not
  touched here, as the task file says.
- The Windows `t.TempDir()` cleanup flakiness above is environmental and predates 028; it is not
  fixed here (it lives in the 001/007 test harnesses of other packages).
- `seed` writes no `reminder_log` row: every Deadline carries `deadline_set_at` = the seeding moment,
  so no already-past Reminder moment fires (P-16.2), and the timed Deadlines get their `before` and
  `due` Reminders from the next scheduler tick on. No seed rule covers that and 028 changes nothing
  about it.
- No reset or re-seed mode exists, by P-22 and the Out of scope list: a second run only refuses.

