# 074 — Recurrence in the web app

## Context

Phase P (P-1) adds the **Recurrence** of a Task (P-27): the Task modal row «Повтор» (P-15 (P)) with the rules «Каждый день», «По дням недели», «Каждый месяц» and «Через N дней после выполнения», and the `repeat` icon on the Card of a Task with a Recurrence (P-4 (P), brief 7.3). Task 057 built the server: the schemas `RecurrenceKind` and `Recurrence` (block P/1), `Task.recurrence` (P/2, nullable), `Card.hasRecurrence` (P/3) — both always sent, optional in the schema until the contract close — and `TaskPatch.recurrence` (P/4, `null` clears it), plus the one next copy on every completion path. The copy needs no web code: the existing refetches after a move or «Готово» show it on the Board.

Task 048 Part B drew the phase as planned overrides in the mockup app (ADR 0008), approved by the Owner on 2026-10-26 at `4e7a88a`:

- `web/mockups/planned/src/features/board/Card.tsx`: the `repeat` icon (12, dimmed, icon only, Tooltip and aria-label «Повтор») between Spent time / Estimate and Muted, only when `card.hasRecurrence === true`. After 071 moved the phase B Tag row and Importance icon into the product, this is the only planned part of the Card.
- `web/mockups/planned/src/features/task/TaskProperties.tsx`: `RecurrenceRow`, the row «Повтор» right after «Срок» (brief 8.1): a Button like «Срок» (repeat 16) with `recurrenceLabel`, opening a 288 px Popover (bottom-end, padding 12) with `RecurrencePicker`; disabled on an Archived Task. After 071 and 072 moved «Важность», «Теги» and «План», this is the only planned part of the Task properties. The override shows the row only when `task.recurrence !== undefined`, a gate for the v1 frames.
- `web/mockups/planned/features/task/RecurrencePicker.tsx`: `recurrenceLabel` and `RecurrencePicker` of brief 8.7 — a vertical `Radio.Group` (10 px), weekday `Chip`s «Пн» … «Вс» under «По дням недели» (size xs, padding 0 8, 4 px apart), the `NumberInput` «Число дней» (120 px, min 1, max 365, starting at 1) under «Через N дней после выполнения»; each change saves at once, «По дням недели» once a weekday is checked.
- `web/mockups/planned/api/recurrence.ts` (the planned types of P/1–P/3) and `web/mockups/planned/data/recurrence.ts` (seed.md: «Оплатить коммунальные услуги» «Каждый месяц»), joined in `web/mockups/planned/data/index.ts` for the frames whose `phases` hold `P` (21, 39, 47, 50).
- the phase P keys `task.recurrence`, `noRecurrence`, `recurrenceDaily`, `recurrenceWeekdays`, `recurrenceMonthly`, `recurrenceAfter` (one/few/many) and `recurrenceDays` in the planned dictionary.

Every web task of phases A–D moves the planned overrides of its phase into the product modules they replace (ADR 0008) and proves with `go tool task mockups:shots` before and after the move that the frames still look the same. Once 057 is on the branch base, `go tool task mockups:fixtures` records `hasRecurrence` and `recurrence` from the seed, so the planned data of phase P goes. The product shows the row «Повтор» on every Task (P-15 (P)), so the Task modal frames that do not list `P` (45, 46, 51–59) gain the row «Повтор» «Без повтора»; 048 noted this for 45 and 46 (Follow-ups).

## Goal

The Owner sets, changes or clears the Recurrence of a Task in the Task modal, and a Card shows the `repeat` icon for a Task with a Recurrence, in the product app.

## Dependencies

- 057 is `done` (or its branch `task/057-recurrence-server` exists): the generated client has `Recurrence`, `RecurrenceKind`, `Task.recurrence`, `Card.hasRecurrence` and `TaskPatch.recurrence`.
- 073 is `done` (or its branch exists): the web chain; through it 071 (phase B in the product Card and Task properties) and 072 (phase C1: «План», `IsoWeekday` read from `web/src/api/gen`, the key `plan.weekdayNames` in `web/src/i18n/ru.ts`).
- 048 is `done` (the approved frames 21, 39, 47, 50).
- Assumed facts:
  - `web/src/features/board/Card.tsx` renders the meta row of brief 7.3 (`classes.metaItem`), the Tag row and the Importance icon (071).
  - `web/src/features/task/TaskProperties.tsx` renders «Колонка», «Срок» (Popover), «План» (072), «Важность» and «Теги» (071), «Не напоминать», with a `Row` helper and an `archived` flag; `useTaskAutosave` (`TaskFieldsPatch = Omit<TaskPatch, 'version'>`, `OPTIMISTIC_FIELDS`) saves each field.
  - `web/src/i18n/plural.ts` `plural(n, forms)` and `format` of `web/src/i18n/t.ts`.
  - At this point the planned `Card.tsx` and `TaskProperties.tsx` hold only their phase P parts; if 071 or 072 left another phase in them, keep that part planned and record it.
  - The mockup build resolves `web/mockups/planned/src/<path>` in place of `web/src/<path>`; `web/mockups/src/planned.test.ts` guards the exports; a frame entry lists its planned `phases`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- The Card `repeat` icon (brief 7.3).
