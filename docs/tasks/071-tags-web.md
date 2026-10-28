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

## Report

### What changed

Part A — Board (`6834aa9`):

- `web/src/features/board/Card.tsx`: `CardTags` (up to `MAX_TAG_CHIPS` = 3 chips in name order, then «+N» with a Tooltip of the rest) and the chevrons-up Importance icon, first in the meta row, only for `effectiveImportance === 'high'`. Both are exported, so the planned Card reuses them. The Tag names come from the generated `useListTags`. `card.tagIds ?? []` and an absent `effectiveImportance` render the Card as before (contract rule 3).
- `web/src/features/board/Card.module.css`: `.importance`, `.tags`, `.tags[data-after-meta]` and `.tag`, moved byte for byte from the planned `CardTags.module.css`.
- `boardFilter.ts`: `parseTag` and the `tagId` option of `filterBoard`. A Card without the Tag still counts in its Column total but is hidden. `useBoardFilter.ts`: `tagId`, `setTag` (writes `?tag=` with replace and keeps the other parameters), and `filterActive` now counts the Tag filter too. `BoardFilterControls.tsx`: the 160 px pill `Select` «Все теги», 16 px after the chips, searchable and clearable. `BoardPage.tsx`: `useListTags` and the new toolbar props.
- `web/src/i18n/ru.ts`: `board.filter.allTags`, `board.filter.tagFilter`, `card.highImportance`, `card.moreTags`.
- Mockups: `requests.json` asks for `GET /api/v1/tags` on the `seed` and `settings-linked` Instances, and the fixtures are recorded again (`go tool task mockups:fixtures`). The recorded `listTags` answer has 8 Tags in name order with ids 1–8, the defaults and incompatible Tags of seed.md, `taskCount` 1/1/5/1/0/6/0/3 and `dayRuleCount` 1/1/0/0/0/1/0/0. The Board Cards carry the `tagIds` of seed.md "Card Tag chips" and the high Importance of seed.md "Importance".
- Planned overrides: the planned `Card.tsx` is now the product Card plus the phase P Recurrence icon. These planned files are deleted: `CardTags.module.css`, `boardFilter.ts`, `useBoardFilter.ts`, `BoardFilterControls.tsx`, `BoardPage.tsx`. The four phase B keys are out of the planned dictionary.

Part B — Task modal (`9ab0a31`):

- `web/src/features/task/TaskProperties.tsx`: `TagRows` (exported), `INHERIT`, `IMPORTANCE_OPTIONS`, `MAX_TAGS`, `TAG_NAME_MAX_LENGTH`.
  - «Важность» is a `SegmentedControl`. «По тегам» saves `importance: null`.
  - «Теги» is a `TagsInput` that suggests the Tags not attached yet. Enter on a known name (case ignored) attaches that Tag. Enter on a new name sends `createTag`, then `updateTask` with all the ids. The field shows the 40-character error and the 10-Tag error.
  - The rows sit between «Срок» and «Не напоминать», inside the 068 `Stack gap={8}`. They always render, and `task.importance ?? null` reads as «По тегам».
- `web/src/theme/theme.ts`: the brief 3.1 overrides of `SegmentedControl`, `Pill`, `TagsInput` and `MultiSelect` are now in the base theme, so `theme` and `reducedMotionTheme` both have them.
- `web/src/i18n/ru.ts`: `task.importance`, `importanceInherit`, `importanceLow`, `importanceNormal`, `importanceHigh`, `tags`, `addTag`, `tooManyTags`.
- Mockups: the planned `TaskProperties.tsx` is the product block plus «Повтор» and «План», and it renders the product `TagRows`. The planned `theme.ts` is `export *` of the product theme plus the phase E chart variables. The task keys are out of the planned dictionary.

Part C — Settings and cleanup:

