# 026 — Bot buttons «Готово» and «На завтра»

## Context

P-16.4 lets the Owner act on a Reminder from Telegram. 025 attaches the buttons: callback «Готово» (`v1:done:<taskId>`, only when the Project had a Final column at send time) on `before` and `due` messages and callback «На завтра» (`v1:postpone:<taskId>`) on `due` messages; 024's `internal/telegram.Service.HandleUpdate` still ignores `callback_query` updates. 013 implements `CompleteTask` (leftmost Final column, at the end, P-6 effects; `renumber`) in `internal/httpapi/task_moves.go` and the Task write `UpdateTaskFields` (all fields, `version = version + 1`) used by `UpdateTask` in `internal/httpapi/tasks.go`; 009 gives `tz.LoadOwnerLocation`, `tz.LocalToday`, `tz.DeadlineAt` and `(*Server).ownerLocation`; 024 gives the 1.1 s send spacing (`withSpacing`) that every `EditMessageText` must go through. This task handles the presses: access check, answer, apply through the same task logic as the API, edit the message (result line, no keyboard). No later task changes this flow; 032 covers the Bot only indirectly (no e2e against Telegram).

## Goal

A press on «Готово» completes the Task and a press on «На завтра» postpones it, with the result shown in the message, only from the Linked chat.

## Dependencies

- 025 is `done` (and through it 024, 013, 009). Assumed facts:
  - `telegram.Service` with `LinkedChat(ctx) (chatID, userID int64, ok bool, err error)`, `s.api` of type `API` (incl. `AnswerCallbackQuery`, `EditMessageText`), `withSpacing(ctx, fn)` and `SetSleep`, `HandleUpdate` dispatch in `internal/telegram/updates.go`, Bot strings in `internal/telegram/texts.go`, fake `internal/telegram/telegramtest.FakeAPI` with `Sent`, `Edited`, `Answered` (024).
  - `internal/httpapi/task_moves.go` (013) holds `CompleteTask` and `renumber`; sqlc `GetTask` and `UpdateTaskFields` (013); `(*Server).inTx(ctx, func(q *store.Queries) error) error` (010).
  - 009: `tz.DeadlineAt(date, timeOfDay string, loc *time.Location) (time.Time, error)` (`timeOfDay` "" = date-only; use `.UnixMilli()`), `tz.LocalToday(loc *time.Location, now time.Time) string`, `(*Server).ownerLocation(ctx) (*time.Location, error)`.
  - `internal/httpapi.Server` is built by `httpapi.New(Deps)` inside `app.NewHandler` (`internal/app/handler.go`, 006/007; `serve` and the test harness both call it), and `Services.Telegram` by `NewServices` in `internal/app/services.go` (024).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `callback_query` handling per A-11 and P-16.4: parse, access check, `answerCallbackQuery` first, apply, edit the message (append the result line, remove the keyboard), duplicate-press guard.
- `telegram.TaskActions` interface; its implementation on `*httpapi.Server` reusing 013's logic (no copy of the move or Deadline code).
- New Bot strings.

## Out of scope

