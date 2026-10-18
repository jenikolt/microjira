# 023 — Agenda

## Context

P-8 makes the **Agenda** («Сроки», route `/`) the home page: every Task with a **Deadline** that is neither **Completed** nor **Archived**, from all Projects, in the groups «Просрочено», «Сегодня» and «Скоро», plus a red sidebar badge with the total **Overdue** count. Earlier tasks provide: 003 — the sidebar «Сроки» `NavLink` (in the sidebar and the Drawer) and the `/` placeholder page; 004 — `formatDeadline`, `todayLocal`, `deadlineState` in `web/src/lib/dates.ts`; 006 — the `getAgenda` 501 stub, the error-message helper of `web/src/api/errors.ts`; 009 — `tz.LoadOwnerLocation` (UTC while unset) and `tz.LocalToday` in `internal/tz`, the Owner time zone context; 010 — `NoProjectsState` (`web/src/features/projects/NoProjectsState.tsx`), which 010's `/` element `ProjectsHome` (`web/src/features/projects/ProjectsHome.tsx`) shows when there are no Projects, and the sidebar Project badges; 011 — Columns with the Final flag; 013 — `deadline_at` on every Deadline write and time-zone change, `completeTask`, and `listProjects.overdueCount` (Overdue = not Completed, not Archived, `deadline_at ≤ now`); 014 — the Card Deadline chip; 014 — `useOpenTask()` (`web/src/features/task/useOpenTask.ts`), which sets `?task=<id>`; 015 — the Task modal (`TaskModalHost`) opened by `?task=<id>` from any page; 018 — the `time_entries` table and `spentEstimateView` (`web/src/features/time/spentEstimate.ts`); 019 — `formatWeekdayDate` in `web/src/lib/dates.ts` («Пт, 16 окт.»). This task adds `getAgenda`, the Agenda page, the row ⋯ «Готово» and the «Сроки» badge. Later tasks: 025 sorts the Digest like P-8 with its own server code, 028 seeds data whose Agenda the test below mirrors, 032 covers the screenshots.

## Goal

The Owner sees all upcoming and overdue Deadlines across Projects on `/`, can open or complete a Task from there, and sees the Overdue total in the sidebar.

## Dependencies

- 018 and 019 are `done` (planner decision D14; through them 015, 014, 013, 011, 010, 009, 006, 004). Assumed facts:
  - `tasks.deadline_at` is non-NULL exactly when `deadline_date` is non-NULL: timed = that local moment, date-only = 00:00 of the next local day (A-9, 013).
  - `internal/httpapi/problem.go` and the test harness `newTestAPI(t)` (`do`, `clock *clock.Fake`, `db *sql.DB`) exist; 011 fixtures `insertTask` / `readTask` exist.
  - Web: orval hooks `useGetAgenda`, `useCompleteTask`, `useListProjects`, keys `getGetAgendaQueryKey`, `getGetTaskQueryKey`, `getGetBoardQueryKey`, `getListProjectsQueryKey`; the 014 Deadline chip component (Card style, input with `deadlineDate`, `deadlineTime`, `deadlineAt`, `completedAt`); 014's `useOpenTask()` (sets `?task=<id>`); 019's `formatWeekdayDate(date, tz, now)`; `renderWithProviders` / `renderRoute` in `web/src/test/render.tsx` (003) and the MSW `server` in `web/src/test/msw/server.ts` with `defaultHandlers` in `web/src/test/msw/handlers.ts` (006, `onUnhandledRequest: 'error'`); the 010 strings «Действия» (`common.actions`, D2) and the no-Projects copy.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Operation `getAgenda` (P-6, P-7, P-8, P-13) with grouping and sorting in the Owner time zone, `spentMinutes`, `hasFinalColumn`, `overdueTotal`.
- Agenda page on `/` (brief 10.2): groups with counts, «Скоро» day sub-headers, desktop and mobile rows, row click opens the Task modal, row ⋯ «Готово» → `completeTask`.
- States: loading, all groups empty («Ближайших сроков нет»), no Projects (`NoProjectsState`).
- Sidebar «Сроки» badge = `overdueTotal`, hidden when 0.

## Out of scope

