package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	"microjira/internal/clock"
)

// noWaitSleep advances the fake clock instead of waiting, so the tests never
// spend 1.1 real seconds (A-15).
func noWaitSleep(clk *clock.Fake) func(ctx context.Context, d time.Duration) error {
	return func(ctx context.Context, d time.Duration) error {
		clk.Advance(d)

		return ctx.Err()
	}
}

// newReadyService is a configured service whose getMe has already answered, with
// an instant sleep: the linking path of P-16.1 needs the Bot username.
func newReadyService(t *testing.T) *testService {
	t.Helper()

	fixture := newTestService(t, true)
	fixture.svc.SetSleep(noWaitSleep(fixture.clock))

	if err := fixture.svc.refreshMe(context.Background()); err != nil {
		t.Fatalf("refreshMe: %v", err)
	}

	return fixture
}

// startCode creates a pending code and returns it.
func startCode(t *testing.T, fixture *testService) string {
	t.Helper()

	link, err := fixture.svc.StartLink(context.Background())
	if err != nil {
		t.Fatalf("StartLink: %v", err)
	}

	prefix := "https://t.me/" + testBotUsername + "?start="
	if len(link.DeepLink) <= len(prefix) {
		t.Fatalf("deepLink: got %q, want the prefix %q", link.DeepLink, prefix)
	}

	return link.DeepLink[len(prefix):]
}

// startMessage builds one `/start` message of a private chat.
func startMessage(chatID, userID int64, username, firstName, text string) *models.Update {
	return &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: chatID, Type: models.ChatTypePrivate},
		From: &models.User{ID: userID, Username: username, FirstName: firstName},
		Text: text,
	}}
}

// groupMessage builds one message in a group.
func groupMessage(chatID, userID int64, text string) *models.Update {
	update := startMessage(chatID, userID, "owner", "Owner", text)
	update.Message.Chat.Type = models.ChatTypeGroup

	return update
}

// deliver hands one update to the Bot.
func deliver(fixture *testService, update *models.Update) {
	fixture.svc.HandleUpdate(context.Background(), nil, update)
}

// lastReply returns the text of the last message the Bot sent.
func lastReply(t *testing.T, fixture *testService) string {
	t.Helper()

	sent := fixture.api.SentMessages()
	if len(sent) == 0 {
		t.Fatal("the bot sent nothing")

		return ""
	}

	return sent[len(sent)-1].Text
}

