// Package telegramtest is the test double of the Telegram Bot API (A-15): it
// implements telegram.API without a network, records what the service sent and
// answers errors on demand. It imports the Bot library only, never
// microjira/internal/telegram: the in-package tests of that package use it and
// a back-import would be a test import cycle.
package telegramtest

import (
	"context"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// The answer of GetMe while GetMeUser is nil: the username of the mockups.
const (
	defaultBotID       = 42
	defaultBotUsername = "microjira_home_bot"
)

// FakeAPI is a Bot client a test drives by hand. A mutex guards every field, so
// a test may read the counters from another goroutine than the poller.
type FakeAPI struct {
	mu sync.Mutex

	// Sent, Edited, Answered and Left record every call, in order.
	Sent     []*bot.SendMessageParams
	Edited   []*bot.EditMessageTextParams
	Answered []*bot.AnswerCallbackQueryParams
	Left     []*bot.LeaveChatParams

	// Calls names every method called, in order. Record adds a name for a test
	// double that lives outside this fake, so the one order of AC-1 is visible
	// (026).
	Calls []string

	// SendErrs fails the next SendMessage calls one by one; a nil entry means
	// success. The list empties: once it is empty every call succeeds.
	SendErrs []error

	// AnswerErr fails every AnswerCallbackQuery call while it is set: the query
	// too old case of A-11 (026).
	AnswerErr error
	// EditErr fails every EditMessageText call while it is set (026).
	EditErr error

	// GetMeUser is the Bot user GetMe answers; nil means the default one.
	GetMeUser *models.User
	// GetMeErr fails every GetMe call while it is set.
	GetMeErr error

	nextID     int
	getMeCalls int
	startCalls int
}

// GetMe answers the configured Bot user.
func (f *FakeAPI) GetMe(_ context.Context) (*models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, "GetMe")
	f.getMeCalls++

	if f.GetMeErr != nil {
		return nil, f.GetMeErr
	}

	if f.GetMeUser != nil {
		return f.GetMeUser, nil
	}

	return &models.User{ID: defaultBotID, IsBot: true, Username: defaultBotUsername}, nil
}

// SetGetMeErr changes the getMe answer while the poller runs; the field itself
// is public for tests that set it once, before the service starts.
func (f *FakeAPI) SetGetMeErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.GetMeErr = err
}

// GetMeCalls returns how often GetMe was called.
func (f *FakeAPI) GetMeCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.getMeCalls
}

// SendMessage records the parameters and answers a message id from 100 up.
func (f *FakeAPI) SendMessage(_ context.Context, params *bot.SendMessageParams) (*models.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, "SendMessage")
	f.Sent = append(f.Sent, params)

	if err := f.popSendErr(); err != nil {
		return nil, err
	}

	message := &models.Message{ID: 100 + f.nextID, Chat: models.Chat{ID: chatIDOf(params.ChatID)}}
	f.nextID++

	return message, nil
}

// popSendErr takes the next scripted SendMessage error; the caller holds the
// mutex.
func (f *FakeAPI) popSendErr() error {
	if len(f.SendErrs) == 0 {
		return nil
	}

	err := f.SendErrs[0]
	f.SendErrs = f.SendErrs[1:]

	return err
}

// SentMessages returns a copy of the recorded SendMessage calls.
func (f *FakeAPI) SentMessages() []*bot.SendMessageParams {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]*bot.SendMessageParams(nil), f.Sent...)
}

// EditedMessages returns a copy of the recorded EditMessageText calls.
func (f *FakeAPI) EditedMessages() []*bot.EditMessageTextParams {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]*bot.EditMessageTextParams(nil), f.Edited...)
}

// EditMessageText records the parameters and answers the same message id. An
// EditErr fails the call the way Telegram fails an edit of a message it cannot
// change (026).
func (f *FakeAPI) EditMessageText(_ context.Context, params *bot.EditMessageTextParams) (*models.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, "EditMessageText")
	f.Edited = append(f.Edited, params)

	if f.EditErr != nil {
		return nil, f.EditErr
	}

	return &models.Message{ID: 100 + f.nextID, Chat: models.Chat{ID: chatIDOf(params.ChatID)}}, nil
}

// AnswerCallbackQuery records the parameters and accepts the query. An AnswerErr
// fails the call: a query older than about 15 seconds (A-11).
func (f *FakeAPI) AnswerCallbackQuery(_ context.Context, params *bot.AnswerCallbackQueryParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, "AnswerCallbackQuery")
	f.Answered = append(f.Answered, params)

	return f.AnswerErr == nil, f.AnswerErr
}

// LeaveChat records the parameters and leaves.
func (f *FakeAPI) LeaveChat(_ context.Context, params *bot.LeaveChatParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, "LeaveChat")
	f.Left = append(f.Left, params)

	return true, nil
}

// Record names one call of a test double that lives outside this fake, in the
// one Calls order the callback tests assert (026).
func (f *FakeAPI) Record(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, name)
}

// Start blocks until ctx ends, the way the real long polling does (A-11).
func (f *FakeAPI) Start(ctx context.Context) {
	f.mu.Lock()
	f.Calls = append(f.Calls, "Start")
	f.startCalls++
	f.mu.Unlock()

	<-ctx.Done()
}

// Starts returns how often Start was called.
func (f *FakeAPI) Starts() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.startCalls
}

// LeftChats returns a copy of the recorded LeaveChat calls.
func (f *FakeAPI) LeftChats() []*bot.LeaveChatParams {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]*bot.LeaveChatParams(nil), f.Left...)
}

// chatIDOf reads the chat id of one params value; the library types it as any.
func chatIDOf(value any) int64 {
	switch typed := value.(type) {
	case int64:
		return typed
	case int:
		return int64(typed)
	default:
		return 0
	}
}
