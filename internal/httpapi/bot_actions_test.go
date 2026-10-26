// bot_actions_test.go proves the Task logic of the Bot buttons of P-16.4 over a
// real database: the completion through the body of CompleteTask and the
// Postpone through 013's UpdateTaskFields (026 AC-7, AC-8), and the buttons of
// phase T (055 AC-4 to AC-6).
package httpapi_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	"microjira/internal/apigen"
	"microjira/internal/httpapi"
	"microjira/internal/telegram"
	"microjira/internal/telegram/telegramtest"
)

// botServer builds the Server the Bot actions run on: a second Service over the
// one database and fake clock the Instance of newTestAPI started. The Bot
// actions have no HTTP route, so the test calls them as the Bot service does.
func botServer(a *testAPI) *httpapi.Server {
	return httpapi.New(httpapi.Deps{DB: a.db, Clock: a.clock})
}

// botWorkBoard builds the Board AC-7 uses: «Работа» with «Готово» at Position 2
// as its leftmost Final column and «Отменено» at Position 3 as a second Final
// one. A completion that picked the last Final column would land in «Отменено».
func botWorkBoard(t *testing.T, a *testAPI) apigen.Board {
	t.Helper()

	project := newProject(t, a, map[string]any{"name": "Работа"})
	createColumn(t, a, project.Id, map[string]any{"name": "Отменено", "isFinal": true})

	return getBoard(t, a, project.Id)
}

// wantPostponed proves the Deadline fields and the `version` of one Postponed
// Task against the row read back from the database.
func wantPostponed(
	t *testing.T,
	a *testAPI,
	id int64,
	before storedTask,
	date, clock string,
	moment time.Time,
	setAt, version int64,
	outcome telegram.ButtonOutcome,
) {
	t.Helper()

	if outcome.Kind != telegram.OutcomePostponed || outcome.DeadlineDate != date || outcome.DeadlineTime != clock {
		t.Errorf("outcome: got kind %d, date %q and time %q, want %d, %q and %q",
			outcome.Kind, outcome.DeadlineDate, outcome.DeadlineTime, telegram.OutcomePostponed, date, clock)
	}

	after := readStoredTask(t, a, id)

	if got, want := after.DeadlineDate.String, date; !after.DeadlineDate.Valid || got != want {
		t.Errorf("deadlineDate: got %v, want %q", after.DeadlineDate, want)
	}

	if clock == "" {
		if after.DeadlineTime.Valid {
			t.Errorf("deadlineTime: got %q, want NULL", after.DeadlineTime.String)
		}
	} else if got, want := after.DeadlineTime.String, clock; !after.DeadlineTime.Valid || got != want {
		t.Errorf("deadlineTime: got %v, want %q", after.DeadlineTime, want)
	}

	if !after.DeadlineAt.Valid || after.DeadlineAt.Int64 != moment.UnixMilli() {
		t.Errorf("deadlineAt: got %v, want %d", after.DeadlineAt, moment.UnixMilli())
	}

	if !after.DeadlineSetAt.Valid || after.DeadlineSetAt.Int64 != setAt {
		t.Errorf("deadlineSetAt: got %v, want %d", after.DeadlineSetAt, setAt)
	}

	if got, want := after.Version, version; got != want {
		t.Errorf("version: got %d, want %d", got, want)
	}

	// Postpone keeps every field but the Deadline (P-16.4).
	if after.Title != before.Title || after.SearchText != before.SearchText ||
		after.ChecklistTotal != before.ChecklistTotal || after.ChecklistDone != before.ChecklistDone ||
		after.EstimateMinutes != before.EstimateMinutes || after.Muted != before.Muted {
		t.Errorf("postponed Task: got %+v, want the fields of %+v", after, before)
	}
}

