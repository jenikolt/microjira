# 037 — Glass tokens, wallpaper and the login page

## Context

036 rewrote brief §2–§3 for the glass design of `docs/design/design_experiment2.pen`. The theme of 003 (`web/src/theme/theme.ts`: `createTheme` + `cssVariablesResolver`, `web/src/theme/global.css`) still carries the flat v1 values. Every screen reads its colors from these tokens, so this task changes the look of the whole app at once; the login page (frames 01–03) is the one screen that this task brings to the frame exactly, because it is only wallpaper + one glass panel.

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
