# 058 — The Plan draft on the server

## Context

Phase C2 (P-1) adds the **Plan draft** (P-25): the Instance proposes Tasks for one date, today or later, and the Owner accepts or removes them. There is one draft per date; a new one replaces the old one. In the morning, at «Время дайджеста», the Instance builds today's draft when today's Day plan is empty, and the Digest offers it as «Предлагаю на сегодня» with the buttons «Принять план» and «Открыть план» (P-16.2 (C2), P-16.4 (C2); the first person is an Owner exception of P-20). ADR 0006: the Instance only proposes; only the Owner's accept sets a Plan date, and the Instance never moves an accepted Task.

What exists:

- 054: the pure rules of `internal/planning` (`Calendar` with `TagsOn` and `CapacityOn`, `Rule`, `Tags`, `Binding`, `Suit`, `RemainingMinutes`, `WorkMinutes`, `Slack`, `PlanRow`, `SortDayPlan`, `AddDays`; 052 B added `EffectiveImportance`); `internal/planstore` (`Load` → `Inputs{Today, Calendar, Tags, Binding}`, `DayPlan`, `TodayPlan`, `PoolTasks`); `internal/db/queries/plan.sql` (`ListDayPlanTasks`, `ListNotDoneTasks`, `ListPoolTasks`, `ListTaskTagsForPlan`, `SetTaskPlanDate`); `internal/httpapi/plan.go` (`GetDayPlan`, `ListPoolTasks`, `PlanTasks`); and the Digest section «План на сегодня» (`sendDigest`, `telegram.RenderDigest(DigestData)`).
- 055: keyboards in rows of 2 (`OutMessage.Keyboard`) and the callback flow with `ButtonOutcome` and `TaskActions`; 056 added `CaptureFromBot`.
- 025: `(*reminders.Engine).Tick` in `internal/reminders/engine.go`: the «Уведомления» and Bot checks first, then the Reminders and the Digest (A-10).

This task adds the pure draft rules, migration 00014, the four draft operations and `DayPlan.draft`, the morning draft (rule 0 of `Tick`), the Digest section «Предлагаю на сегодня» with its buttons, and the Bot «Принять план». It follows P-23 (C1 suitability), P-24 (Slack, «Не помещается в день — разбейте задачу»), P-25, ADR 0006, A-9, A-10 and A-11.

## Goal

The Instance builds a Plan draft for a date on request and every morning, keeps one per date, lets the Owner accept or remove its Tasks, and offers today's draft in the Digest with «Принять план».

## Dependencies

- 057 is `done` (or its branch `task/057-recurrence-server` exists), and through it 052–056 and the v1 task 025. Assumed facts:
  - 054 A: `Slack(today, deadlineDate string, overdue bool, remaining int, cal Calendar) int`; `RemainingMinutes` and `WorkMinutes(estimate *int, spent int) int` (30 without an Estimate); `Suit(taskTags, dateTags []int64, binding map[int64]bool, tags Tags) Fit` with `Fit.OK()`; `Calendar.TagsOn(date) []int64` (ascending ids) and `Calendar.CapacityOn(date) int`; `InNameOrder(ids, tags)`; `Tags` = `map[int64]TagInfo{NameKey, Default, Incompatible}` and `EffectiveImportance(own, taskTags, tags)` (052 B).
  - 054 B: `planstore.Load(ctx, q, loc, now time.Time) (Inputs, error)` with `Inputs{Today, Now, Calendar, Tags, Binding}`; `planstore.DayPlan(ctx, q, in, date)` answers the date's capacity total (the `WorkMinutes` of its Tasks that are not Completed); `ListDayPlanTasks(date)` (non-Archived Tasks with that Plan date, Completed ones included, joined with Project and Column, with `spent_minutes`); `SetTaskPlanDate` (`plan_date = ?, version = version + 1, updated_at = ?`); `GetDayPlan` maps a `planstore` Day plan to `apigen.DayPlan`.
  - 054 C: `telegram.DigestData{Overdue, Today, Tomorrow, Plan []ReminderItem}`, the «План на сегодня» section of `sendDigest` and its skip rule; `TextPlanToday`.
  - 055/056: `Button{Text, Data, URL}`, `OutMessage.Keyboard`, `keyboard` rows; `parseCallbackData`, `outcomeLine`, `ButtonOutcome`, `TaskActions` and `fakeActions`.
  - 025: `reminders.New(Options{DB, Clock, Telegram, Logger, …})` keeps only `q` of `DB`; `newEnv` in `internal/reminders/engine_test.go`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `planning.BuildDraft` and `planning.DraftReason`.
- Migration 00014; blocks C2/1…C2/5; `plan_drafts.sql`; `internal/planstore/draft.go`; `buildPlanDraft`, `acceptPlanDraft`, `acceptPlanDraftItem`, `removePlanDraftItem`; `DayPlan.draft`.
- `planstore.EnsureMorningDraft` as rule 0 of `Tick`; the Digest section «Предлагаю на сегодня» and its buttons; the callback `v1:acceptplan:<YYYYMMDD>`; `AcceptPlanFromBot`.
- The status words of the subsections this task builds.

## Out of scope

