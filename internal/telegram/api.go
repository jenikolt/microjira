// api.go is the boundary between the Bot library and the service: the methods
// of github.com/go-telegram/bot the Instance uses, and the one place that
// builds the client (A-11).
package telegram

import (
	"context"
	"net/http"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// API is the part of the Bot client the service talks to. *bot.Bot satisfies it
// with no adapter, and telegramtest.FakeAPI replaces it in tests (A-15).
type API interface {
	// GetMe returns the Bot user, whose username builds the deep link (P-16.1).
	GetMe(ctx context.Context) (*models.User, error)
	// SendMessage posts one message; every call of the service goes through it.
	SendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error)
	// EditMessageText changes a message a button press owned (026).
	EditMessageText(ctx context.Context, params *bot.EditMessageTextParams) (*models.Message, error)
	// AnswerCallbackQuery acknowledges a button press (026).
	AnswerCallbackQuery(ctx context.Context, params *bot.AnswerCallbackQueryParams) (bool, error)
	// LeaveChat takes the Bot out of a group it was added to (P-16.1).
	LeaveChat(ctx context.Context, params *bot.LeaveChatParams) (bool, error)
	// Start long-polls getUpdates until ctx ends (A-11).
	Start(ctx context.Context)
}

var _ API = (*bot.Bot)(nil)

// botHTTPTimeout bounds one Bot API call; the polling request may last a minute,
// so the client waits longer than that (A-11).
const (
	botCallTimeout = 60 * time.Second
	botHTTPTimeout = 70 * time.Second
)

// NewBot builds the long-polling Bot of the Instance (A-11): no getMe at
// construction (Run does it with backoff), every update through HandleUpdate in
// the polling goroutine, polling errors through OnPollError, and the three
// update kinds of v1. The apiURL option is the self-hosted Bot API server of
// A-5; the client honors HTTPS_PROXY (A-11). A returned error never carries the
// token (A-8).
func NewBot(token, apiURL string, svc *Service) (*bot.Bot, error) {
	client := &http.Client{
		Timeout:   botHTTPTimeout,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment},
	}

	options := []bot.Option{
		bot.WithSkipGetMe(),
		bot.WithDefaultHandler(svc.HandleUpdate),
		bot.WithErrorsHandler(svc.OnPollError),
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "callback_query", "my_chat_member"}),
		bot.WithNotAsyncHandlers(),
		bot.WithHTTPClient(botCallTimeout, client),
	}

	if apiURL != "" {
		options = append(options, bot.WithServerURL(apiURL))
	}

	return bot.New(token, options...)
}
