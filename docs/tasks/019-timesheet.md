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
