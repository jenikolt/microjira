# 072 — The Day plan in the web app

## Context

Phase C1 (P-24, ADR 0006) plans Tasks by day: a **Plan date** on a Task, one **Pool column** per Project (P-3), **Day rules** that give Tags and their own **Day capacity** to dates, the setting «Время на задачи в день», **Slack**, and the page «План» at `/plan` (P-19). The server side is built: 053 stores the inputs (`Column.isPool` and the Pool rules of `updateColumn`, `planDate` on `Task`, `Card` and `TaskPatch`, `Settings.dayCapacityMinutes`, `listDayRules`, `createDayRule`, `updateDayRule`, `deleteDayRule`, `Tag.dayRuleCount`); 054 derives the Day plan (`getDayPlan`, `listPoolTasks`, `planTasks`) and seeds the phase C1 data of seed.md.

Task 047 drew the phase in the mockup app (ADR 0008), approved by the Owner on 2026-10-26: Part A at `7b98376` (the Plan page: frames 14, 15, 17, 18), Part B at `08281fa` (Board and Task modal: frames 20, 21, 28, 29, 36, 46, 50). The phase C1 code lives in:

- planned overrides of product modules (`web/mockups/planned/src/…`): `components/AppShell/Sidebar.tsx` (the item «План»; also the phase E item «Статистика»), `router.tsx` (`/plan`; also the phase E route `/stats`), `features/board/Column.tsx` and `PoolIcon.module.css` (the Pool icon), `features/board/MobileBoard.tsx` (the Pool icon in the tab), `features/board/ColumnMenu.tsx` («Пул для плана», «Финальная колонка» disabled on a Pool column; also the phase E kind items), `features/board/CardMenu.tsx` («В план…»; after 069 phase C1 only), `features/task/TaskProperties.tsx` (the row «План»; also the phase P row «Повтор»), `i18n/ru.ts` (the phase C1 keys: `nav.plan`, `plan.*` up to `ownCapacity`, `board.column.pool`, `board.column.poolTooltip`, `card.toPlan`, `task.plan`, `task.notPlanned`, `settings.tags.deleteDayRules`);
- planned modules without a product counterpart (`web/mockups/planned/features/plan/`): `DayPlanPage.tsx` (phase C1 with the phase C2 Plan draft block and the «Предложить план» Button, and the phase D Conflicts block and predicted Tags), `DayPlanRow.tsx` (rows, Slack, warnings; its cells `ProjectCell`, `TitleLine`, `workView`, `WorkText`, `WarningLine`, `warningText` are shared with `PlanDraftRow.tsx` (C2) and `ConflictRow.tsx` (D)), `AddFromPoolDialog.tsx`, `DayRulesDialog.tsx` (with `periodRangeText`, which the phase D `CycleSection.tsx` also uses), `PlanPicker.tsx`;
- the planned API stand-in `web/mockups/planned/api/plan.ts` (C1 types and calls, with the C2 and D parts) and the planned data `web/mockups/planned/data/plan.ts`, joined in `planned/data/index.ts` and given to the frames whose registry entry lists phase `C1`.

The mockups are stubs where the server acts: «Убрать из плана», the Day rule save, the Day capacity field and «Добавить» write nothing. This task moves the phase C1 code into `web/src`, wires every write to the generated client, and proves with `go tool task mockups:shots` before and after each Part that the approved frames still look the same (ADR 0008).

## Goal

The Owner marks a Pool column, plans a Task from its Card, the Task modal or the Pool, sees one date at a time on «План» with its Tags, Day capacity, Slack and warnings, and edits the Day rules and «Время на задачи в день» in the product app.

## Dependencies

