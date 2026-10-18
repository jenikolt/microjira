# 019 — Timesheet

## Context

P-9 defines the **Timesheet** («Журнал времени», route `/time`): one ISO week, Monday to Sunday in the **Owner time zone**, with the **Time entries** of all **Projects** grouped by day, day and week totals, a Project filter, inline edit and delete, and the Task modal one click away. Task 018 provides the `time_entries` table and, in `web/src/features/time/`, `useTimeEntryMutations` (invalidates `getGetTimesheetQueryKey()` among others), `TimeEntryEditFields`, `EditTimeEntryButton`, `DeleteTimeEntryButton`, `useRowActionsVisible` and the `time.*` strings; 006 left `getTimesheet` as a 501 stub in `internal/httpapi/stubs.go`; 009 provides `(*Server).ownerLocation(ctx)`, `tz.LocalToday`, `tz.IsoWeek` and `tz.WeekDates` (`internal/tz`), plus `useOwnerTimeZone()` (`web/src/features/settings/ownerTimeZone.tsx`); 004 provides `isoWeek`, `weekRange`, `todayLocal` (`web/src/lib/dates.ts`) and `formatDuration` (`web/src/lib/duration.ts`); 003 routes `/time` to a placeholder page with `handle: { titleKey: 'nav.timesheet' }` and marks «Журнал времени» active in the sidebar; 010 provides `useListProjects` and the 8 px color dot; 014 provides `useOpenTask()` and `useIsDesktop()`; 015 opens the Task modal from `?task=` on any page. This task builds `getTimesheet` and the `/time` page. Later: 028 seeds the data of frame 70, 032 captures frames 70 and 71, 023 may reuse `formatWeekdayDate` for Agenda sub-headers.

## Goal

The Owner browses Time entries week by week on `/time`, filters them by Project, edits or deletes them inline, and opens their Tasks.

## Dependencies

- 018 is `done` (with it 015, 014, 010, 009, 006, 004, 003). Facts this task assumes:
  - 018: the exports named above with these props: `TimeEntryEditFields { entry: { workDate; minutes; note }; tz; onSave(patch); onCancel }`, `EditTimeEntryButton { onClick; disabled? }`, `DeleteTimeEntryButton { onConfirm; disabled?; loading? }`, `useRowActionsVisible<T>() → { ref, visible }`, `useTimeEntryMutations({ taskId, projectId }) → { updateEntry, deleteEntry, … }` (shows the error notification itself).
  - 006: `internal/httpapi/stubs.go` holds the `GetTimesheet` stub; `Validation(map[string]apigen.FieldCode)` in `internal/httpapi/problem.go`; the validator maps a `pattern` failure to `invalid_format` (D5).
  - 010: test harness `newTestAPI(t)` (`do`, `clock *clock.Fake`, `db *sql.DB`), `inTx`.
  - 009: `(*Server).ownerLocation(ctx) (*time.Location, error)` (UTC while unset); `tz.LocalToday(loc, now) string`; `tz.IsoWeek(date string) (string, error)`; `tz.WeekDates(week string) ([7]string, error)` (Monday … Sunday as `YYYY-MM-DD`; error for a bad pattern, week 0 or a week above the year's count); web `OwnerTimeZoneProvider` and `useOwnerTimeZone()`.
  - 014: `useOpenTask()` (`web/src/features/task/useOpenTask.ts`; pushes `?task=<id>` and keeps other params) and `useIsDesktop()` (`web/src/lib/useIsDesktop.ts`).
  - 004: `isoWeek(date) → 'YYYY-Www'`, `weekRange(week, tz) → { from, to }` (local dates), `todayLocal(tz, now)`; dayjs plugins `utc`, `timezone`, `isoWeek`, locale `ru` registered in `dates.ts`.
- Where an earlier task uses other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity).

## In scope

- `getTimesheet` with the default week, week validation, Project filter, 7 days, totals; sqlc query `ListTimesheetEntries`.
- Date helpers `formatWeekLabel`, `formatWeekdayDate`, `shiftWeek`, `isValidIsoWeek` in `web/src/lib/dates.ts` (A-14.5: every displayed date goes through this file).
- `/time` page (brief 10.4): toolbar «‹» / week label / «›» / «Эта неделя» / Project filter, «Итого за неделю», day groups, rows (desktop and mobile layout), inline edit and delete (disabled for Archived Tasks), Task modal from the Title, empty, loading and error states.

## Out of scope

