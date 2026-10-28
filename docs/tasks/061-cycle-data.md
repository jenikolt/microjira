# 061 — Cycle data and prediction

## Context

P-29 (phase D) adds the Settings section «Цикл» (P-18), off by default, with the switch «Учитывать цикл»: the Owner records period start dates, each with an optional end date, and the fields «Обычная длина цикла» and «Обычная длительность» stand in until 3 cycles are recorded (a cycle is recorded once the next start is logged, so 3 cycles need 4 starts). The Instance predicts the next 3 cycles from the median of the last 3–6 cycle lengths, ignores cycles longer than 99 days, and gives a predicted start a band of ±1 day (standard deviation below 1.5 days) or ±2 days; the band gives no Tags. The mapping «Дни менструации → тег …» and the optional «За N дней до начала → тег …» lets recorded and predicted dates carry Tags like Day rules (P-24). «Удалить все данные цикла», after a confirm, deletes the Cycle data from the database at once. ADR 0007 keeps the data local: the Bot never shows it, backups hold it (README says so and recommends HTTPS or a VPN), and the delete runs VACUUM so freed pages keep no Cycle data. The seed has no Cycle data (P-22 phase D).

Nothing of this exists yet. The pieces it builds on: the global Tags of 052 (`internal/httpapi/tags.go`, `internal/db/queries/tags.sql`, the delete dialog counts `taskCount` and `dayRuleCount` of 052 and 053 Part B, P-23); the pure planning package of 054 Part A (`internal/planning`: `AddDays`, the Day rule Calendar); the backups of 027 (`internal/backup`: the daily copy, the full archive) and the `pre-migrate-*` copies of 002 (`internal/db/migrate.go`). This task adds the pure prediction (`planning.PredictCycle`, `planning.CycleDays`), migration 00016 (the `cycle_*` settings, `cycle_periods`, `plan_conflicts`), the Cycle API with the delete and VACUUM, `Tag.usedByCycle` and the README paragraph. The Cycle gives no Tags to dates yet and no write records a Conflict: both are task 062.

## Goal

The Owner can record the Cycle through the API, the Instance predicts the next 3 periods, and «Удалить все данные цикла» erases the Cycle data from the database file.

## Dependencies

- 060 is `done` (or its branch `task/060-statistics-server` exists), and through it 051–059. Assumed facts:
  - `tags` (052 Part A); `ListTags` and `GetTag` in `internal/db/queries/tags.sql` answer `task_count` (052) and `day_rule_count` (053 Part B); the Tag mapper `toAPITag` in `internal/httpapi/tags.go` builds `apigen.Tag` for `listTags`, `createTag` and `updateTag`; `deleteTag` there deletes the row (052 Part A).
  - `planning.AddDays(date string, n int) string` in `internal/planning/dates.go` (054 Part A).
  - `*Server` holds `db *sql.DB`, `q *store.Queries`, `clock`, `inTx` (`internal/httpapi/tx.go`) and `ownerLocation` (`internal/httpapi/settings.go`); `Validation(map[string]apigen.FieldCode)` and `NotFound()` build the Problems (`internal/httpapi/problem.go`); `GetSettings` (`internal/db/queries/settings.sql`) is `SELECT *`.
  - The harness `newTestAPI(t)` (`internal/httpapi/harness_test.go`: fake clock at 2026-10-14T08:00:00Z, fields `db`, `dataDir`), `TestSeedDerivedValues` with `seed.Run` in `internal/httpapi/seed_test.go` (028).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Part A: `planning.PredictCycle` and `planning.CycleDays` (pure).
- Part B: migration 00016; blocks D/1…D/6 (the tag `cycle`; `getCycle`, `updateCycle`, `deleteCycleData`, `createCyclePeriod`, `updateCyclePeriod`, `deleteCyclePeriod`; the parameter `PeriodId`; the Cycle schemas; `Tag.usedByCycle`; the `deleteTag` sentence); `internal/db/queries/cycle.sql`; `internal/httpapi/cycle.go`; the delete with VACUUM; the README paragraph; the seed test of "no Cycle data".

## Out of scope

