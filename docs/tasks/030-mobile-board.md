# 030 — Mobile Board and header

## Context

P-19 makes the layout mobile below 48em: the sidebar becomes a drawer, the Board shows one Column at a time with scrollable Column tabs, Cards move only through the ⋯ menu, and the Task modal is full screen; brief 6.2 compacts the header and brief 7.6 / 9.3 describe the mobile Board and the touch Card menu. Earlier tasks provide the parts: 003 the Burger, the Drawer with the theme control, `MOBILE_QUERY` in `web/src/components/AppShell/AppHeader.tsx` and `mockMatchMedia` in `web/src/test/matchMedia.ts` (re-exported by `web/src/test/setup.ts` and `web/src/test/render.tsx`); 010 `ProjectNavList` (`onNavigate` closes the Drawer; items use `useSortable({ disabled: !isDesktop })`); 012 `BoardCanvas.tsx` (Column `DndContext` and `SortableContext`), `Column.tsx`, `ColumnMenu.tsx`, `useColumnMutations.ts` (`createColumn`) and `board.module.css`; 014 `Card.tsx` + `Card.module.css` (⋯ always shown under `(hover: none)`), `CardMenu.tsx` («Переместить» as `Menu.Sub`), `QuickAdd.tsx`, `useIsDesktop()` (`web/src/lib/useIsDesktop.ts`), `useHotkey` (`web/src/lib/hotkeys.ts`), the header «Новая задача» Button and the fixture `web/src/test/fixtures/board-home.json`; 015 `TaskModal` with `fullScreen={!useIsDesktop()}` and the mobile block order; 020 `useBoardFilter`, `BoardSearchInput` and `BoardToolbar` (`BoardFilterControls.tsx`), `filterBoard` and the `filter` prop of `BoardCanvas`. This task adds the Column tabs, the mobile Column layout, the tab «+ Колонка», the touch Card menu, the mobile search overlay and the «Новая задача» icon, and checks the Drawer and the full-screen Task modal with tests. Task 031 later adds banners and the `Esc` rule of the Task modal; 032 captures the mobile frames.

## Goal

Below 48em the Owner works on a Board one Column at a time and moves Cards through the ⋯ menu, with a compact header.

## Dependencies

- 014, 015, 017, 018, 020 and 028 are `done` (through them 016, 013, 012, 010, 009, 006, 004, 003). 020: the tabs show its filtered counts and the overlay drives its search state; 017 and 018: the mobile block-order check needs «Вложения» and «Время»; 028: `microjira seed` for the AC-12 screenshots. Assumed facts:
  - 012/014: the one `DndContext` (D10) lives in `web/src/features/board/BoardCanvas.tsx` and wraps the Column `SortableContext`; `MobileBoard` renders inside it. `Column` props `{ column, columns, cards, dragDisabled, filterCount? }` render the header (name, count, Final icon + Tooltip, ⋯ `ColumnMenu` with inline rename), the Card list (`SortableContext` + `cards-<columnId>` droppable) and `QuickAdd`; Card drag & drop is off below 48em.
  - 012 strings `board.column.add` («Колонка»), `board.column.namePlaceholder` («Название»); 014 `card.move` («Переместить»), `task.newTask` («Новая задача»); `common.actions` («Действия», 010, D2) on every ⋯ (aria-label and Tooltip); `nav.menu` («Меню», 003) only on the Burger; 020 `board.filter.searchPlaceholder` («Поиск»), `board.filter.countOf` («{shown} из {total}»); 015 `common.close` («Закрыть»).
  - 020: `useBoardFilter(projectId)` → `{ inputValue, setInputValue, clearSearch, q, due, filterActive, … }`; `BoardPage` renders `BoardSearchInput` into the header right area (the slot that holds «Новая задача») and passes `filter: BoardFilterResult | null` to `BoardCanvas`; «Ничего не найдено» replaces the canvas when nothing matches.
  - 003: `mockMatchMedia(matches: (query: string) => boolean)` in `web/src/test/matchMedia.ts`, reset to "nothing matches" after each test by `web/src/test/setup.ts`; `AppHeader.tsx` exports `MOBILE_QUERY = '(max-width: 47.99em)'` and renders the Burger and, on desktop only, the theme control «Тема» (JS `useMediaQuery`); the render helpers in `web/src/test/render.tsx` already hold `ModalsProvider` and `Notifications` (D9).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `useIsMobile` / `useIsTouchLayout` and the test helper `mockViewport`.
- Mobile Board (brief 7.6): Column tabs in a `Scroller`, the shown Column with a 36 px header row, full-width Cards, quick add, the tab «+ Колонка», filtered tab counts.
- Touch Card menu (brief 9.3): Columns listed inline; ⋯ always visible below 48em.
- Mobile header (brief 6.2): search ActionIcon + full-width search overlay on the Board, «Новая задача» as a filled ActionIcon.
- Tests that check the Drawer (brief 6.2) and the full-screen Task modal with its block order (P-15, brief 8.3); a failing check is fixed in the file that owns the behavior.

## Out of scope

