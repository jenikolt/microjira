# 071 — Tags and Importance in the web app

## Context

P-23 (phase B) adds global **Tags** and the **Importance** of a Task; P-12 (phase B) adds the Board Tag filter `?tag=<id>`. Task 052 builds the server part: `listTags`, `createTag`, `updateTag`, `deleteTag`; `Task.tagIds`, `Task.importance`, `Task.effectiveImportance`; `Card.tagIds`, `Card.effectiveImportance`; `TaskPatch.tagIds` (≤ 10) and `TaskPatch.importance` (clearable); the seed Tags of seed.md. Its generated client is in `web/src/api/gen` (contract rule 3 of `docs/spec/api-planned.md`: the new response fields are optional in the schema until the contract close, and web code reads them as optional).

Task 046 drew the phase as planned overrides in the mockup app (ADR 0008), approved by the Owner in two Parts:

- Part A at `3a65498` (frames 20, 21, 22, 34, 39): `web/mockups/planned/src/features/board/Card.tsx` (`CardTags`, the Importance icon chevrons-up first in the meta row), `CardTags.module.css`, `BoardPage.tsx`, `BoardFilterControls.tsx` (the 160 px pill `Select` «Все теги»), `boardFilter.ts` and `useBoardFilter.ts` (`?tag=`, `parseTag`, `tagId` in `filterBoard`).
- Part B at `bee8d71` (frames 45, 50, 80, 82, 83): `web/mockups/planned/src/features/task/TaskProperties.tsx` (`TagRows`: «Важность» `SegmentedControl`, «Теги» `TagsInput` that creates a Tag on Enter), `web/mockups/planned/src/theme/theme.ts` (the `phaseB` theme: `SegmentedControl`, `Pill`, `mj-option` rows of `TagsInput` and `MultiSelect`), and in `web/mockups/planned/src/features/settings/SettingsPage.tsx` the section «Теги» (`TagsSection`, `TagRow`, `TagForm`, `tagDetails`, `tagUseText`).
- The planned API stand-in `web/mockups/planned/api/tags.ts` (types of blocks B/4–B/7, `listTags`, `createTag`, `updateTag`, `deleteTag`, `useListTags`, `tagNames`), the planned data `web/mockups/planned/data/tags.ts` (seed.md Tags, ids in name order), joined in `web/mockups/planned/data/index.ts`; the phase B keys of `web/mockups/planned/src/i18n/ru.ts`.

These overrides also carry other phases, which stay planned here: `Card.tsx` holds the phase P Recurrence icon; `TaskProperties.tsx` the rows «План» (C1) and «Повтор» (P); `theme.ts` the chart variables (E); `SettingsPage.tsx` the section «Цикл» (D); `tagUseText` the phase C1 part «1 правиле дня» of the delete text. Tasks 066, 067 and 068 change the look of the shell, the Menus and the Task modal property rows (068: the 8 px row gap, also in the planned `TaskProperties.tsx`), so the before-screenshots of every Part are taken at the start of this branch, not at the approval commits.

## Goal

The Owner sees Tags and the high Importance on every Card, filters a Board by one Tag, sets Tags and Importance in the Task modal, and manages Tags in Settings, in the product app.

## Dependencies

- 052 is `done` (or its branch exists): the generated client has the Tag operations and fields.
- 070 is `done` (or its branch exists): the web chain of phases A–D edits the same files (`web/src/i18n/ru.ts`, the planned dictionary, `SettingsPage.tsx` and its override).
- 066, 067 and 068 are `done` (or their branches exist): they edit `theme.ts`, the Board toolbar CSS and `TaskProperties.tsx` with its override.
- Assumed facts:
  - orval generates `web/src/api/gen/endpoints/tags/tags.ts` with `useListTags`, `getListTagsQueryKey`, `createTag`, `updateTag`, `deleteTag` (and their mutation hooks), and the models `Tag` (`id`, `name`, `defaultImportance`, `incompatibleTagIds`, `taskCount`, `createdAt`, `updatedAt`), `Importance`, `TagCreate`, `TagPatch`; `Card.tagIds?`, `Card.effectiveImportance?`, `Task.tagIds?`, `Task.importance?`, `Task.effectiveImportance?`, `TaskPatch.tagIds?`, `TaskPatch.importance?`. If `Importance` is generated as a const object, use its values.
  - `go tool task mockups:fixtures` records the answers listed in `web/mockups/fixtures/requests.json` through the real router at the seed `now` (`internal/httpapi/mockfixtures_test.go`); the fixture API answers a recorded request before it asks the planned data (`web/mockups/src/fixtures/api.ts`).
  - The seed inserts the Tags in name order (052 step 18–19), so on a seeded Instance their ids are 1 «выходной» … 8 «тяжёлое», the order the planned `tagId` uses.
  - `web/mockups/planned/data/plan.ts`, `cycle.ts`, `stats.ts`, `recurrence.ts` import `tagId`, `plannedTags`, `taskTagFields`, `boardPath`, `taskPath` from `data/tags.ts`; `web/mockups/planned/api/plan.ts` and several planned modules import types from `planned/api/tags.ts`; `web/mockups/src/frames/board.ts` and `CardStatesSheet.tsx` import `tagId`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- Card: the Tag row (up to 3 chips in name order, then «+N» with a Tooltip of the rest) and the high Importance icon (P-23, brief 7.3).
