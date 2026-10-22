# 038 — Glass app shell: floating sidebar, header, mobile header and Drawer

## Context

Brief §6 (rewritten by 036) describes the glass shell of `design.pen`: the desktop sidebar floats 8 px inside the window with radius 14, blur 30 and a shadow; the header is transparent with a 1 px bottom border; the mobile header and the Drawer are glass; the sidebar top row has no traffic lights (036 D3). 037 added the tokens and the shared glass class. The shell lives in `web/src/components/AppShell/` (`AppLayout`, `Sidebar`, `AppHeader`, `ThemeControl`) and `web/src/features/projects/ProjectNavList.tsx`.

## Goal

On every page the frame around the content matches the glass frames: Agenda `10-agenda-default` (desktop and mobile), `93-tz-hint`, `94-mobile-drawer`.

## Dependencies

- 037 is `review` or `done` (tokens, wallpaper, glass class).
- 003, 030, 035 are `done` (AppShell, mobile header, Drawer, the create dialog outside the Drawer).

## In scope

- Desktop sidebar: floating glass panel per brief §6.1; the main area keeps its position and width (main starts at 240 at 1440).
- Sidebar items (NavLink): the radius, hover and active colors of brief §3; the Overdue Badge per brief.
- Header: transparent, bottom border, items as before.
- Mobile header (< 48em): glass with blur per brief §6.2; the mobile search overlay of 030 uses the same surface.
- Drawer: glass panel, its top row (wordmark, theme control, close).
- Banners (031) keep their place under the header; only their colors follow the tokens.

## Out of scope

