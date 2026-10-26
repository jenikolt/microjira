# 054 — The Day plan read and its Digest section

## Context

053 stored the inputs of the Day plan (P-24, ADR 0006): the Pool column flag (`columns.is_pool`), the Plan date (`tasks.plan_date`), the Day capacity setting (`settings.day_capacity_minutes`) and the Day rules (`day_rules`, `ListDayRules` in `internal/db/queries/day_rules.sql`, weekdays as a bitmask). 052 gave the Tags (`ListTags`, `ListTagIncompatibilities` in `internal/db/queries/tags.sql`) and the shared planning types `planning.Importance`, `planning.TagInfo`, `planning.Tags` with `planning.EffectiveImportance` (`internal/planning/importance.go`). 025 sends the Digest: `Tick` in `internal/reminders/engine.go` ends with `sendDigest`, which reads `ListDigestTasks`, splits the rows with `digestSections` (`internal/reminders/digest.go`) and renders them with `telegram.RenderDigest` (`internal/telegram/render.go`: three sections, at most 15 lines each, «и ещё N», the 4096 loop). 028 seeds the demo data; 052 added the seed Tags.

This task adds what the Day plan derives from those inputs: the pure rules of phase C1 in `internal/planning` (dates, date Tags and Day capacity, binding and incompatible suitability, remaining work, **Slack**, the Day plan order; A-3, A-15), the store-backed package `internal/planstore` that `internal/httpapi` and `internal/reminders` share (A-3), the operations `getDayPlan`, `listPoolTasks` and `planTasks`, the Digest section «План на сегодня» (P-16.2, phase C1; A-10), and the seed data of phase C1 (P-22). It closes the server side of phase C1. The web task of phase C1 uses `getDayPlan`, `listPoolTasks`, `planTasks`, the Day rule operations, `getSettings` / `updateSettings` (`dayCapacityMinutes`), `updateColumn` (`isPool`), `getBoard` (`isPool`, `planDate`), `updateTask` (`planDate`) and `listTags` (`dayRuleCount`).

## Goal

The Instance answers the Day plan of any date with its date Tags, Day capacity, Slack and warnings, offers the Pool Tasks, plans several Tasks at once, and adds «План на сегодня» to the Digest; the seed holds the data of phase C1.

## Dependencies

- 053 is `done` (or its branch `task/053-day-plan-data` exists). Assumed facts:
  - Migration 00011 is applied; `internal/db/queries/day_rules.sql` has `ListDayRules` (`ORDER BY id`); a Day rule's `weekdays` has bit (n − 1) for ISO weekday n; `start_date`, `end_date`, `capacity_minutes` are nullable; `docs/spec/api-planned.md` holds blocks C1/18…C1/20 under "Phase C1", "Task 054 Part B".
  - `internal/db/queries/tags.sql`: `ListTags` in name order (`name_key`, `id`) with `task_count` and `day_rule_count`; `ListTagIncompatibilities` (`tag_id`, `incompatible_tag_id`).
  - `internal/planning`: `AutoArchiveCutoff` (051); `Importance` (`low`, `normal`, `high`, `""` = not set), `TagInfo{NameKey, Default, Incompatible}`, `Tags map[int64]TagInfo`, `EffectiveImportance(own, taskTags, tags)` (052).
  - `internal/httpapi`: `(*Server).ownerLocation`, `s.inTx`, `NotFound`, `Conflict`, `Validation`, `tasksError`; `tz.LocalToday`, `tz.LocalDateLayout`; `ListAgendaCandidates` in `internal/db/queries/agenda.sql` computes `spent_minutes` with `CAST(COALESCE((SELECT SUM(te.minutes) …), 0) AS INTEGER)`.
  - `internal/reminders/engine.go`: `Tick` computes `location` and `today`; `sendDigest(ctx, settings, location, today, now)` calls `e.setLastDigestDate` and returns when `ListDigestTasks` gives no row; `deliver` sends with the key `digest:<today>`; `nextDate`.
  - `internal/telegram/render.go`: `RenderDigest(overdue, dueToday, dueTomorrow []ReminderItem, today, publicURL string) OutMessage`, `renderDigest(…, limit int)`, `digestLineLimit = 15`, `escapeTitle`; `internal/telegram/texts.go`: `TextOverdue`, `TextTodayOn`, `TextTomorrowOn`, `TextMore = "и ещё %d"`.
  - Tests: `newEnv(t, start)` in `internal/reminders/engine_test.go` (`e.link`, `e.project`, `e.column`, `e.task`, `e.exec`, `e.settingsRow`, `e.api.Sent`), `TestDigest`; `TestRenderDigestLimits` in `internal/telegram/render_test.go`; `newTestAPI` (`testNow` = 2026-10-14T08:00:00Z) and `TestSeedDerivedValues` with `seedBoard`, `seedCard`; `TestRun` in `internal/seed/seed_test.go`.
  - `internal/seed`: `seedSettings`, `writeDataset`, `insertTask`, `localDate(now, loc, days)`, `hoursAgo`, `SeedInsertColumn`, `SeedUpdateSettings`; the seed Tag `name → id` map and `taskSpec.Tags` (052).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Part A: the pure rules of phase C1 in `internal/planning`, tested with inputs transcribed from seed.md.
- Part B: `internal/planstore` (`Load`, `DayPlan`, `TodayPlan`, `PoolTasks`), the queries of `plan.sql`, blocks C1/18…C1/20, and `getDayPlan`, `listPoolTasks`, `planTasks` in `internal/httpapi/plan.go`.
- Part C: the Digest section «План на сегодня» and its skip rule; `telegram.RenderDigest` takes a `DigestData`; the seed data of phase C1 (Pool columns, Day capacity, Day rules, Plan dates); the derived-value tests.
- The status marks of this task in `docs/spec/architecture.md`.

## Out of scope