- The draft block of the Plan page: «Предложить план», «Принять всё», «Принять», «Убрать», the reason chips and their texts — the web task of phase C2.
- Cycle Tags and `predictedTagIds` in the draft — task 062.
- Conflicts — tasks 061 and 062.
- Making `DayPlan.draft` required — the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/planning/draft.go` | create | A | `Candidate`, `DraftItem`, `BuildDraft`, `Reason`, `DraftReason` |
| `internal/planning/draft_test.go` | create | A | AC-1 on the seed inputs |
| `internal/db/migrations/00014_plan_drafts.sql` | create | B | `plan_draft_items`, `settings.last_morning_draft_date` |
| `internal/db/queries/plan_drafts.sql` | create | B | the draft queries |
| `api/openapi.yaml` | modify | B | blocks C2/1…C2/5 |
| `docs/spec/api-planned.md` | modify | B | the moved blocks leave their heading and one line |
| `internal/planstore/draft.go` | create | B | build, read, accept and remove |
| `internal/planstore/draft_test.go` | create | B | `TestDraftStore` |
| `internal/httpapi/plan_drafts.go` | create | B | the four operations |
| `internal/httpapi/plan_drafts_test.go` | create | B | AC-2, AC-3 |
| `internal/httpapi/plan.go` | modify | B | `DayPlan.draft` |
| `internal/planstore/morning.go` | create | C | `EnsureMorningDraft` |
| `internal/planstore/morning_test.go` | create | C | `TestEnsureMorningDraft` |
| `internal/db/queries/settings.sql` | modify | C | `SetLastMorningDraftDate` |
| `internal/reminders/engine.go` | modify | C | `Engine.db`; rule 0; the draft section and its buttons |
| `internal/reminders/engine_test.go` | modify | C | `TestMorningDraftDigest` |
| `internal/telegram/render.go` | modify | C | `DigestData.PlanIsDraft`, `DraftDate`; the section title and the buttons |
| `internal/telegram/texts.go` | modify | C | the strings below |
| `internal/telegram/callbacks.go` | modify | C | the action `acceptplan` |
| `internal/telegram/service.go` | modify | C | `OutcomePlanAccepted`, `AcceptPlanFromBot` in `TaskActions` |
| `internal/telegram/callbacks_test.go` | modify | C | `fakeActions.AcceptPlanFromBot`; `TestCallbackAcceptPlan` |
| `internal/httpapi/bot_actions.go` | modify | C | `AcceptPlanFromBot` |
| `internal/httpapi/bot_actions_test.go` | modify | C | `TestAcceptPlanFromBot` |
| `docs/spec/data-model.md` | modify | C | status word of 00014 |
| `docs/spec/architecture.md` | modify | C | status words of the phase C2 text |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/plan_drafts.sql.go`, `internal/db/store/settings.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks C2/1…C2/5 of `docs/spec/api-planned.md` (Phase C2, Task 058 Part B) into `api/openapi.yaml`, each at the place its heading names, in the listed order. Each block leaves its heading line and the one line "Moved into `api/openapi.yaml` by task 058 Part B." in `api-planned.md`. The blocks add:

- the path parameter `DraftDate` (C2/1);
- under the tag `plan` (C2/2): `buildPlanDraft` (POST `/plan/drafts`, body `BuildPlanDraftRequest {date}`, 200 `PlanDraft`, 400); `acceptPlanDraft` (POST `/plan/drafts/{date}/accept`, 204, 404); `acceptPlanDraftItem` (POST `/plan/drafts/{date}/items/{taskId}/accept`, 204, 404); `removePlanDraftItem` (DELETE `/plan/drafts/{date}/items/{taskId}`, 204, 404);
- schemas `BuildPlanDraftRequest`, `PlanDraftReason` (`not_done`, `slack`, `high_importance`, `day_tag`, `none`), `PlanDraft {date, items}` and `PlanDraftItem` with its 22 required fields (`taskId`, `title`, `projectId`, `projectName`, `projectColor`, `columnId`, `columnName`, `placed`, `deadlineDate`, `deadlineTime`, `deadlineAt`, `overdue`, `estimateMinutes`, `spentMinutes`, `workMinutes`, `slackDays`, `effectiveImportance`, `tagIds`, `reason`, `reasonDate`, `reasonTagId`, `version`) (C2/3);
- `DayPlan.draft` (nullable `PlanDraft`; always sent, optional in the schema until the contract close) (C2/4) and one sentence in `getDayPlan` with its new `Rules:` line (C2/5).

No new error code: a date before today is the field code `out_of_range`, a missing draft or item 404 `not_found`.

### Database

Migration `internal/db/migrations/00014_plan_drafts.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00014, copied verbatim below `-- +goose Up`: `plan_draft_items (draft_date, task_id, position, placed, created_at)` with the primary key `(draft_date, task_id)` and `task_id` `ON DELETE CASCADE`, and `settings.last_morning_draft_date`. A draft exists for a date while it has a row; `position` may have gaps.

| Name | Kind | Purpose |
|---|---|---|
| `ListDraftCandidates` | `:many` | Tasks that are not Completed and not Archived and have `plan_date < sqlc.arg(today)` (any Column) or sit in a Pool column with `plan_date IS NULL`; with the Deadline, `deadline_at`, Estimate, `importance`, `created_at` and `spent_minutes` |
| `ListDraftCandidateTags` | `:many` | `task_id, tag_id` of those Tasks, one query for all of them |
| `DeleteDraft` | `:exec` | every row of one `draft_date` |
| `InsertDraftItem` | `:exec` | one row |
| `ListDraftItems` | `:many` | the rows of one date in `position` order, joined with the Task, its Project and Column, with `spent_minutes`, `completed_at`, `archived_at`, `plan_date`, `version` |
| `ListDraftItemTags` | `:many` | `task_id, tag_id` of the Tasks of one draft |
| `DeleteDraftItem` | `:execrows` | one row |
| `CountPlacedDraftItems` | `:one` | the `placed = 1` rows of a date |
| `CountDraftItems` | `:one` | the rows of a date |
| `DeleteDraftsBefore` | `:exec` | rows with `draft_date < today` (morning) |
| `SetLastMorningDraftDate` (`settings.sql`, Part C) | `:exec` | `last_morning_draft_date = ?, updated_at = ?` |

