# 012 — Board page and Column management (web)

## Context

P-3 puts all Column management on the **Board**: a header ⋯ menu per Column, a ghost «+ Колонка», and drag & drop of Column headers on desktop; P-6 asks for a confirm with counts when the Final flag change touches Tasks; P-19 defines the Board load error. Task 010 provides `web/src/features/board/BoardPage.tsx` (header title + `ProjectMenu` through `HeaderTitle` from `web/src/components/AppShell/HeaderTitle.tsx`, data from `useGetProject`), `computeMove` in `web/src/features/projects/reorder.ts`, the `@dnd-kit/*` packages, `useDndSensors()` / `KEYBOARD_CODES` in `web/src/lib/dnd.ts`, and the keys `common.actions` «Действия», `common.cancel` «Отмена», `common.delete` «Удалить». Task 011 provides `getBoard`, `createColumn`, `updateColumn`, `moveColumn`, `deleteColumn` (orval hooks `useGetBoard`, `useCreateColumn`, `useUpdateColumn`, `useMoveColumn`, `useDeleteColumn`, key `getGetBoardQueryKey`). This task builds the desktop Board canvas, the Column component with its menu and dialogs, the ghost column, Column drag & drop, the loading skeleton and the error state; Cards show only their Title. Later tasks: 014 replaces the Title-only Card with the full Card, adds quick add, the Card menu and Card drag & drop in the same `DndContext`; 020 adds the toolbar, search and «3 из 12» counts; 021 adds «Архивировать все» to the Column menu; 030 builds the mobile Board (Column tabs).

## Goal

The Owner sees a Project's Board with its Columns and can add, rename, reorder, delete and mark Columns as Final from the Board.

## Dependencies

- 011 is `done` (and through it 010, 009, 006, 003). Assumed facts:
  - The 011 operations behave as `docs/tasks/011-columns-backend.md` says: counts `taskCount` / `archivedCount` on every Column, 409 codes `name_taken`, `too_many_columns`, `last_column`, `column_not_empty`, `anchor_not_found`.
  - 010: `BoardPage` (`useGetProject`, 404 → `NotFoundPage`), `ProjectMenu`, `computeMove(ids, activeId, overId)` → `{ order, placement: 'start' | 'after', afterId? } | null`, `useDndSensors()` (PointerSensor distance 5; KeyboardSensor with `sortableKeyboardCoordinates` and `KEYBOARD_CODES` = `{ start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }`, D10); 006: `errorMessage(error)` in `web/src/api/errors.ts`, MSW `server` in `web/src/test/msw/server.ts`; 003: `HeaderTitle` / `PageTitle` (`web/src/components/AppShell/HeaderTitle.tsx`), `NotFoundPage`, `plural(n, forms)` (`web/src/i18n/plural.ts`), `t()` and `format(template, params)` (`web/src/i18n/t.ts`), `renderRoute` / `renderWithProviders` in `web/src/test/render.tsx` (D9: `ModalsProvider`, `<Notifications />` and a `QueryClient` with `retry: false` are already inside).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `BoardPage` on `getBoard`: header title + Project ⋯ from `board.project`; loading skeleton; load error state; 404 → not-found content.
- Board canvas (brief 7.1): Columns 300 px in one row, 12 px apart, horizontal native scroll, vertical scroll inside each Column.
- Column (brief 7.2): header with name, count, Final icon + Tooltip, ⋯ «Действия» menu; Title-only Cards; empty Column = header only.
- Column menu (brief 9.2 without «Архивировать все»): «Переименовать» inline (duplicate name → «Колонка с таким названием уже есть»), «Финальная колонка» with the 9.10 confirm, «Сдвинуть влево» / «Сдвинуть вправо», «Удалить» with the 9.11 dialog or at once when empty.
- Ghost column «+ Колонка», hidden at 20 Columns.
- The one Board `DndContext` in `BoardCanvas.tsx` (D10; 014 adds Cards to it, 030 reads it): Column header drag & drop on desktop (≥ 48em) with optimistic reorder and rollback; a failed Column move shows «Не удалось переместить задачу» (D4).

## Out of scope