- Cycle Tags on dates, the binding of the mapped Tags, `DayPlan.predictedTagIds`, Cycle Tags in the Plan draft — task 062 Part A.
- Recording Conflicts on a Cycle write, ending them, `listPlanConflicts` and the Digest line «В плане есть конфликты» — task 062 Part B. The descriptions of block D/2 already say that the Cycle writes record Conflicts; until 062 Part B no `plan_conflicts` row is written (only `deleteCycleData` deletes them).
- The Settings section «Цикл», the period list, the mapping selects, the confirm of «Удалить все данные цикла», the part «настройках цикла» of the Tag delete dialog and the «≈» mark of the Day plan header — the web task of phase D.
- A CSV import of Cycle data (P-1 Later) — later.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/planning/cycle.go` | create | A | `Period`, `Prediction`, `PredictCycle`, `CycleMapping`, `CycleDays` |
| `internal/planning/cycle_test.go` | create | A | `TestPredictCycle`, `TestCycleDays` |
| `internal/db/migrations/00016_cycle.sql` | create | B | `settings.cycle_*`, `cycle_periods`, `plan_conflicts` |
| `internal/db/queries/cycle.sql` | create | B | the Cycle queries |
| `internal/db/queries/tags.sql` | modify | B | `used_by_cycle` in `ListTags` and `GetTag` |
| `internal/httpapi/cycle.go` | create | B | the six Cycle operations |
| `internal/httpapi/cycle_test.go` | create | B | `TestCyclePeriods`, `TestCycleSettings`, `TestCycleDelete`, `TestCycleTagMapping` |
| `internal/httpapi/tags.go` | modify | B | `Tag.usedByCycle` in `toAPITag` |
| `internal/httpapi/seed_test.go` | modify | B | subtest `cycle` |
| `api/openapi.yaml` | modify | B | blocks D/1…D/6 |
| `docs/spec/api-planned.md` | modify | B | blocks D/1…D/6 moved out |
| `README.md` | modify | B | backups hold Cycle data; HTTPS or a VPN (ADR 0007) |
| `docs/spec/data-model.md` | modify | B | 00016 and the planned summary tables "Status: built (task 061)" |
| `docs/spec/architecture.md` | modify if needed | B | the marks of task 061 read "built" |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/cycle.sql.go`, `internal/db/store/tags.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks D/1…D/6 of `docs/spec/api-planned.md` (Phase D, Task 061 Part B) into `api/openapi.yaml`, in the listed order, each to the place its heading names. They add:

- the tag `cycle`;
- `getCycle` `GET /cycle` → 200 `Cycle`; `updateCycle` `PATCH /cycle` (`CyclePatch`) → 200 `Cycle`, 400, 404; `deleteCycleData` `DELETE /cycle` → 204;
- `createCyclePeriod` `POST /cycle/periods` (`CyclePeriodCreate`) → 201 `CyclePeriod`, 400; `updateCyclePeriod` `PATCH /cycle/periods/{periodId}` (`CyclePeriodPatch`) → 200 `CyclePeriod`, 400, 404; `deleteCyclePeriod` `DELETE /cycle/periods/{periodId}` → 204, 404; every operation also lists 401 and 500;
- the path parameter `PeriodId`;
- the schemas `Cycle` (`enabled`, `usualLengthDays`, `usualPeriodDays`, `periodTagId`, `preTagId`, `preDays`, `periods`, `prediction`), `CyclePatch` (all optional; `usualLengthDays` 15–99, `usualPeriodDays` 1–14, `preDays` 1–14; `periodTagId`, `preTagId` and `preDays` clearable with `null` through `nullable.Nullable`), `CyclePeriod`, `CyclePeriodCreate`, `CyclePeriodPatch` (`endDate` clearable), `CyclePrediction` (`cycleLengthDays`, `periodDays`, `recordedCycles`, `bandDays`, `periods`) and `PredictedPeriod`;
- `Tag.usedByCycle` (boolean; always sent, optional in the schema until the contract close, `docs/spec/api-planned.md`, "Contract close");
- in `deleteTag` the sentence "It is also cleared from the Cycle mapping."; its `Rules:` line becomes `Rules: P-23, P-24, P-29.`.

No new error code: `in_future`, `duplicate`, `out_of_range`, `invalid_format` and `not_found` exist.

### Database

Migration `internal/db/migrations/00016_cycle.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00016, copied verbatim below `-- +goose Up`.

`internal/db/queries/cycle.sql`:

| Query | Kind | SQL / purpose |
|---|---|---|
| `UpdateCycleSettings` | `:exec` | `UPDATE settings SET cycle_enabled = ?, cycle_usual_length_days = ?, cycle_usual_period_days = ?, cycle_period_tag_id = ?, cycle_pre_tag_id = ?, cycle_pre_days = ?, updated_at = ? WHERE id = 1` |
| `ResetCycleSettings` | `:exec` | the 00016 defaults: `cycle_enabled = 0, cycle_usual_length_days = 28, cycle_usual_period_days = 5, cycle_period_tag_id = NULL, cycle_pre_tag_id = NULL, cycle_pre_days = NULL, updated_at = ?` |
| `ListCyclePeriods` | `:many` | `SELECT * FROM cycle_periods ORDER BY start_date DESC` (newest start first; reversed for the prediction) |
| `GetCyclePeriod` | `:one` | `SELECT * FROM cycle_periods WHERE id = ?` |
| `GetCyclePeriodIDByStart` | `:one` | `SELECT id FROM cycle_periods WHERE start_date = ?` (the `duplicate` check) |
| `InsertCyclePeriod` | `:one` | `INSERT INTO cycle_periods (start_date, end_date, created_at, updated_at) VALUES (?, ?, ?, ?) RETURNING *` |
| `UpdateCyclePeriod` | `:one` | `UPDATE cycle_periods SET start_date = ?, end_date = ?, updated_at = ? WHERE id = ? RETURNING *` |
| `DeleteCyclePeriod` | `:execrows` | `DELETE FROM cycle_periods WHERE id = ?` (0 rows → 404) |
| `DeleteAllCyclePeriods` | `:exec` | `DELETE FROM cycle_periods` |
| `DeleteAllPlanConflicts` | `:exec` | `DELETE FROM plan_conflicts` |

`ListTags` and `GetTag` (`tags.sql`) gain `CAST(EXISTS (SELECT 1 FROM settings AS s WHERE s.id = 1 AND (s.cycle_period_tag_id = tg.id OR s.cycle_pre_tag_id = tg.id)) AS INTEGER) AS used_by_cycle` (`tg` is the alias of `tags` in the 052 queries). `GetSettings` (`SELECT *`) carries the six new columns without a change.

### Prediction (`planning.PredictCycle`, P-29, F-3, F-13)

`PredictCycle(periods []Period, usualLength, usualPeriod int, today string) Prediction`, with `Period{Start, End string}` (`End` "" = not recorded), `Prediction{CycleLengthDays, PeriodDays, RecordedCycles, BandDays int; Periods []PredictedPeriod}` and `PredictedPeriod{Start, End string}`. All dates are local `YYYY-MM-DD` strings; no clock, no location.

1. Sort the periods by `Start`. No period → the zero `Prediction` (the API answers `prediction: null`).
2. Lengths = the days between consecutive starts; drop every length above 99. `RecordedCycles` = the number of lengths left.
3. `RecordedCycles` ≥ 3 → `CycleLengthDays` = the median of the last (up to) 6 lengths; for an even count the mean of the two middle values, rounded half up to whole days. `BandDays` = 1 when the population standard deviation of those lengths is below 1.5, else 2. `RecordedCycles` < 3 → `CycleLengthDays` = `usualLength`, `BandDays` = 2 (P-29: the usual length stands in, so no standard deviation applies and the band is the wider ±2 days).
4. `PeriodDays` (P-29, F-3 (a)): when `RecordedCycles` ≥ 3 and at least 3 recorded periods have an end date, the median of the lengths (`End` − `Start` + 1 days) of the last (up to) 6 of them, rounded as in step 3; else `usualPeriod` («Обычная длительность» stands in until 3 cycles are recorded).
5. Predicted periods (F-13 (b)): for k = 1, 2, …: `Start` = the last recorded start + k × `CycleLengthDays`, `End` = `Start` + `PeriodDays` − 1; keep the first 3 periods whose `End` is today or later, oldest first.

### Cycle days (`planning.CycleDays`, P-29, F-14 (a))

`CycleMapping{PeriodTag, PreTag int64; PreDays int}` (0 = not set; the pre mapping is active only when `PreTag` and `PreDays` are both set). `NewCycleDays(periods []Period, p Prediction, m CycleMapping) *CycleDays` and `(*CycleDays).TagsOn(date string) (tags, predicted []int64)`, both lists in ascending id order (callers order by name):

