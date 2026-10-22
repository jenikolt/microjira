# 039 — Glass Board: Columns, Cards, filter chips, ghost column

## Context

Brief §7 (rewritten by 036) gives the glass Board of `design.pen`: Columns are a translucent fill with radius 12 and no blur; Cards are glass (blur 16, two shadows, `glass-edge`, radius 10); the filter chips are pills (radius 14, `input-border`); the ghost column keeps a 1 px border with radius 12; Completed, Overdue and Due today states keep their rules (P-6, P-7) with the new colors. The Board code is in `web/src/features/board/` (`Card.module.css`, `board.module.css`, `Card.tsx`, `Column.tsx`, `AddColumn.tsx`, `QuickAdd.tsx`, `DeadlineChip.tsx`, `BoardFilterControls.tsx`).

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

## Report

### What changed

- `Card.module.css`: the Card composes the shared `.mj-glass` surface with brief §2 Card values (`--mj-card-bg`, blur 16, `0 1px 2px rgba(0,0,0,.06), 0 6px 16px` glass shadow, `--mj-glass-edge`), radius 10. Hover = `--mj-card-hover` fill + `--mj-border-hover` border. Drag placeholder = no fill, no blur, no shadow, dashed `--mj-border-hover`. Dragged copy = primary border. Deadline chip radius 6, meta row gap 6. The dead `--ai-bg` / `--ai-hover` of the ⋯ are removed.
- `board.module.css`:
  - Column, ghost column and skeleton shells use radius 12.
  - The ghost column beats Mantine's `UnstyledButton` reset, so it gets back its dashed border, 13/500 dimmed label and 12 px padding.
  - The canvas scrollbar is a thin `--mj-scroll-thumb` thumb.
  - The loading canvas has 16 px top padding.
  - The Card list has a 4 px gutter that its margin cancels, so its scroll box no longer clips the focus ring.
  - Mobile (frame 21 M): the tab row and the Column header row run edge to edge, with one 1 px `--mj-border` line under the whole row. The Column takes back 16 px for the Cards and the quick add. «+ Колонка» is 12 px dimmed again.
- `theme.ts` + `global.css`:
  - `Chip`: radius xl, padding 16, class `mj-chip`. The chip has no fill, a `--mj-input-border` border, a primary border when checked, and a `--mj-hover` hover.
  - `Skeleton`: radius sm, class `mj-skeleton`, one `--mj-skeleton` layer.
- `Card.tsx`, `Column.tsx`: Mantine `fw` / `fz` / `lh` props on the Card title (500), the Column name (600) and the Column count (12/18). Mantine's `Text` rule loads after the CSS modules and had reset them to 400 / 13 px since 012.
- `MobileBoard.tsx`: Tabs `styles`: 40 px tabs with 0 14 padding, a `--mj-hover` hover, and the list line hidden in favor of the row line.
- `BoardPage.tsx`: the loading canvas class.

### Decisions

1. **Specificity, not order.** `main.tsx` imports the router before `@mantine/core/styles.css`, so CSS modules load first and lose ties against Mantine's unlayered rules. Where a module class competes with Mantine (UnstyledButton, Text, Tabs list), it uses a 0-2-0 selector or a Mantine prop.
2. **Chip and Skeleton go in the theme** (`theme.ts` + `global.css`), not in Board files. Brief §3.1 and §3.2 assign them as component overrides, and they apply wherever the components appear. These two files are outside the Files table.
3. **⋯ on the Card has no layer of its own.** The theme `ActionIcon` override writes `--ai-bg: transparent` and `--ai-hover: var(--mj-hover)` inline, so the module values never applied (checked in the browser). Frame 39 draws a `--mj-card-bg` bubble. Following the worker note «check that the button does not draw a second layer», the button stays transparent.
4. **Hover is static here.** Fill and border change now. The 1 px lift and the blur-24 shadow belong to the §16 hover sequence (041).
5. **Brief over frame where the brief is explicit.** Dashed placeholder and ghost borders (README deviation 3: Pencil has no dash). Card skeleton radius 6 (§3.1 and §7.5; the frame has 10).
6. **Frame over brief for the meta gap.** Frames 21 and 39 use 6 px between meta items; brief §7.3 says 8. At 8 the four items of «Починить кран на кухне» wrap, but the frame keeps them on one line. The row still wraps at 4 px when the items do not fit, which happens with the browser's font metrics: see Deviations.

