// service.go owns the runtime state of the Bot: the token the process started
// with, the username getMe answered, the one row of telegram_link and the
// linking API the HTTP handlers serve (P-16.1, A-11).
package telegram

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/go-telegram/bot"

	"microjira/internal/clock"
	"microjira/internal/db/store"
)

// LinkValidity is how long a one-time link code stays valid (P-16.1).
const LinkValidity = 15 * time.Minute

// linkCodeBytes is the entropy of a link code: 24 bytes are 32 URL-safe
// characters, the upper bound of a Telegram deep-link parameter (A-11).
const linkCodeBytes = 24

// SendInterval is the least distance between two outgoing messages (P-16.5).
const SendInterval = 1100 * time.Millisecond

// handledLimit bounds the duplicate-press guard of P-16.4: the oldest message
// leaves the set first.
const handledLimit = 1000

// Errors of the linking API; the HTTP handlers map them to the Problem codes of
// A-7 (telegram_not_configured, telegram_not_linked, telegram_error).
var (
	// ErrNotConfigured is returned when the process has no bot token.
	ErrNotConfigured = errors.New("telegram: the bot is not configured")
	// ErrNotLinked is returned when no Linked chat exists yet.
	ErrNotLinked = errors.New("telegram: no chat is linked")
	// ErrUnavailable is returned when the Bot username is unknown: getMe has
	// not succeeded since start, or Telegram rejected the token.
	ErrUnavailable = errors.New("telegram: the bot username is unknown")
)

// State is one of the six states of the Settings block (P-16.1). The four DB
// states have the same spelling as their column values.
type State string

// The six states of P-16.1, in the order the API computes them.
const (
	StateNotConfigured State = "not_configured"
	StateTokenInvalid  State = "token_invalid"
	StatePending       State = "pending"
	StateBlocked       State = "blocked"
	StateLinked        State = "linked"
	StateNone          State = "none"
)

// Status is the Settings view of the Bot (P-16.1): the state, the Bot username
// getMe answered (`""` = unknown) and the three columns of the link row. An
// empty DisplayName and a nil LinkedAt mean "not linked"; PendingExpiresAt is
// set only in the pending state.
type Status struct {
	State            State
	BotUsername      string
	DisplayName      string
	LinkedAt         *int64
	PendingExpiresAt *int64
}

// Link is the answer of StartLink: the deep link the Owner opens, and the
// moment its code expires (P-16.1).
type Link struct {
	DeepLink  string
	ExpiresAt int64
}

// Button is one inline keyboard button (A-11): exactly one of Data (callback
// data) and URL is set.
type Button struct {
	Text string
	Data string
	URL  string
}

// OutMessage is one outgoing message of the Instance (A-11). 025 sends
// Reminders and the Digest through it. Keyboard holds the button rows as they
// are shown, 2 per row (P-26.3); no row means no keyboard.
type OutMessage struct {
	Text     string
	Silent   bool
	Keyboard [][]Button
}

// SendResult reports what Telegram accepted (P-16.5): the id of the message, and
// whether the URL buttons survived.
type SendResult struct {
	MessageID         int64
	URLButtonAccepted bool
}

// PostponeStep is how far one Postpone button moves a Deadline (P-16.4 (T)).
type PostponeStep int

const (
	// PostponeTomorrow is «На завтра»: the Owner's tomorrow, the time kept.
	PostponeTomorrow PostponeStep = iota + 1
	// PostponeHour is «Через 1 ч»: one hour after a timed Deadline.
	PostponeHour
	// PostponeWeek is «Через неделю»: the Owner's today + 7 days, the time kept.
	PostponeWeek
)

// OutcomeKind is what one Bot button press did (P-16.4). Each value is an
// outcome the Bot names in the line it appends to the message.
type OutcomeKind int

