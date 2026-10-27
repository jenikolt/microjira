// callbacks_test.go proves the button presses of P-16.4 (AC-1 to AC-6): the
// answer, the Task change, the edited message with its result line and no
// keyboard, the access check, the duplicate guard and the edge cases of A-11.
package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/go-telegram/bot/models"

	"microjira/internal/telegram/telegramtest"
)

// The Linked chat, the sender and the message of the button tests (AC-1).
const (
	callbackChat    = 555
	callbackUser    = 777
	callbackMessage = 42
	callbackQueryID = "callback-1"
	// dueText is the text of the due Reminder as Telegram hands it back: plain
	// text, with the formatting in the entities.
	dueText = "⚠️ Срок наступил: Починить кран на кухне\nДом · В работе"
	// dueTitleOffset and dueTitleLength are the one bold entity of dueText: the
	// Title «Починить кран на кухне» in UTF-16 units (AC-1).
	dueTitleOffset = 18
	dueTitleLength = 22
)

// fakeActions is the Task logic the callback tests drive: it records its call in
// the fake client, so the one call order of AC-1 is visible, and answers one
// scripted outcome.
type fakeActions struct {
	api     *telegramtest.FakeAPI
	outcome ButtonOutcome
	capture CaptureOutcome
	err     error
}

// CompleteFromBot records the call and answers the scripted outcome.
func (f *fakeActions) CompleteFromBot(_ context.Context, taskID int64) (ButtonOutcome, error) {
	f.api.Record(fmt.Sprintf("CompleteFromBot(%d)", taskID))

	return f.outcome, f.err
}

// stepNames spell the Postpone steps in the recorded calls; «На завтра» keeps
// the 026 form `PostponeFromBot(<id>)`.
var stepNames = map[PostponeStep]string{PostponeHour: "hour", PostponeWeek: "week"}

// PostponeFromBot records the call with its step and answers the scripted
// outcome.
func (f *fakeActions) PostponeFromBot(_ context.Context, taskID int64, step PostponeStep) (ButtonOutcome, error) {
	if step == PostponeTomorrow {
		f.api.Record(fmt.Sprintf("PostponeFromBot(%d)", taskID))
	} else {
		f.api.Record(fmt.Sprintf("PostponeFromBot(%d, %s)", taskID, stepNames[step]))
	}

	return f.outcome, f.err
}

// MuteFromBot records the call and answers the scripted outcome.
func (f *fakeActions) MuteFromBot(_ context.Context, taskID int64) (ButtonOutcome, error) {
	f.api.Record(fmt.Sprintf("MuteFromBot(%d)", taskID))

	return f.outcome, f.err
}

// PlanTodayFromBot records the call and answers the scripted outcome.
func (f *fakeActions) PlanTodayFromBot(_ context.Context, taskID int64) (ButtonOutcome, error) {
	f.api.Record(fmt.Sprintf("PlanTodayFromBot(%d)", taskID))

	return f.outcome, f.err
}

// NextColumnFromBot records the call and answers the scripted outcome.
func (f *fakeActions) NextColumnFromBot(_ context.Context, taskID int64) (ButtonOutcome, error) {
	f.api.Record(fmt.Sprintf("NextColumnFromBot(%d)", taskID))

	return f.outcome, f.err
}

// CaptureFromBot records the call with its message id and text and answers the
// scripted capture outcome (056).
func (f *fakeActions) CaptureFromBot(_ context.Context, messageID int64, text string) (CaptureOutcome, error) {
	f.api.Record(fmt.Sprintf("CaptureFromBot(%d, %q)", messageID, text))

	return f.capture, f.err
}

// AcceptPlanFromBot records the call with its draft date and answers the
// scripted outcome (058).
func (f *fakeActions) AcceptPlanFromBot(_ context.Context, date string) (ButtonOutcome, error) {
	f.api.Record(fmt.Sprintf("AcceptPlanFromBot(%s)", date))

	return f.outcome, f.err
}