- `web/src/features/settings/tagUse.ts`: `NO_IMPORTANCE`, `IMPORTANCE_LABELS`, `tagDetails`, `tagUseParts` and `tagUseText(tag, parts = tagUseParts(tag))`. `tagUseParts` gives the Task part in its one/few/many form and drops a 0.
- `web/src/features/settings/TagsSection.tsx`: `TagsSection`, `TagRow` and `TagForm`, moved from the planned page. They use the generated `useListTags`, `updateTag` and `deleteTag`. A Tag with an empty `tagUseParts` is deleted at once. `SettingsPage.tsx` renders the section after «Уведомления» and before «Архив» (P-18).
- `web/src/i18n/ru.ts`: `settings.tags.*` except `deleteDayRules`.
- Mockups:
  - The planned `SettingsPage.tsx` is the product page plus «Цикл».
  - The new planned `tagUse.ts` adds the phase C1 Day rule part (`dayRuleCount ?? 0`, `settings.tags.deleteDayRules`). Frame 83 still reads «Тег используется в 6 задачах и 1 правиле дня. Удалить?».
  - `planned/api/tags.ts` only re-exports the generated calls and types, plus `tagNames`.
  - `planned/data/tags.ts` has no `plannedBody` or `plannedAnswer` now.
  - `data/index.ts` has no phase B branch. Its `plannedAnswer` gives `listTags` only to C1, E and D frames without a recording.
  - No registry entry lists `B`: 22, 34 and 45 have no `phases`, and 20, 21, 39, 46, 47, 50, 80, 82 and 83 keep their other phases.
- Tests: `TagsSection.test.tsx` (AC-6, AC-7).

### Decisions

- The Tag filter shows on every Board (brief 7.1). Without Tags its dropdown is empty. The mockup guard `planned` is gone. While `listTags` loads, the Select shows with no options.
- The recorder setup: on this base the recorder failed. Phase P (057) is built, so completing «Оплатить коммунальные услуги» in the `agenda-completed` setup made a second Task with the same Title, and `ids.json` cannot hold a name twice. Now the setup first sends `PATCH {recurrence: null, version: 1}` to that Task in `requests.json`. Frame 12 does not change: `agenda-completed/get_agenda.json` is byte-identical to the earlier recording, and the copy (Deadline 2026-11-13) is outside the Agenda anyway. No file under `internal/` changed.
- `listTags` is recorded for `seed` and `settings-linked`, the Instances that the Board, Task modal and Settings frames use. `task-archived` and `task-conflict` are used only in the overrides of frames 48 and 54. `fresh` serves frame 17 (phase E) and the empty Agenda.
- The recording already has `dayRuleCount` because 053 is on the base. So `data/index.ts` adds no planned value to the recorded Tags; step 22 asks for one only without 053.
- `planned/api/tags.ts` leaves out the aliases `PlannedCard`, `PlannedTask` and `PlannedTaskPatch` that step 21 names. After Parts A and B no module imports them, and AC-8 forbids a type of its own. `tagNames` stays because DayPlanPage, DayRulesDialog and StatsPage import it.
- Test support: `web/src/test/msw/handlers.ts` answers `GET /api/v1/tags` with `[]` by default, because every Board, Task modal and Settings render now asks for the Tags. The tests read the seed Tags from `web/src/test/fixtures/tags.json`: the recorded seed answer without the C1/D fields. It is JSON because `check:cyrillic` checks `src/**/*.ts`.
- `TagsSection` writes the `Section` markup inline (Box > Title order 2 > Stack gap 12 mt 12), as 070 did for `ArchiveSection`. `IMPORTANCE_LABELS` lives in `tagUse.ts` because `tagDetails` uses it.
- The page-level AC-3 test is in `BoardPage.test.tsx`, as the AC says. It reads the URL from `router.state.location` instead of the probe of `BoardSearch.test.tsx`.

### Deviations

- Files beyond the Files table, one line each. Each fixes an import of moved code:
  - `web/mockups/planned/features/plan/DayPlanPage.tsx` (Part A) imported the deleted `CardTags.module.css`. It now takes the same `.tag` rule from `@product/features/board/Card.module.css`.
  - `web/mockups/planned/src/features/board/MobileBoard.tsx` (Part A) imported the deleted planned `./boardFilter`. It now imports `@product/features/board/boardFilter`.
  - `web/mockups/planned/features/plan/DayRulesDialog.tsx` (Part C) called the planned `useListTags({ enabled })`. The generated hook takes `useListTags({ query: { enabled } })`.
  - Test support only: `web/src/test/msw/handlers.ts` and the new `web/src/test/fixtures/tags.json`.