const (
	// OutcomeDone means the Task moved to a Final column and is Completed.
	OutcomeDone OutcomeKind = iota + 1
	// OutcomePostponed means the Deadline moved (a Postpone step).
	OutcomePostponed
	// OutcomeDeleted means the Task no longer exists.
	OutcomeDeleted
	// OutcomeAlreadyCompleted means the Task is Completed or Archived (P-6).
	OutcomeAlreadyCompleted
	// OutcomeNoFinalColumn means the Project has no Final column (P-16.4).
	OutcomeNoFinalColumn
	// OutcomeMuted means the Task is Muted (phase T).
	OutcomeMuted
	// OutcomePlanned means the Task's Plan date is today (phase T).
	OutcomePlanned
	// OutcomeMoved means the Task moved to the next Column, not a Final one
	// (phase T).
	OutcomeMoved
	// OutcomeLastColumn means the Task is in the last Column already (phase T).
	OutcomeLastColumn
	// OutcomePlanAccepted means every placed Task of the Plan draft got its
	// date as the Plan date (phase C2).
	OutcomePlanAccepted
	// OutcomePlanGone means the Plan draft has no placed Task left or its date
	// has passed; nothing changed (phase C2, F-8 (a)).
	OutcomePlanGone
)

// ButtonOutcome is the result of one TaskActions call (P-16.4). The Deadline
// fields and Today are set for OutcomePostponed only, ColumnName for
// OutcomeMoved only.
type ButtonOutcome struct {
	Kind         OutcomeKind
	DeadlineDate string // the new local date of a Postpone
	DeadlineTime string // the new local time of a Postpone, "" when date-only
	Today        string // the Owner's local date at the press
	ColumnName   string // the target Column of OutcomeMoved
}

// TaskActions is the Task logic behind the buttons of a Reminder (P-16.4).
// The HTTP server implements it (026, 055), so a press applies the same rules
// as the API and internal/telegram never imports internal/httpapi.
type TaskActions interface {
	// CompleteFromBot completes one Task from «Готово».
	CompleteFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	// PostponeFromBot moves one Task's Deadline by one step.
	PostponeFromBot(ctx context.Context, taskID int64, step PostponeStep) (ButtonOutcome, error)
	// MuteFromBot mutes one Task from «Не напоминать».
	MuteFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	// PlanTodayFromBot sets one Task's Plan date to today.
	PlanTodayFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	// NextColumnFromBot moves one Task to the end of the next Column.
	NextColumnFromBot(ctx context.Context, taskID int64) (ButtonOutcome, error)
	// CaptureFromBot creates one Task from a text message of the Linked chat
	// (P-26.1), at most once per message id.
	CaptureFromBot(ctx context.Context, messageID int64, text string) (CaptureOutcome, error)
	// AcceptPlanFromBot accepts the Plan draft of date (YYYY-MM-DD) from
	// «Принять план» (P-16.4 (C2)).
	AcceptPlanFromBot(ctx context.Context, date string) (ButtonOutcome, error)
}

// CaptureKind is what one quick capture message did (P-26.1).
type CaptureKind int

const (
	// CaptureCreated means a Task was created; the Bot answers RenderCaptured.
	CaptureCreated CaptureKind = iota + 1
	// CaptureNoProject means no Project exists; the Bot answers TextNoProject.
	CaptureNoProject
	// CaptureRepeated means the message id was handled before (a redelivery);
	// nothing is written and the Bot answers nothing.
	CaptureRepeated
)

// CaptureOutcome is the result of CaptureFromBot (P-26.1). The Task fields are
// set for CaptureCreated only.
type CaptureOutcome struct {
	Kind        CaptureKind
	TaskID      int64
	Title       string
	ProjectName string
	ColumnName  string
}

// QuietSource answers whether a message sent now falls inside the Quiet hours
// (P-16.2). The reminders engine implements it, so the capture and `/today`
// replies follow the one quiet rule and internal/telegram never imports
// internal/reminders.
type QuietSource interface {
	QuietNow(ctx context.Context) (bool, error)
}