- Sending Reminders or changing their buttons — 025.
- Agenda «Готово» (`completeTask` from the web) — 023.
- Bot commands and any other button (P-1).
- Web changes: none (the web app shows Bot changes on its next refetch, A-14.1 `refetchOnWindowFocus`).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/telegram/callbacks.go` | create | `handleCallback`, `parseCallbackData`, result lines |
| `internal/telegram/callbacks_test.go` | create | callback tests with `FakeAPI` and a fake `TaskActions` |
| `internal/telegram/service.go` | modify | `TaskActions`, `ButtonOutcome`, `SetTaskActions`, handled-message set |
| `internal/telegram/updates.go` | modify | route `update.CallbackQuery` to `handleCallback` |
| `internal/telegram/texts.go` | modify | strings below |
| `internal/telegram/telegramtest/fake.go` | modify | `Calls`, `Record`, `AnswerErr`, `EditErr` |
| `internal/httpapi/bot_actions.go` | create | `(*Server).CompleteFromBot`, `(*Server).PostponeFromBot` |
| `internal/httpapi/bot_actions_test.go` | create | tests on a real DB |
| `internal/httpapi/task_moves.go` | modify | extract `completeTaskTx` (Step 2) |
| `internal/app/handler.go` | modify | in `NewHandler`, after `httpapi.New(...)`, call `SetTaskActions(server)` on the 024 Telegram service of the handler deps (e.g. `d.Services.Telegram`) when it is non-nil |

No migration, no new sqlc query, no generated file changes: `PostponeFromBot` writes through 013's `UpdateTaskFields`.

## Contracts

### API

No HTTP operation changes. The Bot reuses the rules of `completeTask` and `updateTask` (`api/openapi.yaml`, P-6, P-7, P-16.4) in process.

### Telegram flow (A-11, P-16.4)

Types in `internal/telegram/service.go`:

```go
type OutcomeKind int

const (
	OutcomeDone OutcomeKind = iota + 1
	OutcomePostponed
	OutcomeDeleted
	OutcomeAlreadyCompleted
	OutcomeNoFinalColumn
)

type ButtonOutcome struct {
	Kind         OutcomeKind
	DeadlineTime string // "HH:mm" after a postpone of a timed Deadline, else ""
}

