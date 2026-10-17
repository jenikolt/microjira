# 015 — Task modal

## Context

P-15 opens a Task in a modal over the current page, with `?task=<id>` in the URL, autosave and version conflicts. 014 already writes the param (`useOpenTask` in `web/src/features/task/useOpenTask.ts`, a push with `state: { taskModal: true }`), provides `openDeleteTaskConfirm`, `DEADLINE_TEXT_COLOR` (`web/src/features/board/DeadlineChip.tsx`) and `useIsDesktop`; 013 provides `getTask`, `updateTask` (A-7 version rule), `moveTask`, `deleteTask`; 004 provides `formatDeadline`, `deadlineState`, `todayLocal`; 009 the Owner time zone. This task builds the modal shell, the `/tasks/:taskId` resolver, the Title, a temporary Description `Textarea`, the right-pane properties («Колонка», «Срок», «Не напоминать»), the dates and the autosave engine. Later tasks plug into it: 016 replaces the `Textarea` with the editor, 017 adds «Вложения», 018 adds «Время» (it calls this task's `save`), 021 the Archived read-only mode and «В архив», 022 «Переместить в проект…».

## Goal

A Card click opens a Task modal whose fields autosave, survive refetches and report version conflicts.

## Dependencies

- 014 is `done` (and through it 013, 012, 004, 009, 006, 003). Assumed facts:
  - `useOpenTask()` pushes `?task=<id>` with `state: { taskModal: true }`; `openDeleteTaskConfirm(counts, onConfirm)`; `DEADLINE_TEXT_COLOR: Record<DeadlineState, string>`; `useIsDesktop()`; ru.ts keys `common.actions` «Действия» (010, D2), `common.delete`, `common.cancel`, `task.column`, `task.mute`, `board.moveFailed` «Не удалось переместить задачу» (014, D4); 004's `dates.today` «Сегодня» and `dates.tomorrow` «Завтра».
  - 003's `router.tsx` has a placeholder route `/tasks/:taskId`; 003's `web/src/components/AppShell/AppLayout.tsx` is the layout route element of every signed-in page and renders inside 008's `RequireSession` and 009's `OwnerTimeZoneProvider` (`useOwnerTimeZone()`).
  - 003's `web/src/test/render.tsx` (`renderWithProviders`, `renderRoute`, D9) and `mockMatchMedia`; 004's `web/src/lib/dates.test.tsx`.
  - A-14.1: QueryClient with `refetchOnWindowFocus: true`; the 006 fetcher throws `ApiError` with `status`, `code`, `currentVersion`; on 401 it redirects to `/login?next=…` (008).
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- `TaskModalHost` (reads `?task=` on every page), `TaskModal` desktop (960 px, two panes) and mobile (full screen, one column), browser Back closes it.
- `/tasks/:taskId` resolver page.
- Header: breadcrumb «Проект / Колонка», autosave indicator with «Повторить», ⋯ menu with «Удалить», close button.
- Title inline edit; temporary Description `Textarea`; «Колонка», «Срок» popover, «Не напоминать»; «Создана», «Выполнена».
- `useTaskAutosave`: queue, merge, status, version conflict banner, retry, `runExclusive`.
- Not-found notification.

## Out of scope

- Rich Description editor and the sessionStorage draft — 016.
- «Вложения» panel — 017; «Время» block — 018.
- Archived read-only mode, banner, «В архив» — 021; «Переместить в проект…» — 022.
- `Ctrl+Enter` and app-wide `Esc` rules — 031.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/task/useTaskAutosave.ts` | create | save engine |
| `web/src/features/task/useTaskAutosave.test.tsx` | create | engine tests |
| `web/src/features/task/TaskModalHost.tsx` | create | `?task=` → fetch → modal or notification |
| `web/src/features/task/TaskModal.tsx` | create | layout, header, panes, ⋯ menu, conflict banner, dates |
| `web/src/features/task/TitleField.tsx` | create | inline Title edit |
| `web/src/features/task/DescriptionField.tsx` | create | temporary `Textarea` (016 replaces it) |
| `web/src/features/task/TaskProperties.tsx` | create | «Колонка», «Срок», «Не напоминать» |
| `web/src/features/task/deadlinePresets.ts` | create | pure preset dates |
| `web/src/features/task/deadlinePresets.test.ts` | create | preset tests |
| `web/src/features/task/TaskRedirectPage.tsx` | create | `/tasks/:taskId` |
| `web/src/router.tsx` | modify | route `/tasks/:taskId` → `TaskRedirectPage` |
| `web/src/components/AppShell/AppLayout.tsx` (003) | modify | render `<TaskModalHost />` once next to the `<Outlet />` (inside 008's `RequireSession` and 009's `OwnerTimeZoneProvider`) |
| `web/src/lib/dates.ts` | modify | add `formatMomentDate`, `capitalizeFirst`, `calendarLabelFormats` |
| `web/src/lib/dates.test.tsx` | modify | their cases |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/task/TaskModal.test.tsx` | create | integration tests |

No generated files change.

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Task`, `TaskPatch`, `MoveTaskRequest`, `Problem`.

- `getTask` — `GET /api/v1/tasks/{taskId}` (P-15). 200 `Task` (Archived included). 404 `not_found` → red notification (`TriangleAlert` 16, brief 8.1) «Задача не найдена», the modal does not open, `task` leaves the URL (replace). 401 → 006 fetcher. 500 or network → notification with the 006 message, `task` leaves the URL.
- `updateTask` — `PATCH /api/v1/tasks/{taskId}` (P-4, P-7, P-15). Body = merged fields + `version` (the newest `version` in the `getTask` cache when the request starts). Rules of A-7: only `title` / `description` with an old `version` give 409 `version_conflict` with `currentVersion`; `deadlineDate: null` also clears the time; `deadlineTime` without a date gives 400 `invalid_format`. 200 `Task`. Errors: 400 (`errors.title` `required` / `too_long` / `invalid_format`), 404, 409 `version_conflict`, 409 `task_archived`, 401, 500.
- `moveTask` — `POST /api/v1/tasks/{taskId}/move` with `{columnId, placement: 'end'}` from «Колонка» (P-5, P-6). 200 `Task`. Errors 400, 404, 409 `anchor_not_found`, 409 `task_archived`, 500, network → `notifications.show({ color: 'red', icon: <TriangleAlert size={16} />, message: t('board.moveFailed') })` = «Не удалось переместить задачу» (014's key, D4, brief 7.5); the Select shows the server value again.
- `deleteTask` — `DELETE /api/v1/tasks/{taskId}` (P-4). 204 → close the modal. Errors → notification.
- After every successful write: `setQueryData(getGetTaskQueryKey(id), task)` with the response (not for delete), invalidate `getGetBoardQueryKey(task.projectId)`, `getGetAgendaQueryKey()`, `getListProjectsQueryKey()` (A-14.3); delete also `removeQueries` for the Task key.

### UI

Routes: any page + `?task=<id>`; `/tasks/:taskId` (P-19). Frames (brief §13): `50-task-modal` (header, Title, properties, dates; Description and blocks come later), `52-task-deadline-picker`, `54-task-conflict`, `57-task-delete`; mobile variants of `50-task-modal`.

Strings (add to `web/src/i18n/ru.ts`; reuse existing keys with the same text and meaning; the presets «Сегодня» / «Завтра» reuse 004's `dates.today` / `dates.tomorrow`):

| Key | String | Source |
|---|---|---|
| `task.notFound` | «Задача не найдена» | P-15 |
| `task.saving` / `task.saved` / `task.notSaved` | «Сохранение…» / «Сохранено» / «Не сохранено» | P-15 |
| `common.retry` | «Повторить» | 012's key (reuse) |
| `task.conflict` | «Задача изменена в другом окне» | P-15 |
| `task.loadLatest` / `task.overwrite` | «Загрузить новую версию» / «Перезаписать» | P-15 |
| `task.deadline` | «Срок» | P-15, P-20 |
| `task.noDeadline` | «Без срока» | P-12 (brief 8.1 decision) |
| `task.createdAt` / `task.completedAt` | «Создана» / «Выполнена» | P-15, P-20 |
| `task.descriptionPlaceholder` | «Описание» | brief 12.2 reuse |
| `deadline.nextMonday` / `deadline.inWeek` / `deadline.clear` | «Понедельник» / «Через неделю» / «Убрать» | P-7 |
| `deadline.withTime` | «Указать время» | P-7 |
| `common.close` | «Закрыть» | 003's key (reuse) |

**useTaskAutosave**(`task: Task`) returns `{ status, conflict, reloadCount, save, retry, reloadLatest, overwrite, runExclusive, isFieldPending }`; export `type TaskAutosave = ReturnType<typeof useTaskAutosave>` (016, 017, 018 type their props with it):

- `TaskFieldsPatch = Omit<TaskPatch, 'version'>`. `save(patch, opts?: { baseVersion?: number }): Promise<void>` merges `patch` into the pending patch (later keys win). One request at a time: when nothing is in flight, send the pending patch with `version` from the cache; when an answer arrives and more is pending, send that next. When `opts.baseVersion` is given, the request that carries this patch sends that `version` instead of the cache value (016 restores a sessionStorage draft this way, so a stale draft gets a normal conflict).
- Optimistic: `muted`, `deadlineDate`, `deadlineTime` and `estimateMinutes` are merged into the Task cache at once (`deadlineDate: null` also sets `deadlineTime: null`); a failed request invalidates the Task query. `title` and `description` are never written to the cache before the answer (fields keep drafts).
- Requests call the generated `updateTask(taskId, body)` function and write results through `queryClient`, so a save that started before close still lands; React state updates are skipped after unmount.
- `status`: `'saved'` at start and when the queue drains; `'saving'` while a request or `runExclusive` runs; `'error'` after a failure.
- 409 `version_conflict`: `conflict = true`, `status = 'error'`, keep the failed patch plus everything pending as `conflictPatch` with `currentVersion` from the Problem; send nothing until it is resolved.
- `overwrite()`: resend `conflictPatch` with `version = currentVersion`; clear `conflict` (a new 409 sets it again).
- `reloadLatest()`: drop `conflictPatch`, refetch the Task, `reloadCount += 1`, `conflict = false`, `status = 'saved'`.
- Other errors (400, 404, 409 `task_archived`, 500, network): notification with the 006 message, `status = 'error'`, keep the failed patch; `retry()` resends it merged with anything pending, with the newest `version`.
- `runExclusive<T>(fn: () => Promise<T>): Promise<T>`: waits until nothing is in flight or pending, runs `fn` while new saves wait, then resumes the queue. Errors reject the promise (callers notify); `status` returns to `'saved'`. «Колонка» moves use it so that a move never races a save (017 uses it for `deleteAttachment`).
- `isFieldPending(field)`: true while `field` is in the pending, in-flight or conflict patch.

**Draft rule** (P-15 "refetch on window focus must not replace text the Owner is editing"), used by `TitleField` and `DescriptionField`: the field keeps a local draft; it copies the server value into the draft only when the field does not have focus, `isFieldPending(field)` is false and `conflict` is false; it always copies when `reloadCount` changes.

**TaskModalHost** (rendered once inside the signed-in layout): `taskId` = `?task=` parsed as a positive safe integer, else invalid (notification «Задача не найдена» + remove the param). `useGetTask(taskId)` enabled only for a valid id; nothing renders while it loads; on 404 / errors as in API. On data: `<TaskModal task={data} onClose={closeTask} />`. `closeTask()`: `location.state?.taskModal === true` → `navigate(-1)`; else remove `task` with `replace: true` (keep other params).

**TaskModal** (brief 8.1, 8.3), Mantine components only (A-14.10: no CSS Module here):

- `Modal` `opened`, `onClose={closeTask}`, `size={theme.other.taskModalWidth}` (960), `withCloseButton={false}`, `padding={0}`, `radius="md"`, `yOffset={48}`, `fullScreen={!useIsDesktop()}` (no radius when full screen), `aria-label` = the Title. The overlay click closes it. Esc: `closeOnEscape={!fieldEditing}`, where `fieldEditing` is TaskModal state set through the `onEditingChange` prop of `TitleField` (true while the Title input is open) and of `DescriptionField` (true while it has focus). Mantine 9.7.2 handles Esc in a window `keydown` listener in the capture phase, which runs before any React handler, so neither `stopPropagation` nor `data-mantine-stop-propagation` can be relied on; `closeOnEscape` is the rule (P-19: `Esc` in an input does not close the dialog). 031 later turns `closeOnEscape` off entirely and owns the app-wide Esc rule.
- Header, 48 px, 1 px bottom border `var(--mj-border)`, padding 0 8 0 16, items centered: `Breadcrumbs` (separator «/») with `task.projectName` and `task.columnName`, 12/18 dimmed, one line with ellipsis; flexible gap; indicator 12/18 dimmed with `aria-live="polite"`: «Сохранение…» / «Сохранено» / «Не сохранено» (color `var(--mantine-color-error)`) followed, while `status === 'error'` and not `conflict`, by Button «Повторить» (compact-xs, subtle) → `retry()`; ⋯ `ActionIcon` (`Ellipsis` 16, `aria-label={t('common.actions')}` «Действия», wrapped in a `Tooltip` with the same text; D2, brief 12.2) with `Menu` width 220, position bottom-end: «Удалить» (`Trash`, red) → `openDeleteTaskConfirm({ timeEntryCount, attachmentCount }, …)` → `deleteTask` → close; close `ActionIcon` (`X` 16, aria-label «Закрыть»).
- Body desktop: flex row, height up to `calc(100dvh - 96px)`; left pane 640 px (`flex: 1`), padding 16 24 24, own vertical scroll: conflict `Alert` (when `conflict`), `TitleField`, 12 px, `DescriptionField`. Right pane `theme.other.taskModalSidebarWidth` (320), background `var(--mj-sidebar-bg)`, 1 px left border, padding 16, blocks 20 px apart, own scroll: `TaskProperties`, a comment slot for 018 «Время», a comment slot for 017 «Вложения», dates.
- Body mobile: one column, padding 16, order: Title; `TaskProperties`; Description; slot «Время»; slot «Вложения»; dates (brief 8.3).
- Conflict `Alert` (brief 8.1): variant light, color orange, icon `TriangleAlert` 16, text «Задача изменена в другом окне», Buttons «Загрузить новую версию» (compact-sm, filled) → `reloadLatest()` and «Перезаписать» (compact-sm, default) → `overwrite()`.
- Dates: rows «Создана» + `formatMomentDate(task.createdAt, tz, now)`; «Выполнена» + `formatMomentDate(task.completedAt, …)` only when `completedAt !== null`; label 12/18 dimmed, value 12/18.

**TitleField**: shows the Title (20/28 600, wraps) as an element with `role="button"` and `tabIndex={0}`; click or Enter turns it into `TextInput variant="unstyled"` (20/28 600, focus ring only, `maxLength={200}`, autofocus). Enter or blur: `t = draft.trim()`; empty or equal to `task.title` → back to text without a save; else `save({ title: t })`. Esc: restore and leave edit mode; the modal stays open because TaskModal passes `closeOnEscape={false}` while the input is open (props `{ task, autosave, onEditingChange(editing: boolean) }`; `onEditingChange(true)` when the input opens, `false` when it closes). The input also carries `data-mantine-stop-propagation="true"`.

**DescriptionField** (temporary): `Textarea` autosize `minRows={6}`, placeholder «Описание», `maxLength={100000}`, draft rule; `useDebouncedCallback(() => save({ description: draft }), { delay: 1000, flushOnUnmount: true })` after each change; blur calls `flush()` (P-15). `onFocus` → `onEditingChange(true)`, `onBlur` → `onEditingChange(false)`; the `Textarea` also carries `data-mantine-stop-propagation="true"`. Export props `{ task, autosave, onEditingChange }` so 016 can swap the component with the same props.

**TaskProperties** (rows 36 px: label 12/18 dimmed, width 104, + control):

- «Колонка»: `Select` with the Columns of `useGetBoard(task.projectId)` (`value` = id string, label = name), `allowDeselect={false}`, disabled while loading; change → `runExclusive(() => moveTask(task.id, { columnId, placement: 'end' }))` + API cache rule.
- «Срок»: `Popover` (position bottom-end, brief 8.2; padding 12, `trapFocus`) with target `Button` (variant default, `fullWidth`, `justify="flex-start"`, leftSection `Calendar` 16): text `formatDeadline(...)` or «Без срока», color `DEADLINE_TEXT_COLOR[deadlineState(task, tz, now)]`. Dropdown: `DatePicker` (`value = task.deadlineDate`, `presets = deadlinePresets(tz, now)`, `{...calendarLabelFormats}`: «Октябрь 2026», «Пн Вт Ср Чт Пт Сб Вс», brief 8.2, P-20), change → `save({ deadlineDate: value })`; under it `Switch` «Указать время» (checked = local `timeOn`, initial `deadlineTime !== null`; disabled while `deadlineDate === null`; off → `save({ deadlineTime: null })`; on → only enables the input) and `TimeInput` (value `deadlineTime ?? ''`, disabled while off; a change to a value matching `^([01]\d|2[0-3]):[0-5]\d$` → `save({ deadlineTime: value })`). No OK button (brief 8.2).
- «Не напоминать»: `Switch` at the right end, `checked = task.muted`, change → `save({ muted })`.

**deadlinePresets**(`tz`, `now`) → `DatePickerPreset<'default'>[]`, `today = todayLocal(tz, now)`: «Сегодня» today; «Завтра» today + 1; «Понедельник» the first Monday after today (today Monday → today + 7); «Через неделю» today + 7; «Убрать» `null`.

**formatMomentDate**(`ms`, `tz`, `now`) in `lib/dates.ts` = `formatDeadline(<local date of ms in tz>, null, tz, now)`.

**capitalizeFirst**(`s: string`): string in `lib/dates.ts` = the first character upper-cased (`'октябрь 2026'` → `'Октябрь 2026'`, `'пн'` → `'Пн'`, `''` → `''`).

**calendarLabelFormats** in `lib/dates.ts`: `export const calendarLabelFormats = { monthLabelFormat: (d: string) => capitalizeFirst(dayjs(d).locale('ru').format('MMMM YYYY')), weekdayFormat: (d: string) => capitalizeFirst(dayjs(d).locale('ru').format('dd')) }` (brief 8.2, P-20). The «Срок» `DatePicker` spreads it; 018's `DatePickerInput`s spread `calendarLabelFormats` too.

**TaskRedirectPage** (`/tasks/:taskId`): valid id → `getTask` → `navigate('/projects/<projectId>?task=<id>', { replace: true })`; 404 or invalid id → red notification «Задача не найдена» + `navigate('/', { replace: true })`; other errors → notification with the 006 message + `/`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — shell, autosave, Title, Description | 1–9 | AC-1–AC-10 | 13 (`ru.ts`, `dates.ts`, `dates.test.tsx`, `useTaskAutosave.ts` + test, `TitleField.tsx`, `DescriptionField.tsx`, `TaskModal.tsx`, `TaskModalHost.tsx`, `AppLayout.tsx`, `TaskRedirectPage.tsx`, `router.tsx`, `TaskModal.test.tsx`) |
| B — properties | 10–14 | AC-11–AC-15 | 7 (`dates.ts`, `dates.test.tsx`, `deadlinePresets.ts` + test, `TaskProperties.tsx`, `TaskModal.tsx`, `TaskModal.test.tsx`) |

- After A: a Card click opens the modal with header, ⋯ «Удалить», Title, temporary Description, dates and autosave; `/tasks/:taskId` resolves; the properties slot is an empty comment; `go tool task verify` is green.
- After B: «Колонка», «Срок» and «Не напоминать» work; screenshots taken; `go tool task verify` is green.

## Steps

1. Add every new string of Contracts → UI to `web/src/i18n/ru.ts` (`common.retry`, `common.close` exist; Part B adds no key).
2. Add `formatMomentDate` to `web/src/lib/dates.ts` and its cases to `web/src/lib/dates.test.tsx`.
3. Create `web/src/features/task/useTaskAutosave.ts` and `useTaskAutosave.test.tsx` (MSW).
4. Create `TitleField.tsx` and `DescriptionField.tsx` (both with `onEditingChange`).
5. Create `TaskModal.tsx` with the layout, header (breadcrumb, indicator, ⋯ «Действия» with «Удалить», close), `closeOnEscape={!fieldEditing}`, conflict `Alert`, dates, a comment slot for `TaskProperties` (Part B) and the comment slots for 018 «Время» and 017 «Вложения».
6. Create `TaskModalHost.tsx`; render it once next to the `<Outlet />` in `web/src/components/AppShell/AppLayout.tsx`.
7. Create `TaskRedirectPage.tsx`; point `/tasks/:taskId` at it in `web/src/router.tsx`.
8. Create `TaskModal.test.tsx` with the Part A tests named in AC-1–AC-6 and AC-8–AC-10, through 003's `renderRoute` (`web/src/test/render.tsx`, D9; no per-test providers; `mockMatchMedia((q) => q === '(min-width: 48em)')` for the desktop layout). MSW handlers for `getTask`, `updateTask`, `deleteTask`, `getBoard`; 014's `web/src/test/fixtures/board-home.json` for the Board; Task 105 «Починить кран на кухне» built from Card 105 + `projectName` «Дом», `columnName` «В работе», `description` = seed Description B, `createdAt` `1791100800000`; `vi.setSystemTime(1791964800000)`; Owner time zone Europe/Moscow.
9. Run the Part A Verify lines and `go tool task verify`; commit Part A.
10. Add `capitalizeFirst` and `calendarLabelFormats` to `web/src/lib/dates.ts` and their cases to `web/src/lib/dates.test.tsx`.
11. Create `web/src/features/task/deadlinePresets.ts` and `deadlinePresets.test.ts`.
12. Create `web/src/features/task/TaskProperties.tsx`.
13. Render `TaskProperties` in `TaskModal.tsx` (desktop: top of the right pane; mobile: after the Title); add the Part B tests of AC-11, AC-13 and AC-14 to `TaskModal.test.tsx` (MSW `moveTask`).
14. Run the Part B Verify lines and `go tool task verify`; take the AC-15 screenshots; write the Report.

## Acceptance criteria

Part A:

- AC-1: `/projects/1?task=105` shows a dialog with «Дом / В работе», the Title, «Сохранено», «Создана» «4 окт.»; `?task=999` (404) and `?task=abc` show «Задача не найдена», no dialog, and the URL loses `task`. Proof: `web/src/features/task/TaskModal.test.tsx` "opens from the task param", "not found".
- AC-2: after `useOpenTask` opened it, history Back removes `task` and the dialog; the close button does the same. Proof: `TaskModal.test.tsx` "back closes the modal".
- AC-3: editing the Title and pressing Enter sends `{ title: 'Новый', version: 1 }` with «Сохранение…» then «Сохранено»; spaces only send nothing; Esc in the Title input restores the Title and keeps the dialog open; a second Esc (input closed) closes it. Proof: `TaskModal.test.tsx` "title edit".
- AC-4: a 409 `version_conflict` (`currentVersion` 2) shows «Задача изменена в другом окне» and «Не сохранено» without «Повторить»; «Перезаписать» resends with `version: 2`; «Загрузить новую версию» refetches and shows the server Title. Proof: `TaskModal.test.tsx` "version conflict".
- AC-5: a refetch that returns another Title does not change a focused Title input with typed text; after blur without changes the new server Title shows. Proof: `TaskModal.test.tsx` "refetch keeps the focused draft".
- AC-6: a 500 on save shows «Не сохранено» + «Повторить»; «Повторить» resends the same fields. Proof: `TaskModal.test.tsx` "retry after error".
- AC-7: two saves while one request is in flight are merged into one next request; `runExclusive` starts only after the queue drains; `save(patch, { baseVersion: 1 })` sends `version: 1` although the cache holds 2. Proof: `web/src/features/task/useTaskAutosave.test.tsx` "merges queued patches", "runExclusive waits for the queue", "baseVersion override".
- AC-8: typing in «Описание» sends one PATCH with `description` 1 s after the last keystroke, and closing the dialog before that sends it at once; Esc while «Описание» has focus keeps the dialog open. Proof: `TaskModal.test.tsx` "description debounce and flush on close".
- AC-9: `/tasks/105` lands on `/projects/1?task=105`; `/tasks/999` lands on `/` with «Задача не найдена». Proof: `TaskModal.test.tsx` "task link redirect".
- AC-10: the header ⋯ has the accessible name «Действия»; ⋯ → «Удалить» opens «Удалить задачу?»; confirm sends DELETE and closes the dialog. Proof: `TaskModal.test.tsx` "delete closes the modal".

Part B:

- AC-11: «Колонка» → «Готово» posts `{ columnId: 13, placement: 'end' }`; the breadcrumb then reads «Дом / Готово»; a 409 answer shows «Не удалось переместить задачу» and the Select shows «В работе» again. Proof: `TaskModal.test.tsx` "column select moves to the end".
- AC-12: presets at Wed 2026-10-14 (Moscow): «Сегодня» 2026-10-14, «Завтра» 2026-10-15, «Понедельник» 2026-10-19, «Через неделю» 2026-10-21; on Monday 2026-10-19 «Понедельник» is 2026-10-26; at 2026-10-14T21:30Z «Сегодня» is 2026-10-15; `capitalizeFirst('октябрь 2026')` = «Октябрь 2026»; `calendarLabelFormats.monthLabelFormat('2026-10-01')` = «Октябрь 2026» and `calendarLabelFormats.weekdayFormat('2026-10-19')` = «Пн». Proof: `web/src/features/task/deadlinePresets.test.ts` "preset dates"; `web/src/lib/dates.test.tsx` "capitalizeFirst", "calendarLabelFormats".
- AC-13: in the «Срок» popover the month title reads «Октябрь 2026» and the weekday row starts with «Пн»; «Завтра» sends `{ deadlineDate: '2026-10-15' }`, «Убрать» sends `{ deadlineDate: null }`, switching «Указать время» off sends `{ deadlineTime: null }`, typing 18:30 sends `{ deadlineTime: '18:30' }`; the button of Task 105 reads «Сегодня, 18:00» in `var(--mj-due-today)`. Proof: `TaskModal.test.tsx` "deadline popover".
- AC-14: «Не напоминать» sends `{ muted: true }` and stays on. Proof: `TaskModal.test.tsx` "mute switch".
- AC-15 (visual): the Report has screenshots matching `50-task-modal` (desktop light, mobile light), `52-task-deadline-picker` and `54-task-conflict`, data typed by hand (seed is 028, D15).

## Verify

After Part A:

```
go tool task test:web:one FILE=src/lib/dates.test.tsx
go tool task test:web:one FILE=src/features/task/useTaskAutosave.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/lib/dates.test.tsx
go tool task test:web:one FILE=src/features/task/deadlinePresets.test.ts
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `save(patch, opts)`, `runExclusive(fn)`, `isFieldPending`, `reloadCount` and the `DescriptionField` props are exported and documented in code comments; 016, 017 and 018 rely on them.
- No Cyrillic outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).

