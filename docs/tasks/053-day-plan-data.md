# 053 — Pool columns, Plan date and Day rules

## Context

Phase C1 (P-24, ADR 0006) plans Tasks by day. Its stored inputs are a Column flag (the **Pool column**, P-3), a Task field (the **Plan date**), one setting (**Day capacity**, «Время на задачи в день») and the **Day rules** that give Tags and their own Day capacity to dates. v1 has the places they join: 011's `UpdateColumn` in `internal/httpapi/columns.go` merges a `ColumnPatch` and applies P-6 through `completeColumnTasks` in the same transaction; `toAPIColumn` maps a row. 013's `UpdateTask` / `mergeTaskPatch` in `internal/httpapi/tasks.go` merge a `TaskPatch` into one `UpdateTaskFields` write. `toAPICard` in `internal/httpapi/board.go` maps a Card. 026's `PostponeFromBot` in `internal/httpapi/bot_actions.go` copies every `UpdateTaskFields` column by hand. 009's `internal/httpapi/settings.go` maps and merges the settings. 052 added Tags (`internal/db/queries/tags.sql`, `internal/httpapi/tags.go`: `ListTags` with `task_count`, `deleteTag` with its cascades).

This task adds migration 00011, `Column.isPool` with the Pool rules of `updateColumn`, `planDate` on the Task, the Card and `TaskPatch`, the setting `dayCapacityMinutes`, the Day rule operations `listDayRules`, `createDayRule`, `updateDayRule`, `deleteDayRule`, and `Tag.dayRuleCount`. Task 054 reads these inputs: the pure planning rules, `getDayPlan`, `listPoolTasks`, `planTasks`, the Digest section and the seed data of phase C1. The web task of phase C1 uses `updateColumn` (`isPool`), `getBoard` (`isPool`, `planDate`), `updateTask` (`planDate`), the four Day rule operations, `getSettings` / `updateSettings` (`dayCapacityMinutes`) and `listTags` (`dayRuleCount`).

## Goal

The stored inputs of the Day plan exist and are editable through the API: the Pool column flag, the Plan date, the Day capacity setting and the Day rules.

## Dependencies

- 052 is `done` (or its branch `task/052-tags-server` exists). Assumed facts:
  - Migration 00010 is the newest (`tags`, `tag_incompatibilities`, `task_tags`, `tasks.importance`); `docs/spec/api-planned.md` holds blocks C1/1…C1/17 under "Phase C1" ("Task 053 Part A", "Task 053 Part B"); `docs/spec/data-model.md` holds the 00011 subsection.
  - `internal/db/queries/tags.sql` has `ListTags` (with `task_count`) and `GetTag`; `internal/httpapi/tags.go` has `toAPITag` and the `deleteTag` handler.
  - `internal/db/queries/columns.sql`: `UpdateColumn` (`name`, `name_key`, `is_final`, `updated_at`, `RETURNING *`), `GetColumn`; `UpdateColumn` in `columns.go` returns the stored Column when the body has no field, checks `name_taken` inside `s.inTx`, and calls `completeColumnTasks` when `is_final` changes.
  - `internal/db/queries/tasks.sql`: `GetTaskView`, `GetTask` (`SELECT *`), `UpdateTaskFields` (with `importance` since 052); `internal/db/queries/board.sql`: `ListBoardCards` (with `importance`).
  - `UpdateTask` loads the Owner location with `s.ownerLocation(ctx)` before `inTx` only when a Deadline field is specified; `mergeTaskPatch(&patch, row, location, now)` is pure and returns `(store.UpdateTaskFieldsParams, changed bool, error)`; `tz.LocalDateLayout`, `tz.LocalToday`.
  - Move paths write explicit columns only: `MoveTaskRow` (`moveTask`, `completeTask`, restore, `deleteColumn`), `CompleteColumnTasks` / `UncompleteColumnTasks`, `MoveTaskToProjectRow`.
  - `internal/httpapi/settings.go`: `toAPISettings`, `mergeSettings`, `anySettingsField`; `internal/db/queries/settings.sql` `UpdateSettings` (with `auto_archive_days` since 051).
  - Test helpers of `internal/httpapi`: `newTestAPI`, `setTimeZone`, `createTask`, `patchTask`, `getTask`, `getBoard`, `updateColumn`, `moveTask`, `completeTask`, `movedToProject`, `botServer`, `insertTask`, `wantConflict`, `wantNotFound`, `readProblem`; `a.clock` is the fake clock (`testNow` = 2026-10-14T08:00:00Z).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00011: `columns.is_pool` with `columns_pool`, `tasks.plan_date` with `tasks_plan`, `settings.day_capacity_minutes`, `day_rules`.