// TestStartLinking proves AC-3.
func TestStartLinking(t *testing.T) {
	t.Run("a valid code links the chat", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))

		row := fixture.row(t)
		if row.State != string(StateLinked) {
			t.Fatalf("state: got %q, want %q", row.State, StateLinked)
		}

		if row.ChatID.Int64 != 777 || !row.ChatID.Valid {
			t.Fatalf("chatId: got %v, want 777", row.ChatID)
		}

		if !row.DisplayName.Valid || row.DisplayName.String != "@owner" {
			t.Fatalf("displayName: got %v, want @owner", row.DisplayName)
		}

		if !row.LinkedAt.Valid || row.LinkedAt.Int64 != testNow.UnixMilli() {
			t.Fatalf("linkedAt: got %v, want %d", row.LinkedAt, testNow.UnixMilli())
		}

		if row.PendingCodeHash != nil || row.PendingExpiresAt.Valid {
			t.Fatalf("pending columns: got %x / %v, want NULL", row.PendingCodeHash, row.PendingExpiresAt)
		}

		if got := fixture.status(t).State; got != StateLinked {
			t.Fatalf("status: got %q, want %q", got, StateLinked)
		}

		sent := fixture.api.SentMessages()
		if len(sent) != 1 {
			t.Fatalf("replies: got %d, want 1", len(sent))
		}

		if sent[0].Text != TextLinked {
			t.Fatalf("reply: got %q, want %q", sent[0].Text, TextLinked)
		}

		if chatID, ok := sent[0].ChatID.(int64); !ok || chatID != 777 {
			t.Fatalf("reply chat: got %v, want the sender 777", sent[0].ChatID)
		}
	})

	t.Run("the same code again", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))
		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))

		if got := lastReply(t, fixture); got != TextLinkExpired {
			t.Fatalf("reply: got %q, want %q", got, TextLinkExpired)
		}

		if row := fixture.row(t); row.ChatID.Int64 != 777 {
			t.Fatalf("chatId: got %v, want the first chat 777", row.ChatID)
		}
	})

	t.Run("a code after fifteen minutes", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		fixture.clock.Advance(LinkValidity + time.Minute)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))

		if got := lastReply(t, fixture); got != TextLinkExpired {
			t.Fatalf("reply: got %q, want %q", got, TextLinkExpired)
		}

		if row := fixture.row(t); row.State != string(StatePending) || row.ChatID.Valid {
			t.Fatalf("row: got state %q and chat %v, want pending and no chat", row.State, row.ChatID)
		}
	})

	t.Run("a wrong code", func(t *testing.T) {
		fixture := newReadyService(t)
		startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start nope"))

		if got := lastReply(t, fixture); got != TextLinkExpired {
			t.Fatalf("reply: got %q, want %q", got, TextLinkExpired)
		}
	})

	t.Run("a new link replaces the old one", func(t *testing.T) {
		fixture := newReadyService(t)
		first := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+first))

		second := startCode(t, fixture)
		deliver(fixture, startMessage(888, 8, "other", "Друг", "/start "+second))

		row := fixture.row(t)
		if row.ChatID.Int64 != 888 {
			t.Fatalf("chatId: got %v, want the new chat 888", row.ChatID)
		}

		if row.DisplayName.String != "@other" {
			t.Fatalf("displayName: got %q, want @other", row.DisplayName.String)
		}

		if row.UserID.Int64 != 8 {
			t.Fatalf("userId: got %v, want 8", row.UserID)
		}
	})

	t.Run("the display name falls back to the first name", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "", "Друг", "/start "+code))

		if got := fixture.row(t).DisplayName.String; got != "Друг" {
			t.Fatalf("displayName: got %q, want the first name", got)
		}
	})

	t.Run("the bot username is accepted", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start@"+testBotUsername+" "+code))

		if got := fixture.row(t).State; got != string(StateLinked) {
			t.Fatalf("state: got %q, want %q", got, StateLinked)
		}
	})
}

// TestStrangersAndGroups proves AC-4.
func TestStrangersAndGroups(t *testing.T) {
	t.Run("a stranger gets one answer", func(t *testing.T) {
		fixture := newReadyService(t)

		deliver(fixture, startMessage(999, 9, "stranger", "Stranger", "/start"))

		if got := lastReply(t, fixture); got != TextNoAccess {
			t.Fatalf("reply: got %q, want %q", got, TextNoAccess)
		}

		deliver(fixture, startMessage(999, 9, "stranger", "Stranger", "/start"))

		if sent := fixture.api.SentMessages(); len(sent) != 1 {
			t.Fatalf("replies: got %d, want the one answer", len(sent))
		}

		// Another chat gets its own answer.
		deliver(fixture, startMessage(1000, 10, "other", "Other", "/start"))

		if sent := fixture.api.SentMessages(); len(sent) != 2 {
			t.Fatalf("replies: got %d, want 2", len(sent))
		}
	})

	t.Run("the linked chat gets nothing", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))

		before := len(fixture.api.SentMessages())

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start"))

		if sent := fixture.api.SentMessages(); len(sent) != before {
			t.Fatalf("replies: got %d, want %d", len(sent), before)
		}
	})

	t.Run("a group message does nothing", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, groupMessage(-1001234, 7, "/start "+code))
		deliver(fixture, groupMessage(-1001234, 7, "/start"))
		deliver(fixture, groupMessage(-1001234, 7, "текст"))

		if sent := fixture.api.SentMessages(); len(sent) != 0 {
			t.Fatalf("replies: got %d, want none", len(sent))
		}

		row := fixture.row(t)
		if row.State != string(StatePending) || row.ChatID.Valid {
			t.Fatalf("row: got state %q and chat %v, want the untouched pending row", row.State, row.ChatID)
		}
	})

	t.Run("other messages are ignored", func(t *testing.T) {
		fixture := newReadyService(t)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "привет"))
		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/help"))
		deliver(fixture, &models.Update{})

		if sent := fixture.api.SentMessages(); len(sent) != 0 {
			t.Fatalf("replies: got %d, want none", len(sent))
		}
	})
}