- The page `/plan`, the day switcher, the capacity bar, the dialog «Добавить из пула» and its search field (it filters the returned list on the client), the warning texts, «без оценки», «Запас 3 д», «Не успеть к сроку» — the web task of phase C1.
- `/today` — 056 (it reuses `planstore.TodayPlan`). The Plan draft and «Предлагаю на сегодня» — 058. Cycle Tags on dates and Conflicts — 062.
- The Agenda: none (P-24: it stays as in P-8).
- Replacing `agendaDateAfter` (`internal/httpapi/agenda.go`) and `nextDate` (`internal/reminders/engine.go`) with `planning.AddDays` — later.
- Listing the "Always sent" properties in `required` — later: the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/planning/dates.go` | create | A | `AddDays`, `IsoWeekday` |
| `internal/planning/calendar.go` | create | A | `Rule`, `Covers`, `Calendar`, `TagsOn`, `CapacityOn` |
| `internal/planning/suit.go` | create | A | `Binding`, `Fit`, `Suit`, `InNameOrder` |
| `internal/planning/work.go` | create | A | `RemainingMinutes`, `WorkMinutes` |
| `internal/planning/slack.go` | create | A | `Slack` |
| `internal/planning/dayplan.go` | create | A | `PlanRow`, `SortDayPlan` |
| `internal/planning/calendar_test.go` | create | A | AC-1 |
| `internal/planning/slack_test.go` | create | A | AC-2 |
| `internal/planning/suit_test.go` | create | A | AC-3 |
| `internal/planning/dayplan_test.go` | create | A | AC-4 |
| `internal/db/queries/plan.sql` | create | B | the Day plan queries |
| `internal/planstore/load.go` | create | B | `Inputs`, `Load` |
| `internal/planstore/dayplan.go` | create | B | `DayPlan`, `TodayPlan`, `PoolTasks` |
| `internal/planstore/dayplan_test.go` | create | B | AC-5, AC-7 (store level) |
| `internal/httpapi/plan.go` | create | B | `GetDayPlan`, `ListPoolTasks`, `PlanTasks`, mappers, `planError` |
| `internal/httpapi/plan_test.go` | create | B | AC-5–AC-7 |
| `api/openapi.yaml` | modify | B | blocks C1/18…C1/20 |
| `docs/spec/api-planned.md` | modify | B | the moved blocks leave their headings and the "Moved into" line |
| `internal/telegram/texts.go` | modify | C | `TextPlanToday` |
| `internal/telegram/render.go` | modify | C | `DigestData`, `RenderDigest`, the plan section |
| `internal/telegram/render_test.go` | modify | C | the new `RenderDigest` calls; AC-10 (render) |
| `internal/reminders/engine.go` | modify | C | `sendDigest`: the plan section and the skip rule |
| `internal/reminders/digest_test.go` | modify | C | AC-10 (engine) |
| `internal/db/queries/seed.sql` | modify | C | `SeedInsertColumn` + `is_pool`, `SeedUpdateSettings` + `day_capacity_minutes`, `SeedInsertDayRule`, `SeedSetTaskPlanDate` |
| `internal/seed/data.go` | modify | C | Pool flags, Day rules, Plan dates of seed.md |
| `internal/seed/seed.go` | modify | C | write them in the seed transaction |
| `internal/seed/seed_test.go` | modify | C | AC-9 (rows) |
| `internal/httpapi/seed_test.go` | modify | C | AC-8, AC-9 (API), subtest `day_plan` |
| `docs/spec/architecture.md` | modify | A, B, C | status marks naming task 054 (A: A-15; B: A-3 `internal/planstore/`; C: A-10 Digest section) |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/plan.sql.go`, `internal/db/store/seed.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Part B: move blocks C1/18…C1/20 of `docs/spec/api-planned.md` (Phase C1, Task 054 Part B) into `api/openapi.yaml`, each at the place its heading names, in the listed order. They add:

- tag `plan`;
- `GET /plan` `getDayPlan`: query `date` (LocalDate, absent = today in the Owner time zone) → 200 `DayPlan`; 400, 401, 500;
- `GET /plan/pool` `listPoolTasks` → 200 `PoolTask[]`; 401, 500;
- `POST /plan/tasks` `planTasks` (`PlanTasksRequest {date, taskIds}`, `taskIds` with `minItems: 1`) → 204; 400, 401, 404, 409 `task_archived`, 500;
- schemas `DayPlan` (`date`, `today`, `dateTagIds`, `dayCapacityMinutes`, `capacityTotalMinutes`, `planned`, `notDone`), `DayPlanTask` (the Task, Project and Column fields, `planDate`, `completedAt`, the Deadline triple, `overdue`, `estimateMinutes`, `spentMinutes`, `workMinutes`, `slackDays`, `effectiveImportance`, `tagIds`, `warnings`, `version`), `PlanWarnings` (`missingTagIds`, `incompatibleTagIds`, `afterDeadline`, `exceedsDayCapacity`), `PoolTask`, `PlanTasksRequest`. Every new schema lists all its properties in `required`.

No new error code or field code.

### Database

No migration.

| Query | File | Kind | Part | Purpose |
|---|---|---|---|---|
| `ListDayPlanTasks` | `plan.sql` | `:many` | B | the non-Archived Tasks with `plan_date` = the date, Completed included, joined with Project and Column; Title, ids, Project name and color, Column name, `plan_date`, `completed_at`, the Deadline triple, `estimate_minutes`, `spent_minutes` (as `ListAgendaCandidates`), `importance`, `version` |
| `ListNotDoneTasks` | `plan.sql` | `:many` | B | the same columns for the Tasks that are not Completed, not Archived and have `plan_date` before today |
| `ListPoolTasks` | `plan.sql` | `:many` | B | the Tasks of every Pool column (`c.is_pool = 1`) that are not Completed, not Archived and have `plan_date IS NULL`, `ORDER BY p.position, t.position` |
| `ListTaskTagsForPlan` | `plan.sql` | `:many` | B | `task_id`, `tag_id` of the rows of the two Day plan lists, by `task_id`, then the Tag's `name_key`, `id` |
| `ListPoolTaskTags` | `plan.sql` | `:many` | B | `task_id`, `tag_id` of the `ListPoolTasks` rows, same order |
| `SetTaskPlanDate` | `plan.sql` | `:exec` | B | `UPDATE tasks SET plan_date = ?, version = version + 1, updated_at = ? WHERE id = ?` |
| `SeedInsertColumn` | `seed.sql` | `:one`, modify | C | + `is_pool` |
| `SeedUpdateSettings` | `seed.sql` | `:exec`, modify | C | + `day_capacity_minutes = 240` |
| `SeedInsertDayRule` | `seed.sql` | `:exec` | C | one Day rule |
| `SeedSetTaskPlanDate` | `seed.sql` | `:exec` | C | `plan_date` of one Task; `version` and `updated_at` stay |

Every Day plan read is one query per list, never one query per Task.

### Planning rules (`internal/planning`, Part A)

Pure: no database, no clock, no I/O; dates are local `YYYY-MM-DD` strings, "today" is a parameter.

```go
func AddDays(date string, n int) string // UTC arithmetic on YYYY-MM-DD
func IsoWeekday(date string) int        // 1 = Monday … 7 = Sunday

