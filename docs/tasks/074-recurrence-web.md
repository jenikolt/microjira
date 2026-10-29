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

## Report

### What changed

- `web/src/features/board/Card.tsx`: the `repeat` icon (12, `classes.metaItem`, icon only, Tooltip and aria-label `task.recurrence`). It is moved from the approved override. It sits between the Spent time / Estimate item and the Muted icon and shows only for `card.hasRecurrence === true`. The icon also counts for the meta row, as in the override.
- `web/src/features/task/RecurrencePicker.tsx` (new): `recurrenceLabel` and `RecurrencePicker` of brief 8.7, moved from `web/mockups/planned/features/task/RecurrencePicker.tsx`. It uses the generated `Recurrence`, `RecurrenceKind` and `IsoWeekday`, the product `ru`, `plural`, `format` and `t`, and the weekday names of `plan.weekdayNames` (072).
- `web/src/features/task/TaskProperties.tsx`: `RecurrenceRow` (Button with `repeat` 16, 288 px Popover, bottom-end, padding 12) right after «Срок». It shows on every Task with `task.recurrence ?? null` and is disabled on an Archived Task. The save is `autosave.save({ recurrence })`, with no cast: `TaskPatch.recurrence` is generated.
- `web/src/i18n/ru.ts`: the phase P keys `task.recurrence`, `noRecurrence`, `recurrenceDaily`, `recurrenceWeekdays`, `recurrenceMonthly`, `recurrenceAfter` (one/few/many) and `recurrenceDays`. They are removed from `web/mockups/planned/src/i18n/ru.ts`, which no longer has a `task` block. The planned `CycleSection.tsx` (phase D) still reads `task.recurrenceDays`; it now gets the key from the product dictionary through the spread.
- Mockups: the planned `src/features/board/Card.tsx`, `src/features/task/TaskProperties.tsx`, `features/task/RecurrencePicker.tsx`, `api/recurrence.ts` and `data/recurrence.ts` are deleted. `planned/data/index.ts` no longer joins the phase P `plannedBody`. `P` is removed from the `phases` of 21 (`pilot.ts`), 39 (`board.ts`), 47 and 50 (`task-modal.ts`). The comment of frame 47 says it is built by 074.
- Tests: `Card.test.tsx` +1 (AC-2), `RecurrencePicker.test.tsx` 6 (AC-3), `TaskModal.test.tsx` +4 (AC-4).

### Decisions

- `OPTIMISTIC_FIELDS` is unchanged, so `recurrence` is not written early and `useTaskAutosave.ts` is untouched. The picker keeps its own checked rule while the Popover is open. The row Button shows the new rule as soon as the answer lands in the Task cache. This is the same rule as for `planDate`, `tagIds` and `importance`. The «По дням недели» rule of brief 8.7 holds: nothing is saved until a weekday is checked, and until then the row keeps the old rule.
- The Chip order is sorted with `(a, b) => a - b` instead of the default `.sort()` of the override. For the ISO weekdays 1–7 the result is the same.
- `web/mockups/planned/data/tags.ts`: the `taskPath` export is removed. Its only importer was the deleted `data/recurrence.ts`.
- Product comments contain no Cyrillic (A-14.9, `check:cyrillic`). The comments that named «Повтор», «Без повтора» and the other rules by their Russian text now name the keys.
- No client-side copy and no extra invalidation (Notes): a save already invalidates the Board, the Agenda, the Projects and the Plan queries, so the Card icon follows a change.

### Deviations

- `web/mockups/planned/data/tags.ts` (not in the Files table): the one dead export is removed (see Decisions). That is one hand-written file beyond the table.
- Step 2: `go tool task mockups:fixtures` changed nothing. The base already holds recordings made after 057. They match step 2: on the «Дом» Board (`seed/get_projects_1_board.json`) `hasRecurrence` is `true` only on «Оплатить коммунальные услуги» and `false` on every other Card, and the «Работа» and «Ремонт» Boards have no `true`. `seed/get_tasks_1.json` («Оплатить коммунальные услуги») has `recurrence {kind: "monthly", weekdays: [], intervalDays: null}`; every other recorded Task has `null`.
- The Task modal frames that do not list `P` (45, 46, 51–59) did not change. The row «Повтор» «Без повтора» was already on them before the move. The override showed the row when `task.recurrence !== undefined`, and the recordings already carry `recurrence: null` on every Task, so that check let the row through on every frame. Likewise the planned Card already read `hasRecurrence` from the recordings on every Board frame. So the move changes no picture.
- The "before" shots were taken while `web/src/features/board/Card.tsx` and `TaskProperties.tsx` already had their edits. Both modules were still replaced by their planned overrides in the mockup build at that time, so those edits were not rendered.
- Line counts: about 240 production lines (152 of them the moved `RecurrencePicker.tsx`), about 275 test lines, 10 hand-written files changed plus 5 deleted. This is under the budget.

