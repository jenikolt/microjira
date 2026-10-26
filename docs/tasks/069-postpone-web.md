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