- Board Tag filter `?tag=<id>`, combinable with one due chip, counted as an active filter (P-12, P-5, brief 7.1, 7.5, 7.6).
- Task modal rows «Важность» and «Теги», the Tag creation on Enter, the 40-character and 10-Tag errors (P-23, brief 8.1, 8.8); the phase B theme overrides (brief 3.1).
- Settings section «Теги»: the list with details, the edit dialog 9.19, the delete dialog 9.20 with the Task part of the text, the delete at once of an unused Tag (P-23, P-18, brief 10.5).
- The phase B keys in `web/src/i18n/ru.ts`.
- The mockups: new recordings with the phase B fields; every phase B part of the planned overrides, the planned dictionary, the planned API and the planned data moved out or removed; `B` removed from the registry `phases` lists.

## Out of scope

- The Day rule part of the delete text («1 правиле дня», `Tag.dayRuleCount`) and the date suitability — 072 (phase C1). The Cycle part «настройках цикла» (`Tag.usedByCycle`) — 077 (phase D).
- The Recurrence icon, the rows «План» and «Повтор», the chart variables, the section «Цикл» — the web tasks of their phases.
- Search by Tag name: none (P-12). A Tag filter on the Agenda: none (P-12).
- Any change under `api/`, `internal/` (except running the fixture recorder) or `web/src/api/gen/`.
- The `required` lists of the contract — the contract close (078).

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `web/src/features/board/Card.tsx` | modify | A | `CardTags`, the Importance icon |
| `web/src/features/board/Card.module.css` | modify | A | `.tags`, `.tag`, `.importance` from the planned `CardTags.module.css` |
| `web/src/features/board/boardFilter.ts` | modify | A | `parseTag`, the `tagId` option of `filterBoard` |
| `web/src/features/board/useBoardFilter.ts` | modify | A | `tagId`, `setTag`, `filterActive` |
| `web/src/features/board/BoardFilterControls.tsx` | modify | A | the Tag filter `Select` |
| `web/src/features/board/BoardPage.tsx` | modify | A | `useListTags`, the toolbar props |
| `web/src/features/board/Card.test.tsx`, `boardFilter.test.tsx`, `BoardPage.test.tsx` | modify | A | AC-2, AC-3 |
| `web/mockups/planned/src/features/board/Card.tsx` | modify | A | the product Card plus the phase P icon only |
| `web/mockups/planned/src/features/board/{CardTags.module.css,boardFilter.ts,useBoardFilter.ts,BoardFilterControls.tsx,BoardPage.tsx}` | delete | A | phase B only |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | A | `GET /api/v1/tags` of the instances that need it; every answer recorded again |
| `web/src/features/task/TaskProperties.tsx` | modify | B | `TagRows` |
| `web/src/theme/theme.ts` | modify | B | the 3.1 overrides of `SegmentedControl`, `Pill`, `TagsInput`, `MultiSelect` |
| `web/src/features/task/TaskModal.test.tsx` | modify | B | AC-4, AC-5 |
| `web/mockups/planned/src/features/task/TaskProperties.tsx` | modify | B | the product block plus the rows «План» and «Повтор» only |
| `web/mockups/planned/src/theme/theme.ts` | modify | B | the product theme plus the chart variables only |
| `web/src/features/settings/TagsSection.tsx` | create | C | `TagsSection`, `TagRow`, `TagForm`, the delete dialog |
| `web/src/features/settings/tagUse.ts` | create | C | `tagDetails`, `tagUseParts`, `tagUseText` |
| `web/src/features/settings/SettingsPage.tsx` | modify | C | «Теги» in the P-18 order |
| `web/src/features/settings/TagsSection.test.tsx` | create | C | AC-6, AC-7 |
| `web/mockups/planned/src/features/settings/SettingsPage.tsx` | modify | C | the product page plus the section «Цикл» only |
| `web/mockups/planned/src/features/settings/tagUse.ts` | create | C | the product module plus the phase C1 part of the delete text |
| `web/mockups/planned/api/tags.ts` | modify | C | re-exports of the generated types and calls only |
| `web/mockups/planned/data/tags.ts`, `data/index.ts` | modify | C | the phase B gating removed; the data that later phases import kept |
| `web/src/i18n/ru.ts`, `web/mockups/planned/src/i18n/ru.ts` | modify | A, B, C | the phase B keys of each Part move |
| `web/mockups/src/frames/*.ts` | modify | C | `B` removed from `phases` |