// TestCompleteFromBot is AC-7.
func TestCompleteFromBot(t *testing.T) {
	a := newTestAPI(t)
	server := botServer(a)

	board := botWorkBoard(t, a)
	todo, done := board.Columns[0], board.Columns[2]

	// A Completed Task already at the end of «Готово»: the pressed Task must go
	// behind it.
	earlier := a.clock.Now().UnixMilli()
	insertTask(t, a.db, taskFixture{
		ProjectID: board.Project.Id, ColumnID: done.Id, Position: 0, Title: "Уже сделано", CompletedAt: &earlier,
	})

	task := newTask(t, a, board, "Починить кран")

	a.clock.Advance(time.Minute)
	now := a.clock.Now().UnixMilli()

	outcome, err := server.CompleteFromBot(t.Context(), task.Id)
	if err != nil {
		t.Fatalf("CompleteFromBot: %v", err)
	}

	if outcome.Kind != telegram.OutcomeDone {
		t.Errorf("outcome: got %d, want %d (done)", outcome.Kind, telegram.OutcomeDone)
	}

	row := readTask(t, a.db, task.Id)

	if got, want := row.ColumnID, done.Id; got != want {
		t.Errorf("columnId: got %d, want the leftmost Final column «Готово» %d", got, want)
	}

	if got, want := row.Position, int64(1); got != want {
		t.Errorf("position: got %d, want the end of «Готово» %d", got, want)
	}

	if !row.CompletedAt.Valid || row.CompletedAt.Int64 != now {
		t.Errorf("completedAt: got %v, want %d", row.CompletedAt, now)
	}

	if got, want := row.Version, task.Version+1; got != want {
		t.Errorf("version: got %d, want %d", got, want)
	}

	// The source Column closes the gap of the moved Task (P-5).
	wantColumnOrder(t, a, todo.Id, []string{})

	// A second press changes nothing and reports the Completed state (P-16.4).
	outcome, err = server.CompleteFromBot(t.Context(), task.Id)
	if err != nil {
		t.Fatalf("second CompleteFromBot: %v", err)
	}

	if outcome.Kind != telegram.OutcomeAlreadyCompleted {
		t.Errorf("second outcome: got %d, want %d (already completed)", outcome.Kind, telegram.OutcomeAlreadyCompleted)
	}

	again := readTask(t, a.db, task.Id)

	if again.Version != row.Version || again.CompletedAt != row.CompletedAt || again.ColumnID != row.ColumnID {
		t.Errorf("second press: got %+v, want the unchanged %+v", again, row)
	}

	// An Archived Task is Completed and read-only (P-13).
	archivedID := insertTask(t, a.db, taskFixture{
		ProjectID: board.Project.Id, ColumnID: done.Id, Position: 2, Title: "В архиве",
		CompletedAt: &earlier, ArchivedAt: &earlier,
	})

	outcome, err = server.CompleteFromBot(t.Context(), archivedID)
	if err != nil {
		t.Fatalf("CompleteFromBot of an Archived Task: %v", err)
	}

	if outcome.Kind != telegram.OutcomeAlreadyCompleted {
		t.Errorf("Archived outcome: got %d, want %d", outcome.Kind, telegram.OutcomeAlreadyCompleted)
	}

	// A Project without a Final column cannot complete the Task (P-16.4).
	home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	pending := newTask(t, a, home, "Без финальной")

	updateColumn(t, a, home.Columns[2].Id, map[string]any{"isFinal": false})

	outcome, err = server.CompleteFromBot(t.Context(), pending.Id)
	if err != nil {
		t.Fatalf("CompleteFromBot without a Final column: %v", err)
	}

	if outcome.Kind != telegram.OutcomeNoFinalColumn {
		t.Errorf("outcome: got %d, want %d (no final column)", outcome.Kind, telegram.OutcomeNoFinalColumn)
	}

	if kept := readTask(t, a.db, pending.Id); kept.ColumnID != home.Columns[0].Id || kept.Version != pending.Version {
		t.Errorf("Task without a Final column: got %+v, want the unchanged row", kept)
	}

	// An unknown Task is the deleted case of P-16.4.
	outcome, err = server.CompleteFromBot(t.Context(), 999)
	if err != nil {
		t.Fatalf("CompleteFromBot of an unknown Task: %v", err)
	}

	if outcome.Kind != telegram.OutcomeDeleted {
		t.Errorf("unknown outcome: got %d, want %d (deleted)", outcome.Kind, telegram.OutcomeDeleted)
	}
}

