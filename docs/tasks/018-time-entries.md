# 018 — Time entries and Spent time

## Context

P-9 lets the Owner record manual **Time entries** (date, whole minutes, note) on a **Task** and compare **Spent time** with the **Estimate**. Earlier tasks leave the slots: 006 answers `listTimeEntries`, `createTimeEntry`, `updateTimeEntry` and `deleteTimeEntry` with 501 stubs in `internal/httpapi/stubs.go`; 011 (`GetBoard` and `toAPICard` in `internal/httpapi/board.go`) and 013 (`taskView(ctx, q, id)` in `internal/httpapi/tasks.go`, the one builder of every `apigen.Task`) send `spentMinutes = 0` and `timeEntryCount = 0`, set in Go. 009 provides `(*Server).ownerLocation(ctx)` and `tz.LocalToday` (`internal/tz`) and, on the web, `useOwnerTimeZone()` (`web/src/features/settings/ownerTimeZone.tsx`); 004 provides `parseDuration` and `formatDuration` (`web/src/lib/duration.ts`), `formatDeadline` and `todayLocal` (`web/src/lib/dates.ts`); 014 renders the Card meta row in `web/src/features/board/Card.tsx` with slot 4 empty; 015 renders `web/src/features/task/TaskModal.tsx` with a «Время» comment slot and saves fields through `useTaskAutosave(task).save(patch)`. This task adds the `time_entries` table, the four operations, real totals on Cards and Tasks, the «Время» block of the Task modal and the Card item "Spent time / Estimate". Later tasks build on it: 019 (Timesheet) reuses the row actions, the edit fields and the mutation hook; 023 reuses `SpentEstimate` in Agenda rows; 021 and 023 read `time_entries` for their own Spent time; 028 seeds Time entries.

## Goal

The Owner sets an Estimate and adds, edits and deletes Time entries in the Task modal, and every Card shows Spent time / Estimate per P-9.

## Dependencies

- 015 and 004 are `done` (with them 006, 009, 010, 011, 013, 014). Facts this task assumes:
  - 006: `internal/httpapi/stubs.go` holds the four time-entry stubs; typed errors in `internal/httpapi/problem.go`: `NotFound()` (404 `not_found`), `Conflict(code)` (409), `Validation(map[string]apigen.FieldCode)` (400 `validation_failed`); the request validator answers schema errors with the field codes of `problemFromValidation` (D5); `web/src/api/errors.ts` turns an `ApiError` into the `errors.<code>` message.
  - 010: `(*Server).inTx(ctx, func(q *store.Queries) error) error` in `internal/httpapi/tx.go`; the test harness `newTestAPI(t)` with `do(method, path, body)`, `clock *clock.Fake`, `db *sql.DB`. 011: `readTask(t, db, id)` (with `Version`) in `internal/httpapi/fixtures_test.go`.
  - 009: `(*Server).ownerLocation(ctx) (*time.Location, error)` in `internal/httpapi/settings.go` (UTC while `settings.time_zone` is NULL), `tz.LocalToday(loc, now)` → `YYYY-MM-DD`; web `OwnerTimeZoneProvider` and `useOwnerTimeZone()` in `web/src/features/settings/ownerTimeZone.tsx`.
  - 013: `taskView(ctx context.Context, q *store.Queries, id int64) (apigen.Task, error)` in `internal/httpapi/tasks.go`.
  - 004: `parseDuration(input): number | null`, `formatDuration(minutes): string` («45 мин», «2 ч 30 мин», «0 мин» for 0), `formatDeadline(date, time, tz, now)`, `todayLocal(tz, now)`.
  - 014: `Card.tsx` with meta slot 4 empty and `web/src/features/board/Card.test.tsx`.
  - 015: `useTaskAutosave(task)` (`web/src/features/task/useTaskAutosave.ts`) returns `save(patch)` with the «Сохранение…» / «Сохранено» indicator; `TaskModal.tsx` has a «Время» comment slot in the desktop right pane (before the «Вложения» slot) and in the mobile column (after the Description); `calendarLabelFormats` in `web/src/lib/dates.ts` (`monthLabelFormat` and `weekdayFormat` functions that upper-case the first letter of the dayjs `ru` output, brief 8.2).
- Where an earlier task uses other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity).

## In scope