Generated (do not edit by hand): `web/mockups/fixtures/recorded/**` (by `go tool task mockups:fixtures`).

## Shots oracle (every Part)

ADR 0008 makes the screenshots of the approved frames the oracle of a web task. Each Part:

1. Before the first edit of the Part, run `go tool task mockups:shots` and copy `web/mockups/__screens__/*.png` into `docs/tasks/071-screens/part-<X>/before/` (git-ignored).
2. After the Part, run it again and copy into `part-<X>/after/`.
3. Compare with `sha256sum` (Git Bash): `(cd before && sha256sum *.png) > before.sum; (cd after && sha256sum -c ../before.sum)`.

A variant of a frame that lists phase B in brief §13 must stay byte-identical. Any other differing PNG is listed in the Report with the field that causes it. Allowed differences:

- after the new recordings (Part A), frames that do not list phase B show the phase B seed data, because the seed writes it once the phase is built (brief §13): the Tag rows, the Importance icon and the Tag filter on the Board frames (23, 24, 27–33, 35, 36, 91, 92, …), the rows «Важность» and «Теги» on the Task modal frames (51–59);
- a field of a later phase whose server task is already on the branch base (for example `isPool`, `planDate` once 053 is built), because the planned overrides render it.

Any other difference is a defect of the move; fix it before the commit. The reviewer and the Owner check the listed differences.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Board | 1–9 | AC-1, AC-2, AC-3 | 13 (≈ 450 lines) |
| B — Task modal | 10–15 | AC-1, AC-4, AC-5 | 7 (≈ 330 lines) |
| C — Settings and cleanup | 16–24 | AC-1, AC-6, AC-7, AC-8 | 13 (≈ 480 lines) |

Commits: `feat(web): Tags and Importance on the Board [task-071 part A]`, `feat(web): Tags and Importance in the Task modal [task-071 part B]`, `feat(web): the Settings section «Теги» [task-071 part C]`.

- After A: the product Board shows the Tag rows, the icon and the Tag filter; the mockups use real recordings with the phase B fields; verify is green.
- After B: the product Task modal edits Tags and Importance; verify is green.
- After C: Settings manages Tags; no phase B code is left under `web/mockups/planned/`; verify is green; the Report is written.

## Steps

Part A — Board

1. Take the before-shots of Part A.
2. Add `{ "method": "GET", "path": "/api/v1/tags" }` to the instances of `requests.json` whose frames ask for Tags (the Board, Task modal and Settings frames), run `go tool task mockups:fixtures`, and check that the recorded `listTags` and Board answers carry the seed.md values (8 Tags in name order; the Card `tagIds` of "Card Tag chips (phase B)"). A difference from seed.md is a question to the Owner (AGENTS.md, Ambiguity: two documents disagree).
3. Move `CardTags`, `MAX_TAG_CHIPS` and the Importance icon into `web/src/features/board/Card.tsx`; the names come from the generated `useListTags`. Move the rules of `CardTags.module.css` into `Card.module.css`; delete the planned CSS file.
4. Rewrite the planned `Card.tsx` as the product Card plus the phase P Recurrence icon only (it re-exports every product name, `web/mockups/src/planned.test.ts`).
5. Move `parseTag`, the `tagId` option of `filterBoard`, `tagId` / `setTag` and the `filterActive` rule into `boardFilter.ts` and `useBoardFilter.ts`; the Tag filter `Select` into `BoardFilterControls.tsx`; `useListTags` and the toolbar props into `BoardPage.tsx`. The product shows the Tag filter on every Board (brief 7.1); drop the mockup guard `planned` (`card.tagIds !== undefined`). Delete the five planned files.
6. Move the keys `board.filter.allTags`, `board.filter.tagFilter`, `card.highImportance`, `card.moreTags` into `web/src/i18n/ru.ts` and out of the planned dictionary.
7. Read `tagIds` as `card.tagIds ?? []` and `effectiveImportance` as optional (contract rule 3).
8. Write the tests of AC-2 and AC-3.
9. Take the after-shots, compare (AC-1); run the Verify lines of Part A.

