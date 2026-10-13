# 010 — Projects

## Context

P-2 makes the **Project** the top-level container: the sidebar lists Projects in manual order, a modal creates and edits them, and a typed-name confirm deletes them. Earlier tasks provide the frame: 002 opens SQLite, runs embedded goose migrations and generates sqlc code from `internal/db/queries` into `internal/db/store`; 006 generates `internal/apigen` and the web client in `web/src/api/gen`, leaves every operation of this task as a 501 stub in `internal/httpapi`, maps Problem codes to dictionary keys in `web/src/api/errors.ts` (all A-7 codes are in `ru.ts`); 007/008 protect `/api/v1` and the SPA; 003 renders the AppShell (`web/src/components/AppShell/Sidebar.tsx` with a placeholder «Проекты» label and a disabled «+ Проект» item; `HeaderTitle.tsx` with `HeaderTitle`, `PageTitle` and the header slots), `PlaceholderPage` / `NotFoundPage` (`web/src/components/`) for every P-19 route, and the test helpers `renderRoute` / `renderWithProviders` in `web/src/test/render.tsx`. This task adds the `projects` and `columns` tables, the six Project operations, the sidebar Project list with drag & drop, the Project modal, the Board page header with the Project ⋯ menu, and the no-Projects state. Later tasks build on it: 011 adds the `tasks` table and Column operations, 012 fills the Board canvas, 013 makes `overdueCount` real, 017 deletes Attachment files on `deleteProject`, 021 builds the Archive page the menu links to, 023 builds the Agenda page around the no-Projects state.

## Goal

The Owner can create, edit, reorder and delete Projects, and open a Project's Board page from the sidebar.

## Dependencies

- 009 is `done` (and through it 008, 007, 006, 003, 002, 001). Assumed facts:
  - Migrations `00001_settings` and `00002_sessions` exist; this task adds `00003` (renumber per data-model.md "Migration order" if taken).
  - 006 `internal/httpapi/server.go`: `Server` built by `New(Deps{DB, Clock, Version, …})`, keeping the `*sql.DB`, the clock and `store.New(db)` as `s.q`; `internal/httpapi/problem.go`: `NotFound()`, `Conflict(code)`, `Validation(map[string]apigen.FieldCode)`; `internal/httpapi/stubs.go` holds `ListProjects`, `CreateProject`, `GetProject`, `UpdateProject`, `DeleteProject`, `MoveProject` returning `ErrNotImplemented`.
  - 006 `problemFromValidation` (`internal/httpapi/validation.go`, D5) already rejects schema errors before the handler: missing `name` or `""` → `required`, raw `name` over 60 → `too_long`, `color` outside the enum → `invalid_format`. Do not re-implement this mapping.
  - 006/007/009 harness `internal/httpapi/harness_test.go` (package `httpapi_test`): `newTestAPI(t)` (logged in, temp DB with real migrations, fake clock at `2026-10-14T08:00:00Z`) with fields `db *sql.DB`, `clock *clock.Fake` (006), `do(method, path string, jsonBody any) apiResponse`, `doRaw`, `decodeJSON[T]`, `readProblem`.
  - Web: orval hooks `useListProjects`, `useGetProject`, `useCreateProject`, `useUpdateProject`, `useDeleteProject`, `useMoveProject` and keys `getListProjectsQueryKey`, `getGetProjectQueryKey`, `getGetBoardQueryKey`, `getGetAgendaQueryKey`; `ApiError {status, code, fieldErrors}` from `web/src/api/fetcher.ts`; `errorMessage(error)` and `fieldErrorMessage(code)` from `web/src/api/errors.ts`; `t()`, `format()` and `ru.ts`; MSW `server` in `web/src/test/msw/server.ts`.
  - 003: `Sidebar.tsx` (props `inDrawer?`, `onNavigate?`; rendered in the navbar and in the Drawer), `HeaderTitle` / `PageTitle` in `web/src/components/AppShell/HeaderTitle.tsx`, the `/` index route with `PlaceholderPage` and `handle.titleKey = 'nav.agenda'`, `NotFoundPage`; keys `nav.projects` «Проекты», `nav.newProject` «Проект»; `web/src/test/render.tsx` (D9: `MantineProvider env="test"` + `ModalsProvider` + `<Notifications />` + a fresh `QueryClient` with `retry: false` + router).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration `00003_projects_columns` (tables `projects`, `columns`).