- a recorded period day (`Start` … `End`, or `Start` … `Start` + `p.PeriodDays` − 1 without an end: a running period, F-14 (a)) carries `PeriodTag`;
- a predicted period day (`Start` … `End` of `p.Periods`) carries `PeriodTag`;
- each of the `PreDays` dates before every recorded and every predicted start carries `PreTag` (P-29, «За N дней до начала → тег …»);
- `predicted` = the Tags of the date that only predicted days give (a Tag that a recorded day also gives on that date is not in it);
- the band around a predicted start gives no Tag: only the predicted days themselves do;
- `(*CycleDays).MappedTags() []int64` = `PeriodTag` and the active `PreTag` (the binding Tags of P-23 phase D; first used by 062).

### Rules of the operations

- `getCycle`: the six settings, `periods` = `ListCyclePeriods` (newest start first), `prediction` = `null` without a period, else `PredictCycle` over the periods with the usual values and `today` = `tz.LocalToday(loc, clock.Now())` in the Owner time zone (A-9).
- `updateCycle`: a merge (absent = unchanged; `null` clears `periodTagId`, `preTagId`, `preDays`); a given Tag id that does not exist → 404 `not_found`; the ranges are checked by the request validator (400 `validation_failed`, field code `out_of_range`); one `UpdateCycleSettings` write with `updated_at` = now; answers the Cycle after the change.
- `createCyclePeriod`: `startDate` after today → `errors.startDate = in_future`; a start that is not a calendar date (`2026-02-30`) → `invalid_format`; a recorded start → `errors.startDate = duplicate`; `endDate` before `startDate` → `errors.endDate = out_of_range`; `endDate` after today → `errors.endDate = in_future` (F-14 (a)); all as 400 `validation_failed`. Insert with `created_at = updated_at = now`; 201.
- `updateCyclePeriod`: unknown id → 404; merge the fields (`endDate: null` clears it), then the checks of `createCyclePeriod` on the merged values, where `duplicate` means another period holds the start; 200.
- `deleteCyclePeriod`: unknown id → 404; 204.
- `deleteCycleData` (F-4 (a), ADR 0007): one transaction runs `DeleteAllCyclePeriods`, `DeleteAllPlanConflicts` and `ResetCycleSettings`; after the commit `VACUUM`, then `PRAGMA wal_checkpoint(TRUNCATE)`, both through `s.db.ExecContext` outside any transaction (SQLite refuses VACUUM inside one). An error of either is logged and answered 500; the delete has committed by then, and a second call is harmless. 204.
- `Tag.usedByCycle` = the Tag is `cycle_period_tag_id` or `cycle_pre_tag_id`, whatever the switch: the delete dialog part «настройках цикла» (P-23 phase D) is about the stored mapping. `deleteTag` clears the mapping through `ON DELETE SET NULL` (data-model 00016); no Go code is needed for it.

### README (ADR 0007, Part B)

In `README.md`, section "Backup and restore", after "Restore an automatic copy", add:

```markdown
### Cycle data in backups

The Cycle («Настройки» → «Цикл», off by default) is stored in the database like every other record and is
not encrypted at rest (ADR 0007). Every backup holds it: the automatic copies, the `pre-migrate-*` copies
and the full archives. «Удалить все данные цикла» deletes it from the database at once and compacts the
file, but older backups keep it: an automatic copy until it rotates out (up to 7 days), a `pre-migrate-*`
copy or a downloaded archive until it is deleted. Keep backups where only the Owner can read them, and open
the Instance over HTTPS (a reverse proxy, see "Public URL") or through a VPN.
```

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — pure prediction | 1–3 | AC-1, AC-2 | 2 (≈ 400 lines) |
| B — storage, API, delete, README | 4–14 | AC-3–AC-6 | 12 (≈ 500 lines) |

Commits: `feat(planning): predict the Cycle and its Tag days [task-061 part A]`, `feat(cycle): store the Cycle, its API and the full delete [task-061 part B]`.

- After A: `planning.PredictCycle` and `planning.CycleDays` give the P-29 values; nothing calls them yet; verify is green.
- After B: the Cycle is stored and edited through `/api/v1/cycle`, predicted in `getCycle`, erased by `deleteCycleData` with VACUUM; Tags report `usedByCycle`; README states the backup rule; verify is green; the Report is written.

## Steps

Part A — pure prediction

