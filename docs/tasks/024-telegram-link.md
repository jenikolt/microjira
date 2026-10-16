# 024 — Telegram Bot and linking

## Context

P-16.1 connects the Instance's **Bot** to one private Telegram chat, the **Linked chat**. Earlier tasks provide the ground: 001 parses `MICROJIRA_TELEGRAM_TOKEN(_FILE)` and `MICROJIRA_TELEGRAM_API_URL` in `internal/config` and gives `clock.Clock` (`internal/clock`) and the app wiring with graceful shutdown (`internal/app`); 002 gives `internal/db` (migrations, sqlc in `internal/db/store`, query `GetSettings`); 006 left `getTelegramStatus`, `startTelegramLink`, `unlinkTelegram` and `sendTelegramTest` as 501 stubs, the typed app errors in `internal/httpapi/problem.go` and the `errors.<code>` messages in `web/src/api/errors.ts`; 009 built `/settings` (`web/src/features/settings/SettingsPage.tsx`) and `settings.public_url`. This task adds the `telegram_link` table, the package `internal/telegram` (Bot client, poller with A-11 backoff, linking, a send helper with the URL-button fallback, the 1.1 s spacing that every outgoing message and edit shares (P-16.5), a fake for tests), the four operations and the «Telegram» block of Settings. Later tasks build on it: 025 sends **Reminders** and the **Digest** through `Service.Send` and adds the «Уведомления» section; 026 handles button presses (`callback_query`).

## Goal

The Owner links a Telegram chat from Settings, sees every Bot state, sends a test message and unlinks.

## Dependencies

- 009 is `done` (and through it 001, 002, 006, 007, 008). Assumed facts:
  - `config.Config` has the bot token (empty = Bot disabled) and the Bot API URL (empty = official); here called `TelegramToken` and `TelegramAPIURL`.
  - `clock.Clock` with `Now() time.Time`; `clock.Fake` with `Set`/`Advance` (001).
  - sqlc query `GetSettings :one` returns the settings row incl. `public_url` (`sql.NullString`) (002/009).
  - `internal/httpapi/stubs.go` (006) holds the four Telegram stubs; `internal/httpapi/problem.go` has `Conflict(code)` and `NewError(status, code)`; `internal/httpapi/server.go` has `Deps{DB, Clock, Version, Auth, CSRF}` and `New(Deps)` (006, 007, 009).
  - `internal/app/services.go` (007): `Services` and `NewServices(ctx, cfg, db, clk, logger)`, called by `serve` before the root handler; the root handler of `internal/app` takes a deps struct (006). Harness `internal/httpapi/harness_test.go`: `newTestAPI(t)` (logged in, temp DB with migrations, fake clock at 2026-10-14T08:00:00Z), `do`, `readProblem`, `decodeJSON` (006, 007).
  - Settings page sections «Общие», «Безопасность», «О программе» exist with one shared section layout (h2 16/24 600, 12 px, controls) (009).
  - Generated orval hooks (tag `telegram`): `useGetTelegramStatus`, `useStartTelegramLink`, `useUnlinkTelegram`, `useSendTelegramTest`, key `getGetTelegramStatusQueryKey` (006).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration `00007_telegram_link` (renumber per data-model.md "Migration order" if taken); queries `internal/db/queries/telegram.sql`.
- `internal/telegram`: `API` interface, `NewBot`, `Service` (runtime token state, status, link, unlink, test message, `Send` with URL-button fallback and 403 → `blocked`, 1.1 s spacing of every `SendMessage` and `EditMessageText` call), update handling (`/start <code>`, strangers, groups, `my_chat_member`), poller supervisor with A-11 backoff; Bot strings in one Go file; fake `telegramtest.FakeAPI`.
- Operations `getTelegramStatus`, `startTelegramLink`, `unlinkTelegram`, `sendTelegramTest`; app wiring (start and stop the poller).
- Settings «Telegram» section: all six states, deep-link button and QR code, 2 s polling while `pending`, «Отправить тест», «Отключить».

## Out of scope

- Reminders, Digest, Quiet hours, `reminder_log`, the Reminder sender with its 429 waits and retries, Settings «Уведомления» — 025.
- `callback_query` handling (buttons «Готово», «На завтра») — 026. Here such updates are ignored.
- README Telegram setup (BotFather, `/setjoingroups`) — 029.
- Bot commands (P-1: not v1).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00007_telegram_link.sql` | create | table (verbatim DDL) |
| `internal/db/queries/telegram.sql` | create | sqlc queries below |
| `internal/telegram/api.go` | create | `API` interface, `NewBot` |
| `internal/telegram/texts.go` | create | every Bot string, `EscapeHTML` |
| `internal/telegram/service.go` | create | `Service`, `Options`, `SetAPI`, `SetSleep`, `refreshMe`, `Status`, `StartLink`, `Unlink`, `LinkedChat`, errors and types |
| `internal/telegram/send.go` | create | `withSpacing`, `Send`, `SendTest` |
| `internal/telegram/updates.go` | create | `HandleUpdate`: `/start`, strangers, groups, `my_chat_member` |
| `internal/telegram/poller.go` | create | `Run`, `OnPollError`, `backoff` |
| `internal/telegram/telegramtest/fake.go` | create | `FakeAPI` (also used by 025, 026) |
| `internal/telegram/service_test.go` | create | status, link, `EscapeHTML` |
| `internal/telegram/send_test.go` | create | `Send` fallback, `blocked`, spacing |
| `internal/telegram/updates_test.go` | create | update handling |
| `internal/telegram/poller_test.go` | create | backoff and supervisor |
| `internal/httpapi/telegram.go` | create | the four handlers |
| `internal/httpapi/telegram_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete the four stubs |
| `internal/httpapi/server.go` | modify | `Deps.Telegram TelegramService` |
| `internal/httpapi/harness_test.go` | modify | option on 007's `newTestAPIWith` that replaces `Services.Telegram`; `newTestAPIWithTelegram(t, fake) (*testAPI, *telegram.Service)` |
| `internal/app/services.go` | modify | `Services.Telegram`: built in `NewServices` from config (`NewBot` + `SetAPI` here) |
| `internal/app/app.go` | modify | pass `Services.Telegram` as `httpapi.Deps.Telegram`; start `svc.Telegram.Run(ctx)` in 007's `sync.WaitGroup`; `wg.Wait()` before the DB closes (D8) |
| `go.mod` | modify | `github.com/go-telegram/bot v1.27.0` |
| `web/package.json` | modify | `react-qr-code` 2.2.0 |
| `web/src/features/settings/TelegramSection.tsx` | create | the «Telegram» block |
| `web/src/features/settings/TelegramSection.test.tsx` | create | states and actions (MSW) |
| `web/src/features/settings/SettingsPage.tsx` | modify | place the section after «Общие» |
| `web/src/test/msw/handlers.ts` | modify | default `http.get('/api/v1/telegram', () => HttpResponse.json({ state: 'not_configured', botUsername: null, displayName: null, linkedAt: null, pendingExpiresAt: null }))` (Step 23) |
| `web/src/i18n/ru.ts` | modify | strings below |

