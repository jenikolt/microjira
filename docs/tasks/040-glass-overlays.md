# 040 — Glass overlays: Menus, Popovers, dialogs and the Task modal

## Context

In `design.pen` every overlay is glass: Menu dropdowns (`dropdown-bg`, blur 40, shadow `0 24 60 glass-shadow` + a 2 px shadow, `glass-edge`, radius 10, padding 4, items radius 6), Popovers and the DatePicker, confirm and form Modals, the Task modal (body fill, blur 40, radius 14) and the lightbox, over the `overlay` dim. Brief §8–§9 (rewritten by 036) hold the values. Today these are stock Mantine overlays (brief v1 §2: "Overlays keep Mantine's default shadows").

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

## Report

### What changed

- `theme.ts`, component overrides; every overlay is glass through `.mj-glass` with brief §2 values:
  - `Modal`: radius xl; content fill `--mantine-color-body`, blur 40, shadow `0 24px 60px glass-shadow, 0 2px 6px rgba(0,0,0,.1)`. The sticky header is transparent, because Mantine paints it with the body color, a second layer. The overlay is `--mj-overlay` without blur. The title stays 16/24/600.
  - `Menu`: radius lg, `--mj-dropdown-bg` glass, padding 4. Items are 32 px high, padding 0 10, radius sm, with a `--mj-hover` hover (`--menu-item-hover`). Labels have padding 6 10. Dividers use `--mj-border`.
  - `Popover` (Deadline popover, DatePickerInput, delete confirmations and the Select dropdown): radius xl, dropdown glass. `Select` gets the `mj-option` class for its hovered option. Select passes its own static selector to Combobox, so a theme `Combobox` entry never reaches it (code review); its dropdown is styled by the theme `Popover`.
  - `Progress`: the track is `--mj-progress-track`.
- `theme.ts`, resolver, both schemes:
  - `--mantine-color-default` → `--mj-input-bg` and `--mantine-color-default-border` → `--mj-input-border`: default Buttons, «Срок», the presets.
  - `--mantine-color-disabled` → `--mj-input-disabled-bg` and `--mantine-color-disabled-color` → dimmed: disabled Buttons and inputs (frames 40, 41, 55, 59).
  - `theme.test.ts` pins the four new values.