1. Create `internal/planning/cycle.go` with the types and functions of Contracts, Prediction and Cycle days.
2. Create `internal/planning/cycle_test.go` with `TestPredictCycle` and `TestCycleDays` (AC-1, AC-2); take the expected dates from the P-29 rules as computed in the ACs, never from the code.
3. Run the Verify lines of Part A.

Part B — storage, API, delete, README

4. Move blocks D/1…D/6 of `docs/spec/api-planned.md` (Phase D, Task 061 Part B) into `api/openapi.yaml` as their headings say; in `api-planned.md` each block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 061 Part B.". Run `go tool task gen`.
5. Create `internal/db/migrations/00016_cycle.sql`: the line `-- +goose Up`, then the 00016 block of data-model.md, byte for byte; `diff` it against data-model.md.
6. Create `internal/db/queries/cycle.sql`; add `used_by_cycle` to `ListTags` and `GetTag` in `internal/db/queries/tags.sql`; run `go tool task gen`.
7. Create `internal/httpapi/cycle.go` with the six operations (Contracts, Rules of the operations) and a `cycleError` mapper; read the Owner location before `inTx` (A-9).
8. In `internal/httpapi/tags.go`, `toAPITag` sets `UsedByCycle` from `used_by_cycle` on every path.
9. Create `internal/httpapi/cycle_test.go` (AC-3–AC-5); for AC-4 insert the 200 periods and one `plan_conflicts` row by SQL through the harness `db`.
10. Add the subtest `cycle` to `TestSeedDerivedValues` (AC-6).
11. Add the README paragraph of Contracts, README.
12. In `docs/spec/data-model.md`: 00016 "Status: planned (task 061 Part B)" becomes "Status: built (task 061)"; the Status lines of the two summary subsections "ON DELETE (planned)" and "Stored versus derived (planned)" ("… task 061 marks it built") become "Status: built (task 061)": 00016 is the last planned migration (data-model.md, "Planned changes").
13. In `docs/spec/architecture.md`, every mark of task 061 reads built: "(phase D, planned: task 061)" becomes "(phase D, built: task 061)", and a "Status: planned (task 061 Part X)" line becomes "Status: built (task 061)" (`grep -n "task 061\|061 Part" docs/spec/architecture.md docs/spec/data-model.md`).
14. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