## Notes for the worker

- Work the Parts in order without asking (D1); one commit per Part.
- TanStack Query 5: callbacks passed to `mutate()` do not run after unmount; that is why the engine calls the generated `updateTask` function and writes through `queryClient`.
- Mantine 9.7.2 `DatePicker` presets accept `value: null` and call `onChange(null)`; `TimeInput` is a native `type="time"` input: in jsdom set it with `fireEvent.change(input, { target: { value: '18:30' } })`.
- React Router 8.4.0: `setSearchParams(fn, { replace: true })` keeps other params; `navigate(-1)` is safe only when `state.taskModal` proves this app pushed the entry.
- `useDebouncedCallback` (Mantine hooks 9.7.2) supports `{ delay, flushOnUnmount }` and returns `.flush()`.
- Mantine 9.7.2 handles `Esc` in a window `keydown` listener in the capture phase, before any React handler: `stopPropagation()` in `TitleField` cannot keep the modal open, and `data-mantine-stop-propagation` is not a guarantee. The rule is `closeOnEscape={!fieldEditing}` (Contracts → TaskModal); keep the attribute as a second guard. 031 turns `closeOnEscape` off entirely and owns the app-wide `Esc` rule.
- The version check happens on the server; never compare versions on the client.
- Do not build the editor, the «Время» block, the «Вложения» panel, the Archived mode, «В архив» or «Переместить в проект…» here.

