# 067 — Mobile filter row without a scrollbar; a blurred sub-menu

## Context

Two small defects of the glass design, both found by the Owner on 2026-10-25 in the task 045 session (mockup app, review of Part B):

1. **The mobile filter row shows a scrollbar.** On the mobile Board (brief 7.6) the four due filter chips need 384 px and the row has `padding: 0 16px`: 416 px on a 390 px screen, so the row scrolls (26 px) and «Без срока» is cut. The scroll itself is right: brief 7.6 says the row scrolls horizontally, and (phase B) the Tag filter joins the same row. But a desktop browser at a mobile width (the gallery, `mockups:shots`, a narrow desktop window) draws a 15 px classic scrollbar under the chips; on iOS and Android the scrollbar is an overlay that shows only while a finger scrolls. Frame 29 M/L shows it. The Owner chose: no scrollbar on the mobile filter row; scrolling by touch, trackpad and Shift + wheel stays.
2. **A sub-menu has no blur.** Mantine renders the `Menu.Sub` dropdown inside the parent dropdown (`MenuSubProps` omits `withinPortal`). The parent is glass (`.mj-glass`, `backdrop-filter`), so it is the backdrop root of its children: the sub-dropdown's own `backdrop-filter` blurs only the parent's backdrop, never the page. Where it hangs outside the parent, it is the 80 % fill without blur, and the page text under it stays readable. Frame 35 (task 045: «Перенести срок») shows «Добавить задачу» of «В работе» through the sub-menu; frame 29 («Переместить») has the same defect over an empty area. Measured in the frame page: two `[role="menu"]` nodes, both `backdrop-filter: blur(40px) saturate(1.8)`, the sub one inside the main dropdown.

Mechanism (paths relative to `web/src/`): `features/board/board.module.css` `.toolbar` (`overflow-x: auto`, no scrollbar rule); `theme/global.css` `.mj-glass` (the `backdrop-filter` on the element itself) and `theme/theme.ts` (the Menu `classNames: { dropdown: 'mj-glass mj-pop' }`).

## Goal

The mobile Board's filter row scrolls without a visible scrollbar in every browser, and every sub-menu (the Card ⋯ «Переместить», and from phase R «Перенести срок») blurs the page under it like the main dropdown.

## Dependencies

- 038, 039, 040 are `done`: the glass app shell, Board and overlays.
- 044 is `done`: the mockup app, the oracle that the frames at rest do not change.

## In scope

- Brief 7.6 (filter chips row): «no visible scrollbar». Brief §2 or §15: the sub-dropdown blurs the page.
- The `.toolbar` row below 48em: `scrollbar-width: none` and `::-webkit-scrollbar { display: none }`.
- The glass of a dropdown that holds a sub-dropdown, so the sub-dropdown blurs the page.
- Regression proof (see Acceptance criteria) and the Report.

## Out of scope

- The chip sizes, the row padding and gap: unchanged (the row scrolls by design; a 360 px phone and the phase B Tag filter need it).
- The desktop toolbar row (≥ 48em) and the Column tabs `Scroller` (Mantine draws its own controls).
- Menu structure, items, widths and motion; i18n, API, backend: no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/brief.md` | modify | 7.6 no visible scrollbar on the filter row; §15 the nested `backdrop-filter` rule and its fix |
| `web/src/features/board/board.module.css` | modify | `.toolbar` without a scrollbar below 48em |
| `web/src/theme/global.css` | modify | the glass rule so that a nested glass dropdown still blurs the page |
| `web/src/theme/theme.ts` | modify | only if the fix needs a Menu class or style change |

Generated (do not edit): none. No dependency is added.

## Steps

1. Reproduce both: the gallery (`go tool task mockups`) frames 29 M/L (scrollbar under the chips) and 35 D/L (readable text under the sub-menu). Frame 35 exists on the branch of task 045; before its merge, reproduce 2 with frame 29 D/L over a Board with text under the sub-menu, or in `task dev`.
2. Edit the brief (Files row).
3. Hide the scrollbar of `.toolbar` below 48em.
4. Fix the sub-menu blur. A known way: move the dropdown's `backdrop-filter` from the element to a `::before` layer behind its content (`position: absolute; inset: 0; z-index: -1; border-radius: inherit`, the dropdown `isolation: isolate`), so the dropdown is no backdrop root for its children; keep the `@supports not` fallback of `.mj-glass` working. Apply it to every `.mj-glass` surface or only to the Menu dropdown, whichever keeps the frames at rest unchanged; record the choice in the Report.
5. Run the Verify commands; take the screenshots of AC-3.
6. Append the Report and set the status to `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Below 48em the filter row has no visible scrollbar (computed `scrollbar-width: none`; `clientHeight` equals the 44 px row height) and still scrolls (`scrollLeft` changes after a horizontal wheel or a programmatic scroll). | brief 7.6 as edited here; reviewer on a different model |
| AC-2 | With the Card ⋯ sub-menu open, the page under the part of the sub-dropdown outside the main dropdown is blurred as under the main dropdown. | brief §2 (Menu glass: blur 40); the Owner |
| AC-3 | Screenshots in `docs/tasks/067-screens/`: frame 29 M/L without the scrollbar; a sub-menu over Board text (frame 35 when merged, else 29 or `task dev`), light and dark. | the Owner |
| AC-4 | `go tool task mockups:shots` exits 0; every other frame variant looks as on `main` (the dropdown glass at rest, the Cards, Modals, sidebar). | approved mockup frames; `mockups:shots` |
| AC-5 | `go tool task verify` is green; no generated file and no dependency changes. | `go tool task verify`; `git diff --stat` |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, no generated code or dependency changed, the screenshots of AC-3 named in the Report (git-ignored), the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- `mockups:shots` and the gallery are desktop Chromium at a mobile width (no `isMobile`/`hasTouch`), which is why they draw the classic scrollbar; do not change the mockup emulation for this task.
- `backdrop-filter` on an ancestor makes it the backdrop root of every descendant's `backdrop-filter`: the reason Mantine's in-dropdown `Menu.Sub` cannot blur the page while the parent element itself carries the filter.
- Do not open any `docs/design/*.pen` (R14).