### Pure draft (Part A, P-25)

```go
type Candidate struct {
	ID        int64
	PlanDate  string     // "" = no Plan date
	TagIDs    []int64
	Effective Importance // effective Importance (P-23)
	Slack     *int       // nil = no Deadline
	Overdue   bool
	Work      int        // WorkMinutes: 30 without an Estimate
	CreatedAt int64
}

type DraftItem struct {
	ID     int64
	Placed bool
}

// plannedWork is the capacity total of the date's Day plan: the WorkMinutes of
// its Tasks that are not Completed.
func BuildDraft(date, today string, plannedWork int, candidates []Candidate, cal Calendar, tags Tags, binding map[int64]bool) []DraftItem

type Reason struct {
	Kind   string // not_done | slack | high_importance | day_tag | none
	Date   string // the Plan date of not_done
	TagID  int64  // the Tag of day_tag
}

func DraftReason(c Candidate, date, today string, dateTags []int64, binding map[int64]bool, tags Tags) Reason
```

`BuildDraft`, exactly:

1. The store has already filtered the candidates (not Completed, not Archived; a Plan date before today, or a Pool column and no Plan date). Drop every candidate with `!Suit(c.TagIDs, dateTags, binding, tags).OK()`, where `dateTags = cal.TagsOn(date)`.
2. Sort with this comparison; the first difference decides: (1) `PlanDate != "" && PlanDate < today` first; (2) `Slack != nil && *Slack <= 0` first, and among those the lower Slack first; (3) the higher effective Importance first (high, normal, low); (4) the lower Slack first, no Slack last; (5) the earlier `CreatedAt`, then the lower `ID`.
3. `left := cal.CapacityOn(date) − plannedWork`: the Tasks already in the date's Day plan use their part of the Day capacity first.
4. For each candidate in order: `Work > cal.CapacityOn(date)` → `{Placed: false}` (larger than the whole Day capacity: listed, never accepted); else `Work <= left` → `{Placed: true}` and `left -= Work`; else it is left out.

`DraftReason`, the first rule that applies: `PlanDate < today` → `not_done` with `Date = PlanDate`; `Slack != nil && *Slack <= 0` → `slack`; effective Importance high → `high_importance`; a binding Tag of the Task that `dateTags` holds → `day_tag` with the first such Tag in name order (`InNameOrder`: `NameKey`, then id, the name order of block B/2); `Slack != nil` → `slack`; else `none`. An Overdue Task has a Slack of 0 or below, so its reason is `slack`; the web shows «Просрочена» for it (P-24).

### Storage and operations (Part B, P-25, F-12 (a))

The read filter (the P-25 candidate rule: neither Completed nor Archived, and a Task planned for today or later is never a candidate): a read returns an item only while its Task exists (the cascade removes the row otherwise), is not Completed, is not Archived and has no Plan date of today or later (an accepted or otherwise planned Task drops out). Reads ignore a date before today. The 404 checks below use the same filter: an item a read does not return is not in the draft. The discard checks count rows (`CountPlacedDraftItems`, `CountDraftItems`), as data-model.md 00014 says ("the accept or remove that takes out the last `placed = 1` row deletes every row of that date"). Rows leave only by the rules below, by `DeleteDraftsBefore` and by the Task cascade.

`internal/planstore/draft.go` (planstore never imports `internal/apigen`), each function inside the caller's transaction:

- `BuildDraft(ctx, q, in Inputs, date string, now int64)`: reads the capacity total of the date's Day plan (as `planstore.DayPlan` computes it), the candidates and their Tags; makes each `planning.Candidate` (`Slack` = `planning.Slack(today, deadline_date, overdue, RemainingMinutes, cal)` when the Task has a Deadline, `Overdue = deadline_at <= now`, `Work = WorkMinutes`, `Effective` = `EffectiveImportance`); calls `planning.BuildDraft`; then `DeleteDraft(date)` and one `InsertDraftItem` per item (position = its index, `placed`, `created_at = now`). A result without items stores nothing. A result with only not-placed items is stored (F-12 (a)): it stays until it is rebuilt, its date passes or its last item is removed.
- `Draft(ctx, q, in, date)`: nil when `date < today` or no row passes the filter; else the passing items in `position` order with their Slack, `overdue`, `workMinutes`, effective Importance, Tags in name order and `DraftReason`, all computed at read time; placement and order stay as built.
- `AcceptDraft(ctx, q, in, date, now)`: no placed item that passes the filter → "no draft" (404); else `SetTaskPlanDate(date)` for every such item (one `version + 1` each) and `DeleteDraft(date)`.
- `AcceptDraftItem(ctx, q, in, date, taskID, now)`: the Task is not a placed item that passes the filter → 404 (a Task that is not placed is never accepted); else `SetTaskPlanDate(date)`, `DeleteDraftItem`, and when `CountPlacedDraftItems` is then 0, `DeleteDraft(date)`.
- `RemoveDraftItem(ctx, q, in, date, taskID)`: the Task is not an item that passes the filter → 404; else `DeleteDraftItem`; when the removed item was placed and `CountPlacedDraftItems` is now 0, or `CountDraftItems` is now 0, `DeleteDraft(date)`. The Task itself does not change.

