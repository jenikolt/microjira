package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"microjira/internal/clock"
	"microjira/internal/telegram/telegramtest"
)

// The fake must stay a drop-in replacement of the real client (A-15).
var _ API = (*telegramtest.FakeAPI)(nil)

// linkedTestService is one service with a Linked chat and a recording sleep: the
// tests below never wait 1.1 real seconds.
type linkedTestService struct {
	*testService
	sleeps *sleepRecorder
}

// sleepRecorder records every wait of the 1.1 s spacing (P-16.5) and moves the
// fake clock forward by it, the way the real wait would (A-15).
type sleepRecorder struct {
	mu   sync.Mutex
	wait []time.Duration
	clk  *clock.Fake
}

// record appends one wait and returns it.
func (r *sleepRecorder) record(d time.Duration) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.wait = append(r.wait, d)

	return d
}

// waits returns a copy of the recorded waits.
func (r *sleepRecorder) waits() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]time.Duration(nil), r.wait...)
}

// newLinkedTestService links the chat 777 and installs an instant sleep.
func newLinkedTestService(t *testing.T) *linkedTestService {
	t.Helper()

	fixture := newTestService(t, true)
	fixture.link(t, 777)

	recorder := &sleepRecorder{clk: fixture.clock}

	fixture.svc.SetSleep(func(ctx context.Context, d time.Duration) error {
		recorder.record(d)
		recorder.clk.Advance(d)

		return ctx.Err()
	})

	return &linkedTestService{testService: fixture, sleeps: recorder}
}