- Full Card (meta row, Completed style, click, ⋯ menu), quick add «+ Добавить задачу», «Новая задача», Card drag & drop — 014.
- Toolbar, search, filter chips, «3 из 12» — 020.
- «Архивировать все» — 021.
- Mobile Column tabs and mobile Column header row — 030 (below 48em this task shows the same canvas without drag & drop).
- `Ctrl+Enter` / global `Esc` helpers — 031.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/i18n/ru.ts` | modify | strings below (all in Part A) |
| `web/src/features/board/board.module.css` | create | canvas, Column, Card, ghost column, skeleton layout |
| `web/src/features/board/Card.tsx` | create | Title-only Card (014 replaces it) |
| `web/src/features/board/Column.tsx` | create | Column shell, header, Card list (A); ⋯ menu, inline rename, `useSortable` (B) |
| `web/src/features/board/AddColumn.tsx` | create | ghost column |
| `web/src/features/board/BoardCanvas.tsx` | create | Columns and `AddColumn` (A); the Board `DndContext` (B) |
| `web/src/features/board/BoardPage.tsx` | modify | `useGetBoard`, header, skeleton, error, canvas |
| `web/src/features/board/useColumnMutations.ts` | create | `createColumn` (A); rename and moves, optimistic move (B); Final flag and delete (C) |
| `web/src/features/board/BoardPage.test.tsx` | create | page states, canvas, ghost column |
| `web/src/features/projects/ProjectMenu.test.tsx` | modify | (Part A) `getBoard` handlers in place of the `getProject`-based title and 404 |
| `web/src/features/projects/ProjectNavList.test.tsx` | modify | (Part A) a `getBoard` handler for the `/projects/<id>` navigation |
| `web/src/features/board/ColumnMenu.tsx` | create | ⋯ menu |
| `web/src/features/board/Column.test.tsx` | create | menu, rename, moves, rollback |
| `web/src/features/board/columnText.ts` | create | `finalChangeText`, `moveTasksText` |
| `web/src/features/board/columnText.test.tsx` | create | plural texts |
| `web/src/features/board/ColumnDialogs.tsx` | create | `confirmFinalChange`, `DeleteColumnModal` |
| `web/src/features/board/ColumnDialogs.test.tsx` | create | Final flag change and Column delete |

No generated files change (the hooks exist since 006).

## Contracts

### API

Used operations (all defined in 011; schemas `api/openapi.yaml#/components/schemas/Board`, `Column`, `Card`): `getBoard`; `createColumn` body `{ name }`; `updateColumn` body `{ name }` or `{ isFinal }`; `moveColumn` body `{ placement, afterColumnId? }` (answer: all Columns); `deleteColumn` with query `targetColumnId` only when the Column holds Tasks. After every Column mutation invalidate `getGetBoardQueryKey(projectId)` (A-14.3); after a Final flag change or a delete with Tasks also invalidate `getListProjectsQueryKey()` and `getGetAgendaQueryKey()` (Completed state changes Overdue counts and the Agenda; decision, record it). Errors: a failed `moveColumn` (menu or drag) → `notifications.show({ color: 'red', icon: <TriangleAlert size={16} />, message: t('board.moveFailed') })` «Не удалось переместить задачу» (D4, brief 7.5); `name_taken` on `createColumn` / `updateColumn { name }` → the input error «Колонка с таким названием уже есть» (D4, brief 7.2); every other error → `notifications.show({ color: 'red', message: errorMessage(error) })` (006, brief §12.2).

### UI

Route `/projects/:projectId` (P-19). Frames (brief §13): `21-board-home` (desktop variant: «Дом» with the ghost «+ Колонка»), `20-board-work` (Column layout and horizontal scroll), `25-board-loading`, `26-board-error`, `28-board-column-menu` (without «Архивировать все»), `30-board-column-delete`, `31-board-final-confirm`. Cards show only their Title here.