`internal/httpapi/plan_drafts.go`: the Owner location is read before the transaction (A-9) and `planstore.Load` runs inside it. `buildPlanDraft` checks `date`: not a real date (`time.Parse` with `tz.LocalDateLayout`) → 400 `invalid_format` on `date`, as `updateTask` checks a Deadline; before today → 400 `out_of_range` on `date`. It answers 200 with the draft as `Draft` reads it after the build; an empty result answers `{date, items: []}`. The other three answer 204 or 404. `getDayPlan` (`internal/httpapi/plan.go`) sets `draft` from `planstore.Draft(date)`, or `null`. The mapper sets every field of `PlanDraftItem`; `items` and `tagIds` are non-nil slices.

### Morning draft (Part C, P-25, A-10 rule 0)

`planstore.EnsureMorningDraft(ctx context.Context, db *sql.DB, loc *time.Location, now time.Time) (built bool, err error)`: `today = tz.LocalToday(loc, now)`, `hhmm = now.In(loc).Format("15:04")`. When `hhmm >= settings.digest_time` and `last_morning_draft_date != today`, in one transaction:

1. `SetLastMorningDraftDate(today)`.
2. `DeleteDraftsBefore(today)`.
3. When today's Day plan is empty (`ListDayPlanTasks(today)` has no row: Completed Tasks count), build today's draft as `BuildDraft` does, but store it only when it has a placed item: the morning build keeps no draft without a placed Task (unlike a build by the Owner, F-12 (a)). A morning build that places no Task inserts no row and leaves the rows of today as they are (data-model.md 00014: "The morning build inserts no rows when it places no Task").

`Tick` runs it as rule 0, right after reading the settings, the Owner location and today, before the «Уведомления» and Bot checks: P-25 sets no Bot condition. An error is logged and the Tick goes on. `Engine` keeps `options.DB` for the transaction.

### Digest (Part C, P-16.2 (C2), P-25 morning)

- `sendDigest`: when today's draft (as `Draft` reads it) has a placed item and today's Day plan is empty (no row of `ListDayPlanTasks(today)`), `DigestData.PlanIsDraft = true`, `DraftDate = today` and `Plan` = the placed items in draft order. `RenderDigest` then titles the section `TextSuggestToday` in place of «План на сегодня», with the same `• <Title>` lines and the same cut of 15 then «и ещё N». A draft of only not-placed items gives no line and replaces nothing. The skip rule of 054 C counts this section.
- Buttons with the draft section, in this order and 2 per row: the callback «Принять план» (`v1:acceptplan:<YYYYMMDD of today>`), the URL «Открыть план» (`<public URL>/plan`), the URL «Открыть «Сроки»» (`<public URL>/`): rows [«Принять план», «Открыть план»], [«Открыть «Сроки»»]. Without a public URL only [«Принять план»]. Without the draft section the keyboard stays as before.

### «Принять план» (Part C, P-16.4 (C2), A-11)

- `parseCallbackData` accepts `v1:acceptplan:<YYYYMMDD>` whose 8 digits form a real date; anything else gets the empty answer of 026.
- `TaskActions.AcceptPlanFromBot(ctx context.Context, date string) (ButtonOutcome, error)` on `*httpapi.Server`: `planstore.AcceptDraft(date)` in one transaction → `OutcomePlanAccepted` → line `LinePlanAccepted`, keyboard removed (the 026 edit).
- The press when that draft has no placed Task left, or its date has passed (F-8 (a)): `planstore.AcceptDraft` answers "no draft" and writes nothing; `AcceptPlanFromBot` returns `OutcomePlanGone` → line `LinePlanGone`, keyboard removed (the 026 edit).
- The access check, the answer first and the duplicate guard are 026's, unchanged.

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `TextSuggestToday` | «Предлагаю на сегодня» | P-16.2 (C2); P-20 Owner exception |
| `ButtonAcceptPlan` | «Принять план» | P-16.2 (C2), P-16.4 (C2) |
| `ButtonOpenPlan` | «Открыть план» | P-16.2 (C2) |
| `LinePlanAccepted` | «✅ План принят» | P-16.4 (C2) |
| `LinePlanGone` | «Черновик плана уже устарел» | P-16.4 (C2), F-8 (a) |
| `CallbackAcceptPlan` | `v1:acceptplan:%s` (protocol, not copy) | A-11 |
| `PlanURLFormat` | `%s/plan` (protocol, not copy) | P-16.2 (C2) |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — pure draft | 1–3 | AC-1 | 2 (≈ 420 lines, data-heavy tests; do not split) |
| B — storage and operations | 4–11 | AC-2, AC-3 | 9 (≈ 500 lines; the moved YAML not counted) |
| C — morning, Digest, «Принять план» | 12–20 | AC-4, AC-5 | 14 (≈ 480 lines) |

Commits: `feat(planning): the Plan draft rules [task-058 part A]`, `feat(plan): Plan draft storage and operations [task-058 part B]`, `feat(reminders): the morning Plan draft and the accept-plan button [task-058 part C]`.

- After A: the pure draft is tested on the seed inputs; nothing calls it yet; verify is green.
- After B: the four operations and `DayPlan.draft` work; the Digest is unchanged; verify is green.
- After C: the morning draft, the Digest section and «Принять план» work; verify is green; the Report is written.

## Steps

Part A — pure draft

1. Create `internal/planning/draft.go` (Contracts → Pure draft).
2. Create `internal/planning/draft_test.go` with `TestBuildDraft` and `TestDraftReason`. Transcribe the inputs from seed.md "Planning data" and the seed Task tables at the reference now (the three Day rules and 240; the Tags; the candidates with their Plan dates, Deadlines, Estimates and Spent time; the D+0 Day plan work of 210 minutes); reuse the seed fixtures of the 054 A tests when they exist in the package. Never import `internal/seed` here.
3. Run the Verify lines of Part A.

Part B — storage and operations