// TestSendFallbackAndBlocked proves AC-6.
func TestSendFallbackAndBlocked(t *testing.T) {
	t.Run("params and keyboard", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		result, err := fixture.svc.Send(context.Background(), OutMessage{
			Text:   "Срок: <b>План</b>",
			Silent: true,
			Keyboard: [][]Button{{
				{Text: "Готово", Data: "v1:done:7"},
				{Text: ButtonOpenAgenda, URL: "http://nas.local:8080/tasks/7"},
			}},
		})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}

		if result.URLButtonAccepted != true {
			t.Fatalf("urlButtonAccepted: got false, want true")
		}

		if result.MessageID != 100 {
			t.Fatalf("messageId: got %d, want 100", result.MessageID)
		}

		sent := fixture.api.SentMessages()
		if len(sent) != 1 {
			t.Fatalf("SendMessage calls: got %d, want 1", len(sent))
		}

		params := sent[0]

		if params.ParseMode != models.ParseModeHTML {
			t.Errorf("parseMode: got %q, want %q", params.ParseMode, models.ParseModeHTML)
		}

		if params.LinkPreviewOptions == nil || params.LinkPreviewOptions.IsDisabled == nil ||
			!*params.LinkPreviewOptions.IsDisabled {
			t.Errorf("linkPreviewOptions: got %+v, want a disabled preview", params.LinkPreviewOptions)
		}

		if !params.DisableNotification {
			t.Error("disableNotification: got false, want true (Silent)")
		}

		markup, ok := params.ReplyMarkup.(*models.InlineKeyboardMarkup)
		if !ok {
			t.Fatalf("replyMarkup: got %T, want an inline keyboard", params.ReplyMarkup)
		}

		if len(markup.InlineKeyboard) != 1 {
			t.Fatalf("keyboard rows: got %d, want 1", len(markup.InlineKeyboard))
		}

		row := markup.InlineKeyboard[0]
		if len(row) != 2 {
			t.Fatalf("keyboard buttons: got %d, want 2", len(row))
		}

		if row[0].CallbackData != "v1:done:7" || row[0].Text != "Готово" {
			t.Errorf("first button: got %+v, want the callback button", row[0])
		}

		if row[1].URL != "http://nas.local:8080/tasks/7" || row[1].Text != ButtonOpenAgenda {
			t.Errorf("second button: got %+v, want the URL button", row[1])
		}
	})

	t.Run("no buttons means no keyboard", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: TextLinked}); err != nil {
			t.Fatalf("Send: %v", err)
		}

		sent := fixture.api.SentMessages()
		if sent[0].ReplyMarkup != nil {
			t.Fatalf("replyMarkup: got %#v, want nil", sent[0].ReplyMarkup)
		}

		if sent[0].DisableNotification {
			t.Error("disableNotification: got true, want false")
		}
	})

	t.Run("a rejected URL button resends as text", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorBadRequest, "BUTTON_URL_INVALID")}

		result, err := fixture.svc.Send(context.Background(), OutMessage{
			Text: "Пока сервер был недоступен",
			Keyboard: [][]Button{{
				{Text: "Готово", Data: "v1:done:7"},
				{Text: ButtonOpenAgenda, URL: "http://nas.local/a?x=1&y=2"},
			}},
		})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}

		if result.URLButtonAccepted {
			t.Fatal("urlButtonAccepted: got true, want false")
		}

		sent := fixture.api.SentMessages()
		if len(sent) != 2 {
			t.Fatalf("SendMessage calls: got %d, want 2", len(sent))
		}

		wantText := "Пока сервер был недоступен\n\n" + "http://nas.local/a?x=1&amp;y=2"
		if sent[1].Text != wantText {
			t.Fatalf("second text: got %q, want %q", sent[1].Text, wantText)
		}

		markup, ok := sent[1].ReplyMarkup.(*models.InlineKeyboardMarkup)
		if !ok {
			t.Fatalf("second replyMarkup: got %T, want an inline keyboard", sent[1].ReplyMarkup)
		}

		if len(markup.InlineKeyboard[0]) != 1 || markup.InlineKeyboard[0][0].CallbackData != "v1:done:7" {
			t.Fatalf("second keyboard: got %+v, want the callback button only", markup.InlineKeyboard[0])
		}

		if strings.Contains(sent[1].Text, "&y=2") {
			t.Error("second text: the raw URL reached the message, want the escaped one")
		}
	})

	t.Run("a 400 without URL buttons comes back", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		failure := fmt.Errorf("%w, %s", bot.ErrorBadRequest, "can't parse entities")
		fixture.api.SendErrs = []error{failure}

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "text"}); !errors.Is(err, bot.ErrorBadRequest) {
			t.Fatalf("Send: got %v, want the 400", err)
		}

		if calls := len(fixture.api.SentMessages()); calls != 1 {
			t.Fatalf("SendMessage calls: got %d, want 1 (no fallback)", calls)
		}
	})

	t.Run("a 403 marks the bot blocked", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorForbidden, "bot was blocked by the user")}

		_, err := fixture.svc.Send(context.Background(), OutMessage{Text: TextLinked})
		if !errors.Is(err, bot.ErrorForbidden) {
			t.Fatalf("Send: got %v, want the 403", err)
		}

		if got := fixture.status(t).State; got != StateBlocked {
			t.Fatalf("state: got %q, want %q", got, StateBlocked)
		}
	})

	t.Run("without a Linked chat", func(t *testing.T) {
		fixture := newTestService(t, true)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: TextLinked}); !errors.Is(err, ErrNotLinked) {
			t.Fatalf("Send: got %v, want ErrNotLinked", err)
		}

		if calls := len(fixture.api.SentMessages()); calls != 0 {
			t.Fatalf("SendMessage calls: got %d, want 0", calls)
		}
	})

	t.Run("without a token SendTest refuses", func(t *testing.T) {
		fixture := newTestService(t, false)

		if _, err := fixture.svc.SendTest(context.Background(), "http://nas.local:8080"); !errors.Is(err, ErrNotConfigured) {
			t.Fatalf("SendTest: got %v, want ErrNotConfigured", err)
		}
	})

	t.Run("SendTest carries the Agenda button", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		result, err := fixture.svc.SendTest(context.Background(), "http://nas.local:8080")
		if err != nil {
			t.Fatalf("SendTest: %v", err)
		}

		if !result.URLButtonAccepted {
			t.Fatal("urlButtonAccepted: got false, want true")
		}

		sent := fixture.api.SentMessages()
		if len(sent) != 1 || sent[0].Text != TextLinked {
			t.Fatalf("SendMessage calls: got %d with %q, want one with TextLinked", len(sent), sent[0].Text)
		}

		markup := sent[0].ReplyMarkup.(*models.InlineKeyboardMarkup)
		if got := markup.InlineKeyboard[0][0]; got.Text != ButtonOpenAgenda || got.URL != "http://nas.local:8080/" {
			t.Fatalf("button: got %+v, want %q to <public URL>/", got, ButtonOpenAgenda)
		}
	})

	t.Run("SendTest without a public URL sends no button", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		result, err := fixture.svc.SendTest(context.Background(), "")
		if err != nil {
			t.Fatalf("SendTest: %v", err)
		}

		if !result.URLButtonAccepted {
			t.Fatal("urlButtonAccepted: got false, want true")
		}

		if sent := fixture.api.SentMessages(); sent[0].ReplyMarkup != nil {
			t.Fatalf("replyMarkup: got %#v, want nil", sent[0].ReplyMarkup)
		}
	})
}