- Migration `time_entries`; sqlc queries in `internal/db/queries/time_entries.sql`.
- Operations `listTimeEntries`, `createTimeEntry`, `updateTimeEntry`, `deleteTimeEntry` (P-7, P-9, P-13 read-only rule).
- Real `spentMinutes` and `timeEntryCount` in `getBoard` Cards and in every `Task` response.
- Task modal «Время» block (brief 8.1): «Оценка» with chips, «Затрачено», progress bar with «Осталось» / «Перерасход», Time entry list with inline edit and delete popover, form «Добавить время»; read-only for Archived Tasks.
- Card meta item 4 "Spent time / Estimate" (brief 7.3, 7.4).

## Out of scope

- Timesheet page `/time` and `getTimesheet` — 019.
- Spent time in Agenda rows — 023; in Archive rows (`listArchive`) — 021.
- Seed Time entries — 028. `Ctrl+Enter` submit helper — 031.
- Any timer (P-9: not in v1). Mobile Board changes — 030 (the «Время» block follows the 015 mobile order here).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00006_time_entries.sql` | create | DDL below |
| `internal/db/queries/time_entries.sql` | create | sqlc queries below |
| `internal/httpapi/time_entries.go` | create | four handlers, `toAPITimeEntry`, `taskTimeTotals`, `projectTimeTotals` |
| `internal/httpapi/time_entries_test.go` | create | API tests |
| `internal/httpapi/tasks.go` | modify | Task builder: real `SpentMinutes`, `TimeEntryCount` |
| `internal/httpapi/board.go` | modify | `GetBoard`: real Card totals |
| `internal/httpapi/stubs.go` | modify | delete the four stubs |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/time/spentEstimate.ts` | create | `spentEstimateView`, `progressView` |
| `web/src/features/time/spentEstimate.test.tsx` | create | unit tests |
| `web/src/features/time/SpentEstimate.tsx` | create | Card (later Agenda) item |
| `web/src/features/time/useTimeEntryMutations.ts` | create | create / update / delete + invalidation + error notification |
| `web/src/features/time/TimeEntryRow.tsx` | create | `TimeEntryRow`, `TimeEntryEditFields`, `EditTimeEntryButton`, `DeleteTimeEntryButton`, `useRowActionsVisible` |
| `web/src/features/time/TimeEntryForm.tsx` | create | «Добавить время» |
| `web/src/features/time/TimeBlock.tsx` | create | «Время» block with `EstimateField` |
| `web/src/features/time/TimeBlock.test.tsx` | create | integration tests (MSW) |
| `web/src/features/task/TaskModal.tsx` | modify | place `TimeBlock` |
| `web/src/test/msw/handlers.ts` | modify | default `http.get('/api/v1/tasks/:taskId/time-entries', () => HttpResponse.json([]))` (Part C, Step 17) |
| `web/src/features/board/Card.tsx` | modify | meta item 4 |
| `web/src/features/board/Card.test.tsx` | modify | Card cases |

