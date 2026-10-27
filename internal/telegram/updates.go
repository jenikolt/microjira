// updates.go is the one update handler of the Bot (P-16.1, A-11): the linking
// command, the single answer to a stranger, the quick capture of the Linked chat
// (P-26.1), a press on the Reminder buttons (026) and the Bot leaving a group
// and the my_chat_member that blocks or unblocks the Linked chat.
package telegram

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"microjira/internal/db/store"
)

// startCommand is the linking command of P-16.1, with or without the bot
// username Telegram appends in a group.
const startCommand = "/start"

// todayCommand is the day list command of P-26.2, with or without the bot
// username.
const todayCommand = "/today"

// HandleUpdate handles one update of the Bot (P-16.1, A-11). The *bot.Bot
// argument of the library is ignored: every call goes through the API of the
// service, which a test replaces.
func (s *Service) HandleUpdate(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update == nil {
		return
	}

	switch {
	case update.Message != nil:
		s.handleMessage(ctx, update.Message)
	case update.CallbackQuery != nil:
		s.handleCallback(ctx, update.CallbackQuery)
	case update.MyChatMember != nil:
		s.handleMyChatMember(ctx, update.MyChatMember)
	}
}

// handleMessage routes one message of a private chat (P-16.1, P-26.1, A-11): a
// text whose first word starts with `/` is a command, and only `/start` and
// `/today` have an answer; any other text from the Linked chat and its user is a quick capture.
// Every other message is ignored, and so is a message without text (a photo, a
// caption: P-1).
func (s *Service) handleMessage(ctx context.Context, message *models.Message) {
	if message.Chat.Type != models.ChatTypePrivate || message.From == nil {
		return
	}

	fields := strings.Fields(message.Text)
	if len(fields) == 0 {
		return
	}

	if strings.HasPrefix(fields[0], "/") {
		s.handleCommand(ctx, message, fields)

		return
	}

	if s.fromLinkedChat(ctx, message) {
		s.capture(ctx, message)
	}
}

// handleCommand answers the commands of the Bot (P-26.1): `/start` keeps the
// linking flow of P-16.1, `/today` answers the Linked chat (P-26.2), and any
// other command gets no answer.
func (s *Service) handleCommand(ctx context.Context, message *models.Message, fields []string) {
	if isTodayCommand(fields[0]) {
		if s.fromLinkedChat(ctx, message) {
			s.replyToday(ctx)
		}

		return
	}

	if !isStartCommand(fields[0]) {
		return
	}

	if len(fields) > 1 {
		s.startWithCode(ctx, message, fields[1])

		return
	}

	s.startWithoutCode(ctx, message)
}

// isTodayCommand reports whether the first word is `/today` or `/today@<bot>`
// (A-11).
func isTodayCommand(word string) bool {
	return word == todayCommand || strings.HasPrefix(word, todayCommand+"@")
}

// replyToday answers `/today` with the two lists of TodaySource (P-26.2), sent
// like the capture reply: no «Уведомления» check, silent inside the Quiet
// hours.
func (s *Service) replyToday(ctx context.Context) {
	source := s.todaySource()
	if source == nil {
		s.logger.ErrorContext(ctx, "telegram: the /today lists are not wired")

		return
	}

	plan, dueToday, today, err := source.TodayLists(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "telegram: read the /today lists", "err", err)

		return
	}

	s.answer(ctx, RenderToday(plan, dueToday, today))
}

// fromLinkedChat reports whether a message comes from the Linked chat and its
// user (P-26.1): both ids must match the link row.
func (s *Service) fromLinkedChat(ctx context.Context, message *models.Message) bool {
	chatID, userID, ok, err := s.LinkedChat(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: read the linked chat", "err", err)

		return false
	}

	return ok && chatID == message.Chat.ID && userID == message.From.ID
}

// capture creates the Task of one message through TaskActions and answers it
// (P-26.1): RenderCaptured for a new Task, TextNoProject without a Project and
// nothing for a redelivered message. The reply ignores «Уведомления» (P-26) and
// is silent inside the Quiet hours (P-16.2).
func (s *Service) capture(ctx context.Context, message *models.Message) {
	actions := s.taskActions()
	if actions == nil {
		s.logger.ErrorContext(ctx, "telegram: the bot task actions are not wired", "messageId", message.ID)

		return
	}

	outcome, err := actions.CaptureFromBot(ctx, int64(message.ID), message.Text)
	if err != nil {
		s.logger.ErrorContext(ctx, "telegram: capture the message", "messageId", message.ID, "err", err)

		return
	}

	var out OutMessage

	switch outcome.Kind {
	case CaptureCreated:
		out = RenderCaptured(outcome, s.publicURL(ctx))
	case CaptureNoProject:
		out = OutMessage{Text: TextNoProject}
	default:
		return
	}

	s.answer(ctx, out)
}

// answer sends one reply of phase T to the Linked chat (P-26): no «Уведомления»
// check, silent inside the Quiet hours (P-16.2), and through Send, so the 1.1 s
// spacing, the URL fallback and the 403 rule of P-16.5 apply.
func (s *Service) answer(ctx context.Context, out OutMessage) {
	out.Silent = s.quietNow(ctx)

	if _, err := s.Send(ctx, out); err != nil {
		s.logger.WarnContext(ctx, "telegram: send the reply", "err", err)
	}
}