// TestPostponeFromBot is AC-8.
func TestPostponeFromBot(t *testing.T) {
	// Task 053 AC-3: «На завтра» changes only the Deadline, the Plan date stays
	// (P-24 lifecycle, P-14 phase C1).
	t.Run("keeps_the_Plan_date", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := deadlineTask(t, a, board, "Созвон", "2026-10-14", "18:00")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-15"})

		if _, err := botServer(a).PostponeFromBot(t.Context(), task.Id, telegram.PostponeTomorrow); err != nil {
			t.Fatalf("PostponeFromBot: %v", err)
		}

		after := getTask(t, a, task.Id)

		wantPlanDate(t, "getTask after «На завтра»", after.PlanDate, "2026-10-15")

		if after.DeadlineDate == nil || *after.DeadlineDate != "2026-10-15" {
			t.Errorf("deadlineDate: got %v, want 2026-10-15", after.DeadlineDate)
		}
	})

	// 055 AC-4: «Через 1 ч» and «Через неделю» (P-16.4 (T), F-9 (a)).
	t.Run("phase_T_steps", testPostponeSteps)

	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	server := botServer(a)
	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	// 2026-10-14T15:00:10Z is 18:00:10 in Europe/Moscow.
	a.clock.Advance(7*time.Hour + 10*time.Second)
	now := a.clock.Now().UnixMilli()

	timed := deadlineTask(t, a, board, "Созвон", "2026-10-14", "18:00")
	before := readStoredTask(t, a, timed.Id)

	outcome, err := server.PostponeFromBot(t.Context(), timed.Id, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot: %v", err)
	}

	wantPostponed(t, a, timed.Id, before, "2026-10-15", "18:00",
		time.Date(2026, 10, 15, 15, 0, 0, 0, time.UTC), now, timed.Version+1, outcome)

	// A date-only Deadline stays date-only, and its moment is 00:00 of the next
	// local day (A-9).
	dateOnly := deadlineTask(t, a, board, "Купить краску", "2026-10-14", "")
	before = readStoredTask(t, a, dateOnly.Id)

	outcome, err = server.PostponeFromBot(t.Context(), dateOnly.Id, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot of a date-only Deadline: %v", err)
	}

	wantPostponed(t, a, dateOnly.Id, before, "2026-10-15", "",
		time.Date(2026, 10, 15, 21, 0, 0, 0, time.UTC), now, dateOnly.Version+1, outcome)

	// A Task without a Deadline gets a date-only Deadline tomorrow.
	noDeadline := newTask(t, a, board, "Без срока")
	before = readStoredTask(t, a, noDeadline.Id)

	outcome, err = server.PostponeFromBot(t.Context(), noDeadline.Id, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot of a Task without a Deadline: %v", err)
	}

	wantPostponed(t, a, noDeadline.Id, before, "2026-10-15", "",
		time.Date(2026, 10, 15, 21, 0, 0, 0, time.UTC), now, noDeadline.Version+1, outcome)

	// 2026-10-14T21:30:00Z is 00:30 on 15 October in Europe/Moscow: tomorrow is
	// the 16th, not the day after the stored date.
	a.clock.Advance(6*time.Hour + 19*time.Minute + 50*time.Second)
	now = a.clock.Now().UnixMilli()

	late := deadlineTask(t, a, board, "Поздний созвон", "2026-10-15", "18:00")
	before = readStoredTask(t, a, late.Id)

	outcome, err = server.PostponeFromBot(t.Context(), late.Id, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot after midnight: %v", err)
	}

	wantPostponed(t, a, late.Id, before, "2026-10-16", "18:00",
		time.Date(2026, 10, 16, 15, 0, 0, 0, time.UTC), now, late.Version+1, outcome)

	// A Completed Task keeps its Deadline and version (P-6, P-16.4).
	completed := newTask(t, a, board, "Сделанное")
	completeTask(t, a, completed.Id)

	completedRow := readTask(t, a.db, completed.Id)

	outcome, err = server.PostponeFromBot(t.Context(), completed.Id, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot of a Completed Task: %v", err)
	}

	if outcome.Kind != telegram.OutcomeAlreadyCompleted {
		t.Errorf("Completed outcome: got %d, want %d", outcome.Kind, telegram.OutcomeAlreadyCompleted)
	}

	if kept := readTask(t, a.db, completed.Id); kept.Version != completedRow.Version ||
		kept.CompletedAt != completedRow.CompletedAt || kept.ColumnID != completedRow.ColumnID {
		t.Errorf("Completed Task: got %+v, want the unchanged %+v", kept, completedRow)
	}

	if kept := readStoredTask(t, a, completed.Id); kept.DeadlineDate.Valid {
		t.Errorf("Completed Task deadlineDate: got %q, want NULL", kept.DeadlineDate.String)
	}

	// An unknown Task is the deleted case of P-16.4.
	outcome, err = server.PostponeFromBot(t.Context(), 999, telegram.PostponeTomorrow)
	if err != nil {
		t.Fatalf("PostponeFromBot of an unknown Task: %v", err)
	}

	if outcome.Kind != telegram.OutcomeDeleted {
		t.Errorf("unknown outcome: got %d, want %d (deleted)", outcome.Kind, telegram.OutcomeDeleted)
	}

	// Task 052 AC-7: «На завтра» changes only the Deadline, so the Importance
	// and the Tags stay (P-16.4, P-23).
	t.Run("keeps importance and tags", func(t *testing.T) {
		garden := newTag(t, a, "дача")
		task := deadlineTask(t, a, board, "Важное", "2026-10-15", "")
		task = updatedTask(t, a, task.Id, map[string]any{
			"version": task.Version, "importance": "high", "tagIds": []int64{garden.Id},
		})

		outcome, err := server.PostponeFromBot(t.Context(), task.Id, telegram.PostponeTomorrow)
		if err != nil {
			t.Fatalf("PostponeFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomePostponed {
			t.Fatalf("outcome: got %d, want %d (postponed)", outcome.Kind, telegram.OutcomePostponed)
		}

		after := getTask(t, a, task.Id)

		if after.DeadlineDate == nil || *after.DeadlineDate != "2026-10-16" {
			t.Errorf("deadlineDate: got %v, want 2026-10-16", after.DeadlineDate)
		}

		if after.Importance == nil || *after.Importance != apigen.ImportanceHigh {
			t.Errorf("importance: got %v, want high", after.Importance)
		}

		wantIDList(t, "tagIds", after.TagIds, garden.Id)

		if got, want := after.Version, task.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}
	})
}

