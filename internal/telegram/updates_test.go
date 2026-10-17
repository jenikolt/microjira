package telegram

import (
	"context"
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
