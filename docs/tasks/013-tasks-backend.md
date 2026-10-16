# 013 — Tasks API

## Context

P-4 to P-7 and P-15 define the **Task**: a one-line Title, a Markdown Description with **Checklist items**, a **Deadline** stored as a local date and optional time, an **Estimate**, the Muted flag, a Position in its Column, and a `version` for autosave conflicts (A-7). Earlier tasks provide the ground: 011 created the full `tasks` table (migration `00004_tasks`), `getBoard`, the Column operations, `completionOnMove` (`internal/httpapi/completion.go`), the Column queries (`GetColumn`, `CountColumnTasks`, `ListColumnTasksForMove`, `MoveTaskRow`, `ListColumnsByProject`) and the test helpers `insertTask` / `readTask` (`internal/httpapi/fixtures_test.go`); 010 provides `inTx`, `placeID` and `toAPIProject` with `overdueCount` 0; 009 provides `internal/tz` (`LoadOwnerLocation`, UTC while the time zone is unset; `DeadlineAt` with the A-9 DST rules) and the `updateSettings` handler. This task implements `createTask`, `getTask`, `updateTask`, `deleteTask`, `moveTask`, `completeTask`, the `internal/markdown` helpers `CountChecklist` and `SearchText` (A-13), real `overdueCount`, and the `deadline_at` recompute when the Owner time zone changes. Later tasks: 014/015 build the web Cards and Task modal on these operations; 017 adds `attachmentCount` and file cleanup on delete; 018 adds `spentMinutes` / `timeEntryCount`; 020 searches `search_text`; 021 archives; 022 moves Tasks between Projects; 025 reads `deadline_set_at`.

## Goal

The server creates, reads, edits, moves, completes and deletes Tasks with correct Positions, Completed state, Deadline moments, derived fields and version checks.

## Dependencies

- 011 is `done` (and through it 010, 009, 006). Assumed facts:
  - 009: `tz.DeadlineAt(date, timeOfDay string, loc *time.Location) (time.Time, error)` (`timeOfDay` `""` = date-only; timed = that local moment, date-only = 00:00 of the next local day, gap → forward, overlap → earlier; use `.UnixMilli()`); `tz.LoadOwnerLocation(name)` (`""` → UTC); `(*Server).ownerLocation(ctx) (*time.Location, error)` loads the Owner zone (UTC while `settings.time_zone` is NULL); `UpdateSettings` in `internal/httpapi/settings.go`; sqlc `GetSettings`.
  - 006: `problemFromValidation` (`internal/httpapi/validation.go`, called from `validationErrorHandler` in `handler.go`; D5) maps missing and `""` (`minLength` on the empty string) → `required`, other `minLength`, `minimum`, `maximum` → `out_of_range`, `maxLength` → `too_long`, `pattern`/`format`/`enum`/`type` → `invalid_format`; this task relies on it and never re-implements it. `internal/httpapi/stubs.go` still holds `CreateTask`, `GetTask`, `UpdateTask`, `DeleteTask`, `MoveTask`, `CompleteTask`; `problem.go` has `NotFound()`, `Conflict(code)`, `VersionConflict(current)`, `Validation(fields)`.
  - Harness `internal/httpapi/harness_test.go` (package `httpapi_test`): `newTestAPI(t)`, `a.db`, `a.clock` (fake, starts at `2026-10-14T08:00:00Z`), `do`, `decodeJSON`, `readProblem`.
  - 011's `getBoard` and 010's Project handlers build Projects with `toAPIProject(p, 0)`.
- If an earlier task used other internal names or signatures, use the code's and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `internal/markdown`: `CountChecklist`, `SearchText` and the unexported `normalize` (020 reuses it) and `unescape` (A-13, D7).
- Operations `createTask`, `getTask`, `updateTask`, `deleteTask`, `moveTask`, `completeTask`; one Task builder `taskView` used by every operation that returns a Task.
- Real `overdueCount` in every Project response (`listProjects`, `getProject`, `updateProject`, `moveProject`, `getBoard.project`).
- `updateSettings`: a changed `timeZone` recomputes `deadline_at` of every Task in the same transaction.

## Out of scope