- AC-1 does not hold byte for byte for every file. `go tool task mockups:shots` is not deterministic for some dialog, popover and loading frames, as 069 and 070 found. In this task, 45 D/L switches between two states on unchanged code: `9db359ad` in Part B `before` and `after` and in Part C `after`, but `c6ec3416` in Part B `after2` (a second run on the Part B commit). The two differ by 37 pixels inside the suggestion dropdown. The comparison per Part is under "AC-1 hash comparison".
- Budget, production lines (`requests.json` and the task index included):

  | Part | Production files | Production lines | Test files | Test lines | Other |
  |---|---|---|---|---|---|
  | A | 17 | +230 / −522 | 5 | +393 | 18 regenerated recordings |
  | B | 6 | +205 / −226 | 1 | +184 | — |
  | C | 15 | +483 / −546 | 1 | +225 | — |

  Each Part stays under 1 000 production lines.

### AC-1 hash comparison

Per Part: run `go tool task mockups:shots` before the first edit and after the Part, then `(cd before && sha256sum *.png) > before.sum; (cd after && sha256sum -c ../before.sum)`. The folders are `docs/tasks/071-screens/part-<X>/` (git-ignored). Part B also has `after2`, a second run on the Part B commit. The Part C `before` folder is that `after2` run: it ran on the Part C base, before the first edit of Part C.

The phase B variants of AC-1, short hashes before → after:

| Frame | Part A | Part B | Part C |
|---|---|---|---|
| 20 D/L, D/D | `b662433f`, `123ec70e` equal | equal | equal |
| 21 D/L, M/L, M/D | `597ecb02`, `f85751f1`, `b7e12981` equal | equal | equal |
| 22 D/L | `9d6d0a49` equal | equal | equal |
| 34 D/L | `9c325d3d` → `daad2fdc` (cause below) | equal | equal |
| 39 D/L, D/D | `db5145e7`, `a7bc5f0f` equal | equal | equal |
| 45 D/L | `cc180a08` → `9db359ad` (cause below) | `9db359ad` equal | `c6ec3416` → `9db359ad` (nondeterministic, see Deviations) |
| 50 D/L, D/D, M/L, M/D | equal | `c54483bb`, `c64bcea4`, `90677153`, `17314720` equal | equal |
| 80 D/L, D/D, M/L, M/D | equal | equal | `2770f077`, `12291429`, `fd3ce2e0`, `8edaeab2` equal (the hashes 070 reported) |
| 82 D/L, 83 D/L | equal | equal | `5b32d2a5`, `f28f2b2b` equal |

Part A: 84 = 84 files, 54 equal, 30 differ:
- The Board frames that do not list phase B: 23, 24, 27, 28, 29 D/L, 29 M/L, 30, 31, 32, 33, 35, 36, 41 (over «Ремонт»), 91, 92.
  - They now show the seed Tag rows, the high Importance icon and the Tag filter. The recordings carry these since 052 (allowed difference 1).
  - They also show later-phase fields that the recordings now carry and that the planned Column and Card overrides render (allowed difference 2): `isPool` (053) as the Pool icon and `hasRecurrence` (057) as the Recurrence icon.
- 34 D/L (lists B): 165 pixels change in two 12 px bands, at the «Сделать» header and at the meta row of «Оплатить коммунальные услуги».
  - These are the Pool icon (`isPool`, 053) and the Recurrence icon (`hasRecurrence`, 057). The recorded «Дом» Board now carries both fields. This is allowed difference 2.
  - Frame 21 shows the same Board, lists C1 and P, and is byte-identical.