4. Create `internal/db/migrations/00014_plan_drafts.sql`: line 1 `-- +goose Up`, then the 00014 block of `docs/spec/data-model.md`, Planned changes, verbatim.
5. Move blocks C2/1…C2/5 from `docs/spec/api-planned.md` into `api/openapi.yaml` (Contracts → API), leaving each heading and its "Moved into …" line.
6. Create `internal/db/queries/plan_drafts.sql` (Contracts → Database, without `SetLastMorningDraftDate`); run `go tool task gen`.
7. Create `internal/planstore/draft.go` (Contracts → Storage and operations) and `draft_test.go` (`TestDraftStore`: the read filter, the discard rules, a date before today).
8. Create `internal/httpapi/plan_drafts.go` with the four handlers.
9. In `internal/httpapi/plan.go` set `DayPlan.draft`.
10. Create `internal/httpapi/plan_drafts_test.go` with `TestPlanDraftBuild`, `TestPlanDraftItems` and `TestPlanDraftNotPlaced` (seeded database at the reference now).
11. Run the Verify lines of Part B.

Part C — morning, Digest, «Принять план»

12. Add `SetLastMorningDraftDate` to `internal/db/queries/settings.sql`; run `go tool task gen`.
13. Create `internal/planstore/morning.go` with `EnsureMorningDraft` and `morning_test.go` with `TestEnsureMorningDraft`.
14. In `internal/reminders/engine.go` keep `options.DB` in `Engine`, run rule 0 at the start of `Tick`, and give `sendDigest` the draft section (Contracts → Morning draft, Digest).
15. In `internal/telegram/render.go` add `DigestData.PlanIsDraft` and `DraftDate`, the section title and the buttons; in `texts.go` add the strings.
16. In `internal/telegram/service.go` add `OutcomePlanAccepted`, `OutcomePlanGone` and `AcceptPlanFromBot` to `TaskActions`; in `callbacks.go` parse `acceptplan`, call it and word `LinePlanAccepted` or `LinePlanGone`.
17. In `internal/httpapi/bot_actions.go` implement `AcceptPlanFromBot` over `planstore.AcceptDraft`.
18. Tests: `TestMorningDraftDigest` (`engine_test.go`); `fakeActions.AcceptPlanFromBot` and `TestCallbackAcceptPlan` (`callbacks_test.go`); `TestAcceptPlanFromBot` (`bot_actions_test.go`).
19. In `docs/spec/data-model.md` and `docs/spec/architecture.md`, replace every mark `(phase C2, planned: task 058)` with `(phase C2, built: task 058)` and every `Status: planned (task 058 …)` with `Status: built (task 058)`.
20. Run the Verify lines of Part C; write the Report.

## Acceptance criteria

The reference now of seed.md is Wed 2026-10-14 11:00 Europe/Moscow (`2026-10-14T08:00:00Z`): D+0 = 2026-10-14, D+1 = 2026-10-15, D-1 = 2026-10-13. Linked chat 555, user 777.