Generated (do not edit): `internal/db/store/telegram.sql.go`, `internal/db/store/models.go` (sqlc); `go.sum`; `web/package-lock.json`.

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/TelegramStatus`, `TelegramState`, `TelegramLink`, `TelegramTestResult`. All four: 401 `unauthorized`, 500 `internal`.

- `getTelegramStatus` — `GET /api/v1/telegram` (P-16.1, P-16.5). 200 `TelegramStatus`. `state` is computed in this order (first match wins):
  1. no token → `not_configured`;
  2. runtime flag "token rejected" (a 401 from `getMe` or polling; `refreshMe` and `OnPollError` set it) → `token_invalid`;
  3. DB `state = 'pending'` and `pending_expires_at > now` → `pending`;
  4. DB `state = 'blocked'` → `blocked`;
  5. `chat_id IS NOT NULL` → `linked`;
  6. else `none`.
  `botUsername`: the username from the last successful `getMe`, else `null`. `displayName`, `linkedAt`: the DB columns (`null` when NULL). `pendingExpiresAt`: the column only when `state` is `pending`, else `null`.
- `startTelegramLink` — `POST /api/v1/telegram/link` (P-16.1). No token → 409 `telegram_not_configured`. Token rejected, or no successful `getMe` since start → 502 `telegram_error`, no code is written. Else: code = 24 bytes from `crypto/rand`, `base64.RawURLEncoding` (32 chars); store `sha256(code)` and `pending_expires_at = now + 15 min`, `state = 'pending'`; `chat_id`, `user_id`, `display_name`, `linked_at` stay (an existing Linked chat keeps working until a new `/start` replaces it). 200 `{deepLink: "https://t.me/<botUsername>?start=<code>", expiresAt}`. A second call replaces the code.
- `unlinkTelegram` — `DELETE /api/v1/telegram/link` (P-16.1). Clears chat, user, name, `linked_at` and the pending code; `state = 'none'`. 204, also without a token.
- `sendTelegramTest` — `POST /api/v1/telegram/test` (P-16.1, P-16.5). No token → 409 `telegram_not_configured`; `chat_id IS NULL` → 409 `telegram_not_linked`; else `Service.Send` with text `TextLinked` and, when `settings.public_url` is set, one URL button `ButtonOpenAgenda` → `<public URL>/`. Telegram error → 502 `telegram_error` (403 also sets `blocked`). 200 `{urlButtonAccepted}`: `false` only when the fallback below ran; `true` otherwise (also when no URL button was sent).

`Service.Send(ctx, OutMessage) (SendResult, error)` (A-11; 025 reuses it): `OutMessage{Text string; Silent bool; CallbackButtons []Button; URLButtons []Button}`, `Button{Text, Data string}` (`Data` = callback data or URL). Builds `bot.SendMessageParams{ChatID: chat_id, Text, ParseMode: models.ParseModeHTML, LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()}, DisableNotification: Silent, ReplyMarkup: keyboard}`; one keyboard row: callback buttons first, then URL buttons; no buttons → `ReplyMarkup` nil. Results:
- success → `SendResult{MessageID: int64(msg.ID), URLButtonAccepted: true}`;
- `errors.Is(err, bot.ErrorBadRequest)` and URL buttons were present → send once more with only the callback buttons and the text plus, per URL button, `"\n\n" + EscapeHTML(url)`; success → `URLButtonAccepted: false`; a second error is returned;
- `errors.Is(err, bot.ErrorForbidden)` → query `SetTelegramBlocked`, return the error;
- no Linked chat → `telegram.ErrNotLinked` without a call.

Spacing (P-16.5: at most one message per 1.1 s): `withSpacing(ctx, fn func(context.Context) error) error` holds a dedicated `sendMu` (never the state mutex) across the wait and the call; it computes `wait = lastSend + 1100 ms − clock.Now()`, calls the injected `sleep(ctx, wait)` when `wait > 0` (a context error is returned without a call), runs `fn`, then sets `lastSend = clock.Now()` whatever `fn` returned. Every `SendMessage` (`Send`, the fallback resend, `SendTest`, the replies of `HandleUpdate`) runs inside it; 026 runs `EditMessageText` inside it too; `AnswerCallbackQuery`, `GetMe` and `LeaveChat` do not wait. The Reminder engine (025) adds no spacing of its own.
Exported errors: `ErrNotConfigured`, `ErrNotLinked`, `ErrUnavailable` (no username yet or token rejected); handlers map them to `Conflict(apigen.ErrorCodeTelegramNotConfigured)`, `Conflict(apigen.ErrorCodeTelegramNotLinked)`, `NewError(http.StatusBadGateway, apigen.ErrorCodeTelegramError)`; any other `Send` error → the 502 one (never the raw Telegram text in the Problem).

### Telegram behavior (A-11)

- `NewBot(token, apiURL string, svc *Service) (*bot.Bot, error)` = `bot.New(token, bot.WithSkipGetMe(), bot.WithDefaultHandler(svc.HandleUpdate), bot.WithErrorsHandler(svc.OnPollError), bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "callback_query", "my_chat_member"}), bot.WithNotAsyncHandlers(), bot.WithHTTPClient(60*time.Second, client))` plus `bot.WithServerURL(apiURL)` when `apiURL != ""`. `client = &http.Client{Timeout: 70 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}`.
- `API` interface = the `*bot.Bot` methods used: `GetMe`, `SendMessage`, `EditMessageText`, `AnswerCallbackQuery`, `LeaveChat`, `Start(ctx)`. `*bot.Bot` satisfies it with no adapter.
- `HandleUpdate(ctx, *bot.Bot, *models.Update)` ignores its `*bot.Bot` argument and uses `s.api`. Rules:
  - `message` in a `private` chat whose text, split by `strings.Fields`, starts with `/start` or `/start@<anything>`:
    - with a parameter: `LinkTelegramChat` (one statement; matches the hash, `state = 'pending'`, not expired) affects 1 row → reply `TextLinked`; 0 rows → reply `TextLinkExpired`. `display_name` = `"@" + from.Username` when set, else `from.FirstName`; `user_id = from.ID`, `chat_id = chat.ID`, `linked_at = now`.
    - without a parameter: from the Linked chat → nothing; from another chat → `TextNoAccess`, at most once per chat id per process (in-memory set guarded by the service mutex).
  - any other `message` → nothing.
  - `my_chat_member`: chat type `group` or `supergroup` and new status `member` or `administrator` → `LeaveChat`. Private chat equal to `chat_id`: new status `kicked` → `SetTelegramBlocked`; `member` → `SetTelegramUnblocked`.
  - `callback_query` and everything else → nothing (026).
  - Replies use `Send`-like params (HTML, previews off) inside `withSpacing`, but go to the sender's chat, not the Linked chat; reply errors are logged at warn.
- `Run(ctx)` (supervisor; returns when `ctx` ends; never panics): no API → return at once. Loop: `refreshMe(ctx)` (`GetMe`; success stores the username and clears "token rejected"; a 401 sets it) → success: poll with `api.Start(pollCtx)` until `OnPollError` cancels `pollCtx` with a reason or `ctx` ends. `OnPollError(err)` classifies: `errors.Is(err, bot.ErrorUnauthorized)` → reason unauthorized (set "token rejected"); `errors.Is(err, bot.ErrorConflict)` → conflict (warn: webhook set or second poller); `*bot.TooManyRequestsError` → no stop (the library waits `retry_after`); message prefix `"error get updates"` → network; other errors → log only. `GetMe` errors classify the same way (no prefix check: any non-401 error = network). After a stop, wait `backoff.next(reason)`: unauthorized 1, 2, 4, 8, 16, 30, 30 … min; conflict and network 1, 2, 4, … s capped at 60 s. A reason's counter resets when a poll session ran ≥ 60 s, and the unauthorized counter resets after a successful `GetMe`. Waiting uses an injectable `sleep func(ctx, time.Duration) error` (tests pass an instant one).
- Logs never contain the token, the code or the deep link (A-8). The library masks the token in `*url.Error`; log `err.Error()` only.

### Database

`internal/db/migrations/00007_telegram_link.sql` (goose annotation, then verbatim DDL):

```sql
-- +goose Up
CREATE TABLE telegram_link (
  id                 INTEGER PRIMARY KEY CHECK (id = 1),
  chat_id            INTEGER,           -- NULL = not linked
  user_id            INTEGER,
  display_name       TEXT,              -- first name or @username for Settings
  state              TEXT    NOT NULL DEFAULT 'none'
                     CHECK (state IN ('none','pending','linked','blocked')),
  pending_code_hash  BLOB,              -- SHA-256 of the one-time code while pending
  pending_expires_at INTEGER,
  linked_at          INTEGER,
  updated_at         INTEGER NOT NULL
);
```

`internal/db/queries/telegram.sql` (every write sets `updated_at`; all target `id = 1`):

| Name | Kind | SQL meaning |
|---|---|---|
| `EnsureTelegramLink` | `:exec` | `INSERT OR IGNORE INTO telegram_link (id, state, updated_at) VALUES (1, 'none', ?)` |
| `GetTelegramLink` | `:one` | `SELECT * FROM telegram_link WHERE id = 1` |
| `SetTelegramPending` | `:exec` | `state = 'pending'`, `pending_code_hash = ?`, `pending_expires_at = ?` |
| `LinkTelegramChat` | `:execrows` | sets `chat_id`, `user_id`, `display_name`, `linked_at`, `state = 'linked'`, pending columns NULL `WHERE id = 1 AND state = 'pending' AND pending_code_hash = sqlc.arg(code_hash) AND pending_expires_at > sqlc.arg(now)` |
| `UnlinkTelegram` | `:exec` | chat, user, name, `linked_at`, pending columns NULL; `state = 'none'` |
| `SetTelegramBlocked` | `:execrows` | `state = 'blocked'` `WHERE id = 1 AND chat_id = ? AND state <> 'pending'` |
| `SetTelegramUnblocked` | `:execrows` | `state = 'linked'` `WHERE id = 1 AND chat_id = ? AND state = 'blocked'` |

The service runs `EnsureTelegramLink` once (`sync.Once`) before its first DB access.

### UI

Route `/settings`; section «Telegram» after «Общие» (P-18 order). Frames: `80-settings` (state `linked`), `81-settings-telegram-states` (the other five). Brief 10.5: one status line (icon 16 + text 13/20), actions as Buttons size sm, 8 px apart.

| `state` | Status line | Actions |
|---|---|---|
| `linked` | `CircleCheck` 16 `var(--mj-final)` + «Подключено: {name}» (`displayName`) | «Отправить тест» (`Send`), «Отключить» (`Unlink`), variant default |
| `not_configured` | `Info` 16 dimmed + «Бот не настроен»; under it 12/18 dimmed «Укажите токен в переменной MICROJIRA_TELEGRAM_TOKEN и перезапустите сервер.» | none |
| `token_invalid` | `TriangleAlert` 16 `var(--mj-overdue)` + «Токен недействителен» | none |
| `none` | dimmed «Не подключено» | «Подключить Telegram» (`Send`, filled) |
| `pending` | Mantine `Loader` size xs + «Ожидание подключения…» | with a deep link from this page: «Открыть в Telegram» (`Send`, filled, `component="a"`, `href` = deep link, `target="_blank"`, `rel="noopener noreferrer"`) and the QR code; without one (page reloaded): «Подключить Telegram» (filled; creates a new code) |
| `blocked` | `TriangleAlert` 16 `var(--mj-overdue)` + «Бот заблокирован в Telegram» | «Отключить» |

- QR: `react-qr-code` default export, `value` = deep link, `size={160}`, `fgColor="#000000"`, `bgColor="#ffffff"`, inside a `Box` with white background, padding 8, `1px solid var(--mj-border)`, radius 4, in both themes.
- Data: `useGetTelegramStatus` with `refetchInterval: (query) => query.state.data?.state === 'pending' ? 2000 : false`. «Подключить Telegram» → `startTelegramLink`, keep `deepLink` in component state, invalidate the status. A status other than `pending` clears the kept deep link.
- «Отправить тест» → `sendTelegramTest`, one notification per press (brief §10.5): `urlButtonAccepted === true` → color green, icon `CircleCheck`, «Тестовое сообщение отправлено»; `false` → color yellow, icon `TriangleAlert`, «Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом» (instead of the green one); any error → color red, icon `TriangleAlert`, «Не удалось отправить тестовое сообщение». «Отключить» → `unlinkTelegram`, no confirm, invalidate the status.
- Errors of the other actions → `notifications.show` with the 006 message for its code. Buttons show `loading` while their request runs.
- Loading: `Skeleton` 240×20 in place of the status line. Load error: the 006 message for the code in the status line, dimmed.

Strings (`web/src/i18n/ru.ts`; reuse a key with the same text and meaning):

| Key | String | Source |
|---|---|---|
| `settings.telegram.title` | «Telegram» | brief §12.2 |
| `settings.telegram.notConfigured` | «Бот не настроен» | P-16.1 |
| `settings.telegram.notConfiguredHint` | «Укажите токен в переменной MICROJIRA_TELEGRAM_TOKEN и перезапустите сервер.» | brief §12.2 |
| `settings.telegram.tokenInvalid` | «Токен недействителен» | P-16.1 |
| `settings.telegram.none` | «Не подключено» | P-16.1 |
| `settings.telegram.pending` | «Ожидание подключения…» | P-16.1 |
| `settings.telegram.linked` | «Подключено: {name}» | P-16.1 |
| `settings.telegram.blocked` | «Бот заблокирован в Telegram» | P-16.1 |
| `settings.telegram.connect` | «Подключить Telegram» | P-16.1 |
| `settings.telegram.openInTelegram` | «Открыть в Telegram» | brief §12.2 |
| `settings.telegram.sendTest` | «Отправить тест» | P-16.1 |
| `settings.telegram.unlink` | «Отключить» | P-16.1 |
| `settings.telegram.urlButtonRejected` | «Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом» | P-16.5 |
| `settings.telegram.testSent` | «Тестовое сообщение отправлено» | brief §12.2, §10.5 |
| `settings.telegram.testFailed` | «Не удалось отправить тестовое сообщение» | brief §12.2, §10.5 |

Bot strings (Go constants in `internal/telegram/texts.go`; `func EscapeHTML(s string) string` replaces `&` → `&amp;`, `<` → `&lt;`, `>` → `&gt;`, in that order):

| Constant | Text | Source |
|---|---|---|
| `TextLinked` | «Готово! Сюда будут приходить напоминания microjira.» | P-16.1 (also the test message, decision) |
| `TextLinkExpired` | «Ссылка устарела. Создайте новую в настройках microjira.» | P-16.1 |
| `TextNoAccess` | «Это личный бот. Доступа нет.» | P-16.1 |
| `ButtonOpenAgenda` | «Открыть «Сроки»» | P-16.2 |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — store, client, status and linking | 1–8 | AC-1, AC-2, AC-7 | 7 (+ `go.mod`) |
| B — `Send`, spacing, test message | 9–11 | AC-6, AC-15 | 2 |
| C — updates and poller | 12–15 | AC-3, AC-4, AC-5, AC-8, AC-9 | 4 |
| D — HTTP operations and app wiring | 16–20 | AC-10, AC-11 | 7 |
| E — Settings «Telegram» | 21–25 | AC-12, AC-13, AC-14 | 5 (+ `web/package.json`) |

- After A: the table, the queries and `internal/telegram` exist; `Status` and `StartLink` work over the fake; nothing is wired; verify is green.
- After B: `Send` and `SendTest` work over the fake with the fallback, `blocked` and the 1.1 s spacing; verify is green.
- After C: the Bot links chats, answers strangers, leaves groups and supervises polling; still not wired into the app; verify is green.
- After D: the four operations answer instead of 501; `serve` runs the poller and stops it before the DB closes; verify is green.
- After E: the Settings page shows the «Telegram» section in every state; verify is green; the Report is written.

## Steps

1. Run `go get github.com/go-telegram/bot@v1.27.0`. Do not run `go mod tidy` yet: nothing imports the module before Step 4, and tidy would remove it.
2. Create `internal/db/migrations/00007_telegram_link.sql` and `internal/db/queries/telegram.sql`; run `go tool task gen`.
3. Create `internal/telegram/texts.go` (constants, `EscapeHTML`).
4. Create `internal/telegram/api.go` (`API`, `NewBot`).
5. Run `go mod tidy`; `go.mod` must still require `github.com/go-telegram/bot v1.27.0`.
6. Create `internal/telegram/service.go`: `type Options struct { API API; DB *sql.DB; Clock clock.Clock; Logger *slog.Logger; Configured bool }`, `NewService(Options) *Service`, `SetAPI(API)`, `SetSleep(func(ctx context.Context, d time.Duration) error)` (default: `select` on `ctx.Done()` and `time.After(d)`), `refreshMe(ctx) error`, `Status`, `StartLink`, `Unlink`, `LinkedChat(ctx) (chatID, userID int64, ok bool, err error)` (for 025/026), the errors, `SendResult`, `OutMessage`, `Button`.
7. Create `internal/telegram/telegramtest/fake.go`: `FakeAPI` implementing `API`; records every params value in exported slices (`Sent []*bot.SendMessageParams`, `Edited`, `Answered`, `Left`); `SendErrs []error` (popped per call, `nil` = success with incrementing message ids from 100); `GetMeUser *models.User`, `GetMeErr error`; `Start` blocks until its context ends; a mutex around all fields. It imports only `github.com/go-telegram/bot` and `github.com/go-telegram/bot/models`.
8. Write `internal/telegram/service_test.go` (`TestStatusPrecedence`, `TestStartLink`, `TestEscapeHTML`; real temp DB with migrations, fake clock at 2026-10-14T08:00:00Z); run the Verify lines of Part A.
9. Create `internal/telegram/send.go`: `withSpacing`, `Send`, `SendTest`.
10. Write `internal/telegram/send_test.go` (`TestSendFallbackAndBlocked`, `TestSendSpacing`; the injected sleep records each duration and advances the fake clock).
11. Run the Verify lines of Part B.
12. Create `internal/telegram/updates.go` (`HandleUpdate`).
13. Create `internal/telegram/poller.go` (`Run`, `OnPollError`, `backoff`).
14. Write `internal/telegram/updates_test.go` and `internal/telegram/poller_test.go` (`backoff` is unexported, so `poller_test.go` is in package `telegram`; `SetSleep` with an instant sleep).
15. Run the Verify lines of Part C.
16. Delete the four stubs from `internal/httpapi/stubs.go`; create `internal/httpapi/telegram.go` (handlers call a small interface `TelegramService` with `Status`, `StartLink`, `Unlink`, `SendTest`, declared in that file); add `Telegram TelegramService` to `Deps` in `server.go` and keep it on `Server`.
17. In `internal/app/services.go` (007): add `Telegram *telegram.Service` to `Services`; `NewServices` builds `Services.Telegram` with `Configured = cfg token != ""` and, when configured, `NewBot(token, apiURL, svc)` + `SetAPI` here (a `NewBot` error stops the start with a message that never contains the token).
18. In `internal/app/app.go`: pass `Services.Telegram` as `httpapi.Deps.Telegram`; start `svc.Telegram.Run(ctx)` with the serve context in 007's `sync.WaitGroup` (next to the auth cleanup loop); on shutdown cancel ctx and `wg.Wait()` before the DB closes (D8, A-6).
19. In `internal/httpapi/harness_test.go` extend 007's `newTestAPIWith` with an option that replaces `Services.Telegram` before the root handler is built (`app.NewHandler`, or the name 006/007 used; record it under Decisions); add `newTestAPIWithTelegram(t, fake *telegramtest.FakeAPI) (*testAPI, *telegram.Service)`, which calls it: builds `telegram.NewService(Options{API: fake, DB: <harness DB>, Clock: <harness fake clock>, Configured: true})`, `SetSleep` with an instant sleep, passes it through that option, starts `go svc.Run(ctx)` and in `t.Cleanup` cancels `ctx` and waits for `Run` before the DB closes. `newTestAPI(t)` keeps building the service from config (no token → `Configured: false`).
20. Create `internal/httpapi/telegram_test.go`; run the Verify lines of Part D.
21. In `web/`, if `package.json` lacks it, run `npm install --save-exact react-qr-code@2.2.0`.
22. Add the ru.ts strings.
23. Create `web/src/features/settings/TelegramSection.tsx`; place it in `SettingsPage.tsx` after «Общие»; in `web/src/test/msw/handlers.ts` add to `defaultHandlers` `http.get('/api/v1/telegram', () => HttpResponse.json({ state: 'not_configured', botUsername: null, displayName: null, linkedAt: null, pendingExpiresAt: null }))` (009's `SettingsPage.test.tsx` and 003's `AppLayout.test.tsx` render `/settings` under `onUnhandledRequest: 'error'`).
24. Create `web/src/features/settings/TelegramSection.test.tsx` (MSW handlers for the four operations; render through `web/src/test/render.tsx`); run the Verify lines of Part E (the three web tests).
25. Run `go tool task verify`; take the screenshot of AC-14; write the Report.

## Acceptance criteria

- AC-1: state precedence: no token → `not_configured`; a 401 from `GetMe` (through `refreshMe`) → `token_invalid`; pending not expired → `pending`; pending expired with no chat → `none`, with a chat → `linked`; blocked → `blocked`. Proof: `internal/telegram/service_test.go` `TestStatusPrecedence`.
- AC-2: `StartLink` stores only the SHA-256 (32-byte BLOB), the code is 32 URL-safe chars, `expiresAt = now + 900000`, the deep link uses the `getMe` username; without a successful `GetMe` it returns `ErrUnavailable` and writes nothing. Proof: `internal/telegram/service_test.go` `TestStartLink`.
- AC-3: `/start <code>` in a private chat links the chat (`displayName` «@owner», `linkedAt` = now) and replies `TextLinked`; the same code again, a code after 15 min, or a wrong code replies `TextLinkExpired`; a new link from another chat replaces the old one. Proof: `internal/telegram/updates_test.go` `TestStartLinking`.
- AC-4: `/start` without a code from a stranger replies `TextNoAccess` once (a second `/start` gets nothing); from the Linked chat nothing; `/start <code>` in a group links nothing and sends nothing. Proof: `internal/telegram/updates_test.go` `TestStrangersAndGroups`.
- AC-5: `my_chat_member` `kicked` for the Linked chat → `blocked`, then `member` → `linked`; the Bot added to a group or supergroup calls `LeaveChat` with that chat id. Proof: `internal/telegram/updates_test.go` `TestMyChatMember`.
- AC-6: `Send`: HTML parse mode, previews off, `DisableNotification` = `Silent`; a 400 with URL buttons resends once without URL buttons and with the escaped URL in the text, `URLButtonAccepted` false; a 403 sets `blocked`. Proof: `internal/telegram/send_test.go` `TestSendFallbackAndBlocked`.
- AC-7: `EscapeHTML("a<b>&c")` = `a&lt;b&gt;&amp;c`. Proof: `internal/telegram/service_test.go` `TestEscapeHTML`.
- AC-8: `backoff`: unauthorized 1, 2, 4, 8, 16, 30, 30 min; network and conflict 1, 2, 4, 8, 16, 32, 60, 60 s. Proof: `internal/telegram/poller_test.go` `TestBackoff`.
- AC-9: `Run` with `GetMe` failing 401 sets `token_invalid` and retries after 1 min; when `GetMe` succeeds, the state leaves `token_invalid`, `botUsername` is set and `Start` is called; `Run` returns when its context ends. Proof: `internal/telegram/poller_test.go` `TestRunSupervisor`.
- AC-10: API: without a token `startTelegramLink` and `sendTelegramTest` give 409 `telegram_not_configured`, `getTelegramStatus` gives `not_configured`, `DELETE /api/v1/telegram/link` (`unlinkTelegram`) gives 204. Proof: `internal/httpapi/telegram_test.go` `TestTelegramNotConfigured`.
- AC-11: API flow with `newTestAPIWithTelegram` (FakeAPI `GetMeUser.Username` = `microjira_home_bot`): once `getTelegramStatus` returns `botUsername` «microjira_home_bot» (poll up to 2 s), link → `pending` with `pendingExpiresAt` and a deep link `https://t.me/microjira_home_bot?start=<code>` → `svc.HandleUpdate(ctx, nil, <private /start <code> update>)` → `linked`; `sendTelegramTest` returns `{urlButtonAccepted: true}` with button `ButtonOpenAgenda` → `<public URL>/`; unlinked → 409 `telegram_not_linked`; a Telegram 500 → 502 `telegram_error`. Proof: `internal/httpapi/telegram_test.go` `TestTelegramLinkFlow`.
- AC-12: the section renders each of the six states with the strings and actions of the UI table. Proof: `web/src/features/settings/TelegramSection.test.tsx` "renders every state".
- AC-13: «Подключить Telegram» shows «Открыть в Telegram» with the deep link and an SVG QR code; status is polled every 2 s while `pending` and stops at `linked`; «Отправить тест» with `urlButtonAccepted: true` shows «Тестовое сообщение отправлено», with `false` the P-16.5 notification, and on a 502 «Не удалось отправить тестовое сообщение»; «Отключить» sends DELETE. Proof: `TelegramSection.test.tsx` "link flow and actions".
- AC-14 (visual): the Report contains a screenshot of the Settings «Telegram» section, desktop light, in state `not_configured` (`go tool task dev` without a token, hand-entered settings), compared with `81-settings-telegram-states`.
- AC-15: spacing: two `Send` calls at the same fake time → the injected sleep gets exactly 1100 ms before the second `SendMessage`; a `Send` 2 s after the previous call does not sleep; the 400 fallback resend waits 1100 ms after the rejected call; a cancelled context during the wait returns its error without a call. Proof: `internal/telegram/send_test.go` `TestSendSpacing`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/telegram RUN='TestStatusPrecedence|TestStartLink|TestEscapeHTML'
go tool task verify
```

Part B:

```
go tool task test:go:one PKG=./internal/telegram RUN='TestSendFallbackAndBlocked|TestSendSpacing'
go tool task verify
```

Part C:

```
go tool task test:go:one PKG=./internal/telegram RUN='TestStartLinking|TestStrangersAndGroups|TestMyChatMember|TestBackoff|TestRunSupervisor'
go tool task verify
```

Part D:

```
go tool task test:go:one PKG=./internal/httpapi RUN=TestTelegram
go tool task verify
```

Part E:

```
go tool task test:web:one FILE=src/features/settings/TelegramSection.test.tsx
go tool task test:web:one FILE=src/features/settings/SettingsPage.test.tsx
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The four Telegram operations no longer return 501.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- `go.mod` requires `github.com/go-telegram/bot v1.27.0`; `web/package.json` has `"react-qr-code": "2.2.0"`.
- No log line, error or API response contains the token, a link code or a deep link, except the `startTelegramLink` response (A-8).