- Banners, the error boundary, `Ctrl+Enter` and the Task modal `Esc` rule — 031.
- Mobile list rows of the Agenda, Archive and Timesheet — done in 023, 021, 019.
- A mobile loading skeleton or error layout: 012's states stay on both widths.
- Screenshots in the e2e spec — 032.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/lib/useIsMobile.ts` | create | `MOBILE_QUERY` (moved from `AppHeader.tsx`), `TOUCH_QUERY`, `useIsMobile`, `useIsTouchLayout` |
| `web/src/test/viewport.ts` | create | `mockViewport('mobile' \| 'desktop')` |
| `web/src/features/board/MobileBoard.tsx` | create | `MobileBoard`, `AddColumnTab` |
| `web/src/features/board/MobileBoardSearch.tsx` | create | search icon + overlay |
| `web/src/features/board/BoardCanvas.tsx` | modify | render `MobileBoard` below 48em |
| `web/src/features/board/BoardPage.tsx` | modify | `MobileBoardSearch` instead of `BoardSearchInput` below 48em |
| `web/src/features/board/Column.tsx` | modify | `layout?: 'desktop' \| 'mobile'` |
| `web/src/features/board/board.module.css` | modify | mobile classes, search overlay |
| `web/src/features/board/Card.module.css` | modify | ⋯ always visible below 48em |
| `web/src/features/board/CardMenu.tsx` | modify | inline Columns on touch layouts |
| `web/src/components/AppShell/AppHeader.tsx` (003; the file where 014 placed «Новая задача») | modify | Part A: import and re-export `MOBILE_QUERY` from `useIsMobile.ts`; Part B: «Новая задача» ActionIcon below 48em |
| `web/src/features/board/MobileBoard.test.tsx` | create | tabs, Column, quick add, «+ Колонка», menu |
| `web/src/components/AppShell/MobileShell.test.tsx` | create | Drawer and mobile header |
| `web/src/features/task/TaskModalMobile.test.tsx` | create | full screen and block order |

No string, no dependency and no generated file is added. A check that fails may add a minimal fix to `TaskModal.tsx`, `ProjectNavList.tsx` or the 003 layout/Drawer file; list each in the Report.

## Contracts

### API

No new operation. Used: `getBoard` (Board data), `createColumn` (`POST /api/v1/projects/{projectId}/columns`, body `{ name }`, 201 `Column`; 409 `name_taken` / `too_many_columns`, 400 → 012's notification), `createTask` (014 quick add, `columnId` = the shown Column), `moveTask` (`{ columnId, placement: 'end' }` from the touch menu, 014's `useMoveCard`), `searchTasks` (020). Schemas: `api/openapi.yaml#/components/schemas/Board`, `Column`, `Card`, `MoveTaskRequest`.

### UI

Route `/projects/:projectId` below 48em. Frames (brief §13): `21-board-home` (M/L, M/D), `29-board-card-menu` (M/L), `50-task-modal` (M/L, M/D), `94-mobile-drawer` (M/L).

**Media hooks** (`web/src/lib/useIsMobile.ts`): `MOBILE_QUERY = '(max-width: 47.99em)'` moves here from 003's `AppHeader.tsx`, which imports it and re-exports it (`export { MOBILE_QUERY } from '../../lib/useIsMobile'`), so the constant is defined once and existing imports keep working; `TOUCH_QUERY = '(hover: none)'`; `useIsMobile()` = `useMediaQuery(MOBILE_QUERY, undefined, { getInitialValueInEffect: false })` (read at the first render, so no desktop flash on a phone); `useIsTouchLayout()` = `useIsMobile() || useMediaQuery(TOUCH_QUERY, undefined, { getInitialValueInEffect: false })`. The layout switch uses this max-width query, not `!useIsDesktop()`: 003's default mock matches nothing, so the 012/014/020 tests keep the desktop layout.

**`mockViewport(kind)`** (`web/src/test/viewport.ts`): `mockMatchMedia((q) => kind === 'mobile' ? q.includes('max-width') || q.includes('hover: none') : q.includes('min-width'))`.

**`MobileBoard`** (props `{ projectId: number; columns: Column[]; filter: BoardFilterResult | null; renderColumn: (column: Column) => ReactNode }`), brief 7.6:

- `BoardCanvas` renders it instead of the Column row when `useIsMobile()`, inside the same `DndContext` and Column `SortableContext` (drag & drop stays off through `dragDisabled`), with `key={projectId}`; `renderColumn(column)` = `<Column layout="mobile" … />` with exactly the props the desktop row passes for that Column (visible Cards and `filterCount` included).
- State `selectedId: number | null` (initial `null`); `shownId` = `selectedId` when that Column is in `columns`, else `columns[0].id` (the first Column first, brief decision; a deleted Column falls back to the first).
- Mantine `Tabs` (`variant="default"`, `value={String(shownId)}`, `onChange={(v) => v && setSelectedId(Number(v))}`, `keepMounted={false}`, `styles={{ list: { flexWrap: 'nowrap' } }}`, class `mobileBoard`: `flex: 1; min-height: 0; display: flex; flex-direction: column`), its list inside a `Scroller` (class `mobileTabs`: row height 40, padding 0 16; `startControlProps` and `endControlProps` = `{ 'aria-hidden': true, tabIndex: -1 }`) followed, inside the same `Scroller`, by `AddColumnTab`.
- One `Tabs.Tab` per Column in Board order, `value={String(column.id)}`, no `rightSection`: children = name · 6 px · count (12/18 dimmed, tabular figures: `filter` set → `t('board.filter.countOf', { shown, total })` from `filter.shownByColumn` / `filter.totalByColumn` (0 when missing), else `column.taskCount`) · 6 px · for a Final column Lucide `CircleCheck` 14 `var(--mj-final)` `aria-hidden` (brief 7.6 / 7.2 order). Frame 21: «Сделать 4», «В работе 1», «Готово 1» followed by the check icon.
- After the tabs: one `Tabs.Panel value={String(shownId)}` (flex 1, min-height 0, `overflow-y: auto`) holding `renderColumn(shown)`. After a programmatic selection (new Column), scroll the selected tab into view (`[role="tab"][aria-selected="true"]` in the Tabs root, `scrollIntoView({ block: 'nearest', inline: 'nearest' })`).

