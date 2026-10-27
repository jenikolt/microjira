// bot_actions_test.go proves the Task logic of the Bot buttons of P-16.4 over a
// real database: the completion through the body of CompleteTask and the
// Postpone through 013's UpdateTaskFields (026 AC-7, AC-8), and the buttons of
// phase T (055 AC-4 to AC-6), and the quick capture of 056 (AC-2, AC-3).
package httpapi_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/httpapi"
	"microjira/internal/markdown"
	"microjira/internal/reminders"
	"microjira/internal/seed"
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

// TestRecurrenceFromBot is AC-5 of task 057, Bot paths: «Готово» and «В
// следующую колонку» into a Final column each make exactly one copy (P-27).
func TestRecurrenceFromBot(t *testing.T) {
	a := newTestAPI(t)
	server := botServer(a)
	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

	done := recurringTask(t, a, board, board.Columns[0], "Полить цветы")

	if outcome, err := server.CompleteFromBot(t.Context(), done.Id); err != nil || outcome.Kind != telegram.OutcomeDone {
		t.Fatalf("CompleteFromBot: outcome %d, err %v; want OutcomeDone", outcome.Kind, err)
	}

	if _, err := server.CompleteFromBot(t.Context(), done.Id); err != nil {
		t.Fatalf("CompleteFromBot again: %v", err)
	}

	if ids := wantCopies(t, a, done, 1, "«Готово» twice"); len(ids) == 1 {
		wantAtEnd(t, a, ids[0], board.Columns[0], "the copy of «Готово»")
	}

	next := recurringTask(t, a, board, board.Columns[1], "Сменить фильтр")

	if outcome, err := server.NextColumnFromBot(t.Context(), next.Id); err != nil || outcome.Kind != telegram.OutcomeDone {
		t.Fatalf("NextColumnFromBot: outcome %d, err %v; want OutcomeDone", outcome.Kind, err)
	}

	wantCopies(t, a, next, 1, "«В следующую колонку» into Готово")

	// A move into a non-Final column is no completion.
	moved := recurringTask(t, a, board, board.Columns[0], "Протереть пыль")

	if _, err := server.NextColumnFromBot(t.Context(), moved.Id); err != nil {
		t.Fatalf("NextColumnFromBot into «В работе»: %v", err)
	}

	wantCopies(t, a, moved, 0, "«В следующую колонку» into «В работе»")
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

	// 057 AC-2, Bot half: «На завтра» gives a `monthly` Recurrence without a
	// day number the day of its first Deadline (P-27 «Каждый месяц»).
	t.Run("month_day", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Оплатить свет")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "recurrence": recurrenceRule("monthly", nil, nil)})
		wantMonthDay(t, a, task.Id, 0, "monthly without a Deadline")

		if _, err := botServer(a).PostponeFromBot(t.Context(), task.Id, telegram.PostponeTomorrow); err != nil {
			t.Fatalf("PostponeFromBot: %v", err)
		}

		wantMonthDay(t, a, task.Id, 15, "«На завтра» at 2026-10-14 11:00 Moscow")

		if got, want := readStoredTask(t, a, task.Id).Version, task.Version+1; got != want {
			t.Errorf("version: got %d, want %d (one bump)", got, want)
		}

		// A later Postpone keeps the day.
		if _, err := botServer(a).PostponeFromBot(t.Context(), task.Id, telegram.PostponeWeek); err != nil {
			t.Fatalf("PostponeFromBot week: %v", err)
		}

		wantMonthDay(t, a, task.Id, 15, "«Через неделю» after the first Deadline")
	})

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

// The Linked chat, its user and the public URL of 056's AC block.
const (
	captureChat      = 555
	captureUser      = 777
	capturePublicURL = "http://192.168.1.10:8080"
)

// captureInstance is one Instance of the capture tests: the Bot service the app
// wires to the Server and the fake client behind it.
type captureInstance struct {
	a       *testAPI
	service *telegram.Service
	fake    *telegramtest.FakeAPI
}

