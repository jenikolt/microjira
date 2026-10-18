# 021 — Archive

## Context

P-13 lets the Owner hide **Completed** Tasks from the **Board** without deleting them: «В архив» on a Card or in the Task modal, «Архивировать все» on a **Final column**, a per-Project **Archive** page, and a read-only Task modal for **Archived** Tasks. Earlier tasks provide: 011 — `getBoard` already skips Archived Tasks and reports `Column.archivedCount`; queries `GetColumn`, `CountColumnTasks` (Archived included), `MoveTaskRow` in `internal/db/queries/columns.sql`; test fixtures `insertTask` / `readTask` in `internal/httpapi/fixtures_test.go`; 010 — `(*Server).inTx`, the Project lookup, `ProjectMenu` «Архив» linking to `/projects/<id>/archive`, the sidebar active state on that path, `HeaderTitle` in `web/src/components/AppShell/HeaderTitle.tsx`, the strings «Действия» (`common.actions`, D2), «Отмена», «Удалить»; 012 — `web/src/features/board/ColumnMenu.tsx`; 013 — the one Go function that builds `apigen.Task` (in `internal/httpapi/tasks.go`) and 409 `task_archived` in `updateTask` / `moveTask`; 014 — the Card ⋯ menu `web/src/features/board/CardMenu.tsx` and the P-4 delete confirm (brief 9.12); 015 — the Task modal (`?task=`), its ⋯ menu, autosave, `formatMomentDate` in `web/src/lib/dates.ts` and the key `task.completedAt` «Выполнена»; 016 — `DescriptionEditor` in `web/src/features/editor/DescriptionEditor.tsx`; 017 — the Attachments panel (it already hides «Добавить» and the trash icons when `task.archivedAt !== null`) and the `attachments` table; 018 — the `time_entries` table and the read-only «Время» block for Archived Tasks; 020 — `markdown.NormalizeQuery` and `markdown.EscapeLike` in `internal/markdown/query.go`, and the hand-written `SearchTaskIDs` in `internal/db/store/store.go` (sqlc v1.31.1 cannot parse `LIKE … ESCAPE`). Later tasks: 022 adds «Переместить в проект…» to the same menus, 023 builds the Agenda (Archived Tasks never appear), 025 skips Archived Tasks in Reminders, 028 seeds one Archived Task; 032 captures the Archive frames as screenshots (the archive/restore behavior is proven by the Go tests and the Archive component tests).

## Goal

The Owner can archive Completed Tasks one by one or per Final column, browse and search a Project's Archive, restore or delete Archived Tasks, and open them read-only.

## Dependencies

- 015, 017, 018, 020 (planner decision D14). Assumed facts:
  - Migrations up to `00006_time_entries` exist; tables `tasks`, `attachments`, `time_entries` as in `docs/spec/data-model.md`.
  - `completionOnMove` is not needed here: a Task with `archived_at` set is always in a Final column (P-6 invariant kept by 011 and 013).
  - `internal/httpapi/problem.go` (006) has typed errors for 404 `not_found`, the 409 codes `task_not_completed` and `column_not_final`, and 400 `validation_failed` with a field-code map.
  - Test harness `newTestAPI(t)` with `do(method, path, body)`, `clock *clock.Fake`, `db *sql.DB` (`internal/httpapi/harness_test.go`).
  - Web: orval hooks `useArchiveTask`, `useRestoreTask`, `useArchiveColumn`, `useDeleteTask`, `useGetProject`, keys `getGetTaskQueryKey`, `getGetBoardQueryKey`, `getGetAgendaQueryKey`, `getGetTimesheetQueryKey`; the error-message helper of `web/src/api/errors.ts` (006); `formatDuration` (004); `formatMomentDate` (015); the Owner time zone context (009); `renderWithProviders` / `renderRoute` in `web/src/test/render.tsx` (003) and the MSW `server` in `web/src/test/msw/server.ts` and `defaultHandlers` in `web/src/test/msw/handlers.ts` (006); 014's `useOpenTask()` (`web/src/features/task/useOpenTask.ts`) sets `?task=<id>`; 015's `TaskModalHost` opens it.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Operations `archiveTask`, `restoreTask`, `archiveColumn`, `listArchive` (cursor pagination, server search).
- «В архив» in the Card ⋯ menu and the Task modal ⋯ menu (Completed, non-Archived Tasks only).
- «Архивировать все» in the Final column ⋯ menu with the confirm of brief 9.13.
- Archive page `/projects/:projectId/archive` (brief 10.3): title, search, table, «Показать ещё», «Восстановить», «Удалить», empty states, mobile rows.
- Archived Task modal (brief 8.1): banner «Задача в архиве» with «Восстановить» and «Удалить»; everything read-only; ⋯ menu with only «Удалить».

## Out of scope