// newCallbackService is the Bot of the button tests: the Linked chat 555 with
// the user 777, an instant spacing and a fake Task logic.
func newCallbackService(t *testing.T) (*testService, *fakeActions) {
	t.Helper()

	fixture := newTestService(t, true)
	fixture.svc.SetSleep(noWaitSleep(fixture.clock))
	linkAs(t, fixture, callbackChat, callbackUser)

	actions := &fakeActions{api: fixture.api, outcome: ButtonOutcome{Kind: OutcomeDone}}
	fixture.svc.SetTaskActions(actions)

	return fixture, actions
}

// newUnlinkedCallbackService is the same Bot without any Linked chat (AC-4).
func newUnlinkedCallbackService(t *testing.T) (*testService, *fakeActions) {
	t.Helper()

	fixture := newTestService(t, true)
	fixture.svc.SetSleep(noWaitSleep(fixture.clock))

	actions := &fakeActions{api: fixture.api, outcome: ButtonOutcome{Kind: OutcomeDone}}
	fixture.svc.SetTaskActions(actions)

	return fixture, actions
}

// linkAs links one chat and one sender to the Bot: the button tests need the
// Linked chat 555 and the user 777, which are two different ids (AC-1).
func linkAs(t *testing.T, fixture *testService, chatID, userID int64) {
	t.Helper()

	fixture.link(t, chatID)

	if _, err := fixture.db.ExecContext(context.Background(),
		"UPDATE telegram_link SET user_id = ? WHERE id = 1", userID); err != nil {
		t.Fatalf("link user %d: %v", userID, err)
	}
}

// callbackMessageModel is the due Reminder as Telegram hands it back: the plain
// text and the one bold Title entity (AC-1).
func callbackMessageModel() *models.Message {
	return &models.Message{
		ID:   callbackMessage,
		Chat: models.Chat{ID: callbackChat, Type: models.ChatTypePrivate},
		Text: dueText,
		Entities: []models.MessageEntity{{
			Type:   models.MessageEntityTypeBold,
			Offset: dueTitleOffset,
			Length: dueTitleLength,
		}},
	}
}

// callbackUpdate builds one press on the due message: the Linked chat 555, the
// user 777 and the digits of the pressed button.
func callbackUpdate(data string) *models.Update {
	return &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:   callbackQueryID,
		From: models.User{ID: callbackUser},
		Data: data,
		Message: models.MaybeInaccessibleMessage{
			Type:    models.MaybeInaccessibleMessageTypeMessage,
			Message: callbackMessageModel(),
		},
	}}
}

// wantCalls proves the one call order of AC-1.
func wantCalls(t *testing.T, fixture *testService, want ...string) {
	t.Helper()

	got := fixture.api.Calls

	if len(got) != len(want) {
		t.Fatalf("calls: got %v, want %v", got, want)
	}

	for index, name := range want {
		if got[index] != name {
			t.Errorf("call %d: got %q, want %q", index, got[index], name)
		}
	}
}

// wantEdit proves the one edit of a press: the text plus the line, the same
// entities, no parse mode, previews off and the empty keyboard, JSON included
// (AC-1).
func wantEdit(t *testing.T, fixture *testService, line string) {
	t.Helper()

	edited := fixture.api.EditedMessages()
	if len(edited) != 1 {
		t.Fatalf("edits: got %d, want 1", len(edited))
	}

	params := edited[0]

	if got, want := params.Text, dueText+"\n\n"+line; got != want {
		t.Errorf("edit text: got %q, want %q", got, want)
	}

	if chatID, ok := params.ChatID.(int64); !ok || chatID != callbackChat {
		t.Errorf("edit chat: got %v, want %d", params.ChatID, callbackChat)
	}

	if params.MessageID != callbackMessage {
		t.Errorf("edit message: got %d, want %d", params.MessageID, callbackMessage)
	}

	if len(params.Entities) != 1 || params.Entities[0].Type != models.MessageEntityTypeBold ||
		params.Entities[0].Offset != dueTitleOffset || params.Entities[0].Length != dueTitleLength {
		t.Errorf("edit entities: got %+v, want the one bold Title entity", params.Entities)
	}

	if params.ParseMode != "" {
		t.Errorf("edit parse mode: got %q, want none", params.ParseMode)
	}

	if params.LinkPreviewOptions == nil || params.LinkPreviewOptions.IsDisabled == nil || !*params.LinkPreviewOptions.IsDisabled {
		t.Errorf("edit link previews: got %+v, want them disabled", params.LinkPreviewOptions)
	}

	markup, err := json.Marshal(params.ReplyMarkup)
	if err != nil {
		t.Fatalf("marshal the edit markup: %v", err)
	}

	if got, want := string(markup), `{"inline_keyboard":[]}`; got != want {
		t.Errorf("edit reply markup: got %s, want %s", got, want)
	}
}