- `attachmentCount` (stays 0) and Attachment file cleanup on `deleteTask` — 017.
- `spentMinutes`, `timeEntryCount` (stay 0) — 018.
- `searchTasks` — 020; `archiveTask`, `restoreTask`, `archiveColumn`, `listArchive` — 021; `moveTaskToProject` — 022; `getAgenda` — 023; Reminders — 025.
- Any web code — 014, 015.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/markdown/markdown.go` | create | `CountChecklist`, `SearchText`, `normalize` |
| `internal/markdown/markdown_test.go` | create | table tests |
| `internal/db/queries/tasks.sql` | create | Task queries below |
| `internal/db/queries/projects.sql` | modify | `ListOverdueCounts` |
| `internal/httpapi/tasks.go` | create | `CreateTask`, `GetTask`, `UpdateTask`, `DeleteTask`, `taskView` |
| `internal/httpapi/task_moves.go` | create | `MoveTask`, `CompleteTask`, `renumber` |
| `internal/httpapi/projects.go` | modify | `overdueCounts`; real counts in every Project response |
| `internal/httpapi/board.go` | modify | real `project.overdueCount` |
| `internal/httpapi/settings.go` | modify | recompute `deadline_at` on a time zone change |
| `internal/httpapi/tasks_test.go` | create | create, get, update, delete tests (package `httpapi_test`) |
| `internal/httpapi/task_moves_test.go` | create | move and complete tests (package `httpapi_test`) |
| `internal/httpapi/deadlines_test.go` | create | Overdue and time zone tests (package `httpapi_test`) |
| `internal/httpapi/stubs.go` | modify | delete `CreateTask`, `GetTask`, `DeleteTask` (Part A), `UpdateTask` (Part B), `MoveTask`, `CompleteTask` (Part C) |

Generated (do not edit): `internal/db/store/tasks.sql.go`, `internal/db/store/projects.sql.go`, `internal/db/store/models.go`.

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Task`, `TaskCreate`, `TaskPatch`, `MoveTaskRequest`. All six: 401 `unauthorized`, 500 `internal`. Now = `clock.Now().UnixMilli()`. Title rules (P-4): the validator (006, D5) already answers `""` → `required` and a line break (schema pattern) → `invalid_format`; the handler applies `strings.TrimSpace`, then empty → `required`, over 200 code points → `too_long`. Every Task answer comes from `taskView` with `spentMinutes`, `attachmentCount`, `timeEntryCount` = 0 (set in Go; 017/018 replace them).

- `createTask` — `POST /api/v1/tasks` (P-4, P-6). Project missing → 404; Column missing → 404; Column of another Project → 400 `errors.columnId = invalid_format` (the `createTask` description of `api/openapi.yaml`, D6); Title checks. In one transaction: `position` = `CountColumnTasks(columnId)` (Archived included); `completed_at` = now when the Column is Final, else NULL; `search_text` = `markdown.SearchText(title, "")`; `version` 1; `created_at` = `updated_at` = now. 201: the Task.
- `getTask` — `GET /api/v1/tasks/{taskId}` (P-4, P-13, P-15). 404, else 200 (Archived Tasks too).
- `updateTask` — `PATCH /api/v1/tasks/{taskId}` (P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, A-7). In one transaction, checks in this order:
  1. Task missing → 404; `archived_at` set → 409 `task_archived`.
  2. Field checks, all reported together (400): `title` as above; `description` over 100 000 code points → `too_long` (stored as sent, never trimmed); `deadlineDate` not a real date for `time.Parse("2006-01-02", …)` (e.g. `2026-02-30`) → `invalid_format`; a non-null `deadlineTime` while the resulting date is NULL (date `null` in the request, or absent and not stored) → `errors.deadlineTime = invalid_format`.
  3. "Changes" means present and different from the stored value (`title` compared after trimming). When `title` or `description` changes and `version` ≠ stored → 409 `version_conflict` with `currentVersion` = stored `version`; nothing is written.
  4. Merge: `deadlineDate` `null` → date and time NULL; `deadlineTime` `null` → time NULL; `estimateMinutes` `null` → NULL; absent fields keep their value (`nullable.Nullable`: `IsSpecified`, `IsNull`, `Get`).
  5. When the resulting (date, time) differs from the stored pair: `deadline_at` = `tz.DeadlineAt(date, timeOfDay, loc).UnixMilli()` with `loc` from `s.ownerLocation(ctx)` and `timeOfDay` = the resulting time or `""` when it is NULL (`deadline_time.String` of a stored NULL is `""`); `deadline_at` is NULL without a date; `deadline_set_at` = now. A `DeadlineAt` error → 500 `internal` (the schema pattern and step 2 have already rejected bad input). A past Deadline is accepted (P-7).
  6. When nothing differs from the stored row: no write, 200 with the unchanged Task. Otherwise write every field with `search_text` = `SearchText(title, description)`, `checklist_total`/`checklist_done` = `CountChecklist(description)`, `version + 1`, `updated_at` = now. Fields other than Title and Description apply regardless of `version`. 200: the Task.