**`AddColumnTab`** (props `{ projectId, columnCount, onCreated(id) }`): absent when `columnCount >= 20` (brief 7.2). Closed: `Button` variant subtle, color gray, size compact-sm, `leftSection` Lucide `Plus` 14, text «Колонка». Open: `TextInput` size sm, width 160, placeholder «Название», `maxLength={40}`, `autoFocus`. Enter with a trimmed non-empty value → 012's `createColumn` (`mutateAsync`) → success: close and `onCreated(column.id)` (that tab becomes the shown one); a 409 `name_taken` sets the `TextInput` error «Колонка с таким названием уже есть» (012's key for this brief §12.2 string, D4) and keeps the input open with its text; other errors show 012's notification and keep the input open with its text. Esc closes; blur closes only when the input is empty (012 rule).

**`Column` `layout="mobile"`** (default `'desktop'` keeps everything as now): root class `columnMobile` (`width: 100%`, no background, no radius, padding 0 16 16, column flex); header row 36 px, 0 left padding: name (13/20 600, ellipsis) + Final icon with its Tooltip + flexible gap + ⋯ `ColumnMenu`, **no count** (it is on the tab); inline rename unchanged; Card list `cardListMobile` (no own scroll, Cards 6 px apart, full width, 358 px at 390); `QuickAdd` at the end.

