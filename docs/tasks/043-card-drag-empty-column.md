# 043 — A dragged Card vanishes when its target Column has no other Card

## Context

On the desktop Board (P-5, brief 7.3) the Owner picks a Card up with the mouse. In two cases the Card disappears while the button is held: there is no copy under the pointer and no dashed placeholder in any Column. After the release the Card is back in its old place and no move is sent:

1. the Card is the **only** Card of its Column (the Owner's report: «Project 2, «В работе»»; «Сделать» there holds two Cards, so a drag from it works);
2. **any** Card is moved over a Column **without** Cards: the Card vanishes as soon as the pointer is over that Column.

So a Card cannot be dragged into an empty Column at all, and the only Card of a Column cannot be dragged anywhere.

Found by the Owner on 2026-10-22 on `task dev` in Chrome; reproduced the same day on `task dev` (main `e7a84e6`) with a copy of the Owner's `data/` in headed Chromium (Playwright): mid-drag there was no `[data-overlay]` and no `[data-dragging]` node, and the Card was missing from its Column. The seed Board did not show it because every Column there held at least two Cards during the test drags.

Mechanism (all paths relative to `web/src/`):

- `features/board/moveCard.ts`, `previewOrder` — the Board the canvas draws while a Card is in the air. It groups the other Cards by Column (`groupCards`), then takes `byColumn.get(columnId) ?? []` and splices the moved Card into that list. When the target Column holds no other Card, the `Map` has no entry for it: the Card goes into a fresh array that is not in the `Map`, and `flatten(byColumn, columns)` drops it.
- Case 1: at the start of the drag the Card is over its own Column; without the Card that Column is empty, so the first `onDragOver` already loses it. Case 2: the Column under the pointer is empty.
- `features/board/BoardCanvas.tsx` — `previewDrag` stores that preview; `activeCard = cards.find(...)` is then `null`, so the `DragOverlay` renders nothing, and `Column` renders no source Card, so no placeholder either.
- `finishDrag` → `dropMove` finds no Card in the target Column of the preview and answers `null`: no request, and the server Board draws the Card back in its old place.
- Introduced by `a61ea07` (`fix(board): land a Card drop in the hovered Column`), which moved the rule into `previewOrder`. Its test (`features/board/dragDrop.test.tsx`, `describe('previewOrder')`) only moves a Card into a Column that already holds one.

## Goal

On the desktop Board a Card can be dragged with the mouse or the keyboard from any Column into any Column, the empty ones included: while it is in the air the copy follows the pointer and the dashed placeholder stands at the place it will land (brief 7.3, §16 sequence 2), and the drop sends the one move of P-5.

## Dependencies

- 014 is `done`: Board Card drag & drop, `previewOrder`/`dropMove`, the one `DndContext` of A-14.8.
- 039 and 041 are `done`: the glass Card states (the placeholder of frame 39) and the drag motion (lift, settle) — unchanged here.

## In scope

- Fix `previewOrder` so the moved Card is always in the preview it returns, whether or not the target Column holds other Cards.
- Regression tests: the pure rule and one drop through the real canvas (see Acceptance criteria).
- The Report.

## Out of scope

- Collision detection, sensors, the `DragOverlay`, the drop animation, the Card and Column styles: they are healthy once the preview keeps the Card.
- Column drag & drop: the Owner did not report it; if the worker sees a Column drag defect, record it as a follow-up in the Report.
- The ⋯ menu «Переместить», mobile, filters (P-12): they do not use `previewOrder`.
- API, generated code, backend, database, i18n text: no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/board/moveCard.ts` | modify | `previewOrder` keeps the moved Card when the target Column has no other Card |
| `web/src/features/board/dragDrop.test.tsx` | modify | the regression tests below |

Generated (do not edit): none. No dependency is added.

## Contracts

- `previewOrder(cards, cardId, columnId, index, columns)` returns every Card of `cards` exactly once, the moved Card included, with the moved Card's `columnId` set to `columnId`, at `index` clamped to `[0, n]` of the target Column (n = the other Cards of that Column). This holds for an empty target Column (the Card lands at 0) and for the source Column of the only Card.
- `dropMove` is unchanged: with the fix, a drop into an empty Column yields `{ columnId, placement: 'start' }`; dropping the only Card back into its own Column yields `null` (no request, P-5).

## Steps

1. Reproduce: `go tool task dev`, open a Board with a Column that holds exactly one Card and an empty Column (or create them), drag the single Card with the mouse; record that it vanishes. Then drag a Card from a fuller Column over the empty Column.
2. Write the red tests of AC-1…AC-3 first.
3. Fix `previewOrder` (for example, store the new list in the `Map` when the target Column has no entry). Keep the function's comment accurate.
4. Run the Verify commands; repeat step 1 and take the screenshots of AC-4.
5. Append the Report and set the status to `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `previewOrder` with the only Card of a Column and that same Column as the target keeps the Card in place (fixture: Card 105 in «В работе»). | the Contract above; reviewer on a different model |
| AC-2 | `previewOrder` with an empty target Column puts the Card first there and removes it from its source Column; every other Card stays once and in order. | the Contract above; reviewer on a different model |
| AC-3 | A keyboard drop through the real canvas (as the existing `BoardCanvas card drop` test) of a Card into an empty Column shows the Card in that Column before the drop and sends one `POST /tasks/{id}/move` with `{ columnId, placement: 'start' }`; no failure notification. | `api/openapi.yaml` (move operation); P-5 |
| AC-4 | Mouse drag on `task dev`: the only Card of a Column, and a Card over an empty Column, both show the lifted copy under the pointer and the dashed placeholder in the target Column; the drop keeps the Card there after a reload. Screenshots in `docs/tasks/043-screens/`. | frame 39 (placeholder, via the design reader); Owner |
| AC-5 | `go tool task verify` is green; no generated file and no dependency changes. | `go tool task verify`; `git diff --stat` |

## Verify

```
go tool task verify
$env:MICROJIRA_PASSWORD='<pw>'; go tool task dev
```

The second line is for AC-4; the worker records the Board it used in the Report.

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, no generated code or dependency changed, the screenshots of AC-4 committed, the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- The fix is one line in `previewOrder`; do not refactor `BoardCanvas` around it.
- The fixture Board of `dragDrop.test.tsx` already has a one-Card Column («В работе»: Card 105); add an empty Column to it, or a local fixture, for AC-2 and AC-3, and keep the existing assertions green.
- Do not open any `docs/design/*.pen` (R14).

## Report

### What changed

- `web/src/features/board/moveCard.ts` — `previewOrder` stores the target Column's Card array in the `Map` before the splice (`byColumn.set(columnId, list)`), so `flatten` keeps the moved Card when the target Column holds no other Card. The function comment names the two cases.
- `web/src/features/board/dragDrop.test.tsx` — fixtures `boardWithEmpty` (adds the empty Column «Готово», id 13) and `movedToEmptyBoard`, helper `columnIds`, and five tests: two `previewOrder` (AC-1, AC-2), two `dropMove` (the Contract's `start` into an empty Column and `null` for the only Card dropped back in place), one keyboard drop through the real canvas (AC-3).
- Red first: before the fix the four new `previewOrder`/`dropMove`/canvas tests failed (the canvas one at "no `[data-dragging]` node": the Card vanished on pick-up); after the fix all pass.

### Decisions

- AC-3 picks up Card 105, the only Card of «В работе», and drops it into the empty «Готово»: one canvas drop covers both reported cases (the first `onDragOver` over its own, then-empty, Column, and the hover over an empty Column).
- AC-4 used a scratch database, not the Owner's `data/`: `microjira seed` into `tmp/data043` (git-ignored), then `MICROJIRA_DATA_DIR=tmp/data043 go tool task dev`. Board «Дом» (project 1); its «В работе» holds one Card (5 «Починить кран на кухне»); an empty Column «Отложено» (id 14) was added with `POST /projects/1/columns`.

### Deviations

None.

### Follow-ups

- None observed. Column drag & drop was not exercised beyond an accidental Column pick-up during AC-4, which moved nothing.

### Oracles

| ID | Proof | Oracle |
|---|---|---|
| AC-1 | `previewOrder` › "keeps the only Card of a Column in place over its own Column" | the Contract of this task; reviewer on a different model (spec review: matches the Contract) |
| AC-2 | `previewOrder` › "puts the Card first into an empty Column and out of its source Column" (also the clamp of an index past the end to 0) | the Contract of this task; reviewer on a different model |
| AC-3 | `BoardCanvas card drop` › "a keyboard drop of the only Card of a Column into an empty Column sends start": the Card shows in «Готово» before the drop, exactly one `POST /tasks/105/move` with `{ columnId: 13, placement: 'start' }`, no «Не удалось переместить задачу» | `api/openapi.yaml` `moveTask` (`MoveTaskRequest`, placement `start`); P-5 |
| AC-4 | Headed Chromium (Playwright), mouse drag on `task dev`: `043-screens/01-only-card-lifted.png` — Card 5 lifted, copy under the pointer, dashed placeholder in «В работе»; `02-over-empty-column.png` — over «Отложено», placeholder there (the canvas auto-scrolled right, so the copy sits right of the Column under the pointer); the drop sent `{"columnId":14,"placement":"start"}` (200); `03-after-reload.png` — the Card stays in «Отложено» after a reload | frame 39 placeholder as described in `docs/design/README.md`/brief 7.3 (the `.pen` was not opened, R14); Owner |
| AC-5 | `go tool task verify` green; `git diff --stat main`: only `moveCard.ts`, `dragDrop.test.tsx`, the task index and this file; no generated file, no `package.json`/lockfile change | `go tool task verify`; `git diff --stat` |