type Rule struct {
	TagID    int64
	Weekdays uint8  // bit n−1 = ISO weekday n; 0 = no weekday
	Start    string // "" = no date range
	End      string // "" with a Start = an open range
	Capacity *int   // the rule's own Day capacity in minutes; nil = none
}

func (r Rule) Covers(date string) bool

type Calendar struct {
	Rules           []Rule
	DefaultCapacity int // the setting «Время на задачи в день»
}

func (c Calendar) TagsOn(date string) []int64 // ascending ids, each once
func (c Calendar) CapacityOn(date string) int

func Binding(rules []Rule) map[int64]bool

type Fit struct{ Missing, Incompatible []int64 }

func Suit(taskTags, dateTags []int64, binding map[int64]bool, tags Tags) Fit
func (f Fit) OK() bool
func InNameOrder(ids []int64, tags Tags) []int64

func RemainingMinutes(estimate *int, spent int) int
func WorkMinutes(estimate *int, spent int) int
func Slack(today, deadlineDate string, overdue bool, remaining int, cal Calendar) int

type PlanRow struct {
	ID         int64
	Title      string
	Importance Importance // the effective Importance
	DeadlineAt *int64
}

func SortDayPlan(rows []PlanRow)
```

- `Covers`: weekdays only → the bit of `IsoWeekday(date)` is set; a range only → `Start <= date` and (`End == ""` or `date <= End`); both → both (P-24: "with both, the rule covers the chosen weekdays inside the range").
- `TagsOn`: the `TagID` of every covering rule, ascending, each once; callers order them with `InNameOrder`.
- `CapacityOn`: the smallest `Capacity` among the covering rules that have one; else `DefaultCapacity`. 0 means no time for Tasks on that date.
- `Binding`: the `TagID` of every rule (P-23: a Tag that at least one Day rule uses binds its Tasks). Task 062 adds the Cycle to `Calendar`, `TagsOn` and `Binding`.
- `Suit`: `Missing` = the Task's binding Tags when the date carries none of them, else empty; `Incompatible` = the date Tags whose `Incompatible` list holds a Tag of the Task (direction date Tag → Task Tags); a Task without Tags fits every date; `OK()` = both empty.
- `InNameOrder`: by `NameKey` in code-point order, then by id (the order of `ListTags`).
- `RemainingMinutes` = max(0, Estimate − Spent time); 0 without an Estimate (Slack). `WorkMinutes` = `RemainingMinutes`, or 30 without an Estimate (the capacity total, P-24).
- `Slack` (P-24): an Overdue Task → 0 when `remaining` is 0, else −ceil(remaining / `DefaultCapacity`). Otherwise take the dates from `today` to `deadlineDate`, both included, whose `CapacityOn` is above 0; spend `remaining` date by date, at most each date's capacity, and a date that takes any work is used; Slack = the dates left unused. When work is left after the last date, Slack = −ceil(left / `DefaultCapacity`) (the missing days at the setting value, rounded up).
- `SortDayPlan` (P-24 order): effective Importance `high`, `normal`, `low`; then `DeadlineAt` ascending with no Deadline last; then `strings.ToLower(Title)`; then id.

### Day plan rules (`internal/planstore`, Part B)

`planstore` imports `internal/db/store`, `internal/planning` and `internal/tz`, never `internal/apigen`; `internal/httpapi` maps its structs to the schemas.

- `Load(ctx, q *store.Queries, loc *time.Location, now time.Time) (Inputs, error)`: `Inputs{Today string; Now int64; Calendar planning.Calendar; Tags planning.Tags; Binding map[int64]bool}` from `GetSettings` (`day_capacity_minutes`), `ListTags` with `ListTagIncompatibilities`, and `ListDayRules`; `Today = tz.LocalToday(loc, now)`.
- `DayPlan(ctx, q, in, date)`: `planned` = `ListDayPlanTasks(date)`; `notDone` = `ListNotDoneTasks(in.Today)` only when `date == in.Today`, else empty. For every row: `tagIds` in name order; `effectiveImportance` = `EffectiveImportance`; `workMinutes` = `WorkMinutes`; `overdue` = not Completed and `deadline_at <= now`; `slackDays` = `null` without a Deadline or when Completed, else `Slack(in.Today, deadline_date, overdue, RemainingMinutes, cal)` (Slack always counts from today). Warnings only on `planned` rows that are not Completed; a Completed row and every `notDone` row have empty lists and both flags false: `fit := Suit(taskTags, TagsOn(date), binding, tags)`; `missingTagIds` and `incompatibleTagIds` = the lists of `fit` in name order; `afterDeadline` = the Task has a Deadline and `date > deadline_date`; `exceedsDayCapacity` = `workMinutes > CapacityOn(date)`. Both lists in `SortDayPlan` order. `dateTagIds` = `InNameOrder(TagsOn(date))`; `dayCapacityMinutes` = `CapacityOn(date)`; `capacityTotalMinutes` = the sum of `workMinutes` of the `planned` rows that are not Completed.
- `TodayPlan(ctx, q, in)`: the `planned` rows of `in.Today` that are not Completed, in Day plan order, Muted included (the Digest; 056 reuses it for `/today`).
- `PoolTasks(ctx, q, in)`: the `ListPoolTasks` rows in their order, with `tagIds` in name order and `effectiveImportance`.

### Operation rules (`internal/httpapi/plan.go`, Part B)

- Each handler reads the Owner location (`s.ownerLocation`) before any transaction, then `planstore.Load` with `s.clock.Now()`.
- `getDayPlan`: no `date` → `in.Today`; a `date` that is not a real date (`time.Parse(tz.LocalDateLayout, …)`) → 400 `date` = `invalid_format`. A past date is allowed; its `notDone` is empty.
- `listPoolTasks`: `planstore.PoolTasks`; `[]` when there is none.
- `planTasks`: `date` must be a real date (`invalid_format`) and today or later in the Owner time zone (400 `date` = `out_of_range`); an id twice → 400 `taskIds` = `duplicate`. Then one transaction: `GetTask` for every id; an unknown id → 404, an Archived Task → 409 `task_archived`, and then nothing changes. Every Task whose Plan date differs from `date` gets `SetTaskPlanDate(date, now)` (one `version` + 1 and `updated_at` = now); a Task that already has it is left alone. Any other Task may be planned, Completed ones and any Column included (P-24). Answer 204.

### Digest (P-16.2 phase C1, A-10, Part C)

- `sendDigest` adds the section «План на сегодня» after «Завтра»: the Titles of `planstore.TodayPlan` (Plan date today, not Completed, not Archived; Muted included), in Day plan order. A line is `• ` plus the escaped Title, cut to 200 runes like every Bot Title. At most 15 lines, then «и ещё N»; the 4096 loop lowers every section together.
- Skip rule: the Digest is skipped (only `last_digest_date` is written) when every section is empty, the plan section included; a Digest whose only section is «План на сегодня» is sent.
- `telegram.RenderDigest(data DigestData, today, publicURL string) OutMessage` with `type DigestData struct { Overdue, Today, Tomorrow, Plan []ReminderItem }` (tasks 058 and 062 add their fields to it). The URL button «Открыть «Сроки»» is unchanged.

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `TextPlanToday` | «План на сегодня» | P-16.2 (phase C1) |

«и ещё N» is the existing `TextMore`; the bullet `• ` is the existing line form of `render.go`.

### Seed (seed.md "Planning data", phase C1)

- Pool columns: «Сделать» of «Дом» and «Бэклог» of «Работа» (`columnSpec.Pool`); «Ремонт» has none.
- «Время на задачи в день» 240 minutes (`SeedUpdateSettings`, seed.md "Settings written by the command").
- Day rules, in creation order: (1) «работа», weekdays Пн–Пт (31), no range, no own capacity; (2) «выходной», Сб, Вс (96), own capacity 120; (3) «дача», no weekday (0), range D+2 – D+4, no own capacity. `created_at = updated_at = now − 240 h`, as the Projects and Columns (seed.md gives no stamp for Day rules; record it under Decisions).
- Plan dates (`localDate`): «Записаться к стоматологу» D-1 (the command writes the past date directly); «Починить кран на кухне», «Заменить лампочку в коридоре», «Подготовить отчёт за квартал», «Выбрать плитку для ванной» D+0; «Покрасить стены в спальне» D+2.
- The seed writes keep each Task's `version` and `updated_at`; `seed.Summary` and the CLI line keep their five counts.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — pure rules | 1–5 | AC-1–AC-4 | 11 (≈ 520 lines, most of them test data) |
| B — read and plan operations | 6–12 | AC-5–AC-7 | 9 (≈ 500 lines) |
| C — Digest and seed | 13–20 | AC-8–AC-10 | 11 (≈ 480 lines) |

Commits: `feat(planning): add the Day plan rules [task-054 part A]`, `feat(plan): add the Day plan read and planTasks [task-054 part B]`, `feat(reminders): add the Day plan section to the Digest and seed phase C1 [task-054 part C]`.

- After A: the pure rules give the seed.md values; nothing calls them yet; verify is green.
- After B: `getDayPlan`, `listPoolTasks` and `planTasks` work; verify is green.
- After C: the Digest has «План на сегодня»; `microjira seed` writes the phase C1 data and the seed.md values hold through the API; verify is green; the Report is written.

## Steps

Part A — pure rules

1. Create `internal/planning/dates.go` (`AddDays`, `IsoWeekday`: `time.Parse(tz.LocalDateLayout, …)` in UTC and `AddDate`) and `internal/planning/calendar.go` (`Rule`, `Covers`, `Calendar`, `TagsOn`, `CapacityOn`).
2. Create `internal/planning/suit.go` (`Binding`, `Fit`, `Suit`, `OK`, `InNameOrder`) and `internal/planning/work.go` (`RemainingMinutes`, `WorkMinutes`).
3. Create `internal/planning/slack.go` (`Slack`) and `internal/planning/dayplan.go` (`PlanRow`, `SortDayPlan`).
4. Create the four test files with `TestCalendar`, `TestDates`, `TestSlack`, `TestSuit`, `TestSortDayPlan` (AC-1–AC-4). Transcribe the inputs from seed.md: the 8 Tags with ids 1–8 in name order (`NameKey` = the name; «здоровье» default `high`; «нет сил» incompatible [спорт, тяжёлое]); the three rules of "Day rules (phase C1)" at today 2026-10-14 (D+2 – D+4 = 2026-10-16 – 2026-10-18); `DefaultCapacity` 240; Deadline, Estimate and Spent time of the Tasks from "Projects". Take the expected values from "Expected derived values", never from the code.
5. In `docs/spec/architecture.md` replace the marks that name task 054 for the A-15 rule (`(phase C1, planned: task 054)` → `(phase C1, built: task 054)`). Run the Verify lines of Part A.

Part B — read and plan operations

6. Move blocks C1/18…C1/20 from `docs/spec/api-planned.md` (Phase C1, Task 054 Part B) into `api/openapi.yaml`, each where its heading says, byte for byte; each moved block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 054 Part B.".
7. Create `internal/db/queries/plan.sql` with the Part B queries of Contracts; run `go tool task gen`.
8. Create `internal/planstore/load.go` (`Inputs`, `Load`) and `internal/planstore/dayplan.go` (`DayPlan`, `TodayPlan`, `PoolTasks` and their structs), following the Day plan rules.
9. Create `internal/planstore/dayplan_test.go` with `TestDayPlan`, `TestTodayPlan` and `TestPoolTasks` on `db.OpenDataDir(t.Context(), t.TempDir(), clk, logger)`; write the fixture rows by SQL; close the handle in `t.Cleanup`.
10. Create `internal/httpapi/plan.go`: `GetDayPlan`, `ListPoolTasks`, `PlanTasks`, the mappers to `apigen.DayPlan`, `apigen.DayPlanTask`, `apigen.PlanWarnings`, `apigen.PoolTask` (every list built with `make`, so it is `[]`, never `null`), and `planError` (a `*Error` passes, `sql.ErrNoRows` → 404, else a logged 500).
11. Create `internal/httpapi/plan_test.go` with `TestGetDayPlan`, `TestListPoolTasks` and `TestPlanTasks` (AC-5–AC-7).
12. In `docs/spec/architecture.md` replace the mark of A-3 `internal/planstore/` that names task 054. Run the Verify lines of Part B.

Part C — Digest and seed

13. Add `TextPlanToday` to `internal/telegram/texts.go`. In `internal/telegram/render.go` add `DigestData`, change `RenderDigest` to `RenderDigest(data DigestData, today, publicURL string)`, and add the fourth section to `renderDigest` with the `• <Title>` line.
14. In `internal/telegram/render_test.go` move every `RenderDigest` call to `DigestData`, and add `TestRenderDigestPlan` (AC-10, render).
15. In `internal/reminders/engine.go` `sendDigest`: `planstore.Load(ctx, e.q, location, e.clock.Now())`, then `planstore.TodayPlan`; build the plan items (Title and Task id); skip only when the Deadline rows and the plan rows are both empty; pass `DigestData` to `RenderDigest`.
16. In `internal/reminders/digest_test.go` add `TestDigestDayPlan` (AC-10, engine): the subtest `seeded` runs `seed.Run` on the env database with an `os.OpenRoot(t.TempDir())` (closed in `t.Cleanup`), clears `last_digest_date` and calls `Tick`; the subtest `plan_only` inserts one Task with Plan date today and no Deadline.
17. Change `internal/db/queries/seed.sql` as in Contracts and run `go tool task gen`; in `internal/seed/data.go` add `Pool bool` to `columnSpec`, `PlanDays *int` to `taskSpec` and `var dayRules []dayRuleSpec`; in `internal/seed/seed.go` write the Pool flags with the Columns, the Day rules after the Tags, and the Plan date after each `insertTask`.
18. Add the subtest `day_plan` to `TestRun` in `internal/seed/seed_test.go` (AC-9, rows; set `day_capacity_minutes` to 60 before the command) and to `TestSeedDerivedValues` in `internal/httpapi/seed_test.go` (AC-8, AC-9). Find Tasks by Title and Tags by name, never by id.
19. In `docs/spec/architecture.md` replace the mark of the A-10 Digest section «План на сегодня» that names task 054.
20. Run the Verify lines of Part C; write the Report.

## Acceptance criteria

The planning tests (Part A) use today = 2026-10-14 (Wednesday) and the seed inputs of seed.md; the API tests use the harness now 2026-10-14T08:00:00Z with the Owner time zone Europe/Moscow (11:00 local, the reference now of seed.md).

- AC-1 (Part A): from the three seed Day rules and the setting 240: `CapacityOn` and `InNameOrder(TagsOn)` give 240, [работа] for 2026-10-14, 2026-10-15, 2026-10-19, 2026-10-20 and 2026-10-21 (D+0, D+1, D+5–D+7); 240, [дача, работа] for 2026-10-16 (D+2); 120, [выходной, дача] for 2026-10-17 and 2026-10-18 (D+3, D+4). `IsoWeekday("2026-10-14")` = 3; `AddDays("2026-10-14", 7)` = "2026-10-21"; `AddDays("2026-12-31", 1)` = "2027-01-01"; `AddDays("2026-03-29", 1)` = "2026-03-30". Oracle: seed.md "Day capacity and date Tags (phase C1)", P-24 Day rule and Day capacity. Proof: `internal/planning/calendar_test.go` `TestCalendar`, `TestDates`.
- AC-2 (Part A): with the seed Calendar: `Slack` = 3 for «Подготовить отчёт за квартал» (Deadline 2026-10-17, Estimate 360, Spent time 210), 0 for «Починить кран на кухне» (2026-10-14, 60, 30), 3 for «Выбрать плитку для ванной» (2026-10-16, no Estimate), 4 for «Покрасить стены в спальне» (2026-10-18, 480, 300). An Overdue Task gives 0 with no remaining work and −2 with 300 minutes left (−ceil(300 / 240)); a Task with Deadline 2026-10-14 and 300 minutes left gives −1 (60 left after the 240 of today); a Task with Deadline 2026-10-17 and no remaining work gives 4, and 2 when one more rule with own Day capacity 0 covers 2026-10-15 – 2026-10-16 (dates with capacity 0 do not count). Oracle: seed.md "Slack (phase C1)", P-24 Slack rule. Proof: `internal/planning/slack_test.go` `TestSlack`.
- AC-3 (Part A): with the seed Tags and Day rules (binding Tags: работа, выходной, дача): «Разобрать балкон» (выходной, дом, тяжёлое) on 2026-10-15 gives `Missing` [выходной] and `Incompatible` []; on 2026-10-17 it fits; «Покрасить стены в спальне» (дача, тяжёлое) fits 2026-10-16; with one more rule that gives «нет сил» to 2026-10-15, a Task with [спорт] on that date gives `Incompatible` [нет сил] and `Missing` []; a Task without Tags fits every date from 2026-10-14 to 2026-10-21. Oracle: P-23 (phase C1) binding and incompatible rules, seed.md "Tags (phase B)", "Plan draft (phase C2)" («Разобрать балкон» is left out on D+1: its binding Tag «выходной» is not on D+1). Proof: `internal/planning/suit_test.go` `TestSuit`.
- AC-4 (Part A): `SortDayPlan` of today's four planned rows, given in any order, gives «Подготовить отчёт за квартал» (high, Deadline 2026-10-17 12:00), «Починить кран на кухне» (normal, 2026-10-14 18:00), «Выбрать плитку для ванной» (normal, date-only 2026-10-16), «Заменить лампочку в коридоре» (low); with equal Importance and Deadline the lower-case Title decides, then the id; a row without a Deadline comes after every row with one of the same Importance. Oracle: seed.md "Today's Day plan (phase C1)" «План (4)», P-24 order. Proof: `internal/planning/dayplan_test.go` `TestSortDayPlan`.
- AC-5 (Part B): `getDayPlan` without `date` answers `date` = `today` = "2026-10-14". A not Completed Task with Plan date 2026-10-13 is in `notDone` of today and in `planned` of `date=2026-10-13`, and in `notDone` of no other date. A Completed Task with Plan date today is in `planned` and adds nothing to `capacityTotalMinutes`; an Archived Task with Plan date today is in no list. With two more planned Tasks (Estimate 60 with 20 minutes Spent time, and no Estimate), `capacityTotalMinutes` = 70 (40 + 30) and `workMinutes` 40 and 30. `date=2026-02-30` answers 400 `date` = `invalid_format`. `listPoolTasks` lists the Tasks without a Plan date of each Pool column, in the sidebar order of their Projects, then by Position, and leaves out Tasks with a Plan date and every Task outside a Pool column. Oracle: blocks C1/19 (`getDayPlan`, `listPoolTasks` descriptions) and C1/20 (`DayPlan`, `DayPlanTask.workMinutes`), P-24 (capacity total; Archived Tasks are in no Day plan). Proof: `internal/httpapi/plan_test.go` `TestGetDayPlan`, `TestListPoolTasks`; `internal/planstore/dayplan_test.go` `TestDayPlan`, `TestPoolTasks`.
- AC-6 (Part B): `planTasks {date: "2026-10-13", taskIds: [a]}` answers 400 `date` = `out_of_range`; `{date: "2026-10-15", taskIds: [a, a]}` answers 400 `taskIds` = `duplicate`; `{date: "2026-10-15", taskIds: [a, x]}` with an Archived Task x answers 409 `task_archived`, and Task a keeps its Plan date and `version`; an unknown id answers 404 and nothing changes; `{date: "2026-10-15", taskIds: [a, b]}` answers 204, both Tasks then have `planDate` "2026-10-15" and `version` + 1 exactly once; the same call again leaves both `version`s as they are. Oracle: P-24 ("a Plan date set by hand is today or later"), block C1/19 (`planTasks`). Proof: `internal/httpapi/plan_test.go` `TestPlanTasks`.
- AC-7 (Part B): Tags «дача», «нет сил» (incompatible [тяжёлое]) and «тяжёлое»; Day rules: «дача» covers only 2026-10-19, «нет сил» covers only 2026-10-15; Day capacity 240. A Task with Tags «дача», «тяжёлое», Estimate 300, date-only Deadline 2026-10-14 and Plan date 2026-10-15 is in `planned` of `date=2026-10-15` with `missingTagIds` [дача], `incompatibleTagIds` [нет сил], `afterDeadline` true and `exceedsDayCapacity` true; after `moveTask` into a Final column the same row has empty lists and both flags false; a Task without Tags with Estimate 60 on that date has no warning; a not Completed Task with the same Tags and Plan date 2026-10-13 has empty warnings in `notDone` of today. Oracle: P-24 warnings («Не подходит по тегам», «Несовместимо с тегом дня», «План позже срока», «Не помещается в день — разбейте задачу»; none on a Completed Task), block C1/20 (`PlanWarnings`). Proof: `internal/httpapi/plan_test.go` `TestGetDayPlan`; `internal/planstore/dayplan_test.go` `TestDayPlan`.
- AC-8 (Part C): after `seed.Run` at the reference now, `getDayPlan` (today 2026-10-14) answers `dateTagIds` [работа], `dayCapacityMinutes` 240, `capacityTotalMinutes` 210; `notDone` = [«Записаться к стоматологу»] with `slackDays` null and `effectiveImportance` `high`; `planned` = «Подготовить отчёт за квартал» (`effectiveImportance` `high`, `slackDays` 3, `workMinutes` 150), «Починить кран на кухне» (`slackDays` 0, `workMinutes` 30), «Выбрать плитку для ванной» (`slackDays` 3, `estimateMinutes` null, `workMinutes` 30), «Заменить лампочку в коридоре» (`completedAt` set, `effectiveImportance` `low`, `slackDays` null), in this order; every warning list is empty and both flags are false. `date=2026-10-13`: `planned` [«Записаться к стоматологу»], `notDone` []; `date=2026-10-15`: `planned` [] and `notDone` []; `date=2026-10-16`: `planned` [«Покрасить стены в спальне»] with `slackDays` 4, `capacityTotalMinutes` 180, `dayCapacityMinutes` 240, `dateTagIds` [дача, работа]; `date=2026-10-17`: `planned` [], `dayCapacityMinutes` 120, `dateTagIds` [выходной, дача]. Oracle: seed.md "Expected derived values": "Today's Day plan", "Slack", "Other Day plans", "Day capacity and date Tags". Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/day_plan`.
- AC-9 (Part C): after `seed.Run`: `listPoolTasks` = «Оплатить коммунальные услуги», «Купить продукты на неделю», «Разобрать балкон», «Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок», «Настроить резервное копирование ноутбука», in this order; `getBoard` shows `isPool` true only on «Сделать» of «Дом» and «Бэклог» of «Работа», whose `taskCount` stays 4 and 2; `listTags` answers `dayRuleCount` 1 for «выходной», «дача» and «работа» and 0 for every other Tag; `listDayRules` answers the three rules in creation order (weekdays [1, 2, 3, 4, 5]; [6, 7] with `capacityMinutes` 120; [] with `startDate` "2026-10-16" and `endDate` "2026-10-18"); `getSettings.dayCapacityMinutes` is 240, also when the row held 60 before the command. Oracle: seed.md "Columns", "Day rules (phase C1)", "Settings written by the command", "Expected derived values": "Pool columns", "Tag use". Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/day_plan`, `internal/seed/seed_test.go` `TestRun/day_plan`.
- AC-10 (Part C): after seeding at the reference now (Linked chat, Digest time 09:00 passed, `last_digest_date` before today), one `Tick` sends one Digest whose section titles come in the order «Просрочено», «Сегодня», «Завтра», «План на сегодня», and «План на сегодня» lists «Подготовить отчёт за квартал», «Починить кран на кухне», «Выбрать плитку для ванной» (the Completed «Заменить лампочку в коридоре» is left out); a day whose only content is one not Completed Task with Plan date today and no Deadline sends a Digest with only «План на сегодня»; a day with no section sends nothing and records `last_digest_date`; `RenderDigest` with 17 plan items shows 15 lines and «и ещё 2». Oracle: P-16.2 (phase C1: after «Завтра», not Completed, Day plan order, at most 15, then «и ещё N», counts as a section), seed.md "Digest and `/today` (phases C1, T)". Proof: `internal/reminders/digest_test.go` `TestDigestDayPlan` and `TestDigest`, `internal/telegram/render_test.go` `TestRenderDigestPlan`.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/planning RUN=.
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planstore RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetDayPlan|TestListPoolTasks|TestPlanTasks'
go tool task verify
```

