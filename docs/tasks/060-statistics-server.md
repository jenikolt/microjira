# 060 — Statistics on the server

## Context

P-28 (phase E) adds the page «Статистика» (`/stats`, P-19) with four blocks over the last «4 недели», «8 недель» (default) or «12 недель»: ISO weeks, Monday to Sunday, in the Owner time zone, the current week included. «Время по тегам» shows Spent time per week by Time entry date as stacked bars: the 6 Tags with the most Spent time, «Другое» and «Без тегов»; a Task with several Tags counts in full for each; the toggle «По проектам» shows Projects instead. «Выполнено за неделю» counts the Tasks Completed per week, «Точность оценок» gives per month the median of Spent time / Estimate with the number of Tasks, and «Выполнено после срока» gives per week the share of Completed Tasks with a Deadline that became Completed after it. A Task counts as Completed here only in a Final column of the kind completion (P-6 phase E), and Archived Tasks count in every block.

The data exists: Time entries with their local `work_date` (018), the Timesheet week rules (019: `tz.IsoWeek`, `tz.WeekDates`, `getTimesheet` in `internal/httpapi/timesheet.go`), `tasks.completed_at` (P-6, 011), Tags and Task Tags (052), the sidebar order of Projects (`ListProjects`, 010) and `columns.final_kind` (059). This task adds the pure aggregation `planning.Aggregate` with its period helper, three read queries and the operation `getStatistics`; nothing is stored (data-model.md "Stored versus derived": Statistics are aggregated per request). The page is the web task of phase E.

## Goal

One operation answers the four Statistics blocks of P-28 for the last 4, 8 or 12 ISO weeks.

## Dependencies

- 059 is `done` (or its branch `task/059-final-kind` exists). Assumed facts:
  - `columns.final_kind` with `completion` / `cancellation` (059 Part A); the seed marks «Отменено» of «Работа» as cancellation (059 Part B).
  - `tags` and `task_tags` (052 Part A); `ListTags` in `internal/db/queries/tags.sql` answers every Tag in name order (`name_key`, then `id`, block B/2); the seed writes the 8 Tags and the Task Tags of seed.md (052 Part C).
  - `ListProjects` in `internal/db/queries/projects.sql` answers the Projects by `position` (010).
  - `planning.AddDays(date string, n int) string` and `planning.IsoWeekday(date string) int` (1 = Monday … 7 = Sunday) in `internal/planning/dates.go` (054 Part A).
  - `tz.IsoWeek(date) (string, error)` (`YYYY-Www`), `tz.WeekDates(week) ([7]string, error)`, `tz.LocalToday(loc, t) string`, `tz.DeadlineAt(date, timeOfDay, loc) (time.Time, error)` (009, 019); `(*Server).ownerLocation(ctx)` in `internal/httpapi/settings.go` (009).
  - `TestSeedDerivedValues` in `internal/httpapi/seed_test.go` with `seedProject` (028); its `timesheet` subtest pins the W42 total 655.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `internal/planning/stats.go`: `StatsRange` and `Aggregate` (pure, the rules below).
- `internal/db/queries/statistics.sql`: three read queries.
- `getStatistics` (blocks E/8…E/10) in `internal/httpapi/statistics.go`.
- Tests on the seed inputs and on the seeded DB (seed.md "Expected derived values", Statistics).

## Out of scope

