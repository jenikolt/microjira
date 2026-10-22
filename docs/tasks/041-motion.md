# 041 — Motion: springs and transitions of the glass design

## Context

The «Motion / macOS glass» sheet of `design.pen` and the Motion section of the brief (036) define five tokens and four sequences:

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

## Report

### What changed

- `motion` 13.5.1 installed with `--save-exact` (A-2); `package.json` gains only this line, and the lockfile only its subtree (`framer-motion`, `motion-dom`, `motion-utils`).
- `theme/motion.ts` (new):
  - the five tokens of brief §16;
  - `springTiming`: samples a spring with `motion`'s `spring()` into a CSS duration and a `linear()` easing;
  - the CSS variables `--mj-spring-snappy`, `--mj-spring-smooth`, `--mj-ease-out`, `--mj-ease-in-out`, `--mj-fade` (set by `cssVariablesResolver`);
  - `overlayTransitions(reduced)`: the Mantine `transitionProps` of the Modal, the Drawer, the overlay dim, Menu / Popover and Tooltip;
  - `sortableTransition(reduced)` and `dropAnimation(reduced)` for @dnd-kit;
  - `useReducedMotion()` and `useModalPresence(onClose)`.
- `theme.ts`: `theme` and `reducedMotionTheme` = the glass theme of 037–040 + the transitions of `overlayTransitions(false / true)`. `Menu` and `Popover` dropdowns get the `mj-pop` class.
- `main.tsx`: a `ThemeProvider` gives `MantineProvider` the reduced theme while the OS asks for reduced motion.
- `global.css`:
  - `.mj-pop`: the transform origin is the anchor corner, from Mantine's `data-position`.
  - Chip and Switch press: `scale .98` on `spring.snappy`.
  - A reduced-motion block: no press transform, Mantine's `.mantine-active` button press included.
- Board:
  - `Card.module.css`, desktop pointer only (`hover: hover`): hover = `translate 0 -1px` + shadow 24; press = `scale .98`; both on `spring.snappy`.
  - The `DragOverlay` copy lifts with `mj-card-lift` (scale 1.03, tilt 2°, shadow 40) on `spring.snappy`, and settles with `mj-card-settle` in 300 ms on `spring.smooth`.
  - `Card.tsx` and `Column.tsx`: the @dnd-kit sortable `transition` is `ease.inOut`.
  - `BoardCanvas.tsx`: `DragOverlay dropAnimation` = 300 ms on `spring.smooth`; it sets `data-settling`.
- `TaskModal.tsx`, `AttachmentLightbox.tsx`, `ColumnDialogs.tsx` (`DeleteColumnModal`), `MoveToProjectDialog.tsx`: `useModalPresence` (Decision 5).
- `BoardCanvas.tsx`, after the review:
  - `measuring.draggable` = `unscaledRect` (Decision 10).
  - `data-card-drag` on the canvas while a Card is in the air, so the Cards under the pointer do not lift.

### Decisions

1. **Mantine `transitionProps`, not replaced components.**
   - Every overlay stays a Mantine component.
   - A custom transition object carries `transitionDuration` and `transitionTimingFunction` per state, because Mantine spreads the state styles after its shared timing. So the open runs on the spring, the close on 180 ms.
   - `motion` gives only the spring maths (`spring()` → `linear()`). The app renders no `m` components, so the A-2 note "use `LazyMotion` + `m`" does not apply. The app imports only `spring` from `motion`.
2. **Spring mapping: the sheet physics, not `visualDuration`.**
   - Brief §16 defines response as the period of the undamped spring and asks 041 to check the mapping `{ visualDuration: response, bounce: 1 - damping }`.
   - In `motion` 13.5.1 the spring period is `visualDuration × 1.2`, so that mapping is 20 % slower than the sheet. At 240 ms the Modal would be at 77 % of its path instead of 85 %.
   - `springTiming` uses the physics directly: stiffness `(2π / response)²`, damping `4π · ratio / response`, mass 1.
   - Result: `spring.smooth` = 700 ms `linear(…)` without overshoot; `spring.snappy` = 500 ms, overshoot ≤ 0.5 %.
   - **Owner:** brief §16's mapping line should name this form (follow-up 1).
3. **Reduced motion = a second theme + CSS media queries.**
   - Mantine `defaultProps` are static, so `main.tsx` chooses `theme` or `reducedMotionTheme`.
   - `useReducedMotion` reads the media query on the first render (`getInitialValueInEffect: false`), so the first overlay never runs the full path.
   - The CSS-only motion (hover, press, lift, settle) turns off in `@media (prefers-reduced-motion: reduce)`.
   - `theme.respectReducedMotion` stays off: it sets the duration to 0, so it would remove the crossfade.
