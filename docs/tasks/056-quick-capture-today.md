# 056 — Telegram quick capture and `/today`

## Context

Phase T (P-1) makes the Bot take input: a plain text message from the Linked chat creates a Task (P-26.1), and `/today` replies with today's Day plan and the Due today Tasks (P-26.2). Both replies are answers: they are sent while «Уведомления» is off (P-26, P-16.2 (T)). Quiet hours still apply, because P-16.2 covers every Bot message: inside the quiet window a reply arrives without sound.

What exists:

- 024: `internal/telegram/updates.go` `HandleUpdate` → `handleMessage` answers only `/start` in a private chat (`isStartCommand`, `startWithCode` through the query `LinkTelegramChat`, `startWithoutCode`) and ignores every other message (P-16.1).
- 025: `internal/reminders` builds the Digest from `ListDigestTasks`, `digestSections` and `digestItems` (`digest.go`), and `(*Engine).silent(settings, location)` in `deliver.go` sets `disable_notification` inside Quiet hours (`inQuietHours`). `internal/telegram/render.go` holds `digestLine`, `escapeTitle`, `projectLine`, the cut at 15 lines with `TextMore` and the 4096 loop.
- 026: `telegram.TaskActions` on `*httpapi.Server`, the press flow and the test double `fakeActions`.
- 054 C: `planstore.TodayPlan` and the Digest section «План на сегодня».
- 055: `resolveCaptureTarget` (`internal/httpapi/capture_target.go`), `OutMessage.Keyboard`, the button «В план на сегодня» and `PlanTodayFromBot`, and migration 00012 with `telegram_link.last_capture_message_id`.

This task adds the message routing, the pure parser `ParseCapture`, `CaptureFromBot` with the stored message guard (`telegram_link.last_capture_message_id`, data-model.md 00012), the capture reply, `/today` with `TodaySource` on the Reminders engine, `QuietSource` for the silent replies, and the wiring. It changes no HTTP operation and no schema. A-10, A-11 (planned text), ADR 0007 (no Bot message shows Tags).

## Goal

A plain message from the Linked chat becomes a Task at the capture target, and `/today` lists today's Day plan and Due today Tasks.

## Dependencies

