# 040 — Glass overlays: Menus, Popovers, dialogs and the Task modal

## Context

In `design_experiment2.pen` every overlay is glass: Menu dropdowns (`dropdown-bg`, blur 40, shadow `0 24 60 glass-shadow` + a 2 px shadow, `glass-edge`, radius 10, padding 4, items radius 6), Popovers and the DatePicker, confirm and form Modals, the Task modal (body fill, blur 40, radius 14) and the lightbox, over the `overlay` dim. Brief §8–§9 (rewritten by 036) hold the values. Today these are stock Mantine overlays (brief v1 §2: "Overlays keep Mantine's default shadows").

## Goal

Every Menu, Popover and dialog matches its glass frame, through theme-level overrides, so no screen styles its own overlay.

## Dependencies

- 037 is `review` or `done`.
- 015, 016, 017, 018, 021, 022 are `done`.

## In scope

- Theme overrides (`components` in `theme.ts` + the 037 glass class) for `Menu`, `Popover`, `Modal` (content, header, overlay), `Tooltip` if the brief changes it, `Select`/`Combobox` dropdowns, the DatePicker popover, `notifications`.
- The Task modal: desktop 960 and mobile full screen per brief §8; its right pane surface; the read-only Archived variant; the conflict Alert.
- Confirm and form dialogs of brief §9 (Column delete, Final flag, Archive all, Project new / delete, Task delete, Move to Project, New Task), the lightbox.

## Out of scope

- Opening and closing animations (041). Dialog behavior and copy: no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/theme/theme.ts` | modify | overlay component overrides |
| `web/src/theme/global.css` | modify | overlay classes if `classNames` are needed |
| `web/src/features/task/*.tsx` / CSS module | modify only where the Task modal panes set their own surface | |
| `web/src/features/attachments/AttachmentLightbox.tsx` | modify only if needed | |

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Menus match `11-agenda-row-menu`, `28-board-column-menu`, `29-board-card-menu` (desktop and mobile), `33-board-project-menu`. | frame PNGs; screenshots |
| AC-2 | Confirm dialogs match `30`, `31`, `32`, `41`, `57`; form dialogs match `40`, `58`, `59`. | frame PNGs; screenshots |
| AC-3 | The Task modal matches `50-task-modal` desktop light / dark and mobile light / dark, `51`, `53`, `54`, `55`; the deadline popover matches `52`; the lightbox matches `56`. | frame PNGs; screenshots |
| AC-4 | No component outside `theme/` sets an overlay background, blur or shadow (one place). | `rg "backdrop-filter" web/src` lists only `theme/`; reviewer on a different model |
| AC-5 | The 015–022, 031 and 035 tests pass unchanged; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots in `docs/tasks/040-screens/`.

## Notes for the worker

- Mantine renders Menu/Popover/Modal into portals: style them through theme `classNames`/`styles`, not through a parent selector.
- The Task modal is the biggest surface with blur; check that typing in the Description editor stays smooth (no repaint of the blurred backdrop per key).
