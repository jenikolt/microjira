# 022 — Move a Task to another Project

## Context

P-14 lets the Owner move a Task to another Project from the Card ⋯ menu and the Task modal ⋯ menu, through a dialog with «Проект» and «Колонка»; the Task goes to the end of the target Column, Completed state follows P-6, and its Time entries and Attachments go with it. Earlier tasks provide: 010 — the Project lookup query, `useListProjects` / `getListProjectsQueryKey`, `(*Server).inTx`; 011 — `completionOnMove(fromFinal, toFinal bool, completedAt, archivedAt sql.NullInt64, now int64)` in `internal/httpapi/completion.go`, queries `GetColumn` and `CountColumnTasks` (Archived included), test fixtures `insertTask` / `readTask`; 013 — the one Go function that builds `apigen.Task` (`internal/httpapi/tasks.go`) and live `listProjects.overdueCount`; 014 — the Card ⋯ menu `web/src/features/board/CardMenu.tsx`; 015 — the Task modal, its ⋯ menu and breadcrumb; 017 / 018 — the `attachments` and `time_entries` tables (rows reference `task_id`, so they move with the Task without any write); 021 — `ShiftTasksAfterPosition` and «В архив» in the same menu group (when done). This task adds `moveTaskToProject`, the dialog and the two menu entries. Later tasks: 030 checks the Card menu on touch layouts, 031 adds `Ctrl+Enter`, 032 covers the screenshots.

## Goal

The Owner can move a non-Archived Task to the end of a chosen Column of another Project.

## Dependencies

- 015, 017, 018 (planner decision D14: the 017 and 018 tables prove P-14 "Time entries and Attachments move with the Task"). 021 is not a dependency; its parts are used only when it is already done (see Database and Menus). Assumed facts:
  - `internal/httpapi/problem.go` (006) has typed errors for 404 `not_found`, 409 `task_archived` and 400 `validation_failed` with a field-code map.
  - Test harness `newTestAPI(t)` with `do(method, path, body)`, `clock *clock.Fake`, `db *sql.DB`.
  - Web: orval hooks `useMoveTaskToProject`, `useListProjects`, `useGetBoard`, keys `getGetTaskQueryKey`, `getGetBoardQueryKey`, `getGetAgendaQueryKey`, `getListProjectsQueryKey`, `getGetTimesheetQueryKey`; the error-message helper of `web/src/api/errors.ts` (006); `renderWithProviders` / `renderRoute` in `web/src/test/render.tsx` (003) and the MSW `server` in `web/src/test/msw/server.ts` (006); strings «Проект», «Колонка», «Переместить», «Отмена» from 010/014/015.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Operation `moveTaskToProject` (P-6, P-11, P-14).
- Dialog «Переместить в проект» (brief 9.9) with the P-14 defaults.
- Menu entry «Переместить в проект…» in the Card ⋯ menu (brief 9.3) and the Task modal ⋯ menu (brief 8.1), hidden for Archived Tasks.

## Out of scope

- «В архив» and the Archived Task modal — 021.
- Agenda and its badge — 023.
- Mobile Board specifics (inline Column list in the Card menu) — 030.
- `Ctrl+Enter` submit helper — 031; screenshots — 032.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/move_to_project.sql` | create | queries below |
| `internal/httpapi/move_to_project.go` | create | `(*Server).MoveTaskToProject` |
| `internal/httpapi/move_to_project_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete the `MoveTaskToProject` stub (006) |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/task/moveToProjectDefaults.ts` | create | `otherProjects`, `defaultTargetColumnId` |
| `web/src/features/task/moveToProjectDefaults.test.tsx` | create | unit tests |
| `web/src/features/task/MoveToProjectDialog.tsx` | create | the dialog |
| `web/src/features/task/MoveToProjectDialog.test.tsx` | create | dialog and menu tests (MSW) |
| `web/src/features/board/CardMenu.tsx` | modify | menu entry |
| `web/src/features/task/TaskModal.tsx` | modify | menu entry |

Generated (do not edit): `internal/db/store/move_to_project.sql.go` (sqlc).

## Contracts

### API

`moveTaskToProject` — `POST /api/v1/tasks/{taskId}/move-to-project`, body `api/openapi.yaml#/components/schemas/MoveTaskToProjectRequest` (`projectId`, `columnId`, both required), 200 `#/components/schemas/Task` (P-6, P-11, P-14).

