# 055 — Reminder buttons from the settings

## Context

Phase T (P-1) lets the Owner choose the buttons of each Reminder kind (P-16.3 (T), P-26.3: up to 6 of 8 buttons per kind, shown 2 per row) and adds five buttons with their result lines (P-16.4 (T)). It also adds the setting «Задачи из Telegram», the target of quick capture (P-26.1, P-18 (T)); task 056 writes the capture itself.

What exists:

- 025 renders the before and due Reminders in `internal/telegram/render.go` (`RenderBefore`, `RenderDue`, `reminderMessage`: «Готово» only while the Project has a Final column, «На завтра» only on a due Reminder, the URL «Открыть» only with a public URL). It sends them through `Service.Send` in `internal/telegram/send.go`: `keyboard(callbacks, urls)` builds one row, and `sendWithTextLinks` resends a 400 without the URL buttons (P-16.5). `internal/reminders/engine.go` `reminderMessage` picks the renderer, and `internal/reminders/plan.go` carries `candidate.HasFinalColumn` from `ListReminderCandidates`.
- 026 handles presses in `internal/telegram/callbacks.go`: `parseCallbackData` accepts `done` and `postpone`, `handleCallback` runs the A-11 order, and `outcomeLine` words the result. The Task logic is `telegram.TaskActions`, implemented on `*httpapi.Server` in `internal/httpapi/bot_actions.go` (`CompleteFromBot` over `completeTaskTx`, `PostponeFromBot` over `UpdateTaskFields`).
- 009 owns the settings row in `internal/httpapi/settings.go` (`mergeSettings`, `anySettingsField`, `toAPISettings`). 054 C made `telegram.RenderDigest` take a `DigestData`.

This task adds migration 00012 with every phase T column (`telegram_link.last_capture_message_id` included; 056 is its first user), the capture target and button settings, keyboards in rows of 2, and the five new buttons. It follows A-7 (the planned contract rules of `docs/spec/api-planned.md`), A-9, A-10, A-11 and ADR 0004.

## Goal

The Owner's «Кнопки в напоминаниях» decide every Reminder keyboard, the five new buttons act and answer with their P-16.4 lines, and the capture target is a resolved setting.

## Dependencies

- 054 is `done` (or its branch `task/054-day-plan-read` exists), and through it 051–053 and the v1 tasks 009, 013, 024, 025 and 026. Assumed facts:
  - The 025/026 names above, as in the code; `fakeActions` in `internal/telegram/callbacks_test.go` implements `TaskActions` for the 026 tests.
  - `formatDeadline(date, timeOrEmpty, today string) string` in `internal/telegram/render.go` gives the P-7 label in lower case: «сегодня, 19:00», «завтра», «21 окт.».
  - `moveTaskRow(ctx, q, row store.Task, target store.Column, body apigen.MoveTaskRequest, now int64) error` in `internal/httpapi/task_moves.go` (013): it places the Task, renumbers both Columns, applies `completionOnMove` (P-6) and bumps `version`.
  - `ListProjects` (sidebar order), `ListColumnsByProject` (Position order) and `GetColumn` exist; `store.Column.IsPool` comes from 053 A.
  - `UpdateTaskFieldsParams` carries `Importance` (052 B) and `PlanDate` (053 A), and `PostponeFromBot` copies both from the row.
  - `SetTaskPlanDate` (054 B, `internal/db/queries/plan.sql`) writes `plan_date = ?, version = version + 1, updated_at = ?`.
  - `telegram.RenderDigest(DigestData)` (054 C) still attaches «Открыть «Сроки»» as a URL button.
  - The harness `newTestAPI(t)` (`a.db`, `a.clock`, `a.dataDir`) and `seed.Run(ctx, db, root, clk)` (028).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00012; blocks T/1…T/6; the settings fields `telegramCaptureProjectId`, `telegramCaptureColumnId`, `reminderButtonsBefore`, `reminderButtonsDue`, their checks, and the one capture target resolver.
- Keyboards: `OutMessage.Keyboard [][]Button`, `Button.URL`, renderers that take the button list, rows of 2, the hidden-at-send rules, the URL fallback for mixed rows, `has_next_column`.
- Callback actions `hour`, `week`, `mute`, `plantoday`, `next`; the `TaskActions` methods `PostponeFromBot(step)`, `MuteFromBot`, `PlanTodayFromBot`, `NextColumnFromBot`; their result lines.
- The status words of the subsections this task builds.

## Out of scope