// memberUpdate builds one my_chat_member update.
func memberUpdate(chatID int64, chatType models.ChatType, status models.ChatMemberType) *models.Update {
	return &models.Update{MyChatMember: &models.ChatMemberUpdated{
		Chat:          models.Chat{ID: chatID, Type: chatType},
		NewChatMember: models.ChatMember{Type: status},
	}}
}

// TestMyChatMember proves AC-5.
func TestMyChatMember(t *testing.T) {
	t.Run("kicked and member of the linked chat", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))

		deliver(fixture, memberUpdate(777, models.ChatTypePrivate, models.ChatMemberTypeBanned))

		if got := fixture.status(t).State; got != StateBlocked {
			t.Fatalf("state after kicked: got %q, want %q", got, StateBlocked)
		}

		deliver(fixture, memberUpdate(777, models.ChatTypePrivate, models.ChatMemberTypeMember))

		if got := fixture.status(t).State; got != StateLinked {
			t.Fatalf("state after member: got %q, want %q", got, StateLinked)
		}
	})

	t.Run("another private chat", func(t *testing.T) {
		fixture := newReadyService(t)
		code := startCode(t, fixture)

		deliver(fixture, startMessage(777, 7, "owner", "Owner", "/start "+code))
		deliver(fixture, memberUpdate(999, models.ChatTypePrivate, models.ChatMemberTypeBanned))

		if got := fixture.status(t).State; got != StateLinked {
			t.Fatalf("state: got %q, want %q", got, StateLinked)
		}
	})

	t.Run("a group the bot was added to", func(t *testing.T) {
		fixture := newReadyService(t)

		deliver(fixture, memberUpdate(-1001234, models.ChatTypeGroup, models.ChatMemberTypeMember))
		deliver(fixture, memberUpdate(-1005678, models.ChatTypeSupergroup, models.ChatMemberTypeAdministrator))
		deliver(fixture, memberUpdate(-1009999, models.ChatTypeSupergroup, models.ChatMemberTypeLeft))

		left := fixture.api.LeftChats()
		if len(left) != 2 {
			t.Fatalf("LeaveChat calls: got %d, want 2", len(left))
		}

		if id, ok := left[0].ChatID.(int64); !ok || id != -1001234 {
			t.Fatalf("first LeaveChat: got %v, want -1001234", left[0].ChatID)
		}

		if id, ok := left[1].ChatID.(int64); !ok || id != -1005678 {
			t.Fatalf("second LeaveChat: got %v, want -1005678", left[1].ChatID)
		}
	})

	t.Run("a private chat with no link", func(t *testing.T) {
		fixture := newReadyService(t)

		deliver(fixture, memberUpdate(777, models.ChatTypePrivate, models.ChatMemberTypeBanned))

		if got := fixture.status(t).State; got != StateNone {
			t.Fatalf("state: got %q, want %q", got, StateNone)
		}
	})
}

// fakeQuiet is the Quiet hours rule the routing tests drive (P-16.2).
type fakeQuiet struct {
	quiet bool
	err   error
	calls int
}

// QuietNow answers the scripted value.
func (f *fakeQuiet) QuietNow(_ context.Context) (bool, error) {
	f.calls++

	return f.quiet, f.err
}

// textMessage builds one text message of a private chat with a message id.
func textMessage(chatID, userID int64, messageID int, text string) *models.Update {
	update := startMessage(chatID, userID, "owner", "Owner", text)
	update.Message.ID = messageID

	return update
}

// newCaptureService is the Bot of the routing tests: the Linked chat 555 and
// the user 777, the public URL of the AC block, a fake Task logic that answers
// a created Task and a fake Quiet hours rule.
func newCaptureService(t *testing.T) (*testService, *fakeActions, *fakeQuiet) {
	t.Helper()

	fixture, actions := newCallbackService(t)
	actions.capture = CaptureOutcome{
		Kind: CaptureCreated, TaskID: 9, Title: "Позвонить маме", ProjectName: "Дом", ColumnName: "Сделать",
	}

	quiet := &fakeQuiet{}
	fixture.svc.SetQuietSource(quiet)

	if _, err := fixture.db.ExecContext(context.Background(),
		"UPDATE settings SET public_url = 'http://192.168.1.10:8080' WHERE id = 1"); err != nil {
		t.Fatalf("set the public url: %v", err)
	}

	return fixture, actions, quiet
}