type TaskActions interface {
	CompleteFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	PostponeFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
}
```

`handleCallback(ctx, q *models.CallbackQuery)`, run by `HandleUpdate` (sequential: 024 sets `WithNotAsyncHandlers`):

1. Parse `q.Data` with `parseCallbackData`: exactly `v1:done:<id>` or `v1:postpone:<id>`, `<id>` a positive base-10 `int64`. Anything else → `AnswerCallbackQuery{CallbackQueryID: q.ID}` with no text, stop.
2. Message chat and id, from the pointers, never from `q.Message.Type` (its zero value is `MaybeInaccessibleMessageTypeMessage`, also when no message came): `q.Message.Message != nil` → `.Chat.ID`, `.ID`; else `q.Message.InaccessibleMessage != nil` → `.Chat.ID`, `.MessageID` (no text); else (inline mode, no message) → no access.
3. Access: `LinkedChat` returns ok, `q.From.ID == userID` and message chat id `== chatID`. Else `AnswerCallbackQuery{CallbackQueryID: q.ID, Text: TextNoAccessButton}`, stop: no action, no edit.
4. `AnswerCallbackQuery{CallbackQueryID: q.ID}` with no text. An error (query too old) is logged at debug and ignored.
5. Duplicate guard: if `(chatID, messageID)` is in the service's handled set (in memory, at most 1000 entries, oldest dropped), stop.
6. Apply: `done` → `CompleteFromBot(id)`, `postpone` → `PostponeFromBot(id)`. An error → log at error, stop (the message keeps its buttons, so the Owner can press again).
7. Line: `OutcomeDone` → «✅ Выполнено»; `OutcomePostponed` → «➡️ Перенесено на завтра, {HH:mm}», or «➡️ Перенесено на завтра» when `DeadlineTime` is ""; `OutcomeDeleted` → «Задача удалена»; `OutcomeAlreadyCompleted` → «Уже выполнена»; `OutcomeNoFinalColumn` → «В проекте нет финальной колонки».
8. Edit (accessible message only), inside 024's `withSpacing` (P-16.5 1.1 s spacing; step 4's answer does not wait): `EditMessageText{ChatID: chatID, MessageID: msg.ID, Text: msg.Text + "\n\n" + line, Entities: msg.Entities, LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()}, ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{}}}`, no `ParseMode` (the original entities keep the bold Title). Inaccessible message → no edit, log at info. Edit error → log at warn.
9. Add `(chatID, messageID)` to the handled set (also when the edit failed).

`SetTaskActions(TaskActions)` stores the implementation; while it is nil, step 6 logs an error and stops.

### Task logic (`internal/httpapi/bot_actions.go`)

Both run in one transaction (A-6) and use `clock.Now()` once.

- `CompleteFromBot(ctx, id)`: calls `completeTaskTx` (the body `CompleteTask` uses, so the logic exists once): Task missing (`not_found`) → `OutcomeDeleted`; Archived (`task_archived`; the API gives 409) → `OutcomeAlreadyCompleted`; already Completed (`changed == false`, no write) → `OutcomeAlreadyCompleted`; Project without a Final column (`no_final_column`) → `OutcomeNoFinalColumn`; else exactly the `completeTask` effect: end of the leftmost Final column (lowest Position), `completed_at = now`, `version + 1`, `updated_at = now`, positions dense (data-model.md) → `OutcomeDone`.
- `PostponeFromBot(ctx, id)`: Task missing → `OutcomeDeleted`; Completed or Archived → `OutcomeAlreadyCompleted`, no write; else `loc` = `s.ownerLocation(ctx)`, `tomorrow` = `tz.LocalToday(loc, now)` + 1 calendar day (`time.Parse("2006-01-02", today)` `.AddDate(0, 0, 1)`); `deadline_date = tomorrow`, `deadline_time` unchanged (NULL stays NULL; a Task without a Deadline gets a date-only Deadline tomorrow), `deadline_at = tz.DeadlineAt(tomorrow, deadline_time.String, loc).UnixMilli()` ("" while NULL), `deadline_set_at = now`. Write with 013's `UpdateTaskFields`, every other field copied from the `GetTask` row read in the same transaction (one `version + 1`, `updated_at = now`) → `OutcomePostponed` with `DeadlineTime` = the kept time or "". The new `deadline_at` gives new dedupe keys, so 025 re-arms the Reminders (P-16.5).

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `LineDone` | «✅ Выполнено» | P-16.4 |
| `LinePostponed` | «➡️ Перенесено на завтра» | brief §12.2 (date-only form of the P-16.4 line) |
| `LinePostponedAt` | «➡️ Перенесено на завтра, %s» | P-16.4 («…, 18:00») |
| `TextTaskDeleted` | «Задача удалена» | P-16.4 |
| `TextAlreadyCompleted` | «Уже выполнена» | P-16.4 |
| `TextNoFinalColumn` | «В проекте нет финальной колонки» | P-16.4 |
| `TextNoAccessButton` | «Нет доступа» | P-16.4 |

024's `TextNoAccess` («Это личный бот. Доступа нет.») stays for `/start` only; buttons use `TextNoAccessButton`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Bot task actions in `internal/httpapi` | 1–5 | AC-7, AC-8, AC-9 | 4 |
| B — `callback_query` handling | 6–12 | AC-1–AC-6 | 7 |

- After A: `(*Server).CompleteFromBot` and `PostponeFromBot` work on a real DB and `completeTask` behaves as before; nothing calls them yet; verify is green.
- After B: presses in Telegram complete and postpone Tasks and edit the message; verify is green; the Report is written.

## Steps

1. In `internal/telegram/service.go` add the types `OutcomeKind`, `ButtonOutcome` and `TaskActions` (Contracts).
2. In `internal/httpapi/task_moves.go` extract `completeTaskTx(ctx context.Context, q *store.Queries, taskID, now int64) (changed bool, err error)`: the transactional body of `CompleteTask`, returning the 006 `*Error` values for `not_found`, `task_archived` and `no_final_column`, and `changed == false` with a nil error when the Task is already Completed (no write). `CompleteTask` calls it inside `inTx` and ignores `changed`. If 013 already has an equivalent, adapt it and record its name under Decisions. Run `go tool task test:go:one PKG=./internal/httpapi RUN=TestCompleteTask` to prove no behavior change.
3. Create `internal/httpapi/bot_actions.go` with `CompleteFromBot` and `PostponeFromBot`: `not_found` → `OutcomeDeleted`, `task_archived` → `OutcomeAlreadyCompleted`, `no_final_column` → `OutcomeNoFinalColumn`, nil with `changed == false` → `OutcomeAlreadyCompleted`, nil with `changed == true` → `OutcomeDone`; any other error is returned.
4. Create `internal/httpapi/bot_actions_test.go` (`TestCompleteFromBot`, `TestPostponeFromBot`; harness `newTestAPI`, its fake clock and DB, fixtures `insertTask` / `readTask`).
5. Run the Verify lines of Part A.
6. Add the strings to `internal/telegram/texts.go`.
7. In `internal/telegram/service.go` add `SetTaskActions` and the handled set (`map[[2]int64]struct{}` plus a FIFO slice, guarded by the service mutex).
8. In `internal/telegram/telegramtest/fake.go` add `Calls []string` (every method appends its name), `Record(name string)` (appends under the mutex, for test doubles outside the fake), `AnswerErr error` (returned by `AnswerCallbackQuery`) and `EditErr error` (returned by `EditMessageText`).
9. Create `internal/telegram/callbacks.go` (`parseCallbackData(data string) (action string, taskID int64, ok bool)`, `handleCallback`, `outcomeLine(ButtonOutcome) string`); route `update.CallbackQuery != nil` to it in `internal/telegram/updates.go`.
10. Create `internal/telegram/callbacks_test.go`: a `fakeActions` type that calls `fake.Record("CompleteFromBot(42)")` (or `PostponeFromBot(42)`) and returns scripted outcomes; the service gets `SetSleep` with an instant sleep and a Linked chat 555 / user 777.
11. In `internal/app/handler.go`, inside `NewHandler` right after `httpapi.New(...)`, call `SetTaskActions(server)` on the 024 Telegram service the handler deps carry (e.g. `d.Services.Telegram`) when it is non-nil, so `serve` and the harness share the wiring; record the field name under Decisions (`internal/telegram` never imports `internal/httpapi`).
12. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

Linked chat 555, user 777; due message text `⚠️ Срок наступил: Починить кран на кухне\nДом · В работе` with one bold entity on the Title.

- AC-1: «Готово» from user 777 in chat 555: `fake.Calls` equals `[AnswerCallbackQuery, CompleteFromBot(42), EditMessageText]`; the edit has the text plus `\n\n✅ Выполнено`, the same entities, no parse mode and `reply_markup` `{"inline_keyboard":[]}`. Proof: `internal/telegram/callbacks_test.go` `TestCallbackDone`.
- AC-2: «На завтра» with outcome time «18:00» appends «➡️ Перенесено на завтра, 18:00»; with "" appends «➡️ Перенесено на завтра». Proof: `internal/telegram/callbacks_test.go` `TestCallbackPostpone`.
- AC-3: outcomes Deleted, AlreadyCompleted, NoFinalColumn append «Задача удалена», «Уже выполнена», «В проекте нет финальной колонки» and remove the keyboard. Proof: `internal/telegram/callbacks_test.go` `TestCallbackOutcomes`.
- AC-4: another user, another chat, or no Linked chat → one `AnswerCallbackQuery` with text «Нет доступа», no action call, no edit. Proof: `internal/telegram/callbacks_test.go` `TestCallbackAccess`.
- AC-5: two presses on the same message → one action call, one edit, two answers. Proof: `internal/telegram/callbacks_test.go` `TestCallbackDoublePress`.
- AC-6: data `v2:done:1`, `v1:done:x`, `v1:done:0`, `v1:archive:1` → one answer without text, nothing else; an answer error (`AnswerErr` "query is too old") still lets the action and the edit run; an edit error (`EditErr`) is logged and the message still counts as handled; an inaccessible message gets the action and no edit; a query without a message → one answer «Нет доступа», no action, no panic. Proof: `internal/telegram/callbacks_test.go` `TestCallbackEdgeCases`.
- AC-7: `CompleteFromBot` moves a Task of «Работа» to the end of «Готово» (not «Отменено»), sets `completed_at` = now and `version` + 1; a second call returns `OutcomeAlreadyCompleted` with `version` unchanged; Archived → `OutcomeAlreadyCompleted`; no Final column → `OutcomeNoFinalColumn`; unknown id → `OutcomeDeleted`. Proof: `internal/httpapi/bot_actions_test.go` `TestCompleteFromBot`.
- AC-8: Owner zone Europe/Moscow, now 2026-10-14T15:00:10Z, Deadline 2026-10-14 18:00 → 2026-10-15 18:00, `deadline_at` 2026-10-15T15:00:00Z, `deadline_set_at` = now, `version` + 1, outcome time «18:00»; at 2026-10-14T21:30:00Z (00:30 on 15 Oct local) → 2026-10-16; a date-only Task → tomorrow, date-only, outcome time ""; Completed → `OutcomeAlreadyCompleted`, unchanged; unknown id → `OutcomeDeleted`. Proof: `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot`.
- AC-9: the 013 task tests pass unchanged after Step 2. Proof: `internal/httpapi/task_moves_test.go` `TestCompleteTask` and `internal/httpapi/tasks_test.go` `TestUpdateTask`, run by the Part A Verify lines.

## Verify

Part A:

```
go tool task test:go:one PKG=./internal/httpapi RUN='TestCompleteFromBot|TestPostponeFromBot|TestCompleteTask|TestUpdateTask'
go tool task verify
```

Part B:

```
go tool task test:go:one PKG=./internal/telegram RUN=TestCallback
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `internal/telegram` does not import `internal/httpapi` (no cycle); the completion and Deadline logic exists once.
- No press from outside the Linked chat changes data.