Part C:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/telegram RUN=TestRenderDigest
go tool task test:go:one PKG=./internal/reminders RUN=TestDigest
go tool task test:go:one PKG=./internal/httpapi RUN=TestSeedDerivedValues
go tool task test:go:one PKG=./internal/seed RUN=TestRun
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `docs/spec/api-planned.md` no longer holds blocks C1/18…C1/20: only their headings and the "Moved into `api/openapi.yaml` by task 054 Part B." lines remain; `api/openapi.yaml` holds the blocks byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `grep -nE 'planned(: | \()task 054' docs/spec/data-model.md docs/spec/architecture.md` finds nothing.
- `internal/planning` imports neither `database/sql`, `internal/db/…` nor `internal/clock`; `internal/planstore` does not import `internal/apigen`.
- The Bot string «План на сегодня» lives only in `internal/telegram/texts.go`.

## Notes for the worker

- A-9: never call `time.Now()`; "today" is `tz.LocalToday` in the Owner time zone and goes into `internal/planning` as a string; `overdue` is `deadline_at <= now`. Tests use one fake clock. Close every DB handle and `os.Root` in `t.Cleanup`.
- Wrap every sum and flag of a query in `CAST(… AS INTEGER)`, so sqlc types it `int64` (`spent_minutes`). Use distinct `sqlc.arg` names for a nullable and a non-null use (`plan_date` is nullable): one name used for both is typed as the nullable type for both.
- Every new schema lists all its properties in `required`: the mappers must set each field, and every list is built with `make` (a nil Go slice is sent as `null`).
- The blocks moved from `api-planned.md` are copied contract text, not hand-written lines: they do not count in the budget, and their oracle is the byte-identical move. Part B moves ≈ 340 YAML lines (each appears twice in the diff).
- Part A is ≈ 520 lines only because the tests transcribe seed.md; do not split it further.
- Part B builds the Day plan from fixtures; the seed.md values of the Day plan are proven in Part C, after the seed writes the phase C1 data.
- The order and the reads exist once: `internal/httpapi` and `internal/reminders` both go through `internal/planstore`, and `internal/planstore` reads one query per list, never one per Task.
- Slack counts from today for every row, also on another date's Day plan (seed.md: «Покрасить стены в спальне» shows «Запас 4 д» on D+2).
- `exceedsDayCapacity` compares `workMinutes` (30 without an Estimate) with the Day capacity of the Plan date, like the capacity total.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

