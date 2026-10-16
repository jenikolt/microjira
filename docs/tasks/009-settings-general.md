# 009 — Settings: general, security, about; Owner time zone

## Context

P-7 makes the **Owner time zone** the clock of the whole app and takes it from the browser on the first login; P-18 adds the public URL («Адрес приложения») and the Settings page; A-9 fixes the time rules (`time.LoadLocation`, UTC until set, `deadline_at` with DST rules). Earlier tasks provide: 002 the `settings` row and `GetSettings`; 006 the `getSettings` / `updateSettings` stubs in `internal/httpapi/stubs.go`, `httpapi.Validation`, the generated hooks `useGetSettings`, `useUpdateSettings`, `useGetMeta`, `useLogoutAll` and `fieldErrorMessage` / `errorMessage` (`web/src/api/errors.ts`); 007 `security.CSRF.SetPublicURL` (loaded at start from the stored URL) and `httpapi.Deps.CSRF`; 008 `RequireSession`, `afterLogout`, the `/settings` route inside the guard (placeholder page from 003). This task implements both settings operations, the `internal/tz` package, the Settings sections «Общие», «Безопасность», «О программе», the first-login bootstrap, the `OwnerTimeZone` context and the time-zone hint. Later: 013 recomputes `deadline_at` inside the `updateSettings` transaction when `timeZone` changes; 024 adds the «Telegram» section, 025 «Уведомления», 027 «Резервные копии» (between «Общие» and «Безопасность», P-18 order).

## Goal

The Owner time zone and public URL are stored, validated and editable, every client screen can read the Owner time zone, and Go code has one tested place for local dates and Deadline moments.

## Dependencies

- 008 is `done` (and 007, 006 through it). Assumed facts:
  - `httpapi.Deps{DB, Clock, Version, Auth, CSRF}`; `httpapi.Validation(map[string]apigen.FieldCode)`; harness `newTestAPI(t)` (logged in), `newAnonTestAPI(t)`, `a.newClient(t)`, `do`, `doRaw`, `readProblem`, `decodeJSON`.
  - `GetSettings` returns `TimeZone`, `PublicUrl` (nullable strings), `NotificationsEnabled`, `QuietEnabled` (0/1 integers), `DigestTime`, `QuietFrom`, `QuietTo`, `ReminderLeadMinutes`, `LastBackupAt` (nullable), `UpdatedAt`.
  - Web: `RequireSession` renders `<Outlet />` for a valid session; `afterLogout(queryClient, navigate)` (`web/src/features/auth/session.ts`); the AppShell sidebar has a bottom block with «Настройки» and «Выйти»; the header title of `/settings` is «Настройки» (003).
  - Web tests: 003's `renderRoute(path)` (`web/src/test/render.tsx`, real routes, fresh `QueryClient` with `retry: false`, returns `router`); 006's `web/src/test/msw/handlers.ts` `defaultHandlers`, which 008 filled with a 200 `getSession` handler; MSW runs with `onUnhandledRequest: 'error'`.
  - 006 `problemFromValidation` (D5) already maps the `SettingsPatch` schema errors; the handler adds only the checks the schema cannot express.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `getSettings`, `updateSettings` (validation, merge, one transaction, trusted-origin refresh); helper `(*Server).ownerLocation`.
- `internal/tz`: `LoadOwnerLocation`, `LocalToday`, `DeadlineAt` (A-9 DST rules), `WeekDates`, `IsoWeek`.
- `/settings` page: «Общие», «Безопасность», «О программе» (brief §10.5).
- `OwnerTimeZoneProvider` / `useOwnerTimeZone`, first-login bootstrap, `useSaveSettings`, `TimeZoneHint` in the sidebar (brief §6.1, P-7).

## Out of scope

- Recomputing `deadline_at` on a time-zone change — 013 (no `tasks` table yet).
- Settings sections «Telegram» — 024, «Уведомления» — 025, «Резервные копии» — 027 (the backend already stores and validates their fields here).
- Displaying dates with the Owner zone in lists and Cards — each screen task (they call `useOwnerTimeZone()`).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/tz/tz.go` | create | time helpers (A-9) |
| `internal/tz/tz_test.go` | create | table tests |
| `internal/db/queries/settings.sql` (002's settings query file) | modify | `UpdateSettings` |
| `internal/httpapi/settings.go` | create | `GetSettings`, `UpdateSettings`, `toAPISettings`, `normalizePublicURL`, `ownerLocation` |
| `internal/httpapi/settings_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete `GetSettings`, `UpdateSettings` |
| `web/src/features/settings/SettingsPage.tsx` | create | page + «Безопасность», «О программе» |
| `web/src/features/settings/GeneralSection.tsx` | create | «Общие» |
| `web/src/features/settings/useSaveSettings.ts` | create | PATCH + cache update |
| `web/src/features/settings/ownerTimeZone.tsx` | create | provider, hook, bootstrap, `browserTimeZone` |
| `web/src/features/settings/TimeZoneHint.tsx` | create | sidebar hint |
| `web/src/features/settings/SettingsPage.test.tsx` | create | page tests (MSW) |
| `web/src/features/settings/ownerTimeZone.test.tsx` | create | provider, bootstrap, hint tests |
| `web/src/features/auth/RequireSession.tsx` | modify | wrap `<Outlet />` in `OwnerTimeZoneProvider` |
| `web/src/components/AppShell/Sidebar.tsx` | modify | render `TimeZoneHint` above «Настройки» |
| `web/src/router.tsx` | modify | `/settings` → `SettingsPage` |
| `web/src/test/msw/handlers.ts` | modify | default `getSettings` and `getMeta` handlers |
| `web/src/i18n/ru.ts` | modify | strings below |

