// send.go is the one way the Instance sends a Telegram message (A-11): the
// 1.1 s spacing of P-16.5, the URL-button fallback, and the 403 that marks the
// Bot blocked. 025 sends Reminders and the Digest through Send.
package telegram

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"microjira/internal/db/store"
)

// withSpacing serializes outgoing messages and keeps them 1.1 s apart (P-16.5).
// It holds sendMu — never the state mutex — across the wait and the call, so
// Status stays responsive while a message waits. The last send time moves after
// every call, whatever it returned, and the wait happens before it.
func (s *Service) withSpacing(ctx context.Context, send func(context.Context) error) error {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	if wait := SendInterval - s.clock.Now().Sub(s.lastSend); wait > 0 {
		if err := s.sleepNow(ctx, wait); err != nil {
			return err
		}
	}

	err := send(ctx)

	s.lastSend = s.clock.Now()

	return err
}

// sleepNow waits d through the injected sleep (A-9, A-15).
func (s *Service) sleepNow(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	sleep := s.sleep
	s.mu.Unlock()

	if sleep == nil {
		return defaultSleep(ctx, d)
	}

	return sleep(ctx, d)
}

// Send posts one message to the Linked chat (A-11) and reports what Telegram
// accepted. It returns ErrNotLinked when no chat is linked. A 400 on a message
// that carried URL buttons is the rejected-public-URL case of P-16.5: the
// message goes out once more with the links as text. A 403 marks the Bot
// blocked and is returned to the caller.
func (s *Service) Send(ctx context.Context, out OutMessage) (SendResult, error) {
	chatID, _, ok, err := s.LinkedChat(ctx)
	if err != nil {
		return SendResult{}, err
	}

	if !ok {
		return SendResult{}, ErrNotLinked
	}

	params := sendParams(chatID, out.Text, out.Silent, keyboard(out.CallbackButtons, out.URLButtons))

	var sent *models.Message

	err = s.withSpacing(ctx, func(ctx context.Context) error {
		message, err := s.sendMessage(ctx, params)
		sent = message

		return err
	})
	if err == nil {
		return SendResult{MessageID: int64(sent.ID), URLButtonAccepted: true}, nil
	}

	if errors.Is(err, bot.ErrorForbidden) {
		return SendResult{}, s.markBlocked(ctx, chatID, err)
	}

	if errors.Is(err, bot.ErrorBadRequest) && len(out.URLButtons) > 0 {
		return s.sendWithTextLinks(ctx, chatID, out)
	}

	return SendResult{}, err
}

// SendTest sends the test message of «Отправить тест»: TextLinked, and one URL
// button to the Agenda when the public URL is set (P-16.1, P-16.2). Without a
// bot token it answers ErrNotConfigured before it touches the database.
func (s *Service) SendTest(ctx context.Context, publicURL string) (SendResult, error) {
	s.mu.Lock()
	configured := s.configured
	s.mu.Unlock()

	if !configured {
		return SendResult{}, ErrNotConfigured
	}

	out := OutMessage{Text: TextLinked}

	if publicURL != "" {
		out.URLButtons = []Button{{Text: ButtonOpenAgenda, Data: publicURL + "/"}}
	}

	return s.Send(ctx, out)
}

// sendWithTextLinks resends a message whose URL buttons Telegram rejected: the
// callback buttons stay, and every URL arrives as escaped text (P-16.5).
func (s *Service) sendWithTextLinks(ctx context.Context, chatID int64, out OutMessage) (SendResult, error) {
	text := out.Text
	for _, button := range out.URLButtons {
		text += "\n\n" + EscapeHTML(button.Data)
	}

	params := sendParams(chatID, text, out.Silent, keyboard(out.CallbackButtons, nil))

	var sent *models.Message

	err := s.withSpacing(ctx, func(ctx context.Context) error {
		message, err := s.sendMessage(ctx, params)
		sent = message

		return err
	})
	if err != nil {
		if errors.Is(err, bot.ErrorForbidden) {
			return SendResult{}, s.markBlocked(ctx, chatID, err)
		}

		return SendResult{}, err
	}

	return SendResult{MessageID: int64(sent.ID), URLButtonAccepted: false}, nil
}

// sendMessage makes one SendMessage call through the installed client.
func (s *Service) sendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error) {
	api := s.currentAPI()
	if api == nil {
		return nil, ErrUnavailable
	}

	return api.SendMessage(ctx, params)
}

// markBlocked records the blocked state of P-16.5 and returns the error of the
// call that discovered it. A missing row is logged: the answer stays the same.
func (s *Service) markBlocked(ctx context.Context, chatID int64, cause error) error {
	_, err := s.q.SetTelegramBlocked(ctx, store.SetTelegramBlockedParams{
		UpdatedAt: s.clock.Now().UnixMilli(),
		ChatID:    sql.NullInt64{Int64: chatID, Valid: true},
	})
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: mark the bot blocked", "err", err)
	}

	return cause
}

// sendParams builds the call of A-11: HTML, previews off, and the keyboard of
// the message.
func sendParams(chatID int64, text string, silent bool, replyMarkup models.ReplyMarkup) *bot.SendMessageParams {
	return &bot.SendMessageParams{
		ChatID:              chatID,
		Text:                text,
		ParseMode:           models.ParseModeHTML,
		LinkPreviewOptions:  &models.LinkPreviewOptions{IsDisabled: bot.True()},
		DisableNotification: silent,
		ReplyMarkup:         replyMarkup,
	}
}

// keyboard builds the one row of the inline keyboard (A-11): callback buttons
// first, then URL buttons. No button means no keyboard at all.
func keyboard(callbacks, urls []Button) models.ReplyMarkup {
	buttons := make([]models.InlineKeyboardButton, 0, len(callbacks)+len(urls))

	for _, button := range callbacks {
		buttons = append(buttons, models.InlineKeyboardButton{Text: button.Text, CallbackData: button.Data})
	}

	for _, button := range urls {
		buttons = append(buttons, models.InlineKeyboardButton{Text: button.Text, URL: button.Data})
	}

	if len(buttons) == 0 {
		return nil
	}

	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{buttons}}
}