- The 006 request validator answers a missing `projectId` or `columnId` (400, field code `required`).
- Checks in this order, inside one `s.inTx` transaction:
  1. `GetTaskForProjectMove(taskId)`; no row → 404 `not_found`.
  2. `archived_at` set → 409 `task_archived`.
  3. Target Project (010 lookup) missing → 404 `not_found`.
  4. Target Column (`GetColumn`) missing → 404 `not_found`.
  5. Column of another Project → 400 `validation_failed` with `errors.columnId = invalid_format` (the field code 011 uses for a foreign `targetColumnId`).
- Move:
  1. `ShiftTasksAfterPosition(source column, source position)` closes the gap.
  2. `n = CountColumnTasks(target column)`; new Position = `n` when the target Column differs from the source Column, else `n − 1`.
  3. `completedAt, archivedAt = completionOnMove(source is_final, target is_final, completed_at, archived_at, now)`: non-Final → Final sets now; Final → Final keeps `completedAt`; → non-Final clears it.
  4. `MoveTaskToProjectRow` writes `project_id`, `column_id`, Position, both timestamps, `version + 1`, `updated_at = now`.
- Nothing else changes: Title, Description, Deadline (`deadline_at` stays: same Owner time zone), Estimate, Muted, checklist counts. Time entries and Attachments keep their `task_id`; Attachment files stay at `attachments/<taskId>/<id>.<ext>` (A-5), so no file is touched.
- The target may be the Task's own Project (the dialog never offers it): the Task then goes to the end of the chosen Column of that Project with the same rules. A request always writes and bumps `version`.
- 200: the full Task built by the 013 builder (new `projectId`, `projectName`, `projectColor`, `columnId`, `columnName`, `columnIsFinal`, `hasFinalColumn`, Position). Other codes: 401 `unauthorized`, 500 `internal`.

### Database

No migration. Create `internal/db/queries/move_to_project.sql`:

```sql
-- name: GetTaskForProjectMove :one
SELECT t.id, t.project_id, t.column_id, t.position, t.completed_at, t.archived_at,
       c.is_final AS column_is_final
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE t.id = ?;

-- name: MoveTaskToProjectRow :exec
UPDATE tasks
SET project_id = sqlc.arg(project_id), column_id = sqlc.arg(column_id), position = sqlc.arg(position),
    completed_at = sqlc.arg(completed_at), archived_at = sqlc.arg(archived_at),
    version = version + 1, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);
```

`ShiftTasksAfterPosition` comes from 021 (`internal/db/queries/archive.sql`). If 021 is not done, add it to `move_to_project.sql` with exactly this text (021 then reuses it):

```sql
-- name: ShiftTasksAfterPosition :exec
UPDATE tasks SET position = position - 1
WHERE column_id = sqlc.arg(column_id) AND position > sqlc.arg(position);
```

Reused from 011: `GetColumn`, `CountColumnTasks`.

### UI

No new route. Frames (brief §13): `58-task-move-project` («Проект» «Дом», «Колонка» «Сделать», «Отмена», «Переместить», opened from the «Написать ТЗ на лендинг» modal on «Работа»), `29-board-card-menu` (the item in the Card menu).

Strings (add to `ru.ts`; reuse an existing key with the same text and meaning — «Проект» (014 «Новая задача» dialog), «Колонка» (015), «Переместить» (014 Card menu), «Отмена»):

| Key | String | Source |
|---|---|---|
| `task.moveToProject` | «Переместить в проект…» | P-5, P-14 (menu item; «…» is U+2026) |
| `task.moveToProjectTitle` | «Переместить в проект» | brief §12.2 (dialog title) |

`moveToProjectDefaults.ts` (no Cyrillic):

- `otherProjects(projects: Project[], currentProjectId: number): Project[]` — every Project except the current one, by `position` ascending.
- `defaultTargetColumnId(columns: Column[], completed: boolean): number | null` — Columns by `position`; `completed` and at least one `isFinal` → the first Final column; else the first Column; no Columns → `null` (P-14).