- Digest content and sorting in Bot messages — 025.
- Per-Project sidebar badges (`listProjects.overdueCount`) — already 010/013.
- Seed data — 028; screenshots spec — 032.
- `Ctrl+Enter`, global `Esc`, network banners — 031.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/queries/agenda.sql` | create | `ListAgendaCandidates` |
| `internal/httpapi/agenda.go` | create | `(*Server).GetAgenda`, `buildAgenda` |
| `internal/httpapi/agenda_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete the `GetAgenda` stub (006) |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/agenda/agendaView.ts` | create | `groupUpcomingByDate`, `agendaDayLabel` |
| `web/src/features/agenda/agendaView.test.tsx` | create | unit tests |
| `web/src/features/agenda/AgendaRow.tsx` | create | desktop and mobile row with ⋯ |
| `web/src/features/agenda/AgendaPage.tsx` | create | the page |
| `web/src/features/agenda/AgendaBadge.tsx` | create | sidebar badge |
| `web/src/features/agenda/AgendaPage.test.tsx` | create | page and badge tests (MSW) |
| `web/src/components/AppShell/Sidebar.tsx` | modify | `rightSection={<AgendaBadge />}` on «Сроки» (sidebar and Drawer) |
| `web/src/test/msw/handlers.ts` | modify | add `http.get('/api/v1/agenda', () => HttpResponse.json({overdue:[],today:[],upcoming:[],overdueTotal:0}))` to `defaultHandlers` (every test that renders the shell) |
| `web/src/router.tsx` | modify | `/` → `AgendaPage` replacing 010's `ProjectsHome`; delete `web/src/features/projects/ProjectsHome.tsx` (010) and `web/src/components/PlaceholderPage.tsx` (003) once nothing imports them |

Generated (do not edit): `internal/db/store/agenda.sql.go` (sqlc).

## Contracts

### API

`getAgenda` — `GET /api/v1/agenda`, no parameters, 200 `api/openapi.yaml#/components/schemas/Agenda` with `AgendaItem` rows (P-6, P-7, P-8, P-13). Other codes: 401 `unauthorized`, 500 `internal`.