// TestSendSpacing proves AC-15: the 1.1 s distance of P-16.5 covers every
// SendMessage call, including the fallback resend.
func TestSendSpacing(t *testing.T) {
	t.Run("two sends at the same time", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "first"}); err != nil {
			t.Fatalf("first Send: %v", err)
		}

		if waits := fixture.sleeps.waits(); len(waits) != 0 {
			t.Fatalf("waits after the first send: got %v, want none", waits)
		}

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "second"}); err != nil {
			t.Fatalf("second Send: %v", err)
		}

		waits := fixture.sleeps.waits()
		if len(waits) != 1 || waits[0] != 1100*time.Millisecond {
			t.Fatalf("waits before the second send: got %v, want [1.1s]", waits)
		}

		if calls := len(fixture.api.SentMessages()); calls != 2 {
			t.Fatalf("SendMessage calls: got %d, want 2", calls)
		}
	})

	t.Run("two seconds later does not wait", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "first"}); err != nil {
			t.Fatalf("first Send: %v", err)
		}

		fixture.clock.Advance(2 * time.Second)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "second"}); err != nil {
			t.Fatalf("second Send: %v", err)
		}

		if waits := fixture.sleeps.waits(); len(waits) != 0 {
			t.Fatalf("waits: got %v, want none", waits)
		}
	})

	t.Run("the fallback resend waits", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorBadRequest, "BUTTON_URL_INVALID")}

		_, err := fixture.svc.Send(context.Background(), OutMessage{
			Text:     "text",
			Keyboard: [][]Button{{{Text: ButtonOpenAgenda, URL: "http://nas.local:8080/"}}},
		})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}

		waits := fixture.sleeps.waits()
		if len(waits) != 1 || waits[0] != 1100*time.Millisecond {
			t.Fatalf("waits: got %v, want [1.1s] between the rejected call and the resend", waits)
		}
	})

	t.Run("a cancelled context during the wait", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		if _, err := fixture.svc.Send(context.Background(), OutMessage{Text: "first"}); err != nil {
			t.Fatalf("first Send: %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// The request of the Owner goes away while the message waits: the wait
		// ends with the context error and no call follows (P-16.5).
		fixture.svc.SetSleep(func(ctx context.Context, d time.Duration) error {
			fixture.sleeps.record(d)
			cancel()

			return ctx.Err()
		})

		_, err := fixture.svc.Send(ctx, OutMessage{Text: "second"})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Send: got %v, want context.Canceled", err)
		}

		if calls := len(fixture.api.SentMessages()); calls != 1 {
			t.Fatalf("SendMessage calls: got %d, want 1", calls)
		}

		waits := fixture.sleeps.waits()
		if len(waits) != 1 || waits[0] != 1100*time.Millisecond {
			t.Fatalf("waits: got %v, want the one wait the cancel ended", waits)
		}
	})
}

