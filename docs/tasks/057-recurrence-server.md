# 057 — Recurrence on the server

## Context

Phase P (P-1) adds the **Recurrence** of a Task (P-27): «Каждый день», «По дням недели», «Каждый месяц» and «Через N дней после выполнения». When a Task with a Recurrence becomes Completed, it gets one next copy with the next Deadline, and never a second one. P-4 (P) and P-15 (P) add the Card icon and the modal row; they are web.

What exists:

- ADR 0002: a Task becomes Completed only by entering a Final column, and `completionOnMove` (`internal/httpapi/completion.go`) is the one transition rule. Five bodies apply it: `moveTaskRow` and `completeTaskTx` in `internal/httpapi/task_moves.go` (013; `moveTask`, `completeTask`, the Bot «Готово» of 026 and «В следующую колонку» of 055), `moveTaskToProjectRow` in `move_to_project.go` (022), and `completeColumnTasks` and `moveColumnTasks` in `columns.go` (011: the Final flag of `updateColumn` and the Task move of `deleteColumn`).
- 017 stores Attachments as `attachments/<taskId>/<id>.<ext>` through `internal/attachments.Store` (A-12). `internal/markdown` has `CountChecklist` and `RemoveAttachmentImages` (A-13).
- 028 seeds through `internal/seed` (`data.go`, `seed.go`, `seed.sql`), and `TestSeedDerivedValues` pins seed.md.
- 052–055 added Tags, Importance, the Plan date, the weekday bitmask of Day rules and the Bot buttons.

This task adds migration 00013, the Recurrence field of `Task`, `Card` and `TaskPatch`, the pure next-Deadline rule, the Markdown and file helpers of the copy, the copy on every completion path, and the seed Recurrence. It follows P-6, P-27, ADR 0002, A-9, A-12 and A-13.

## Goal

A Task with a Recurrence gets exactly one next copy when it becomes Completed, on every completion path, and the seed Task «Оплатить коммунальные услуги» repeats every month.

## Dependencies