- `loc = tz.LoadOwnerLocation(...)` (UTC while `settings.time_zone` is NULL); `nowMs = clock.Now().UnixMilli()`; `today = tz.LocalToday(loc, now)`; `tomorrow` and `last` = `today` + 1 and + 7 days, computed as `time.Parse("2006-01-02", today)` (UTC) `.AddDate(0, 0, n).Format("2006-01-02")` (date arithmetic without DST).
- Candidates (`ListAgendaCandidates(nowMs, last)`): Deadline set, `completed_at IS NULL`, `archived_at IS NULL`, and `deadline_at ≤ nowMs` or `deadline_date ≤ last`. Muted Tasks are included (P-8 has no exception).
- `buildAgenda` puts each candidate into the first group that matches, else drops it:
  1. `overdue`: `deadline_at ≤ nowMs` (the 013 Overdue rule, so `overdueTotal` equals the sum of the Projects' `overdueCount`);
  2. `today`: `deadline_date == today`;
  3. `upcoming`: `tomorrow ≤ deadline_date ≤ last` (string compare of `YYYY-MM-DD`).
- Sorting (`sort.SliceStable`), with the tie keys "Project name, then Title" as `project_name_key` (010's Go-lower-cased name) ascending, then `strings.ToLower(title)` ascending, then `id` ascending:
  - `overdue`: `deadline_at` ascending (oldest first; a date-only Deadline counts as the end of its day), then ties;
  - `today`: timed before date-only, timed by `deadline_time` ascending, then ties;
  - `upcoming`: `deadline_date` ascending, then timed before date-only, then `deadline_time` ascending, then ties.
- Item fields: `taskId`, `title`, `projectId`, `projectName`, `projectColor`, `columnId`, `columnName`, `deadlineDate`, `deadlineTime` (`null` = date-only), `deadlineAt`, `estimateMinutes` (`null` = none), `spentMinutes` (sum of Time entry minutes, 0 when none), `hasFinalColumn` (the Project has ≥ 1 Final column), `version`.
- `overdueTotal = len(overdue)`. All three arrays are `[]` when empty, never `null` (A-7).

### Database

No migration. Create `internal/db/queries/agenda.sql`:

```sql
-- name: ListAgendaCandidates :many
SELECT t.id, t.title, t.project_id, p.name AS project_name, p.name_key AS project_name_key,
       p.color AS project_color, t.column_id, c.name AS column_name,
       t.deadline_date, t.deadline_time, t.deadline_at, t.estimate_minutes, t.version,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       CAST((SELECT COUNT(*) FROM columns AS fc WHERE fc.project_id = t.project_id AND fc.is_final = 1) AS INTEGER) AS final_column_count
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
JOIN columns AS c ON c.id = t.column_id
WHERE t.deadline_date IS NOT NULL
  AND t.completed_at IS NULL
  AND t.archived_at IS NULL
  AND (t.deadline_at <= sqlc.arg(now_ms) OR t.deadline_date <= sqlc.arg(last_date));
```

`hasFinalColumn = final_column_count > 0`.

### UI

Route `/` (P-8, P-19); header title «Сроки» (the 003 static title for `/`). Frames (brief §13): `10-agenda-default` (D/L, M/L), `11-agenda-row-menu`, `12-agenda-empty`, `13-agenda-no-projects`.

Strings (add to `ru.ts`; reuse an existing key with the same text and meaning — «Сроки» (003), «Завтра» (004), «Действия» (010 `common.actions`, D2)):

| Key | String | Source |
|---|---|---|
| `agenda.group.overdue` | «Просрочено» | P-8 |
| `agenda.group.today` | «Сегодня» | P-8 |
| `agenda.group.upcoming` | «Скоро» | P-8 |
| `agenda.empty` | «Ближайших сроков нет» | P-8 |
| `agenda.done` | «Готово» | P-8 (row menu item) |

`agendaView.ts` (no Cyrillic):

- `groupUpcomingByDate(items: AgendaItem[]): { date: string; items: AgendaItem[] }[]` — consecutive runs of the same `deadlineDate`, API order kept.
- `agendaDayLabel(date: string, tz: string, now: number): string` — `date === addDays(todayLocal(tz, now), 1)` (004) → the 004 «Завтра» string (`dates.tomorrow`); else `formatWeekdayDate(date, tz, now)` (019, `web/src/lib/dates.ts`: «Пт, 16 окт.», plus the year when it is not the current one).

`AgendaPage` (brief 10.2):

- Data: `useListProjects()`; `useGetAgenda({ query: { refetchInterval: 60_000 } })` (decision: groups and the badge follow the clock while the page stays open).
- Content: max width 960, padding 24 (mobile 16), left-aligned.
- States in this order: Projects loaded and `[]` → `NoProjectsState` (010) only; Agenda pending → three `Skeleton` blocks 40 px high, 8 px apart (decision); Agenda error → `notifications.show` with the 006 message, empty content; all three groups empty → Mantine `EmptyState`, Lucide `CalendarCheck` 24 dimmed, title «Ближайших сроков нет»; else the groups.
- Groups in the order «Просрочено», «Сегодня», «Скоро»; a group without items is hidden; 16 px between groups (decision). Header bar: 32 px, background `var(--mj-column-bg)`, radius 4, padding 0 10: name (13/20 600) · 6 px · count (12/18 dimmed, tabular figures).
- «Скоро»: one sub-header per `groupUpcomingByDate` entry: 28 px, 12/18 500 dimmed, 10 px left padding, text `agendaDayLabel(date, tz, Date.now())`.

`AgendaRow` (props `item: AgendaItem`, `onOpen(taskId)`, `onDone(item)`):

- Desktop (≥ 48em, `useMediaQuery('(min-width: 48em)')`): a `div` row 40 px, 1 px bottom border `var(--mj-border)`, `var(--mj-row-hover)` on hover. Inside, an `UnstyledButton` (flex 1, `onClick` → `onOpen`) holding: Project 120 px (8 px dot `var(--mantine-color-<color>-6)` + name 12/18 dimmed, ellipsis) · Title (13/20 500, flexible, ellipsis) · Column name 120 px (12/18 dimmed, ellipsis) · Deadline chip 128 px (014 chip with `completedAt: null`) · Spent time / Estimate 120 px (`spentEstimateView(item.spentMinutes, item.estimateMinutes)`: Lucide `Clock` 12 + text 12/18 dimmed, icon and text `var(--mj-overdue)` when `overrun`; empty cell when `null`). After the button, outside it: the ⋯ `ActionIcon` (28 px, Lucide `Ellipsis` 16, `aria-label` and Mantine `Tooltip` «Действия», key `common.actions`, D2) with a `Menu` (width 220, `position="bottom-end"`) holding «Готово» (Lucide `CircleCheck` 16 dimmed) → `onDone`. When `hasFinalColumn` is false neither the ⋯ nor the menu renders; a 28 px spacer keeps the columns aligned (brief 9.4 decision). The ⋯ has `opacity: 0` (still focusable) unless the row is hovered, focus is inside it, or its menu is open; under 48em or `(hover: none)` it is always shown. The ActionIcon gets `vars` `--ai-hover: var(--mj-card-hover)` (brief 10, 10.2).
- Mobile (< 48em): 56 px, two lines: Title (13/20 500, ellipsis) with the ⋯ at the right; under it, 11/16 dimmed: dot + Project · Column · chip · Spent time / Estimate.
- Seed row data (brief 10.2 table): «Обновить презентацию для клиента» · «Работа» · «На проверке» · red «Вчера, 15:00» · red «3 ч / 2 ч».

`onOpen` = 014's `useOpenTask()`, which sets `?task=<id>` (015's modal opens over the Agenda). `onDone` = `useCompleteTask().mutate({ taskId })`; success → `setQueryData(getGetTaskQueryKey(task.id), task)` and invalidate `getGetAgendaQueryKey()`, `getGetBoardQueryKey(task.projectId)`, `getListProjectsQueryKey()` (A-14.3); error (`no_final_column`, `task_archived`, `not_found`) → `notifications.show` with the 006 message and invalidate `getGetAgendaQueryKey()`. No optimistic update (A-14.3).

`AgendaBadge`: `useGetAgenda({ query: { refetchInterval: 60_000 } })`; `overdueTotal > 0` → Mantine `Badge` size sm, variant filled, color red, `circle` when `overdueTotal < 10` (same look as 010's Project badges); otherwise (also while loading or on error) renders nothing.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–5 | AC-1–AC-6 | 4 (≈ 470 lines) |
| B — web | 6–13 | AC-7–AC-13 | 10 (≈ 550 lines) |

- After A: `getAgenda` works and is tested; `/` still shows 010's `ProjectsHome`; `go tool task verify` is green. Commit A.
- After B: the Agenda page, the row ⋯ «Готово» and the «Сроки» badge work; screenshots and the Report are done; `go tool task verify` is green. Commit B and set the status to `review`.

## Steps

1. Create `internal/db/queries/agenda.sql`; run `go tool task gen`.
2. Delete the `GetAgenda` stub from `internal/httpapi/stubs.go` (006).
3. Create `internal/httpapi/agenda.go`: `GetAgenda` (strict-server signature from `internal/apigen`) and the pure `func buildAgenda(rows []store.ListAgendaCandidatesRow, nowMs int64, today, tomorrow, last string) apigen.Agenda`.
4. Create `internal/httpapi/agenda_test.go` with `TestGetAgenda` and the subtests of the acceptance criteria. Set the Owner time zone with `updateSettings`; build Projects with `createProject` (default Columns «Сделать», «В работе», «Готово» Final), Tasks with `createTask`, Deadlines and Muted with `updateTask`, Completed Tasks by creating them in «Готово», Archived ones by `UPDATE tasks SET archived_at = ? WHERE id = ?` on a Completed Task, Time entries with `createTimeEntry`; set `api.clock` to 2026-10-14T08:00:00Z (Wed 11:00 Europe/Moscow) unless a subtest says otherwise.
5. Run Verify lines 1–2 until they pass, then `go tool task verify` (end of Part A).
6. Add the strings to `web/src/i18n/ru.ts`.
7. Create `web/src/features/agenda/agendaView.ts` and `web/src/features/agenda/agendaView.test.tsx`.
8. Create `web/src/features/agenda/AgendaRow.tsx`, `web/src/features/agenda/AgendaPage.tsx` and `web/src/features/agenda/AgendaBadge.tsx`.
9. In `web/src/router.tsx` route `/` to `AgendaPage` replacing 010's `ProjectsHome` (keep `handle.titleKey`); delete `web/src/features/projects/ProjectsHome.tsx`, and `web/src/components/PlaceholderPage.tsx` once nothing imports it any more.
10. In `web/src/components/AppShell/Sidebar.tsx`, set `rightSection={<AgendaBadge />}` on the «Сроки» `NavLink` (sidebar and Drawer).
11. Give every existing test that renders the AppShell sidebar or Drawer a `getAgenda` handler that returns `{overdue:[],today:[],upcoming:[],overdueTotal:0}` (the 006 MSW server uses `onUnhandledRequest: 'error'`). Add it to `defaultHandlers` in `web/src/test/msw/handlers.ts` (006): `http.get('/api/v1/agenda', () => HttpResponse.json({overdue:[],today:[],upcoming:[],overdueTotal:0}))`, so `server.use` overrides it per test and `server.resetHandlers()` keeps it.
12. Create `web/src/features/agenda/AgendaPage.test.tsx` (render through 003's `renderRoute` / `renderWithProviders`, D9; MSW handlers via `server.use` for `getAgenda` with the brief 10.2 seed rows, `listProjects`, `completeTask`; `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))`, Owner time zone Europe/Moscow).
13. Run Verify lines 2–5, then `go tool task verify` (end of Part B); take the screenshots of AC-13; write the Report.

## Acceptance criteria

- AC-1: with the seed Agenda Tasks of `docs/spec/seed.md` (Deadlines D-3 … D+7 at the reference now, «Купить краску» Muted) plus a Completed Task with a past Deadline, an Archived Task, a Task without Deadline and one at D+8, the answer lists exactly the seed.md "Expected derived values" in order: `overdue` «Купить краску», «Обновить презентацию для клиента», «Оплатить коммунальные услуги»; `today` «Починить кран на кухне», «Созвон с подрядчиком»; `upcoming` «Написать ТЗ на лендинг», «Купить продукты на неделю», «Выбрать плитку для ванной», «Подготовить отчёт за квартал», «Покрасить стены в спальне», «Разобрать балкон», «Настроить резервное копирование ноутбука»; `overdueTotal` 3. Proof: `internal/httpapi/agenda_test.go` `TestGetAgenda/seed_groups_and_order`.
- AC-2: equal Deadlines sort by Project name (case-insensitive), then Title, then id. Proof: `TestGetAgenda/ties_by_project_then_title`.
- AC-3: a timed Deadline equal to now is Overdue; a date-only Deadline today and a timed one 1 minute after now are in `today`; D+7 is in `upcoming`; D+8 is absent. Proof: `TestGetAgenda/boundaries`.
- AC-4: with no Owner time zone set (UTC) and the clock at 2026-10-14T22:30:00Z, a date-only Deadline 2026-10-14 is in `today`; after `updateSettings` to Europe/Moscow it is in `overdue`. Proof: `TestGetAgenda/utc_until_time_zone_set`.
- AC-5: items carry `spentMinutes` 90 after entries of 30 and 60, `estimateMinutes`, `projectColor`, `columnName`, `version`, and `hasFinalColumn` false after the Project's only Final column loses its flag. Proof: `TestGetAgenda/fields_and_flags`.
- AC-6: an Instance without Deadlines answers a body that contains `"overdue":[]`, `"today":[]`, `"upcoming":[]` and `"overdueTotal":0` (check the raw body with `strings.Contains`; key order follows the generated struct); `overdueTotal` equals the sum of `overdueCount` in `listProjects` for the AC-1 data. Proof: `TestGetAgenda/empty_lists_are_arrays`, `TestGetAgenda/overdue_total_matches_project_badges`.
- AC-7: `agendaDayLabel` at the reference now gives «Завтра» for 2026-10-15, «Пт, 16 окт.», «Пн, 19 окт.», «Ср, 21 окт.»; `groupUpcomingByDate` keeps API order and makes one group per date. Proof: `web/src/features/agenda/agendaView.test.tsx` "day labels", "groups upcoming items by date".
- AC-8: the page shows «Просрочено» 3, «Сегодня» 2, «Скоро» 7, the sub-headers «Завтра», «Пт, 16 окт.», «Сб, 17 окт.», «Вс, 18 окт.», «Пн, 19 окт.», «Ср, 21 окт.», and the rows in API order. Proof: `web/src/features/agenda/AgendaPage.test.tsx` "renders groups with counts and day sub-headers".
- AC-9: the row of «Обновить презентацию для клиента» shows «Работа», «На проверке», «Вчера, 15:00» and «3 ч / 2 ч» in `var(--mj-overdue)`; a click on the row sets `?task=<id>`. Proof: `AgendaPage.test.tsx` "row content and click".
- AC-10: ⋯ → «Готово» posts `/api/v1/tasks/<id>/complete` and refetches the Agenda; a row with `hasFinalColumn: false` has no ⋯; a 409 `no_final_column` answer shows the `errors.no_final_column` text. Proof: `AgendaPage.test.tsx` "done completes the task", "no menu without a final column".
- AC-11: empty groups show «Ближайших сроков нет»; `listProjects` `[]` shows «Проектов пока нет» and «Создать проект». Proof: `AgendaPage.test.tsx` "empty and no-projects states".
- AC-12: `AgendaBadge` shows «3» for `overdueTotal` 3 and nothing for 0. Proof: `AgendaPage.test.tsx` "sidebar badge".
- AC-13 (visual): the Report contains screenshots matching frames `10-agenda-default` (desktop and mobile light), `11-agenda-row-menu`, `12-agenda-empty` and `13-agenda-no-projects` (data entered by hand as in brief 10.2, since `seed` is task 028).

## Verify

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestGetAgenda
go tool task gen:check
go tool task test:web:one FILE=src/features/agenda/agendaView.test.tsx
go tool task test:web:one FILE=src/features/agenda/AgendaPage.test.tsx
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task verify
```

After Part A: lines 1–2, then `go tool task verify`. After Part B: lines 2–5, then `go tool task verify`.

## Definition of Done

Global DoD in AGENTS.md, plus:

- `getAgenda` no longer returns 501; `/` no longer renders 010's `ProjectsHome`.
- The Agenda and `listProjects` use the same Overdue rule (`deadline_at ≤ now`, not Completed, not Archived).
- Every string of this task comes from `ru.ts` (A-14.9).

## Notes for the worker

- Work the Parts in order without asking (D1): one commit per Part, each with `[task-023]`.
- Tests render through 003's `web/src/test/render.tsx` (D9): it already holds `ModalsProvider`, `<Notifications />` and a fresh `QueryClient`; assert the `no_final_column` notification through it, never wrap providers per test.
- The row ⋯ follows D2: `Menu.Target` > `Tooltip label={t('common.actions')}` > `ActionIcon aria-label={t('common.actions')}`. «Меню» is only the mobile Burger label.
- `formatWeekdayDate` and its tests belong to 019 (a dependency); do not copy or re-test them here.
- Never call `time.Now()` or use `time.Local` (A-9): read `clock.Clock` and the Owner location. Date-only Deadlines are Overdue from 00:00 of the next local day, which `deadline_at` already encodes; compare moments with `deadline_at`, dates with `deadline_date` strings.
- sqlc 1.31.1 (SQLite): subquery results need the `CAST(… AS INTEGER)` to become `int64`; `deadline_date`, `deadline_time`, `estimate_minutes` come back as `sql.NullString` / `sql.NullInt64` even under the `IS NOT NULL` filter. If sqlc rejects a subquery, write the query by hand in `internal/db/store/store.go` per A-6 with `// hand-written: sqlc cannot parse <reason>`.
- `project_name_key` is `strings.ToLower(strings.TrimSpace(name))` from Go (data-model.md); SQLite `lower()` folds ASCII only, so sort in Go, not with `ORDER BY lower(...)`.
- A `button` inside a `button` is invalid HTML: keep the ⋯ `ActionIcon` outside the row's `UnstyledButton` (brief 11 still holds: the row is an `UnstyledButton`).
- Two observers of `getAgenda` (page and badge) share one cache entry; TanStack Query 5.104.2 runs one refetch per interval for them.
- Mantine 9.7.2 has `EmptyState` (brief §15). Never `c="red"` for state text; use `var(--mj-overdue)` (brief 3.2).
- Test files with Russian text end in `.test.tsx` (A-14.9); close every DB handle in `t.Cleanup` (Windows).
- Do not change the Digest (025), per-Project badges (010/013) or Board code here.

## Report

### What changed

**Part A — `getAgenda` (server).** `internal/db/queries/agenda.sql` adds `ListAgendaCandidates`
(Deadline set, not Completed, not Archived, `deadline_at <= now` or `deadline_date <= today + 7`);
sqlc generated `internal/db/store/agenda.sql.go`. `internal/httpapi/agenda.go` implements
`GetAgenda` and the pure `buildAgenda(rows, nowMs, today, tomorrow, last)`: the Owner time zone gives
today/tomorrow/last, the three groups follow P-8 (a candidate enters the first group it matches and
is dropped otherwise), the sort is `sort.SliceStable` with the P-8 tie keys (Go-lower-cased
`project_name_key`, `strings.ToLower(title)`, `id`), and `overdueTotal = len(overdue)`. The 006
`GetAgenda` stub is gone from `internal/httpapi/stubs.go`. `internal/httpapi/agenda_test.go` proves
AC-1…AC-6.

**Part B — web.** `web/src/features/agenda/` holds `agendaView.ts` (`groupUpcomingByDate`,
`agendaDayLabel`), `AgendaRow.tsx` (desktop 40 px and mobile 56 px rows, the ⋯ menu with «Готово»,
the 28 px spacer without a Final column), `AgendaPage.tsx` (groups, counts, upcoming day
sub-headers, loading skeleton, empty and no-Projects states, the `useCompleteTask` cache rule of
A-14.3), `AgendaBadge.tsx` and their tests. `web/src/router.tsx` routes `/` to `AgendaPage` and keeps
the `nav.agenda` handle; `web/src/features/projects/ProjectsHome.tsx` is deleted.
`web/src/components/AppShell/Sidebar.tsx` sets `rightSection={<AgendaBadge />}` on «Сроки» (sidebar
and Drawer), `web/src/i18n/ru.ts` gains the five `agenda.*` strings, and
`web/src/test/msw/handlers.ts` gains the default `getAgenda` handler. `NoProjectsState` keeps its
shape; only its top padding follows frame 13 (see Deviations).

### Decisions

1. **The content box is 1008 px, the list column 960 px.** The task file says "max width 960,
   padding 24"; design frame 10 and the design spec (§"Task-file values the frames contradict" #10)
   draw the inner column at 960 px plus 24 px on each side (x264…x1224). Matching the frame is the
   acceptance oracle, so `AgendaPage` uses a `CONTENT_WIDTH = 1008` wrapper with 24 px padding; the
   measured row is 960 px wide at x264, exactly the frame.
2. **Agenda empty state geometry.** Frame 12 puts the `EmptyState` block at y=298 (header 48 +
   padding-top 250); the page uses `pt={{ base: 96, sm: 250 }}` on a full-main-width flex box, so the
   block is centred at x=840 like the frame. Measured: title at x753, y332.
3. **Loading state:** three `Skeleton` blocks 40 px high, 8 px apart inside the content wrapper
   (task decision; the frames do not draw it).
4. **Rows use `useIsDesktop()`** (the same `(min-width: 48em)` query, existing since 004/019) instead
   of a local `useMediaQuery` call; the hover/focus/touch visibility of the ⋯ reuses 018's
   `useRowActionsVisible` hook plus the menu-open state.
5. **The Time cell is local to the row.** It renders `spentEstimateView(...)` with a Lucide `Clock`
   12 and 12/18 (mobile 11/16) text, red on overrun, because the Card `SpentEstimate` component is
   tuned to the 11/16 Card meta row; the row keeps the 12/18 size of brief 10.2 and the red both on
   the icon and the text (design spec, chip colours).
6. **The row button** is one `UnstyledButton` around the left cells as the task file says (not the
   brief §11 stretched link); it carries `aria-label={item.title}`. The ⋯ and its `Menu` stay outside
   it, so no `<button>` nests in a `<button>`.
7. **Database/API names.** No API or schema change: the contract's `Agenda`/`AgendaItem` and an
   embedded-spec-valid 200 are used as generated. Test fixtures use the existing helpers
   `postTimeEntry` (the task file says `createTimeEntry`) and `archiveTaskRow`; `AgendaPage` maps the
   answer with the generated hooks only.
8. **`PlaceholderPage` is kept:** the task says to delete it "once nothing imports it"; the archive
   route (`projects/:projectId/archive`) still imports it until 021, so the file stays.
   **Post-merge note (Owner's merge of 021 then 023):** 021 landed first, so `/projects/:projectId/archive`
   now renders `ArchivePage`; the merge dropped the `PlaceholderPage` import from `web/src/router.tsx`
   and deleted `web/src/components/PlaceholderPage.tsx` (nothing imported it any more).
9. **The ⋯ `--ai-hover` variable** is set inline (`style` with a CSS cast) because Mantine 9.7.2's
   `ActionIcon` typings do not accept `vars`; the value is the brief §10 `var(--mj-card-hover)`.

### Deviations from the task file

- **`NoProjectsState` changed** although it is not in the Files table: its `pt="30vh"` (270 px, top
  y=318) did not match frame 13's `padding-top 236` (block top y=284, design spec #3). It now uses
  `pt={{ base: 96, sm: 236 }}`; the measured «Проектов пока нет» title is at y=318 = 284 + 24 + 10,
  exactly the frame. This is the only hand-written file beyond the Files table.
- **Screenshot data is hand-entered and relative to the real clock** (`seed` is 028): the three
  Projects of brief 10.2 plus the twelve Agenda rows and their Time entries were written through the
  API on 2026-10-18, so the committed PNGs show the real Moscow dates («Вчера», «Вт, 20 окт.» …)
  instead of the mockup's 14 Oct. The structure, colours and geometry match the frames.
- **Frame 12** was captured on a separate Instance with the three Projects and no Tasks instead of
  pressing «Готово» on every seeded row (there is no seed to press it on before 028). The visible
  state is the same: `EmptyState`, Projects in the sidebar without badges.
- **Frame 10 mobile:** «Новая задача» is still the desktop Button, not the 28 px filled ActionIcon;
  the mobile header is task 030 (Out of scope). Everything else of the mobile frame matches
  (title 16/24 600, 56 px rows, 11/16 meta line, always-visible ⋯).

### Follow-ups

- 028 replaces the hand-entered capture data with `microjira seed`; 032 captures frames 10–13 in the
  Playwright screenshot spec, which retires the hand-made PNGs.
- 030 turns «Новая задача» into the mobile ActionIcon (the one visible difference from frame 10 M).
- The committed PNG dates are tied to the run of 2026-10-18; a future re-capture shows other dates
  until 028 exists.

### Oracles (one per acceptance criterion)

| AC | Oracle |
|---|---|
| AC-1 | `docs/spec/seed.md` «Expected derived values» + P-8; `TestGetAgenda/seed_groups_and_order` (the seed fixture in `agenda_test.go`) |
| AC-2 | P-8 tie rule + the `project_name_key` convention of `docs/spec/data-model.md`; `TestGetAgenda/ties_by_project_then_title` |
| AC-3 | P-6/P-7 boundary rules + A-9 (date-only = 00:00 of the next local day); `TestGetAgenda/boundaries` |
| AC-4 | P-7 + A-9 (UTC until the Owner time zone is set) + 013's recompute; `TestGetAgenda/utc_until_time_zone_set` |
| AC-5 | `api/openapi.yaml#/components/schemas/AgendaItem` (required fields) + P-8 `hasFinalColumn`; `TestGetAgenda/fields_and_flags` |
| AC-6 | A-7 ("lists always return `[]`, never `null`") + P-8 badge total; `TestGetAgenda/empty_lists_are_arrays`, `TestGetAgenda/overdue_total_matches_project_badges` |
| AC-7 | Brief 10.2 sub-header copy + 019's `formatWeekdayDate`; `agendaView.test.tsx` "day labels", "groups upcoming items by date" |
| AC-8 | Brief 10.2 table + P-8 order; `AgendaPage.test.tsx` "renders groups with counts and day sub-headers" |
| AC-9 | P-7 Deadline display + P-15 `?task=`; `AgendaPage.test.tsx` "row content and click" |
| AC-10 | P-6/P-8 done rule + brief 9.4 (no ⋯ without a Final column) + A-14.3 + the 006 error dictionary; `AgendaPage.test.tsx` "done completes the task", "no menu without a final column", "no_final_column error" |
| AC-11 | P-8 empty state + P-2 no-Projects copy; `AgendaPage.test.tsx` "empty and no-projects states" |
| AC-12 | P-8 badge + brief 6.1; `AgendaPage.test.tsx` "sidebar badge" |
| AC-13 | Design frames `10-agenda-default` (D/L, M/L), `11-agenda-row-menu`, `12-agenda-empty`, `13-agenda-no-projects` + the measured DOM of the captures below |

### Screenshots (AC-13)

Committed under `docs/tasks/023-screens/` (the convention of 003). Captured against this branch's
production build (`go tool task build` → `bin/microjira.exe`, version `caecd50-dirty`) on three
Instances on `127.0.0.1:8098/8099/8100` with temp `MICROJIRA_DATA_DIR`s, `colorScheme: 'light'`,
`locale: 'ru-RU'`, `timezoneId: 'Europe/Moscow'`, by a throwaway Playwright script in
`.dsh/.state/scratch/023-screens.mjs` (outside the worktree, not committed).

| Frame | File | Measured against the frame |
|---|---|---|
| `10-agenda-default` D/L | `docs/tasks/023-screens/10-agenda-default.desktop.light.png` | 1440×900 RGB; header «Сроки» 20/28 600; sidebar 240 px with «Сроки» 3, «Дом» 1, «Работа» 1, «Ремонт» 1; group bars 32 px `--mj-column-bg` `#f8f9fa` with «Просрочено» 3, «Сегодня» 2, «Скоро» 7; 12 rows 40 px, 960 px wide at x264 (the list column of frame 10); sub-headers 28 px «Завтра», «Вт, 20 окт.» …; Overdue chips `#fa5252` on `#fff5f5` («15 окт.», «Вчера, 15:00», «Вчера»), Due today `#fd7e14` on `#fff4e6` («Сегодня, 18:00»), overrun «3 ч / 2 ч» in `#fa5252`; «Новая задача» enabled |
| `10-agenda-default` M/L | `docs/tasks/023-screens/10-agenda-default.mobile.light.png` | 390×844 RGB; title 16/24 600; no sidebar (Drawer); padding 16; 12 rows 56 px, 358 px wide, two lines: Title + ⋯ always visible, then dot · Project · Column · chip · Spent/Estimate at 11/16; the same three groups and six sub-headers. «Новая задача» is the desktop Button (030 owns the mobile header, Out of scope) |
| `11-agenda-row-menu` D/L | `docs/tasks/023-screens/11-agenda-row-menu.desktop.light.png` | the «Купить краску» row hovered and its ⋯ open; `Menu` 220 px at x1000…1220, y146 (2 px under the 40 px row), the single item «Готово» with a dimmed `circle-check` 16; the row keeps the hover fill `--mj-row-hover` |
| `12-agenda-empty` D/L | `docs/tasks/023-screens/12-agenda-empty.desktop.light.png` | no group bars; `EmptyState` `calendar-check` 24 + «Ближайших сроков нет» at x753, block top y298 (48 + 250), centred in the main area; sidebar Projects without badges |
| `13-agenda-no-projects` D/L | `docs/tasks/023-screens/13-agenda-no-projects.desktop.light.png` | `EmptyState` `folder-plus` 24 + «Проектов пока нет» + filled «Создать проект» at y284 (48 + 236), centred; sidebar only «Сроки», «Журнал времени», «Проекты», «+ Проект», bottom block; «Новая задача» disabled |

### Verification

| # | Command | Result |
|---|---|---|
| 1 | `go tool task test:go:one PKG=./internal/httpapi RUN=TestGetAgenda` | pass — `ok microjira/internal/httpapi` |
| 2 | `go tool task gen:check` | pass |
| 3 | `go tool task test:web:one FILE=src/features/agenda/agendaView.test.tsx` | pass — 2 tests |
| 4 | `go tool task test:web:one FILE=src/features/agenda/AgendaPage.test.tsx` | pass — 7 tests |
| 5 | `go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx` | pass — 6 tests |
| 6 | `go tool task verify` | pass — `golangci-lint` 0 issues, `biome ci` 155 files, Go tests ok, web 47 files / 283 tests, `vite build` and `go build` ok |

One `go tool task verify` run stopped on the known Windows flake `internal/db`
`TestOpenDataDir/...: TempDir RemoveAll cleanup: The directory is not empty` (the same class the 019
Report records); the rerun was green and the code of this task does not touch that test.

### Definition of Done

- `getAgenda` no longer returns 501; `/` renders `AgendaPage` and `ProjectsHome` is deleted.
- The Agenda and `listProjects` share the 013 Overdue rule; `TestGetAgenda/overdue_total_matches_project_badges` proves the totals agree.
- Every string comes from `web/src/i18n/ru.ts`; `check:cyrillic` is part of `verify`.
- Generated code was regenerated (`gen:check` green), not hand-edited.
- `go tool task verify` is green.