- Quick capture, `/today`, the capture reply and the use of `telegram_link.last_capture_message_id` — task 056.
- The Settings UI of «Задачи из Telegram» and «Кнопки в напоминаниях» — the web task of phase T.
- «Принять план» and «Открыть план» in the Digest — task 058.
- The kind of a Final column in «Готово» and «В следующую колонку» (the cancellation line) — task 059.
- The Recurrence copy behind «Готово» and «В следующую колонку» — task 057.
- Moving the "Always sent" fields into `required` — the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00012_telegram_settings.sql` | create | A | the phase T columns |
| `internal/db/queries/settings.sql` | modify | A | `UpdateSettings` writes the three new settings columns |
| `api/openapi.yaml` | modify | A | blocks T/1…T/6 |
| `docs/spec/api-planned.md` | modify | A | the moved blocks leave their heading and one line |
| `internal/httpapi/capture_target.go` | create | A | `resolveCaptureTarget`, shared with 056 |
| `internal/httpapi/settings.go` | modify | A | the new fields in `mergeSettings`, `anySettingsField`, `toAPISettings`; list ↔ TEXT; `duplicate`; 404 |
| `internal/httpapi/settings_test.go` | modify | A | AC-1, AC-2 |
| `internal/telegram/service.go` | modify | B, C | `Button.URL`, `OutMessage.Keyboard`; then `PostponeStep`, the outcome kinds, `ButtonOutcome`, `TaskActions` |
| `internal/telegram/send.go` | modify | B | `keyboard(rows)`, the fallback for mixed rows, `SendTest` |
| `internal/telegram/send_test.go` | modify | B | AC-3, send half |
| `internal/telegram/render.go` | modify | B | `ReminderButton`, `ReminderItem.HasNextColumn`, renderers take the list, rows of 2, `RenderDigest` keyboard |
| `internal/telegram/render_test.go` | modify | B | AC-3, render half |
| `internal/telegram/texts.go` | modify | B, C | labels and callback formats; then the result lines |
| `internal/db/queries/reminders.sql` | modify | B | `has_next_column` in `ListReminderCandidates` and `GetReminderTask` |
| `internal/reminders/plan.go` | modify | B | `candidate.HasNextColumn` |
| `internal/reminders/engine.go` | modify | B | `reminderMessage` passes the two button lists |
| `internal/reminders/engine_test.go` | modify | B | AC-3, engine half |
| `internal/telegram/callbacks.go` | modify | C | the new actions, `outcomeLine` |
| `internal/telegram/callbacks_test.go` | modify | C | `fakeActions` methods; AC-4–AC-6, Bot half |
| `internal/httpapi/bot_actions.go` | modify | C | `PostponeFromBot(step)`, `MuteFromBot`, `PlanTodayFromBot`, `NextColumnFromBot` |
| `internal/httpapi/bot_actions_test.go` | modify | C | AC-4–AC-6 |
| `docs/spec/data-model.md` | modify | C | status word of 00012 |
| `docs/spec/architecture.md` | modify | C | status words of the phase T Reminder and button text |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/settings.sql.go`, `internal/db/store/telegram.sql.go`, `internal/db/store/reminders.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks T/1…T/6 of `docs/spec/api-planned.md` (Phase T, Task 055 Part A) into `api/openapi.yaml`, each at the place its heading names, in the listed order. Each block leaves its heading line and the one line "Moved into `api/openapi.yaml` by task 055 Part A." in `api-planned.md`. The blocks add:

- schema `ReminderButton`: `done`, `tomorrow`, `plus_hour`, `week`, `mute`, `plan_today`, `next_column`, `open` (T/1);
- `Settings.telegramCaptureProjectId` and `Settings.telegramCaptureColumnId` (nullable int64: the resolved target, `null` when no Project exists), `Settings.reminderButtonsBefore` and `Settings.reminderButtonsDue` (`ReminderButton[]` in order); always sent, optional in the schema until the contract close (T/2);
- `SettingsPatch.telegramCaptureColumnId` (clearable, `nullable.Nullable[int64]`; `null` returns to the default) and `SettingsPatch.reminderButtonsBefore` / `reminderButtonsDue` (`maxItems: 6`) (T/3);
- one sentence each in the descriptions of `getSettings` and `updateSettings`, with their new `Rules:` lines (T/4, T/5), and the `404` response of `updateSettings` (T/6).

No new operation and no new error code: an unknown Column is 404 `not_found`, a repeated button is the field code `duplicate`, 7 buttons are `too_long` and an unknown id is `invalid_format` from the validator.

### Database

Migration `internal/db/migrations/00012_telegram_settings.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00012, copied verbatim below `-- +goose Up`: `settings.capture_column_id` (`REFERENCES columns(id) ON DELETE SET NULL`), `settings.reminder_buttons_before` (default `'done,open'`), `settings.reminder_buttons_due` (default `'done,tomorrow,open'`) and `telegram_link.last_capture_message_id`. Phase T has this one migration.

| Name | Kind | Purpose |
|---|---|---|
| `UpdateSettings` (`settings.sql`) | `:exec`, modify | also writes `capture_column_id`, `reminder_buttons_before`, `reminder_buttons_due` |
| `ListReminderCandidates`, `GetReminderTask` (`reminders.sql`) | modify | add `CAST(EXISTS (SELECT 1 FROM columns AS n WHERE n.project_id = t.project_id AND n.position > c.position) AS INTEGER) AS has_next_column` |