// TestCaptureRouting proves the routing of AC-2 and AC-3 (P-26.1, P-16.1,
// P-16.2): a text of the Linked chat and its user reaches CaptureFromBot and
// gets its reply, silent inside the Quiet hours and sent while «Уведомления» is
// off; every other message, every command but /start and a redelivery get
// nothing.
func TestCaptureRouting(t *testing.T) {
	t.Run("a text of the linked chat is captured and answered", func(t *testing.T) {
		fixture, _, _ := newCaptureService(t)

		if _, err := fixture.db.ExecContext(context.Background(),
			"UPDATE settings SET notifications_enabled = 0 WHERE id = 1"); err != nil {
			t.Fatalf("turn notifications off: %v", err)
		}

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме #дом"))

		wantCalls(t, fixture, `CaptureFromBot(100, "Позвонить маме #дом")`, "SendMessage")

		sent := fixture.api.SentMessages()[0]

		if want := "✅ Создана: <b>Позвонить маме</b>\nДом · Сделать"; sent.Text != want {
			t.Errorf("reply: got %q, want %q", sent.Text, want)
		}

		if chatID, ok := sent.ChatID.(int64); !ok || chatID != callbackChat {
			t.Errorf("reply chat: got %v, want %d", sent.ChatID, callbackChat)
		}

		if sent.DisableNotification {
			t.Error("DisableNotification: got true outside the quiet hours, want false")
		}

		if got, want := keyboardJSON(t, sent.ReplyMarkup),
			`{"inline_keyboard":[[{"text":"Открыть","url":"http://192.168.1.10:8080/tasks/9"},`+
				`{"text":"В план на сегодня","callback_data":"v1:plantoday:9"}]]}`; got != want {
			t.Errorf("keyboard: got %s, want %s", got, want)
		}
	})

	t.Run("inside the quiet hours the reply is silent", func(t *testing.T) {
		fixture, _, quiet := newCaptureService(t)
		quiet.quiet = true

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме"))

		sent := fixture.api.SentMessages()
		if len(sent) != 1 || !sent[0].DisableNotification {
			t.Fatalf("replies: got %d, want 1 with DisableNotification true", len(sent))
		}
	})

	t.Run("a failed quiet check sends with sound", func(t *testing.T) {
		fixture, _, quiet := newCaptureService(t)
		quiet.quiet, quiet.err = true, errors.New("settings unreadable")

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме"))

		sent := fixture.api.SentMessages()
		if len(sent) != 1 || sent[0].DisableNotification {
			t.Fatalf("replies: got %d, want 1 with DisableNotification false", len(sent))
		}
	})

	t.Run("no project", func(t *testing.T) {
		fixture, actions, _ := newCaptureService(t)
		actions.capture = CaptureOutcome{Kind: CaptureNoProject}

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме"))

		if got := lastReply(t, fixture); got != TextNoProject {
			t.Errorf("reply: got %q, want %q", got, TextNoProject)
		}

		if sent := fixture.api.SentMessages()[0]; sent.ReplyMarkup != nil {
			t.Errorf("keyboard: got %+v, want none", sent.ReplyMarkup)
		}
	})

	t.Run("a repeated message gets no reply", func(t *testing.T) {
		fixture, actions, _ := newCaptureService(t)
		actions.capture = CaptureOutcome{Kind: CaptureRepeated}

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме"))

		wantCalls(t, fixture, `CaptureFromBot(100, "Позвонить маме")`)
	})

	t.Run("a failed capture gets no reply", func(t *testing.T) {
		fixture, actions, _ := newCaptureService(t)
		actions.err = errors.New("database is locked")

		deliver(fixture, textMessage(callbackChat, callbackUser, 100, "Позвонить маме"))

		wantCalls(t, fixture, `CaptureFromBot(100, "Позвонить маме")`)
	})

	t.Run("everything else is ignored", func(t *testing.T) {
		fixture, _, _ := newCaptureService(t)

		// The user in another chat, another user in the Linked chat (P-16.1).
		deliver(fixture, textMessage(556, callbackUser, 100, "Позвонить маме"))
		deliver(fixture, textMessage(callbackChat, 778, 101, "Позвонить маме"))
		// Commands other than /start and /today (P-26.1).
		deliver(fixture, textMessage(callbackChat, callbackUser, 102, "/help"))
		deliver(fixture, textMessage(callbackChat, callbackUser, 103, "/help@"+testBotUsername+" me"))
		deliver(fixture, textMessage(callbackChat, callbackUser, 104, "/startx"))
		// A text without a character, and a photo with a caption (P-1).
		deliver(fixture, textMessage(callbackChat, callbackUser, 105, " \n\t "))

		photo := textMessage(callbackChat, callbackUser, 106, "")
		photo.Message.Caption = "Позвонить маме"
		photo.Message.Photo = []models.PhotoSize{{FileID: "photo-1"}}
		deliver(fixture, photo)

		// A group of the user (P-16.1).
		deliver(fixture, groupMessage(callbackChat, callbackUser, "Позвонить маме"))

		wantCalls(t, fixture)
	})
}