## Notes for the worker

- A-11 orders: answer first, then apply, then edit. So the outcome appears as the appended line, not as a toast; only «Нет доступа» is answer text, because a foreign chat's message must not be edited. Record this reading of P-16.4 under Decisions.
- go-telegram/bot v1.27.0: `CallbackQuery.Message` is `models.MaybeInaccessibleMessage{Type, Message *Message, InaccessibleMessage *InaccessibleMessage}`; `Message.ID` is `int`; `Message.Text` is plain text and `Message.Entities` carries the formatting (UTF-16 offsets; appending text at the end keeps them valid). `ReplyMarkup` is `any` with `omitempty`: do not rely on leaving it out; pass an empty `InlineKeyboardMarkup` whose `InlineKeyboard` is a non-nil empty slice (a nil slice encodes as `null`), and assert the JSON in AC-1.
- `AnswerCallbackQuery` must be called for every query, or the button spinner runs until Telegram times out; Telegram returns 400 for queries older than about 15 s, which step 4 ignores.
- The duplicate guard is in memory on purpose: after the first edit the keyboard is gone, so only presses racing the edit or replays after a failed edit can repeat.
- "Tomorrow" is the Owner local date + 1 (A-9), not `deadline_date` + 1 and not the UTC date.
- Never call `time.Now()` (A-9); one fake clock in tests; close the DB in `t.Cleanup` (Windows).
- Work the Parts in order, one commit each; do not ask before starting them.
- `EditMessageText` waits for the 1.1 s spacing through `withSpacing` (024); `AnswerCallbackQuery` never waits, because A-11 answers first.
- Do not add a Deadline query: `UpdateTaskFields` already bumps `version` once; a second write in the same transaction would bump it twice.
- `«➡️ Перенесено на завтра»` without a time is approved copy (brief §12.2); no Decision is needed for it.
- Do not add Bot commands, new buttons or web UI here.