4. **Hover and press move `translate` and `scale`, not `transform`.**
   - These individual properties compose with the inline `transform` of dnd-kit.
   - A `transform` transition on the Card would also animate how sibling Cards snap back after a drop: they would start at the new DOM place with the old offset, a visible jump.
   - dnd-kit's inline `transition` replaces the stylesheet one, so `Card.tsx` appends the two springs to it.
   - Both are transform properties, so the rule "transform and opacity only" holds.
5. **`useModalPresence` (Task modal, lightbox, Column delete, «Переместить в проект…»).**
   - These four modals are mounted already `opened` (the review found the last two). A Mantine `Transition` that mounts open never runs, and the unmount on close skips the exit, so the theme default did not reach them (the Files table allows the change).
   - The hook mounts the modal closed and opens it one frame later, because Mantine's portal mounts after the first render.
   - A close by the Owner (×, `Esc`, a click outside) runs the 180 ms path, then calls `onClose` from `onExitTransitionEnd`. Delete and move still leave at once.
   - In Mantine's `env="test"` the hook opens and closes at once, because that env draws no transitions; so all existing tests pass unchanged.
6. **The Drawer** slides in on `spring.smooth` from `translateX(calc(-100% - 32px))`: its 8 px offset plus the shadow. It has no opacity track. The dim fades on its own 120 ms track, like the dim of the Modal.
7. **Menu and Popover close on `ease.out` in 180 ms**, the same as their open. The sheet draws only the open.
8. **Tooltip** pops from `bottom center`: every Tooltip of the app keeps Mantine's default `top` position, and Mantine writes no `data-position` on a Tooltip.
9. **Column reorder** uses `ease.inOut` too (`Column.tsx`, outside the Files table): the sheet assigns `ease.inOut` to "Column reorder".
10. **The drag measure ignores the press.**
    - dnd-kit measures the dragged node with `transform` undone, but not `scale`.
    - So a Card that starts its drag while it springs to .98 would give a drag copy up to 2 % smaller.
    - `unscaledRect` takes the layout box (`offsetWidth` / `offsetHeight`) around the same center.
11. **The Modal `duration` is 180 ms**, the close time. The CSS timing is set per state, so Mantine's `duration` is only a timer. That timer also holds the scroll lock after a close: with 700 ms the page stayed locked for about 0.5 s after the dialog was gone (review).
12. **Fixed times on the spring curve.** The sheet fixes two times: the close at 180 ms and the settle at "drop + 300 ms". Both play the `spring.smooth` curve compressed to that time, so the shape stays without overshoot. The physical spring itself rests at 700 ms.
13. **Reduced motion in the sortable lists.** Sibling Cards and Columns take their new places at once, not with a crossfade. There is no crossfade for a reorder, and "nothing moves" is the rule the sheet note keeps.

### Deviations

1. **Commit budget.**
   - About 680 hand-written lines (`motion.ts` 243, its test 198). Two commits: tokens + overlays, then Board + Report; each is near or below 500 lines.
   - 7 files outside the Files table: `main.tsx`, `global.css`, `Column.tsx`, `AttachmentLightbox.tsx`, `ColumnDialogs.tsx`, `MoveToProjectDialog.tsx` and the `theme.test.ts` pin. AGENTS.md asks for a split proposal above 3.
   - I did not stop: each file is a few lines and needed for an AC (reduced theme, pop origin and press, Column reorder, lightbox open and close, resolver pin). **Owner to accept.**
2. **Modal sequence times.** With `spring.smooth` = response 0.45 s, damping 1.0:
   - at 80 ms the modal is at 31 % of its path (scale .972, opacity .31; the sheet: .98 / .6);
   - at 160 ms it is at 65 %; the sheet draws an overshoot to 1.005 there, which damping 1.0 ("no overshoot", brief §16) cannot give;
   - at 240 ms it is at 85 %, and it rests at 700 ms.
   
   The token wins over the drawn keyframes, because the two contradict each other (`041-screens/full-1-modal-open-*`). **Owner:** keep it, or ask for a stiffer token.
3. A Tooltip that Mantine flips below its target still pops from `bottom center` (Decision 8).
4. Select keeps Combobox's own instant dropdown: its `transitionProps` (duration 0) win over the theme Popover. No frame shows a Select pop.
5. Mantine Notifications and the Burger morph keep their stock motion under reduced motion. The sheet does not cover them, and new animations are Out of scope.

### Performance (AC-4)

Setup:

- Board: the seeded «Работа» Board, 1440×900.
- Modal open: `requestAnimationFrame` intervals over 1 s after a Card click.
- Card drag: the same intervals over a 90-step drag from «Сделать» to «В работе» and back.
- 3 runs each; the trace is from `browser.startTracing` (Chromium 1248, Playwright 1.64).

