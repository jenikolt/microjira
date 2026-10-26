# 051 — Auto-archive

## Context

P-13 (phase A) archives a Completed Task that has not changed for the Owner-set number of days, at local midnight in the Owner time zone. v1 has every piece around it. 021 archives by hand: `ArchiveTaskRow` and `ArchiveColumnTasks` in `internal/db/queries/archive.sql` set `archived_at`, `version = version + 1` and `updated_at`. 009 stores the settings (`internal/httpapi/settings.go`: `UpdateSettings`, `mergeSettings`, `anySettingsField`, `toAPISettings`) and gives `tz.LoadOwnerLocation`, `tz.LocalToday` and `tz.DeadlineAt`. 027 runs the daily backup loop (`internal/backup/daily.go`: exported `Tick`, `Loop` with a 30 s ticker), and `Serve` in `internal/app/app.go` starts it with the other loops on one `loops` WaitGroup (A-6). 028 seeds the demo data (`SeedUpdateSettings` in `internal/db/queries/seed.sql`). Every write that P-13 counts as a change already sets `tasks.updated_at` (a field edit, a move, Final → Final included, Restore); Time entries and uploads do not (data-model.md `tasks.version`). `UpdateTask` in `internal/httpapi/tasks.go` (013) already answers 409 `task_archived` before `mergeTaskPatch` checks `version`: that is the P-15 (phase A) order, and the contract does not say it yet.

This task is the first server task of the planning phases (P-1: they follow 032–034). It adds migration 00009, the setting `autoArchiveDays`, the package `internal/planning` with the pure cutoff (A-3), the loop `internal/autoarchive` (A-6), and the contract text for the P-15 order and the version bump of P-13. It is also the first task that moves blocks from `docs/spec/api-planned.md` into `api/openapi.yaml` (A-7, contract evolution). The web task of phase A uses `getSettings`, `updateSettings` (`autoArchiveDays`) and the existing 409 `task_archived` of `updateTask`. Phase R (Postpone from the web) has no server task: `updateTask` with only `deadlineDate` already keeps the time of day, recomputes `deadlineAt` and re-arms the Reminders.

## Goal

A Completed Task that has not changed for the Owner-set number of days is archived at local midnight, and the contract states that the Archived check comes before the version check (P-15, phase A).

## Dependencies

- 021, 028, 032, 033 and 034 are `done` (or their `task/NNN-slug` branches exist, AGENTS.md "Autopilot"). P-1 builds the planning phases after 032–034; open decision F-11 is settled: the Owner may drop 032–034 from the index row. Assumed facts:
  - `docs/spec/api-planned.md` holds blocks A/1…A/7 under "Phase A", "Task 051 Part A"; `docs/spec/data-model.md` "Planned changes (phases A–D)" holds the 00009 subsection.
  - `internal/db/queries/settings.sql` has `GetSettings` (`SELECT *`) and `UpdateSettings`; `internal/db/queries/seed.sql` has `SeedUpdateSettings`; `internal/db/queries/archive.sql` has `ArchiveTaskRow`, `ArchiveColumnTasks` and `ShiftTasksAfterPosition`.
  - `internal/httpapi/settings.go`: `UpdateSettings` validates, `anySettingsField(*apigen.SettingsPatch) bool` decides whether anything is written, `mergeSettings` writes in one transaction, `toAPISettings(store.Setting) apigen.Settings` maps the row.
  - `tz.LoadOwnerLocation(name string) (*time.Location, error)` (UTC for an empty name), `tz.LocalToday(loc, now) string`, `tz.DeadlineAt(date, timeOfDay string, loc) (time.Time, error)` (a timed value is that local moment; DST rules of A-9), `tz.LocalDateLayout`.
  - `clock.Clock` with `Now()`; `clock.NewFake`, `Set`, `Advance` for tests; `db.OpenDataDir(ctx, dir, clk, logger) (*db.Handle, error)` migrates a fresh data dir (`Handle.DB`, `Handle.Close`).
  - `internal/backup/daily.go` is the loop template: package constant `tickInterval = 30 * time.Second`, `Tick(ctx)` logs its own error, `Loop(ctx)` ticks once and then on a `time.NewTicker` until `ctx.Done()`.
  - `internal/app/services.go`: `Services` with one field per service, built in `NewServices(ctx, cfg, db, clk, logger)`; `internal/app/app.go` `Serve` runs each loop in a `loops.Add(1); go func() { defer loops.Done(); … }()` block on `loopCtx`.
  - Test helpers: `newTestAPI(t)` (`internal/httpapi/harness_test.go`, fake clock at `testNow` = 2026-10-14T08:00:00Z), `setTimeZone`, `createTask`, `patchTask`, `readStoredTask` (`tasks_test.go`); `seed.Run(ctx, db, root, clk)`; `internal/seed/seed_test.go` `newTestInstance`, `readSettings`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00009 and the setting `autoArchiveDays` in `getSettings` / `updateSettings` (P-13, P-18).