- 056 is `done` (or its branch `task/056-quick-capture-today` exists), and through it 052–055 and the v1 tasks 011, 013, 017, 022 and 028. Assumed facts:
  - `mergeTaskPatch(patch, row, location, now) (store.UpdateTaskFieldsParams, bool, error)` and `taskView(ctx, q, id)` in `internal/httpapi/tasks.go` (013); `UpdateTaskFieldsParams` carries `Importance` (052 B) and `PlanDate` (053 A).
  - `GetBoard` in `internal/httpapi/board.go` reads one map per kind per Board (`projectAttachmentCounts`, 052's Task Tags) and maps each Card with `toAPICard`.
  - 052: `ListTaskTagIDs` and `InsertTaskTag` (`tasks.sql`). 053 B: the weekday bitmask ↔ `[]apigen.IsoWeekday` helpers in `internal/httpapi/day_rules.go` (bit n − 1 = ISO weekday n) and the schema `IsoWeekday`. 053 A: `store.Column.IsPool`.
  - 054 A: `planning.AddDays(date, n)` and `planning.IsoWeekday(date)` in `internal/planning/dates.go`.
  - 055 C: `PostponeFromBot(ctx, id, step)` and `NextColumnFromBot` in `internal/httpapi/bot_actions.go`; the latter moves through `moveTaskRow`.
  - 017: `(*attachments.Store).RemoveTaskDir(taskID)` and the unexported `taskDir`, `fileName`; the queries `ListAttachmentsByTask` (oldest first) and `InsertAttachment`; `s.attachments` on `*httpapi.Server`. A-13: `checklistItemPattern` and `togglesFence` (`internal/markdown/markdown.go`), `attachmentImagePattern` and `findAttachmentImages` (`internal/markdown/attachments.go`).
  - `tz.DeadlineAt(date, timeOfDay, loc)`, `tz.LocalToday(loc, now)`, `(*Server).ownerLocation(ctx)`.
  - 028: `taskSpec`, `insertTask` and `SeedInsertTask` in `internal/seed`; `seedProject`, `seedBoard` and `seedCard` in `internal/httpapi/seed_test.go`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00013; blocks P/1…P/5 and P/6a…P/6e; `Task.recurrence`, `Card.hasRecurrence`, `TaskPatch.recurrence` with the checks of block P/1; the `month_day` capture.
- `planning.NextDeadlineDate`; `markdown.UncheckAll`, `markdown.ReplaceAttachmentIDs`; `(*attachments.Store).CopyFile`.
- `spawnRecurrenceCopy` and its calls on the five completion paths and in the two Bot callers.
- The seed Recurrence; the status words of the subsections this task builds.

## Out of scope

- The Card `repeat` icon, the modal row «Повтор» and its one/few/many forms — the web task of phase P.
- The kind of a Final column, and leaving out the copy for the kind cancellation if F-10 settles so — task 059.
- Making `Task.recurrence` and `Card.hasRecurrence` required — the contract close (docs/spec/api-planned.md, "Contract close").
- A Recurrence on `createTask` or on quick capture — none: a new Task has no Recurrence until `updateTask` sets one.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00013_recurrence.sql` | create | A | `task_recurrences`, `tasks.recurrence_copied_at` |
| `internal/db/queries/recurrence.sql` | create | A, C | the Recurrence reads and writes; then `SetRecurrenceCopied` |
| `api/openapi.yaml` | modify | A | blocks P/1…P/5, P/6a…P/6e |
| `docs/spec/api-planned.md` | modify | A | the moved blocks leave their heading and one line |
| `internal/httpapi/tasks.go` | modify | A | `recurrence` in `taskView`; the checks of block P/1; the write and `month_day` in `UpdateTask` |
| `internal/httpapi/tasks_test.go` | modify | A | AC-1, AC-2 |
| `internal/httpapi/board.go` | modify | A | `hasRecurrence` from one set per Board |
| `internal/httpapi/bot_actions.go` | modify | A, C | `month_day` on a Postpone; then `files` and `loc` to the completion bodies and the cleanup |
| `internal/httpapi/bot_actions_test.go` | modify | A, C | AC-2, Bot half; then AC-5, Bot paths |
| `internal/planning/recurrence.go` | create | B | `Recurrence`, `NextDeadlineDate` |
| `internal/planning/recurrence_test.go` | create | B | AC-3 |
| `internal/markdown/checklist.go` | create | B | `UncheckAll` |
| `internal/markdown/checklist_test.go` | create | B | AC-4 |
| `internal/markdown/attachments.go` | modify | B | `ReplaceAttachmentIDs` |
| `internal/markdown/attachments_test.go` | modify | B | AC-4 |
| `internal/attachments/store.go` | modify | B | `CopyFile` |
| `internal/attachments/store_test.go` | modify | B | AC-4 |
| `internal/httpapi/recurrence.go` | create | C | `spawnRecurrenceCopy` |
| `internal/httpapi/recurrence_test.go` | create | C | AC-5, AC-6 |
| `internal/httpapi/task_moves.go` | modify | C | `moveTaskRow` and `completeTaskTx` take `files` and `loc`; the callers read the location first and clean up after a rollback |
| `internal/httpapi/move_to_project.go` | modify | C | `moveTaskToProjectRow` spawns the copy |
| `internal/httpapi/columns.go` | modify | C | `updateColumn` lists the ids first and spawns after the Column write; `moveColumnTasks` passes its source as `excludeColumnID` |
| `internal/db/queries/tasks.sql` | modify | C | `InsertRecurrenceCopy`, `SetCopiedDescription` |
| `internal/db/queries/columns.sql` | modify | C | `ListColumnTasksToComplete` |
| `internal/seed/data.go` | modify | D | the Recurrence of «Оплатить коммунальные услуги» |
| `internal/seed/seed.go` | modify | D | write it |
| `internal/db/queries/seed.sql` | modify | D | `SeedInsertTaskRecurrence` |
| `internal/httpapi/seed_test.go` | modify | D | subtest `recurrence` |
| `docs/spec/data-model.md` | modify | D | status word of 00013 |
| `docs/spec/architecture.md` | modify | D | status words of the phase P text |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/recurrence.sql.go`, `internal/db/store/tasks.sql.go`, `internal/db/store/columns.sql.go`, `internal/db/store/seed.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks P/1…P/5 and P/6a…P/6e of `docs/spec/api-planned.md` (Phase P, Task 057 Part A) into `api/openapi.yaml`, each at the place its heading names, in the listed order. Each block leaves its heading line and the one line "Moved into `api/openapi.yaml` by task 057 Part A." in `api-planned.md`. The blocks add:

- schemas `RecurrenceKind` (`daily`, `weekdays`, `monthly`, `after_completion`) and `Recurrence {kind, weekdays, intervalDays}`: `weekdays` is `IsoWeekday[]` (at most 7, ascending, empty for every other kind), `intervalDays` an int32 1–365 or `null`; one schema for answers and `TaskPatch` (P/1);
- `Task.recurrence` (nullable `Recurrence`) and `Card.hasRecurrence` (boolean); always sent, optional in the schema until the contract close (P/2, P/3);
- `TaskPatch.recurrence` (clearable, `nullable.Nullable[Recurrence]`; `null` clears) (P/4);
- one sentence each in `updateTask` (P/5: set or clear; the `monthly` day number) and in `moveTask`, `completeTask`, `moveTaskToProject`, `updateColumn` and `deleteColumn` (P/6a…P/6e: the one next copy in the same transaction), with their new `Rules:` lines.

No new operation and no new error code.

### Database

Migration `internal/db/migrations/00013_recurrence.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00013, copied verbatim below `-- +goose Up`: the 1:1 side table `task_recurrences` (`task_id` primary key, `ON DELETE CASCADE`; `kind`, `weekdays`, `interval_days`, `month_day` with their CHECKs) and `tasks.recurrence_copied_at`.

| Name | Kind | Purpose |
|---|---|---|
| `GetTaskRecurrence` (`recurrence.sql`) | `:one` | the row of one Task; `sql.ErrNoRows` = no Recurrence |
| `UpsertTaskRecurrence` | `:exec` | `INSERT … ON CONFLICT (task_id) DO UPDATE` of `kind`, `weekdays`, `interval_days`, `month_day`, `updated_at` |
| `DeleteTaskRecurrence` | `:exec` | clears the Recurrence; `recurrence_copied_at` stays |
| `SetRecurrenceMonthDay` | `:exec` | `month_day = ?, updated_at = ?` of one row |
| `ListProjectRecurrenceTaskIDs` | `:many` | the ids of one Project's Tasks with a Recurrence (one set per Board) |
| `SetRecurrenceCopied` (Part C) | `:exec` | `UPDATE tasks SET recurrence_copied_at = ? WHERE id = ?`; no `version`, no `updated_at` |
| `InsertRecurrenceCopy` (`tasks.sql`, Part C) | `:one` | the copy with every carried column, `RETURNING id` |
| `SetCopiedDescription` (`tasks.sql`, Part C) | `:exec` | `description`, `search_text`, `checklist_total`, `checklist_done` of the new copy; no `version` change |
| `ListColumnTasksToComplete` (`columns.sql`, Part C) | `:many` | `SELECT id FROM tasks WHERE column_id = ? AND completed_at IS NULL ORDER BY position` |

### The Recurrence field (Part A, P-27, block P/1)

- Read: `taskView` adds `recurrence` from `GetTaskRecurrence`, `null` without a row; `weekdays` from the bitmask in ascending order, `[]` for every other kind (never `null`); `intervalDays` `null` unless `after_completion`. `Card.hasRecurrence` comes from one `ListProjectRecurrenceTaskIDs` set per Board, never a query per Card.
- Checks of a non-null `TaskPatch.recurrence`, reported with the other field errors of the request: kind `weekdays` with `[]` → `required` on `recurrence.weekdays`; another kind with weekdays → `invalid_format` on `recurrence.weekdays`; a repeated weekday → `duplicate` on `recurrence.weekdays`; `after_completion` with `intervalDays` `null` → `required` on `recurrence.intervalDays`; another kind with a number → `invalid_format` on `recurrence.intervalDays`. The validator already answers `out_of_range` for a weekday outside 1–7 and an `intervalDays` outside 1–365.
- Write, in the `UpdateTask` transaction after the Archived check: a rule that differs from the stored one (kind, weekdays, interval) → `UpsertTaskRecurrence`; `null` with a stored row → `DeleteTaskRecurrence`; an equal rule, or `null` without a row → no write. A changed Recurrence is a change of the Task's own fields: it makes the one `UpdateTaskFields` write happen (one `version + 1`, `updated_at = now`) and is not guarded by `version` (A-7).
- `month_day` (P-27 «Каждый месяц»): a `monthly` rule that is new (no row, or another kind before) takes the day of the Deadline date the request leaves, NULL without a Deadline. A request, or any Bot Postpone step (`PostponeFromBot`), that gives a Deadline to a Task whose row is `monthly` with `month_day IS NULL` sets the day of that Deadline date (`SetRecurrenceMonthDay`; it rides with the write that already bumped). A later Deadline change never moves it; a change of kind sets it again from the current Deadline.

### Pure rules and helpers (Part B)

- `internal/planning/recurrence.go`: `Recurrence{Kind string; Weekdays uint8; IntervalDays int; MonthDay int}` and `NextDeadlineDate(r Recurrence, prevDate, completedDate, today string) string`, on local date strings with no clock:
  - `daily`: the later of `prev + 1` and `today`;
  - `weekdays`: the first date after `prev` whose ISO weekday bit is set, then the next such dates while the date is before `today`;
  - `monthly`: for the month of `prev`, then each next month, `d = min(MonthDay, last day of that month)`; the answer is the first such date that is after `prev` and not before `today`. The search starts in the month of `prev`, because a Deadline moved before `MonthDay` leaves a match later in the same month. `MonthDay` 0 (NULL) takes the day of `prev`;
  - `after_completion`: `completedDate + IntervalDays`.
- `internal/markdown/checklist.go`: `UncheckAll(md string) string` rewrites `[x]` and `[X]` to `[ ]` on every line that matches the Checklist pattern of `CountChecklist`, outside fenced code; no other byte changes.
- `internal/markdown/attachments.go`: `ReplaceAttachmentIDs(md string, ids map[int64]int64) string` rewrites the target of every image `![…](/api/v1/attachments/<old>)` (optional title, the pattern of `RemoveAttachmentImages`) whose old id is in the map; every other image and byte stays.
- `internal/attachments/store.go`: `(*Store).CopyFile(oldTaskID, oldID, newTaskID, newID int64, ext string) error` creates `attachments/<newTaskID>/` (0o700) and copies the bytes of `attachments/<oldTaskID>/<oldID>.<ext>` to `<newID>.<ext>` through the one `os.Root`; it closes both files before it returns.

### The copy (Part C, P-27)

`spawnRecurrenceCopy(ctx context.Context, q *store.Queries, files *attachments.Store, taskID, completedAt, excludeColumnID int64, loc *time.Location) (newTaskID int64, err error)` in `internal/httpapi/recurrence.go`, inside the transaction, right after the write that made the Task Completed:

1. Read the Task and `GetTaskRecurrence`. No rule, or `recurrence_copied_at` set → return 0 and write nothing.
2. Next Deadline: no `deadline_date` → none. Else `date := planning.NextDeadlineDate(rule, deadline_date, localDate(completedAt), today)`, both local dates in `loc`; the time is kept; `deadline_at = tz.DeadlineAt(date, time, loc)`; `deadline_set_at = completedAt`.
3. Target: the Pool column of the Task's Project, else its Column at Position 0. Neither may be `excludeColumnID` (the source of a running `deleteColumn`, 0 elsewhere): then the first other Column by Position. Without that rule the copy would land in the Column being deleted, and `DeleteColumn` would fail on the `tasks.column_id` foreign key, which has no cascade. Position = `CountColumnTasks(target)`. `completed_at = completedAt` when the target is Final; such a copy is created Completed and makes no copy itself (P-27: the copy is created when the Task becomes Completed, so only a transition to Completed makes one).
4. `InsertRecurrenceCopy`: the Title, `markdown.UncheckAll(description)`, the Deadline of step 2, the Estimate, Muted, the Importance, no Plan date, `version` 1, `created_at = updated_at = completedAt`. Then its Tags (`ListTaskTagIDs` → `InsertTaskTag`) and its `task_recurrences` row (same kind, weekdays, interval, `month_day`). Then each Attachment of the source, oldest first: `InsertAttachment` (same file name, content type, ext, size and dimensions, `created_at = completedAt`) and `files.CopyFile`. Last, `SetCopiedDescription` with `markdown.ReplaceAttachmentIDs(description, oldToNew)`, its `search_text` and its checklist counts (none checked).
5. `SetRecurrenceCopied(taskID, completedAt)`: no `version` bump.
6. The caller: when the transaction fails after a copy wrote files, `files.RemoveTaskDir(newTaskID)` (the seed precedent). A failed file copy rolls the completion back: 500, logged, never a half copy.

The calls, each right after the completing write:

| Path | Body | Change |
|---|---|---|
| `moveTask` into a Final column from a non-Final one; Bot «В следующую колонку» | `moveTaskRow` | gains `files` and `loc`; spawns when `completionOnMove` set `completed_at` from NULL |
| `completeTask`; Bot «Готово» | `completeTaskTx` | gains `files` and `loc`; spawns after `MoveTaskRow` |
| `moveTaskToProject` into a Final column from a non-Final one | `moveTaskToProjectRow` | gains `files` and `loc`; spawns after `MoveTaskToProjectRow` |
| `updateColumn` with `isFinal` false → true | `UpdateColumn`, `completeColumnTasks` | `ListColumnTasksToComplete` before `CompleteColumnTasks`; spawn for each listed id after `UpdateColumn` wrote the flag, so a copy whose target is this Column sees it Final |
| `deleteColumn` with a Final target and a non-Final source | `moveColumnTasks` | spawn for each moved Task with `excludeColumnID = source.ID` |

Not completions (no copy): `createTask`, quick capture, a copy created in a Final column, a move between two Final columns, `restoreTask`, the seed. Every caller reads the Owner location with `s.ownerLocation` before its transaction (A-9) and passes `s.attachments`; `CompleteFromBot` and `NextColumnFromBot` change with the bodies.

### Seed (Part D)

seed.md "Tasks (phases B, C1, P)": «Оплатить коммунальные услуги» has «Каждый месяц». `taskSpec` gains the rule, and `seed.go` writes it with `SeedInsertTaskRecurrence(task_id, kind 'monthly', weekdays NULL, interval_days NULL, month_day = the day of the Task's Deadline date, created_at, updated_at)`. At the reference now the Deadline is D-1 = 2026-10-13, so `month_day` is 13.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — the Recurrence field | 1–7 | AC-1, AC-2 | 9 (≈ 450 lines; the moved YAML not counted) |
| B — pure rules and helpers | 8–12 | AC-3, AC-4 | 8 (≈ 450 lines) |
| C — the copy on every path | 13–19 | AC-5, AC-6 | 10 (≈ 480 lines) |
| D — seed | 20–24 | AC-7 | 6 (≈ 200 lines) |

Commits: `feat(tasks): the Recurrence field [task-057 part A]`, `feat(planning): next Deadline and copy helpers [task-057 part B]`, `feat(tasks): the Recurrence copy on every completion path [task-057 part C]`, `feat(seed): the seed Recurrence [task-057 part D]`.

- After A: `getTask`, `updateTask` and `getBoard` carry the Recurrence; no copy is made yet; verify is green.
- After B: the pure rule and the helpers exist and are tested; nothing calls them yet; verify is green.
- After C: every completion path makes the one copy; verify is green.
- After D: the seed Task repeats and the seed.md values hold; verify is green; the Report is written.

## Steps

Part A — the Recurrence field

1. Create `internal/db/migrations/00013_recurrence.sql`: line 1 `-- +goose Up`, then the 00013 block of `docs/spec/data-model.md`, Planned changes, verbatim.
2. Move blocks P/1…P/5 and P/6a…P/6e from `docs/spec/api-planned.md` into `api/openapi.yaml` (Contracts → API), leaving each heading and its "Moved into …" line.
3. Create `internal/db/queries/recurrence.sql` with the five Part A queries; run `go tool task gen`.
4. In `internal/httpapi/tasks.go`: `recurrence` in `taskView`; the checks; the write and `month_day` in `UpdateTask`; a changed Recurrence sets `changed` (Contracts → The Recurrence field). Reuse the weekday bitmask helpers of `day_rules.go`.
5. In `internal/httpapi/board.go` read `ListProjectRecurrenceTaskIDs` once per Board and set `hasRecurrence` on every Card. In `internal/httpapi/bot_actions.go` set `month_day` when a Postpone gives a `monthly` row its first Deadline.
6. Tests: `TestUpdateTaskRecurrence` (`tasks_test.go`); the `month_day` case of `TestPostponeFromBot` (`bot_actions_test.go`).
7. Run the Verify lines of Part A.

Part B — pure rules and helpers

8. Create `internal/planning/recurrence.go` and `recurrence_test.go` (`TestNextDeadlineDate`).
9. Create `internal/markdown/checklist.go` and `checklist_test.go` (`TestUncheckAll`).
10. Add `ReplaceAttachmentIDs` to `internal/markdown/attachments.go` and `TestReplaceAttachmentIDs` to `attachments_test.go`.
11. Add `CopyFile` to `internal/attachments/store.go` and `TestCopyFile` to `store_test.go`.
12. Run the Verify lines of Part B.

Part C — the copy on every path

13. Add `InsertRecurrenceCopy` and `SetCopiedDescription` to `tasks.sql`, `ListColumnTasksToComplete` to `columns.sql` and `SetRecurrenceCopied` to `recurrence.sql`; run `go tool task gen`.
14. Create `internal/httpapi/recurrence.go` with `spawnRecurrenceCopy` (Contracts → The copy).
15. In `task_moves.go`, `move_to_project.go` and `columns.go` call it on the five paths (the table above); `MoveTask`, `CompleteTask`, `MoveTaskToProject`, `UpdateColumn` and `DeleteColumn` read the Owner location before `inTx` and remove the copy's attachment directory after a failed transaction.
16. In `internal/httpapi/bot_actions.go` pass `s.attachments` and the location from `CompleteFromBot` and `NextColumnFromBot`, with the same cleanup.
17. Tests: `TestRecurrenceCopyPaths` and `TestRecurrenceCopyContent` (`recurrence_test.go`); `TestRecurrenceFromBot` (`bot_actions_test.go`). The existing move, complete and Column tests pass unchanged.
18. Search `internal/httpapi` for `completionOnMove` and `CompleteColumnTasks`, and check that every write which turns `completed_at` from NULL to a value is one of the five paths.
19. Run the Verify lines of Part C.

Part D — seed

20. Add `SeedInsertTaskRecurrence` to `internal/db/queries/seed.sql`; run `go tool task gen`.
21. In `internal/seed/data.go` give «Оплатить коммунальные услуги» its rule; in `internal/seed/seed.go` write the row (Contracts → Seed).
22. In `internal/httpapi/seed_test.go` add the subtest `recurrence` (AC-7).
23. In `docs/spec/data-model.md` and `docs/spec/architecture.md`, replace every mark `(phase P, planned: task 057)` with `(phase P, built: task 057)` and every `Status: planned (task 057 …)` with `Status: built (task 057)`.
24. Run the Verify lines of Part D; write the Report.

## Acceptance criteria

The reference now of seed.md is Wed 2026-10-14 11:00 Europe/Moscow (`2026-10-14T08:00:00Z`), so today is 2026-10-14.

- AC-1 (A): `updateTask {recurrence: {kind: weekdays, weekdays: [], intervalDays: null}}` → 400 `required` on `recurrence.weekdays`; `{kind: daily, weekdays: [1], intervalDays: null}` → `invalid_format` on `recurrence.weekdays`; `{kind: after_completion, weekdays: [], intervalDays: null}` → `required` on `recurrence.intervalDays`; `{kind: weekdays, weekdays: [1, 1], intervalDays: null}` → `duplicate`; `intervalDays` 366 → `out_of_range`. `{kind: weekdays, weekdays: [4, 1], intervalDays: null}` → 200, and `getTask` answers `weekdays` [1, 4]; together with a `title` change in the same request `version` grows by exactly 1; the same rule again changes nothing (`version` equal); `null` clears it (`recurrence` `null`); `getBoard` answers `hasRecurrence` true while it is set and false after. Oracle: P-27, block P/1 of `api/openapi.yaml`, `docs/spec/data-model.md` Planned changes 00013. Proof: `internal/httpapi/tasks_test.go` `TestUpdateTaskRecurrence`.
- AC-2 (A): `monthly` on a Task with Deadline 2026-01-31 stores `month_day` 31. On a Task without a Deadline it stores NULL, and the first Deadline set later fills it: `updateTask {deadlineDate: 2026-11-20}` → 20, and in a second Task the Bot «На завтра» at the reference now → 15. A later Deadline change keeps it (20 stays after `deadlineDate` 2026-12-05). A change of kind to `daily` and back to `monthly` takes the day of the current Deadline. Oracle: P-27 «Каждый месяц» (the day of the Deadline when the Recurrence is set, or of the first Deadline set after it). Proof: `internal/httpapi/tasks_test.go` `TestUpdateTaskRecurrence`, `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot`.
- AC-3 (B): `NextDeadlineDate`: `daily`, prev 2026-10-10, today 2026-10-14 → 2026-10-14; `weekdays` {Mon, Thu}, prev Thu 2026-10-15, today 2026-10-14 → Mon 2026-10-19; `monthly` 31, today 2026-01-15: prev 2026-01-31 → 2026-02-28, prev 2026-02-28 → 2026-03-31; `monthly` 13, prev 2026-10-13, today 2026-10-14 → 2026-11-13; `monthly` 20, prev 2026-10-05 (the Deadline moved earlier), today 2026-10-05 → 2026-10-20; `monthly` 31, prev 2026-02-10, today 2026-02-10 → 2026-02-28; `after_completion` 7, completed 2026-10-14 → 2026-10-21. Oracle: P-27 "the next matching date after the previous Deadline date" and its example 31 Jan → 28 Feb → 31 Mar, seed.md "Recurrence" (2026-11-13). Proof: `internal/planning/recurrence_test.go` `TestNextDeadlineDate`.
- AC-4 (B): `UncheckAll` on Description B of seed.md plus a fenced block that holds `- [x] code` unchecks every Checklist item outside the fence and changes no other byte; `ReplaceAttachmentIDs` with {5: 9} turns `![кран.png](/api/v1/attachments/5)` into `/9` and leaves `/50` and an unmapped `/7` as they are; `CopyFile` copies the bytes of `attachments/3/5.png` to `attachments/8/9.png`. Oracle: P-27 (Checklist items unchecked, image links point at the copies), A-12 (the file layout), A-13 (the Checklist and image patterns). Proof: `internal/markdown/checklist_test.go` `TestUncheckAll`, `internal/markdown/attachments_test.go` `TestReplaceAttachmentIDs`, `internal/attachments/store_test.go` `TestCopyFile`.
- AC-5 (C): each of `moveTask` into a Final column, `completeTask`, `moveTaskToProject` into a Final column, `updateColumn` with `isFinal` true and `deleteColumn` into a Final target creates exactly one copy of a recurring Task, none of a Task without a Recurrence, and none on a move between two Final columns. Moving the Task out of the Final column and completing it again creates no second copy. The Bot «Готово» and the Bot «В следующую колонку» into a Final column each create exactly one copy. `deleteColumn` of the Pool column, and of the Column at Position 0 in a Project without a Pool column, with a Final target: 204, the copy is at the end of the first remaining Column by Position, and no Task points at the deleted Column. Oracle: P-27 "one copy per Task, ever", ADR 0002 (completion only by entering a Final column), `docs/spec/data-model.md` `tasks.column_id` (no cascade). Proof: `internal/httpapi/recurrence_test.go` `TestRecurrenceCopyPaths`, `internal/httpapi/bot_actions_test.go` `TestRecurrenceFromBot`.
- AC-6 (C): a Task with Description B (1 of 3 items checked, one image), 1 Attachment, Tags [дом], Importance high, Estimate 60, Muted, Plan date today, 2 Time entries and the rule `weekdays` [1, 4], Deadline Thu 2026-10-15 18:00, completed at the reference now: its copy has the same Title; a Description with every item unchecked whose image link points at the copied Attachment, and that file holds the same bytes; Tags [дом]; Importance high; Estimate 60; Muted; the same rule; Deadline Mon 2026-10-19 18:00; no Time entries; Plan date `null`; `version` 1; and it sits at the end of the Pool column (in a second case without a Pool column, of the Column at Position 0). The source's `version` grows by exactly 1 and its `recurrence_copied_at` = now. Oracle: P-27 (what the copy carries and where it goes). Proof: `internal/httpapi/recurrence_test.go` `TestRecurrenceCopyContent`.
- AC-7 (D): on a database seeded at the reference now, `getBoard` «Дом» answers `hasRecurrence` true on «Оплатить коммунальные услуги» and false on every other Card; `getTask` answers `recurrence` `{kind: monthly, weekdays: [], intervalDays: null}`; `completeTask` on it creates exactly one copy: `deadlineDate` 2026-11-13, `deadlineTime` `null`, `tagIds` [дом], `estimateMinutes` `null`, `planDate` `null`, at the end of «Сделать» of «Дом»; moving the Task back to «Сделать» and completing it again creates none. Oracle: seed.md "Recurrence (phase P)" and "Tasks (phases B, C1, P)". Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/recurrence`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestUpdateTask|TestGetBoard|TestPostponeFromBot'
go tool task verify
```

Part B:

```
go tool task test:go:one PKG=./internal/planning RUN=TestNextDeadlineDate
go tool task test:go:one PKG=./internal/markdown RUN=.
go tool task test:go:one PKG=./internal/attachments RUN=TestCopyFile
go tool task verify
```

Part C:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestRecurrence|FromBot|TestDeleteColumn|TestCompleteTask|TestMoveTask|TestUpdateColumn'
go tool task verify
```

Part D:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN=TestSeedDerivedValues
go tool task test:go:one PKG=./internal/seed RUN=TestRun
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to `docs/spec/data-model.md`, Planned changes, 00013, below the goose annotation (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks P/1…P/5 and P/6a…P/6e (each leaves its heading and the "Moved into …" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `docs/spec/data-model.md` and `docs/spec/architecture.md` say `built` in every mark that named task 057 as planned: `(phase P, built: task 057)` and `Status: built (task 057)`.
- Every write that makes a Task Completed calls `spawnRecurrenceCopy` in its own transaction; no other code creates a copy.

## Notes for the worker

- This task relies on F-1 and F-10 (docs/spec/api-planned.md, "Open decisions"). The Owner settled them on 2026-10-24 with the "Used now" options, as this file states them.
- Never call `time.Now()` (A-9): read the Owner zone before the transaction, take every local date from `tz.LocalToday` or `time.UnixMilli(ms).In(loc)`, and keep `NextDeadlineDate` on date strings. Close every DB handle and file in `t.Cleanup` (Windows cannot delete open files).
- sqlc: wrap any `EXISTS` in `CAST(… AS INTEGER)`; use distinct `sqlc.arg` names when one value feeds a nullable and a non-null column.
- `taskView` and `toAPICard` must set `recurrence` and `hasRecurrence` on every answer: they are "Always sent"; `weekdays` is a non-nil slice (a nil slice is sent as `null`).
- The Recurrence lives in its own table, so `UpdateTaskFields` gains no column here. Any `UpdateTaskFieldsParams` built by hand (the Bot actions) still copies every column from the row.
- `CompleteColumnTasks` writes every not yet Completed Task of a Column at once; list the ids first, or the copies cannot know which Tasks changed. An Archived Task is never in that list (it is already Completed).
- Blocks P/1…P/5 and P/6a…P/6e are copied contract text, not hand-written lines: they do not count in the ≈ lines of the Parts table and are no reason to stop (their oracle is the byte-identical move). Part A moves ≈ 69 YAML lines; each appears twice in the diff (added to `api/openapi.yaml`, removed from `docs/spec/api-planned.md`).
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A — the Recurrence field (`5d1c698`):

- `internal/db/migrations/00013_recurrence.sql`: `-- +goose Up` plus the 00013 DDL of `docs/spec/data-model.md`, byte-identical (`diff` of the block against the file below line 1 is empty).
- `api/openapi.yaml`: blocks P/1…P/5 and P/6a…P/6e moved from `docs/spec/api-planned.md`, each at its place and in order; the six `Rules:` lines replaced as the headings say. A check script found each block of `main:docs/spec/api-planned.md` as a byte-identical substring of `api/openapi.yaml`. `api-planned.md` keeps each heading and the line "Moved into `api/openapi.yaml` by task 057 Part A."
- `internal/db/queries/recurrence.sql`: `GetTaskRecurrence`, `UpsertTaskRecurrence`, `DeleteTaskRecurrence`, `SetRecurrenceMonthDay`, `ListProjectRecurrenceTaskIDs`. Generated code is regenerated (`internal/apigen`, `internal/db/store`, `web/src/api/gen`).
- `internal/httpapi/recurrence.go` (new): `taskRecurrence`, `recurrenceOf` (`weekdays` ascending and never `null`, `intervalDays` `null` unless `after_completion`), `checkRecurrence` (the five field codes of block P/1), `recurrenceChanged`, `writeRecurrence` (upsert / delete / no write; `month_day` of a new `monthly` rule from the Deadline date the request leaves), `captureMonthDay`, `projectRecurrenceSet`.
- `internal/httpapi/tasks.go`: `taskView` answers `recurrence`. `UpdateTask` reads the row in its transaction after the Archived check. `mergeTaskPatch` reports the Recurrence checks with the other field errors and counts a changed Recurrence as a change (one `UpdateTaskFields` write, one `version + 1`, not guarded by `version`). Then `writeRecurrence` runs.
- `internal/httpapi/board.go`: one `ListProjectRecurrenceTaskIDs` set per Board; `toAPICard` sets `hasRecurrence` on every Card.
- `internal/httpapi/bot_actions.go`: `PostponeFromBot` fills a `monthly` row without a day from the new Deadline date (no extra bump).

Part B — pure rules and helpers (`75c806c`):

- `internal/planning/recurrence.go`: `Recurrence`, the kind constants and `NextDeadlineDate` (daily, weekdays, monthly with the search from the month of `prev`, after_completion), on date strings only.
- `internal/markdown/checklist.go`: `UncheckAll`. `internal/markdown/attachments.go`: `ReplaceAttachmentIDs` (the pattern of `RemoveAttachmentImages`, fences skipped).
- `internal/attachments/store.go`: `(*Store).CopyFile` through the one `os.Root`: `MkdirAll` 0o700, an `O_EXCL` target, both files closed, a partial target removed.

Part C — the copy on every path (`ef83b17`):

- Queries: `SetRecurrenceCopied` (`recurrence.sql`), `InsertRecurrenceCopy` and `SetCopiedDescription` (`tasks.sql`), `ListColumnTasksToComplete` (`columns.sql`).
- `internal/httpapi/recurrence.go`: `spawnRecurrenceCopy` with the contract signature (steps 1–5 of Contracts → The copy), its helpers `nextDeadline`, `recurrenceTarget`, `copyTaskTags`, `copyAttachments`, and `recurrenceCopies` (files, location, created ids; `spawn`, `discard`).
- The calls: `moveTaskRow` (when `completed_at` goes from NULL to a value), `completeTaskTx` (after `MoveTaskRow`), `moveTaskToProjectRow` (same condition), `UpdateColumn` (`ListColumnTasksToComplete` before `CompleteColumnTasks`, spawn after `UpdateColumn` wrote the flag), `moveColumnTasks` (spawn after all moves, `excludeColumnID = source.ID`). `MoveTask`, `CompleteTask`, `MoveTaskToProject`, `UpdateColumn`, `DeleteColumn` and `CompleteFromBot` read the Owner location before `inTx` (`newRecurrenceCopies`); `NextColumnFromBot` uses the location that `botPress` reads. Every caller calls `discard` (`RemoveTaskDir` of each copy) after a failed transaction.
- Step 18 search: the writes that turn `completed_at` from NULL to a value are `MoveTaskRow` (in `moveTaskRow`, `completeTaskTx` and `moveColumnTasks`; `RestoreTask` keeps `completed_at`, `UncompleteColumnTasks` clears it), `MoveTaskToProjectRow` and `CompleteColumnTasks`. Each is one of the five paths and calls `spawn`. `InsertTask`, `InsertCapturedTask`, `InsertRecurrenceCopy` and the seed create a Task Completed in a Final column; they are not completions (Contracts → "Not completions").

Part D — seed:

- `internal/db/queries/seed.sql`: `SeedInsertTaskRecurrence`. `internal/seed/data.go`: `taskSpec.Recurrence`; «Оплатить коммунальные услуги» gets `monthly`. `internal/seed/seed.go`: `insertRecurrence` writes `month_day` = the day of the Task's Deadline date (13 at the reference now).
- `docs/spec/data-model.md`: `Status: built (task 057).` on 00013. `docs/spec/architecture.md`: the two marks now say `(phase P, built: task 057)`.

No web file changed except the regenerated `web/src/api/gen`.

### Decisions

- The Part A helpers of the Recurrence field live in `internal/httpapi/recurrence.go`, created in Part A. The Files table creates that file in Part C, and Part C adds the copy to the same file. This is a file-split choice: `tasks.go` keeps only the calls.
- The five completion bodies take one `*recurrenceCopies` (the `s.attachments` store, the Owner location and the ids of the copies created) in place of the two parameters `files` and `loc`. `updateColumn` and `deleteColumn` can make several copies in one transaction, and the caller must remove the files of all of them after a rollback. `spawnRecurrenceCopy` keeps the contract signature; `recurrenceCopies.spawn` calls it.
- `InsertRecurrenceCopy` writes the unchecked Description with its `search_text` and Checklist counts. `SetCopiedDescription` runs only when `ReplaceAttachmentIDs` changed the Description (a copy with an image link). The result is the same as an unconditional write, with one statement less.
- The `task_recurrences` row of the copy is written with `UpsertTaskRecurrence` (`created_at = updated_at = completedAt`). The Contracts list no extra insert query.
- `moveColumnTasks` collects the Tasks it completed and spawns their copies after the loop. Otherwise a copy in the delete target could take a Position that a moved Task takes next.
- `checkRecurrence` also answers `out_of_range` for a weekday outside 1–7 and an `intervalDays` outside 1–365. The validator answers these first; the check keeps a database CHECK from ever giving a 500, as `checkDayRule` does.
- In `UpdateTask`, `month_day` is captured through `captureMonthDay` only when the rule does not change. A changed rule is upserted with its own `month_day`: the day of the current Deadline for a new `monthly` rule, NULL for the other kinds.
- A copy whose source has Attachments fails with an error (the completion rolls back, 500) when the Server has no attachment store. Only the Bot test server (`httpapi.New` without `Attachments`) has none. This avoids a nil dereference.
- `NextDeadlineDate` answers `""` for a date that does not parse or for a `weekdays` rule without a bit. `spawnRecurrenceCopy` treats `""` as an error (500, rolled back); only corrupt data can reach it.
- The seed Recurrence row takes `created_at = updated_at = createdAt` (now − 240 h). seed.md gives it no stamp, and Tags and Day rules use the same rule.

### Deviations

- None in behavior or contract. Size: Part A ≈ 290 hand-written production lines (the moved YAML not counted), Part B ≈ 280, Part C ≈ 450, Part D ≈ 50. No commit is near 1 000 production lines.

### Follow-ups

- The recorded mockup fixtures (`web/mockups/fixtures/recorded/**`) carry no planned field yet (no `planDate` either). The DoD forbids web changes here, so this task did not run `go tool task mockups:fixtures`. Task 074 or the contract close can re-record them.

### Acceptance criteria and oracles

The task-reviewer runs on the same model as this session, so it is not an oracle here. Each criterion names its independent oracle; the test named with it is the regression pin.

- AC-1: block P/1 of `api/openapi.yaml` (the field codes `required`, `invalid_format` and `duplicate` on `recurrence.weekdays` and `recurrence.intervalDays`; `maximum: 365` gives `out_of_range` through the generated validator), P/2 and P/3 (always sent), `docs/spec/data-model.md` Planned changes 00013 and its version rule (one `version + 1` per request, no write for an equal rule), P-27. Pin: `internal/httpapi/tasks_test.go` `TestUpdateTaskRecurrence`. It checks the five 400s (and `monthly` with N), weekdays [4, 1] read back as [1, 4], one bump together with a Title change, no bump for the same rule, `null` clears it (the raw JSON says `null`), `hasRecurrence` true and then false, and no bump for `null` without a row.
- AC-2: P-27 «Каждый месяц» (the day of the Deadline when the Recurrence is set, or of the first Deadline set after it) and data-model.md 00013 (`month_day` NULL until a Deadline gives it). Pins: `TestUpdateTaskRecurrence/month_day` (31; NULL → 20 → still 20 after 2026-12-05; `daily` → NULL; `monthly` again → 5) and `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot/month_day` (15 after «На завтра» at 2026-10-14 11:00 Moscow, one bump, kept after «Через неделю»).
- AC-3: P-27 ("the next matching date after the previous Deadline date", the example 31 Jan → 28 Feb → 31 Mar) and seed.md "Recurrence (phase P)" (2026-11-13). Pin: `internal/planning/recurrence_test.go` `TestNextDeadlineDate`: every AC case, plus daily without catch-up, the weekdays catch-up, `MonthDay` 0 and December → January.
- AC-4: P-27 (items unchecked, image links point at the copies), A-12 (`attachments/<taskId>/<id>.<ext>`), A-13 (the Checklist and image patterns). Pins: `internal/markdown/checklist_test.go` `TestUncheckAll` (Description B plus a fence with `- [x] code`; markers, `X`, CRLF, non-items), `internal/markdown/attachments_test.go` `TestReplaceAttachmentIDs` ({5: 9}; `/50` and `/7` stay; a title is kept; a fence and a plain link stay) and `internal/attachments/store_test.go` `TestCopyFile` (3/5.png → 8/9.png with the same bytes; the source stays; no overwrite; no leftover after a missing source).
- AC-5: P-27 "one copy per Task, ever", ADR 0002 (completion only by entering a Final column), `docs/spec/data-model.md` `tasks.column_id` (no cascade). Pins: `internal/httpapi/recurrence_test.go` `TestRecurrenceCopyPaths`. For each of the five paths it checks one copy of a recurring Task and none of a plain one, and no second copy after a re-completion (moveTask, completeTask, updateColumn off and on). It also checks no copy for Final → Final (moveTask, moveTaskToProject) or for a create in a Final column, the copy into the Column at Position 0 that has just become Final (created Completed), and deleteColumn of the Pool column and of the Column at Position 0 (204, the copy at the end of «В работе», no Task left in the deleted Column). A mutation that drops the `excludeColumnID` rule makes both deleteColumn cases answer 500. Bot paths: `internal/httpapi/bot_actions_test.go` `TestRecurrenceFromBot` («Готово» twice → 1 copy; «В следующую колонку» into Готово → 1; into «В работе» → 0).
- AC-6: P-27 (what the copy carries and where it goes) and data-model.md (`version` defaults to 1; `recurrence_copied_at` has no bump). Pin: `TestRecurrenceCopyContent`, with a Pool column («В работе») and without one («Сделать»). It checks the Title; Description B unchecked, with the image id of the copied Attachment and its file byte-identical; Tags [дом]; high; 60; Muted; the rule [1, 4]; 2026-10-19 18:00 (15:00 UTC); no Time entries; Plan date `null`; `version` 1; the end of the target Column; the source `version + 1` and `recurrence_copied_at` = now. Its third case removes the source file: completeTask answers 500, the source stays as it was, and no copy row or copy directory remains.
- AC-7: seed.md "Recurrence (phase P)" (the Card shows `repeat`; the copy has Deadline 2026-11-13 with no time, Tags «дом», no Estimate and no Plan date, at the end of «Сделать» of «Дом») and "Tasks (phases B, C1, P)" (only «Оплатить коммунальные услуги» has a Recurrence, «Каждый месяц»). Pin: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/recurrence`. It runs last, because it completes a seed Task.

Visual criteria: none. The task changes no UI, so there are no screenshots.

### Verify

Parts A–D: every `go tool task` line of `## Verify` passes, `go tool task verify` included.
