# 011 — Columns API and Board read

## Context

P-3 lets the Owner shape each **Board** with Owner-named **Columns**, and P-6 (ADR 0002) ties **Completed** to the **Final column**: every Column change that moves Tasks or flips the Final flag must recompute `completed_at` and `archived_at` in one transaction (A-6). Task 010 provides the `projects` and `columns` tables (migration `00003_projects_columns`), the Project operations, `InsertColumn` in `internal/db/queries/columns.sql`, and in `internal/httpapi`: `(*Server).inTx`, `placeID` with `errAnchorRequired` / `errAnchorNotFound` (`placement.go`), `toAPIProject` (`projects.go`). This task adds the `tasks` table (the full DDL, so later tasks add no Task columns), `getBoard`, and the four Column operations `createColumn`, `updateColumn`, `moveColumn`, `deleteColumn`, plus the reusable P-6 helper `completionOnMove`. Tasks cannot be created through the API yet (013), so tests insert Tasks with direct SQL. Later tasks: 012 builds the Board UI on these operations; 013 adds the Task operations and real `overdueCount`; 017 and 018 replace the Card placeholders `attachmentCount`, `spentMinutes`, `timeEntryCount`; 021 adds `archiveColumn`.

## Goal

The server returns a Project's Board and lets the Owner add, rename, reorder, delete and mark Columns as Final, with Completed state kept correct per P-6.

## Dependencies

- 010 is `done`. Assumed facts:
  - Migrations `00001`–`00003` exist; this task adds `00004` (renumber per data-model.md "Migration order" if taken).
  - `inTx(ctx, func(q *store.Queries) error) error`, `placeID(ids, moved, placement, afterID)`, `toAPIProject(p store.Project, overdue int32)`, sqlc `GetProject`, `InsertColumn`.
  - Harness `internal/httpapi/harness_test.go` (package `httpapi_test`, 006/007, fields added by 010): `newTestAPI(t)` (logged in, temp DB, fake clock at `2026-10-14T08:00:00Z`), `a.db *sql.DB`, `a.clock *clock.Fake`, `do(method, path, jsonBody) apiResponse`, `decodeJSON[T]`, `readProblem`.
  - `internal/httpapi/stubs.go` (006) still holds `GetBoard`, `CreateColumn`, `UpdateColumn`, `MoveColumn`, `DeleteColumn`; `internal/httpapi/problem.go` has `NotFound()`, `Conflict(code)`, `Validation(fields)`.
  - 006 `problemFromValidation` (D5) already answers schema errors: missing or `""` `name` → `required`, raw `name` over 40 → `too_long`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration `00004_tasks` (table `tasks` with all indexes).
- `getBoard` with Column counts and Cards; Card placeholders `spentMinutes`, `attachmentCount`, `timeEntryCount` = 0; `project.overdueCount` = 0.
- `createColumn`, `updateColumn` (rename, Final flag with P-6), `moveColumn`, `deleteColumn` (target rules, P-6 recompute).
- `completionOnMove` helper (reused by 013 `moveTask`/`completeTask` and 022 `moveTaskToProject`).
- Regression test: `deleteProject` (010) still works when the Project has Tasks.

## Out of scope

- Any Task operation (`createTask`, `moveTask`, …) and real `overdueCount` — 013.
- `archiveColumn` («Архивировать все») — 021.
- Real `attachmentCount` — 017; real `spentMinutes` / `timeEntryCount` — 018.
- `searchTasks` — 020.
- Any web code — 012.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00004_tasks.sql` | create | DDL below |
| `internal/db/queries/columns.sql` | modify | Column queries below |
| `internal/db/queries/board.sql` | create | `ListBoardCards`, Column task counts |
| `internal/httpapi/board.go` | create | `GetBoard`, `toAPICard` |
| `internal/httpapi/columns.go` | create | `toAPIColumn`, `columnsWithCounts` (Part A); `CreateColumn`, `DeleteColumn` (Part B); `UpdateColumn`, `MoveColumn` (Part C) |
| `internal/httpapi/completion.go` | create | `completionOnMove` |
| `internal/httpapi/completion_test.go` | create | `TestCompletionOnMove` (package `httpapi`: it tests the unexported helper) |
| `internal/httpapi/fixtures_test.go` | create | `insertTask`, `readTask` direct-SQL helpers (package `httpapi_test`; 013+ reuse them) |
| `internal/httpapi/board_test.go` | create | `TestGetBoard` (package `httpapi_test`) |
| `internal/httpapi/columns_test.go` | create | Column tests (package `httpapi_test`) |
| `internal/httpapi/projects_test.go` | modify | add `TestDeleteProjectWithTasks` |
| `internal/httpapi/stubs.go` | modify | delete `GetBoard` (Part A), `CreateColumn`, `DeleteColumn` (Part B), `UpdateColumn`, `MoveColumn` (Part C) |

Generated (do not edit): `internal/db/store/columns.sql.go`, `internal/db/store/board.sql.go`, `internal/db/store/models.go`.

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Board`, `Column`, `Card`, `ColumnCreate`, `ColumnPatch`, `MoveColumnRequest`. All: 401 `unauthorized`, 500 `internal`. Name rules as in 010 (trim, code points, `name_key = strings.ToLower(strings.TrimSpace(name))`), limit 40. Now = `clock.Now().UnixMilli()`. `taskCount` = non-Archived Tasks of the Column, `archivedCount` = Archived ones (P-3).