// TodaySource answers the two lists of `/today` (P-26.2): today's Day plan and
// the Due today Tasks, as the Digest selects them, and the Owner's local date.
// The reminders engine implements it, so `/today` and the Digest share one
// selection.
type TodaySource interface {
	TodayLists(ctx context.Context) (plan, dueToday []ReminderItem, today string, err error)
}

// Options are the dependencies of a Service. Configured is false when the
// process started without a bot token; then the Bot is disabled (A-5).
type Options struct {
	API        API
	DB         *sql.DB
	Clock      clock.Clock
	Logger     *slog.Logger
	Configured bool
}

// Service is the Bot of one Instance. Its state mutex guards the fields below;
// long calls (the 1.1 s spacing of P-16.5, the DB) never hold it.
type Service struct {
	mu         sync.Mutex
	api        API
	username   string
	rejected   bool
	noAccess   map[int64]bool
	configured bool
	sleep      func(ctx context.Context, d time.Duration) error

	// actions is the Task logic of the two Reminder buttons (P-16.4); app
	// wiring installs it once the HTTP server exists.
	actions TaskActions
	// quiet answers the Quiet hours of the capture and `/today` replies
	// (P-16.2); app wiring installs the reminders engine.
	quiet QuietSource
	// today answers the lists of `/today` (P-26.2); app wiring installs the
	// reminders engine.
	today TodaySource
	// handled remembers the messages whose press was applied, oldest first
	// (P-16.4), so a replay cannot repeat the Task change.
	handled     map[[2]int64]struct{}
	handledFIFO [][2]int64

	q      *store.Queries
	clock  clock.Clock
	logger *slog.Logger

	// sendMu serializes the outgoing messages and their spacing (P-16.5);
	// lastSend is the moment of the last SendMessage call.
	sendMu   sync.Mutex
	lastSend time.Time

	// stopPoll ends the running poll session from OnPollError (A-11); it is nil
	// while no session runs.
	stopPoll func(reason stopReason)

	ensureOnce sync.Once
	ensureErr  error
}

// NewService builds the Bot service over the Instance database. It touches no
// network and no table: the link row is ensured at the first use (A-6).
func NewService(options Options) *Service {
	logger := options.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	clk := options.Clock
	if clk == nil {
		clk = clock.Real{}
	}

	return &Service{
		api:        options.API,
		configured: options.Configured,
		noAccess:   make(map[int64]bool),
		handled:    make(map[[2]int64]struct{}),
		sleep:      defaultSleep,
		q:          store.New(options.DB),
		clock:      clk,
		logger:     logger,
	}
}

// SetAPI installs the Bot client; app wiring calls it right after NewBot, tests
// call it with telegramtest.FakeAPI.
func (s *Service) SetAPI(api API) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.api = api
}

// SetSleep replaces the wait of the 1.1 s spacing (P-16.5); tests pass an
// instant sleep and never wait a real second.
func (s *Service) SetSleep(sleep func(ctx context.Context, d time.Duration) error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sleep = sleep
}

// SetTaskActions installs the Task logic of the two Reminder buttons (P-16.4).
// internal/app calls it right after it builds the HTTP server; while it is nil a
// press is logged and dropped.
func (s *Service) SetTaskActions(actions TaskActions) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.actions = actions
}

// taskActions returns the installed Task logic, or nil before the wiring.
func (s *Service) taskActions() TaskActions {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.actions
}

// SetQuietSource installs the Quiet hours rule of the replies (P-16.2).
// internal/app calls it with the reminders engine; while it is nil a reply is
// sent with sound.
func (s *Service) SetQuietSource(source QuietSource) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.quiet = source
}

// SetTodaySource installs the lists of `/today` (P-26.2). internal/app calls it
// with the reminders engine; while it is nil `/today` is logged and dropped.
func (s *Service) SetTodaySource(source TodaySource) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.today = source
}

// todaySource returns the installed lists of `/today`, or nil before the
// wiring.
func (s *Service) todaySource() TodaySource {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.today
}