## Report

Status: Part A and Part B are implemented, committed and verified. Part A is the shell, the
autosave engine, the Title, the Description and the `/tasks/:taskId` resolver; Part B is the
property block. `go tool task verify` is green (gen:check, lint, test, build).

### What changed

- Part A `bb0ecc6`: `useTaskAutosave` (queue, merge, optimistic four fields, status, 409 conflict
  with `overwrite` / `reloadLatest`, `retry`, `runExclusive`, `isFieldPending`), `TitleField`,
  `DescriptionField`, `TaskModal`, `TaskModalHost`, `TaskRedirectPage`, `router.tsx`,
  `AppLayout.tsx`, `formatMomentDate`, the new `ru.ts` strings, `dates.test.tsx`,
  `useTaskAutosave.test.tsx` (AC-7) and `TaskModal.test.tsx` (AC-1 to AC-6, AC-8 to AC-10).
- Part B `3349020`: `deadlinePresets.ts` + test (AC-12), `capitalizeFirst` and
  `calendarLabelFormats` in `dates.ts` + tests (AC-12), `TaskProperties.tsx` and the AC-11, AC-13
  and AC-14 tests.
- Also touched, beyond the Files table: `web/src/features/board/Card.test.tsx` (1 file). 014's
  `serveBoard` must answer `getTask` now, because a Card click opens this modal (P-15) and the
  `onUnhandledFrame: 'error'` fixture dropped `?task=` out of the URL.