// keyboardJSON is the inline keyboard of one sent message as Telegram reads
// it.
func keyboardJSON(t *testing.T, markup models.ReplyMarkup) string {
	t.Helper()

	raw, err := json.Marshal(markup)
	if err != nil {
		t.Fatalf("marshal the keyboard: %v", err)
	}

	return string(raw)
}

// fakeToday is the `/today` source the routing tests drive (P-26.2).
type fakeToday struct {
	plan, dueToday []ReminderItem
	err            error
	calls          int
}

// TodayLists answers the scripted lists for the seed.md reference date.
func (f *fakeToday) TodayLists(_ context.Context) ([]ReminderItem, []ReminderItem, string, error) {
	f.calls++

	return f.plan, f.dueToday, "2026-10-14", f.err
}

// seededToday are the lists of seed.md "Digest and /today" at the reference
// now (056 AC-4).
func seededToday() *fakeToday {
	return &fakeToday{
		plan: []ReminderItem{
			{TaskID: 15, Title: "Подготовить отчёт за квартал", ProjectName: "Работа"},
			{TaskID: 5, Title: "Починить кран на кухне", ProjectName: "Дом"},
			{TaskID: 16, Title: "Выбрать плитку для ванной", ProjectName: "Ремонт"},
		},
		dueToday: []ReminderItem{
			{TaskID: 5, Title: "Починить кран на кухне", ProjectName: "Дом", DeadlineDate: "2026-10-14", DeadlineTime: "18:00"},
			{TaskID: 10, Title: "Созвон с подрядчиком", ProjectName: "Работа", DeadlineDate: "2026-10-14"},
		},
	}
}

// newTodayService is the Bot of the `/today` tests: the Linked chat 555 and
// the user 777, a fake `/today` source and a fake Quiet hours rule.
func newTodayService(t *testing.T, source *fakeToday) (*testService, *fakeQuiet) {
	t.Helper()

	fixture, _, quiet := newCaptureService(t)
	fixture.svc.SetTodaySource(source)

	return fixture, quiet
}