- AC-1 (A): `BuildDraft` on the seed inputs for D+1 (empty Day plan, capacity 240, date Tags [работа]) gives five placed items in this order: «Записаться к стоматологу» (reason `not_done`, Date D-1), «Оплатить коммунальные услуги» (`slack`; Overdue, Slack 0), «Купить продукты на неделю» (`slack`, Slack 2), «Настроить резервное копирование ноутбука» (`slack`, Slack 7), «Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок» (`day_tag`, работа); «Разобрать балкон» is absent (its binding Tag «выходной» is not on D+1); the work adds up to 240. For D+0 (Day plan work 210 of 240) only «Записаться к стоматологу» is placed (30 min), and no other candidate is listed. A candidate with work 300 on a date of capacity 240 is listed with `Placed` false; a candidate of 60 min with 30 min left is left out. Oracle: seed.md "Plan draft (phase C2)", P-25 (candidates, order, fill, reason chip). Proof: `internal/planning/draft_test.go` `TestBuildDraft`, `TestDraftReason`.
- AC-2 (B): on a database seeded at the reference now, `buildPlanDraft {date: "2026-10-15"}` → 200 with the five AC-1 items in that order, each `placed` true, with `reason` as in AC-1, `reasonDate` 2026-10-13 on «Записаться к стоматологу», `reasonTagId` = the id of «работа» on the last item, `overdue` true and `slackDays` 0 on «Оплатить коммунальные услуги», and `workMinutes` 30, 30, 30, 120, 30. `getDayPlan?date=2026-10-15` answers the same `draft`. A second build of that date replaces the first (no repeated rows). `{date: "2026-10-13"}` → 400 `out_of_range`; `{date: "2026-11-31"}` → 400 `invalid_format`. After `buildPlanDraft {date: "2026-10-14"}`, `getDayPlan` answers `draft.items` = [«Записаться к стоматологу»], placed. Oracle: seed.md "Plan draft (phase C2)", blocks C2/2–C2/5 of `api/openapi.yaml`. Proof: `internal/httpapi/plan_drafts_test.go` `TestPlanDraftBuild`.
- AC-3 (B): on the D+1 draft, `acceptPlanDraftItem` of «Купить продукты на неделю» → 204, its `planDate` 2026-10-15 and `version` + 1, and it leaves the draft; the same call again → 404. `removePlanDraftItem` of «Настроить резервное копирование ноутбука» → 204 and the Task unchanged (`version` equal, `planDate` `null`). Once the last placed Task is accepted or removed, `getDayPlan.draft` is `null` and `acceptPlanDraft` of that date → 404. `acceptPlanDraft` on a fresh D+1 draft gives every placed Task `planDate` 2026-10-15 and the draft is gone. A draft row of 2026-10-13 written directly is never returned. With a Day rule that gives D+1 its own capacity 0: `buildPlanDraft` answers only items with `placed` false; a later `getDayPlan` still returns them in `draft`; `acceptPlanDraft` → 404 and nothing changes; removing one item keeps the rest; removing the last one makes `draft` `null` (F-12 (a)). Oracle: P-25 (accept, «Убрать», discard), P-24 «Не помещается в день — разбейте задачу», F-12. Proof: `internal/httpapi/plan_drafts_test.go` `TestPlanDraftItems`, `TestPlanDraftNotPlaced`; `internal/planstore/draft_test.go` `TestDraftStore`.
- AC-4 (C): Owner zone Europe/Moscow, «Время дайджеста» 09:00, an empty Day plan for today and two Pool Tasks: `EnsureMorningDraft` at 08:59 local builds nothing; at 09:00:10 it builds today's draft and sets `last_morning_draft_date` to today; a second call the same day builds nothing; a draft row of yesterday is deleted; with one Task planned for today it builds none; when no candidate is placed it stores nothing. `Tick` builds the draft also with «Уведомления» off. The Digest of that day has «Предлагаю на сегодня» with the placed Titles in place of «План на сегодня», and the rows [«Принять план» `v1:acceptplan:<YYYYMMDD>`, «Открыть план» `<public URL>/plan`], [«Открыть «Сроки»» `<public URL>/`]; without a public URL only [«Принять план»]. Oracle: P-25 (morning), P-16.2 (C2), A-10. Proof: `internal/planstore/morning_test.go` `TestEnsureMorningDraft`, `internal/reminders/engine_test.go` `TestMorningDraftDigest`.
- AC-5 (C): «Принять план» from user 777 in chat 555 on that Digest: every placed Task of today's draft gets `planDate` = today with `version` + 1, the draft is gone, and the message gets «✅ План принят» and no keyboard; the same press from chat 556 → one answer «Нет доступа», no change; `v1:acceptplan:20261340` → one answer without text, nothing else; a press of `v1:acceptplan:20261013` (a past draft date) → one answer, no Task changes, and the message gets «Черновик плана уже устарел» and no keyboard. Oracle: P-16.4 (C2), A-11. Proof: `internal/httpapi/bot_actions_test.go` `TestAcceptPlanFromBot`, `internal/telegram/callbacks_test.go` `TestCallbackAcceptPlan`.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/planning RUN='TestBuildDraft|TestDraftReason'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planstore RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN='TestPlanDraft|TestGetDayPlan'
go tool task verify
```

Part C:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planstore RUN=TestEnsureMorningDraft
go tool task test:go:one PKG=./internal/reminders RUN=.
go tool task test:go:one PKG=./internal/telegram RUN=TestCallback
go tool task test:go:one PKG=./internal/httpapi RUN=TestAcceptPlanFromBot
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to `docs/spec/data-model.md`, Planned changes, 00014, below the goose annotation (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks C2/1…C2/5 (each leaves its heading and the "Moved into …" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `docs/spec/data-model.md` and `docs/spec/architecture.md` say `built` in every mark that named task 058 as planned: `(phase C2, built: task 058)` and `Status: built (task 058)`.
- Only an accept (the three operations of the Owner and «Принять план») writes a Plan date; the morning build writes draft rows and the marker only (ADR 0006).
- `internal/planstore` does not import `internal/apigen`; `internal/telegram` does not import `internal/httpapi`.

## Notes for the worker

- This task relies on F-12 and F-8 (docs/spec/api-planned.md, "Open decisions"). The Owner settled them on 2026-10-24 with the "Used now" options, as this file states them.
- Never call `time.Now()` (A-9): `internal/planning` works on local date strings and takes "today" as a parameter; `planstore` computes `today` with `tz.LocalToday` and `overdue` as `deadline_at <= now`. Close every DB handle in `t.Cleanup` (Windows).
- One query per list, never one per Task: the candidates and the items get their Tags from one query each.
- sqlc: wrap any `EXISTS` in `CAST(… AS INTEGER)`; use distinct `sqlc.arg` names (`today`, `draft_date`) when one value feeds a nullable and a non-null column.
- `getDayPlan` must set `draft` on every answer (`null` when none): it is "Always sent". `items` and `tagIds` are non-nil slices (a nil slice is sent as `null`).
- Reason chips and Slack are computed when the draft is read; the placement and the order are frozen at build time.
- `TaskActions` grows by `AcceptPlanFromBot`, so `fakeActions` gains it in Part C. `v1:acceptplan:20261014` is 22 bytes, inside the limit of 64 bytes of `callback_data`.
- Blocks C2/1…C2/5 are copied contract text, not hand-written lines: they do not count in the ≈ lines of the Parts table and are no reason to stop (their oracle is the byte-identical move). Part B moves ≈ 260 YAML lines; each appears twice in the diff (added to `api/openapi.yaml`, removed from `docs/spec/api-planned.md`).
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A — the pure draft (`93fd02f`):

- `internal/planning/draft.go` (new): `Candidate`, `DraftItem`, `BuildDraft` (drop the candidates that do not suit the date, sort by the five keys of P-25, fill `CapacityOn(date) − plannedWork`, list a candidate larger than the whole Day capacity with `Placed` false, leave out any other that does not fit), `Reason`, `DraftReason` and the five reason constants.
- `internal/planning/draft_test.go` (new): `TestBuildDraft` and `TestDraftReason` on the seed inputs. They reuse the seed fixtures of the 054 A tests (`seedTags`, `seedCalendar`, `seedToday`). The Slack and the effective Importance of each candidate come from `Slack` and `EffectiveImportance`, not from typed-in numbers.

Part B — storage and operations (`513c024`):

- `internal/db/migrations/00014_plan_drafts.sql`: `-- +goose Up` and then the 00014 block of `docs/spec/data-model.md`, byte-identical (the `diff` of the block against the file from line 2 is empty).
- `api/openapi.yaml`: blocks C2/1…C2/5 moved from `docs/spec/api-planned.md`, each at its place and in order. The `getDayPlan` `Rules:` line became `Rules: P-23, P-24, P-25.`. A check script found each block of `main:docs/spec/api-planned.md` as a byte-identical substring of `api/openapi.yaml`. `api-planned.md` keeps each heading and the line "Moved into `api/openapi.yaml` by task 058 Part B."
- `internal/db/queries/plan_drafts.sql` (new): the ten queries of the Contracts table. Generated code is regenerated (`internal/apigen`, `internal/db/store`, `web/src/api/gen`).
- `internal/planstore/draft.go` (new): `BuildDraft`, `Draft`, `AcceptDraft`, `AcceptDraftItem`, `RemoveDraftItem`, `ErrNoDraft`, the read filter and the discard rules. `internal/planstore/draft_test.go` (new): `TestDraftStore`.
- `internal/httpapi/plan_drafts.go` (new): the four handlers, `inDraftTx` (the Owner location is read before the transaction, `planstore.Load` runs inside it), `draftError` (`ErrNoDraft` → 404 `not_found`) and `toAPIPlanDraft`. `internal/httpapi/plan.go`: `getDayPlan` sets `draft` on every answer (`null` when there is none).
- `internal/httpapi/plan_drafts_test.go` (new): `TestPlanDraftBuild`, `TestPlanDraftItems`, `TestPlanDraftNotPlaced` on a database seeded at the reference now.

Part C — morning, Digest, «Принять план»:

- `internal/db/queries/settings.sql`: `SetLastMorningDraftDate`.
- `internal/planstore/morning.go` (new): `EnsureMorningDraft`. `internal/planstore/morning_test.go` (new): `TestEnsureMorningDraft`.
- `internal/reminders/engine.go`: `Engine.db`. `Tick` reads the settings, the Owner location and today, then runs rule 0 (`EnsureMorningDraft`; an error is logged and the pass goes on), then the checks of rule 1. `sendDigest` gives the plan section the placed Tasks of today's draft while today's Day plan has no row; the skip rule counts that section.
- `internal/telegram/render.go`: `DigestData.PlanIsDraft` and `DraftDate`. `RenderDigest` titles the section `TextSuggestToday` and builds the keyboard [«Принять план», «Открыть план»], [«Открыть «Сроки»»], or only [«Принять план»] without a public URL. `texts.go`: the seven strings of the Strings table.
- `internal/telegram/callbacks.go`: `parseCallbackData` answers a `press` (action, Task id or draft date) and accepts `v1:acceptplan:<YYYYMMDD>` when the value is 8 digits that form a real date. `applyAction` calls `AcceptPlanFromBot`; `outcomeLine` words `LinePlanAccepted` and `LinePlanGone`. `service.go`: `OutcomePlanAccepted`, `OutcomePlanGone`, `TaskActions.AcceptPlanFromBot`.
- `internal/httpapi/bot_actions.go`: `AcceptPlanFromBot` over `planstore.AcceptDraft` in one transaction; `ErrNoDraft` → `OutcomePlanGone`.
- Tests: `TestMorningDraftDigest` (`internal/reminders/engine_test.go`), `fakeActions.AcceptPlanFromBot` and `TestCallbackAcceptPlan` (`internal/telegram/callbacks_test.go`), and `TestAcceptPlanFromBot` (`internal/httpapi/bot_actions_test.go`). The last one goes end to end: the engine sends the Digest, and the press from that Digest's keyboard goes through `HandleUpdate`.
- `docs/spec/data-model.md`, `docs/spec/architecture.md`: every `(phase C2, planned: task 058)` is now `(phase C2, built: task 058)`, and the 00014 status is `Status: built (task 058).`.

The DoD checks: `internal/planstore` does not import `internal/apigen`, and `internal/telegram` does not import `internal/httpapi` (grep finds only the comments that say so). No web file changed except the regenerated `web/src/api/gen`. Only `SetTaskPlanDate` inside `AcceptDraft` and `AcceptDraftItem` writes a Plan date, and only the three accept operations and «Принять план» reach those functions. The morning build writes draft rows and the marker only.

### Decisions

- Internal names: the read is `planstore.Draft` (the contract name), so its result type is `planstore.PlanDraft` and its rows are `planstore.DraftTask`. "No draft" and "not an item of the draft" are the one sentinel `planstore.ErrNoDraft`. `planstore.BuildDraft` answers only an error; the handler reads the result with `Draft` in the same transaction.
- `planstore.BuildDraft` and the morning build share `draftItems` (the Day plan work from `ListDayPlanTasks`, the same sum `DayPlan` makes, and the candidates) and `storeDraft`. The morning build calls `storeDraft` only when an item is placed.
- `EnsureMorningDraft` checks the time and the marker on a read outside the transaction, so a Tick before «Время дайджеста» takes no write lock. It checks them again inside the transaction before it writes.
- `ListDraftItems` orders by `position`, then `task_id`. Positions are unique per build, so the second key only makes the order total.
- `Tick` now loads the Owner location before the «Уведомления» check, because rule 0 needs it there (A-10). A stored time zone that does not load now fails the pass before that check; the settings API cannot store such a zone. An Instance without a time zone runs rule 0 in UTC, as `tz.LoadOwnerLocation` defines (A-9).
- `parseCallbackData` answers a small `press` struct in place of three values, because `acceptplan` carries a date and not a Task id. The log lines of a press also carry `date`.
- The paragraph under block C2/2 in `api-planned.md` (the F-12 (a) keep rule) stays. It is not part of the block, and the move rule names only the block's YAML.
- In `RenderDigest`, the draft section and its keyboard need both `PlanIsDraft` and at least one Plan line. So a caller that sets the flag with no line gets the 054 Digest.

### Deviations

- None in behavior or contract. Size, hand-written production lines: Part A ≈ 180, Part B ≈ 700 (`planstore/draft.go` ≈ 390, `httpapi/plan_drafts.go` ≈ 190, the queries ≈ 80; the moved YAML is not counted), Part C ≈ 330. No Part commit is near 1 000 production lines, and every hand-written file is in the Files table.

### Follow-ups

- The recorded mockup fixtures (`web/mockups/fixtures/recorded/**`) do not carry `DayPlan.draft` yet. The DoD forbids web changes here, so `go tool task mockups:fixtures` did not run. The web task of phase C2 (075) or the contract close can record them again.
- `DayPlan.draft` stays optional in the schema until the contract close (out of scope).

### Acceptance criteria and oracles

The task-reviewer runs on the same model as this session, so it is not an oracle here. Each criterion names its independent oracle; the test named with it is the regression pin.

- AC-1: seed.md "Plan draft (phase C2)" (D+1: «Разобрать балкон» left out, five candidates, 4 ч, the order and the reason chips; D+0: only «Записаться к стоматологу», 30 мин). The Slack values (Overdue → 0, 2, 7) come from seed.md "Slack (phase C1)" and the Day rules of "Planning data". P-25 gives the order, the fill and the reason rules. Pins: `internal/planning/draft_test.go` `TestBuildDraft` (D+1, D+0, D+3 with «Разобрать балкон» not placed, 300 of 240 not placed, 60 with 30 left out, every order key) and `TestDraftReason` (the five seed reasons and the rule order).
- AC-2: seed.md "Plan draft (phase C2)" and blocks C2/2–C2/5 of `api/openapi.yaml`: `PlanDraftItem` with its 22 required fields, `out_of_range` for a date before today, `invalid_format` through the A-7 date check, as `updateTask` checks a Deadline. Pin: `internal/httpapi/plan_drafts_test.go` `TestPlanDraftBuild` (the five items, `placed`, `reason`, `reasonDate` 2026-10-13, `reasonTagId` = «работа», `overdue` and `slackDays` 0, `workMinutes` 30/30/30/120/30, the same `draft` in `getDayPlan`, 5 rows after a second build, the two 400s, the D+0 draft in `getDayPlan`, and `draft` `null` on a date without one).
- AC-3: P-25 (accept, «Убрать», discard), P-24 «Не помещается в день — разбейте задачу», F-12 (a) (settled by the Owner on 2026-10-24, `api-planned.md` "Open decisions"), the discard text of `docs/spec/data-model.md` 00014 and the descriptions of `acceptPlanDraft`, `acceptPlanDraftItem` and `removePlanDraftItem` in `api/openapi.yaml`. Pins: `TestPlanDraftItems` (accept one: `planDate` and `version + 1`, out of the draft, again → 404; remove one: Task unchanged; after the last placed Task `draft` is `null` and `acceptPlanDraft` → 404; `acceptPlanDraft` on a fresh draft; a row of 2026-10-13 never returned), `TestPlanDraftNotPlaced` (capacity 0: only `placed` false, kept, accept → 404 with no change, one removal keeps the rest, the last makes `draft` `null`), and `internal/planstore/draft_test.go` `TestDraftStore` (read filter, cascade, empty build, past date, discard rules).
- AC-4: P-25 "Morning", P-16.2 (C2), A-10 rule 0 (`docs/spec/architecture.md`, now built), and data-model.md 00014 ("The morning build inserts no rows when it places no Task"). Pins: `internal/planstore/morning_test.go` `TestEnsureMorningDraft` (08:59 nothing; 09:00:10 builds and sets the marker; second call nothing; yesterday's row deleted; a Task planned for today, even a Completed one, stops it; no placed Task stores nothing and keeps the Owner's rows of today) and `internal/reminders/engine_test.go` `TestMorningDraftDigest` (rule 0 with «Уведомления» off; «Предлагаю на сегодня» with the Titles; the rows and the targets `v1:acceptplan:20261014`, `<public URL>/plan`, `<public URL>/`; only «Принять план» without a public URL; a draft without a placed Task and a non-empty Day plan keep the 054 Digest).
- AC-5: P-16.4 (C2), A-11 (the `v1:acceptplan:<YYYYMMDD>` row of the callback table, the access check, the answer first, the duplicate guard) and F-8 (a) (settled by the Owner on 2026-10-24). Pins: `internal/httpapi/bot_actions_test.go` `TestAcceptPlanFromBot`. It covers the Digest keyboard as JSON; chat 556 → one answer «Нет доступа» and no change; `v1:acceptplan:20261340` → one empty answer and nothing else; the press → both Tasks with `planDate` 2026-10-14 and `version + 1`, the draft `null`, «✅ План принят», no keyboard; `v1:acceptplan:20261013` → one answer, no Task change, «Черновик плана уже устарел», no keyboard. The second pin is `internal/telegram/callbacks_test.go` `TestCallbackAcceptPlan`: both lines, the call `AcceptPlanFromBot(2026-10-14)`, chat 556, seven malformed values, and the 22-byte length.

Visual criteria: none. The task changes no UI, and the Bot output is proven as text, so there are no screenshots.

### Verify

Parts A–C: every `go tool task` line of `## Verify` passes, `go tool task verify` included.