- Part A (`ee92445`): the pure rules of phase C1 in `internal/planning`: `AddDays`, `IsoWeekday` (`dates.go`); `Rule`, `Covers`, `Calendar`, `TagsOn`, `CapacityOn` (`calendar.go`); `Binding`, `Fit`, `Suit`, `InNameOrder` (`suit.go`); `RemainingMinutes`, `WorkMinutes` (`work.go`); `Slack` (`slack.go`); `PlanRow`, `SortDayPlan` (`dayplan.go`). Tests transcribe the seed.md inputs. A-15 mark → built.
- Part B (`07bd4f8`): blocks C1/18…C1/20 moved byte for byte from `docs/spec/api-planned.md` into `api/openapi.yaml` (a line-based move script, not hand-typed); the planned file keeps the headings and the "Moved into" lines. `internal/db/queries/plan.sql` (six queries of Contracts), `internal/planstore` (`Inputs`, `Load`, `DayPlan`, `TodayPlan`, `PoolTasks`), `internal/httpapi/plan.go` (`GetDayPlan`, `ListPoolTasks`, `PlanTasks`, mappers, `planError`). A-3 mark → built.
- Part C: `telegram.DigestData` and `RenderDigest(data, today, publicURL)` with the fourth section (`TextPlanToday`, line `• <Title>`); `sendDigest` reads `planstore.Load` + `planstore.TodayPlan` and skips only when the Deadline rows and the plan rows are both empty. Seed: `SeedInsertColumn` + `is_pool`, `SeedUpdateSettings` + `day_capacity_minutes = 240`, `SeedInsertDayRule`, `SeedSetTaskPlanDate`; `columnSpec.Pool`, `taskSpec.PlanDays`, `dayRules`; Pool flags, Day rules after the Tags, Plan date after each `insertTask`. A-10 mark → built.