- `deleteTask` — `DELETE /api/v1/tasks/{taskId}` (P-4, P-13). 404 → in one transaction delete the row and renumber the remaining Tasks of its Column to `0..n-1` (no `version` change for them). Archived Tasks can be deleted. 204.
- `moveTask` — `POST /api/v1/tasks/{taskId}/move` (P-5, P-6). Checks in this order: Task missing → 404 → Archived → 409 `task_archived` → `after` without `afterTaskId` → 400 `errors.afterTaskId = required` → target Column missing → 404 → target Column of another Project → 400 `errors.columnId = invalid_format` (the `moveTask` description of `api/openapi.yaml`, D6) → anchor that is not another Task of the target Column (Archived ones count) → 409 `anchor_not_found`. In one transaction: source order and target order (by `position`, Archived included) without the Task; `placeID` gives the new target order; if the Column and the index do not change → no write, 200 unchanged. Else rewrite the positions of the target (and of the source when it differs) with `SetTaskPosition`, and write the moved Task with `MoveTaskRow`: new Column, its index, `completionOnMove(source.is_final, target.is_final, …)`, `version + 1`, `updated_at` = now. Other Tasks keep their `version`. 200: the Task.
- `completeTask` — `POST /api/v1/tasks/{taskId}/complete` (P-6, P-8, P-16.4). Task missing → 404 → Archived → 409 `task_archived` (checked first) → its Column is Final → 200 unchanged → the Project has no Final column → 409 `no_final_column` → in one transaction move it to the end of the leftmost Final column (lowest `position`), `completed_at` = now, `version + 1`, `updated_at` = now, renumber the source Column. No body; no `Content-Type` (A-8). 200: the Task.
- Overdue (P-6, P-7): a Task with `completed_at IS NULL`, `archived_at IS NULL` and `deadline_at <= now`. `overdueCounts(ctx, q, now) (map[int64]int32, error)` feeds `overdueCount` of every Project response (missing id → 0).
- `updateSettings` (009): when the request carries a `timeZone` different from the stored one (a stored NULL counts as different), the same transaction loads `newLoc` with `tz.LoadOwnerLocation(newZone)` and, for every row of `ListTaskDeadlines` (Completed and Archived included), sets `deadline_at = tz.DeadlineAt(deadline_date, deadline_time.String, newLoc).UnixMilli()` with `SetTaskDeadlineAt` (a `DeadlineAt` error → 500, nothing is written); `deadline_set_at`, `version` and `updated_at` stay (derived value, decision). The same `timeZone` changes no Task.

### Database

No migration. `internal/db/queries/tasks.sql`:

```sql
-- name: GetTaskView :one
SELECT t.id, t.project_id, t.column_id, t.position, t.title, t.description, t.deadline_date,
       t.deadline_time, t.deadline_at, t.estimate_minutes, t.muted, t.checklist_total,
       t.checklist_done, t.completed_at, t.archived_at, t.version, t.created_at, t.updated_at,
       p.name AS project_name, p.color AS project_color,
       c.name AS column_name, c.is_final AS column_is_final,
       CAST(EXISTS (SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1) AS INTEGER) AS has_final_column
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.id = ?;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = ?;

-- name: InsertTask :one
INSERT INTO tasks (project_id, column_id, position, title, search_text, completed_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateTaskFields :exec
UPDATE tasks SET title = ?, description = ?, search_text = ?, deadline_date = ?, deadline_time = ?,
       deadline_at = ?, deadline_set_at = ?, estimate_minutes = ?, muted = ?, checklist_total = ?,
       checklist_done = ?, version = version + 1, updated_at = ?
WHERE id = ?;

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = ?;

-- name: ListColumnTaskIDs :many
SELECT id FROM tasks WHERE column_id = ? ORDER BY position;

-- name: SetTaskPosition :exec
UPDATE tasks SET position = ? WHERE id = ?;

-- name: GetLeftmostFinalColumn :one
SELECT * FROM columns WHERE project_id = ? AND is_final = 1 ORDER BY position LIMIT 1;

-- name: ListTaskDeadlines :many
SELECT id, deadline_date, deadline_time FROM tasks WHERE deadline_date IS NOT NULL;

-- name: SetTaskDeadlineAt :exec
UPDATE tasks SET deadline_at = ? WHERE id = ?;
```

Add to `internal/db/queries/projects.sql`:

```sql
-- name: ListOverdueCounts :many
SELECT project_id, COUNT(*) AS overdue_count
FROM tasks
WHERE completed_at IS NULL AND archived_at IS NULL AND deadline_at IS NOT NULL AND deadline_at <= ?
GROUP BY project_id;
```

`internal/markdown/markdown.go` (A-13):

- `func CountChecklist(md string) (total, done int)`: split on `\n`, strip a trailing `\r`; a line whose left-trimmed text starts with ```` ``` ```` or `~~~` toggles "inside a fence" and is not counted; outside a fence, a line matching A-13's `^\s*[-*+]\s+\[( |x|X)\](\s|$)` is an item (D7); `x`/`X` items are done.
- `func normalize(s string) string`: `strings.ToLower(s)`, then every «ё» (U+0451) → «е» (U+0435). It is also the query-side normalization (A-13, D7: queries only lower-case and map ё→е); 020 reuses it.
- `func unescape(s string) string`: drop Markdown backslash escapes (a `\` before an ASCII punctuation character: ``!"#$%&'()*+,-./:;<=>?@[\]^_`{|}~``), then decode the entities `&amp;`, `&lt;`, `&gt;`, `&quot;`, `&#39;` (A-13, D7).
- `func SearchText(title, desc string) string`: `normalize(unescape(title + "\n" + desc))` (A-13; data-model.md `search_text`).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Markdown helpers, `createTask`, `getTask`, `deleteTask` | 1–6 | AC-1–AC-4, AC-9 | 6 (≈ 500 lines) |
| B — `updateTask` | 7–9 | AC-5–AC-8 | 3 (≈ 400 lines) |
| C — `moveTask`, `completeTask` | 10–12 | AC-10–AC-12 | 3 (≈ 400 lines) |
| D — Overdue counts and time zone recompute | 13–17 | AC-13, AC-14 | 5 (≈ 250 lines) |

- After A: Tasks can be created, read and deleted through the API; `updateTask`, `moveTask`, `completeTask` still return 501; verify is green.
- After B: autosave edits work with the version rule and Deadline moments; verify is green.
- After C: Tasks move and complete with P-6; verify is green.
- After D: Project responses carry real Overdue counts and a time zone change recomputes Deadlines; verify is green.

## Steps