`MoveToProjectDialog` (brief 9.9), props `{ taskId: number; projectId: number; completed: boolean; onClose: () => void; onMoved?: (task: Task) => void }`; the parent mounts it only while open (`{open && <MoveToProjectDialog … />}`), so no hidden instance runs queries:

- Mantine `Modal` `opened`, size md (440), title «Переместить в проект», inside a `<form>` whose submit sends the request.
- «Проект»: `Select`, `allowDeselect={false}`, data = `otherProjects(useListProjects().data, projectId)` (`value` = `String(id)`, `label` = name); default = the first entry (brief 9.9 decision).
- «Колонка»: `Select`, `allowDeselect={false}`, data = `useGetBoard(targetProjectId).data.columns` in Board order; default = `defaultTargetColumnId(columns, completed)`; recomputed whenever «Проект» changes; `disabled` while the target Board loads.
- Footer, 8 px apart at the right: «Отмена» (variant default) closes; «Переместить» (filled, `type="submit"`, `loading` while pending, disabled until both values are set).
- Submit → `moveTaskToProject({ taskId, data: { projectId, columnId } })`. Success: `setQueryData(getGetTaskQueryKey(task.id), task)`; invalidate `getGetBoardQueryKey(<old projectId>)`, `getGetBoardQueryKey(task.projectId)`, `getGetAgendaQueryKey()`, `getListProjectsQueryKey()` (Overdue badges move with the Task, A-14.3), and `getGetTimesheetQueryKey()` (prefix, every week: Timesheet rows show the Task's Project, P-9; record this under Decisions next to A-14.3); `onClose()`; `onMoved?.(task)`. Error: `notifications.show` with the 006 message for the code; the dialog stays open; on 404 or 409 also invalidate `getGetTaskQueryKey(taskId)` and the old Board.

Menus:

- Card ⋯ menu (brief 9.3): `Menu.Item` «Переместить в проект…», Lucide `FolderInput` 16 dimmed, first item of the group after «Выше» / «Ниже»: add `Menu.Divider` + the item; if 021's «В архив» group exists, insert the item before «В архив» in it. Disabled when `otherProjects(...)` is empty (brief 9.1: items that cannot act are disabled). Click → open the dialog with `completed = card.completedAt !== null`. Cards on the Board are never Archived.
- Task modal ⋯ menu (brief 8.1): the same item as the first item, before «В архив»; rendered only when `task.archivedAt === null` (P-14); disabled like the Card item. After success the modal stays open with the returned Task, so the breadcrumb shows the new «Проект / Колонка».
- Both menus: render the group's `Menu.Divider` only when the group holds at least one item («Переместить в проект…» or 021's «В архив»); never render two dividers in a row or a divider as the first item.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–5 | AC-1–AC-6 | 4 (≈ 380 lines) |
| B — web | 6–12 | AC-7–AC-12 | 7 (≈ 450 lines) |

- After A: `moveTaskToProject` works and is tested; no UI entry yet; `go tool task verify` is green. Commit A.
- After B: the dialog and both menu entries work; screenshots and the Report are done; `go tool task verify` is green. Commit B and set the status to `review`.

## Steps