- The seed writes `auto_archive_days = 7` (seed.md "Settings written by the command").
- The contract text of blocks A/1…A/7, including the P-15 (phase A) order and the version bump of auto-archive, and a regression test for the order.
- `planning.AutoArchiveCutoff` in the new package `internal/planning`.
- The loop `internal/autoarchive` (`Tick`, `Loop`), its two queries, and its wiring in `internal/app`.
- The status marks of this task in `docs/spec/data-model.md` and `docs/spec/architecture.md`.

## Out of scope

- The Settings section «Архив», the notification «Задача ушла в архив. Изменения не сохранены.» and the switch of the Task modal to the Archived view — the web task of phase A.
- Postpone from the web (P-7, phase R) — the web task of phase R; no server change.
- Tags and Importance — 052. The Day plan — 053, 054. Every later planning field — 055–062.
- A change to manual archive («В архив», «Архивировать все», `restoreTask`) — none; they stay as 021 built them.
- Listing the "Always sent" properties in `required` — later: the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00009_auto_archive.sql` | create | A | `settings.auto_archive_days`, `settings.last_auto_archive_date` |
| `internal/db/queries/settings.sql` | modify | A | `UpdateSettings` also writes `auto_archive_days` |
| `internal/db/queries/seed.sql` | modify | A | `SeedUpdateSettings` also writes `auto_archive_days = 7` |
| `api/openapi.yaml` | modify | A | blocks A/1…A/7 |
| `docs/spec/api-planned.md` | modify | A | the moved blocks leave their headings and the "Moved into" line |
| `internal/httpapi/settings.go` | modify | A | `toAPISettings`, `mergeSettings`, `anySettingsField` |
| `internal/httpapi/settings_test.go` | modify | A | AC-1 |
| `internal/httpapi/tasks_test.go` | modify | A | AC-2 |
| `internal/seed/seed_test.go` | modify | A | AC-3 |
| `docs/spec/data-model.md` | modify | A | status of 00009 |
| `internal/db/queries/archive.sql` | modify | B | `AutoArchiveTasks`, `SetLastAutoArchiveDate` |
| `internal/planning/archive.go` | create | B | package doc, `AutoArchiveCutoff` |
| `internal/planning/archive_test.go` | create | B | AC-6 |
| `internal/autoarchive/autoarchive.go` | create | B | `Service`, `New`, `Tick`, `Loop` |
| `internal/autoarchive/autoarchive_test.go` | create | B | AC-4, AC-5, AC-7, AC-8 |
| `internal/app/services.go` | modify | B | field `AutoArchive`, built in `NewServices` |
| `internal/app/app.go` | modify | B | one loop block for `AutoArchive.Loop` |
| `docs/spec/architecture.md` | modify | A, B | status marks of this task (A: A-7 contract evolution; B: A-3, A-6) |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/settings.sql.go`, `internal/db/store/seed.sql.go`, `internal/db/store/archive.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks A/1…A/7 of `docs/spec/api-planned.md` (Phase A, Task 051 Part A) into `api/openapi.yaml`, each at the place its heading names, in the listed order. They add:

- schema `AutoArchiveDays`: `int32` enum 0, 3, 7, 14, 30 (`x-enum-varnames` Never, Days3, Days7, Days14, Days30; 0 = «Никогда»);
- `Settings.autoArchiveDays`: always sent, not in `required` (Go: a value, not a pointer); `SettingsPatch.autoArchiveDays`: optional; a value outside the enum is 400 `invalid_format` from the request validator;
- new descriptions of `getSettings` and `updateSettings` (the setting; a change applies at the next local midnight);
- the new description of `updateTask`: an Archived Task answers 409 `task_archived`, and this check comes before the version check;
- the new description of `Task.version`: auto-archive raises it.

No new operation, error code or field code.

### Database

Migration `internal/db/migrations/00009_auto_archive.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00009, copied verbatim below `-- +goose Up`. It adds `settings.auto_archive_days` (`NOT NULL DEFAULT 7`, CHECK 0/3/7/14/30) and `settings.last_auto_archive_date` (a local date; NULL = no check yet).