// TestBotActionsWiring proves the app wires the one Server to the 024 Bot
// service: a press that reaches HandleUpdate completes the Task through the
// same logic and edits the message (Steps 11 and 12, AC-1 with AC-7).
func TestBotActionsWiring(t *testing.T) {
	fake := &telegramtest.FakeAPI{}
	a, service := newTestAPIWithTelegram(t, fake)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
	task := newTask(t, a, board, "Починить кран")

	// The Linked chat of A-11: chat 555 and user 777, the pair the press carries.
	if _, _, _, err := service.LinkedChat(t.Context()); err != nil {
		t.Fatalf("LinkedChat: %v", err)
	}

	if _, err := a.db.ExecContext(t.Context(),
		"UPDATE telegram_link SET chat_id = 555, user_id = 777 WHERE id = 1"); err != nil {
		t.Fatalf("link the chat: %v", err)
	}

	update := &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:   "wiring-1",
		From: models.User{ID: 777},
		Data: fmt.Sprintf(telegram.CallbackDone, task.Id),
		Message: models.MaybeInaccessibleMessage{
			Type: models.MaybeInaccessibleMessageTypeMessage,
			Message: &models.Message{
				ID:   42,
				Chat: models.Chat{ID: 555, Type: models.ChatTypePrivate},
				Text: "⚠️ Срок наступил: Починить кран\nРабота · Сделать",
			},
		},
	}}

	service.HandleUpdate(t.Context(), nil, update)

	if row := readTask(t, a.db, task.Id); row.ColumnID != board.Columns[2].Id {
		t.Errorf("columnId: got %d, want the leftmost Final column %d", row.ColumnID, board.Columns[2].Id)
	}

	if edited := fake.EditedMessages(); len(edited) != 1 {
		t.Fatalf("edits: got %d, want 1", len(edited))
	}
}