// wantAnswered proves the one answer of a press and its text.
func wantAnswered(t *testing.T, fixture *testService, text string) {
	t.Helper()

	answered := fixture.api.Answered
	if len(answered) != 1 {
		t.Fatalf("answers: got %d, want 1", len(answered))
	}

	if answered[0].CallbackQueryID != callbackQueryID {
		t.Errorf("answer query: got %q, want %q", answered[0].CallbackQueryID, callbackQueryID)
	}

	if answered[0].Text != text {
		t.Errorf("answer text: got %q, want %q", answered[0].Text, text)
	}
}

// TestCallbackDone is AC-1.
func TestCallbackDone(t *testing.T) {
	fixture, _ := newCallbackService(t)

	deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))

	wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)", "EditMessageText")
	wantAnswered(t, fixture, "")
	wantEdit(t, fixture, LineDone)
}

// TestCallbackPostpone is AC-2.
func TestCallbackPostpone(t *testing.T) {
	t.Run("timed_deadline", func(t *testing.T) {
		fixture, actions := newCallbackService(t)
		actions.outcome = ButtonOutcome{
			Kind: OutcomePostponed, DeadlineDate: "2026-10-15", DeadlineTime: "18:00", Today: "2026-10-14",
		}

		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackPostpone, 42)))

		wantCalls(t, fixture, "AnswerCallbackQuery", "PostponeFromBot(42)", "EditMessageText")
		wantEdit(t, fixture, "➡️ Перенесено на завтра, 18:00")
	})

	t.Run("date_only_deadline", func(t *testing.T) {
		fixture, actions := newCallbackService(t)
		actions.outcome = ButtonOutcome{Kind: OutcomePostponed, DeadlineDate: "2026-10-15", Today: "2026-10-14"}

		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackPostpone, 42)))

		wantCalls(t, fixture, "AnswerCallbackQuery", "PostponeFromBot(42)", "EditMessageText")
		wantEdit(t, fixture, "➡️ Перенесено на завтра")
	})
}

// TestCallbackOutcomes is AC-3.
func TestCallbackOutcomes(t *testing.T) {
	cases := []struct {
		name    string
		outcome OutcomeKind
		line    string
	}{
		{name: "deleted", outcome: OutcomeDeleted, line: TextTaskDeleted},
		{name: "already_completed", outcome: OutcomeAlreadyCompleted, line: TextAlreadyCompleted},
		{name: "no_final_column", outcome: OutcomeNoFinalColumn, line: TextNoFinalColumn},
	}

	for _, test := range cases {
		t.Run("done_"+test.name, func(t *testing.T) {
			fixture, actions := newCallbackService(t)
			actions.outcome = ButtonOutcome{Kind: test.outcome}

			deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))

			wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)", "EditMessageText")
			wantEdit(t, fixture, test.line)
		})

		t.Run("postpone_"+test.name, func(t *testing.T) {
			fixture, actions := newCallbackService(t)
			actions.outcome = ButtonOutcome{Kind: test.outcome}

			deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackPostpone, 42)))

			wantCalls(t, fixture, "AnswerCallbackQuery", "PostponeFromBot(42)", "EditMessageText")
			wantEdit(t, fixture, test.line)
		})
	}
}