- AC-1 (Part A): `PredictCycle` with the usual values 28 and 5: starts 2026-06-01, 2026-06-29, 2026-07-27, 2026-08-24 (lengths 28, 28, 28) and today 2026-08-25 → `CycleLengthDays` 28, `BandDays` 1, `RecordedCycles` 3, `PeriodDays` 5, predicted periods 2026-09-21…09-25, 2026-10-19…10-23, 2026-11-16…11-20; the same starts with today 2026-10-23 → 2026-10-19…10-23 (it ends today), 2026-11-16…11-20, 2026-12-14…12-18 (F-13 (b)); starts 2026-01-01, 2026-01-27, 2026-02-27, 2026-03-28, 2026-05-02 (lengths 26, 31, 29, 35) → `CycleLengthDays` 30 (the median of the last 4), `BandDays` 2 (population standard deviation ≈ 3.27); lengths 28, 29, 28, 29 → 29 (28.5 rounded half up), `BandDays` 1; starts 2026-01-01, 2026-05-01, 2026-05-29, 2026-06-26, 2026-07-24 (lengths 120, 28, 28, 28) → the 120 is ignored, `RecordedCycles` 3, `CycleLengthDays` 28; starts 2026-06-01, 2026-06-29, 2026-07-27 with the usual length 30 → `RecordedCycles` 2, `CycleLengthDays` 30, `BandDays` 2; with the usual period length 4: periods 2026-06-01…06-04, 2026-06-29…07-04, 2026-07-27…07-31 (4, 6 and 5 days; 2 recorded cycles) → `PeriodDays` 4 (fewer than 3 cycles recorded); the same three and 2026-08-24…08-28 (5 days; 3 recorded cycles) → `PeriodDays` 5 (the median of 4, 6, 5, 5, F-3 (a)); those four with only the first two ended → `PeriodDays` 4 (fewer than 3 ended periods); no period → no predicted period. Oracle: P-29 prediction rules («Обычная длительность» until 3 cycles are recorded), F-3 (a), F-13 (b). Proof: `internal/planning/cycle_test.go` `TestPredictCycle`.
- AC-2 (Part A): mapping period Tag 1, pre Tag 2, N = 2; one recorded period 2026-08-24…08-27; usual values 28 and 5; today 2026-08-25 (predicted 2026-09-21…09-25, 2026-10-19…10-23, 2026-11-16…11-20): `TagsOn` gives 2026-08-24 … 08-27 → tags [1], predicted []; 2026-08-28 → []; 2026-08-22 and 08-23 → [2], predicted []; 2026-09-19 and 09-20 → [2], predicted [2]; 2026-09-21 … 09-25 → [1], predicted [1]; 2026-09-26 → []. The same period without an end date covers 2026-08-24 … 08-28 (F-14 (a)). Without the pre mapping (no pre Tag, or a pre Tag and no N), 2026-09-19 and 09-20 — the band of 2 days before the predicted start — carry no Tag; `MappedTags` is [1, 2] with the pre mapping and [1] without it. Oracle: P-29 (the band gives no Tags; «За N дней до начала → тег …» covers the N dates before each start), F-14 (a). Proof: `internal/planning/cycle_test.go` `TestCycleDays`.
- AC-3 (Part B): harness clock 2026-10-14T08:00:00Z, no time zone set (UTC, today 2026-10-14): `createCyclePeriod {startDate: 2026-10-15}` → 400 with `errors.startDate = in_future`; `{startDate: 2026-10-01, endDate: 2026-10-15}` → `errors.endDate = in_future` (F-14 (a)); `{startDate: 2026-10-01, endDate: 2026-09-30}` → `errors.endDate = out_of_range`; `{startDate: 2026-02-30}` → `errors.startDate = invalid_format`; `{startDate: 2026-09-01}` → 201 with `endDate` null, and the same start again → `errors.startDate = duplicate`; after a second period 2026-09-29, `getCycle` lists 2026-09-29 first and predicts `cycleLengthDays` 28, `bandDays` 2, `recordedCycles` 1, `periodDays` 5, periods 2026-10-27…10-31, 2026-11-24…11-28, 2026-12-22…12-26; `updateCyclePeriod {endDate: null}` clears the end, `{startDate: 2026-09-01}` on the other period → `duplicate`, an unknown id → 404; `updateCycle {periodTagId: <unknown>}` → 404 `not_found`, `{usualLengthDays: 14}` → 400 with `errors.usualLengthDays = out_of_range`, `{preTagId: <Tag>, preDays: 3}` then `{preDays: null}` → `preDays` null and `preTagId` kept. Oracle: blocks D/2 and D/4, data-model 00016, P-29. Proof: `internal/httpapi/cycle_test.go` `TestCyclePeriods`, `TestCycleSettings`.
- AC-4 (Part B): after 200 recorded periods, one `plan_conflicts` row and a mapping, `deleteCycleData` → 204; then no `cycle_periods` row and no `plan_conflicts` row exist, the six `cycle_*` columns read 0, 28, 5, NULL, NULL, NULL, `getCycle` answers `enabled` false, `usualLengthDays` 28, `usualPeriodDays` 5, the three mapping fields null, `periods` [] and `prediction` null, and `PRAGMA freelist_count` is 0 (VACUUM ran). Oracle: P-29 «Удалить все данные цикла», ADR 0007, F-4 (a). Proof: `internal/httpapi/cycle_test.go` `TestCycleDelete`.
- AC-5 (Part B): with Tag A as `periodTagId` and Tag B as `preTagId`, `listTags` answers `usedByCycle` true on A and B and false on every other Tag; `deleteTag` of A → 204, `getCycle.periodTagId` null and `preTagId` still B. Oracle: P-23 (phase D), blocks D/5 and D/6, data-model 00016 (`ON DELETE SET NULL`). Proof: `internal/httpapi/cycle_test.go` `TestCycleTagMapping`.
- AC-6 (Part B): on the seeded DB, `getCycle` answers `enabled` false, `usualLengthDays` 28, `usualPeriodDays` 5, `periodTagId`, `preTagId` and `preDays` null, `periods` [] and `prediction` null; every Tag of `listTags` has `usedByCycle` false. Oracle: P-22 (phase D), seed.md "Settings written by the command", data-model 00016 defaults. Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/cycle`.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/planning RUN='TestPredictCycle|TestCycleDays'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/db RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN='TestCycle|TestSeedDerivedValues'
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md 00016 below the goose annotation (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks D/1…D/6 (each keeps its heading and its "Moved into" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- data-model.md 00016, "ON DELETE (planned)" and "Stored versus derived (planned)" read "Status: built (task 061)"; every mark of task 061 in architecture.md reads "built (task 061)".
- No Bot message, log line or error text carries a Cycle date or a Cycle Tag (ADR 0007).
- README states that backups hold Cycle data and recommends HTTPS or a VPN.

## Notes for the worker

- A-9: never call `time.Now()`; one fake clock in tests; "today" comes from `tz.LocalToday` in the Owner time zone. Close every DB handle in `t.Cleanup` (Windows).
- sqlc: keep the `CAST(EXISTS (…) AS INTEGER)` wrapper of `used_by_cycle`. The nullable `cycle_*` columns are `sql.NullInt64`; give distinct `sqlc.arg` names when one value feeds a nullable and a non-null column.
- Mappers: `Tag.usedByCycle` is always sent (`x-omitempty: false`) and must be set by the one Tag mapper on every path; `Cycle.periods` and `CyclePrediction.periods` are `[]`, never `null` (`make([]T, 0, n)`); `prediction` is `null` without a period.
- `ResetCycleSettings` repeats the 00016 defaults on purpose (SQLite has no "reset to default"); if F-2 changes a default, change both.
- VACUUM needs no other open transaction on its connection and cannot run inside `inTx`; run it after the commit on `s.db`. Do not use `VACUUM INTO` here: it writes a copy and leaves the freed pages in place.
- Never log a Cycle date or a Tag of the mapping (ADR 0007): log only that the delete or the VACUUM failed.
- The moved YAML is copied contract text: it does not count in the line budget of Part B (about 327 lines; each line shows twice in the diff, added to `api/openapi.yaml` and removed from `api-planned.md`). Its oracle is the byte-identical move.
- This task relies on F-2, F-3, F-4, F-13 and F-14 (docs/spec/api-planned.md, "Open decisions"). The Owner settled them on 2026-10-24 with the "Used now" options, as this file states them.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

- Part A: `internal/planning/cycle.go` adds `Period`, `PredictedPeriod`, `Prediction`, `PredictCycle`, `CycleMapping`, `CycleDays` (`NewCycleDays`, `TagsOn`, `MappedTags`). These are pure functions over `YYYY-MM-DD` strings, as Contracts, Prediction and Cycle days say. `internal/planning/cycle_test.go` adds `TestPredictCycle` and `TestCycleDays`.
- Part B:
  - Blocks D/1…D/6 moved byte for byte into `api/openapi.yaml` (each block was checked to be a substring of the new file). `api-planned.md` keeps each heading with the line "Moved into `api/openapi.yaml` by task 061 Part B.".
  - Migration `00016_cycle.sql`: the 00016 DDL, byte-identical (`diff`).
  - New `internal/db/queries/cycle.sql` with the ten queries of Contracts. `used_by_cycle` added to `ListTags`.
  - New `internal/httpapi/cycle.go` with the six operations and `cycleError`. `Tag.usedByCycle` set in `toAPITag` on every path.
  - New `internal/httpapi/cycle_test.go`. New subtest `TestSeedDerivedValues/cycle`.
  - README "Cycle data in backups" added. data-model.md 00016 and its two summary subsections now read "Status: built (task 061)".

### Decisions

- `GetTag` is `SELECT * FROM tags` and returns `store.Tag`; it does not return the counts. The counts on the single-Tag path come from separate queries (`GetTagTaskCount`, `GetTagDayRuleCount`), which `tagView` reads. To match that pattern, `GetTag` is unchanged. The new query `GetTagUsedByCycle :one` in `tags.sql` gives `used_by_cycle` to `tagView` (createTag, updateTag). `ListTags` gets the `CAST(EXISTS …) AS INTEGER` column as the contract says. (AGENTS.md Ambiguity: internal names.)
- `cycle.sql` has no file header comment. sqlc attaches the header to the first query, and it fails to parse a header that contains Cyrillic.
- `updateCycle` checks the three ranges in Go as well (`checkCycleSettings`, `out_of_range`), as `checkDayRule` does. The request validator answers first; the Go check stops a database CHECK from ever answering 500. The order is 400 before 404, the same as the Day rules.
- `createCyclePeriod` and `updateCyclePeriod` run the `duplicate` lookup in the same transaction as the write. All field errors come back together in one 400. A start that is not a calendar date gets only `invalid_format`. `endDate` < `startDate` gets `out_of_range` before the `in_future` check.
- `updateCycle` always makes its one `UpdateCycleSettings` write, as the rule says. `updateCyclePeriod` with no change writes nothing, the same as `updateDayRule`.
- `PredictCycle` starts at the smallest k ≥ 1 that can reach today, so a long gap in logging does not loop k from 1. The result is the same as stepping k = 1, 2, …. It returns no predicted period when the cycle length is below 1 (a guard; the stored ranges never allow it).
- `TagsOn` returns `[]`, never `nil`.
- `DeleteCycleData` logs only "cycle data compaction failed" with the statement name (`VACUUM` or the checkpoint) and the driver error, or "cycle failed". No Cycle date or Tag is logged (ADR 0007).

### Deviations

- `docs/spec/architecture.md` is unchanged. `grep -n "task 061\|061 Part"` finds no mark of task 061 there, and the Files table says "modify if needed".
- Part B is about 600 hand-written production lines. `cycle.go` has 512 lines, about half of them doc comments. The other files: `cycle.sql` 42, migration 24 (copied DDL), `tags.go` +17/−9, `tags.sql` +9/−1, README +9, data-model.md 3. Tests: 385 + 12 lines. Generated code and the moved YAML (327 lines) are not counted. This is below the 1 000-line threshold.

### Follow-ups

- Task 062 Part A: Cycle Tags on dates, the binding of `CycleDays.MappedTags`, `DayPlan.predictedTagIds`.
- Task 062 Part B: Conflicts on Cycle writes. Until then no `plan_conflicts` row is written; only `deleteCycleData` deletes them.

### Oracles

| AC | Oracle (independent of this session) | Pinning test |
|---|---|---|
| AC-1 | The Owner: the P-29 prediction rules and the Owner-settled F-3 (a) and F-13 (b) (`docs/spec/api-planned.md`, "Open decisions", 2026-10-24). The expected dates and lengths are the ones the task file computes from those rules. The test copies them from the AC text, not from the code. | `internal/planning/cycle_test.go` `TestPredictCycle` |
| AC-2 | The Owner: P-29 (the band gives no Tags; «За N дней до начала → тег …») and the settled F-14 (a). The dates come from the AC text. | `internal/planning/cycle_test.go` `TestCycleDays` |
| AC-3 | The generated request validator and `api/openapi.yaml` blocks D/2 and D/4 (the `CyclePatch` ranges, so `usualLengthDays: 14` → `out_of_range` comes from the validator; the field codes; `null` clears). data-model.md 00016 (defaults 28/5, `UNIQUE start_date`, `CHECK end_date >= start_date`). The Owner's F-14 (a) (`in_future` for start and end). | `internal/httpapi/cycle_test.go` `TestCyclePeriods`, `TestCycleSettings` |
| AC-4 | data-model.md 00016: the block comment of what the delete removes (F-4 (a), settled by the Owner), the column defaults that the reset must equal. ADR 0007 (VACUUM so freed pages keep no Cycle data). `PRAGMA freelist_count` 0 is a SQLite fact; a mutation run without VACUUM fails the test with 2. | `internal/httpapi/cycle_test.go` `TestCycleDelete` |
| AC-5 | data-model.md 00016 (`ON DELETE SET NULL` on both mapping columns) and `api/openapi.yaml` blocks D/5 (`usedByCycle`) and D/6 (`deleteTag` clears the mapping). | `internal/httpapi/cycle_test.go` `TestCycleTagMapping` |
| AC-6 | seed.md "Settings written by the command" («Учитывать цикл» off and no Cycle data, phase D) and the data-model.md 00016 defaults. | `internal/httpapi/seed_test.go` `TestSeedDerivedValues/cycle` |

No criterion is visual, so there are no screenshots.

### Verify

- Part A: `go tool task test:go:one PKG=./internal/planning RUN='TestPredictCycle|TestCycleDays'` passes; `go tool task verify` passes.
- Part B: `go tool task gen:check`, `go tool task test:go:one PKG=./internal/db RUN=.`, `go tool task test:go:one PKG=./internal/httpapi RUN='TestCycle|TestSeedDerivedValues'` and `go tool task verify` all pass.