// publicURL reads the public URL of the settings row (A-11); "" means none, and
// so does a failed read, which is logged.
func (s *Service) publicURL(ctx context.Context) string {
	settings, err := s.q.GetSettings(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: read the public url", "err", err)

		return ""
	}

	return settings.PublicUrl.String
}

// isStartCommand reports whether the first word is `/start` or `/start@<bot>`
// (A-11).
func isStartCommand(word string) bool {
	return word == startCommand || strings.HasPrefix(word, startCommand+"@")
}

// startWithCode links the sender's chat when the code matches a pending one that
// has not expired, and answers the one of the two texts of P-16.1.
func (s *Service) startWithCode(ctx context.Context, message *models.Message, code string) {
	if err := s.ensure(ctx); err != nil {
		s.logger.WarnContext(ctx, "telegram: ensure the telegram link row", "err", err)

		return
	}

	hash := sha256.Sum256([]byte(code))
	now := s.clock.Now()

	displayName := message.From.FirstName
	if message.From.Username != "" {
		displayName = "@" + message.From.Username
	}

	rows, err := s.q.LinkTelegramChat(ctx, store.LinkTelegramChatParams{
		ChatID:      sql.NullInt64{Int64: message.Chat.ID, Valid: true},
		UserID:      sql.NullInt64{Int64: message.From.ID, Valid: true},
		DisplayName: sql.NullString{String: displayName, Valid: true},
		LinkedAt:    sql.NullInt64{Int64: now.UnixMilli(), Valid: true},
		UpdatedAt:   now.UnixMilli(),
		CodeHash:    hash[:],
		Now:         sql.NullInt64{Int64: now.UnixMilli(), Valid: true},
	})
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: link the chat", "err", err)

		return
	}

	if rows == 1 {
		s.reply(ctx, message.Chat.ID, TextLinked)

		return
	}

	s.reply(ctx, message.Chat.ID, TextLinkExpired)
}

// startWithoutCode answers a stranger's `/start` once per chat id per process,
// and stays silent for the Linked chat (P-16.1).
func (s *Service) startWithoutCode(ctx context.Context, message *models.Message) {
	chatID, _, ok, err := s.LinkedChat(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: read the linked chat", "err", err)

		return
	}

	if ok && chatID == message.Chat.ID {
		return
	}

	s.mu.Lock()
	seen := s.noAccess[message.Chat.ID]
	s.noAccess[message.Chat.ID] = true
	s.mu.Unlock()

	if seen {
		return
	}

	s.reply(ctx, message.Chat.ID, TextNoAccess)
}

// handleMyChatMember reacts to the Bot's own membership (P-16.1, A-11): it
// leaves a group it was added to, and it records a blocked or unblocked Linked
// chat.
func (s *Service) handleMyChatMember(ctx context.Context, update *models.ChatMemberUpdated) {
	if err := s.ensure(ctx); err != nil {
		s.logger.WarnContext(ctx, "telegram: ensure the telegram link row", "err", err)

		return
	}

	switch update.Chat.Type {
	case models.ChatTypeGroup, models.ChatTypeSupergroup:
		s.leaveGroup(ctx, update)
	case models.ChatTypePrivate:
		s.setBlockedState(ctx, update)
	}
}

// leaveGroup takes the Bot out of a group or supergroup it joined.
func (s *Service) leaveGroup(ctx context.Context, update *models.ChatMemberUpdated) {
	status := update.NewChatMember.Type
	if status != models.ChatMemberTypeMember && status != models.ChatMemberTypeAdministrator {
		return
	}

	api := s.currentAPI()
	if api == nil {
		return
	}

	if _, err := api.LeaveChat(ctx, &bot.LeaveChatParams{ChatID: update.Chat.ID}); err != nil {
		s.logger.WarnContext(ctx, "telegram: leave the group", "err", err)
	}
}

// setBlockedState records `kicked` and `member` of the Linked chat (A-11). Any
// other chat is not interesting.
func (s *Service) setBlockedState(ctx context.Context, update *models.ChatMemberUpdated) {
	chatID, _, ok, err := s.LinkedChat(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: read the linked chat", "err", err)

		return
	}

	if !ok || chatID != update.Chat.ID {
		return
	}

	now := s.clock.Now().UnixMilli()

	switch update.NewChatMember.Type {
	case models.ChatMemberTypeBanned:
		_, err := s.q.SetTelegramBlocked(ctx, store.SetTelegramBlockedParams{
			UpdatedAt: now,
			ChatID:    sql.NullInt64{Int64: chatID, Valid: true},
		})
		if err != nil {
			s.logger.WarnContext(ctx, "telegram: mark the bot blocked", "err", err)
		}
	case models.ChatMemberTypeMember:
		_, err := s.q.SetTelegramUnblocked(ctx, store.SetTelegramUnblockedParams{
			UpdatedAt: now,
			ChatID:    sql.NullInt64{Int64: chatID, Valid: true},
		})
		if err != nil {
			s.logger.WarnContext(ctx, "telegram: mark the linked chat", "err", err)
		}
	}
}

// reply answers the sender of a message, not the Linked chat (A-11): HTML,
// previews off and inside the 1.1 s spacing of P-16.5. A failed reply is a log
// line, never an answer to the API of the Instance.
func (s *Service) reply(ctx context.Context, chatID int64, text string) {
	params := sendParams(chatID, text, false, nil)

	err := s.withSpacing(ctx, func(ctx context.Context) error {
		_, err := s.sendMessage(ctx, params)

		return err
	})
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: reply", "err", err)
	}
}