- 055 is `done` (or its branch `task/055-reminder-buttons` exists), and through it 052, 054 and the v1 tasks 013, 024, 025 and 026. Assumed facts:
  - 055: `resolveCaptureTarget(ctx, q *store.Queries) (projectID, columnID *int64, err error)`; `telegram.Button{Text, Data, URL}` and `OutMessage{Text, Silent, Keyboard [][]Button}`; `ButtonOpen`, `TaskURLFormat`, `ButtonPlanToday` and `CallbackPlanToday` (`v1:plantoday:%d`) in `texts.go`; `TaskActions` with `CompleteFromBot`, `PostponeFromBot`, `MuteFromBot`, `PlanTodayFromBot`, `NextColumnFromBot`; `store.TelegramLink.LastCaptureMessageID` (`sql.NullInt64`).
  - 054 C: `planstore.Load(ctx, q, loc, now)` → `Inputs`, `planstore.TodayPlan(ctx, q, in)` (today's Day plan without Completed Tasks, in Day plan order, as the Digest uses it), and the Digest constant of «План на сегодня» (`TextPlanToday`).
  - 052: `ListTags` (`internal/db/queries/tags.sql`) answers each Tag's `id` and `name_key`; `InsertTaskTag` (`tasks.sql`).
  - 013: `CountColumnTasks`, `markdown.SearchText`, `markdown.CountChecklist`, and the `createTask` rule that a Task created in a Final column is Completed at once.
  - 024/025: `Service.LinkedChat`, `Service.Send` (spacing, URL fallback), `LinkTelegramChat`; `nextDate` and `digestSections(rows, now, today, tomorrow)` in `internal/reminders`.
  - Test helpers: `newTestAPIWithTelegram(t, fake)` in `internal/httpapi/harness_test.go` (the Bot service the app wires to the Server); `newEnv` in `internal/reminders/engine_test.go`; `newTestService` and `noWaitSleep` in the `internal/telegram` tests; `seed.Run` (028).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Message routing of `handleMessage`: commands, Linked-chat text, everything else ignored.
- `ParseCapture`; `TaskActions.CaptureFromBot` with the stored message guard; `RenderCaptured` and `TextNoProject`.
- `QuietSource` on `*reminders.Engine`; `TodaySource` and `TodayLists`; `RenderToday`; `/today` and `/today@<bot>`.
- The wiring in `internal/app/services.go`; the status words of the subsections this task builds.

## Out of scope

- The capture target and button settings — task 055.
- Photos, captions and other commands — later (P-1 Later).
- Any HTTP operation or web change — none; the web task of phase T only edits the settings.
- «Предлагаю на сегодня» and the Conflict line — tasks 058 and 062 (Digest only; `/today` keeps «План на сегодня»).

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/telegram/capture.go` | create | A | `Capture`, `ParseCapture` |
| `internal/telegram/capture_test.go` | create | A | `TestParseCapture`, `TestCaptureReply` |
| `internal/telegram/updates.go` | modify | A, B | routing: commands and Linked-chat text; then `/today` |
| `internal/telegram/updates_test.go` | modify | A, B | `TestCaptureRouting`; then `TestTodayCommand` |
| `internal/telegram/service.go` | modify | A, B | `CaptureOutcome`, `CaptureFromBot` in `TaskActions`, `QuietSource`, `SetQuietSource`; then `TodaySource`, `SetTodaySource` |
| `internal/telegram/texts.go` | modify | A, B | capture strings; then `/today` strings |
| `internal/telegram/render.go` | modify | A, B | `RenderCaptured`; then `RenderToday` |
| `internal/telegram/callbacks_test.go` | modify | A | `fakeActions.CaptureFromBot`, so the double keeps satisfying `TaskActions` |
| `internal/db/queries/tasks.sql` | modify | A | `InsertCapturedTask` |
| `internal/db/queries/telegram.sql` | modify | A | `SetLastCaptureMessageID`; `LinkTelegramChat` clears the id |
| `internal/httpapi/bot_actions.go` | modify | A | `CaptureFromBot` |
| `internal/httpapi/bot_actions_test.go` | modify | A | `TestCaptureFromBot` |
| `internal/reminders/deliver.go` | modify | A | `QuietNow` on `*Engine` |
| `internal/reminders/engine_test.go` | modify | A | `TestQuietNow` |
| `internal/app/services.go` | modify | A, B | `SetQuietSource(engine)`; then `SetTodaySource(engine)` |
| `internal/reminders/today.go` | create | B | `TodayLists` |
| `internal/reminders/today_test.go` | create | B | `TestTodayLists` |
| `docs/spec/architecture.md` | modify | B | status words of the quick capture and `/today` text |

Generated (do not edit): `internal/db/store/tasks.sql.go`, `internal/db/store/telegram.sql.go`.

## Contracts

### API

No HTTP operation changes and no block moves. A capture writes the Task the way `createTask` does (P-4, P-6: the end of the Column; Completed at once in a Final column), plus a Description and Tags.

### Database

No migration: 00012 (task 055) added `telegram_link.last_capture_message_id`.

| Name | Kind | Purpose |
|---|---|---|
| `InsertCapturedTask` (`tasks.sql`) | `:one` | `INSERT INTO tasks (project_id, column_id, position, title, description, search_text, checklist_total, checklist_done, completed_at, created_at, updated_at) VALUES (…) RETURNING id` |
| `SetLastCaptureMessageID` (`telegram.sql`) | `:exec` | `UPDATE telegram_link SET last_capture_message_id = ?, updated_at = ? WHERE id = 1` |
| `LinkTelegramChat` (`telegram.sql`) | modify | also sets `last_capture_message_id = NULL`: a new link starts a new message sequence (data-model.md 00012) |

### Routing (`handleMessage`, P-16.1, P-26.1, A-11)

1. Only a private chat with a sender, as in 024.
2. A text that starts with `/` is a command: `/start` or `/start@<bot>` → the 024 flow, unchanged; (Part B) `/today` or `/today@<bot>` → `/today`, from the Linked chat only (P-26.2); any other command → ignored, no reply.
3. Any other message with `Text != ""` whose `from.id == user_id` and `chat.id == chat_id` of the Linked chat → capture. Every other message is ignored (P-16.1). Photos, captions and other media carry no `Text` and are ignored (P-1).

### Parsing (`ParseCapture`, P-26.1)

`func ParseCapture(text string, tagKeys map[string]int64) Capture` with `Capture{Title, Description string; TagIDs []int64}`, pure. `tagKeys` maps `tags.name_key` to the Tag id.

1. The first line is the first line that holds a non-space character. A text without one gives the zero `Capture`, and the message is ignored.
2. The words of the first line are `strings.Fields(line)`. A word `#x` whose `strings.ToLower(x)` is a key of `tagKeys` attaches that Tag (once, in word order, at most 10, F-7) and leaves the Title. Every other word stays, an unknown `#word` too. A Tag name with a space never matches.
3. Title = the remaining words joined with one space. When that is empty, the first line trimmed, as typed (its Tags still attach). Then cut to 200 runes.
4. Description = the lines after the first line, joined with `\n`, trimmed.

### Capture (`CaptureFromBot`, P-26.1, data-model.md 00012)

`TaskActions.CaptureFromBot(ctx context.Context, messageID int64, text string) (CaptureOutcome, error)` with `CaptureOutcome{Kind CaptureKind; TaskID int64; Title, ProjectName, ColumnName string}` and the kinds `CaptureCreated`, `CaptureNoProject`, `CaptureRepeated`. On `*httpapi.Server`, in one `s.inTx`, `clock.Now()` once:

1. `GetTelegramLink`; `messageID <= last_capture_message_id` → `CaptureRepeated`, no write. Telegram redelivers unconfirmed updates after a crash, and message ids of one chat only grow, so the stored id keeps a redelivery from making a second Task, also after a restart.
2. `resolveCaptureTarget`; no Project → `SetLastCaptureMessageID(messageID)` and `CaptureNoProject` (a redelivery then gets no second answer).
3. `ListTags` → `tagKeys`; `ParseCapture`.
4. Insert with `InsertCapturedTask`: position = `CountColumnTasks(column)` (the end), `search_text = markdown.SearchText(title, description)`, the checklist counts of `markdown.CountChecklist(description)`, `completed_at = now` when the Column is Final, `created_at = updated_at = now`, `version` 1 (default); then one `InsertTaskTag` per Tag.
5. `SetLastCaptureMessageID(messageID)` → `CaptureCreated`.

The Telegram side answers: Created → `RenderCaptured`; NoProject → `TextNoProject`; Repeated → no reply. The reply goes through `Service.Send` to the Linked chat, with no «Уведомления» check (P-26) and with `Silent` from `QuietSource.QuietNow(ctx)`; an error of `QuietNow` is logged and the reply is sent with sound. The public URL comes from the settings row (`s.q.GetSettings`).

`RenderCaptured(outcome CaptureOutcome, publicURL string) OutMessage`: text `fmt.Sprintf(TextCaptured, escapeTitle(title))`, a line break, then `EscapeHTML(project) + TextSeparator + EscapeHTML(column)`; one keyboard row: the URL «Открыть» `<public URL>/tasks/<id>` (only with a public URL), then «В план на сегодня» `v1:plantoday:<id>` (055 handles the press).

`telegram.QuietSource` is `QuietNow(ctx context.Context) (bool, error)`; `(*Service).SetQuietSource` installs it. `(*reminders.Engine).QuietNow` (in `deliver.go`) reads the settings and the Owner location and answers the existing `silent(settings, location)` rule. `NewServices` wires `botService.SetQuietSource(engine)`. Callback answers and message edits are not new messages and stay as they are.

### `/today` (Part B, P-26.2)

- `telegram.TodaySource` is `TodayLists(ctx context.Context) (plan, dueToday []ReminderItem, today string, err error)`; `(*Service).SetTodaySource` installs it; `NewServices` wires `botService.SetTodaySource(engine)`.
- `(*reminders.Engine).TodayLists` in `internal/reminders/today.go`: the Owner location and today; `plan` = `planstore.TodayPlan`, mapped as the Digest section of 054 C maps it; `dueToday` = the `dueToday` part of `digestSections(ListDigestTasks(tomorrow), now, today, tomorrow)` through `digestItems`. It reads no «Уведомления» flag.
- `RenderToday(plan, dueToday []ReminderItem, today string) OutMessage`: the section `<b>План на сегодня</b>` with one `• <Title>` line per Task, and the section `<b>Сегодня срок</b>` with the Digest «Сегодня» line (`digestLine` timed: `• Title · Project`, plus ` · HH:mm` for a timed Deadline). An empty section is left out; one empty line between sections; at most 15 lines per section, then «и ещё N»; the 4096 loop of 025. Both empty → `TextNothingToday`. No keyboard: P-26.2 names no button. No line shows a Tag (ADR 0007).
- The reply is sent like the capture reply: no «Уведомления» check, silent inside Quiet hours.

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `TextCaptured` | «✅ Создана: <b>%s</b>» | P-26.1 «✅ Создана: <b>Title</b>» |
| `TextNoProject` | «Сначала создайте проект в microjira» | P-26.1 |
| `TextDueToday` | «Сегодня срок» | P-26.2 |
| `TextNothingToday` | «На сегодня ничего нет» | P-26.2 |

Reused: «План на сегодня» (054 C), `TextMore` «и ещё %d», `TextSeparator`, `ButtonOpen` «Открыть», `ButtonPlanToday` «В план на сегодня».

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — quick capture | 1–9 | AC-1, AC-2, AC-3 | 15 (≈ 500 lines) |
| B — `/today` | 10–15 | AC-4 | 9 (≈ 400 lines) |

Commits: `feat(telegram): quick capture from the Linked chat [task-056 part A]`, `feat(telegram): the /today command [task-056 part B]`.

- After A: a text from the Linked chat creates a Task and gets the reply, once per message id; `/today` is still ignored; verify is green.
- After B: `/today` replies with the two lists; verify is green; the Report is written.

## Steps

Part A — quick capture

1. Add `InsertCapturedTask` to `internal/db/queries/tasks.sql`, `SetLastCaptureMessageID` to `internal/db/queries/telegram.sql`, and the NULL to `LinkTelegramChat`; run `go tool task gen`.
2. Create `internal/telegram/capture.go` with `Capture` and `ParseCapture` (Contracts → Parsing).
3. In `internal/telegram/service.go` add `CaptureKind`, `CaptureOutcome`, `CaptureFromBot` in `TaskActions`, `QuietSource` and `SetQuietSource`; in `texts.go` add `TextCaptured` and `TextNoProject`; in `render.go` add `RenderCaptured`.
4. In `internal/telegram/updates.go` route the messages (Contracts → Routing, steps 1–3 without `/today`) and send the capture reply.
5. In `internal/httpapi/bot_actions.go` implement `CaptureFromBot` (Contracts → Capture).
6. In `internal/reminders/deliver.go` add `QuietNow`; in `internal/app/services.go` keep the engine in a variable and call `botService.SetQuietSource(engine)`.
7. In `internal/telegram/callbacks_test.go` give `fakeActions` a `CaptureFromBot` that records its call.
8. Tests: `TestParseCapture`, `TestCaptureReply` (`capture_test.go`); `TestCaptureRouting` (`updates_test.go`, with a fake `TaskActions` and a fake `QuietSource`); `TestCaptureFromBot` (`bot_actions_test.go`, through the service of `newTestAPIWithTelegram`; it installs a `reminders.Engine` over the harness DB and clock as the `QuietSource`); `TestQuietNow` (`engine_test.go`).
9. Run the Verify lines of Part A.

Part B — `/today`

10. In `internal/telegram/service.go` add `TodaySource` and `SetTodaySource`; in `texts.go` add `TextDueToday` and `TextNothingToday`; in `render.go` add `RenderToday`.
11. In `internal/telegram/updates.go` route `/today` and `/today@<bot>` from the Linked chat to `TodayLists` and send `RenderToday` (silent inside Quiet hours).
12. Create `internal/reminders/today.go` with `TodayLists`; in `internal/app/services.go` call `botService.SetTodaySource(engine)`.
13. Tests: `TestTodayLists` (`today_test.go`, on a seeded database); `TestTodayCommand` (`updates_test.go`, with a fake `TodaySource`).
14. In `docs/spec/architecture.md`, replace every mark `(phase T, planned: task 056)` with `(phase T, built: task 056)` and every `Status: planned (task 056 …)` with `Status: built (task 056)`.
15. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

Linked chat 555, user 777, Owner zone Europe/Moscow; the reference now of seed.md is Wed 2026-10-14 11:00 local; the public URL is `http://192.168.1.10:8080` where a case needs one.

- AC-1 (A): `ParseCapture("Купить хлеб #дом #нет\nмолоко 2 л", {дом})` → Title «Купить хлеб #нет», Description «молоко 2 л», Tags [дом]; `"#дом"` → Title «#дом», Tags [дом]; `"#Дом"` matches «дом»; a first line of 250 characters → its first 200 as the Title; 11 matching `#words` attach as F-7 says (option (a): the first 10 attach, the 11th stays in the Title). Oracle: P-26.1, F-7. Proof: `internal/telegram/capture_test.go` `TestParseCapture`.
- AC-2 (A): on a database seeded at the reference now, «Позвонить маме #дом» (message id 100) from 555/777 creates the Task «Позвонить маме» at Position 4, the end of «Сделать» of «Дом», with Tag «дом», an empty Description and `version` 1; the reply text is `✅ Создана: <b>Позвонить маме</b>` + `\n` + `Дом · Сделать`, with one row [«Открыть» `http://192.168.1.10:8080/tasks/<id>`, «В план на сегодня» `v1:plantoday:<id>`]; with `notifications_enabled` 0 the reply is still sent. With Quiet hours on 23:00–08:00, `QuietNow` is true at 23:30 local and false at 12:00, and a capture while it is true is sent with `disable_notification` true. Oracle: P-26.1, P-26, P-16.2 (Quiet hours), seed.md "Settings written by the command" (capture default). Proof: `internal/httpapi/bot_actions_test.go` `TestCaptureFromBot`, `internal/telegram/capture_test.go` `TestCaptureReply`, `internal/telegram/updates_test.go` `TestCaptureRouting`, `internal/reminders/engine_test.go` `TestQuietNow`.
- AC-3 (A): with no Project the reply is «Сначала создайте проект в microjira» and no Task exists; a text from user 777 in chat 556, or from user 778 in chat 555, creates nothing and gets no reply; `/help` creates nothing and gets no reply; the same message id twice gives one Task and one reply, also when the second delivery reaches a new `telegram.Service` over the same database (a restart); a lower message id creates nothing; after a new link through `/start <code>`, message id 1 is captured. Oracle: P-26.1, P-16.1, `docs/spec/data-model.md` Planned changes 00012 (`last_capture_message_id`). Proof: `internal/httpapi/bot_actions_test.go` `TestCaptureFromBot`, `internal/telegram/updates_test.go` `TestCaptureRouting`.
- AC-4 (B): on a database seeded at the reference now, `TodayLists` answers `plan` [Подготовить отчёт за квартал, Починить кран на кухне, Выбрать плитку для ванной] and `dueToday` [Починить кран на кухне (18:00), Созвон с подрядчиком], also with `notifications_enabled` 0. `/today` from 555/777 replies `<b>План на сегодня</b>` with those three `• ` lines, an empty line, `<b>Сегодня срок</b>`, «• Починить кран на кухне · Дом · 18:00» and «• Созвон с подрядчиком · Работа»; both lists empty → «На сегодня ничего нет»; 16 plan items → 15 lines and «и ещё 1»; `/today@microjira_home_bot` (the test Bot username) replies the same; `/today` from chat 556 gets no reply; inside Quiet hours the reply is silent. Oracle: seed.md "Digest and /today", P-26.2, P-26, P-16.2. Proof: `internal/reminders/today_test.go` `TestTodayLists`, `internal/telegram/updates_test.go` `TestTodayCommand`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/telegram RUN='TestParseCapture|TestCapture|TestCallback'
go tool task test:go:one PKG=./internal/httpapi RUN=TestCaptureFromBot
go tool task test:go:one PKG=./internal/reminders RUN=TestQuietNow
go tool task verify
```

Part B:

```
go tool task test:go:one PKG=./internal/reminders RUN=TestTodayLists
go tool task test:go:one PKG=./internal/telegram RUN=TestToday
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No migration and no contract change: `api/openapi.yaml`, `internal/apigen/` and `web/src/` are unchanged.
- `internal/telegram` imports neither `internal/httpapi` nor `internal/reminders`: the Task logic, the quiet rule and the lists reach it through `TaskActions`, `QuietSource` and `TodaySource`.
- No Bot reply shows a Tag (ADR 0007): the capture reply names only the Title, the Project and the Column.
- `docs/spec/architecture.md` says `built` in every mark that named task 056 as planned: `(phase T, built: task 056)` and `Status: built (task 056)`.

## Notes for the worker

- This task relies on F-7 (docs/spec/api-planned.md, "Open decisions"). The Owner settled it on 2026-10-24 with the "Used now" option, as this file states it.
- Never call `time.Now()` (A-9); one fake clock in tests; the Owner zone and "today" come from `tz.LoadOwnerLocation` and `tz.LocalToday`. Close every DB handle in `t.Cleanup` (Windows).
- The guard read and the write of `CaptureFromBot` are one transaction (`BEGIN IMMEDIATE`, A-6), so two deliveries of one update cannot both pass it. The 026 duplicate guard stays in memory; it covers presses, not messages.
- go-telegram/bot: `Message.ID` is `int`; pass it as `int64`. A photo with a caption has an empty `Text`.
- `TaskActions` grows by `CaptureFromBot`, so `fakeActions` in `callbacks_test.go` must gain it in the same Part, or the package does not compile.
- The capture reply escapes the Title, the Project and the Column (HTML parse mode, A-11); the Task row stores the Title as typed.
- No block moves from `docs/spec/api-planned.md` in this task.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A — quick capture (`bcb1684`):

- `internal/db/queries/tasks.sql`: `InsertCapturedTask`. `internal/db/queries/telegram.sql`: `SetLastCaptureMessageID`, and `LinkTelegramChat` sets `last_capture_message_id = NULL`. The store code is regenerated.
- `internal/telegram/capture.go`: `Capture` and the pure `ParseCapture` (Contracts → Parsing, F-7 (a)).
- `internal/telegram/service.go`: `CaptureKind` (`CaptureCreated`, `CaptureNoProject`, `CaptureRepeated`), `CaptureOutcome`, `CaptureFromBot` in `TaskActions`, `QuietSource`, `SetQuietSource` and the `quietNow` helper (a nil source or an error gives a reply with sound; the error is logged).
- `internal/telegram/updates.go`: `handleMessage` routes commands (`handleCommand`: `/start` unchanged, other commands ignored) and texts from the Linked chat and its user (`fromLinkedChat`) to `capture`. The reply goes through `answer` → `Service.Send` with `Silent` from `QuietSource`. There is no «Уведомления» check. The public URL comes from `GetSettings`.
- `internal/telegram/texts.go`: `TextCaptured`, `TextNoProject`. `internal/telegram/render.go`: `RenderCaptured`.
- `internal/httpapi/bot_actions.go`: `CaptureFromBot` runs one `inTx` and reads the clock once. Its steps: the guard on `last_capture_message_id`, `resolveCaptureTarget`, `ListTags` → `ParseCapture`, `InsertCapturedTask` at `CountColumnTasks`, the Description checklist counts and `search_text`, `completed_at` for a Final column, one `InsertTaskTag` per Tag, then `SetLastCaptureMessageID`.
- `internal/reminders/deliver.go`: `(*Engine).QuietNow` over the existing `silent` rule. `internal/app/services.go` keeps the engine in a variable and calls `botService.SetQuietSource(engine)`.
- `internal/telegram/callbacks_test.go`: `fakeActions.CaptureFromBot` records `CaptureFromBot(<id>, "<text>")`.

Part B — `/today`:

- `internal/telegram/service.go`: `TodaySource`, `SetTodaySource`. `internal/telegram/texts.go`: `TextDueToday`, `TextNothingToday`.
- `internal/telegram/render.go`: `RenderToday`. The section code of the Digest is now shared: `digestSection`, `fitSections` (the 15-line start and the 4096 loop) and `renderSections`. `RenderDigest` builds its four sections with them, and its output is unchanged (the 025/054 Digest tests pass unchanged).
- `internal/telegram/updates.go`: `/today` and `/today@<bot>` (`isTodayCommand`) from the Linked chat and its user → `replyToday` → `RenderToday`, sent through `answer`.
- `internal/reminders/today.go`: `(*Engine).TodayLists`. `plan` = `planstore.TodayPlan` through `planItems`. `dueToday` = the `dueToday` part of `digestSections(ListDigestTasks(tomorrow), …)` through `digestItems`. It reads no «Уведомления» flag.
- `internal/app/services.go`: `botService.SetTodaySource(engine)`.
- `docs/spec/architecture.md`: the four marks `(phase T, planned: task 056)` now say `(phase T, built: task 056)`. No `Status: planned (task 056 …)` mark existed.

No HTTP operation, no migration, no web change: `api/openapi.yaml`, `internal/apigen/` and `web/src/` are unchanged. `internal/telegram` imports neither `internal/httpapi` nor `internal/reminders`.

### Decisions

- A message is a command when its first word (`strings.Fields`) starts with `/`. 024 found `/start` the same way, so a leading space before `/start` still links.
- `/today` is answered only when both `chat.id` and `from.id` match the link row, the same check as the capture. A message from the Linked chat by another user gets no reply.
- A text without a non-space character is ignored in `handleMessage` before `CaptureFromBot`. As a guard, `CaptureFromBot` answers `CaptureRepeated` (no write, no reply) when the parsed Title is empty.
- If the capture target has a Project but no Column (the guard branch of `resolveCaptureTarget`, P-3 makes it impossible), `CaptureFromBot` returns an error. The message id stays unstored and nothing is sent; the Bot logs the error.
- A repeated matching `#tag` also leaves the Title and attaches once. A repeat does not count towards the 10 of F-7; the 11th different matching Tag stays in the Title.
- The Description is the lines after the first line that holds a character. Blank lines before that first line belong to neither part.
- `CaptureFromBot` reads `GetTelegramLink` inside the transaction. The row always exists on this path, because `fromLinkedChat` ensured it.

### Deviations

- Part B adds `TestTodayWiring` to `internal/httpapi/bot_actions_test.go`. The Files table names that file for Part A only. The test keeps the Bot service that `NewServices` built (only its client is the fake) and proves the `SetQuietSource`/`SetTodaySource` wiring end to end. `newTestAPIWithTelegram` replaces that service, so no other test reaches the wiring.
- Size: Part A ≈ 470 hand-written production lines in 12 files, ≈ 760 test lines. Part B ≈ 190 production lines in 7 files, ≈ 330 test lines. No commit is near 1 000 production lines.

### Follow-ups

- None required. `UnlinkTelegram` leaves `last_capture_message_id` in place. This is harmless: no message is captured while unlinked, and the next `LinkTelegramChat` clears the id.

### Acceptance criteria and oracles

The task-reviewer runs on the same model as this session, so it is not an oracle here. Each criterion names its independent oracle, and the test named with it is the regression pin.

- AC-1: the Owner. The P-26.1 parsing rules and F-7 (a), which the Owner settled on 2026-10-24 (`docs/spec/api-planned.md`, "Open decisions"). The expected values are those of the AC text. Pin: `internal/telegram/capture_test.go` `TestParseCapture`. Its cases: the AC message, `#дом` alone, `#Дом`, 250 → 200 runes, 11 matching Tags → 10 attach and `#t10` stays, plus repeats, blank leading lines, a Tag name with a space, a bare `#` and whitespace-only text.
- AC-2: `docs/spec/seed.md` "Settings written by the command". The capture default resolves to «Дом» · «Сделать», whose 4 seeded Tasks put the new Task at Position 4, and Quiet hours are on, 23:00–08:00. `docs/spec/data-model.md` gives `version` default 1. The reply copy and the keyboard come from the Owner's P-26.1, and «Уведомления» is ignored per P-26. Pins: `internal/httpapi/bot_actions_test.go` `TestCaptureFromBot` ("the AC-2 message": Task, Tag, reply text, keyboard JSON, sent with `notifications_enabled` 0, silent at 23:30), `internal/telegram/capture_test.go` `TestCaptureReply`, `internal/telegram/updates_test.go` `TestCaptureRouting` and `internal/reminders/engine_test.go` `TestQuietNow` (23:30 true, 12:00 false, off false).
- AC-3: `docs/spec/data-model.md` Planned changes 00012 (`telegram_link.last_capture_message_id`, cleared by a new link), and the Owner's P-26.1 and P-16.1. Pins: `TestCaptureFromBot` ("no project", "a redelivery, a restart and a lower id" with a second `telegram.Service` over the same database, "other chats, other users and commands", "a new link starts a new sequence" through `/start <code>`) and `TestCaptureRouting` ("everything else is ignored": 556/777, 555/778, `/help`, `/help@bot`, `/startx`, whitespace, a photo with a caption, a group).
- AC-4: `docs/spec/seed.md` "Digest and /today": «План на сегодня» lists «Подготовить отчёт за квартал», «Починить кран на кухне» and «Выбрать плитку для ванной»; «Сегодня срок» lists «Починить кран на кухне» and «Созвон с подрядчиком», as also in the Agenda «Сегодня» (18:00, no time). The format comes from the Owner's P-26.2, P-26 and P-16.2. Pins: `internal/reminders/today_test.go` `TestTodayLists` (seeded, with «Уведомления» on and off; a passed timed Deadline of today counts as Overdue, not Due today) and `internal/telegram/updates_test.go` `TestTodayCommand`. Its cases: the exact reply for `/today` and `/today@microjira_home_bot`, «На сегодня ничего нет», 16 → 15 lines + «и ещё 1», the 4096 cut, silent in Quiet hours, no reply to chat 556, user 778, a group or `/todayx`. `TestTodayWiring` adds the seeded reply through the services that `NewServices` wires.

Visual criteria: none. The task changes only Bot messages and no UI, so there are no screenshots.

### Verify

Part A and Part B: every `go tool task` line of `## Verify` passes, `go tool task verify` included.
