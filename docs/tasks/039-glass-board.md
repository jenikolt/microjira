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

- `Card.module.css`: the Card composes the shared `.mj-glass` surface with brief §2 Card values (`--mj-card-bg`, blur 16, `0 1px 2px rgba(0,0,0,.06), 0 6px 16px` glass shadow, `--mj-glass-edge`), radius 10. Hover = `--mj-card-hover` fill + `--mj-border-hover` border. Drag placeholder = no fill, no blur, no shadow, dashed `--mj-border-hover`. Dragged copy = primary border. Deadline chip radius 6. The dead module `--ai-bg` / `--ai-hover` of the ⋯ are removed; `CardMenu.tsx` passes `--ai-hover: var(--mj-card-hover)` as component `vars` (brief 7.3).
- `board.module.css`:
  - Column, ghost column and skeleton shells use radius 12.
  - The ghost column beats Mantine's `UnstyledButton` reset, so it gets back its dashed border, 13/500 dimmed label and 12 px padding.
  - The canvas scrollbar is a thin `--mj-scroll-thumb` thumb.
  - The loading canvas has 16 px top padding.
  - The Card list has a 4 px gutter that its margin cancels, so its scroll box no longer clips the focus ring.
  - Mobile (frame 21 M): the tab row and the Column header row run edge to edge, with one 1 px `--mj-border` line under the whole row. The Column takes back 16 px for the Cards and the quick add. «+ Колонка» is 12 px dimmed again.
