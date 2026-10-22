# 042 — Glass pages: Agenda, Archive, Timesheet, Settings, Not found, banners

## Context

037–040 moved the tokens, the shell, the Board and the overlays to the glass design of `design_experiment2.pen`. The list pages and Settings inherit most of it through the tokens, but their own rows, group headers, panels and empty states still have the flat v1 surfaces (brief §10, rewritten by 036). This task compares each remaining frame with the app and closes the gaps.

## Goal

Every frame of the README table that is not covered by 037–041 matches the app; after this task the whole frame set of `design_experiment2.pen` is met.

## Dependencies

- 038, 039 and 040 are `review` or `done`.

## In scope

- Agenda: rows, group headers, row hover, empty states (10, 12, 13).
- Archive: table and mobile rows, empty state (60, 61).
- Timesheet: toolbar, group bars, rows, empty state (70, 71).
- Settings: sections and the Telegram states (80 desktop / mobile, light / dark; 81).
- Not found (90), banners (91, 92).
- Any residual gap found on a frame of 037–040 while comparing: fix it here and list it in the Report.

## Out of scope

- Behavior and copy. Motion (041).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/agenda/*`, `archive/*`, `timesheet/*`, `settings/*` | modify only the components whose surface differs from the frame | |
| `web/src/components/NotFoundPage.tsx`, `AppBanners.tsx` | modify only if needed | |

Expect more than 15 hand-written files only if many pages set their own surface; then split into Parts per page group and commit each Part (AGENTS.md budget).

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `10`, `12`, `13` Agenda frames match. | frame PNGs; screenshots |
| AC-2 | `60` (desktop, mobile), `61` Archive frames match. | frame PNGs; screenshots |
| AC-3 | `70` (desktop, mobile), `71` Timesheet frames match. | frame PNGs; screenshots |
| AC-4 | `80` (desktop / mobile × light / dark) and `81` Settings frames match. | frame PNGs; screenshots |
| AC-5 | `90`, `91`, `92` match. | frame PNGs; screenshots |
| AC-6 | All page tests pass unchanged; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots in `docs/tasks/042-screens/` (seeded Instance).

## Notes for the worker

- 032 (`task screenshots`) can produce the comparison PNGs for every frame once it is done; until then take them by hand at 1440×900 and 390×844.