1. Create `internal/db/queries/move_to_project.sql` (add `ShiftTasksAfterPosition` only if `internal/db/queries/archive.sql` does not define it); run `go tool task gen`.
2. Delete the `MoveTaskToProject` stub from `internal/httpapi/stubs.go` (006).
3. Create `internal/httpapi/move_to_project.go` with `func (s *Server) MoveTaskToProject(ctx context.Context, req apigen.MoveTaskToProjectRequestObject) (apigen.MoveTaskToProjectResponseObject, error)` implementing Contracts → API.
4. Create `internal/httpapi/move_to_project_test.go` with `TestMoveTaskToProject` and the subtests of the acceptance criteria. Build Projects with `createProject`, Tasks with `createTask` (or `insertTask` where Positions matter), Deadlines with `updateTask`, Time entries with `createTimeEntry`, and one Attachment row with a direct `INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at) VALUES (?, 'a.png', 'image/png', 'png', 1, 1, 1, 1)`; Archived Tasks with `insertTask` (`CompletedAt` and `ArchivedAt` set, in the Final column).
5. Run Verify lines 1–2 until they pass, then `go tool task verify` (end of Part A).
6. Add the strings to `web/src/i18n/ru.ts`.
7. Create `web/src/features/task/moveToProjectDefaults.ts` and `web/src/features/task/moveToProjectDefaults.test.tsx`.
8. Create `web/src/features/task/MoveToProjectDialog.tsx`.
9. Add the menu entry to `web/src/features/board/CardMenu.tsx` with local `useState` for the dialog.
10. Add the menu entry to `web/src/features/task/TaskModal.tsx` with local `useState` for the dialog.
11. Create `web/src/features/task/MoveToProjectDialog.test.tsx` (render through 003's `renderWithProviders` / `renderRoute`, D9; MSW handlers via `server.use` for `listProjects` with the seed Projects «Дом», «Работа», «Ремонт» in this order, `getBoard` per Project with the seed Columns of `docs/spec/seed.md`, `moveTaskToProject`, `getTask`).
12. Run Verify lines 3–6, then `go tool task verify` (end of Part B); take the screenshots of AC-12; write the Report.

## Acceptance criteria

- AC-1: moving Task X (Position 0 of «Сделать» in Project A, next to Y at Position 1) to «Сделать» of Project B (2 Tasks) returns 200 with B's id, the target `columnId`, Position 2, `version` + 1; Y gets Position 0 with unchanged `version`; `getBoard(A)` lacks X and `getBoard(B)` lists it last. Proof: `internal/httpapi/move_to_project_test.go` `TestMoveTaskToProject/moves_to_end_of_target_column`.
- AC-2: non-Final → Final sets `completedAt` to the fake-clock ms; Final → Final keeps the old `completedAt`; Final → non-Final clears it; non-Final → non-Final keeps `null`. Proof: `TestMoveTaskToProject/completion_follows_p6`.
- AC-3: after the move `listTimeEntries` still returns the Task's entry, the Task has `spentMinutes` 30 and `attachmentCount` 1, and `listAttachments` returns the Attachment. Proof: `TestMoveTaskToProject/time_entries_and_attachments_move_with_task`.
- AC-4: a target Column of the Task's own Project puts it last there; its own Column puts it last in that Column with dense Positions. Proof: `TestMoveTaskToProject/same_project_moves_to_end`.
- AC-5: an Archived Task gives 409 `task_archived`; unknown Task, Project or Column give 404 `not_found`; a Column of a third Project gives 400 with `errors.columnId = invalid_format`; a body without `columnId` gives 400 with `errors.columnId = required`. Proof: `TestMoveTaskToProject/archived_task_gives_409`, `TestMoveTaskToProject/errors`.
- AC-6: moving an Overdue Task from A to B lowers A's `overdueCount` by 1 and raises B's by 1 in `listProjects`. Proof: `TestMoveTaskToProject/overdue_counts_follow_task`.
- AC-7: `otherProjects` drops the current Project and keeps `position` order; `defaultTargetColumnId` gives the first Column for a non-Completed Task, the first Final column («Готово», not «Отменено», for «Работа») for a Completed Task, the first Column when the target has no Final column, and `null` for no Columns. Proof: `web/src/features/task/moveToProjectDefaults.test.tsx` "other projects and default column".
- AC-8: opened for «Написать ТЗ на лендинг» (Project «Работа», not Completed) the dialog shows «Переместить в проект», «Проект» «Дом» and «Колонка» «Сделать» (frame 58). Proof: `web/src/features/task/MoveToProjectDialog.test.tsx` "defaults to the first other project and its first column".
- AC-9: for a Completed Task with target «Работа» the Column default is «Готово»; choosing another Project resets «Колонка» to that Project's default. Proof: `MoveToProjectDialog.test.tsx` "completed task defaults to the first final column".
- AC-10: «Переместить» posts `{ "projectId": <Дом>, "columnId": <Сделать> }`, closes the dialog and calls `onMoved`; a 409 `task_archived` answer shows the notification with the `errors.task_archived` text and keeps the dialog open. Proof: `MoveToProjectDialog.test.tsx` "submits and closes", "error keeps the dialog open".
- AC-11: the Card ⋯ menu lists «Переместить в проект…» before «В архив» (when present) and opens the dialog; with only one Project the item is disabled; the Task modal ⋯ menu shows it for a non-Archived Task and not for an Archived one. Proof: `MoveToProjectDialog.test.tsx` "menu entries".
- AC-12 (visual): the Report contains screenshots matching frames `58-task-move-project` and `29-board-card-menu` (desktop light; data entered by hand as in brief 7.7, since `seed` is task 028).

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestMoveTaskToProject
go tool task gen:check
go tool task test:web:one FILE=src/features/task/moveToProjectDefaults.test.tsx
go tool task test:web:one FILE=src/features/task/MoveToProjectDialog.test.tsx
go tool task test:web:one FILE=src/features/board/CardMenu.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
```

After Part A: lines 1–2, then `go tool task verify`. After Part B: lines 3–6, then `go tool task verify`.

## Definition of Done

Global DoD in AGENTS.md, plus:

- `moveTaskToProject` no longer returns 501.
- Positions stay dense `0..n-1` in the source and the target Column after every move (checked in AC-1 and AC-4).
- Every string of this task comes from `ru.ts` (A-14.9).

## Notes for the worker

- Work the Parts in order without asking (D1): one commit per Part, each with `[task-022]`.
- Tests render through 003's `web/src/test/render.tsx` (D9): it already holds `ModalsProvider`, `<Notifications />` and a fresh `QueryClient`; assert the error notification through it, never wrap providers per test.
- The dialog error uses the 006 message for the code. «Не удалось переместить задачу» (D4) belongs to failed Card and Column drags (012, 014), not to this dialog.
- Do not open the dialog with `modals.open`: `ModalsProvider` sits outside `QueryClientProvider` and the router (A-14.1 order), so hooks inside such content fail. Render the `Modal` from the component that owns the menu.
- Mantine 9.7.2 `Select` values are strings: map ids with `String(id)` / `Number(value)`; `allowDeselect={false}` keeps a value set.
- orval mutation variables for a path parameter plus a body are `{ taskId, data }`; check the generated type in `web/src/api/gen/endpoints/tasks/tasks.ts`.
- `useGetBoard` loads the whole target Board only to read its Columns: there is no separate list-Columns operation in the contract. Pass `{ query: { enabled: targetProjectId !== null } }`.
- `completionOnMove` returns `archivedAt` too; for a non-Archived Task it stays NULL. Keep the order "shift source, then count target": with the same Column as source and target the Task is counted in `n`, hence `n − 1`.
- sqlc 1.31.1 returns `is_final` as `int64` and nullable timestamps as `sql.NullInt64`; `sql.ErrNoRows` means 404.
- The ellipsis in «Переместить в проект…» is the single character U+2026, as in product.md; the dialog title has none.
- Do not build «В архив» (021), the Agenda (023) or the touch-layout Column list (030) here.

## Report

### What changed

**Part A — backend** (`f76eda6`)

- `internal/db/queries/move_to_project.sql` (new): `GetTaskForProjectMove`,
  `MoveTaskToProjectRow` and `ShiftTasksAfterPosition` with exactly the DDL of
  the task file. 021 is not merged, so `ShiftTasksAfterPosition` is here; 021
  reuses it unchanged.
- `internal/db/store/move_to_project.sql.go` (generated by `go tool task gen`,
  sqlc 1.31.1).
- `internal/httpapi/move_to_project.go` (new): `(*Server).MoveTaskToProject`
  and `moveTaskToProjectRow`. The checks keep the contract order — Task (404),
  Archived (409 `task_archived`), Project (404), Column (404), a Column of
  another Project (400 `errors.columnId = invalid_format`) — inside one `s.inTx`
  transaction (A-6). Then the gap of the source Column closes, the target Column
  is counted, `completionOnMove` gives the P-6 state and `MoveTaskToProjectRow`
  writes Project, Column, Position, both timestamps, `version + 1` and
  `updated_at`. The 200 is the Task of the 013 builder (`taskView`).
- `internal/httpapi/stubs.go`: the 006 `MoveTaskToProject` stub is gone, so the
  operation no longer answers 501.
- `internal/httpapi/move_to_project_test.go` (new): `TestMoveTaskToProject` with
  the six subtests the acceptance criteria name.

**Part B — web** (second commit)

- `web/src/i18n/ru.ts`: `task.moveToProject` («Переместить в проект…», U+2026)
  and `task.moveToProjectTitle` («Переместить в проект»). «Проект», «Колонка»,
  «Переместить» and «Отмена» are the existing keys of 010/014/015, reused.
- `web/src/features/task/moveToProjectDefaults.ts` (new): `otherProjects` and
  `defaultTargetColumnId` (no Cyrillic, A-14.9).
- `web/src/features/task/MoveToProjectDialog.tsx` (new): the Mantine `Modal` of
  brief 9.9, size md, in a `<form>`; two `Select`s with `allowDeselect={false}`
  and `String(id)` values; the footer «Отмена» / «Переместить».
- `web/src/features/board/CardMenu.tsx`: the item `task.moveToProject` after
  «Ниже», in its own group between two dividers, `disabled` while
  `otherProjects` is empty; the dialog is mounted by this component through
  local `useState`.
- `web/src/features/task/TaskModal.tsx`: the same item as the first one of the
  ⋯ group, rendered only while `task.archivedAt === null`.
- `web/src/features/task/moveToProjectDefaults.test.tsx` and
  `web/src/features/task/MoveToProjectDialog.test.tsx` (new).

### Decisions

1. **`ShiftTasksAfterPosition` lives in `move_to_project.sql`.** 021 is not
   merged into `main` (`internal/db/queries/archive.sql` does not exist), so the
   task file's fallback applies: the query is added here with its exact text and
   021 reuses it. The brief's D14 assumption that «В архив» is already in the
   Card menu does not hold either, so the Card menu has no Archive item yet; the
   move item sits in its own group between two dividers, and 021 inserts the
   Archive item into that same group ahead of the second divider.
   **Post-merge note (Owner's merge of 021 then 022):** the fallback is over.
   `internal/db/queries/archive.sql` defines `ShiftTasksAfterPosition` with the
   same SQL, so this branch's copy was dropped from `move_to_project.sql` and
   `internal/db/store/move_to_project.sql.go` was regenerated (`go tool task
   gen`); `internal/httpapi/move_to_project.go` now calls the one query from
   `archive.sql.go` (same `store` package). The ⋯ menus keep both items: the move
   item first, then the Archive item for a Completed Card.
2. **The target Column is counted before the source gap closes**, not after. The
   contract asks for step 1 «shift», step 2 «count», but inside one SQLite
   transaction the `COUNT(*)` after the `UPDATE` answered the pre-shift row
   count (`modernc.org/sqlite` 1.60.1; reproduced with a probe), which broke
   AC-4. Counting first gives the same numbers for a different target Column
   (`n` rows, the Task lands at `n`) and the correct `n − 1` for its own Column,
   and it is the order the task file's own arithmetic assumes. Recorded here
   because the step order of Contracts → API is what changed.
3. **`getGetTimesheetQueryKey()` is invalidated without parameters**, so React
   Query's prefix matching invalidates every week: a Timesheet row shows the
   Project of its Task (P-9), and the move changes it. This is the addition to
   A-14.3 the task file asks to record.
4. **The Card item is disabled, the Task modal item is hidden for an Archived
   Task.** Brief 9.1 says items that cannot act are disabled unless stated; P-14
   states the Archived case («the action is hidden for them»), so the modal
   renders nothing there while the Card — never Archived — only dims the item
   when the Instance has a single Project.
5. **The dialog is opened from the menu owner** (`useState` in `CardMenu` and
   `TaskModal`), never through `modals.open`, because `ModalsProvider` sits
   outside `QueryClientProvider` and the router (A-14.1).
6. **`useGetBoard(targetProjectId)` runs only while a target is set**
   (`{ query: { enabled: targetProjectId !== null } }`), as brief 9.9 and the
   Notes ask; the parent mounts the dialog only while it is open.

### Deviations from the task file

- The `Verify` step order and the acceptance criteria changed only in one
  detail: the count/shift order of Contracts → API (Decision 2). Everything else
  follows the file: the request body, the five checks and their order, the
  Position rule, the P-6 state, the invalidation set, the two menu entries and
  the P-14 defaults.
- The design frame spec `.dsh/.state/design/022-move-to-project.md` **does not
  exist** (the directory holds 017–021 and `k*.txt` only), so no frame spec was
  available. The work follows `docs/design/README.md` §1 (frames 58 and 29) and
  `brief.md` §8.1, §9.3, §9.9, §7.7 and §12.2, which the task file cites
  directly. AC-12 is proven by the screenshots below.
- 021 is not merged, so the Card menu has no «В архив» item: AC-11's "before
  «В архив» (when present)" is satisfied by the group order, not by a sibling
  that does not exist yet.

### Follow-ups

- 021 inserts «В архив» into the group the move item opens, after the first
  divider and before the second.
- 030 replaces the desktop `Menu.Sub` with the inline Column list on touch
  layouts; the move item is not touched by that.
- 032 captures frames 58 and 29 through `task screenshots`; the two PNGs of this
  Report are hand capture.

### Acceptance criteria and their oracle

| Criterion | Oracle |
|---|---|
| AC-1 end of the target Column, dense Positions | `api/openapi.yaml#/components/schemas/Task` (position, version) + `docs/spec/data-model.md` Conventions ("dense `0..n-1`", "every move rewrites the positions of the affected scopes") |
| AC-2 P-6 completion | `docs/spec/product.md` P-6 and ADR 0002 |
| AC-3 Time entries and Attachments travel | `docs/spec/product.md` P-11 ("Attachments stay with the Task when it moves") and P-14 |
| AC-4 same Project, dense Positions | `product.md` P-5 + `data-model.md` Conventions |
| AC-5 404 / 409 / 400 | `api/openapi.yaml` operation `moveTaskToProject` and its 400/404/409 responses, plus the 006 field-code map |
| AC-6 Overdue badges | `docs/spec/product.md` P-8 (badge = Overdue count) + P-7 |
| AC-7 helper contract | `docs/spec/product.md` P-14 (first Column, first Final column) + brief 9.9 |
| AC-8 defaults of frame 58 | `docs/design/README.md` frame `58-task-move-project` + brief 9.9 |
| AC-9 Completed default and Project change | `product.md` P-14 + brief 9.9 |
| AC-10 request body, close, error | `api/openapi.yaml` `MoveTaskToProjectRequest` + the 006 error dictionary |
| AC-11 menu entries | `docs/design/README.md` frame `29-board-card-menu` + brief 9.3, 8.1, 9.1 + `product.md` P-14 |
| AC-12 visual | the two screenshots below (frame 58 and frame 29) |

Every criterion also runs as an automated test: `TestMoveTaskToProject`
(`moves_to_end_of_target_column`, `completion_follows_p6`,
`time_entries_and_attachments_move_with_task`, `same_project_moves_to_end`,
`archived_task_gives_409`, `errors`, `overdue_counts_follow_task`) and the web
suites `moveToProjectDefaults.test.tsx` and `MoveToProjectDialog.test.tsx`
(`defaults to the first other project and its first column`,
`completed task defaults to the first final column`, `submits and closes`,
`error keeps the dialog open`, `menu entries`,
`task modal menu hides the item for an archived task`).

### Screenshots (AC-12)

Desktop light, 1440×900, data entered by hand through the API in the seed shape
of brief 7.7 (`seed` is task 028). Files (outside the worktree, in the runner's
state directory):

- `.dsh/.state/022/shots/final/58-task-move-project.png` — the Task modal of
  «Написать ТЗ на лендинг» (Board «Работа») with its ⋯ menu and the open
  «Переместить в проект» dialog: «Проект» «Дом», «Колонка» «Сделать», «Отмена»,
  «Переместить» (frame 58).
- `.dsh/.state/022/shots/final/29-board-card-menu.png` — the Board «Работа» with
  the ⋯ menu of «Написать ТЗ на лендинг» open and «Переместить в проект…» in its
  group after «Ниже» (frame 29, without 021's Archive item).

### Verification

- `go tool task test:go:one PKG=./internal/httpapi RUN=TestMoveTaskToProject` — pass
- `go tool task gen:check` — pass
- `go tool task test:web:one FILE=src/features/task/moveToProjectDefaults.test.tsx` — pass
- `go tool task test:web:one FILE=src/features/task/MoveToProjectDialog.test.tsx` — pass
- `go tool task test:web:one FILE=src/features/board/CardMenu.test.tsx` — pass
- `go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx` — pass
- `go tool task verify` — pass (gen:check, lint, test, build)