// testPostponeSteps is 055 AC-4: the steps «Через 1 ч» and «Через неделю» in
// Europe/Moscow, each with `deadline_set_at = now` and one `version + 1`
// (P-16.4 (T), P-16.5, A-9). «Через 1 ч» moves a timed Deadline, not the press
// time, and a Deadline without a time becomes now + 1 h (F-9 (a)).
func testPostponeSteps(t *testing.T) {
	cases := []struct {
		name      string
		now       time.Time // the press
		date      string    // the Deadline before the press; "" = none
		clock     string
		step      telegram.PostponeStep
		wantDate  string
		wantClock string
		wantAt    time.Time
	}{
		{
			name: "hour", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			date: "2026-10-14", clock: "18:00", step: telegram.PostponeHour,
			wantDate: "2026-10-14", wantClock: "19:00", wantAt: time.Date(2026, 10, 14, 16, 0, 0, 0, time.UTC),
		},
		{
			name: "hour_from_a_later_press", now: time.Date(2026, 10, 14, 15, 20, 10, 0, time.UTC),
			date: "2026-10-14", clock: "18:00", step: telegram.PostponeHour,
			wantDate: "2026-10-14", wantClock: "19:00", wantAt: time.Date(2026, 10, 14, 16, 0, 0, 0, time.UTC),
		},
		{
			name: "hour_past_midnight", now: time.Date(2026, 10, 14, 20, 30, 10, 0, time.UTC),
			date: "2026-10-14", clock: "23:30", step: telegram.PostponeHour,
			wantDate: "2026-10-15", wantClock: "00:30", wantAt: time.Date(2026, 10, 14, 21, 30, 0, 0, time.UTC),
		},
		{
			name: "hour_date_only", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			date: "2026-10-14", step: telegram.PostponeHour,
			wantDate: "2026-10-14", wantClock: "19:00", wantAt: time.Date(2026, 10, 14, 16, 0, 0, 0, time.UTC),
		},
		{
			name: "hour_no_deadline", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			step:     telegram.PostponeHour,
			wantDate: "2026-10-14", wantClock: "19:00", wantAt: time.Date(2026, 10, 14, 16, 0, 0, 0, time.UTC),
		},
		{
			name: "week", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			date: "2026-10-14", clock: "18:00", step: telegram.PostponeWeek,
			wantDate: "2026-10-21", wantClock: "18:00", wantAt: time.Date(2026, 10, 21, 15, 0, 0, 0, time.UTC),
		},
		{
			name: "week_date_only", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			date: "2026-10-10", step: telegram.PostponeWeek,
			wantDate: "2026-10-21", wantAt: time.Date(2026, 10, 21, 21, 0, 0, 0, time.UTC),
		},
		{
			name: "week_no_deadline", now: time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC),
			step:     telegram.PostponeWeek,
			wantDate: "2026-10-21", wantAt: time.Date(2026, 10, 21, 21, 0, 0, 0, time.UTC),
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			a := newTestAPI(t)
			setTimeZone(t, a, "Europe/Moscow")

			board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

			// The Deadline is set ten seconds before the press, so the new
			// `deadline_set_at` is visibly the press time.
			a.clock.Set(test.now.Add(-10 * time.Second))

			task := newTask(t, a, board, "Созвон")
			if test.date != "" {
				task = deadlineTask(t, a, board, "Созвон", test.date, test.clock)
			}

			task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-20"})
			before := readStoredTask(t, a, task.Id)

			a.clock.Set(test.now)

			outcome, err := botServer(a).PostponeFromBot(t.Context(), task.Id, test.step)
			if err != nil {
				t.Fatalf("PostponeFromBot: %v", err)
			}

			wantPostponed(t, a, task.Id, before, test.wantDate, test.wantClock, test.wantAt,
				test.now.UnixMilli(), task.Version+1, outcome)

			// The Owner's today at the press words the line (P-7).
			if outcome.Today != "2026-10-14" {
				t.Errorf("outcome today: got %q, want 2026-10-14", outcome.Today)
			}

			wantPlanDate(t, "after the Postpone", getTask(t, a, task.Id).PlanDate, "2026-10-20")
		})
	}
}

// wantUnchanged proves that a press wrote nothing: the stored row is equal,
// `version` included.
func wantUnchanged(t *testing.T, a *testAPI, id int64, before storedTask) {
	t.Helper()

	if after := readStoredTask(t, a, id); after != before {
		t.Errorf("row: got %+v, want the unchanged %+v", after, before)
	}
}

