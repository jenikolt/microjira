# 066 — The desktop header turns to glass while the page is scrolled

## Context

On desktop the app header (`AppShell.Header`, brief 6.1) is fixed and transparent: no fill, no blur, the wallpaper shows through. The page scrolls on `body`, so a long page slides under the header and its text mixes with the page title, «Новая задача» and the theme control.

Found by the Owner on 2026-10-25 on the Settings page in the mockup app (task 045, frame 80 with the planned «Архив» section): at 1440×700 the section «Общие» shows through «Настройки». The frames do not show it: every frame is a still page at scroll position 0. Every long desktop page has it: Settings, the Agenda, the Timesheet, the Archive. The Board does not: its canvas scrolls inside itself. Mobile does not: its header is already glass (6.2).

Mechanism (paths relative to `web/src/`): `components/AppShell/AppLayout.tsx` gives the desktop header `backgroundColor: 'transparent'` and no `mj-glass` class; brief 6.1 asks for exactly that.

The Owner chose on 2026-10-25 (task 045 session): at rest the header stays transparent; once the page is scrolled it takes the glass of the mobile header. A fix inside task 045 was declined (mockup rule 4): this task carries it.

## Goal

On a desktop page scrolled away from its top, the header is a glass bar (fill `--mantine-color-body`, blur 24, the 1 px `--mj-border` bottom line, no shadow) and the content under it is blurred, not readable through it. At scroll position 0 the header looks exactly as today, so every v1 frame stays unchanged.

## Dependencies

- 038, 042 are `done`: the glass app shell and the glass pages.
- 044 is `done`: the mockup app, used to prove that no frame at rest changes.

## In scope

- Brief §2 (glass table) and 6.1 (Header): the scrolled desktop header state.
- `AppLayout`: the desktop header takes the header glass while the window scroll position is above 0, and drops it at 0.
- A regression test of the switch.
- The Report.

## Out of scope

- The mobile header, the sidebar, the Drawer, the Board canvas: unchanged.
- Moving the page scroll from `body` into `AppShell.Main` (the Owner's option B, declined).
- A transition of the switch: the glass appears and disappears at once (**decision**, as the hover states of brief §2 under reduced motion); a motion change needs the Owner.
- New tokens, i18n text, API, backend: no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/brief.md` | modify | §2 glass table row «Desktop header, scrolled (6.1)»; 6.1 Header: transparent at scroll position 0, glass while scrolled |
| `web/src/components/AppShell/AppLayout.tsx` | modify | the scrolled state of the desktop header |
| `web/src/theme/theme.ts` | modify | the header glass constant serves both headers (rename `MOBILE_HEADER_GLASS` → `HEADER_GLASS`, its comment names 6.1 and 6.2) |
| `web/src/components/AppShell/AppLayout.test.tsx` | modify | the regression test |

Generated (do not edit): none. No dependency is added (`useWindowScroll` comes from `@mantine/hooks`, already pinned).

## Contracts

- Desktop, `window.scrollY > 0`: the header element has the class `mj-glass` and the glass variables of the mobile header (`--glass-fill: var(--mantine-color-body)`, `--glass-blur: 24px`, `--glass-shadow: none`), `border: 0` and `border-bottom: 1px solid var(--mj-border)`; the top padding (sidebar inset) stays.
- Desktop, `window.scrollY === 0`: the header is as today (transparent, no `mj-glass`).
- Mobile: unchanged.

## Steps

1. Reproduce: `go tool task dev`, desktop window 1440×700, `/settings`, scroll down; see the sections under the header.
2. Edit brief §2 and 6.1 (the Files row).
3. Write the red test, then the switch in `AppLayout`.
4. Run the Verify commands; repeat step 1 for the screenshots of AC-3.
5. Append the Report and set the status to `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | On desktop, after a scroll event with `scrollY > 0` the header carries `mj-glass` and the Contract's variables; after a scroll back to 0 it carries neither. | the Contract above; reviewer on a different model |
| AC-2 | `go tool task mockups:shots` writes every frame variant; the desktop frames at rest (10, 20, 60, 80 and the rest) show no header change against `main`. | approved mockup frames; `mockups:shots` |
| AC-3 | `task dev`, 1440×700, Settings and the Agenda scrolled, light and dark: the header is glass, the content under it is blurred. Screenshots in `docs/tasks/066-screens/`. | brief §2, 6.1 as edited here; Owner |
| AC-4 | `go tool task verify` is green; no generated file and no dependency changes. | `go tool task verify`; `git diff --stat` |

## Verify

```
go tool task verify
go tool task mockups:shots
$env:MICROJIRA_PASSWORD='<pw>'; go tool task dev
```

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, no generated code or dependency changed, the screenshots of AC-3 named in the Report (git-ignored), the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- The planned Settings page of task 045 (`web/mockups/planned/src/features/settings/SettingsPage.tsx`) needs no change: the header belongs to `AppLayout`.
- `.mj-glass` writes a 1 px `--mj-glass-edge` border on all sides; the mobile header overrides it with `border: 0` + the bottom line. Do the same for the desktop header.
- Do not open any `docs/design/*.pen` (R14).

## Report

Changed: brief §2 (new glass row «Desktop header, scrolled»), the §2 header sentence and 6.1 Header; `HEADER_GLASS` (renamed from `MOBILE_HEADER_GLASS`); `AppLayout` reads `useWindowScroll()` and gives the desktop header the glass (`mj-glass`, variables, `border: 0` + bottom line, sidebar-inset top padding kept) while `scroll.y > 0`; regression test in `AppLayout.test.tsx`.

Decisions: none beyond the task (no transition, as the task says). Size: routine (4 files, no escalation).

Oracles:
- AC-1: reviewer on a different model against the Contract; test `desktop header is glass only while the page is scrolled` pins it (regression proof only).
- AC-2: `go tool task mockups:shots` wrote all 84 variants; at scroll 0 the header branch is the unchanged transparent one (code path identical to `main`). No pixel diff against `main` was made; the reviewer or Owner can compare.
- AC-3: brief §2 and 6.1 as edited here, then the Owner. `go tool task dev` with a local password and a seeded scratch data dir (`microjira seed`), Playwright Chromium at 1440x700, wheel scroll by 160 px (`scrollY` 160, header has `mj-glass` in all four); the header is the glass bar with the bottom line and the content under it is blurred. Screenshots (git-ignored, not committed):
  - `docs/tasks/066-screens/066-settings-scrolled-1440x700-light.png`
  - `docs/tasks/066-screens/066-settings-scrolled-1440x700-dark.png`
  - `docs/tasks/066-screens/066-agenda-scrolled-1440x700-light.png`
  - `docs/tasks/066-screens/066-agenda-scrolled-1440x700-dark.png`
- AC-4: `go tool task verify` green; no generated file or dependency changed.

Deviations: repair round 1 (review findings): the AC-3 screenshots were added as listed above and the follow-ups line was added; no code changed.

Follow-ups: none.