- `getBoard` — `GET /api/v1/projects/{projectId}/board` (P-3, P-5, P-6, P-12, P-13). 404 `not_found`. 200: `project` (`overdueCount` 0 until 013), `columns` by position with counts, `cards` = non-Archived Tasks ordered by Column position, then Task position (`[]` when none). Card fields come from the row; `spentMinutes`, `attachmentCount`, `timeEntryCount` are set to 0 in Go (no SQL placeholder columns).
- `createColumn` — `POST /api/v1/projects/{projectId}/columns` (P-3). Project exists (404) → trimmed name empty → `errors.name = required`, over 40 → `too_long` → in one transaction: the Project has 20 Columns → 409 `too_many_columns`; `name_key` used in this Project → 409 `name_taken`; insert at `position` = Column count with `is_final` from `isFinal` (default false). 201: the Column with counts 0.
- `updateColumn` — `PATCH /api/v1/columns/{columnId}` (P-3, P-6). Column exists (404) → name checks as on create for a present `name` → a body without fields returns the Column without a write → in one transaction: `name_key` used by another Column of the Project → 409 `name_taken` (a case-only change of its own name is allowed); when `isFinal` is present and differs from the stored flag:
  - false → true: every Task of the Column with `completed_at IS NULL` gets `completed_at` = now, `version + 1`, `updated_at` = now;
  - true → false: every Task of the Column gets `completed_at = NULL`, `archived_at = NULL` (Archived ones return to the Board at their positions), `version + 1`, `updated_at` = now;
  - then write `name`, `name_key`, `is_final`, `updated_at` = now. 200: the Column with counts after the change.
- `moveColumn` — `POST /api/v1/columns/{columnId}/move` (P-3, P-5). Column exists (404) → `after` without `afterColumnId` → 400 `errors.afterColumnId = required` → anchor that is not another Column of the same Project → 409 `anchor_not_found` → rewrite the Project's Column positions to `0..n-1` with `placeID` (no `updated_at` change). 200: all Columns of the Project by position, with counts.
- `deleteColumn` — `DELETE /api/v1/columns/{columnId}?targetColumnId=` (P-3, P-6). Checks in this order: Column exists (404) → it is the only Column of its Project → 409 `last_column` → when `targetColumnId` is given: equal to the Column → 400 `errors.targetColumnId = invalid_format`; no such Column → 404 `not_found`; a Column of another Project → 400 `errors.targetColumnId = invalid_format` (both 400 cases are in the `deleteColumn` description of `api/openapi.yaml`, D6) → the Column holds any Task (Archived ones count) and no target is given → 409 `column_not_empty`. Then, in one transaction:
  1. take the Column's Tasks ordered by `position` (Archived included);
  2. give them positions `n, n+1, …` in the target, where `n` = the target's current Task count (Archived included), in that order;
  3. for each: `completed_at`, `archived_at` = `completionOnMove(source.is_final, target.is_final, …)`, `version + 1` (its own move), `updated_at` = now;
  4. delete the Column; rewrite the remaining Columns' positions to `0..n-1` in their old order. 204.
  An empty Column with no target is deleted at once (P-3).

`completionOnMove(fromFinal, toFinal bool, completedAt, archivedAt sql.NullInt64, now int64) (newCompletedAt, newArchivedAt sql.NullInt64)` (P-6): non-Final → Final: `completedAt` = now, `archivedAt` unchanged; Final → non-Final: both NULL; Final → Final and non-Final → non-Final: both unchanged.

### Database

`internal/db/migrations/00004_tasks.sql` (goose annotation, then the DDL verbatim from data-model.md):