### Decisions

1. **A Title that is unchanged since the edit began sends nothing.** AC-5 wants a blur "without
   changes" to show the new server Title, while the Contracts rule says "equal to `task.title` ->
   no save". After a refetch the two differ, so `TitleField` also compares the trimmed value with
   the Title the edit started from. Without it the modal would silently overwrite the change of the
   other window.
2. **The drafts read the server value from the Task cache, not from the prop.** The engine writes
   the answer with `setQueryData` and reports `status = 'saved'` in the same tick; the observer of
   `useGetTask` re-renders one tick later. Reading `task.title` from the prop in that window reset
   the draft of the Owner. Both fields now read `getQueryData(getGetTaskQueryKey(id))`.
3. **`refetchOnMount: false` for the Column Select.** The modal reuses the Board the page already
   loaded instead of starting a second `getBoard`; every Task write invalidates that key anyway
   (A-14.3). It also removes the abort MSW reported when a test ended with that request in flight.
4. **`cancelRefetch: false` on the invalidations** of the engine and of the delete path: two saves
   in a row must not cancel the request the first one started.
5. **`closeOnEscape={!fieldEditing}`** per the Contracts. Consequence, recorded here: pressing `Esc`
   in the open Deadline popover closes the popover and the modal in the same key event. The rule of
   031 owns the app-wide `Esc` behaviour.