Generated (do not edit): `internal/db/store/time_entries.sql.go`, `internal/db/store/models.go` (sqlc).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/TimeEntry`, `TimeEntryCreate`, `TimeEntryPatch`. The 006 request validator answers schema errors first (missing `workDate` or `minutes` → `required`; `minutes` outside 1–1440 → `out_of_range`; raw `note` over 500 → `too_long`; `workDate` not matching `^\d{4}-\d{2}-\d{2}$` → `invalid_format`). The handlers add the checks below and repeat the range checks. Errors use the 006 constructors: `NotFound()`, `Conflict(code)` with the generated `apigen.ErrorCode` constant of `task_archived`, `Validation(map[string]apigen.FieldCode{…})` for field errors (400 `validation_failed` with `errors.<field>`). All four: 401 `unauthorized`, 500 `internal`. Now = `clock.Now()`; timestamps in Unix ms. Today = `tz.LocalToday(loc, now)` with `loc` from `s.ownerLocation(ctx)` (A-9).

- `listTimeEntries` — `GET /api/v1/tasks/{taskId}/time-entries` (P-9). No such Task → 404 `not_found`. 200: array of `TimeEntry` ordered `work_date DESC, created_at DESC, id DESC`; `[]` when none (A-7). Archived Tasks are listed too.
- `createTimeEntry` — `POST /api/v1/tasks/{taskId}/time-entries` (P-7, P-9). In one `inTx`, in this order: Task exists (404 `not_found`) → Task not Archived (409 `task_archived`) → `workDate` parses with `time.Parse("2006-01-02", …)` (else `errors.workDate = invalid_format`, e.g. `2026-02-30`) and is ≤ today (else `in_future`) → `minutes` 1–1440 (else `out_of_range`) → `note` = `strings.TrimSpace(note)` (absent = `""`) with at most 500 code points, `utf8.RuneCountInString` (else `too_long`). Completed Tasks accept entries. Insert with `created_at = updated_at = now`. 201: the new `TimeEntry`.
- `updateTimeEntry` — `PATCH /api/v1/time-entries/{entryId}` (P-9). Merge (A-7): absent fields stay; `note: ""` clears. In one `inTx`: entry exists (404) → its Task not Archived (409 `task_archived`) → the rules above for the fields present only. A body without fields returns the entry without a write. Otherwise write the merged `work_date`, `minutes`, `note` and `updated_at = now`. 200: the `TimeEntry`.
- `deleteTimeEntry` — `DELETE /api/v1/time-entries/{entryId}` (P-9). In one `inTx`: entry exists (404) → Task not Archived (409 `task_archived`) → delete. 204.
- None of the four writes the `tasks` row: Task `version` and `updatedAt` stay (`Task.version` in the contract).
- `getBoard` Cards and every `Task` response (all operations that return a Task): `spentMinutes` = sum of the Task's `minutes`, `timeEntryCount` = number of its Time entries; both 0 without entries. `timeEntryCount` feeds the P-4 delete confirm of 014/015 unchanged.

### Database

`internal/db/migrations/00006_time_entries.sql` (goose annotation, then the DDL verbatim from data-model.md):

```sql
-- +goose Up
CREATE TABLE time_entries (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  work_date  TEXT    NOT NULL,           -- local date, <= today in the Owner time zone at write time
  minutes    INTEGER NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
  note       TEXT    NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX time_entries_task ON time_entries(task_id, work_date);
CREATE INDEX time_entries_date ON time_entries(work_date);
```

`internal/db/queries/time_entries.sql` (checked with sqlc v1.31.1; generated Go types in Notes):

```sql
-- name: GetTaskArchivedAt :one
SELECT archived_at FROM tasks WHERE id = ?;

-- name: ListTimeEntriesByTask :many
SELECT * FROM time_entries
WHERE task_id = ?
ORDER BY work_date DESC, created_at DESC, id DESC;

-- name: GetTimeEntryForWrite :one
SELECT te.id, te.task_id, te.work_date, te.minutes, te.note, te.created_at, te.updated_at,
       t.archived_at AS task_archived_at
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
WHERE te.id = ?;

-- name: InsertTimeEntry :one
INSERT INTO time_entries (task_id, work_date, minutes, note, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateTimeEntry :one
UPDATE time_entries
SET work_date = ?, minutes = ?, note = ?, updated_at = ?
WHERE id = ?
RETURNING *;

-- name: DeleteTimeEntry :exec
DELETE FROM time_entries WHERE id = ?;

-- name: GetTaskTimeTotals :one
SELECT CAST(COALESCE(SUM(minutes), 0) AS INTEGER) AS spent_minutes,
       COUNT(*) AS time_entry_count
FROM time_entries
WHERE task_id = ?;

-- name: ListProjectTimeTotals :many
SELECT te.task_id,
       CAST(SUM(te.minutes) AS INTEGER) AS spent_minutes,
       COUNT(*) AS time_entry_count
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
WHERE t.project_id = ?
GROUP BY te.task_id;
```

Go helpers in `time_entries.go`: `type timeTotals struct{ spent, count int32 }`; `taskTimeTotals(ctx context.Context, q *store.Queries, taskID int64) (timeTotals, error)`; `projectTimeTotals(ctx context.Context, q *store.Queries, projectID int64) (map[int64]timeTotals, error)` (a missing task id means zero).

### UI

No new route. Frames (brief §13): `50-task-modal` (brief 8.5 row 1: «3 ч», «45 мин», bar 25 %, «Осталось 2 ч 15 мин», entry «Вчера · 45 мин · Структура», form date «Сегодня»), `53-task-overrun` (row 3: bar 67 % + 33 % red, «Перерасход 1 ч»), `55-task-archived` (row 4: read-only «Время»), `20-board-work` and `22-board-renovation` (Card values of brief 7.7), `39-card-states` (zero Spent time, overrun, Completed + overrun).

Strings (add to `web/src/i18n/ru.ts`; reuse an existing key with the same text and meaning, e.g. 010's `common.cancel`, `common.delete`):

| Key | String | Source |
|---|---|---|
| `time.title` | «Время» | P-9, P-15 |
| `time.estimate` | «Оценка» | P-20 |
| `time.spent` | «Затрачено» | P-20 |
| `time.remaining` | «Осталось {value}» | P-9 |
| `time.overrun` | «Перерасход {value}» | P-9 |
| `time.durationError` | «Введите время, например 1ч 30м» | P-9 |
| `time.addTitle` | «Добавить время» | P-9 |
| `time.date` / `time.duration` / `time.note` | «Дата» / «Длительность» / «Заметка» | brief §12.2 |
| `time.durationPlaceholder` | «1ч 30м» | brief 8.1 (P-9 example) |
| `time.add` | «Добавить» | brief 8.1 |
| `time.addChip` | «+{value}» | P-9 («+15 мин») |
| `time.spentOfEstimate` | «{spent} / {estimate}» | P-9 («1 ч 30 мин / 4 ч») |
| `time.edit` | «Изменить» | brief §12.2 |
| `time.deleteConfirm` | «Удалить запись?» | brief §12.2 |
| `common.delete` / `common.cancel` | «Удалить» / «Отмена» | P-4, brief §12.2 |

Chip labels are computed: Estimate chips `formatDuration(m)` for 30, 60, 120, 240, 480 («30 мин», «1 ч», «2 ч», «4 ч», «8 ч»); Time entry chips `t('time.addChip', { value: formatDuration(m) })` for 15, 30, 60.

`spentEstimate.ts` (pure, no React):

- `spentEstimateView(spent: number, estimate: number | null): { text: string; overrun: boolean } | null` (brief 7.4): estimate set → `text` = `t('time.spentOfEstimate', …)` with both values through `formatDuration`, `overrun` = `spent > estimate` (spent 0 → «0 мин / 4 ч», not overrun); no estimate and spent > 0 → `{ text: formatDuration(spent), overrun: false }`; neither → `null`.
- `progressView(spent: number, estimate: number | null): { sections: { value: number; overrun: boolean }[]; caption: string; captionOverrun: boolean } | null`: estimate `null` → `null`. spent ≤ estimate → one section `spent / estimate × 100`, caption «Осталось {formatDuration(estimate − spent)}» (spent = estimate → «Осталось 0 мин»). spent > estimate → sections `estimate / spent × 100` and `100 − that` (`overrun: true`), caption «Перерасход {formatDuration(spent − estimate)}», `captionOverrun: true`.

`SpentEstimate` (props `{ spentMinutes: number; estimateMinutes: number | null }`, renders nothing for `null`): Lucide `Clock` 12 + text 11/16, tabular figures; dimmed, or `var(--mj-overdue)` for icon and text when `overrun`, also on Completed Cards under the 0.6 opacity (brief 7.3). On the Card it is meta item 4 (after Attachments, before Muted) and counts for "meta row has at least one item".

`TimeBlock` (props `{ task: Task; onEstimateSave: (estimateMinutes: number | null) => void }`), in 015's «Время» comment slots: desktop right pane after the property rows and before the «Вложения» slot; mobile column after the Description (P-15, brief 8.3). `Stack` gap 8:

- `Title order={3}` «Время» (14/20 600).
- `EstimateField`: `TextInput` with `label` «Оценка» above the field (Mantine label; brief 8.1: every «Время» input has its label above), full width (288 px), value `formatDuration(task.estimateMinutes)` or empty; under it five `Button`s size `compact-xs`, variant default (the Estimate chips). Blur or Enter: trimmed empty → `onEstimateSave(null)` only if an Estimate exists; else `m = parseDuration(text)`; `m === null`, `m < 1` or `m > 59940` → field error «Введите время, например 1ч 30м», no save, text kept; valid → `onEstimateSave(m)` only if it differs, and the text becomes `formatDuration(m)`. Esc restores the shown value and clears the error. Typing clears the error. A chip calls `onEstimateSave(chip)` at once (unless equal). While the input has focus, a refetch never replaces its text (P-15).
- Property row «Затрачено» + `formatDuration(task.spentMinutes)` (13/20 500).
- `progressView` not `null` → `Progress.Root` size sm, radius xl, one `Progress.Section` per section (`color` `var(--mj-overdue)` for the overrun one); caption 12/18 under it, dimmed or `var(--mj-overdue)`.
- List `useListTimeEntries(task.id)`: one `TimeEntryRow` per entry in API order. Pending: no rows. Error: no rows + one notification with the 006 message.
- `TimeEntryForm` (absent for Archived Tasks).

`TimeEntryRow.tsx` exports:

- `useRowActionsVisible<T extends HTMLElement>(): { ref: React.RefCallback<T | null>; visible: boolean }` — `useHover`, `useFocusWithin` (refs merged with `useMergedRef`) and `useMediaQuery('(hover: none)')` from `@mantine/hooks`; `visible` = hovered, focus inside, or no hover support.
- `TimeEntryRow` (props `{ entry: TimeEntry; tz: string; readOnly: boolean; onSave; onDelete }`): 32 px row: date `formatDeadline(workDate, null, tz, Date.now())` (12/18 dimmed, 64 px) · `formatDuration(minutes)` (13/20 500, 72 px) · note (13/20, one line, ellipsis) · actions. Actions hidden with `opacity: 0` (still focusable) unless `visible`; none when `readOnly`.
- `EditTimeEntryButton` (props `{ onClick; disabled? }`): `ActionIcon` size sm, Lucide `Pencil` 16, `aria-label` and `Tooltip` «Изменить».
- `DeleteTimeEntryButton` (props `{ onConfirm; disabled?; loading? }`): `ActionIcon` size sm, `Trash` 16, `aria-label` «Удалить», opening a `Popover` (`trapFocus`): «Удалить запись?», Buttons compact-sm «Отмена» (default) and «Удалить» (filled red) → `onConfirm`, then close.
- `TimeEntryEditFields` (props `{ entry: { workDate: string; minutes: number; note: string }; tz: string; onSave: (patch: TimeEntryPatch) => void; onCancel: () => void }`): `DatePickerInput` size xs (`aria-label` «Дата», `maxDate` = `todayLocal(tz, Date.now())`), duration `TextInput` size xs (`aria-label` «Длительность», prefilled `formatDuration(minutes)`, autofocus), note `TextInput` size xs (`aria-label` «Заметка», `maxLength={500}`). Enter in duration or note: duration invalid (`parseDuration` null, < 1 or > 1440) → error «Введите время, например 1ч 30м», stay; else `onSave` with only the changed fields (none changed → `onCancel`). Esc → `onCancel`.

`TimeEntryForm` (brief 8.1): label «Добавить время» (12/18 500); `DatePickerInput` label «Дата» (w 140, default and `maxDate` = `todayLocal(tz, Date.now())`, not clearable, `valueFormatter={({ date }) => date ? formatDeadline(String(date), null, tz, Date.now()) : ''}` so the default reads «Сегодня») and `TextInput` label «Длительность» (w 140, placeholder «1ч 30м») side by side, gap 8; under them the three entry chips (compact-xs, default): each adds its minutes to `parseDuration(field)` (empty or invalid counts as 0) and writes `formatDuration(sum)`; `TextInput` label «Заметка» (full width, `maxLength={500}`); Button «Добавить» (size sm, filled, Lucide `Plus` 16, right-aligned, `loading` while pending). Enter in «Длительность» or «Заметка» submits. Duration empty, `null`, < 1 or > 1440 → error «Введите время, например 1ч 30м», no request. Request body `{ workDate, minutes, note }`; success clears duration and note and keeps the date.

Archived Task (`task.archivedAt !== null`, brief 8.1, 8.5 row 4): Estimate input disabled, its five preset Buttons not rendered, rows without actions, no `TimeEntryForm`.

Both `DatePickerInput`s (`TimeEntryEditFields`, `TimeEntryForm`) take `monthLabelFormat` and `weekdayFormat` from 015's `calendarLabelFormats` (`web/src/lib/dates.ts`), so the calendar reads «Октябрь 2026» and «Пн Вт …» (brief 8.2 applies them to the `DatePickerInput` of 8.1).

`useTimeEntryMutations({ taskId, projectId })` returns `{ createEntry, updateEntry, deleteEntry }` built on orval `useCreateTimeEntry` (`mutate({ taskId, data })`), `useUpdateTimeEntry` (`{ entryId, data }`), `useDeleteTimeEntry` (`{ entryId }`) from `web/src/api/gen/endpoints/time-entries/time-entries.ts`. Each `onSuccess` invalidates `getListTimeEntriesQueryKey(taskId)`, `getGetTaskQueryKey(taskId)`, `getGetBoardQueryKey(projectId)`, `getGetTimesheetQueryKey()` (prefix: every week) and `getGetAgendaQueryKey()`; each `onError` shows `notifications.show({ color: 'red', message })` with the 006 message for the code. Callers pass their own `onSuccess` per `mutate` call.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–8 | AC-1–AC-8 | 7 |
| B — Card display | 9–12 | AC-9–AC-10 | 6 |
| C — «Время» block: Estimate, Spent time, entry list, edit and delete | 13–19 | AC-11–AC-12 | 7 |
| D — «Добавить время» form | 20–25 | AC-13–AC-15 | 4 |

- After A: the four operations work and Cards and Tasks carry real totals; `go tool task verify` is green.
- After B: Cards show Spent time / Estimate; verify is green.
- After C: the Task modal shows the «Время» block with the Estimate field, «Затрачено», the progress bar and the entry list with edit and delete; verify is green.
- After D: the form «Добавить время» works; verify is green; the Report is complete.

## Steps

1. Create `internal/db/migrations/00006_time_entries.sql` with the block above (number: Notes).
2. Create `internal/db/queries/time_entries.sql` with the queries above; run `go tool task gen`.
3. Delete the four time-entry stubs from `internal/httpapi/stubs.go`.
4. Create `internal/httpapi/time_entries.go` with `ListTimeEntries`, `CreateTimeEntry`, `UpdateTimeEntry`, `DeleteTimeEntry` (strict-server signatures from `internal/apigen`), `toAPITimeEntry(store.TimeEntry) apigen.TimeEntry`, `timeTotals`, `taskTimeTotals`, `projectTimeTotals`.
5. In `internal/httpapi/tasks.go`, make `taskView(ctx, q, id)` call `taskTimeTotals(ctx, q, id)` with the `q` it receives (inside `inTx`, the transaction's) and set `SpentMinutes` and `TimeEntryCount`.
6. In `internal/httpapi/board.go`, call `projectTimeTotals` once in `GetBoard` and set both fields on every Card after `toAPICard`.
7. Create `internal/httpapi/time_entries_test.go` with the Go tests of AC-1–AC-8 (harness `newTestAPI`; Owner time zone through `PATCH /api/v1/settings`; Projects through `createProject`, Tasks through `createTask`; a Completed Task through `createTask` in «Готово»; an Archived Task: `createTask` in «Готово», add two entries through `createTimeEntry`, then `UPDATE tasks SET archived_at = completed_at WHERE id = ?` on `db`; then call list, create, update and delete).
8. Run the Part A lines of Verify, then `go tool task verify`.
9. Add `time.spentOfEstimate`, `time.remaining` and `time.overrun` to `web/src/i18n/ru.ts`.
10. Create `web/src/features/time/spentEstimate.ts` and `web/src/features/time/spentEstimate.test.tsx`.
11. Create `web/src/features/time/SpentEstimate.tsx`; in `web/src/features/board/Card.tsx` render it as meta item 4 and count it in the "meta row has items" check; extend `web/src/features/board/Card.test.tsx`.
12. Run the Part B lines of Verify, then `go tool task verify`.
13. Add the other strings of the table to `web/src/i18n/ru.ts`, except the four form strings of Step 20.
14. Create `web/src/features/time/useTimeEntryMutations.ts`.
15. Create `web/src/features/time/TimeEntryRow.tsx` (keep `TimeEntryEditFields`, `EditTimeEntryButton`, `DeleteTimeEntryButton` and `useRowActionsVisible` free of modal layout: 019 reuses them).
16. Create `web/src/features/time/TimeBlock.tsx` with the internal `EstimateField`, «Затрачено», the progress bar and the entry list (no form yet).
17. In `web/src/features/task/TaskModal.tsx`, render `<TimeBlock task={task} onEstimateSave={(m) => autosave.save({ estimateMinutes: m })} />` in both «Время» comment slots, where `autosave` is the modal's `useTaskAutosave(task)`. In `web/src/test/msw/handlers.ts` add to `defaultHandlers` `http.get('/api/v1/tasks/:taskId/time-entries', () => HttpResponse.json([]))`: 015's `TaskModal.test.tsx` (updated by 016) has no `listTimeEntries` handler, and MSW runs with `onUnhandledRequest: 'error'`; `server.use` in `TimeBlock.test.tsx` overrides it.
18. Create `web/src/features/time/TimeBlock.test.tsx` with the tests of AC-11 and AC-12: MSW handlers for the four operations and `getSettings` (returns `timeZone: 'Europe/Moscow'`); render `TimeBlock` inside 009's `OwnerTimeZoneProvider` through `renderWithProviders` (003, `web/src/test/render.tsx`); components read the zone with `useOwnerTimeZone()`; `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))` (Wed 11:00 Moscow; without `vi.useFakeTimers` it mocks only `Date`), `vi.useRealTimers()` in `afterEach`.
19. Run the Part C lines of Verify, then `go tool task verify`.
20. Add `time.addTitle`, `time.durationPlaceholder`, `time.add` and `time.addChip` to `web/src/i18n/ru.ts`.
21. Create `web/src/features/time/TimeEntryForm.tsx`.
22. In `web/src/features/time/TimeBlock.tsx`, render `TimeEntryForm` after the list unless the Task is Archived.
23. Add the tests of AC-13 and AC-14 to `web/src/features/time/TimeBlock.test.tsx`.
24. Run the Part D lines of Verify, then `go tool task verify`.
25. Take the screenshots of AC-15; write the Report.

## Acceptance criteria

- AC-1: `createTimeEntry` returns 201 with the trimmed note («  Структура  » → «Структура») and `createdAt = updatedAt` = fake-clock ms. Proof: `internal/httpapi/time_entries_test.go` `TestCreateTimeEntry/valid_entry`.
- AC-2: today is the Owner local date: zone Europe/Moscow, clock `2026-10-14T21:30:00Z` → `workDate` `2026-10-15` accepted, `2026-10-16` gives `errors.workDate = in_future`; with no zone set (UTC) `2026-10-15` gives `in_future`. Proof: `TestCreateTimeEntry/today_in_owner_time_zone`, `TestCreateTimeEntry/utc_until_time_zone_set`.
- AC-3: `2026-02-30` gives `invalid_format`; `minutes` 0 and 1441 give `out_of_range`; a missing `workDate` gives `required`; a 500-code-point Cyrillic note is accepted and 501 gives `too_long`. Proof: `TestCreateTimeEntry/field_errors`.
- AC-4: on an Archived Task create, update and delete give 409 `task_archived` and list gives 200 with the entries; on a Completed Task all four succeed. Proof: `TestTimeEntriesArchivedAndCompleted`.
- AC-5: unknown Task (list, create) and unknown entry (update, delete) give 404 `not_found`. Proof: `TestTimeEntriesNotFound`.
- AC-6: list order is `workDate` desc, then `createdAt` desc; a Task without entries gives `[]` (raw body). Proof: `TestListTimeEntries`.
- AC-7: update merges (only `note` sent → only `note` changes; `note: ""` clears; a future `workDate` gives `in_future`; `{}` keeps `updatedAt`); delete gives 204 and the entry is gone from the list. Proof: `TestUpdateTimeEntry`, `TestDeleteTimeEntry`.
- AC-8: after entries of 30 and 60 minutes, `getBoard` and `getTask` report `spentMinutes` 90 and `timeEntryCount` 2, other Cards 0 and 0; `readTask(…).Version` is the same before and after create, update and delete; after `deleteTask` no `time_entries` row of the Task remains. Proof: `TestSpentTimeOnBoardAndTask`.
- AC-9: `spentEstimateView` (90, 240) → «1 ч 30 мин / 4 ч»; (180, 120) → «3 ч / 2 ч», overrun; (0, 240) → «0 мин / 4 ч», not overrun; (120, 120) → not overrun; (45, null) → «45 мин»; (0, null) → `null`. `progressView` (45, 180) → [25], «Осталось 2 ч 15 мин»; (0, 240) → [0], «Осталось 4 ч»; (180, 120) → [66.67, 33.33 overrun], «Перерасход 1 ч»; (45, null) → `null`. Proof: `web/src/features/time/spentEstimate.test.tsx` "card display cases", "progress cases".
- AC-10: the Card shows the item with the `Clock` icon, in `var(--mj-overdue)` on overrun (also when Completed), and a Card without Deadline, checklist, Attachments, Estimate and Spent time has no meta row. Proof: `web/src/features/board/Card.test.tsx` "spent time and estimate item".
- AC-11: pencil → edit fields; changing the duration to «2ч» + Enter sends PATCH `{ minutes: 120 }` only; Esc restores the row; the popover «Удалить запись?» sends DELETE only after «Удалить». Proof: `web/src/features/time/TimeBlock.test.tsx` "edits and deletes an entry".
- AC-12: chip «2 ч» calls `onEstimateSave(120)`; an emptied field + blur calls `onEstimateSave(null)`; «1000ч» shows the error and calls nothing; «Затрачено» shows «0 мин» without entries; for an Archived Task the input is disabled, no Estimate chip is rendered, and there are no row actions and no form. Proof: `TimeBlock.test.tsx` "estimate field", "archived task is read-only".
- AC-13: the block lists entries in API order with «Вчера» for `2026-10-13`; «+15 мин» then «+1 ч» writes «1 ч 15 мин»; «Добавить» posts `{ workDate: '2026-10-14', minutes: 75, note: 'Черновик' }` and clears duration and note. Proof: `TimeBlock.test.tsx` "lists and adds entries".
- AC-14: duration «0», «abc» or «25ч» shows «Введите время, например 1ч 30м» and sends nothing. Proof: `TimeBlock.test.tsx` "rejects invalid durations".
- AC-15 (visual): the Report contains desktop light screenshots matching frames `50-task-modal` and `53-task-overrun`, and a Board screenshot with Cards «0 мин / 4 ч», a red «3 ч / 2 ч» and a Completed Card with a red overrun (frames `20-board-work`, `22-board-renovation`); data entered by hand as in brief 8.5 and 7.7 (`seed` is task 028).

## Verify

After Part A:

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestCreateTimeEntry
go tool task test:go:one PKG=./internal/httpapi RUN=TestTimeEntries
go tool task test:go:one PKG=./internal/httpapi RUN=TestListTimeEntries
go tool task test:go:one PKG=./internal/httpapi RUN=TestUpdateTimeEntry
go tool task test:go:one PKG=./internal/httpapi RUN=TestDeleteTimeEntry
go tool task test:go:one PKG=./internal/httpapi RUN=TestSpentTimeOnBoardAndTask
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/features/time/spentEstimate.test.tsx
go tool task test:web:one FILE=src/features/board/Card.test.tsx
go tool task verify
```