- The page `/stats`, the period switch, the bars, the toggle «По проектам», the note that a Task with several Tags counts for each, and the number and time formats («10 ч 55 мин», P-9) — the web task of phase E.
- Stored or cached aggregates — later.
- CSV export (P-1 Later) — later.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/planning/stats.go` | create | A | `StatsRange`, `Aggregate` and their input and output types |
| `internal/planning/stats_test.go` | create | A | `TestStatsRange`, `TestAggregate` |
| `internal/db/queries/statistics.sql` | create | B | `ListStatisticsTimeEntries`, `ListStatisticsCompletions`, `ListAllTaskTags` |
| `internal/httpapi/statistics.go` | create | B | `GetStatistics` |
| `internal/httpapi/statistics_test.go` | create | B | `TestGetStatistics` |
| `internal/httpapi/seed_test.go` | modify | B | subtest `statistics` |
| `api/openapi.yaml` | modify | B | blocks E/8…E/10 |
| `docs/spec/api-planned.md` | modify | B | blocks E/8…E/10 moved out |
| `docs/spec/architecture.md` | modify if needed | B | the marks of task 060 read "built" |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/statistics.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks E/8…E/10 of `docs/spec/api-planned.md` (Phase E, Task 060 Part B) into `api/openapi.yaml`, in the listed order, each to the place its heading names. They add:

- the tag `statistics`;
- `getStatistics`: `GET /statistics`, query `weeks` (`StatisticsPeriod`: 4, 8 or 12; absent = 8); 200 `Statistics`; 400, 401, 500;
- the schemas `StatisticsPeriod`, `StatisticsSeriesKind` (`tag`, `project`, `other`, `untagged`), `StatisticsSeries` (`kind`, `id`, `totalMinutes`), `StatisticsWeek` (`week`, `from`, `tagMinutes`, `projectMinutes`, `completedCount`, `completedWithDeadlineCount`, `completedLateCount`), `StatisticsMonth` (`month`, `taskCount`, `medianRatio`) and `Statistics` (`period`, `from`, `to`, `tagSeries`, `projectSeries`, `weeks`, `months`). Every property of these new schemas is in `required`.

The generated strict server interface needs `GetStatistics` in the same commit as the move. A `weeks` value outside the enum is answered 400 `validation_failed` by the request validator before the handler.

### Database

No migration. `internal/db/queries/statistics.sql`:

```sql
-- name: ListStatisticsTimeEntries :many
SELECT te.task_id, te.work_date, te.minutes, t.project_id
FROM time_entries AS te JOIN tasks AS t ON t.id = te.task_id
WHERE te.work_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date);

-- name: ListStatisticsCompletions :many
SELECT t.id, t.completed_at, t.deadline_at, t.estimate_minutes,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE c.is_final = 1 AND c.final_kind = 'completion'
  AND t.completed_at >= sqlc.arg(from_ms) AND t.completed_at < sqlc.arg(to_ms);