## Report

Two Parts, one commit each: Part A `44067af` (the Task logic behind the buttons) and Part B, the
commit that carries this Report (the press handling, the strings, the fake client and the wiring),
with the status `review`.

The brief names the design spec `.dsh/.state/design/026-bot-buttons.md`; the file does not exist. 026
changes no screen — only Bot messages — so there is no design frame to follow. The copy comes from
P-16.4 and, for the date-only Postpone line, from brief §12.2. The gap does not block the task; it is
recorded here as the brief asks.

### What changed, Part by Part

| Part | Commit | Content |
|---|---|---|
| A — Task logic in `internal/httpapi` | `44067af` | `internal/telegram/service.go`: `OutcomeKind`, `ButtonOutcome`, `TaskActions`. `internal/httpapi/task_moves.go`: `completeTaskTx`, the one transactional body of `CompleteTask`; `CompleteTask` calls it and ignores `changed`. `internal/httpapi/bot_actions.go`: `CompleteFromBot`, `PostponeFromBot`, `tomorrowOf`, `isProblem`. `internal/httpapi/bot_actions_test.go`: `TestCompleteFromBot` (AC-7), `TestPostponeFromBot` (AC-8) and `TestBotActionsWiring`. |
| B — `callback_query` handling | this commit | `internal/telegram/callbacks.go` (`parseCallbackData`, `callbackTarget`, `handleCallback`, `outcomeLine`, `editCallbackMessage`, `answerCallback`); `internal/telegram/callbacks_test.go` (AC-1–AC-6); `internal/telegram/texts.go` (the seven strings); `internal/telegram/service.go` (`SetTaskActions`, the handled set); `internal/telegram/updates.go` (the route); `internal/telegram/telegramtest/fake.go` (`Calls`, `Record`, `AnswerErr`, `EditErr`); `internal/app/handler.go` (the wiring). |