- `Column.isPool`, `ColumnPatch.isPool` and the Pool rules of `updateColumn` (P-3, phase C1).
- `planDate` on `Task`, `Card` and `TaskPatch` with the hand-set rule "today or later" (P-24); every other write path keeps the Plan date (P-24 lifecycle, P-14 phase C1).
- `Settings.dayCapacityMinutes`, `SettingsPatch.dayCapacityMinutes` (P-24, P-18 phase C1).
- Day rule operations (P-24) and `Tag.dayRuleCount`; `deleteTag` deletes the Day rules that give the Tag (P-23, phase C1).
- The status marks of this task in `docs/spec/data-model.md` and `docs/spec/architecture.md`.

## Out of scope

- Date Tags, Day capacity of a date, suitability, Slack, the Day plan read, the pool list, `planTasks`, the Digest section «План на сегодня» and the seed data of phase C1 — 054.
- The menu item «Пул для плана», the `inbox` icon, the Task modal row «План», the Card item «В план…», the «Правила дней» modal and the page `/plan` — the web task of phase C1.
- The Plan draft — 058. Conflicts after a Cycle change — 062 (Day rule edits never create Conflicts).
- Listing the "Always sent" properties in `required` — later: the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00011_day_plan.sql` | create | A | Pool flag, Plan date, Day capacity setting, `day_rules` |
| `internal/db/queries/columns.sql` | modify | A | `UpdateColumn` + `is_pool`; `ClearProjectPool` |
| `internal/db/queries/tasks.sql` | modify | A | `GetTaskView` and `UpdateTaskFields` + `plan_date` |
| `internal/db/queries/board.sql` | modify | A | `ListBoardCards` + `plan_date` |
| `internal/httpapi/columns.go` | modify | A | `toAPIColumn`; the Pool rules of `UpdateColumn` |
| `internal/httpapi/columns_test.go` | modify | A | AC-1 |
| `internal/httpapi/tasks.go` | modify | A | `taskView`; the `planDate` merge |
| `internal/httpapi/tasks_test.go` | modify | A | AC-2 |
| `internal/httpapi/board.go` | modify | A | `toAPICard` sets `planDate` |
| `internal/httpapi/bot_actions.go` | modify | A | `PostponeFromBot` copies `plan_date` |
| `internal/httpapi/bot_actions_test.go` | modify | A | AC-3 (Bot «На завтра») |
| `internal/httpapi/task_moves_test.go` | modify | A | AC-3 (`completeTask`, `moveTask`) |
| `internal/httpapi/move_to_project_test.go` | modify | A | AC-3 (`moveTaskToProject`) |
| `api/openapi.yaml` | modify | A, B | blocks C1/1…C1/7 (A), C1/8…C1/17 (B) |
| `docs/spec/api-planned.md` | modify | A, B | the moved blocks leave their headings and the "Moved into" line |
| `internal/db/queries/day_rules.sql` | create | B | Day rule queries |
| `internal/httpapi/day_rules.go` | create | B | the four handlers, weekday bitmask ↔ `IsoWeekday[]`, the checks |
| `internal/httpapi/day_rules_test.go` | create | B | AC-4, AC-6, AC-7 |
| `internal/db/queries/tags.sql` | modify | B | `ListTags` + `day_rule_count` |
| `internal/httpapi/tags.go` | modify | B | `toAPITag` sets `dayRuleCount` |
| `internal/db/queries/settings.sql` | modify | B | `UpdateSettings` + `day_capacity_minutes` |
| `internal/httpapi/settings.go` | modify | B | `dayCapacityMinutes` in the three settings helpers |
| `internal/httpapi/settings_test.go` | modify | B | AC-5 |
| `docs/spec/data-model.md` | modify | B | status of 00011 |
| `docs/spec/architecture.md` | modify if needed | B | the status mark of any planned convention that names task 053 |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/columns.sql.go`, `internal/db/store/tasks.sql.go`, `internal/db/store/board.sql.go`, `internal/db/store/day_rules.sql.go`, `internal/db/store/tags.sql.go`, `internal/db/store/settings.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Part A: move blocks C1/1…C1/7 of `docs/spec/api-planned.md` (Phase C1, Task 053 Part A) into `api/openapi.yaml`, each at the place its heading names, in the listed order. They add:

- `Column.isPool` (always sent, not in `required`) and `ColumnPatch.isPool`; the new `updateColumn` description (block C1/3: the Pool rules below);
- `Task.planDate` and `Card.planDate` (LocalDate or `null`; always sent, not in `required`); `TaskPatch.planDate` (clearable through `nullable.Nullable[string]`);
- three lines in the `updateTask` description (block C1/7; `Rules:` gains P-24).

Part B: move blocks C1/8…C1/17 (Phase C1, Task 053 Part B). They add:

- tag `day-rules`; path parameter `RuleId`;
- `GET /day-rules` `listDayRules` → 200 `DayRule[]` in creation order; `POST /day-rules` `createDayRule` (`DayRuleCreate`) → 201 `DayRule`; `PATCH /day-rules/{ruleId}` `updateDayRule` (`DayRulePatch`) → 200 `DayRule`; `DELETE /day-rules/{ruleId}` `deleteDayRule` → 204;
- schemas `IsoWeekday` (1 = Monday … 7 = Sunday), `DayRule` (all properties required), `DayRuleCreate` (`tagId` required; `capacityMinutes` 0–1440), `DayRulePatch` (`startDate`, `endDate`, `capacityMinutes` clearable);
- `Settings.dayCapacityMinutes` (always sent) and `SettingsPatch.dayCapacityMinutes` (1–1440); `Tag.dayRuleCount` (always sent);
- one line each in the descriptions of `deleteTag` (C1/15), `getSettings` (C1/16) and `updateSettings` (C1/17), with their new `Rules:` lines.

No new error code or field code.

### Database

Migration `internal/db/migrations/00011_day_plan.sql` (Part A). DDL: `docs/spec/data-model.md`, Planned changes, 00011, copied verbatim below `-- +goose Up`. The Pool CHECK and the partial unique index `columns_pool` give both P-3 guarantees in the database; `day_rules.tag_id` has `ON DELETE CASCADE`. Weekday bitmask: bit (n − 1) for ISO weekday n (Monday = 1, Sunday = 64; Mon–Fri = 31, Sat–Sun = 96).

| Query | File | Kind | Part | Purpose |
|---|---|---|---|---|
| `UpdateColumn` | `columns.sql` | `:one`, modify | A | + `is_pool = ?` |
| `ClearProjectPool` | `columns.sql` | `:exec` | A | `UPDATE columns SET is_pool = 0, updated_at = ? WHERE project_id = ? AND is_pool = 1 AND id <> ?` |
| `GetTaskView` | `tasks.sql` | `:one`, modify | A | + `t.plan_date` |
| `UpdateTaskFields` | `tasks.sql` | `:exec`, modify | A | + `plan_date = ?` |
| `ListBoardCards` | `board.sql` | `:many`, modify | A | + `t.plan_date` |
| `ListDayRules` | `day_rules.sql` | `:many` | B | every rule, `ORDER BY id` (creation order) |
| `GetDayRule` | `day_rules.sql` | `:one` | B | one rule by id |
| `InsertDayRule` | `day_rules.sql` | `:one` | B | `RETURNING *` |
| `UpdateDayRule` | `day_rules.sql` | `:one` | B | every column but `id`, `created_at`; `RETURNING *` |
| `DeleteDayRule` | `day_rules.sql` | `:execrows` | B | 0 rows = 404 |
| `ListTags` | `tags.sql` | `:many`, modify | B | + `day_rule_count` = `CAST((SELECT COUNT(*) FROM day_rules WHERE tag_id = tg.id) AS INTEGER)` |
| `UpdateSettings` | `settings.sql` | `:exec`, modify | B | + `day_capacity_minutes = ?` |

### Pool column rules (P-3, phase C1)

- The checks run on the merged Column (the request over the stored row). `isPool` `true` in the request while the merged Column is Final → 400 `validation_failed`, `isPool` = `invalid_format`. `isFinal` `true` in the request while the merged Column is a Pool column → 400, `isFinal` = `invalid_format`. Both in one request on a plain Column → both fields. Record this reading of block C1/3 under Decisions.
- `isPool` `true`: in the transaction of the row write, first `ClearProjectPool(updated_at = now, project_id, id)` takes the flag off the other Column of the Project, then `UpdateColumn` sets `is_pool = 1` (the `columns_pool` index refuses two Pool columns, so the order matters). `isPool` `false` clears it. A body with only `isPool` is not a no-op: extend the "no field" check of `UpdateColumn`.
- `toAPIColumn` sets `IsPool: row.IsPool != 0`; every Column answer (Board, `createColumn`, `updateColumn`, `moveColumn`) carries it.
- New Columns (`createColumn`, the three Columns of a new Project, the seed) keep `is_pool` 0: a new Project has no Pool column. A deleted Column takes its flag with it.

### Plan date rules (P-24, P-14 phase C1)

- `Task.planDate` and `Card.planDate`: the stored local date, or `null` = not planned.
- `TaskPatch.planDate`: `null` clears it. A value must be a real date (`time.Parse(tz.LocalDateLayout, …)`; the contract pattern accepts `2026-02-30`), else 400 `planDate` = `invalid_format`. A value that differs from the stored one must be today or later in the Owner time zone (`tz.LocalToday(location, now)`), else 400 `planDate` = `out_of_range`. A value equal to the stored one passes, also when it lies in the past (a Plan date that became past never blocks other edits).
- `UpdateTask` reads the Owner location before the transaction also when `planDate` is specified; `mergeTaskPatch` gets today with it and stays pure.
- A changed Plan date is a change of the Task's own fields: it joins the one `UpdateTaskFields` write (`version` + 1, `updated_at` = now, once per request) and is not guarded by `version`. The Archived check (409 `task_archived`) comes first, as before.
- The Plan date never changes by itself: completion, moves (also out of a Pool column), `moveTaskToProject`, the Final flag of a Column, archive and restore keep it (their statements name explicit columns), and `PostponeFromBot` copies `PlanDate: row.PlanDate`.

### Day rule rules (P-24, P-23 phase C1)

- Weekdays: `IsoWeekday[]` in the API ↔ the bitmask in `day_rules.weekdays`; answers list them ascending; an empty list ↔ 0.
- `createDayRule`: a weekday twice → 400 `weekdays` = `duplicate`; `startDate` / `endDate` must be real dates, else `invalid_format`; no weekday and no `startDate` → 400 `weekdays` = `required`; an `endDate` without `startDate` → 400 `startDate` = `required`; an `endDate` before `startDate` → 400 `endDate` = `out_of_range`; `capacityMinutes` 0–1440 (the request validator answers `out_of_range` outside it); then an unknown `tagId` → 404 `not_found`. A failed request writes nothing.
- `updateDayRule`: the path rule first (404); then the merge over the stored rule: `startDate: null` removes the range together with its `endDate`; `endDate: null` makes the range open; `capacityMinutes: null` clears the own Day capacity; then the `createDayRule` checks on the merged rule, and the Tag check when `tagId` is in the request.
- `listDayRules`: every rule in creation order. `deleteDayRule`: 204; an unknown id → 404.
- A Day rule write changes no Task: no `version`, no `updated_at`.
- `Tag.dayRuleCount` = the number of Day rules that give the Tag. `deleteTag` deletes those rules through the cascade.

### Settings (P-24, P-18 phase C1)

`Settings.dayCapacityMinutes` = `settings.day_capacity_minutes` (default 240). `SettingsPatch.dayCapacityMinutes` 1–1440: the request validator answers 400 `out_of_range` outside it. `mergeSettings` writes it, `anySettingsField` counts it, `toAPISettings` sets it.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Pool flag and Plan date | 1–10 | AC-1–AC-3 | 15 (≈ 480 lines) |
| B — Day rules and Day capacity | 11–19 | AC-4–AC-7 | 11 (≈ 500 lines) |

Commits: `feat(columns): add Pool columns and the Plan date [task-053 part A]`, `feat(plan): add Day rules and the Day capacity setting [task-053 part B]`.

- After A: a Project can have one Pool column; Tasks and Cards carry `planDate`, and `updateTask` sets it; verify is green.
- After B: Day rules can be listed, created, changed and deleted; the Day capacity setting is stored; Tags report `dayRuleCount`; verify is green; the Report is written.

## Steps

Part A — Pool flag and Plan date

1. Move blocks C1/1…C1/7 from `docs/spec/api-planned.md` (Phase C1, Task 053 Part A) into `api/openapi.yaml`, each where its heading says, byte for byte; each moved block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 053 Part A.". For C1/3 replace the whole `updateColumn` description; for C1/7 insert its lines before the `Rules:` line of `updateTask` and replace that line with the one the heading gives.
2. Create `internal/db/migrations/00011_day_plan.sql`: `-- +goose Up`, then the SQL block of data-model.md 00011 verbatim.
3. Change `internal/db/queries/columns.sql`, `tasks.sql` and `board.sql` as in Contracts; run `go tool task gen`.
4. In `internal/httpapi/columns.go`: `toAPIColumn` sets `IsPool`; `UpdateColumn` applies the Pool column rules (the 400 checks before the transaction, `ClearProjectPool` before `UpdateColumn` inside it, `IsPool` in `UpdateColumnParams`).
5. In `internal/httpapi/tasks.go`: `taskView` sets `PlanDate`; `UpdateTask` loads the Owner location also for `planDate`; `mergeTaskPatch` merges `planDate` (Plan date rules), sets `UpdateTaskFieldsParams.PlanDate` and adds the Plan date to `changed`.
6. In `internal/httpapi/board.go` `toAPICard` sets `PlanDate`; in `internal/httpapi/bot_actions.go` `PostponeFromBot` copies `PlanDate: row.PlanDate`.
7. Add `TestUpdateColumnPool` to `internal/httpapi/columns_test.go` (AC-1) and `TestUpdateTaskPlanDate` to `internal/httpapi/tasks_test.go` (AC-2).
8. Add the subtest `keeps_the_Plan_date` to `TestCompleteTask` and `TestMoveTask` (`internal/httpapi/task_moves_test.go`), `TestMoveTaskToProject` (`internal/httpapi/move_to_project_test.go`) and `TestPostponeFromBot` (`internal/httpapi/bot_actions_test.go`) (AC-3). Set the Plan date through `updateTask` or by SQL.
9. Leave every status mark of this task (data-model.md, architecture.md) for Part B: Part A already holds 15 hand-written files.
10. Run the Verify lines of Part A.

Part B — Day rules and Day capacity

11. Move blocks C1/8…C1/17 (Phase C1, Task 053 Part B) into `api/openapi.yaml` as in step 1, with the line "Moved into `api/openapi.yaml` by task 053 Part B.". C1/15, C1/16 and C1/17 insert one line before the `Rules:` line of `deleteTag`, `getSettings` and `updateSettings` and replace that line.
12. Create `internal/db/queries/day_rules.sql`; change `ListTags` in `tags.sql` and `UpdateSettings` in `settings.sql` as in Contracts; run `go tool task gen`.
13. Create `internal/httpapi/day_rules.go`: `ListDayRules`, `CreateDayRule`, `UpdateDayRule`, `DeleteDayRule`, `toAPIDayRule`, the bitmask helpers and one check function shared by create and update (Day rule rules). Writes run in `s.inTx`; timestamps come from `s.clock.Now()`.
14. In `internal/httpapi/tags.go` `toAPITag` sets `DayRuleCount`.
15. In `internal/httpapi/settings.go` `toAPISettings`, `mergeSettings` and `anySettingsField` handle `dayCapacityMinutes`.
16. Create `internal/httpapi/day_rules_test.go` with `TestDayRuleCreate` (AC-4), `TestDayRuleTagDelete` (AC-6), `TestDayRuleUpdate` and `TestDayRuleListDelete` (AC-7).
17. Extend `TestGetSettings` and `TestUpdateSettings` in `internal/httpapi/settings_test.go` (AC-5).
18. In `docs/spec/data-model.md` replace "Status: planned (task 053 Part A)" of 00011 with "Status: built (task 053)"; replace any mark in `docs/spec/architecture.md` that names task 053 (`planned` → `built`).
19. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

- AC-1 (Part A): in a new Project («Сделать», «В работе», «Готово»), every Column has `isPool` false; `updateColumn {isPool: true}` on «Сделать» answers 200 with `isPool` true; `{isPool: true}` on «В работе» answers `isPool` true, and `getBoard` then shows «Сделать» with `isPool` false (the other Column loses the flag in the same request); `{isPool: true}` on «Готово» (Final) answers 400 `isPool` = `invalid_format`; `{isFinal: true}` on the Pool column answers 400 `isFinal` = `invalid_format`; `{isPool: false}` clears the flag. A raw SQL update that sets a second Pool column in one Project, or `is_pool = 1` on a Final column, fails with a constraint error. Oracle: P-3 (phase C1), ADR 0006, block C1/3, data-model.md 00011 (CHECK and `columns_pool`). Proof: `internal/httpapi/columns_test.go` `TestUpdateColumnPool`.
- AC-2 (Part A): Owner time zone Europe/Moscow, now 2026-10-14T08:00:00Z (today 2026-10-14): `updateTask {version, planDate: "2026-10-14"}` answers 200 with `planDate` "2026-10-14" and `version` + 1, and the Card of `getBoard` has `planDate` "2026-10-14"; `"2026-10-13"` answers 400 `planDate` = `out_of_range`; `"2026-02-30"` answers 400 `planDate` = `invalid_format`; `{planDate: null}` answers 200 with `planDate` null. At 2026-10-14T21:30:00Z (15 Oct 00:30 local) `"2026-10-14"` answers 400 `out_of_range`. A Task whose stored Plan date is `2026-10-13` (written by SQL) accepts `{version, title: "Новое"}` and `{version, planDate: "2026-10-13"}` with 200. An Archived Task answers 409 `task_archived`. Oracle: P-24 ("a Plan date set by hand is today or later"; Owner time zone), blocks C1/6 and C1/7, A-9. Proof: `internal/httpapi/tasks_test.go` `TestUpdateTaskPlanDate`.
- AC-3 (Part A): a Task with Plan date `2026-10-15` keeps it through `completeTask`, `moveTask` (out of a Pool column into another Column, and into a Final column), `moveTaskToProject` and the Bot «На завтра» (`PostponeFromBot`); every answer, and `getTask` after the Bot press, shows `planDate` "2026-10-15". Oracle: P-24 lifecycle ("completion keeps it; moving to another Project keeps it; leaving a Pool column keeps it; the Bot «На завтра» changes only the Deadline"), P-14 (phase C1). Proof: the subtest `keeps_the_Plan_date` of `internal/httpapi/task_moves_test.go` `TestCompleteTask` and `TestMoveTask`, `internal/httpapi/move_to_project_test.go` `TestMoveTaskToProject`, `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot`.
- AC-4 (Part B): `createDayRule {tagId}` answers 400 `weekdays` = `required`; `{tagId, weekdays: [1], endDate: "2026-10-18"}` answers 400 `startDate` = `required`; `{tagId, startDate: "2026-10-18", endDate: "2026-10-16"}` answers 400 `endDate` = `out_of_range`; `{tagId, weekdays: [1, 1]}` answers 400 `weekdays` = `duplicate`; `capacityMinutes` 1441 answers 400 `capacityMinutes` = `out_of_range`; an unknown `tagId` answers 404. `{tagId, weekdays: [7, 6], capacityMinutes: 120}` answers 201 with `weekdays` [6, 7], `startDate` null, `endDate` null, `capacityMinutes` 120, and the row stores `weekdays` 96; `{tagId, startDate: "2026-10-16", endDate: "2026-10-18"}` answers 201 with `weekdays` []. Oracle: P-24 Day rule ("weekdays or a start date is required"; own Day capacity 0 to 24 ч), block C1/9, data-model.md 00011 (bitmask, CHECKs). Proof: `internal/httpapi/day_rules_test.go` `TestDayRuleCreate`.
- AC-5 (Part B): `getSettings` on a fresh Instance answers `dayCapacityMinutes` 240; `updateSettings {dayCapacityMinutes: 0}` and `{dayCapacityMinutes: 1441}` answer 400 `dayCapacityMinutes` = `out_of_range` and store nothing; `{dayCapacityMinutes: 1440}` answers 200 with 1440. Oracle: P-24 Day capacity (default 4 ч; from 1 мин to 24 ч), data-model.md 00011, blocks C1/12 and C1/13. Proof: `internal/httpapi/settings_test.go` `TestGetSettings`, `TestUpdateSettings`.
- AC-6 (Part B): a Tag with two Day rules has `dayRuleCount` 2 in `listTags`, a Tag without one 0; `deleteTag` of the first answers 204, and `listDayRules` no longer holds its two rules. Oracle: P-23 (phase C1: the delete dialog counts Day rules; deleting a Tag deletes the Day rules that give it), data-model.md 00011 (`ON DELETE CASCADE`), blocks C1/14 and C1/15. Proof: `internal/httpapi/day_rules_test.go` `TestDayRuleTagDelete`.
- AC-7 (Part B): `updateDayRule {startDate: "2026-10-16"}` on a rule with weekdays [1] answers 200 with both; `{startDate: null}` on a range-only rule answers 400 `weekdays` = `required`; `{startDate: null}` on a rule with weekdays and a range answers 200 with `startDate` and `endDate` null; `{capacityMinutes: null}` answers `capacityMinutes` null; an unknown rule id answers 404. `listDayRules` answers the rules in creation order; `deleteDayRule` answers 204, a second time 404. Oracle: block C1/9 (`updateDayRule`, `listDayRules`, `deleteDayRule`), block C1/11 (`DayRulePatch`). Proof: `internal/httpapi/day_rules_test.go` `TestDayRuleUpdate`, `TestDayRuleListDelete`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestUpdateColumn|TestUpdateTask|TestGetBoard|TestPostponeFromBot|TestCompleteTask|TestMoveTask'
go tool task verify
```

