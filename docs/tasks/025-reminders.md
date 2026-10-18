# 025 — Reminders and Digest

## Context

P-16.2–P-16.5 make the **Bot** send **Reminders** for timed **Deadlines** and a daily **Digest**. Earlier tasks provide the parts: 013 keeps `tasks.deadline_at` and `deadline_set_at` up to date (`internal/tz.DeadlineAt`, A-9) and implements `completeTask`; 009 stores the notification settings (`notifications_enabled`, `digest_time`, `reminder_lead_minutes`, `quiet_*`, `public_url`, `last_digest_date`) and validates them in `updateSettings`; 024 gives `internal/telegram.Service` (`Send` with HTML, previews off, URL-button fallback, 403 → `blocked` and the 1.1 s spacing of every send; `LinkedChat`; `SetSleep`), the Bot strings file `internal/telegram/texts.go` and the fake `telegramtest.FakeAPI`. This task adds the `reminder_log` table, the message rendering in `internal/telegram/render.go` (A-3 puts rendering in `internal/telegram`), the engine `internal/reminders` (planner, sender, Digest, Quiet hours, late and missed handling) with its own 30 s loop `Engine.Run` started by the app, and the Settings section «Уведомления». Task 027 starts its own backup loop and does not touch `internal/reminders`. Task 026 handles the presses of the «Готово» and «На завтра» buttons this task attaches (`callback_data` `v1:done:<id>`, `v1:postpone:<id>`).

## Goal

The Instance sends each Reminder and the daily Digest at most once, on time, by the A-10 rules, and the Owner edits the notification settings.

## Dependencies

- 024 and 013 are `done` (and through them 001, 002, 006, 009, 010, 011). Assumed facts:
  - `telegram.Service` methods `Send(ctx, OutMessage) (SendResult, error)` (waits for the 1.1 s spacing itself), `LinkedChat(ctx) (chatID, userID int64, ok bool, err error)`, `SetSleep(func(ctx, d) error)`; `telegram.NewService(telegram.Options{API, DB, Clock, Logger, Configured})`; types `OutMessage{Text; Silent; CallbackButtons; URLButtons}`, `Button{Text, Data}`; errors `ErrNotConfigured`, `ErrNotLinked`; constant `ButtonOpenAgenda`; `EscapeHTML`; sqlc `EnsureTelegramLink`, `SetTelegramPending`, `LinkTelegramChat` (`:execrows`) (024).
  - `tz.LoadOwnerLocation` (UTC while `time_zone` is NULL), `tz.LocalToday(loc *time.Location, now time.Time) string`, `tz.DeadlineAt(date, timeOfDay string, loc *time.Location) (time.Time, error)` (`timeOfDay` "" = date-only) (009); 013 keeps `deadline_at` and `deadline_set_at` current.
  - sqlc `GetSettings :one` (002/009); tables `projects` (with `name_key` = `strings.ToLower(strings.TrimSpace(name))`), `columns`, `tasks` (010, 011); 002's DB startup function (open, migrate, ensure the settings row).
  - Settings page `web/src/features/settings/SettingsPage.tsx` renders its sections only once `useGetSettings()` has data and passes `settings: Settings` to each (like `GeneralSection`); `useSaveSettings()` (`web/src/features/settings/useSaveSettings.ts`) returns `{ save(patch: SettingsPatch): Promise<Settings>, pending }` and updates the `settings` cache and invalidates `agenda` (009, A-14.3).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration `00008_reminder_log` (renumber if taken); queries `internal/db/queries/reminders.sql`.
- `internal/telegram/render.go`: message rendering (P-16.3, 4096 limit) as pure functions; new Bot strings in `internal/telegram/texts.go`; `telegram.Service.Sendable`.
- `internal/reminders`: planner, late/missed rules, Digest, Quiet hours, sender (retries, 429, re-check, stop when blocked); the send spacing stays in 024's `Send`.
- App wiring: `engine.Run(ctx)` with the serve context (30 s loop, first pass at start) in a goroutine on 007's `serve` `sync.WaitGroup` (`wg.Add(1)` / `defer wg.Done()`); the existing `wg.Wait()` before the DB closes covers it (D8).
- Settings section «Уведомления» (P-18, brief 10.5).

## Out of scope

- Handling button presses (`callback_query`), message edits — 026.
- Bot linking, the test message — 024.
- The daily backup and its own loop — 027.
- «Start by» Reminders, repeats, bot commands (P-16.2, P-1: not v1).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00008_reminder_log.sql` | create | table (verbatim DDL) |
| `internal/db/queries/reminders.sql` | create | sqlc queries below |
| `internal/reminders/engine.go` | create | `Engine`, `New`, `Run`, `Tick`, planning pass |
| `internal/reminders/deliver.go` | create | `deliver`: re-read, retries, 429, stop when blocked |
| `internal/reminders/plan.go` | create | moments, dedupe keys, late rules, `inQuietHours` |
| `internal/reminders/digest.go` | create | Digest selection and order |
| `internal/reminders/engine_test.go` | create | planner tests and the shared test env (fake clock + `FakeAPI`) |
| `internal/reminders/delivery_test.go` | create | delivery tests |
| `internal/reminders/digest_test.go` | create | Digest, DST, late and missed tests |
| `internal/telegram/render.go` | create | `ReminderItem`, message texts and buttons |
| `internal/telegram/render_test.go` | create | rendering tests |
| `internal/telegram/texts.go` | modify | Bot strings below |
| `internal/telegram/service.go` | modify | `Sendable(ctx) (bool, error)` |
| `internal/app/app.go` | modify | build the engine; start `engine.Run(ctx)` with `wg.Add(1)` / `defer wg.Done()` on 007's `serve` WaitGroup (its `wg.Wait()` before the DB closes covers it, D8) |
| `web/src/features/settings/NotificationsSection.tsx` | create | «Уведомления» |
| `web/src/features/settings/NotificationsSection.test.tsx` | create | UI tests (MSW) |
| `web/src/features/settings/SettingsPage.tsx` | modify | place the section after «Telegram» |
| `web/src/i18n/ru.ts` | modify | strings below |

Generated (do not edit): `internal/db/store/reminders.sql.go`, `internal/db/store/models.go`.

## Contracts

### API

No new operation. `getSettings` / `updateSettings` (009) carry `notificationsEnabled`, `digestTime`, `reminderLeadMinutes`, `quietEnabled`, `quietFrom`, `quietTo` (`api/openapi.yaml#/components/schemas/Settings`, `SettingsPatch`, `ReminderLead`).

