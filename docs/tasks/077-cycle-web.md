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