```sql
-- +goose Up
CREATE TABLE tasks (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id       INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  column_id        INTEGER NOT NULL REFERENCES columns(id),  -- no cascade: Column delete moves Tasks first
  position         INTEGER NOT NULL,
  title            TEXT    NOT NULL,
  description      TEXT    NOT NULL DEFAULT '',
  search_text      TEXT    NOT NULL DEFAULT '',
  deadline_date    TEXT,                -- local date, NULL = no Deadline
  deadline_time    TEXT,                -- local time, NULL = date-only; must be NULL when deadline_date is NULL
  deadline_at      INTEGER,             -- derived UTC ms: timed = that moment; date-only = 00:00 of the next local day
  deadline_set_at  INTEGER,             -- when the Deadline value last changed (Reminder rule P-16.2)
  estimate_minutes INTEGER CHECK (estimate_minutes IS NULL OR estimate_minutes BETWEEN 1 AND 59940),
  muted            INTEGER NOT NULL DEFAULT 0 CHECK (muted IN (0, 1)),
  checklist_total  INTEGER NOT NULL DEFAULT 0,  -- derived from description on every write
  checklist_done   INTEGER NOT NULL DEFAULT 0,
  completed_at     INTEGER,             -- non-NULL iff the Task is in a Final column
  archived_at      INTEGER,             -- non-NULL only if completed_at is non-NULL
  version          INTEGER NOT NULL DEFAULT 1, -- +1 when this Task changes: its own fields, its own moves, its Completed/Archived state,
                                               -- or the Description rewrite by deleteAttachment. NOT on position shifts caused by
                                               -- other Tasks, Time entry changes or uploads (api/openapi.yaml Task.version).
  created_at       INTEGER NOT NULL,
  updated_at       INTEGER NOT NULL,
  CHECK (deadline_time IS NULL OR deadline_date IS NOT NULL),
  CHECK (archived_at IS NULL OR completed_at IS NOT NULL)
);
CREATE INDEX tasks_column   ON tasks(column_id, position);
CREATE INDEX tasks_project  ON tasks(project_id);
CREATE INDEX tasks_deadline ON tasks(deadline_at) WHERE deadline_at IS NOT NULL AND completed_at IS NULL;
CREATE INDEX tasks_archived ON tasks(project_id, archived_at) WHERE archived_at IS NOT NULL;
```

Add to `internal/db/queries/columns.sql`:

| Name | Kind | SQL |
|---|---|---|
| `ListColumnsByProject` | `:many` | `SELECT * FROM columns WHERE project_id = ? ORDER BY position` |
| `GetColumn` | `:one` | `SELECT * FROM columns WHERE id = ?` |
| `CountColumnsByProject` | `:one` | `SELECT COUNT(*) FROM columns WHERE project_id = ?` |
| `GetColumnIDByNameKey` | `:one` | `SELECT id FROM columns WHERE project_id = ? AND name_key = ?` |
| `UpdateColumn` | `:one` | `UPDATE columns SET name = ?, name_key = ?, is_final = ?, updated_at = ? WHERE id = ? RETURNING *` |
| `SetColumnPosition` | `:exec` | `UPDATE columns SET position = ? WHERE id = ?` |
| `DeleteColumn` | `:exec` | `DELETE FROM columns WHERE id = ?` |
| `CompleteColumnTasks` | `:exec` | `UPDATE tasks SET completed_at = ?, version = version + 1, updated_at = ? WHERE column_id = ? AND completed_at IS NULL` |
| `UncompleteColumnTasks` | `:exec` | `UPDATE tasks SET completed_at = NULL, archived_at = NULL, version = version + 1, updated_at = ? WHERE column_id = ?` |
| `CountColumnTasks` | `:one` | `SELECT COUNT(*) FROM tasks WHERE column_id = ?` (Archived included) |
| `ListColumnTasksForMove` | `:many` | `SELECT id, completed_at, archived_at FROM tasks WHERE column_id = ? ORDER BY position` |
| `MoveTaskRow` | `:exec` | `UPDATE tasks SET column_id = ?, position = ?, completed_at = ?, archived_at = ?, version = version + 1, updated_at = ? WHERE id = ?` |

`internal/db/queries/board.sql`:

```sql
-- name: ListBoardCards :many
SELECT t.id, t.project_id, t.column_id, t.position, t.title, t.deadline_date, t.deadline_time,
       t.deadline_at, t.estimate_minutes, t.checklist_total, t.checklist_done, t.muted,
       t.completed_at, t.version
FROM tasks AS t JOIN columns AS c ON c.id = t.column_id
WHERE t.project_id = ? AND t.archived_at IS NULL
ORDER BY c.position, t.position;

-- name: ListColumnTaskCounts :many
SELECT column_id,
       CAST(SUM(CASE WHEN archived_at IS NULL THEN 1 ELSE 0 END) AS INTEGER) AS task_count,
       CAST(SUM(CASE WHEN archived_at IS NOT NULL THEN 1 ELSE 0 END) AS INTEGER) AS archived_count
FROM tasks WHERE project_id = ?
GROUP BY column_id;
```

`columnsWithCounts(ctx context.Context, q *store.Queries, projectID int64) ([]apigen.Column, error)` joins `ListColumnsByProject` with `ListColumnTaskCounts` (a Column without Tasks gets 0, 0); `getBoard`, `updateColumn` (pick its own entry) and `moveColumn` use it.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — `tasks` table and Board read | 1–8 | AC-2, AC-9 | 9 (≈ 400 lines) |
| B — `completionOnMove`, `createColumn`, `deleteColumn` | 9–12 | AC-1, AC-3, AC-7, AC-8 | 5 (≈ 450 lines) |
| C — `updateColumn`, `moveColumn` | 13–15 | AC-4, AC-5, AC-6 | 3 (≈ 400 lines) |

- After A: migration `00004_tasks` runs, `getBoard` answers, `deleteProject` is proven with Tasks; the four Column operations still return 501; verify is green.
- After B: Columns can be added and deleted with P-6 recompute; verify is green.
- After C: all five operations work; verify is green.

## Steps

1. Create `internal/db/migrations/00004_tasks.sql` with the block above.
2. Add all Column queries of this task to `internal/db/queries/columns.sql`; create `internal/db/queries/board.sql`; run `go tool task gen`.
3. Create `internal/httpapi/fixtures_test.go` (package `httpapi_test`): `type taskFixture struct { ProjectID, ColumnID int64; Position int; Title string; CompletedAt, ArchivedAt *int64 }`, `insertTask(t *testing.T, db *sql.DB, f taskFixture) int64` (direct `INSERT` with `version` 1, `created_at` = `updated_at` = 1), and `readTask(t *testing.T, db *sql.DB, id int64) taskRow` with `ColumnID`, `Position`, `CompletedAt`, `ArchivedAt` (`sql.NullInt64`) and `Version`.
4. Delete `GetBoard` from `internal/httpapi/stubs.go`.
5. Create `internal/httpapi/columns.go` with `toAPIColumn(c store.Column, taskCount, archivedCount int32) apigen.Column` and `columnsWithCounts`.
6. Create `internal/httpapi/board.go` with `GetBoard` and `toAPICard(row store.ListBoardCardsRow) apigen.Card`.
7. Create `internal/httpapi/board_test.go` (package `httpapi_test`) with `TestGetBoard`; add `TestDeleteProjectWithTasks` to `internal/httpapi/projects_test.go`. Build Projects through `createProject` and Tasks with `insertTask` on `a.db`.
8. Run Verify lines 1–2, then line 5; commit Part A.
9. Create `internal/httpapi/completion.go` and `internal/httpapi/completion_test.go` (package `httpapi`; `TestCompletionOnMove`, a table of the four cases with Archived input).
10. Delete `CreateColumn` and `DeleteColumn` from `internal/httpapi/stubs.go`; add both methods to `internal/httpapi/columns.go`.
11. Create `internal/httpapi/columns_test.go` (package `httpapi_test`) with `TestCreateColumn` and `TestDeleteColumn`; set `a.clock` before each mutating call and compare timestamps with it.
12. Run Verify line 3, then line 5; commit Part B.
13. Delete `UpdateColumn` and `MoveColumn` from `internal/httpapi/stubs.go`; add both methods to `internal/httpapi/columns.go`.
14. Add `TestUpdateColumnRename`, `TestUpdateColumnFinalFlag` and `TestMoveColumn` to `internal/httpapi/columns_test.go`.
15. Run Verify line 4, then line 5; write the Report; commit Part C.

## Acceptance criteria