- Board, Column, Card (039), Modal and Menu glass (040; the theme Menu inherits it there), motion (041).
- Navigation behavior, drag & drop of Projects, the create dialog placement of 035: no change.
- Traffic lights: not built (036 D3).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/components/AppShell/AppLayout.tsx` | modify | navbar / header / Drawer styles |
| `web/src/components/AppShell/Sidebar.tsx` | modify | floating panel, top row |
| `web/src/components/AppShell/AppHeader.tsx` | modify | transparent header |
| `web/src/components/AppShell/*.module.css` | create or modify | shell classes using the 037 glass class |
| `web/src/theme/theme.ts` | modify only if NavLink / AppShell / Drawer overrides change | |
| `web/src/features/board/board.module.css` | modify | `mobileSearch` surface (030) |

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `/` at 1440×900 light matches `10-agenda-default.desktop.light` for the sidebar and header (the Agenda list may still differ until 042). | frame PNG; screenshot in the Report |
| AC-2 | `/` at 390×844 matches `10-agenda-default.mobile.light`; the open Drawer matches `94-mobile-drawer`. | frame PNGs; screenshots |
| AC-3 | With the browser zone ≠ Owner zone the sidebar hint matches `93-tz-hint`. | frame PNG; screenshot |
| AC-4 | Dark scheme: the sidebar and header match the dark Board frame `20-board-work.desktop.dark` (shell part). | frame PNG; screenshot |
| AC-5 | The 003, 030, 035 shell tests pass unchanged; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task test:web:one FILE=src/components/AppShell/MobileShell.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots in `docs/tasks/038-screens/`.

## Notes for the worker

- Mantine `AppShell` positions the navbar with fixed offsets; the 8 px inset is a visual inset inside the 240 px navbar slot (232 + 8), not a change of `navbar.width`.
- jsdom has no layout and no `backdrop-filter`: check the look on screenshots, not in tests.

## Report

### What changed

- `theme.ts`: `SIDEBAR_GLASS` (`--mj-sidebar-bg`, blur 30, `0 8px 24px` glass shadow) and `MOBILE_HEADER_GLASS` (body fill, blur 24, no shadow), the `--glass-*` values of the shared `.mj-glass` class of 037 for the sidebar panel, the Drawer and the mobile header.
- `AppLayout.tsx`: the navbar is transparent and borderless with an 8 px inset (`sidebarInset`) on top, left and bottom, so the 232 px panel floats in the 240 px slot and the main area still starts at 240. The desktop header is transparent with a 1 px `--mj-border` bottom line (`--app-shell-border-color`); below 48em the header is the glass surface with the same bottom line instead of the glass edge. The local Drawer background is gone (theme, below).
- `Sidebar.tsx`: the desktop sidebar is the glass panel (`mj-glass` + `SIDEBAR_GLASS`, radius xl = 14); top row 52 px (desktop) / 48 px with 8 px right padding (Drawer, frame 94); no 8 px gap above the first item; the bottom block is a `Stack` with 2 px gaps; the Drawer close button is 28 px like the theme control. No traffic lights (036 D3).
- `theme.ts`: `other.drawerWidth` 280 → 232, new `other.sidebarInset` 8 (brief §3.3); a `Drawer` override: `offset` 8, radius xl, `mj-glass` content with `SIDEBAR_GLASS`, overlay `--mj-overlay`.
- `features/settings/TimeZoneHint.tsx`: frame 93 numbers: padding 4 8 6 8, gap 8, info icon dimmed and top-aligned.
- `features/board/board.module.css`: the 030 mobile search overlay composes `mj-glass` with the mobile header values; `.page` reads `--app-shell-header-height` instead of a fixed 48 px.

### Decisions

1. **Desktop header inset 8 px — Owner question.** Brief §6.1 / §3.3 (`header={{ height: 48 }}`) and frames 10 / 20 / 93 disagree here; AGENTS.md asks to stop and ask on such a conflict. The frame look is implemented and the question is in the hand-back to the Owner; reverting is one line (`header={{ height: headerHeight }}` and no `paddingTop`). In frames 10, 20 and 93 the header row starts at y = 8 (the frame padding that floats the sidebar applies to the main column too), so the title lines up with the wordmark and the bottom line sits at y = 56. The app follows the frame: the AppShell header is `headerHeight + sidebarInset` = 56 px on desktop with 8 px top padding, so the visible row stays 48 px; mobile stays 48 px at y = 0. `headerHeight` in `theme.other` is unchanged. The Board page height now reads `--app-shell-header-height`.
2. **No CSS module for the shell.** The Files table offers `AppShell/*.module.css`, but A-14.10 keeps CSS Modules for the Board, Column and Card layouts only (code review). The glass values are theme constants used through Mantine `style` / `styles`, so no new module exists.
3. **`TimeZoneHint.tsx`** is outside the Files table; AC-3 (frame 93) needs its padding, gap and dimmed icon.
4. **Overrides go through `styles` and the theme, not module classes.** `main.tsx` imports the router before `@mantine/core/styles.css`, so CSS modules load before Mantine's unlayered rules and lose ties. The background, border and padding overrides are AppShell `styles`. Where a module must beat `.mj-glass` (030 mobile search border in the Board module), it uses a doubled class (0-2-0).
5. **The Drawer glass lives in `theme.ts`**, not in `AppLayout`, so the overlay color and the glass surface have one place (040 AC-4 checks that no component outside `theme/` styles an overlay).
6. **Burger stays Mantine `Burger`.** The design reader reports a Lucide `menu` icon in a 28 px ActionIcon in frame 10 M; brief §5 lists `Burger` among the icons drawn by Mantine components that "stay as shipped", and Pencil draws them with the closest Lucide icon. Brief wins.
7. The tz hint text wraps at its own width (frame: «Europe/ ⏎ Moscow» at a fixed 178 px text box; app: wraps before «Europe/Moscow»). Brief §6.1 says only "wraps".

### Deviations

1. Screenshots are 1× and show the real seed dates (relative to today, 2026-10-22), not the mockup `now`; README deviations 11–13 (window chrome, wallpaper mesh, blur) apply.
2. The Agenda list itself is not restyled (042).

### Follow-ups

1. Brief §6.1 could state the 8 px header inset (Decision 1) and the Drawer top row (48 px, padding 0 8 0 16, gap 4); README §3 could note that frame 10 M draws the Burger as a `menu` icon.

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `038-screens/10-agenda-default.desktop.light.png` vs the frame: floating panel 8/232/884 at radius 14 with edge and shadow; items 32 px, 2 px apart, from y = 60; «Проекты» 18 px under «Журнал времени»; bottom block with border and 2 px gaps; transparent header with its bottom line at y = 56; title, «Новая задача», theme control as in the frame. Spec values cross-checked by the design reader (frame `fvKw8`). | frame PNG, design reader |
| AC-2 | `10-agenda-default.mobile.light.png`: glass header 48 px with bottom line; `94-mobile-drawer.mobile.light.png`: 232×828 panel at 8 px, radius 14, edge, shadow, dim overlay; top row 48 px with wordmark, theme, close. Extra: `10-agenda-default.mobile.dark.png`, `030-mobile-search.mobile.light.png` (the 030 search overlay on the same surface). | frame PNGs |
| AC-3 | `93-tz-hint.desktop.light.png` (browser zone Europe/Berlin): the hint above «Настройки», info 14 dimmed, 11/16 dimmed text, border above it. | frame PNG |
| AC-4 | `20-board-work.desktop.dark.png`: dark panel `#2C2C2E99` with the dark edge and shadow, active «Работа» on `--mj-active`, transparent header with the dark bottom line (Board area is 039). | frame PNG |
| AC-5 | `AppLayout.test.tsx` 6/6 and `MobileShell.test.tsx` 6/6 pass unchanged; `go tool task verify` green. | `go tool task verify` |

### Owner decisions (2026-10-22)

1. Decision 1, the desktop header inset of 8 px (frames 10, 20, 93 over brief §6.1 `height: 48`): keep as is.