| Query | File | Kind | Purpose |
|---|---|---|---|
| `UpdateSettings` | `settings.sql` | `:exec`, modify | also sets `auto_archive_days = ?` |
| `SeedUpdateSettings` | `seed.sql` | `:exec`, modify | also sets `auto_archive_days = 7` |
| `AutoArchiveTasks` | `archive.sql` | `:execrows`, new | archives every Completed, not Archived Task changed before the cutoff |
| `SetLastAutoArchiveDate` | `archive.sql` | `:exec`, new | records the local date of the check |

```sql
-- name: AutoArchiveTasks :execrows
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE completed_at IS NOT NULL AND archived_at IS NULL AND updated_at < sqlc.arg(cutoff);

-- name: SetLastAutoArchiveDate :exec
UPDATE settings SET last_auto_archive_date = ?, updated_at = ? WHERE id = 1;
```

`AutoArchiveTasks` changes no Position (like `ArchiveTaskRow`): an Archived Task keeps its slot in its Column.

### Auto-archive rules (P-13, A-6, A-9)

`planning.AutoArchiveCutoff(today string, days int, loc *time.Location) (int64, error)` = the Unix ms of `tz.DeadlineAt(today − days, "00:00", loc)`: 00:00 of the local date `days` days before today. Date arithmetic runs on `YYYY-MM-DD` strings in UTC (`time.Parse(tz.LocalDateLayout, …)` and `AddDate`), so no DST transition shifts the date. A Task is archived when `updated_at < cutoff` (N = 7: changed 8 Oct 23:59 local → archived by the check of 16 Oct; changed 9 Oct 00:00 → not, P-13).

`autoarchive.New(db *sql.DB, clk clock.Clock, logger *slog.Logger) *Service`; package constant `tickInterval = 30 * time.Second`. `Tick(ctx) (archived int64, err error)` logs its own error and does, in this order:

1. `GetSettings`; `loc := tz.LoadOwnerLocation(settings.TimeZone)`; `today := tz.LocalToday(loc, clock.Now())`.
2. `last_auto_archive_date == today` → return 0.
3. `last_auto_archive_date IS NULL` → `SetLastAutoArchiveDate(today)`, return 0 (the first tick after the upgrade or on a fresh Instance only records the date: P-13 "the first midnight after the upgrade").
4. `auto_archive_days == 0` («Никогда») → `SetLastAutoArchiveDate(today)`, return 0.
5. `cutoff := planning.AutoArchiveCutoff(today, days, loc)`; in one transaction `n := AutoArchiveTasks(archived_at = now, updated_at = now, cutoff)` and `SetLastAutoArchiveDate(today)`; log `n` at info when it is above 0; return `n`.

`Loop(ctx)` runs `Tick` once, then on every tick of `tickInterval` until `ctx.Done()`; errors are already logged and never end the loop. Because the marker is a local date, the check runs at the first tick of each local date (00:00:00–00:00:30), and after downtime at the first tick of that day; the result is the same, because the cutoff depends only on today. A change of `autoArchiveDays` during the day applies at the next local midnight: `updateSettings` does not touch the marker.

Wiring: `Services.AutoArchive *autoarchive.Service`, built in `NewServices` with `autoarchive.New(db, clk, logger)`; `Serve` runs `services.AutoArchive.Loop(loopCtx)` in one more `loops.Add(1)` block, so the deferred `loops.Wait()` covers it before the database closes (A-6).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — setting and contract | 1–10 | AC-1–AC-3 | 11 (≈ 300 lines) |
| B — the loop | 11–18 | AC-4–AC-8 | 8 (≈ 450 lines) |

Commits: `feat(settings): add the auto-archive setting and the P-15 order to the contract [task-051 part A]`, `feat(archive): archive Completed Tasks at local midnight [task-051 part B]`.

- After A: `autoArchiveDays` is stored, read and seeded; the contract states the P-15 order; nothing archives by itself yet; verify is green.
- After B: the loop archives at the first tick of each local date and stops with the other loops; verify is green; the Report is written.

## Steps

