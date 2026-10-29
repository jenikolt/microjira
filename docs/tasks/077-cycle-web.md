# 077 — Cycle and Conflicts in the web app

## Context

P-29 (phase D) adds the **Cycle** and **Conflicts** (ADR 0007). The server is done by 061 and 062:

- 061: `getCycle`, `updateCycle`, `deleteCycleData`, `createCyclePeriod`, `updateCyclePeriod`, `deleteCyclePeriod` (blocks D/1…D/6), `Tag.usedByCycle` (D/5). Its Out of scope leaves to this task the Settings section «Цикл», the period list, the mapping selects, the confirm of «Удалить все данные цикла», the part «настройках цикла» of the Tag delete text, and the «≈» mark.
- 062: `DayPlan.predictedTagIds` (D/7), `listPlanConflicts` and the schema `PlanConflict` (D/10, D/11). An `updateTask` that changes `planDate` or `tagIds` ends the Task's Conflict (D/12). A completion ends it too, so «Отменить» (`moveTask` into the cancellation column) also ends it. 062 Out of scope gives this task the block «Конфликты (N)» and its actions:
  - «Перенести на 23 окт.» = `updateTask {planDate: suggestedDate}`;
  - «Вернуть в пул» = `updateTask {planDate: null}`;
  - «Отменить» = `moveTask {columnId: cancelColumnId, placement: end}`.

  The task also gets the «≈» mark.

Task 050 drew phase D in the mockup app (ADR 0008). The Owner approved it on 2026-10-26 at `c570b1e`:

- `web/mockups/planned/features/settings/CycleSection.tsx`: the section «Цикл» of brief 10.5 with the confirm 9.21. The Settings page override renders it after «Архив». The sheet `web/mockups/src/frames/CycleSheet.tsx` is frame 85.
- `web/mockups/planned/features/plan/ConflictRow.tsx`: one Conflict row. The Plan page override adds:
  - the Conflicts group bar, the first block on every date while a Conflict exists (brief 10.7, 12.1 #23);
  - the predicted Tags «≈ нет сил» in the day header.

  In the mockup the row actions are stand-ins:
  - «Перенести на …» calls `planTasks`;
  - «Вернуть в пул» and «Отменить» do nothing.

  This task wires all three to the 062 operations.
- `web/mockups/planned/api/cycle.ts` and the phase D part of `web/mockups/planned/api/plan.ts`: planned types and requests. `web/mockups/src/api/gen` replaces them.
- `web/mockups/planned/data/cycle.ts`: `seedCycle` and `designCycle`. `web/mockups/planned/data/plan.ts` holds the frame 19 Day plans and `plannedConflicts`. `web/mockups/planned/data/index.ts` serves them through the fixture API, gated by the frame's `phases` (README §3 28).
- The phase D keys `plan.predictedTag`, `plan.conflicts`, `plan.moveTo`, `plan.toPool`, `plan.cancelTask` and `settings.cycle.*` in the planned dictionary.

Facts that shape the work:

- The seed has no Cycle data (P-22, P-29). Frames 19 and 85 are design-only (brief §13), so they keep their design data as frame overrides. No Instance records them.
- `PlanConflict` has no warnings. A Conflict row reads its warning line from `getDayPlan` of its Plan date (README §3 29, kept by the Owner on 2026-10-26). If 062 added `warnings` to `PlanConflict` in the end, use that field instead and record the change under Decisions.
- The Tag delete text gains its last part «настройках цикла» (P-23, approved Q37, brief 12.2). No frame shows it: frame 83 deletes «работа», which no Cycle mapping uses.
- The approval line of brief 12.2 (task 050) approved the title of 9.21. Its text was approved on 2026-10-23. No frame shows it.

This is the last web task of phases A–D. When it is done, no planned override, planned type, planned string or planned data is left under `web/mockups/planned/`. The contract close (078) follows it.

## Goal

The Owner records the Cycle, maps it to Tags and deletes its data in Settings, sees the predicted Tags on the Day plan, and resolves Conflicts from the Plan page, in the product app.

## Dependencies

- 062 is `done` (or its branch `task/062-cycle-conflicts` exists). Through 062 the generated client has every operation and field of blocks D/1…D/12.
- 076 is `done` or in `review` on its branch: the web chain of phases A–D (069–076) has moved every other phase. 050 is `done` (the approved frames 19, 80, 85).
- Assumed facts (verify each one; the earlier web tasks may have used other names):
  - 072 moved the Plan page into `web/src/features/plan/`: `DayPlanPage.tsx`, `DayPlanRow.tsx` (the shared cells and `warningText`), and `DayRulesDialog.tsx` with `periodRangeText`. The phase D part of the page stayed in a planned override `web/mockups/planned/src/features/plan/DayPlanPage.tsx`, or in the planned module `web/mockups/planned/features/plan/DayPlanPage.tsx`. If `periodRangeText` is still planned, move it in Part A.
  - 071 and 072 moved the Settings section «Теги» into the product. Its delete question joins the count parts with `settings.tags.partsComma` and `settings.tags.partsAnd`, and drops a part with 0.
  - 070 placed the section «Архив» in `web/src/features/settings/SettingsPage.tsx`. The planned `SettingsPage.tsx` override still adds `CycleSection` after it.
  - The generated hooks follow the orval names: `useGetCycle`, `updateCycle`, `deleteCycleData`, `createCyclePeriod`, `updateCyclePeriod`, `deleteCyclePeriod`, `useListPlanConflicts`, `getGetCycleQueryKey`, `getListPlanConflictsQueryKey`, under `web/src/api/gen/endpoints/cycle/` and `…/plan/`.
  - `web/mockups/src/fixtures/api.ts` imports `plannedAnswer` and `plannedBody` from `web/mockups/planned/data/index.ts`. `web/mockups/src/frame/main.tsx` passes `phases` to `installFixtureApi`. The gallery filters by `FrameDef.phases` (`web/mockups/src/gallery/Gallery.tsx`).
  - Recorded instances have setup steps with JSON bodies (`requests.json`). The recorder resolves `{project:…}`, `{column:…}`, `{task:…}` and `{attachment:…}` only in a path or query (`internal/httpapi/mockfixtures_test.go`), never a Tag id in a body.
- Before the first edit, run `find web/mockups/planned -type f`. List in the Report what the earlier web tasks left, and move or delete every file in the Part that owns it.

## In scope

- Part A — Settings:
  - the section «Цикл» of brief 10.5 in `web/src/features/settings/`, after «Архив»;
  - the confirm 9.21;
  - the part «настройках цикла» of the Tag delete text (`usedByCycle`; a Tag used only by the Cycle asks too);
  - the phase D Settings keys in `web/src/i18n/ru.ts`;
  - sheet 85 renders the product section;
  - recordings of `getCycle` for every Instance whose frames render the Settings page.
- Part B — Plan page and the closing cleanup:
  - the block «Конфликты (N)» with `ConflictRow` and its three actions on the 062 operations;
  - the «≈» predicted Tags in the day header;
  - the phase D Plan keys in `ru.ts`;
  - recordings of `listPlanConflicts` for every `/plan` frame Instance;
  - the frame 19 design data as frame overrides;
  - the removal of every remaining file under `web/mockups/planned/` and of the planned-data hook of the fixture API.
- Tests of the section, the Tag delete text, the Conflict actions and the day header.

## Out of scope

- Listing `predictedTagIds`, `usedByCycle` and the other "Always sent" fields in `required`, and dropping the `?? []` / `?? null` fallbacks: 078.
- `warnings` on `PlanConflict` (README §3 29): a contract change, not a web change. Propose it as a follow-up only.
- Telegram, the Digest line, Cycle prediction rules: server, done by 061 and 062.
- A recorded Instance for frames 19 or 85. A Cycle mapping in a setup body needs a Tag id, and the recorder in `internal/` resolves no `{tag:…}` placeholder. Name it as a follow-up.
- Removing the planned-override mechanism itself: the resolver in `web/vite.mockups.config.ts`, `web/mockups/src/planned.test.ts`, the `.gitignore` line, README «Макеты». A later phase reuses it (ADR 0008).
- Any change under `api/`, `internal/`, `web/src/api/gen/`.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `web/src/features/settings/CycleSection.tsx` | create | A | the section «Цикл», the confirm 9.21 (moved from the planned module) |
| `web/src/features/settings/CycleSection.test.tsx` | create | A | AC-2, AC-3 |
| `web/src/features/settings/SettingsPage.tsx` | modify | A | `CycleSection` after «Архив» |
| `web/src/features/settings/tagUse.ts` (071, 072: `tagUseParts`, `tagUseText`) and its test | modify | A | the part «настройках цикла» |
| its test | modify | A | AC-4 |
| `web/src/i18n/ru.ts` | modify | A, B | `settings.cycle.*`, `settings.tags` cycle part (A); `plan.*` phase D keys (B) |
| `web/mockups/src/frames/CycleSheet.tsx` | modify | A | imports the product `CycleSection` |
| `web/mockups/src/frames/settings.ts` | modify | A | frame 85 override from the frames design data, not from `planned/` |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | A, B | `GET /api/v1/cycle` (A), `GET /api/v1/plan/conflicts` (B) for the Instances whose frames send them |
| `web/src/features/plan/ConflictRow.tsx` | create | B | one Conflict row (moved) |
| `web/src/features/plan/DayPlanPage.tsx` | modify | B | the Conflicts block and its actions; «≈» Tags in the day header |
| `web/src/features/plan/DayPlanPage.test.tsx` (or the Plan page test of 072) | modify | B | AC-6, AC-7 |
| `web/mockups/src/frames/designData.ts` | create | A, B | the design-only answers of frames 85 (A) and 19 (B), moved from `planned/data/` |
| `web/mockups/src/frames/plan.ts` | modify | B | frame 19 serves its design data through `overrides` |
| `web/mockups/src/frames/types.ts`, `web/mockups/src/fixtures/api.ts`, `web/mockups/src/frame/main.tsx` | modify | B | the planned-data hook removed; an override body computed from the instance ids if one is needed (Notes) |
| `web/mockups/planned/**` | delete | A, B | every remaining file: the phase D modules, `api/cycle.ts`, `api/plan.ts`, `data/*`, the `SettingsPage` and Plan page overrides, `src/i18n/ru.ts`, `src/i18n/t.ts` |
| `docs/design/README.md` | modify | B | §3 28 and 29: where the phase D data comes from now |

Generated (do not edit): `web/mockups/fixtures/recorded/**` (by `go tool task mockups:fixtures`).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Settings «Цикл» | 1–9 | AC-1–AC-4 | ≈ 10 (≈ 500 lines, most of them moved) |
| B — Conflicts and the closing cleanup | 10–20 | AC-5–AC-9 | ≈ 12 (≈ 450 lines, plus deletions) |

Commits: `feat(web): the Cycle section in Settings [task-077 part A]`, `feat(web): Conflicts and predicted Tags on the Day plan [task-077 part B]`.

- After A: the Settings page has «Цикл» from the product; the planned Settings override, `CycleSection` and `api/cycle.ts` are gone; frames 80, 82, 83 and 85 look as before; verify is green.
- After B: the Plan page shows Conflicts and «≈» Tags from the product; `web/mockups/planned/` holds no file; the fixture API has no planned-data hook; frame 19 looks as before; verify is green; the Report is written.

## Steps

Part A — Settings «Цикл»

1. At the branch start, run `go tool task mockups:shots`. Copy `web/mockups/__screens__/*.png` into `docs/tasks/077-screens/part-A/before/`, which git ignores.
2. Add `GET /api/v1/cycle` to `requests.json` for every Instance whose frame renders the Settings page (`settings-linked`: 80, 82, 83). Run `go tool task mockups:fixtures`. Each recording must answer the seed state: off, `usualLengthDays` 28, `usualPeriodDays` 5, no mapping, no periods, `prediction` null (F-2; README §3 28). A different answer is a disagreement between documents: stop and ask (AGENTS.md, Ambiguity).
3. Move `CycleSection` from the planned module into `web/src/features/settings/CycleSection.tsx`, on the generated client. Keep its rules exactly as drawn:
   - the fields show only while the switch is on;
   - «Удалить все данные цикла» shows while `periods` is not empty or a mapping Tag is set, on or off (12.1 #28);
   - every field saves at once;
   - the date rows run newest first, as `periodRangeText`;
   - the `TagsInput` field has a min-width of 40 px (README §3 31);
   - a date row deletes without a confirm (README §3 32).
4. In `SettingsPage.tsx`, render `CycleSection` after «Архив» (P-18 order, brief 10.5). Delete the planned `SettingsPage.tsx` override, or shrink it if another phase still needs it (none expected).
5. In `tagUseParts` of `web/src/features/settings/tagUse.ts`, add the last part «настройках цикла» when `tag.usedByCycle` is true; read the field as `tag.usedByCycle ?? false` until 078. A Tag with `usedByCycle` asks even when `taskCount` and `dayRuleCount` are 0; only a Tag that no Task, no Day rule and no Cycle mapping uses is deleted at once (P-23).
6. Move the `settings.cycle.*` keys and the cycle part key into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
7. Move `designCycle` into `web/mockups/src/frames/designData.ts`. Frame 85 takes its `getCycle` override from there, and `CycleSheet.tsx` imports the product section. Delete `planned/api/cycle.ts` and `planned/data/cycle.ts`. `seedCycle` gives way to the recordings. If the planned-data hook still answers `getCycle` for a frame without a recording, remove that branch.
8. Write the tests of AC-2 to AC-4.
9. Run `go tool task mockups:shots`, copy into `part-A/after/`, compare (AC-1), and run Verify.

Part B — Conflicts and the closing cleanup

10. Snapshot `part-B/before/` as in step 1.
11. Add `GET /api/v1/plan/conflicts` to `requests.json` for every Instance with a `/plan` frame (`seed`: 14–18). Run `go tool task mockups:fixtures`. The seed has no Cycle, so each answer is `[]`, and the `getDayPlan` recordings carry `predictedTagIds` `[]`.
12. Move `ConflictRow` into `web/src/features/plan/ConflictRow.tsx`. It keeps reading its warning line from `getDayPlan` of the Conflict's Plan date (README §3 29).
13. In `DayPlanPage.tsx`, add the Conflicts block as drawn. It is the first block on every date while `listPlanConflicts` is not empty, with the orange group bar and triangle-alert 14. Wire the actions:
    - «Перенести на <date>»: `updateTask(taskId, {version, planDate: suggestedDate})`;
    - «Вернуть в пул»: `updateTask(taskId, {version, planDate: null})`;
    - «Отменить»: `moveTask(taskId, {columnId: cancelColumnId, placement: 'end'})`.

    After each action, invalidate `listPlanConflicts`, `getDayPlan` (every date), `getTask`, `getBoard` of the Project, the Agenda and `listProjects`. A failure shows the `errorMessage` notification, as the Card menu does. Then add the day header Tags: the date's own Tags (`dateTagIds` without `predictedTagIds`), then each predicted Tag as «≈ <tag>». Read `predictedTagIds ?? []` until 078.
14. Move the phase D `plan.*` keys into `ru.ts`. After this step no key is left in the planned dictionary, so delete `planned/src/i18n/ru.ts` and `planned/src/i18n/t.ts`. Each product file that imports `t` from the planned `t.ts` path now uses the product `t`.
15. Move the frame 19 design data (the Day plans of D+0…D+2 with the design-only Plan dates, the Tag «тяжёлое», «нет сил» predicted on 14–17 Oct and `plannedConflicts`) into `web/mockups/src/frames/designData.ts`. Frame 19 serves it through `overrides`: one `getDayPlan` override per `date` query, and one `listPlanConflicts` override.
16. Remove the planned-data hook: the `plannedBody` and `plannedAnswer` calls and their import from `web/mockups/src/fixtures/api.ts`, and the `phases` option of `installFixtureApi` with its pass-through in `frame/main.tsx`. Keep `FrameDef.phases` and every registry `phases` list: they drive the gallery filter and record which phase changed a frame. Delete every file left under `web/mockups/planned/`.
17. Check that `grep -rn "planned/" web/mockups/src web/src` finds no import. The only hits allowed are the comments of the mechanism and `planned.test.ts`, which must stay green with no override file. Check that `go tool task mockups` logs no `[mockups]` warning: every request of every frame has a recording or an override.
18. In `docs/design/README.md` §3, append one sentence each to entries 28 and 29 saying where the data comes from now, with `(task 077)`:
    - 28: the recordings for the seed Cycle and the frames design data for 19 and 85;
    - 29: the product row.
19. Write the tests of AC-6 and AC-7.
20. Run `go tool task mockups:shots`, copy into `part-B/after/`, compare (AC-5), run Verify, and write the Report.

## Acceptance criteria

- AC-1 (Part A): `before/` and `after/` of Part A hold the same PNG names.
  - 80 D/L, D/D, M/L, M/D, 82 D/L, 83 D/L and 85 D/L are byte-identical (`sha256sum`).
  - The Report lists every other differing PNG with the recorded field that causes it. None is expected: no Card or page outside Settings reads the Cycle.
  - Oracle: the frames that the Owner approved at `c570b1e`; ADR 0008 (screenshots of both commits, taken by the same command).
- AC-2 (Part A): with the seed state (off, no data), the section shows only the switch «Учитывать цикл» and no «Удалить все данные цикла». Switching it on sends `updateCycle {enabled: true}` and shows «Обычная длина цикла» 28 and «Обычная длительность» 5. With the frame 85 data, the date rows read «16–19 сент.», «19–22 авг.», «22–25 июля», newest first. Oracle: brief 10.5, 12.1 #28, P-29, F-2; README §3 30. Proof: `CycleSection.test.tsx`.
- AC-3 (Part A): «Удалить все данные цикла» opens a confirm of size sm. Its title is «Удалить все данные цикла?», its text is that of 9.21, and its buttons are «Отмена» and «Удалить» (red). Only «Удалить» sends `deleteCycleData`. The button shows while a period or a mapping Tag exists, with the switch on or off. Oracle: brief 9.21, 12.1 #28, P-29. Proof: `CycleSection.test.tsx`.
- AC-4 (Part A): the Tag delete question reads:
  - «Тег используется в 6 задачах, 1 правиле дня и настройках цикла. Удалить?» for `taskCount` 6, `dayRuleCount` 1, `usedByCycle` true;
  - «Тег используется в настройках цикла. Удалить?» for 0, 0, true;
  - «Тег используется в 6 задачах и 1 правиле дня. Удалить?» for 6, 1, false (frame 83 unchanged).

  A Tag with 0, 0, false is deleted with no dialog. Oracle: P-23 (phase D). Proof: the Tag section test.
- AC-5 (Part B): `before/` and `after/` of Part B hold the same PNG names.
  - 19 D/L, 14 (all variants), 15, 16, 17 and 18 are byte-identical.
  - The Report lists every other differing PNG with its cause (none expected).
  - Oracle: the Owner's approval of 19 at `c570b1e` and of 14–18 at their commits; ADR 0008.
- AC-6 (Part B): with the frame 19 Conflicts, the block «Конфликты (2)» comes before «Не сделано раньше (1)». The «Разобрать входящую почту…» row shows «Завтра», «Несовместимо с тегом дня: нет сил», «Перенести на 19 окт.», «Вернуть в пул», «Отменить». The «Покрасить стены в спальне» row shows «16 окт.», «Перенести на 18 окт.», «Вернуть в пул» and no «Отменить» (`cancelColumnId` null). A Conflict with `suggestedDate` null shows no «Перенести на …».
  - «Перенести на 19 окт.» sends `updateTask` with `planDate` "2026-10-19" and the Conflict's `version`.
  - «Вернуть в пул» sends `updateTask` with `planDate` null.
  - «Отменить» sends `moveTask` with the `cancelColumnId` and `placement` "end".
  - After each, `listPlanConflicts` and the Day plan are fetched again.

  With no Conflict there is no block. Oracle: P-29, brief 10.7, 062 Out of scope (the operation of each action). Proof: the Plan page test.
- AC-7 (Part B): with `dateTagIds` [работа, нет сил] and `predictedTagIds` [нет сил], the day header shows «работа», then «≈ нет сил». With `predictedTagIds` missing or `[]`, it shows the date's Tags as before. Oracle: P-29 («The Day plan header marks predicted Tags «≈»»), brief 10.7. Proof: the Plan page test.
- AC-8 (Part B): `find web/mockups/planned -type f` prints nothing. `web/mockups/src/fixtures/api.ts` imports nothing from `planned/`. `go tool task mockups:shots` exits 0 with no `[mockups]` warning and writes 84 PNGs, one per brief §13 variant. Oracle: ADR 0008 (the web task deletes the overrides it moves); the 050 closing check (84 variants). Proof: the commands' output in the Report.
- AC-9 (both Parts): no file under `api/`, `internal/` or `web/src/api/gen/` changed. Oracle: contract rule 3 (`docs/spec/api-planned.md`). Proof: `git diff --stat main…`.

## Verify

Part A and Part B:

```
go tool task verify
go tool task mockups:shots
```

Part B also:

```
find web/mockups/planned -type f
grep -rn "planned/" web/mockups/src web/src --include=*.ts --include=*.tsx
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The Report gives, per Part, the PNG hash comparison of AC-1 and AC-5: the count of equal files and the list of differing files with their cause.
- No phase D string exists outside `web/src/i18n/ru.ts`.
- The Report lists the files that `find web/mockups/planned -type f` printed at the start of the task.

## Notes for the worker

- Move code, do not redraw it. The approved override is the reference. Keep its comments, but drop the "planned" and "task 050" wording in the product copy.
- Cycle data is private (ADR 0007). Tests and frames use only the frame 85 data of brief 10.5. Never log a Cycle date or a Cycle Tag.
- `RequestOverride.body` is static. Frame 19 needs the seed ids of Tasks, Projects and Columns. The planned data reads them through `PlanIds` from the instance at run time. If a static body cannot carry them, add one optional field to `RequestOverride` that builds the body from the instance ids (`types.ts`, `fixtures/api.ts`), and record it under Decisions. Do not hard-code ids that the recorder assigns.
- Part B removes the planned-data hook only. The override resolver stays: `vite.mockups.config.ts` already skips a missing file, and `planned.test.ts` finds no override in a missing directory. A later phase adds its planned data back the way task 046 did.
- The day header and the Conflict row reuse the product Tag chip and `warningText` of 072. Do not copy them.
- The mutation calls follow the existing product code, the Card ⋯ menu for example: `updateTask` with the `version` the Conflict carries. A 409 `version_conflict` shows the error notification and refetches; it never retries.
- A test uses the fake clock at the seed `now` and the Owner zone of the existing Plan page tests; never `Date.now()` in an assertion.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### Files under `web/mockups/planned/` at the task start

`find web/mockups/planned -type f` printed 13 files:

- `api/cycle.ts`, `api/plan.ts`, `api/tags.ts`;
- `data/cycle.ts`, `data/index.ts`, `data/plan.ts`, `data/tags.ts`;
- `features/plan/ConflictRow.tsx`, `features/settings/CycleSection.tsx`;
- `src/features/plan/DayPlanPage.tsx`, `src/features/settings/SettingsPage.tsx`;
- `src/i18n/ru.ts`, `src/i18n/t.ts`.

Part A moved or deleted `api/cycle.ts`, `data/cycle.ts`, `features/settings/CycleSection.tsx` and `src/features/settings/SettingsPage.tsx`, and took the `settings` block out of `src/i18n/ru.ts`. Part B moved or deleted the other 9 files. `api/tags.ts` and `data/tags.ts` were left by 071 and are not in the Files table: their seed Tags (`tagId`, `taskTagFields`) moved into `web/mockups/src/frames/designData.ts`, because frame 19, frame 34 (`board.ts`) and sheet 39 (`CardStatesSheet.tsx`) read them.

### What changed

- Part A (`ad44def`):
  - `CycleSection` moved from the planned module into `web/src/features/settings/CycleSection.tsx`, on the generated client (`useGetCycle`, `updateCycle`, `deleteCycleData`, `createCyclePeriod`, `updateCyclePeriod`, `deleteCyclePeriod`, `useListTags`). Its rules are unchanged: the fields only while the switch is on; «Удалить все данные цикла» while a period or a mapping Tag exists, on or off; every field saves at once; the rows newest first through `periodRangeText`; the `TagsInput` field `min-width` 40 px; a row deletes without a confirm.
  - `SettingsPage.tsx` renders it after «Архив».
  - `tagUseParts` adds «настройках цикла» last when `tag.usedByCycle ?? false`.
  - The `settings.cycle.*` keys and `settings.tags.deleteCycle` are in `web/src/i18n/ru.ts`.
  - `designCycle` moved into `web/mockups/src/frames/designData.ts`. Frame 85 takes its `getCycle` override from there, and `CycleSheet.tsx` imports the product section.
  - `GET /api/v1/cycle` is recorded on `settings-linked`. The answer is the seed state: off, 28, 5, no mapping, no periods, `prediction` null.
  - The `getCycle` branch of the planned-data hook is gone.
  - Deleted: the planned `SettingsPage.tsx` override, `api/cycle.ts`, `data/cycle.ts`. `predictedDates` moved into `planned/data/plan.ts` until Part B.
- Part B:
  - `ConflictRow` moved into `web/src/features/plan/ConflictRow.tsx`. It still reads its warning line from `getDayPlan` of its Plan date (README §3 29).
  - `DayPlanPage.tsx` lists `listPlanConflicts` first on every date, with the orange group bar and triangle-alert 14. The actions use the 062 operations:
    - «Перенести на …» = `updateTask {version, planDate: suggestedDate}`;
    - «Вернуть в пул» = `updateTask {version, planDate: null}`;
    - «Отменить» = `moveTask {columnId: cancelColumnId, placement: end}`.
  - The day header shows the date's own Tags, then `≈ <tag>` for each of `predictedTagIds ?? []`.
  - The `plan.*` phase D keys are in `ru.ts`.
  - `GET /api/v1/plan/conflicts` is recorded on `seed` and answers `[]`. The seed `getDayPlan` recordings already carry `predictedTagIds: []`.
  - The frame 19 data (Day plans, Conflicts, seed Tags) is in `designData.ts`. Frame 19 serves it through 4 overrides: one `getDayPlan` per `date` query (14, 15, 16 Oct) and one `listPlanConflicts`.
  - The planned-data hook is gone: no `plannedBody` or `plannedAnswer`, no `phases` option of `installFixtureApi`, no pass-through in `frame/main.tsx`. `FrameDef.phases` and every registry `phases` list stay.
  - Every file under `web/mockups/planned/` is deleted.
  - `docs/design/README.md` §3 28 and 29 each got one sentence.

### Decisions

- `RequestOverride` got one optional field, `transform(recorded, ids)`. It rebuilds the recorded JSON answer from the `ids.json` of the Instance. The Notes ask for a body built from the instance ids. The frame 19 Day plans are built on the recorded `getDayPlan` answer, as `cycleDayPlan` was, so the function also gets the recorded body. That keeps the moved code unchanged, and no recorder id is hard-coded.
- A recorded JSON answer without `transform` now goes out as recorded text. Before, every JSON answer was parsed and serialized again by `plannedBody`. The client parses the same JSON, and the screenshots below show no change.
- `useConflictWrite` wraps `usePlanWrite`, which already gives the error notification and refetches every Day plan, the pool, `getTask`, `getBoard` of the Project and the Agenda. It adds `listPlanConflicts` and `listProjects` with `cancelRefetch: false`, like `invalidatePlanQueries`. A 409 shows the notification, refetches and never retries.
- `DayToolbar`, `PlanDraftGroup`, `PlanGroup` and `usePlanWrite` are module-private again. They were exported only for the planned override, which is gone.
- The «настройках цикла» part is the new key `settings.tags.deleteCycle`, because the planned dictionary had no key for it.
- Internal names in `designData.ts`: `plannedConflicts` is now `designConflicts` and `plannedTags` is now `seedTags`. The `PlanIds` type is kept; `InstanceIds` matches it structurally.
- `web/src/test/msw/handlers.ts` got default handlers for `getCycle` (the fresh Cycle) and `listPlanConflicts` (`[]`). Every `/settings` and `/plan` render sends them.
- Product comments name dictionary keys instead of Russian words, because `check:cyrillic` (A-14.9) also scans comments.
- The Tag mapping takes only an existing Tag; a name that matches no Tag (ignoring case) is not taken and sends nothing. Brief 12.1 #19 has the field create a Tag on Enter, but P-23 lets only the Task modal create one, and brief 12.3 (Open) keeps that change waiting for the Owner. The moved code saved `{periodTagId: null}` for a new name while the field still showed it; taking only existing names is the conservative option of the two documents. A known name in another case is saved by its id and shown with the Tag's own name.
- The Tag mapping fields follow the refetched Cycle (`useEffect` on `periodTagId`, `preTagId` and the Tags), so a Tag delete that clears the mapping on the server also empties the field.
- Git keeps no empty directory, so in a fresh checkout `web/mockups/planned/` does not exist. Then `find web/mockups/planned -type f` prints nothing on stdout but reports the missing path on stderr and exits 1. In this worktree an empty, untracked `web/mockups/planned/` is left, so the Verify line exits 0 with no output. `planned.test.ts` and the resolver in `vite.mockups.config.ts` work both ways.

### Deviations

- Repair after the review (attempt 2, one commit):
  - A Cycle write left `usedByCycle` stale in the cached Tags, so a Tag used only by the mapping was deleted with no question (AC-4 in the real flow). `CycleSection` now also refetches `listTags` after every Cycle write and after `deleteCycleData`; the Tag delete in `TagsSection.tsx` also refetches `getCycle`.
  - A new name in the Tag mapping saved an empty mapping while the field showed the name. It is no longer taken (Decisions).
  - `docs/design/README.md` §3 28 named the deleted `planned/data/cycle.ts` as the source of the seed Cycle; it now names the `settings-linked` recording.
  - New tests in `CycleSection.test.tsx`: «the Tag mapping takes an existing Tag, ignoring case, and never a new name», and «a Tag mapped in the Cycle asks before it is deleted, and its delete empties the mapping», which serves `usedByCycle` from the server's Cycle state and fails without either refetch.
  - After the repair, `go tool task mockups:shots` exits 0 with 84 PNGs and no `[mockups]` line. The Settings frames have the SHA-256 of `part-B/after`: 80 D/L, D/D, M/L, M/D, 82 D/L, 83 D/L and 85 D/L. One `go tool task verify` run failed in `BoardPage.test.tsx` «renders columns and cards», a test this repair does not touch; the next run passed (77 files, 519 tests).
- Files beyond the Files table: `web/src/test/msw/handlers.ts`, plus `web/mockups/src/frames/board.ts` and `CardStatesSheet.tsx`, which import `tagId` from `designData.ts` now. That is 3 files, within the limit of AGENTS.md "Ambiguity".
- `go tool task mockups:shots` is not byte-stable on this machine, as in 076. The PNGs that differ are always overlay, modal, caret or spinner frames, and they also differ between two runs of the same code (below).
- Counts:
  - Part A: about 150 production lines (most of them moved), 300 test lines, 19 files including the recordings.
  - Part B: about 680 production lines, of which 499 are `designData.ts` (moved from `planned/data/plan.ts` and `planned/data/tags.ts`); 290 test lines. About 1 000 lines were deleted under `planned/`.

### PNG comparison per Part

Folders: `docs/tasks/077-screens/part-X/{before,after}/`, 84 PNGs each, with the same names every time.

- Part A (AC-1): 74 equal, 10 differ.
  - The AC-1 frames are byte-identical. SHA-256, the same before and after: 80 D/L `2770f07708a2…`, D/D `12291429b290…`, M/L `fd3ce2e039ac…`, M/D `8edaeab2de73…`; 82 D/L `5b32d2a5b99b…`; 83 D/L `f28f2b2bd9bd…`; 85 D/L `83a1cc5351a4…`.
  - The 10 that differ are 02, 18, 30, 31, 32, 45, 48, 57, 58 and 81. The cause is capture flake, not a recorded field:
    - each difference sits inside the dialog box (max channel delta 2–120), on the text caret of 02 (4 px) or on the spinner of 81 (20×20 px);
    - `part-A/after` compared with `part-B/before` (the same rendering code, only comments and import order changed) also differs in 02, 31, 32, 41, 48, 57, 58 and 81;
    - no Card and no page outside Settings reads the Cycle.
- Part B (AC-5): 75 equal, 9 differ.
  - The AC-5 frames are byte-identical: 19 D/L `6749fbee20ab…`; 14 D/L `18dc58cc9558…`, D/D `686cd746e570…`, M/L `695dafe9e649…`, M/D `be8359faf345…`; 15 `c3b438e66037…`; 16 `81e84266d20f…`; 17 `2cbafb236fa7…`; 18 `4d4401072369…`.
  - The 9 that differ are 02, 30, 31, 32, 48, 56, 57, 58 and 81. The cause is the same capture flake: the dialog or lightbox overlay with a max delta of 1–34, the caret of 02 and the spinner of 81.
- Across the whole task, 19, 85, 80 D/L and 14 D/L have the same SHA-256 in `part-A/before` and in `part-B/after`.

### Command output (AC-8, AC-9)

- `find web/mockups/planned -type f`: no output (see Decisions for a fresh checkout).
- `grep -rn "planned/" web/mockups/src web/src --include=*.ts --include=*.tsx` finds one hit: the doc comment of `web/mockups/src/planned.test.ts` (line 11). No import is left. `planned.test.ts` is green inside `verify`.
- `go tool task mockups:shots`, last run in Part B: exit 0, `84 screenshots in …\web\mockups\__screens__ (84 frame variants registered)`, 0 `[mockups]` lines. The script fails on a fixture API warning, so every request of every frame has a recording or an override. `go tool task mockups` (the dev gallery) is a manual check; the shots run covers the same requests.
- `git diff --stat main -- api internal web/src/api/gen`: no output.
- `go tool task verify`: pass (77 web test files, 517 tests; 519 after the repair).

### Oracles

The task-reviewer runs on the implementation model, so it is no oracle here.

- AC-1: frames 80, 82, 83 and 85 as the Owner approved them at `c570b1e` (ADR 0008). Proof: the SHA-256 comparison above, both sides taken by `go tool task mockups:shots`.
- AC-2:
  - Oracles: brief 10.5, 12.1 #28, P-29, F-2 and README §3 30; `api/openapi.yaml` `Cycle` and `CyclePatch`, through the generated client.
  - Proof: `web/src/features/settings/CycleSection.test.tsx`: the seed state shows only the switch; the switch sends `{enabled: true}`; then 28 and 5 show; the frame 85 rows read «16–19 сент.», «19–22 авг.», «22–25 июля».
- AC-3:
  - Oracles: brief 9.21 (text approved by the Owner on 2026-10-23), 12.1 #28, P-29; `deleteCycleData` in `api/openapi.yaml`.
  - Proof: `CycleSection.test.tsx`: size sm (`--modal-size: var(--modal-size-sm)`), the title, the text, a red «Удалить»; «Отмена» sends nothing; the button shows with the switch off for a mapping Tag alone and for a period alone.
- AC-4:
  - Oracles: P-23 (phase D); `Tag.usedByCycle` in `api/openapi.yaml`.
  - Proof: `web/src/features/settings/TagsSection.test.tsx`, test «AC-4 the delete question names the Cycle mapping last»: the three texts, and a 0/0/false Tag is deleted with no dialog. In the real flow, `CycleSection.test.tsx` «a Tag mapped in the Cycle asks before it is deleted, and its delete empties the mapping»: mapping «нет сил» (0 / 0) refetches the Tags, its delete asks «Тег используется в настройках цикла. Удалить?», and the confirmed delete refetches the Cycle and empties the field.
- AC-5: the Owner's approval of 19 at `c570b1e` and of 14–18 at their commits (ADR 0008). Proof: the SHA-256 comparison above.
- AC-6:
  - Oracles: P-29, brief 10.7; the 062 Out of scope (the operation of each action); `api/openapi.yaml` `PlanConflict`, `TaskPatch` and `MoveTaskRequest`; frame 19 approved at `c570b1e`.
  - Proof: `web/src/features/plan/DayPlanPage.test.tsx`, describe «the Conflicts and the predicted Tags»: the block order; the two rows with their dates, warning and Buttons; the three requests with `version`, `planDate` and `{columnId, placement: end}`; `listPlanConflicts` and the Day plan fetched again after each action; the 409 notification; no «Перенести на …» with `suggestedDate` null; no block without a Conflict.
- AC-7:
  - Oracles: P-29 («The Day plan header marks predicted Tags «≈»»), brief 10.7; `DayPlan.predictedTagIds` in `api/openapi.yaml`; frame 19 approved at `c570b1e`.
  - Proof: the same describe: «работа» before «≈ нет сил»; `[]` and a missing field mark nothing.
- AC-8: ADR 0008 (the web task deletes the overrides it moves) and the 050 closing check (84 variants). Proof: the command output above.
- AC-9: contract rule 3 of `docs/spec/api-planned.md`. Proof: `git diff --stat main -- api internal web/src/api/gen` is empty.

### Screenshots

Visual criteria AC-1 and AC-5: `docs/tasks/077-screens/part-A/before/`, `part-A/after/`, `part-B/before/` and `part-B/after/` (git-ignored). Frame 19 is `19-plan-conflicts D light.png` and sheet 85 is `85-settings-cycle D light.png`.

### Follow-ups

- A recorded Instance for frames 19 and 85. It needs a `{tag:…}` placeholder in the recorder (`internal/httpapi/mockfixtures_test.go`) for a Cycle mapping in a setup body.
- Once the Owner approves 12.1 #19 into P-23, the Cycle Tag mapping creates a Tag on Enter with `createTag`, as the Day rule editor of 072 does.
- Propose `warnings` on `PlanConflict` to the contract (README §3 29). It would remove the extra `getDayPlan` per Plan date of a Conflict row.
- 078: list `predictedTagIds` and `usedByCycle` in `required`, and drop `?? []` and `?? false` in `DayPlanPage.tsx` and `tagUse.ts`.
- `mockups:shots` captures dialog and overlay frames during their transitions (02, 18, 30, 31, 32, 41, 45, 48, 56, 57, 58, 81). If it waited for the transitions to end, the before/after hash comparison of later tasks would be exact.