- `theme.ts` + `global.css`:
  - `Chip`: radius xl, padding 16, class `mj-chip` on the outline variant only (a filled Chip keeps Mantine's checked fill). The chip has no fill, a `--mj-input-border` border, a primary border when checked, and a `--mj-hover` hover on hovering pointers.
  - `.mj-glass` reads an optional `--glass-filter`; the drag placeholder sets it to `none` (no blur, no saturate).
  - `Skeleton`: radius sm, class `mj-skeleton`, one `--mj-skeleton` layer.
- `Card.tsx`, `Column.tsx`: Mantine `fz` / `lh` / `fw` props on the Card title (13/20, 500), the Column name (13/20, 600) and the Column count (12/18); the same declarations in the modules are gone. Mantine's `Text` rule loads after the CSS modules and had reset weight and size since 012.
- `MobileBoard.tsx`: Tabs `styles`: 40 px tabs with 0 14 padding, a `--mj-hover` hover, and the list line hidden in favor of the row line.
- `BoardPage.tsx`: the loading canvas class.

### Decisions

1. **Specificity, not order.** `main.tsx` imports the router before `@mantine/core/styles.css`, so CSS modules load first and lose ties against Mantine's unlayered rules. Where a module class competes with Mantine (UnstyledButton, Text, Tabs list), it uses a 0-2-0 selector or a Mantine prop.
2. **Chip and Skeleton go in the theme** (`theme.ts` + `global.css`), not in Board files. Brief §3.1 and §3.2 assign them as component overrides, and they apply wherever the components appear. These two files are outside the Files table.
3. **⋯ on the Card has no layer of its own.** The theme `ActionIcon` override writes `--ai-bg: transparent` and `--ai-hover: var(--mj-hover)` inline, so the module values never applied (checked in the browser). Frame 39 draws a `--mj-card-bg` bubble; following the worker note «check that the button does not draw a second layer», the button stays transparent at rest. Its hover is `--mj-card-hover` (brief 7.3) through component `vars`, which beat the theme vars (checked in the browser).
4. **Hover is static here.** Fill and border change now. The 1 px lift and the blur-24 shadow belong to the §16 hover sequence (041).
5. **Brief over frame where the brief is explicit.** Dashed placeholder and ghost borders (README deviation 3: Pencil has no dash). Card skeleton radius 6 (§3.1 and §7.5; the frame has 10). The meta row gap stays 8 px (§7.3) — **Owner question**: frames 21 and 39 draw 6 px; a first version followed the frame, but the code review asked for the brief (two documents disagree), and at 6 px the row of «Починить кран на кухне» still wrapped in the browser.
6. **Files outside the Files table:** `CardMenu.tsx` (the ⋯ hover vars, brief 7.3), `MobileBoard.tsx` (the tab row of brief 7.6 / frame 21 M), `BoardPage.tsx` (the loading canvas class, frame 25), plus `theme.ts` / `global.css` (Decision 2).

### Deviations

1. «Починить кран на кухне» wraps its Spent time item to a second line (meta gap 8, Decision 5; the frame keeps one line at 6).
2. The Card in focus is drawn by the browser ring (2 px primary, 2 px offset, following the radius). Frame 39 draws the ring as a separate, misplaced node (design reader).
3. The error state is vertically centered (brief §7.5 "centered"). Frame 26 places it at a fixed 260 px from the top.
4. The quick-add input and the «Повторить» button still use Mantine's input and default-button fill. `--mj-input-bg` / `--mj-input-border` are wired globally in 040 (037 follow-up 2).
5. Screenshots are 1× with seed dates relative to 2026-10-22. README deviations 11–13 apply. The shell around the Board is the `main` shell (038 is a separate branch).

### Performance (worker note)

A 51-Card Column on «Ремонт» (50 quick-added Cards in a scratch Instance), scrolled 15 px per frame for 3 s in Playwright Chromium 1440×900: **60 fps, p95 frame 16.8 ms**. No opaque fallback is needed. This is a headless run, so the Owner may repeat it in desktop Chrome Performance.

### Follow-ups

1. Owner question: brief §7.3 meta gap 8 vs frames 21 / 39 at 6 — one of the two should change.
2. Brief or frame: skeleton radius (6 vs 10) and the Card ⋯ bubble (frame) vs no second layer (task note).

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `039-screens/20-board-work.desktop.light.png`, `.dark.png`: translucent radius-12 Columns, glass Cards with edge and shadows, pill chips with the input border, quick add, Column header weights. | frame PNGs 20; design reader spec (`s62kN`, `QqSzY`) |
| AC-2 | `21-board-home.desktop.light.png`, `.mobile.light.png`, `.mobile.dark.png`: ghost column, Completed Card; mobile chips row, edge-to-edge tabs with the 2 px primary indicator and 1 px line, «+ Колонка», the Column header row, 358 px Cards. | frame PNGs 21 |
| AC-3 | `22-board-renovation.desktop.light.png`; `23-board-filter-overdue.desktop.light.png` (checked chip: primary border, check, hint, «1 из 4»); `24-board-search-empty.desktop.light.png`. | frame PNGs 22–24 |
| AC-4 | `25-board-loading.desktop.light.png` (shells, `--mj-skeleton`), `26-board-error.desktop.light.png`, `27-board-quick-add.desktop.light.png`. | frame PNGs 25–27 |
| AC-5 | Card states on the seeded «Дом» / «Работа» Boards. Default: «Записаться к стоматологу». Overdue: «Оплатить коммунальные услуги». Due today: «Созвон с подрядчиком» (20); «Починить кран на кухне» (Сегодня, 18:00) is Overdue in the screenshots taken after 18:00 MSK. Completed: «Заменить лампочку в коридоре». Overrun: «Обновить презентацию для клиента» (20). Muted: «Купить краску» (22). Hover with ⋯: «Купить продукты на неделю» (`card-hover.desktop.light/dark.png`). Keyboard focus: «Оплатить коммунальные услуги» (`card-focus.desktop.light.png`). Placeholder and dragged copy: «Купить продукты на неделю» (`card-drag.desktop.light/dark.png`). | frame `39-card-states` light and dark |
| AC-6 | `Card.test.tsx` 10/10, `MobileBoard.test.tsx` 11/11; all 61 web test files pass unchanged; `go tool task verify` green. | `go tool task verify` |

### Owner decisions (2026-10-22)

1. Decision 5, the meta row gap of 8 px (brief §7.3 over frames 21 / 39 at 6): keep as is.
2. Decision 3, the Card ⋯ without a layer of its own at rest (frame 39 draws a `--mj-card-bg` bubble): keep as is.
