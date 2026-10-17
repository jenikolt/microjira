# 014 — Cards on the Board

## Context

012 renders the Board page (`web/src/features/board/BoardPage.tsx`) with the canvas `web/src/features/board/BoardCanvas.tsx`, which owns the one `DndContext` of the Board (D10: sensors from 010's `useDndSensors()` in `web/src/lib/dnd.ts`, horizontal `SortableContext` of Column headers), Columns (`web/src/features/board/Column.tsx`), the loading skeleton and the error state; its Cards (`Card.tsx`, styled in `board.module.css`) show the Title only. 013 makes `createTask`, `moveTask` and `deleteTask` real and fills `checklistTotal` / `checklistDone`; 004 provides `deadlineState` and `formatDeadline` in `web/src/lib/dates.ts`; 009 provides the Owner time zone context; 006 provides the orval hooks, `ApiError` and the code → message mapping in `web/src/api/errors.ts`. This task builds the full **Card** (brief 7.3), the Card ⋯ menu, quick add, the «Новая задача» dialog with the shortcut `N`, and Card drag & drop with optimistic update and rollback (A-14.3, A-14.8). Later tasks extend it: 015 renders the Task modal that `?task=<id>` opens; 018 adds the Spent time / Estimate meta item; 020 adds search and filters; 021 adds «В архив»; 022 adds «Переместить в проект…»; 030 adds the touch layout of the menu and the mobile header.

## Goal

The Owner sees full Cards, creates Tasks (quick add, dialog, `N`), and moves or deletes them through the Card ⋯ menu and drag & drop.

## Dependencies

- 012, 013 and 004 are `done` (and through them 011, 010, 009, 006, 003). Assumed facts:
  - `getBoard` returns `Board` with `cards` ordered by Column Position, then Task Position; `attachmentCount`, `spentMinutes` and `timeEntryCount` are still 0 placeholders (017, 018 make them real).
  - `deadlineState(card, tz, now)` → `'overdue' | 'today' | 'none' | 'completed'` and `formatDeadline(date, time, tz, now)` take any object with `deadlineDate`, `deadlineTime`, `completedAt` (004).
  - The Owner time zone comes from the 009 context hook; `errorMessage(error)` in `web/src/api/errors.ts` (006) turns an `ApiError` into the `errors.<code>` text.
  - 012's `BoardCanvas.tsx` owns the one `DndContext` (D10) with `useDndSensors()` from `web/src/lib/dnd.ts` (010): `PointerSensor` (activation distance 5 px) and `KeyboardSensor` (`sortableKeyboardCoordinates`, `keyboardCodes: { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }`), and turns Column drag & drop off below 48em. This task extends that context; it never adds a second `DndContext` or its own sensors.
  - 010 created the ru.ts key `common.actions` «Действия» (D2) and `common.cancel`, `common.delete`; 003 provides `AppHeader.tsx` (`HeaderActionsSlot`, then `ThemeControl`), `web/src/test/render.tsx` (`renderWithProviders`, `renderRoute`, D9) and `mockMatchMedia` (`web/src/test/matchMedia.ts`).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity).

## In scope

- Card per brief 7.3: Title clamp, Completed look, meta row (Deadline chip, checklist, Attachments, Muted), ⋯ button, hover and focus states, click and Enter open `?task=<id>`.
- Card ⋯ menu (brief 9.3, desktop): «Открыть», «Переместить» (`Menu.Sub`), «Выше», «Ниже», divider, «Удалить» with the P-4 confirm.
- Quick add per Column (P-4, brief 7.2).
- Header Button «Новая задача», the dialog (brief 9.8) and the shortcut `N` (P-4, P-19).
- Card drag & drop within and between Columns, optimistic update, rollback and notification (P-5, A-14.3, A-14.8); off below 48em.
- Shared helpers later tasks reuse: `useOpenTask`, `openDeleteTaskConfirm`, `DeadlineChip` + `DEADLINE_TEXT_COLOR`, `applyMove`, `useMoveCard`, `useHotkey`, `useIsDesktop`.

## Out of scope

- Task modal and the `/tasks/:taskId` route — 015 (this task only writes `?task=`).
- Spent time / Estimate meta item — 018 (leave the slot between Attachments and Muted).
- Search, filter chips, «3 из 12», the drag & drop hint — 020.
- «В архив» — 021; «Переместить в проект…» — 022.
- Touch menu with inline Columns, mobile Column tabs, mobile «Новая задача» ActionIcon and header compaction — 030.
- `Ctrl+Enter` submit and global `Esc` rules — 031.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/lib/hotkeys.ts` | create | `useHotkey`, `isEditableTarget` |
| `web/src/lib/hotkeys.test.ts` | create | shortcut rules |
| `web/src/lib/useIsDesktop.ts` | create | `useIsDesktop()` (003 left it to this task) |
| `web/src/features/task/useOpenTask.ts` | create | writes `?task=<id>` |
| `web/src/features/task/openDeleteTaskConfirm.tsx` | create | P-4 confirm (015, 021 reuse it) |
| `web/src/features/task/NewTaskModal.tsx` | create | «Новая задача» dialog |
| `web/src/features/task/NewTaskModal.test.tsx` | create | dialog + `N` tests |
| `web/src/features/board/DeadlineChip.tsx` | create | chip + `DEADLINE_TEXT_COLOR` |
| `web/src/features/board/Card.tsx` | modify | replace 012's Title-only Card |
| `web/src/features/board/Card.module.css` | create | Card layout and states (030 extends it) |
| `web/src/features/board/board.module.css` | modify | remove the `card` and `cardTitle` rules 012 put there (`Card.tsx` imports only `Card.module.css`) |
| `web/src/features/board/CardMenu.tsx` | create | ⋯ menu |
| `web/src/features/board/QuickAdd.tsx` | create | «+ Добавить задачу» |
| `web/src/features/board/moveCard.ts` | create | `applyMove`, `neighborMove`, `dropTarget` (pure) |
| `web/src/features/board/useMoveCard.ts` | create | optimistic `moveTask` mutation |
| `web/src/features/board/Column.tsx` | modify | Card `SortableContext`, droppable list, `QuickAdd` |
| `web/src/features/board/BoardCanvas.tsx` | modify | `previewCards`, Card drag handlers, collision rule, `DragOverlay` (the `DndContext` and `useDndSensors()` stay as 012 built them) |
| `web/src/components/AppShell/AppHeader.tsx` (003) | modify | «Новая задача» Button between `HeaderActionsSlot` and `ThemeControl`, `NewTaskModal` state, `useHotkey('KeyN', …)` |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/test/fixtures/board-home.json` | create | seed «Дом» Board (JSON: Cyrillic allowed outside ts/tsx) |
| `web/src/features/board/moveCard.test.ts` | create | pure move rules |
| `web/src/features/board/Card.test.tsx` | create | Card display |
| `web/src/features/board/CardMenu.test.tsx` | create | menu, rollback, delete |
| `web/src/features/board/QuickAdd.test.tsx` | create | quick add |