(`TestMoveTask` also runs `TestMoveTaskToProject`.)

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestDayRule|TestGetSettings|TestUpdateSettings|TestTag'
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md 00011 below the `-- +goose Up` line (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks C1/1…C1/17: only their headings and the "Moved into `api/openapi.yaml` by task 053 Part A." / "… Part B." lines remain; `api/openapi.yaml` holds the blocks byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `grep -nE 'planned(: | \()task 053' docs/spec/data-model.md docs/spec/architecture.md` finds nothing.

## Notes for the worker

- A-9: "today" of the Plan date rule is `tz.LocalToday` in the Owner time zone, never the UTC date or `time.Local`; never call `time.Now()`; tests move the one fake clock. Close every DB handle in `t.Cleanup`.
- Wrap every count of a query in `CAST(… AS INTEGER)`, so sqlc types it `int64` (`day_rule_count`). Use distinct `sqlc.arg` names for a nullable and a non-null column.
- `Column.isPool`, `Task.planDate`, `Card.planDate`, `Settings.dayCapacityMinutes` and `Tag.dayRuleCount` are "Always sent": the mappers must set each of them (`planDate` is `null` without a Plan date). They stay out of `required` until the contract close (docs/spec/api-planned.md, "Contract close").
- `PostponeFromBot` builds `UpdateTaskFieldsParams` by hand: a new column left out compiles and silently writes its zero value, which would clear the Plan date. Copy every column from `row` (AC-3 pins `plan_date`).
- The blocks moved from `api-planned.md` are copied contract text, not hand-written lines: they do not count in the budget, and their oracle is the byte-identical move. Part A moves ≈ 58 YAML lines, Part B ≈ 245 (each appears twice in the diff).
- Part A holds exactly 15 hand-written files, `api/openapi.yaml` and `api-planned.md` included; that is why every status mark of this task moves to Part B.
- The migration creates `day_rules` and `settings.day_capacity_minutes` in Part A, but nothing reads them before Part B.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A (`feat(columns): add Pool columns and the Plan date [task-053 part A]`):

- Migration `internal/db/migrations/00011_day_plan.sql`: `-- +goose Up` plus the DDL of data-model.md 00011, extracted by script and `diff`-identical.
- Blocks C1/1…C1/7 moved into `api/openapi.yaml` by a script that applies the "Where a block goes" table; `api-planned.md` keeps the headings and the line "Moved into `api/openapi.yaml` by task 053 Part A.".
- Queries: `UpdateColumn` + `is_pool`, new `ClearProjectPool`; `GetTaskView`, `UpdateTaskFields` and `ListBoardCards` + `plan_date`.
- `columns.go`: `toAPIColumn` sets `IsPool`; `UpdateColumn` merges `isPool`, runs `checkColumnPool` on the merged Column before the transaction, counts `isPool` in the "no field" check, and in the transaction calls `ClearProjectPool` before `UpdateColumn`.
- `tasks.go`: `taskView` sets `PlanDate`; `UpdateTask` loads the Owner location also when `planDate` is specified; the new pure `mergePlanDate` (called from `mergeTaskPatch`) applies the Plan date rules; a changed Plan date joins `changed` and the one `UpdateTaskFields` write.
- `board.go` `toAPICard` sets `PlanDate`; `bot_actions.go` `PostponeFromBot` copies `PlanDate: row.PlanDate`.

Part B (`feat(plan): add Day rules and the Day capacity setting [task-053 part B]`):

- Blocks C1/8…C1/17 moved the same way ("… by task 053 Part B.").
- `internal/db/queries/day_rules.sql`: `ListDayRules`, `GetDayRule`, `InsertDayRule`, `UpdateDayRule`, `DeleteDayRule`, and `GetTagDayRuleCount` (see Decisions). `ListTags` + `day_rule_count`; `UpdateSettings` + `day_capacity_minutes`.
- `internal/httpapi/day_rules.go`: the four handlers, `mergeDayRulePatch`, the shared `checkDayRule`, the bitmask helpers `weekdayMask` / `weekdayList`, `toAPIDayRule`, `dayRulesError`.
- `tags.go`: `toAPITag` takes and sets `DayRuleCount`; `ListTags` passes `row.DayRuleCount`, `tagView` (createTag, updateTag) reads `GetTagDayRuleCount`. The `deleteTag` cascade comes from `day_rules.tag_id ON DELETE CASCADE`, so the handler is unchanged except its comment.
- `settings.go`: `toAPISettings`, `mergeSettings` and `anySettingsField` handle `dayCapacityMinutes`.
- `docs/spec/data-model.md` 00011: "Status: built (task 053)". `docs/spec/architecture.md` holds no mark that names task 053, so it is unchanged.

### Decisions

- Reading of block C1/3: the Pool checks run on the merged Column. `isPool: true` in the request against a merged Final column gives `isPool` = `invalid_format`. `isFinal: true` in the request against a merged Pool column gives `isFinal` = `invalid_format`. Both in one request on a plain Column give both fields. So `{isPool: true, isFinal: false}` on a Final column, or `{isFinal: true, isPool: false}` on the Pool column, is accepted: the merged Column is not both at once.
- `ClearProjectPool` runs only when the Column becomes the Pool column (merged `is_pool` 1, stored 0). A Column that is already the Pool column is the only one in its Project (`columns_pool`), so the call has nothing to clear.
- Internal names: `mergeTaskPatch` already takes a `tagPatch` argument since 052 (`mergeTaskPatch(&patch, row, tags, location, now)`). The Plan date merge is a separate pure helper `mergePlanDate` that `mergeTaskPatch` calls, so the signature does not change.
- `dayRuleCount` is "Always sent", so the Tag answers of `createTag` and `updateTag` carry it too. They go through `tagView`, which reads it with one more query, `GetTagDayRuleCount` in `day_rules.sql`. The Contracts table names only the `ListTags` change. Without this query, `updateTag` would answer 0 for a Tag that has rules.
- `updateDayRule` with a body that changes nothing writes nothing and answers the stored rule (`updated_at` unchanged), the same as `updateTag` and `updateColumn`.
- `updateDayRule {startDate: null, endDate: "…"}`: `startDate: null` takes the stored `endDate` with it first, then the request's `endDate` applies, so the merged rule fails with `startDate` = `required`.
- `checkDayRule` also answers a weekday outside 1–7 and a capacity outside 0–1440 with `out_of_range`. The request validator answers both first. These checks only keep the database CHECKs from giving a 500.
- The mockup fixtures under `web/mockups/fixtures/recorded/**` are not recorded again: this task changes no web file except `web/src/api/gen`, as its Definition of Done says. Task 052 did not record them again either.

### Deviations

- None. No hand-written file beyond the Files table except `docs/tasks/README.md`, which changes only its status cell.

### Follow-ups

- `go tool task mockups:fixtures` can record the fixtures again with `isPool`, `planDate`, `dayCapacityMinutes` and `dayRuleCount` when the web task of phase C1 needs them.

### Oracles

| AC | Oracle (independent of this session) | Regression proof |
|---|---|---|
| AC-1 | P-3 (phase C1) and ADR 0006; block C1/3 (byte-identical in `api/openapi.yaml`); data-model.md 00011: the `is_pool` CHECK and the partial unique index `columns_pool`. The raw SQL updates in the test fail on these constraints, not on handler code. | `internal/httpapi/columns_test.go` `TestUpdateColumnPool` |
| AC-2 | P-24 ("a Plan date set by hand is today or later", Owner time zone); blocks C1/6 and C1/7; A-9; the generated validator for the `planDate` pattern and nullability | `internal/httpapi/tasks_test.go` `TestUpdateTaskPlanDate` |
| AC-3 | P-24 lifecycle and P-14 (phase C1); data-model.md 00011 ("It never changes by itself"); the move statements name explicit columns (`MoveTaskRow`, `CompleteColumnTasks`, `MoveTaskToProjectRow`) | `keeps_the_Plan_date` subtests of `TestCompleteTask`, `TestMoveTask` (`task_moves_test.go`), `TestMoveTaskToProject` (`move_to_project_test.go`), `TestPostponeFromBot` (`bot_actions_test.go`) |
| AC-4 | P-24 Day rule; block C1/9 (`createDayRule` description) and C1/11 (`DayRuleCreate`: `capacityMinutes` 0–1440 is answered by the generated request validator); data-model.md 00011 (bitmask, CHECKs: Sat–Sun = 96) | `internal/httpapi/day_rules_test.go` `TestDayRuleCreate` |
| AC-5 | P-24 Day capacity (default 4 ч, 1 мин to 24 ч); data-model.md 00011 (`DEFAULT 240`, `CHECK BETWEEN 1 AND 1440`); blocks C1/12 and C1/13 (`minimum: 1`, `maximum: 1440` answered by the generated request validator) | `internal/httpapi/settings_test.go` `TestGetSettings`, `TestUpdateSettings/day_capacity_minutes` |
| AC-6 | P-23 (phase C1); data-model.md 00011 (`day_rules.tag_id … ON DELETE CASCADE`); blocks C1/14 and C1/15 | `internal/httpapi/day_rules_test.go` `TestDayRuleTagDelete` |
| AC-7 | Block C1/9 (`updateDayRule`, `listDayRules`, `deleteDayRule`) and block C1/11 (`DayRulePatch`: `startDate` removes the range with its `endDate`) | `internal/httpapi/day_rules_test.go` `TestDayRuleUpdate`, `TestDayRuleListDelete` |

Task DoD checks: the migration below `-- +goose Up` is `diff`-identical to data-model.md 00011. A script found each of the 17 blocks C1/1…C1/17 of `main`'s `api-planned.md` verbatim in `api/openapi.yaml`. `git diff --name-only main -- web` lists only `web/src/api/gen/**`. `grep -nE 'planned(: | \()task 053' docs/spec/data-model.md docs/spec/architecture.md` finds nothing.

No visual criterion: no screenshots.

### Verify

Part A and Part B: `go tool task gen:check`, `go tool task test:go:one` with the task's `RUN` patterns, and `go tool task verify` all pass.