Generated (do not edit): `internal/db/store/settings.sql.go` (sqlc).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Settings`, `SettingsPatch`.

- `getSettings` — `GET /api/v1/settings` (P-7, P-16.2, P-18, P-21). 200 `Settings` from the row: NULL → `null`; 0/1 → booleans; `reminderLeadMinutes` as the integer. Fresh Instance: `{"timeZone":null,"publicUrl":null,"notificationsEnabled":true,"digestTime":"09:00","reminderLeadMinutes":60,"quietEnabled":true,"quietFrom":"23:00","quietTo":"08:00","lastBackupAt":null}`.
- `updateSettings` — `PATCH /api/v1/settings` (P-7, P-16.2, P-18). Merge (A-7): absent fields stay.
  - The 006 validator already answers: `timeZone: null` or `""` → `invalid_format` / `required`; longer than 64 → `too_long`; bad `HH:mm` in `digestTime`, `quietFrom`, `quietTo` → `invalid_format`; `reminderLeadMinutes` outside 0, 15, 60, 180, 1440 → `invalid_format`; `publicUrl` over 2048 → `too_long`.
  - Handler checks (all fields first, then one 400 `validation_failed` with every bad field): `timeZone` → `strings.TrimSpace`, then `tz.LoadOwnerLocation(name)` must succeed and `name` must not be empty → else `errors.timeZone = invalid_format`; `publicUrl` given and not `null` → `normalizePublicURL` must succeed → else `errors.publicUrl = invalid_format`.
  - `normalizePublicURL(s string) (string, error)`: trim spaces; `url.Parse`; scheme (lower-cased) `http` or `https`; `Host` not empty; `User == nil` (**decision**: credentials would end up in Telegram links); `Opaque == ""`; `RawQuery == ""` and `!ForceQuery`; no `#` anywhere in the input; lower-case scheme and host; result = `strings.TrimRight(u.String(), "/")`. Examples: `http://192.168.1.10:8080/` → `http://192.168.1.10:8080`; ` https://NAS.example.com/mj/ ` → `https://nas.example.com/mj`; rejected: `ftp://x`, `192.168.1.10:8080`, `/relative`, `http://x/?a=1`, `http://x/#top`, `http://user:pw@x`, `http://`, `""`.
  - A body with no field returns the current settings without a write. Otherwise, in one transaction (`BEGIN IMMEDIATE`, A-6): read the row, merge, `UpdateSettings` with `updated_at = clock.Now().UnixMilli()`. Leave the comment `// 013: recompute tasks.deadline_at here when time_zone changes.` inside the transaction.
  - After the commit, when `publicUrl` was given and the stored value changed: `s.csrf.SetPublicURL(newValue)` (`""` for `null`); log an error from it at error level (it cannot fail for a normalized URL).
  - 200: `Settings` after the change. 401 `unauthorized` (007 middleware), 500 `internal`.
- `(*Server).ownerLocation(ctx) (*time.Location, error)`: `GetSettings`, then `tz.LoadOwnerLocation(row.TimeZone.String)` (empty string while NULL → UTC). Later tasks (013, 018, 019, 023) use it.

`internal/tz` (pure Go, no DB; never `time.Local`, never `time.Now()`, A-9):

- `LoadOwnerLocation(name string) (*time.Location, error)`: `""` → `time.UTC`; `"Local"` → error; else `time.LoadLocation(name)`.
- `LocalToday(loc *time.Location, now time.Time) string` → `now.In(loc).Format("2006-01-02")`.
- `DeadlineAt(date, timeOfDay string, loc *time.Location) (time.Time, error)`: `date` must parse with `time.Parse("2006-01-02", date)`; `timeOfDay` is `""` (date-only) or must match `^([01]\d|2[0-3]):[0-5]\d$`. Date-only → wall clock 00:00 of `date + 1 day`; timed → wall clock `date timeOfDay`. Resolve the wall clock with:

