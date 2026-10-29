# 075 — The Plan draft on the Plan page

## Context

P-25 (phase C2) lets the Instance propose a **Plan draft** for one date, today or later: the Owner presses «Предложить план» on the Plan page, sees the proposed Tasks with one reason chip each, and accepts them all («Принять всё»), one by one («Принять») or removes one from the draft («Убрать»). The morning draft of today (built at «Время дайджеста», 058 Part C) shows in the same block. ADR 0006: only the Owner's accept sets a Plan date.

Task 058 built the server: `buildPlanDraft` (`POST /plan/drafts`), `acceptPlanDraft` (`POST /plan/drafts/{date}/accept`), `acceptPlanDraftItem` (`POST /plan/drafts/{date}/items/{taskId}/accept`), `removePlanDraftItem` (`DELETE /plan/drafts/{date}/items/{taskId}`), the schemas `BuildPlanDraftRequest`, `PlanDraft`, `PlanDraftItem`, `PlanDraftReason` and the property `DayPlan.draft` (blocks C2/1…C2/5 of `docs/spec/api-planned.md`; generated into `web/src/api/gen`).

Task 049 Part A drew the phase in the mockup app (ADR 0008), approved by the Owner on 2026-10-26 at `62be042`:

- `web/mockups/planned/features/plan/PlanDraftRow.tsx` and `PlanDraft.module.css`: one draft row, Project · Title (with the Importance icon) · Deadline chip · reason chip · remaining work, «Принять» and «Убрать»; the 2 px primary bar inside the left edge of a placed row; a Task that is not placed (larger than the whole Day capacity) has no bar, the warning line «Не помещается в день — разбейте задачу» and only «Убрать» (brief 12.1 #24).
- The Plan draft parts of the Day plan page (`PlanDraftGroup`, the button «Предложить план» with sparkles, the build that writes its answer into the Day plan cache without a refetch).
- The planned calls and types of C2 in `web/mockups/planned/api/plan.ts`; the seed drafts of D+0 and D+1 in `web/mockups/planned/data/plan.ts` (`plannedDraft`), answered for a `POST /api/v1/plan/drafts` by `web/mockups/planned/data/index.ts` on frames with phase `C2`.
- The C2 keys of the planned dictionary: `plan.draft`, `plan.draftEmpty`, `plan.acceptAll`, `plan.accept`, `plan.remove`, `plan.reasonNotDone`, `plan.reasonDayTag`.
- Frame 16-plan-draft (D/L): `/plan`, instance `seed`, phases C1, C2, play «Следующий день», then «Предложить план».

Task 072 (phase C1) moved the Day plan page into `web/src/features/plan/` and left its phase C2 and D parts in a planned override of the page module. This task moves the C2 part into the product.

Common rules of the planning web tasks (069 is the first): the task moves the planned code of its phase into the product modules it replaces and deletes or shrinks each override (ADR 0008); it replaces the planned API stand-ins by `web/src/api/gen`; it records again the fixtures that the built phase changes and drops the phase's planned data; `go tool task mockups:shots` before and after the move is the oracle that the approved frames still look the same.

## Goal

The Owner builds a Plan draft for today or a later date on the Plan page and accepts or removes its Tasks; today's morning draft shows in the same block.

## Dependencies

- 058 (the draft operations and `DayPlan.draft`) and 074 (the web task of phase P, the previous task of the web chain) are `done`, or their `task/NNN-slug` branches exist (AGENTS.md "Autopilot"). Through them: 049 (the approved frame) and 072 (the Day plan page in the product).
- Assumed facts:
  - `web/src/api/gen` has `buildPlanDraft`, `acceptPlanDraft`, `acceptPlanDraftItem`, `removePlanDraftItem` (orval mutations and plain functions), the types `PlanDraft`, `PlanDraftItem`, `PlanDraftReason`, and `DayPlan.draft` as an optional property (contract rule 3: read it as `plan.draft ?? null`).
  - 072: `web/src/features/plan/DayPlanPage.tsx` renders the toolbar, the day header and the groups; `web/src/features/plan/DayPlanRow.tsx` exports the shared row cells that `PlanDraftRow` uses (`ProjectCell`, `TitleLine`, `WarningLine`, `WorkText`, `workView`); the query key helper of `getDayPlan` comes from `web/src/api/gen`; `web/src/features/plan/DayPlanPage.test.tsx` exists.
  - 072 left in the mockup app: the planned override `web/mockups/planned/src/features/plan/DayPlanPage.tsx` (the product page plus the phases C2 and D), the C2-only modules `web/mockups/planned/features/plan/PlanDraftRow.tsx` and `PlanDraft.module.css`, the C2 part of `web/mockups/planned/api/plan.ts` and of `web/mockups/planned/data/plan.ts`, `data/index.ts`.
  - The fixture recorder (`internal/httpapi/mockfixtures_test.go`, run by `go tool task mockups:fixtures`) records a write of `web/mockups/fixtures/requests.json` with its JSON `body` and keeps its answer; a frame `RequestOverride` with `recording: { instance, method, path }` answers a write from such a recording (frame 48 in `web/mockups/src/frames/task-modal.ts` is the pattern). The recorder runs at the seed now, Wed 2026-10-14 11:00 Europe/Moscow, so D+1 is 2026-10-15.
- If 072 used other names or paths, use the ones in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- The button «Предложить план» (sparkles; disabled on a past date) in the Plan page toolbar, desktop and mobile (brief 10.7).
- The Plan draft block of brief 10.7 between Conflicts and «Не сделано раньше»: the header bar with «Предложенный план» and «Принять всё»; the draft rows in draft order with the reason chip, «Принять», «Убрать»; the not-placed row of 12.1 #24; «Нечего предложить».
- The reason chip texts of P-25: «Не сделано 13 окт.» (the P-7 day-month form, the year only when not the current one, never «Вчера»), «Запас 2 д», «Не успеть к сроку», «Просрочена», «Высокая важность», «Тег дня: работа», no chip for `none`.
- The four draft calls through `web/src/api/gen`, with the refresh of the queries they change.
- The phase C2 keys in `web/src/i18n/ru.ts`.
- The mockup app: the C2 part of the planned override and the C2 modules removed; the planned C2 calls, types and data removed; frame 16 served by recordings.
- Tests.

## Out of scope

- The Digest section «Предлагаю на сегодня» and the Bot «Принять план» — server, done (058).
- The Conflicts block and the «≈» mark — the web task of phase D (077).
- Any change to «Не сделано раньше», «План (N)» or «Добавить из пула» — 072.
- Any server, spec or generated change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/plan/PlanDraftRow.tsx` | create | moved from the planned module: the draft row and its reason chip |
| `web/src/features/plan/PlanDraft.module.css` | create | moved: the reason chip and the 2 px bar |
| `web/src/features/plan/DayPlanPage.tsx` | modify | «Предложить план», `PlanDraftGroup`, the draft calls and refreshes |
| `web/src/features/plan/PlanDraftRow.test.tsx` | create | AC-3, AC-4 |
| `web/src/features/plan/DayPlanPage.test.tsx` | modify | AC-2, AC-5, AC-6 |
| `web/src/i18n/ru.ts` | modify | the C2 keys (and `plan.suggest` if 072 left it planned) |
| `web/mockups/planned/src/features/plan/DayPlanPage.tsx` | modify | the product page plus the phase D part only |
| `web/mockups/planned/features/plan/PlanDraftRow.tsx`, `PlanDraft.module.css` | delete | phase C2 only |
| `web/mockups/planned/api/plan.ts` | modify | the C2 calls and types removed |
| `web/mockups/planned/data/plan.ts`, `data/index.ts` | modify | `plannedDraft`, the draft rows and the C2 POST answer removed |
| `web/mockups/planned/src/i18n/ru.ts` | modify | the C2 keys removed |
| `web/mockups/fixtures/requests.json` | modify | the instance `plan-draft` and its `buildPlanDraft` request |
| `web/mockups/src/frames/plan.ts` | modify | frame 16: the override of the POST, `C2` out of `phases` |

Generated: `web/mockups/fixtures/recorded/**` by `go tool task mockups:fixtures` (never hand-edited).

## Steps

1. On the branch start, run `go tool task mockups:shots` and copy `web/mockups/__screens__/*.png` into `docs/tasks/075-screens/before/` (git-ignored).
2. Move `PlanDraftRow.tsx` and `PlanDraft.module.css` into `web/src/features/plan/`; import the types from `web/src/api/gen/model`, the row cells from `./DayPlanRow`, `t` from `web/src/i18n/t`. Read the Tag names for «Тег дня: …» from the generated `listTags` query, as 072 does for the day header.
3. Move «Предложить план» and `PlanDraftGroup` from the planned page override into `web/src/features/plan/DayPlanPage.tsx`, in the block order of brief 10.7. Keep the 049 build rule: the `buildPlanDraft` answer becomes `draft` of the shown date in the `getDayPlan` cache, with no refetch of that date. After `acceptPlanDraft`, `acceptPlanDraftItem` and `removePlanDraftItem`, invalidate every `getDayPlan` query, `listPoolTasks`, every `getBoard` query and the `getTask` query of each touched Task (an accept sets a Plan date that the Cards and the Task modal show). An error answer (a 404 when the draft is gone, P-25) shows `errorMessage` in a red notification and refetches the Day plan.
4. Rewrite the planned page override as the product page plus the phase D part only, re-exporting every product name (`web/mockups/src/planned.test.ts`). Delete the planned `PlanDraftRow.tsx` and `PlanDraft.module.css`. Remove the C2 part of `web/mockups/planned/api/plan.ts`, `plannedDraft` and the draft rows of `data/plan.ts`, and the C2 POST answer of `data/index.ts`.
5. Move the C2 keys (and `plan.suggest` when it is still planned) into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
6. In `requests.json` add the instance `{ "name": "plan-draft", "seed": true }` and the request `POST /api/v1/plan/drafts` with body `{ "date": "2026-10-15" }` on it. The draft is stored, so it must not run on the instance `seed`: the frame 15 recording of `GET /api/v1/plan?date=2026-10-15` must stay without a draft. Run `go tool task mockups:fixtures`.
7. Frame 16: add the override `{ method: 'POST', path: '/api/v1/plan/drafts', recording: { instance: 'plan-draft', method: 'POST', path: '/api/v1/plan/drafts' } }`; remove `C2` from its `phases` (and the field when it is empty).
8. Write the tests of AC-2 to AC-6.
9. Run `go tool task mockups:shots`, copy the PNGs into `docs/tasks/075-screens/after/`, compare (AC-1); run Verify; write the Report.

Commit: `feat(web): the Plan draft on the Plan page [task-075]`.

## Acceptance criteria

- AC-1: `go tool task mockups:shots` writes the same set of PNGs before and after; 16-plan-draft D/L is byte-identical (`sha256sum` of `before/` and `after/`). Every PNG that differs is listed in the Report with the recorded field that causes it (expected: none, because `DayPlan.draft` of the recordings is `null` and draws nothing). Oracle: the frame approved by the Owner at `62be042`, and its data in brief 10.7 "Plan draft data" and seed.md "Plan draft (phase C2)": «Записаться к стоматологу» «Не сделано 13 окт.», «Оплатить коммунальные услуги» «Просрочена», «Купить продукты на неделю» «Запас 2 д», «Настроить резервное копирование ноутбука» «Запас 7 д», «Разобрать входящую почту…» «Тег дня: работа»; «Разобрать балкон» left out. The recording comes from the real server (058), so the frame also proves that the server and seed.md agree.
- AC-2: «Предложить план» sends `buildPlanDraft {date}` with the shown date and shows the answer as the draft block without a second request; it is disabled on a past date. With a `DayPlan` whose `draft` is not `null` (the morning draft of today), the block shows without a press. Oracle: P-25, brief 10.7. Proof: `DayPlanPage.test.tsx`.
- AC-3: the reason chip reads, for the reasons of `PlanDraftReason`: `not_done` with `reasonDate` 2026-10-13 (yesterday) → «Не сделано 13 окт.», never «Вчера»; with 2025-12-30 → «Не сделано 30 дек. 2025»; `slack` with `slackDays` 2 → «Запас 2 д», with −1 → «Не успеть к сроку» in `--mj-overdue`; an Overdue item → «Просрочена» in `--mj-overdue`; `high_importance` → «Высокая важность»; `day_tag` with the Tag «работа» → «Тег дня: работа»; `none` → no chip. Oracle: P-25 (the reason chip rule), P-24 (Slack texts), P-7 (date form), brief 10.7. Proof: `PlanDraftRow.test.tsx`.
- AC-4: a placed row has the 2 px bar, «Принять» and «Убрать»; an item with `placed` `false` has no bar, the warning line «Не помещается в день — разбейте задачу» and only «Убрать». Oracle: P-24, P-25, brief 12.1 #24 (no frame; the reviewer). Proof: `PlanDraftRow.test.tsx`.
- AC-5: «Принять всё» sends `acceptPlanDraft(date)`; «Принять» sends `acceptPlanDraftItem(date, taskId)`; «Убрать» sends `removePlanDraftItem(date, taskId)`; after each, the Day plan is fetched again. A 404 answer shows a red notification and the Day plan is fetched again. Oracle: P-25, blocks C2/2 in `api/openapi.yaml`. Proof: `DayPlanPage.test.tsx`.
- AC-6: a draft with no item shows the header bar with «Предложенный план» and one line «Нечего предложить»; «Принять всё» is disabled when no item is placed. Oracle: brief 10.7 (no frame; the reviewer). Proof: `DayPlanPage.test.tsx`.
- AC-7: no file under `web/mockups/planned/` holds phase C2 code, types, data or keys; `PlanDraftRow.tsx` and `PlanDraft.module.css` exist only under `web/src/features/plan/`. Oracle: ADR 0008. Proof: `grep -rn "C2\|PlanDraft\|plannedDraft" web/mockups/planned` finds only phase D remarks, if any.

## Verify

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` (the recorder test file included), `web/src/api/gen/` changed; `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report lists the PNG hash comparison of AC-1: the count of equal files and every differing file with its cause.

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments; drop the "planned" and "task 049" wording in the product copy.
- `DayPlan.draft` is optional in the generated type until the contract close: read it as `plan.draft ?? null`.
- Do not refetch the shown date after `buildPlanDraft`: the 049 rule, and frame 16 depends on it (the instance `seed` answers that date without a draft).
- Tests use the fake clock and the Owner zone of the existing Day plan tests; never `Date.now()` in an assertion.
- If the recorded draft of D+1 differs from seed.md "Plan draft (phase C2)", the server and the spec disagree: stop and ask (AGENTS.md, Ambiguity).

## Report

### What changed

- `web/src/features/plan/PlanDraftRow.tsx` and `PlanDraft.module.css`: moved with `git mv` from `web/mockups/planned/features/plan/`. The imports now point to `web/src/api/gen/model`, `./DayPlanRow` and `../../i18n/t`. The comments drop the "phase C2, task 049" wording and use dictionary keys in place of Cyrillic (A-14.9 `check:cyrillic`). The row and the reason chip logic did not change.
- `web/src/features/plan/DayPlanPage.tsx`:
  - The toolbar has «Предложить план» (sparkles, disabled on a past date, desktop and mobile).
  - `PlanDraftGroup` comes first in the block order, before «Не сделано раньше». The draft counts in the empty-state check.
  - The four draft calls come from `web/src/api/gen`. `useBuildDraft` puts the answer of `buildPlanDraft` into the `getDayPlan` cache as `draft` of the shown date, with no refetch. When the build fails, it shows the red notification and refetches that date.
  - `useDraftWrite` runs `acceptPlanDraft`, `acceptPlanDraftItem` and `removePlanDraftItem`. An error (for example the 404 of a discarded draft) shows `errorMessage` in a red notification. After every call, success or error, it invalidates every `getDayPlan`, `listPoolTasks`, every `getBoard` (a predicate on the board key), the `getTask` of each touched Task, and `getAgenda`.
  - «Принять всё» is disabled while no item is `placed` (AC-6).
- `web/src/i18n/ru.ts`: the C2 keys `plan.suggest`, `draft`, `draftEmpty`, `acceptAll`, `accept`, `remove`, `reasonNotDone` and `reasonDayTag`. They are removed from `web/mockups/planned/src/i18n/ru.ts`.
- `web/mockups/planned/src/features/plan/DayPlanPage.tsx`: now the product page plus phase D only (the Conflicts block and the predicted Tags). It re-exports the product module with `export *` and takes `DayToolbar`, `PlanDraftGroup`, `PlanGroup` and `usePlanWrite` from `@product/features/plan/DayPlanPage`.
- The planned C2 stand-ins are removed:
  - the C2 types and calls of `web/mockups/planned/api/plan.ts`;
  - `DraftRow`, `draftRows`, `draftItem` and `plannedDraft` of `data/plan.ts`;
  - the C2 POST answer of `data/index.ts`, together with the `body` argument of `plannedAnswer`, which nothing reads any more.
- Fixtures:
  - `requests.json` has the Instance `{ "name": "plan-draft", "seed": true }` and its request `POST /api/v1/plan/drafts` `{ "date": "2026-10-15" }`.
  - `go tool task mockups:fixtures` recorded `web/mockups/fixtures/recorded/plan-draft/`.
  - The recordings of `seed` did not change: their `GET /api/v1/plan` answers keep `"draft": null`.
- Frame 16 (`web/mockups/src/frames/plan.ts`) has the override `{ method: 'POST', path: '/api/v1/plan/drafts', recording: { instance: 'plan-draft', … } }` and no `phases`. `'plan-draft'` is added to the `Instance` union of `web/mockups/src/frames/types.ts`.
- Tests: `PlanDraftRow.test.tsx` (new, 10 tests) and 7 new tests in `DayPlanPage.test.tsx`.

The recorded D+1 draft matches seed.md "Plan draft (phase C2)". All five Tasks are placed, and «Разобрать балкон» is left out:

| Task | Reason |
|---|---|
| «Записаться к стоматологу» | `not_done` 2026-10-13 |
| «Оплатить коммунальные услуги» | `slack` 0, `overdue`, so «Просрочена» |
| «Купить продукты на неделю» | `slack` 2 |
| «Настроить резервное копирование ноутбука» | `slack` 7 |
| «Разобрать входящую почту…» | `day_tag` 6 («работа») |

The server and the spec agree, so no question was needed.

### Decisions

- The planned override must hold no C2 code (AC-7), so it cannot be a full copy of the product page, as it was after 072. Instead, the product module also exports the parts that the phase D override builds from: `DayToolbar`, `PlanDraftGroup`, `PlanGroup` and `usePlanWrite`. The override re-exports all of them with `export *`, which satisfies `web/mockups/src/planned.test.ts`. `DayToolbar` takes the shown `date` and builds the draft itself, so the override never names a draft call.
- `C2` is also removed from `phases` of frames 14 and 19, not only frame 16. The phase is built and has no planned data left, so the label only mis-filtered the gallery. The fixture API reads `phases` only for planned data, so the shots do not change.
- The draft writes also invalidate `getAgenda`, the same as the 072 cache rule of a Plan date write (`usePlanWrite`).
- A failed `buildPlanDraft` gets the same red notification and refetches the shown date. Step 3 names only the three write calls, and the planned build had no error path.
- The `--mj-overdue` color of a missed chip comes from `data-missed` and the rule `.reason[data-missed]` of `PlanDraft.module.css`. The test environment applies no stylesheet, and a raw import of a CSS module is not a string under vitest. So `PlanDraftRow.test.tsx` checks `data-missed`, and the color itself is proven by frame 16 («Просрочена»).
- Two stale comments are updated: the comment of `installFixtureApi` (`web/mockups/src/fixtures/api.ts`) and the C2 remark of `web/mockups/planned/data/tags.ts`.

### Deviations

- Three hand-written files are outside the Files table, within the AGENTS.md limit of 3:
  - `web/mockups/src/frames/types.ts`: the `Instance` union;
  - `web/mockups/src/fixtures/api.ts`: the dropped `body` argument and the comment;
  - `web/mockups/planned/data/tags.ts`: the comment.
- The AC-7 grep (`grep -rn "C2\|PlanDraft\|plannedDraft" web/mockups/planned`) still finds 2 lines in the override: the import of `PlanDraftGroup` from `@product/features/plan/DayPlanPage` and its JSX use. Both point to the built product block. No file under `web/mockups/planned/` defines C2 code, types, data or keys.
- Size: about 230 hand-written production lines added and about 420 removed; 408 test lines.

### Follow-ups

- 077 (phase D web) moves the Conflicts block into the product page and deletes the override. After that, the exports of `DayPlanPage.tsx` other than `DayPlanPage` can become internal again.

### AC-1: PNG hash comparison

- `go tool task mockups:shots` writes the same 84 file names before (base `6e8e1df`) and after. The PNGs are in `docs/tasks/075-screens/before/` and `after/`, and their hashes in `docs/tasks/075-screens/b.sum` and `a.sum`.
- **16-plan-draft D/L is byte-identical**: `81e84266d20f…efe2` in both. 14-plan-today (D/L, D/D, M/L, M/D), 15, 17 and 19 are byte-identical too.
- 76 of the 84 files are equal on the first after run. A second after run (`a2.sum`) shows that most of the differences change between two runs of the same tree.
- Every differing PNG, with its cause. No recorded field causes any of them: none of these frames reads `DayPlan.draft` or a planned C2 value, and the `seed` recordings did not change.

| Frame | Difference | Cause |
|---|---|---|
| 18 | 18 px, max 3 levels per channel | blurred backdrop band at the top of the second Modal |
| 48 | 6 px, max 3 levels | rendering noise |
| 81 | a 20×20 px area | the Loader caught at a different spin angle |
| 30, 32, 41, 55, 56, 57, 58, 94 | varies | Modal and Drawer animation frames; 30, 41, 55–58 and 94 also change between two after runs of the same tree |

### Oracles

| AC | Oracle | Proof |
|---|---|---|
| AC-1 | Frame 16-plan-draft, approved by the Owner at `62be042`, and its data in brief 10.7 "Plan draft data" and seed.md "Plan draft (phase C2)". The recording comes from the real server (058) and matches seed.md (table above). | `16-plan-draft D light.png` has the same hash before and after. Screenshot: `docs/tasks/075-screens/after/16-plan-draft D light.png` |
| AC-2 | P-25 (the button, today or later; the morning draft); brief 10.7 (block order, disabled on a past date); `buildPlanDraft` and `DayPlan.draft` in `api/openapi.yaml` | `DayPlanPage.test.tsx`: «builds the draft of the shown date without a refetch», «is disabled on a past date», «shows the morning draft of today without a press» |
| AC-3 | P-25 (the reason chip rule), P-24 (Slack texts, «Просрочена»), P-7 (date form), brief 10.7, the generated `PlanDraftReason`; for the color, frame 16 («Просрочена» in `--mj-overdue`) | `PlanDraftRow.test.tsx`: «PlanDraftRow reason chip» |
| AC-4 | P-24, P-25, brief 12.1 #24 and 10.7; the generated `PlanDraftItem.placed` | `PlanDraftRow.test.tsx`: «PlanDraftRow placement» |
| AC-5 | P-25 (a discarded draft answers 404); the paths and the 404 of `acceptPlanDraft`, `acceptPlanDraftItem` and `removePlanDraftItem` in `api/openapi.yaml` (`web/src/api/gen`) | `DayPlanPage.test.tsx`: «accepts all, accepts one and removes one», «a gone draft shows the error and refreshes the day plan» |
| AC-6 | brief 10.7 («Нечего предложить», the 40 px line) and P-25 («Принять всё» accepts placed Tasks only). No frame shows this state, so the Owner. | `DayPlanPage.test.tsx`: «shows «Нечего предложить» and disables «Принять всё» without a placed task», «disables «Принять всё» when no task is placed» |
| AC-7 | ADR 0008 (the web task of a phase moves its planned code into the product) | The grep under Deviations; `PlanDraftRow.tsx` and `PlanDraft.module.css` exist only in `web/src/features/plan/` |

### Verify

- `go tool task mockups:fixtures`: pass; it changes only `recorded/plan-draft/`.
- `go tool task verify`: pass.
- `go tool task mockups:shots`: pass, 84 PNGs.