- AC-1: `completionOnMove` returns now / unchanged / NULL+NULL / unchanged for non-Final→Final, Final→Final, Final→non-Final (also clearing `archivedAt`), non-Final→non-Final. Proof: `internal/httpapi/completion_test.go` `TestCompletionOnMove`.
- AC-2: `getBoard` returns Columns by position with `taskCount` and `archivedCount`, Cards of non-Archived Tasks ordered by Column position then Task position, Card placeholders 0, `cards: []` for a new Project, and 404 for an unknown Project. Proof: `internal/httpapi/board_test.go` `TestGetBoard`.
- AC-3: `createColumn` appends at the end with the trimmed name and `isFinal` as sent; «готово» on a new Project gives 409 `name_taken`; the 21st Column gives 409 `too_many_columns`; `"  "` gives `required`, 41 characters `too_long`; unknown Project 404. Proof: `internal/httpapi/columns_test.go` `TestCreateColumn`.
- AC-4: rename works, a case-only rename of itself works, another Column's name gives 409 `name_taken`, `{}` writes nothing. Proof: `TestUpdateColumnRename`.
- AC-5: setting Final on a Column with 2 Tasks sets their `completed_at` to the fake-clock ms and `version` to 2; clearing Final on a Column with 1 Completed and 1 Archived Task clears both fields, the response shows `taskCount` 2 and `archivedCount` 0, versions +1; sending the stored value changes no Task. Proof: `TestUpdateColumnFinalFlag`.
- AC-6: `moveColumn` `start`/`end`/`after` returns all Columns in the new order with dense positions; missing anchor 400 `errors.afterColumnId = required`; itself or a Column of another Project as anchor 409 `anchor_not_found`; unknown Column 404. Proof: `TestMoveColumn`.
- AC-7: an empty Column is deleted with 204 and positions stay dense; the only Column gives 409 `last_column`; a Column with only an Archived Task and no target gives 409 `column_not_empty`; target = itself or in another Project gives 400 `errors.targetColumnId = invalid_format`; an unknown target gives 404. Proof: `TestDeleteColumn/empty_column`, `TestDeleteColumn/guards`.
- AC-8: deleting a Column with Tasks A, B (positions 0, 1) into a target with 2 Tasks gives A position 2 and B position 3, `version` +1 each; non-Final → Final sets `completed_at`; Final → non-Final clears `completed_at` and `archived_at`; Final → Final keeps both. Proof: `TestDeleteColumn/moves_tasks_and_recomputes_completion`.
- AC-9: `deleteProject` of a Project with Tasks in several Columns gives 204 and leaves no `tasks` or `columns` rows of it. Proof: `internal/httpapi/projects_test.go` `TestDeleteProjectWithTasks`.

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetBoard|TestDeleteProjectWithTasks'
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestCompletionOnMove|TestCreateColumn|TestDeleteColumn'
go tool task test:go:one PKG=./internal/httpapi RUN='TestUpdateColumnRename|TestUpdateColumnFinalFlag|TestMoveColumn'
go tool task verify
```

After Part A: lines 1–2, then 5. After Part B: line 3, then 5. After Part C: line 4, then 5.

## Definition of Done

Global DoD in AGENTS.md, plus:

- `getBoard`, `createColumn`, `updateColumn`, `moveColumn`, `deleteColumn` no longer return 501; `archiveColumn` still does.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- Every multi-row change of this task runs inside one `inTx` call (A-6).

## Notes for the worker

- Work the Parts in order without asking (D1); each Part is one commit and ends with a green `go tool task verify`.
- Go allows `package httpapi` and `package httpapi_test` files in one directory: `completion_test.go` is internal (unexported helper); every API test is external and uses the 006 harness.
- `tasks.column_id` has no cascade: deleting a Column that still holds Tasks fails with a foreign-key error, so move the Tasks first. `deleteProject` still works because SQLite checks the non-cascading key at the end of the cascading `DELETE` statement, when the Tasks are gone too (AC-9 proves it).
- Clear `completed_at` and `archived_at` in the same `UPDATE`; clearing `completed_at` alone violates `CHECK (archived_at IS NULL OR completed_at IS NOT NULL)`.
- Positions are dense per scope and include Archived Tasks (data-model.md), so non-Archived Card positions may have gaps; the client orders by array order. Do not renumber Tasks on a Final flag change.
- sqlc 1.31.1 (SQLite): `SUM` without `CAST(... AS INTEGER)` becomes `interface{}`; nullable integers come back as `sql.NullInt64`, `is_final` and `muted` as `int64`. `sql.ErrNoRows` means 404.
- `targetColumnId` arrives as `*int64` in the generated params. The field code `invalid_format` for a target equal to the Column or in another Project comes from the contract (D6); the web Column delete dialog (012) never sends such a target.
- Do not call `time.Now()`; use the injected `clock.Clock` (A-9).
- Do not add Task operations or `archiveColumn` here.