- 054 is `done` or its branch `task/054-day-plan-read` exists (053 with it): `web/src/api/gen` has `getDayPlan`, `listPoolTasks`, `planTasks`, the four Day rule operations, and the fields `Column.isPool`, `Task.planDate`, `Card.planDate`, `TaskPatch.planDate`, `Settings.dayCapacityMinutes`, `Tag.dayRuleCount`; the seed writes the phase C1 data.
- 071 is `done` or its branch exists: the phase B code is in the product (Card Tag chips and their CSS class, `listTags` hooks, the Task modal rows «Важность» and «Теги», the Settings «Теги» section with the Tag delete text), and the planned overrides hold no phase B code.
- 069 (Postpone) is in the chain through 071: the planned `CardMenu.tsx` holds only the phase C1 insert.
- 047 is `done` (the approved frames).
- Assumed facts:
  - The mockup build resolves `web/mockups/planned/src/<path>` in place of `web/src/<path>`; `web/mockups/src/planned.test.ts` checks that an override exports every name of the module it replaces. Frame entries in `web/mockups/src/frames/*.ts` list their planned `phases`; `web/mockups/src/frames/plan.ts` holds 14–19.
  - `go tool task mockups:fixtures` runs `TestRecordMockFixtures` (`internal/httpapi/mockfixtures_test.go`, build tag `mockfixtures`): every request of `web/mockups/fixtures/requests.json` through the real router at the seed `now` (`testNow`, Wed 2026-10-14 08:00Z = 11:00 Moscow), into `web/mockups/fixtures/recorded/<instance>/`; a query becomes part of the file name (`get_projects_1_search__q-.json`).
  - `web/src/lib/duration.ts` `parseDuration`, `formatDuration`; `web/src/features/time/TimeBlock.tsx` validates the Estimate with `parseDuration` and shows `time.durationError` («Введите время, например 1ч 30м»).
  - `web/src/lib/dates.ts` `todayLocal`, `addDays`, `formatDeadline`, `calendarLabelFormats`; `web/src/features/task/deadlinePresets.ts`; `useOwnerTimeZone`; `useOpenTask`; `HeaderTitle`, `PageTitle`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- Part A: the Pool icon in the Column header and the mobile Column tab with its tooltip; «Пул для плана» in the Column ⋯ menu and «Финальная колонка» disabled on a Pool column (P-3, brief 7.2, 7.6, 9.2); «В план…» in the Card ⋯ menu with the «План» picker in a Modal (brief 8.6, 9.3, 12.1 #26); the Task modal row «План» with the picker Popover (brief 8.1, 8.6).
- Part B: the sidebar item «План» (brief 6.1); the route `/plan`; the Day plan page (brief 10.7): toolbar with the day switcher and «Правила дней», the day header (date Tags, capacity text and bar), «Не сделано раньше (N)» with «На сегодня» and «Убрать из плана», «План (N)», the rows (Slack, «Просрочена», «без оценки», the warning line, the Completed row), the empty state, the mobile layout; a row click opens the Task modal.
- Part C: «Добавить из пула» (brief 9.16): search, list, multi-select, «Добавить».
- Part D: «Правила дней» (brief 9.17) with «Время на задачи в день», the Day rule list, the delete confirm, and the Day rule editor (brief 9.18, 12.1 #19, #29); the Day rule part of the Tag delete text (P-23 phase C1: «… и 1 правиле дня»).
- In every Part: the phase C1 keys of that Part into `web/src/i18n/ru.ts`; the overrides and planned modules of that Part moved, reduced or deleted; the planned C1 types replaced by `web/src/api/gen`; the planned C1 data replaced by recordings; tests.

## Out of scope

- «Предложить план» and the Plan draft block (P-25) — 075 (phase C2); they stay in the planned override of the Day plan page.
- The Conflicts block, the predicted «≈» Tags and the «настройках цикла» part of the Tag delete text (P-29) — 077 (phase D).
- «Статистика» in the sidebar, `/stats`, the Final kind items of the Column menu — 076 (phase E). The row «Повтор» — 074 (phase P).
- The Digest section «План на сегодня», `/today`, «В план на сегодня» of the Bot — server (054, 055, 056).
- Any change of `api/`, `internal/` (except running the fixture recorder), `web/src/api/gen/`; brief.md, product.md, seed.md.
- Drag & drop on the Day plan (P-24: none), a `?date=` query (the shown date is page state, 047 Decisions).

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `web/src/features/board/Column.tsx`, `board.module.css` | modify | A | the Pool icon and tooltip (the `poolIcon` class of `PoolIcon.module.css` joins `board.module.css`, or stays its own module) |
| `web/src/features/board/MobileBoard.tsx` | modify | A | the Pool icon in the tab |
| `web/src/features/board/ColumnMenu.tsx` | modify | A | «Пул для плана», «Финальная колонка» disabled on a Pool column |
| `web/src/features/board/CardMenu.tsx` | modify | A | «В план…» and `PlanPickerModal` |
| `web/src/features/plan/PlanPicker.tsx` | create | A | `planPresets`, `PlanPicker`, `PlanPickerModal` |
| `web/src/features/task/TaskProperties.tsx` | modify | A | the row «План» |
| `web/src/features/board/Column.test.tsx`, `CardMenu.test.tsx`, `MobileBoard.test.tsx`, `web/src/features/task/TaskModal.test.tsx`, `web/src/features/plan/PlanPicker.test.tsx` | modify, create | A | AC-2 to AC-5 |
| `web/src/components/AppShell/Sidebar.tsx` | modify | B | «План» after «Сроки» |
| `web/src/router.tsx` | modify | B | `/plan` after the index route |
| `web/src/features/plan/DayPlanPage.tsx` | create | B | the page without the C2 and D parts |
| `web/src/features/plan/DayPlanRow.tsx` | create | B | rows and the shared cells |
| `web/src/features/plan/DayPlanPage.test.tsx`, `web/src/components/AppShell/AppLayout.test.tsx` | create, modify | B | AC-7 to AC-10 |
| `web/src/features/plan/AddFromPoolDialog.tsx`, `AddFromPoolDialog.test.tsx` | create | C | 9.16, AC-12, AC-13 |
| `web/src/features/plan/DayRulesDialog.tsx`, `DayRulesDialog.test.tsx` | create | D | 9.17, 9.18, AC-15 to AC-18 |
| `web/src/features/settings/tagUse.ts` (071: `tagUseParts`, `tagUseText`) and its test | modify | D | the Day rule part, AC-19 |
| `web/src/i18n/ru.ts` | modify | A–D | the phase C1 keys of each Part |
| `web/mockups/planned/src/features/board/Column.tsx`, `MobileBoard.tsx`, `CardMenu.tsx`, `PoolIcon.module.css` | delete | A | phase C1 only |
| `web/mockups/planned/src/features/board/ColumnMenu.tsx` | modify | A | the product module plus the phase E insert only |
| `web/mockups/planned/src/features/task/TaskProperties.tsx` | modify | A | the product module plus the phase P insert only |
| `web/mockups/planned/features/plan/PlanPicker.tsx` | delete | A | moved |
| `web/mockups/planned/src/components/AppShell/Sidebar.tsx`, `web/mockups/planned/src/router.tsx` | modify | B | the product module plus the phase E insert only |
| `web/mockups/planned/src/features/plan/DayPlanPage.tsx` | create | B | the override of the new product page: the product page plus the C2 and D parts, moved from `web/mockups/planned/features/plan/DayPlanPage.tsx` |
| `web/mockups/planned/features/plan/DayPlanPage.tsx`, `DayPlanRow.tsx` | delete | B | moved |
| `web/mockups/planned/features/plan/PlanDraftRow.tsx`, `ConflictRow.tsx` | modify | B | import the shared cells from `@product/features/plan/DayPlanRow` |
| `web/mockups/planned/features/plan/AddFromPoolDialog.tsx` | delete | C | moved |
| `web/mockups/planned/features/plan/DayRulesDialog.tsx` | delete | D | moved; `CycleSection.tsx` imports `periodRangeText` from `@product/features/plan/DayRulesDialog` |
| the planned override of the Settings «Теги» module (if 071 left one for phase D) | modify | D | no phase C1 code left |
| `web/mockups/planned/src/i18n/ru.ts` | modify | A–D | the moved keys removed |
| `web/mockups/planned/api/plan.ts` | modify | A–D | the C1 types and calls removed as each Part takes them from `web/src/api/gen`; the C2 and D parts stay |
| `web/mockups/planned/data/plan.ts`, `index.ts` | modify | A–D | the C1 data removed once recorded; what frames 16 (C2) and 19 (D) still need stays, under their phase |
| `web/mockups/src/frames/*.ts` | modify | D | `C1` removed from every `phases` list |
| `web/mockups/fixtures/requests.json` | modify | A–D | the new requests below |

Generated (do not edit by hand): `web/mockups/fixtures/recorded/**` (`go tool task mockups:fixtures`). Not edited: `web/src/api/gen/**`, `api/`, `internal/`.

## Contracts

### API used (no change)

| Operation | Use |
|---|---|
| `getBoard` | `Column.isPool`, `Card.planDate` |
| `updateColumn` | `{isPool: true \| false}` from «Пул для плана»; the server moves the flag off the other Column (P-3) |
| `getTask`, `updateTask` | `planDate` (`null` clears; a changed value is today or later, else 400 `out_of_range`) with the Task `version` |
| `getDayPlan` | query `date`; `DayPlan {date, today, dateTagIds, dayCapacityMinutes, capacityTotalMinutes, planned, notDone}` |
| `listPoolTasks` | the Pool Tasks without a Plan date, in sidebar order and Position |
| `planTasks` | `{date, taskIds}` → 204; «На сегодня» and «Добавить» |
| `listDayRules`, `createDayRule`, `updateDayRule`, `deleteDayRule` | 9.17, 9.18 |
| `getSettings`, `updateSettings` | `dayCapacityMinutes` 1–1440 |
| `listTags`, `createTag` | the date Tags, the «Тег» field of 9.18, `dayRuleCount` |

Planned response fields are read as optional (`?? []`, `?? null`, `=== true`) until the contract close (`docs/spec/api-planned.md`, contract rule 3). An error answer shows a red notification with `errorMessage` (as the Card menu does); a 409 `task_archived` or 404 refreshes the Day plan.

Cache: a Plan date write (`updateTask`, `planTasks`) invalidates every Day plan (the `getDayPlan` key prefix, because the old and the new date both change), the pool list, the Board of the Project and the Task. A Day rule or Day capacity write invalidates every Day plan and, for a Day rule, `listDayRules` and `listTags` (`dayRuleCount`).

### Recordings

New entries of `web/mockups/fixtures/requests.json` on the instance `seed` (the worker picks the entry form of the file):

| Part | Request |
|---|---|
| A | none new: the `getBoard`, `getTask` and `getSettings` recordings already in the file are recorded again and now carry `isPool` and `planDate` |
| B | `GET /api/v1/plan?date=2026-10-14`, `GET /api/v1/plan?date=2026-10-15` (frames 14, 15; 16 also reads D+1) |
| C | `GET /api/v1/plan/pool` |
| D | `GET /api/v1/day-rules`; `GET /api/v1/tags` when 071 did not add it; `GET /api/v1/settings` carries `dayCapacityMinutes` |

The page asks `getDayPlan` with `date` = the shown date always (also for today), so a recording matches; the fixture API keys a recording by path and query.

### Moving the planned code

- An override that holds only phase C1 code is deleted after its code moves. An override that also holds another phase is rewritten as the new product module plus that phase's insert, still a full copy that imports through `@product/…` and exports every product name (`planned.test.ts`); the remaining insert stays byte for byte.
- A planned module of `web/mockups/planned/features/plan/` moves to `web/src/features/plan/` with relative product imports. Its C2 or D parts do not move: the Day plan page keeps them in the new override `web/mockups/planned/src/features/plan/DayPlanPage.tsx`, which replaces `web/src/features/plan/DayPlanPage.tsx` in the mockup build. The planned `PlanDraftRow.tsx` and `ConflictRow.tsx` stay where they are and import the shared cells from `@product/features/plan/DayPlanRow`.
- The product page shows no C2 or D control: no «Предложить план», no `listPlanConflicts` call, no `draft`, no `predictedTagIds`. Its structure (toolbar, `DayPlanBody`, `DayHeader`, `PlanGroup` with its `icon`, `fill`, `color` props) stays as in the override, so the override adds its inserts without a second layout.
- The C1 data of `planned/data/plan.ts` goes in the Part that records its request. Frame 16 (phase C2: the draft of D+1) and frame 19 (phase D: the design-only data of brief 10.7) still need planned data on top of the recorded Day plan; that data stays, gated by `C2` or `D`, and builds on the recorded answer where it can.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files | Lines |
|---|---|---|---|---|
| A — Board and Task modal | 1–9 | AC-1–AC-5 | ≈ 16 (6 product, 5 tests, 5 override edits or deletions) | ≈ 120 new + ≈ 150 moved + ≈ 220 tests |
| B — Plan page | 10–17 | AC-6–AC-10 | ≈ 12 | ≈ 60 new + ≈ 650 moved + ≈ 220 tests |
| C — «Добавить из пула» | 18–22 | AC-11–AC-13 | ≈ 8 | ≈ 30 new + ≈ 180 moved + ≈ 120 tests |
| D — Day rules | 23–30 | AC-14–AC-20 | ≈ 12 | ≈ 150 new + ≈ 360 moved + ≈ 220 tests |

Code moved from an approved override is copied text whose oracle is the approved frame, as the contract blocks that 051 moves are: count it apart from the new lines in the Report. Part B is the largest; do not split it further without asking.

Commits: `feat(web): Pool columns and planning from the Board and the Task modal [task-072 part A]`, `feat(web): the Day plan page [task-072 part B]`, `feat(web): add Tasks from the Pool columns to a Day plan [task-072 part C]`, `feat(web): Day rules and the Day capacity [task-072 part D]`.

- After A: a Pool column can be set and shows its icon; a Task gets a Plan date from its Card and its Task modal; verify is green.
- After B: «План» in the sidebar opens `/plan` with the Day plan of any date; verify is green.
- After C: Pool Tasks are planned in bulk from the page.
- After D: Day rules and the Day capacity are edited; no planned code of phase C1 is left; the Report is written.

## Steps

Each Part starts with the shots of its branch state and ends with the comparison (AC-1, AC-6, AC-11, AC-14):

- Before: `go tool task mockups:shots`, then copy `web/mockups/__screens__/*.png` into `docs/tasks/072-screens/part-X/before/` (git-ignored).
- After: `go tool task mockups:fixtures` (when the Part adds or re-records a request), `go tool task mockups:shots`, copy into `part-X/after/`, compare with `sha256sum` (Git Bash).

Part A — Board and Task modal

1. Shots before.
2. Move the Pool icon of the planned `Column.tsx` (and its class) into `web/src/features/board/Column.tsx`, and the tab icon of the planned `MobileBoard.tsx` into the product module; read `column.isPool === true`. Delete both overrides and `PoolIcon.module.css`.
3. Move `changePool`, the disabled «Финальная колонка» and the «Пул для плана» item into `web/src/features/board/ColumnMenu.tsx`; rewrite the planned `ColumnMenu.tsx` as the product module plus the phase E insert only.
4. Move `planPresets`, `PlanPicker`, `PlanPickerModal` into `web/src/features/plan/PlanPicker.tsx` (types from `web/src/api/gen`); delete the planned module.
5. Move «В план…» into `web/src/features/board/CardMenu.tsx` (every Card, Completed ones too; after «Перенести срок», before «Переместить», as approved: 047 Decisions); delete the planned `CardMenu.tsx`.
6. Move `PlanRow` into `web/src/features/task/TaskProperties.tsx` (save through the modal autosave as the override does); rewrite the planned `TaskProperties.tsx` as the product module plus the phase P insert only.
7. Move `board.column.pool`, `board.column.poolTooltip`, `card.toPlan`, `task.plan`, `task.notPlanned` into `web/src/i18n/ru.ts`; remove them and `PlannedColumn`, `PlanDateField` from the planned dictionary and `planned/api/plan.ts`; remove the C1 Board, Task and Card fields of `planned/data/index.ts` (`poolColumns`, `planDates`).
8. Write the tests of AC-2 to AC-5.
9. `go tool task mockups:fixtures`, shots after, compare; Verify; commit Part A.

Part B — Plan page

10. Shots before.
11. Move the item «План» into `web/src/components/AppShell/Sidebar.tsx` and the route `plan` into `web/src/router.tsx` right after the index route; reduce both overrides to the phase E insert.
12. Create `web/src/features/plan/DayPlanRow.tsx` from the planned module (types `DayPlanTask` from `web/src/api/gen`); the Tag chip classes are `.tags` and `.tag` of `web/src/features/board/Card.module.css` (071).
13. Create `web/src/features/plan/DayPlanPage.tsx` from the planned page without its C2 and D parts. Wire «На сегодня» to `planTasks {date: today, taskIds: [id]}` and «Убрать из плана» to `updateTask {version, planDate: null}`, with the cache rule of Contracts. «Правила дней» and «Добавить из пула» open nothing yet: render the Buttons, and let the Parts C and D add the dialogs (or leave them as `noop` handlers); record the choice.
14. Create the override `web/mockups/planned/src/features/plan/DayPlanPage.tsx`: the product page plus the C2 parts (the «Предложить план» Button, `PlanDraftGroup`, the draft in `empty`) and the D parts (the Conflicts block, the predicted Tags); delete `planned/features/plan/DayPlanPage.tsx` and `DayPlanRow.tsx`; point `PlanDraftRow.tsx` and `ConflictRow.tsx` at `@product/features/plan/DayPlanRow`.
15. Move `nav.plan` and the `plan.*` keys of the page and the rows into `web/src/i18n/ru.ts` (the C2 and D keys stay planned); remove the C1 `DayPlan`, `DayPlanTask`, `PlanWarnings` types and `getDayPlan` from `planned/api/plan.ts` where the override can take them from `web/src/api/gen` (`draft` and `predictedTagIds` stay planned extensions).
16. Add the two `getDayPlan` requests; reduce `plannedDayPlan` to what frames 16 and 19 need.
17. Tests AC-7 to AC-10; fixtures, shots, compare; Verify; commit Part B.

Part C — «Добавить из пула»

18. Shots before.
19. Move `AddFromPoolDialog.tsx` into `web/src/features/plan/`; «Добавить» sends `planTasks {date: shown date, taskIds: checked}`, closes, clears the search and the checks, and applies the cache rule. Open it from both «Добавить из пула» Buttons of the page.
20. Move `plan.poolEmpty`, `plan.poolColumn`, `plan.add` into `ru.ts`; remove `PoolTask`, `listPoolTasks` and the pool data from the planned files; delete the planned module.
21. Add the `listPoolTasks` request.
22. Tests AC-12, AC-13; fixtures, shots, compare; Verify; commit Part C.

Part D — Day rules

23. Shots before.
24. Move `DayRulesDialog.tsx` (with `periodRangeText`, `ruleDetails`, `RuleRow`, `DayRuleEditor`) into `web/src/features/plan/`; open it from «Правила дней». Point the planned `CycleSection.tsx` at `@product/features/plan/DayRulesDialog`; delete the planned module.
25. «Время на задачи в день»: parse with `parseDuration` on blur and Enter; 1–1440 min saves `updateSettings {dayCapacityMinutes}`; anything else shows `time.durationError` and saves nothing; an unchanged value sends nothing.
26. The editor: «Тег» with `TagsInput` `maxTags={1}`; Enter on a name that matches no Tag (ignoring case) creates it with `createTag {name}` and selects it (12.1 #19; `name_taken` → field error as in the Settings Tag dialog). «Своё время на задачи»: empty = none; else `parseDuration`, 0–1440 (0 accepted), else `time.durationError`. «Создать» sends `createDayRule`; «Сохранить» sends `updateDayRule` with the changed fields only (A-7; `null` clears `startDate`, `endDate`, `capacityMinutes`). A 400 maps to the field errors of the form; on success the editor closes.
27. The trash confirm sends `deleteDayRule`.
28. In `web/src/features/settings/tagUse.ts` (071) `tagUseParts`, add the Day rule part from `dayRuleCount` (plural `settings.tags.deleteDayRules`, a part with 0 dropped, joined as the task part is); an unused Tag is still deleted at once only when `taskCount` and `dayRuleCount` are both 0. Delete the planned `web/mockups/planned/src/features/settings/tagUse.ts` that 071 created for this part (it holds only the phase C1 part), unless a later phase part is in it.
29. Move the remaining phase C1 keys into `ru.ts`; remove `DayRule`, `IsoWeekday`, `PlannedSettings`, the Day rule calls and `dayCapacitySetting`, `plannedDayRules` from the planned files; remove `C1` from every frame `phases` list; check that no planned file says "phase C1" any more except as history in a comment of a C2 or D insert.
30. Add the `listDayRules` request; tests AC-15 to AC-19; fixtures, shots, compare; Verify; write the Report; commit Part D; status `review`.

## Acceptance criteria

Shots (each Part):

- AC-1 (Part A), AC-6 (Part B), AC-11 (Part C), AC-14 (Part D): the PNG set of `mockups:shots` is the same before and after the Part. Every variant of a frame that lists phase `C1` and that the Part touches is byte-identical: A: 20 D/L D/D, 21 D/L M/L M/D, 28 D/L, 29 D/L M/L, 36 D/L, 46 D/L, 50 D/L D/D M/L M/D; B: 14 D/L D/D M/L M/D, 15 D/L, 16 D/L, 19 D/L and every frame with the sidebar; C: 17 D/L; D: 18 D/L, 83 D/L. A differing PNG is allowed only on a frame that does not list `C1`, only because a re-recorded answer now carries seed data of a phase whose server task is on the branch base (brief §13: the seed data shows once its phase is built; for example the Pool icon on «Сделать» of frame 23), and the Report lists each such PNG with the field that causes it. Oracle: the frames approved by the Owner at `7b98376` and `08281fa` (ADR 0008: screenshots of both commits, taken by the same command); the reviewer for the listed differences.

Part A:

- AC-2: on «Дом» the Column «Сделать» and on «Работа» the Column «Бэклог» show the `inbox` icon with the tooltip «Задачи из этой колонки предлагаются для плана», also in the mobile tab «Сделать 4»; no other Column shows it. Oracle: seed.md "Pool columns (phase C1)", P-3. Proof: `Column.test.tsx`, `MobileBoard.test.tsx` (typed literals transcribed from seed.md); the shots of 20 and 21 show the recorded Boards.
- AC-3: the ⋯ of «Сделать» on «Дом» shows «Финальная колонка» disabled and «Пул для плана» checked; the ⋯ of «Готово» shows «Пул для плана» disabled; checking «Пул для плана» on «В работе» sends `updateColumn {isPool: true}` and nothing else. Oracle: P-3, brief 9.2, seed.md "Column ⋯ menus"; the server answer is the oracle of the flag move. Proof: `Column.test.tsx` (or the existing Column menu test file).
- AC-4: «В план…» on every Card (also a Completed one) opens a Modal titled «План» with the presets «Сегодня», «Завтра», «Понедельник», «Убрать» and the days before 14 Oct disabled; «Сегодня» sends `updateTask {version, planDate: "2026-10-14"}`, «Понедельник» `"2026-10-19"`, «Убрать» `planDate: null`, and the Modal closes. Oracle: P-24 (other ways to plan), brief 8.6, 12.1 #26. Proof: `CardMenu.test.tsx`, `PlanPicker.test.tsx`.
- AC-5: the Task modal row «План» reads «Не запланирована» on «Написать ТЗ на лендинг» and «Сегодня» on «Починить кран на кухне» (Plan date D+0); a pick saves through the autosave with the modal `version`; an Archived Task shows the row read-only like «Срок». Oracle: P-24, brief 8.1, 8.6, seed.md "Tasks (phases B, C1, P)". Proof: `TaskModal.test.tsx`.

Part B:

- AC-7: the sidebar shows «План» (calendar-days) right after «Сроки», without a Badge, and it is active on `/plan`; the mobile Drawer shows it too. Oracle: P-19, brief 6.1. Proof: `AppLayout.test.tsx`.
- AC-8: `/plan` on the recorded seed shows «Сегодня», the date Tag «работа», «3 ч 30 мин из 4 ч»; «Не сделано раньше (1)» with «Записаться к стоматологу», «Вчера», «На сегодня», «Убрать из плана»; «План (4)» in the order «Подготовить отчёт за квартал» («Запас 3 д», «2 ч 30 мин»), «Починить кран на кухне» («Запас 0 д», «30 мин»), «Выбрать плитку для ванной» («Запас 3 д», «без оценки»), «Заменить лампочку в коридоре» (dimmed, no Slack, no remaining work); no warning line. Oracle: seed.md "Today's Day plan", "Slack", brief 10.7 Day plan data. Proof: `DayPlanPage.test.tsx` with a typed `DayPlan` literal transcribed from seed.md; the shots of 14 show the recorded answer of the server.
- AC-9: «›» shows «Завтра», «работа», «0 мин из 4 ч», the empty state «На этот день задач нет» with «Добавить из пула»; «‹» once from today shows «Вчера» with «Записаться к стоматологу» in «План (1)», no «Не сделано раньше», and «Добавить из пула» disabled. Oracle: seed.md "Other Day plans", P-24, brief 10.7. Proof: `DayPlanPage.test.tsx`.
- AC-10: «На сегодня» sends `planTasks {date: "2026-10-14", taskIds: [<Записаться к стоматологу>]}`; «Убрать из плана» sends `updateTask {version, planDate: null}`; both refetch the Day plan; a row click opens the Task modal of its Task; a warning line joins the P-24 texts with « · » in the order of `warningText`, and an over-capacity date shows the capacity text in `--mj-overdue` with the overrun bar section. Oracle: P-24, brief 10.7; the reviewer for the warning and overrun cases (no seed frame). Proof: `DayPlanPage.test.tsx` (the warning and overrun cases with a typed `DayPlan` literal).

Part C:

- AC-12: «Добавить из пула» lists in this order «Оплатить коммунальные услуги», «Купить продукты на неделю», «Разобрать балкон», «Разобрать входящую почту…», «Настроить резервное копирование ноутбука», each with «Проект · Колонка»; «Добавить» is disabled until a row is checked; the search «балк» leaves «Разобрать балкон»; the search ignores case and reads «ё» as «е» (a typed `PoolTask` literal); a search without a match shows «Ничего не найдено». Oracle: seed.md "Pool columns (phase C1)", brief 9.16, P-12. Proof: `AddFromPoolDialog.test.tsx`.
- AC-13: with «Разобрать балкон» and «Настроить резервное копирование ноутбука» checked on «Завтра», «Добавить» sends `planTasks {date: "2026-10-15", taskIds: [both]}` once and closes the dialog; an empty pool shows «В пулах нет задач». Oracle: P-24, brief 9.16. Proof: `AddFromPoolDialog.test.tsx`.

Part D:

- AC-15: «Правила дней» shows «Время на задачи в день» «4 ч» and the rules «работа» «Пн, Вт, Ср, Чт, Пт», «выходной» «Сб, Вс · 2 ч», «дача» «16–18 окт.» in creation order; the pencil of «выходной» opens «Правило дня» with the pill «выходной», «Сб» and «Вс» checked, no dates and «2 ч». Oracle: seed.md "Day rules (phase C1)", brief 9.17, 9.18. Proof: `DayRulesDialog.test.tsx`.
- AC-16: «Время на задачи в день» «3 ч» + blur sends `updateSettings {dayCapacityMinutes: 180}`; «25 ч», «0» and «abc» show «Введите время, например 1ч 30м» and send nothing. Oracle: P-24 (1 мин – 24 ч), brief 9.17. Proof: `DayRulesDialog.test.tsx`.
- AC-17: a new rule with the Tag «дом», «Сб» and «Своё время на задачи» «0» sends `createDayRule {tagId, weekdays: [6], capacityMinutes: 0}`; «Создать» is disabled while no weekday and no «Начало» is set; «Конец» is disabled until «Начало» is set; Enter on the new name «отпуск» in «Тег» sends `createTag {name: "отпуск"}` and selects the Tag. Oracle: P-24, brief 9.18, 12.1 #19. Proof: `DayRulesDialog.test.tsx`.
- AC-18: editing «выходной» to «Сб» only sends `updateDayRule {weekdays: [6]}` and no other field; the trash and «Удалить» send `deleteDayRule`. Oracle: A-7 (PATCH sends the changed fields), brief 9.17. Proof: `DayRulesDialog.test.tsx`.
- AC-19: the trash of «работа» asks «Тег используется в 6 задачах и 1 правиле дня. Удалить?»; of «дача» «Тег используется в 1 задаче и 1 правиле дня. Удалить?»; a Tag with no Task and one Day rule asks «Тег используется в 1 правиле дня. Удалить?»; «спорт» (0 / 0) is deleted at once. Oracle: P-23 (phase C1 forms), seed.md "Tag use (phase B)". Proof: the Settings «Теги» test of 071, extended.
- AC-20: no file under `web/mockups/planned/` holds phase C1 code; `PlanPicker.tsx`, `DayPlanRow.tsx`, `AddFromPoolDialog.tsx`, `DayRulesDialog.tsx` and the overrides `Column.tsx`, `MobileBoard.tsx`, `CardMenu.tsx`, `PoolIcon.module.css` are gone from it; no frame entry lists `C1`; the planned dictionary holds no C1 key. Oracle: ADR 0008 (the web task moves and deletes the overrides of its phase). Proof: `git diff --stat main`, `grep -rn "C1" web/mockups/planned web/mockups/src/frames`.

## Verify

Each Part:

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` or `web/src/api/gen/` changed; `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report gives, per Part, the `sha256sum` comparison of AC-1, AC-6, AC-11, AC-14 (the number of equal PNGs and each differing PNG with its cause), and the moved and new line counts of each Part.
- Every string of the UI is in `web/src/i18n/ru.ts`; the planned dictionary keeps only keys of phases C2, E, P, T and D.

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments, but drop the "planned", "task 047" and "phase C1" wording in the product copy.
- The mockup page is a stub where the server acts. The product page calls the real operations; its look stays the frame's look. A difference in a frame after a Part means the move changed the UI: fix the move, do not accept the difference.
- Recordings run at the seed `now` (Wednesday 2026-10-14), so the brief 10.7 values hold in the mockups. A recorded value that differs from seed.md or 10.7 is a server or seed defect: stop and ask (AGENTS.md, Ambiguity: two documents disagree).
- Read planned fields as optional: `column.isPool === true`, `card.planDate ?? null`, `tag.dayRuleCount ?? 0`, `settings.dayCapacityMinutes` may be absent in a typed test literal.
- The product page never calls `listPlanConflicts` or `buildPlanDraft`: those endpoints come with 058 and 062, which may be absent from the branch base.
- `getDayPlan` gets `date` explicitly, also for today, so the cache key and the recording are the same for the first render and after «‹» «›».
- Tests use the fake clock and the Owner zone of the existing tests (Europe/Moscow, the seed `now`); never `Date.now()` in an assertion. Build every answer as a typed literal of `web/src/api/gen` types, transcribed from seed.md: a product test never imports from `web/mockups/` (ADR 0008); the recordings are checked through the shots.
- `Modal.Stack` is not used for 9.18 (brief 9.18, README §3 22): keep the second Modal one layer up.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

- Part A (`feat(web): Pool columns and planning from the Board and the Task modal`):
  - The Pool icon with its tooltip in the Column header (`Column.tsx`, class `poolIcon` in `board.module.css`) and in the mobile tab (`MobileBoard.tsx`).
  - In the Column ⋯ menu (`ColumnMenu.tsx`): «Пул для плана» (`updateColumn {isPool}`), and «Финальная колонка» disabled on a Pool column.
  - «В план…» in the Card ⋯ menu with `PlanPickerModal` (`CardMenu.tsx`).
  - `web/src/features/plan/PlanPicker.tsx` (`planPresets`, `PlanPicker`, `PlanPickerModal`).
  - The Task modal row «План» (`PlanRow` in `TaskProperties.tsx`), saved through the autosave.
  - `planCache.ts` (`invalidatePlanQueries`).
  - Deleted: the overrides `Column.tsx`, `MobileBoard.tsx`, `CardMenu.tsx`, `PoolIcon.module.css` and the planned `PlanPicker.tsx`. Reduced: `ColumnMenu.tsx` to the product module plus phase E, `TaskProperties.tsx` to the product module plus phase P.
- Part B (`feat(web): the Day plan page`):
  - «План» in the sidebar after «Сроки», and the route `plan` after the index route.
  - `DayPlanPage.tsx`: the toolbar, the day header, «Не сделано раньше (N)», «План (N)» and the empty state. «На сегодня» sends `planTasks`; «Убрать из плана» sends `updateTask {version, planDate: null}`.
  - `DayPlanRow.tsx`: the rows and the shared cells.
  - The new override `web/mockups/planned/src/features/plan/DayPlanPage.tsx`: the product page plus the C2 parts («Предложить план», `PlanDraftGroup`, the draft in `empty`) and the D parts (the Conflicts block, the predicted Tags).
  - `PlanDraftRow.tsx` and `ConflictRow.tsx` import the cells from `@product/features/plan/DayPlanRow`; `ConflictRow` uses the generated `useGetDayPlan({date})`.
  - The planned C1 `DayPlan`, `DayPlanTask`, `PlanWarnings` and `getDayPlan` are removed. The frame 19 data is now `cycleDayPlan`: it is built on the recorded Day plan and applies only under phase `D`.
- Part C (`feat(web): add Tasks from the Pool columns to a Day plan`):
  - `AddFromPoolDialog.tsx` moved into the product. «Добавить» sends `planTasks {date: shown date, taskIds}`, closes the dialog, clears it and applies the cache rule.
  - Both «Добавить из пула» Buttons open the dialog.
  - The planned `PoolTask`, `listPoolTasks`, `planTasks` and `plannedPool` are removed.
- Part D (`feat(web): Day rules and the Day capacity`): `DayRulesDialog.tsx` moved into the product, with these writes:
  - «Время на задачи в день»: on blur or Enter, a value from 1 to 1440 sends `updateSettings {dayCapacityMinutes}`. Any other value shows `time.durationError`. An unchanged value sends nothing.
  - The editor: `TagsInput maxTags={1}`, where Enter on a new name sends `createTag`; the own capacity is 0–1440 or empty; a new rule sends `createDayRule`; an edit sends `updateDayRule` with the changed fields only; a 400 shows the field errors.
  - The trash confirm sends `deleteDayRule`.
  - `tagUse.ts` adds the Day rule part (`settings.tags.deleteDayRules`).
  - Deleted: the planned `DayRulesDialog.tsx` and `src/features/settings/tagUse.ts`. `CycleSection.tsx` imports `periodRangeText` from the product, and `IsoWeekday` comes from `web/src/api/gen`.
  - Removed from the planned code: `DayRule`, `IsoWeekday`, `PlannedSettings`, the Day rule calls, `dayCapacitySetting` and `plannedDayRules`. No frame `phases` list holds `C1` any more.
- Recordings, made only with `go tool task mockups:fixtures`: `GET /api/v1/plan?date=2026-10-14|15|16`, `GET /api/v1/plan/pool`, `GET /api/v1/day-rules`. Each recorded value matches seed.md:
  - Today's Day plan: 3 ч 30 мин of 4 ч, the Tag «работа».
  - The pool: the order of "Pool columns (phase C1)".
  - The Day rules: «работа» Пн–Пт; «выходной» Сб, Вс with 2 ч; «дача» 16–18 Oct.

### Decisions

- Every save of the Task modal autosave also refetches every Day plan and the pool: `useTaskAutosave.invalidateTask` calls `invalidatePlanQueries`. A change of the Plan date, Estimate, Tags or Deadline in the modal changes the Day plan.
- A Plan date write from the page or from «Добавить» also refetches the Agenda. This is the conservative choice: the Agenda shows Tasks of the same Board.
- In Part B, «Правила дней» and «Добавить из пула» had no-op handlers (step 13). Parts C and D connected the dialogs.
- I added one recording that the table does not list: `GET /api/v1/plan?date=2026-10-16`. In frame 19, `ConflictRow` reads the Day plan of the date of each Conflict (2026-10-15 and 2026-10-16) for its warning line.
- The planned fixture API now answers `listPlanConflicts` on every frame, with `[]` when the frame does not list `D`. The planned page asks for the Conflicts on every frame, and frames 15, 17 and 18 no longer list a phase.
- «Добавить» closes the dialog at once and runs `planTasks` in the background, as the approved override does. An error shows the red notification. The cache rule refetches every Day plan, the pool, every checked Task and the Board of each Project of those Tasks.
- The P-12 search reads the letter yo as ye. The two letters are `String.fromCodePoint` constants: `check:cyrillic` forbids Cyrillic letters in `web/src`, and Biome turns `\u` escapes back into the letters.
- The Day rule editor:
  - A typed name that matches an existing Tag (case ignored) selects that Tag.
  - A `createTag` 409 `name_taken` shows `settings.tags.nameTaken` on «Тег», as the Settings Tag dialog does. A field code on `name` shows its field message. Any other error shows the red notification.
  - The own capacity is checked when you click «Создать» or «Сохранить».
  - «Сохранить» with no changed field closes the editor and sends no request (A-7).
  - A 400 maps `tagId`, `weekdays`, `startDate`, `endDate` and `capacityMinutes` to their fields. Any other error shows the red notification.
- The Day capacity field remounts by `key` when the setting changes, so after a save it shows the formatted server value.
- Frames whose only phase was `C1` (15, 17, 18, 20, 29, 36, 46) lose their `phases` entry. Their comments now say "task 047, built by 072", like the existing "built by 069/070" notes.
- Comments keep the seed.md section titles that contain "C1" ("Tasks (phases B, C1, P)", "Slack (phase C1)", "Pool columns (phase C1)"). They name seed.md sections; they are not phase C1 code.
- For Parts B, C and D, the before-shots are the after-shots of the previous Part. Nothing changed between the two.

### Deviations

- Hand-written files outside the Files table:
  - Part A: `web/src/features/plan/planCache.ts`, `web/src/features/task/useTaskAutosave.ts`, and `web/mockups/planned/src/features/board/Card.tsx` (its relative import of the deleted `CardMenu` override).
  - Part D, one-line edits that step 29 and AC-20 require: `planned/api/recurrence.ts` and `planned/features/task/RecurrencePicker.tsx` (`IsoWeekday` from the generated model). Comment-only edits: `planned/data/tags.ts` and `mockups/src/frames/types.ts`.
  - Tests: `web/src/features/settings/TagsSection.test.tsx`, the Settings «Теги» test of 071 (AC-19).
- No Part commit has more than 1 000 production lines.

Line counts. Counted: hand-written production code under `web/src`. "Moved" is text copied from the approved override; "new" is code written in this task.

| Part | moved | new | tests | mockups (net) |
|---|---|---|---|---|
| A | ≈ 200 (PlanPicker 97, PlanRow ≈ 50, icons, menu items, keys) | ≈ 55 (`planCache`, `changePool` error and cache, autosave hook, adaptations) | +345 | −872 |
| B | ≈ 730 (DayPlanPage ≈ 320, DayPlanRow 374, sidebar, route, keys) | ≈ 50 (`usePlanWrite`, wiring) | +547 | −52 |
| C | ≈ 175 (dialog, keys) | ≈ 50 (`add` with the cache rule and error, normalizer) | +304 | −28 |
| D | ≈ 385 (DayRulesDialog ≈ 360, tagUse part, keys) | ≈ 260 (`CapacityField`, editor writes and errors, delete, cache) | +486 | −545 |

### Shots (AC-1, AC-6, AC-11, AC-14)

`go tool task mockups:shots` ran before and after each Part. The copies are in `docs/tasks/072-screens/part-X/{before,after}/`, and the `sha256sum` lists are in `docs/tasks/072-screens/{a,b,c,d}-{before,after}.sha`. Each run gave 84 PNGs, always with the same names.

| Part | equal | differing (D light) |
|---|---|---|
| A | 76 | 30, 31, 32, 40, 41, 56, 57, 58 |
| B | 77 | 30, 31, 32, 41, 56, 57, 81 |
| C | 77 | 31, 41, 45, 48, 55, 56, 57 |
| D | 76 | 30, 32, 40, 45, 55, 56, 58, 81 |

- In all four Parts, every variant of every frame that listed `C1` is byte-identical: 14 ×4, 15, 16, 17, 18, 19, 20 ×2, 21 ×3, 28, 29 ×3, 36, 46, 50 ×4. Frame 83 is byte-identical too (24 PNGs in total, one hash list).
- No differing PNG belongs to a frame that lists `C1`, and no difference comes from a re-recorded answer.
  - Most of them differ only inside a Modal or its overlay. The largest channel delta is 38, on the overlay of frame 56.
  - Frame 81 differs only in the phase of the «Ожидание подключения…» spinner, a 20 × 20 px box.
  - Cause: animated overlays do not render the same way twice. After Part A, a second run of the same code (`a-after2.sha`) differed from the first run on 30, 45, 57, 58 and 94.

### Acceptance criteria and oracles

- AC-1, AC-6, AC-11, AC-14:
  - Oracle: the frames that the Owner approved at `7b98376` and `08281fa`. For the listed differences on non-C1 frames: the Owner, with the repeat-run evidence.
  - Proof: the sha256 tables above. Every C1 frame is equal.
- AC-2:
  - Oracle: seed.md "Pool columns (phase C1)", P-3.
  - Proof: `Column.test.tsx`, `MobileBoard.test.tsx`; shots `part-A/after/20-*` and `21-*`, equal to before.
- AC-3:
  - Oracle: P-3, brief 9.2, seed.md "Column ⋯ menus". The body `{isPool: true}` is the generated `ColumnPatch` of `api/openapi.yaml`.
  - Proof: `Column.test.tsx`; shots `28-*`, `36-*`.
- AC-4:
  - Oracle: P-24, brief 8.6, `TaskPatch.planDate` of `api/openapi.yaml`.
  - Proof: `CardMenu.test.tsx`, `PlanPicker.test.tsx`; shot `29-*`.
- AC-5:
  - Oracle: seed.md "Tasks (phases B, C1, P)", brief 8.1, 8.6.
  - Proof: `TaskModal.test.tsx`; shots `46-*`, `50-*`.
- AC-7:
  - Oracle: P-19, brief 6.1, frame 14 (with the sidebar) approved at `7b98376`.
  - Proof: `AppLayout.test.tsx`; shots `14-plan-today *`.
- AC-8:
  - Oracle: seed.md "Today's Day plan (phase C1)" and "Slack". The recorded server answer `get_plan__date-2026-10-14.json` matches them.
  - Proof: `DayPlanPage.test.tsx`; shot `14-plan-today D light.png`, equal to the approved frame.
- AC-9:
  - Oracle: seed.md "Other Day plans (phase C1)", P-24.
  - Proof: `DayPlanPage.test.tsx`; shot `15-plan-empty D light.png`.
- AC-10:
  - Oracle: the request bodies are the generated `PlanTasksRequest` and `TaskPatch` of `api/openapi.yaml`. No seed frame shows the warning texts, their order or the overrun bar: for those, P-24, brief 10.7 and the Owner.
  - Proof: `DayPlanPage.test.tsx`.
- AC-12:
  - Oracle: seed.md "Pool columns (phase C1)" (the recorded `get_plan_pool.json` lists the same five Tasks in the same order), brief 9.16, P-12.
  - Proof: `AddFromPoolDialog.test.tsx`; shot `17-plan-add-pool D light.png`.
- AC-13:
  - Oracle: `PlanTasksRequest` of `api/openapi.yaml`, P-24, brief 9.16.
  - Proof: `AddFromPoolDialog.test.tsx`, and «adds tasks from the pool from both buttons» in `DayPlanPage.test.tsx`.
- AC-15:
  - Oracle: seed.md "Day rules (phase C1)" (the recorded `get_day-rules.json` matches it), brief 9.17, 9.18.
  - Proof: `DayRulesDialog.test.tsx`; shot `18-plan-day-rules D light.png`.
- AC-16:
  - Oracle: `SettingsPatch.dayCapacityMinutes` of `api/openapi.yaml` (minimum 1, maximum 1440), P-24.
  - Proof: `DayRulesDialog.test.tsx`.
- AC-17:
  - Oracle: `DayRuleCreate` of `api/openapi.yaml` (`capacityMinutes` 0–1440), P-24, brief 9.18, 12.1 #19.
  - Proof: `DayRulesDialog.test.tsx`.
- AC-18:
  - Oracle: A-7 and `DayRulePatch` of `api/openapi.yaml`.
  - Proof: `DayRulesDialog.test.tsx`.
- AC-19:
  - Oracle: P-23, seed.md "Tag use (phase B)" (Tasks / Day rules).
  - Proof: `TagsSection.test.tsx`; shot `83-settings-tag-delete D light.png` («Тег используется в 6 задачах и 1 правиле дня. Удалить?»), equal to before.
- AC-20:
  - Oracle: ADR 0008.
  - Proof: `git diff --stat main -- web/mockups/planned` shows that the listed modules and overrides are deleted. `grep -rn "C1" web/mockups/planned web/mockups/src/frames` finds only seed.md section titles in comments and no `phases` entry. The planned dictionary holds only keys of phases C2, D, E, P and T.

### Verify

Each Part: `go tool task mockups:fixtures`, then `go tool task verify` (exit 0; after Part D: 71 test files, 454 tests), then `go tool task mockups:shots` (84 PNGs). No file changed under `api/`, `internal/` or `web/src/api/gen/`.

### Follow-ups

- 075 (C2) and 077 (D) move their parts out of `web/mockups/planned/src/features/plan/DayPlanPage.tsx`. The frame 19 data (`cycleDayPlan`) moves with 077.
- The shots of overlay frames (30–32, 40, 41, 45, 48, 55–58, 81, 94) are not byte-stable between runs. If the shot script waited for the end of the overlay transition (or used reduced motion), the comparison would be exact.