No generated files change.

## Contracts

### API

All schemas: `api/openapi.yaml#/components/schemas/Card`, `Column`, `Board`, `Task`, `TaskCreate`, `MoveTaskRequest`, `Placement`.

- `createTask` — `POST /api/v1/tasks`, body `{projectId, columnId, title}` (P-4). The client trims the Title and never sends an empty one. 201 `Task` (end of the Column; Completed at once in a Final column, P-6). Errors: 400 `validation_failed` (`errors.title`: `required`, `too_long`, `invalid_format`; Column of another Project), 404 `not_found` (Project or Column gone), 401, 500 → notification with the 006 message; quick add keeps the typed text.
- `moveTask` — `POST /api/v1/tasks/{taskId}/move`, body `{columnId, placement, afterTaskId?}` (P-5, P-6). `afterTaskId` only with `after`. 200 `Task`. Errors: 400, 404, 409 `anchor_not_found`, 409 `task_archived`, 500, network → roll back the Board cache, red notification (`TriangleAlert` 16) «Не удалось переместить задачу» (`board.moveFailed`, brief 7.5 and 12.2, D4), refetch the Board; 401 → 008's login redirect.
- `deleteTask` — `DELETE /api/v1/tasks/{taskId}` (P-4). 204. Errors 404, 401, 500 → notification with the 006 message; the Board is refetched in every case.
- `listProjects` (dialog «Проект», header disabled state) and `getBoard` (dialog «Колонка») are read only.
- Cache rule (A-14.3) after every Task change of this task: invalidate `getGetTaskQueryKey(id)`, `getGetBoardQueryKey(projectId)`, `getGetAgendaQueryKey()`, `getListProjectsQueryKey()`.

### UI

Route `/projects/:projectId` (012). Frames (brief §13): `20-board-work`, `21-board-home`, `22-board-renovation`, `27-board-quick-add`, `29-board-card-menu` (desktop variant), `39-card-states`, `57-task-delete` (the confirm), `59-task-new`. Data: brief 7.7.

Strings (add to `web/src/i18n/ru.ts`; reuse an existing key with the same text and meaning):