Part A — setting and contract

1. Move blocks A/1…A/7 from `docs/spec/api-planned.md` (Phase A, Task 051 Part A) into `api/openapi.yaml`, each where its heading says, byte for byte. In `api-planned.md` each moved block leaves its heading line and the one line "Moved into `api/openapi.yaml` by task 051 Part A.".
2. Create `internal/db/migrations/00009_auto_archive.sql`: the line `-- +goose Up`, then the SQL block of data-model.md 00009 copied verbatim.
3. In `internal/db/queries/settings.sql` add `auto_archive_days = ?` to `UpdateSettings`; in `internal/db/queries/seed.sql` add `auto_archive_days = 7` to `SeedUpdateSettings`. Run `go tool task gen`.
4. In `internal/httpapi/settings.go`: `toAPISettings` sets `AutoArchiveDays: apigen.AutoArchiveDays(row.AutoArchiveDays)`; `mergeSettings` writes `patch.AutoArchiveDays` when it is not nil and keeps the stored value otherwise; `anySettingsField` returns true for it (else a patch with only this field is a silent no-op).
5. In `internal/httpapi/settings_test.go` extend `TestGetSettings` and `TestUpdateSettings` with the AC-1 cases.
6. In `internal/httpapi/tasks_test.go` add `TestUpdateTaskArchivedBeforeVersion` (AC-2). The code order already holds; if the test fails, move the Archived check in `UpdateTask` before `mergeTaskPatch`.
7. In `internal/seed/seed_test.go` add the subtest `writes_auto_archive_days` to `TestRun` (AC-3); extend `readSettings` with the column.
8. In `docs/spec/data-model.md` replace "Status: planned (task 051 Part A)" of 00009 with "Status: built (task 051)".
9. In `docs/spec/architecture.md` replace the marks of the A-7 contract evolution that name task 051: `(phases A–D, planned: task 051)` → `(phases A–D, built: task 051)` and "Status: planned (task 051 Part A)" → "Status: built (task 051)".
10. Run the Verify lines of Part A.

Part B — the loop

11. In `internal/db/queries/archive.sql` add `AutoArchiveTasks` and `SetLastAutoArchiveDate` exactly as in Contracts; run `go tool task gen`.
12. Create `internal/planning/archive.go`: the package comment (pure planning rules of the phases A–D: no database, no clock, no I/O; "now" and "today" are parameters; A-3) and `AutoArchiveCutoff`. Create `internal/planning/archive_test.go` with `TestAutoArchiveCutoff` (AC-6).
13. Create `internal/autoarchive/autoarchive.go` with `Service`, `New`, `Tick` and `Loop` as in Contracts. Read the settings, run the two writes of rule 5 in one `BeginTx` transaction through `store.New(db).WithTx(tx)`, and roll back on any error.
14. Create `internal/autoarchive/autoarchive_test.go`: `TestTick` (AC-4, AC-5, AC-7) and `TestLoop` (AC-8) on `db.OpenDataDir(t.Context(), t.TempDir(), clk, logger)` with `clock.NewFake`; Tasks and the settings row are written by SQL in the test (the AC-7 subtest seeds with `seed.Run` on an `os.OpenRoot(t.TempDir())`). Close the handle and the root in `t.Cleanup`.
15. In `internal/app/services.go` add `AutoArchive *autoarchive.Service` to `Services` and build it in `NewServices`.
16. In `internal/app/app.go` add one `loops.Add(1)` block that runs `services.AutoArchive.Loop(loopCtx)`, next to the backup loop.
17. In `docs/spec/architecture.md` replace the remaining marks that name task 051 (A-3 `internal/planning/` and `internal/autoarchive/`, A-6 `autoarchive` loop): `(phase A, planned: task 051)` → `(phase A, built: task 051)`.
18. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