- Adding Time entries on this page (P-9 lists only edit and delete; adding stays in the Task modal, 018).
- Seed data — 028; Playwright screenshots — 032; `Ctrl+Enter` — 031.
- A timer or CSV export (P-1, P-9: not in v1).
- The «Завтра» rule of Agenda sub-headers — 023.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/timesheet.sql` | create | `ListTimesheetEntries` |
| `internal/httpapi/timesheet.go` | create | `GetTimesheet`, `buildTimesheet` |
| `internal/httpapi/timesheet_test.go` | create | `TestGetTimesheet` |
| `internal/httpapi/stubs.go` | modify | delete the `GetTimesheet` stub |
| `web/src/lib/dates.ts` | modify | four week helpers |
| `web/src/lib/dates.week.test.tsx` | create | helper tests (Russian output, so `.test.tsx`) |
| `web/src/features/timesheet/useTimesheetWeek.ts` | create | `?week=` state |
| `web/src/features/timesheet/TimesheetPage.tsx` | create | page, states |
| `web/src/features/timesheet/TimesheetToolbar.tsx` | create | week navigation, Project filter |
| `web/src/features/timesheet/TimesheetDayGroup.tsx` | create | day header + rows |
| `web/src/features/timesheet/TimesheetRow.tsx` | create | row, edit, delete, open Task |
| `web/src/features/timesheet/TimesheetPage.test.tsx` | create | integration tests (MSW) |
| `web/src/router.tsx` | modify | `/time` → `TimesheetPage` (keeps `handle: { titleKey: 'nav.timesheet' }`) |
| `web/src/test/msw/handlers.ts` | modify | default `getTimesheet` handler (7 empty days, total 0; Step 12) |
| `web/src/i18n/ru.ts` | modify | strings below |

Generated (do not edit): `internal/db/store/timesheet.sql.go` (sqlc). No contract change.

## Contracts

### API

`getTimesheet` — `GET /api/v1/timesheet?week=<IsoWeek>&projectId=<id>` (P-7, P-9). Response `api/openapi.yaml#/components/schemas/Timesheet`. 401 `unauthorized`, 500 `internal`.

- `week` absent → `tz.IsoWeek(tz.LocalToday(loc, clock.Now()))` with `loc` from `s.ownerLocation(ctx)`.
- `week` not matching `^\d{4}-W\d{2}$` → 400 `errors.week = invalid_format` (006 validator). Days = `tz.WeekDates(week)`; the validator has already checked the pattern, so any `WeekDates` error (week 0 or above the number of ISO weeks of that year) → `Validation({"week": out_of_range})` (400 `validation_failed`).
- `from` = `days[0]` (Monday), `to` = `days[6]` (Sunday). Examples: `2026-W42` → `2026-10-12`..`2026-10-18`; `2026-W01` → `2025-12-29`..`2026-01-04`; `2026-W53` → `2026-12-28`..`2027-01-03`; `2027-W53` → out of range.
- `projectId` present → only Time entries of Tasks of that Project; an unknown id gives 7 empty days (the contract has no 404 here).
- Entries with `from ≤ work_date ≤ to` (string compare of local dates; no time zone math), Archived Tasks included with `taskArchived: true` (P-9: shown, read-only).
- `days`: exactly 7, Monday first, `date` = `days[i]` of `tz.WeekDates`; `entries` of that date in query order (`created_at` ASC, then `id` ASC, as `TimesheetDay.entries` requires), `[]` when none (A-7); `totalMinutes` per day; top-level `totalMinutes` = sum of the days; `week` = the requested or default week.
- `buildTimesheet(week string, days [7]string, rows []store.ListTimesheetEntriesRow) apigen.Timesheet` is pure (no clock, no DB).

### Database

No migration. `internal/db/queries/timesheet.sql` (checked with sqlc v1.31.1; `ProjectID` becomes `sql.NullInt64` only with the comparison written first):

```sql
-- name: ListTimesheetEntries :many
SELECT te.id, te.task_id, te.work_date, te.minutes, te.note,
       t.title AS task_title, t.archived_at AS task_archived_at,
       p.id AS project_id, p.name AS project_name, p.color AS project_color
FROM time_entries AS te
JOIN tasks AS t ON t.id = te.task_id
JOIN projects AS p ON p.id = t.project_id
WHERE te.work_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date)
  AND (t.project_id = sqlc.narg(project_id) OR sqlc.narg(project_id) IS NULL)
ORDER BY te.work_date, te.created_at, te.id;
```

Generated: `ListTimesheetEntriesParams{FromDate, ToDate string; ProjectID sql.NullInt64}`; row fields `int64` for ids and `Minutes`, `TaskArchivedAt sql.NullInt64`, `ProjectColor string` (convert with `apigen.ProjectColor(…)`). The index `time_entries_date` serves the range.

### UI

Route `/time`, optional `?week=YYYY-Www` (P-9). Header title «Журнал времени» (brief 6.1): in `router.tsx` keep the `/time` route's `handle: { titleKey: 'nav.timesheet' }` (003), so `HeaderTitleSlot` renders it; the page mounts no `HeaderTitle`. Frames (brief §13): `70-timesheet-week` (D/L, M/L), `71-timesheet-empty` (D/L).

