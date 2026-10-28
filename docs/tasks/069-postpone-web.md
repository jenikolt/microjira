# 069 — Postpone from the web

## Context

P-7 (phase R) adds **Postpone** to the web app: «Перенести срок» with «На завтра», «На понедельник», «Через неделю» in the Card ⋯ menu (P-5), the Agenda row ⋯ menu (P-8) and the Task modal ⋯ menu (P-15). Phase R has no server task: `updateTask` with `deadlineDate`, the kept `deadlineTime` and `version` already keeps the time of day, recomputes `deadlineAt` and re-arms the Reminders (051, Context).

Task 045 Part B drew the phase as planned overrides in the mockup app (ADR 0008), approved by the Owner on 2026-10-25 at `dc848f5`:

- `web/mockups/planned/src/features/board/CardMenu.tsx`: `PostponeTask`, `postponeTargets` and `PostponeItems` (a desktop `Menu.Sub` of 180 px, a `Menu.Label` with three inline items on a touch layout), shown right after «Открыть» for a Task with a Deadline that is not Completed. The same override also holds the phase C1 item «В план…» (task 047 Part B), which stays planned here.
- `web/mockups/planned/src/features/agenda/AgendaRow.tsx`: the ⋯ on every row (brief 12.1 #16), «Готово» only with a Final column, then `PostponeItems`. Phase R only.
- the keys `postpone.title`, `postpone.tomorrow`, `postpone.nextMonday` in the planned dictionary `web/mockups/planned/src/i18n/ru.ts`; «Через неделю» is the product key `deadline.inWeek`.

The Task modal ⋯ menu (`web/src/features/task/TaskModal.tsx`, brief 8.1) has no frame in brief §13 and no override; 045 left it to this task (045 Report, Follow-ups).

This is the first web task of the planning phases. Every web task of phases A–D moves the planned overrides of its phase into the product modules they replace (ADR 0008) and proves with `go tool task mockups:shots` before and after the move that the frames still look the same. Phase R has no server data, so no fixture is recorded again and every frame must stay byte-identical.

## Goal

The Owner moves a Deadline to tomorrow, the next Monday or a week from today from the Card, Agenda row and Task modal ⋯ menus, with the time of day kept, in the product app.

## Dependencies

- 045 is `done` (the approved frames 11, 29, 35). No server task: phase R uses only `updateTask`.
- Assumed facts:
  - `web/src/features/task/deadlinePresets.ts` `deadlinePresets(timeZone, now)` returns the P-7 presets in the order today, tomorrow, next Monday, a week from today; `useOwnerTimeZone` comes from `web/src/features/settings/ownerTimeZone`.
  - `web/src/features/agenda/AgendaRow.tsx` holds `AgendaRow` and `AgendaRowMenu`; v1 renders the ⋯ only when `item.hasFinalColumn !== false` and a 28 px spacer otherwise.
  - `web/src/features/task/TaskModal.tsx` renders the modal ⋯ `Menu` (width 220): «Переместить в проект…», «В архив» (Completed only), divider, «Удалить»; an Archived Task shows only «Удалить».
  - The mockup build resolves `web/mockups/planned/src/<path>` in place of `web/src/<path>`; `web/mockups/src/planned.test.ts` checks that an override exports every name of the module it replaces. Frame entries in `web/mockups/src/frames/*.ts` list their planned `phases`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- `PostponeItems` and its helpers in the product `CardMenu.tsx`; the item in the Card ⋯ menu (desktop and touch).
- The Agenda row ⋯ on every row, «Готово» only with a Final column, then «Перенести срок».
- «Перенести срок» first in the Task modal ⋯ menu (brief 8.1), only for a Task with a Deadline that is neither Completed nor Archived.
- The phase R keys in `web/src/i18n/ru.ts`.
- The planned overrides: `AgendaRow.tsx` deleted; `CardMenu.tsx` reduced to the product module plus the phase C1 item; the phase R keys removed from the planned dictionary; `R` removed from the registry `phases` lists.
- Tests for the three menus.

## Out of scope

- «В план…» and every other planned item — the web tasks of their phases (C1: 072).
- The Bot buttons «На завтра», «Через 1 ч», «Через неделю» — server, done (026) or 055.
- Any server, spec or generated change.
- Tasks 066 and 067 (header glass, the sub-menu blur): their own tasks.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/board/CardMenu.tsx` | modify | `PostponeTask`, `postponeTargets`, `PostponeItems`; the item after «Открыть» |
| `web/src/features/board/CardMenu.test.tsx` | modify | AC-2 |
| `web/src/features/agenda/AgendaRow.tsx` | modify | the ⋯ on every row, `PostponeItems` after «Готово» |
| `web/src/features/agenda/AgendaPage.test.tsx` | modify | AC-3 |
| `web/src/features/task/TaskModal.tsx` | modify | «Перенести срок» first in the ⋯ menu |
| `web/src/features/task/TaskModal.test.tsx` | modify | AC-4 |
| `web/src/i18n/ru.ts` | modify | `postpone.*` |
| `web/mockups/planned/src/features/board/CardMenu.tsx` | modify | the product module plus the phase C1 item only |
| `web/mockups/planned/src/features/agenda/AgendaRow.tsx` | delete | phase R only |
| `web/mockups/planned/src/i18n/ru.ts` | modify | the `postpone` keys removed |
| `web/mockups/src/frames/agenda.ts`, `board-menus.ts` | modify | `R` removed from `phases` |

Generated (do not edit): none.

## Steps

1. On the branch start, run `go tool task mockups:shots` and copy `web/mockups/__screens__/*.png` into `docs/tasks/069-screens/before/` (git-ignored).
2. Move `PostponeTask`, `postponeTargets` and `PostponeItems` from the planned `CardMenu.tsx` into `web/src/features/board/CardMenu.tsx` with relative imports, and the item right after «Открыть» for a Card with a Deadline that is not Completed.
3. Rewrite the planned `CardMenu.tsx` as the product module plus the phase C1 insert only: it imports `PostponeItems` and the rest from `@product/…` and re-exports every product name (`planned.test.ts`).
4. Move the Agenda row of the planned `AgendaRow.tsx` into `web/src/features/agenda/AgendaRow.tsx` (import `PostponeItems` from `../board/CardMenu`); delete the planned file.
5. In `TaskModal.tsx` render `PostponeItems` first in the ⋯ menu (desktop `Menu.Sub`, touch inline as 9.15), only for a Task with a Deadline that is neither Completed nor Archived; a pick updates the Task with its current `version` and refreshes the queries as the Card menu does. If the open modal autosave holds a newer `version` than the query cache, use the version the modal holds; record the choice under Decisions.
6. Move `postpone.title`, `postpone.tomorrow`, `postpone.nextMonday` into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
7. Remove `R` from the `phases` of the frames 11, 29 and 35.
8. Write the tests of AC-2 to AC-4.
9. Run `go tool task mockups:shots`, copy the PNGs into `docs/tasks/069-screens/after/`, compare (AC-1); run Verify; write the Report.

Commit: `feat(web): Postpone from the Card, Agenda and Task modal menus [task-069]`.

## Acceptance criteria

- AC-1: `go tool task mockups:shots` writes the same set of PNGs before and after the move, and every PNG is byte-identical (`sha256sum` of `before/` and `after/`); 11 D/L, 29 D/L, 29 M/L and 35 D/L among them. Oracle: the frames approved by the Owner at `dc848f5` (ADR 0008: screenshots of both commits, taken by the same command).
- AC-2: the Card ⋯ menu of a Card with a Deadline that is not Completed shows «Перенести срок» right after «Открыть»; a Completed Card and a Card without a Deadline show none. A pick of «На завтра» on «Обновить презентацию для клиента» (Deadline D-1 15:00, seed.md; now Wed 2026-10-14 11:00 Moscow) sends `updateTask` with `deadlineDate` 2026-10-15, `deadlineTime` "15:00" and the Card `version`; «На понедельник» sends 2026-10-19, «Через неделю» 2026-10-21. Oracle: P-7 (phase R), brief 9.3, 9.15. Proof: `CardMenu.test.tsx`.
- AC-3: every Agenda row shows the ⋯; a row whose Project has no Final column shows «Перенести срок» but not «Готово». Oracle: P-8 (phase R), brief 9.4, 12.1 #16. Proof: `AgendaPage.test.tsx`.
- AC-4: the Task modal ⋯ menu shows «Перенести срок» first for a Task with a Deadline that is neither Completed nor Archived, and not otherwise; a pick keeps the time of day. Oracle: P-15 and P-7 (phase R), brief 8.1, 9.15; the reviewer (no frame). Proof: `TaskModal.test.tsx`.
- AC-5: `web/mockups/planned/src/features/agenda/AgendaRow.tsx` does not exist; the planned `CardMenu.tsx` holds no phase R code; no `postpone` key is in the planned dictionary. Oracle: ADR 0008 (the web task moves and deletes the overrides of its phase). Proof: `git diff --stat`, `grep`.

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/`, `web/src/api/gen/` or `web/mockups/fixtures/` changed.
- The Report lists the PNG hash comparison of AC-1 (count of equal files, list of differing files: none expected).

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments, but drop the "planned" and "task 045" wording in the product copy.
- The planned override keeps the phase C1 insert byte for byte; only its phase R part goes, so frame 29 still shows «В план…» in the mockups.
- The Task modal item has no frame: its look follows 9.15 and the Card menu; the reviewer checks it.
- A test uses the fake clock and the Owner zone of the existing menu tests; never `Date.now()` in an assertion.

## Report

### What changed

- `web/src/features/board/CardMenu.tsx`: `PostponeTask`, `postponeTargets` and `PostponeItems` moved from the planned override (relative imports, comments kept, the "planned" and "task 045" wording dropped). «Перенести срок» shows right after «Открыть» for a Card with a Deadline that is not Completed: a desktop `Menu.Sub` of 180 px, a `Menu.Label` with three inline items on a touch layout (brief 9.3, 9.15).
- `web/src/features/agenda/AgendaRow.tsx`: the Agenda row of the planned override. Every row shows the ⋯ and the 28 px spacer is gone. «Готово» shows only with a Final column, then `PostponeItems` (brief 9.4, 12.1 #16).
- `web/src/features/task/TaskModal.tsx`: «Перенести срок» is the first item of the ⋯ menu, only for a Task with a Deadline that is neither Completed nor Archived (brief 8.1, 9.15). It is a desktop `Menu.Sub` or touch inline items, like the Card menu.
- `web/src/i18n/ru.ts`: `postpone.title`, `postpone.tomorrow`, `postpone.nextMonday`. «Через неделю» stays `deadline.inWeek`.
- Planned overrides (ADR 0008): `web/mockups/planned/src/features/agenda/AgendaRow.tsx` is deleted. The planned `CardMenu.tsx` is now the product menu plus the phase C1 item «В план…» only: it imports `PostponeItems` from `@product/…` and re-exports `PostponeItems` and `PostponeTask` (`planned.test.ts` passes). The `postpone` keys are gone from the planned dictionary. `R` is removed from the `phases` of frames 11, 29 and 35.
- Tests: `CardMenu.test.tsx` (AC-2, desktop and touch), `AgendaPage.test.tsx` (AC-3, plus a pick that keeps the time), `TaskModal.test.tsx` (AC-4).

### Decisions

- Task modal version (Step 5): the modal pick goes through the modal autosave, `autosave.save({ deadlineDate, deadlineTime })`, not through a direct `updateTask`. The patch queues behind a field save that is still on the wire. It sends the `version` the modal holds: a 409 base version, or else the newest one in the cache. It applies the Deadline at once and refreshes the Task, the Board, the Agenda and the Projects like every field save (A-14.3). For this, `PostponeItems` takes an optional `onPostpone(date)`. Without that prop, the Card and the Agenda row keep the direct `updateTask` of the approved override, with the `version` of the Card or the row. The test proves it: the second pick sends `version: 2` after the first save.
- Comments in product code may not use Cyrillic (`check:cyrillic`, A-14.9). The moved comments therefore name the item by its key, `postpone.title`, not by «Перенести срок».
- `postponeTargets` stays unexported, as it was in the override.

### Deviations

- AC-1 (byte-identical PNGs) does not hold for every file. The cause is that `go tool task mockups:shots` is not deterministic: it already differs from run to run on the unchanged base code. Evidence, all hash lists in `docs/tasks/069-screens/sha256-*.txt`:
  - Base code (the branch start, sources restored with `git checkout`), three runs: `before` against `base1` differs in 10 PNGs, `base1` against `base2` in 8, `before` against `base2` in 13. Over those runs, 16 frame variants change their bytes and 68 stay stable. All 16 are dialogs, modals, popovers or the drawer: 02, 17, 18, 30, 31, 32, 40, 41, 45, 50 D/D, 53, 56, 57, 58, 81, 94.
  - Final comparison, `before/` against `after/`: the same set of 84 PNGs. 75 are byte-identical and 9 differ: 02, 17, 18, 30, 45, 50 D/D, 56, 57, 58. All 9 also changed on the base code alone. A pixel diff shows small deltas (for example 02: 4 px, max channel delta 35; 17: 10 px, max 12; 50 D/D: max 24 over the modal area). For 6 of the 9 (02, 17, 18, 30, 45, 50 D/D), the `after` hash is one that a base run also produced. 56, 57 and 58 had 2 or 3 different hashes in the three base runs alone, and their `after` hash is one more variant.
  - The phase R frames 11 D/L, 29 D/L, 29 M/L and 35 D/L are byte-identical to `before` in the final set, and in 7 of 8 changed-code runs. In one run, 35 D/L differed (31 363 px). Three more runs of `node mockups/scripts/shots.ts` on the same build gave the `before` hash `e41a88ae3b64…` again, so that single run was a flake of the hover step.
- `web/src/features/task/MoveToProjectDialog.test.tsx` (not in the Files table): its 'menu entries' test lists the whole Card menu of «Написать ТЗ на лендинг», a Card with a Deadline. The test now expects «Перенести срок» after «Открыть».
- Budget: about 160 hand-written production lines added and 400 removed. Well under the budget.

### Follow-ups

- Make `mockups:shots` deterministic for dialog, modal and drawer frames, for example by waiting for transitions to end or turning them off in the frame build. Until then, a byte comparison of every PNG cannot prove a move. The web tasks 070–078 have the same proof step.

### Acceptance criteria and oracles

| AC | Oracle | Proof |
|---|---|---|
| AC-1 | The frames 11, 29, 35 approved by the Owner at `dc848f5` (ADR 0008), from screenshots of the base and the change taken by the same command. | `docs/tasks/069-screens/before/` and `after/` (git-ignored), hash lists `sha256-069b.txt` and `sha256-069after.txt`: 84 = 84 files, 75 equal, the 9 differing files are listed under Deviations. 11 D/L, 29 D/L, 29 M/L and 35 D/L are equal. |
| AC-2 | P-7 (phase R), brief 9.3, 9.15. The `updateTask` body shape (`version`, `deadlineDate`, `deadlineTime`) comes from `api/openapi.yaml`. The dates are derived values of `docs/spec/seed.md`: D-1 15:00 is 2026-10-13 15:00, now is Wed 2026-10-14, so 2026-10-15 / 2026-10-19 / 2026-10-21. | `CardMenu.test.tsx`, «CardMenu postpone»: the item order, none for «Записаться к стоматологу» (no Deadline) or «Заменить лампочку в коридоре» (Completed), the three bodies `{version: 4, deadlineDate, deadlineTime: '15:00'}`, and the touch inline list. |
| AC-3 | P-8 (phase R), brief 9.4, 12.1 #16. Frame 11 approved at `dc848f5`. | `AgendaPage.test.tsx`: 'every row has the menu' (12 rows, each with «Действия»), 'postpone without a final column' («Перенести срок» shown, «Готово» not), 'postpone keeps the time'. |
| AC-4 | P-15 and P-7 (phase R), brief 8.1, 9.15, `api/openapi.yaml` `updateTask`. There is no frame, so the Owner checks the look. The task-reviewer runs on the implementation model and is not counted as an oracle. | `TaskModal.test.tsx`: 'postpone comes first and keeps the time' (menu `['Перенести срок', 'Переместить в проект…', 'Удалить']`, body `{deadlineDate: '2026-10-19', deadlineTime: '18:00', version: 1}`, then `version: 2`), and 'no postpone for a Task without a Deadline / Completed / Archived'. |
| AC-5 | ADR 0008: the web task moves and deletes the overrides of its phase. | `git diff --stat`: the planned `AgendaRow.tsx` is deleted. A grep for `postpone`, `updateTask`, `deadlinePresets` and `phase R` finds nothing in the planned `CardMenu.tsx` or the planned `ru.ts`. |

Verify: `go tool task verify` passes (65 web test files, 401 tests). `go tool task mockups:shots` writes 84 PNGs. No file under `api/`, `internal/`, `web/src/api/gen/` or `web/mockups/fixtures/` changed.
