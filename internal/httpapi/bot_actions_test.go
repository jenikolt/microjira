// bot_actions_test.go proves the Task logic of the two Bot buttons of P-16.4
// over a real database (AC-7, AC-8): the completion through the body of
// CompleteTask and the Postpone through 013's UpdateTaskFields.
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

	if outcome.Kind != telegram.OutcomePostponed || outcome.DeadlineTime != clock {
		t.Errorf("outcome: got kind %d and time %q, want %d and %q",
			outcome.Kind, outcome.DeadlineTime, telegram.OutcomePostponed, clock)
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

		if _, err := botServer(a).PostponeFromBot(t.Context(), task.Id); err != nil {
			t.Fatalf("PostponeFromBot: %v", err)
		}

		after := getTask(t, a, task.Id)

		wantPlanDate(t, "getTask after «На завтра»", after.PlanDate, "2026-10-15")

		if after.DeadlineDate == nil || *after.DeadlineDate != "2026-10-15" {
			t.Errorf("deadlineDate: got %v, want 2026-10-15", after.DeadlineDate)
		}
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

	outcome, err := server.PostponeFromBot(t.Context(), timed.Id)
	if err != nil {
		t.Fatalf("PostponeFromBot: %v", err)
	}

	wantPostponed(t, a, timed.Id, before, "2026-10-15", "18:00",
		time.Date(2026, 10, 15, 15, 0, 0, 0, time.UTC), now, timed.Version+1, outcome)

	// A date-only Deadline stays date-only, and its moment is 00:00 of the next
	// local day (A-9).
	dateOnly := deadlineTask(t, a, board, "Купить краску", "2026-10-14", "")
	before = readStoredTask(t, a, dateOnly.Id)

	outcome, err = server.PostponeFromBot(t.Context(), dateOnly.Id)
	if err != nil {
		t.Fatalf("PostponeFromBot of a date-only Deadline: %v", err)
	}

	wantPostponed(t, a, dateOnly.Id, before, "2026-10-15", "",
		time.Date(2026, 10, 15, 21, 0, 0, 0, time.UTC), now, dateOnly.Version+1, outcome)

	// A Task without a Deadline gets a date-only Deadline tomorrow.
	noDeadline := newTask(t, a, board, "Без срока")
	before = readStoredTask(t, a, noDeadline.Id)

	outcome, err = server.PostponeFromBot(t.Context(), noDeadline.Id)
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

	outcome, err = server.PostponeFromBot(t.Context(), late.Id)
	if err != nil {
		t.Fatalf("PostponeFromBot after midnight: %v", err)
	}

	wantPostponed(t, a, late.Id, before, "2026-10-16", "18:00",
		time.Date(2026, 10, 16, 15, 0, 0, 0, time.UTC), now, late.Version+1, outcome)

	// A Completed Task keeps its Deadline and version (P-6, P-16.4).
	completed := newTask(t, a, board, "Сделанное")
	completeTask(t, a, completed.Id)

	completedRow := readTask(t, a.db, completed.Id)

	outcome, err = server.PostponeFromBot(t.Context(), completed.Id)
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
	outcome, err = server.PostponeFromBot(t.Context(), 999)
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

		outcome, err := server.PostponeFromBot(t.Context(), task.Id)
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