1. Create `internal/markdown/markdown.go` and `internal/markdown/markdown_test.go` (`TestCountChecklist`, `TestSearchText`).
2. Create `internal/db/queries/tasks.sql` with all Task queries above; run `go tool task gen`.
3. Delete `CreateTask`, `GetTask` and `DeleteTask` from `internal/httpapi/stubs.go`.
4. Create `internal/httpapi/tasks.go`: `taskView(ctx context.Context, q *store.Queries, id int64) (apigen.Task, error)` (from `GetTaskView`; `sql.ErrNoRows` → `NotFound()`), `CreateTask`, `GetTask`, `DeleteTask`.
5. Create `internal/httpapi/tasks_test.go` (package `httpapi_test`) with `TestCreateTask`, `TestGetTask`, `TestDeleteTask`; make a Task Archived with 011's `insertTask` or `UPDATE tasks SET completed_at = ?, archived_at = ?` on `a.db`.
6. Run Verify lines 1–2 and 6, then line 7; commit Part A.
7. Delete `UpdateTask` from `internal/httpapi/stubs.go`; add `UpdateTask` to `internal/httpapi/tasks.go`.
8. Add `TestUpdateTask` to `internal/httpapi/tasks_test.go`; set the Owner time zone through `updateSettings` (`PATCH /api/v1/settings`).
9. Run Verify line 3, then line 7; commit Part B.
10. Delete `MoveTask` and `CompleteTask` from `internal/httpapi/stubs.go`; create `internal/httpapi/task_moves.go` with `renumber(ctx context.Context, q *store.Queries, ids []int64) error` (`SetTaskPosition(i, id)` for every index), `MoveTask`, `CompleteTask`.
11. Create `internal/httpapi/task_moves_test.go` (package `httpapi_test`) with `TestMoveTask` and `TestCompleteTask`.
12. Run Verify line 4, then line 7; commit Part C.
13. Add `ListOverdueCounts` to `internal/db/queries/projects.sql`; run `go tool task gen`.
14. In `internal/httpapi/projects.go`, add `overdueCounts` and use it in every Project response; in `internal/httpapi/board.go`, set `project.overdueCount` from it.
15. In `internal/httpapi/settings.go`, recompute `deadline_at` inside the `updateSettings` transaction (wrap the existing write in 010's `inTx` if it does not run in one).
16. Create `internal/httpapi/deadlines_test.go` (package `httpapi_test`) with `TestOverdueCount` and `TestTimeZoneChangeRecomputesDeadlines`.
17. Run Verify lines 5–6, then line 7; write the Report; commit Part D.

## Acceptance criteria

- AC-1: `CountChecklist` gives (5, 2) for seed Description A, (3, 1) for Description B, ignores items inside ```` ``` ```` and `~~~` fences, counts `* [X] a`, `+ [ ] a`, indented items and `- [ ]` at the end of the text, and ignores `-[ ] a` and `- [] a`. `SearchText("Ёлка", "Описание ЁЖ")` = `"елка\nописание еж"`; `SearchText("snake\\_case", "a &amp; b &lt;c&gt; \\*x\\*")` = `"snake_case\na & b <c> *x*"`. Proof: `internal/markdown/markdown_test.go` `TestCountChecklist`, `TestSearchText`.
- AC-2: two `createTask` calls in a non-Final Column give positions 0 and 1, `version` 1, `completedAt` null; in a Final column `completedAt` = fake-clock ms; the Title is trimmed. Proof: `internal/httpapi/tasks_test.go` `TestCreateTask/end_of_column`, `TestCreateTask/final_column_is_completed`.
- AC-3: Title `""` and `"   "` give `errors.title = required`, `"a\nb"` gives `invalid_format`, 201 code points give `too_long`, 200 are accepted; a Column of another Project gives 400 `errors.columnId = invalid_format`; an unknown Project or Column gives 404. Proof: `TestCreateTask/validation`, `TestCreateTask/column_rules`.
- AC-4: `getTask` returns `projectName`, `projectColor`, `columnName`, `columnIsFinal`, `hasFinalColumn`, zero placeholders, Archived Tasks too, and 404 for an unknown id. Proof: `TestGetTask`.
- AC-5: a Description with 2 checked of 3 items sets `checklistTotal` 3 and `checklistDone` 2, writes `search_text`, bumps `version` by 1 and sets `updatedAt`; sending the stored values returns the same `version`. Proof: `TestUpdateTask/derived_fields`, `TestUpdateTask/no_change`.
- AC-6: with a stale `version`, a changed Title gives 409 `version_conflict` with `currentVersion` and writes nothing; the stored Title value or a `muted` change alone succeeds. Proof: `TestUpdateTask/version_rule`.
- AC-7: Owner zone Europe/Moscow: date-only `2026-10-20` gives `deadlineAt` = 2026-10-20T21:00:00Z; `2026-10-20` + `14:30` gives 11:30:00Z; `deadlineTime` without any date gives `errors.deadlineTime = invalid_format`; `deadlineDate: null` clears date, time and `deadlineAt`; `deadline_set_at` = now after a Deadline change and unchanged after a `muted` change; a past date is accepted. Proof: `TestUpdateTask/deadline`.
- AC-8: `estimateMinutes: null` clears it; 0 and 59941 give `out_of_range`; an Archived Task gives 409 `task_archived`. Proof: `TestUpdateTask/estimate`, `TestUpdateTask/archived`.
- AC-9: deleting the first of three Tasks gives 204, the others get positions 0 and 1 with unchanged `version`; unknown id gives 404; an Archived Task can be deleted. Proof: `TestDeleteTask`.
- AC-10: `moveTask` `start`, `end` and `after` reorder a Column with dense positions and bump only the moved Task's `version`; moving into a Final column sets `completedAt`, Final → Final keeps it, Final → non-Final clears it; an unchanged place writes nothing. Proof: `internal/httpapi/task_moves_test.go` `TestMoveTask/within_column`, `TestMoveTask/completion`, `TestMoveTask/no_change`.
- AC-11: `moveTask` errors: missing anchor 400 `errors.afterTaskId = required`; an anchor in another Column or the Task itself 409 `anchor_not_found`; a Column of another Project 400 `errors.columnId = invalid_format`; unknown Column or Task 404; Archived 409 `task_archived`. Proof: `TestMoveTask/errors`.
- AC-12: in a Project with Final columns «Готово» (position 4) and «Отменено» (position 5), `completeTask` moves the Task to the end of «Готово» with `completedAt` = now; a Completed Task comes back unchanged; no Final column gives 409 `no_final_column`; an Archived Task gives 409 `task_archived`. Proof: `TestCompleteTask`.
- AC-13: at 2026-10-14T08:00:00Z, Owner zone Europe/Moscow: date-only 2026-10-13, timed 2026-10-14 10:00 and timed 2026-10-14 11:00 (= now) are Overdue; date-only 2026-10-14, Completed and Archived Tasks are not; `listProjects`, `getProject` and `getBoard` report the per-Project counts. Proof: `internal/httpapi/deadlines_test.go` `TestOverdueCount`.
- AC-14: changing the time zone from Europe/Moscow to Europe/Berlin moves 2026-10-20 14:30 from 11:30Z to 12:30Z and date-only 2026-10-20 from 21:00Z to 22:00Z, for Completed and Archived Tasks too, without changing `version`; sending the same zone changes nothing. Proof: `TestTimeZoneChangeRecomputesDeadlines`.

## Verify

```
go tool task test:go:one PKG=./internal/markdown RUN='TestCountChecklist|TestSearchText'
go tool task test:go:one PKG=./internal/httpapi RUN='TestCreateTask|TestGetTask|TestDeleteTask'
go tool task test:go:one PKG=./internal/httpapi RUN=TestUpdateTask
go tool task test:go:one PKG=./internal/httpapi RUN='TestMoveTask|TestCompleteTask'
go tool task test:go:one PKG=./internal/httpapi RUN='TestOverdueCount|TestTimeZoneChangeRecomputesDeadlines'
go tool task gen:check
go tool task verify
```

After Part A: lines 1–2 and 6, then 7. After Part B: line 3, then 7. After Part C: line 4, then 7. After Part D: lines 5–6, then 7.

## Definition of Done

Global DoD in AGENTS.md, plus:

- The six Task operations no longer return 501; no Project response carries a placeholder `overdueCount`.
- Every multi-row change of this task runs inside one `inTx` call (A-6); no handler calls `time.Now()` (A-9).

## Notes for the worker

- Work the Parts in order without asking (D1); each Part is one commit and ends with a green `go tool task verify`.
- Validation mapping lives only in 006 `problemFromValidation` (D5): do not touch `problem.go`, `validation.go` or `handler.go`; AC-3's `""` and AC-8's `0` / `59941` come out of the validator.
- `unescape`: decode the five entities with one `strings.NewReplacer` pass, so `&amp;lt;` becomes `&lt;`, not `<`; drop a backslash only before ASCII punctuation (`\n` in the text stays two characters `\` `n`).
- `TaskPatch` nullable fields are `nullable.Nullable[T]` (oapi-codegen/nullable v1.2.0, A-7): absent = `!IsSpecified()`, `null` = `IsNull()`, value = `Get()`.
- Validate `deadlineTime` against the resulting date, not only the request: `{"deadlineTime":"10:00"}` is valid for a Task that already has a date.
- Europe/Moscow has no DST (UTC+3); Europe/Berlin is UTC+2 until 2026-10-25. DST gap/overlap cases are 009's tests of `tz.DeadlineAt`; do not re-implement the rules here.
- `strings.ToLower` folds «Ё» to «ё»; replace «ё» after lower-casing. SQLite `lower()` is never used for search text.
- sqlc 1.31.1 (SQLite): `EXISTS` needs the `CAST(… AS INTEGER)` to become `int64`; `COUNT(*)` is `int64`; nullable columns are `sql.NullString` / `sql.NullInt64`.
- Positions include Archived Tasks: `ListColumnTaskIDs` and `CountColumnTasks` must not filter on `archived_at`.
- Do not add Attachment, Time entry, Archive, search or Agenda logic here.

## Report

All four Parts are done, one commit each (`[task-013 part A]`, `[task-013 part B]`,
`[task-013 part C]`, `[task-013 part D]`), and `go tool task verify` is green after every
one of them.

### What changed

- **`internal/markdown/markdown.go`** (new): `CountChecklist`, `SearchText`, `normalize` and
  `unescape` per A-13. `normalize` is the query-side form 020 reuses.
- **`internal/markdown/markdown_test.go`** (new): `TestCountChecklist`, `TestSearchText`.
- **`internal/db/queries/tasks.sql`** (new): the ten queries of the task file, verbatim;
  `internal/db/store/tasks.sql.go` regenerated by `go tool task gen` (never edited).
- **`internal/httpapi/tasks.go`** (new): `taskView`, `CreateTask`, `GetTask`, `updateTask`
  with `mergeTaskPatch`, `DeleteTask`, `checkTaskTitle`, `tasksError`.
- **`internal/httpapi/task_moves.go`** (new): `renumber`, `withoutTask`, `anchorError`,
  `MoveTask` with `moveTaskRow`, `CompleteTask` with `completedTask`.
- **`internal/httpapi/tasks_test.go`**, **`task_moves_test.go`**, **`deadlines_test.go`**
  (new): the fourteen acceptance criteria over the real router.
- **`internal/httpapi/projects.go`**: `overdueCounts` and the `overdueCount` method; every
  Project answer carries the real count; `toAPIProjects` takes the counts map.
- **`internal/httpapi/board.go`**: `getBoard.project.overdueCount` from that map.
- **`internal/httpapi/settings.go`**: `recomputeDeadlines`, called inside the one
  `updateSettings` transaction when the request carries a different time zone.
- **`internal/db/queries/projects.sql`** (modified): `ListOverdueCounts`;
  `internal/db/store/projects.sql.go` regenerated.
- **`internal/httpapi/stubs.go`** (modified): `CreateTask`, `GetTask`, `DeleteTask` (A),
  `UpdateTask` (B), `MoveTask` and `CompleteTask` (C) deleted; the other stubs stay.

The work is 13 hand-written files, all of them in the Files table: about 1 200 lines of
implementation and about 1 400 lines of tests. Nothing outside the task file was touched:
`problem.go`, `validation.go`, `handler.go`, `completion.go`, `placement.go` and
`fixtures_test.go` are unchanged.

### Decisions

1. `updateTask` runs its read, its checks and its write in **one** `inTx` transaction, as
   the Contracts section asks, so the version check cannot race the write. The Owner time
   zone is loaded before that transaction and only when the patch carries `deadlineDate` or
   `deadlineTime`, so the write transaction stays one statement per row.
2. The "nothing differs" test of `updateTask` compares the merged **input** fields (`title`,
   `description`, the Deadline pair, `estimateMinutes`, `muted`). `search_text`,
   `checklist_total`, `checklist_done`, `deadline_at` and `deadline_set_at` are derived, so a
   stale derived value of a row another task wrote never causes a write.
3. `deadlineDate: null` clears `deadlineTime` in the same merge, exactly as the contract
   puts it; a `deadlineTime` value that arrives with a `null` or missing date is therefore
   the 400 `errors.deadlineTime = invalid_format` even when the date is cleared in the same
   request.
4. `renumber` lives in `task_moves.go` as the Files table says. Part A's `deleteTask`
   renumbered inline; Part C replaced that loop with the helper, the only churn the Parts
   forced on an earlier Part.
5. `CreateProject` answers `overdueCount` 0: a brand-new Project holds no Task, so 0 is its
   real count and not a placeholder. Every other Project answer reads `overdueCounts`.
6. `tasksError` is a second error mapper next to `projectsError` (same shape, its own log
   message); `problemFromValidation` and `problem.go` are untouched (D5), and the field
   codes of AC-3 and AC-8 come out of the 006 validator.
7. `checkTaskTitle` is shared by `CreateTask` and `mergeTaskPatch`. The contract's
   `maxLength` applies to the value the client sent, so a raw Title over 200 code points is
   `too_long` even when trimming would fit: AC-3's accepted 200 code points are sent without
   padding.
8. AC-12's Board («Готово» at Position 4, «Отменено» at 5) is built through the API —
   `CreateColumn` twice and a `MoveColumn` of «Готово» behind «Ревью» — instead of by direct
   SQL.
9. A test that needs a state of a later task uses direct SQL on `a.db`
   (`UPDATE tasks SET archived_at = …`), the way `fixtures_test.go` does; `archiveTask`
   stays 501 until 021.

### Deviations from the task file

- The Parts table estimates ≈1 550 hand-written lines; the delivery is larger (≈2 600 with
  the tests) while staying inside the 13 files of the Files table. No file beyond the table
  was added.
- `CreateColumn`/`MoveColumn` of 011 are used by the AC-12 test setup only; no 011 code
  changed.
- Everything else follows the Contracts, the Parts table and the Steps as written.

### Acceptance criteria

| Criterion | Proof |
|---|---|
| AC-1 | `internal/markdown/markdown_test.go` `TestCountChecklist`, `TestSearchText` |
| AC-2 | `tasks_test.go` `TestCreateTask/end_of_column`, `TestCreateTask/final_column_is_completed` |
| AC-3 | `TestCreateTask/validation`, `TestCreateTask/column_rules` |
| AC-4 | `TestGetTask` |
| AC-5 | `TestUpdateTask/derived_fields` |
| AC-6 | `TestUpdateTask/version_rule` |
| AC-7 | `TestUpdateTask/deadline` |
| AC-8 | `TestUpdateTask/estimate`, `TestUpdateTask/archived` |
| AC-9 | `TestDeleteTask` |
| AC-10 | `task_moves_test.go` `TestMoveTask/within_column`, `TestMoveTask/completion`, `TestMoveTask/no_change` |
| AC-11 | `TestMoveTask/errors` |
| AC-12 | `TestCompleteTask` |
| AC-13 | `deadlines_test.go` `TestOverdueCount` |
| AC-14 | `TestTimeZoneChangeRecomputesDeadlines` |

No criterion of this task is visual, so no screenshot is due.

### Verify lines

The seven lines of the Verify section were run as the Parts ask: lines 1–2 and 6 after Part
A, line 3 after Part B, line 4 after Part C, lines 5–6 after Part D, and line 7
(`go tool task verify`) at the end of every Part. `gen:check` passes with the two regenerated
`internal/db/store` files, and no generated file is hand-edited. `go tool task setup:web`
(`npm ci`) was run once: the worktree had no `web/node_modules`.

### Follow-ups

- 017 and 018 replace the zero `spentMinutes`, `attachmentCount` and `timeEntryCount` of
  `taskView`; `toAPICard` keeps its own zeros until then.
- 020 searches `search_text` and reuses `markdown.normalize`; 021 archives and restores;
  022 moves between Projects and reuses `completionOnMove`; 025 reads `deadline_set_at`.
- `deadline_set_at` is written on every Deadline change but no answer of this task carries
  it; only the Reminder rule of P-16.2 reads it.
- A time zone change writes one `UPDATE` per Task that has a Deadline, inside the settings
  transaction. That is fine for a personal Instance; if a database ever holds many thousands
  of dated Tasks, the recompute could move to a batch statement.