// TestTodayCommand proves the `/today` reply of AC-4 (P-26.2, P-26, P-16.2):
// the two sections, the empty answer, the cut at 15 lines, the bot username
// form, the Linked chat only and the Quiet hours.
func TestTodayCommand(t *testing.T) {
	wantSeeded := "<b>План на сегодня</b>\n" +
		"• Подготовить отчёт за квартал\n" +
		"• Починить кран на кухне\n" +
		"• Выбрать плитку для ванной\n" +
		"\n" +
		"<b>Сегодня срок</b>\n" +
		"• Починить кран на кухне · Дом · 18:00\n" +
		"• Созвон с подрядчиком · Работа"

	for _, command := range []string{"/today", "/today@" + testBotUsername} {
		t.Run(command, func(t *testing.T) {
			source := seededToday()
			fixture, _ := newTodayService(t, source)

			if _, err := fixture.db.ExecContext(context.Background(),
				"UPDATE settings SET notifications_enabled = 0 WHERE id = 1"); err != nil {
				t.Fatalf("turn notifications off: %v", err)
			}

			deliver(fixture, textMessage(callbackChat, callbackUser, 200, command))

			sent := fixture.api.SentMessages()
			if len(sent) != 1 {
				t.Fatalf("replies: got %d, want 1", len(sent))
			}

			if sent[0].Text != wantSeeded {
				t.Errorf("reply: got %q, want %q", sent[0].Text, wantSeeded)
			}

			if chatID, ok := sent[0].ChatID.(int64); !ok || chatID != callbackChat {
				t.Errorf("reply chat: got %v, want %d", sent[0].ChatID, callbackChat)
			}

			if sent[0].ReplyMarkup != nil {
				t.Errorf("keyboard: got %+v, want none", sent[0].ReplyMarkup)
			}

			if sent[0].DisableNotification {
				t.Error("DisableNotification: got true outside the quiet hours, want false")
			}

			// /today is a command: it never reaches the quick capture.
			for _, call := range fixture.api.Calls {
				if strings.HasPrefix(call, "CaptureFromBot") {
					t.Errorf("calls: got %v, want no capture", fixture.api.Calls)
				}
			}
		})
	}

	t.Run("both lists empty", func(t *testing.T) {
		fixture, _ := newTodayService(t, &fakeToday{})

		deliver(fixture, textMessage(callbackChat, callbackUser, 200, "/today"))

		if got := lastReply(t, fixture); got != TextNothingToday {
			t.Errorf("reply: got %q, want %q", got, TextNothingToday)
		}
	})

	t.Run("16 plan items show 15 and the rest", func(t *testing.T) {
		source := &fakeToday{}
		for index := range 16 {
			source.plan = append(source.plan, ReminderItem{TaskID: int64(index + 1), Title: fmt.Sprintf("Задача %d", index+1)})
		}

		fixture, _ := newTodayService(t, source)

		deliver(fixture, textMessage(callbackChat, callbackUser, 200, "/today"))

		lines := strings.Split(lastReply(t, fixture), "\n")
		if len(lines) != 17 || lines[0] != "<b>План на сегодня</b>" || lines[15] != "• Задача 15" ||
			lines[16] != fmt.Sprintf(TextMore, 1) {
			t.Errorf("reply lines: got %q, want the title, 15 Tasks and «и ещё 1»", lines)
		}
	})

	t.Run("a reply longer than Telegram allows is cut", func(t *testing.T) {
		source := &fakeToday{}
		for index := range 15 {
			title := fmt.Sprintf("%02d %s", index, strings.Repeat("я", 200))
			source.plan = append(source.plan, ReminderItem{TaskID: int64(index + 1), Title: title})
			source.dueToday = append(source.dueToday, ReminderItem{
				TaskID: int64(index + 100), Title: title, ProjectName: "Дом", DeadlineDate: "2026-10-14",
			})
		}

		fixture, _ := newTodayService(t, source)

		deliver(fixture, textMessage(callbackChat, callbackUser, 200, "/today"))

		text := lastReply(t, fixture)
		if utf16Len(text) > maxMessageLength || !strings.Contains(text, "и ещё") {
			t.Errorf("reply: got %d UTF-16 units, want at most %d and a cut section", utf16Len(text), maxMessageLength)
		}
	})

	t.Run("inside the quiet hours the reply is silent", func(t *testing.T) {
		fixture, quiet := newTodayService(t, seededToday())
		quiet.quiet = true

		deliver(fixture, textMessage(callbackChat, callbackUser, 200, "/today"))

		sent := fixture.api.SentMessages()
		if len(sent) != 1 || !sent[0].DisableNotification {
			t.Fatalf("replies: got %d, want 1 with DisableNotification true", len(sent))
		}
	})

	t.Run("only the linked chat gets an answer", func(t *testing.T) {
		source := seededToday()
		fixture, _ := newTodayService(t, source)

		deliver(fixture, textMessage(556, callbackUser, 200, "/today"))
		deliver(fixture, textMessage(callbackChat, 778, 201, "/today"))
		deliver(fixture, groupMessage(callbackChat, callbackUser, "/today"))
		deliver(fixture, textMessage(callbackChat, callbackUser, 202, "/todayx"))

		if sent := fixture.api.SentMessages(); len(sent) != 0 || source.calls != 0 {
			t.Errorf("replies: got %d and %d reads, want none", len(sent), source.calls)
		}
	})

	t.Run("a failed read gets no reply", func(t *testing.T) {
		source := seededToday()
		source.err = errors.New("database is locked")
		fixture, _ := newTodayService(t, source)

		deliver(fixture, textMessage(callbackChat, callbackUser, 200, "/today"))

		if sent := fixture.api.SentMessages(); len(sent) != 0 {
			t.Errorf("replies: got %d, want none", len(sent))
		}
	})
}