Strings (add to `web/src/i18n/ru.ts`; reuse existing keys: 003's «Журнал времени», 012's `common.retry` «Повторить», 018's `time.*`, `common.delete`, `common.cancel`):

| Key | String | Source |
|---|---|---|
| `timesheet.thisWeek` | «Эта неделя» | P-9 |
| `timesheet.allProjects` | «Все проекты» | P-9 |
| `timesheet.weekTotal` | «Итого за неделю» | P-9, brief §12.2 |
| `timesheet.empty` | «За эту неделю записей нет» | P-9 |
| `timesheet.previousWeek` | «Предыдущая неделя» | brief §12.2 |
| `timesheet.nextWeek` | «Следующая неделя» | brief §12.2 |

`web/src/lib/dates.ts` additions (dayjs, locale `ru`; current year = year of `now` in `tz`):

- `isValidIsoWeek(value: string): boolean` — pattern `^\d{4}-W\d{2}$` and the week exists (`2026-W53` true, `2027-W53` false, `2026-W00` false).
- `shiftWeek(week: string, delta: number): string` — the week `delta` weeks away (`2026-W42`, −1 → `2026-W41`; `2026-W53`, +1 → `2027-W01`; `2027-W01`, −1 → `2026-W53`).
- `formatWeekLabel(week: string, tz: string, now: number): string` (brief 10.4, 12.1 #8), with `from`/`to` from `weekRange`: same month and year → «12–18 окт.» (`D` of `from`, U+2013 without spaces, `D MMM` of `to`); same year, months differ → «28 сент. – 4 окт.» (U+2013 with spaces); the year (`YYYY`, after a space) is added after the last date when that year is not the current one, and when the years differ each date carries its year unless it is the current one: «13–19 окт. 2025», «28 дек. – 3 янв. 2027», «29 дек. 2025 – 4 янв.» (current year 2026).
- `formatWeekdayDate(date: string, tz: string, now: number): string` — format `dd, D MMM` with the first letter upper-cased: «Пн, 12 окт.»; plus ` YYYY` when not the current year: «Пн, 13 окт. 2025». No «Сегодня» / «Вчера» here (brief 10.4 shows «Ср, 14 окт.» on the reference day).
- The dashes and the comma are formatting, not copy; month and weekday names come from the dayjs `ru` locale, so no Cyrillic enters `dates.ts`.

`useTimesheetWeek(tz: string): { week: string; currentWeek: string; isCurrentWeek: boolean; goToWeek: (week: string) => void }`: `currentWeek = isoWeek(todayLocal(tz, Date.now()))`; `week` = `?week=` when `isValidIsoWeek`, else `currentWeek` (an invalid param is ignored, the URL is not rewritten); `goToWeek` sets `week` with `setSearchParams((prev) => { prev.set('week', w); return prev; })` — a push, so Back returns to the previous week; other params stay.

`TimesheetPage` (content `Box` max width 960, padding 24, mobile 16, left-aligned; brief 10):

- Data: `useGetTimesheet({ week, projectId })` (always with `week`; `projectId` only when a Project is chosen). Project filter = component state (P-9 puts only `week` in the URL; record it), default `'all'`.
- Toolbar (`TimesheetToolbar`, `Group` gap 8, controls 36 px): `ActionIcon size="input-sm"` Lucide `ChevronLeft` 16 (`aria-label` «Предыдущая неделя») → `goToWeek(shiftWeek(week, -1))`; week label `formatWeekLabel(week, tz, Date.now())` (13/20 600, `miw={120}`, centered, tabular figures); `ActionIcon` `ChevronRight` («Следующая неделя») → `shiftWeek(week, 1)`; Button «Эта неделя» (variant default, disabled when `isCurrentWeek`) → `goToWeek(currentWeek)`; flexible gap; `Select` (w 200, `allowDeselect={false}`, `aria-label` «Все проекты»): first option «Все проекты» (`value: 'all'`), then `useListProjects()` in sidebar order (`value: String(id)`), `renderOption` with the 010 color dot before the name. Below 48em the `Select` takes its own full-width line under the week controls.
- Pending: toolbar + centered `Loader` size sm, 32 px from the toolbar.
- Error: toolbar + one `notifications.show({ color: 'red', message })` with the 006 message per error + centered Button «Повторить» (default, Lucide `RotateCw` 16) → `refetch()`.
- Every day without entries: toolbar + `EmptyState` (Lucide `Timer` 24 dimmed, title «За эту неделю записей нет»); no week total.
- Otherwise: 12 px under the toolbar «Итого за неделю» (12/18 dimmed) + `formatDuration(totalMinutes)` (15/22 600), baseline-aligned; then one `TimesheetDayGroup` per day with entries, Monday first, 16 px apart.
- `TimesheetDayGroup`: header bar 32 px, background `var(--mj-column-bg)`, radius 4, padding 0 10: `formatWeekdayDate(day.date, …)` left, `formatDuration(day.totalMinutes)` right (both 13/20 600); then `TimesheetRow`s in API order.
- `TimesheetRow` (root `ref` from `useRowActionsVisible`; background `var(--mj-row-hover)` while hovered; 1 px bottom border `var(--mj-border)`):
  - desktop (`useIsDesktop()`, 014: ≥ 48em), 40 px, one line: Project (dot + name, 12/18 dimmed, 120 px, ellipsis) · Task Title (13/20 500, flexible, ellipsis) · duration (13/20, 80 px, right-aligned) · note (12/18 dimmed, 240 px, ellipsis; empty note = empty cell) · `EditTimeEntryButton` + `DeleteTimeEntryButton`, `opacity: 0` unless `visible`;
  - mobile, 56 px, two lines: Title (13/20 500, ellipsis) + duration + the two buttons; under it dot + Project · note (11/16 dimmed, ellipsis).
  - The Title is an `UnstyledButton` (no buttons inside a button; brief §11 "rows of `UnstyledButton`", record it): click → `useOpenTask()(entry.taskId)` (014, `web/src/features/task/useOpenTask.ts`: pushes `?task=<taskId>` and keeps `week`; Back closes the modal, P-15).
  - Pencil → the row content becomes `TimeEntryEditFields` with the entry; `onSave(patch)` → `updateEntry.mutate({ entryId: entry.id, data: patch }, { onSuccess: () => setEditing(false) })`; `onCancel` → leave edit mode. A changed date may move the entry to another day or week after the refetch.
  - Trash → `deleteEntry.mutate({ entryId: entry.id })` after the 018 Popover confirm.
  - `entry.taskArchived` → both buttons `disabled` (P-9); the Title still opens the (read-only) Task modal.
  - `useTimeEntryMutations({ taskId: entry.taskId, projectId: entry.projectId })` invalidates the Timesheet, so totals refresh after a change.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–5 | AC-1–AC-6 | 4 |
| B — week date helpers | 6–7 | AC-7 | 2 |
| C — `/time` page: week navigation, filter, day groups, open Task | 8–14 | AC-8–AC-12 | 9 |
| D — inline edit and delete | 15–17 | AC-13–AC-15 | 2 |

- After A: `getTimesheet` works; `go tool task verify` is green.
- After B: the four week helpers exist with tests; verify is green.
- After C: `/time` shows a week with totals, navigates, filters and opens Tasks; rows have no edit or delete buttons yet; verify is green.
- After D: rows edit and delete entries, read-only for Archived Tasks; verify is green; the Report is complete.

## Steps

1. Create `internal/db/queries/timesheet.sql`; run `go tool task gen`.
2. Delete the `GetTimesheet` stub from `internal/httpapi/stubs.go`.
3. Create `internal/httpapi/timesheet.go`: `GetTimesheet` (strict-server signature) and `buildTimesheet(week string, days [7]string, rows []store.ListTimesheetEntriesRow) apigen.Timesheet`.
4. Create `internal/httpapi/timesheet_test.go` with `TestGetTimesheet` and the subtests of AC-1–AC-6 (harness `newTestAPI`; zone Europe/Moscow via `PATCH /api/v1/settings`; clock `2026-10-19T12:00:00Z` while creating entries through `createTimeEntry`; Projects through `createProject`, Tasks through `createTask`; archive a Task after its entry exists with `UPDATE tasks SET archived_at = completed_at WHERE id = ?` on a Task created in «Готово»).
5. Run the Part A lines of Verify, then `go tool task verify`.
6. Add `isValidIsoWeek`, `shiftWeek`, `formatWeekLabel`, `formatWeekdayDate` to `web/src/lib/dates.ts`; create `web/src/lib/dates.week.test.tsx`.
7. Run the Part B lines of Verify, then `go tool task verify`.
8. Add the strings to `web/src/i18n/ru.ts`.
9. Create `web/src/features/timesheet/useTimesheetWeek.ts`.
10. Create `web/src/features/timesheet/TimesheetRow.tsx` with the display and the Title button only (no edit or delete yet).
11. Create `web/src/features/timesheet/TimesheetDayGroup.tsx`, then `web/src/features/timesheet/TimesheetToolbar.tsx`.
12. Create `web/src/features/timesheet/TimesheetPage.tsx`; in `web/src/router.tsx` route `/time` to it instead of the 003 placeholder and keep the route's `handle`. In `web/src/test/msw/handlers.ts` add to `defaultHandlers` `http.get('/api/v1/timesheet', ({ request }) => …)`: it answers the requested `week` (or `2026-W42` when absent) with 7 empty days (dates from Monday of that week, `entries: []`, `totalMinutes: 0`) and `totalMinutes: 0` (003's `AppLayout.test.tsx` opens and navigates to `/time`; MSW runs with `onUnhandledRequest: 'error'`; `server.use` in this task's tests overrides it).
13. Create `web/src/features/timesheet/TimesheetPage.test.tsx` with the tests of AC-8–AC-12: MSW handlers for `getTimesheet` (the week-42 fixture of brief 10.4 for `week=2026-W42`, 7 empty days for other weeks; record request URLs), `listProjects` («Дом» teal, «Работа» blue, «Ремонт» orange) and `getSettings` (returns `timeZone: 'Europe/Moscow'`); render `<OwnerTimeZoneProvider>` (009) around the page and a small `LocationProbe` (`useLocation()`) through `renderWithProviders(ui, { route: '/time?week=2026-W42' })` (003, `web/src/test/render.tsx`); `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))`, `vi.useRealTimers()` in `afterEach`.
14. Run the Part C lines of Verify, then `go tool task verify`.
15. In `web/src/features/timesheet/TimesheetRow.tsx`, add `EditTimeEntryButton`, `DeleteTimeEntryButton`, edit mode with `TimeEntryEditFields`, `useTimeEntryMutations` and the Archived rule.
16. Add the tests of AC-13 and AC-14 to `web/src/features/timesheet/TimesheetPage.test.tsx` (MSW handlers for `updateTimeEntry` and `deleteTimeEntry`).
17. Run the Part D lines of Verify, then `go tool task verify`; take the screenshots of AC-15; write the Report.

## Acceptance criteria

- AC-1: without `week`, zone Europe/Moscow and clock `2026-10-18T21:30:00Z` give `week` `2026-W43`, `from` `2026-10-19`, `to` `2026-10-25`; with no zone set (UTC) the same clock gives `2026-W42`. Proof: `internal/httpapi/timesheet_test.go` `TestGetTimesheet/default_week_in_owner_time_zone`.
- AC-2: with the brief 10.4 entries plus one on `2026-10-11` and one on `2026-10-19`, `?week=2026-W42` gives 7 days `2026-10-12`..`2026-10-18`, day totals 310, 225, 120, 0, 0, 0, 0, `totalMinutes` 655, no entry of 11 or 19 October, and `"entries":[]` for the empty days (raw body). Proof: `TestGetTimesheet/seven_days_with_totals`.
- AC-3: within a day, an entry with an older `createdAt` comes first even with a higher id; equal `createdAt` → lower id first. Proof: `TestGetTimesheet/entry_order_within_day`.
- AC-4: `projectId` of «Дом» returns only its entries and totals; an unknown `projectId` returns 7 empty days and total 0. Proof: `TestGetTimesheet/project_filter`.
- AC-5: entries carry `taskTitle`, `projectName`, `projectColor`, `workDate`, `minutes`, `note`; an entry of an Archived Task has `taskArchived: true`, of a Completed one `false`. Proof: `TestGetTimesheet/fields_and_archived_flag`.
- AC-6: `2026-W53` → `2026-12-28`..`2027-01-03`; `2026-W01` → `from` `2025-12-29`; `2027-W53` and `2026-W00` → 400 `errors.week = out_of_range`; `2026-W7` → 400 `invalid_format`. Proof: `TestGetTimesheet/week_parameter`.
- AC-7: the four date helpers return every example of Contracts → UI (labels at now = `2026-10-14T08:00:00Z`, zone Europe/Moscow). Proof: `web/src/lib/dates.week.test.tsx` "week label", "weekday date", "shift and validate weeks".
- AC-8: `/time?week=2026-W42` shows «12–18 окт.», «Итого за неделю» «10 ч 55 мин», headers «Пн, 12 окт.» «5 ч 10 мин», «Вт, 13 окт.» «3 ч 45 мин», «Ср, 14 окт.» «2 ч», no other day, rows in fixture order, and «Эта неделя» disabled. Proof: `web/src/features/timesheet/TimesheetPage.test.tsx` "renders the week with day groups and totals".
- AC-9: «Предыдущая неделя» sets `?week=2026-W41` and requests that week; «Эта неделя» is then enabled and returns to `2026-W42`; `/time` without `week` requests `week=2026-W42`. Proof: `TimesheetPage.test.tsx` "navigates between weeks".
- AC-10: `?week=2026-W43` shows «19–25 окт.», «За эту неделю записей нет», the toolbar and no «Итого за неделю». Proof: `TimesheetPage.test.tsx` "shows the empty state for a week without entries".
- AC-11: «Все проекты» is selected first; choosing «Работа» requests `projectId` of «Работа». Proof: `TimesheetPage.test.tsx` "filters by project".
- AC-12: a click on the Title «Написать ТЗ на лендинг» sets `task=<its id>` and keeps `week=2026-W42`. Proof: `TimesheetPage.test.tsx` "opens the Task modal from a row title".
- AC-13: pencil → edit fields; duration «1ч» + Enter sends PATCH `{ minutes: 60 }`; Esc leaves edit mode without a request; trash → «Удалить запись?» → «Удалить» sends DELETE; after success the Timesheet is requested again. Proof: `TimesheetPage.test.tsx` "edits and deletes an entry".
- AC-14: for an entry with `taskArchived: true` both buttons are disabled and no request can be sent. Proof: `TimesheetPage.test.tsx` "archived entries are read-only".
- AC-15 (visual): the Report contains screenshots matching frames `70-timesheet-week` (desktop light and mobile light) and `71-timesheet-empty` (desktop light): a week with entries entered by hand and an empty future week (`seed` is task 028, so dates follow the real clock).

## Verify

After Part A:

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestGetTimesheet
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/lib/dates.week.test.tsx
go tool task verify
```

After Part C and again after Part D:

```
go tool task test:web:one FILE=src/features/timesheet/TimesheetPage.test.tsx
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `getTimesheet` no longer returns 501; `days` always has 7 items and no list is `null`.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).
- The 018 components are reused, not copied.

## Notes for the worker

- Work the Parts in order (D1); each Part is one commit with its own green `go tool task verify`.
- Go: all week math is in 009's `tz.WeekDates` and `tz.IsoWeek`; do not add another week helper to `internal/tz`. The handler compares `YYYY-MM-DD` strings only. Never `time.Local`, never `time.Now()` (A-9).
- sqlc writes `?3` twice for `sqlc.narg(project_id)` (numbered SQLite parameters bind one value); pass `sql.NullInt64{}` for "all Projects".
- dayjs `ru`: `format('dd')` gives «пн» (lower case), `format('D MMM')` gives «12 окт.», «28 сент.», «4 мая». Use `dayjs.utc(date)` for date-only arithmetic (`add(7, 'day')`) so the browser zone never shifts a date.
- Mantine 9.7.2: `Select` deselects on a click of the selected option unless `allowDeselect={false}`; `ActionIcon size="input-sm"` is 36 px; `EmptyState` takes `icon` and `title`.
- React Router 8.4.0: `setSearchParams` without `replace` pushes a history entry; the functional form keeps the other params.
- `vi.setSystemTime` without `vi.useFakeTimers` mocks only `Date` (Vitest 5.0.4), so MSW, user-event and Mantine transitions keep real timers.
- Do not add an "add Time entry" form, a timer or URL state for the Project filter here.

## Report

Задача `019-timesheet`, ветка `task/019-timesheet`, база `refs/heads/task/018-time-entries`
(`bf9407a`, рабочее дерево уже стояло на ней, слияний не было). Четыре части по таблице `## Parts`,
по одному коммиту на часть; прогоны `go tool task verify` перечислены в таблице «Verification».

### Пробел входа: текстового design spec нет

`.dsh/.state/design/019-timesheet.md` не существует: в `.dsh/.state/design/` лежат только `017-*` и
`018-*` (и скрипты `pen-*.mjs`). Поэтому кадры 70 и 71 прочитаны по тексту: brief 10.4, brief §10
(общие правила списков), brief §12.1 #6–#8 (строки, заголовок дня, метка недели), таблица кадров
`docs/design/README.md` (строки `70-timesheet-week` D/L + M/L, `71-timesheet-empty` D/L) и
`docs/design/brief.md` §11 (строки списка: только Title — `UnstyledButton`). Файлы `design.pen` и
`*.png` не открывались (R14 этого маршрута). Кадры сняты и измерены (см. «Скриншоты»).

### Что изменилось

**Часть A — API (`24a4eff`).** `internal/db/queries/timesheet.sql` — один запрос
`ListTimesheetEntries` ровно в тексте контракта; `go tool sqlc generate` (v1.31.1) дал
`internal/db/store/timesheet.sql.go` с `ListTimesheetEntriesParams{FromDate, ToDate string;
ProjectID sql.NullInt64}` и строкой с `int64` для id и `Minutes` — как и предсказано в Notes.
`internal/httpapi/timesheet.go` — `GetTimesheet` и чистая `buildTimesheet(week, days, rows)`;
`internal/httpapi/stubs.go` лишился заглушки `GetTimesheet`. `internal/httpapi/timesheet_test.go` —
`TestGetTimesheet` с шестью подтестами AC-1…AC-6.

**Часть B — помощники недели (`09d2d04`).** `web/src/lib/dates.ts`: `isValidIsoWeek`, `shiftWeek`,
`formatWeekLabel`, `formatWeekdayDate`; `web/src/lib/dates.week.test.tsx` — 10 тестов AC-7.

**Часть C — страница `/time` (`63b2151`).** Строки `timesheet.*` в `web/src/i18n/ru.ts`;
`web/src/features/timesheet/useTimesheetWeek.ts` (состояние `?week=`), `TimesheetToolbar.tsx`,
`TimesheetDayGroup.tsx`, `TimesheetRow.tsx`, `TimesheetPage.tsx`; `web/src/router.tsx` ведёт `/time`
на `TimesheetPage` и сохраняет `handle: { titleKey: 'nav.timesheet' }`; в
`web/src/test/msw/handlers.ts` добавлен обработчик по умолчанию (7 пустых дней, итог 0);
`TimesheetPage.test.tsx` — тесты AC-8…AC-12.

**Часть D — правка и удаление (`4a00eb8`).** `TimesheetRow.tsx` получил карандаш, корзину и
`TimeEntryEditFields` из 018 и пишет через `useTimeEntryMutations`; `TimesheetPage.test.tsx` — тесты
AC-13 и AC-14.

### Decisions

- `formatWeekLabel` строит метку из `D` понедельника и `D MMM` воскресенья: внутри одного месяца —
  через U+2013 без пробелов, через месяцы — через U+2013 с пробелами. Год добавляется только к той
  дате, которая не лежит в текущем году `now` в поясе `tz`; когда год общий и не текущий, он стоит
  один раз после последней даты. Это ровно примеры brief 12.1 #8.
- `shiftWeek` идёт через понедельник недели (`weekRange().from` + `7 × delta`), а не через номер
  недели: номеров недель в году 52 или 53, и арифметика по номерам ломается на границе года.
- Хук `useTimesheetWeek` возвращает `week`, `currentWeek`, `isCurrentWeek`, `goToWeek`; неверный
  `?week=` игнорируется без перезаписи URL (как и требует контракт UI).
- Фильтр проекта — состояние компонента (`'all'` по умолчанию), в URL живёт только `week` (P-9
  кладёт в URL только неделю). Константа `ALL_PROJECTS` экспортируется из `TimesheetToolbar.tsx`.
- `TimesheetDayGroup` сам рендерит свои `TimesheetRow`, поэтому `TimesheetPage` не знает о строках, а
  часть D меняет только `TimesheetRow.tsx`.
- День с записями определяется по `day.entries.length > 0`, а не по `totalMinutes`: минуты всегда
  ≥ 1 (P-9), но зависимость от списка прямее.
- Заголовок «Журнал времени» остаётся в `handle` маршрута (003); страница не монтирует `HeaderTitle`,
  поэтому в тесте она рендерится без `AppLayout`.
- Строка в режиме правки живёт до успеха записи: `updateEntry.mutate(..., { onSuccess: () =>
  setEditing(false) })`. При ошибке черновик и сообщение остаются (поведение 018).
- Фон строки при наведении — `useHover` + `--mj-row-hover`; видимость кнопок — 018-й
  `useRowActionsVisible` (наведение, фокус внутри, всегда на `(hover: none)`), ссылки на DOM
  объединены `useMergedRef`. `global.css` не тронут: файла нет в таблице Files.
- Обработчик MSW по умолчанию отвечает на `getTimesheet` 7 пустыми днями запрошенной недели: маршрут
  `/time` открывают тесты 003 (`AppLayout.test.tsx`) и 009 (`ownerTimeZone.test.tsx`), а MSW работает
  с `onUnhandledFrame: 'error'`.

### Deviations from the task file

- Функциональных отклонений нет. Два уточнения:
  - помощник создания записи в тестах называется `postTimeEntry`, а не `createTimeEntry` (Notes: «где
    более ранняя задача использует другие имена, использовать имена в коде»);
  - правка комментариев в `web/src/lib/dates.ts` (кириллица в докблоках нарушала A-14.9) попала в
    коммит части D: она сделана после коммита части B, а часть B иначе не проходит `task lint`.
- Файлы сверх таблицы Files не заводились: 15 путей, ровно как в таблице.

### Oracles (один на критерий)

| AC | Oracle |
|---|---|
| AC-1 | A-9 + P-7 в `api/openapi.yaml#/paths/~1timesheet` (описание `getTimesheet`), `internal/tz` (009); `TestGetTimesheet/default_week_in_owner_time_zone` |
| AC-2 | Таблица кадра 70 в brief 10.4 (дни 12–14 окт., итоги 310/225/120, неделя 655); `TestGetTimesheet/seven_days_with_totals` |
| AC-3 | `api/openapi.yaml#/components/schemas/TimesheetDay.entries` («oldest `createdAt` first, then lowest `id` first»); `TestGetTimesheet/entry_order_within_day` |
| AC-4 | P-9 (фильтр Project) + описание `projectId` в контракте (404 не предусмотрен); `TestGetTimesheet/project_filter` |
| AC-5 | `TimesheetEntry` в контракте (обязательные поля) + P-9/P-13 (архив — только чтение); `TestGetTimesheet/fields_and_archived_flag` |
| AC-6 | `IsoWeek.pattern` контракта и правила ISO-недель (2026-W53, 2026-W01, 2027-W53); `TestGetTimesheet/week_parameter` |
| AC-7 | brief 10.4 и 12.1 #7/#8 (все примеры метки и заголовка дня) + локаль dayjs `ru`; `web/src/lib/dates.week.test.tsx` «week label», «weekday date», «shift and validate weeks» |
| AC-8 | brief 10.4 (кадр 70) + P-9; `TimesheetPage.test.tsx` «renders the week with day groups and totals» |
| AC-9 | P-9 (`?week=`, «‹»/«›»/«Эта неделя») + React Router 8 (push); `TimesheetPage.test.tsx` «navigates between weeks» |
| AC-10 | brief 12.1 #6 и 10.4 (кадр 71, пустая неделя); `TimesheetPage.test.tsx` «shows the empty state for a week without entries» |
| AC-11 | P-9 (Select «Все проекты»), 010 (порядок проектов и цветная точка); `TimesheetPage.test.tsx` «filters by project» |
| AC-12 | P-9 (клик по Title открывает Task modal) + P-15 (`?task=`); `TimesheetPage.test.tsx` «opens the Task modal from a row title» |
| AC-13 | P-9 (правка и удаление на месте) + brief 8.1/9.14 (поля правки 018 и Popover подтверждения); `TimesheetPage.test.tsx` «edits and deletes an entry» |
| AC-14 | P-9/P-13 («на Archived Tasks они read-only»); `TimesheetPage.test.tsx` «archived entries are read-only» |
| AC-15 | Снятые кадры 70 и 71 против brief 10.4/12.1 #7–#8 и таблицы кадров `docs/design/README.md` |

### Скриншоты (AC-15)

Снято против собранного бинарника (`bin/microjira.exe`, версия `63b2151-dirty`, `serve` на
`127.0.0.1:8099`, пустой `MICROJIRA_DATA_DIR` во временном каталоге) одноразовым Playwright-скриптом
из `.dsh/.state/scratch/019-screens.mjs` (вне рабочего дерева, не коммитится). Скрипт логинится,
ставит `Europe/Moscow`, создаёт три проекта (Дом teal, Работа blue, Ремонт orange), шесть задач и
восемь записей времени таблицы brief 10.4 через API, затем снимает кадры в контексте с
`colorScheme: 'light'`, `locale: 'ru-RU'`, `timezoneId: 'Europe/Moscow'`. `seed` — задача 028, поэтому
данные введены руками; реальная дата запуска (18 октября 2026) — это воскресенье недели 2026-W42,
поэтому кадр 70 показывает текущую неделю, а кадр 71 — будущую 2026-W43.

| Файл (коммит, AC-15) | Кадр | Измерено |
|---|---|---|
| `docs/tasks/019-screens/70-timesheet-week.desktop.light.png` | 70 D/L | 1440×900 RGB; «Журнал времени» 20/28 600 (`x 256`); кнопки «‹» и «›» 36×36 (`x 264`, `x 436`), метка «12–18 окт.» 13/20 600 шириной 120 (`x 308`), «Эта неделя» 36 px и **выключена** (`#adb5bd`), Select 200×36 (`x 976`, правый край 1176 = 960 + 24 + 240 − 48); «Итого за неделю» 12/18 dimmed и «10 ч 55 мин» 15/22 600; полосы дней 32 px `--mj-column-bg` (#f8f9fa, 85 543 px внутри контента) с «Пн, 12 окт.» / «5 ч 10 мин», «Вт, 13 окт.» / «3 ч 45 мин», «Ср, 14 окт.» / «2 ч» (13/20 600); 8 строк по 40 px, заголовки задач по порядку brief 10.4 |
| `docs/tasks/019-screens/70-timesheet-week.mobile.light.png` | 70 M/L | 390×844 RGB; бургер-заголовок, «Журнал времени» 16/24 600; тулбар в две строки: «‹» (`x 16`, 36×36), метка «12–18 окт.» растянута (`x 60`, ширина 157, по центру), «›» (`x 225`), «Эта неделя» (`x 269`, выключена), под ними Select во всю ширину 358×36 (`x 16`); недельный итог и те же три группы дней; строки по 56 px в две строки (Title + длительность + карандаш и корзина; ниже точка проекта · заметка) |
| `docs/tasks/019-screens/71-timesheet-empty.desktop.light.png` | 71 D/L | 1440×900 RGB; тулбар тот же, метка «19–25 окт.» 13/20 600, «Эта неделя» **включена** (`#212529`); в контенте нет ни одной полосы дня (0 px `#f8f9fa` вне сайдбара) и нет «Итого за неделю»; `EmptyState` по центру контента: иконка `timer` 24 и «За эту неделю записей нет» 15/19.5 600 (`x 618`) |

### Verification

Каждый прогон `go tool task verify` идёт по дереву рабочего каталога, поэтому таблица называет и
часть, на которой дерево стояло.

| # | Дерево | Команда | Итог |
|---|---|---|---|
| 1 | после A | `go tool task test:go:one PKG=./internal/httpapi RUN=TestGetTimesheet` | exit 0 |
| 2 | после A | `go tool task verify` | exit 1 — `gen:check`, `golangci-lint` и `lint:web` прошли, упал только `TestMoveProject/failures`: `TempDir RemoveAll cleanup` (Windows: каталог занят). `go test ./internal/httpapi -run TestMoveProject -count=1` — exit 0 |
| 3 | после B | `go tool task test:web:one FILE=src/lib/dates.week.test.tsx` | exit 0 — `Tests 10 passed (10)` |
| 4 | после B | `go tool task verify` | exit 1 — `biome ci` нашёл формат двух файлов; `npx biome check --write` исправил |
| 5 | после B | `go tool task verify` | exit 1 — `check:cyrillic`: кириллица в докблоках `dates.ts` (A-14.9); комментарии переписаны без кириллицы |
| 6 | после C | `go tool task test:web:one FILE=src/features/timesheet/TimesheetPage.test.tsx` | exit 0 — `Tests 5 passed (5)` |
| 7 | после C | `go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx` | exit 0 — `Tests 6 passed (6)` |
| 8 | после C | `go tool task test:web:one FILE=src/features/settings/ownerTimeZone.test.tsx` | exit 0 — `Tests 6 passed (6)` |
| 9 | после C+D | `go tool task verify` | exit 1 — `TestStubReturns501`, снова только `TempDir RemoveAll cleanup` |
| 10 | после C+D | `go tool task verify` | exit 0 — `golangci-lint` 0 issues, web `Test Files 41 passed (41)`, `Tests 247 passed (247)`, `vite build` и `go build` ok |
| 11 | после C (часть C восстановлена для отдельного коммита) | `go tool task test:web:one FILE=src/features/timesheet/TimesheetPage.test.tsx` + `go tool task verify` | exit 0 — `Tests 5 passed (5)`, затем web `Test Files 41 passed (41)`, `Tests 245 passed (245)` |
| 12 | после D | `go tool task test:web:one FILE=src/features/timesheet/TimesheetPage.test.tsx` + `go tool task verify` | exit 0 — `Tests 7 passed (7)`, затем `golangci-lint` 0 issues, web `Test Files 41 passed (41)`, `Tests 247 passed (247)` |
| 13 | части A–D и Report | `go tool task verify` | exit 0 — `golangci-lint` 0 issues, web `Test Files 41 passed (41)`, `Tests 247 passed (247)`, `vite build` и `go build` ok (`main.version=4a00eb8-dirty`) |

Три падения `go test ./...` (прогоны 2, 9 и первый из 12-го) — один класс среды:
`testing.go:1619: TempDir RemoveAll cleanup: unlinkat …: The directory is not empty`, каждый раз на
другом тесте (`TestMoveProject`, `TestStubReturns501`), при том что одиночный прогон этого теста и
следующий полный `verify` зелёные. Код этой задачи тех тестов не касается. Прогоны 4 и 5 — обычные
ошибки линтера, исправленные до коммита части B.

### Definition of Done

- `go tool task verify` — зелёный (см. таблицу).
- `getTimesheet` больше не 501: заглушка удалена, `days` всегда 7 элементов, списки всегда `[]`
  (`wantEntries` и проверка сырого тела в AC-2), `null` не отдаётся.
- Кириллицы вне `web/src/i18n/**` и `*.test.tsx` нет (`npm run check:cyrillic` — 0).
- Компоненты 018 переиспользованы: `TimesheetRow` импортирует `EditTimeEntryButton`,
  `DeleteTimeEntryButton`, `TimeEntryEditFields`, `useRowActionsVisible` из
  `web/src/features/time/TimeEntryRow.tsx` и `useTimeEntryMutations` — копий нет.
- Ничего не генерируется руками: `timesheet.sql.go` создан `go tool sqlc generate`; контракт и схема
  не менялись.

### Follow-ups

- 023 может взять `formatWeekdayDate` для под-заголовков Agenda (brief 10.2) — функция уже отдаёт
  «Пт, 16 окт.» и год только вне текущего.
- 028 (`seed`) наполняет неделю 2026-W42 данными таблицы brief 10.4; тесты и скриншоты этой задачи
  используют те же числа, так что кадры 70/71 после 028 не изменятся.
- 031 добавит `Ctrl+Enter` для формы добавления записи в модалке задачи; страница `/time` формы
  добавления не имеет (P-9).
- 032 снимет кадры 70 и 71 спекой Playwright; три PNG этой задачи тогда станут историей, как у 003,
  008, 009, 010, 014–018.
- Фильтр Project сознательно не в URL. Если Owner захочет делиться ссылкой с фильтром, это отдельная
  правка P-9 (URL-состояние) — сейчас `?week=` единственный параметр страницы.