### Engine rules (A-10, P-16.2–P-16.5)

`reminders.New(Options{DB *sql.DB; Clock clock.Clock; Telegram Sender; Logger *slog.Logger; StartedAt time.Time; Sleep func(ctx context.Context, d time.Duration) error})`; `Sender` = `Sendable(ctx) (bool, error)` + `Send(ctx, telegram.OutMessage) (telegram.SendResult, error)` (`*telegram.Service` satisfies it). `Sendable` is true when a token is set, the token is not rejected, `chat_id` is not NULL and `state <> 'blocked'`.

- `Run(ctx)` (the engine's own loop, A-6): on start `FailStaleSending` (rows left in `sending` by a crash become `failed`; never resent, at-most-once), then `Tick` at once and every 30 s (`time.NewTicker`); errors are logged, never fatal; returns when `ctx` ends. No shared scheduler type: 027 runs its own loop.
- `Tick(ctx)`, with `now = Clock.Now()` and `loc` = Owner time zone; all sends of one pass run in this goroutine, in this order: missed message, Reminders by moment then Task id, Digest.
  1. Settings `notifications_enabled = 0` or `Sendable` false → return; nothing is written.
  2. Candidates (`ListReminderCandidates`): `deadline_time IS NOT NULL`, not Completed, not Archived, not Muted, `deadline_at <= now + lead`. Moments: `before` = `deadline_at − lead·60000` when lead > 0, key `before:<taskId>:<deadline_at>:<lead>`; `due` = `deadline_at`, key `due:<taskId>:<deadline_at>`.
  3. A moment is considered when `moment <= now`, `moment > deadline_set_at` (P-16.2 rule; NULL `deadline_set_at` never skips) and no row has its key.
  4. When both moments of one Task are considered in one pass, `due` is handled (sent, or late per rule 5) and `before` gets a `skipped` row; such a `before` never joins the missed list.
  5. `now − moment <= 15 min` → send. Older (late) → `skipped` row; if also `moment < StartedAt` (it fell into downtime) it joins the missed list.
  6. Missed list not empty and no row `missed:<StartedAt ms>` → one message (rows: `task_id` NULL, `kind` `missed`, `fire_at = now`). At most one per process start.
  7. Digest: local `HH:mm` of `now` ≥ `digest_time` and `last_digest_date` ≠ today → select (below); empty → only `SetLastDigestDate(today)`; else key `digest:<today>` (`fire_at` = `tz.DeadlineAt(today, digest_time, loc).UnixMilli()`), send, then `SetLastDigestDate(today)` whatever the result. Earlier dates are never sent.
- Delivery of one message (`deliver`): `InsertReminderLog` with `status 'sending'`, `attempts 0` first. Then up to 5 tries. Immediately before every try (the first one and after each retry sleep) Reminder kinds re-read the Task (`GetReminderTask`): deleted, Completed, Archived, Muted, or `deadline_at` ≠ the key's → `skipped` (attempts so far), no send. `Silent` = `quiet_enabled = 1` and `inQuietHours(local HH:mm of Clock.Now(), quiet_from, quiet_to)`, computed per try. Send with `telegram.Service.Send`, which waits for the 1.1 s spacing itself (024); the engine adds no spacing. Success → `MarkReminderSent` (`sent`, `message_id`, attempts). Errors:
  - `*bot.TooManyRequestsError` → `Sleep(RetryAfter s)`, retry;
  - `bot.ErrorForbidden`, `bot.ErrorUnauthorized`, `telegram.ErrNotLinked`, `telegram.ErrNotConfigured` → this row `failed` and the pass ends (P-16.5: sending stops while the Bot is blocked); jobs of this pass not started yet get no row, and the next pass plans them again (its gates stop them while blocked);
  - `bot.ErrorBadRequest`, `bot.ErrorNotFound` → `failed` at once; the pass continues;
  - other errors → retry after `Sleep` 2, 4, 8, 16 s.
  Every try counts in `attempts`; the 5th failed try → `failed`.
- `inQuietHours(t, from, to string) bool` on `HH:mm` strings: `from < to` → `from <= t < to`; `from > to` (crosses midnight) → `t >= from || t < to`; `from == to` → false.
- Digest selection (`ListDigestTasks`): Tasks with a Deadline, not Completed, not Archived (Muted included, P-16.2). Sections: «Просрочено» = `deadline_at <= now`, oldest `deadline_at` first; «Сегодня» = not Overdue and `deadline_date` = today, timed by time, then date-only; «Завтра» = `deadline_date` = today + 1 day, timed by time, then date-only. Ties (P-8, the keys of 023 `getAgenda`): `project_name_key` (`p.name_key`) ascending, then `strings.ToLower(title)` ascending, then Task id ascending; sort with `sort.SliceStable`. Empty sections are left out.

### Messages (P-16.3, A-11) — `internal/telegram/render.go`

Pure functions (no DB, no clock) over `type ReminderItem struct { TaskID int64; Title, ProjectName, ColumnName, DeadlineDate, DeadlineTime string; HasFinalColumn bool }` (`DeadlineTime` "" = date-only), which `internal/reminders` fills: `RenderBefore(it ReminderItem, leadMinutes int64, today, publicURL string) OutMessage`, `RenderDue(it ReminderItem, today, publicURL string) OutMessage`, `RenderDigest(overdue, dueToday, dueTomorrow []ReminderItem, today, publicURL string) OutMessage`, `RenderMissed(items []ReminderItem, today string) OutMessage`, unexported `formatDeadline(date, timeOrEmpty, today string) string` and `utf16Len(s string) int`. `publicURL` "" = no URL buttons.

Titles: cut to 200 runes, then `EscapeHTML`; Project and Column names escaped. `{deadline}` = date word or `D MMM` + `, HH:mm` when timed: today «сегодня», tomorrow «завтра», yesterday «вчера», else day + month abbreviation («20 окт.»; months «янв.», «февр.», «мар.», «апр.», «мая», «июня», «июля», «авг.», «сент.», «окт.», «нояб.», «дек.») plus « 2027» when the year differs from today's (match 004 `formatDeadline`; on a difference follow 004 and record it). `{lead}` = «15 мин», «1 ч», «3 ч», «1 день» for 15, 60, 180, 1440.

| Kind | Text (lines joined with `\n`) | Buttons, one row |
|---|---|---|
| before | `⏰ Через {lead} срок: <b>{title}</b>` / `{project} · {column}` / `Срок: {deadline}` | callback «Готово» `v1:done:<id>` (only when the Project has a Final column now); URL «Открыть» → `<public URL>/tasks/<id>` |
| due | `⚠️ Срок наступил: <b>{title}</b>` / `{project} · {column}` | «Готово» (same rule); callback «На завтра» `v1:postpone:<id>`; URL «Открыть» |
| digest | per section: `<b>{section}</b>`, then one line per Task `• {title} · {project}` + ` · {deadline}` (Overdue: full `{deadline}`; Today and Tomorrow: ` · HH:mm` only when timed); sections separated by an empty line; after 15 lines a section ends with `и ещё {n}` | URL `ButtonOpenAgenda` → `<public URL>/` |
| missed | `Пока сервер был недоступен, пропущены напоминания:`, then lines `• {title} · {project} · {deadline}` by moment, cut like the Digest | none |

- URL buttons only when `settings.public_url` is set (A-11); the 024 fallback resends with the link as text.
- Length: `utf16Len(text) <= 4096` (`len(utf16.Encode([]rune(text)))`, tags included). Digest and missed: start with 15 lines per section; while too long, lower the per-section limit by 1 for every section and re-render.

Strings for `internal/telegram/texts.go` (constants or format strings; every Bot string stays in this file):

| Text | Source |
|---|---|
| «⏰ Через {lead} срок: <b>{title}</b>», «Срок: {deadline}» | P-16.3 |
| «⚠️ Срок наступил: <b>{title}</b>» | P-16.3 |
| «Готово», «На завтра», «Открыть» | P-16.3, P-16.4 |
| «Просрочено», «Сегодня», «Завтра», «и ещё {n}» | P-16.2 |
| «Пока сервер был недоступен, пропущены напоминания:» | P-16.5 |
| «15 мин», «1 ч», «3 ч», «1 день» | P-16.2 (setting labels) |
| «сегодня», «завтра», «вчера», month abbreviations | P-7, P-16.3 example «Срок: сегодня, 18:00» |

### Database

`internal/db/migrations/00008_reminder_log.sql`:

```sql
-- +goose Up
CREATE TABLE reminder_log (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id      INTEGER,                 -- NULL for Digest and for the "missed" summary; no FK: rows outlive deleted Tasks
  kind         TEXT    NOT NULL CHECK (kind IN ('before','due','digest','missed')),
  dedupe_key   TEXT    NOT NULL UNIQUE, -- see below
  fire_at      INTEGER NOT NULL,        -- planned moment
  status       TEXT    NOT NULL CHECK (status IN ('sending','sent','skipped','failed')),
  attempts     INTEGER NOT NULL DEFAULT 0,
  message_id   INTEGER,                 -- Telegram message id, used to edit after a button press
  created_at   INTEGER NOT NULL,
  updated_at   INTEGER NOT NULL
);
```

`internal/db/queries/reminders.sql`:

| Name | Kind | Meaning |
|---|---|---|
| `ReminderKeyExists` | `:one` | `SELECT CAST(EXISTS(SELECT 1 FROM reminder_log WHERE dedupe_key = ?) AS INTEGER)` |
| `InsertReminderLog` | `:one` | insert `task_id, kind, dedupe_key, fire_at, status, attempts, created_at, updated_at`; `RETURNING id` |
| `MarkReminderSent` | `:exec` | `status = 'sent'`, `message_id`, `attempts`, `updated_at` by id |
| `MarkReminderStatus` | `:exec` | `status`, `attempts`, `updated_at` by id |
| `FailStaleSending` | `:exec` | `status = 'failed'`, `updated_at` where `status = 'sending'` |
| `ListReminderCandidates` | `:many` | `t.id, t.title, t.deadline_date, t.deadline_time, t.deadline_at, t.deadline_set_at, p.name AS project_name, c.name AS column_name, CAST(EXISTS(SELECT 1 FROM columns AS f WHERE f.project_id = t.project_id AND f.is_final = 1) AS INTEGER) AS has_final_column` from `tasks t JOIN projects p JOIN columns c` with the step-2 filter (`sqlc.arg(horizon)` = now + lead) |
| `GetReminderTask` | `:one` | same columns (with the same `CAST(EXISTS(…) AS INTEGER) AS has_final_column`) plus `completed_at`, `archived_at`, `muted` by `t.id` |
| `ListDigestTasks` | `:many` | same columns as candidates (with the same `CAST(EXISTS(…) AS INTEGER) AS has_final_column`) plus `p.name_key AS project_name_key`; `deadline_date IS NOT NULL`, `completed_at IS NULL`, `archived_at IS NULL`, `deadline_date <= sqlc.arg(tomorrow)` |
| `SetLastDigestDate` | `:exec` | `UPDATE settings SET last_digest_date = ?, updated_at = ? WHERE id = 1` |

### UI

Route `/settings`, section «Уведомления» after «Telegram» (P-18). Frame `80-settings` (switch on, «09:00», «1 ч», «Тихие часы» on, «с» 23:00 «до» 08:00). `NotificationsSection` takes `{ settings: Settings }` from `SettingsPage` (like `GeneralSection`) and saves with `useSaveSettings().save(patch)`. Brief 10.5:

- Title row: h2 «Уведомления» and, at its right end, `Switch` (aria-label «Уведомления») bound to `notificationsEnabled`.
- `TimeInput` (`@mantine/dates`) label «Время дайджеста», width 120.
- `Select` label «Напоминать до срока», width 200, data `[{value:'0',label:'Нет'},{value:'15',label:'15 мин'},{value:'60',label:'1 ч'},{value:'180',label:'3 ч'},{value:'1440',label:'1 день'}]` (labels from ru.ts), `allowDeselect={false}`, not clearable, not searchable; `onChange` ignores `null` and the current value.
- `Switch` label «Тихие часы»; under it one row: text «с», `TimeInput` (120, `aria-label` = «с»), text «до», `TimeInput` (120, `aria-label` = «до»), disabled while «Тихие часы» is off.
- Global switch off → every other control of the section disabled (brief decision).
- Saving: switches and the Select send `updateSettings` with that one field on change; a `TimeInput` sends on blur when its value matches `^([01]\d|2[0-3]):[0-5]\d$` and differs from the stored one; an invalid or empty value is restored to the stored one. While a request runs the control keeps the new value; an API error restores the stored value and shows `notifications.show({ color: 'red', message })` with the 006 message for the code (`web/src/api/errors.ts`). No loading state: `SettingsPage` renders the section only with data.

| Key | String | Source |
|---|---|---|
| `settings.notifications.title` | «Уведомления» | P-18 |
| `settings.notifications.digestTime` | «Время дайджеста» | P-16.2 |
| `settings.notifications.lead` | «Напоминать до срока» | P-16.2 |
| `settings.notifications.leadOff` / `lead15` / `lead60` / `lead180` / `lead1440` | «Нет» / «15 мин» / «1 ч» / «3 ч» / «1 день» | P-16.2 |
| `settings.notifications.quiet` | «Тихие часы» | P-16.2 |
| `settings.notifications.quietFrom` / `quietTo` | «с» / «до» | brief §12.2 |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — message rendering | 1–4 | AC-11, AC-12 | 3 |
| B — Reminder planner and app loop | 5–11 | AC-1, AC-2, AC-4, AC-5 | 8 |
| C — delivery rules | 12–14 | AC-3, AC-9, AC-10 | 3 |
| D — Digest and missed message | 15–18 | AC-6, AC-7, AC-8 | 3 |
| E — Settings «Уведомления» | 19–23 | AC-13, AC-14, AC-15 | 4 |

- After A: `internal/telegram/render.go` renders every message kind within 4096 UTF-16 units; nothing sends yet; verify is green.
- After B: `serve` runs the engine; `before` and `due` Reminders are planned, deduplicated, sent once (one try) and logged; late moments get `skipped` rows; verify is green.
- After C: delivery re-reads the Task before every try, retries, waits on 429 and stops the pass when the Bot is blocked; crash leftovers become `failed`; verify is green.
- After D: the daily Digest and the one missed message per start are sent; verify is green.
- After E: the Settings page edits the notification settings; verify is green; the Report is written.

## Steps

1. Add the Bot strings to `internal/telegram/texts.go`.
2. Create `internal/telegram/render.go`: `ReminderItem`, `RenderBefore`, `RenderDue`, `RenderDigest`, `RenderMissed`, `formatDeadline`, `utf16Len`.
3. Create `internal/telegram/render_test.go` (`TestRenderReminders`, `TestRenderDigestLimits`).
4. Run the Verify lines of Part A.
5. Create `internal/db/migrations/00008_reminder_log.sql` and `internal/db/queries/reminders.sql`; run `go tool task gen`.
6. Add `Sendable(ctx) (bool, error)` to `internal/telegram/service.go`.
7. Create `internal/reminders/plan.go`: `type moment struct{ Kind string; TaskID, At, DeadlineAt int64; Key string }`, `momentsFor(row, leadMinutes int64) []moment`, `inQuietHours`, `isLate(now, at int64) bool` (> 900000 ms).
8. Create `internal/reminders/engine.go` (`Options`, `Engine`, `New`, `Run`, `Tick` with rules 1–5) and `internal/reminders/deliver.go` with a first `deliver(ctx, job) error`: insert the `sending` row, one `Send`, then `sent` or `failed`.
9. Create `internal/reminders/engine_test.go` with the shared test env and `TestBeforeAndDue`, `TestDeadlineChangeAndPastDeadline`, `TestGlobalGates`, `TestQuietHours`:
   - Open the DB in `t.TempDir()` with 002's startup function (migrations + settings row); close it in `t.Cleanup`.
   - Fake clock; settings `time_zone` = `Europe/Moscow`, `public_url` = `http://192.168.1.10:8080`, and `last_digest_date` = the local date of the fake clock, set again whenever the clock passes local midnight, so no Digest is sent (only `TestDigest` and `TestDigestDST` clear it). Assert Reminder messages by their text prefix (⏰ / ⚠️).
   - Link helper: `EnsureTelegramLink(now)`, then `SetTelegramPending(sha256("test-code"), now + 900000, now)`, then `LinkTelegramChat` with that hash, chat 555, user 777 and `now`; require 1 affected row.
   - `telegram.NewService(telegram.Options{API: fake, DB: db, Clock: clk, Configured: true})` without `Run` (the token counts as not rejected, so `Sendable` is true once linked); `svc.SetSleep` and the engine `Sleep` both record each duration and advance the fake clock.
   - Insert Projects (with `name_key`), Columns and Tasks with SQL; `deadline_at` from `tz.DeadlineAt(...).UnixMilli()`.
10. In `internal/app/app.go`: after the Telegram service (024), build the engine with `StartedAt = clock.Now()` and the real `Sleep` (`select` on `ctx.Done()` and `time.After`); start `engine.Run(ctx)` with the serve context in a goroutine with `wg.Add(1)` / `defer wg.Done()` on 007's `serve` WaitGroup; the existing `wg.Wait()` before the DB closes covers it (D8, A-6). Add no second shutdown path.
11. Run the Verify lines of Part B.
12. In `internal/reminders/deliver.go` complete the delivery rules (re-read before every try, `Silent` per try, error classes, retries, 429 waits); `Tick` ends the pass when `deliver` reports a stop error.
13. Create `internal/reminders/delivery_test.go` (`TestSkippedTasks`, `TestDeliveryRetries`, `TestStaleSendingFailed`), reusing the env of `engine_test.go`.
14. Run the Verify lines of Part C.
15. Create `internal/reminders/digest.go`: `digestSections(rows []digestRow, now int64, today, tomorrow string) (overdue, dueToday, dueTomorrow []digestRow)` with the ties above (`digestRow` = the sqlc row of `ListDigestTasks`).
16. In `internal/reminders/engine.go` add rule 6 (missed message) and rule 7 (Digest) to `Tick`, in the pass order of the rules.
17. Create `internal/reminders/digest_test.go` (`TestDigest`, `TestDigestDST`, `TestLateAndMissed`).
18. Run the Verify lines of Part D.
19. Add the ru.ts strings.
20. Create `web/src/features/settings/NotificationsSection.tsx`; place it in `SettingsPage.tsx` after the «Telegram» section, passing `settings`.
21. Create `web/src/features/settings/NotificationsSection.test.tsx` (MSW handlers for `getSettings` and `updateSettings`; render through `web/src/test/render.tsx`).
22. Run the Verify lines of Part E.
23. Run `go tool task verify`; take the screenshot of AC-15 (settings entered by hand); write the Report.

## Acceptance criteria

Times: Owner zone Europe/Moscow (UTC+3), lead 60, Task «Починить кран на кухне» (Project «Дом», Column «В работе», Final column «Готово» exists), Deadline 2026-10-14 18:00 set at 2026-10-14T08:00:00Z, public URL `http://192.168.1.10:8080`, Linked chat 555; `last_digest_date` = the local date of the fake clock (no Digest) unless the criterion says otherwise.

- AC-1: at 14:00:10Z one `before` message: `⏰ Через 1 ч срок: <b>Починить кран на кухне</b>\nДом · В работе\nСрок: сегодня, 18:00`, buttons «Готово» `v1:done:<id>` and «Открыть» `http://192.168.1.10:8080/tasks/<id>`; at 15:00:10Z one `due` message with «Готово», «На завтра», «Открыть»; further ticks send nothing; both rows `sent` with `message_id`. Proof: `internal/reminders/engine_test.go` `TestBeforeAndDue`.
- AC-2: a new Deadline (19:00, `deadline_set_at` = now) re-arms both Reminders with new keys; a Deadline set in the past sends nothing and writes no row. Proof: `internal/reminders/engine_test.go` `TestDeadlineChangeAndPastDeadline`.
- AC-3: Completed, Archived and Muted Tasks and date-only Deadlines get no Reminder and no row; a Task completed during the retry wait of its own message (the first `SendMessage` fails with a network error and the test completes the Task inside the engine's injected `Sleep`) gets `skipped` with `attempts` 1 and exactly one `SendMessage` call. Proof: `internal/reminders/delivery_test.go` `TestSkippedTasks`.
- AC-4: notifications off, no Linked chat, or `blocked` → no send, no row. Proof: `internal/reminders/engine_test.go` `TestGlobalGates`.
- AC-5: quiet window 23:00–08:00 → `DisableNotification` true at 23:30 and 07:59, false at 08:00 and 22:59; `inQuietHours` false when from = to. Proof: `internal/reminders/engine_test.go` `TestQuietHours`.
- AC-6: Digest at 09:00 local sends one message with sections in P-8 order; a second tick the same day sends nothing; an empty day writes `last_digest_date` and sends nothing; a start at 12:00 with yesterday's `last_digest_date` sends today's Digest; Muted Tasks are listed; two Projects «дом» and «Дом » tie-break by Title, then Task id. Proof: `internal/reminders/digest_test.go` `TestDigest`.
- AC-7: in Europe/Berlin on 2026-03-29 (DST starts) the Digest fires at 07:00:00Z and Quiet hours use local time. Proof: `internal/reminders/digest_test.go` `TestDigestDST`.
- AC-8: with `reminder_lead_minutes` = 0, after downtime (`StartedAt` = now) moments 2 h and 20 min old give one missed message listing both, two `skipped` rows and one `missed` row; a moment 10 min old is sent normally; a late moment after `StartedAt` gets `skipped` without a message; a second pass sends no second missed message. Proof: `internal/reminders/digest_test.go` `TestLateAndMissed`.
- AC-9: two Reminders in one pass: the service sleep gets 1100 ms before the second `SendMessage` (024 spacing; the engine `Sleep` is not called); a 429 with `retry_after` 3 → engine `Sleep` 3 s, then `sent` with `attempts` 2; five network errors → engine sleeps 2, 4, 8, 16 s and `failed` with `attempts` 5; a 403 on the first of two messages → exactly one `SendMessage` call, that row `failed`, no row for the second, Telegram state `blocked`. Proof: `internal/reminders/delivery_test.go` `TestDeliveryRetries`.
- AC-10: rows in `sending` at start become `failed` and are not resent. Proof: `internal/reminders/delivery_test.go` `TestStaleSendingFailed`.
- AC-11: rendering escapes `<b>&</b>` in Titles and names, cuts a 250-rune Title to 200, shows «вчера, 15:00», «завтра», «20 окт.», «20 окт. 2027», omits «Готово» without a Final column and URL buttons without a public URL. Proof: `internal/telegram/render_test.go` `TestRenderReminders`.
- AC-12: a Digest with 20 Overdue Tasks lists 15 and «и ещё 5»; with 45 Tasks of 200-rune Titles the text is ≤ 4096 UTF-16 units and every section ends with «и ещё N». Proof: `internal/telegram/render_test.go` `TestRenderDigestLimits`.
- AC-13: the section shows the settings values; toggling the global switch sends `{notificationsEnabled:false}` and disables the other controls; choosing «3 ч» sends `{reminderLeadMinutes:180}`; clicking the selected «1 ч» again sends nothing. Proof: `web/src/features/settings/NotificationsSection.test.tsx` "saves each control".
- AC-14: «Время дайджеста» `08:30` on blur sends `{digestTime:'08:30'}`; an emptied field restores «09:00» and sends nothing; the quiet range (inputs found by aria-label «с» and «до») is disabled while «Тихие часы» is off; `23:30` in «с» on blur sends `{quietFrom:'23:30'}`. Proof: `NotificationsSection.test.tsx` "time inputs and quiet range".
- AC-15 (visual): the Report contains a screenshot of the «Уведомления» section, desktop light, with the frame values entered by hand, matching `80-settings`.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/telegram RUN='TestRenderReminders|TestRenderDigestLimits'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/reminders RUN='TestBeforeAndDue|TestDeadlineChangeAndPastDeadline|TestGlobalGates|TestQuietHours'
go tool task verify
```

Part C:

```
go tool task test:go:one PKG=./internal/reminders RUN='TestSkippedTasks|TestDeliveryRetries|TestStaleSendingFailed'
go tool task verify
```

Part D:

```
go tool task test:go:one PKG=./internal/reminders RUN='TestDigest|TestLateAndMissed'
go tool task verify
```

Part E:

```
go tool task test:web:one FILE=src/features/settings/NotificationsSection.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md below the goose annotation.
- Every Bot string is in `internal/telegram/texts.go`; every UI string in `ru.ts`.
- No code path sends a message without first inserting its `reminder_log` row.

## Notes for the worker

- Work the Parts in order, one commit each; do not ask before starting them.
- Spec gaps decided here (record under Decisions; the planner reported them): A-10 says every late moment goes into the missed message, but P-16.5 and its text («Пока сервер был недоступен…») cover downtime only, so late moments after `StartedAt` (notifications were off, Task was Muted, chat not linked) are skipped silently; the key `missed:<startup ms>` allows one missed message per start; when `before` and `due` are both pending only `due` is sent; Digest and missed line formats use only data, `•`, ` · ` and P-16 words.
- The 1.1 s spacing (P-16.5) lives in 024's `telegram.Service` and covers every send and edit; the engine never sleeps for spacing. Its `Sleep` is only for 429 and retry waits.
- `internal/reminders` imports `internal/telegram` (types, `Send`, `Render*`); `internal/telegram` never imports `internal/reminders`.
- sqlc 1.31.1 (SQLite): `EXISTS` needs the `CAST(… AS INTEGER)` to become `int64` (as in 013's `GetTaskView`); a bare `EXISTS` comes out as `interface{}`.
- `bot.TooManyRequestsError` is a pointer type: use `errors.As(err, &tooMany)`; sentinel errors are wrapped with `%w`: use `errors.Is`.
- Telegram counts at most 4096 characters after entity parsing; counting UTF-16 units of the HTML (tags included) is the safe upper bound.
- `deadline_at` already encodes the DST rules (013); never recompute moments from the date and time here. Never use `time.Local` or `time.Now()` (A-9).
- `ticker` + `Tick` in one goroutine is the "one sender goroutine" of A-10; a long pass delays the next tick, which is intended.
- Mantine 9.7.2 `TimeInput` is a native `type="time"` input that returns `HH:mm` strings; `Select` values are strings, convert to numbers for `reminderLeadMinutes`. `Select` defaults to `allowDeselect: true`: a click on the selected option calls `onChange(null)`, and `Number(null)` is 0, which would turn off every `before` Reminder; hence `allowDeselect={false}` and the `null` guard.
- Web tests render through `web/src/test/render.tsx`; do not wrap providers per test.
- Do not handle `callback_query`, edit messages, or add the backup job here (026, 027).

## Report

Five Parts, one commit each, plus the Report and the AC-15 screenshot in the Part E commit. The task
file was written through a lossy encoding in `b12ea68`: the file carries 185 U+FFFD replacement
characters, 58 of them in the spec above and 127 in the appended Report. The repair commit that
carries this text restores `docs/tasks/025-reminders.md` byte-for-byte from `883ac5f` and writes the
Report again. No code, test or screenshot of Parts A–E changes, and no commit is reset or amended.

### What changed, Part by Part

| Part | Commit | Content |
|---|---|---|
| A — message rendering | `fe11f2d` | `internal/telegram/texts.go` (Reminder, Digest and missed copy, the lead labels, the P-7 date words and months, the callback and URL formats), `internal/telegram/render.go` (`ReminderItem`, `RenderBefore`, `RenderDue`, `RenderDigest`, `RenderMissed`, `formatDeadline`, `utf16Len`) and `render_test.go` (AC-11, AC-12). |
| B — Reminder planner and app loop | `b920bfb` | The migration `00008_reminder_log` (DDL verbatim from `data-model.md`), `internal/db/queries/reminders.sql` and the generated sqlc store; `telegram.Service.Sendable`; `internal/reminders/plan.go`, `engine.go` and `deliver.go` (rules 1–5, the first one-try delivery, Quiet hours); `engine_test.go` (AC-1, AC-2, AC-4, AC-5); the engine in `internal/app/services.go` and its loop on the `serve` `WaitGroup` in `app.go`. |
| C — delivery rules | `b01c268` | The full `deliver` of A-10 (Task re-read before every try, 2/4/8/16 s retries, 429 `retry_after`, the stop on 403/401/not linked) and `delivery_test.go` (AC-3, AC-9, AC-10). |
| D — Digest and missed message | `883ac5f` | `internal/reminders/digest.go` (`digestSections`, `digestItems`, the P-8 order) and rules 6–7 of `Tick` (the one missed message per start, the Digest) in `engine.go`; `digest_test.go` (AC-6, AC-7, AC-8). |
| E — Settings «Уведомления» | `b12ea68` | `NotificationsSection.tsx`, its placement after «Telegram» in `SettingsPage.tsx`, the `ru.ts` strings and `NotificationsSection.test.tsx` (AC-13, AC-14); the status `review` and the screenshot of AC-15. |

19 hand-written files (13 created, 6 modified) and 2 generated files
(`internal/db/store/reminders.sql.go` created, `internal/db/store/models.go` gained `ReminderLog`).
`internal/app/services.go` is the one path beyond the Files table: `NewServices` is the single wiring
point (A-6, D8), so the engine is built there and `Serve` only starts its loop.

### Decisions

1. **The global switch sits next to the H2, not at the right edge.** The design spec of frame 80
   resolves the wording «at the right end» of brief §10.5 against `design.pen` (`MyQzB`:
   `fill_container`, gap 12, no spacer): the H2, 12 px, the switch. The component follows the frame;
   `NotificationsSection.test.tsx` pins the placement after «Telegram».
2. **The section is 592 px wide, not the frame's 640.** 009's `SettingsPage` wraps every section in
   `Box maw={settingsMaxWidth} p={...}` (640 / 24), which leaves 592 px inside with
   `box-sizing: border-box` (design spec, «Frame values vs task/brief» #2). 025 only inserts its
   section and does not change the page; the same 48 px affects «Общие» and «Telegram».
3. **The AC-6 «дом» / «Дом » pair cannot exist in the schema.** `projects.name_key` is
   `NOT NULL UNIQUE`, so two Projects whose names normalize to `дом` are rejected (the test fails on
   the constraint). `digestSections` still sorts by `project_name_key` first; the test proves that
   key with «Дом» / «Работа», then the Title tie and the Task id tie inside one Project. The
   implementation is exactly the P-8 order of the task file; only the AC's literal fixture is
   impossible.
4. **The Digest and the missed message check their dedupe key before the send.** Rule 7 names only
   `last_digest_date`, and rule 6 does name the missed key. A crash after the `sending` insert but
   before `SetLastDigestDate` or the send would leave a row whose UNIQUE key makes the next insert
   fail forever; the extra `ReminderKeyExists` turns that into the intended at-most-once behaviour.
   `last_digest_date` is still written whatever the delivery answer, as the task file says.
5. **A late moment after `StartedAt` is recorded as `skipped` and joins no message.** This is the spec
   gap the task file decided (P-16.5 covers downtime only): the planner compares the moment with
   `StartedAt` and only an older moment enters `plan.missed`.
6. **Skipped rows are written before the sends of the pass.** The order of a pass is the task file's
   (missed message, Reminders by moment then Task id, Digest); the `skipped` rows of rule 4 and
   rule 5 are written before the missed message. That way every considered moment has its row even
   if a later send stops the pass.
7. **`RenderDue` keeps the `today` parameter** although P-16.3 draws no Deadline line on a due
   message: the exported contract of the task file names it, and the renderer stays symmetric with
   `RenderBefore`.
8. **The callback data and the button URLs live in `texts.go` too.** They are A-11 protocol, not
   copy, but they leave the Bot with the same messages; 026 imports `telegram.CallbackDone` and
   `telegram.CallbackPostpone`.
9. **A pending state with a chat is `Sendable`.** The contract says true when the token is set, not
   rejected, `chat_id` is not NULL and `state <> 'blocked'`; a `StartLink` call leaves the old chat in
   place and sets `pending`, and 025 keeps sending until the Owner blocks or unlinks.
10. **`Sendable` reads the link row lazily** through `ensure`, like every other service method, so
    the first engine pass creates the row if nothing did (A-6).

### Deviations from the task file

- `internal/app/services.go` changed (Decision above); the task file's Files table listed only
  `app.go`, but 007/009 put the service construction in `services.go`.
- `internal/telegram/texts.go` holds more than the copy table: `MonthsShort`, the relative day words,
  the date format strings, the two callback formats and the Task URL format. The DoD rule «every Bot
  string is in this file» wins over the shorter list.
- `digest.go` also holds `digestItems`, the row-to-`ReminderItem` mapping; the task file named
  `digestSections` only.
- Parts B and D hold more lines than the generic 500-line budget of AGENTS.md (the engine and its
  tests). The task file itself assigns these files to these Parts, and each commit stays inside its
  Part's Files list; 024 had the same deviation.
- AC-6's literal «дом» / «Дом » fixture is replaced by the schema-valid tie-break scenario of
  Decision 3.

### Acceptance criteria — proof

| Criterion | Test | Independent oracle |
|---|---|---|
| AC-1 | `TestBeforeAndDue` | P-16.3 copy and A-11 buttons; the same copy in `TestRenderReminders` |
| AC-2 | `TestDeadlineChangeAndPastDeadline` | The `reminder_log` key formats of `data-model.md`; P-16.2 past-Deadline rule |
| AC-3 | `TestSkippedTasks` | P-16.2 Completed/Archived/Muted/date-only; A-10 re-read before every try |
| AC-4 | `TestGlobalGates` | P-16.2 global switch; P-16.5 blocked Bot; A-10 Linked chat |
| AC-5 | `TestQuietHours` | P-16.2 Quiet hours (23:00–08:00, crosses midnight) |
| AC-6 | `TestDigest` | P-16.2 sections and limits, P-8 order; `projects.name_key` of `data-model.md` |
| AC-7 | `TestDigestDST` | A-9 DST rules and the Owner time zone; P-16.2 09:00 local |
| AC-8 | `TestLateAndMissed` | P-16.5 15-minute grace and the downtime message |
| AC-9 | `TestDeliveryRetries` | A-10 retries; P-16.5 1.1 s spacing and blocked Bot (024's `Send`) |
| AC-10 | `TestStaleSendingFailed` | A-10 at-most-once after a crash |
| AC-11 | `TestRenderReminders` | P-16.3 copy and limits (200 runes, 4096), P-7 dates |
| AC-12 | `TestRenderDigestLimits` | P-16.2 section limit and «и ещё N» |
| AC-13 | `NotificationsSection.test.tsx` «saves each control» | The design spec of frame 80 and brief §10.5 |
| AC-14 | `NotificationsSection.test.tsx` «time inputs and quiet range» | The design spec of frame 80 and brief §10.5 |
| AC-15 | The screenshots below | Frame 80 D light |

A test written together with the code is regression proof, not the acceptance proof: the table names
the independent document behind every criterion, and the reviewer on a different model is the second
oracle.

The migration DDL is byte-identical to `docs/spec/data-model.md` below the goose annotation (checked
line by line: 12 lines, no difference), and the four `dedupe_key` formats are the `data-model.md`
ones. No code path sends without first inserting its `reminder_log` row: `deliver` is the only sender
of the engine and inserts before its first try.

### Screenshots (AC-15, visual)

| File | What it shows | Criterion |
|---|---|---|
| `docs/tasks/025-screens/80-settings-notifications.desktop.light.png` | The «Уведомления» section of `/settings`, desktop 1440×900, light, with the values entered through the controls: switch on, «09:00», «1 ч», Quiet hours on, «23:00»–«08:00» | AC-15 |
| `docs/tasks/025-screens/80-settings.desktop.light.png` | The same Instance, the whole `/settings` page, desktop light (context; frame 80 placement) | AC-15 |

The Instance was `go tool task build` and `bin/microjira.exe serve` on a fresh temp data dir with
`MICROJIRA_PASSWORD`; the values were typed in the section itself (a different value first, then the
frame value). A headless Chromium was launched with `viewport 1440×900`, `locale ru-RU` and
`colorScheme light`; no console error.

**Comparison with frame 80 D light** (computed styles read from the rendered DOM, since this model
route cannot view image content — the same method as 024):

| Value | Frame 80 D light | Rendered | Result |
|---|---|---|---|
| H2 | 16 px / 24 / 600 / `#212529` | `16px / 24px / 600 / rgb(33,37,41)` | ✓ |
| Title row | row, gap 12, align center | `flex`, `gap: 12px`, `align-items: center` | ✓ |
| Digest time | 120×36, radius 6, 12 px, `#ced4da` | `120×36`, `6px`, `12px`, `rgb(206,212,218)` | ✓ |
| Lead Select | 200×36, radius 6, 12 px | `200×36`, `6px`, `12px` | ✓ |
| Quiet row | row, gap 8, align center | `flex`, `gap: 8px`, `align-items: center` | ✓ |
| Quiet TimeInputs | 120×36 each | `120×36` each | ✓ |
| Switch track | 38×20, radius 10, `#228be6` | `38×20`, `1000px` (Mantine pill), `rgb(34,139,230)` | ✓ (stock Mantine radius) |
| Section width | 640 inner in the frame | 592 (Decision 2) | known page difference of 009 |
| Page | body `#ffffff`, text `#212529` | `rgb(255,255,255)`, `rgb(33,37,41)` | ✓ |
| Copy | «Уведомления», «Время дайджеста», «09:00», «Напоминать до срока», «1 ч», «Тихие часы», «с», «23:00», «до», «08:00» | All in place (the quiet TimeInputs are labelled by `aria-label` «с» / «до») | ✓ |

### Verification

| Command | Part | Result |
|---|---|---|
| `go tool task test:go:one PKG=./internal/telegram RUN='TestRenderReminders\|TestRenderDigestLimits'` | A | pass |
| `go tool task gen:check` | B | pass |
| `go tool task test:go:one PKG=./internal/reminders RUN='TestBeforeAndDue\|TestDeadlineChangeAndPastDeadline\|TestGlobalGates\|TestQuietHours'` | B | pass |
| `go tool task test:go:one PKG=./internal/reminders RUN='TestSkippedTasks\|TestDeliveryRetries\|TestStaleSendingFailed'` | C | pass |
| `go tool task test:go:one PKG=./internal/reminders RUN='TestDigest\|TestLateAndMissed'` | D | pass |
| `go tool task test:web:one FILE=src/features/settings/NotificationsSection.test.tsx` | E | pass |
| `go tool task verify` | gate | pass — `gen:check`, `lint` (golangci-lint, web lint, typecheck, `check:cyrillic`), `test` (Go `go test ./...`, web 276 tests in 46 files) and `build` (SPA bundle, Go binary) |

### Definition of Done

| DoD item | Evidence |
|---|---|
| `go tool task verify` passes | The table above |
| Every acceptance criterion is proven by an oracle independent of the implementation session | The AC table names P-n, A-n, `data-model.md`, brief §10.5 and frame 80 for every criterion; the reviewer on a different model is the second oracle |
| A visual criterion is proven by a screenshot named in the Report | `docs/tasks/025-screens/80-settings-notifications.desktop.light.png` (AC-15) |
| Generated code is regenerated, not hand-edited | `gen:check` green; `internal/db/store/reminders.sql.go` and `models.go` come from sqlc; `internal/apigen` and `web/src/api/gen` untouched (no API change) |
| UI text lives only in `web/src/i18n/ru.ts` | The component holds no copy; `npm run check:cyrillic` checks the web sources |
| Dependencies match architecture A-2 at the exact pinned version | No new dependency; `@mantine/dates` `TimeInput` and Mantine `Select` are already in the SPA |
| The Report is written and the status is `review` | This section; the `025` cell of `docs/tasks/README.md` is `review` (Part E commit) |
| The migration DDL is byte-identical to `docs/spec/data-model.md` below the goose annotation | Checked above |
| Every Bot string is in `internal/telegram/texts.go` | `TextBefore`, `TextDue`, `TextDeadlineLine`, the three buttons, the four section words, `TextMore`, `TextMissedHeader`, the lead labels and the P-7 date words and months |
| No code path sends a message without first inserting its `reminder_log` row | `deliver` inserts the `sending` row before its first try and is the engine's only sender |

### Follow-ups

- 026 handles `callback_query` and edits the message after a press; it uses the `v1:done:<id>` /
  `v1:postpone:<id>` data and the `message_id` this task stores.
- 027 adds the backup loop; it does not touch `internal/reminders`.
- 032 captures frame 80 through the Playwright screenshot suite; this Report keeps the manual capture
  for AC-15 only.
- The switch placement is the frame's, not the brief's «right end» (Decision 1); if the Owner wants
  it at the far right, the frame changes first.
- The Part E commit `b12ea68` keeps the corrupted task file in history; the repair is a new commit,
  not a rewrite.