- 45 D/L, 46 D/L: the recorded Tasks carry `recurrence` (057) and `planDate` (053). So the planned rows «Повтор» and «План» now render on frames that do not list P or C1 (allowed difference 2).
- The Task modal frames 48, 51, 52, 53, 54, 55, 56, 57, 58, 59 show the rows «Важность» and «Теги» (allowed difference 1) and «Повтор» and «План» (allowed difference 2).
- 18 D/L (18 pixels in the header) and 81 D/L: nondeterministic.
  - Both are in the set 069 measured.
  - In 81, the Part B `before` run on the same code differs from Part A `after`.

Part B: 84 = 84 files, 76 equal, 8 differ: 18, 25, 27, 31, 56, 57, 58, 81. None is a frame of this Part, and each one changes between runs on unchanged code:
- 18 and 27: Part B `after2` matches Part A `after`, but Part B `after` does not.
- 25, 31, 56, 58 and 81: Part B `before` differs from Part A `after` on the same code.
- 57: three different hashes in Part A `after`, Part B `after` and Part C `after`, and Part C changed no Task modal code.

Part C: 84 = 84 files, 76 equal, 8 differ: 25, 30, 31, 32, 40, 45, 57, 58. These are the same nondeterministic dialog, loading and popover frames, and Part C changed no Board or Task modal code:
- 40: 9 pixels.
- 45: back to its Part B `after` hash.
- 25, 30, 31, 32, 57 and 58: in the set that 069 and 070 measured.

### Follow-ups

- As in 069 and 070: make `mockups:shots` deterministic for dialog, popover, dropdown and loading frames (45, 57 and 18 change between runs), so that a byte comparison can prove a move.
- The clear button of the Tag filter has no aria-label. This is the Mantine default, and the approved override passes none. Brief §15 asks for a label on every control, so the Owner must decide the UI copy.
- Until 072, product Settings deletes a Tag at once, with no dialog, when the Tag has no Task but has a Day rule. The Day rule part is phase C1, and 072 moves the part from the planned `tagUse.ts` into the product.

### Acceptance criteria and oracles

The task-reviewer runs on the implementation model, so no criterion uses it as its oracle.