-- name: ListAllTaskTags :many
SELECT task_id, tag_id FROM task_tags;
```

| Query | Kind | Purpose |
|---|---|---|
| `ListStatisticsTimeEntries` | `:many` | every Time entry dated inside the period, with the Project of its Task; Archived Tasks included |
| `ListStatisticsCompletions` | `:many` | every Task Completed inside the period in a Final column of the kind completion, with its Deadline moment, Estimate and total Spent time; Archived Tasks included |
| `ListAllTaskTags` | `:many` | the Tag set of every Task |
| `ListTags` (052), `ListProjects` (010) | existing | name order of Tags, sidebar order of Projects |

### Period (`planning.StatsRange`, P-28)

`StatsRange(today string, weeks int) (from, to string)`: `monday` = the Monday of the ISO week of `today` (`AddDays(today, 1 − IsoWeekday(today))`); `from` = `AddDays(monday, −7 × (weeks − 1))`; `to` = `AddDays(monday, 6)`. The handler reads `today = tz.LocalToday(loc, clock.Now())` and gives the queries `from_date = from`, `to_date = to`, `from_ms = tz.DeadlineAt(from, "00:00", loc)` and `to_ms = tz.DeadlineAt(AddDays(to, 1), "00:00", loc)` in Unix ms (local midnights, DST-safe, A-9).

### Aggregation (`planning.Aggregate`, P-28, blocks E/9 and E/10)

Input (shape for the worker; record other names under Decisions): `StatsInput{From, To string; Entries []StatsEntry{TaskID, ProjectID int64; Date string; Minutes int}; TaskTags map[int64][]int64; TagOrder []int64 (every Tag, name order); ProjectOrder []int64 (every Project, sidebar order); Completions []StatsCompletion{TaskID int64; Date string (local date of completed_at); CompletedAt int64; DeadlineAt *int64; Estimate *int; Spent int}}`. The handler converts `completed_at` to its local date with `tz.LocalToday(loc, time.UnixMilli(completedAt))`; `Aggregate` reads no clock and no location.

1. Weeks: every ISO week from `From` to `To`, oldest first, each with its Monday as `from`. An entry counts in the week of its `work_date` (`tz.IsoWeek`); a completion in the week of its local date.
2. Tag series: the total of a Tag = the minutes of every entry whose Task has that Tag, in full for each Tag of the Task. The Tags whose total in the period is above 0 are ranked by total, most first, ties in name order (block E/10); the first 6 become `tag` series with `id` = the Tag id. Then `other` (`id` null) = the sum of the totals of every other Tag, and `untagged` (`id` null) = the minutes of the entries whose Task has no Tag. `other` and `untagged` are always present, also with 0.
3. Project series: the total of a Project = the minutes of the entries of its Tasks. The Projects whose total is above 0 are ranked the same way, ties in sidebar order (block E/10); the first 6 become `project` series; then `other` = the sum of every other Project, always present. There is no `untagged` series for Projects (block E/9).
4. `tagMinutes` and `projectMinutes` of a week hold one value per series, in the series order, computed by the same rules over the entries of that week. `totalMinutes` of a series is its sum over the period.
5. Completed per week: `completedCount` = the completions of the week; `completedWithDeadlineCount` = those with a `DeadlineAt`; `completedLateCount` = those with `CompletedAt > *DeadlineAt` (P-28 "became Completed after it").
6. Months (block E/10, `months`): every calendar month that overlaps `From`…`To`, oldest first, as `YYYY-MM`. `taskCount` = the completions whose local date falls in the month and that have an Estimate; `medianRatio` = the median of `Spent / Estimate` (float64) over them, the mean of the two middle ratios for an even count, `null` when `taskCount` is 0. `Spent` is the total Spent time of the Task, all its Time entries.

Every list of the answer is `[]`, never `null` (A-7).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — pure aggregation | 1–3 | AC-1, AC-2 | 2 (≈ 420 lines, most of them the transcribed seed inputs) |
| B — `getStatistics` | 4–10 | AC-3 | 7 (≈ 450 lines) |

Commits: `feat(planning): aggregate the Statistics of recent weeks [task-060 part A]`, `feat(api): getStatistics [task-060 part B]`.

- After A: `planning.StatsRange` and `planning.Aggregate` give the seed.md Statistics values; nothing calls them yet; verify is green.
- After B: `GET /api/v1/statistics` answers the four blocks on the real DB; architecture.md reads "built (task 060)"; verify is green; the Report is written.

## Steps

Part A — pure aggregation

1. Create `internal/planning/stats.go` with `StatsRange`, `Aggregate` and their types (Contracts). No DB, no clock, no I/O; `tz.IsoWeek` is a pure helper and may be used.
2. Create `internal/planning/stats_test.go`: `TestStatsRange` and `TestAggregate` with the subtests of AC-1 and AC-2. Transcribe the seed inputs from seed.md (Projects, Tasks, Time entries with `D±n` at the reference now Wed 2026-10-14, Task Tags, the four Completed Tasks of the kind completion with their `completedAt` = now − H h converted to local dates in Europe/Moscow, Deadline moments, Estimates); take every expected value from seed.md "Expected derived values", Statistics, never from the code.
3. Run the Verify lines of Part A.

Part B — `getStatistics`

4. Move blocks E/8…E/10 of `docs/spec/api-planned.md` (Phase E, Task 060 Part B) into `api/openapi.yaml` as their headings say; in `api-planned.md` each block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 060 Part B.". Run `go tool task gen`.
5. Create `internal/db/queries/statistics.sql` (Contracts, Database); run `go tool task gen`.
6. Create `internal/httpapi/statistics.go`: `GetStatistics` reads the Owner location before any query, computes the period with `StatsRange`, runs the five reads (no transaction: reads only), builds `StatsInput`, calls `Aggregate` and maps the result to `apigen.Statistics` with `make([]T, 0, n)` lists; a `statisticsError` mapper as in the other files (any other error is a logged 500).
7. Create `internal/httpapi/statistics_test.go` with `TestGetStatistics` (the `weeks` rules, the Owner time zone at a week boundary, Archived Tasks, an empty Instance).
8. Add the subtest `statistics` to `TestSeedDerivedValues` in `internal/httpapi/seed_test.go`; find Tag and Project ids by name.
9. In `docs/spec/architecture.md`, every mark of task 060 reads built: "(phase E, planned: task 060)" becomes "(phase E, built: task 060)", and a "Status: planned (task 060 Part X)" line becomes "Status: built (task 060)" (`grep -n "task 060" docs/spec/architecture.md`).
10. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

The seed values hold at the reference now of seed.md, Wed 2026-10-14 11:00 Europe/Moscow; every seed Time entry and completion falls in 2026-W41 (5–11 Oct) or 2026-W42 (12–18 Oct).

- AC-1 (Part A): `StatsRange("2026-10-14", 8)` = 2026-08-24 … 2026-10-18 (weeks 2026-W35 … 2026-W42). `Aggregate` over the seed inputs of that period: `tagSeries` = тяжёлое 630, работа 435, дача 300, дом 40, `other` 0, `untagged` 0; `tagMinutes` 2026-W41 [450, 0, 120, 0, 0, 0] and 2026-W42 [180, 435, 180, 40, 0, 0], every other week all 0 («Покрасить стены в спальне» counts in full for «дача» and for «тяжёлое»); `projectSeries` = Ремонт 630, Работа 435, Дом 40, `other` 0; `projectMinutes` 2026-W41 [450, 0, 0, 0] and 2026-W42 [180, 435, 40, 0]; completed 2026-W41 3 (3 with a Deadline, 0 late), 2026-W42 1 (1, 0), every other week 0; `months` = 2026-08 (0, null), 2026-09 (0, null), 2026-10 (2, 0.8833… = (10/15 + 330/300) / 2). Oracle: seed.md "Expected derived values", Statistics («7 ч 30 мин» = 450 and so on); P-28; block E/10 (`months`). Proof: `internal/planning/stats_test.go` `TestStatsRange`, `TestAggregate/seed`.
- AC-2 (Part A): 7 Tags with Spent time → 6 `tag` series, then `other` with the minutes of the seventh; two Tags with the same total → name order; a Tag without Spent time in the period forms no series; a Task without Tags counts in `untagged`; 7 Projects with Spent time → 6 `project` series and `other`, ties in sidebar order; no entry at all → `tagSeries` [`other` 0, `untagged` 0] and `projectSeries` [`other` 0]; 4 ratios → the mean of the two middle ones; a completion at its Deadline moment is not late; `StatsRange("2027-01-03", 4)` = 2026-12-07 … 2027-01-03 (2026-W50 … 2026-W53), months 2026-12 and 2027-01. Oracle: P-28; the descriptions of blocks E/9 and E/10. Proof: `internal/planning/stats_test.go` `TestAggregate/series`, `TestAggregate/medians_and_late`, `TestStatsRange`.
- AC-3 (Part B): on the seeded DB, `getStatistics` without `weeks` answers `period` 8, `from` 2026-08-24, `to` 2026-10-18 and every value of AC-1 through HTTP; «Перейти на новую CRM» (Completed in the cancellation column «Отменено», 2026-W41) is not counted; the 2026-W42 values of `projectMinutes` sum to 655, the `totalMinutes` of `getTimesheet?week=2026-W42`; `weeks=4` → 4 weeks 2026-W39 … 2026-W42, `from` 2026-09-21, months 2026-09 and 2026-10; `weeks=5` → 400 `validation_failed`. With the Owner time zone Europe/Moscow, a Task Completed at 2026-10-11 23:30 local counts in 2026-W41 and one at 2026-10-12 00:30 local in 2026-W42; an Archived Task's Time entries and completion count. Oracle: seed.md "Expected derived values", Statistics; block E/9; P-28. Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/statistics`; `internal/httpapi/statistics_test.go` `TestGetStatistics`.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/planning RUN='TestStatsRange|TestAggregate'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetStatistics|TestSeedDerivedValues'
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `docs/spec/api-planned.md` no longer holds blocks E/8…E/10 (each keeps its heading and its "Moved into" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- Every mark of task 060 in architecture.md reads "built (task 060)".
- Statistics are computed per request; no table or column is added.

## Notes for the worker

- A-9: never call `time.Now()`; one fake clock in tests; "today" and every local date come from the `tz` helpers in the Owner time zone. Close every DB handle in `t.Cleanup` (Windows).
- sqlc: keep the `CAST(COALESCE(…) AS INTEGER)` wrapper of `spent_minutes`, or the field is typed `interface{}`. `from_date` / `to_date` (TEXT) and `from_ms` / `to_ms` (INTEGER) are distinct `sqlc.arg` names on purpose.
- Every list of `Statistics` is required and must be `[]` when empty: build each with `make([]T, 0, n)`; `id` of `other` and `untagged` and `medianRatio` without Tasks are `null` (nil pointers), never 0.
- One query per kind of data, never one per Task or per week: the five reads above, then pure Go.
- Compare the median in tests with a tolerance (for example `math.Abs(got − want) < 1e-9`).
- The moved YAML is copied contract text: it does not count in the line budget of Part B (about 151 lines; each line shows twice in the diff, added to `api/openapi.yaml` and removed from `api-planned.md`). Its oracle is the byte-identical move.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A, the pure aggregation (`f8044c8`):

- `internal/planning/stats.go`: `StatsRange(today, weeks)` and `Aggregate(StatsInput) Stats`, as in Contracts › Period and Aggregation. The input types are `StatsInput`, `StatsEntry` and `StatsCompletion`, as the task names them. The output types are `Stats`, `StatsSeries`, `StatsWeek` and `StatsMonth`, with the series kinds `StatsSeriesTag`, `StatsSeriesProject`, `StatsSeriesOther` and `StatsSeriesUntagged`. The code is pure: no clock, no location, no I/O. It uses only `AddDays`, `IsoWeekday` and `tz.IsoWeek`.
- `internal/planning/stats_test.go`: `TestStatsRange` and `TestAggregate` with the subtests `seed`, `series` and `medians_and_late`. The seed inputs are copied from seed.md: the Time entries with `D±n` at 2026-10-14, the Task Tags, and the four completions of the kind completion with `completedAt` = now − H h converted to Europe/Moscow local dates. Every expected value comes from seed.md "Expected derived values", Statistics.

Part B, `getStatistics`:

- Blocks E/8…E/10 are moved into `api/openapi.yaml` in the listed order: the tag `statistics` at the end of `tags:`, `/statistics` at the end of `paths:`, and the six schemas at the end of `components/schemas`. A script compared each block of the old `api-planned.md` with the new `api/openapi.yaml`: all three are byte-identical. In `docs/spec/api-planned.md` each block keeps its heading line and the line "Moved into `api/openapi.yaml` by task 060 Part B.".
- `internal/db/queries/statistics.sql`: `ListStatisticsTimeEntries`, `ListStatisticsCompletions` and `ListAllTaskTags`, copied verbatim from Contracts › Database. `go tool task gen` generated `internal/db/store/statistics.sql.go`, `internal/apigen` and `web/src/api/gen`.
- `internal/httpapi/statistics.go`: `GetStatistics`. Absent `weeks` means 8. The handler reads the Owner location before any query. It computes the period with `StatsRange` from `tz.LocalToday(loc, clock.Now())`. It runs the five reads without a transaction (`ListStatisticsTimeEntries`, `ListStatisticsCompletions`, `ListAllTaskTags`, `ListTags`, `ListProjects`). `from_ms` and `to_ms` are the local midnights from `tz.DeadlineAt(…, "00:00", loc)`. Each `completed_at` becomes its local date through `tz.LocalToday`. The handler then calls `Aggregate` and maps the result to `apigen.Statistics`. Every list is built with `make`. `id` of `other` / `untagged` and `medianRatio` without Tasks stay nil, so they are `null`. The `statisticsError` mapper turns any other error into a logged 500.
- `internal/httpapi/handler.go`: `widenEnumIntegerParams` (see Decisions and Deviations). Without it, the validator answers 400 for `weeks=4`, `8` and `12`.
- `internal/httpapi/statistics_test.go`: `TestGetStatistics` with the subtests `weeks_on_an_empty_instance`, `owner_time_zone_at_a_week_boundary` and `archived_tasks_count`.
- `internal/httpapi/seed_test.go`: the subtest `statistics` (`seedStatisticsValues`). It runs after `timesheet` and before every subtest that writes data. It finds Tags and Projects by name.
- `docs/spec/architecture.md` is not changed: it has no mark of task 060 (`grep -n "060"` finds nothing).

### Acceptance criteria and oracles

- AC-1: the oracles are seed.md "Expected derived values", Statistics (phase E), P-28 and block E/10 (`months`, `StatisticsMonth`). The minutes are the seed.md hour values: «7 ч 30 мин» = 450, «7 ч 15 мин» = 435, «3 ч» = 180, «40 мин» = 40, «2 ч» = 120. The period is the W41/W42 dates of seed.md and the P-28 rule. Proof: `internal/planning/stats_test.go` `TestStatsRange`, `TestAggregate/seed`.
- AC-2: the oracles are P-28 and the descriptions of blocks E/9 (`getStatistics`) and E/10 (`Statistics.tagSeries` / `projectSeries`: "up to 6 …, ties in name order / sidebar order, then `other` …, always present"; `StatisticsMonth.medianRatio`; `completedLateCount`: "after the Deadline moment"). Proof: `TestAggregate/series` (5 subtests), `TestAggregate/medians_and_late`, `TestStatsRange` (also 2026-W50 … 2026-W53 with the months 2026-12 and 2027-01).
- AC-3: the oracles are seed.md "Expected derived values", Statistics (the W41/W42 values, «Перейти на новую CRM» is not counted, and the W42 Project values together equal the Timesheet total «10 ч 55 мин» = 655), block E/9 in `api/openapi.yaml` with the generated request validator (enum 4/8/12: `weeks=5` gives 400 `validation_failed`), and P-28 (ISO weeks in the Owner time zone, Archived Tasks count). Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/statistics`; `internal/httpapi/statistics_test.go` `TestGetStatistics` (the `weeks` rules on an empty Instance; Europe/Moscow 2026-10-11 23:30 → 2026-W41 and 2026-10-12 00:30 → 2026-W42, both still 2026-10-11 in UTC; 2026-08-23 23:30 → outside the period and 2026-08-24 00:30 → 2026-W35; an Archived Task's Time entry and its completion count).

The task-reviewer runs on the same model as this session, so it is not named as an oracle. No criterion is visual, so there are no screenshots.

### Decisions

- Internal names: the output types and series-kind constants named above. `StatsSeriesKind` holds the same strings as `apigen.StatisticsSeriesKind`, and the handler converts one to the other.
- `Aggregate` does not count an entry or a completion dated outside `From … To`. The queries never return one. With this rule the pure function gives the same answer on any input.
- A Tag or Project id that is missing from `TagOrder` / `ProjectOrder` ranks after the listed ones, in ascending id order. The foreign keys prevent this case; the rule only keeps the order deterministic.
- `GetStatistics` keeps a `Valid()` check on `weeks` (400 `validation_failed`, `out_of_range`). The request validator rejects such a value first, so this check only protects against a bypassed validator.
- The seed subtest `statistics` runs before `tags`, `day_plan` and `recurrence`, because `recurrence` completes a seed Task and adds a W42 completion.

### Deviations

- `internal/httpapi/handler.go` is changed, and it is not in the Files table (1 file beyond the table). The cause: kin-openapi v0.149.0 decodes an `int32` query parameter into a Go `int32`. Its enum check (`openapi3.Schema.visitEnumOperation`) matches only a `float64`, a `json.Number` or an `int64` against the `float64` enum members. So with the contract text of block E/10 (`StatisticsPeriod`: `type: integer`, `format: int32`, `enum: [4, 8, 12]`), every valid `weeks` value failed with 400 `invalid_format`. The contract stays byte-identical. `widenEnumIntegerParams` changes only the validator's in-memory copy of the spec: each parameter whose schema is an `int32` integer enum gets a new schema with the same type, enum and bounds and no format. The value is then decoded as `int64`, and the enum still rejects every other value (`weeks=5`, `weeks=0`). The shared component schema, the generated `int32` binding and the response type do not change. Today `weeks` is the only such parameter.
- Line counts: Part A has 377 production lines and 478 test lines. Part B has about 300 production lines (`statistics.go` 241, `handler.go` +46, SQL 14), about 350 test lines, and 151 YAML lines that were moved as contract text.

### Follow-ups

- When kin-openapi compares an `int32` parameter with an enum, remove `widenEnumIntegerParams`. A dependency change is the Owner's decision (A-2).
- The mockup fixtures (`web/mockups/fixtures/recorded/**`) have no `getStatistics` recording yet. The web task of phase E (076) needs one from `go tool task mockups:fixtures`.

## Report

### What changed

Part A, the pure aggregation (`f8044c8`):

- `internal/planning/stats.go`: `StatsRange(today, weeks)` and `Aggregate(StatsInput) Stats`, as in Contracts › Period and Aggregation. The input types are `StatsInput`, `StatsEntry` and `StatsCompletion`, as the task names them. The output types are `Stats`, `StatsSeries`, `StatsWeek` and `StatsMonth`, with the series kinds `StatsSeriesTag`, `StatsSeriesProject`, `StatsSeriesOther` and `StatsSeriesUntagged`. The code is pure: no clock, no location, no I/O. It uses only `AddDays`, `IsoWeekday` and `tz.IsoWeek`.
- `internal/planning/stats_test.go`: `TestStatsRange` and `TestAggregate` with the subtests `seed`, `series` and `medians_and_late`. The seed inputs are copied from seed.md: the Time entries with `D±n` at 2026-10-14, the Task Tags, and the four completions of the kind completion with `completedAt` = now − H h converted to Europe/Moscow local dates. Every expected value comes from seed.md "Expected derived values", Statistics.

Part B, `getStatistics`:

- Blocks E/8…E/10 are moved into `api/openapi.yaml` in the listed order: the tag `statistics` at the end of `tags:`, `/statistics` at the end of `paths:`, and the six schemas at the end of `components/schemas`. A script compared each block of the old `api-planned.md` with the new `api/openapi.yaml`: all three are byte-identical. In `docs/spec/api-planned.md` each block keeps its heading line and the line "Moved into `api/openapi.yaml` by task 060 Part B.".
- `internal/db/queries/statistics.sql`: `ListStatisticsTimeEntries`, `ListStatisticsCompletions` and `ListAllTaskTags`, copied verbatim from Contracts › Database. `go tool task gen` generated `internal/db/store/statistics.sql.go`, `internal/apigen` and `web/src/api/gen`.
- `internal/httpapi/statistics.go`: `GetStatistics`. Absent `weeks` means 8. The handler reads the Owner location before any query. It computes the period with `StatsRange` from `tz.LocalToday(loc, clock.Now())`. It runs the five reads without a transaction (`ListStatisticsTimeEntries`, `ListStatisticsCompletions`, `ListAllTaskTags`, `ListTags`, `ListProjects`). `from_ms` and `to_ms` are the local midnights from `tz.DeadlineAt(…, "00:00", loc)`. Each `completed_at` becomes its local date through `tz.LocalToday`. The handler then calls `Aggregate` and maps the result to `apigen.Statistics`. Every list is built with `make`. `id` of `other` / `untagged` and `medianRatio` without Tasks stay nil, so they are `null`. The `statisticsError` mapper turns any other error into a logged 500.
- `internal/httpapi/handler.go`: `widenEnumIntegerParams` (see Decisions and Deviations). Without it, the validator answers 400 for `weeks=4`, `8` and `12`.
- `internal/httpapi/statistics_test.go`: `TestGetStatistics` with the subtests `weeks_on_an_empty_instance`, `owner_time_zone_at_a_week_boundary` and `archived_tasks_count`.
- `internal/httpapi/seed_test.go`: the subtest `statistics` (`seedStatisticsValues`). It runs after `timesheet` and before every subtest that writes data. It finds Tags and Projects by name.
- `docs/spec/architecture.md` is not changed: it has no mark of task 060 (`grep -n "060"` finds nothing).

### Acceptance criteria and oracles

- AC-1: the oracles are seed.md "Expected derived values", Statistics (phase E), P-28 and block E/10 (`months`, `StatisticsMonth`). The minutes are the seed.md hour values: «7 ч 30 мин» = 450, «7 ч 15 мин» = 435, «3 ч» = 180, «40 мин» = 40, «2 ч» = 120. The period is the W41/W42 dates of seed.md and the P-28 rule. Proof: `internal/planning/stats_test.go` `TestStatsRange`, `TestAggregate/seed`.
- AC-2: the oracles are P-28 and the descriptions of blocks E/9 (`getStatistics`) and E/10 (`Statistics.tagSeries` / `projectSeries`: "up to 6 …, ties in name order / sidebar order, then `other` …, always present"; `StatisticsMonth.medianRatio`; `completedLateCount`: "after the Deadline moment"). Proof: `TestAggregate/series` (5 subtests), `TestAggregate/medians_and_late`, `TestStatsRange` (also 2026-W50 … 2026-W53 with the months 2026-12 and 2027-01).
- AC-3: the oracles are seed.md "Expected derived values", Statistics (the W41/W42 values, «Перейти на новую CRM» is not counted, and the W42 Project values together equal the Timesheet total «10 ч 55 мин» = 655), block E/9 in `api/openapi.yaml` with the generated request validator (enum 4/8/12: `weeks=5` gives 400 `validation_failed`), and P-28 (ISO weeks in the Owner time zone, Archived Tasks count). Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/statistics`; `internal/httpapi/statistics_test.go` `TestGetStatistics` (the `weeks` rules on an empty Instance; Europe/Moscow 2026-10-11 23:30 → 2026-W41 and 2026-10-12 00:30 → 2026-W42, both still 2026-10-11 in UTC; 2026-08-23 23:30 → outside the period and 2026-08-24 00:30 → 2026-W35; an Archived Task's Time entry and its completion count).

The task-reviewer runs on the same model as this session, so it is not named as an oracle. No criterion is visual, so there are no screenshots.

### Decisions

- Internal names: the output types and series-kind constants named above. `StatsSeriesKind` holds the same strings as `apigen.StatisticsSeriesKind`, and the handler converts one to the other.
- `Aggregate` does not count an entry or a completion dated outside `From … To`. The queries never return one. With this rule the pure function gives the same answer on any input.
- A Tag or Project id that is missing from `TagOrder` / `ProjectOrder` ranks after the listed ones, in ascending id order. The foreign keys prevent this case; the rule only keeps the order deterministic.
- `GetStatistics` keeps a `Valid()` check on `weeks` (400 `validation_failed`, `out_of_range`). The request validator rejects such a value first, so this check only protects against a bypassed validator.
- The seed subtest `statistics` runs before `tags`, `day_plan` and `recurrence`, because `recurrence` completes a seed Task and adds a W42 completion.

### Deviations

- `internal/httpapi/handler.go` is changed, and it is not in the Files table (1 file beyond the table). The cause: kin-openapi v0.149.0 decodes an `int32` query parameter into a Go `int32`. Its enum check (`openapi3.Schema.visitEnumOperation`) matches only a `float64`, a `json.Number` or an `int64` against the `float64` enum members. So with the contract text of block E/10 (`StatisticsPeriod`: `type: integer`, `format: int32`, `enum: [4, 8, 12]`), every valid `weeks` value failed with 400 `invalid_format`. The contract stays byte-identical. `widenEnumIntegerParams` changes only the validator's in-memory copy of the spec: each parameter whose schema is an `int32` integer enum gets a new schema with the same type, enum and bounds and no format. The value is then decoded as `int64`, and the enum still rejects every other value (`weeks=5`, `weeks=0`). The shared component schema, the generated `int32` binding and the response type do not change. Today `weeks` is the only such parameter.
- Line counts: Part A has 377 production lines and 478 test lines. Part B has about 300 production lines (`statistics.go` 241, `handler.go` +46, SQL 14), about 350 test lines, and 151 YAML lines that were moved as contract text.

### Follow-ups

- When kin-openapi compares an `int32` parameter with an enum, remove `widenEnumIntegerParams`. A dependency change is the Owner's decision (A-2).
- The mockup fixtures (`web/mockups/fixtures/recorded/**`) have no `getStatistics` recording yet. The web task of phase E (076) needs one from `go tool task mockups:fixtures`.
