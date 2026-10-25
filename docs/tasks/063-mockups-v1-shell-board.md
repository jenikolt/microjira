# 063 — Mockups of the v1 frames: login, Agenda, shell states, Board, menus and Project dialogs

## Context

044 built the mockup app (ADR 0008) and three pilot frames: 01-login-default, 20-board-work and 21-board-home. This task registers the other v1 frames of brief §13 from 02 to 41 and from 90 to 94, so the gallery shows the app as built before the planning frames (045–050) change it. 064 registers the Task modal, Archive, Timesheet and Settings frames.

A v1 frame is the real page with recorded data, so drawing it means a registry entry plus what the entry needs to reach its state: recorded requests, a recorded scenario instance, a per-request override or `play` steps. The «How to reach» column of brief §13 says how; the mockup reaches the same state without a server.

## Goal

The gallery shows every v1 frame of brief §13 from 02 to 41 and from 90 to 94 in its variants, and each one matches its §13 row.

## Dependencies

- 044 (mockup app, recorder, registry, gallery, screenshots).

## In scope

- Part A — login, Agenda and the shell states: 02-login-error, 03-login-throttled, 10-agenda-default, 11-agenda-row-menu, 12-agenda-empty, 13-agenda-no-projects, 90-not-found, 91-banner-offline, 92-banner-new-version, 93-tz-hint, 94-mobile-drawer.
- Part B — Boards: 22-board-renovation, 23-board-filter-overdue, 24-board-search-empty, 25-board-loading, 26-board-error, 27-board-quick-add, and the design-only sheet 39-card-states (D/L, D/D): a registry entry with its own element that lays out the Card component of `web/src/features/board/` in the four Column panels of its §13 row.
- Part C — Board menus and Project dialogs: 28-board-column-menu, 29-board-card-menu, 30-board-column-delete, 31-board-final-confirm, 32-board-archive-all, 33-board-project-menu, 40-project-new, 41-project-delete.
- The recorder gains what these frames need:
  - requests: the «Ремонт» Board, the search and the filter queries, the Archive counts that the dialogs show;
  - scenario instances: an instance has optional setup steps that run after the seed, through the API. 12 needs `seed` plus «Готово» on every Agenda Task. A scenario never changes `seed` itself.
- Per-request overrides where §13 uses a Playwright route: 03 answers 429 with `Retry-After` for 12 min; 25 delays `getBoard` without end; 26 answers 500; 91 fails every request after the first render with a network error; 92 answers `getMeta` with another version.

## Out of scope

- Any file under `web/src/`. When the real page differs from its §13 row, the frame shows the page as it is: record the difference under Follow-ups as a product bug and tell the Owner. Never change the frame to hide it.
- Planning additions on these frames (phases A–D: 045–050).
- The Task modal, Archive, Timesheet and Settings frames (064).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/fixtures/requests.json` | modify | requests and scenario instances of the Parts |
| `internal/httpapi/mockfixtures_test.go` | modify | Part A: scenario setup steps |
| `web/mockups/fixtures/recorded/**` | generate | recorded answers |
| `web/mockups/src/frames/login.ts`, `agenda.ts`, `shell.ts` | create or modify | Part A entries |
| `web/mockups/src/frames/board.ts`, `web/mockups/src/frames/CardStatesSheet.tsx` | create or modify | Part B entries, sheet 39 |
| `web/mockups/src/frames/board-menus.ts`, `projects.ts` | create | Part C entries |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — login, Agenda, shell states | 1–3 | AC-1–AC-3, AC-6 | about 5 |
| B — Boards and sheet 39 | 4–5 | AC-1, AC-4, AC-6 | about 3 |
| C — Board menus, Project dialogs | 6–7 | AC-1, AC-5, AC-6 | about 3 |

Commits: `feat(mockups): login, Agenda and shell frames [task-063 part A]`, `feat(mockups): Board frames and the Card states sheet [task-063 part B]`, `feat(mockups): Board menus and Project dialogs [task-063 part C]`.

## Steps

1. Read brief §13 (the notes and the rows of this task), §6, §9, §10.1, §10.2, §10.6, §7, and seed.md.
2. Part A: scenario instances in the recorder, the requests, the entries, the overrides.
3. Check each Part A variant in the gallery against its §13 row; screenshots (`go tool task mockups:shots`) into `docs/tasks/063-screens/part-A/`; commit Part A.
4. Part B: the Board requests and entries, the overrides of 25 and 26, sheet 39.
5. Check, screenshots into `part-B/`, commit Part B.
6. Part C: the `play` steps of the menus and dialogs.
7. Check, screenshots into `part-C/`, Report, commit Part C, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Each frame of the Part shows the "Shows" text of its brief §13 row with the seed values, in exactly the variants of its Files column (`docs/design/README.md`). | brief §13 and seed.md; the Owner in the gallery |
| AC-2 | 12 and 13 come from recorded instances (Agenda done, fresh), not from edited JSON: `requests.json` names their setup, and `mockups:fixtures` reproduces them. | Verify commands; `git status` |
| AC-3 | 91, 92 and 93 show their banner or hint over a working page; 94 shows the Drawer over the Agenda at 390×844. | brief §13 rows 91–94; the Owner |
| AC-4 | 39 shows the four panels with the Cards of its §13 row in the listed order, light and dark, without captions. | brief §13 row 39, §7.3; the Owner |
| AC-5 | The menus and dialogs of Part C open from `play` steps alone, and their screenshots show the hovered or open item of the row. | brief §13 rows 28–41; screenshots |
| AC-6 | No frame logs a request warning; the registry guard of 044 passes. | browser console; `go tool task verify` |

## Verify

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. Recorded files are generated. Screenshots stay git-ignored.

## Notes for the worker

- The v1 frames show v1: the planned additions in the §13 rows (marked with phase letters) come with 045–050.
- A state that Playwright reaches by hover (the row of 11) shows in the screenshot; the live frame shows the nearest state that a click reaches.
- Brief §13 row 03 says the throttle blocks later logins; the mockup has no throttle state, so only frame 03 gets the 429 override.