6. `TaskProperties` keeps `timeOn` as local state and clears it when the Deadline date is cleared
   (the server clears the time with the date).

### Deviations

- `web/src/features/board/Card.test.tsx` (see above): one hand-written file beyond the Files table.
- `deadlinePresets.test.ts` compares the preset labels with `t(...)` instead of literals: the
  Cyrillic check (A-14.9) skips `*.test.tsx` only, and the table asks for a `.test.ts`. The visible
  text of every preset is asserted through the UI in AC-13.
- Repair pass: `web/src/features/settings/SettingsPage.test.tsx` (009) got the same narrow third
  argument `}, 20000);` on its one slow test that `task/014-cards-web` gave to 010's slow test in
  `web/src/features/projects/ProjectModal.test.tsx`. That test types 25 characters into a textbox
  and sat exactly on vitest's 5 s boundary under 32 workers; the test itself, the shared
  `web/vitest.config.ts` (003, A-15) and every other test are untouched.
- Repair pass: the four AC-15 frames moved from the git-ignored `web/e2e/__screens__/` to
  `docs/tasks/015-screens/`, the same place 014 keeps its frames in `docs/tasks/014-screens/`, so
  the reviewer and the Owner can see them after the worktree is gone. The file names are unchanged,
  the frames were not re-captured, and 032 still owns the generated `e2e/screenshots.spec.ts`.