- «Переместить в проект…» in any menu — 022.
- Agenda page and badge — 023.
- Skipping Archived Tasks in Reminders and the Digest — 025.
- Seed data (the Archived «Вызвать мастера по стиральной машине») — 028.
- Mobile Board Column tabs — 030; `Ctrl+Enter` and global `Esc` — 031; screenshots — 032.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/archive.sql` | create | queries below |
| `internal/db/store/store.go` | modify | hand-written `ListArchivedTasks` (next to 020's `SearchTaskIDs`) |
| `internal/httpapi/archive.go` | create | `ArchiveTask`, `RestoreTask`, `ArchiveColumn`, `ListArchive`, `encodeArchiveCursor`, `decodeArchiveCursor` |
| `internal/httpapi/archive_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete the four stubs (006) |
| `web/orval.config.ts` | modify | infinite query for `listArchive` |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/archive/useArchiveActions.ts` | create | archive, restore, archive-all mutations + invalidation |
| `web/src/features/archive/ArchivePage.tsx` | create | the page |
| `web/src/features/archive/ArchiveRow.tsx` | create | desktop table row and mobile row |
| `web/src/features/archive/ArchivedBanner.tsx` | create | banner of the Archived Task modal |
| `web/src/features/archive/ArchivePage.test.tsx` | create | page tests (MSW) |
| `web/src/features/archive/ArchiveActions.test.tsx` | create | menus, confirm, read-only modal |
| `web/src/router.tsx` | modify | route element → `ArchivePage` |
| `web/src/test/msw/handlers.ts` | modify | default `http.get('/api/v1/projects/:projectId/archive', () => HttpResponse.json({ items: [], nextCursor: null }))` (Step 9) |
| `web/src/features/board/CardMenu.tsx` | modify | «В архив» |
| `web/src/features/board/ColumnMenu.tsx` | modify | «Архивировать все» |
| `web/src/features/task/TaskModal.tsx` | modify | menu item, banner, read-only mode |
| `web/src/features/editor/DescriptionEditor.tsx` | modify | `readOnly` prop |

Generated (do not edit): `internal/db/store/archive.sql.go` (sqlc), `web/src/api/gen/**` (orval).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Task`, `ArchiveColumnResult`, `ArchivePage`, `ArchivedTask`. All four: 401 `unauthorized`, 500 `internal`. Every write runs in one `s.inTx` transaction; timestamps = `clock.Now()` in Unix ms.

- `archiveTask` — `POST /api/v1/tasks/{taskId}/archive` (P-13). Checks in order: Task exists (404 `not_found`) → already Archived → 200 with the Task unchanged (no write; `archivedAt`, `version`, `updatedAt` keep their values) → `completed_at` NULL → 409 `task_not_completed` → `ArchiveTaskRow` (`archived_at` = now, `version + 1`, `updated_at` = now). Position does not change (Archived Tasks keep their Position, data-model.md). 200: the full Task.
- `restoreTask` — `POST /api/v1/tasks/{taskId}/restore` (P-6, P-13). Task exists (404) → not Archived → 200 unchanged, no write → else: `ShiftTasksAfterPosition(column_id, position)`, `n = CountColumnTasks(column_id)`, `MoveTaskRow(column_id, n − 1, completed_at (kept), NULL, now, id)` (`version + 1`). The Task ends last in its Column and stays Completed; shifted Tasks keep their `version`. 200: the full Task. No 409 exists for this operation.
- `archiveColumn` — `POST /api/v1/columns/{columnId}/archive-all` (P-13). Column exists (`GetColumn`, 404) → `is_final = 0` → 409 `column_not_final` → `ArchiveColumnTasks(now, now, column_id)`; 200 `{"archivedCount": <rows affected>}` (0 for a Final column without non-Archived Tasks). Each archived Task gets `version + 1`.
- `listArchive` — `GET /api/v1/projects/{projectId}/archive?q=&cursor=&limit=` (P-13).
  - Project exists (010 lookup) → else 404.
  - `limit`: absent → 50 (oapi-codegen does not apply `default`); 1–100 is enforced by the 006 validator (`out_of_range`).
  - `q`: absent or empty → no filter; else `pattern = markdown.EscapeLike(markdown.NormalizeQuery(q))`, no trimming (the client trims). `maxLength` 200 is the validator's (`too_long`).
  - `cursor`: absent → first page (`before_archived_at` = `before_id` = `math.MaxInt64`); else `decodeArchiveCursor`; any failure → 400 `validation_failed` with `errors.cursor = invalid_format`.
  - Query `limit + 1` rows; more than `limit` → return the first `limit` rows and `nextCursor = encodeArchiveCursor(last.archivedAt, last.id)`; else `nextCursor: null`. `items` is `[]` when empty, never `null` (A-7).
  - Item fields: `id`, `title`, `completedAt`, `archivedAt`, `spentMinutes` (sum of Time entry minutes, 0 when none), `timeEntryCount`, `attachmentCount`.
  - Cursor format: `base64.RawURLEncoding` of the ASCII text `<archivedAt>:<id>` (both decimal int64). Decode rejects: invalid base64, not exactly two `:`-separated parts, a part that does not parse with `strconv.ParseInt(part, 10, 64)`, a value < 1.

### Database

No migration. Create `internal/db/queries/archive.sql`:

```sql
-- name: GetTaskForArchive :one
SELECT id, project_id, column_id, position, completed_at, archived_at
FROM tasks WHERE id = ?;

-- name: ArchiveTaskRow :exec
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);

-- name: ArchiveColumnTasks :execrows
UPDATE tasks SET archived_at = sqlc.arg(archived_at), version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE column_id = sqlc.arg(column_id) AND archived_at IS NULL;

-- name: ShiftTasksAfterPosition :exec
UPDATE tasks SET position = position - 1
WHERE column_id = sqlc.arg(column_id) AND position > sqlc.arg(position);
```

If 022 already added `ShiftTasksAfterPosition` with the same SQL, do not add it again (sqlc names are package-wide). Reused from 011: `GetColumn`, `CountColumnTasks`, `MoveTaskRow`.

`ListArchivedTasks` is not in `archive.sql`: sqlc v1.31.1 cannot parse `LIKE … ESCAPE` (020 checked it). Per A-6, write it by hand in `internal/db/store/store.go`, next to 020's `SearchTaskIDs` and in the same style:

```go
// hand-written: sqlc cannot parse LIKE ... ESCAPE (sqlc v1.31.1)
const listArchivedTasks = `SELECT t.id, t.title, t.completed_at, t.archived_at,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       CAST((SELECT COUNT(*) FROM time_entries AS te WHERE te.task_id = t.id) AS INTEGER) AS time_entry_count,
       CAST((SELECT COUNT(*) FROM attachments AS a WHERE a.task_id = t.id) AS INTEGER) AS attachment_count
FROM tasks AS t
WHERE t.project_id = ?
  AND t.archived_at IS NOT NULL
  AND t.search_text LIKE '%' || ? || '%' ESCAPE '\'
  AND (t.archived_at < ? OR (t.archived_at = ? AND t.id < ?))
ORDER BY t.archived_at DESC, t.id DESC
LIMIT ?`

type ListArchivedTasksParams struct {
	ProjectID        int64
	Pattern          string
	BeforeArchivedAt int64
	BeforeID         int64
	RowLimit         int64
}

type ListArchivedTasksRow struct {
	ID              int64
	Title           string
	CompletedAt     sql.NullInt64
	ArchivedAt      sql.NullInt64
	SpentMinutes    int64
	TimeEntryCount  int64
	AttachmentCount int64
}
```

`func (q *Queries) ListArchivedTasks(ctx context.Context, arg ListArchivedTasksParams) ([]ListArchivedTasksRow, error)`: `q.db.QueryContext(ctx, listArchivedTasks, arg.ProjectID, arg.Pattern, arg.BeforeArchivedAt, arg.BeforeArchivedAt, arg.BeforeID, arg.RowLimit)` (`BeforeArchivedAt` twice: each `?` binds one value), `defer rows.Close()`, scan the seven columns in order, then check `rows.Close()` and `rows.Err()`. Keep the SQL in a raw string literal so `'\'` stays one backslash.

### UI

Route `/projects/:projectId/archive` (P-13, P-19). Frames (brief §13): `28-board-column-menu` (now with «Архивировать все»), `32-board-archive-all`, `55-task-archived`, `60-archive-list` (D/L, M/L), `61-archive-empty`.

Strings (add to `ru.ts`; reuse an existing key with the same text and meaning — «Действия» (010 `common.actions`, D2), «Отмена», «Удалить», «Название», «Выполнена» (015 `task.completedAt`), «Затрачено» (018 `time.spent`), «Поиск» and «Ничего не найдено» (020), «Архив» (010 Project menu)):

| Key | String | Source |
|---|---|---|
| `archive.toArchive` | «В архив» | P-5, P-13 (menu item and confirm button) |
| `archive.archiveAll` | «Архивировать все» | P-13 |
| `archive.archiveAllTitle` | [«Архивировать {n} задачу?», «Архивировать {n} задачи?», «Архивировать {n} задач?»] | brief §12.2 |
| `archive.titleSeparator` | « / » | brief 6.1 («Дом / Архив») |
| `archive.restore` | «Восстановить» | P-13 |
| `archive.showMore` | «Показать ещё» | P-13 |
| `archive.empty` | «В архиве пусто» | P-13 |
| `archive.banner` | «Задача в архиве» | P-13 |
| `archive.noSpent` | «—» | brief 7.4, 12.1 #2 |

`archive.archiveAllTitle` holds three whole-phrase forms like 012's `board.column.moveTasksTo`: pick with `plural(n, forms)` and replace `{n}`.

`useArchiveActions.ts` exports `invalidateArchiveViews(queryClient, projectId)` (invalidates `getGetBoardQueryKey(projectId)`, the archive list prefix `getListArchiveInfiniteQueryKey(projectId)`, `getGetAgendaQueryKey()` and the Timesheet prefix `getGetTimesheetQueryKey()` (Timesheet rows carry `taskArchived`; record this under Decisions next to A-14.3, as 022 does)), `useArchiveTaskAction()`, `useRestoreTaskAction()` (both: `onSuccess(task)` → `setQueryData(getGetTaskQueryKey(task.id), task)` + `invalidateArchiveViews(…, task.projectId)`) and `useArchiveColumnAction(projectId)`. Every `onError` → `notifications.show` with the 006 message for the error code.

Menus:

- Card ⋯ menu (brief 9.3): `Menu.Item` «В архив», Lucide `Archive` 16 dimmed, rendered only when `card.completedAt !== null`; it sits after `Menu.Divider` in the group that follows «Выше» / «Ниже» (if 022 is already done, right after «Переместить в проект…» in that group). Render the group's `Menu.Divider` only when the group holds at least one item («Переместить в проект…» from 022 or «В архив»); never render two dividers in a row or a divider as the first item. Click → `archiveTask({ taskId: card.id })`; the Card leaves the Board after the refetch; no notification.
- `ColumnMenu` (brief 9.2, frame 28): after «Сдвинуть вправо» and before the `Menu.Divider` of «Удалить», only when `column.isFinal`: «Архивировать все» (`Archive` 16), disabled when `column.taskCount === 0`. Click → `modals.openConfirmModal` size sm, title = `archiveAllTitle` form for `n = column.taskCount` (the unfiltered count, also while a Board filter is active), no body text, `labels: { cancel: «Отмена», confirm: «В архив» }`, cancel variant default, confirm filled → `archiveColumn({ columnId })`.
- Task modal ⋯ menu (brief 8.1): «В архив» (`Archive`) before the divider of «Удалить», only when `task.completedAt !== null && task.archivedAt === null`; click → `archiveTask`; the modal stays open and switches to the Archived mode below (decision: undo is one click away). Render the group's `Menu.Divider` only when the group holds at least one item («Переместить в проект…» from 022 or «В архив»); never render two dividers in a row or a divider as the first item. For an Archived Task the menu holds only «Удалить».

Archived Task modal (`task.archivedAt !== null`, brief 8.1, frame 55):

- `ArchivedBanner` at the top of the left pane (desktop) or of the single column (mobile): Mantine `Alert` variant light, color gray, `icon` Lucide `Archive` 16; text «Задача в архиве»; Buttons compact-sm «Восстановить» (variant default, `ArchiveRestore` 16) → `restoreTask` (the modal becomes editable from the returned Task) and «Удалить» (variant subtle, color red, `Trash` 16) → the same handler as the ⋯ «Удалить» item (P-4 confirm, then delete and close).
- Read-only: Title as plain text (no click-to-edit); «Колонка» `Select`, «Срок» `Button` and «Не напоминать» `Switch` `disabled`; editor with `readOnly` (`editor.setEditable(false)`, no toolbar, no placeholder: an empty Description shows nothing); 017's Attachments panel already hides «Добавить» and the delete icons for an Archived Task (a click still opens the lightbox; no change here); the 018 «Время» block is already read-only. No autosave request is ever sent for an Archived Task. The header shows no autosave indicator (no «Сохранено», brief 8.1, frame 55).

`ArchivePage` (brief 10.3):

- Data: `useGetProject(projectId)` (404 → the 003 not-found content, as 010's `BoardPage`); `useListArchiveInfinite(projectId, { q: q || undefined, limit: 50 }, { query: { getNextPageParam: (page) => page.nextCursor ?? undefined, placeholderData: keepPreviousData } })`.
- Header via `HeaderTitle`: `Anchor` (`component={Link}`, `to="/projects/<id>"`, `c="dimmed"`, `inherit`) with the Project name, then `archive.titleSeparator`, then «Архив» (010 key `projects.archive`), all inside the 20/28 600 title.
- Content: max width 960, padding 24 (mobile 16). Search `TextInput` width 320 (mobile 100 %), `leftSection` Lucide `Search` 16 dimmed, placeholder and `aria-label` «Поиск», `maxLength={200}`; local state; `q` = trimmed value after `useDebouncedValue(value, 300)`; empty → no `q` param. The field is always shown (decision).
- Desktop (≥ 48em, `useMediaQuery('(min-width: 48em)')`): Mantine `Table`, rows 40 px with a 1 px bottom border and `--mj-row-hover` on hover; header row 12/18 500 dimmed: «Название», «Выполнена», «Затрачено», empty actions header. `ArchiveRow` cells: Title (`UnstyledButton`, 13/20 500, ellipsis → `?task=<id>` through 014's `useOpenTask()`; a row click outside the buttons does the same, brief 10.3, §11) · completion date (120 px) · Spent time (120 px; `formatDuration(spentMinutes)`, «—» when 0) · Buttons compact-sm «Восстановить» (default, `ArchiveRestore` 16) and «Удалить» (subtle red, `Trash` 16).
- Completion date = P-7 date of `completedAt` in the Owner time zone: 015's `formatMomentDate(completedAt, tz, Date.now())` (seed: «10 окт.»).
- Mobile (< 48em): rows on two lines: Title (13/20 500); completion date · Spent time (12/18 dimmed); right: ⋯ `ActionIcon` (`Ellipsis` 16, `aria-label` and Mantine `Tooltip` «Действия», key `common.actions`, D2) with a `Menu` (width 220, bottom-end) holding «Восстановить» and «Удалить» (red).
- A click on a row outside its buttons opens the Task modal: 014's `useOpenTask()` sets `?task=<id>` and 015's `TaskModalHost` opens it; the buttons call `event.stopPropagation()`.
- «Восстановить» → `useRestoreTaskAction`; «Удалить» → the 014 P-4 confirm with the row's `timeEntryCount` and `attachmentCount`, then `deleteTask` and `invalidateArchiveViews`.
- «Показать ещё» (Button variant default, centered, 16 px under the table) only when `hasNextPage`; `loading` while `isFetchingNextPage`; click → `fetchNextPage()`.
- States: first page loading → three `Skeleton` blocks 40 px high (decision); no rows and no `q` → `EmptyState` Lucide `Archive` 24 dimmed, «В архиве пусто»; no rows with `q` → `EmptyState` `SearchX` 24, «Ничего не найдено» (reused P-12 string, decision); error → notification with the 006 message, no table.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–5 | AC-1–AC-7 | 5 (≈ 550 lines) |
| B — Archive page | 6–11 | AC-8–AC-11 | 8 (≈ 500 lines) |
| C — menus and read-only modal | 12–16 | AC-12–AC-15 | 6 (≈ 400 lines) |

- After A: the four operations work and are tested; the web still shows the 003 placeholder on `/projects/:projectId/archive`; `go tool task verify` is green. Commit A.
- After B: the Archive page lists, searches, pages, restores and deletes; `go tool task verify` is green. Commit B.
- After C: Card, Column and Task modal menus archive, the Archived Task modal is read-only; screenshots and the Report are done; `go tool task verify` is green. Commit C and set the status to `review`.

## Steps

1. Create `internal/db/queries/archive.sql` without `ListArchivedTasks` (Contracts → Database); add the hand-written `ListArchivedTasks` to `internal/db/store/store.go`; run `go tool task gen`.
2. Delete the `ArchiveTask`, `RestoreTask`, `ArchiveColumn` and `ListArchive` stubs from `internal/httpapi/stubs.go` (006).
3. Create `internal/httpapi/archive.go` with the four strict-server methods, `func encodeArchiveCursor(archivedAt, id int64) string` and `func decodeArchiveCursor(s string) (archivedAt, id int64, err error)`; build Task responses with the 013 Task builder inside the transaction.
4. Create `internal/httpapi/archive_test.go` with the tests of the acceptance criteria. Create Projects with `createProject` (Columns «Сделать», «В работе», «Готово» Final), Tasks with `createTask` / `updateTask` (real `search_text`), Completed Tasks by creating them in the Final column, Time entries with `createTimeEntry`, Attachments with a direct `INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at) VALUES (?, 'a.png', 'image/png', 'png', 1, 1, 1, 1)`; set `api.clock` before each archive call.
5. Run Verify lines 1–5 until they pass, then `go tool task verify` (end of Part A).
6. In `web/orval.config.ts` add `override.operations.listArchive.query = { useQuery: true, useInfinite: true, useInfiniteQueryParam: 'cursor' }`; run `go tool task gen`; check that `web/src/api/gen/endpoints/archive/archive.ts` exports `useListArchiveInfinite` and `getListArchiveInfiniteQueryKey`.
7. Add the strings to `web/src/i18n/ru.ts`.
8. Create `web/src/features/archive/useArchiveActions.ts`.
9. Create `web/src/features/archive/ArchiveRow.tsx` and `web/src/features/archive/ArchivePage.tsx`; in `web/src/router.tsx` point `/projects/:projectId/archive` to `ArchivePage`; in `web/src/test/msw/handlers.ts` add to `defaultHandlers` `http.get('/api/v1/projects/:projectId/archive', () => HttpResponse.json({ items: [], nextCursor: null }))` (010's `ProjectNavList.test.tsx` renders that route).
10. Create `web/src/features/archive/ArchivePage.test.tsx`: render through 003's `renderRoute` (`web/src/test/render.tsx`, D9), MSW handlers via `server.use` for `getProject`, `listArchive`, `restoreTask`, `deleteTask`; `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))`, Owner time zone Europe/Moscow.
11. Run Verify lines 5–7, then `go tool task verify` (end of Part B).
12. Add «В архив» to `web/src/features/board/CardMenu.tsx` and «Архивировать все» to `web/src/features/board/ColumnMenu.tsx`.
13. Add the `readOnly` prop to `web/src/features/editor/DescriptionEditor.tsx`.
14. Create `web/src/features/archive/ArchivedBanner.tsx`; in `web/src/features/task/TaskModal.tsx` add the «В архив» menu item, the banner and the read-only mode.
15. Create `web/src/features/archive/ArchiveActions.test.tsx` (003's `renderWithProviders` / `renderRoute`, D9; the confirm modal and notifications come from that helper).
16. Run Verify lines 8–12, then `go tool task verify` (end of Part C); take the screenshots of AC-15; write the Report.

## Acceptance criteria

- AC-1: archiving a Completed Task returns 200 with `archivedAt` = fake-clock ms and `version` + 1; its Position is unchanged; `getBoard` no longer lists it and its Column shows `archivedCount` 1; `searchTasks` no longer returns it. Proof: `internal/httpapi/archive_test.go` `TestArchiveTask/archives_completed_task`.
- AC-2: a non-Completed Task gives 409 `task_not_completed`; an Archived Task is returned unchanged (same `archivedAt`, `version`, `updatedAt`); an unknown id gives 404. Proof: `TestArchiveTask/not_completed_gives_409`, `TestArchiveTask/already_archived_is_unchanged`, `TestArchiveTask/unknown_task_gives_404`.
- AC-3: restoring an Archived Task at Position 0 of a Final column with two other Tasks gives it Position 2, `archivedAt` null, `completedAt` kept, `version` + 1; the other two get Positions 0 and 1 with unchanged `version`; a non-Archived Task is returned unchanged; unknown id 404. Proof: `TestRestoreTask/moves_to_end_of_column`, `TestRestoreTask/not_archived_is_unchanged`, `TestRestoreTask/unknown_task_gives_404`.
- AC-4: `archiveColumn` on a Final column with 2 non-Archived and 1 Archived Task returns `{"archivedCount":2}`, sets both to the fake-clock ms and keeps the earlier `archivedAt`; a non-Final Column gives 409 `column_not_final`; an empty Final column gives `{"archivedCount":0}`; unknown Column 404. Proof: `TestArchiveColumn/archives_all_non_archived_tasks`, `TestArchiveColumn/non_final_gives_409`, `TestArchiveColumn/empty_final_column_gives_zero`, `TestArchiveColumn/unknown_column_gives_404`.
- AC-5: `listArchive` orders by `archivedAt` desc, then `id` desc, and fills `spentMinutes` (90 after entries of 30 and 60), `timeEntryCount` 2, `attachmentCount` 1; Archived Tasks of another Project are absent; an empty Archive returns `{"items":[],"nextCursor":null}`. Proof: `TestListArchive/order_and_fields`, `TestListArchive/empty_archive_returns_empty_items`.
- AC-6: five Tasks archived by one `archiveColumn` (same `archivedAt`) read with `limit=2` give pages of 2, 2, 1 ids with no gap or repeat, the last `nextCursor` null. Proof: `TestListArchive/pages_without_gaps_or_repeats`.
- AC-7: `q=ЁЛКА` finds Title «елка»; `q=a%b` finds only «a%b», not «a1b»; `cursor=xyz` gives 400 with `errors.cursor = invalid_format`; `limit=0` gives 400; unknown Project 404. Proof: `TestListArchive/search_filters_like_board_search`, `TestListArchive/invalid_cursor_gives_400`, `TestListArchive/limit_out_of_range_gives_400`, `TestListArchive/unknown_project_gives_404`.
- AC-8: the page lists «Вызвать мастера по стиральной машине» · «10 окт.» · «—» under the title «Дом / Архив», with «Дом» a link to `/projects/<id>`. Proof: `web/src/features/archive/ArchivePage.test.tsx` "lists archived tasks with date and spent time".
- AC-9: with a first page that has `nextCursor`, «Показать ещё» appends the second page and then disappears; typing « кран » sends `q=кран` once after 300 ms. Proof: `ArchivePage.test.tsx` "show more loads the next page", "search sends the trimmed q after 300 ms".
- AC-10: «Восстановить» posts `restoreTask` and refetches the list; «Удалить» opens «Удалить задачу?» with «Записи времени (2) и вложения (1) тоже будут удалены.» and sends DELETE only after confirming; a row click sets `?task=<id>`; Enter on the focused Title button sets `?task=<id>`. Proof: `ArchivePage.test.tsx` "restore and delete", "row click opens the task modal".
- AC-11: empty Archive shows «В архиве пусто»; an empty search result shows «Ничего не найдено». Proof: `ArchivePage.test.tsx` "empty states".
- AC-12: the Card ⋯ menu shows «В архив» for a Completed Card and not for others; a click posts `archiveTask`. Proof: `web/src/features/archive/ArchiveActions.test.tsx` "card menu archives completed cards only".
- AC-13: «Архивировать все» is shown only for a Final column, disabled when `taskCount` is 0, and for `taskCount` 2 opens «Архивировать 2 задачи?» with «Отмена» / «В архив»; confirming posts `archiveColumn`. Proof: `ArchiveActions.test.tsx` "archive all with confirm".
- AC-14: a modal for an Archived Task shows «Задача в архиве», a non-editable Title, disabled «Колонка», «Срок» and «Не напоминать», no editor toolbar, no «Добавить», and a ⋯ menu with only «Удалить»; the header has no «Сохранено» text; «Восстановить» posts `restoreTask` and the fields become enabled; the modal ⋯ «В архив» on a Completed Task posts `archiveTask` and switches to this mode. Proof: `ArchiveActions.test.tsx` "archived task modal is read-only", "restore from the banner", "modal menu archives a completed task".
- AC-15 (visual): the Report contains screenshots matching frames `28-board-column-menu`, `32-board-archive-all`, `55-task-archived`, `60-archive-list` (desktop and mobile light) and `61-archive-empty` (data entered by hand as in brief 7.7 / 10.3, since `seed` is task 028).

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestArchiveTask
go tool task test:go:one PKG=./internal/httpapi RUN=TestRestoreTask
go tool task test:go:one PKG=./internal/httpapi RUN=TestArchiveColumn
go tool task test:go:one PKG=./internal/httpapi RUN=TestListArchive
go tool task gen:check
go tool task test:web:one FILE=src/features/archive/ArchivePage.test.tsx
go tool task test:web:one FILE=src/features/projects/ProjectNavList.test.tsx
go tool task test:web:one FILE=src/features/archive/ArchiveActions.test.tsx
go tool task test:web:one FILE=src/features/board/CardMenu.test.tsx
go tool task test:web:one FILE=src/features/board/Column.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task test:web:one FILE=src/features/editor/DescriptionEditor.test.tsx
go tool task verify
```

After Part A: lines 1–5, then `go tool task verify`. After Part B: lines 5–7, then `go tool task verify`. After Part C: lines 8–12, then `go tool task verify`.

## Definition of Done

Global DoD in AGENTS.md, plus:

- The four operations no longer return 501.
- No Archived Task can be edited from the UI: the read-only mode sends no `updateTask`, upload, Time entry or move request.
- Every string of this task comes from `ru.ts` (A-14.9).

## Notes for the worker

- Work the Parts in order without asking (D1): one commit per Part, each with `[task-021]`.
- Tests render through 003's `web/src/test/render.tsx` (`renderWithProviders`, `renderRoute`; D9): it already holds `ModalsProvider`, `<Notifications />` and a fresh `QueryClient`. Assert confirm modals and notifications through it; never wrap providers per test.
- The mobile ⋯ follows D2: `Menu.Target` > `Tooltip label={t('common.actions')}` > `ActionIcon aria-label={t('common.actions')}`. Never use «Меню» there (it is only the Burger label).
- `modals.openConfirmModal` renders inside `ModalsProvider`, which A-14.1 places outside `QueryClientProvider` and the router: no hooks inside the confirm content; call the mutation from the `onConfirm` closure of the component that owns the hook.
- sqlc 1.31.1 (SQLite) returns the nullable `completed_at` and `archived_at` of `GetTaskForArchive` as `sql.NullInt64`; `ListArchivedTasksRow` uses the same types. golangci-lint runs `sqlclosecheck` and `rowserrcheck` on the hand-written method.
- SQLite literals have no backslash escapes: `ESCAPE '\'` is one character. An empty pattern gives `LIKE '%%'`, which matches every row (`search_text` is never NULL).
- `base64.RawURLEncoding` has no `+`, `/` or `=`, so the cursor needs no URL escaping.
- Only `archived_at` and Position change on archive and restore; never touch `completed_at` there (P-6: a restored Task stays in its Final column).
- orval 8.41.0 infinite hooks take `getNextPageParam` in `options.query`; pass `initialPageParam: undefined` only if the generated types require it. If orval cannot generate the infinite hook for this one operation, use TanStack `useInfiniteQuery` with the generated `listArchive` function and `getListArchiveQueryKey`, and record it under Decisions.
- TanStack Query 5.104.2: `keepPreviousData` is imported from `@tanstack/react-query` and passed as `placeholderData`.
- Mantine 9.7.2 has `EmptyState` (brief §15). Use `var(--mj-row-hover)` for row hover, never `c="red"` for state text (brief 3.2).
- Windows file names are case-insensitive: keep `ArchivePage.test.tsx` and `ArchiveActions.test.tsx` distinct; tests with Russian text end in `.test.tsx` (A-14.9).
- Do not add «Переместить в проект…» (022) or touch the Agenda (023).

## Report

### What changed

Part A — backend (`feat(archive): archive, restore, archive-all and archive list API [task-021 part A]`, `c061e4d`)

- `internal/db/queries/archive.sql`: `GetTaskForArchive`, `ArchiveTaskRow`, `ArchiveColumnTasks`, `ShiftTasksAfterPosition`; `internal/db/store/archive.sql.go` is regenerated from it (`go tool task gen`).
- `internal/db/store/store.go`: the hand-written `ListArchivedTasks` (sqlc v1.31.1 cannot parse `LIKE … ESCAPE`, A-6), in the same style and with the same cursor/derived-columns SQL as the task file, next to 020's `SearchTaskIDs`.
- `internal/httpapi/archive.go`: `ArchiveTask`, `RestoreTask`, `ArchiveColumn`, `ListArchive`, `encodeArchiveCursor`, `decodeArchiveCursor`. Every write runs in one `s.inTx`, and every Task answer is built by 013's `taskView` inside that transaction.
- `internal/httpapi/stubs.go`: the four 006 stubs are gone (`downloadBackup` and `moveTaskToProject` stay).
- `internal/httpapi/archive_test.go`: 18 subtests for AC-1…AC-7 over the real router.

Part B — Archive page (`feat(archive): Archive page with search, paging, restore and delete [task-021 part B]`, `8e84f2d`)

- `web/orval.config.ts`: `override.operations.listArchive.query = { useQuery: true, useInfinite: true, useInfiniteQueryParam: 'cursor' }`; orval 8.41.0 generated `useListArchiveInfinite`, `getListArchiveInfiniteQueryKey` and `getListArchiveInfiniteQueryOptions` (`web/src/api/gen/endpoints/archive/archive.ts`).
- `web/src/i18n/ru.ts`: the `archive.*` block of the Contracts table (nine keys; `archive.archiveAllTitle` is a three-form tuple).
- `web/src/features/archive/useArchiveActions.ts`: `invalidateArchiveViews`, `useArchiveTaskAction`, `useRestoreTaskAction`, `useArchiveColumnAction`.
- `web/src/features/archive/ArchivePage.tsx` and `ArchiveRow.tsx`: the page of brief 10.3 — `HeaderTitle` «Дом / Архив» with the Project as an `Anchor` to its Board, the 320 px search with a 300 ms debounce, the desktop Table (40 px rows, `--mj-row-hover`) and the mobile two-line row with its ⋯ menu, «Показать ещё», the restore and delete actions, the three Skeleton blocks and the two empty states.
- `web/src/router.tsx`: `/projects/:projectId/archive` renders `ArchivePage` (the `PlaceholderPage` import went with the last placeholder route).
- `web/src/test/msw/handlers.ts`: the empty-Archive default handler (010's `ProjectNavList.test.tsx` renders that route).
- `web/src/features/archive/ArchivePage.test.tsx`: eight tests for AC-8…AC-11, one of them on the mobile row (`mockMatchMedia()` and the ⋯ menu).

Part C — menus and the read-only modal (`feat(archive): the archive menus and the read-only Task modal [task-021 part C]`)

- `web/src/features/board/CardMenu.tsx`: `archive.toArchive` for a Completed Card, behind a `Menu.Divider` that exists only together with the item.
- `web/src/features/board/ColumnMenu.tsx`: `archive.archiveAll` for a Final column (disabled at `taskCount === 0`) and the exported `confirmArchiveAll` (brief 9.13: `plural(n, ru.archive.archiveAllTitle)`, no body, «Отмена» / «В архив»).
- `web/src/features/editor/DescriptionEditor.tsx`: the `readOnly` prop — no toolbar, no placeholder, `editor.setEditable(false, false)`.
- `web/src/features/archive/ArchivedBanner.tsx`: the `Alert` of frame 55 with «Восстановить» and «Удалить».
- `web/src/features/task/TaskModal.tsx`: the banner at the top of the left pane (or of the single column), the plain-text Title, the disabled properties, the `readOnly` editor, no autosave indicator, and a ⋯ menu that holds only `common.delete` for an Archived Task and `archive.toArchive` for a Completed one.
- `web/src/features/task/TaskProperties.tsx`: the three property rows are disabled for an Archived Task.
- `web/src/features/time/TimeBlock.test.tsx`: 018's two row-action assertions are scoped to the Time block, because the modal now also holds the banner's own «Удалить» (D-B below).
- `web/src/features/archive/ArchiveActions.test.tsx`: five tests for AC-12…AC-14.
- `docs/tasks/021-screens/*.png`: the six screenshots of AC-15.

### Commits

| # | Commit | Subject |
|---|---|---|
| A | `c061e4d` | `feat(archive): archive, restore, archive-all and archive list API [task-021 part A]` |
| B | `8e84f2d` | `feat(archive): Archive page with search, paging, restore and delete [task-021 part B]` |
| C | `34321de` | `feat(archive): archive menus and the read-only Task modal [task-021 part C]` |
| D | `18e9827` | `fix(archive): keep the Task modal menu from opening with a divider [task-021]` — the review repair: finding 1, the regression test and the encoding repair of `ArchiveActions.test.tsx` |

D is the repair round of the review; the docs-only commits that record it follow D (this table, and
one correction of the encoding note below), so the branch is A–D plus those two. `CardMenu.tsx` and
`ColumnMenu.tsx` were already correct and were not touched.

### Decisions

- **The Timesheet is invalidated by every archive action.** A-14.3 lists Board, archive list and agenda only; a Timesheet row carries `taskArchived` and disables its inline edit (P-9), so `invalidateArchiveViews` also invalidates `getGetTimesheetQueryKey()`, as 022 records the same prefix next to A-14.3.
- **`TaskProperties.tsx` is the one product file beyond the Files table** (D-A). 017's `AttachmentsPanel` and 018's `TimeBlock` already read `task.archivedAt` themselves, so the same pattern was applied here: the «Колонка» `Select`, the «Срок» `Button` (which therefore never opens its popover) and the «Не напоминать» `Switch` are `disabled`, not hidden. `TitleField.tsx` was left untouched: for an Archived Task `TaskModal` renders the Title as a plain text block in the `20/28 600` style of the Title field, so the field never becomes editable and no `role="button"` appears (D-A below).
- **The banner's «Удалить» has no icon.** The task file asks for `Trash` 16; frame 55 switches that one button's icon off (`ZjuQv.enabled = false`, node `ACaFK`) while the Archive row keeps `trash-2` (node `AWx54`). The design spec names both, so the frame won for the banner and the row keeps its icon.
- **The mobile row meta line is 11/16 dimmed, not 12/18.** Frame 60 M draws it at 11 px, which is also brief §4's mobile-meta size; the design spec records the difference from the task file.
- **`editor.setEditable(false, false)`.** Tiptap's `setEditable` emits an `update` by default, which would queue an autosave of the unchanged text when the modal mounts; passing `emitUpdate = false` keeps the DoD rule «no `updateTask` for an Archived Task» true and also removed a test-ordering regression in `TaskModal.test.tsx` («deadline popover» saw the 016 Description draft of the previous test saved as its first PATCH).
- **018's row-action assertion is scoped to the Time block** (`TimeBlock.test.tsx`, D-B). The banner of frame 55 adds a second button named «Удалить» to the same dialog, so `within(dialog()).queryByRole('button', { name: 'Удалить' })` — which pinned «no Time entry row shows an action» — now matches the banner. The new `timeBlock()` helper scopes the assertion to the block it tests; the intent of 018's criterion is unchanged, and no product code was touched for it.
- **`ListArchive` sends `limit=50` explicitly** from the page; the handler's `defaultArchiveLimit` stays as the fallback the contract's `default: 50` cannot give (oapi-codegen applies no default).
- **The Archive first-page loading state is three 40 px Skeletons**, as the task file decides; brief §7.5 defines Skeletons for the Board only, and no frame draws this page loading.
- **A search without a match shows `EmptyState` `SearchX` «Ничего не найдено»** — the P-12 string reused, as brief 10.3 says.
- **`confirmArchiveAll` lives in `ColumnMenu.tsx`** (the one file the Files table names for that item) and reads the Column's unfiltered `taskCount`, so a Board filter never changes the number in the title.
- **The desktop table cells are 13/20 in the text color and the header row is 12/18 500 dimmed** (brief §4, frame 60 D), and the actions column is 230 px wide.
- **The Archive page keeps 014's `useIsDesktop()`** (review finding 2). The task file spells the desktop branch as `useMediaQuery('(min-width: 48em)')`; `useIsDesktop()` *is* that query (`DESKTOP_QUERY = '(min-width: 48em)'`, 48em = Mantine `sm`, A-14.8), 019's Timesheet rows already use it off the Board for the same table/rows split, and `ArchivePage.test.tsx` mocks and imports `DESKTOP_QUERY`. Keeping the hook leaves one source of truth for the desktop boundary and changes neither the breakpoint nor the behaviour, so the task file's line is met by the hook's implementation instead of by a second literal query.

### Deviations from the task file

- **Part A is about 1040 hand-written lines** (the Parts table estimates ≈550). The 18 subtests AC-1…AC-7 need that room; no file beyond the Files table was added, and B stays near its estimate (8 files / ≈500 lines).
- **Two hand-written files beyond the Files table**: `TaskProperties.tsx` (the read-only property rows, D-A) and `TimeBlock.test.tsx` (018's over-broad assertion, D-B). Two files, inside the three-file tolerance of AGENTS.md; no other file of another task was touched.
- **The completion date on the screenshots is the real date of the run** («18 окт.», not the mockup's «10 окт.»). `microjira seed` (028) and a frozen clock do not exist yet; 032 records the same difference for every frame.
- **The task file's Notes say the Part commits carry `[task-021]`**; the role file (`.dsh/skills/autopilot/agents/worker.md`) asks for `[task-NNN part X]`, so the three commits use `[task-021 part A|B|C]`.
- **The Part C commit opened the Task modal ⋯ menu with a `Menu.Divider`** (review finding 1, fixed in D/`18e9827`). The task file's Menus section forbids a divider as the first item, and nothing precedes the archive group in that menu, so the divider was always the first child of `Menu.Dropdown`. D removes it and keeps the one between «В архив» and the red «Удалить»; an Archived Task still renders no group at all, so its menu holds only «Удалить». The new test `ArchiveActions.test.tsx` "modal menu never opens with a divider" asserts that every divider has a menu item on both sides, which stays true when 022 inserts «Переместить в проект…» before the archive item and the group gains its leading divider. No AC-15 screenshot shows that menu open, and the Archived Task's menu is unchanged, so the six screenshots still match their frames.
- **`web/src/features/archive/ArchiveActions.test.tsx` was committed as invalid UTF-8, so biome silently skipped the file.** Three «⋯» characters inside comments had been written as the truncated sequence `E2 8B 3F`. Biome reports `internalError/io: stream did not contain valid UTF-8` for such a file but tolerates it in a directory scan: replaying the exact Part C bytes through `go tool task lint:web` exits 0 (measured), so the gate was green while one of its files was never checked. The committed bytes also carry a real format violation — the three-line `await user.click(…)` at line 274 that biome's formatter joins onto one line — which that skip had hidden. D restores the three characters and runs `biome format`; the file is valid UTF-8 and format-clean, and `biome ci .` checks it again. All 25 text files the branch changes were scanned for invalid UTF-8: this one was the only one.

- **`ArchiveActions.test.tsx` «modal menu archives a completed task» is not the only witness of the item** (second review round, review finding 1): the Task modal ⋯ item was gated on `archived` alone, so a Task that is neither Completed nor Archived — every Task of «Сделать» and «В работе» — was offered «В архив», which the server answers with 409 `task_not_completed`. `TaskModal.tsx` now gates the group on `task.completedAt !== null && task.archivedAt === null` (one `archivable` flag) and renders nothing otherwise; the new `TaskModal.test.tsx` "archive menu item is completed only" opens the same ⋯ menu for Task 105 (`completedAt: null`) and for the same Task once Completed, and it fails against the old gate on the first assertion (measured). Nothing else about the menu changed.

### Follow-ups

- `internal/telegram` is intermittently red under the load of the full `go test ./...` on this Windows machine: `TestRunSupervisor/the_context_ends` (a `t.TempDir` that is not empty at cleanup), `TestStartLinking/the_display_name_falls_back_to_the_first_name`, `TestStartLinking/the_same_code_again` and `TestSendFallbackAndBlocked/without_a_Linked_chat` were each seen once and each passes in isolation and on the next full run. It is untouched by this task and out of its scope; the `verify` runs of this branch were repeated until the package was green.
- 032 replaces `docs/tasks/021-screens/*.png` with `go tool task screenshots` output in `web/e2e/__screens__/` (git-ignored).
- 022 adds «Переместить в проект…» to the same two menu groups; both dividers already exist only together with their items, so the new item needs no divider change.
- 028 seeds the Archived «Вызвать мастера по стиральной машине» (and its «10 окт.» completion date) and makes the frame data reproducible.
- 023 (Agenda) and 025 (Reminders) must skip Archived Tasks server-side; `listArchive` and the four write operations have no part in that.
- **Biome tolerates an unreadable source file.** `biome ci .` printed the `internalError/io` diagnostic for the Part C bytes and still exited 0 (measured), so invalid UTF-8 passes `lint:web` unchecked. Any other branch written by the same tooling is worth scanning for the `E2 8B 3F` sequence; only this branch's 25 text files were scanned here.

### Oracles per acceptance criterion

| AC | Oracle (independent of this session) | Proof |
|---|---|---|
| AC-1, AC-2 | `api/openapi.yaml` `archiveTask` (the 200/404/409 table and its description) and the schema of `docs/spec/data-model.md` (`tasks` CHECK, dense Positions) | `internal/httpapi/archive_test.go` `TestArchiveTask` (4 subtests) |
| AC-3 | `api/openapi.yaml` `restoreTask` + P-6/P-13 and the `tasks` schema | `archive_test.go` `TestRestoreTask` (3 subtests) |
| AC-4 | `api/openapi.yaml` `archiveColumn` and `ArchiveColumnResult` | `archive_test.go` `TestArchiveColumn` (4 subtests) |
| AC-5, AC-6, AC-7 | `api/openapi.yaml` `listArchive`/`ArchivePage`/`ArchivedTask` (ordering, cursor, `default: 50`), A-13 for the search, the 006 validator for `limit` and `q` | `archive_test.go` `TestListArchive` (7 subtests) |
| AC-8, AC-9, AC-10, AC-11 | design spec frames 60 D/M and 61 (through `.dsh/.state/design/021-archive.md`), brief 10.3, and the strings of `web/src/i18n/ru.ts` | `web/src/features/archive/ArchivePage.test.tsx` (8 tests) |
| AC-12, AC-13 | design spec frames 28 and 32, brief 9.2/9.3/9.13 | `web/src/features/archive/ArchiveActions.test.tsx` «card menu archives completed cards only», «archive all with confirm» |
| AC-14 | design spec frame 55, brief 8.1/8.5 row 4, P-13 | `ArchiveActions.test.tsx` «archived task modal is read-only», «restore from the banner», «modal menu archives a completed task» |
| AC-15 (visual) | design spec frames 28, 32, 55, 60 D/M, 61 | the six screenshots below |

### Screenshots (AC-15)

Taken from this branch's production build (`go tool task build`, `8e84f2d-dirty`) on a temp data dir
with the brief 7.7 / 10.3 data entered by hand through the API (no `seed` before 028), light theme,
desktop 1440×900 and mobile 390×844. A throwaway Playwright 1.64 script drove the UI and was deleted
before the commit; the PNGs are committed under `docs/tasks/021-screens/`.

| Frame | File | State shown |
|---|---|---|
| 28-board-column-menu | `28-board-column-menu.desktop.light.png` | the ⋯ of the Final column «Готово» with «Архивировать все» between «Сдвинуть вправо» and the delete divider |
| 32-board-archive-all | `32-board-archive-all.desktop.light.png` | the confirm «Архивировать 1 задачу?» with «Отмена» and the filled «В архив» |
| 55-task-archived | `55-task-archived.desktop.light.png` | the Archived Task modal over the Archive page: banner «Задача в архиве», plain-text Title, grey disabled «Срок», no editor toolbar, no autosave indicator |
| 60-archive-list | `60-archive-list.desktop.light.png` | «Дом / Архив», the search field, the Table with «Вызвать мастера по стиральной машине» · a completion date · «—» and the two row buttons |
| 60-archive-list | `60-archive-list.mobile.light.png` | the mobile page: 16 px padding, the full-width search and the two-line row with its ⋯ |
| 61-archive-empty | `61-archive-empty.desktop.light.png` | the Archive of «Работа» with `EmptyState` «В архиве пусто» 64 px under the search field |

The only difference from the mockups: the completion date of the Archived Task is the date of the run
(«18 окт.») instead of the mockup's «10 окт.» — the seed and its relative dates arrive with 028.