### Decisions

- `planstore.DayPlan` is the function, so its result type is `planstore.Plan`; the rows are `planstore.DayPlanTask` with `planstore.Warnings`, and `planstore.PoolTask`.
- `planning.Suit` returns `Missing` and `Incompatible` already in name order (it has `tags`), and always as non-nil lists; `planstore` uses them as they are.
- `planning.Slack`: a `DefaultCapacity` below 1 counts as 1 (the schema CHECK keeps it 1–1440), so the division never panics. Past the last start or end date of any rule the calendar repeats weekly, so `Slack` never walks a far Deadline (year 9999 would be ~2.9 M dates per row): with no work left it counts the rest of the dates by the weekly pattern; with work left it takes the capacity of one week once — 0 ends the count with all the work left, otherwise it spends whole weeks while work stays left after them and walks at most about one week more. `TestSlack` proves both shortcuts equal a date-by-date walk (`walkSlack`), also for a Deadline in year 9999. Day counts use Unix seconds, not `time.Duration`, which saturates after ~292 years. Dates that do not parse: `Slack` 0, `AddDays` "", `IsoWeekday` 0.
- `planTasks` reads `s.ownerLocation` and `tz.LocalToday` (the same `today` as `planstore.Load`) and skips `planstore.Load`: it needs no planning input.
- `ListTaskTagsForPlan` takes `plan_date` and `not_done_before`; `not_done_before = ""` matches no row (`plan_date < ''`), so a date that is not today and `TodayPlan` read no NotDone Tags.
- `plan.sql` comments are ASCII only: sqlc 1.x failed with "edited query syntax is invalid" on Cyrillic in a comment before `-- name:`.
- Day rules get `created_at = updated_at = now − 240 h`, as the Projects and Columns (seed.md gives them no stamp).
- Seed weekday masks are written `0b0011111` (31) and `0b1100000` (96).
- The Bot string «План на сегодня» stays only in `texts.go`; comments elsewhere say "the plan section" or `TextPlanToday`.
- `TestSeedDerivedValues` sets `day_capacity_minutes = 60` before `seed.Run`, so AC-9 "also when the row held 60" is proven through the API as well as in `TestRun/day_plan`.