After Part C and again after Part D:

```
go tool task test:web:one FILE=src/features/time/TimeBlock.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The four time-entry operations no longer return 501; no Card or Task response carries a placeholder `spentMinutes` or `timeEntryCount`.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).

## Notes for the worker

- Work the Parts in order (D1); each Part is one commit with its own green `go tool task verify`.
- Migration number: `internal/db/migrations/00006_time_entries.sql` (017 owns `00005_attachments.sql`). Renumber only when the number is taken (data-model.md "Migration order").
- sqlc v1.31.1 output for these queries (checked): `TimeEntry` and the params use `int64` for `minutes` and timestamps, `string` for `work_date`; `GetTaskArchivedAt` returns `sql.NullInt64`; `GetTimeEntryForWriteRow.TaskArchivedAt` is `sql.NullInt64`; the `CAST(… AS INTEGER)` and `COUNT(*)` columns are `int64` (a bare `SUM` would be `interface{}`). `sql.ErrNoRows` from `GetTaskArchivedAt` or `GetTimeEntryForWrite` means 404. Convert to `int32` for the API.
- `inTx` starts `BEGIN IMMEDIATE` (A-6); keep `listTimeEntries` outside it.
- Mantine 9.7.2 `Modal` closes on Escape through a window `keydown` listener in the capture phase, so `event.stopPropagation()` cannot stop it. Put `data-mantine-stop-propagation="true"` on every input and Popover button of this task whose Esc has its own meaning (Estimate input, edit fields, delete Popover buttons); P-19 also says Esc in inputs is no "close modal" shortcut.
- Mantine 9.7.2 dates: `DatePickerInput` renders a button (Enter opens the calendar), takes and returns `YYYY-MM-DD` strings, `maxDate` accepts the same string; `valueFormatter` gets `{ type, date, locale, format, labelSeparator }` and returns a string.
- `Progress.Section` takes a CSS value in `color` (`'var(--mj-overdue)'`) and renders `role="progressbar"` with `aria-valuenow` (useful in tests). Never `c="red"` for state text (brief 3.2).
- `t()` (003) replaces `{name}` placeholders from its params object; keep the placeholder names of the table.
- A-14.3 lists task, time entries, Board and `timesheet` for a Time entry change; `agenda` is added because Agenda rows show Spent time (P-8). Record it under Decisions.
- Test files with Russian text end in `.test.tsx` (A-14.9). Close every DB handle in `t.Cleanup` (Windows). Never call `time.Now()` in handlers (A-9).
- Do not add the Timesheet page, Agenda or Archive changes, or a timer here.