// quietNow is the `disable_notification` of a reply (P-16.2, A-11): true
// inside the Quiet hours. Without a source, or when the check fails, the reply
// is sent with sound and the failure is logged.
func (s *Service) quietNow(ctx context.Context) bool {
	s.mu.Lock()
	source := s.quiet
	s.mu.Unlock()

	if source == nil {
		return false
	}

	quiet, err := source.QuietNow(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: check the quiet hours", "err", err)

		return false
	}

	return quiet
}

// isHandled reports whether the press of this message was applied before
// (P-16.4). The guard is in memory on purpose: after the edit the keyboard is
// gone, so only a press racing the edit or a replay after a failed edit repeats.
func (s *Service) isHandled(chatID int64, messageID int) bool {
	key := [2]int64{chatID, int64(messageID)}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, seen := s.handled[key]

	return seen
}

// markHandled records one message as applied and drops the oldest entry past
// handledLimit (P-16.4). A message whose edit failed counts too, so a replay
// after the failure cannot change the Task twice.
func (s *Service) markHandled(chatID int64, messageID int) {
	key := [2]int64{chatID, int64(messageID)}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, seen := s.handled[key]; seen {
		return
	}

	s.handled[key] = struct{}{}
	s.handledFIFO = append(s.handledFIFO, key)

	if len(s.handledFIFO) > handledLimit {
		oldest := s.handledFIFO[0]
		s.handledFIFO = s.handledFIFO[1:]

		delete(s.handled, oldest)
	}
}

// defaultSleep waits d or until ctx ends, whichever comes first (A-9).
func defaultSleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// currentAPI returns the installed client, or nil before SetAPI.
func (s *Service) currentAPI() API {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.api
}

// ensure creates the one row of telegram_link before the first access to it
// (A-6); every later call is a no-op.
func (s *Service) ensure(ctx context.Context) error {
	s.ensureOnce.Do(func() {
		s.ensureErr = s.q.EnsureTelegramLink(ctx, s.clock.Now().UnixMilli())
	})

	return s.ensureErr
}