// TestMuteFromBot is 055 AC-5: «Не напоминать» sets `muted = 1` with one
// `version + 1` and keeps every other field; a second press writes nothing.
func TestMuteFromBot(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	server := botServer(a)
	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	task := deadlineTask(t, a, board, "Созвон", "2026-10-14", "18:00")
	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-15", "importance": "high"})
	before := readStoredTask(t, a, task.Id)

	a.clock.Advance(time.Minute)

	outcome, err := server.MuteFromBot(t.Context(), task.Id)
	if err != nil {
		t.Fatalf("MuteFromBot: %v", err)
	}

	if outcome.Kind != telegram.OutcomeMuted {
		t.Errorf("outcome: got %d, want %d (muted)", outcome.Kind, telegram.OutcomeMuted)
	}

	after := readStoredTask(t, a, task.Id)

	want := before
	want.Muted = 1
	want.Version = before.Version + 1
	want.UpdatedAt = a.clock.Now().UnixMilli()

	if after != want {
		t.Errorf("muted row: got %+v, want %+v", after, want)
	}

	read := getTask(t, a, task.Id)
	wantPlanDate(t, "after the mute", read.PlanDate, "2026-10-15")

	if read.Importance == nil || *read.Importance != apigen.ImportanceHigh {
		t.Errorf("importance: got %v, want high", read.Importance)
	}

	outcome, err = server.MuteFromBot(t.Context(), task.Id)
	if err != nil {
		t.Fatalf("second MuteFromBot: %v", err)
	}

	if outcome.Kind != telegram.OutcomeMuted {
		t.Errorf("second outcome: got %d, want %d (muted)", outcome.Kind, telegram.OutcomeMuted)
	}

	wantUnchanged(t, a, task.Id, after)
}

// TestPlanTodayFromBot is 055 AC-5: «В план на сегодня» sets the Plan date to
// the Owner's today (P-24) with one `version + 1`; a Plan date that is today
// already writes nothing.
func TestPlanTodayFromBot(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	server := botServer(a)
	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	for _, planDate := range []any{nil, "2026-10-16"} {
		a.clock.Set(testNow)

		task := newTask(t, a, board, "Созвон")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": planDate})

		// 2026-10-14T20:30Z is 23:30 in Europe/Moscow, still the 14th.
		a.clock.Set(time.Date(2026, 10, 14, 20, 30, 0, 0, time.UTC))

		outcome, err := server.PlanTodayFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("PlanTodayFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomePlanned {
			t.Errorf("outcome: got %d, want %d (planned)", outcome.Kind, telegram.OutcomePlanned)
		}

		after := getTask(t, a, task.Id)
		wantPlanDate(t, "after «В план на сегодня»", after.PlanDate, "2026-10-14")

		if got, want := after.Version, task.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		stored := readStoredTask(t, a, task.Id)

		outcome, err = server.PlanTodayFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("second PlanTodayFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomePlanned {
			t.Errorf("second outcome: got %d, want %d (planned)", outcome.Kind, telegram.OutcomePlanned)
		}

		wantUnchanged(t, a, task.Id, stored)
	}
}

