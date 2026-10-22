# 037 — Glass tokens, wallpaper and the login page

## Context

036 rewrote brief §2–§3 for the glass design of `docs/design/design.pen`. The theme of 003 (`web/src/theme/theme.ts`: `createTheme` + `cssVariablesResolver`, `web/src/theme/global.css`) still carries the flat v1 values. Every screen reads its colors from these tokens, so this task changes the look of the whole app at once; the login page (frames 01–03) is the one screen that this task brings to the frame exactly, because it is only wallpaper + one glass panel.

Prefactor: the Project color expression `` `var(--mantine-color-${color}-6)` `` is written out in six components (`ProjectNavList`, `ProjectModal`, `AgendaRow`, `TimesheetRow`, `TimesheetToolbar`, …). The glass design gives each Project color its own light and dark value, so the expression moves into one helper first.

## Goal

The app uses the glass tokens of brief §3 in both color schemes, the wallpaper sits behind every page, one shared glass style exists for later surfaces, and `/login` matches frames 01–03.

## Dependencies

- 036 is `review` or `done`: brief §2, §3 and the README token table hold the glass values; `screens/01-login-*.png` are the glass exports.
- 003, 008 are `done` (theme, login page).

## In scope

- `theme.ts`: radius scale, the custom palettes and primary shades that brief §3.1 sets, filled-hover values, the glass `--mj-*` colors of brief §3.2 for light and dark, `--mj-glass-edge`, `--mj-glass-shadow`, `--mj-wall-1…9`, `--mj-dot-<color>`.
- `global.css`: the wallpaper on `body` (brief: layered radial gradients, fixed), a shared glass class or mixin (fill + `backdrop-filter` + edge + shadow, with the `@supports not` opaque fallback of brief §2).
- One helper for the Project color (`--mj-dot-<color>`) and its use in every component that draws a Project dot or swatch.
- Login page panel = glass, per frames 01, 02, 03.
- `theme.test.ts`: pin the new token values.

## Out of scope

- Sidebar, header, Drawer (038); Board, Column, Card (039); Modal, Menu, Popover (040); motion (041); page-by-page fixes (042). These surfaces will look half-done after this task: new colors, old structure. That is expected.
- No new dependency, no API, no i18n change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/theme/theme.ts` | modify | tokens, palettes, resolver |
| `web/src/theme/theme.test.ts` | modify | token values light and dark |
| `web/src/theme/global.css` | modify | wallpaper, glass class, fallback |
| `web/src/theme/projectColor.ts` | create | `projectColorVar(color)` → `var(--mj-dot-<color>)` |
| `web/src/features/projects/ProjectNavList.tsx`, `ProjectModal.tsx` | modify | use the helper |
| `web/src/features/agenda/AgendaRow.tsx` | modify | use the helper |
| `web/src/features/timesheet/TimesheetRow.tsx`, `TimesheetToolbar.tsx` | modify | use the helper |
| `web/src/features/auth/LoginPage.tsx` (+ its CSS module if any) | modify | glass panel |

The names are suggestions; follow the code and record the choice under Decisions.

## Contracts

- Values: brief §3 only. Where a Pencil variable has no brief row, the design reader gives the `.pen` value and the Report names it.
- Mantine components must keep their stock structure; colors come through `createTheme` keys and CSS variables, not per-component inline colors.
- The glass class is the one place that writes `backdrop-filter`; later tasks reuse it.
- Without `backdrop-filter` support the surfaces stay readable (opaque fallback).
- `prefers-color-scheme` / «Авто / Светлая / Тёмная» keep working (P-19).

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Every `--mj-*` value and the primary, text, dimmed, anchor and body colors equal brief §3 in light and dark. | brief §3 / README token table; `theme.test.ts` is regression proof |
| AC-2 | `/login` at 1440×900 light matches `01-login-default`, the wrong-password state matches `02-login-error`, the throttled state matches `03-login-throttled`; 390×844 matches `01-login-default.mobile.light`. | the frame PNGs; screenshots in the Report |
| AC-3 | The Project dots in the sidebar, Agenda, Timesheet and Project modal use the glass Project colors in both schemes; no `--mantine-color-${…}-6` remains for Project colors. | brief §3 dot rows; `rg "mantine-color-\$\{" web/src` |
| AC-4 | With `backdrop-filter` disabled (DevTools: uncheck the property) the login panel stays opaque and readable. | the Owner |
| AC-5 | `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task test:web:one FILE=src/theme/theme.test.ts
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots of AC-2 committed in `docs/tasks/037-screens/`.

## Notes for the worker

- Read the frames through the design reader (R14); the frame spec is text.
- `primaryShade` `{ light: 6, dark: 5 }` means the light primary is shade 6 and the dark one shade 5 of the custom tuple: put the design values there; Mantine derives hover from the next shade, so set the filled-hover variables explicitly when brief §3 gives `primary-hover`.
- Remember brief §15: `--mantine-color-<color>-text` is shade 4 in dark; state text keeps using `--mj-*`.

## Report

### What changed

