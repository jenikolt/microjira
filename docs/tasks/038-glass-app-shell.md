# 038 — Glass app shell: floating sidebar, header, mobile header and Drawer

## Context

Brief §6 (rewritten by 036) describes the glass shell of `design_experiment2.pen`: the desktop sidebar floats 8 px inside the window with radius 14, blur 30 and a shadow; the header is transparent with a 1 px bottom border; the mobile header and the Drawer are glass; the sidebar top row has no traffic lights (036 D3). 037 added the tokens and the shared glass class. The shell lives in `web/src/components/AppShell/` (`AppLayout`, `Sidebar`, `AppHeader`, `ThemeControl`) and `web/src/features/projects/ProjectNavList.tsx`.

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