### Deviations

1. In the browser «Починить кран на кухне» still wraps its Spent time item to a second line. The browser's Inter metrics are slightly wider than Pencil's, and the frame row is 258 of 266 px.
2. The Card in focus is drawn by the browser ring (2 px primary, 2 px offset, following the radius). Frame 39 draws the ring as a separate, misplaced node (design reader).
3. The error state is vertically centered (brief §7.5 "centered"). Frame 26 places it at a fixed 260 px from the top.
4. The quick-add input and the «Повторить» button still use Mantine's input and default-button fill. `--mj-input-bg` / `--mj-input-border` are wired globally in 040 (037 follow-up 2).
5. Screenshots are 1× with seed dates relative to 2026-10-22. README deviations 11–13 apply. The shell around the Board is the `main` shell (038 is a separate branch).

### Performance (worker note)

A 51-Card Column on «Ремонт» (50 quick-added Cards in a scratch Instance), scrolled 15 px per frame for 3 s in Playwright Chromium 1440×900: **60 fps, p95 frame 16.8 ms**. No opaque fallback is needed. This is a headless run, so the Owner may repeat it in desktop Chrome Performance.

### Follow-ups

1. Brief §7.3 meta gap 8 → 6 (frames 21, 39), or the frames → 8; one of the two should change.
2. Brief or frame: skeleton radius (6 vs 10) and the Card ⋯ bubble (frame) vs no second layer (task note).

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `039-screens/20-board-work.desktop.light.png`, `.dark.png`: translucent radius-12 Columns, glass Cards with edge and shadows, pill chips with the input border, quick add, Column header weights. | frame PNGs 20; design reader spec (`s62kN`, `QqSzY`) |
| AC-2 | `21-board-home.desktop.light.png`, `.mobile.light.png`, `.mobile.dark.png`: ghost column, Completed Card; mobile chips row, edge-to-edge tabs with the 2 px primary indicator and 1 px line, «+ Колонка», the Column header row, 358 px Cards. | frame PNGs 21 |
| AC-3 | `22-board-renovation.desktop.light.png`; `23-board-filter-overdue.desktop.light.png` (checked chip: primary border, check, hint, «1 из 4»); `24-board-search-empty.desktop.light.png`. | frame PNGs 22–24 |
| AC-4 | `25-board-loading.desktop.light.png` (shells, `--mj-skeleton`), `26-board-error.desktop.light.png`, `27-board-quick-add.desktop.light.png`. | frame PNGs 25–27 |
| AC-5 | Card states on the seeded «Дом» / «Работа» Boards. Default: «Записаться к стоматологу». Overdue: «Оплатить коммунальные услуги». Due today: «Починить кран на кухне». Completed: «Заменить лампочку в коридоре». Overrun: «Обновить презентацию для клиента» (20). Muted: «Купить краску» (22). Hover with ⋯: «Купить продукты на неделю» (`card-hover.desktop.light/dark.png`). Keyboard focus: «Оплатить коммунальные услуги» (`card-focus.desktop.light.png`). Placeholder and dragged copy: «Купить продукты на неделю» (`card-drag.desktop.light/dark.png`). | frame `39-card-states` light and dark |
| AC-6 | `Card.test.tsx` 10/10, `MobileBoard.test.tsx` 11/11; all 61 web test files pass unchanged; `go tool task verify` green. | `go tool task verify` |