10 hand-written Go files (4 created, 6 modified) and no generated file, no migration and no new sqlc
query: `PostponeFromBot` writes through 013's `UpdateTaskFields`. The one file beyond the task file's
Files table is none; the task file and `docs/tasks/README.md` carry the Report and the status.

### Decisions

1. **The design spec gap** (above): the file named by the brief does not exist; 026 has no design
   frame and its copy is fully specified by P-16.4 and brief §12.2.
2. **`CompleteTask` now reads inside its transaction.** To lift the body into `completeTaskTx` with
   one `*store.Queries`, the three reads the old body did before `inTx` (`GetTask`, `GetColumn`,
   `GetLeftmostFinalColumn`) moved into the same transaction. The checks and their order do not
   change, and `TestCompleteTask` / `TestUpdateTask` pass unchanged (AC-9); a missing Task now opens
   and rolls back one transaction before the 404, which A-6 accepts.
3. **A `LinkedChat` read error fails closed.** P-16.4 accepts presses only from the Linked chat;
   if the link row cannot be read, the press gets one `AnswerCallbackQuery` «Нет доступа» (the
   spinner must stop, A-11), it is logged at warn, and nothing is applied or edited.
4. **The duplicate guard is checked before the action and recorded after the edit attempt.** It
   records a failed edit and an inaccessible message too (task file step 9), so a replay cannot apply
   the Task change twice; an action error is not recorded, so a button that keeps its keyboard can be
   pressed again (P-16.4).
5. **`isProblem` turns the shared handler's `*Error` codes into outcome lines.** `CompleteFromBot`
   reads the codes `not_found`, `task_archived` and `no_final_column` from the body it shares with
   `CompleteTask` instead of duplicating the checks.
6. **`tomorrowOf` follows the task file literally:** `tz.LocalToday` → `time.Parse` →
   `AddDate(0, 0, 1)`. The parse error is propagated although a `LocalToday` answer cannot fail the
   layout; keeping the error is the honest signature of the step.