// TestCallbackAccess is AC-4.
func TestCallbackAccess(t *testing.T) {
	t.Run("another_user", func(t *testing.T) {
		fixture, _ := newCallbackService(t)
		query := callbackUpdate(fmt.Sprintf(CallbackDone, 42))
		query.CallbackQuery.From.ID = 888

		deliver(fixture, query)

		wantCalls(t, fixture, "AnswerCallbackQuery")
		wantAnswered(t, fixture, TextNoAccessButton)

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})

	t.Run("another_chat", func(t *testing.T) {
		fixture, _ := newCallbackService(t)
		query := callbackUpdate(fmt.Sprintf(CallbackDone, 42))
		query.CallbackQuery.Message.Message.Chat.ID = 556

		deliver(fixture, query)

		wantCalls(t, fixture, "AnswerCallbackQuery")
		wantAnswered(t, fixture, TextNoAccessButton)

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})

	// 055 AC-6: a press on a new button from user 777 in chat 556 gets the one
	// answer «Нет доступа», and neither an action call nor an edit follows.
	for _, format := range []string{CallbackHour, CallbackWeek, CallbackMute, CallbackPlanToday, CallbackNextColumn} {
		t.Run("another_chat_"+format, func(t *testing.T) {
			fixture, _ := newCallbackService(t)
			query := callbackUpdate(fmt.Sprintf(format, 42))
			query.CallbackQuery.Message.Message.Chat.ID = 556

			deliver(fixture, query)

			wantCalls(t, fixture, "AnswerCallbackQuery")
			wantAnswered(t, fixture, TextNoAccessButton)

			if edited := fixture.api.EditedMessages(); len(edited) != 0 {
				t.Fatalf("edits: got %d, want none", len(edited))
			}
		})
	}

	t.Run("no_linked_chat", func(t *testing.T) {
		fixture, _ := newUnlinkedCallbackService(t)

		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))

		wantCalls(t, fixture, "AnswerCallbackQuery")
		wantAnswered(t, fixture, TextNoAccessButton)

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})
}

// TestCallbackDoublePress is AC-5.
func TestCallbackDoublePress(t *testing.T) {
	fixture, _ := newCallbackService(t)
	query := fmt.Sprintf(CallbackDone, 42)

	deliver(fixture, callbackUpdate(query))
	deliver(fixture, callbackUpdate(query))

	wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)", "EditMessageText", "AnswerCallbackQuery")

	if edited := fixture.api.EditedMessages(); len(edited) != 1 {
		t.Fatalf("edits: got %d, want the one edit of the first press", len(edited))
	}

	if answered := fixture.api.Answered; len(answered) != 2 {
		t.Fatalf("answers: got %d, want one per press", len(answered))
	}
}

// TestCallbackEdgeCases is AC-6.
func TestCallbackEdgeCases(t *testing.T) {
	t.Run("foreign_protocol", func(t *testing.T) {
		fixture, _ := newCallbackService(t)

		for index, data := range []string{"v2:done:1", "v1:done:x", "v1:done:0", "v1:archive:1"} {
			deliver(fixture, callbackUpdate(data))

			answered := fixture.api.Answered
			if len(answered) != index+1 {
				t.Fatalf("data %q: got %d answers, want %d", data, len(answered), index+1)
			}

			if got := answered[index].Text; got != "" {
				t.Errorf("data %q: answer text %q, want none", data, got)
			}
		}

		wantCalls(t, fixture, "AnswerCallbackQuery", "AnswerCallbackQuery",
			"AnswerCallbackQuery", "AnswerCallbackQuery")

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})

	t.Run("answer_error", func(t *testing.T) {
		fixture, _ := newCallbackService(t)
		fixture.api.AnswerErr = errors.New("bad request: query is too old")

		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))

		// The action and the edit still run: A-11 ignores the answer error.
		wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)", "EditMessageText")
		wantEdit(t, fixture, LineDone)
	})

	t.Run("edit_error", func(t *testing.T) {
		fixture, _ := newCallbackService(t)
		fixture.api.EditErr = errors.New("bad request: message cannot be edited")

		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))
		deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackDone, 42)))

		// The failed edit still counts as handled, so the second press only
		// answers.
		wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)", "EditMessageText", "AnswerCallbackQuery")

		if edited := fixture.api.EditedMessages(); len(edited) != 1 {
			t.Fatalf("edits: got %d, want the one attempt of the first press", len(edited))
		}
	})

	t.Run("inaccessible_message", func(t *testing.T) {
		fixture, _ := newCallbackService(t)

		query := callbackUpdate(fmt.Sprintf(CallbackDone, 42))
		query.CallbackQuery.Message = models.MaybeInaccessibleMessage{
			Type: models.MaybeInaccessibleMessageTypeInaccessibleMessage,
			InaccessibleMessage: &models.InaccessibleMessage{
				Chat:      models.Chat{ID: callbackChat, Type: models.ChatTypePrivate},
				MessageID: callbackMessage,
			},
		}

		deliver(fixture, query)

		// The Task change stands; the old message has nothing to edit.
		wantCalls(t, fixture, "AnswerCallbackQuery", "CompleteFromBot(42)")
		wantAnswered(t, fixture, "")

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})

	t.Run("no_message", func(t *testing.T) {
		fixture, _ := newCallbackService(t)

		query := callbackUpdate(fmt.Sprintf(CallbackDone, 42))
		query.CallbackQuery.Message = models.MaybeInaccessibleMessage{}

		deliver(fixture, query)

		// Inline mode: there is no chat to check, so the press is no access.
		wantCalls(t, fixture, "AnswerCallbackQuery")
		wantAnswered(t, fixture, TextNoAccessButton)
	})
}