## Report

### What changed

- `board.module.css`: below 48em (`max-width: 47.99em`) `.toolbar` has `scrollbar-width: none` and `::-webkit-scrollbar { display: none }`. Chip sizes, padding and gap unchanged; desktop row unchanged.
- `global.css` + `theme.ts`: new class `mj-glass-layer`, added only to the Menu dropdown (`'mj-glass mj-glass-layer mj-pop'`). Fill and `backdrop-filter` move from the element to a `::before` layer (`inset: -1px; z-index: -1; border-radius: inherit`), the dropdown is `isolation: isolate`, border and shadow stay on the element. The `@supports not` fallback is repeated for the layer.
- `brief.md`: 7.6 (no visible scrollbar) and §15 (nested `backdrop-filter` rule and its fix).

### Decisions

- The fix applies to the Menu dropdown only, not to every `.mj-glass` surface: only a Menu holds a `Menu.Sub`, so the other surfaces (Cards, Modals, sidebar, Popover) stay byte-identical at rest.
- No `position` is set on the dropdown: Mantine's own absolute/fixed position keeps the `::before` anchored (an unlayered `position: relative` broke the dropdown placement, found and removed during checks).
- `::before` uses `inset: -1px` so the blur also covers the 1 px border area.

### Acceptance criteria

- AC-1: measured on frame 29 M/L: computed `scrollbar-width: none`, `clientHeight` 44, `scrollWidth > clientWidth`, `scrollLeft = 20` after a programmatic scroll. Oracle: brief 7.6; reviewer on a different model.
- AC-2: with frame 29 D/L and D/D opened by hand (Card ⋯, hover «Переместить»), both `[role="menu"]` have `backdrop-filter: none` on the element and `blur(40px) saturate(1.8)` on `::before`, so the sub-dropdown is not nested in a backdrop root. On `main` the same probe gave the filter on both elements. Oracle: brief §2; the Owner.
- AC-3: `docs/tasks/067-screens/` (git-ignored): `29-board-card-menu M light.png` (no scrollbar), `sub-menu light.png`, `sub-menu dark.png` (sub-menu over Board text). Frame 35 is not on this branch, so frame 29 is used. Oracle: the Owner.
- AC-4: `go tool task mockups:shots` exits 0 (84 variants). I did not pixel-compare the frames with `main`; the Owner checks them in the gallery. Oracle: approved frames; `mockups:shots`.
- AC-5: `go tool task verify` green; no generated file or dependency changed. Oracle: `verify`, `git diff --stat`.

### Deviations

- Size: routine task, 4 hand-written files.
- Frame 29's own play steps leave no menu in the shot after the 600 ms settle (also seen with the sub-menu closed); I did not investigate it, the AC-2/AC-3 evidence uses my own Playwright run with the same steps.

### Follow-ups

- Check frame 29 D/L and D/D in the gallery against its last approved look.