### AC-1: PNG hash comparison

Hash lists are in the git-ignored `docs/tasks/074-screens/` (`before.sha256`, `after.sha256`, `after2.sha256`), next to the PNGs in `before/`, `after/` and `after2/` (a second after run).

- Both runs write the same set of 84 PNGs (84 frame variants registered).
- 77 of 84 are byte-identical between `before` and `after`. This includes every AC-1 variant: 21 D/L, M/L, M/D, 39 D/L, D/D, 47 D/L and 50 D/L, D/D, M/L, M/D.
- 7 differ by bytes: 02 D/L, 18 D/L, 30 D/L, 31 D/L, 56 D/L, 57 D/L and 58 D/L. A pixel comparison (PIL `ImageChops.difference`, RGBA) finds **no differing pixel** in any of the 84 PNGs, between `before` and `after` and between `before` and `after2`. The byte differences come from the PNG encoding of the dialog and transition frames, which also vary from run to run: `after2` differs from `after` on 02, 18, 27, 31, 32, 41, 55, 56, 57 and 58, and 02 and 56 equal the before bytes again in `after2`. The same frames vary on the unchanged base, as the 073 Report records. No recorded field causes a difference: the recording did not change.

### Oracles

- AC-1: the frames approved by the Owner at `4e7a88a` (ADR 0008), compared by the hash lists of the same command before and after, plus the pixel comparison above. P-15 (P) for the row «Повтор» on every Task: it was already on the v1 Task modal frames (Deviations). For the 7 byte-only differences: the Owner, with the hash lists and PNGs in `docs/tasks/074-screens/`.
- AC-2: P-4 (P), P-27, brief 7.3 and its 12.2 approval line (task 048 part B), seed.md "Tasks (phases B, C1, P)" (only «Оплатить коммунальные услуги» has a Recurrence, which the recorded «Дом» Board confirms), and `Card.hasRecurrence` in `api/openapi.yaml`. Pinned by `Card.test.tsx` "AC-2 Recurrence icon": the icon follows the Spent time / Estimate item and comes before the Muted icon, has the Tooltip «Повтор» and alone makes a meta row; `false` and a missing field show none.
- AC-3: P-27, brief 8.7 and block P/1 of `api/openapi.yaml` (`Recurrence`: `weekdays` ascending and empty for every kind but `weekdays`, `intervalDays` 1–365 and `null` for every kind but `after_completion`). Pinned by `RecurrencePicker.test.tsx`: the labels for `null`, the three kinds and 1 / 2 / 5 days; «Каждый месяц», «Каждый день» and «Без повтора» saved at once; «По дням недели» saved only after a Chip is checked, ascending (`[5]`, then `[1, 5]`), and nothing saved when the last Chip is unchecked; «Через N дней после выполнения» saves 1 first, then 5 and 365, never outside 1–365.
- AC-4: P-15 (P), brief 8.1 and seed.md "Tasks (phases B, C1, P)" («Оплатить коммунальные услуги» «Каждый месяц»; the recorded `seed/get_tasks_1.json`). Pinned by `TaskModal.test.tsx` "Recurrence row (P-27)": the row is the next sibling of the «Срок» row and reads «Каждый месяц»; picking «Без повтора» sends `{recurrence: null, version: 1}`; `recurrence: null` and a missing field read «Без повтора»; an Archived Task shows the Button disabled.
- AC-5: ADR 0008. `git diff --stat main` shows the five planned files deleted. A search of `web/mockups/planned/src/i18n/ru.ts` finds no `recurrence` key. A search of `web/mockups/src/frames/` finds no `'P'`. `web/mockups/planned/data/index.ts` imports `cycle.ts`, `plan.ts`, `stats.ts` and `tags.ts` only.
- DoD: `git diff --stat main -- api internal web/src/api/gen web/mockups/fixtures/recorded` is empty.

### Visual criteria

There is no new visual target: the product Card and Task properties must look like the approved overrides. The proof is the AC-1 comparison of the `go tool task mockups:shots` PNGs in `docs/tasks/074-screens/`: frames 21 ×3, 39 ×2, 47 and 50 ×4 are byte-identical, and every PNG is pixel-identical.

### Follow-ups

- `docs/design/README.md` note 25 and the frame 39 / 47 rows still describe phase P as planned data from `web/mockups/planned/data/recurrence.ts`. They are outside this task's Files; a docs task can rewrite them as built.
- `web/mockups/src/frames/CardStatesSheet.tsx` still says "(phases B, P)" in its doc comment. Both phases are built now.
- The run-to-run byte differences of the dialog and transition frames remain (see the 073 follow-ups).