**Touch Card menu** (`CardMenu.tsx`, brief 9.3): when `useIsTouchLayout()`, replace the `Menu.Sub` of «Переместить» with `Menu.Label` «Переместить» followed by one `Menu.Item` per Column in Board order (the Card's own Column disabled); a click moves with `{ columnId, placement: 'end' }` through 014's `useMoveCard`. Other items unchanged. `Card.module.css`: the rule that shows ⋯ under `(hover: none)` also applies under `(max-width: 47.99em)` (brief 7.6 "⋯ always shown"), with the same 20 px Title padding.

**`MobileBoardSearch`** (props `{ value, onChange, onClear }` = 020's `inputValue`, `setInputValue`, `clearSearch`; brief 6.2): `BoardPage` renders it with `key={projectId}` in the slot where it renders `BoardSearchInput`, and renders `BoardSearchInput` only when `!useIsMobile()`.

- State `open`, initial `value !== ''` (a `?q=` on load shows the field).
- Closed: `ActionIcon` (variant subtle, Lucide `Search` 16, `aria-label` «Поиск») → open.
- Open: a `div` with class `mobileSearch` (`position: fixed; top: 0; left: 0; right: 0; height: 48px; z-index: calc(var(--app-shell-header-z-index, 100) + 1); display: flex; align-items: center; gap: 8px; padding: 0 8px; background: var(--mantine-color-body); border-bottom: 1px solid var(--mj-border)`) holding a `TextInput` (flex 1, `autoFocus`, `leftSection` `Search` 16 dimmed, placeholder and `aria-label` «Поиск», `maxLength={200}`, `value`/`onChange`) and an `ActionIcon` (Lucide `X` 16, `aria-label` «Закрыть»). «Закрыть» and `Esc` in the field: `onClear()` and close (a hidden search would filter the Board invisibly; decision).
- `/` (014 `useHotkey('Slash', …)`, same conditions as 020's `/`) opens it and focuses the field.

**«Новая задача» icon** (014 header file, brief 6.2): when `useIsMobile()`, render `ActionIcon` variant filled (primary), size 28, Lucide `Plus` 16, `aria-label` «Новая задача», same `onClick` and disabled rule as the Button; else the Button as now.

**Checks of earlier work** (P-15, P-19, brief 6.2, 8.3): below 48em the header has the Burger «Меню» and no theme control; the Drawer holds the wordmark «microjira», the theme control «Тема», the sidebar items and the Projects; a tap on an item navigates and closes the Drawer; Project items carry `aria-disabled="true"` from dnd-kit; the Task modal root has `data-full-screen="true"` and its blocks follow Title → «Колонка» → «Срок» → «Не напоминать» → Description → «Время» → «Вложения» → «Создана».

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — mobile Board | 1–8 | AC-1–AC-7 | 10 |
| B — header and checks | 9–14 | AC-8–AC-12 | 6 |

- After A: below 48em the Board shows Column tabs, the mobile Column with quick add, the tab «+ Колонка» and the touch Card menu; the header is still the desktop one; `go tool task verify` is green.
- After B: the header has the search icon with its overlay and the «Новая задача» icon; the Drawer and the full-screen Task modal are checked by tests; the AC-12 screenshots are in the Report; `go tool task verify` is green.

## Steps

1. Create `web/src/lib/useIsMobile.ts`; move `MOBILE_QUERY` there from `web/src/components/AppShell/AppHeader.tsx`, which imports it and re-exports it.
2. Create `web/src/test/viewport.ts` (import `mockMatchMedia` from `web/src/test/matchMedia.ts`).
3. In `web/src/features/board/board.module.css`, add `columnMobile`, `columnHeaderMobile`, `cardListMobile`, `mobileBoard`, `mobileTabs`, `mobilePanel` (values in Contracts; colors only through `--mj-*` and Mantine variables).
4. In `web/src/features/board/Column.tsx`, add the `layout` prop.
5. Create `web/src/features/board/MobileBoard.tsx` with `MobileBoard` and `AddColumnTab`.
6. In `web/src/features/board/BoardCanvas.tsx`, render `MobileBoard` below 48em as in Contracts.
7. In `web/src/features/board/CardMenu.tsx`, add the touch branch; in `web/src/features/board/Card.module.css`, extend the ⋯ rule.
8. Create `web/src/features/board/MobileBoard.test.tsx` (MSW `getBoard` from `web/src/test/fixtures/board-home.json`, `createTask`, `createColumn`, `moveColumn`, `moveTask`, `searchTasks`; `mockViewport('mobile')` in `beforeEach`; `vi.setSystemTime(1791964800000)`; Owner time zone Europe/Moscow as 014's tests set it); run the Part A Verify lines.
9. Create `web/src/features/board/MobileBoardSearch.tsx` and add the `mobileSearch` class to `web/src/features/board/board.module.css`.
10. In `web/src/features/board/BoardPage.tsx`, choose `MobileBoardSearch` or `BoardSearchInput` by `useIsMobile()`.
11. In `web/src/components/AppShell/AppHeader.tsx`, render the «Новая задача» ActionIcon below 48em.
12. Create `web/src/components/AppShell/MobileShell.test.tsx`: render the signed-in layout with the Board and `/time` routes through 003's `renderRoute(path, { routes })` the way 003's `AppLayout.test.tsx` and 020's `BoardSearch.test.tsx` do (the header slots need the layout; no own providers, D9); read the location with a `LocationProbe` (`useLocation()`); query Drawer content with `within(screen.getByRole('dialog'))`, because jsdom also renders the collapsed navbar with a second `ProjectNavList`.
13. Create `web/src/features/task/TaskModalMobile.test.tsx` with 015's TaskModal handlers plus the 017 and 018 list handlers (`listAttachments`, `listTimeEntries` → `[]`).
14. Run the Part B Verify lines; fix a failing check in its owning file with the smallest change; take the screenshots of AC-12; write the Report.

## Acceptance criteria

- AC-1: below 48em the «Дом» Board shows tabs «Сделать», «В работе», «Готово» in order with counts 4, 1, 1, the Final icon only in «Готово», then the button «Колонка»; «Сделать» is selected and only its four Cards and its quick add show; no ghost column. Proof: `web/src/features/board/MobileBoard.test.tsx` "shows one column with scrollable tabs".
- AC-2: a tap on «В работе» shows «Починить кран на кухне» only; the header row shows «В работе» and the ⋯ «Действия» with the 012 Column menu, and no count. Proof: `MobileBoard.test.tsx` "switches the shown column".
- AC-3: with «В работе» shown, quick add posts `createTask` with `columnId` 12. Proof: `MobileBoard.test.tsx` "quick add uses the shown column".
- AC-4: «Колонка» → «Идеи» + Enter posts `createColumn { name: 'Идеи' }` and selects the new tab; a 409 `name_taken` answer shows «Колонка с таким названием уже есть» under the input and keeps it open with its text; Esc closes the input without a request; with 20 Columns the button is absent. Proof: `MobileBoard.test.tsx` "adds a column from the tab row".
- AC-5: after «Сдвинуть вправо» on the shown «Сделать», «Сделать» stays selected; when the shown Column disappears from the Board data, the first Column is shown. Proof: `MobileBoard.test.tsx` "selection survives moves and deletes".
- AC-6: with `?due=overdue` the tabs read «1 из 4», «0 из 1», «0 из 1», «Сделать» shows only «Оплатить коммунальные услуги», and the hint «Сбросьте фильтр, чтобы перетаскивать задачи» is absent. Proof: `MobileBoard.test.tsx` "tabs show filtered counts".
- AC-7: below 48em the Card ⋯ of «Купить продукты на неделю» shows the label «Переместить» and the items «Сделать» (disabled), «В работе», «Готово» without a sub-menu; «Готово» posts `{ columnId: 13, placement: 'end' }`; with `mockMatchMedia` matching only `(min-width: 48em)` and `(hover: none)` the list is inline too, and with only `(min-width: 48em)` the `Menu.Sub` trigger stays. Proof: `MobileBoard.test.tsx` "card menu lists columns inline on touch layouts".
- AC-8: below 48em the Board header (`banner`) has the ActionIcon «Поиск» and no search textbox; a tap opens a focused textbox «Поиск»; typing «кран» writes `?q=кран`; «Закрыть» and Esc remove `q` and close it; `/projects/1?q=кран` opens it with «кран». Proof: `web/src/components/AppShell/MobileShell.test.tsx` "mobile header search".
- AC-9: below 48em «Новая задача» is a button with that accessible name and no text content, and the header (`banner`) has no «Тема» control (003 renders it on desktop only). Proof: `MobileShell.test.tsx` "compact header".
- AC-10: on `/` (MSW `getAgenda` with empty groups; the Burger is the only «Меню» inside `banner`) the Burger opens the Drawer with «microjira», «Тема», «Сроки», «Журнал времени» and «Дом»; a tap on «Журнал времени» goes to `/time` and closes the Drawer; reopened, a tap on «Дом» goes to `/projects/1` and closes it; Drawer Project items have `aria-disabled="true"`. Proof: `MobileShell.test.tsx` "drawer navigation closes it".
- AC-11: `/projects/1?task=105` below 48em renders the Task modal with `data-full-screen="true"` and the blocks in the order of Contracts; at desktop width there is no `data-full-screen`. Proof: `web/src/features/task/TaskModalMobile.test.tsx` "full screen below 48em", "mobile block order".
- AC-12 (visual): the Report contains 390×844 screenshots (Chrome DevTools device mode with touch) matching `21-board-home` light and dark, `29-board-card-menu`, `50-task-modal` and `94-mobile-drawer`, on a seeded Instance (`microjira seed`, 028).

## Verify

After Part A:

```
go tool task test:web:one FILE=src/features/board/MobileBoard.test.tsx
go tool task test:web:one FILE=src/features/board/CardMenu.test.tsx
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/components/AppShell/MobileShell.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModalMobile.test.tsx
go tool task test:web:one FILE=src/features/board/BoardSearch.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- At ≥ 48em nothing changes: the 012, 014, 015 and 020 tests pass unchanged.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9); no new `ru.ts` key.
- Every fix to an earlier task's file found by the checks is listed in the Report.

## Notes for the worker

- The task is above one commit budget (14 hand-written files, about 750 lines), so it runs in the two Parts above, one commit each, without asking (D1).
- Every ⋯ is «Действия» (`common.actions`, D2); «Меню» is only the Burger. Locate the Column and Card ⋯ in tests by «Действия».
- Mantine 9.7.2: `Tabs` values are strings (convert ids); `Tabs.List` wraps by default (brief §15), hence `flexWrap: 'nowrap'`; `Scroller` is `display: flex` with an `inline-flex` content box, so the tab list and `AddColumnTab` sit in one row; its controls carry English `aria-label`s («Scroll left», «Scroll right»), and no Russian copy is approved for them, so they are hidden from assistive technology (`aria-hidden`, `tabIndex: -1`) while the tabs stay keyboard-reachable (arrow keys); record this under Decisions. `Menu.Sub` opens only on hover or ArrowRight (brief §15). Under `MantineProvider env="test"` portals render inline and `Modal` `fullScreen` sets `data-full-screen` on the root and the content.
- `useMediaQuery(query, initialValue, { getInitialValueInEffect: false })` reads `matchMedia` during the first render; with the default option it returns `false` first and corrects in an effect.
- Do not render `Tabs.Tab` for «+ Колонка»: a non-tab element inside `role="tablist"` breaks the tab pattern; it sits next to the list inside the `Scroller`.
- `visibleFrom="sm"` on 020's `BoardSearchInput` is CSS only: jsdom still renders it and its `/` handler would run. Mounting it only on desktop avoids two `/` handlers.
- jsdom has no layout: the overlay position, the 358 px Card width and the tab scrolling are checked on the screenshots, not in tests.
- 014's fixture `board-home.json` holds the seed «Дом» Board (Columns 11, 12, 13; Cards 101–106); build a 20-Column Board for AC-4 in the test from it.
- iOS zooms on inputs under 16 px; 003's theme already sets 16 px input text below 48em (brief 3.1); do not override it in the overlay.
- Do not add banners, the `Esc` rule of the Task modal, `Ctrl+Enter` or e2e specs here (031, 032).

## Report

### What changed

Part A (commit `feat(board): show one Column at a time below 48em [task-030 part A]`):

- `web/src/lib/useIsMobile.ts` — `MOBILE_QUERY` (moved out of 003's `AppHeader.tsx`,
  which imports and re-exports it), `TOUCH_QUERY`, `useIsMobile`, `useIsTouchLayout`.
- `web/src/test/viewport.ts` — `mockViewport('mobile' | 'desktop')` over
  `mockMatchMedia`.
- `web/src/features/board/MobileBoard.tsx` — `MobileBoard` (tabs in a `Scroller`,
  the shown Column in a `Tabs.Panel`, the tab scrolled into view after a
  programmatic selection) and `AddColumnTab` («+ Колонка», 20-Column limit, the
  409 `name_taken` error under the input, Esc closes, blur closes when empty).
- `web/src/features/board/BoardCanvas.tsx` — renders `MobileBoard` inside the one
  `DndContext` and the Column `SortableContext` below 48em, with `key={projectId}`;
  the shared `renderColumn` gives both layouts the same props. The desktop ghost
  column `AddColumn` is not rendered below 48em.
- `web/src/features/board/Column.tsx` — the `layout?: 'desktop' | 'mobile'` prop.
- `web/src/features/board/CardMenu.tsx` — on `useIsTouchLayout()` the `Menu.Sub`
  of «Переместить» becomes `Menu.Label` «Переместить» plus one `Menu.Item` per
  Column in Board order.
- `web/src/features/board/board.module.css`, `Card.module.css` — `mobileBoard`,
  `mobileTabs`, `mobileTab`, `mobileTabAdd`, `mobileTabInput`, `mobilePanel`,
  `columnMobile`, `columnHeaderMobile`, `cardListMobile`, `mobileSearch`; the ⋯
  rule now also applies under `(max-width: 47.99em)`.
- `web/src/components/AppShell/AppHeader.tsx` — `MOBILE_QUERY` re-export and the
  «Новая задача» ActionIcon (the icon belongs to Part B; both are in this file).
- `web/src/features/board/useColumnMutations.ts` — a fix, see below.

Part B (commit `feat(board): search overlay, compact header and the mobile checks [task-030 part B]`):

- `web/src/features/board/MobileBoardSearch.tsx` — the search ActionIcon and the
  full-width field over the header, `/` opens it, «Закрыть» and `Esc` clear the
  search and close it, a `?q=` on load shows it open.
- `web/src/features/board/BoardPage.tsx` — `MobileBoardSearch` below 48em,
  `BoardSearchInput` above it.
- `web/src/features/board/board.module.css` — the `mobileSearch` class.
- `web/src/components/AppShell/AppHeader.tsx` — the filled ActionIcon.
- Tests: `MobileBoard.test.tsx`, `MobileShell.test.tsx`,
  `TaskModalMobile.test.tsx`.

Repair round (commit `fix(board): repair the search guard, the tab name and the mobile captures [task-030]`):

- `web/src/features/board/MobileBoardSearch.tsx` — the guard of the overlay (A).
  The `shown` state was written and never read, so the guard the comment promised
  did not hold. The text the open field showed last now lives in a ref: the ref
  follows `value` while the overlay is open and stops following it when the
  Owner closes it, and a text that arrives while it is closed opens the overlay
  only when the field never showed that text. A non-empty `value` written back
  after «Закрыть» — 020's debounced `?q=` sync — no longer reopens it. Proof:
  the new `MobileShell.test.tsx` test "stays closed when the cleared query is
  written back" was run against the previous guard and fails there with
  `expected <input …> to be null` (the overlay came back), and passes with the
  ref; the case whose text the field never showed still opens the overlay, so
  the rule did not become "never reopen".
- `web/src/features/board/MobileBoard.tsx` — every Column tab carries
  `aria-label={`${column.name} ${count}`}` (B), so a screen reader announces
  «Сделать 4» and not «Сделать4»; the visible DOM (name, count, Final icon) and
  the visible text node are untouched. `MobileBoard.test.tsx` looks the tabs up
  by the new name and asserts it with `toHaveAccessibleName`; the helpers that
  read the drawn text still read the DOM text.
- `docs/tasks/030-screens/29-board-card-menu.mobile.light.png`,
  `50-task-modal.mobile.light.png` and `50-task-modal.mobile.dark.png` —
  re-captured (C, D); see «Screenshots (AC-12)» below. The other three PNGs are
  the accepted captures of the Part B commit: neither fix changes the drawing of
  frames 21 and 94, and the chip row of frame 21 is a scroll row by design (E).
- Nothing else moved (F): no new dependency, no new `ru.ts` key, no change to
  `api/openapi.yaml` or to the generated code, and no change to 020's `useBoardFilter`,
  `BoardSearchInput` or `BoardToolbar`.
- Gate of the repair: the Part A and Part B Verify lines were re-run one by one
  (`MobileShell.test.tsx` 6, `TaskModalMobile.test.tsx` 3, `BoardSearch.test.tsx`
  8, `CardMenu.test.tsx` 4, `MobileBoard.test.tsx` 11 — all pass) and
  `go tool task verify` exits 0: `gen:check`, lint (Go, biome, `tsc`, the
  Cyrillic check) and both builds green, 56 web test files / 330 tests passed.

### Decisions

- **The `Scroller` controls take no width.** Mantine's `Scroller` draws a
  «Scroll left» / «Scroll right» control over each end of the row. No Russian
  copy is approved for them, so they carry `aria-hidden` and `tabIndex: -1`; they
  also get `style={{ width: 0 }}`, because at their stock 60 px the «+ Колонка»
  item of the tab row was clipped out of the 390 px frame (frame 21 draws it at
  the row's end). The tabs stay keyboard reachable through `Tabs`' arrow keys.
- **`AddColumnTab` is a direct child of `Scroller`, next to `Tabs.List`, not
  inside it** — the task's note; a non-tab element inside `role="tablist"` breaks
  the tab pattern. `AddColumnTab` does not read the `Tabs` context, so it is
  rendered inside the `Scroller` (as the Contracts put it) rather than as a
  second `Tabs` child.
- **The mobile Column carries no padding.** The design spec's frame 21 gives
  «Cards — 390 x auto, padding 0 16» and a Card «358 wide», which cannot both
  hold. The reading that matches the drawing and brief 7.3 (358 = 390 − 2 × 16)
  is used: `.columnMobile` has no side padding, the 36 px header row keeps
  `0 10 0 16`, and the Card list spans the full 358 px. Measured in the browser:
  the Card box is 358 px at x = 16.
- **`AddColumnTab` reads the answer of `createColumn` itself**, through the
  generated `useCreateColumn` of the same operation, because the new Column
  becomes the shown tab. 012's `useColumnMutations.createColumn` reports no
  column id to its callbacks, and its file is not in the Files table; the
  notification and the D4 `name_taken` rule are the same.
- **`MobileBoardSearch` closes the overlay when the search is cleared.** A hidden
  search would go on filtering the Board with no sign of it. The ref of the last
  shown text (repair round) keeps that rule while the Owner's «Закрыть» wins over
  a text the field already showed: the overlay comes back for a query it never
  drew — a `?q=` of another Board — never for the one the Owner just cleared.
- **The search guard is the ref of the last shown text, not a state (A).** The
  ref follows `value` while the overlay is open and stops with the close, so the
  guard is "the field never showed this text" and not "the text is not empty".
  Measured in the running app (Chrome, 390×844): after «Закрыть» of a settled
  «кран», 020's debounce writes `?q=кран` back into the URL for about 200 ms (the
  same text the Owner cleared) and then drops it again, while the overlay stays
  closed and the icon stays in the header for the whole window; closing inside
  the debounce window writes no `?q=` at all. The overlay only reopens when the
  text is one the field never showed.
- **The chip row of frame 21 scrolls horizontally (E).** The design spec draws
  the row «390x44, gap 8, padding 0 16, align center, clip (scroll-x)» with the
  four chips, and 020's `BoardToolbar` is a `Group wrap="nowrap"`: at 390 px the
  fourth chip («Без срока») is clipped and reaches the Owner by scrolling the
  row, exactly as the frame's `clip` says. 020's component and its padding are
  left untouched; the committed capture of frame 21 keeps the clipped
  «Без ср…».
- The `Column` of a tab is remounted with `key={shown.id}`, so a rename input
  never carries the name of the Column shown before it.

### Deviations from the task file

- The task file lists `useColumnMutations.ts` under neither Part. One fix was
  needed there: `moveColumn` answers *all Columns of the Project by Position*
  (`api/openapi.yaml`), and 012's `writeBoard` wrote that array **over** the
  cached Board, so `board.columns` became `undefined` and `BoardCanvas` threw
  `board.columns.map is not a function`. It now replaces only the `columns` of
  the cached Board. Found by AC-5.
- `AppHeader.tsx` carries both the Part A re-export and the Part B ActionIcon;
  the file is one line in the Files table, so it went into the Part A commit.

### Checks of earlier work

- The Drawer check (brief 6.2) found nothing to fix: 003's Drawer already holds
  the wordmark, «Тема», the items and the Projects, and `onNavigate` closes it.
- The full-screen Task modal check (P-15, brief 8.3) found nothing to fix: 015's
  `TaskModal` already uses `fullScreen={!useIsDesktop()}` and the mobile block
  order of brief 8.3.
- The 012 tests of `Column`, `BoardPage`, `BoardSearch` and `CardMenu` pass
  unchanged at desktop width.

### Acceptance criteria and their oracle

| Criterion | Oracle |
|---|---|
| AC-1 | Frame `21-board-home` M/L + M/D (tabs «Сделать 4», «В работе 1», «Готово 1» with the check, «+ Колонка», «Сделать» shown, four Cards); tests `MobileBoard.test.tsx` "shows one column with scrollable tabs" (with the `toHaveAccessibleName` check of the tab name), "switches the shown column"; screenshot `030-screens/21-board-home.mobile.light.png`, `.dark.png` |
| AC-2 | Frame `21-board-home` (`cJstF`: name + ⋯ only, no count); test "switches the shown column" |
| AC-3 | `api/openapi.yaml#/paths/~1tasks/post` (`TaskCreate.columnId`); test "quick add uses the shown column" |
| AC-4 | Frame `21-board-home` `xeKFP` («+ Колонка»); `api/openapi.yaml` `createColumn` (201 `Column`, 409 `name_taken`); P-3's 20-Column limit; tests "adds a column from the tab row", "hides the column tab at 20 columns" |
| AC-5 | brief 7.6 «The first Column is shown first»; tests "selection survives moves and deletes", "falls back to the first column when the shown one is gone" |
| AC-6 | Frame `23-board-filter-overdue` D/L (counts «1 из 4», «0 из 1», «0 из 1»); test "tabs show filtered counts" |
| AC-7 | Frame `29-board-card-menu` M/L (inline list, no chevron, the Card's own Column disabled); test "card menu lists columns inline on touch layouts", plus the desktop and tablet cases |
| AC-8 | Frame `21-board-home` `BeLou` (the search ActionIcon); brief 6.2 (the full-width field is NOT IN SOURCE, spec `030-mobile-board.md`); tests `MobileShell.test.tsx` "mobile header search", "mobile header search closes on Escape", "mobile header search opens on a query in the URL" and the guard test "stays closed when the cleared query is written back" |
| AC-9 | Frame `21-board-home` `Qal9M` (28×28 filled ActionIcon, plus 16 white) and 94 M/L (no theme control in the header); test "compact header" |
| AC-10 | Frame `94-mobile-drawer` M/L (the whole tree); test "drawer navigation closes it" |
| AC-11 | Frame `50-task-modal` M/L, M/D (`wS418`: 390×844 at 0,0; `P9h90f` block order); tests `TaskModalMobile.test.tsx` "full screen below 48em", "not full screen at desktop width", "mobile block order" |
| AC-12 | The six screenshots below, captured on a seeded Instance (`microjira seed`, 028) at 390×844 with `hasTouch`, `deviceScaleFactor: 2`; frames 29 and 50 re-captured in the repair round with the checks listed there |

### Screenshots (AC-12)

`docs/tasks/030-screens/`, Chrome (Playwright Chromium 1.64) device mode, 390×844
CSS px with a touch pointer, 2× export, on a temporary Instance seeded with
`microjira seed`:

| Frame | File | Shows |
|---|---|---|
| 21-board-home M/L | `21-board-home.mobile.light.png` | the «Дом» Board: Burger, «Дом» + ⋯, search icon, filled «Новая задача»; the chips row; tabs «Сделать 4», «В работе 1», «Готово 1» ✓, «+ Колонка»; the 36 px header of «Сделать» with its ⋯; four 358 px Cards with their ⋯; «Добавить задачу» |
| 21-board-home M/D | `21-board-home.mobile.dark.png` | the same tree, dark tokens (`#242424` body, `#2e2e2e` Cards, `#424242` borders) |
| 29-board-card-menu M/L | `29-board-card-menu.mobile.light.png` | the «Работа» Board of the frame — tabs «Бэклог 2», «Сделать 2» (selected, underlined), «В работе 1», «На проверке 1», «Готово 1» ✓, «Отменено 1» ✓, «Колонка» clipped at 390 — with the ⋯ of «Написать ТЗ на лендинг» open: «Открыть», the label «Переместить», then «Бэклог», «Сделать» (the Card's own Column, disabled), «В работе», «На проверке», «Готово», «Отменено» inline, «Выше», «Ниже» (disabled: the Card is the last of «Сделать»), «Переместить в проект…», «Удалить»; no chevron and no sub-dropdown |
| 50-task-modal M/L | `50-task-modal.mobile.light.png` | «Дом / В работе», «Сохранено», ⋯, x; Title; «Колонка», «Срок», «Не напоминать»; the Description with its toolbar, checklist and image; «Время» |
| 50-task-modal M/D | `50-task-modal.mobile.dark.png` | the same tree, dark tokens |
| 94-mobile-drawer M/L | `94-mobile-drawer.mobile.light.png` | the Drawer over `/`: «microjira», «Тема», «Закрыть», «Сроки» 4, «Журнал времени», «Проекты», «Дом» 2, «Работа» 1, «Ремонт» 1, «Проект», «Настройки», «Выйти» |

The dates on the frames differ from the mockups by the seed's own offsets: the
seed is relative to the run time (P-22), and the browser clock was fixed at the
brief's reference now (Wed 2026-10-14 11:00 Europe/Moscow) while the dataset was
seeded on 2026-10-18, so «17 окт.» is drawn where the mockup draws «Вчера». Every
other value — the counts, the titles, the order, the sizes — matches.

#### Repair round: the three re-captured frames

The re-capture ran against the **same** seeded Instance and the same fixed clock
as the Part B captures, so frames 21 and 94 are untouched and the dates of the
new frames did not move.

- **29 (C).** The Part B capture caught the open transition of the popper: the
  items were drawn at low opacity and no menu surface was there. The capture now
  works on the frame's own project — `/projects/2`, the «Работа» Board with the
  «Сделать» tab selected — and, after the `menuitem` wait, waits for the visible
  `.mantine-Menu-dropdown` to reach `opacity: 1` with no transform (the same kind
  of settle the Drawer capture already had). Before the screenshot the frame is
  checked, so the PNG cannot be written from a state the spec does not draw:
  - the items read back as
    `Открыть | Бэклог | Сделать (disabled) | В работе | На проверке | Готово | Отменено | Выше | Ниже (disabled) | Переместить в проект… | Удалить`
    and the label before them as `Переместить` — frame 29 M/L item for item, with
    the Card's own Column disabled;
  - the Board is at `scrollX 0 scrollY 0` and the ⋯ is clicked through a
    dispatched click, so the capture is not scrolled to another position.
  Measured on the PNG: 780×1688 (390×844 at 2×), the 2 px primary underline of
  the tab row starts at x ≈ 118 CSS px, i.e. under «Сделать» and not under
  «Бэклог»; the menu region carries nine full-contrast text rows where the former
  capture carried two faint ones (the two disabled items and the dimmed
  «Переместить» label stay lighter, as frame 29 draws them).
- **50 M/L and M/D (D).** The Part B capture showed the blue focus ring of the
  header ⋯ — the Mantine focus trap lands on the first control of the modal
  header and lands again while the modal settles, so one `blur()` was not enough.
  The capture now blurs until two checks in a row find no focused control and no
  outline inside the dialog, and fails the frame otherwise. Measured on the PNG:
  the ring's box (x 620–691, y 12–83 device px) holds 980 primary-blue pixels in
  the old light capture and 14 in the new one, i.e. the ring is gone.

### Follow-ups

- **020's debounced `?q=` is written back for about 200 ms after `clearSearch`.**
  `useBoardFilter` keeps the last debounced value for the 300 ms of
  `useDebouncedValue`, and its effect depends on `q`, so deleting `q` re-arms the
  write with the stale text before the debounce catches up (measured in the
  running app, above). No visible state of 030 depends on it — the overlay stayed
  closed and the field stayed empty — and finding F keeps 020's component out of
  this task, so it is reported here only: the window is invisible in the URL bar
  but it does refetch the search once. 020 or a later task can drop the stale
  write, e.g. by ignoring a debounced value that the field no longer holds.
- 031 owns the banners, the `Esc` rule of the Task modal and `Ctrl+Enter`; 032
  owns the e2e specs and the automated screenshots.

