# 039 — Glass Board: Columns, Cards, filter chips, ghost column

## Context

Brief §7 (rewritten by 036) gives the glass Board of `design_experiment2.pen`: Columns are a translucent fill with radius 12 and no blur; Cards are glass (blur 16, two shadows, `glass-edge`, radius 10); the filter chips are pills (radius 14, `input-border`); the ghost column keeps a 1 px border with radius 12; Completed, Overdue and Due today states keep their rules (P-6, P-7) with the new colors. The Board code is in `web/src/features/board/` (`Card.module.css`, `board.module.css`, `Card.tsx`, `Column.tsx`, `AddColumn.tsx`, `QuickAdd.tsx`, `DeadlineChip.tsx`, `BoardFilterControls.tsx`).

## Goal

Desktop and mobile Boards match the glass Board frames in light and dark, in every Card state.

## Dependencies

- 037 is `review` or `done`.
- 014, 020, 030 are `done`.

## In scope

- Column surface, header, quick add, ghost column per brief §7.2.
- Card surface and every state of brief §7.3 / frame `39-card-states` (light and dark): default, hover (`--mj-card-hover`, border), focus ring, Completed (opacity, check), Overdue / Due today chips, meta row, ⋯ button.
- Static drag look: the placeholder and the dragged copy per brief §7.3 (the animated lift is 041).
- Filter chips (toolbar and mobile chips row) and the filtered hint.
- Mobile Board: Column tabs and the shown Column per brief §7.6.
- Board states: loading skeleton, error, search-empty (25, 26, 24).

## Out of scope

- Menus and dialogs opened from the Board (040), animations (041).
- Behavior: drag & drop, filters, quick add — no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/board/Card.module.css` | modify | glass Card, states |
| `web/src/features/board/board.module.css` | modify | Column, ghost column, mobile Board |
| `web/src/features/board/Card.tsx`, `Column.tsx`, `AddColumn.tsx`, `QuickAdd.tsx`, `DeadlineChip.tsx`, `BoardFilterControls.tsx` | modify only where a class or prop must change | |

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `/projects/<Работа>` at 1440×900 matches `20-board-work` light and dark (Board area). | frame PNGs; screenshots |
| AC-2 | `/projects/<Дом>` matches `21-board-home` desktop light, mobile light, mobile dark. | frame PNGs; screenshots |
| AC-3 | `/projects/<Ремонт>` matches `22-board-renovation`; `?due=overdue` matches `23-board-filter-overdue`; `?q=пылесос` matches `24-board-search-empty`. | frame PNGs; screenshots |
| AC-4 | Loading, error and quick-add states match `25`, `26`, `27`. | frame PNGs; screenshots |
| AC-5 | Every Card state matches `39-card-states` light and dark (a seeded Board shows each state; the Report names the Card used for each). | frame `39-card-states` |
| AC-6 | The 012, 014, 020, 030 Board tests pass unchanged; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task test:web:one FILE=src/features/board/Card.test.tsx
go tool task test:web:one FILE=src/features/board/MobileBoard.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots in `docs/tasks/039-screens/` (seeded Instance, `microjira seed`).

## Notes for the worker

- Many glass Cards with `backdrop-filter` can be heavy on a long Column. Measure a 50-Card Column in Chrome Performance; if scrolling drops under 60 fps, record it and use the opaque fallback for Cards inside a scrolling list, and say so in the Report (the Owner decides).
- The ⋯ button on the Card uses `--ai-bg: var(--mj-card-bg)` today; with a translucent Card background check that the button does not draw a second layer.