- AC-1 (Part A): `getSettings` on a fresh Instance answers `autoArchiveDays` 7; `updateSettings {autoArchiveDays: 14}` answers 200 with 14, and `getSettings` then answers 14; `updateSettings {autoArchiveDays: 5}` answers 400 `validation_failed` with `errors.autoArchiveDays` = `invalid_format` and stores nothing. Oracle: blocks A/1…A/3 in `api/openapi.yaml`, data-model.md 00009 (DEFAULT 7, CHECK). Proof: `internal/httpapi/settings_test.go` `TestGetSettings`, `TestUpdateSettings`.
- AC-2 (Part A): an Archived Task with `version` 3: `updateTask {version: 2, title: "Новое"}` answers 409 `task_archived`, not `version_conflict`; the stored row keeps its Title, `version` 3 and `updated_at`. Oracle: P-15 (phase A), block A/6. Proof: `internal/httpapi/tasks_test.go` `TestUpdateTaskArchivedBeforeVersion`.
- AC-3 (Part A): on a database whose `settings.auto_archive_days` is 30 before the command, `seed.Run` leaves 7. Oracle: seed.md "Settings written by the command" («Архивировать выполненные задачи» «Через 7 дней»). Proof: `internal/seed/seed_test.go` `TestRun/writes_auto_archive_days`.
- AC-4 (Part B): Owner time zone Europe/Moscow, `autoArchiveDays` 7, marker `2026-10-15`; Completed Task 1 with `updated_at` 2026-10-08T20:59:00Z (8 Oct 23:59 local) and Completed Task 2 with `updated_at` 2026-10-08T21:00:00Z (9 Oct 00:00 local). `Tick` at 2026-10-15T21:00:10Z (16 Oct 00:00:10 local) returns 1 and archives only Task 1, with `archived_at` = `updated_at` = now and `version` + 1; the marker becomes `2026-10-16`. A second `Tick` at 2026-10-15T21:00:40Z returns 0 and changes no row. Oracle: P-13 (phase A) example (N = 7, 8 Oct → the midnight that starts 16 Oct) and its version rule. Proof: `internal/autoarchive/autoarchive_test.go` `TestTick/archives_before_the_cutoff`.
- AC-5 (Part B): in the AC-4 setup, a Task that is not Completed (same old `updated_at`) stays unchanged, and an already Archived Task keeps its `archived_at` and `version`; with `autoArchiveDays` 0 a `Tick` on a new local date archives nothing and sets the marker to today; with a NULL marker a `Tick` archives nothing and sets the marker to today. Oracle: P-13 (phase A) «Никогда» and "the first midnight after the upgrade". Proof: `internal/autoarchive/autoarchive_test.go` `TestTick/untouched_rows`, `TestTick/never`, `TestTick/first_tick`.
- AC-6 (Part B): `AutoArchiveCutoff("2026-10-16", 7, Europe/Moscow)` = 1791493200000 (2026-10-08T21:00:00Z); in Europe/Berlin, whose clocks move forward on 2026-03-29, `AutoArchiveCutoff("2026-04-05", 7, Berlin)` = 2026-03-28T23:00:00Z (00:00 CET of 29 Mar) and `AutoArchiveCutoff("2026-04-06", 7, Berlin)` = 2026-03-29T22:00:00Z (00:00 CEST of 30 Mar). Oracle: P-13 (phase A) "before 00:00 of the local date N days before today", A-9. Proof: `internal/planning/archive_test.go` `TestAutoArchiveCutoff`.
- AC-7 (Part B): a database seeded at the reference now 2026-10-14T08:00:00Z with the marker set to `2026-10-13`: `Tick` returns 0 and sets the marker to `2026-10-14`; «Демонтаж старой плитки» (`updated_at` = now − 144 h) keeps `archived_at` NULL, so the Archive of «Дом» still holds only «Вызвать мастера по стиральной машине». Oracle: seed.md "Expected derived values", "Auto-archive (phase A)". Proof: `internal/autoarchive/autoarchive_test.go` `TestTick/seeded_database`.
- AC-8 (Part B): `Loop` ticks once at start (a NULL marker becomes today) and returns within 5 s after its context is cancelled; `NewServices` builds `Services.AutoArchive`, and `Serve` runs its `Loop` in the `loops` WaitGroup that is waited for before the database closes. Oracle: A-6 (loops started and stopped by `internal/app`; the reviewer checks the `app.go` block). Proof: `internal/autoarchive/autoarchive_test.go` `TestLoop`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetSettings|TestUpdateSettings|TestUpdateTask'
go tool task test:go:one PKG=./internal/seed RUN=TestRun
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planning RUN=TestAutoArchiveCutoff
go tool task test:go:one PKG=./internal/autoarchive RUN='TestTick|TestLoop'
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md 00009 below the `-- +goose Up` line (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks A/1…A/7: only their headings and the "Moved into `api/openapi.yaml` by task 051 Part A." lines remain; `api/openapi.yaml` holds the blocks byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `grep -nE 'planned(: | \()task 051' docs/spec/data-model.md docs/spec/architecture.md` finds nothing: the subsections and marks of this task say "built (task 051)" or "built: task 051".
- `internal/planning` imports neither `database/sql`, `internal/db/…` nor `internal/clock`.

## Notes for the worker

- A-9: never call `time.Now()`; the loop reads `clock.Now()` once per `Tick`; tests use one `clock.Fake`. The Owner location comes from `tz.LoadOwnerLocation`, never `time.Local`; "today" is `tz.LocalToday`.
- Close every DB handle and `os.Root` in `t.Cleanup` (Windows cannot delete open files).
- Use distinct `sqlc.arg` names for a nullable and a non-null column: one name used for both is typed `NullInt64` for both (`archived_at` is nullable, `updated_at` and the cutoff are not).
- `Settings.autoArchiveDays` is "Always sent": `toAPISettings` must set it. It stays out of `required` until the contract close (docs/spec/api-planned.md, "Contract close"); do not add it to `required`.
- The blocks moved from `api-planned.md` are copied contract text, not hand-written lines: they do not count in the budget, and their oracle is the byte-identical move. Part A moves ≈ 55 YAML lines (each appears twice in the diff: added to `openapi.yaml`, removed from `api-planned.md`).
- `updated_at < cutoff` is strict: a change at exactly 00:00 of the cutoff date keeps the Task on the Board (AC-4, Task 2).
- `AutoArchiveTasks` runs once per local date; do not add a per-Task loop or a query per Task.
- Do not change `ArchiveTaskRow`, `ArchiveColumnTasks` or `restoreTask`: manual archive stays as 021 built it (P-13).
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A — setting and contract (`716d6f7`):

- `api/openapi.yaml`: blocks A/1…A/7 moved from `docs/spec/api-planned.md`, each where its heading says, byte-identical (checked by a script: every block text of the original Part A section is a substring of the new `openapi.yaml`). `api-planned.md` keeps each heading and the line "Moved into `api/openapi.yaml` by task 051 Part A.".
- `internal/db/migrations/00009_auto_archive.sql`: `-- +goose Up` plus the 00009 block of `data-model.md`, written by extracting the block; `diff` against the spec is empty.
- `UpdateSettings` writes `auto_archive_days`; `SeedUpdateSettings` writes `auto_archive_days = 7`. Code regenerated by `go tool task gen`.
- `internal/httpapi/settings.go`: `toAPISettings` sends `autoArchiveDays`; `mergeSettings` merges it and leaves the marker alone; `anySettingsField` counts it.
- Tests: `TestGetSettings` (default 7, and `defaultSettingsJSON` now carries `"autoArchiveDays":7`), `TestUpdateSettings/auto_archive_days`, `TestUpdateTaskArchivedBeforeVersion`, `TestRun/writes_auto_archive_days` (`readSettings` reads the column; `keeps_time_zone_and_public_url` expects 7).
- Status marks: data-model.md 00009 "Status: built (task 051)"; architecture.md A-7 contract evolution "built: task 051" and "Status: built (task 051)".

Part B — the loop:

- `internal/db/queries/archive.sql`: `AutoArchiveTasks` (`:execrows`) and `SetLastAutoArchiveDate` (`:exec`), exactly as in Contracts; regenerated.
- `internal/planning/archive.go`: package doc (A-3) and `AutoArchiveCutoff`.
- `internal/autoarchive/autoarchive.go`: `Service`, `New`, `Tick`, `Loop`, `tickInterval = 30 * time.Second`; rules 1–5 of Contracts in order; rule 5 runs both writes in one `BeginTx` transaction through `store.New(db).WithTx(tx)`.
- `internal/app/services.go`: `Services.AutoArchive`, built by `autoarchive.New(db, clk, logger)`; `internal/app/app.go`: one more `loops.Add(1)` block next to the backup loop, so the deferred `loops.Wait()` covers it before the database closes.
- architecture.md A-3 and A-6 marks: "(phase A, built: task 051)".

### Decisions

- `AutoArchiveCutoff` answers an error for a negative `days` and for a `today` that is not `YYYY-MM-DD` (the contract names no such input; the conservative choice is an error, which `Tick` logs, over a silent cutoff).
- `Tick` records the marker for rules 3 and 4 outside a transaction: each is one statement, so a transaction adds nothing.
- The marker write sets `settings.updated_at = now`, as `SetLastAutoArchiveDate` of Contracts says.
- `autoarchive_test.go` is an internal test (`package autoarchive`), like `internal/seed/seed_test.go`; Tasks and settings are written by SQL, the AC-7 subtest seeds with `seed.Run` on an `os.OpenRoot(t.TempDir())`.
- Internal names of the task file matched the code; no rename was needed.

### Deviations

- Commit budget overrun in Part B (`e852881`). The commit adds 737 hand-written lines (794 with this Report; the generated `internal/db/store/archive.sql.go` is excluded): `internal/autoarchive/autoarchive_test.go` 445, `internal/autoarchive/autoarchive.go` 162, `internal/planning/archive.go` + `archive_test.go` 104, the other files 26. The AGENTS.md "Budget" limit is about 500 lines; the Parts table estimated about 450. The cause is `autoarchive_test.go`: the SQL fixtures (Board, Columns, Tasks with set `updated_at`, `archived_at` and `version`, the settings row with the time zone, `auto_archive_days` and the marker) and the row-reading helpers that AC-4, AC-5, AC-7 and AC-8 need. The Parts rule (one commit per Part) does not allow a split of Part B, so the Owner accepts or rejects the overrun.
- Repair (attempt 2): the first Report said "None" here and did not give the overrun above; this entry replaces it. No code changed in the repair.

Manual archive (`ArchiveTaskRow`, `ArchiveColumnTasks`, `restoreTask`) is unchanged; no web file changed except the regenerated `web/src/api/gen`.

### Follow-ups

- The web task of phase A (070) uses `autoArchiveDays` of `getSettings` / `updateSettings` and the existing 409 `task_archived`.
- `Settings.autoArchiveDays` moves into `required` at the contract close (`docs/spec/api-planned.md`, "Contract close").

### Oracles

| AC | Oracle (independent of this session) | Pinning test |
|---|---|---|
| AC-1 | `api/openapi.yaml` blocks A/1…A/3 and the generated request validator (enum 0/3/7/14/30 → 400 `invalid_format`); data-model.md 00009 (`DEFAULT 7`, `CHECK`) | `internal/httpapi/settings_test.go` `TestGetSettings`, `TestUpdateSettings/auto_archive_days` |
| AC-2 | P-15 (phase A) and block A/6 of `api/openapi.yaml` (Archived check before the version check) | `internal/httpapi/tasks_test.go` `TestUpdateTaskArchivedBeforeVersion` |
| AC-3 | seed.md "Settings written by the command" («Через 7 дней») | `internal/seed/seed_test.go` `TestRun/writes_auto_archive_days` |
| AC-4 | P-13 (phase A) example (N = 7: changed 8 Oct 23:59 → archived at the midnight that starts 16 Oct; 9 Oct 00:00 → not) and its version rule; block A/7 | `internal/autoarchive/autoarchive_test.go` `TestTick/archives_before_the_cutoff` |
| AC-5 | P-13 (phase A) «Никогда» and "the first midnight after the upgrade"; data-model.md `tasks` CHECKs (only Completed Tasks can be Archived) | `TestTick/untouched_rows`, `TestTick/never`, `TestTick/first_tick` |
| AC-6 | P-13 (phase A) "before 00:00 of the local date N days before today"; A-9 and the IANA tz data of Go (Berlin DST on 2026-03-29) | `internal/planning/archive_test.go` `TestAutoArchiveCutoff` |
| AC-7 | seed.md "Expected derived values", "Auto-archive (phase A)" (no seed Task qualifies; «Демонтаж старой плитки» changed 144 h ago; Archive of «Дом» = «Вызвать мастера по стиральной машине») | `TestTick/seeded_database` |
| AC-8 | A-6 (loops started and stopped by `internal/app` on one WaitGroup waited for before the database closes); the Owner checks the `internal/app/app.go` block | `TestLoop` |

No acceptance criterion is visual, so there are no screenshots.

### Verify

Part A and Part B Verify lines all pass: `go tool task gen:check`, the `test:go:one` lines of each Part, `go tool task verify`. DoD checks: the migration `diff` is empty; `grep -nE 'planned(: | \()task 051' docs/spec/data-model.md docs/spec/architecture.md` finds nothing; `internal/planning` imports neither `database/sql`, `internal/db/…` nor `internal/clock`.