- `global.css`:
  - Input fields get `--mj-input-bg` / `--mj-input-border` (selector `.mantine-Input-wrapper[data-variant="default"]`, Mantine's static class). Mantine's error and focus borders keep their stronger rules.
  - The unchecked Switch track is `--mj-switch-track`.
  - The hovered Select option is `--mj-hover`.
  - The Description editor sits flat on the modal glass, as in frame 50: no root border, no body layer under the text, a borderless toolbar band, text aligned with the Title, and transparent idle toolbar controls.
- `TaskModal.tsx`: desktop radius md → xl (brief §8.1); breadcrumb separator margin 4 (frame 50).
- `AttachmentsPanel.tsx`: the delete Popover no longer sets its own `shadow`.

### Decisions

1. **One place.** Every overlay surface (fill, blur, radius, shadow, overlay dim) is set in `theme/` only. `rg "backdrop-filter" web/src` lists only `theme/global.css`, and no component outside `theme/` sets an overlay background, shadow or blur (AC-4).
2. **Inline `styles` where Mantine has no state rule on the same property; `global.css` where it does.** The Switch track first got an inline `--switch-bg`, which beat Mantine's checked rule: «Указать время» drew as off while on. The rule moved to `global.css` at 0-2-0, so the checked and disabled rules (0-3-0) still win. Inputs follow the same pattern, so error borders stay red.
3. **Inputs, default and disabled Buttons, Switch and Progress are wired globally** (037 follow-up 2) — **Owner to accept**: this reaches beyond the overlays (Login, Settings, the Board quick add and search change too). Frames 40, 41, 50–59 draw them with the §3.2 tokens, and brief §3.2 assigns them app-wide, so one global wiring beats per-dialog overrides; 042 checks the pages.
4. **The RichTextEditor rules use Mantine static class names in `global.css`** (the file already does this for the editor image), not the theme `RichTextEditor` entry: the ProseMirror padding needs a descendant selector, and the idle-control background must yield to Mantine's hover and active states, which inline theme `styles` cannot do.
5. **Brief over frame:**
   - The mobile Task modal is full screen without radius (§8.3; the frame keeps radius 14).
   - Menu dividers use `--mj-border` (§3.2: "every 1 px divider"; frames use `dropdown-border`, which §3.2 says has no code target).
   - The conflict Alert keeps Mantine's light orange title (§3.2 maps `orange-text` to it; frame 54 draws the title in text color).
6. **`AttachmentsPanel.tsx`** is outside the Files table; its delete Popover set its own `shadow`, which AC-4 forbids outside `theme/`.
7. Tooltip and notifications stay stock (brief §3.1 Shadows: "Mantine defaults stay … notification, Tooltip"). No frame shows either.

### Deviations

1. `Menu.CheckboxItem` keeps Mantine's 12 px check with an 8 px gap. Frame 28 puts a 16 px check in the 16 px icon slot, so «Финальная колонка» starts 6 px left of the other labels.
2. Seed dates are relative to 2026-10-22 18:xx MSK, so «Починить кран» (Сегодня, 18:00) shows as Overdue (red) in 51–52 and the Overdue badges read 4 / 2. Screenshots are 1×; README deviations 11–13 apply. The shell and Board around the overlays are `main`'s (038 and 039 are separate branches).
3. Frame 54 was reproduced with two tabs: the second tab saved «…!», then this tab edited the Title.

### Performance (worker note: typing under the blurred Task modal)

Playwright Chromium (headless, software compositor), 60 characters typed at 30 ms into the Description of «Заказать доставку мебели»:

| Run | fps | p95 frame |
|---|---|---|
| with blur (×3) | 48–51 | 33.4 ms |
| `backdrop-filter: none` on `.mj-glass` (×2) | 60 | 16.8 ms |
| with blur + `will-change: transform` on the modal body (×2) | 46–48 | 33.4 ms |

The blur costs about every second frame while typing here. Promoting the modal body to its own layer did not help, so no mitigation is in the code. **The Owner decides** after a check in desktop Chrome with a GPU, where the compositor usually handles the blur. Options: keep as is; a smaller blur on the Task modal only; or the opaque §2 fallback for the Task modal.

### Follow-ups

1. Brief §3.2 / README: Menu divider color (`dropdown-border` vs `--mj-border`), conflict Alert title color, mobile Task modal radius. The frames and the brief disagree on all three.
2. `ColumnDialogs.test.tsx > final flag change` failed once in the full suite: it waits for the page heading with the default 1 s timeout under full-suite load. It passed in isolation (3/3) and on the next full run, and its timing is the same without this task's changes. Not touched here (Out of scope).

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `040-screens/11-agenda-row-menu`, `28-board-column-menu`, `29-board-card-menu.desktop` (sub-menu open on «Переместить»), `29-board-card-menu.mobile` (inline Columns under `Menu.Label`), `33-board-project-menu`: glass dropdown, radius 10, padding 4, 32 px items, hover, red «Удалить», dividers. | frame PNGs; design reader spec (`J4c22`, `yD0ku`) |
| AC-2 | Confirm `30`, `31`, `32`, `41`, `57`; form `40`, `58`, `59`: glass content radius 14 with edge and shadow, `--mj-overlay` dim, translucent inputs, default and disabled buttons. Extra: `select-dropdown.desktop.light/dark.png` (Select dropdown glass, hovered option on `--mj-hover`). | frame PNGs |
| AC-3 | `50-task-modal.desktop.light/dark`, `.mobile.light/dark`, `51`, `53`, `54`, `55`; `52` (Popover glass, Switch on); `56` (lightbox). | frame PNGs; design reader spec (`mBa9F`, `MiK8X`, `Z0wyrr`) |
| AC-4 | `rg "backdrop-filter" web/src` → only `web/src/theme/global.css`; `rg "shadow=\|boxShadow\|backdropFilter" web/src` (non-test) → no match. | `rg`; reviewer on a different model |
| AC-5 | All 61 web test files pass, including the 015–022, 031 and 035 tests, unchanged except `theme.test.ts` (resolver pin); `go tool task verify` green. One unrelated flaky run, Follow-up 2. | `go tool task verify` |

### Owner decisions (2026-10-22)

1. Decision 3, the app-wide input, default / disabled Button, Switch and Progress glass: accepted as is.
2. Typing under the blurred Task modal (48–51 fps headless): keep as is, no mitigation.
3. Decision 5, brief over frame for the mobile Task modal radius, the Menu divider color and the conflict Alert title: keep as is.