| Key | String | Source |
|---|---|---|
| `board.addTask` | «Добавить задачу» | P-4 (drawn as plus + text, brief §1) |
| `task.titleLabel` | «Название» | P-4; also the quick-add placeholder (brief 12.2 reuse) |
| `task.newTask` | «Новая задача» | P-4 |
| `task.project` / `task.column` | «Проект» / «Колонка» | P-4 |
| `common.create` / `common.cancel` / `common.delete` | «Создать» / «Отмена» / «Удалить» | P-4, brief 12.2 |
| `card.open` | «Открыть» | brief 12.2 |
| `card.move` / `card.up` / `card.down` | «Переместить» / «Выше» / «Ниже» | P-5 |
| `task.deleteTitle` | «Удалить задачу?» | P-4, brief 9.12 |
| `task.deleteText` | «Записи времени ({timeEntries}) и вложения ({attachments}) тоже будут удалены.» | P-4 |
| `task.mute` | «Не напоминать» | brief 12.1 #3 (Muted tooltip) |
| `card.checklist` | «{done}/{total}» | brief 7.3 |
| `common.actions` | «Действия» | brief 12.2, D2: reuse 010's key (aria-label and Tooltip of the Card ⋯) |
| `board.moveFailed` | «Не удалось переместить задачу» | brief 7.5, 12.2, D4 (reuse 012's key if it already holds this text) |

**Card** (`Card.tsx`, props `{ card: Card; columns: Column[]; columnCardIds: number[]; dragDisabled: boolean; overlay?: boolean }`), CSS Module classes per brief 7.3:

- Root: background `var(--mj-card-bg)`, 1 px `var(--mj-border)`, radius 6, padding `theme.other.cardPadding` (8 10), full width of the Column list, no shadow, `position: relative`; hover border `var(--mj-border-hover)`, cursor pointer; `:focus-visible` = Mantine focus ring (2 px primary, offset 2). Attributes: `data-completed` when `completedAt !== null` (opacity `var(--mj-completed-opacity)`), `data-dragging` while it is the drag source (1 px dashed border, children `visibility: hidden`), `data-overlay` on the `DragOverlay` copy (1 px primary border).
- Title: 13/20 500, `-webkit-line-clamp: 3` (and `line-clamp: 3`), `overflow-wrap: anywhere`. Completed: Lucide `CircleCheck` 14 in `var(--mj-final)` before it, 6 px gap, top-aligned with line 1.
- Meta row, only when it has an item: 6 px under the Title, `flex-wrap: wrap`, column gap 8, row gap 4, 11/16, `font-variant-numeric: tabular-nums`, dimmed. Order: (1) `DeadlineChip` when `deadlineDate !== null`; (2) `ListChecks` 12 + `t('card.checklist')` when `checklistTotal > 0`; (3) `Paperclip` 12 + count when `attachmentCount > 0`; (4) empty slot for 018; (5) `BellOff` 12 when `muted`, wrapped in `Tooltip` «Не напоминать», `role="img"`, `aria-label` «Не напоминать».
- ⋯: Mantine `ActionIcon` size sm (22 px), `Ellipsis` 14, `aria-label={t('common.actions')}` («Действия»), wrapped in a Mantine `Tooltip` with the same text (D2, brief 12.2), absolute 4 px from the top right, `vars` `--ai-bg: var(--mj-card-bg)` and `--ai-hover: var(--mj-card-hover)` (brief 7.3); opacity 0 except on `:hover`, `:focus-within`, while its menu is open (`data-menu-open`), and always under `@media (hover: none)`, where the Title also gets 20 px right padding.
- The root is focusable: Part A gives it `role="button"` and `tabIndex={0}`; Part B spreads the sortable `attributes`, which carry the same role and `tabIndex`.
- Click on the root and Enter while the root has focus call `openTask(card.id)`. The ⋯ target and the Menu dropdown stop `click`, `keydown` and `pointerdown` propagation (portal events bubble through React to the Card).

**DeadlineChip** (`DeadlineChip.tsx`, props `{ deadlineDate, deadlineTime, completedAt }`): `inline-flex`, height 18, padding 0 6, radius 4, gap 4, `Calendar` 12 + `formatDeadline(...)` 11/16 500; `data-state` = `deadlineState(...)`. Colors (text / background): `overdue` `var(--mj-overdue)` / `var(--mj-overdue-bg)`; `today` `var(--mj-due-today)` / `var(--mj-due-today-bg)`; `none` `var(--mantine-color-text)` / `var(--mj-chip-bg)`; `completed` `var(--mantine-color-dimmed)` / `var(--mj-chip-bg)`. Export `DEADLINE_TEXT_COLOR: Record<DeadlineState, string>` with the text colors (015's «Срок» button reuses it). `now` = `Date.now()` at render.

**CardMenu** (brief 9.1, 9.3): `Menu` width 220, position bottom-end; item icons 16 dimmed.

- «Открыть» (`Maximize2`) → `openTask(card.id)`.
- «Переместить» (`ArrowRightLeft`): `Menu.Sub` → `Menu.Sub.Target` + `Menu.Sub.Item`; `Menu.Sub.Dropdown` (width 180, brief 9.3) has one `Menu.Item` per Column in Board order (names only, no icons); the Card's own Column is disabled; a click moves with `{columnId, placement: 'end'}`.
- «Выше» (`ArrowUp`), «Ниже» (`ArrowDown`): target from `neighborMove`; disabled when it returns `null` (first / last Card of the Column).
- `Menu.Divider`, then «Удалить» (`Trash`, `color="red"`) → `openDeleteTaskConfirm`.

**openDeleteTaskConfirm**(`counts: { timeEntryCount: number; attachmentCount: number }`, `onConfirm: () => void`): `modals.openConfirmModal` size `sm`, title «Удалить задачу?», body `Text` 13/20 «Записи времени (N) и вложения (M) тоже будут удалены.», labels confirm «Удалить» / cancel «Отмена», `confirmProps: { color: 'red' }`. Card: counts from `card.timeEntryCount`, `card.attachmentCount`; confirm → `deleteTask` → invalidation of the API section.

**QuickAdd** (props `{ projectId, columnId }`), 6 px under the last Card: Button «Добавить задачу» (leftSection `Plus` 14, variant subtle, color gray, size compact-sm, `fullWidth`, `justify="flex-start"`, `vars` `--button-color: var(--mantine-color-dimmed)` and `--button-hover: var(--mj-hover)`, brief 7.2). Click → `TextInput` size sm, placeholder «Название», `maxLength={200}`, autofocus. Enter: trimmed text empty → nothing; else `createTask` (input stays enabled; a second Enter while pending is ignored); success → clear, keep open and focused. Esc → close and clear. Blur with an empty input → close; with text → stay open (decision).

**«Новая задача»** (brief 6.1, 9.8): `Button` filled, leftSection `Plus` 16, in `AppHeader` between `HeaderActionsSlot` and `ThemeControl` (brief 6.1: search, «Новая задача», theme control); disabled while `listProjects` is loading or returns `[]`. `NewTaskModal`: `Modal` size md, title «Новая задача»; `@mantine/form` fields «Название» (`TextInput`, `data-autofocus`, `maxLength={200}`), «Проект» (`Select`, options = Projects in sidebar order, default = the Project of the current route `/projects/:projectId` or `/projects/:projectId/archive` (`useMatch({ path: '/projects/:projectId', end: false })`), else the first Project), «Колонка» (`Select`, options = Columns of the chosen Project from `useGetBoard`, default = first Column; reset to the first Column when «Проект» changes; disabled while that Board loads). Footer right, 8 px apart: «Отмена» (default), «Создать» (filled, `type="submit"`, disabled while the trimmed Title is empty or no Column is chosen, loading while pending). Success → close, invalidate, `openTask(task.id)` on the current page (P-15: the modal opens over the current page). Error → notification, the dialog stays open.

**Shortcut `N`** (P-4, P-19): `useHotkey('KeyN', open, { enabled: hasProjects })` mounted next to the header button.

**useHotkey**(`code: string`, `onKey: (event: KeyboardEvent) => void`, `options?: { enabled?: boolean; allowInDialog?: boolean }`): one `keydown` listener on `document`. Fires when `event.code === code` (physical key: `KeyN` is «т» in the Russian layout), no Ctrl, Alt, Meta or Shift, not `event.repeat`, not `event.isComposing`, `isEditableTarget(event.target)` is false, and (unless `allowInDialog`) the target is not inside `[role="dialog"]`; then `preventDefault()` and `onKey(event)`. `isEditableTarget` is true for `input`, `textarea`, `select` and any element with `isContentEditable`. 020 reuses both.

**useOpenTask**() → `(taskId: number) => void`: `setSearchParams(prev => copy with task=<id>, { state: { taskModal: true } })` — a push, so browser Back closes the modal (P-15; 015 reads `state.taskModal`). Other params stay.

**useIsDesktop**() → `useMediaQuery('(min-width: 48em)') === true`.

**Drag & drop** (A-14.8, brief 7.3, 7.5):

- Each Card: `const { setNodeRef, setActivatorNodeRef, attributes, listeners, transform } = useSortable({ id: 'card-<id>', data: { type: 'card', columnId }, disabled: dragDisabled })`; the root is the drag surface, so both refs go on the root (D10, brief §2); the `KeyboardSensor` starts only when the key event's target is the activator node, so Space on the ⋯ or on a menu item never starts a drag (the ⋯ also stops `pointerdown`, see Card); spread `attributes` and `listeners` on the root; `transform` via `CSS.Transform.toString` (`@dnd-kit/utilities`). `dragDisabled` = `!useIsDesktop()` (020 later ORs its filter flag).
- Each Column list: `SortableContext` (items `card-<id>` in order, `verticalListSortingStrategy`) inside an element registered with `useDroppable({ id: 'cards-<columnId>', data: { type: 'cards', columnId } })`, so an empty Column accepts drops.
- `BoardCanvas` keeps `previewCards: Card[] | null`. `onDragStart` (type `card`): set the active id, `previewCards = board.cards`. `onDragOver`: when the pointer is over another Column (a Card of it or its `cards-` droppable), move the active Card into that Column of `previewCards` at the hovered index. `onDragEnd`: final order of the target Column (apply `arrayMove` when over a Card of the same Column) → `dropTarget(order, taskId, columnId)`; unchanged Column and index → no request; else `useMoveCard().move(card, target)`; clear `previewCards`. `onDragCancel`: clear. Columns render `previewCards ?? board.cards`.
- Collision detection: for an active `card`, `closestCorners` over droppables whose `data.type` is `card` or `cards`; for an active Column keep 012's detection.
- `DragOverlay` renders `<Card overlay />`; the source Card stays as the dashed placeholder.
- Sensors: 012's `useDndSensors()` (010, `web/src/lib/dnd.ts`) with `keyboardCodes: { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }` exactly (D10, A-14.8). Enter is not a start key, so Enter on a focused Card opens it.

**moveCard.ts** (pure, unit-tested):

- `applyMove(board: Board, taskId: number, target: MoveTarget, now: number): Board` where `MoveTarget = { columnId: number; placement: Placement; afterTaskId?: number }`. Remove the Card from its Column; insert at index 0 (`start`), last (`end`), or after `afterTaskId` (anchor missing → return `board` unchanged); set `columnId`; renumber `position` 0..n-1 in both Columns; keep `board.cards` sorted by Column Position, then `position`; P-6: non-Final → Final sets `completedAt = now`, Final → Final keeps it, → non-Final sets `null`; on a Column change, `taskCount` −1 / +1.
- `neighborMove(columnCardIds, taskId, columnId, 'up' | 'down'): MoveTarget | null`: index `i`; up: `i === 0` → `null`, `i === 1` → `start`, else `after` `columnCardIds[i-2]`; down: last → `null`, else `after` `columnCardIds[i+1]`.
- `dropTarget(order, taskId, columnId): MoveTarget`: `order` = Card ids of the target Column after the drop, including `taskId`; index 0 → `start`, else `after` the id before it.

**useMoveCard**(`projectId`) → `{ move(card: Card, target: MoveTarget): void }` over orval `useMoveTask`: `onMutate` cancels the Board query, snapshots it, writes `applyMove(...)`; `onError` restores the snapshot and calls `notifications.show({ color: 'red', icon: <TriangleAlert size={16} />, message: t('board.moveFailed') })` («Не удалось переместить задачу», D4); `onSettled` runs the API cache rule (it refetches the Board). Menu moves and drag & drop both use it.

States: loading, error and empty Board stay as 012 built them; an empty Column shows only its header and quick add (brief 7.2).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Card, menu and moves | 1–11 | AC-1–AC-10 | 15 (`ru.ts`, `useOpenTask.ts`, `openDeleteTaskConfirm.tsx`, `moveCard.ts` + test, `useMoveCard.ts`, `DeadlineChip.tsx`, `CardMenu.tsx`, `Card.tsx`, `Card.module.css`, `board.module.css`, `Column.tsx`, `board-home.json`, `Card.test.tsx`, `CardMenu.test.tsx`) |
| B — drag & drop, quick add, «Новая задача» | 12–20 | AC-11–AC-15 | 13 (`useIsDesktop.ts`, `hotkeys.ts` + test, `Card.tsx`, `Card.module.css`, `Column.tsx`, `QuickAdd.tsx` + test, `BoardCanvas.tsx`, `NewTaskModal.tsx` + test, `AppHeader.tsx`, `Card.test.tsx`) |

- After A: full Cards, the Card ⋯ menu (open, move, up, down, delete) with optimistic moves and rollback; Cards are not draggable yet and Columns still drag as in 012; `go tool task verify` is green.
- After B: Card drag & drop, quick add, the «Новая задача» dialog and `N`; screenshots taken; `go tool task verify` is green.

## Steps

1. Add every string of Contracts → UI to `web/src/i18n/ru.ts` (Part B adds no key).
2. Create `web/src/features/task/useOpenTask.ts`.
3. Create `web/src/features/task/openDeleteTaskConfirm.tsx`.
4. Create `web/src/features/board/moveCard.ts` (`applyMove`, `neighborMove`, `dropTarget`) and `web/src/features/board/moveCard.test.ts`.
5. Create `web/src/features/board/useMoveCard.ts`.
6. Create `web/src/features/board/DeadlineChip.tsx`.
7. Create `web/src/features/board/CardMenu.tsx`.
8. Rewrite `web/src/features/board/Card.tsx` (props `card`, `columns`, `columnCardIds`; no `useSortable` yet) and create `web/src/features/board/Card.module.css` (keep the meta-row slot 4 empty, with a comment naming 018); remove the `card` and `cardTitle` rules from `web/src/features/board/board.module.css`.
9. In `web/src/features/board/Column.tsx` pass `columns` and `columnCardIds` to each Card.
10. Create `web/src/test/fixtures/board-home.json`: the seed «Дом» Board at the reference now Wed 2026-10-14 11:00 Europe/Moscow (`1791964800000`): Project id 1; Columns 11 «Сделать», 12 «В работе», 13 «Готово» (`isFinal`, `archivedCount` 1); Cards 101–106 = seed rows 1–6 in order. `deadlineAt`: 101 `1791925200000`, 102 `1792098000000`, 104 `1792443600000`, 105 `1791990000000`, 106 `1791838800000`, others `null`; 102 checklist 5 / 2; 104 estimate 240; 105 estimate 60, spent 30, checklist 3 / 1, `attachmentCount` 1, `timeEntryCount` 1; 106 estimate 15, spent 10, `timeEntryCount` 1, `completedAt` `1791792000000`; `version` 1. If `tsc -b` rejects the JSON import, set `"resolveJsonModule": true` in `web/tsconfig.app.json` and record it.
11. Write `web/src/features/board/Card.test.tsx` (AC-1–AC-5) and `web/src/features/board/CardMenu.test.tsx` (AC-7–AC-10) through 003's `renderWithProviders` / `renderRoute` (`web/src/test/render.tsx`, D9; no per-test providers), with MSW handlers for `getBoard`, `moveTask`, `deleteTask`; `vi.setSystemTime(1791964800000)`; Owner time zone Europe/Moscow. Run the Part A Verify lines and `go tool task verify`; commit Part A.
12. Create `web/src/lib/useIsDesktop.ts`.
13. Create `web/src/lib/hotkeys.ts` and `web/src/lib/hotkeys.test.ts`.
14. In `Card.tsx` add `useSortable` with `setNodeRef` + `setActivatorNodeRef` on the root, the `dragDisabled` and `overlay` props, `data-dragging` / `data-overlay`; add their rules to `Card.module.css`.
15. Create `web/src/features/board/QuickAdd.tsx`.
16. In `Column.tsx`: Card `SortableContext`, the `cards-<columnId>` droppable, `QuickAdd` under the list; pass `dragDisabled` to each Card.
17. In `web/src/features/board/BoardCanvas.tsx`: `previewCards`, the four drag handlers, the collision rule, `DragOverlay`; keep the one `DndContext` and `useDndSensors()` (D10).
18. Create `web/src/features/task/NewTaskModal.tsx`; in `web/src/components/AppShell/AppHeader.tsx` add the «Новая задача» Button, the modal state and `useHotkey('KeyN', …)`.
19. Write `QuickAdd.test.tsx`, `NewTaskModal.test.tsx` (MSW `listProjects`, `getBoard`, `createTask`) and the Card test "drag disabled on mobile" with the render helper of Step 11. Desktop tests call `mockMatchMedia((q) => q === '(min-width: 48em)')`; the mobile test keeps the default (matches nothing).
20. Run the Part B Verify lines and `go tool task verify`; take the screenshots of AC-15 with `go tool task dev`; write the Report.

## Acceptance criteria

- AC-1: chips of the seed «Дом» Cards read red «Вчера» (`data-state="overdue"`), «Завтра» (`none`), «19 окт.», orange «Сегодня, 18:00» (`today`), grey «12 окт.» (`completed`). Proof: `web/src/features/board/Card.test.tsx` "deadline chip states".
- AC-2: «Купить продукты на неделю» shows «2/5»; «Починить кран на кухне» shows the chip, «1/3» and «1» in that order; «Записаться к стоматологу» renders no meta row. Proof: `Card.test.tsx` "meta row items".
- AC-3: «Заменить лампочку в коридоре» has `data-completed` and the check icon. Proof: `Card.test.tsx` "completed card".
- AC-4: a Muted Card shows an icon with the accessible name «Не напоминать». Proof: `Card.test.tsx` "muted icon".
- AC-5: a click on a Card and Enter on a focused Card set `?task=<id>` and keep other params; a click on ⋯ does not; the ⋯ has the accessible name «Действия». Proof: `Card.test.tsx` "opens the task".
- AC-6: `applyMove` reorders and renumbers both Columns, sets `completedAt` per P-6 (into Final, Final → Final, out of Final), updates `taskCount`, and returns the Board unchanged for an unknown anchor; `neighborMove` and `dropTarget` give `start`, `after` and `null` as specified. Proof: `web/src/features/board/moveCard.test.ts` "applyMove", "neighborMove", "dropTarget".
- AC-7: the «Переместить» sub-menu of «Купить продукты на неделю» lists «Сделать» (disabled), «В работе», «Готово»; «Готово» posts `{columnId: 13, placement: 'end'}` and the Card shows in «Готово» before the answer. Proof: `web/src/features/board/CardMenu.test.tsx` "move to another column".
- AC-8: «Выше» on the second Card posts `{placement: 'start'}`; «Ниже» on the first posts `after` the second; «Выше» is disabled on the first Card, «Ниже» on the last. Proof: `CardMenu.test.tsx` "up and down".
- AC-9: a 409 `anchor_not_found` answer puts the Card back in its old place and shows the notification «Не удалось переместить задачу». Proof: `CardMenu.test.tsx` "rollback on failed move".
- AC-10: «Удалить» on «Починить кран на кухне» opens «Удалить задачу?» with «Записи времени (1) и вложения (1) тоже будут удалены.»; DELETE is sent only after «Удалить»; «Отмена» sends nothing. Proof: `CardMenu.test.tsx` "delete with confirm".
- AC-11: quick add: Enter posts the trimmed Title and keeps the input open and empty; Enter on spaces posts nothing; Esc closes it. Proof: `web/src/features/board/QuickAdd.test.tsx` "creates tasks and stays open", "ignores empty title", "escape closes".
- AC-12: on `/projects/1` the dialog defaults to «Дом» and «Сделать»; choosing another Project selects its first Column; «Создать» is disabled until a Title is typed; success sets `?task=<new id>`. Proof: `web/src/features/task/NewTaskModal.test.tsx` "defaults and create".
- AC-13: `keydown` with `code: 'KeyN'` and `key: 'т'` on the body opens the dialog; inside an input, with Ctrl, or with no Projects it does nothing. Proof: `NewTaskModal.test.tsx` "N shortcut", `web/src/lib/hotkeys.test.ts` "ignores editable targets and modifiers".
- AC-14: below 48em every Card's sortable attributes carry `aria-disabled="true"`. Proof: `Card.test.tsx` "drag disabled on mobile".
- AC-15 (visual): the Report has desktop light screenshots matching `21-board-home`, `29-board-card-menu`, `59-task-new`, and one drag in progress (dashed placeholder + primary-bordered copy, `39-card-states`), data typed by hand per brief 7.7 (`seed` is task 028).

## Verify

After Part A:

```
go tool task test:web:one FILE=src/features/board/moveCard.test.ts
go tool task test:web:one FILE=src/features/board/Card.test.tsx
go tool task test:web:one FILE=src/features/board/CardMenu.test.tsx
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/lib/hotkeys.test.ts
go tool task test:web:one FILE=src/features/board/Card.test.tsx
go tool task test:web:one FILE=src/features/board/QuickAdd.test.tsx
go tool task test:web:one FILE=src/features/task/NewTaskModal.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9); seed text lives in the JSON fixture or in test files.
- 012's tests still pass; Column drag & drop works as before.

## Notes for the worker

- Work the Parts in order without asking (D1); one commit per Part.
- dnd-kit 6.3.1 (A-2): `useSortable({ disabled: true })` keeps `attributes` (with `aria-disabled`) and inert listeners. With a `DragOverlay`, the pointer-up lands on the overlay, so no click reaches the source Card after a drop.
- `KeyboardSensor` starts on Space and Enter by default and calls `preventDefault`; 010's `KEYBOARD_CODES` (`end: ['Space', 'Tab']`, never Enter) keep Enter for "open" (D10, brief §2). Never pass other `keyboardCodes`.
- The failed-move notification is always «Не удалось переместить задачу» (D4), never the 006 message for the error code.
- Mantine 9.7.2 `Menu.Sub` opens on hover or ArrowRight only (brief §15); the touch layout is 030. `modals.openConfirmModal` needs 003's `ModalsProvider`.
- 003's `test/setup.ts` mocks `matchMedia` with `matches: false`, so `useIsDesktop()` is false in tests unless a test overrides it.
- `Date.now()` drives chip states; tests pin it with `vi.setSystemTime` (fake timers with `shouldAdvanceTime: true` keep MSW and user-event working).
- Never use `c="red"` for state text (brief 3.2); use the `--mj-*` variables.
- Do not build the Task modal, Spent time display, filters, archive or move-to-project here.

## Report

Two commits on `task/014-cards-web`: Part A `10f0ed3`, Part B (the commit that carries this
report), after the merges `f826676` (main) and `00bc0b3` (012).

### What changed

**Part A — the full Card, the Card ⋯ menu and the moves.**

- `web/src/i18n/ru.ts`: `board.addTask`, the `card.*` block (`open`, `move`, `up`, `down`,
  `checklist`), the `task.*` block (`newTask`, `titleLabel`, `project`, `column`, `mute`,
  `deleteTitle`, `deleteText`) and `common.create`; `board.moveFailed` and `common.actions` were
  already there from 012/010 and are reused.
- `web/src/lib/dnd.ts` untouched: the Card enters 012's one `DndContext` through
  `useDndSensors()`.
- `web/src/features/task/useOpenTask.ts`: `setSearchParams(prev => … task=<id>)` as a push with
  `state: { taskModal: true }` (P-15).
- `web/src/features/task/openDeleteTaskConfirm.tsx`: the P-4 confirm of brief 9.12 through
  `modals.openConfirmModal` (015 and 021 reuse it).
- `web/src/features/board/moveCard.ts` + `moveCard.test.ts`: `applyMove`, `neighborMove`,
  `dropTarget` — pure, with the P-6 `completedAt` rule, the `taskCount` update, the renumbering
  and the Board order.
- `web/src/features/board/useMoveCard.ts`: the optimistic `moveTask` of A-14.3 (snapshot, apply,
  rollback with `board.moveFailed`, the A-14.3 invalidation on settle).
- `web/src/features/board/DeadlineChip.tsx` (+ `.chip` rules in `Card.module.css`):
  `DEADLINE_TEXT_COLOR`, `data-state`, `Calendar` 12 and `formatDeadline` (P-7).
- `web/src/features/board/CardMenu.tsx`: `card.open`, `card.move` as `Menu.Sub` with the Columns
  in Board order (own Column disabled, `{columnId, placement: 'end'}`), `card.up` / `card.down`
  from `neighborMove`, the divider and the red `common.delete`.
- `web/src/features/board/Card.tsx` + `Card.module.css`: the Card of brief 7.3 — clamped Title,
  check icon, meta row (chip, checklist, Attachments, the empty slot 4 for 018, the Muted icon
  with its Tooltip), the ⋯ in the corner, hover/focus states, the click and `Enter` that open
  `?task=<id>`.
- `web/src/features/board/Column.tsx`: passes `columns` and `columnCardIds` to each Card.
- `web/src/features/board/board.module.css`: the `.card` and `.cardTitle` rules 012 put there are
  gone.
- `web/src/test/fixtures/board-home.json`: the seed «Дом» Board at the reference now, with the
  `deadlineAt` values of step 10.
- `Card.test.tsx`, `CardMenu.test.tsx`.

**Part B — drag & drop, quick add, «Новая задача» and `N`.**

- `web/src/lib/useIsDesktop.ts` (003 left it to this task) and its `DESKTOP_QUERY`, now also used
  by `Column.tsx` instead of 012's private constant.
- `web/src/lib/hotkeys.ts` + `hotkeys.test.ts`: `useHotkey` (physical `event.code`, no modifiers,
  no repeat, no composition, not in an editable target, not in a dialog unless allowed) and
  `isEditableTarget`.
- `Card.tsx`: `useSortable` with both refs on the root, `dragDisabled`, `overlay`,
  `data-dragging` / `data-overlay` and their rules.
- `Column.tsx`: the Card `SortableContext` (`verticalListSortingStrategy`), the
  `cards-<columnId>` droppable on the Card list and `QuickAdd` under it.
- `BoardCanvas.tsx`: `previewCards`, the four handlers, the Card collision rule
  (`closestCorners` over the Card and list droppables) and the `DragOverlay`; 012's `DndContext`,
  `useDndSensors()` and `useColumnDrag` are kept as they were.
- `QuickAdd.tsx` + `QuickAdd.test.tsx`, `NewTaskModal.tsx` + `NewTaskModal.test.tsx`,
  `AppHeader.tsx` (the button, the dialog state and `useHotkey('KeyN', …)`).
- `docs/tasks/014-screens/`: the four PNGs of AC-15.

No generated file changed; nothing under `web/src/api/gen` was touched.

### Decisions

1. **The ⋯ wrapper is a Mantine `Box` around the whole `Menu`.** Mantine's `Tooltip` clones its
   child and spreads the child's own props last, so an `onClick` on the `ActionIcon` inside the
   `Tooltip` replaces the menu's toggle handler and the menu never opens. The stop-propagation
   handlers therefore sit one level up: the portaled dropdown bubbles through the same React tree,
   so one wrapper stops `click`, `keydown` and `pointerdown` for the trigger *and* every item.
2. **The Card root is a `div` with `role="button"`.** A real `<button>` cannot hold the ⋯ button,
   so the file carries one `biome-ignore-all lint/a11y/useSemanticElements` with that reason;
   Part B spreads dnd-kit's sortable attributes, which carry the same role and `tabIndex`.
3. **The drag source keeps its slot.** The Card's own sortable `transform` is nulled while
   `isDragging`, so the dashed placeholder stays where the Card was and only the `DragOverlay`
   copy follows the pointer (brief 7.3).
4. **The overlay copy has its own id and data type** (`card-overlay-<id>`, `type: 'card-overlay'`),
   so it registers no second draggable under the live id and never becomes a drop target; it also
   renders no ⋯ menu.
5. **`Space` and `Enter` share `onKeyDown`.** dnd-kit's sensor listener and the `Enter` of `open`
   live on the same node, so the sensor listener is forwarded by hand — a plain prop would replace
   it and `Space` would never start a drag. `Card.test.tsx` "space picks the card up and escape
   drops it" proves the pickup and the cancel; a browser check found the bug before the test did.
6. `applyMove` runs in `onMutate` with `Date.now()`; `onSettled` invalidates the task, the Board,
   the Agenda and the Projects (A-14.3), which is also the refetch after a failed move.
7. `isEditableTarget` reads `isContentEditable`, the `contentEditable` property and the attribute,
   because jsdom implements only the latter two.
8. `NewTaskModal` is mounted only while it is open: a closed one would read the Projects and a
   Board on every route, which also slowed the suite.
9. `useIsDesktop` is the single desktop breakpoint; `Column.tsx` uses it for both the Column drag
   and the Cards' `dragDisabled`.
10. The quick-add input keeps its text on a blur that is not empty (the task file's decision) and
    ignores a second `Enter` while the first request is in flight.
11. The chip's text color comes from `DEADLINE_TEXT_COLOR` (inline) and its background from
    `data-state` in `Card.module.css`; the drag placeholder is dashed in `--mj-border-hover`, as
    frame `39-card-states` draws it.
12. **Touched `web/src/features/projects/ProjectModal.test.tsx`, outside this task's Files
    table.** 010's test `validates and shows server errors` types 61 characters into a Mantine
    form inside the whole app and needs ~4.1 s on its own against vitest's 5 s default, so the
    tests of this task tip it past the limit: in five full-suite runs on this machine it failed
    four times at 5 010–5 091 ms and passed once, and the same file alone passed 4/4. The fix is
    one argument, `}, 20000);`, on that `it` — no behaviour change, no config, no new dependency;
    `userEvent.setup({ delay: null })` was **not** added, because it would change how the 61
    keystrokes are batched and could hide a real regression. The file then passed five times in a
    row alone, and `go tool task verify` was run three times from the worktree root: all three
    green (29 files, 151 tests each).
13. Three test files beyond the Files table, all needed by 012's own tests and each a line or two:
    `BoardPage.test.tsx` reads the Card Title through `Card.module.css` (012's `.cardTitle` rule
    moved there), and `Column.test.tsx` / `ColumnDialogs.test.tsx` select the Column ⋯ with
    `getAllByRole('button', { name: 'Действия' })[0]`, because every Card now has a ⋯ of its own
    (`Column.test.tsx` also counts 8 of them instead of 4).

### Design frames

The three frames of this task were read through the read-only `microjira-design-reader` agent:

- `29-board-card-menu D light`: menu 220, items 32 high with 16 px dimmed icons, the sub-dropdown
  180 wide listing the Column names only with the own Column disabled, the divider, the red item.
  The implementation matches, except «Переместить в проект…» (022) and «В архив» (021), which the
  task keeps out of scope.
- `59-task-new D light`: modal 440 wide, title 16/24 600, the fields in the order
  «Название → Проект → Колонка» 12 px apart, footer right with 8 px between «Отмена» (default)
  and «Создать» (filled, disabled while empty), no placeholder on «Название».
- `39-card-states D light`: chip 18 high, radius 4, padding 0 6, `Calendar` 12, label 11/16/500;
  Card padding 8 10, radius 6, Title 13/20/500 clamped to 3 lines; ⋯ 22 with a 14 icon; completed
  opacity 0.6; the placeholder dashed and the copy with the 1 px primary border. Its two
  deviations (`D-1` the ⋯ drawn 32 px from the corner, `D-2` a 6 px meta gap) follow the brief
  (4 px and 8 px) as the reader recommends.

### Deviations from the task file

- **Files beyond the Files table**: the three test files of Decision 13 and the single timeout
  argument of Decision 12 in `ProjectModal.test.tsx`; nothing else outside the table changed.
- **Screenshots by a throwaway Playwright script** (`web/shot-014.mjs`,
  `web/check-014-drag.mjs`), as 012 did: both are removed and not committed, because a committed
  capture script is not in the Files table and would fail `lint:web`.
- `web/src/test/fixtures/board-home.json` sets `overdueCount: 1` for «Дом», the seed's one
  Overdue Task; step 10 does not name the field.
- `moveCard.test.ts` uses ASCII Card, Column and Project names: `*.test.ts` is inside the Cyrillic
  check (A-14.9, which exempts only `*.test.tsx`). `hotkeys.test.ts` writes the Russian layout key
  as the `\u0442` escape for the same reason; the SPA source itself has no Cyrillic.
- Hand-written lines: about 2 900 in 25 files, which follows the task's own Part table (15 + 13
  files); the Parts hold one commit each as the task asks.
- The slow 010 test and the one `SettingsPage.test.tsx` flake under load are recorded in Decision
  12 and in the follow-ups; `web/vitest.config.ts` (003's file, A-15) was deliberately left alone,
  so no repo-wide timeout changed.

### Acceptance criteria

| Criterion | Proof |
|---|---|
| AC-1 | `Card.test.tsx` `deadline chip states` |
| AC-2 | `Card.test.tsx` `meta row items` |
| AC-3 | `Card.test.tsx` `completed card` |
| AC-4 | `Card.test.tsx` `muted icon` |
| AC-5 | `Card.test.tsx` `opens the task` |
| AC-6 | `moveCard.test.ts` `applyMove` (9 cases), `neighborMove` (5), `dropTarget` (4) |
| AC-7 | `CardMenu.test.tsx` `move to another column` |
| AC-8 | `CardMenu.test.tsx` `up and down` |
| AC-9 | `CardMenu.test.tsx` `rollback on failed move` |
| AC-10 | `CardMenu.test.tsx` `delete with confirm` |
| AC-11 | `QuickAdd.test.tsx` `creates tasks and stays open`, `ignores empty title`, `escape closes` |
| AC-12 | `NewTaskModal.test.tsx` `defaults and create` |
| AC-13 | `NewTaskModal.test.tsx` `N shortcut`, `needs at least one project`; `hotkeys.test.ts` `ignores editable targets and modifiers`, `ignores dialogs unless they are allowed`, `does nothing while it is off` |
| AC-14 | `Card.test.tsx` `drag disabled on mobile` (and `drag enabled on desktop`) |
| AC-15 | the four PNGs below |

`go tool task verify` (gen:check, lint, test:go, test:web, build) passes; 151 web tests in 29
files. 012's `Column.test.tsx`, `ColumnDialogs.test.tsx` and `BoardPage.test.tsx` still pass.

### Screenshots

`docs/tasks/014-screens/`, 1440x900, desktop light, the reference now
(`page.clock.setFixedTime(1791964800000)`), a real login on `127.0.0.1:8099` with a temporary data
dir, and `page.route()` overrides for `listProjects` and the Дом Board of
`web/src/test/fixtures/board-home.json` (no `microjira seed` before 028):

- `21-board-home.desktop.light.png` — the Board with the full Cards of brief 7.7. The chips read
  «Вчера» / «Завтра» / «19 окт.» / «Сегодня, 18:00» / «12 окт.» in the live DOM at capture time.
- `29-board-card-menu.desktop.light.png` — the ⋯ menu of «Купить продукты на неделю» with the
  «Переместить» sub-menu open.
- `59-task-new.desktop.light.png` — the «Новая задача» dialog over the Board.
- `39-card-states-drag.desktop.light.png` — a drag in progress (keyboard drag of «Купить продукты
  на неделю» over «В работе»): the dashed placeholder in place and the primary-bordered copy. At
  the moment of capture the DOM held one `[data-dragging]` and one `[data-overlay]`, the
  placeholder computed `border-style: dashed` and the copy `border-color: rgb(34, 139, 230)`.

### Follow-ups

- 015 renders the Task modal from `?task=` and reads `state.taskModal`.
- 018 fills meta slot 4 (Spent time / Estimate); 020 ORs its filter flag into `dragDisabled` and
  reuses `useHotkey` for `/`; 021 adds «В архив» and 022 «Переместить в проект…» to the Card menu;
  030 builds the touch menu and the mobile header.
- 032 owns `go tool task screenshots`; the four PNGs here are hand-made for AC-15 and will be
  replaced by the e2e capture task.
- 010's `ProjectModal.test.tsx` test `validates and shows server errors` is slow and should be
  split: it types 61 characters through the whole app. This task only gave it a 20 s timeout;
  splitting it (or typing the long Title with a single `fireEvent.change`) belongs to a task that
  owns that file.
- `SettingsPage.test.tsx` `saves the address on blur` flaked once under load for the same reason;
  it was left untouched.