Strings (add all to `ru.ts` in Part A; reuse 010's `common.actions` «Действия», `common.cancel` «Отмена», `common.delete` «Удалить»):

| Key | String | Source |
|---|---|---|
| `board.loadError` | «Не удалось загрузить доску» | P-19, brief §12.2 |
| `common.retry` | «Повторить» | brief §12.2 |
| `board.moveFailed` | «Не удалось переместить задачу» | brief §12.2 (D4; 014 reuses it for Cards) |
| `board.column.finalTooltip` | «Задачи в этой колонке считаются выполненными» | P-3 |
| `board.column.rename` | «Переименовать» | P-3 |
| `board.column.final` | «Финальная колонка» | P-3 (menu item and dialog title) |
| `board.column.moveLeft` | «Сдвинуть влево» | P-3 |
| `board.column.moveRight` | «Сдвинуть вправо» | P-3 |
| `board.column.add` | «Колонка» | P-3 («+ Колонка» = `Plus` + text) |
| `board.column.namePlaceholder` | «Название» | brief §12.2 note (reused string) |
| `board.column.nameTaken` | «Колонка с таким названием уже есть» | brief §12.2 (D4) |
| `board.column.deleteTitle` | «Удалить колонку?» | brief §12.2 |
| `board.column.moveTasksTo` | [«Перенести {n} задачу в:», «Перенести {n} задачи в:», «Перенести {n} задач в:»] | P-3, brief §12.2 |
| `board.column.finalOn` | [«{n} задача станет выполненной», «{n} задачи станут выполненными», «{n} задач станут выполненными»] | P-6, brief §12.2 |
| `board.column.finalOff` | [«{n} задача перестанет быть выполненной», «{n} задачи перестанут быть выполненными», «{n} задач перестанут быть выполненными»] | P-6, brief §12.2 |
| `board.column.finalOffArchived` | [«, из них {n} вернётся из архива», «, из них {n} вернутся из архива», «, из них {n} вернутся из архива»] | P-6, brief §12.2 |
| `common.confirm` | «Подтвердить» | brief §12.2 |

The bracketed keys are 003 plural tuples (one, few, many). `columnText.ts` (no Cyrillic) reads them from the typed dictionary (`import { ru } from '../../i18n/ru'`) and builds a phrase as 003 prescribes: `format(plural(n, ru.board.column.finalOn), { n })`; no new i18n helper.

- `moveTasksText(n)` → `moveTasksTo` form for `n`.
- `finalChangeText(column)` with `total = taskCount + archivedCount`: `isFinal === false` → `finalOn` form for `total`; `isFinal === true` → `finalOff` form for `total`, plus `finalOffArchived` form for `archivedCount` when `archivedCount > 0`.

Layout (CSS Modules, A-14.10; numbers from brief 3.3 and 7.1–7.3):

- `BoardPage` main area: column flex, height `calc(100dvh - 48px)` (header 48); canvas `flex: 1; min-height: 0; overflow-x: auto; overflow-y: hidden; padding: 4px 16px 16px; display: flex; gap: 12px; align-items: flex-start`.
- Column: width 300, `flex: none`, background `var(--mj-column-bg)`, radius 8, no border, padding 0 6 6, `max-height: 100%`, column flex; Card list `overflow-y: auto`, Cards 6 px apart.
- Header 40 px, 6 px left padding: name (13/20 600, one line, ellipsis) · 6 px · count `taskCount` (12/18 dimmed, tabular figures) · 6 px · Final icon (Lucide `CircleCheck` 14, color `var(--mj-final)`, Mantine `Tooltip` «Задачи в этой колонке считаются выполненными») · flexible gap · ⋯ `ActionIcon` (28 px, Lucide `Ellipsis` 16, `aria-label` and Mantine `Tooltip` «Действия» = `common.actions`, D2; always visible).
- Title-only `Card`: background `var(--mj-card-bg)`, 1 px border `var(--mj-border)`, radius 6, padding 8 10, width 288, Title 13/20 500 clamped to 3 lines (`line-clamp: 3`). No click, no menu.
- Empty Column: header only, no text (brief 7.2).
- `AddColumn` 12 px after the last Column: 300×40, 1 px dashed `var(--mj-border)`, radius 8, transparent, `Plus` 14 + «Колонка» (13/20 500 dimmed), 12 px left padding, hover background `var(--mj-column-bg)`. Click → `TextInput` (placeholder «Название», `maxLength={40}`, autofocus). Enter with a trimmed non-empty value → `createColumn { name }`, then close; Enter with an empty value does nothing; Esc closes; blur closes only when empty. `name_taken` → input error «Колонка с таким названием уже есть», the input stays open with its text (brief 7.2); other errors → notification, the input stays with its text. Not rendered when the Board has 20 Columns.

States:

- Loading (`getBoard` pending, brief 7.5): `Skeleton` 120×20 in the header title slot (no Project ⋯); canvas with three Column shells, each a name `Skeleton` 96×12 and Card `Skeleton`s 288×56 radius 6: 3, 2 and 1; no count, no ⋯, no ghost column.
- Error other than 404: no title, no Project ⋯; centered Mantine `EmptyState` with Lucide `TriangleAlert` 24 dimmed, title «Не удалось загрузить доску», Button «Повторить» (variant default, size sm, Lucide `RotateCw` 16) → `refetch()`.
- 404: the 003 `NotFoundPage` content, no title (as in 010).
- Loaded: header = `PageTitle` with `board.project.name` + `ProjectMenu` (010); Columns in `board.columns` order with their Cards (`board.cards` grouped by `columnId`, array order kept).

Column menu (`ColumnMenu`, Mantine `Menu` width 220, `position="bottom-end"`, icons 16 dimmed; brief 9.2):

1. «Переименовать» (`Pencil`): the name becomes a `TextInput` size xs (`maxLength={40}`, autofocus, text selected). Enter or blur with a trimmed value equal to the stored name → leave edit mode without a request; Enter with an empty value does nothing; blur with an empty value and Esc leave edit mode and restore the name; otherwise `updateColumn { name }`: success leaves edit mode; `name_taken` → input error «Колонка с таким названием уже есть», stays in edit mode; other errors → notification, stays in edit mode (brief 7.2).
2. «Финальная колонка»: `Menu.CheckboxItem`, checked when `isFinal`. `taskCount + archivedCount === 0` → `updateColumn { isFinal: !isFinal }` at once (P-6). Otherwise `confirmFinalChange(column, onConfirm)` = `modals.openConfirmModal` size sm, title «Финальная колонка», body `finalChangeText(column)`, `labels: { cancel: «Отмена», confirm: «Подтвердить» }`, cancel button variant default, confirm filled; confirm → `updateColumn { isFinal: !isFinal }`. (Handler wired in Part C; in Part B the item renders with its checked state.)
3. `Menu.Divider`; «Сдвинуть влево» (`ArrowLeft`; disabled at index 0) → `moveColumn`: new index 0 → `{ placement: 'start' }`, else `{ placement: 'after', afterColumnId: columns[index - 2].id }`; «Сдвинуть вправо» (`ArrowRight`; disabled on the last Column) → `{ placement: 'after', afterColumnId: columns[index + 1].id }`. Success writes the returned Columns into the Board cache; failure → «Не удалось переместить задачу» and a Board refetch.
4. `Menu.Divider`; «Удалить» (`Trash`, `color="red"`; disabled when the Board has one Column): `taskCount + archivedCount === 0` → `deleteColumn` at once, no dialog (P-3); otherwise `DeleteColumnModal`. (Handler wired in Part C.)

`DeleteColumnModal` (brief 9.11, Mantine `Modal` size sm): title «Удалить колонку?»; text `moveTasksText(taskCount + archivedCount)`; `Select` (`aria-label` = the same text, `allowDeselect={false}`) of the other Columns in Board order, default the first other Column; footer «Отмена» (default), «Удалить» (filled red, `loading` while pending) → `deleteColumn` with `targetColumnId`; success closes.

Column drag & drop (A-14.8, D10, desktop only): `BoardCanvas` owns the one Board `DndContext` (`sensors={useDndSensors()}` from 010, `closestCenter`); `SortableContext` with ids `` `column-${id}` `` and `horizontalListSortingStrategy` (014 adds Cards with ids `` `card-${id}` `` to the same context; 030 builds the mobile tabs around it). In `Column`: `useSortable({ id: `column-${id}`, disabled: !isDesktop || renaming })` with `isDesktop = useMediaQuery('(min-width: 48em)')`; `setNodeRef` and `transform` on the Column root; `setActivatorNodeRef`, `listeners` and `attributes` on the header element (the whole header is the drag surface, no handle). Because the header is the activator node, Space or Enter typed in the rename input or pressed on the ⋯ button never starts a drag, and Column drag is off while the rename input is open (brief 7.2). `onDragEnd` → `computeMove(columnIds, active, over)` → `moveColumnOptimistic({ placement, afterColumnId: afterId })`.

`useColumnMutations(projectId: number)` returns `{ createColumn, renameColumn, setFinal, moveColumn, moveColumnOptimistic, deleteColumn }` (each added in the Part that uses it). `moveColumnOptimistic`: `onMutate` cancels and snapshots the Board query and writes the reordered `columns`; `onError` restores the snapshot and shows «Не удалось переместить задачу»; `onSuccess` writes the returned Columns; `onSettled` invalidates the Board (A-14.3). The other mutations are not optimistic.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Board page, canvas, ghost column | 1–10 | AC-2, AC-3, AC-4, AC-10 | 11 (≈ 500 lines) |
| B — Column menu, rename, moves, drag & drop | 11–16 | AC-5, AC-6, AC-8 | 5 (≈ 500 lines) |
| C — Final flag and Column delete | 17–22 | AC-1, AC-7, AC-9, AC-11 | 6 (≈ 450 lines) |

- After A: the Board shows Columns, Title-only Cards, the skeleton, the error state and the ghost column; Column headers have no ⋯ yet; verify is green.
- After B: the Column ⋯ menu renames and moves Columns, the header drags on desktop; «Финальная колонка» and «Удалить» render but do nothing yet; verify is green.
- After C: the Final flag change and Column delete work with their dialogs; verify is green.

## Steps

1. Add all strings of this task to `web/src/i18n/ru.ts`.
2. Create `web/src/features/board/board.module.css` with the classes `canvas`, `column`, `columnHeader`, `cardList`, `card`, `cardTitle`, `ghostColumn`, `skeletonColumn`.
3. Create `web/src/features/board/Card.tsx` (`export function Card({ card }: { card: CardModel })`, `CardModel` = the orval `Card` type).
4. Create `web/src/features/board/useColumnMutations.ts` with `createColumn`.
5. Create `web/src/features/board/Column.tsx` (props `column`, `columns`, `cards`): shell, header without ⋯, Card list.
6. Create `web/src/features/board/AddColumn.tsx` (props `projectId`, `columnCount`).
7. Create `web/src/features/board/BoardCanvas.tsx` (props `board: Board`) without drag & drop.
8. Rewrite `web/src/features/board/BoardPage.tsx` to `useGetBoard` with the states above.
9. Create `web/src/features/board/BoardPage.test.tsx` with `renderRoute` (D9) and MSW handlers for `getBoard` and `createColumn`; the «Дом» Board of brief 7.7 as the fixture inside the test file (A-14.9 forbids Cyrillic in other `.ts` files). Then update 010's tests, which the rewrite breaks (the title and the 404 now come from `getBoard`, never `getProject`): in `web/src/features/projects/ProjectMenu.test.tsx`, add `getBoard` handlers (a `Board` JSON whose `project` carries the name, `columns: []`, `cards: []`; a 404 `not_found` Problem for the unknown id) in place of the `getProject`-based title and 404; in `web/src/features/projects/ProjectNavList.test.tsx`, add a `getBoard` handler for the Board it navigates to.
10. Run Verify lines 1, 5 and 6, then line 7; take the screenshots of AC-10; commit Part A.
11. Add `renameColumn`, `moveColumn` and `moveColumnOptimistic` to `web/src/features/board/useColumnMutations.ts`.
12. Create `web/src/features/board/ColumnMenu.tsx` (props `column`, `columns`, `onRename`) with all items of brief 9.2 except «Архивировать все».
13. In `web/src/features/board/Column.tsx`, add the ⋯ menu, the inline rename and `useSortable` with `setActivatorNodeRef` on the header.
14. In `web/src/features/board/BoardCanvas.tsx`, add the `DndContext` and the `SortableContext`.
15. Create `web/src/features/board/Column.test.tsx` (MSW handlers for `getBoard`, `updateColumn`, `moveColumn`).
16. Run Verify line 2, then line 7; commit Part B.
17. Create `web/src/features/board/columnText.ts` and `web/src/features/board/columnText.test.tsx`.
18. Add `setFinal` and `deleteColumn` to `web/src/features/board/useColumnMutations.ts`.
19. Create `web/src/features/board/ColumnDialogs.tsx` with `confirmFinalChange` and `DeleteColumnModal`.
20. In `web/src/features/board/ColumnMenu.tsx`, wire «Финальная колонка» and «Удалить».
21. Create `web/src/features/board/ColumnDialogs.test.tsx` (MSW handlers for `getBoard`, `updateColumn`, `deleteColumn`).
22. Run Verify lines 3–4, then line 7; take the screenshots of AC-11; write the Report; commit Part C.

## Acceptance criteria

- AC-1: `finalChangeText` gives «1 задача станет выполненной», «2 задачи станут выполненными», «5 задач станут выполненными», «21 задача станет выполненной» for a non-Final Column, and «2 задачи перестанут быть выполненными, из них 1 вернётся из архива» / «5 задач перестанут быть выполненными» for a Final one; `moveTasksText` gives «Перенести 1 задачу в:», «Перенести 4 задачи в:», «Перенести 11 задач в:», «Перенести 22 задачи в:». Proof: `web/src/features/board/columnText.test.tsx` "final change texts", "move tasks texts".
- AC-2: the loaded «Дом» Board shows the title «Дом», Columns «Сделать», «В работе», «Готово» in order with counts 4, 1, 1, the Final icon only on «Готово» with its Tooltip text, and Card Titles in API order. Proof: `web/src/features/board/BoardPage.test.tsx` "renders columns and cards".
- AC-3: while `getBoard` is pending the page shows 3 Column shells and 6 Card skeletons; a 500 shows «Не удалось загрузить доску» and «Повторить» refetches and renders the Board; a 404 shows «Страница не найдена». Proof: `BoardPage.test.tsx` "loading skeleton", "error state and retry", "unknown project".
- AC-4: the ghost column posts `createColumn { name: "Идеи" }` on Enter, sends nothing for Enter on an empty input, closes on Esc without a request, shows «Колонка с таким названием уже есть» under the input on 409 `name_taken` and keeps it open, and is absent when the Board has 20 Columns. Proof: `BoardPage.test.tsx` "ghost column adds a column".
- AC-5: every Column header has a ⋯ button named «Действия»; the menu of the first Column has «Сдвинуть влево» disabled; the last has «Сдвинуть вправо» disabled; «Удалить» is disabled on a one-Column Board; «Финальная колонка» is checked on «Готово». Proof: `web/src/features/board/Column.test.tsx` "menu items and disabled states".
- AC-6: rename sends `{ name }` on Enter; typing «На проверке» (with its space) sends `{ name: "На проверке" }`; nothing is sent for an unchanged value or for Enter on an empty value; Esc restores the name; 409 `name_taken` shows «Колонка с таким названием уже есть» and keeps the input. Proof: `Column.test.tsx` "inline rename".
- AC-7: unchecking «Финальная колонка» on «Готово» (1 Task, 1 Archived) opens «Финальная колонка» with «2 задачи перестанут быть выполненными, из них 1 вернётся из архива»; «Подтвердить» sends `{ isFinal: false }`; on a Column without Tasks the PATCH goes at once. Proof: `web/src/features/board/ColumnDialogs.test.tsx` "final flag change".
- AC-8: «Сдвинуть вправо» on «Сделать» sends `{ placement: "after", afterColumnId: <В работе> }`; «Сдвинуть влево» on «В работе» sends `{ placement: "start" }`; a failed optimistic move (409) restores the Column order and shows «Не удалось переместить задачу». Proof: `Column.test.tsx` "move left and right", "rolls back a failed drag move".
- AC-9: «Удалить» on an empty Column sends DELETE at once; on «Сделать» (4 Tasks) it opens «Удалить колонку?» with «Перенести 4 задачи в:» and «В работе» preselected, and «Удалить» sends `targetColumnId` of «В работе». Proof: `ColumnDialogs.test.tsx` "delete column".
- AC-10 (visual, Part A): the Report contains desktop light screenshots matching frames `21-board-home` (Title-only Cards, no Column ⋯ yet), `25-board-loading` and `26-board-error`. Recipe (D15: no `seed` before 028; Tasks cannot be created before 013/014): run `go tool task dev`, create the Project «Дом» (teal) by hand, open its Board; for 21, Chrome DevTools → Network → right-click the `board` request → Override content, paste the «Дом» Board JSON of the `BoardPage.test.tsx` fixture (brief 7.7) with the real Project and Column ids, reload; for 25, Network throttling «Slow 4G»; for 26, Network → Block request URL `*/api/v1/projects/*/board`, reload and wait for the two retries.
- AC-11 (visual, Part C): the Report contains desktop light screenshots matching frames `28-board-column-menu` (without «Архивировать все»), `30-board-column-delete` and `31-board-final-confirm`, taken with the same `getBoard` override as AC-10 (its counts open both dialogs: «Сделать» 4 Tasks, «Готово» 1 Task + 1 Archived); close each dialog with «Отмена» so no request leaves.

## Verify

```
go tool task test:web:one FILE=src/features/board/BoardPage.test.tsx
go tool task test:web:one FILE=src/features/board/Column.test.tsx
go tool task test:web:one FILE=src/features/board/columnText.test.tsx
go tool task test:web:one FILE=src/features/board/ColumnDialogs.test.tsx
go tool task test:web:one FILE=src/features/projects/ProjectMenu.test.tsx
go tool task test:web:one FILE=src/features/projects/ProjectNavList.test.tsx
go tool task verify
```

After Part A: lines 1, 5 and 6, then 7. After Part B: line 2, then 7. After Part C: lines 3–4, then 7.

## Definition of Done

Global DoD in AGENTS.md, plus:

- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).
- Colors come from the `--mj-*` variables and the theme; no hard-coded hex values in `board.module.css`.
- The Board has exactly one `DndContext`, in `BoardCanvas.tsx`, with the 010 sensors (D10); every Column ⋯ has `aria-label` and `Tooltip` «Действия» (D2).

