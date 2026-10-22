# 041 — Motion: springs and transitions of the glass design

## Context

The «Motion / macOS glass» sheet of `design_experiment2.pen` and the Motion section of the brief (036) define five tokens and four sequences:

| Token | Value | Used for |
|---|---|---|
| `spring.snappy` | response 0.30 s, damping 0.86 | press, hover, Switch, Chip |
| `spring.smooth` | response 0.45 s, damping 1.0 | Modal, Drawer, Task modal |
| `ease.out` | 180 ms, `cubic-bezier(.2,.8,.2,1)` | Menu, Popover, Tooltip |
| `ease.inOut` | 240 ms, `cubic-bezier(.4,0,.2,1)` | Column reorder, layout shift |
| `fade` | 120 ms linear | overlay dim; every transform under reduced motion |

- Modal opens: `spring.smooth`; 0 ms scale .96, y +12, opacity 0 → 80 ms scale .98, opacity .6 → 160 ms scale 1.005 → 240 ms rest. The overlay fades on its own 120 ms track. Close runs the same path in 180 ms.
- Card drag: lift on `spring.snappy` (120 ms: scale 1.03), follow the pointer 1:1 (tilt 2°, shadow 40), settle on `spring.smooth` (drop + 300 ms: scale 1); siblings slide with `ease.inOut`.
- Menu pops: `ease.out` from the anchor corner; 0 ms scale .92, opacity 0 → 60 ms .97 / .7 → 120 ms 1; items do not animate on their own.
- Hover & press: `spring.snappy`; hover lifts 1 px and brightens the glass (`--mj-card-hover`, shadow 24); press scales to .98; release springs back.
- `prefers-reduced-motion`: every transform becomes a 120 ms crossfade.
- Animate only `transform` and `opacity`; `backdrop-filter` stays static.

The Owner chose real springs with the `motion` library (036 D2); 036 pins its version in A-2.

## Goal

Overlays, Cards and Column reorder move as the Motion sheet shows, at 60 fps, and stay still under reduced motion.

## Dependencies

- 036 (A-2 `motion` row, confirmed by the Owner), 039 and 040 are `review` or `done`.

## In scope

- Install `motion` at the A-2 version (exact, `save-exact`).
- One motion module: the five tokens as constants, a `useReducedMotion`-aware helper.
- Modal / Drawer / Task modal: `spring.smooth` open path, 180 ms close, overlay fade. Prefer driving Mantine's `transitionProps` (custom `transition` object; `motion`'s `spring()` can give a CSS `linear()` easing) over replacing Mantine components; record the choice under Decisions.
- Menu / Popover / Tooltip: `ease.out` from the anchor corner (`transformOrigin` from the placement).
- Card hover lift and press (desktop pointer only; `(hover: hover)`), Chip and Switch press.
- Card drag: lift, tilt, shadow and settle on the `DragOverlay` copy; siblings use `ease.inOut` through @dnd-kit `transition`.
- Reduced motion: every transform replaced by a 120 ms crossfade.

## Out of scope

- New animations not on the sheet (page transitions, list item enter/exit).
- Visual surfaces (037–040), behavior.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/package.json`, `web/package-lock.json` | modify | `motion` |
| `web/src/theme/motion.ts` | create | tokens, reduced-motion helper |
| `web/src/theme/theme.ts` | modify | `transitionProps` defaults of Modal, Drawer, Menu, Popover, Tooltip |
| `web/src/features/board/BoardCanvas.tsx`, `Card.tsx`, `Card.module.css` | modify | drag overlay, hover and press |
| `web/src/features/task/TaskModal.tsx` | modify only if the theme default does not reach it | |
| `web/src/theme/motion.test.ts` | create | tokens and reduced-motion mapping (regression) |

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `motion` is installed at the exact A-2 version; no other dependency changes. | A-2; `git diff web/package.json` |
| AC-2 | Modal open / close, Menu pop, hover & press and Card drag follow the four sequences of the Motion sheet (a screen recording or frame-by-frame screenshots at the sheet times in the Report). | Motion sheet `vDLc2`; the Owner |
| AC-3 | With `prefers-reduced-motion: reduce` (DevTools rendering emulation) no element moves or scales; overlays and Cards crossfade in 120 ms. | Motion sheet note; the Owner |
| AC-4 | Chrome Performance on the seeded «Работа» Board: Card drag and Modal open keep ≥ 55 fps on the dev machine; the trace summary is in the Report. | the trace |
| AC-5 | Keyboard drag (Space / arrows / Esc, brief §2) and the 012/014 drag tests still pass; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task test:web:one FILE=src/features/board/dragDrop.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md (dependency at the exact A-2 version). Recordings or screenshots in `docs/tasks/041-screens/`.

## Notes for the worker

- jsdom has no animation timing: tests check the reduced-motion mapping and the token constants, not motion.
- Animate only `transform` and `opacity` (sheet rule); a transformed ancestor creates a new containing block for `position: fixed` children — watch the mobile search overlay of 030 and Mantine portals.
