// telegram.go implements the four Telegram operations of P-16.1: the status the
// Settings page polls, the one-time link code, the unlink and the test message.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"microjira/internal/apigen"
	"microjira/internal/telegram"
)

// TelegramService is the part of internal/telegram the handlers need. The app
// passes the one *telegram.Service of the Instance; a test passes the same type
// over a fake Bot client (A-15).
type TelegramService interface {
	// Status computes the state of the Bot (P-16.1).
	Status(ctx context.Context) (telegram.Status, error)
	// StartLink creates a one-time code and its deep link (P-16.1).
	StartLink(ctx context.Context) (telegram.Link, error)
	// Unlink forgets the Linked chat and any pending code (P-16.1).
	Unlink(ctx context.Context) error
	// SendTest sends the test message to the Linked chat (P-16.1, P-16.5).
	SendTest(ctx context.Context, publicURL string) (telegram.SendResult, error)
}

var _ TelegramService = (*telegram.Service)(nil)

// GetTelegramStatus answers GET /api/v1/telegram with the state of the Bot
// (P-16.1, P-16.5).
func (s *Server) GetTelegramStatus(ctx context.Context, _ apigen.GetTelegramStatusRequestObject) (apigen.GetTelegramStatusResponseObject, error) {
	status, err := s.telegram.Status(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "telegram status failed", "err", err)

		return nil, NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
	}

	return apigen.GetTelegramStatus200JSONResponse(toAPITelegramStatus(status)), nil
}

// StartTelegramLink answers POST /api/v1/telegram/link with the deep link of a
// fresh one-time code (P-16.1). Without a bot token it is 409
// telegram_not_configured, and without a Bot username 502 telegram_error; both
// write nothing.
func (s *Server) StartTelegramLink(ctx context.Context, _ apigen.StartTelegramLinkRequestObject) (apigen.StartTelegramLinkResponseObject, error) {
	link, err := s.telegram.StartLink(ctx)
	if err != nil {
		return nil, s.telegramProblem(ctx, err, "start the link")
	}

	return apigen.StartTelegramLink200JSONResponse{
		DeepLink:  link.DeepLink,
		ExpiresAt: link.ExpiresAt,
	}, nil
}

// UnlinkTelegram answers DELETE /api/v1/telegram/link (P-16.1). It works
// without a token: the row is cleared either way.
func (s *Server) UnlinkTelegram(ctx context.Context, _ apigen.UnlinkTelegramRequestObject) (apigen.UnlinkTelegramResponseObject, error) {
	if err := s.telegram.Unlink(ctx); err != nil {
		return nil, s.telegramProblem(ctx, err, "unlink the chat")
	}

	return apigen.UnlinkTelegram204Response{}, nil
}

// SendTelegramTest answers POST /api/v1/telegram/test (P-16.1, P-16.5): the
// public URL of the settings becomes the one URL button of the message, and the
// answer reports whether Telegram accepted it.
func (s *Server) SendTelegramTest(ctx context.Context, _ apigen.SendTelegramTestRequestObject) (apigen.SendTelegramTestResponseObject, error) {
	settings, err := s.q.GetSettings(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "telegram test: read the settings", "err", err)

		return nil, NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
	}

	result, err := s.telegram.SendTest(ctx, settings.PublicUrl.String)
	if err != nil {
		return nil, s.telegramProblem(ctx, err, "send the test message")
	}

	return apigen.SendTelegramTest200JSONResponse{UrlButtonAccepted: result.URLButtonAccepted}, nil
}

// telegramProblem maps the errors of internal/telegram to the Problem of A-7
// (Contracts → Telegram behavior). The raw Telegram message never reaches the
// client: it goes to the log line of the failure.
func (s *Server) telegramProblem(ctx context.Context, err error, action string) *Error {
	switch {
	case errors.Is(err, telegram.ErrNotConfigured):
		return Conflict(apigen.ErrorCodeTelegramNotConfigured)
	case errors.Is(err, telegram.ErrNotLinked):
		return Conflict(apigen.ErrorCodeTelegramNotLinked)
	default:
		slog.ErrorContext(ctx, "telegram failed", "action", action, "err", err)

		return NewError(http.StatusBadGateway, apigen.ErrorCodeTelegramError)
	}
}

// toAPITelegramStatus maps the Bot state to the contract (P-16.1): the six
// names are the same in both enums, and an empty name or username is `null`.
func toAPITelegramStatus(status telegram.Status) apigen.TelegramStatus {
	mapped := apigen.TelegramStatus{
		State:            apigen.TelegramState(status.State),
		LinkedAt:         status.LinkedAt,
		PendingExpiresAt: status.PendingExpiresAt,
	}

	if status.BotUsername != "" {
		username := status.BotUsername
		mapped.BotUsername = &username
	}

	if status.DisplayName != "" {
		displayName := status.DisplayName
		mapped.DisplayName = &displayName
	}

	return mapped
}