- Operations `listProjects`, `createProject` (+ three default Columns), `getProject`, `updateProject`, `deleteProject`, `moveProject`, with `overdueCount` = 0.
- Shared placement helper `placeID` (reused by 011 `moveColumn` and 013 `moveTask`) and transaction helper `inTx`.
- Shared drag & drop sensors `useDndSensors()` (A-14.8, D10; 012 and 014 reuse them).
- Sidebar Project list: color dot, name, Overdue badge, active state, «+ Проект», desktop drag & drop reorder with optimistic update.
- Project modal (create and edit), Project ⋯ menu on the Board page header (key `common.actions` «Действия», D2, reused by every later ⋯), Project delete dialog with typed name, no-Projects state on `/`.

## Out of scope

- `tasks` table, Columns API, real `getBoard` — 011; Board canvas, Columns UI, Board loading skeleton and error state — 012.
- Real `overdueCount` — 013.
- Deleting Attachment files on `deleteProject` — 017.
- Archive page `/projects/:id/archive` — 021 (the menu item only navigates there).
- Agenda content and the sidebar «Сроки» badge — 023; «Новая задача» button and its disabled state — 014.
- Mobile Board — 030; `Ctrl+Enter` submit helper — 031.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00003_projects_columns.sql` | create | DDL below |
| `internal/db/queries/projects.sql` | create | Project queries |
| `internal/db/queries/columns.sql` | create | `InsertColumn` (011 adds more) |
| `internal/httpapi/tx.go` | create | `(*Server).inTx` |
| `internal/httpapi/projects.go` | create | six handlers, `toAPIProject`, `defaultColumns`, `checkProjectFields` |
| `internal/httpapi/projects_test.go` | create | API tests (package `httpapi_test`) |
| `internal/httpapi/placement.go` | create | `placeID`, `errAnchorRequired`, `errAnchorNotFound` |
| `internal/httpapi/placement_test.go` | create | `TestPlaceID` (package `httpapi`: it tests the unexported `placeID`) |
| `internal/httpapi/stubs.go` | modify | delete `ListProjects`, `CreateProject`, `GetProject`, `UpdateProject`, `DeleteProject` (Part A) and `MoveProject` (Part B) |
| `web/package.json` | modify | `@dnd-kit/*` (only if missing) |
| `web/src/lib/dnd.ts` | create | `KEYBOARD_CODES`, `useDndSensors()` |
| `web/src/features/projects/reorder.ts` | create | `computeMove`, `useMoveProjectOptimistic` |
| `web/src/features/projects/reorder.test.ts` | create | unit tests |
| `web/src/features/projects/ProjectNavList.tsx` | create | sidebar list, «+ Проект», drag & drop |
| `web/src/features/projects/ProjectNavList.test.tsx` | create | sidebar tests |
| `web/src/components/AppShell/Sidebar.tsx` | modify | replace the placeholder label and the disabled «+ Проект» with `<ProjectNavList onNavigate={onNavigate} />` |
| `web/src/test/msw/handlers.ts` | modify | default `http.get('/api/v1/projects', () => HttpResponse.json([]))` (Part C) |
| `web/src/components/AppShell/AppLayout.test.tsx` | modify | "sidebar items": «Проект» is an enabled button (Part D) |
| `web/src/features/projects/ProjectModal.tsx` | create | create/edit modal |
| `web/src/features/projects/ProjectMenu.tsx` | create | Project ⋯ menu |
| `web/src/features/projects/DeleteProjectModal.tsx` | create | typed-name confirm |
| `web/src/features/projects/NoProjectsState.tsx` | create | «Проектов пока нет» |
| `web/src/features/projects/ProjectsHome.tsx` | create | `/` element: `NoProjectsState` when there are no Projects, else nothing (023 replaces it with the Agenda page) |
| `web/src/features/board/BoardPage.tsx` | create | `/projects/:projectId` page: header title + menu (012 adds the canvas) |
| `web/src/router.tsx` | modify | `/projects/:projectId` → `BoardPage`; `/` → `ProjectsHome` (keep `handle.titleKey`) |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/projects/ProjectModal.test.tsx` | create | modal + no-Projects tests |
| `web/src/features/projects/ProjectMenu.test.tsx` | create | Board header, menu and delete tests |

Generated (do not edit): `internal/db/store/projects.sql.go`, `internal/db/store/columns.sql.go`, `internal/db/store/models.go`; `web/package-lock.json` (lockfile).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Project`, `ProjectCreate`, `ProjectPatch`, `MoveProjectRequest`. All six: 401 `unauthorized` (middleware), 500 `internal`. Text rules (data-model.md Conventions): trim with `strings.TrimSpace`, count Unicode code points with `utf8.RuneCountInString`, `name_key = strings.ToLower(strings.TrimSpace(name))`. Every response sets `overdueCount: 0` (013 makes it real). Timestamps are `clock.Now().UnixMilli()`.

- `listProjects` — `GET /api/v1/projects` (P-2). 200: all Projects ordered by `position`; `[]` when none.
- `createProject` — `POST /api/v1/projects` (P-2). The validator (006, D5) already answered schema errors. Handler field checks after trimming (all failures reported together, 400 `validation_failed`): trimmed `name` empty → `errors.name = required`, over 60 → `too_long`; trimmed `description` over 2000 → `errors.description = too_long`. `color` absent → `blue`. In one transaction: `name_key` taken by any Project → 409 `name_taken`; insert at `position` = current Project count; insert three Columns, positions 0, 1, 2: «Сделать» (not Final), «В работе» (not Final), «Готово» (Final), each with its `name_key` and the same timestamps. 201: the Project.
- `getProject` — `GET /api/v1/projects/{projectId}` (P-2). 404 `not_found`; 200 the Project.
- `updateProject` — `PATCH /api/v1/projects/{projectId}` (P-2). 404 → field checks as on create for the fields present → `name_key` used by another Project → 409 `name_taken` (changing only the case of its own name is allowed). An empty `description` (after trimming) clears it. A body without fields returns the Project unchanged without a write; otherwise write the merged row with `updated_at` = now. 200 the Project.
- `deleteProject` — `DELETE /api/v1/projects/{projectId}` (P-2). 404 → in one transaction delete the row (Columns cascade; Tasks cascade from 011 on) and rewrite the remaining Projects' positions to `0..n-1` in their old order. 204.
- `moveProject` — `POST /api/v1/projects/{projectId}/move` (P-2, P-5). Checks in this order: Project exists (404) → `placement` `after` without `afterProjectId` → 400 `errors.afterProjectId = required` → anchor that is not another existing Project (unknown id, or the moved Project itself) → 409 `anchor_not_found`. `start`/`end` ignore `afterProjectId`. Rewrite all positions to `0..n-1` in one transaction; `updated_at` does not change. 200: all Projects by position.

`placeID(ids []int64, moved int64, placement apigen.Placement, afterID *int64) ([]int64, error)`: `ids` is the target scope in order **without** `moved`; returns a new slice with `moved` at index 0 (`apigen.PlacementStart`), at the end (`PlacementEnd`), or right after `*afterID` (`PlacementAfter`). `after` with nil `afterID` → `errAnchorRequired`; `afterID` not in `ids` → `errAnchorNotFound`. Callers map `errAnchorRequired` to 400 with their anchor field name and `errAnchorNotFound` to 409 `anchor_not_found`.

`(*Server).inTx(ctx context.Context, fn func(q *store.Queries) error) error`: `BeginTx` on the `*sql.DB` the 006 `Server` keeps (the DSN's `_txlock=immediate` makes it `BEGIN IMMEDIATE`, A-6), `fn(s.q.WithTx(tx))`, commit on nil, rollback otherwise.

### Database

`internal/db/migrations/00003_projects_columns.sql` (goose annotation, then the DDL verbatim from data-model.md):

```sql
-- +goose Up
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT    NOT NULL,
  name_key    TEXT    NOT NULL UNIQUE,
  description TEXT    NOT NULL DEFAULT '',
  color       TEXT    NOT NULL DEFAULT 'blue'
              CHECK (color IN ('blue','cyan','teal','green','yellow','orange','red','grape')),
  position    INTEGER NOT NULL,
  created_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL
);

CREATE TABLE columns (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name       TEXT    NOT NULL,
  name_key   TEXT    NOT NULL,
  is_final   INTEGER NOT NULL DEFAULT 0 CHECK (is_final IN (0, 1)),
  position   INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE (project_id, name_key)
);
CREATE INDEX columns_project ON columns(project_id, position);
```

`internal/db/queries/projects.sql`:

| Name | Kind | SQL |
|---|---|---|
| `ListProjects` | `:many` | `SELECT * FROM projects ORDER BY position` |
| `GetProject` | `:one` | `SELECT * FROM projects WHERE id = ?` |
| `GetProjectIDByNameKey` | `:one` | `SELECT id FROM projects WHERE name_key = ?` |
| `CountProjects` | `:one` | `SELECT COUNT(*) FROM projects` |
| `InsertProject` | `:one` | `INSERT INTO projects (name, name_key, description, color, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING *` |
| `UpdateProject` | `:one` | `UPDATE projects SET name = ?, name_key = ?, description = ?, color = ?, updated_at = ? WHERE id = ? RETURNING *` |
| `SetProjectPosition` | `:exec` | `UPDATE projects SET position = ? WHERE id = ?` |
| `DeleteProject` | `:exec` | `DELETE FROM projects WHERE id = ?` |

`internal/db/queries/columns.sql`: `InsertColumn :one` — `INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING *`.

### UI

Routes: `/projects/:projectId` → `BoardPage`; `/` → `ProjectsHome` (keeps the route's `handle.titleKey`): `NoProjectsState` when `listProjects` returns `[]`, nothing while it is pending, failed or non-empty (023 replaces the element with the Agenda page). Frames (brief §13): `13-agenda-no-projects` (sidebar and empty state only; «Новая задача» is 014), `33-board-project-menu`, `40-project-new`, `41-project-delete`; sidebar of every frame (brief 6.1).

Strings (add to `ru.ts`; reuse 003's `nav.projects` «Проекты» and `nav.newProject` «Проект»; `nav.menu` «Меню» stays the Burger label only, D2):

| Key | String | Source |
|---|---|---|
| `common.actions` | «Действия» | brief §12.2 (aria-label and Tooltip of every ⋯; created here, reused by 012, 014, 015, 021, 023; D2) |
| `common.save` | «Сохранить» | P-2 |
| `common.cancel` | «Отмена» | brief §12.2 |
| `common.delete` | «Удалить» | brief 9.7 |
| `projects.newTitle` | «Новый проект» | P-2 |
| `projects.edit` | «Редактировать проект» | P-2 (menu item and edit title) |
| `projects.name` | «Название» | P-2 |
| `projects.description` | «Описание» | P-2 |
| `projects.color` | «Цвет» | P-2 |
| `projects.create` | «Создать» | P-2 |
| `projects.nameTaken` | «Проект с таким названием уже есть» | brief §12.2 (D4) |
| `projects.archive` | «Архив» | P-2 |
| `projects.delete` | «Удалить проект» | P-2 |
| `projects.deleteTitle` | «Удалить проект?» | brief §12.2 |
| `projects.deleteText` | «Проект, его задачи, записи времени и вложения будут удалены навсегда.» | brief §12.2 |
| `projects.deleteConfirmLabel` | «Введите название проекта» | brief §12.2 |
| `projects.empty` | «Проектов пока нет» | P-2 |
| `projects.createProject` | «Создать проект» | P-2 |
| `projects.colors.blue` … `grape` | «Синий», «Голубой», «Бирюзовый», «Зелёный», «Жёлтый», «Оранжевый», «Красный», «Фиолетовый» | brief §12.2 |

Other messages come from the 006 dictionary (brief §12.2, D3) through `web/src/api/errors.ts`: `fieldErrorMessage(code)` for field errors, `errorMessage(error)` for notifications.

Shared drag & drop sensors (`web/src/lib/dnd.ts`; A-14.8, brief §2, D10): `export const KEYBOARD_CODES = { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }` (exactly these; never Enter) and `useDndSensors()` = `useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }), useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates, keyboardCodes: KEYBOARD_CODES }))`. 012 (Columns) and 014 (Cards) use the same hook.

Components:

- `ProjectNavList` (props `onNavigate?: () => void`, called after a click so the mobile Drawer closes; 003's `Sidebar` passes its own `onNavigate`): section label «Проекты» (`nav.projects`, 003 style), one Mantine `NavLink` per Project (`component={RouterNavLink}` from `react-router`, `to="/projects/<id>"`, no `end`, so `aria-current="page"` and the active style hold on the Board and on `/projects/<id>/archive`): `leftSection` = 8 px dot (`ColorSwatch` size 8, color `var(--mantine-color-<color>-6)`, `withShadow={false}`), label = name (one line, ellipsis), `rightSection` = `Badge` size sm, variant filled, color red, `circle` when `overdueCount < 10`, hidden when 0. Last item: `NavLink component="button"` «Проект» (`nav.newProject`) with Lucide `Plus` 16, `c="dimmed"`, opens `ProjectModal` in create mode (wired in Part D; until then it stays 003's disabled item).
- `ProjectNavList` states: `listProjects` pending → label and «+ Проект» only; error → label and «+ Проект» only, plus one `notifications.show({ color: 'red', message: errorMessage(error) })`; `[]` → label and «+ Проект».
- Drag & drop (A-14.8, D10, desktop only): `DndContext` with `useDndSensors()` and `closestCenter`, `SortableContext` + `verticalListSortingStrategy`; each Project item uses `useSortable({ id, disabled: !isDesktop })` with `isDesktop = useMediaQuery('(min-width: 48em)')`; the anchor is the drag source and its own activator node (`setNodeRef` and `setActivatorNodeRef` on it, no handle); spread `listeners` and `attributes` without `role` so the link keeps its role. Space picks up and drops, Esc cancels, Enter follows the link (brief 6.1). `onDragEnd` → `computeMove` → `useMoveProjectOptimistic`.
- `computeMove(ids: number[], activeId: number, overId: number): { order: number[]; placement: 'start' | 'after'; afterId?: number } | null` — `null` when nothing moves; new index 0 → `start`; otherwise `after` the id now before it (`afterId`). The caller maps `afterId` to `afterProjectId`; 012 reuses it for Columns (`afterColumnId`).
- `useMoveProjectOptimistic()` wraps `useMoveProject`: `onMutate` cancels and snapshots `getListProjectsQueryKey()` and writes the new order; `onError` restores the snapshot and calls `notifications.show({ color: 'red', message: errorMessage(error) })`; `onSuccess` writes the returned list; `onSettled` invalidates the key (A-14.3).
- `ProjectModal` (props `opened`, `onClose`, `project?: Project`; Mantine `Modal` size md, title «Новый проект» or «Редактировать проект»; `@mantine/form`): «Название» `TextInput` (required, `data-autofocus`), «Описание» `Textarea` (`autosize`, `minRows={3}`, `maxRows={6}`), «Цвет»: 8 `ColorSwatch` (24 px, 8 px apart, P-2 order, shade 6, `component="button"`, `aria-label` and `Tooltip` = the color name, the selected one holds Mantine `CheckIcon` size 12 in white); create defaults: empty fields, `blue`. Footer: «Отмена» (default) then «Создать» / «Сохранить» (filled, `loading` while pending). The action button stays disabled while the trimmed name is empty, and an empty name shows no error (brief 9.1). Client validation on submit (trimmed): name over 60 or description over 2000 → `fieldErrorMessage('too_long')` under the field, no request. 400 `fieldErrors` → `form.setErrors` on `name` / `description` with `fieldErrorMessage(code)`; 409 `name_taken` → «Проект с таким названием уже есть» (`projects.nameTaken`) under «Название» (D4); other errors → `notifications.show({ color: 'red', message: errorMessage(error) })`. Create success: invalidate `listProjects`, close, navigate to `/projects/<new id>` (decision). Edit success: send only changed fields, invalidate `listProjects`, `getProject(id)`, `getBoard(id)`, close.
- `BoardPage`: `useGetProject(projectId)`; renders into the header via 003's `HeaderTitle`: `PageTitle` with the Project name, then `ProjectMenu` 4 px after it. States: pending → empty title, empty main; 404 → the 003 `NotFoundPage` content and no title; any other error → empty title, empty main (012 adds the skeleton and the error state); loaded → title + menu, empty main (012 adds the canvas).
- `ProjectMenu` (props `project: Project`; brief 9.5): `ActionIcon` 28 px (Lucide `Ellipsis` 16) with `aria-label` and Mantine `Tooltip` «Действия» (`common.actions`, D2) + `Menu` width 220, `position="bottom-start"` (the brief 9.5 exception), item icons 16 dimmed: «Редактировать проект» (`Pencil`) opens `ProjectModal` in edit mode; «Архив» (`Archive`) navigates to `/projects/<id>/archive`; `Menu.Divider`; «Удалить проект» (`Trash`, `color="red"`) opens `DeleteProjectModal`.
- `DeleteProjectModal` (brief 9.7; `Modal` size sm): title «Удалить проект?»; text «Проект, его задачи, записи времени и вложения будут удалены навсегда.»; `TextInput` label «Введите название проекта», placeholder = the name; footer «Отмена», «Удалить» (filled red, `loading` while pending) enabled only when `value.trim() === project.name`. Success: remove `getProject(id)` and `getBoard(id)` from the cache, invalidate `listProjects` and `agenda`, navigate to `/` when the current path starts with `/projects/<id>`, close. Error → `notifications.show({ color: 'red', message: errorMessage(error) })`.
- `NoProjectsState`: Mantine `EmptyState`, Lucide `FolderPlus` 24 dimmed, title «Проектов пока нет», Button «Создать проект» (filled, `Plus`) opening `ProjectModal`.
- `ProjectsHome`: `useListProjects()`; `data?.length === 0` → `NoProjectsState`; otherwise `null`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Project API without move | 1–8 | AC-1–AC-6 | 7 (≈ 500 lines) |
| B — `moveProject` | 9–12 | AC-7, AC-8 | 5 (≈ 250 lines) |
| C — sidebar Project list | 13–19 | AC-9, AC-10 | 9 (≈ 450 lines) |
| D — dialogs, Board header, no-Projects state | 20–28 | AC-11–AC-14 | 11 (≈ 550 lines) |

- After A: the five Project operations answer for real (`MoveProject` still 501); the web is unchanged; verify is green.
- After B: all six operations work; verify is green.
- After C: the sidebar lists Projects with badges and reorders them by drag & drop; «+ Проект» is still 003's disabled item; verify is green.
- After D: the modal, the Board header with the Project ⋯ menu, the delete dialog and the no-Projects state work; verify is green.

## Steps

1. Create `internal/db/migrations/00003_projects_columns.sql` with the block above.
2. Create `internal/db/queries/projects.sql` and `internal/db/queries/columns.sql` with the queries above.
3. Run `go tool task gen` (regenerates `internal/db/store`).
4. Create `internal/httpapi/tx.go` with `inTx`.
5. Delete `ListProjects`, `CreateProject`, `GetProject`, `UpdateProject`, `DeleteProject` from `internal/httpapi/stubs.go`.
6. Create `internal/httpapi/projects.go`: the five strict-server methods, `checkProjectFields`, `toAPIProject(p store.Project, overdue int32) apigen.Project`, and `var defaultColumns = []struct{ name string; final bool }{{"Сделать", false}, {"В работе", false}, {"Готово", true}}`; list answers are `make`d, never nil.
7. Create `internal/httpapi/projects_test.go` (package `httpapi_test`) with `TestCreateProject`, `TestProjectNameTaken`, `TestListAndGetProjects`, `TestUpdateProject`, `TestDeleteProject`; read Columns with direct SQL on `a.db`.
8. Run Verify lines 1–2, then line 9 (`go tool task verify`); commit Part A.
9. Create `internal/httpapi/placement.go` with `placeID` and the two errors; create `internal/httpapi/placement_test.go` (package `httpapi`) with `TestPlaceID`.
10. Delete `MoveProject` from `internal/httpapi/stubs.go`; add `MoveProject` to `internal/httpapi/projects.go`.
11. Add `TestMoveProject` to `internal/httpapi/projects_test.go`.
12. Run Verify line 3, then line 9; commit Part B.
13. In `web/`, if `web/package.json` lacks them, run `npm install --save-exact @dnd-kit/core@6.3.1 @dnd-kit/sortable@10.0.0 @dnd-kit/utilities@3.2.2`.
14. Add `common.actions`, `common.cancel`, `common.save`, `common.delete` and the `projects.*` strings to `web/src/i18n/ru.ts` (all of them now, so Part D adds no key).
15. Create `web/src/lib/dnd.ts`.
16. Create `web/src/features/projects/reorder.ts` and `web/src/features/projects/reorder.test.ts`.
17. Create `web/src/features/projects/ProjectNavList.tsx`; in `web/src/components/AppShell/Sidebar.tsx`, replace the placeholder label and the disabled «+ Проект» with `<ProjectNavList onNavigate={onNavigate} />` (the navbar and the Drawer both render `Sidebar`); keep the disabled «+ Проект» inside `ProjectNavList` until Step 23. In `web/src/test/msw/handlers.ts`, add to `defaultHandlers` `http.get('/api/v1/projects', () => HttpResponse.json([]))`: every route test renders `Sidebar`, which now calls `listProjects` (MSW runs with `onUnhandledRequest: 'error'`).
18. Create `web/src/features/projects/ProjectNavList.test.tsx` with `renderRoute` from `web/src/test/render.tsx` (D9) and MSW handlers for `listProjects`, `moveProject` and `getProject`.
19. Run Verify lines 4–5 and 8, then line 9; commit Part C.
20. Create `web/src/features/projects/ProjectModal.tsx`.
21. Create `web/src/features/projects/DeleteProjectModal.tsx` and `web/src/features/projects/ProjectMenu.tsx`.
22. Create `web/src/features/projects/NoProjectsState.tsx` and `web/src/features/projects/ProjectsHome.tsx`.
23. In `web/src/features/projects/ProjectNavList.tsx`, make «+ Проект» an enabled button that opens `ProjectModal` in create mode; in `web/src/components/AppShell/AppLayout.test.tsx`, change "sidebar items" (003 AC-7) to expect «Проект» as an enabled button (no `aria-disabled`).
24. Create `web/src/features/board/BoardPage.tsx`.
25. In `web/src/router.tsx`, route `/projects/:projectId` to `BoardPage` and `/` to `ProjectsHome`, keeping each route's `handle`.
26. Create `web/src/features/projects/ProjectModal.test.tsx` and `web/src/features/projects/ProjectMenu.test.tsx` with `renderRoute` (D9) and MSW handlers for the six operations.
27. Run Verify lines 6–8, then line 9.
28. Take the screenshots of AC-14, write the Report, commit Part D.

## Acceptance criteria

- AC-1: `createProject` with name `"  Дом  "` returns 201 with name «Дом», color `blue`, position = previous count, `overdueCount` 0; the DB holds Columns «Сделать», «В работе», «Готово» at positions 0, 1, 2 with `is_final` 0, 0, 1. Proof: `internal/httpapi/projects_test.go` `TestCreateProject/default_columns`.
- AC-2: names are unique ignoring case, Cyrillic included: after «Дом», «ДОМ» and «дом» give 409 `name_taken`; renaming «Дом» to «дом» succeeds; renaming another Project to «ДОМ» gives 409. Proof: `TestProjectNameTaken`.
- AC-3: `""` and `"   "` give `errors.name = required`; 61 Cyrillic characters give `too_long`; 60 are accepted; a 2001-character description gives `errors.description = too_long`; color `pink` gives 400 `errors.color = invalid_format`. Proof: `TestCreateProject/validation`.
- AC-4: `listProjects` returns `[]` on an empty DB and Projects by position otherwise; `getProject` of an unknown id gives 404. Proof: `TestListAndGetProjects`.
- AC-5: `updateProject` merges (only `color` changes; `description: ""` clears; `{}` changes nothing and keeps `updatedAt`; a change sets `updatedAt` to the fake-clock ms). Proof: `TestUpdateProject`.
- AC-6: deleting the middle of three Projects gives 204, removes its Columns, and leaves positions 0 and 1 in the old order; unknown id gives 404. Proof: `TestDeleteProject`.
- AC-7: `moveProject` with `start`, `end` and `after` returns all Projects in the new order with dense positions; `after` without `afterProjectId` gives 400 `errors.afterProjectId = required`; the moved Project or an unknown id as anchor gives 409 `anchor_not_found`; unknown Project gives 404. Proof: `TestMoveProject`.
- AC-8: `placeID` handles start, end, after first, after last, missing anchor and unknown anchor. Proof: `internal/httpapi/placement_test.go` `TestPlaceID`.
- AC-9: `computeMove` returns `null` for no move, `start` for index 0, `after` with the preceding id otherwise. Proof: `web/src/features/projects/reorder.test.ts` "computes placements".
- AC-10: the sidebar lists Projects in order with dots, a badge only when `overdueCount > 0`, `aria-current="page"` on the item on `/projects/<id>` and `/projects/<id>/archive`; Enter on a focused Project item navigates to its Board (no drag starts); a failed `moveProject` (409) restores the order and shows the `anchor_not_found` message «Порядок изменился, повторите действие» in a notification. Proof: `web/src/features/projects/ProjectNavList.test.tsx` "lists projects with badges and active state", "enter opens the project", "rolls back a failed move".
- AC-11: «Проект» opens «Новый проект» with blue selected and «Создать» disabled while the name is empty or blank; «Создать» posts `{ name, description, color }` and navigates to the new Board; 409 `name_taken` shows «Проект с таким названием уже есть» under «Название»; a 400 with `errors.name = too_long` shows «Слишком длинное значение» under «Название»; edit mode is prefilled and «Сохранить» sends only changed fields. Proof: `web/src/features/projects/ProjectModal.test.tsx` "creates a project", "validates and shows server errors", "edits a project".
- AC-12: with no Projects, `/` shows «Проектов пока нет» and «Создать проект» opens the modal. Proof: `ProjectModal.test.tsx` "no projects state".
- AC-13: `/projects/<id>` shows the Project name as the page heading and a ⋯ button named «Действия»; an unknown id shows «Страница не найдена»; the ⋯ menu shows «Редактировать проект», «Архив», «Удалить проект»; «Архив» navigates to `/projects/<id>/archive`; «Удалить» stays disabled until the exact name is typed, then sends DELETE and navigates to `/`. Proof: `web/src/features/projects/ProjectMenu.test.tsx` "board header and not found", "project menu and delete".
- AC-14 (visual): the Report contains screenshots matching frames `13-agenda-no-projects`, `33-board-project-menu`, `40-project-new` and `41-project-delete` (desktop light; Projects «Дом» (teal), «Работа» (blue), «Ремонт» (orange) created by hand through the UI, D15: `seed` is task 028).

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN='TestCreateProject|TestProjectNameTaken|TestListAndGetProjects|TestUpdateProject|TestDeleteProject'
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestPlaceID|TestMoveProject'
go tool task test:web:one FILE=src/features/projects/reorder.test.ts
go tool task test:web:one FILE=src/features/projects/ProjectNavList.test.tsx
go tool task test:web:one FILE=src/features/projects/ProjectModal.test.tsx
go tool task test:web:one FILE=src/features/projects/ProjectMenu.test.tsx
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task verify
```

After Part A: lines 1–2, then 9. After Part B: line 3, then 9. After Part C: lines 4–5 and 8, then 9. After Part D: lines 6–8, then 9.

## Definition of Done

Global DoD in AGENTS.md, plus:

- The six Project operations no longer return 501; every response carries `overdueCount: 0`.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).
- Every ⋯ of this task has `aria-label` and `Tooltip` «Действия» (`common.actions`, D2); the drag & drop sensors come only from `web/src/lib/dnd.ts`.

## Notes for the worker

- Work the Parts in order without asking (D1); each Part is one commit and ends with a green `go tool task verify`.
- `strings.ToLower` folds Cyrillic; SQLite `lower()` does not (data-model.md): compute `name_key` only in Go. The `UNIQUE` on `name_key` is a safety net; check with `GetProjectIDByNameKey` inside the transaction and answer 409 yourself.
- The default Column names are data, not UI copy, so they live in Go; A-14.9 covers only `web/src`.
- sqlc 1.31.1 (SQLite) returns `int64` for `COUNT(*)` and `is_final`; convert to `int32`/`bool` in `toAPIProject` and later builders. `sql.ErrNoRows` from `GetProject` means 404.
- With `_txlock=immediate` every `BeginTx` takes the write lock: keep reads that do not need it outside `inTx`.
- dnd-kit 6.3.1: `useSortable` `attributes` contain `role="button"` and `tabIndex`; on an `<a>` drop the `role`. The default `KeyboardSensor` codes start a drag on Enter and call `preventDefault`, so the link would never open: always pass `KEYBOARD_CODES` (brief §2, §15). With `setActivatorNodeRef` set, the sensor ignores keys whose target is not the activator node. Keyboard dragging in jsdom has zero-size rects, so test the order logic through `computeMove` and the rollback through `useMoveProjectOptimistic` (`renderHook` with the same `QueryClient` as the rendered list), not through simulated drags.
- user-event 14.6.7 turns Enter on a focused `<a href>` into a click; "enter opens the project" checks the router location afterwards.
- React Router 8.4.0: import `NavLink`, `useNavigate`, `useParams` from `react-router` (`react-router-dom` no longer exists). The sidebar sits in the layout route: the `NavLink` active state comes from the URL, not from `useParams`.
- Tests render through `renderRoute` / `renderWithProviders` of `web/src/test/render.tsx` (D9): notifications and confirm modals show without extra providers. Mantine keeps notifications in a module store: call `notifications.clean()` in `afterEach` of files that assert them.
- Mantine 9.7.2 `Modal size="sm"` is 380 px and `"md"` 440 px (brief 9.1). Do not use `modals.openConfirmModal` for the delete dialog: its confirm button must follow the typed text.
- Windows: close every DB handle in `t.Cleanup`.
- Do not add the Board canvas, Column menus or the «Новая задача» button here.