Part B — Task modal

10. Take the before-shots of Part B.
11. Move `TagRows`, `INHERIT`, `IMPORTANCE_OPTIONS`, `MAX_TAGS`, `TAG_NAME_MAX_LENGTH` and the `task.tagIds` row into `web/src/features/task/TaskProperties.tsx`, with the generated `useListTags`, `getListTagsQueryKey` and `createTag`; keep the 068 gap rule. Rewrite the planned `TaskProperties.tsx` as the product block plus the rows «План» and «Повтор» only.
12. Merge the `phaseB` theme of the planned `theme.ts` into the product theme of `web/src/theme/theme.ts` (both `theme` and `reducedMotionTheme`). Rewrite the planned `theme.ts` as the product theme plus the chart variables only.
13. Move the keys `task.importance`, `task.importanceInherit`, `task.importanceLow`, `task.importanceNormal`, `task.importanceHigh`, `task.tags`, `task.addTag`, `task.tooManyTags`.
14. Write the tests of AC-4 and AC-5.
15. Take the after-shots, compare (AC-1); run the Verify lines of Part B.

Part C — Settings and cleanup

16. Take the before-shots of Part C.
17. Create `web/src/features/settings/tagUse.ts`: `tagDetails(tag, names)`, `tagUseParts(tag): string[]` (the Task part of P-23 in its one/few/many form; a part with 0 is dropped) and `tagUseText(tag)` (the parts joined as `settings.tags.partsComma` / `partsAnd` say). A Tag is used when `tagUseParts` is not empty. A separate module lets the planned override add the phase C1 part until 072.
18. Create `web/src/features/settings/TagsSection.tsx` from `TagsSection`, `TagRow` and `TagForm` of the planned `SettingsPage.tsx`, with the generated Tag calls; render it in `SettingsPage.tsx` before «Архив» (P-18 order).
19. Rewrite the planned `SettingsPage.tsx` as the product page plus the section «Цикл» only; create the planned `tagUse.ts`: the product module plus the phase C1 part (`settings.tags.deleteDayRules`, read from `dayRuleCount ?? 0`), so frame 83 still reads «Тег используется в 6 задачах и 1 правиле дня. Удалить?».
20. Move the keys `settings.tags.*` except `deleteDayRules`, which stays planned for 072.
21. Rewrite `web/mockups/planned/api/tags.ts` as re-exports of the generated types and calls (`Tag`, `Importance`, `TagCreate`, `TagPatch`, `listTags`, `useListTags`, `getListTagsQueryKey`, `createTag`, `updateTag`, `deleteTag`), plus the `PlannedCard`, `PlannedTask`, `PlannedTaskPatch` aliases of the generated `Card`, `Task`, `TaskPatch` and `tagNames`, so the planned modules of later phases keep their imports.
22. In `web/mockups/planned/data/tags.ts` remove `plannedBody` and `plannedAnswer` of phase B and keep every export that another planned module imports (`tagId`, `plannedTags`, `taskTagFields`, `boardPath`, `taskPath`); in `data/index.ts` drop the phase B branch. The recorded `listTags` now answers every frame; when the recording lacks `dayRuleCount` (053 not on the base), `data/index.ts` adds the planned value to the recorded Tags, so frame 83 keeps its C1 part. Remove `B` from every registry `phases` list.
23. Write the tests of AC-6 and AC-7.
24. Take the after-shots, compare (AC-1); run Verify; write the Report.

## Acceptance criteria