### Screenshots (AC-15)

Captured against the real binary (`MICROJIRA_DATA_DIR` in a temp dir, `serve` on 127.0.0.1:8099) by
a throwaway Playwright script that was deleted afterwards: login, a Project «Дом» with its three
Columns, a Task «Починить кран на кухне» (API), then the Description typed in the modal, the
Deadline set through the popover (today, 18:00) and the conflict reproduced with a real `PATCH`
from the "other tab". The frames are committed in `docs/tasks/015-screens/`, the way 014 keeps its
own frames in `docs/tasks/014-screens/`; the same files also sit in the git-ignored
`web/e2e/__screens__/` (A-15):

| File (committed, AC-15) | Frame | Evidence (pixel check, no image was read) |
|---|---|---|
| `docs/tasks/015-screens/50-task-modal.desktop.light.png` | 50 D light | 1440x900; modal white `x 240..1199, y 48..308`, header band 48 px with text, right pane `--mj-sidebar-bg` from `x 881` |
| `docs/tasks/015-screens/50-task-modal.mobile.light.png` | 50 M light | 390x844, white over the whole viewport (full screen, no overlay, no sidebar pane) |
| `docs/tasks/015-screens/52-task-deadline-picker.desktop.light.png` | 52 D light | popover white box `880..1182 x 193..522`, selected day 36x36 in `#228be6`, 35 px of the weekend `#fa5252`, the «Срок» row above it |
| `docs/tasks/015-screens/54-task-conflict.desktop.light.png` | 54 D light | orange alert tint 592x90 at `264,112` = the top of the left pane, primary buttons inside it |