- `web/src/theme/theme.ts`: radius scale 4/6/8/10/14 and `defaultRadius` `'lg'`; custom `blue`, `red`, `orange`, `green` tuples (Mantine's default tuple with the brief §3.1 values at shades 4–7, 5–6); `black` `#1D1D1F`; `NavLink` root radius `md` → `lg` (brief §3.1 says 10, which is `lg` on the new scale). `cssVariablesResolver` now writes every brief §3.2 row: the Mantine overrides (`body`, `text`, `dimmed`, `bright`, `anchor`, `error`, `blue-light`, dark `blue-filled-hover`, `red-light`, `orange-light`, `orange-text`, `gray-light`, `default-color`, `default-hover`) and every `--mj-*` color, including `--mj-glass-edge`, `--mj-glass-shadow`, `--mj-wall-1…9` and `--mj-dot-<color>`.
- `web/src/theme/global.css`: the wallpaper on `body` (brief §2 recipe: `--mj-wall-5` base, nine radial layers at the mesh points, 60 %, fixed, `100dvh`); the shared `.mj-glass` class (fill + `backdrop-filter` with the `-webkit-` twin + edge + shadow), set per surface through `--glass-fill`, `--glass-blur`, `--glass-shadow`; the `@supports not` opaque fallback.
- `web/src/theme/projectColor.ts` (new): `projectColorVar(color)` → `var(--mj-dot-<color>)`, used by `ProjectNavList`, `ProjectModal`, `AgendaRow` (×2), `TimesheetRow` (×2), `TimesheetToolbar`.
- `web/src/features/auth/LoginPage.tsx` + `LoginPage.module.css` (new): the panel is `Paper` with `mj-glass`, fill `--mj-card-bg`, blur 40, shadow `0 24px 60px var(--mj-glass-shadow)`, radius 16, 360 px, padding 24; the opaque `bg` on the page and the panel are gone, so the wallpaper shows.
- `web/src/theme/theme.test.ts`: pins the complete light and dark resolver output, the radius scale, `defaultRadius`, `black`, the palette shades and the helper.

### Decisions

1. **Shared glass = one global class plus three custom properties** (`.mj-glass`, `--glass-fill`, `--glass-blur`, `--glass-shadow`), in `global.css` like the existing `mj-nav` / `mj-rte-control` classes. Later surfaces (038–040) set the three properties; the class is the only place that writes `backdrop-filter`. The defaults (Card fill, blur 16) only keep a bare `mj-glass` readable.
2. **Radius stays a Mantine prop** (`radius={16}` on `Paper`), not part of the glass class: the radii differ per surface and Mantine already owns them.
3. **Login uses a CSS module.** A-14.10 keeps CSS modules for the Board layouts, but the task's Files table allows "its CSS module if any"; the module holds only the three glass properties.
4. **Opaque fallback.** Brief §2 wants "fill at alpha 1". Where relative color syntax exists, the fallback is exactly `rgb(from <fill> r g b)`. A browser without `backdrop-filter` usually lacks relative colors too, so the outer fallback paints the fill over the opaque `--mj-wall-5`: opaque and readable, but a blend, not the exact hue. No new opaque tokens were invented (they are not in brief §3).
5. **Palettes** are built from `DEFAULT_THEME.colors` with the brief shades replaced, so "the other shades keep Mantine's default values" holds by construction.
6. **Explicit `--mantine-color-anchor` and `--mantine-color-error`** in both schemes, although the tuples already produce the same values: the resolver then lists every Mantine row of §3.2 and the test pins it.
7. `theme.other` (`drawerWidth` 280, no `sidebarInset`) is left for 038, which owns the sidebar and Drawer.

### Deviations

1. **Masked dots are red in 02 and 03**; the frames draw them in text color. This is Mantine 9.7.2's stock error state (`--input-color: var(--mantine-color-error)` on every input with `data-error`). Brief §1.5 keeps Mantine defaults where it sets nothing, and changing it would restyle every input error of the app, so it is left to the Owner (follow-up 1).
2. 03 shows «Повторите через 15 мин.»: the real `retryAfterSeconds` right after the 6th attempt; the mockup uses 12 (brief §10.1).
3. Screenshots are 1× (the frames are 2×) and have no mockup window chrome (README deviation 11); the wallpaper is the CSS approximation (README deviation 12).

### Follow-ups

1. Resolved by the Owner on 2026-10-22: the red masked dots stay (Mantine stock error state, Deviation 1).
2. 038–040 should reuse `.mj-glass`; inputs and default buttons still use Mantine's opaque fill until `--mj-input-bg` / `--mj-input-border` are wired (040/042).

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | Every `--mj-*` and Mantine value equals brief §3.2 / README §2 in light and dark; primary blue.6 `#007AFF` / blue.5 `#0A84FF`, text `#1D1D1F` / `#F5F5F7`, dimmed, anchor, body as in the table. Checked row by row by the spec reviewer on a different session; `theme.test.ts` is regression proof. | brief §3, README §2 |
| AC-2 | `037-screens/01-login-default.desktop.light.png`, `01-login-default.mobile.light.png`, `02-login-error.desktop.light.png`, `03-login-throttled.desktop.light.png` vs the frame PNGs: wallpaper, panel size, radius, edge, shadow, wordmark, field, button match; deviations 1–3 above. | frame PNGs; the Owner |
| AC-3 | All seven Project dot/swatch sites call `projectColorVar`; `rg "mantine-color-\$\{" web/src` has no match. | brief §3.2 dot table; `rg` |
| AC-4 | `037-screens/ac4-no-backdrop-filter.mobile.light.png`: `backdrop-filter: none` set on the panel in Chromium; the panel stays `rgba(255,255,255,0.85)` and readable. The `@supports not` branch itself cannot be triggered in a current Chromium. Accepted by the Owner on 2026-10-22, including that the `@supports not` branch is not exercised. | the Owner |
| AC-5 | `go tool task verify` green (61 web test files / 356 tests, Go tests, lint, gen:check, build). | `go tool task verify` |

Extra: `037-screens/01-login-default.mobile.dark.png` shows the dark scheme (no dark login frame exists; P-19 switching still works).

### Owner decisions (2026-10-22)

1. Deviation 1, red masked dots in 02 and 03: keep as is.
2. AC-4: accepted as checked (panel readable without `backdrop-filter`; the `@supports not` branch stays unexercised).
3. Decision 4, the blended outer fallback where relative color syntax is missing: keep as is.