// TestNextColumnFromBot is 055 AC-5: «В следующую колонку» on the seeded Board
// «Работа» («Бэклог», «Сделать», «В работе», «На проверке», «Готово» Final,
// «Отменено» Final) moves to the end of the Column on the right with the
// effects of P-6, and the last Column writes nothing.
func TestNextColumnFromBot(t *testing.T) {
	a := seededSettingsAPI(t)
	server := botServer(a)

	todo := seededColumn(t, a, "Работа", "Сделать")
	doing := seededColumn(t, a, "Работа", "В работе")
	review := seededColumn(t, a, "Работа", "На проверке")
	done := seededColumn(t, a, "Работа", "Готово")

	// titlesOf lists the Titles of one Column in Position order.
	titlesOf := func(columnID int64) []string {
		names := []string{}

		for _, row := range columnRows(t, a, columnID) {
			names = append(names, row.Title)
		}

		return names
	}

	t.Run("to_a_Column_that_is_not_Final", func(t *testing.T) {
		task := createTask(t, a, map[string]any{"projectId": todo.ProjectId, "columnId": todo.Id, "title": "Дальше"})
		want := append(titlesOf(doing.Id), "Дальше")

		outcome, err := server.NextColumnFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("NextColumnFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomeMoved || outcome.ColumnName != "В работе" {
			t.Errorf("outcome: got %+v, want moved to «В работе»", outcome)
		}

		wantColumnOrder(t, a, doing.Id, want)

		if row := readTask(t, a.db, task.Id); row.Version != task.Version+1 || row.CompletedAt.Valid {
			t.Errorf("moved row: got %+v, want version %d and not Completed", row, task.Version+1)
		}
	})

	t.Run("to_a_Final_column", func(t *testing.T) {
		task := createTask(t, a, map[string]any{"projectId": review.ProjectId, "columnId": review.Id, "title": "Проверено"})
		want := append(titlesOf(done.Id), "Проверено")

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		outcome, err := server.NextColumnFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("NextColumnFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomeDone {
			t.Errorf("outcome: got %+v, want done", outcome)
		}

		wantColumnOrder(t, a, done.Id, want)

		if row := readTask(t, a.db, task.Id); !row.CompletedAt.Valid || row.CompletedAt.Int64 != now {
			t.Errorf("completedAt: got %v, want %d", row.CompletedAt, now)
		}
	})

	t.Run("from_the_last_Column", func(t *testing.T) {
		home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дача"}).Id)
		last := home.Columns[len(home.Columns)-1]

		updateColumn(t, a, last.Id, map[string]any{"isFinal": false})

		task := createTask(t, a, map[string]any{"projectId": home.Project.Id, "columnId": last.Id, "title": "Последняя"})
		before := readStoredTask(t, a, task.Id)

		outcome, err := server.NextColumnFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("NextColumnFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomeLastColumn {
			t.Errorf("outcome: got %+v, want the last Column", outcome)
		}

		wantUnchanged(t, a, task.Id, before)

		if row := readTask(t, a.db, task.Id); row.ColumnID != last.Id {
			t.Errorf("column: got %d, want %d", row.ColumnID, last.Id)
		}
	})
}

// TestButtonOutcomesFromBot is 055 AC-6: each new button on a deleted Task is
// OutcomeDeleted, and on a Completed or an Archived Task OutcomeAlreadyCompleted
// with the row unchanged (P-16.4, "Other outcomes").
func TestButtonOutcomesFromBot(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	server := botServer(a)
	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
	done := board.Columns[2]

	presses := map[string]func(id int64) (telegram.ButtonOutcome, error){
		"hour": func(id int64) (telegram.ButtonOutcome, error) {
			return server.PostponeFromBot(t.Context(), id, telegram.PostponeHour)
		},
		"week": func(id int64) (telegram.ButtonOutcome, error) {
			return server.PostponeFromBot(t.Context(), id, telegram.PostponeWeek)
		},
		"mute":      func(id int64) (telegram.ButtonOutcome, error) { return server.MuteFromBot(t.Context(), id) },
		"plantoday": func(id int64) (telegram.ButtonOutcome, error) { return server.PlanTodayFromBot(t.Context(), id) },
		"next":      func(id int64) (telegram.ButtonOutcome, error) { return server.NextColumnFromBot(t.Context(), id) },
	}

	earlier := a.clock.Now().UnixMilli()

	completed := deadlineTask(t, a, board, "Сделанное", "2026-10-14", "18:00")
	completeTask(t, a, completed.Id)

	archived := insertTask(t, a.db, taskFixture{
		ProjectID: board.Project.Id, ColumnID: done.Id, Position: 5, Title: "В архиве",
		CompletedAt: &earlier, ArchivedAt: &earlier,
	})

	a.clock.Advance(time.Minute)

	for name, press := range presses {
		t.Run(name, func(t *testing.T) {
			outcome, err := press(999)
			if err != nil {
				t.Fatalf("deleted: %v", err)
			}

			if outcome.Kind != telegram.OutcomeDeleted {
				t.Errorf("deleted: got %d, want %d", outcome.Kind, telegram.OutcomeDeleted)
			}

			for label, id := range map[string]int64{"completed": completed.Id, "archived": archived} {
				before := readStoredTask(t, a, id)
				placed := readTask(t, a.db, id)

				outcome, err := press(id)
				if err != nil {
					t.Fatalf("%s: %v", label, err)
				}

				if outcome.Kind != telegram.OutcomeAlreadyCompleted {
					t.Errorf("%s: got %d, want %d", label, outcome.Kind, telegram.OutcomeAlreadyCompleted)
				}

				wantUnchanged(t, a, id, before)

				if after := readTask(t, a.db, id); after != placed {
					t.Errorf("%s: got %+v, want the unchanged %+v", label, after, placed)
				}
			}
		})
	}
}