- The Task modal row «Повтор» with its Popover and `RecurrencePicker` (brief 8.1, 8.7), on every Task, read-only on an Archived Task.
- The phase P keys in `web/src/i18n/ru.ts`.
- The fixtures recorded again; the planned data of phase P removed.
- The planned `Card.tsx`, `TaskProperties.tsx`, `features/task/RecurrencePicker.tsx`, `api/recurrence.ts` and `data/recurrence.ts` deleted; `P` removed from the registry `phases` lists and from `planned/data/index.ts`.
- Tests for the icon, the label and the picker.

## Out of scope

- The next copy on completion — server, 057.
- The kind of a Final column (F-10: a cancellation also creates the copy) — server 059, web 076.
- A Recurrence on «Новая задача» or on quick capture — none (057: a new Task has no Recurrence until `updateTask` sets one).
- Any server, spec or generated change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/board/Card.tsx` | modify | the `repeat` icon |
| `web/src/features/board/Card.test.tsx` | modify | AC-2 |
| `web/src/features/task/RecurrencePicker.tsx` | create | `recurrenceLabel`, `RecurrencePicker` (brief 8.7) |
| `web/src/features/task/RecurrencePicker.test.tsx` | create | AC-3 |
| `web/src/features/task/TaskProperties.tsx` | modify | `RecurrenceRow` after «Срок» |
| `web/src/features/task/TaskModal.test.tsx` | modify | AC-4 |
| `web/src/features/task/useTaskAutosave.ts` | modify | only if `recurrence` joins `OPTIMISTIC_FIELDS` (Notes) |
| `web/src/i18n/ru.ts` | modify | the phase P keys |
| `web/mockups/planned/src/features/board/Card.tsx` | delete | phase P was its last planned part |
| `web/mockups/planned/src/features/task/TaskProperties.tsx` | delete | phase P was its last planned part |
| `web/mockups/planned/features/task/RecurrencePicker.tsx` | delete | moved |
| `web/mockups/planned/api/recurrence.ts`, `web/mockups/planned/data/recurrence.ts` | delete | the generated types and the recordings replace them |
| `web/mockups/planned/data/index.ts` | modify | the phase P join removed |
| `web/mockups/planned/src/i18n/ru.ts` | modify | the phase P keys removed |
| `web/mockups/src/frames/pilot.ts`, `board.ts`, `task-modal.ts` | modify | `P` removed from `phases` (21, 39, 47, 50) |

Generated (do not edit by hand): `web/mockups/fixtures/recorded/**` (by `go tool task mockups:fixtures`).

## Steps

1. On the branch start, run `go tool task mockups:shots` and copy the PNGs into `docs/tasks/074-screens/before/` (git-ignored).
2. Run `go tool task mockups:fixtures`. Check that the recorded Board of «Дом» has `hasRecurrence: true` only on «Оплатить коммунальные услуги» and `false` on every other Card, and that `getTask` of that Task holds `recurrence {kind: "monthly", weekdays: [], intervalDays: null}`; every other Task `null`. A difference is a question to the Owner (AGENTS.md, Ambiguity), not a reason to keep the planned data.
3. Move the icon of the planned `Card.tsx` into `web/src/features/board/Card.tsx` (`card.hasRecurrence === true`; the field is optional until the contract close).
4. Create `web/src/features/task/RecurrencePicker.tsx` from the planned module, with the generated `Recurrence`, `RecurrenceKind` and `IsoWeekday` and the product dictionary and `t`.
5. Move `RecurrenceRow` into `web/src/features/task/TaskProperties.tsx` right after «Срок», shown on every Task: `task.recurrence ?? null` (P-15 (P); the `!== undefined` gate of the override was for the v1 frames). The save sends `{ recurrence }` without a cast once `TaskPatch.recurrence` is generated.
6. Delete the planned files of Files; remove the phase P join from `planned/data/index.ts` and `P` from the `phases` of 21, 39, 47 and 50.
7. Move the phase P keys into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
8. Write the tests of AC-2 to AC-4.
9. Run `go tool task mockups:shots`, copy into `docs/tasks/074-screens/after/`, compare (AC-1); run Verify; write the Report.

Commit: `feat(web): Recurrence row and Card icon [task-074]`.

## Acceptance criteria

- AC-1: `go tool task mockups:shots` writes the same set of PNGs before and after; 21 D/L, M/L, M/D, 39 D/L, D/D, 47 D/L and 50 D/L, D/D, M/L, M/D are byte-identical (`sha256sum`). The Task modal frames that do not list `P` (45, 46, 51–59) differ only by the row «Повтор» «Без повтора» after «Срок»; every other differing PNG is listed in the Report with the recorded field that causes it, allowed only from a field of a phase whose server task is on the branch base. Oracle: the frames approved by the Owner at `4e7a88a` (ADR 0008: screenshots of both commits, taken by the same command); P-15 (P) for the new row; the reviewer for the listed differences.
- AC-2: a Card with `hasRecurrence: true` shows the `repeat` icon with the aria-label and Tooltip «Повтор» between Spent time / Estimate and Muted; a Card with `false` or without the field shows none. Oracle: P-4 (P), P-27, brief 7.3 and its 12.2 approval line (task 048 part B), seed.md "Tasks (phases B, C1, P)". Proof: `Card.test.tsx`.
- AC-3: `recurrenceLabel` gives «Без повтора» for `null`, «Каждый день», «По дням недели», «Каждый месяц», and «Через 1 день после выполнения», «Через 2 дня после выполнения», «Через 5 дней после выполнения» for `after_completion` with 1, 2 and 5. In the picker: «Каждый месяц» saves `{kind: "monthly", weekdays: [], intervalDays: null}`; «По дням недели» saves nothing until a weekday Chip is checked, then `{kind: "weekdays", weekdays: [<checked, ascending>], intervalDays: null}`; «Через N дней после выполнения» saves `intervalDays` 1 first and the typed N (1–365) after; «Без повтора» saves `null`. Oracle: P-27, brief 8.7, block P/1 (the field rules and 1–365, F-1). Proof: `RecurrencePicker.test.tsx`.
- AC-4: the Task modal of «Оплатить коммунальные услуги» shows the row «Повтор» right after «Срок» with «Каждый месяц»; a Task without a Recurrence shows «Без повтора»; an Archived Task shows the row disabled. Oracle: P-15 (P), brief 8.1, seed.md "Tasks (phases B, C1, P)". Proof: `TaskModal.test.tsx`.
- AC-5: no file named in the Files table as deleted exists; no phase P key is in the planned dictionary; no frame lists `P`; `planned/data/index.ts` imports nothing of phase P. Oracle: ADR 0008. Proof: `git diff --stat`, `grep`.

## Verify

```
go tool task mockups:fixtures
go tool task test:web:one FILE=src/features/board/Card.test.tsx
go tool task test:web:one FILE=src/features/task/RecurrencePicker.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` or `web/src/api/gen/` changed (contract rule 3 of `docs/spec/api-planned.md`); `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report lists the PNG hash comparison of AC-1: the count of equal files and each differing file with its cause.

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments, but drop the "planned" and "task 048" wording in the product copy.
- `OPTIMISTIC_FIELDS`: in the mockups a save is a no-op, so the frames cannot tell whether the row shows the picked rule before the answer. Add `recurrence` to the optimistic fields only if the row would otherwise show the old rule while the Popover is open; record the choice under Decisions. The «По дням недели» rule of brief 8.7 (no save until a weekday is checked, the row keeps the old rule) holds either way.
- Read `recurrence` and `hasRecurrence` as optional until the contract close; never edit `web/src/api/gen`.
- The weekday names come from `plan.weekdayNames` (072); if 072 named the key otherwise, use its name.
- Completing a recurring Task creates the copy on the server; the Board and Agenda refetches that a move or «Готово» already trigger show it. Do not add a client-side copy or an extra invalidation unless a test shows a stale Board.
- Recording again may also carry fields of later server tasks already on the base; the planned overrides of those phases render them on frames that do not list the phase. List each such difference with its field in the Report.