// TestCallbackNewActions is 055 AC-4 to AC-6, Bot half: the five actions of
// phase T reach their TaskActions method, and each outcome appends its line of
// P-16.4 (T) to the edited message.
func TestCallbackNewActions(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		call    string
		outcome ButtonOutcome
		line    string
	}{
		{
			name: "hour", data: CallbackHour, call: "PostponeFromBot(42, hour)",
			outcome: ButtonOutcome{Kind: OutcomePostponed, DeadlineDate: "2026-10-14", DeadlineTime: "19:00", Today: "2026-10-14"},
			line:    "➡️ Перенесено на сегодня, 19:00",
		},
		{
			name: "hour_past_midnight", data: CallbackHour, call: "PostponeFromBot(42, hour)",
			outcome: ButtonOutcome{Kind: OutcomePostponed, DeadlineDate: "2026-10-15", DeadlineTime: "00:30", Today: "2026-10-14"},
			line:    "➡️ Перенесено на завтра, 00:30",
		},
		{
			name: "week", data: CallbackWeek, call: "PostponeFromBot(42, week)",
			outcome: ButtonOutcome{Kind: OutcomePostponed, DeadlineDate: "2026-10-21", DeadlineTime: "18:00", Today: "2026-10-14"},
			line:    "➡️ Перенесено на 21 окт., 18:00",
		},
		{
			name: "week_date_only", data: CallbackWeek, call: "PostponeFromBot(42, week)",
			outcome: ButtonOutcome{Kind: OutcomePostponed, DeadlineDate: "2026-10-21", Today: "2026-10-14"},
			line:    "➡️ Перенесено на 21 окт.",
		},
		{
			name: "mute", data: CallbackMute, call: "MuteFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomeMuted}, line: "🔕 Напоминания выключены",
		},
		{
			name: "plan_today", data: CallbackPlanToday, call: "PlanTodayFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomePlanned}, line: "📅 Добавлено в план на сегодня",
		},
		{
			name: "next_moved", data: CallbackNextColumn, call: "NextColumnFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomeMoved, ColumnName: "В работе"}, line: "➡️ Перемещено в колонку «В работе»",
		},
		{
			name: "next_name_as_is", data: CallbackNextColumn, call: "NextColumnFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomeMoved, ColumnName: "A & <B>"}, line: "➡️ Перемещено в колонку «A & <B>»",
		},
		{
			name: "next_final", data: CallbackNextColumn, call: "NextColumnFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomeDone}, line: "✅ Выполнено",
		},
		{
			name: "next_last_column", data: CallbackNextColumn, call: "NextColumnFromBot(42)",
			outcome: ButtonOutcome{Kind: OutcomeLastColumn}, line: "Задача уже в последней колонке",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fixture, actions := newCallbackService(t)
			actions.outcome = test.outcome

			deliver(fixture, callbackUpdate(fmt.Sprintf(test.data, 42)))

			wantCalls(t, fixture, "AnswerCallbackQuery", test.call, "EditMessageText")
			wantAnswered(t, fixture, "")
			wantEdit(t, fixture, test.line)
		})
	}

	// 055 AC-6: a deleted, Completed or Archived Task gets the 026 lines from
	// every new button.
	calls := map[string]string{
		CallbackHour: "PostponeFromBot(42, hour)", CallbackWeek: "PostponeFromBot(42, week)",
		CallbackMute: "MuteFromBot(42)", CallbackPlanToday: "PlanTodayFromBot(42)",
		CallbackNextColumn: "NextColumnFromBot(42)",
	}

	for format, call := range calls {
		for kind, line := range map[OutcomeKind]string{
			OutcomeDeleted:          "Задача удалена",
			OutcomeAlreadyCompleted: "Уже выполнена",
		} {
			t.Run(fmt.Sprintf("%s_%d", call, kind), func(t *testing.T) {
				fixture, actions := newCallbackService(t)
				actions.outcome = ButtonOutcome{Kind: kind}

				deliver(fixture, callbackUpdate(fmt.Sprintf(format, 42)))

				wantCalls(t, fixture, "AnswerCallbackQuery", call, "EditMessageText")
				wantEdit(t, fixture, line)
			})
		}
	}
}

