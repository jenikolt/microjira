// updates.go is the one update handler of the Bot (P-16.1, A-11): the linking
// command, the single answer to a stranger, a press on the two Reminder buttons
// (026) and the Bot leaving a group and the my_chat_member that blocks or
// unblocks the Linked chat.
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

// handleMessage answers the linking command in a private chat and ignores every
// other message (P-16.1).
func (s *Service) handleMessage(ctx context.Context, message *models.Message) {
	if message.Chat.Type != models.ChatTypePrivate || message.From == nil {
		return
	}

	fields := strings.Fields(message.Text)
	if len(fields) == 0 || !isStartCommand(fields[0]) {
		return
	}

	if len(fields) > 1 {
		s.startWithCode(ctx, message, fields[1])

		return
	}

	s.startWithoutCode(ctx, message)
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