### Deviations

- Every Part is over the AGENTS.md commit budget (≈ 500 hand-written lines). Counts are added lines from `git show --numstat`, without generated code (`internal/apigen`, `internal/db/store/*.sql.go`, `web/src/api/gen`) and without the byte-identical YAML move:

  | Part | Commit | Estimate | Added hand-written lines | Files | Tests among them |
  |---|---|---|---|---|---|
  | A | `ee92445` | ≈ 520 in 11 files | 856 | 12 | 444 (`calendar_test.go` 169, `suit_test.go` 99, `dayplan_test.go` 88, `slack_test.go` 88) |
  | B | `07bd4f8` | ≈ 500 in 9 files | 1529 | 7 (+ 3 edited lines of `api-planned.md`) | 741 (`planstore/dayplan_test.go` 383, `httpapi/plan_test.go` 358) |
  | C | `9fc04e4` | ≈ 480 in 11 files | 711 | 14 | 468 (`seed_test.go` 184, `digest_test.go` 103, `seed/seed_test.go` 93, `render_test.go` 88); 49 are this Report |

  Part B code: `planstore/dayplan.go` 338, `httpapi/plan.go` 280, `planstore/load.go` 92, `plan.sql` 77. The commits were not split; the Owner may accept them or ask for a split.
- Repair (review of attempt 1): finding 1 → the table above; finding 2 → `Slack` no longer walks every date when work is left past the last rule date and the Deadline is far (see Decisions), with `TestSlack` subtests "work past the rule dates skips whole weeks like the walk" and "no capacity past the rule dates ends the count"; `calendar.go` gains `weekCapacityFrom` and `daysFrom`.
- Part C changed one comment line in `internal/planstore/dayplan.go` (a Part B file) to keep the Bot string out of it.
- Extra regression test `TestWorkMinutes` in `internal/planning/slack_test.go`.

