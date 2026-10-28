# 062 — Cycle Tags in planning and Conflicts

## Context

P-29 (phase D) lets the Cycle give Tags to dates like a Day rule: while «Учитывать цикл» is on, recorded and predicted period days carry the Tag of «Дни менструации → тег …», and the N days before each start carry the Tag of «За N дней до начала → тег …». P-23 (phase D) makes a Tag of the active Cycle mapping binding, so its Tasks suit only dates that carry it; the Day plan header marks predicted Tags «≈» (P-24). When the prediction shifts or a start date is logged, every Task that is not Completed, has a Plan date today or later and no longer suits its Tags is a **Conflict**; the Plan page lists them in «Конфликты (N)» with «Перенести на 23 окт.», «Вернуть в пул» and «Отменить». A Conflict ends when the Owner takes one of these actions or changes the Task's Plan date or Tags, when the Task suits its date again, or when its Plan date passes; nothing happens automatically. The Digest says only «В плане есть конфликты» (P-16.2 phase D); Telegram never shows Cycle data or Cycle Tags (ADR 0007).

What exists: 061 stores the Cycle (`settings.cycle_*`, `cycle_periods`, the empty table `plan_conflicts`), predicts it (`planning.PredictCycle`) and computes its Tag days (`planning.CycleDays`), but no planning code reads it yet. 054 builds the planning inputs in `planstore.Load` (Day rules → `planning.Calendar`, the binding set, the Tags) and the Day plan in `planstore.DayPlan` (`dateTagIds`, warnings; `internal/httpapi/plan.go`); 058 builds the Plan draft and the morning draft from the same inputs (ADR 0006); 054 Part C and 058 Part C render the Digest through `telegram.RenderDigest(telegram.DigestData)`; 059 adds `GetLeftmostCancellationColumn`. This task feeds the Cycle into `planstore.Load` (so the Day plan, the Plan draft and the morning draft see its Tags), adds `DayPlan.predictedTagIds`, records Conflicts in the Cycle writes, ends them, lists them in `listPlanConflicts` and adds the Digest line. The block «Конфликты (N)» and its actions are the web task of phase D; they use `updateTask` and `moveTask`, which exist.

## Goal

While the Cycle is on, its Tags shape the Day plan and the Plan draft, and a Cycle change records Conflicts that the Owner resolves through the existing Task operations.

## Dependencies

- 061 is `done` (or its branch `task/061-cycle-data` exists), and through it 051–060. Assumed facts:
  - 061: `planning.Period`, `planning.PredictCycle(periods, usualLength, usualPeriod int, today string) planning.Prediction`, `planning.CycleMapping`, `planning.NewCycleDays(periods, prediction, mapping) *planning.CycleDays` with `TagsOn(date) (tags, predicted []int64)` and `MappedTags() []int64` (`internal/planning/cycle.go`); `ListCyclePeriods` (`internal/db/queries/cycle.sql`); the six `cycle_*` fields of `store.Setting`; `UpdateCycle`, `CreateCyclePeriod`, `UpdateCyclePeriod`, `DeleteCyclePeriod`, `DeleteCycleData` in `internal/httpapi/cycle.go`; the table `plan_conflicts (task_id, plan_date, created_at)`.
  - 054: `planning.Calendar{Rules, DefaultCapacity}` with `TagsOn(date string) []int64` (ascending ids, each once) and `CapacityOn` (`internal/planning/calendar.go`); `planning.Binding(rules []Rule) map[int64]bool`, `planning.Suit(taskTags, dateTags, binding, tags) planning.Fit`, `Fit.OK()` and `planning.InNameOrder(ids, tags)` (`internal/planning/suit.go`); `planning.SortDayPlan`, `planning.EffectiveImportance`; `planstore.Load(ctx, q, loc, now) (planstore.Inputs, error)` with `Inputs{Today, Now, Calendar, Tags, Binding}` (`internal/planstore/load.go`); `planstore.DayPlan` (`internal/planstore/dayplan.go`); `GetDayPlan` (`internal/httpapi/plan.go`).
  - 058: `buildPlanDraft` (`internal/httpapi/plan_drafts.go`), `planstore.BuildDraft` and `planstore.EnsureMorningDraft` take their suitability from `planstore.Load`; `sendDigest` in `internal/reminders/engine.go` fills `telegram.DigestData` (054 Part C: `RenderDigest(data DigestData, today, publicURL string)`) and applies the skip rule "every section empty"; the engine keeps its `*sql.DB` as `Engine.db`.
  - 059: `GetLeftmostCancellationColumn` (`internal/db/queries/columns.sql`).
  - 053 Part B: `CreateDayRule`, `UpdateDayRule`, `DeleteDayRule` in `internal/httpapi/day_rules.go`; 052 Part B and 053 Part A: `UpdateTask` in `internal/httpapi/tasks.go` writes the Tag set and `plan_date` in one transaction; 052 Part A: `UpdateTag` and `DeleteTag` in `internal/httpapi/tags.go`.
  - 057 Part C: the five bodies that make a Task Completed call `spawnRecurrenceCopy` right after the completing write: `moveTaskRow` and `completeTaskTx` (`internal/httpapi/task_moves.go`; also the Bot «Готово» and «В следующую колонку»), `moveTaskToProjectRow` (`move_to_project.go`), `completeColumnTasks` and `moveColumnTasks` (`columns.go`).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Part A: the Cycle in `planstore.Load` while it is on (Cycle days in the Calendar, the mapped Tags in the binding, the last predicted date); `DayPlan.predictedTagIds`; blocks D/7…D/9.