The resolver uses the existing reads `GetSettings`, `GetColumn`, `ListProjects` and `ListColumnsByProject`.

### Settings rules (Part A)

- Capture target (P-26.1): `resolveCaptureTarget(ctx context.Context, q *store.Queries) (projectID, columnID *int64, err error)` in `internal/httpapi/capture_target.go`. When `settings.capture_column_id` is set: that Column and its Project. Else the Project at Position 0 of `ListProjects`: its Pool column, else its Column at Position 0. No Project: both nil. `getSettings`, the answer of `updateSettings` and the capture of 056 use this one function. A deleted chosen Column becomes NULL through `ON DELETE SET NULL`, so the default applies without code.
- `telegramCaptureColumnId` in a PATCH: a number is read with `GetColumn` inside the settings transaction; no row → 404 `not_found` and nothing is written; `null` → `capture_column_id = NULL`; absent → unchanged.
- Button lists are stored as the ids joined with `,` in list order; `''` means no button (0 buttons are allowed: "up to 6"). On read, `''` gives `[]` (not `[""]`), any other value is split on `,`. A PATCH list that names one id twice → 400 field code `duplicate` on `reminderButtonsBefore` or `reminderButtonsDue`, reported together with the other field errors of the request.
- `anySettingsField` counts the three new fields; `mergeSettings` keeps the stored value of every field the PATCH leaves out.

### Keyboards (Part B, P-16.3 (T), P-16.4, P-26.3, A-11)

- `internal/telegram/service.go`: `Button{Text, Data, URL string}` with exactly one of `Data` (callback) and `URL`; `OutMessage{Text string; Silent bool; Keyboard [][]Button}` replaces `CallbackButtons` and `URLButtons`.
- `keyboard(rows [][]Button)` builds the rows as given; no row means no keyboard.
- `Send` falls back when Telegram answers 400 and the keyboard holds a URL button (P-16.5): it drops every URL button, re-flows the other buttons 2 per row in their order, appends each URL as escaped text (`"\n\n" + URL`, as `sendWithTextLinks` does now) and sends once more. `SendTest` and `RenderDigest` put their one URL button «Открыть «Сроки»» into `Keyboard`; their text does not change.
- `telegram.ReminderButton` is a string type with the 8 ids of block T/1; `ReminderItem` gains `HasNextColumn bool`.
- `RenderBefore(it, buttons []ReminderButton, leadMinutes, today, publicURL)` and `RenderDue(it, buttons, today, publicURL)`: one button per id, in list order. A button hidden at send time is skipped: `done` without `HasFinalColumn`, `next_column` without `HasNextColumn`, `open` without a public URL (P-16.4). The rest form rows of 2 in that order, so a hidden button leaves no hole.

| Id | Label | Data |
|---|---|---|
| `done` | `ButtonDone` «Готово» | `CallbackDone` `v1:done:%d` (026) |
| `tomorrow` | `ButtonTomorrow` «На завтра» | `CallbackPostpone` `v1:postpone:%d` (026) |
| `plus_hour` | `ButtonPlusHour` «Через 1 ч» | `CallbackHour` `v1:hour:%d` |
| `week` | `ButtonWeek` «Через неделю» | `CallbackWeek` `v1:week:%d` |
| `mute` | `ButtonMute` «Не напоминать» | `CallbackMute` `v1:mute:%d` |
| `plan_today` | `ButtonPlanToday` «В план на сегодня» | `CallbackPlanToday` `v1:plantoday:%d` |
| `next_column` | `ButtonNextColumn` «В следующую колонку» | `CallbackNextColumn` `v1:next:%d` |
| `open` | `ButtonOpen` «Открыть» | URL `TaskURLFormat` `%s/tasks/%d` (025) |

- `internal/reminders/engine.go` `reminderMessage` passes `settings.reminder_buttons_before` to a before Reminder and `settings.reminder_buttons_due` to a due one: split on `,`, an id outside the 8 is skipped and logged at warn. `candidate.HasNextColumn` comes from `has_next_column`.
- With the defaults the keyboards hold the 025/026 buttons in the same order: before [«Готово», «Открыть»]; due [«Готово», «На завтра»], [«Открыть»].

### Button actions (Part C, P-16.4 (T), A-11)

`parseCallbackData` accepts `v1:<action>:<taskId>` with the actions `done`, `postpone`, `hour`, `week`, `mute`, `plantoday`, `next` and a positive base-10 id. The 026 press flow (access check, answer first, duplicate guard, edit with the line appended and the keyboard removed, «Нет доступа») does not change. Old messages that carry `v1:done` or `v1:postpone` stay valid.

Types in `internal/telegram/service.go`:

```go
type PostponeStep int

const (
	PostponeTomorrow PostponeStep = iota + 1
	PostponeHour
	PostponeWeek
)

// New OutcomeKind values after the five of 026: OutcomeMuted, OutcomePlanned,
// OutcomeMoved, OutcomeLastColumn.

type ButtonOutcome struct {
	Kind         OutcomeKind
	DeadlineDate string // the new local date of a Postpone
	DeadlineTime string // the new local time of a Postpone, "" when date-only
	Today        string // the Owner's local date at the press
	ColumnName   string // the target Column of OutcomeMoved
}

type TaskActions interface {
	CompleteFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	PostponeFromBot(ctx context.Context, taskID int64, step PostponeStep) (ButtonOutcome, error)
	MuteFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	PlanTodayFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	NextColumnFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
}
```

Task logic in `internal/httpapi/bot_actions.go`. Each method reads the Owner location before its transaction (A-9), calls `clock.Now()` once and runs in one `s.inTx`:

- First the press rule of 026, now for every Task button (P-16.4, "Other outcomes"): no Task → `OutcomeDeleted`; a Completed or Archived Task → `OutcomeAlreadyCompleted`, no write.
- `PostponeFromBot(step)`:
  - `PostponeTomorrow`: as 026 (the Owner's tomorrow, the time kept; a Task without a Deadline gets tomorrow, date-only).
  - `PostponeWeek`: the Owner's today + 7 days (the P-7 preset «Через неделю»), the time kept; a Task without a Deadline gets that date, date-only.
  - `PostponeHour` (P-16.4 phase T: "moves a timed Deadline one hour later"): `deadline_at` + 60 minutes, then the local date and time of that moment in the Owner zone; `deadline_at` is recomputed with `tz.DeadlineAt` from the new pair. So 23:30 becomes 00:30 of the next date, DST-safe. A Task whose Deadline has no time, or no Deadline at all: F-9.
  - Every step writes through `UpdateTaskFields` with every other column copied from the row: one `version + 1`, `updated_at = now`, `deadline_set_at = now` (the Reminders re-arm, P-16.5). Outcome `OutcomePostponed{DeadlineDate, DeadlineTime, Today}`.
- `MuteFromBot`: `muted = 1` through `UpdateTaskFields`, every other column copied → `OutcomeMuted`. An already Muted Task → `OutcomeMuted`, no write.
- `PlanTodayFromBot`: `SetTaskPlanDate(today)` (one `version + 1`) → `OutcomePlanned`. A Plan date that is already today → `OutcomePlanned`, no write.
- `NextColumnFromBot`: the Column right of the Task's own is the first Column of `ListColumnsByProject` with a higher Position. None → `OutcomeLastColumn`, no write. Else `moveTaskRow` with `apigen.MoveTaskRequest{ColumnId: next.ID, Placement: apigen.PlacementEnd}` (the end of that Column, P-6 effects) → `OutcomeDone` when the target is Final, else `OutcomeMoved{ColumnName: next.Name}`.

`outcomeLine`: Postponed → `fmt.Sprintf(LinePostponedTo, formatDeadline(DeadlineDate, DeadlineTime, Today))`; Muted → `LineMuted`; Planned → `LinePlanned`; Moved → `fmt.Sprintf(LineMovedTo, ColumnName)`; LastColumn → `TextLastColumn`; the 026 outcomes unchanged. The edit sends no parse mode (026), so the Column name goes into the line as it is, not escaped.

### Strings (`internal/telegram/texts.go`)

| Constant | Text | Source |
|---|---|---|
| `ButtonPlusHour` | «Через 1 ч» | P-26.3 |
| `ButtonWeek` | «Через неделю» | P-26.3 |
| `ButtonMute` | «Не напоминать» | P-26.3 |
| `ButtonPlanToday` | «В план на сегодня» | P-26.3 |
| `ButtonNextColumn` | «В следующую колонку» | P-26.3 |
| `LinePostponedTo` | «➡️ Перенесено на %s» | P-16.4 (T) «➡️ Перенесено на <new Deadline>»; replaces `LinePostponed` and `LinePostponedAt` |
| `LineMuted` | «🔕 Напоминания выключены» | P-16.4 (T) |
| `LinePlanned` | «📅 Добавлено в план на сегодня» | P-16.4 (T) |
| `LineMovedTo` | «➡️ Перемещено в колонку «%s»» | P-16.4 (T) |
| `TextLastColumn` | «Задача уже в последней колонке» | P-16.4 (T) |

`LinePostponedTo` with `formatDeadline` reproduces the 026 lines «➡️ Перенесено на завтра, 18:00» and «➡️ Перенесено на завтра» byte for byte.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — settings | 1–7 | AC-1, AC-2 | 7 (≈ 380 lines; the moved YAML not counted) |
| B — keyboards | 8–13 | AC-3 | 10 (≈ 500 lines) |
| C — new button actions | 14–20 | AC-4, AC-5, AC-6 | 8 (≈ 500 lines) |

Commits: `feat(settings): capture target and Reminder button settings [task-055 part A]`, `feat(telegram): Reminder keyboards from the button settings [task-055 part B]`, `feat(telegram): five new Reminder buttons [task-055 part C]`.

- After A: the settings answer and store the capture target and the two button lists; Reminders still send the 025/026 buttons; verify is green.
- After B: every Reminder keyboard follows the settings, 2 per row; the new buttons render, and a press on one of them gets only the empty answer; verify is green.
- After C: the five new buttons act and append their lines; verify is green; the Report is written.

## Steps

Part A — settings

1. Create `internal/db/migrations/00012_telegram_settings.sql`: line 1 `-- +goose Up`, then the 00012 block of `docs/spec/data-model.md`, Planned changes, verbatim.
2. Move blocks T/1…T/6 from `docs/spec/api-planned.md` into `api/openapi.yaml` (Contracts → API), leaving each heading and its "Moved into …" line.
3. Extend `UpdateSettings` in `internal/db/queries/settings.sql`; run `go tool task gen`.
4. Create `internal/httpapi/capture_target.go` with `resolveCaptureTarget` (Contracts → Settings rules).
5. In `internal/httpapi/settings.go`: `toAPISettings` takes the resolved target and the two lists (every field set, the lists as non-nil slices); `GetSettings` and the answer of `UpdateSettings` resolve the target; add the list ↔ TEXT helpers, the `duplicate` check, the 404 inside the `mergeSettings` transaction and the three fields in `anySettingsField`.
6. In `internal/httpapi/settings_test.go` add the AC-1 case (seed the harness database with `seed.Run`) and the AC-2 cases.
7. Run the Verify lines of Part A.

Part B — keyboards

8. Change `Button` and `OutMessage` in `internal/telegram/service.go`; adapt `keyboard`, `Send`, `sendWithTextLinks` and `SendTest` in `internal/telegram/send.go` (Contracts → Keyboards).
9. In `internal/telegram/texts.go` add the five labels and the five callback formats.
10. In `internal/telegram/render.go` add `ReminderButton`, `ReminderItem.HasNextColumn` and the list-driven keyboards of `RenderBefore` and `RenderDue`; move the `RenderDigest` URL button into `Keyboard`.
11. Add `has_next_column` to `ListReminderCandidates` and `GetReminderTask`; run `go tool task gen`; carry it through `candidate` in `internal/reminders/plan.go`; pass the two lists in `reminderMessage` of `internal/reminders/engine.go`.
12. Tests: `TestRenderReminderButtons` (`render_test.go`), `TestSendKeyboardRows` (`send_test.go`), `TestReminderButtons` (`engine_test.go`). The existing `TestRenderReminders`, `TestSendFallbackAndBlocked` and `TestBeforeAndDue` move to the new types with the same labels in the same order; the `internal/httpapi` Telegram tests read the sent keyboard and pass unchanged.
13. Run the Verify lines of Part B.

Part C — new button actions

14. In `internal/telegram/service.go` add `PostponeStep`, the four outcome kinds, the `ButtonOutcome` fields and the grown `TaskActions` (Contracts → Button actions).
15. In `internal/telegram/texts.go` add the result lines and replace `LinePostponed` and `LinePostponedAt` with `LinePostponedTo`.
16. In `internal/telegram/callbacks.go` parse the five actions, dispatch them to the `TaskActions` methods (`postpone` → `PostponeTomorrow`, `hour` → `PostponeHour`, `week` → `PostponeWeek`) and extend `outcomeLine`.
17. In `internal/httpapi/bot_actions.go` implement `PostponeFromBot(step)`, `MuteFromBot`, `PlanTodayFromBot` and `NextColumnFromBot` (Contracts → Button actions).
18. Tests: `fakeActions` gains the three methods and the `step` argument; `TestCallbackNewActions` and the AC-6 cases in `TestCallbackAccess` (`callbacks_test.go`); `TestPostponeFromBot`, `TestMuteFromBot`, `TestPlanTodayFromBot`, `TestNextColumnFromBot`, `TestButtonOutcomesFromBot` (`bot_actions_test.go`). `TestCallbackPostpone` keeps its expected 026 lines.
19. In `docs/spec/data-model.md` and `docs/spec/architecture.md`, replace every mark `(phase T, planned: task 055)` with `(phase T, built: task 055)` and every `Status: planned (task 055 …)` with `Status: built (task 055)`.
20. Run the Verify lines of Part C; write the Report.

## Acceptance criteria

Linked chat 555, user 777, Owner zone Europe/Moscow, as in 026; the reference now of seed.md is Wed 2026-10-14 11:00 local.

- AC-1 (A): on a database seeded at the reference now, `getSettings` answers `telegramCaptureProjectId` = the id of «Дом», `telegramCaptureColumnId` = the id of «Сделать» of «Дом» (the first Project's Pool column), `reminderButtonsBefore` `["done","open"]` and `reminderButtonsDue` `["done","tomorrow","open"]`. Oracle: seed.md "Settings written by the command" (capture default), P-16.3 (the default sets), `docs/spec/data-model.md` Planned changes 00012 (the defaults). Proof: `internal/httpapi/settings_test.go` `TestGetSettings`.
- AC-2 (A): `updateSettings` with 7 `reminderButtonsDue` → 400 `too_long`; `["done","done"]` → 400 `duplicate`; `[]` → 200, stored as `''` and answered `[]`; a `telegramCaptureColumnId` that names no Column → 404 and nothing written; a Column of «Работа» → 200 with `telegramCaptureProjectId` = «Работа»; `null` → the default again; after `deleteColumn` of the chosen Column → the default; with no Project both ids are `null`. Oracle: P-26.1, P-26.3, blocks T/2, T/3 and T/6 of `api/openapi.yaml`. Proof: `internal/httpapi/settings_test.go` `TestUpdateSettings`.
- AC-3 (B): with the defaults the before Reminder has one row [«Готово», «Открыть»] and the due Reminder [«Готово», «На завтра»], [«Открыть»] (the 025/026 buttons in the same order); with `reminder_buttons_due` = `next_column,plus_hour,mute`, the due Reminder of a Task in the last Column of its Project has one row [«Через 1 ч», «Не напоминать»]; `done` on a Project without a Final column and `open` without a public URL are dropped; `''` sends no keyboard; a 400 on a message with [«Готово», «На завтра»], [«Открыть»] resends [«Готово», «На завтра»] with the link appended as text. Oracle: P-16.3 (T), P-16.4 (hidden at send time), P-26.3 ("shown 2 per row"), P-16.5, A-11. Proof: `internal/telegram/render_test.go` `TestRenderReminderButtons`, `internal/telegram/send_test.go` `TestSendKeyboardRows`, `internal/reminders/engine_test.go` `TestReminderButtons`.
- AC-4 (C): Deadline 2026-10-14 18:00, now 2026-10-14T15:00:10Z: «Через 1 ч» → 2026-10-14 19:00, `deadline_at` 2026-10-14T16:00:00Z, line «➡️ Перенесено на сегодня, 19:00»; «Через неделю» → 2026-10-21 18:00, line «➡️ Перенесено на 21 окт., 18:00». Deadline 2026-10-14 23:30, now 2026-10-14T20:30:10Z: «Через 1 ч» → 2026-10-15 00:30, line «➡️ Перенесено на завтра, 00:30». «На завтра» still gives «➡️ Перенесено на завтра, 18:00» and, date-only, «➡️ Перенесено на завтра». Every Postpone sets `deadline_set_at` = now and raises `version` by exactly 1. Oracle: P-16.4 (T), P-7 (display), P-16.5, A-9. Proof: `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot`, `internal/telegram/callbacks_test.go` `TestCallbackPostpone`.
- AC-5 (C): «Не напоминать» → `muted` 1, `version` + 1, line «🔕 Напоминания выключены»; «В план на сегодня» → `plan_date` 2026-10-14 (the Owner's today), `version` + 1, line «📅 Добавлено в план на сегодня». On a Board shaped like seed «Работа» («Бэклог», «Сделать», «В работе», «На проверке», «Готово» Final, «Отменено» Final), «В следующую колонку» from «Сделать» → the end of «В работе», line «➡️ Перемещено в колонку «В работе»»; from «На проверке» → the end of «Готово», `completed_at` = now, line «✅ Выполнено». A Task in the last Column of a Project whose last Column is not Final → «Задача уже в последней колонке», no write. Oracle: P-16.4 (T), P-6, P-24 (Plan date). Proof: `internal/httpapi/bot_actions_test.go` `TestMuteFromBot`, `TestPlanTodayFromBot`, `TestNextColumnFromBot`; `internal/telegram/callbacks_test.go` `TestCallbackNewActions`.
- AC-6 (C): each of `hour`, `week`, `mute`, `plantoday` and `next` on a deleted Task → «Задача удалена»; on a Completed and on an Archived Task → «Уже выполнена», the row unchanged (`version` equal); a press from user 777 in chat 556 → one answer «Нет доступа», no action call, no edit. Oracle: P-16.4 (outcomes, Linked chat only), A-11. Proof: `internal/httpapi/bot_actions_test.go` `TestButtonOutcomesFromBot`, `internal/telegram/callbacks_test.go` `TestCallbackAccess`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='TestGetSettings|TestUpdateSettings'
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/telegram RUN='TestRender|TestSend'
go tool task test:go:one PKG=./internal/reminders RUN=.
go tool task verify
```

Part C:

```
go tool task test:go:one PKG=./internal/telegram RUN=TestCallback
go tool task test:go:one PKG=./internal/httpapi RUN=FromBot
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to `docs/spec/data-model.md`, Planned changes, 00012, below the goose annotation (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks T/1…T/6 (each leaves its heading and the "Moved into …" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `docs/spec/data-model.md` and `docs/spec/architecture.md` say `built` in every mark that named task 055 as planned: `(phase T, built: task 055)` and `Status: built (task 055)`.
- `internal/telegram` does not import `internal/httpapi`; every Bot write runs through the API's own bodies (`completeTaskTx`, `moveTaskRow`, `UpdateTaskFields`, `SetTaskPlanDate`).
- The 026 callback tests pass with their expected lines unchanged.

## Notes for the worker

- This task relies on F-9 (docs/spec/api-planned.md, "Open decisions"). The Owner settled it on 2026-10-24 with the "Used now" option, as this file states it.
- Never call `time.Now()` (A-9); one fake clock in tests; read the Owner zone with `s.ownerLocation` before `inTx`; "today" is the Owner's local date (`tz.LocalToday`), and `tz.DeadlineAt` gives every new `deadline_at`. Close every DB handle in `t.Cleanup` (Windows).
- sqlc types an `EXISTS` as a boolean only through `CAST(… AS INTEGER)`; keep the trick for `has_next_column`. Use distinct `sqlc.arg` names when one value feeds a nullable and a non-null column.
- `toAPISettings` must set the four new fields on every answer: they are "Always sent", and a nil slice is sent as `null`. `strings.Split("", ",")` returns `[""]`; map `''` to an empty list.
- `MuteFromBot` and `PostponeFromBot` build `UpdateTaskFieldsParams` by hand: copy every column from the row, `Importance` and `PlanDate` included, or the write silently clears it.
- Blocks T/1…T/6 are copied contract text, not hand-written lines: they do not count in the ≈ lines of the Parts table and are no reason to stop (their oracle is the byte-identical move). Part A moves ≈ 73 YAML lines; each appears twice in the diff (added to `api/openapi.yaml`, removed from `docs/spec/api-planned.md`).
- go-telegram/bot: a callback button is `models.InlineKeyboardButton{Text, CallbackData}`, a URL button `{Text, URL}`; `callback_data` holds at most 64 bytes.
- «Через 1 ч» moves the Deadline, not the press time: 18:00 becomes 19:00 even when the press comes at 18:20 (P-16.4 phase T: "moves a timed Deadline one hour later").
- Do not add web UI, the capture handler or Digest buttons here.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

- Part A (`f351e4a`): migration `00012_telegram_settings.sql` (the DDL of data-model.md 00012, byte-identical); blocks T/1…T/6 moved into `api/openapi.yaml` (byte-identical, checked by a script that searches each `api-planned.md` block of `main` in the spec), each block in `api-planned.md` now only has its heading and the "Moved into …" line; `UpdateSettings` writes `capture_column_id`, `reminder_buttons_before` and `reminder_buttons_due`; `internal/httpapi/capture_target.go` holds `resolveCaptureTarget`; `settings.go` answers the four new fields on every answer (`readSettings`: the row and the resolved target, read inside the transaction for the answer of `updateSettings`), stores the lists as comma-joined ids (`''` ↔ `[]`), sends `duplicate` with the other handler field errors, and gives 404 with no write for an unknown Column.
- Part B (`bbe1ae3`): `Button{Text, Data, URL}`, `OutMessage.Keyboard [][]Button`; `keyboard(rows)`; the 400 fallback drops the URL buttons, puts the remaining callback buttons in rows of 2 in their order (`inRows`) and adds every URL to the text; `SendTest` and `RenderDigest` put «Открыть «Сроки»» into `Keyboard`; `telegram.ReminderButton` (8 ids), `ParseReminderButtons`, `ReminderItem.HasNextColumn`; `RenderBefore`/`RenderDue` take the button list and make rows of 2, and they skip the hidden buttons; `has_next_column` in `ListReminderCandidates` and `GetReminderTask`; the engine passes `reminder_buttons_before` / `reminder_buttons_due` and logs unknown ids at warn.
- Part C: `PostponeStep`, four new `OutcomeKind` values, the extended `ButtonOutcome`, the extended `TaskActions`; the parser accepts `hour`, `week`, `mute`, `plantoday`, `next`; `applyAction` sends each action to its method; `outcomeLine` uses `LinePostponedTo` + `formatDeadline` and the new lines; `bot_actions.go` has `PostponeFromBot(step)`, `MuteFromBot`, `PlanTodayFromBot` and `NextColumnFromBot` over one `botPress` frame (owner zone before the transaction, one clock read, one `inTx`, the press rule first); the marks of data-model.md and architecture.md now say `built`.

### Acceptance criteria and oracles

| AC | Oracle (independent of this session) | Regression proof |
|---|---|---|
| AC-1 | seed.md "Settings written by the command" (capture default = the Pool column «Сделать» of «Дом»); P-16.3 default sets; data-model.md 00012 DEFAULTs (`'done,open'`, `'done,tomorrow,open'`) | `TestGetSettings/seeded`, and the fresh-Instance JSON in `TestGetSettings` |
| AC-2 | the generated validator from `api/openapi.yaml` T/3 (`maxItems: 6` → `too_long`, the enum); blocks T/2, T/3, T/6 (`duplicate`, 404 `not_found`, `null` = default); P-26.1, P-26.3; data-model.md 00012 `ON DELETE SET NULL` | `TestUpdateSettings/reminder_buttons`, `/capture_column`, `/capture_without_project` |
| AC-3 | P-16.3 (T), P-16.4 (hidden at send time), P-26.3 ("2 per row"), P-16.5 and A-11 (the fallback drops only the URL buttons) | `TestRenderReminderButtons`, `TestSendKeyboardRows`, `TestReminderButtons`; the 025 tests still pass with the same labels in the same order |
| AC-4 | P-16.4 (T) result line, P-7 display (the `formatDeadline` words of 004), P-16.5 (`deadline_set_at`), A-9 (`tz.DeadlineAt`), F-9 (a) as the Owner settled it on 2026-10-24 | `TestPostponeFromBot/phase_T_steps/*`, `TestCallbackNewActions/hour*` and `/week*`, `TestCallbackPostpone` (026 lines unchanged) |
| AC-5 | P-16.4 (T) lines, P-6 (completion on a move into a Final column), P-24 (Plan date = today); the seed.md Board «Работа» | `TestMuteFromBot`, `TestPlanTodayFromBot`, `TestNextColumnFromBot`, `TestCallbackNewActions` |
| AC-6 | P-16.4 "Other outcomes" and "Linked chat only"; the A-11 press flow | `TestButtonOutcomesFromBot`, `TestCallbackNewActions` (deleted / already-completed lines), `TestCallbackAccess/another_chat_v1:*` |

This executor wrote the regression tests together with the code. They are not the acceptance proof. The oracles above are the proof. The task-reviewer runs on this model and is not listed as an oracle. No criterion is visual, so there are no screenshots.

### Decisions

- Internal names: `readSettings`, `hasRepeatedButton`, `joinButtons`, `splitButtons` (settings.go); `ReminderButtonDone` … `ReminderButtonOpen`, `ParseReminderButtons(stored) (buttons, unknown)`, `reminderKeyboard`, `inRows`, `hasURLButton` (telegram); `botPress`, `postponeTarget`, `nextColumn`, `taskFieldsOf` (bot_actions.go); `applyAction` (callbacks.go).
- `reminders.reminderMessage` is now a method of `*Engine`, so the warning for an unknown id can go to the engine logger with the context. It logs once for each rendered Reminder, not once for each Tick.
- `resolveCaptureTarget` reads the settings row itself, so the same call works for `getSettings`, for the answer of `updateSettings` (inside its transaction) and for 056. A chosen Column that no longer exists falls back to the default. A Project without any Column returns the Project id and a nil Column. This case is a guard only, because P-3 gives a Project 1–20 Columns.
- «Через 1 ч» without a time (F-9 (a)): the new Deadline is now + 1 h, cut to the minute (`HH:mm`), and `deadline_at` is recomputed from that date and time. Example: a press at 18:00:10 gives 19:00. A timed Deadline at an ambiguous DST wall time takes the earlier moment, as `tz.DeadlineAt` always does.
- The callback test fake records «На завтра» as `PostponeFromBot(<id>)`, the 026 form, so the 026 call expectations stay as they were. It records the other steps as `PostponeFromBot(<id>, hour|week)`.
- `SendResult.URLButtonAccepted` keeps its 025 meaning: true when the first send succeeds, false after the fallback.
- `seededSettingsAPI` and `seededColumn` (settings_test.go) are shared with `TestNextColumnFromBot`. That test uses the seeded Board «Работа», which has the shape the AC asks for.

### Deviations

- Budget: the hand-written diff of each Part is larger than the estimate of about 500 lines. The excess is tests (Part A +246, Part B +431, Part C +543 test lines). Production code stays near the estimate. No file outside the Files table was changed, except `docs/tasks/README.md` (the status) and this task file.
- `gofmt` rewrites `''` in a Go doc comment to `”`. In Part A this happened to two comments in `settings.go`. Part B reworded them ("the empty string") and fixed them.

### Follow-ups

- 056 calls `resolveCaptureTarget` and uses `telegram_link.last_capture_message_id`.
- 073 (web): the Settings UI of «Задачи из Telegram» and «Кнопки в напоминаниях». The recorded mockup fixtures (`web/mockups/fixtures/recorded/*/get_settings.json`) were made before 053 and 055 and do not have the new Settings fields. To get them, re-record with `go tool task mockups:fixtures` in a web task. This task changes no web file except `web/src/api/gen`.
- 057 and 059 add the Recurrence copy and the Final column kinds behind «Готово» and «В следующую колонку».

### Verify (last run, Part C)

`go tool task test:go:one PKG=./internal/telegram RUN=TestCallback` pass; `go tool task test:go:one PKG=./internal/httpapi RUN=FromBot` pass; `go tool task verify` pass. Parts A and B passed their own Verify lines before their commits.