// inlineTexts returns the labels of a sent keyboard, a row as `a|b` and the rows
// joined by ` / `.
func inlineTexts(t *testing.T, markup models.ReplyMarkup) string {
	t.Helper()

	inline, ok := markup.(*models.InlineKeyboardMarkup)
	if !ok {
		t.Fatalf("replyMarkup: got %T, want an inline keyboard", markup)
	}

	rows := make([]string, 0, len(inline.InlineKeyboard))

	for _, row := range inline.InlineKeyboard {
		texts := make([]string, 0, len(row))
		for _, button := range row {
			texts = append(texts, button.Text)
		}

		rows = append(rows, strings.Join(texts, "|"))
	}

	return strings.Join(rows, " / ")
}

// TestSendKeyboardRows is 055 AC-3, send half: the rows go out as given, and a
// 400 on a keyboard with a URL button resends the callback buttons re-flowed 2
// per row, with the link as text (P-16.5, A-11).
func TestSendKeyboardRows(t *testing.T) {
	due := RenderDue(testItem(), defaultDue, testToday, "http://nas.local:8080")

	t.Run("rows as given", func(t *testing.T) {
		fixture := newLinkedTestService(t)

		if _, err := fixture.svc.Send(context.Background(), due); err != nil {
			t.Fatalf("Send: %v", err)
		}

		sent := fixture.api.SentMessages()

		if got := inlineTexts(t, sent[0].ReplyMarkup); got != "Готово|На завтра / Открыть" {
			t.Errorf("keyboard: got %q, want «Готово|На завтра / Открыть»", got)
		}

		inline := sent[0].ReplyMarkup.(*models.InlineKeyboardMarkup)
		if got := inline.InlineKeyboard[1][0]; got.URL != "http://nas.local:8080/tasks/7" || got.CallbackData != "" {
			t.Errorf("«Открыть»: got %+v, want the URL button only", got)
		}

		if got := inline.InlineKeyboard[0][1]; got.CallbackData != "v1:postpone:7" || got.URL != "" {
			t.Errorf("«На завтра»: got %+v, want the callback button only", got)
		}
	})

	t.Run("a 400 resends the callback buttons with the link as text", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorBadRequest, "BUTTON_URL_INVALID")}

		result, err := fixture.svc.Send(context.Background(), due)
		if err != nil {
			t.Fatalf("Send: %v", err)
		}

		if result.URLButtonAccepted {
			t.Error("urlButtonAccepted: got true, want false")
		}

		sent := fixture.api.SentMessages()
		if len(sent) != 2 {
			t.Fatalf("SendMessage calls: got %d, want 2", len(sent))
		}

		if want := due.Text + "\n\nhttp://nas.local:8080/tasks/7"; sent[1].Text != want {
			t.Errorf("second text: got %q, want %q", sent[1].Text, want)
		}

		if got := inlineTexts(t, sent[1].ReplyMarkup); got != "Готово|На завтра" {
			t.Errorf("second keyboard: got %q, want «Готово|На завтра»", got)
		}
	})

	t.Run("a mixed row re-flows 2 per row", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorBadRequest, "BUTTON_URL_INVALID")}

		_, err := fixture.svc.Send(context.Background(), OutMessage{
			Text: "text",
			Keyboard: [][]Button{
				{{Text: "a", Data: "v1:done:1"}, {Text: "url", URL: "http://x/1"}},
				{{Text: "b", Data: "v1:mute:1"}, {Text: "c", Data: "v1:week:1"}},
			},
		})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}

		sent := fixture.api.SentMessages()

		if got := inlineTexts(t, sent[1].ReplyMarkup); got != "a|b / c" {
			t.Errorf("second keyboard: got %q, want «a|b / c»", got)
		}
	})

	t.Run("only URL buttons resend without a keyboard", func(t *testing.T) {
		fixture := newLinkedTestService(t)
		fixture.api.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorBadRequest, "BUTTON_URL_INVALID")}

		out := RenderDigest(DigestData{Today: []ReminderItem{testItem()}}, testToday, "http://nas.local:8080")

		if _, err := fixture.svc.Send(context.Background(), out); err != nil {
			t.Fatalf("Send: %v", err)
		}

		if sent := fixture.api.SentMessages(); sent[1].ReplyMarkup != nil {
			t.Errorf("second replyMarkup: got %#v, want nil", sent[1].ReplyMarkup)
		}
	})
}