// TestCallbackAcceptPlan is 058 AC-5, Bot half: «Принять план» reaches
// AcceptPlanFromBot with the draft date, each outcome appends its line of
// P-16.4 (C2), a press from another chat gets «Нет доступа» only, and data whose
// digits are no real date gets the empty answer of 026.
func TestCallbackAcceptPlan(t *testing.T) {
	for _, test := range []struct {
		name string
		kind OutcomeKind
		line string
	}{
		{name: "accepted", kind: OutcomePlanAccepted, line: "✅ План принят"},
		{name: "gone", kind: OutcomePlanGone, line: "Черновик плана уже устарел"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture, actions := newCallbackService(t)
			actions.outcome = ButtonOutcome{Kind: test.kind}

			deliver(fixture, callbackUpdate(fmt.Sprintf(CallbackAcceptPlan, "20261014")))

			wantCalls(t, fixture, "AnswerCallbackQuery", "AcceptPlanFromBot(2026-10-14)", "EditMessageText")
			wantAnswered(t, fixture, "")
			wantEdit(t, fixture, test.line)
		})
	}

	t.Run("another_chat", func(t *testing.T) {
		fixture, _ := newCallbackService(t)
		query := callbackUpdate(fmt.Sprintf(CallbackAcceptPlan, "20261014"))
		query.CallbackQuery.Message.Message.Chat.ID = 556

		deliver(fixture, query)

		wantCalls(t, fixture, "AnswerCallbackQuery")
		wantAnswered(t, fixture, TextNoAccessButton)

		if edited := fixture.api.EditedMessages(); len(edited) != 0 {
			t.Fatalf("edits: got %d, want none", len(edited))
		}
	})

	for _, data := range []string{
		"v1:acceptplan:20261340", "v1:acceptplan:20260231", "v1:acceptplan:2026101",
		"v1:acceptplan:202610140", "v1:acceptplan:2026-10-14", "v1:acceptplan:+2026101", "v1:acceptplan:",
	} {
		t.Run("invalid_"+data, func(t *testing.T) {
			fixture, _ := newCallbackService(t)

			deliver(fixture, callbackUpdate(data))

			wantCalls(t, fixture, "AnswerCallbackQuery")
			wantAnswered(t, fixture, "")

			if edited := fixture.api.EditedMessages(); len(edited) != 0 {
				t.Fatalf("edits: got %d, want none", len(edited))
			}
		})
	}

	t.Run("data_fits_callback_data", func(t *testing.T) {
		if got := len(fmt.Sprintf(CallbackAcceptPlan, "20261014")); got != 22 {
			t.Errorf("length: got %d, want 22 (limit 64)", got)
		}
	})
}