7. **Postpone copies every other field from the `GetTask` row** (Title, Description, `search_text`,
   time, Estimate, Muted, checklist counts) into one `UpdateTaskFields`, so no field is lost and
   `version` grows by exactly one (task file «Do not add a Deadline query»).
8. **The Bot actions have no HTTP route**, so `bot_actions_test.go` builds a second `*httpapi.Server`
   over the one database and fake clock of `newTestAPI` and calls the methods as the Bot service does.
   `TestBotActionsWiring` then drives one press through `HandleUpdate` on the service that
   `app.NewHandler` built, which proves the Step 11 wiring itself.
9. **Answer and edit follow A-11's order:** the answer never waits for the 1.1 s spacing, the edit
   always goes through `withSpacing`, and an old-query answer error is logged at debug only.
10. **`TextNoAccess` stays the `/start` answer** (024); the button answer is the new
    `TextNoAccessButton` «Нет доступа», as the task file asks.

### Deviations from the task file

- The wiring sits in `newAPIHandler` of `internal/app/handler.go` rather than directly in
  `NewHandler`: `httpapi.New(...)` is called there, and the task file's rule is «right after
  `httpapi.New(...)`».
- Part B carries about 335 lines of tests that the 500-line budget of AGENTS.md does not count for;
  the task file itself assigns AC-1–AC-6 to this Part, and the commit stays inside its Files list.
  Part A has the same size (its two test types plus the extracted body).
- The first Part A `go tool task verify` hit a Windows `t.TempDir` cleanup flake
  («The directory is not empty») in two `TestUploadAttachment` subtests; a rerun was green. The same
  flake appeared once in `internal/telegram` and was green on the rerun. No test, cleanup or code
  changed for it, and the gate is green.

### Acceptance criteria — proof

| Criterion | Test | Independent oracle |
|---|---|---|
| AC-1 | `TestCallbackDone` | P-16.4 (the line, the buttons removed), A-11 (answer → apply → edit), P-16.3 due text and entities, the JSON shape of an empty keyboard |
| AC-2 | `TestCallbackPostpone` | P-16.4 «…, 18:00»; brief §12.2 «➡️ Перенесено на завтра» for a date-only Deadline |
| AC-3 | `TestCallbackOutcomes` | P-16.4 «Задача удалена», «Уже выполнена», «В проекте нет финальной колонки» |
| AC-4 | `TestCallbackAccess` | P-16.4 «Presses are accepted only from the Linked chat»; A-11 `from.id` and `message.chat.id` |
| AC-5 | `TestCallbackDoublePress` | The task file duplicate guard; A-11 (the edit removes the keyboard) |
| AC-6 | `TestCallbackEdgeCases` | A-11 callback data, answer-before-apply and the ignored old-query error; P-16.4 «Нет доступа» for a query without a message |
| AC-7 | `TestCompleteFromBot` | P-6 (leftmost Final column, end, `completed_at`), the tasks schema of `data-model.md`; the 013 body `completeTaskTx` is the same code |
| AC-8 | `TestPostponeFromBot` | P-7 / A-9 (Owner local tomorrow, `deadline_at`), `data-model.md` (`deadline_date`, `deadline_time`, `deadline_at`, `deadline_set_at`, `version`) |
| AC-9 | `TestCompleteTask`, `TestUpdateTask` unchanged | `api/openapi.yaml` `completeTask` and `updateTask`, unchanged by this task |

A test written together with the code is regression proof, not the acceptance proof: the table names
the independent document behind every criterion, and the reviewer on a different model is the second
oracle. `TestBotActionsWiring` covers the app wiring of Step 11.

`go tool task verify` passed on the Part B tree before this commit (gen:check, lint, Go and web tests,
build). The Part A and Part B Verify lines were run and passed.

### Screenshots

None: 026 has no visual criterion. The Bot messages are text and callback data; the web app shows the
changes on its next refetch (A-14.1).

### Follow-ups

- None in scope. 032 covers the Bot only indirectly (no e2e against Telegram), as the task file says.
