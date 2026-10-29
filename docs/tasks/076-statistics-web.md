# 076 — Statistics and the Final column kind in the web app

## Context

Phase E (P-1) adds two things the Owner sees:

- the kind of a Final column (P-6, phase E): completion or cancellation. The header ⋯ menu of a Final column shows the radio items «Выполнено» / «Отменено» (brief 9.2, 12.1 #18); a change applies at once, without a dialog. Moving a Completed Task to another Project prefers the first Final column of the kind completion (P-6, P-14);
- the page «Статистика», route `/stats` (P-28, P-19, brief 10.8): the period «4 недели», «8 недель», «12 недель» and four blocks, «Время по тегам» (with «По проектам»), «Выполнено за неделю», «Выполнено после срока», «Точность оценок».

The server is built: 059 adds `Column.finalKind` (nullable, `null` on a column that is not Final) and `ColumnPatch.finalKind` (blocks E/1…E/4) and makes «Готово» target the kind completion; 060 adds `getStatistics` (`GET /statistics?weeks=`, blocks E/8…E/10: `StatisticsPeriod`, `StatisticsSeries`, `StatisticsWeek`, `StatisticsMonth`, `Statistics`). The generated client is in `web/src/api/gen`. 059 left to this task the Column menu radio and the default Column of «Переместить в проект…» for a Completed Task (059, Out of scope).

Task 049 Part B drew the phase in the mockup app (ADR 0008), approved by the Owner on 2026-10-26 at `ff74e6c`:

- the kind items in the planned override `web/mockups/planned/src/features/board/ColumnMenu.tsx` (`changeKind`, a `Menu.RadioGroup` right under «Финальная колонка», only on a Final column), with the planned types `FinalKind` and `FinalKindColumn` of `web/mockups/planned/api/stats.ts`;
- the chart variables `--mj-chart-1` … `--mj-chart-6`, `--mj-chart-other`, `--mj-chart-none` of brief 3.2 in the planned override `web/mockups/planned/src/theme/theme.ts` (`chartVariables`, merged into the product `cssVariablesResolver`);
- the sidebar item «Статистика» (chart-column, after «Журнал времени», no Badge) in the planned override `web/mockups/planned/src/components/AppShell/Sidebar.tsx`;
- the lazy route `/stats` in the planned override `web/mockups/planned/src/router.tsx`;
- the page `web/mockups/planned/features/stats/StatsPage.tsx`, `StatsChart.tsx`, `Stats.module.css`, on the planned stand-ins of `web/mockups/planned/api/stats.ts` (`useGetStatistics`, which sends `?weeks=<n>`) and the planned data of `web/mockups/planned/data/stats.ts` (`plannedStatistics`, `finalKind` on the Board Columns), joined in `data/index.ts` for frames with phase `E`;
- the phase E keys of the planned dictionary: `nav.stats`, `board.column.kindCompletion`, `board.column.kindCancellation`, the `stats` group;
- frames 28-board-column-menu (D/L, phases C1, E), 72-stats-default (D/L, D/D, M/L, full page, phase E), 73-stats-empty (D/L, instance `fresh`, phase E).

`@mantine/charts` 9.7.2 and `recharts` 3.10.1 are already pinned in `web/package.json` and A-2 (049).

Common rules of the planning web tasks (069 is the first): the task moves the planned code of its phase into the product modules it replaces and deletes or shrinks each override (ADR 0008); it replaces the planned API stand-ins by `web/src/api/gen`; it records again the fixtures that the built phase changes and drops the phase's planned data; `go tool task mockups:shots` before and after each Part is the oracle that the approved frames still look the same.

## Goal

The Owner sets the kind of a Final column from its ⋯ menu, a Completed Task moved to another Project lands in a completion column by default, and the page «Статистика» shows the Owner's recent weeks.

## Dependencies

- 060 (`getStatistics`; through it 059, `finalKind`) and 075 (the web task of phase C2, the previous task of the web chain) are `done`, or their `task/NNN-slug` branches exist (AGENTS.md "Autopilot"). Through them: 049 (the approved frames), 071 (Tags in the product: `listTags`) and 072 (phase C1 in the product: the «План» item and `/plan` route, the «Пул для плана» item).
- Assumed facts:
  - `web/src/api/gen` has `useGetStatistics` (or `getStatistics` with params `{ weeks }`), the types `Statistics`, `StatisticsPeriod`, `StatisticsSeries`, `StatisticsWeek`, `StatisticsMonth`, `FinalKind`, `Column.finalKind` as an optional property (contract rule 3: read it as `column.finalKind ?? null`) and `ColumnPatch.finalKind`; `useListTags` (071).
  - After 071 and 072 the planned overrides `ColumnMenu.tsx`, `Sidebar.tsx`, `router.tsx` and `theme.ts` hold the product module plus the phase E part only; the stats modules and `api/stats.ts`, `data/stats.ts` are untouched since 049.
  - `web/src/features/board/ColumnMenu.tsx` renders the Column ⋯ menu; the Column writes go through `web/src/features/board/useColumnMutations.ts`. `web/src/features/task/moveToProjectDefaults.ts` `defaultTargetColumnId(columns, completed)` answers the first Final column for a Completed Task (P-14, v1); its test is `moveToProjectDefaults.test.tsx`.
  - `web/src/theme/theme.ts` exports the `cssVariablesResolver` of brief 3.2; `web/src/router.tsx` builds the shell routes; `web/src/components/AppShell/Sidebar.tsx` lists the nav items.
  - The fixture recorder (`go tool task mockups:fixtures`) runs at the seed now, Wed 2026-10-14 11:00 Europe/Moscow: the period «8 недель» is W35–W42, and seed.md "Statistics (phase E)" holds for it. A recording matches the query string exactly.
- If an earlier task used other names or paths, use the ones in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Part A: the kind radio of brief 9.2 in the Column ⋯ menu; the P-6/P-14 default Column of «Переместить в проект…» for a Completed Task; the Board recordings with `finalKind`; the phase E part of the Column menu override and the planned `finalKind` data removed.
- Part B: the sidebar item «Статистика», the lazy route `/stats`, the chart variables in the product theme, the Statistics page shell: the period switch, the four block surfaces with their titles, «Нет данных за этот период» per block and «Пока мало данных» (frame 73); the recordings of `getStatistics`; the planned overrides `Sidebar.tsx`, `router.tsx`, `theme.ts` (phase E part), `api/stats.ts` and `data/stats.ts` removed; the chart part of the page kept as a planned override of the product page.
- Part C: `StatsChart` and the charts of the four blocks, the note and the legend of «Время по тегам», «По проектам» (frame 72); the last phase E override removed.
- The phase E keys in `web/src/i18n/ru.ts`, each in the Part that first uses it.
- Tests, including the two states without a frame: «Нет данных за этот период» (Part B) and «По проектам» on (Part C).

## Out of scope

- A kind in the create-Column flow: a new Final column gets the kind completion from the server (059, Out of scope).
- The Agenda and Bot «Готово» rules — server, done (059): the web reads `hasFinalColumn` as before.
- Conflicts and «Отменить» of phase D — 077.
- Any server, spec or generated change; any dependency change.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `web/src/features/board/ColumnMenu.tsx` | modify | A | the kind `Menu.RadioGroup` and `changeKind` |
| `web/src/features/board/Column.test.tsx` | modify | A | AC-2 (or the Column menu test file that exists) |
| `web/src/features/task/moveToProjectDefaults.ts` | modify | A | the kind completion first |
| `web/src/features/task/moveToProjectDefaults.test.tsx` | modify | A | AC-3 |
| `web/src/i18n/ru.ts` | modify | A, B, C | A: `board.column.kind*`; B: `nav.stats` and the `stats` keys of the shell (periods, block titles, `noData`, `tooLittleData`); C: the remaining `stats` keys (note, «По проектам», «Другое», «Без тегов», tooltip texts) |
| `web/mockups/planned/src/features/board/ColumnMenu.tsx` | delete | A | no phase left (C1 moved by 072) |
| `web/mockups/planned/data/stats.ts`, `data/index.ts` | modify | A, B | A: `finalKind` on Board Columns removed; B: the file and the phase E answers removed |
| `web/mockups/planned/src/i18n/ru.ts` | modify | A, B, C | the moved keys removed |
| `web/mockups/src/frames/board-menus.ts` | modify | A | frame 28: `E` out of `phases` |
| `web/src/components/AppShell/Sidebar.tsx` | modify | B | «Статистика» |
| `web/src/router.tsx` | modify | B | the lazy route `/stats` |
| `web/src/theme/theme.ts` | modify | B | the chart variables of brief 3.2 |
| `web/src/features/stats/StatsPage.tsx` | create, modify | B, C | B: the shell (period switch, block surfaces and titles, the states without data); C: the charts, the note, the legend, «По проектам» |
| `web/src/features/stats/Stats.module.css` | create, modify | B, C | B: the block surface and the page layout; C: the legend and the chart classes |
| `web/src/features/stats/StatsChart.tsx` | create | C | moved from `web/mockups/planned/features/stats/` |
| `web/src/features/stats/StatsPage.test.tsx` | create, modify | B, C | B: AC-5, AC-6; C: AC-8, AC-9 |
| `web/mockups/planned/src/components/AppShell/Sidebar.tsx`, `src/router.tsx`, `src/theme/theme.ts` | delete | B | no phase left |
| `web/mockups/planned/features/stats/StatsPage.tsx` | delete | B | becomes the planned override below |
| `web/mockups/planned/src/features/stats/StatsPage.tsx` | create, delete | B, C | B: the product shell plus the chart part of 049 (frame 72 stays as approved); C: deleted |
| `web/mockups/planned/features/stats/StatsChart.tsx`, `Stats.module.css` | delete | C, B | `Stats.module.css` moves in B; `StatsChart.tsx` in C |
| `web/mockups/planned/api/stats.ts` | delete | B | replaced by `web/src/api/gen` |
| `web/mockups/fixtures/requests.json` | modify | B | `GET /api/v1/statistics?weeks=8` on `seed` and on `fresh` |
| `web/mockups/src/frames/stats.ts` | modify | B | frames 72, 73: `E` out of `phases` |

Generated: `web/mockups/fixtures/recorded/**` by `go tool task mockups:fixtures` (never hand-edited).

If a planned override still holds another phase's part when its Part starts, shrink it to that part instead of deleting it, and record it under Decisions.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Final column kind | 1–7 | AC-1–AC-3 | 9 (≈ 200 lines) |
| B — Statistics page shell | 8–16 | AC-4–AC-6 | 15 (≈ 450 lines) |
| C — Statistics charts | 17–22 | AC-7–AC-10 | 8 (≈ 450 lines) |

Commits: `feat(web): the kind of a Final column in the Column menu [task-076 part A]`, `feat(web): the Statistics page and its period [task-076 part B]`, `feat(web): the Statistics charts [task-076 part C]`.

- After A: the kind radio works on every Board; the move dialog prefers a completion column; frame 28 is unchanged; verify is green.
- After B: «Статистика» is in the sidebar; `/stats` loads lazily, switches the period and shows the states without data from the server; in the product each block shows its title and, without data, «Нет данных за этот период» (its chart is not there yet); in the mockup app the planned override of the page adds the charts, so frames 72 and 73 are unchanged; verify is green.
- After C: `/stats` shows the seed Statistics with every chart; `web/mockups/planned/` holds no phase E file; verify is green; the Report is written.

## Steps

Part A — Final column kind

1. Run `go tool task mockups:shots` and copy the PNGs into `docs/tasks/076-screens/part-A/before/` (git-ignored).
2. Move the kind items and `changeKind` from the planned `ColumnMenu.tsx` into `web/src/features/board/ColumnMenu.tsx`: a `Menu.RadioGroup` «Выполнено» / «Отменено» right under «Финальная колонка», only when `column.isFinal` and `column.finalKind ?? null` is not `null`; a change sends `updateColumn {finalKind}` at once, through the Column mutation of `useColumnMutations.ts`, and refreshes the Board as the other Column writes do. Use `FinalKind` and `ColumnPatch` from `web/src/api/gen/model`. Delete the planned override (the fallback under Files applies if it still holds another phase).
3. In `defaultTargetColumnId` prefer, for a Completed Task, the first Final column of the kind completion; else the first Final column; else the first Column. A Final column whose `finalKind` is absent counts as completion (a server before 059 has one kind only).
4. Move `board.column.kindCompletion` and `board.column.kindCancellation` into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
5. Remove the `finalKind` answer of `data/stats.ts` and its call in `data/index.ts` (the Board recordings carry `finalKind` from 059 once recorded again); remove `E` from the `phases` of frame 28 (and the field when it is empty). Run `go tool task mockups:fixtures`.
6. Write the tests of AC-2 and AC-3.
7. Run `go tool task mockups:shots` into `part-A/after/`, compare (AC-1); run the Verify lines; commit Part A.

Part B — Statistics page shell

8. Run `go tool task mockups:shots` and copy the PNGs into `docs/tasks/076-screens/part-B/before/`.
9. Move `chartVariables` into the product `cssVariablesResolver` of `web/src/theme/theme.ts`, light and dark values of brief 3.2; delete the planned `theme.ts`.
10. Move the «Статистика» item into `web/src/components/AppShell/Sidebar.tsx` and the lazy route `/stats` into `web/src/router.tsx`, in the places of the planned overrides; delete both overrides. The route imports `web/src/features/stats/StatsPage`.
11. Create `web/src/features/stats/StatsPage.tsx` from the planned page without its chart part: the page title, the period `SegmentedControl` («8 недель» by default), the four block surfaces with their titles in the layout of brief 10.8, «Нет данных за этот период» in a block without data, and `EmptyState` «Пока мало данных» when the period has no Time entry and no completion. A block with data renders an empty slot where its chart goes in Part C. Replace the planned stand-ins by the generated `getStatistics` query with the period as `weeks` (the request keeps `?weeks=<n>`), `useListTags` and `useListProjects` from `web/src/api/gen`. Move `Stats.module.css` into `web/src/features/stats/`.
12. Turn the planned page into the planned override `web/mockups/planned/src/features/stats/StatsPage.tsx`: the product shell plus the chart part of 049 (it imports the planned `StatsChart.tsx` and the product modules through `@product/`), re-exporting every product name (`web/mockups/src/planned.test.ts`). Delete `web/mockups/planned/features/stats/StatsPage.tsx`, `Stats.module.css` and `web/mockups/planned/api/stats.ts`; point the planned `StatsChart.tsx` at `web/src/api/gen` types.
13. Move `nav.stats` and the `stats` keys of the shell (the periods, the four block titles, `noData`, `tooLittleData`) into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
14. In `requests.json` add `GET /api/v1/statistics` with query `weeks=8` on the instances `seed` and `fresh` (and `/api/v1/tags` on `fresh` when frame 73 asks for it); run `go tool task mockups:fixtures`. Delete `data/stats.ts` and its phase E answers in `data/index.ts`; remove `E` from the `phases` of frames 72 and 73.
15. Write the tests of AC-5 and AC-6.
16. Run `go tool task mockups:shots` into `part-B/after/`, compare (AC-4); run the Verify lines; commit Part B.

Part C — Statistics charts

17. Run `go tool task mockups:shots` and copy the PNGs into `docs/tasks/076-screens/part-C/before/`.
18. Move `StatsChart.tsx` into `web/src/features/stats/`, and the chart part of the planned page override into `web/src/features/stats/StatsPage.tsx`: the stacked «Время по тегам» chart with the note, the legend and the `Switch` «По проектам», and the charts of «Выполнено за неделю», «Выполнено после срока» and «Точность оценок» with their tooltips. Move the chart classes of the override into `Stats.module.css`.
19. Delete the planned page override and the planned `StatsChart.tsx`.
20. Move the remaining `stats` keys into `web/src/i18n/ru.ts`; remove them from the planned dictionary (the planned dictionary then holds no phase E key).
21. Write the tests of AC-8 and AC-9.
22. Run `go tool task mockups:shots` into `part-C/after/`, compare (AC-7); run the Verify lines; write the Report.

## Acceptance criteria

- AC-1 (Part A): `go tool task mockups:shots` writes the same set of PNGs before and after; 28-board-column-menu D/L is byte-identical: «Финальная колонка» checked, «Выполнено» checked and «Отменено» under it, «Пул для плана» disabled. Every PNG that differs is listed in the Report with the recorded field that causes it (expected: none, because `finalKind` draws only in the open Column menu). Oracle: the frame approved by the Owner at `ff74e6c`; seed.md "Column ⋯ menus (phases C1, E)". The `finalKind` values now come from the server (059), so the frame also proves that server and seed.md agree.
- AC-2 (Part A): on «Отменено» of «Работа» (kind cancellation) the menu shows «Отменено» checked; a click on «Выполнено» sends `updateColumn {finalKind: "completion"}` with no dialog. A column that is not Final shows no kind item. Oracle: P-6 (phase E), brief 9.2, 12.1 #18. Proof: the Column menu test.
- AC-3 (Part A): `defaultTargetColumnId` for a Completed Task answers the first Final column of the kind completion when a cancellation column comes before it (columns `[A, Отменено (cancellation), Готово (completion)]` → «Готово»); with only cancellation columns → the first of them; with no Final column → the first Column; for a Task that is not Completed → the first Column. Oracle: P-6 (phase E: "prefers the first Final column of the kind completion"), P-14. Proof: `moveToProjectDefaults.test.tsx`.
- AC-4 (Part B): `go tool task mockups:shots` writes the same set of PNGs before and after; 72-stats-default D/L, D/D, M/L and 73-stats-empty D/L are byte-identical, and so is every other frame (the sidebar item «Статистика» was already drawn by the override). Oracle: the frames approved by the Owner at `ff74e6c`; brief 10.8 "Statistics data" and seed.md "Statistics (phase E)" (W41 «тяжёлое» 7 ч 30 мин, «дача» 2 ч; W42 «работа» 7 ч 15 мин, «дача» 3 ч, «тяжёлое» 3 ч, «дом» 40 мин; «Выполнено за неделю» W41 3, W42 1; «Точность оценок» «Октябрь» 88 %, «2 задачи»). The `getStatistics` recordings come from the real server (060), so equality also proves that server and seed.md agree.
- AC-5 (Part B): the sidebar shows «Статистика» after «Журнал времени», active on `/stats`; `/stats` is a lazy route (its page module is not in the entry chunk of `go tool task build`). The period control sends `weeks` 4, 8 (the default) and 12. Oracle: P-19, P-28, brief 6.1, 10.8 ("the route loads lazily"). Proof: `StatsPage.test.tsx` (or the Sidebar test) and the build output, whose chunk names the Report lists.
- AC-6 (Part B): a block without data in the period keeps its title and shows «Нет данных за этот период» in place of its chart; with no Time entry and no completion in the period the page shows `EmptyState` «Пока мало данных» under the toolbar (frame 73). Oracle: brief 10.8, 12.1 #25 (the per-block state has no frame; the reviewer). Proof: `StatsPage.test.tsx`.
- AC-7 (Part C): `go tool task mockups:shots` writes the same set of PNGs before and after; 72-stats-default D/L, D/D, M/L are byte-identical, and so is every other frame. Oracle: the frames approved by the Owner at `ff74e6c`, as AC-4.
- AC-8 (Part C): the y ticks and the legend totals use the P-9 duration form («10 ч 30 мин», «40 мин»); a series whose period total is 0 is left out of the chart and the legend; the chart packages are only in the lazy chunk of `/stats`, not in the entry chunk of `go tool task build`. Oracle: P-28, P-9, brief 10.8 ("the route loads lazily with its chart packages"). Proof: `StatsPage.test.tsx` and the build output, whose chunk names the Report lists.
- AC-9 (Part C): with «По проектам» on, the chart and the legend show the `projectSeries` in sidebar order from the bottom up, each in its Project dot color, then «Другое», and no «Без тегов». Oracle: P-28, brief 10.8, 12.1 #25 (no frame; the reviewer). Proof: `StatsPage.test.tsx`.
- AC-10 (Part C): no file under `web/mockups/planned/` holds phase E code, types, data or keys; `web/mockups/planned/features/stats/`, `web/mockups/planned/src/features/stats/`, `api/stats.ts`, `data/stats.ts` and the overrides `Sidebar.tsx`, `router.tsx`, `theme.ts`, `ColumnMenu.tsx` do not exist (unless a Decision names a phase they still hold). Oracle: ADR 0008. Proof: `git diff --stat`, `grep -rn "phase E\|Phase E" web/mockups/planned`.

## Verify

Part A:

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

Part B:

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

Part C:

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` (the recorder test file included), `web/src/api/gen/` changed; `web/package.json` and `web/package-lock.json` unchanged; `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report lists, per Part, the PNG hash comparison: the count of equal files and every differing file with its cause.
- The chart variable values in `web/src/theme/theme.ts` equal brief 3.2 and README §2 rows `chart-1` … `chart-none`.

## Notes for the worker

- Move code, do not redraw it: the approved overrides are the reference. Keep their comments; drop the "planned" and "task 049" wording in the product copy.
- Parts B and C split the approved page (about 670 lines) at the chart: B moves the shell and keeps the chart part as a planned override, so frame 72 stays as approved between the commits; C moves the charts. Work them in order; do not ask before starting them.
- Between B and C the product page has no charts: a block with data shows only its title. This is the intermediate state of the split, not a defect; the branch reaches the Owner only after Part C.
- `Column.finalKind` is optional in the generated type until the contract close: read it as `column.finalKind ?? null`.
- The x ticks and the week label of the tooltip follow the Timesheet helpers (`formatWeekLabel`, P-7 day-month form); never «Сегодня», «Завтра» or «Вчера» on an axis.
- Tests use the fake clock and the Owner zone of the existing page tests; never `Date.now()` in an assertion.
- If a recorded Statistics answer differs from seed.md "Statistics (phase E)", the server and the spec disagree: stop and ask (AGENTS.md, Ambiguity).

## Report

### What changed

- Part A (`0e452ca`): the Column ⋯ menu of a Final column shows the `Menu.RadioGroup` «Выполнено» / «Отменено» right under «Финальная колонка» (`web/src/features/board/ColumnMenu.tsx`). A change sends `updateColumn {finalKind}` at once through the new `setFinalKind` of `useColumnMutations.ts`, and the Board is refetched. `defaultTargetColumnId` now picks the first Final column of the kind completion, then the first Final column, then the first Column. A Final column without `finalKind` counts as completion. The keys `board.column.kindCompletion` / `kindCancellation` moved into `web/src/i18n/ru.ts`. Deleted: the planned `ColumnMenu.tsx` override, the planned `finalKind` data (`data/stats.ts` `finalKind`, `data/index.ts` `kindBody`) and `E` in the `phases` of frame 28. The Board recordings already had `finalKind` from 059, so `mockups:fixtures` changed nothing.
- Part B (`b9ddc62`): the sidebar item «Статистика» (`ChartColumn`, after «Журнал времени», no Badge), the lazy route `/stats` in `web/src/router.tsx`, the brief 3.2 chart variables in the product `cssVariablesResolver`, and the page shell `web/src/features/stats/StatsPage.tsx` on the generated `useGetStatistics({ weeks })`, `useListTags` and `useListProjects`. `Stats.module.css` moved into `web/src/features/stats/`. The mockup app kept the 049 chart part as the planned override `web/mockups/planned/src/features/stats/StatsPage.tsx`. New recordings: `GET /api/v1/statistics?weeks=8` on `seed` and `fresh`, and `GET /api/v1/tags` on `fresh`. Deleted: the planned `Sidebar.tsx`, `router.tsx`, `theme.ts`, `api/stats.ts` and `data/stats.ts`, the phase E answers of `data/index.ts`, and `E` in the `phases` of frames 72 and 73. The shell keys `nav.stats` and `stats.*` moved into the product dictionary.
- Part C: `StatsChart.tsx` moved into `web/src/features/stats/`, and the chart part of the override moved into the product page: the stacked «Время по тегам» with the note, the legend and «По проектам», and the three other charts with their tooltips. The page override is deleted. The remaining `stats` keys (`byProjects`, `multiTagNote`, `other`, `untagged`, `percent`, `taskCount`) moved. The planned dictionary has no phase E key left.

### Decisions

- `setFinalKind` lives in `useColumnMutations.ts`, as step 2 asks, although the file is not in the Files table. It only refetches the Board: a kind change leaves every Task Completed (12.1 #18), so the Projects and Agenda lists stay valid. A failure shows the A-7 notification, like `setFinal`.
- `Stats.module.css` moved whole in Part B, chart classes included. The Files table deletes the planned CSS in B, but the planned `StatsChart.tsx` needed its classes until C, so it imported them through `@product/features/stats/Stats.module.css`. As a result Part C had no CSS to move.
- In Part B the planned page override re-exported the product module (`export *`) and used its exported `StatsBlock`. It defined its own `StatsPage` with the 049 chart part. In Part C `StatsBlock` became module-private again.
- `/api/v1/tags` is recorded on `fresh`. The page waits for the Tags, the Projects and the Statistics, and without the recording frame 73 would show the Loader for good.
- Dead helpers removed: `boardPath` in `planned/data/tags.ts` (only `kindBody` used it) and `tagNames` in `planned/api/tags.ts` (only the Statistics page used it; the product page builds the name map inline). `plannedAnswer` keeps its signature with `_query`, because no planned answer reads the query now.
- The `/stats` route sits right after the index route, where the planned override put it, and has no `handle`: the page sets its title through `HeaderTitle`, as in 049.
- Product comments name dictionary keys instead of Russian words, because `check:cyrillic` (A-14.9) also scans comments.
- `web/src/theme/theme.test.ts` pins the chart variables in its brief 3.2 maps, so the existing exact-match test keeps passing. It is regression proof, not acceptance proof.
- In jsdom the chart tests stub `getBoundingClientRect`, so recharts lays out and renders its axes. Without a layout recharts puts each word of a tick in its own `tspan`, and the helper joins the words back.

### Deviations

- `go tool task mockups:shots` is not byte-stable on this machine. A rerun on unchanged code changes 8–12 PNGs, all overlay, modal or loading frames (blur and animation timing; max channel delta 1–105). The comparison below names them. None of them is a frame of this phase.
- Counts: Part A about 50 production lines, 91 test lines. Part B about 180 production lines (the shell page 133, plus router, sidebar, theme, dictionary), 230 test lines. Part C 309 production lines added to the page (moved code), 167 test lines. No Part exceeds 1 000 production lines.

### PNG comparison per Part

Folders: `docs/tasks/076-screens/part-X/{before,after}/`, 84 PNGs each, the same set every time.

The phase E frames have the same SHA-256 at every step, from `part-A/before` to `part-C/after` and on a further rerun: 28-board-column-menu D/L `4f82f28293d6…`, 72-stats-default D/L `533fd8c33719…`, D/D `91389824906b…`, M/L `7ba91688018d…`, 73-stats-empty D/L `65854fc591de…`.

- Part A: 74 equal, 10 differ: 18, 25, 31, 32, 40, 41, 55, 56, 57, 58. Cause: capture flake. A same-code rerun (after vs. rerun) also differed in 02, 18, 31, 32, 40, 41, 45, 48, 55, 56, 57, 58. 25-board-loading is the Skeleton shimmer (max delta 1). None of these frames opens a Column menu, the only place `finalKind` draws.
- Part B: 75 equal, 9 differ: 02, 30, 32, 41, 45, 48, 56, 57, 58. Cause: capture flake. The rerun differed in 02, 30, 31, 40, 45, 48, 58, 81. 56-task-lightbox after Part B is byte-equal to `part-A/before`, so the `part-B/before` capture was the outlier.
- Part C: 74 equal, 10 differ: 02, 17, 32, 40, 45, 55, 56, 57, 58, 81. Cause: capture flake. The rerun differed in 02, 17, 30, 31, 32, 41, 45, 48, 57, 58. 55, 56 and 81 differed between same-code runs in Parts A and B.

### Build output (AC-5, AC-8)

From `go tool task build`, last run inside `verify` in Part C:

- Entry: `dist/assets/index-DRcFwXyO.js` (1 739.94 kB). It has 0 matches of `recharts` or `BarChart` and names `StatsPage-BVxBSEUh.js` only as a dynamic import.
- Lazy: `dist/assets/StatsPage-BVxBSEUh.js` (411.59 kB), which holds `recharts` and `BarChart`, with `dist/assets/StatsPage-C1EBT8_a.css` (14.51 kB: the `@mantine/charts` styles and the page classes).
- After Part B (no charts yet): `StatsPage-DPZgocLf.js` 2.61 kB and `StatsPage-DFqdDZHz.css` 0.65 kB.

### Oracles

- AC-1: frame 28-board-column-menu, approved by the Owner at `ff74e6c`, byte-identical (hash above), with the `finalKind` values now from the real server (059). seed.md "Column ⋯ menus (phases C1, E)".
- AC-2: P-6 (phase E), brief 9.2, 12.1 #18. The request body shape comes from the generated `ColumnPatch.finalKind` of `api/openapi.yaml`. Regression: `Column.test.tsx` "menu kind items".
- AC-3: the P-6 phase E sentence "prefers the first Final column of the kind completion" and P-14. Regression: `moveToProjectDefaults.test.tsx` "prefers a completion column".
- AC-4: frames 72 (D/L, D/D, M/L) and 73 (D/L), approved by the Owner at `ff74e6c`, byte-identical. The new `getStatistics` recordings come from the real server (060) and match seed.md "Statistics (phase E)" field by field:
  - Tag series 630 / 435 / 300 / 40 min; W41 [450, 0, 120, 0], W42 [180, 435, 180, 40].
  - Project series «Ремонт» 630, «Работа» 435, «Дом» 40.
  - Completed: W41 3 (3 with a Deadline, 0 late), W42 1 (1, 0).
  - October: `taskCount` 2, `medianRatio` 0.8833.
  - `fresh` has only `other` and `untagged`, all 0.
- AC-5: P-19, P-28, brief 6.1, 10.8 ("the route loads lazily"). The sidebar placement is the one drawn on the approved frames (10, 94 and others, byte-identical). The lazy load is shown by the chunk names above. Regression: `StatsPage.test.tsx` "sidebar item and lazy route" and "period switch".
- AC-6: brief 10.8 and 12.1 #25. Frame 73 is approved (byte-identical). The per-block «Нет данных за этот период» has no frame, so its oracle is the brief 10.8 text and the Owner's review. Regression: `StatsPage.test.tsx` "blocks with and without data" and "too little data".
- AC-7: frames 72 D/L, D/D, M/L, approved at `ff74e6c`, byte-identical after Part C, as AC-4.
- AC-8: P-9 and brief 10.8. Approved frame 72 draws the y ticks «0 мин» … «16 ч» and the legend totals from the product code now. The chunk split is shown by the build output above. Regression: `StatsPage.test.tsx` "time chart ticks and legend".
- AC-9: brief 10.8 and 12.1 #25. No frame exists, so the oracle is the brief text and the Owner's review. Regression: `StatsPage.test.tsx` "by projects".
- AC-10: ADR 0008. `grep -rn "phase E\|Phase E" web/mockups/planned` prints nothing. `web/mockups/planned/` holds none of `features/stats/`, `src/features/stats/`, `api/stats.ts`, `data/stats.ts`, `src/components/AppShell/Sidebar.tsx`, `src/router.tsx`, `src/theme/theme.ts`, `src/features/board/ColumnMenu.tsx` (`git diff --stat main..HEAD`).

### Screenshots

The visual criteria are AC-1, AC-4 and AC-7. Their screenshots are `28-board-column-menu D light.png`, `72-stats-default D light.png`, `72-stats-default D dark.png`, `72-stats-default M light.png` and `73-stats-empty D light.png` in `docs/tasks/076-screens/part-C/after/`.

All shots stay git-ignored in this checkout: `docs/tasks/076-screens/part-A/{before,after}/`, `part-B/{before,after}/` and `part-C/{before,after}/`, 84 PNGs each, from `go tool task mockups:shots`.

### Follow-ups

- Stale design docs: `docs/design/README.md` §2 rows `chart-1` … `chart-none` still say "planned theme override, `web/mockups/planned/src/theme/theme.ts`". Note 27 of the frame notes and the 049 wording of brief §13 still describe the planned Statistics data. The variables now live in `web/src/theme/theme.ts`, and the frames read the recordings. This task edits no design docs, so the Owner decides whether to update them.
- `go tool task mockups:shots` flakes on overlay frames. A settle wait or a disabled backdrop blur in `web/mockups/scripts/shots.ts` would make the before/after proof exact.