## Notes for the worker

- Work the Parts in order, one commit each; do not ask before starting them.
- `telegramtest` imports only `github.com/go-telegram/bot` and its `models`, never `microjira/internal/telegram`: in-package tests (`poller_test.go`, `service_test.go`) import `telegramtest`, and a back-import is "import cycle not allowed in test". Put the check `var _ telegram.API = (*telegramtest.FakeAPI)(nil)` in an external test file (`package telegram_test`), for example `send_test.go`.
- Spacing lives only in `withSpacing`: never sleep for spacing in callers (025, 026). Hold `sendMu`, not the state mutex, while waiting, so `Status` stays responsive.
- go-telegram/bot v1.27.0 facts (checked in its source): `getUpdates` is not exported, so polling is only `b.Start(ctx)`; `Start` can run again after it returns. On a polling error it calls the errors handler with `fmt.Errorf("error get updates, %w", err)` and retries by itself after 100 ms doubling to 5 s, which is why `OnPollError` cancels the poll context to apply A-11 backoff. 400/401/403/404/409 come wrapped with `%w` around `bot.ErrorBadRequest`, `ErrorUnauthorized`, `ErrorForbidden`, `ErrorNotFound`, `ErrorConflict` (use `errors.Is`); 429 is `*bot.TooManyRequestsError{RetryAfter int}` (use `errors.As`; `bot.IsTooManyRequestsError` does not unwrap). `bot.New` rejects an empty token and calls `getMe` unless `WithSkipGetMe`. Without `WithNotAsyncHandlers` every update runs in its own goroutine.
- `models.Message.ID` is `int`, `models.Chat.ID` and `models.User.ID` are `int64`; `models.ChatMember.Type` is `models.ChatMemberTypeBanned` (`"kicked"`) or `models.ChatMemberTypeMember` (`"member"`); `ChatTypePrivate` = `"private"`. `ReplyMarkup` is `any` with `omitempty`: pass `nil` for no keyboard.
- Telegram deep-link parameters allow `A-Z a-z 0-9 _ -`, up to 64 chars: `RawURLEncoding` of 24 bytes fits. A Bot cannot write first; the Owner opens the deep link.
- `TextLinked` as the test message is a decision of this task file (product.md gives no test text); record it under Decisions. The «Отправить тест» notifications are approved copy (brief §10.5, §12.2).
- `INSERT OR IGNORE` is chosen because sqlc's SQLite grammar parses it; if sqlc rejects a query, hand-write it in `internal/db/store/store.go` per A-6.
- Never call `time.Now()` (A-9); fake clock in tests; close the DB in `t.Cleanup` (Windows).
- Web tests render through `web/src/test/render.tsx` (Mantine, `<Notifications />`, a fresh `QueryClient`, `MemoryRouter`); do not wrap providers per test.
- Do not build Reminders, Digest, the send queue, `callback_query` handling or the «Уведомления» section here.