| Run | Modal open fps (p95 frame) | Card drag fps (p95 frame) |
|---|---|---|
| Headed Chromium, GPU, 165 Hz panel (the dev machine) | 143 / 161 / 162 (6.3 ms) | 163 / 165 / 165 (6.2 ms) |
| Headless, software compositor | 36 / 25 / 26 (50–67 ms) | 56 / 57 / 60 (16.7 ms) |

- The headed drag trace (16.3 s) has 1460 `BeginFrame` and 7 `DroppedFrame` events.
- 2 main-thread tasks take more than 16 ms (38 ms and 77 ms). Both are at the drop: the React move and the refetch, not the animation.
- Only `transform`, `opacity`, `translate` and `scale` animate; the blur stays static.
- The software compositor blurs the 960 px glass modal again on every frame of its fade; 040 measured the same cost for typing. With a GPU the frame rate stays at the panel rate.

### Follow-ups

1. Brief §16: replace the `visualDuration` mapping line with the physics of Decision 2. Also, the sheet's Modal keyframes at 80 and 160 ms do not fit `spring.smooth` (Deviation 2).
2. `NewTaskModal.test.tsx > defaults and create` failed once in a full-suite run under load. It passed in the next full run and 3/3 alone. This is the same class of timing flake as 040 follow-up 2.

### Review (two axes, sub-agents, 2026-10-22)

- **Fixed:**
  - two dialogs mounted already open had no motion;
  - the 700 ms scroll lock after a close;
  - Cards lifted on hover during a drag;
  - the drag copy was measured from the pressed Card;
  - names: `TransitionSettings`, `springFrom`, `transitions` in `theme.ts`;
  - the Select comment;
  - a test for the production path of `useModalPresence` (it was covered only by the test-env branch).
- **Logged, not changed:**
  - the AGENTS.md "two documents disagree → ask" rule for the spring mapping and the Modal keyframes (Decision 2, Deviation 2);
  - the commit budget (Deviation 1);
  - the CSS constants that repeat `motion.ts` values (300 ms, `data-settling`, the press springs; each has a comment).

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `motion` `13.5.1` exact; `git diff web/package.json` = one added line; the lockfile adds only `motion`, `framer-motion`, `motion-dom` and `motion-utils`. | A-2; `git diff web/package.json` |
| AC-2 | Frames paused with the Web Animations API at the sheet times. Modal: `full-1-modal-open-{0,80,160,240}ms`, `-rest`; close `full-1-modal-close-{60,120}ms` (180 ms `linear(…)`). Card drag: `full-2-drag-lift-{0,120}ms` (the overlay transform at 120 ms = scale 1.029, rotate 2°), `full-2-drag-move` (the siblings slide, the place is dashed), `full-2-drop-{0,150,300}ms`. Menu pop: `full-3-menu-pop-{0,60,120,180}ms`, from the top-right corner for `bottom-end`. Hover and press: `full-4-card-{rest,hover,press}` (computed `translate: 0 -1px`, then `scale: .98`). | Motion sheet `vDLc2` (brief §16 text); the Owner |
| AC-3 | Context with `reducedMotion: 'reduce'`: Modal, Menu and the drop each run one `opacity 120ms linear` animation and no transform. Hover and press compute `translate: none`, `scale: none`. The drag copy has `transform: none` (no lift, no tilt) and follows the pointer. Frames: `reduced-1-modal-open-{0,60,120}ms`, `reduced-2-drag-move`, `reduced-2-drop-60ms`, `reduced-3-menu-pop-60ms`, `reduced-4-card-{hover,press}`. `motion.test.ts` pins the mapping (regression). | Motion sheet note; the Owner |
| AC-4 | Modal open and Card drag ≥ 143 fps on the dev machine (headed, GPU); the trace summary is above. | the trace |
| AC-5 | `dragDrop.test.tsx` and every 012 / 014 test pass unchanged, keyboard Space / arrows / Esc included. 62 / 62 web test files, 373 tests. `go tool task verify` is green. | `go tool task verify` |

### Owner decisions (2026-10-22)

The Owner accepted every open point as is:

1. Decision 2: the springs use the sheet physics (stiffness `(2π / response)²`, damping `4π · ratio / response`), not the brief's `visualDuration` mapping.
2. Deviation 2: the `spring.smooth` token wins over the drawn Modal keyframes at 80 and 160 ms (no overshoot).
3. Deviation 1: the commit budget and the 7 files outside the Files table.
4. Decisions 11–13: the 180 ms Mantine timer, the fixed 180 / 300 ms times on the spring curve, and no crossfade when sortable lists reorder under reduced motion.
5. Deviations 3–5: the Tooltip origin after a flip, Select's instant dropdown, and the stock motion of Notifications and the Burger.