### Verification

- `go tool task test:web:one FILE=...` for `dates.test.tsx`, `useTaskAutosave.test.tsx`,
  `deadlinePresets.test.ts` and `TaskModal.test.tsx`: 26 + 3 + 3 + 13 tests pass.
- Repair pass, every run recorded:

| Command | Run | Outcome |
|---|---|---|
| `go tool task verify` | 1 | exit 0 — `golangci-lint` 0 issues, web `Test Files 32 passed (32)`, `Tests 173 passed (173)` |
| `go tool task verify` | 2 | exit 0 — same numbers (11 Go packages `ok`, web 173/173) |
| `go tool task verify` | 3 | exit 0 — `golangci-lint` 0 issues, web `Tests 173 passed (173)` |
| `go tool task verify` | 4 | exit 0 — web `Tests 173 passed (173)` |
| `go tool task verify` | 5 | exit 201 — `ProjectNavList > lists projects with badges and active state`, `Unable to find role="link" and name /^Работа/` after the 1 s `findBy` default (010, pre-existing, untouched) |
| `go tool task verify` | 6 | exit 201 — the same 010 test and the same 1 s `findBy` timeout, `1 failed | 172 passed` |
| `go tool task verify` | 7 (at the report commit, worktree clean) | exit 0 — `golangci-lint` 0 issues, web `Test Files 32 passed (32)`, `Tests 173 passed (173)` |
| `go tool task test:web:one FILE=src/features/settings/SettingsPage.test.tsx` | 1 | exit 0 — `Test Files 1 passed (1)`, `Tests 6 passed (6)`, 4.57 s |
| `go tool task test:web:one FILE=.../SettingsPage.test.tsx` | 2 | exit 0 — 6 passed, 4.24 s |
| `go tool task test:web:one FILE=.../SettingsPage.test.tsx` | 3 | exit 0 — 6 passed, 4.33 s |
| `npx biome check src/features/settings/SettingsPage.test.tsx` | 1 | clean, no fixes applied |