```go
t := time.Date(y, m, d, hh, mm, 0, 0, loc) // DST gap: Go moves the time forward by the gap (A-9)
if start, _ := t.ZoneBounds(); !start.IsZero() {
	_, off := t.Zone()
	_, offBefore := start.Add(-time.Second).Zone()
	if back := time.Duration(offBefore-off) * time.Second; back > 0 && t.Sub(start) < back {
		t = t.Add(-back) // DST overlap: the earlier moment (A-9, P-7)
	}
}
```

- `IsoWeek(date string) (string, error)` → `fmt.Sprintf("%04d-W%02d", isoYear, isoWeek)` of the local date.
- `WeekDates(week string) ([7]string, error)`: `week` must match `^(\d{4})-W(\d{2})$` with week 1 … the number of ISO weeks of that year (the week of 28 Dec); Monday of week 1 = the Monday of the week that holds 4 Jan; returns Monday … Sunday as `YYYY-MM-DD` (date arithmetic in UTC).

### Database

No migration. Add to the settings query file:

```sql
-- name: UpdateSettings :exec
UPDATE settings
SET time_zone = ?, public_url = ?, notifications_enabled = ?, digest_time = ?,
    reminder_lead_minutes = ?, quiet_enabled = ?, quiet_from = ?, quiet_to = ?, updated_at = ?
WHERE id = 1;
```

### UI

Route `/settings` (P-19), inside `RequireSession` and the AppShell. Frames (brief §13): `80-settings` (only «Общие», «Безопасность», «О программе» exist after this task) and `93-tz-hint`.

Strings (add to `web/src/i18n/ru.ts`; reuse existing keys with the same text):

| Key | String | Source |
|---|---|---|
| `settings.general` | «Общие» | brief §12.2 |
| `settings.timeZone` | «Часовой пояс» | P-18 |
| `settings.publicUrl` | «Адрес приложения» | P-18 |
| `settings.publicUrlHelp` | «Этот адрес открывается из Telegram. Телефон должен иметь доступ к нему (LAN или VPN).» | P-18 |
| `settings.security` | «Безопасность» | P-18 |
| `settings.logoutAll` | «Выйти на всех устройствах» | P-17, P-18 |
| `settings.about` | «О программе» | P-18 |
| `settings.version` | «Версия {version}» | brief §12.2 («Версия»), §10.5 |
| `settings.timeZoneHint` | «Время показано в поясе {tz}» | P-7 |

`SettingsPage` (brief §10.5): content `maw={640}` (`theme.other.settingsMaxWidth`), padding 24 (16 below 48em); sections in a `Stack` 32 px apart; each section = `Title order={2}` (16/24 600) + 12 px + its controls; inputs `maw={400}`, label above. Order: `GeneralSection`, then «Безопасность», then «О программе» (024/025/027 insert theirs after «Общие»). The page renders nothing until `useGetSettings()` has data.

- «Общие» (`GeneralSection`, props `settings: Settings`):
  - `Select` label «Часовой пояс», `searchable`, `allowDeselect={false}`, `data` = sorted unique `Intl.supportedValuesOf('timeZone')` plus the current value when missing; value = `settings.timeZone`. A new value → `save({ timeZone })`. A failed time-zone save → `notifications.show({ color: 'red', message: errorMessage(error) })`; the Select keeps showing `settings.timeZone` (the stored value).
  - `TextInput` label «Адрес приложения», `description` = help text; local text state from `settings.publicUrl ?? ''`, not replaced by a refetch while the field has focus. On blur and Enter: `trimmed === (settings.publicUrl ?? '')` → nothing; `trimmed === ''` → restore the saved value, no request (**decision**: the UI does not clear the URL; the bootstrap below would refill it); else `save({ publicUrl: trimmed })`; success → show the server's normalized value; 400 with `errors.publicUrl` → field error `fieldErrorMessage(code)`; other errors → `notifications.show({ color: 'red', message: errorMessage(error) })`. Esc restores the saved value.
- «Безопасность»: `Button` variant default, `leftSection` Lucide `LogOut` 16, «Выйти на всех устройствах» → `useLogoutAll`; success or a 401 → `afterLogout(queryClient, navigate)`; other errors → notification. No confirm dialog (brief has none).
- «О программе»: `Text` 13/20 dimmed `t('settings.version', { version })` from `useGetMeta()`; nothing while loading.

`useSaveSettings()` wraps `useUpdateSettings`: on success `queryClient.setQueryData(getGetSettingsQueryKey(), data)` and `invalidateQueries({ queryKey: getGetAgendaQueryKey() })` (A-14.3: settings change → settings, `agenda`); returns `{ save(patch: SettingsPatch): Promise<Settings>, pending }`.

`ownerTimeZone.tsx`:

- `browserTimeZone(): string` → `Intl.DateTimeFormat().resolvedOptions().timeZone`.
- `OwnerTimeZoneProvider({ children })`: `useGetSettings()`; pending → render nothing; data → context value `data.timeZone ?? 'UTC'`; error → children with `'UTC'`. `useOwnerTimeZone(): string` reads the context (default `'UTC'`). `RequireSession` renders `<OwnerTimeZoneProvider><Outlet /></OwnerTimeZoneProvider>` for a valid session.
- First-login bootstrap inside the provider (P-7, P-18), once per mount (`useRef` flag): when settings arrive with `timeZone === null` or `publicUrl === null`, call `save` once with only the missing fields: `timeZone: browserTimeZone()`, `publicUrl: window.location.origin`. Errors are ignored (the next page load tries again).

`TimeZoneHint` (brief §6.1, P-7): in the sidebar bottom block above «Настройки» (desktop navbar and mobile drawer): shown only when the Owner zone is set and differs from `browserTimeZone()`; Lucide `Info` 14 + `t('settings.timeZoneHint', { tz })`, 11/16 dimmed, wraps; uses `useOwnerTimeZone()` and `useGetSettings()` (to know the zone is set).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–6 | AC-1, AC-2, AC-3, AC-4, AC-5, AC-6 | 6 (`tz.go`, `tz_test.go`, settings query file, `settings.go`, `settings_test.go`, `stubs.go`) |
| B — Owner time zone (web) | 7–12 | AC-10 | 8 (`ru.ts`, `useSaveSettings.ts`, `ownerTimeZone.tsx`, `RequireSession.tsx`, `msw/handlers.ts`, `TimeZoneHint.tsx`, `Sidebar.tsx`, `ownerTimeZone.test.tsx`) |
| C — Settings page (web) | 13–17 | AC-7, AC-8, AC-9, AC-11 | 6 (`ru.ts`, `msw/handlers.ts`, `GeneralSection.tsx`, `SettingsPage.tsx`, `router.tsx`, `SettingsPage.test.tsx`) |

- After A: `getSettings` and `updateSettings` work (validation, merge, trusted-origin refresh); `internal/tz` is tested. `go tool task verify` is green.
- After B: every screen inside the guard can read the Owner time zone; the first login stores the browser zone and the app address; the sidebar shows the time-zone hint. `go tool task verify` is green.
- After C: `/settings` shows «Общие», «Безопасность», «О программе». `go tool task verify` is green.

## Steps

Part A — backend

1. Create `internal/tz/tz.go` as in Contracts → API.
2. Create `internal/tz/tz_test.go` with the tests of AC-1 and AC-2; run Verify line 1.
3. Add `UpdateSettings` to the settings query file; run `go tool task gen`.
4. Delete `GetSettings` and `UpdateSettings` from `internal/httpapi/stubs.go`.
5. Create `internal/httpapi/settings.go` (`GetSettings`, `UpdateSettings`, `toAPISettings(store row) apigen.Settings`, `normalizePublicURL`, `ownerLocation`).
6. Create `internal/httpapi/settings_test.go` with the tests of AC-3 to AC-6; run Verify lines 2 and 7, then `go tool task verify`. Commit Part A.

Part B — Owner time zone (web)

7. Add `settings.timeZoneHint` to `web/src/i18n/ru.ts`.
8. Create `web/src/features/settings/useSaveSettings.ts`.
9. Create `web/src/features/settings/ownerTimeZone.tsx`; in `web/src/features/auth/RequireSession.tsx` wrap `<Outlet />` in `OwnerTimeZoneProvider`.
10. In `web/src/test/msw/handlers.ts`, add to `defaultHandlers` a handler `http.get('/api/v1/settings', () => HttpResponse.json(<settings>))` with the fresh-Instance `Settings` JSON of Contracts → API, but `timeZone: 'UTC'` and `publicUrl: 'http://localhost:3000'` (the Vitest jsdom origin): the bootstrap then sends no PATCH, and the hint stays hidden because tests run with `TZ=UTC`. Run Verify lines 3 and 4 (003's shell tests and 008's guard tests now render through the provider).
11. Create `web/src/features/settings/TimeZoneHint.tsx`; render it in `web/src/components/AppShell/Sidebar.tsx`, bottom block above «Настройки».
12. Create `web/src/features/settings/ownerTimeZone.test.tsx` with the tests of AC-10 (handlers for `getSettings` and `updateSettings` through `server.use`; browser zone via `vi.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions')`); run Verify lines 3–5, then `go tool task verify`. Commit Part B.

Part C — Settings page (web)