| AC | Oracle | Proof |
|---|---|---|
| AC-1 | The frames approved by the Owner at `3a65498` (20, 21, 22, 34, 39) and at `bee8d71` (45, 50, 80, 82, 83), as they render at the start of the branch (ADR 0008). | The folders `docs/tasks/071-screens/part-{A,B,C}/{before,after}` and `part-B/after2` (git-ignored); the hash table and the cause of each differing file above. |
| AC-2 | P-23: up to 3 chips, then «+N»; one icon for a high effective Importance. Brief 7.3: the Tag row under the meta row, the icon first. Frame 39, approved at `3a65498`, is byte-identical. | `Card.test.tsx` 'AC-2 Tag row and Importance icon': the chips «выходной», «дача», «дом», «+2» and the Tooltip «спорт, тяжёлое». No Tag row for `[]` or for an answer without `tagIds`. The «Высокая важность» icon is the first meta item and has `.importance`. It shows only for `high`: not for `low`, `normal` or a missing value. The meta rows of the other Cards stay the same. |
| AC-3 | seed.md "Tag filter (phase B)" and "Card Tag chips (phase B)", P-12, P-5. The recorded `listTags` and Board answers match seed.md (Part A step 2). | `boardFilter.test.tsx` 'AC-3 keeps the Cards of one Tag': «Сделать» 3 of 4, «В работе» 1, «Готово» 1, and «Записаться к стоматологу» is hidden. With `due: 'overdue'` only «Оплатить коммунальные услуги» shows. A Card without `tagIds` never matches. Edge cases of `parseTag`. `BoardPage.test.tsx` 'AC-3 Tag filter': `?tag=3` shows «3 из 4», «1 из 1», «1 из 1» and the hint. «Просрочено» adds `?due=overdue` and leaves one Card. The clear button removes `?tag=` and keeps `?due=overdue`. 'Tag filter picks one Tag from the list': the placeholder «Все теги», the 8 options in name order, and a pick writes `?tag=4`. |
| AC-4 | seed.md "Importance (phase B)". P-23: the four values; «По тегам» = inherit. P-13: an Archived Task is read-only. Brief 8.1. `api/openapi.yaml` `TaskPatch.importance` (nullable `Importance`). | `TaskModal.test.tsx` 'AC-4 importance segmented control': «Высокая», «Низкая» and «По тегам» on the three seed Tasks, and the options in order. «По тегам» sends `{importance: null, version: 1}`; «Высокая» sends `{importance: 'high', version: 2}`. 'AC-4 archived Task shows both rows disabled'. |
| AC-5 | P-23: Enter on a new name creates the Tag; 1–40 characters; at most 10 Tags. Brief 8.8. Frame 45, approved at `bee8d71`, is byte-identical in Part B. `api/openapi.yaml` `createTag` and `TaskPatch.tagIds` (maxItems 10). | `TaskModal.test.tsx` 'AC-5 tags input suggests, attaches and creates': «д» suggests «выходной», «дача», «дом», «здоровье». «Дом» + Enter sends `{tagIds: [6, 3]}` and no `createTag`. «отпуск» + Enter sends `createTag {name: 'отпуск'}`, then `{tagIds: [6, 3, 9]}`. A 41-character name shows «Слишком длинное значение» and sends nothing. 'AC-5 at most 10 tags': «Не больше 10 тегов». |
| AC-6 | seed.md "Tags (phase B)". Brief 9.19 and 10.5. P-23: names are unique, case ignored. P-18: the section order. `api/openapi.yaml` `updateTag` (409 `name_taken`). | `TagsSection.test.tsx`. 'AC-6 lists the seed Tags with their details': the order Уведомления < Теги < Архив; 8 rows in name order; «Важность по умолчанию: Высокая» on «здоровье» and «Несовместим с тегами: спорт, тяжёлое» on «нет сил». 'AC-6 edit dialog saves the changed name only': «Редактировать тег» with «нет сил», «Нет» checked and the pills «спорт», «тяжёлое»; the save sends PATCH `/tags/5` `{name: 'без сил'}`. 'AC-6 a taken name shows the field error': «Тег с таким названием уже есть» is the accessible description of «Название». |
| AC-7 | P-23: the one/few/many forms; an unused Tag is deleted at once. seed.md "Tag use (phase B)". Brief 9.20. | `TagsSection.test.tsx` 'AC-7 delete asks for a used Tag and deletes an unused one at once': «… в 1 задаче …» for «здоровье», «… в 3 задачах …» for «тяжёлое», and «Тег используется в 5 задачах. Удалить?» for «дом». «Удалить» sends DELETE `/tags/3`. «нет сил» sends DELETE `/tags/5` with no dialog. Frame 83, with the planned C1 part, is byte-identical. |
| AC-8 | ADR 0008: the web task moves and deletes the overrides of its phase. | `git diff --stat 24f4f97..HEAD` shows the five planned board files deleted. `web/mockups/planned/src/features/board/` holds only `Card.tsx` (phase P) and the 047 overrides `CardMenu.tsx`, `Column.tsx`, `ColumnMenu.tsx`, `MobileBoard.tsx`, `PoolIcon.module.css`. In the planned `ru.ts`, a grep finds none of `allTags`, `tagFilter`, `highImportance`, `moreTags`, `importanceInherit`, `tooManyTags`, `addTag`, `nameTaken`, `deleteTasks`; `deleteDayRules` is the only phase B key left. A grep in `web/mockups/src/frames` finds no `phases` list with `'B'`. `planned/api/tags.ts` exports only the generated re-exports and `tagNames`. |

Verify:
- `go tool task mockups:fixtures` (Part A) passes.
- `go tool task verify` passes after each Part; after Part C it runs 67 web test files with 419 tests.
- `go tool task mockups:shots` writes 84 PNGs after each Part.
- No file under `api/`, `internal/` or `web/src/api/gen/` changed. `web/mockups/fixtures/recorded/**` changed only through the recorder.