- AC-1 (every Part): the shots before and after each Part are byte-identical for the variants of the frames that list phase B: Part A 20 D/L D/D, 21 D/L M/L M/D, 22 D/L, 34 D/L, 39 D/L D/D; Part B 45 D/L, 50 D/L D/D M/L M/D; Part C 80 D/L D/D M/L M/D, 82 D/L, 83 D/L. Every other differing PNG is listed in the Report with its cause, and each cause is one of the allowed differences of "Shots oracle". Oracle: the frames approved by the Owner at `3a65498` and `bee8d71` (ADR 0008), as they render at the start of this branch.
- AC-2 (Part A): a Card with 5 Tags (`выходной`, `дача`, `дом`, `спорт`, `тяжёлое`) shows «выходной», «дача», «дом» and «+2», whose Tooltip reads «спорт, тяжёлое»; a Card without Tags shows no Tag row; the chevrons-up icon with the aria-label «Высокая важность» shows only when `effectiveImportance` is `high`, first in the meta row; a Card whose answer has no `tagIds` renders as before. Oracle: P-23, brief 7.3, frame 39. Proof: `Card.test.tsx`.
- AC-3 (Part A): on the seeded «Дом» Board, `?tag=<дом>` shows «Сделать» «3 из 4» without «Записаться к стоматологу», «В работе» «1 из 1», «Готово» «1 из 1» and the hint «Сбросьте фильтр, чтобы перетаскивать задачи»; with `?due=overdue` too, only Cards that match both show; clearing the filter removes `?tag=` and keeps `?due=`. Oracle: seed.md "Tag filter (phase B)", P-12, P-5. Proof: `boardFilter.test.tsx`, `BoardPage.test.tsx`.
- AC-4 (Part B): «Важность» reads «Высокая» on «Подготовить отчёт за квартал», «Низкая» on «Заменить лампочку в коридоре» and «По тегам» on «Написать ТЗ на лендинг»; choosing «По тегам» sends `updateTask` with `importance: null`, choosing «Высокая» sends `importance: "high"`; an Archived Task shows both rows disabled. Oracle: seed.md "Importance (phase B)", P-23, brief 8.1. Proof: `TaskModal.test.tsx`.
- AC-5 (Part B): on «Написать ТЗ на лендинг» («работа») typing «д» suggests «выходной», «дача», «дом», «здоровье» in this order; Enter on «Дом» attaches «дом» without `createTag`; Enter on a new name sends `createTag {name}` and then `updateTask` with the old and new Tag ids; a 41-character name shows «Слишком длинное значение» and sends nothing; with 10 Tags the field shows «Не больше 10 тегов». Oracle: P-23, brief 8.8, frame 45. Proof: `TaskModal.test.tsx`.
- AC-6 (Part C): the section «Теги» lists the 8 seed Tags in name order with the details «Важность по умолчанию: Высокая» on «здоровье» and «Несовместим с тегами: спорт, тяжёлое» on «нет сил»; a row click opens «Редактировать тег» with «нет сил», «Нет» and the pills «спорт», «тяжёлое»; saving a changed name only sends `updateTag {name}`; a 409 `name_taken` shows «Тег с таким названием уже есть» under «Название». Oracle: seed.md "Tags (phase B)", brief 9.19, 10.5, P-23. Proof: `TagsSection.test.tsx`.
- AC-7 (Part C): the trash of «дом» (5 Tasks) opens «Тег используется в 5 задачах. Удалить?»; of «здоровье» «… в 1 задаче …»; of «тяжёлое» «… в 3 задачах …»; «Удалить» sends `deleteTag`; the trash of «нет сил» (no Task) sends `deleteTag` at once, with no dialog. Oracle: P-23 (one/few/many forms; an unused Tag is deleted at once), seed.md "Tag use (phase B)", brief 9.20. Proof: `TagsSection.test.tsx`.
- AC-8 (Part C): no file under `web/mockups/planned/src/features/board/` except `Card.tsx` (phase P) and the C1 overrides of 047 exists; the planned dictionary holds no phase B key except `settings.tags.deleteDayRules`; no registry entry lists `B`; `web/mockups/planned/api/tags.ts` declares no type or call of its own. Oracle: ADR 0008 (the web task moves and deletes the overrides of its phase). Proof: `git diff --stat`, `grep`.

## Verify

Every Part:

```
go tool task verify
go tool task mockups:shots
```

Part A also runs `go tool task mockups:fixtures` before them.

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` or `web/src/api/gen/` changed; `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report lists, per Part, the PNG hash comparison of AC-1: the count of equal files and every differing file with its cause.
- Every UI string of the phase is in `web/src/i18n/ru.ts`; no Cyrillic outside it (`npm run check:cyrillic` runs in verify).

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments, drop the "planned", "mockup guard" and "task 046" wording in the product copy.
- A planned override keeps the inserts of the other phases byte for byte, so their frames look the same.
- Planned fields stay optional in the web code until the contract close: `card.tagIds ?? []`, `task.importance ?? null`.
- The recordings come from the server on the branch base. If that base already has a later server task (053 and later), the recordings carry its fields and the planned overrides render them on frames that do not list the phase; this is an allowed difference, listed in the Report.
- The Tag filter shows on every Board, as brief 7.1 says; with no Tag its dropdown is empty. Record it under Decisions.
- `Tag.taskCount` counts Archived Tasks too (F-6); the delete text uses it as it comes.
- Restart `go tool task mockups` after adding or deleting an override file: the running server does not pick it up (045 Follow-ups).
- Work the Parts in order, one commit each; do not ask before starting them.