## Notes for the worker

- Work the Parts in order without asking (D1); each Part is one commit and ends with a green `go tool task verify`.
- Tests render through `renderRoute` of `web/src/test/render.tsx` (D9): `ModalsProvider`, `<Notifications />` and `retry: false` are already there, so a 500 shows the error state at once (the app's `createQueryClient()` retries it twice). Call `notifications.clean()` in `afterEach` of files that assert notifications.
- dnd-kit 6.3.1 `KeyboardSensor` default codes start a drag on Space and Enter and call `preventDefault`; `useDndSensors()` (010) passes `KEYBOARD_CODES` (D10) and the activator check ignores keys whose target is not the header, so the rename input and the ⋯ button keep Space and Enter. Never build a second sensor set here.
- Mantine 9.7.2: `Menu.CheckboxItem` and `EmptyState` exist; `modals.openConfirmModal` comes from `@mantine/modals` (provider from 003); `Select` returns a string value, so convert Column ids with `Number`.
- `plural(n, forms)` uses `Intl.PluralRules('ru')`: 1 and 21 → one, 2–4 and 22 → few, 5–20 and 11 → many.
- dnd-kit 6.3.1: ids must be unique in one `DndContext`; keep the `column-` prefix so 014 can add Cards. Pointer activation distance 5 keeps clicks on the header and the ⋯ button working. jsdom has zero-size rects, so test the order through `computeMove` (010) and the rollback through `moveColumnOptimistic`, not through simulated drags.
- `getBoard` already returns Columns by position and Cards in display order; never sort on the client.
- Do not use `c="red"`-style state colors; use `var(--mj-final)` etc. (brief 3.2).
- Do not add quick add, Card menus, Card drag & drop, search, «Архивировать все» or mobile tabs here.

## Report

Three commits on `task/012-board-web`: `614cd97` (A), `093f526` (B), `2924f8e` (C), plus this
report and the README status.

### What changed

Part A — the Board page, the canvas and the ghost column (11 files, AC-2, AC-3, AC-4, AC-10):

- `web/src/i18n/ru.ts`: the `board.*` block and `common.confirm` / `common.retry` of the task's
  string table, exactly the listed copy (`board.column.moveTasksTo`, `finalOn`, `finalOff`,
  `finalOffArchived` as 003 plural tuples).
- `web/src/features/board/board.module.css`: `page`, `canvas`, `column`, `columnHeader`,
  `columnName`, `columnNameInput`, `columnCount`, `finalIcon`, `headerSpacer`, `cardList`, `card`,
  `cardTitle`, `ghostColumn`, `ghostInput`, `skeletonColumn`, `skeletonHeader`; every color is a
  `--mj-*` or `--mantine-*` variable, no hex.
- `Card.tsx` (Title-only Card), `Column.tsx` (shell, header, Card list), `AddColumn.tsx` (ghost
  column), `BoardCanvas.tsx` (Columns + ghost column, `groupCards`), `BoardPage.tsx`
  (`useGetBoard`, header, skeleton, error, 404, canvas) and `useColumnMutations.ts`
  (`createColumn`, `isNameTaken`, `COLUMN_LIMIT`, `COLUMN_NAME_MAX_LENGTH`).
- `BoardPage.test.tsx` (page states, canvas, ghost column) and the two 010 test files, whose
  title and 404 now come from `getBoard` (`ProjectMenu.test.tsx`, `ProjectNavList.test.tsx`,
  a `serveBoard` helper).

Part B — the Column menu, rename and moves (5 files, AC-5, AC-6, AC-8):

- `ColumnMenu.tsx`: the ⋯ of brief 9.2 (`common.actions` aria-label and tooltip, D2), the moves
  wired, the Final flag and the delete rendered for Part C.
- `useColumnMutations.ts`: `renameColumn`, `moveColumn` (answer into the cache, failure →
  `board.moveFailed` and a refetch), `moveColumnOptimistic` (`onMutate` snapshot and reorder,
  `onError` rollback and the P-5 message, `onSuccess` the returned Columns, `onSettled`
  invalidation) and `applyColumnMove`.
- `Column.tsx`: the ⋯ menu, the inline rename (Enter, blur, Esc, `name_taken`) and `useSortable`
  with `setActivatorNodeRef` on the header, disabled below 48em and while renaming.
- `BoardCanvas.tsx`: the one Board `DndContext` (`useDndSensors()`, `closestCenter`) with
  `SortableContext` ids `` `column-${id}` `` and `horizontalListSortingStrategy`, `onDragEnd` →
  `computeMove` → `moveColumnOptimistic`.
- `Column.test.tsx`: `menu items and disabled states`, `inline rename`, `move left and right`,
  `rolls back a failed drag move`.

Part C — the Final flag and the Column delete (6 files, AC-1, AC-7, AC-9, AC-11):

- `columnText.ts` (`moveTasksText`, `finalChangeText`) and `columnText.test.tsx`
  (`final change texts`, `move tasks texts`).
- `useColumnMutations.ts`: `setFinal`, `deleteColumn`, `deleting`; a Final flag change and a
  delete also invalidate `getListProjectsQueryKey()` and `getGetAgendaQueryKey()`.
- `ColumnDialogs.tsx` (`confirmFinalChange`, `DeleteColumnModal`) and `ColumnMenu.tsx` wiring:
  a change or a delete that touches Tasks asks first, an empty Column acts at once.
- `ColumnDialogs.test.tsx`: `final flag change`, `delete column`.

No generated file changed; nothing was hand-edited in `web/src/api/gen`.

### Decisions

1. `useColumnMutations` returns more than the six functions of the task file: `deleting` (the
   pending flag of the delete) so the dialog's button can show `loading`, and `deleteColumn` takes
   an optional callbacks object (`onSuccess` closes the dialog). `setFinal` and `deleteColumn` keep
   the same `ColumnCallbacks` shape as create and rename.
2. The Column ⋯ menu is `<Menu returnFocus={false}>`. Without it Mantine returns the focus to the
   trigger when the dropdown closes, which blurs the autofocused rename input at once, so
   «Переименовать» was unusable (measured: the input was gone within the same tick).
3. `<Menu.CheckboxItem closeMenuOnClick>`: Mantine keeps checkbox items from closing the menu. The
   menu of brief 9.2 and frame 31 close on «Финальная колонка» like on every other item.
4. `DeleteColumnModal` takes `column`, `columns` and `onClose` and is mounted only while the delete
   runs, so its default target (the first other Column) is fresh on every opening.
5. A Final flag change and a delete invalidate the Board **and** `listProjects` + `agenda`: the
   Completed state changes the Overdue badges and the Agenda (the task's Contracts section asks for
   it; recorded here as the decision it asks for).
6. Each Column is a `<section aria-label={column.name}>`, which gives it the `region` role; the
   tests scope their queries per Column with it.
7. The Column rename keeps the text in a `TextInput size="xs"` inside the header (brief 7.2) and
   shows `board.column.nameTaken` through its `error` prop.
8. The skeleton of brief 7.5 is a module constant `SKELETON_COLUMNS` (3, 2 and 1 Cards) instead of
   `Array.from`, so no React key is an array index (biome `noArrayIndexKey`).
9. `columnText.ts` reads the plural tuples from the typed dictionary (`import { ru }`) and uses
   `format(plural(n, ...), { n })`, as 003 prescribes; no new i18n helper.
10. The error state uses `board.isError`, not `board.error !== undefined`: TanStack Query 5 sets
    `error` to `null` while the query is pending, so the first version rendered the error state
    instead of the skeleton.

### Deviations from the task file

- **Screenshots.** AC-10 and AC-11 ask for Chrome DevTools «Override content». The six PNGs were
  instead captured with throwaway Playwright scripts (`web/screenshot-012.mjs` for Part A,
  `web/screenshot-012c.mjs` for Part C, `web/shot-012-31.mjs` for the re-take below) that drive the
  production build — `go tool task build` → `bin/microjira.exe serve` on `127.0.0.1:8099` with a
  temporary `MICROJIRA_DATA_DIR`, one origin for SPA and API — and override the `board` answer with
  `page.route()` (frames 21, 28, 30, 31) or answer with a 500 (frames 25 and 26). All three scripts
  are removed and **not committed**; a committed capture script would fail `lint:web` and is not
  part of the task's Files table.
- The three Projects «Дом» (teal), «Работа» (blue), «Ремонт» (orange) were created by hand through
  the modal (D15: no `microjira seed` before 028). Their Overdue badges are missing in all six
  PNGs: the counts live in the override, not in the database, and the real `overdueCount` arrives
  with 013.
- Frames 21, 25 and 26 therefore also miss the toolbar, the search field and «Новая задача»
  (014/020). Frame 21 has no Column ⋯ — that is exactly what AC-10 asks for (it is a Part A
  capture).
- `28-board-column-menu` shows the Mantine Tooltip «Действия» above the ⋯ button: the capture
  hovers the button, the mockup does not draw a tooltip.
- `31-board-final-confirm` was first captured before the `closeMenuOnClick` decision (3) landed, so
  that PNG showed the Column menu open behind the confirm dialog, which frame 31 does not. It was
  re-taken from the production build that holds the fix (`web/shot-012-31.mjs`, one attempt) and now
  matches frame 31: the dialog alone over the dimmed Board.
- The review of this task asked for three test fixes, all in `Column.test.tsx` plus
  `BoardCanvas.tsx`: the rename cases assert the visible header text (`headerNames()` reads the name
  nodes of `board.module.css`, and the `getBoard` handler answers with the renamed Column); the drop
  of a Column drag is driven as one synthetic `DragEndEvent` through `useColumnDrag` — the handler
  `BoardCanvas` hands to `onDragEnd` — so `computeMove` and `moveColumnOptimistic` are proven to be
  composed there; and the `aria-describedby` node of the sortable activator is only required to be
  non-empty, because its wording is dnd-kit's English default and not copy of `ru.ts`.
- The dialog of `30-board-column-delete` sits at `5dvh` (Mantine's default) while the mockup draws
  it lower; the same difference exists in the 009 and 010 frames and comes from the shared `Modal`
  styling, which this task does not own.
- Frames 28, 30 and 31 show Title-only Cards: the meta row, the Completed style and the ⋯ of a
  Card are 014.
- Hand-written lines: about 2 030 including the tests, of which `BoardPage.test.tsx` (321) and
  `Column.test.tsx` (344) are the bulk. The implementation files stay inside the Part budget.
- A worker cannot start the `microjira-design-reader` agent (008, 009 and 010 hit the same limit);
  the comparison below is against `docs/design/screens/*.png` and the `docs/design/README.md` frame
  table, the readable side of R14.

### Acceptance criteria

| Criterion | Proof |
|---|---|
| AC-1 | `columnText.test.tsx` `final change texts` and `move tasks texts` |
| AC-2 | `BoardPage.test.tsx` `renders columns and cards` |
| AC-3 | `BoardPage.test.tsx` `loading skeleton` (a deferred `getBoard`), `error state and retry`, `unknown project` |
| AC-4 | `BoardPage.test.tsx` `ghost column adds a column`, `hides the ghost column at 20 columns` |
| AC-5 | `Column.test.tsx` `menu items and disabled states` |
| AC-6 | `Column.test.tsx` `inline rename` (the assertion reads the visible header text of the renamed Column, not the fixture's `aria-label`) |
| AC-7 | `ColumnDialogs.test.tsx` `final flag change` |
| AC-8 | `Column.test.tsx` `move left and right`, `sends the drop of a column drag` (one synthetic `DragEndEvent` through the handler of `onDragEnd`: the placement reaches the move request), `rolls back a failed drag move` (which also requires the Column header to be the `aria-roledescription="sortable"` activator of the Board `DndContext`) |
| AC-9 | `ColumnDialogs.test.tsx` `delete column` |
| AC-10 | the three desktop light PNGs below |
| AC-11 | the three desktop light PNGs below |

### Screenshots

Capture log: a fresh `MICROJIRA_DATA_DIR` served `/login`; the three Projects were created through
the modal, and the `board` answer was overridden with the «Дом» fixture of `BoardPage.test.tsx`
(brief 7.7) on the real Project and Column ids.

| Frame | File | Compared with the frame |
|---|---|---|
| `21-board-home` D/L | `docs/tasks/012-screens/21-board-home.desktop.light.png` | header «Дом» + ⋯, the three Columns 300 px with 12 px between them, counts 4, 1, 1, the green Final icon on «Готово», the four + one + one Title-only Cards in API order and the dashed ghost column at the right edge. The toolbar, the search field, «Новая задача» and the sidebar badges are absent on purpose (014, 020, 013) |
| `25-board-loading` D/L | `docs/tasks/012-screens/25-board-loading.desktop.light.png` | the 120×20 title Skeleton, three Column shells with a 96×12 name Skeleton and 288×56 Card Skeletons in 3/2/1, no count, no ⋯, no ghost column (brief 7.5) |
| `26-board-error` D/L | `docs/tasks/012-screens/26-board-error.desktop.light.png` | no title, no Project ⋯; the centered `EmptyState` with triangle-alert 24 dimmed, «Не удалось загрузить доску» and the default «Повторить» with rotate-cw (P-19) |
| `28-board-column-menu` D/L | `docs/tasks/012-screens/28-board-column-menu.desktop.light.png` | the ⋯ menu of «Готово», 220 px wide, `bottom-end`: «Переименовать» (pencil), «Финальная колонка» with its check, divider, «Сдвинуть влево», the disabled «Сдвинуть вправо», divider, the red «Удалить». No «Архивировать все» (021) |
| `30-board-column-delete` D/L | `docs/tasks/012-screens/30-board-column-delete.desktop.light.png` | `Modal` sm «Удалить колонку?», «Перенести 4 задачи в:» and the Select with «В работе» preselected, footer «Отмена» then the red «Удалить» |
| `31-board-final-confirm` D/L | `docs/tasks/012-screens/31-board-final-confirm.desktop.light.png` | `Modal` sm «Финальная колонка», «2 задачи перестанут быть выполненными, из них 1 вернётся из архива», footer «Отмена» then the filled «Подтвердить» |

### Verification

`go tool task verify` (gen:check, lint, test, build) passes on `b1cc139` — exit 0,
`Test Files 23 passed (23), Tests 109 passed (109)`, the build stamped `main.version=b1cc139` — and on
the review-fix commit that follows it — exit 0, `Test Files 23 passed (23), Tests 110 passed (110)`
(the new drop test is the 110th), the build stamped with that commit id — plus the single-file lines
`go tool task test:web:one FILE=src/features/board/Column.test.tsx` (5 tests),
`... FILE=src/features/board/columnText.test.tsx` and `... FILE=src/features/board/ColumnDialogs.test.tsx`.
As a check that the new drop test is not vacuous, removing the `moveColumnOptimistic` call from
`useColumnDrag` makes `sends the drop of a column drag` fail. No Go file changed, so
`go test ./...` is unaffected.

### Follow-ups

- The instructions of the Board `DndContext` are dnd-kit's English default; a Russian
  `accessibility.screenReaderInstructions` is copy and would belong to `ru.ts`, so it is left out.
- The `name_taken` string of a Column is `board.column.nameTaken`; `errors.name_taken` stays the
  fallback for anything else (006).
- A failed `createColumn` other than `name_taken` (`too_many_columns`) and a failed delete
  (`column_not_empty`, `last_column`) show the generic `errors.*` notification. The menu already
  prevents both cases, so no dialog-specific copy was added.
- 014 adds the Cards to the same `DndContext` (`card-${id}`) and replaces `Card.tsx`; 021 adds
  «Архивировать все» to `ColumnMenu`; 030 builds the mobile tabs around `Column` and reads
  `isDesktop` the same way.