- Part B: Conflict detection in the four Cycle writes; the ending rule; `listPlanConflicts` with `suggestedDate` and `cancelColumnId` (blocks D/10, D/11); the end of a Task's Conflict when `updateTask` changes its Plan date or Tags (block D/12) and when the Task becomes Completed; ending after Day rule and Tag writes.
- Part C: the Digest line «В плане есть конфликты».

## Out of scope

- The Plan page block «Конфликты (N)», its actions «Перенести на 23 окт.» (`updateTask {planDate: suggestedDate}`), «Вернуть в пул» (`updateTask {planDate: null}`) and «Отменить» (`moveTask {columnId: cancelColumnId, placement: end}`), and the «≈» mark — the web task of phase D.
- Listing `DayPlan.predictedTagIds` and the other "Always sent" properties in `required` — the contract close (docs/spec/api-planned.md, "Contract close").
- Ending Conflicts inside `planTasks` and the Plan draft accepts: they never touch a Task with a Conflict (Contracts, Conflict ending).
- Any change of `deleteCycleData`: it already deletes every Conflict (061) — task 061.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/planning/calendar.go` | modify | A | `Calendar.Cycle`; `TagsOn` adds the Cycle Tags; `PredictedOn` |
| `internal/planning/calendar_test.go` | modify | A | `TestCalendarCycle` |
| `internal/planstore/load.go` | modify | A | the Cycle in `Load`; `Inputs.LastPredictedDate` |
| `internal/planstore/dayplan.go` | modify | A | `predictedTagIds` |
| `internal/planstore/dayplan_test.go` | modify | A | `TestDayPlanCycle` |
| `internal/httpapi/plan.go` | modify | A | `DayPlan.predictedTagIds` in the answer |
| `internal/httpapi/plan_test.go` | modify | A | `TestGetDayPlanCycle` |
| `internal/httpapi/plan_drafts_test.go` | modify | A | `TestPlanDraftCycle` |
| `api/openapi.yaml` | modify | A, B | blocks D/7…D/9, then D/10…D/12 |
| `docs/spec/api-planned.md` | modify | A, B | the blocks moved out |
| `internal/db/queries/conflicts.sql` | create | B | the Conflict queries |
| `internal/planstore/conflicts.go` | create | B | `DetectConflicts`, `EndConflicts`, `Conflicts` |
| `internal/planstore/conflicts_test.go` | create | B | `TestDetectConflicts`, `TestEndConflicts` |
| `internal/httpapi/conflicts.go` | create | B | `ListPlanConflicts` |
| `internal/httpapi/conflicts_test.go` | create | B | `TestConflictsFromCycle`, `TestConflictsEnd` |
| `internal/httpapi/cycle.go` | modify | B | detection in the four Cycle writes |
| `internal/httpapi/tasks.go` | modify | B | `updateTask` ends the Task's Conflict on a Plan date or Tag change |
| `internal/httpapi/day_rules.go` | modify | B | ending after each Day rule write |
| `internal/httpapi/tags.go` | modify | B | ending after `updateTag` and `deleteTag` |
| `internal/httpapi/task_moves.go` | modify | B | `moveTaskRow`, `completeTaskTx`: the completed Task's Conflict ends |
| `internal/httpapi/move_to_project.go` | modify | B | `moveTaskToProjectRow`: the same |
| `internal/httpapi/columns.go` | modify | B | `completeColumnTasks`, `moveColumnTasks`: the same |
| `internal/reminders/engine.go` | modify | C | the Conflict line of the Digest |
| `internal/reminders/digest_test.go` | modify | C | `TestDigestConflicts` |
| `internal/telegram/render.go` | modify | C | `DigestData.Conflicts` → the last paragraph |
| `internal/telegram/texts.go` | modify | C | `TextConflicts` |
| `docs/spec/architecture.md` | modify if needed | C | the marks of task 062 read "built" |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/conflicts.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Part A: move blocks D/7…D/9 of `docs/spec/api-planned.md` (Phase D, Task 062 Part A) into `api/openapi.yaml`, in the listed order, each to the place its heading names. They add:

- `DayPlan.predictedTagIds`: the Tags of `dateTagIds` that only a predicted Cycle date gives, in name order; always sent, optional in the schema;
- in `getDayPlan`: recorded and predicted Cycle dates carry the mapped Tags while the Cycle is on, and the mapped Tags bind their Tasks; its `Rules:` line becomes `Rules: P-23, P-24, P-25, P-29.`;
- in `buildPlanDraft`: suitability by Tags includes the Cycle Tags while the Cycle is on; its `Rules:` line becomes `Rules: P-23, P-24, P-25, P-29.`.

Part B: move blocks D/10…D/12 of `docs/spec/api-planned.md` (Phase D, Task 062 Part B) the same way. They add:

- `listPlanConflicts`: `GET /plan/conflicts` (tag `plan`) → 200 `PlanConflict[]`; 401, 500;
- the schema `PlanConflict`, every property required: `taskId`, `title`, `projectId`, `projectName`, `projectColor`, `columnId`, `columnName`, `planDate`, `tagIds` (name order), `suggestedDate` (nullable), `cancelColumnId` (nullable), `version`;
- in `updateTask`: "A change of `planDate` or `tagIds` ends the Task's Conflict (P-29)."; its `Rules:` line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24, P-27, P-29.`.