// newCaptureInstance starts an Instance whose Bot is linked to chat 555 and
// user 777, with the public URL set and the reminders engine over the harness
// database and clock as the Quiet hours rule, the way NewServices wires it. A
// seeded Instance holds the demo dataset of seed.md at the reference now.
func newCaptureInstance(t *testing.T, seeded bool) *captureInstance {
	t.Helper()

	fake := &telegramtest.FakeAPI{}
	a, service := newTestAPIWithTelegram(t, fake)

	if seeded {
		root, err := os.OpenRoot(a.dataDir)
		if err != nil {
			t.Fatalf("open the data dir root: %v", err)
		}

		t.Cleanup(func() {
			if err := root.Close(); err != nil {
				t.Errorf("close the data dir root: %v", err)
			}
		})

		if _, err := seed.Run(t.Context(), a.db, root, a.clock); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	// LinkedChat ensures the link row; the ids are then written directly.
	if _, _, _, err := service.LinkedChat(t.Context()); err != nil {
		t.Fatalf("LinkedChat: %v", err)
	}

	execSQL(t, a, "UPDATE telegram_link SET chat_id = ?, user_id = ?, state = 'linked' WHERE id = 1",
		captureChat, captureUser)
	execSQL(t, a, "UPDATE settings SET public_url = ? WHERE id = 1", capturePublicURL)

	service.SetQuietSource(reminders.New(reminders.Options{DB: a.db, Clock: a.clock, Telegram: service}))

	return &captureInstance{a: a, service: service, fake: fake}
}

// execSQL runs one fixture statement.
func execSQL(t *testing.T, a *testAPI, query string, args ...any) {
	t.Helper()

	if _, err := a.db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// send hands one text message of a private chat to a Bot service.
func (c *captureInstance) send(service *telegram.Service, chatID, userID int64, messageID int, text string) {
	service.HandleUpdate(context.Background(), nil, &models.Update{Message: &models.Message{
		ID:   messageID,
		Chat: models.Chat{ID: chatID, Type: models.ChatTypePrivate},
		From: &models.User{ID: userID, Username: "owner"},
		Text: text,
	}})
}

// capture sends one message of the Linked chat and its user to the app's Bot.
func (c *captureInstance) capture(messageID int, text string) {
	c.send(c.service, captureChat, captureUser, messageID, text)
}

// tasksTitled counts the Tasks of one Title.
func (c *captureInstance) tasksTitled(t *testing.T, title string) int {
	t.Helper()

	return countRows(t, c.a, "SELECT COUNT(*) FROM tasks WHERE title = ?", title)
}

// taskTitled answers the id of the one Task of a Title.
func (c *captureInstance) taskTitled(t *testing.T, title string) int64 {
	t.Helper()

	var id int64

	if err := c.a.db.QueryRowContext(t.Context(), "SELECT id FROM tasks WHERE title = ?", title).Scan(&id); err != nil {
		t.Fatalf("find the Task %q: %v", title, err)
	}

	return id
}

// tagID answers the id of one seeded Tag by its name key.
func (c *captureInstance) tagID(t *testing.T, nameKey string) int64 {
	t.Helper()

	var id int64

	if err := c.a.db.QueryRowContext(t.Context(), "SELECT id FROM tags WHERE name_key = ?", nameKey).Scan(&id); err != nil {
		t.Fatalf("find the Tag %q: %v", nameKey, err)
	}

	return id
}

// replyKeyboard is the inline keyboard of one sent message as Telegram reads it.
func replyKeyboard(t *testing.T, markup models.ReplyMarkup) string {
	t.Helper()

	raw, err := json.Marshal(markup)
	if err != nil {
		t.Fatalf("marshal the keyboard: %v", err)
	}

	return string(raw)
}

// TestCaptureFromBot is 056 AC-2 and AC-3 over a real database (P-26.1, P-26,
// P-16.1, P-16.2, data-model.md 00012).
func TestCaptureFromBot(t *testing.T) {
	t.Run("the AC-2 message", testCaptureAC2)
	t.Run("the Description, its checklist and a Final column", testCaptureFinalColumn)
	t.Run("no project", testCaptureNoProject)
	t.Run("a redelivery, a restart and a lower id", testCaptureRepeated)
	t.Run("other chats, other users and commands", testCaptureIgnored)
	t.Run("a new link starts a new sequence", testCaptureRelink)
}

// testCaptureAC2 is the AC-2 message on the seeded database, with «Уведомления»
// off and then inside the Quiet hours.
func testCaptureAC2(t *testing.T) {
	c := newCaptureInstance(t, true)

	// «Уведомления» off: the reply is an answer and goes out (P-26).
	execSQL(t, c.a, "UPDATE settings SET notifications_enabled = 0 WHERE id = 1")

	c.capture(100, "Позвонить маме #дом")

	id := c.taskTitled(t, "Позвонить маме")
	task := getTask(t, c.a, id)
	todo := seededColumn(t, c.a, "Дом", "Сделать")

	if task.ProjectId != todo.ProjectId || task.ColumnId != todo.Id {
		t.Errorf("target: got project %d column %d, want «Дом» · «Сделать» (%d, %d)",
			task.ProjectId, task.ColumnId, todo.ProjectId, todo.Id)
	}

	if task.Position != 4 {
		t.Errorf("position: got %d, want 4 (the end of «Сделать»)", task.Position)
	}

	if task.Description != "" || task.Version != 1 || task.CompletedAt != nil {
		t.Errorf("task: got description %q, version %d, completedAt %v; want \"\", 1, nil",
			task.Description, task.Version, task.CompletedAt)
	}

	if task.CreatedAt != testNow.UnixMilli() || task.UpdatedAt != testNow.UnixMilli() {
		t.Errorf("timestamps: got %d / %d, want %d", task.CreatedAt, task.UpdatedAt, testNow.UnixMilli())
	}

	wantIDList(t, "tagIds", task.TagIds, c.tagID(t, "дом"))

	sent := c.fake.SentMessages()
	if len(sent) != 1 {
		t.Fatalf("replies: got %d, want 1", len(sent))
	}

	if want := "✅ Создана: <b>Позвонить маме</b>\nДом · Сделать"; sent[0].Text != want {
		t.Errorf("reply: got %q, want %q", sent[0].Text, want)
	}

	if chatID, ok := sent[0].ChatID.(int64); !ok || chatID != captureChat {
		t.Errorf("reply chat: got %v, want %d", sent[0].ChatID, captureChat)
	}

	wantKeyboard := fmt.Sprintf(`{"inline_keyboard":[[{"text":"Открыть","url":"%s/tasks/%d"},`+
		`{"text":"В план на сегодня","callback_data":"v1:plantoday:%d"}]]}`, capturePublicURL, id, id)
	if got := replyKeyboard(t, sent[0].ReplyMarkup); got != wantKeyboard {
		t.Errorf("keyboard: got %s, want %s", got, wantKeyboard)
	}

	// 11:00 in Moscow is outside the seeded Quiet hours 23:00–08:00.
	if sent[0].DisableNotification {
		t.Error("DisableNotification at 11:00: got true, want false")
	}

	// 23:30 in Moscow is inside them: the next reply is silent (P-16.2).
	c.a.clock.Set(time.Date(2026, 10, 14, 20, 30, 0, 0, time.UTC))
	c.capture(101, "Купить хлеб")

	sent = c.fake.SentMessages()
	if len(sent) != 2 || !sent[1].DisableNotification {
		t.Fatalf("replies: got %d, want a second one with DisableNotification true", len(sent))
	}
}

// testCaptureFinalColumn is a capture with a Description into a chosen Final
// column: Completed at once (P-6), the checklist counts and the search text of
// createTask and updateTask.
func testCaptureFinalColumn(t *testing.T) {
	c := newCaptureInstance(t, true)
	done := seededColumn(t, c.a, "Дом", "Готово")

	execSQL(t, c.a, "UPDATE settings SET capture_column_id = ? WHERE id = 1", done.Id)

	c.capture(100, "Купить к ужину #ДОМ #новое\n\n- [ ] молоко\n- [x] хлеб\n")

	id := c.taskTitled(t, "Купить к ужину #новое")
	task := getTask(t, c.a, id)

	// «Готово» of «Дом» holds the two seeded Tasks, the Archived one included.
	if task.ColumnId != done.Id || task.Position != 2 {
		t.Errorf("place: got column %d position %d, want «Готово» %d at 2", task.ColumnId, task.Position, done.Id)
	}

	if task.CompletedAt == nil || *task.CompletedAt != testNow.UnixMilli() {
		t.Errorf("completedAt: got %v, want %d", task.CompletedAt, testNow.UnixMilli())
	}

	if want := "- [ ] молоко\n- [x] хлеб"; task.Description != want {
		t.Errorf("description: got %q, want %q", task.Description, want)
	}

	if task.ChecklistTotal != 2 || task.ChecklistDone != 1 {
		t.Errorf("checklist: got %d/%d, want 1/2", task.ChecklistDone, task.ChecklistTotal)
	}

	stored := readStoredTask(t, c.a, id)
	if want := markdown.SearchText("Купить к ужину #новое", "- [ ] молоко\n- [x] хлеб"); stored.SearchText != want {
		t.Errorf("search_text: got %q, want %q", stored.SearchText, want)
	}

	wantIDList(t, "tagIds", task.TagIds, c.tagID(t, "дом"))

	sent := c.fake.SentMessages()
	if len(sent) != 1 || sent[0].Text != "✅ Создана: <b>Купить к ужину #новое</b>\nДом · Готово" {
		t.Errorf("replies: got %d, want the one capture reply", len(sent))
	}
}

// testCaptureNoProject is AC-3 without a Project: one answer, no Task, and no
// second answer to a redelivery.
func testCaptureNoProject(t *testing.T) {
	c := newCaptureInstance(t, false)

	c.capture(100, "Позвонить маме")
	c.capture(100, "Позвонить маме")

	if got := countRows(t, c.a, "SELECT COUNT(*) FROM tasks"); got != 0 {
		t.Errorf("tasks: got %d, want 0", got)
	}

	sent := c.fake.SentMessages()
	if len(sent) != 1 || sent[0].Text != telegram.TextNoProject {
		t.Fatalf("replies: got %d, want the one answer %q", len(sent), telegram.TextNoProject)
	}

	if sent[0].ReplyMarkup != nil {
		t.Errorf("keyboard: got %+v, want none", sent[0].ReplyMarkup)
	}
}

// testCaptureRepeated is AC-3's guard: the same id twice, then again through a
// new Bot service over the same database (a restart), then a lower id.
func testCaptureRepeated(t *testing.T) {
	c := newCaptureInstance(t, true)

	c.capture(100, "Позвонить маме")
	c.capture(100, "Позвонить маме")

	restarted := &telegramtest.FakeAPI{}
	service := telegram.NewService(telegram.Options{
		API: restarted, DB: c.a.db, Clock: c.a.clock, Configured: true,
	})
	service.SetSleep(func(ctx context.Context, _ time.Duration) error { return ctx.Err() })
	service.SetTaskActions(botServer(c.a))

	c.send(service, captureChat, captureUser, 100, "Позвонить маме")
	c.send(service, captureChat, captureUser, 99, "Позвонить маме")

	if got := c.tasksTitled(t, "Позвонить маме"); got != 1 {
		t.Errorf("tasks: got %d, want 1", got)
	}

	if got := len(c.fake.SentMessages()) + len(restarted.SentMessages()); got != 1 {
		t.Errorf("replies: got %d, want 1", got)
	}
}

// testCaptureIgnored is AC-3's strangers: the user in another chat, another
// user in the Linked chat and /help create nothing, answer nothing and leave
// the guard where it was.
func testCaptureIgnored(t *testing.T) {
	c := newCaptureInstance(t, true)
	before := countRows(t, c.a, "SELECT COUNT(*) FROM tasks")

	c.send(c.service, 556, captureUser, 100, "Позвонить маме")
	c.send(c.service, captureChat, 778, 101, "Позвонить маме")
	c.capture(102, "/help")

	if got := countRows(t, c.a, "SELECT COUNT(*) FROM tasks"); got != before {
		t.Errorf("tasks: got %d, want %d", got, before)
	}

	if sent := c.fake.SentMessages(); len(sent) != 0 {
		t.Errorf("replies: got %d, want none", len(sent))
	}

	c.capture(1, "Позвонить маме")

	if got := c.tasksTitled(t, "Позвонить маме"); got != 1 {
		t.Errorf("tasks after message 1: got %d, want 1", got)
	}
}

// testCaptureRelink is AC-3's new link: after /start <code> the stored id is
// cleared, so message 1 of the new sequence is captured (data-model.md 00012).
func testCaptureRelink(t *testing.T) {
	c := newCaptureInstance(t, true)

	c.capture(100, "Позвонить маме")

	hash := sha256.Sum256([]byte("relink-code"))

	err := store.New(c.a.db).SetTelegramPending(t.Context(), store.SetTelegramPendingParams{
		PendingCodeHash:  hash[:],
		PendingExpiresAt: sql.NullInt64{Int64: c.a.clock.Now().Add(telegram.LinkValidity).UnixMilli(), Valid: true},
		UpdatedAt:        c.a.clock.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("SetTelegramPending: %v", err)
	}

	c.capture(101, "/start relink-code")

	if sent := c.fake.SentMessages(); len(sent) != 2 || sent[1].Text != telegram.TextLinked {
		t.Fatalf("replies: got %d, want the capture reply and %q", len(sent), telegram.TextLinked)
	}

	c.capture(1, "Записать показания счётчика")

	if got := c.tasksTitled(t, "Записать показания счётчика"); got != 1 {
		t.Errorf("tasks after the new link: got %d, want 1", got)
	}
}

// TestTodayWiring proves the wiring of NewServices (056 Part B): the Bot service
// the app builds reads `/today` and the Quiet hours from the reminders engine.
// Only its client is replaced by the fake; the seeded lists of AC-4 come back.
func TestTodayWiring(t *testing.T) {
	fake := &telegramtest.FakeAPI{}

	var service *telegram.Service

	a := newTestAPIWith(t, true, func(harness *harnessDeps) {
		service = harness.Services.Telegram
		service.SetAPI(fake)
		service.SetSleep(func(ctx context.Context, _ time.Duration) error { return ctx.Err() })
	})

	root, err := os.OpenRoot(a.dataDir)
	if err != nil {
		t.Fatalf("open the data dir root: %v", err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close the data dir root: %v", err)
		}
	})

	if _, err := seed.Run(t.Context(), a.db, root, a.clock); err != nil {
		t.Fatalf("seed.Run: %v", err)
	}

	if _, _, _, err := service.LinkedChat(t.Context()); err != nil {
		t.Fatalf("LinkedChat: %v", err)
	}

	execSQL(t, a, "UPDATE telegram_link SET chat_id = ?, user_id = ?, state = 'linked' WHERE id = 1",
		captureChat, captureUser)

	today := func(messageID int) {
		service.HandleUpdate(t.Context(), nil, &models.Update{Message: &models.Message{
			ID:   messageID,
			Chat: models.Chat{ID: captureChat, Type: models.ChatTypePrivate},
			From: &models.User{ID: captureUser},
			Text: "/today",
		}})
	}

	today(200)

	// 23:30 in Moscow is inside the seeded Quiet hours 23:00–08:00.
	a.clock.Set(time.Date(2026, 10, 14, 20, 30, 0, 0, time.UTC))
	today(201)

	sent := fake.SentMessages()
	if len(sent) != 2 {
		t.Fatalf("replies: got %d, want 2", len(sent))
	}

	want := "<b>План на сегодня</b>\n" +
		"• Подготовить отчёт за квартал\n" +
		"• Починить кран на кухне\n" +
		"• Выбрать плитку для ванной\n" +
		"\n" +
		"<b>Сегодня срок</b>\n" +
		"• Починить кран на кухне · Дом · 18:00\n" +
		"• Созвон с подрядчиком · Работа"
	if sent[0].Text != want {
		t.Errorf("reply: got %q, want %q", sent[0].Text, want)
	}

	if sent[0].DisableNotification || !sent[1].DisableNotification {
		t.Errorf("DisableNotification at 11:00 and 23:30: got %t and %t, want false and true",
			sent[0].DisableNotification, sent[1].DisableNotification)
	}
}

// TestAcceptPlanFromBot is 058 AC-5 end to end: the morning Digest of an
// Instance with an empty Day plan and two Pool Tasks offers today's Plan draft,
// and «Принять план» accepts it through the Server (P-16.4 (C2), A-11). A
// press from another chat, data that is no real date and a press on a past
// draft date change nothing.
func TestAcceptPlanFromBot(t *testing.T) {
	c := newCaptureInstance(t, false)
	a := c.a

	setTimeZone(t, a, "Europe/Moscow")
	execSQL(t, a, "UPDATE settings SET digest_time = '09:00', last_digest_date = '2026-10-13' WHERE id = 1")

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	updateColumn(t, a, board.Columns[0].Id, map[string]any{"isPool": true})

	first := newTask(t, a, board, "Первая")
	second := newTask(t, a, board, "Вторая")

	engine := reminders.New(reminders.Options{DB: a.db, Clock: a.clock, Telegram: c.service})
	if err := engine.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}

	sent := c.fake.SentMessages()
	if len(sent) != 1 {
		t.Fatalf("sends: got %d, want the one Digest", len(sent))
	}

	if got, want := replyKeyboard(t, sent[0].ReplyMarkup), `{"inline_keyboard":[`+
		`[{"text":"Принять план","callback_data":"v1:acceptplan:20261014"},`+
		`{"text":"Открыть план","url":"`+capturePublicURL+`/plan"}],`+
		`[{"text":"Открыть «Сроки»","url":"`+capturePublicURL+`/"}]]}`; got != want {
		t.Fatalf("Digest keyboard: got %q, want %q", got, want)
	}

	markup, ok := sent[0].ReplyMarkup.(*models.InlineKeyboardMarkup)
	if !ok {
		t.Fatalf("Digest markup: got %T", sent[0].ReplyMarkup)
	}

	data := markup.InlineKeyboard[0][0].CallbackData
	if data != "v1:acceptplan:20261014" {
		t.Fatalf("«Принять план» data: got %q, want v1:acceptplan:20261014", data)
	}

	press := func(id string, chatID int64, messageID int, data string) {
		c.service.HandleUpdate(t.Context(), nil, &models.Update{CallbackQuery: &models.CallbackQuery{
			ID:   id,
			From: models.User{ID: captureUser},
			Data: data,
			Message: models.MaybeInaccessibleMessage{
				Type: models.MaybeInaccessibleMessageTypeMessage,
				Message: &models.Message{
					ID:   messageID,
					Chat: models.Chat{ID: chatID, Type: models.ChatTypePrivate},
					Text: "Предлагаю на сегодня\n• Первая\n• Вторая",
				},
			},
		}})
	}

	unchanged := func(what string) {
		t.Helper()

		for _, task := range []apigen.Task{first, second} {
			if got := getTask(t, a, task.Id); got.Version != task.Version || got.PlanDate != nil {
				t.Errorf("%s: %q got planDate %v, version %d; want unchanged", what, task.Title, got.PlanDate, got.Version)
			}
		}
	}

	answers := func() []string {
		texts := make([]string, 0, len(c.fake.Answered))
		for _, answer := range c.fake.Answered {
			texts = append(texts, answer.Text)
		}

		return texts
	}

	press("other-chat", 556, 42, data)
	unchanged("a press from chat 556")

	if got := answers(); len(got) != 1 || got[0] != telegram.TextNoAccessButton {
		t.Errorf("answers after chat 556: got %q, want [%q]", got, telegram.TextNoAccessButton)
	}

	press("no-date", captureChat, 42, "v1:acceptplan:20261340")
	unchanged("v1:acceptplan:20261340")

	if got := answers(); len(got) != 2 || got[1] != "" {
		t.Errorf("answers after 20261340: got %q, want a second empty one", got)
	}

	if edited := c.fake.EditedMessages(); len(edited) != 0 {
		t.Fatalf("edits before the accept: got %d, want none", len(edited))
	}

	press("accept", captureChat, 42, data)

	for _, task := range []apigen.Task{first, second} {
		if got := getTask(t, a, task.Id); got.PlanDate == nil || *got.PlanDate != "2026-10-14" || got.Version != task.Version+1 {
			t.Errorf("%q: got planDate %v, version %d; want 2026-10-14, %d", task.Title, got.PlanDate, got.Version, task.Version+1)
		}
	}

	if draft := getDayPlan(t, a, "").Draft; draft != nil {
		t.Errorf("draft after the accept: got %d items, want null", len(draft.Items))
	}

	wantPlanEdit(t, c.fake, 0, telegram.LinePlanAccepted)

	// A press on a past draft date: one answer, no Task change, and the line of
	// F-8 (a) on a message that was not handled yet.
	before := []apigen.Task{getTask(t, a, first.Id), getTask(t, a, second.Id)}

	press("past", captureChat, 43, "v1:acceptplan:20261013")

	for _, task := range before {
		if got := getTask(t, a, task.Id); got.Version != task.Version {
			t.Errorf("%q after the past press: version %d, want %d", task.Title, got.Version, task.Version)
		}
	}

	if got := answers(); len(got) != 4 || got[3] != "" {
		t.Errorf("answers: got %q, want 4 with an empty last one", got)
	}

	wantPlanEdit(t, c.fake, 1, telegram.LinePlanGone)
}

// wantPlanEdit proves edit number index of a «Принять план» press: the line
// appended to the text and no keyboard left.
func wantPlanEdit(t *testing.T, fake *telegramtest.FakeAPI, index int, line string) {
	t.Helper()

	edited := fake.EditedMessages()
	if len(edited) != index+1 {
		t.Fatalf("edits: got %d, want %d", len(edited), index+1)
	}

	if want := "Предлагаю на сегодня\n• Первая\n• Вторая\n\n" + line; edited[index].Text != want {
		t.Errorf("edit text: got %q, want %q", edited[index].Text, want)
	}

	markup, err := json.Marshal(edited[index].ReplyMarkup)
	if err != nil {
		t.Fatalf("marshal the edit markup: %v", err)
	}

	if got := string(markup); got != `{"inline_keyboard":[]}` {
		t.Errorf("edit markup: got %s, want no keyboard", got)
	}
}

// TestNextColumnFromBotFinalKind is task 059 AC-3: «В следующую колонку» into a
// Final column of the kind cancellation completes the Task and answers the move
// line with the Column name; into a Final column of the kind completion it
// answers «✅ Выполнено» (P-16.4, phase E).
func TestNextColumnFromBotFinalKind(t *testing.T) {
	t.Run("into_a_cancellation_column", func(t *testing.T) {
		a := newTestAPI(t)
		server := botServer(a)

		k, _, _ := finalKindBoards(t, a)
		cancelled := k.Columns[1]

		createTask(t, a, map[string]any{"projectId": k.Project.Id, "columnId": cancelled.Id, "title": "Уже отменено"})
		task := newTask(t, a, k, "Отменить подписку")

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		outcome, err := server.NextColumnFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("NextColumnFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomeMoved || outcome.ColumnName != "Отменено" {
			t.Errorf("outcome: got %+v, want moved to «Отменено»", outcome)
		}

		if got, want := fmt.Sprintf(telegram.LineMovedTo, outcome.ColumnName), "➡️ Перемещено в колонку «Отменено»"; got != want {
			t.Errorf("line: got %q, want %q", got, want)
		}

		wantColumnOrder(t, a, cancelled.Id, []string{"Уже отменено", "Отменить подписку"})

		if row := readTask(t, a.db, task.Id); !row.CompletedAt.Valid || row.CompletedAt.Int64 != now {
			t.Errorf("completedAt: got %v, want %d", row.CompletedAt, now)
		}
	})

	t.Run("into_a_completion_column", func(t *testing.T) {
		a := newTestAPI(t)
		server := botServer(a)

		_, _, p := finalKindBoards(t, a)
		task := newTask(t, a, p, "Починить кран")

		outcome, err := server.NextColumnFromBot(t.Context(), task.Id)
		if err != nil {
			t.Fatalf("NextColumnFromBot: %v", err)
		}

		if outcome.Kind != telegram.OutcomeDone {
			t.Errorf("outcome: got %+v, want done («✅ Выполнено»)", outcome)
		}

		wantColumnOrder(t, a, p.Columns[1].Id, []string{"Починить кран"})

		if row := readTask(t, a.db, task.Id); !row.CompletedAt.Valid {
			t.Error("completedAt: got NULL, want set")
		}
	})
}