- Runs 1 to 4 are consecutive green runs of the whole gate; runs 5 and 6 hit a second, unrelated
  pre-existing flake in 010's `ProjectNavList.test.tsx:78`, where a `findByRole` gives up after its
  1 s default under 32 workers (it fails at 1.6 s, so the request had answered by then). That file
  is outside this repair's mandate ("do not touch any other test"); 010 owns it, and the same
  one-line remedy `}, 20000);` does not apply, because the fault is the 1 s `findBy` default of a
  `waitFor`-free query. The SettingsPage test of this repair never failed again in any run.
- Before the repair the same machine showed a pre-existing load flake in 009's slow test: the
  harness gate failed with `SettingsPage > saves the address on blur` — "Test timed out in 5000ms",
  5014 ms, 1 failed | 172 passed, under 32 spawned workers. 1 of 5 full web runs failed a 1 s
  `findBy` timeout in another file (`ProjectNavList`, `ProjectsHome`), and the same class of flake
  appeared on the base commit `750a25e` in a temporary worktree (1 of 3 runs), so it is not caused
  by this task.

### Follow-ups

- 016 replaces `DescriptionField` (same props), 017 and 018 fill the two comment slots in both
  panes, 021 adds the Archived mode and «В архив» to the ⋯ menu, 022 the move to another Project.
- The comment slots of 015 are the only place a later task has to touch `TaskModal.tsx`.