13. Add the other strings of Contracts → UI to `web/src/i18n/ru.ts`.
14. In `web/src/test/msw/handlers.ts`, add to `defaultHandlers` `http.get('/api/v1/meta', () => HttpResponse.json({ version: 'test', serverTime: 1791964800000 }))` (003's shell test opens `/settings`, which now calls `getMeta`).
15. Create `web/src/features/settings/GeneralSection.tsx` and `web/src/features/settings/SettingsPage.tsx`; in `web/src/router.tsx` point `/settings` to `SettingsPage`.
16. Create `web/src/features/settings/SettingsPage.test.tsx` with the tests of AC-7 to AC-9 (`renderRoute('/settings')`; `server.use` handlers for `getSettings`, `updateSettings`, `getMeta`, `logoutAll`).
17. Run Verify lines 3, 4 and 6, then `go tool task verify`; with `go tool task dev` and hand-entered settings (D15: no `microjira seed` before 028), take the screenshots of AC-11; write the Report. Commit Part C.

## Acceptance criteria

- AC-1: `DeadlineAt` (Europe/Berlin unless noted): `2026-03-29 02:30` (gap) → `2026-03-29T01:30:00Z`; `2026-10-25 02:30` (overlap) → `2026-10-25T00:30:00Z`; `2026-10-25 02:00` → `00:00:00Z`; `2026-10-25 03:00` → `02:00:00Z`; `2026-03-28` date-only → `2026-03-28T23:00:00Z`; Europe/Moscow `2026-10-14 18:00` → `15:00:00Z`, `2026-10-14` date-only → `2026-10-14T21:00:00Z`; `2026-02-30`, `24:00`, `9:00` → errors. Proof: `internal/tz/tz_test.go` `TestDeadlineAt`.
- AC-2: `LoadOwnerLocation("")` → UTC, `"Local"` and `"Mars/Olympus"` → errors; `LocalToday(Moscow, 2026-10-14T21:30:00Z)` → `2026-10-15`; `WeekDates("2026-W42")` → `2026-10-12` … `2026-10-18`, `"2026-W01"` → `2025-12-29` … `2026-01-04`, `"2026-W53"` → `2026-12-28` … `2027-01-03`, `"2025-W53"` and `"2026-W00"` → errors; `IsoWeek("2027-01-03")` → `2026-W53`, `IsoWeek("2025-12-29")` → `2026-W01`. Proof: `TestLoadOwnerLocation`, `TestLocalToday`, `TestWeekDates`, `TestIsoWeek`.
- AC-3: a fresh Instance answers the default `Settings` JSON of Contracts → API; a PATCH of the six notification fields changes only them, `updated_at` = fake-clock ms; `{}` changes nothing and keeps `updated_at`. Proof: `internal/httpapi/settings_test.go` `TestGetSettings`, `TestUpdateSettings/merge`, `TestUpdateSettings/empty_body`.
- AC-4: `timeZone` `"Mars/Olympus"`, `"Local"` and `null` → 400 `errors.timeZone = invalid_format`; `{"timeZone":"Nope/Zone","publicUrl":"ftp://x"}` → both fields in one answer; nothing is stored. Proof: `TestUpdateSettings/invalid_time_zone`, `TestUpdateSettings/several_errors`.
- AC-5: `publicUrl` normalization and rejection follow every example of Contracts → API; `null` clears it. Proof: `TestUpdateSettings/public_url_normalized`, `TestUpdateSettings/public_url_rejected`.
- AC-6: after `PATCH {"publicUrl":"http://nas.local:8080"}` a logged-in POST to `/api/v1/auth/logout` with `Origin: http://nas.local:8080` passes CSRF (204); after `PATCH {"publicUrl":null}` the same POST from a new client gets 403. Proof: `TestUpdateSettingsRefreshesTrustedOrigin`.
- AC-7: the page shows «Общие» with «Часовой пояс» = «Europe/Moscow», «Адрес приложения» = `http://192.168.1.10:8080` and the help text, «Безопасность» with «Выйти на всех устройствах», «О программе» with «Версия 1.2.3». Proof: `web/src/features/settings/SettingsPage.test.tsx` "shows general, security and about".
- AC-8: choosing «Asia/Tokyo» sends `{"timeZone":"Asia/Tokyo"}`; ` http://nas.local:8080/ ` + blur sends `{"publicUrl":"http://nas.local:8080/"}` and then shows `http://nas.local:8080`; a 400 with `errors.publicUrl = invalid_format` shows «Неверный формат»; an emptied field restores the saved value without a request. Proof: `SettingsPage.test.tsx` "saves the time zone", "saves the address on blur", "shows the address error", "empty address restores".
- AC-9: «Выйти на всех устройствах» posts `logoutAll` and lands on `/login`. Proof: `SettingsPage.test.tsx` "logs out everywhere".
- AC-10: the provider exposes the Owner zone; with `{timeZone:null, publicUrl:null}` exactly one PATCH `{"timeZone":"Europe/Berlin","publicUrl":"<location.origin>"}` is sent (browser zone mocked to Europe/Berlin); with only `publicUrl` null the PATCH holds only `publicUrl`; with both set no PATCH; the hint «Время показано в поясе Europe/Moscow» shows when the browser zone is Europe/Berlin and is absent when it is Europe/Moscow. Proof: `web/src/features/settings/ownerTimeZone.test.tsx` "provides the owner zone", "bootstraps missing settings once", "patches only missing fields", "no bootstrap when set", "hint only when zones differ".
- AC-11 (visual): the Report contains screenshots of `/settings` matching the «Общие», «Безопасность» and «О программе» parts of frame `80-settings` (desktop light, desktop dark, mobile light, mobile dark) and the sidebar hint of frame `93-tz-hint` (browser zone Europe/Berlin, Owner zone Europe/Moscow; the Agenda content arrives with 023).

## Verify

```
go tool task test:go:one PKG=./internal/tz RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN=Settings
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task test:web:one FILE=src/features/auth/RequireSession.test.tsx
go tool task test:web:one FILE=src/features/settings/ownerTimeZone.test.tsx
go tool task test:web:one FILE=src/features/settings/SettingsPage.test.tsx
go tool task gen:check
go tool task verify
```

Part A: lines 1, 2, 7, 8. Part B: lines 3, 4, 5, 8. Part C: lines 3, 4, 6, 8.

## Definition of Done

Global DoD in AGENTS.md, plus:

- `getSettings` and `updateSettings` no longer return 501.
- No `time.Now()` and no `time.Local` in the new Go code (A-9).
- Every string of this task comes from `ru.ts`.
- 003's `AppLayout.test.tsx` and 008's `RequireSession.test.tsx` still pass behind the provider.

## Notes for the worker

- The task is about 18 hand-written files and 1 100 lines, so it runs in the three Parts above, one commit each, without asking (D1).
- `OwnerTimeZoneProvider` renders nothing while `getSettings` is pending: every route test needs the default `getSettings` handler of Step 10, or it renders an empty page.
- Go `time.Date` resolves a DST gap forward, but for an overlap it may return the later moment (it does for Europe/Berlin 2026-10-25 02:30); the `ZoneBounds` block makes it the earlier one. EU transitions in 2026: 29 March and 25 October at 01:00 UTC.
- `time.Parse("15:04", "9:00")` succeeds (hours accept one digit): check `timeOfDay` with the regexp first. `time.Parse("2006-01-02", …)` already rejects `2026-02-30` and one-digit months.
- `time.LoadLocation("Local")` returns `time.Local`, which A-9 forbids; reject it explicitly. The binary embeds tzdata (`-tags timetzdata`); tests run on the host database.
- 2026 has 53 ISO weeks (1 January 2026 is a Thursday); 2025 has 52.
- `Intl.supportedValuesOf('timeZone')` may omit aliases such as `Europe/Kiev` and may omit `UTC`; always add the current value to `data`.
- The bootstrap uses `window.location.origin`; under `go tool task dev` that is the Vite origin (`http://localhost:5173`). That is expected in development.
- `SettingsPatch.publicUrl` is `nullable.Nullable[string]` in Go: `IsSpecified()`, `IsNull()`, `Get()`. `ReminderLead` constants are `apigen.ReminderLeadOff` … `apigen.ReminderLeadDay1`.
- The transaction in `updateSettings` must stay even though it holds one statement now: 013 adds the `deadline_at` recompute to it (data-model.md: same transaction).
- Do not build the Telegram, notifications or backups sections, and do not touch Task dates here (024, 025, 027, 013).

## Report

Three commits on `task/009-settings-general`, one per Part: `6acd936` (A), `6f16037` (B) and the Part C commit
below. Parts A and B were implemented by an earlier run that ended inside Part C; that run handed its unfinished
work over in `6ba0823`, which Part C folded in with `git reset --soft` (the branch is not shared). Part C was
completed and verified here.

### What changed

Hand-written in Part C: 6 files, all from the Files table, 475 added lines; no generated file was touched
(`gen:check` clean). Parts A and B add their own 6 + 8 files.

- `web/src/i18n/ru.ts`: the eight P-18 strings of Part C (`settings.general`, `timeZone`, `publicUrl`,
  `publicUrlHelp`, `security`, `logoutAll`, `about`, `version`); `settings.timeZoneHint` came with Part B.
- `web/src/features/settings/GeneralSection.tsx`: «Общие» — the `Select` of `Intl.supportedValuesOf('timeZone')`
  plus the stored value, `searchable`, `allowDeselect={false}`, saved on change; the «Адрес приложения»
  `TextInput` with local text state, saved on blur and Enter, `Esc` restoring.
- `web/src/features/settings/SettingsPage.tsx`: the page of brief §10.5 — `maw={640}`
  (`theme.other.settingsMaxWidth`), padding 24 (16 below 48em), a 32 px `Stack` of sections, each `Title
  order={2}` + 12 px + controls. Sections: `GeneralSection`, «Безопасность» (`useLogoutAll` → `afterLogout`),
  «О программе» (`useGetMeta`). Nothing renders before `useGetSettings()` has data; 024, 025 and 027 insert
  their sections after «Общие».
- `web/src/router.tsx`: `/settings` points at `SettingsPage` instead of 003's placeholder, `handle` unchanged.
- `web/src/test/msw/handlers.ts`: the default `GET /api/v1/meta` → `{ version: 'test', serverTime: … }`
  handler (003's shell test opens `/settings`, which now calls `getMeta`).
- `web/src/features/settings/SettingsPage.test.tsx`: the six tests of AC-7, AC-8 and AC-9.
- `docs/tasks/009-screens/*.png`: the five screenshots of AC-11.

### Decisions

Parts A and B (read back and confirmed while finishing C, nothing changed):

1. `UpdateSettings` runs both handler checks before answering, collects them in one `map[string]FieldCode` and
   returns a single 400 `validation_failed`, so `{"timeZone":"Nope/Zone","publicUrl":"ftp://x"}` carries both
   fields (AC-4). A patch without any field is answered from `GetSettings` with no write and no `updated_at`
   bump (`anySettingsField`).
2. `mergeSettings` reads the row inside the `BEGIN IMMEDIATE` transaction, captures the stored `public_url`
   *before* the merge, and compares it with the normalized value after the commit: only a real change calls
   `s.csrf.SetPublicURL`, and the call is logged at error level because a normalized URL cannot fail.
   The `013: recompute tasks.deadline_at here …` comment sits inside the transaction.
3. `normalizePublicURL` rejects `#` on the raw input before `url.Parse`, because a fragment survives parsing but
   never reaches a Telegram button (A-11).
4. `ownerTimeZone.tsx` reads `data.timeZone ?? 'UTC'` and renders `children` on error, so a failing
   `getSettings` degrades to UTC instead of a blank app; only the pending state renders `null`.
5. `TimeZoneHint` asks `useGetSettings()` for the *stored* value (a hint only makes sense when the zone is set)
   and `useOwnerTimeZone()` for the name it prints.

Part C:

6. The description of «Адрес приложения» is drawn *below* the input (`inputWrapperOrder`) because brief §10.5
   and frame `80-settings` put it there, while Mantine renders a `description` above the input by default.
7. The address field keeps a local `address` state and an `editing` ref: a background refetch of `getSettings`
   updates the field only while it is unfocused, so a refetch can never drop what the Owner is typing.
8. A save that fails leaves the caches untouched, so the `Select` keeps rendering `settings.timeZone` — the
   stored value — and the field shows either `fieldErrorMessage` (400 with `errors.publicUrl`) or a red
   notification (AC-8).
9. `SettingsPage.test.tsx` models the server with a small `applyPatch` (the A-7 merge plus the trailing-slash
   rule) instead of a stateful mock, so each test's expectations do not depend on MSW handler order.
10. The `Section` helper in `SettingsPage.tsx` is the only place that draws the h2 + 12 px rhythm; 024, 025 and
    027 can reuse it by importing it when they insert their sections (it is local for now, and the task does not
    ask for an export).

### Deviations from the task file

- Step 17 asks for `go tool task dev`; the screenshots were taken from this branch's production build
  (`go tool task build` → `bin/microjira.exe serve` on `127.0.0.1:8099`, a temp `MICROJIRA_DATA_DIR`), the way
  008 did it: one origin serves the SPA and the API, so there is no CORS in the capture loop and the binary
  under test is the shipped one. Settings were entered by hand over the API (D15: no `microjira seed` before
  028).
- The handover commit staged a temporary capture script (`web/screenshot-009.mjs`, marked "not committed" in its
  own header). It is not part of the Files table and 008 did not commit its equivalent, so it was removed from
  the index and from the tree instead of being committed; the capture method is the paragraph above.
- No frame spec from the `microjira-design-reader` agent is cited: a worker cannot start that agent (008 hit the
  same limit). The comparison below is against `docs/design/screens/*.png` and the `docs/design/README.md` frame
  table, the readable side of R14.

### Acceptance criteria

| AC | Proof |
|---|---|
| AC-1 | `internal/tz/tz_test.go` › `TestDeadlineAt` — the Berlin gap `2026-03-29 02:30` → `01:30Z`, the overlap `2026-10-25 02:30` → `00:30Z`, the overlap edges `02:00` → `00:00Z` and `03:00` → `02:00Z`, date-only `2026-03-28` → `23:00Z`, Moscow `18:00` → `15:00Z` and date-only → `21:00Z`, and `2026-02-30` / `24:00` / `9:00` errors |
| AC-2 | `TestLoadOwnerLocation` (`""` → UTC, `Local` and `Mars/Olympus` → errors), `TestLocalToday`, `TestWeekDates` (`2026-W42`, `2026-W01`, `2026-W53`, `2025-W53`, `2026-W00`), `TestIsoWeek` (`2027-01-03` → `2026-W53`, `2025-12-29` → `2026-W01`) |
| AC-3 | `internal/httpapi/settings_test.go` › `TestGetSettings`, `TestUpdateSettings/merge`, `TestUpdateSettings/empty_body` |
| AC-4 | `TestUpdateSettings/invalid_time_zone`, `TestUpdateSettings/several_errors` |
| AC-5 | `TestUpdateSettings/public_url_normalized`, `TestUpdateSettings/public_url_rejected` |
| AC-6 | `TestUpdateSettingsRefreshesTrustedOrigin` |
| AC-7 | `web/src/features/settings/SettingsPage.test.tsx` › "shows general, security and about" |
| AC-8 | `SettingsPage.test.tsx` › "saves the time zone", "saves the address on blur", "shows the address error", "empty address restores" |
| AC-9 | `SettingsPage.test.tsx` › "logs out everywhere" |
| AC-10 | `web/src/features/settings/ownerTimeZone.test.tsx` › "provides the owner zone", "bootstraps missing settings once", "patches only missing fields", "no bootstrap when set", "hint only when zones differ" |
| AC-11 | the five screenshots below |

### Screenshots (AC-11)

Capture log of the run: `setSettings` stored `Europe/Moscow` / `http://192.168.1.10:8080` and every settings
frame reported `hint 0`; the `93-tz-hint` frame reported `hint 1`.

| Frame | File | Compared with the frame |
|---|---|---|
| `80-settings` D/L | `docs/tasks/009-screens/80-settings.desktop.light.png` | header «Настройки»; «Общие» with the 400 px `Select` = `Europe/Moscow` and `http://192.168.1.10:8080` plus the help text under the input; «Безопасность» with the default button + `log-out` icon; «О программе» with the dimmed version line. The frame's «Telegram», «Уведомления» and «Резервные копии» sections are absent on purpose (024, 025, 027). The frame's version reads `1.0.0`; here it is the build stamp `6f16037-dirty` from `getMeta` |
| `80-settings` D/D | `docs/tasks/009-screens/80-settings.desktop.dark.png` | same as D/L on the dark tokens (`#242424` body, `#1f1f1f` sidebar, `#424242` borders) |
| `80-settings` M/L | `docs/tasks/009-screens/80-settings.mobile.light.png` | 390×844, burger header «Настройки», page padding 16, the controls across the width minus that padding, sections in the same order |
| `80-settings` M/D | `docs/tasks/009-screens/80-settings.mobile.dark.png` | same as M/L on the dark tokens |
| `93-tz-hint` D/L | `docs/tasks/009-screens/93-tz-hint.desktop.light.png` | browser zone `Europe/Berlin` against the stored `Europe/Moscow`: the dimmed 11/16 «Время показано в поясе Europe/Moscow» with the `info` icon sits in the sidebar's bottom block, directly above «Настройки», wrapping onto a second line (the Agenda rows arrive with 023; the frame's list is what `/` shows after 023) |

### Verification

`go tool task verify` on this tree before the commit, exit code 0:

```
task: [gen:check] … git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen  (clean)
task: [gen:check] … test -z "$(… git ls-files --others --exclude-standard -- …)"                     (clean)
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [lint:web] biome ci .                 → Checked 60 files. No fixes applied.
task: [lint:web] tsc -b                     (clean)
task: [lint:web] node scripts/check-cyrillic.mjs  (clean)
task: [test] go test ./...                  (cmd/microjira, app, auth, clock, config, db, httpapi, security, spa, tz: ok)
task: [test:web] vitest run                 → Test Files 15 passed (15), Tests 83 passed (83)
task: [build:web] vite build                → built in 347ms
task: [build] go build -tags embedspa,timetzdata …
```

Every Verify line of the task file was also run on its own: lines 1 and 2 (`internal/tz` ok, `internal/httpapi`
`-run Settings` ok), line 3 (`AppLayout.test.tsx` 6 passed), line 4 (`RequireSession.test.tsx` 4 passed), line 5
(`ownerTimeZone.test.tsx` 6 passed), line 6 (`SettingsPage.test.tsx` 6 passed).

### Follow-ups

- 013 must put the `deadline_at` recompute inside `mergeSettings`' transaction at the `// 013:` comment; the
  transaction is already there and `TestUpdateSettings` covers the merge.
- No test asserts what the `Select` shows after a failed time-zone save (it keeps the stored value because the
  caches are untouched); no acceptance criterion asks for it.
- `SettingsPage` has no test for its own pending state (`data === undefined` → nothing).
- 032 replaces the five screenshots with `task screenshots` output in `web/e2e/__screens__/` (git-ignored) for
  every frame of brief §13; the temporary capture script of this task is gone with this commit.