## Report

### What changed

Five Parts, one commit each, plus one fix found by the visual check.

| Commit | Part | Content |
|---|---|---|
| `bab5620` | A | migration `00007_telegram_link` (DDL verbatim from data-model.md), `internal/db/queries/telegram.sql` and the generated sqlc store; `internal/telegram/{texts,api,service}.go`, `telegramtest/fake.go`; `service_test.go` (AC-1, AC-2, AC-7); `go.mod` pinned `github.com/go-telegram/bot v1.27.0`. |
| `031fb98` | B | `send.go` (`withSpacing`, `Send`, `SendTest`, the URL-button fallback, 403 → `blocked`), `send_test.go` (AC-6, AC-15) and the two spacing fields of `Service`. |
| `1d7812a` | C | `updates.go` (`/start <code>`, strangers, groups, `my_chat_member`), `poller.go` (`Run`, `OnPollError`, `backoff`), `updates_test.go`, `poller_test.go` (AC-3, AC-4, AC-5, AC-8, AC-9); the Part A no-op stubs of `HandleUpdate`/`OnPollError` in `service.go` are gone. |
| `cf864d2` | D | the four operations in `internal/httpapi/telegram.go` (the four stubs deleted), `Deps.Telegram`, the app wiring (`Services.Telegram`, `NewBot`, `Run` in 007's `WaitGroup` before the DB closes), the harness option and `newTestAPIWithTelegram`, `telegram_test.go` (AC-10, AC-11). |
| `15d86c7` | E | the «Telegram» block (`TelegramSection.tsx`), its placement after «Общие», the `ru.ts` strings, the default MSW `GET /api/v1/telegram`, `TelegramSection.test.tsx` (AC-12, AC-13). |
| `2b91258` | fix | the `info` icon of `not_configured` was drawn in the text color; the frame spec has `$--mantine-color-dimmed`. Found by the computed-style check of AC-14. |

27 hand-written files (22 created, 6 modified, 1 of them — `web/package.json` — needed no change) and 4 generated
files (`internal/db/store/telegram.sql.go`, `internal/db/store/models.go`, `go.mod`, `go.sum`).

### Decisions

1. **Part A needs `HandleUpdate` and `OnPollError`.** `NewBot` installs both as library handlers, so the two
   methods existed as documented no-ops in `service.go` in Part A and moved to `updates.go`/`poller.go` in Part C.
2. **`telegram.State` and `apigen.TelegramState` carry the same six strings**, so `toAPITelegramStatus` casts
   instead of switching; a linked chat always has a display name, so `""` maps to `null`.
3. **`SendTest` takes the public URL** (`SendTest(ctx, publicURL string)`) and reads `settings.public_url` in the
   handler: the service has no business reading the settings row, and 025 passes its own messages to `Send`.
   `SendTest` checks the token before the row, so a token-less Instance answers 409 `telegram_not_configured`
   even when a stale chat row exists.
4. **One backoff counter per reason** (`unauthorized` and everything else), capped at 30 min and 60 s. The counter
   of a reason restarts after a poll session of ≥ 60 s; the unauthorized one restarts after a successful `getMe`.
   The session length is measured with the injected clock, which a fake clock does not advance, so the ≥ 60 s
   reset is proven directly on `backoff` (`TestBackoff/a long session resets its counter`) and not through `Run`.
5. **The `telegram.API` compile-time check sits in `send_test.go`**, which is `package telegram`: the task file
   suggested an external file only to avoid a test import cycle, and `telegramtest` imports the Bot library alone,
   so the in-package check proves the same thing without a second fixture.
6. **The Telegram block renders its own H2** (`Box` + `Title order={2}` + `Stack gap={12}`, `mt={12}`), with the
   same structure as 009's local `Section`; frame 80 shows the same bare vertical stack as its neighbours and no
   Paper/Card, and 81 draws the H2 as part of the block. A self-contained block keeps `TelegramSection.test.tsx`
   a component test.
7. **Nothing was invented for the frame gaps.** The `pending` state shows no expiry countdown (product.md gives
   no copy for it, the frame has none); the `pending` variant without a deep link (page reloaded) is the
   `Подключить Telegram` button, as the task file says, and the QR exists only in that variant.
8. **The QR square** is 160 px of code with 8 px of padding, `#ffffff` in both themes and a 1 px
   `var(--mj-border)` (light `#dee2e6`, the frame value) border with radius 4 — the radius is the task file's
   value, the frame node has none.
9. **`TextLinked` is also the text of «Отправить тест»** (the task file's decision; product.md gives no test text).
10. The QR breakpoint-free layout, the icon sizes and the 13/20 status line come from the prepared frame spec of
    frame 81 (`microjira-design-reader`, cited under AC-14).

### Deviations from the task file

- `internal/app/handler.go` changed by one line (`Telegram: d.Services.Telegram`): `newAPIHandler` builds
  `httpapi.Deps`, so the field is passed there and not in `app.go` (which got the poller instead).
- `send_test.go` is `package telegram`, not `package telegram_test` (Decision 5); the fixture of `service_test.go`
  is shared instead of duplicated.
- `web/package.json` is untouched: `react-qr-code` was already pinned at `2.2.0`, so step 21 had nothing to add.
- `internal/httpapi/telegram_test.go` holds one test more than AC-11 asks for
  (`TestTelegramErrorProblemHasNoSecrets`, the A-8/DoD rule that a 502 carries no link code).
- Parts A and C exceed the generic 500-line budget of AGENTS.md; the task file itself assigns these files and
  their tests to those Parts, and each commit stays inside its Part's file list.

### Acceptance criteria → proof

AC-1 `TestStatusPrecedence` · AC-2 `TestStartLink` · AC-3 `TestStartLinking` · AC-4 `TestStrangersAndGroups` ·
AC-5 `TestMyChatMember` · AC-6 `TestSendFallbackAndBlocked` · AC-7 `TestEscapeHTML` · AC-8 `TestBackoff` ·
AC-9 `TestRunSupervisor` (+ `TestOnPollError`) · AC-10 `TestTelegramNotConfigured` · AC-11
`TestTelegramLinkFlow` · AC-12 `TelegramSection.test.tsx` "renders every state" · AC-13 "link flow and actions",
"polls while pending and stops at linked", "reports a URL button Telegram rejected", "reports a failed test
message" · AC-15 `TestSendSpacing`. All 15 run green in `go tool task verify`.

### Screenshots (AC-14, visual)

| File | What it shows | Criterion |
|---|---|---|
| `docs/tasks/024-screens/81-telegram-not-configured.desktop.light.png` | the «Telegram» block of `/settings`, desktop 1440×900, light, state `not_configured` (no token) | AC-14 |
| `docs/tasks/024-screens/80-settings-telegram.desktop.light.png` | the same Instance, the whole `/settings` page, desktop light | AC-14 (context, frame 80 placement) |

The Instance was `go tool task build` + `bin/microjira.exe serve` on a fresh temp data dir without
`MICROJIRA_TELEGRAM_TOKEN`; the login is the hand-entered password, and the first login sets the Owner time zone
and the public URL from the browser (P-18) — no `microjira seed` before 028. Captured with Chromium (Playwright
1.64) at `colorScheme: 'light'`, `viewport 1440×900`, `locale ru-RU`, no console error.

**Comparison with frame 81** (spec of `microjira-design-reader` for frame 81, read as text — this model route
rejects image content, so the PNGs above were produced but not viewed; the match below rests on the computed
styles Playwright read from the rendered DOM, which is why the fix `2b91258` exists):

| Value | Frame 81 D light | Rendered | |
|---|---|---|---|
| H2 | 16 px / lh 24 / w600 / `#212529` | `16px / 24px / 600 / rgb(33,37,41)` | ✓ |
| gap between Title, Status, Hint | 12 px | `12px` | ✓ |
| Status row | row, gap 8, icon + text | `flex`, `gap: 8px`, `align-items: center`, h 20 | ✓ |
| Status text | 13 px / lh 20 / w400 / `#212529` | `13px / 20px / 400 / rgb(33,37,41)` | ✓ |
| `info` icon | 16×16, `$--mantine-color-dimmed` `#868e96` | 16×16, stroke `rgb(134,142,150)` | ✓ (after `2b91258`) |
| Hint | 12 px / lh 18 / dimmed | `12px / 18px / rgb(134,142,150)` | ✓ |
| Actions | none in `not_configured` | no button in the block | ✓ |
| Block container | bare vertical stack, no card/border | `Box` + H2 + `Stack gap={12}`, no Paper | ✓ |

The dark variant of frame 81 does not exist (frame 80 D dark only restates the variable names), so the light
capture is the frame's only variant; the dark hexes come from README §2 and are not restated here.

### Follow-ups

- 025 sends Reminders and the Digest through `Send` (the spacing is already inside it), 026 uses `LinkedChat`,
  `EditMessageText` and `AnswerCallbackQuery`.
- `web/e2e/__screens__` and frame 81 as a Playwright screenshot belong to 032.
- The QR of the mockup is a placeholder pattern; ours encodes the real deep link.
- Frame 81 renders no link-expiry countdown; if the Owner wants one, it needs copy first.