### Follow-ups

- `web/mockups/fixtures/recorded/**` is not re-recorded: the task allows no web change except `web/src/api/gen`, and 052 Part C left the fixtures the same way after the seed Tags. The seed now also writes Pool flags, Plan dates, Day rules and the Day capacity, so `go tool task mockups:fixtures` will change the recorded Boards; the next mockup or web task of phase C1 re-records them.
- Replacing `agendaDateAfter` and `nextDate` with `planning.AddDays` (Out of scope).

### Acceptance criteria and oracles

| AC | Oracle (independent of this session) | Regression proof |
|---|---|---|
| AC-1 | seed.md "Day capacity and date Tags (phase C1)"; P-24 Day rule and Day capacity | `internal/planning/calendar_test.go` `TestCalendar`, `TestDates` |
| AC-2 | seed.md "Slack (phase C1)"; P-24 Slack rule | `internal/planning/slack_test.go` `TestSlack` |
| AC-3 | P-23 (phase C1) binding and incompatible rules; seed.md "Plan draft (phase C2)" (balcony left out on D+1) | `internal/planning/suit_test.go` `TestSuit` |
| AC-4 | seed.md "Today's Day plan (phase C1)" «План (4)»; P-24 order | `internal/planning/dayplan_test.go` `TestSortDayPlan` |
| AC-5 | `api/openapi.yaml` blocks C1/19, C1/20 (byte-identical move from api-planned.md) and the generated validator; P-24 capacity total, Archived in no Day plan | `internal/httpapi/plan_test.go` `TestGetDayPlan`, `TestListPoolTasks`; `internal/planstore/dayplan_test.go` `TestDayPlan`, `TestPoolTasks` |
| AC-6 | P-24 ("a Plan date set by hand is today or later"); block C1/19 `planTasks`, the generated validator (`minItems: 1`) | `internal/httpapi/plan_test.go` `TestPlanTasks` |
| AC-7 | P-24 warnings (none on a Completed Task); block C1/20 `PlanWarnings` | `internal/httpapi/plan_test.go` `TestGetDayPlan/warnings`; `internal/planstore/dayplan_test.go` `TestDayPlan` |
| AC-8 | seed.md "Expected derived values": "Today's Day plan", "Slack", "Other Day plans", "Day capacity and date Tags" | `internal/httpapi/seed_test.go` `TestSeedDerivedValues/day_plan` |
| AC-9 | seed.md "Columns", "Day rules (phase C1)", "Settings written by the command", "Pool columns", "Tag use" | `internal/httpapi/seed_test.go` `TestSeedDerivedValues/day_plan`; `internal/seed/seed_test.go` `TestRun/day_plan` |
| AC-10 | P-16.2 (phase C1); seed.md "Digest and `/today` (phases C1, T)" | `internal/reminders/digest_test.go` `TestDigestDayPlan`, `TestDigest`; `internal/telegram/render_test.go` `TestRenderDigestPlan` |

No criterion is visual, so no screenshot. The tests of AC-1–AC-4 and AC-8 take their expected values from seed.md, never from the code; AC-8 passed on its first run against the seed.