// refreshMe reads the Bot user and records what it answers: the username of the
// deep link, or the runtime flag "token rejected" (A-11). A 401 sets the flag;
// any success clears it. The error goes back to the caller, which classifies it.
func (s *Service) refreshMe(ctx context.Context) error {
	api := s.currentAPI()
	if api == nil {
		return ErrUnavailable
	}

	user, err := api.GetMe(ctx)
	if err != nil {
		if errors.Is(err, bot.ErrorUnauthorized) {
			s.setRejected(true)
		}

		return fmt.Errorf("get me: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.username = user.Username
	s.rejected = false

	return nil
}

// Status computes the state of the Bot in the order of the contract (P-16.1):
// no token, token rejected, pending and not expired, blocked, a Linked chat, or
// none.
func (s *Service) Status(ctx context.Context) (Status, error) {
	if err := s.ensure(ctx); err != nil {
		return Status{}, fmt.Errorf("ensure the telegram link row: %w", err)
	}

	row, err := s.q.GetTelegramLink(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("read the telegram link: %w", err)
	}

	s.mu.Lock()
	configured, rejected, username := s.configured, s.rejected, s.username
	s.mu.Unlock()

	status := Status{
		DisplayName: row.DisplayName.String,
		LinkedAt:    nullInt64(row.LinkedAt),
	}
	if username != "" {
		status.BotUsername = username
	}

	now := s.clock.Now().UnixMilli()

	switch {
	case !configured:
		status.State = StateNotConfigured
	case rejected:
		status.State = StateTokenInvalid
	case row.State == string(StatePending) && row.PendingExpiresAt.Valid && row.PendingExpiresAt.Int64 > now:
		status.State = StatePending
		status.PendingExpiresAt = &row.PendingExpiresAt.Int64
	case row.State == string(StateBlocked):
		status.State = StateBlocked
	case row.ChatID.Valid:
		status.State = StateLinked
	default:
		status.State = StateNone
	}

	return status, nil
}

// StartLink creates a one-time code and returns the deep link that links a chat
// (P-16.1). It stores only the SHA-256 of the code. A second call replaces both
// the code and the expiry, and leaves an existing Linked chat in place.
func (s *Service) StartLink(ctx context.Context) (Link, error) {
	s.mu.Lock()
	configured, rejected, username := s.configured, s.rejected, s.username
	s.mu.Unlock()

	if !configured {
		return Link{}, ErrNotConfigured
	}

	if rejected || username == "" {
		return Link{}, ErrUnavailable
	}

	code, err := newLinkCode()
	if err != nil {
		return Link{}, err
	}

	hash := sha256.Sum256([]byte(code))

	now := s.clock.Now()
	expiresAt := now.Add(LinkValidity).UnixMilli()

	if err := s.ensure(ctx); err != nil {
		return Link{}, fmt.Errorf("ensure the telegram link row: %w", err)
	}

	err = s.q.SetTelegramPending(ctx, store.SetTelegramPendingParams{
		PendingCodeHash:  hash[:],
		PendingExpiresAt: sql.NullInt64{Int64: expiresAt, Valid: true},
		UpdatedAt:        now.UnixMilli(),
	})
	if err != nil {
		return Link{}, fmt.Errorf("store the pending link: %w", err)
	}

	return Link{DeepLink: deepLink(username, code), ExpiresAt: expiresAt}, nil
}

// Unlink forgets the Linked chat and any pending code (P-16.1). It works
// without a token: the Owner can always clear the row.
func (s *Service) Unlink(ctx context.Context) error {
	if err := s.ensure(ctx); err != nil {
		return fmt.Errorf("ensure the telegram link row: %w", err)
	}

	if err := s.q.UnlinkTelegram(ctx, s.clock.Now().UnixMilli()); err != nil {
		return fmt.Errorf("unlink the chat: %w", err)
	}

	return nil
}

// LinkedChat returns the Linked chat and its user for the senders of 025 and
// 026; ok is false while no chat is linked.
func (s *Service) LinkedChat(ctx context.Context) (int64, int64, bool, error) {
	if err := s.ensure(ctx); err != nil {
		return 0, 0, false, fmt.Errorf("ensure the telegram link row: %w", err)
	}

	row, err := s.q.GetTelegramLink(ctx)
	if err != nil {
		return 0, 0, false, fmt.Errorf("read the telegram link: %w", err)
	}

	if !row.ChatID.Valid {
		return 0, 0, false, nil
	}

	return row.ChatID.Int64, row.UserID.Int64, true, nil
}

// Sendable reports whether the Bot can send a message right now (A-10): a token
// is configured, Telegram has not rejected it, a chat is linked and the Owner
// has not blocked the Bot. The reminders engine gates every pass on it.
func (s *Service) Sendable(ctx context.Context) (bool, error) {
	s.mu.Lock()
	configured, rejected := s.configured, s.rejected
	s.mu.Unlock()

	if !configured || rejected {
		return false, nil
	}

	if err := s.ensure(ctx); err != nil {
		return false, fmt.Errorf("ensure the telegram link row: %w", err)
	}

	row, err := s.q.GetTelegramLink(ctx)
	if err != nil {
		return false, fmt.Errorf("read the telegram link: %w", err)
	}

	return row.ChatID.Valid && row.State != string(StateBlocked), nil
}

// setRejected records the runtime token health of A-11.
func (s *Service) setRejected(rejected bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rejected = rejected
}

// newLinkCode returns 24 random bytes as 32 URL-safe characters (A-11); the
// parameter of a deep link accepts no other alphabet.
func newLinkCode() (string, error) {
	raw := make([]byte, linkCodeBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate the link code: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// deepLink builds the one URL of P-16.1.
func deepLink(username, code string) string {
	return "https://t.me/" + username + "?start=" + code
}

// nullInt64 turns a nullable column into the pointer the API sends, and NULL
// into nil.
func nullInt64(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}

	return &value.Int64
}