No new error code. The generated strict server interface needs `ListPlanConflicts` in the same commit as the Part B move.

### Database

No migration (`plan_conflicts` is 061's). `internal/db/queries/conflicts.sql`:

| Query | Kind | SQL / purpose |
|---|---|---|
| `ListConflictCandidates` | `:many` | `SELECT id, plan_date FROM tasks WHERE completed_at IS NULL AND archived_at IS NULL AND plan_date >= sqlc.arg(today)` — the Tasks a Cycle write may put in conflict |
| `ListConflictCandidateTags` | `:many` | `task_id, tag_id` of the same Tasks (`task_tags` joined to `tasks` with the same filter) |
| `UpsertPlanConflict` | `:exec` | `INSERT OR REPLACE INTO plan_conflicts (task_id, plan_date, created_at) VALUES (?, ?, ?)` |
| `ListPlanConflictStates` | `:many` | `SELECT pc.task_id, pc.plan_date AS conflict_date, t.plan_date, t.completed_at, t.archived_at FROM plan_conflicts AS pc JOIN tasks AS t ON t.id = pc.task_id` — the input of the ending rule |
| `ListPlanConflictTaskTags` | `:many` | `task_id, tag_id` of the Tasks with a Conflict row |
| `DeletePlanConflict` | `:exec` | `DELETE FROM plan_conflicts WHERE task_id = ?` |
| `ListPlanConflicts` | `:many` | the rows joined with `tasks`, `projects`, `columns`: `t.id, t.title, t.project_id, p.name, p.color, t.column_id, c.name, t.plan_date, t.importance, t.deadline_at, t.version` |
| `CountPlanConflicts` | `:one` | `SELECT COUNT(*) FROM plan_conflicts` |

One query per list, never one per Task; `GetLeftmostCancellationColumn` (059) runs once per Project of the list.

### Cycle Tags in planning (Part A, P-29, P-23 phase D)

- `planning.Calendar` gains `Cycle *planning.CycleDays` (nil while the Cycle is off). `TagsOn(date)` keeps its signature and answers the Day rule Tags of the date together with the tags of `Cycle.TagsOn(date)`, ascending, each once, so every caller of 054 and 058 sees the Cycle Tags unchanged. The new `PredictedOn(date) []int64` answers the predicted-only Tags of `Cycle.TagsOn(date)` minus the Tags a Day rule gives on that date (empty while `Cycle` is nil). `CapacityOn` does not change: the Cycle gives no Day capacity.
- `planstore.Load`: when `cycle_enabled` = 1, read `ListCyclePeriods`, call `PredictCycle` (periods oldest first, the usual values, `Inputs.Today`), build `NewCycleDays` with the mapping (`cycle_period_tag_id`; `cycle_pre_tag_id` with `cycle_pre_days` only when both are set) into `Calendar.Cycle`, add every Tag of `MappedTags()` to the binding set that `planning.Binding(rules)` returns (P-23 phase D: the active mapping binds), and set the new `Inputs.LastPredictedDate` = the `End` of the last predicted period ("" without one). When it is 0: no `CycleDays`, no Cycle Tag in the binding, `LastPredictedDate` "". `planning.Binding` keeps its signature.
- Through `Load`, the Day plan (`dateTagIds`, warnings), `buildPlanDraft`, the reasons of the draft (the chip «Тег дня: дача» of P-25) and the morning draft all see the Cycle Tags; none of them needs its own Cycle code.
- `DayPlan.predictedTagIds` = `InNameOrder(Calendar.PredictedOn(date), tags)`, `[]` when none.

### Conflict detection (Part B, P-29, F-5 (a) and (c))

Inside the transaction of each of `createCyclePeriod`, `updateCyclePeriod`, `deleteCyclePeriod` and `updateCycle` (every field counts):

1. `before := planstore.Load(…)`, and the candidates (`ListConflictCandidates`, `ListConflictCandidateTags` with `today = before.Today`);
2. the Cycle write of 061;
3. `after := planstore.Load(…)`;
4. only when the Cycle is on after the write (`cycle_enabled` = 1): `planstore.DetectConflicts(ctx, q, before, after, candidates, now)`: for each candidate, `fitOld := Suit(tags, before.Calendar.TagsOn(planDate), before.Binding, before.Tags)` and `fitNew` with `after`; `fitOld.OK() && !fitNew.OK()` → `UpsertPlanConflict(task, planDate, now)`. A Task that did not suit before the write never becomes a Conflict. While the Cycle is off it makes no Conflicts (P-29), so a write that turns it off records none;
5. `planstore.EndConflicts(ctx, q, after)`.

Nothing else creates a Conflict: P-29 names only "the prediction shifts or a start date is logged", so a Day rule or Tag edit never does. The predicted periods also move as days pass with no logged start (F-13 (b)); no write happens then, and no Conflict is recorded for that move (F-5). `deleteCycleData` deletes every row (061).

### Conflict ending (Part B, P-29)

`planstore.EndConflicts(ctx, q, in)` deletes every row whose Task is Completed or Archived, whose Task's `plan_date` is NULL or differs from the row's `plan_date`, whose `plan_date` is before `in.Today`, or whose Task suits its Plan date again (`Suit(…).OK()` with `in`). It runs:

- before every read of the Conflicts: in `listPlanConflicts` and in the Digest;
- at the end of the four Cycle writes (detection, step 5) and inside the transaction of `createDayRule`, `updateDayRule`, `deleteDayRule`, `updateTag` and `deleteTag`, after the write.

A Conflict that has ended must not come back before the next read, so the writes that end one delete its row at once:

- `updateTask` deletes the Task's row (`DeletePlanConflict`) in its own transaction when the request changes `planDate` or the Tag set (block D/12);
- each of the five completion bodies of 057 Part C runs `DeletePlanConflict` for the Task right after the write that makes it Completed, next to `spawnRecurrenceCopy`; so «Отменить» (`moveTask`) and every other completion end the Conflict, and a move back out of the Final column does not list it again;
- a Tag write runs `EndConflicts`, so a Task that suits its date again after `updateTag` stays ended when a later `updateTag` changes the Tag back.

`planTasks` and the Plan draft accepts do not call `EndConflicts`: a Task with a Conflict has a Plan date today or later, so it is neither in the pool list nor a draft candidate.

### `listPlanConflicts` (Part B, blocks D/10, D/11)

In one transaction: `Load`, `EndConflicts`, then `planstore.Conflicts(ctx, q, in)`:

- order: by `planDate`, then the Day plan order of `planning.SortDayPlan` (effective Importance high first, Deadline moment ascending with none last, then Title, then id);
- `tagIds`: the Task's Tags in name order;
- `suggestedDate`: the first date d from `in.Today` to `in.LastPredictedDate`, both included, with `Suit(taskTags, in.Calendar.TagsOn(d), in.Binding, in.Tags).OK()`; `null` when none or when `LastPredictedDate` is "";
- `cancelColumnId`: `GetLeftmostCancellationColumn` of the Task's Project, `null` without one.

### Digest line (Part C, P-16.2 phase D, ADR 0007)

`sendDigest`: in one transaction on `Engine.db` (058 Part C) `Load` and `EndConflicts`, then `CountPlanConflicts`; `DigestData.Conflicts` = count > 0. `RenderDigest` adds `TextConflicts` as the last paragraph, after every section and before the buttons; the cut at 4096 characters lowers only the sections. The line counts as a section for the skip rule: a Digest whose only content is the line is sent; without sections and without the line it is skipped (only `last_digest_date` is written). The line names no Task, Tag or date.

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `TextConflicts` | «В плане есть конфликты» | P-16.2 (phase D) |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Cycle Tags in planning | 1–8 | AC-1, AC-2 | 10 (≈ 400 lines) |
| B — Conflicts | 9–19 | AC-3, AC-4 | 14 (≈ 480 lines) |
| C — Digest line | 20–25 | AC-5 | 5 (≈ 120 lines) |

Commits: `feat(plan): Cycle Tags in the Day plan and the Plan draft [task-062 part A]`, `feat(plan): record, end and list Conflicts [task-062 part B]`, `feat(reminders): the Conflict line of the Digest [task-062 part C]`.

- After A: while the Cycle is on, its Tags are date Tags and its mapped Tags bind; `getDayPlan` answers `predictedTagIds`; verify is green.
- After B: Cycle writes record Conflicts, `listPlanConflicts` lists the active ones with `suggestedDate` and `cancelColumnId`, `updateTask`, the completions, the Day rule and Tag writes and the ending rule end them; verify is green.
- After C: the Digest says «В плане есть конфликты»; architecture.md reads "built (task 062)"; verify is green; the Report is written.

## Steps

Part A — Cycle Tags in planning

1. Move blocks D/7…D/9 of `docs/spec/api-planned.md` (Phase D, Task 062 Part A) into `api/openapi.yaml` as their headings say; in `api-planned.md` each block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 062 Part A.". Run `go tool task gen`.
2. `internal/planning/calendar.go`: add `Cycle *CycleDays`, the Cycle Tags in `TagsOn` and `PredictedOn` (Contracts, Cycle Tags in planning).
3. `internal/planning/calendar_test.go`: `TestCalendarCycle` (a Day rule and a Cycle Tag on one date; a predicted Tag that a Day rule also gives is not in `PredictedOn`; `Cycle` nil gives the Day rule Tags only and an empty `PredictedOn`).
4. `internal/planstore/load.go`: the Cycle while it is on, the mapped Tags in the binding set, `Inputs.LastPredictedDate`.
5. `internal/planstore/dayplan.go`: `predictedTagIds` in name order; `internal/httpapi/plan.go` maps it (`[]` when empty).
6. Tests: `TestDayPlanCycle` in `internal/planstore/dayplan_test.go`, `TestGetDayPlanCycle` in `internal/httpapi/plan_test.go`, `TestPlanDraftCycle` in `internal/httpapi/plan_drafts_test.go` (AC-1, AC-2; set up the Cycle through `updateCycle` and `createCyclePeriod`).
7. Check that no Bot renderer reads Tags (ADR 0007): `/today`, the Digest and the capture reply list Titles only.
8. Run the Verify lines of Part A.

Part B — Conflicts

9. Move blocks D/10…D/12 of `docs/spec/api-planned.md` (Phase D, Task 062 Part B) into `api/openapi.yaml` as their headings say; leave each heading line and the line "Moved into `api/openapi.yaml` by task 062 Part B.". Run `go tool task gen`.
10. Create `internal/db/queries/conflicts.sql` (Contracts, Database); run `go tool task gen`.
11. Create `internal/planstore/conflicts.go` with `DetectConflicts`, `EndConflicts` and `Conflicts` (Contracts).
12. Create `internal/httpapi/conflicts.go` with `ListPlanConflicts`: the Owner location before `inTx`, then `Load`, `EndConflicts`, `Conflicts` in one transaction; map to `apigen.PlanConflict` with `make([]T, 0, n)` lists.
13. `internal/httpapi/cycle.go`: the detection steps in `CreateCyclePeriod`, `UpdateCyclePeriod`, `DeleteCyclePeriod` and `UpdateCycle`, inside their transactions.
14. `internal/httpapi/tasks.go`: in `UpdateTask`, `DeletePlanConflict` in the same transaction when the merged `planDate` differs from the stored one or the Tag set changes.
15. `internal/httpapi/day_rules.go` and `internal/httpapi/tags.go`: `Load` and `EndConflicts` inside the transaction of each Day rule write and of `UpdateTag` and `DeleteTag`, after the write.
16. `internal/httpapi/task_moves.go`, `move_to_project.go` and `columns.go`: `DeletePlanConflict` for the Task right after each completing write of the five bodies (Contracts, Conflict ending); search for `spawnRecurrenceCopy` to find them all.
17. Tests: `TestDetectConflicts`, `TestEndConflicts` in `internal/planstore/conflicts_test.go`; `TestConflictsFromCycle`, `TestConflictsEnd` in `internal/httpapi/conflicts_test.go`.
18. Check by hand that no log line of the new code prints a Tag, a Cycle date or a Title of a Conflict (ADR 0007).
19. Run the Verify lines of Part B.

Part C — Digest line

20. `internal/telegram/texts.go`: `TextConflicts`; `internal/telegram/render.go`: `DigestData.Conflicts` (add the field if 054 Part C did not) and the last paragraph.
21. `internal/reminders/engine.go`: `sendDigest` ends the Conflicts, counts them and passes `Conflicts`; the skip rule counts the line.
22. Tests: `TestDigestConflicts` in `internal/reminders/digest_test.go` (AC-5).
23. Check by hand that the Digest text holds no Tag, no Cycle date and no Title of a Conflict (ADR 0007).
24. In `docs/spec/architecture.md`, every mark of task 062 reads built: "(phase D, planned: task 062)" becomes "(phase D, built: task 062)", and a "Status: planned (task 062 Part X)" line becomes "Status: built (task 062)" (`grep -n "task 062" docs/spec/architecture.md`).
25. Run the Verify lines of Part C; write the Report.

## Acceptance criteria

The seed values hold at the reference now of seed.md, Wed 2026-10-14 11:00 Europe/Moscow (D+0 = 2026-10-14); the Day rules of seed.md give D+0…D+1 and D+5 «работа», D+2 «дача» and «работа», D+3 and D+4 «выходной» and «дача»; «нет сил» holds «спорт» and «тяжёлое» in its incompatible list.

- AC-1 (Part A): seeded DB; `updateCycle {enabled: true, periodTagId: <нет сил>}` and `createCyclePeriod {startDate: 2026-09-21}` (usual values 28 and 5: predicted 2026-10-19…10-23, 2026-11-16…11-20, 2026-12-14…12-18). `getDayPlan?date=2026-10-19` answers `dateTagIds` [нет сил, работа] and `predictedTagIds` [нет сил]; `getDayPlan?date=2026-09-22` (a recorded period day) answers `dateTagIds` [нет сил, работа] and `predictedTagIds` []; «Разобрать входящую почту за сентябрь…» with `tagIds` [работа, спорт] and `planDate` 2026-10-19 shows `incompatibleTagIds` [нет сил]; «Заказать доставку мебели» with `tagIds` [нет сил] and `planDate` 2026-10-15 shows `missingTagIds` [нет сил] (the mapping binds it). After `updateCycle {enabled: false}`: 2026-10-19 answers `dateTagIds` [работа] and `predictedTagIds` [], «Разобрать входящую почту…» shows no warning, and «Заказать доставку мебели» shows no `missingTagIds`. Oracle: P-29 (dates carry the mapped Tags like Day rules; predicted Tags are marked), P-23 (phase D binding), blocks D/7 and D/8. Proof: `internal/httpapi/plan_test.go` `TestGetDayPlanCycle`; `internal/planning/calendar_test.go` `TestCalendarCycle`; `internal/planstore/dayplan_test.go` `TestDayPlanCycle`.
- AC-2 (Part A): with the Cycle of AC-1 on, `buildPlanDraft {date: 2026-10-19}` leaves out «Купить продукты на неделю» once it has `tagIds` [дом, тяжёлое] («нет сил» on that predicted date holds «тяжёлое» in its incompatible list); with the Cycle off, the same build lists it. Oracle: P-25 (a candidate that does not suit the date by Tags is left out), P-29, block D/9. Proof: `internal/httpapi/plan_drafts_test.go` `TestPlanDraftCycle`.
- AC-3 (Part B): seeded DB; `updateCycle {enabled: true, periodTagId: <нет сил>}`; «Созвон с подрядчиком» gets `tagIds` [работа, тяжёлое] and `planDate` D+2, «Разобрать балкон» gets `planDate` D+1; then `createCyclePeriod {startDate: 2026-10-14}` (a recorded period D+0…D+4 at the usual 5 days). Now `listPlanConflicts` answers exactly «Созвон с подрядчиком» and «Покрасить стены в спальне», both with `planDate` 2026-10-16: both suited D+2 before the write and «нет сил» on it now holds «тяжёлое». «Разобрать балкон» (it did not suit D+1 before: its binding Tag «выходной» is not on D+1) is not one, nor are «Подготовить отчёт за квартал», «Починить кран на кухне» and «Выбрать плитку для ванной» (D+0, they still suit). With the Cycle off, a Task with the Tag «тяжёлое» planned on 2026-10-19 stops suiting it when `createDayRule {tagId: <нет сил>, startDate: 2026-10-19}` gives that date «нет сил», and `listPlanConflicts` stays []. Turning the Cycle off records none: on a fresh seeded DB with the Cycle on (`periodTagId` «нет сил», a period 2026-09-21, so 2026-10-19…10-23 is predicted), a Task with `tagIds` [нет сил] and `planDate` 2026-10-20, and `createDayRule {tagId: <нет сил>, startDate: 2026-10-26}`, `updateCycle {enabled: false}` leaves `listPlanConflicts` [] although the Task no longer suits 2026-10-20 (the Day rule keeps «нет сил» binding). Oracle: P-29 (Conflicts come from "the prediction shifts or a start date is logged"; while the Cycle is off it makes no Conflicts). Proof: `internal/httpapi/conflicts_test.go` `TestConflictsFromCycle`; `internal/planstore/conflicts_test.go` `TestDetectConflicts`.
- AC-4 (Part B): from the AC-3 state, `listPlanConflicts` lists «Созвон с подрядчиком» before «Покрасить стены в спальне» (same Plan date; Deadline D+0 before D+4). «Созвон с подрядчиком» has `suggestedDate` 2026-10-19 (D+0…D+4 carry «нет сил», D+5 carries only «работа») and `cancelColumnId` = the id of «Отменено» of «Работа»; «Покрасить стены в спальне» has `suggestedDate` null (only D+2…D+4 carry its binding Tag «дача», and «нет сил» covers them; no later date up to 2027-01-10, the last predicted date, carries «дача») and `cancelColumnId` null («Ремонт» has no cancellation column). Each of these, from a fresh AC-3 state, ends the named Conflict and leaves the other: `updateTask {planDate: 2026-10-19}` on «Созвон с подрядчиком»; `updateTask {tagIds: [работа]}` on it; `moveTask {columnId: cancelColumnId, placement: end}` on it (Completed), and a `moveTask` back to its first Column before any read does not list it again. `updateTag` of «нет сил» with `incompatibleTagIds` [спорт] ends both (they suit again), and an `updateTag` back to [спорт, тяжёлое] right after, with no read between, lists neither again; the clock at D+3 ends both (the Plan date passed). Oracle: P-29 (the actions, `suggestedDate` "no further than the last predicted date", the endings), blocks D/10…D/12. Proof: `internal/httpapi/conflicts_test.go` `TestConflictsEnd`; `internal/planstore/conflicts_test.go` `TestEndConflicts`.
- AC-5 (Part C): with an active Conflict the Digest's last paragraph is «В плане есть конфликты», and its text holds no Tag name and no date of the Cycle; a Digest whose only content is that line is sent; once the Conflict has ended (the Task suits its date again), an otherwise empty Digest is skipped and only `last_digest_date` is written. Oracle: P-16.2 (phase D), ADR 0007. Proof: `internal/reminders/digest_test.go` `TestDigestConflicts`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planning RUN=TestCalendarCycle
go tool task test:go:one PKG=./internal/planstore RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetDayPlan|TestPlanDraft'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planstore RUN='TestDetectConflicts|TestEndConflicts'
go tool task test:go:one PKG=./internal/httpapi RUN='TestConflicts|TestCycle|TestUpdateTask|TestTag|TestMoveTask|TestCompleteTask|TestUpdateColumn|TestDeleteColumn|TestRecurrence'
go tool task verify
```

Part C:

```
go tool task test:go:one PKG=./internal/reminders RUN=TestDigest
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `docs/spec/api-planned.md` no longer holds blocks D/7…D/12 (each keeps its heading and its "Moved into" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- Every mark of task 062 in architecture.md reads "built (task 062)".
- While «Учитывать цикл» is off, the Cycle gives no Tag, binds nothing and records no Conflict; the write that turns it off records none either.
- An ended Conflict never comes back without a new Cycle write: the completions, `updateTask` and the Day rule and Tag writes delete its row at once.
- No Bot message shows a Tag, a Cycle date or Cycle data; the Digest adds only «В плане есть конфликты» (ADR 0007).
- Only a Cycle write records a Conflict.

## Notes for the worker

- A-9: never call `time.Now()`; one fake clock in tests; read the Owner location before `inTx`, and take "today" from `Inputs.Today`. Close every DB handle in `t.Cleanup` (Windows).
- sqlc: keep `CAST(… AS INTEGER)` around `COUNT` and `EXISTS`; give distinct `sqlc.arg` names to a nullable and a non-null use of one value (`plan_date` is nullable, `today` is not).
- Mappers: `DayPlan.predictedTagIds` is always sent (`x-omitempty: false`); a nil slice is sent as `null`, so build it with `make([]int64, 0, n)`. `PlanConflict.tagIds` is `[]` too; `suggestedDate` and `cancelColumnId` are `null`, never 0 or "".
- `updateTask` keeps its one `UpdateTaskFields` write (one `version` + 1); the Conflict delete is not a Task change and bumps nothing (data-model.md, "Planned changes": Conflict rows do not bump `version`).
- `listPlanConflicts` is a GET that deletes ended rows: this is housekeeping of derived state (data-model.md "Stored versus derived": which Conflicts have ended is evaluated on read and in writes), so it runs in `inTx`.
- Part B is near the file budget (14 hand-written files with the two contract files); keep the planstore functions small and test the rules mainly in `internal/planstore/conflicts_test.go`. The Digest line is Part C for that reason.
- The completion bodies change only by one `DeletePlanConflict` call each; the existing move, complete, Column and Recurrence tests pass unchanged.
- The moved YAML is copied contract text: it does not count in the line budget (about 14 lines in Part A and 83 in Part B; each line shows twice in the diff, added to `api/openapi.yaml` and removed from `api-planned.md`). Its oracle is the byte-identical move.
- This task relies on F-5 and F-13 (docs/spec/api-planned.md, "Open decisions"). The Owner settled them on 2026-10-24 with the "Used now" options, as this file states them.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

- Part A (`2eb4a38`): blocks D/7…D/9 moved byte-identical into `api/openapi.yaml` (`DayPlan.predictedTagIds`; the Cycle sentences and `Rules:` lines of `getDayPlan` and `buildPlanDraft`); `api-planned.md` keeps each heading and its "Moved into" line. `planning.Calendar` gained `Cycle *CycleDays`; `TagsOn` adds the Cycle Tags, the new `PredictedOn` answers the predicted-only Tags minus the Day rule Tags. `planstore.Load` reads the Cycle while `cycle_enabled` = 1 (periods oldest first, `PredictCycle` at `Inputs.Today`, the mapping with the pre Tag only when Tag and days are both set), adds `MappedTags()` to the binding set and sets `Inputs.LastPredictedDate`. `planstore.Plan.PredictedTagIDs` and `DayPlan.predictedTagIds` (`[]`, never `null`). The Day plan, the Plan draft, its reasons and the morning draft see the Cycle Tags through `Load` only.
- Part B (`e222cc3`): blocks D/10…D/12 moved byte-identical (`listPlanConflicts`, `PlanConflict`, the `updateTask` sentence and `Rules:` line). `internal/db/queries/conflicts.sql` with the eight queries of the contract. `internal/planstore/conflicts.go`: `Candidates`, `DetectConflicts`, `EndConflicts`, `Conflicts` (order by Plan date, then `SortDayPlan`; `suggestedDate` from today to `LastPredictedDate`; `GetLeftmostCancellationColumn` once per Project). `internal/httpapi/conflicts.go`: `ListPlanConflicts` (location before `inTx`, then `Load`, `EndConflicts`, `Conflicts` in one transaction), `cycleWrite` (steps 1–5 of "Conflict detection") and `inTxEndingConflicts`. The four Cycle writes run through `cycleWrite`; `UpdateTask` deletes the Task's row when the merged Plan date or the Tag set changes (no `version` step); the five completion bodies (`moveTaskRow`, `completeTaskTx`, `moveTaskToProjectRow`, `completeColumnTasks`, `moveColumnTasks`, found next to `copies.spawn`) delete the Completed Task's row; `createDayRule`, `updateDayRule`, `deleteDayRule`, `updateTag` and `deleteTag` end Conflicts in their transaction.
- Part C: `telegram.TextConflicts` «В плане есть конфликты»; `DigestData.Conflicts`; `RenderDigest` puts the line as the last paragraph after every section and before the buttons, and the 4096-character cut lowers only the sections (`fitSectionsWith`; `fitSections` keeps its signature for `/today`). `sendDigest` calls `planstore.CountActiveConflicts(ctx, Engine.db, …)` (one transaction: `Load`, `EndConflicts`, `CountPlanConflicts`); the skip rule counts the line. `docs/spec/architecture.md`: the Digest line reads "(phase D, built: task 062)".
- Step 7 / 18 / 23 (ADR 0007): no Bot renderer reads Tags (`/today`, the Digest and the capture reply list Titles only; `internal/telegram/capture.go` only parses `#words`). No new log line: errors of the new code reach the existing `planError` / `cycleError` / `tagsError` / `dayRulesError` loggers as wrapped store errors, which carry no Tag, Cycle date or Title. The Digest line is a constant; `TestDigestConflicts` checks that the text holds no Tag name, date or Title.

### Decisions

- Internal names: `planstore.Candidates` (reads `ListConflictCandidates` + `ListConflictCandidateTags`, the `candidates` argument of `DetectConflicts`); `planstore.CountActiveConflicts` (the Digest transaction on `Engine.db`, the shape of 058's `EnsureMorningDraft`); `httpapi.cycleWrite`, `httpapi.endConflicts`, `Server.inTxEndingConflicts`, `Server.cycleClock`; `telegram.fitSectionsWith`.
- "The Cycle is on after the write" is read as `after.Calendar.Cycle != nil`, which `Load` sets exactly when `cycle_enabled` = 1.
- `deleteCyclePeriod`, `deleteDayRule` and `deleteTag` were single statements on the pool; they now run inside `inTx` so the detection or the ending shares their transaction. Their answers do not change (204, 404 for an unknown id).
- `updateCyclePeriod` with a body that changes nothing still writes nothing and skips the detection; `updateDayRule` and `updateTag` with such a body still run `EndConflicts` (a no-op for the rows unless the clock or another write already ended one).
- `updateCycle`: the range and Tag checks stay inside the write step of `cycleWrite`, so a 400 or 404 rolls back with nothing recorded.
- The ending in `inTxEndingConflicts` uses the request's clock value (`time.UnixMilli(now)`), so a write reads the clock once (A-9).

### Deviations

- `internal/planning/suit.go`: comment of `Binding` only ("Task 062 adds …" now says that `planstore.Load` adds the mapped Tags); outside the Files table, no code change.
- `internal/planstore/conflicts.go` (a Part B file) gained `CountActiveConflicts` in Part C.
- Counts: production about 860 added / 210 removed lines over 22 hand-written files (contract text moved byte-identical included), tests 728 lines; no Part commit passes 1 000 production lines.

### Follow-ups

- The web task 077: the block «Конфликты (N)», its three actions and the «≈» mark on `predictedTagIds`.
- The contract close (078): `DayPlan.predictedTagIds` joins `required`.

### Oracles

- AC-1: P-29 (Cycle dates carry the mapped Tags like Day rules; predicted Tags are marked), P-23 phase D (the active mapping binds), blocks D/7 and D/8 as moved into `api/openapi.yaml` (byte-identical to `api-planned.md` at `main`), the Day rules and incompatible lists of `docs/spec/seed.md`. Regression proof: `TestGetDayPlanCycle` (`internal/httpapi/plan_test.go`), `TestCalendarCycle` (`internal/planning/calendar_test.go`), `TestDayPlanCycle` (`internal/planstore/dayplan_test.go`).
- AC-2: P-25 (a candidate that does not suit the date by Tags is left out), P-29, block D/9 in `api/openapi.yaml`, «Купить продукты на неделю» of `docs/spec/seed.md`. Regression proof: `TestPlanDraftCycle` (`internal/httpapi/plan_drafts_test.go`).
- AC-3: P-29 (Conflicts come from "the prediction shifts or a start date is logged"; the Cycle off makes none), F-5 (a) and (c) as settled in `api-planned.md`, the `plan_conflicts` schema of `docs/spec/data-model.md`, the Plan dates, Tags and Day rules of `docs/spec/seed.md`. Regression proof: `TestConflictsFromCycle` (`internal/httpapi/conflicts_test.go`), `TestDetectConflicts` (`internal/planstore/conflicts_test.go`).
- AC-4: P-29 (the actions, `suggestedDate` "no further than the last predicted date", the endings), blocks D/10…D/12 in `api/openapi.yaml` and its generated validator (`PlanConflict`, every property required, the two nullable fields), `docs/spec/seed.md` (Deadlines D+0 and D+4, «Отменено» of «Работа» is the cancellation column, «Ремонт» has none). Regression proof: `TestConflictsEnd` (`internal/httpapi/conflicts_test.go`), `TestEndConflicts` (`internal/planstore/conflicts_test.go`).
- AC-5: P-16.2 (phase D), ADR 0007, the Digest line of `docs/spec/architecture.md`; the Owner at review for the wording in a real Telegram chat. Regression proof: `TestDigestConflicts` (`internal/reminders/digest_test.go`).
- No visual criterion: no screenshot.
