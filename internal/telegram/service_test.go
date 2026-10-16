package telegram

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/go-telegram/bot"

	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/db/store"
	"microjira/internal/telegram/telegramtest"
)

// testNow is the fixed moment of the fake clock: 2026-10-14T08:00:00Z, the same
// start the HTTP harness uses (A-15).
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// testBotUsername is the username the fake answers from getMe.
const testBotUsername = "microjira_home_bot"

// testService is one service over a real database in a temp dir, with the fake
// Bot client, the fake clock and the sqlc queries of the test.
type testService struct {
	svc   *Service
	api   *telegramtest.FakeAPI
	clock *clock.Fake
	q     *store.Queries
	db    *sql.DB
}

// newTestService opens a data directory with the real migrations and builds the
// service over it. It closes the database in t.Cleanup: Windows cannot delete an
// open file.
func newTestService(t *testing.T, configured bool) *testService {
	t.Helper()

	ctx := context.Background()
	clk := clock.NewFake(testNow)
	logger := slog.New(slog.DiscardHandler)
	dataDir := t.TempDir()

	handle, err := db.OpenDataDir(ctx, dataDir, clk, logger)
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	api := &telegramtest.FakeAPI{}

	svc := NewService(Options{
		API:        api,
		DB:         handle.DB,
		Clock:      clk,
		Logger:     logger,
		Configured: configured,
	})

	return &testService{svc: svc, api: api, clock: clk, q: store.New(handle.DB), db: handle.DB}
}

// link runs the linking path of the fake: a pending code, then the /start that
// consumes it.
func (s *testService) link(t *testing.T, chatID int64) {
	t.Helper()

	ctx := context.Background()
	s.ensure(t)

	hash := sha256.Sum256([]byte("code"))

	err := s.q.SetTelegramPending(ctx, store.SetTelegramPendingParams{
		PendingCodeHash:  hash[:],
		PendingExpiresAt: sql.NullInt64{Int64: testNow.Add(LinkValidity).UnixMilli(), Valid: true},
		UpdatedAt:        testNow.UnixMilli(),
	})
	if err != nil {
		t.Fatalf("SetTelegramPending: %v", err)
	}

	rows, err := s.q.LinkTelegramChat(ctx, store.LinkTelegramChatParams{
		ChatID:      sql.NullInt64{Int64: chatID, Valid: true},
		UserID:      sql.NullInt64{Int64: chatID, Valid: true},
		DisplayName: sql.NullString{String: "@owner", Valid: true},
		LinkedAt:    sql.NullInt64{Int64: testNow.UnixMilli(), Valid: true},
		UpdatedAt:   testNow.UnixMilli(),
		CodeHash:    hash[:],
		Now:         sql.NullInt64{Int64: testNow.UnixMilli(), Valid: true},
	})
	if err != nil {
		t.Fatalf("LinkTelegramChat: %v", err)
	}

	if rows != 1 {
		t.Fatalf("LinkTelegramChat: affected %d rows, want 1", rows)
	}
}

// ensure creates the one row of telegram_link, which every path of the service
// does before its first read or write (A-6).
func (s *testService) ensure(t *testing.T) {
	t.Helper()

	if err := s.svc.ensure(context.Background()); err != nil {
		t.Fatalf("ensure: %v", err)
	}
}

// setChatID writes a chat id without touching the state: the precedence test
// needs combinations the API never produces.
func (s *testService) setChatID(t *testing.T, chatID int64) {
	t.Helper()

	s.ensure(t)

	_, err := s.db.ExecContext(context.Background(),
		"UPDATE telegram_link SET chat_id = ? WHERE id = 1", chatID)
	if err != nil {
		t.Fatalf("set chat id: %v", err)
	}
}

// row reads the one telegram_link row.
func (s *testService) row(t *testing.T) store.TelegramLink {
	t.Helper()

	s.ensure(t)

	row, err := s.q.GetTelegramLink(context.Background())
	if err != nil {
		t.Fatalf("GetTelegramLink: %v", err)
	}

	return row
}

// status reads the state of the service.
func (s *testService) status(t *testing.T) Status {
	t.Helper()

	status, err := s.svc.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}

	return status
}

// TestStatusPrecedence proves AC-1: the six states, in the order of the
// contract.
func TestStatusPrecedence(t *testing.T) {
	t.Run("no token", func(t *testing.T) {
		fixture := newTestService(t, false)

		if got := fixture.status(t).State; got != StateNotConfigured {
			t.Fatalf("state: got %q, want %q", got, StateNotConfigured)
		}
	})

	t.Run("token rejected", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.api.GetMeErr = fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized")

		if err := fixture.svc.refreshMe(context.Background()); !errors.Is(err, bot.ErrorUnauthorized) {
			t.Fatalf("refreshMe: got %v, want a 401", err)
		}

		if got := fixture.status(t).State; got != StateTokenInvalid {
			t.Fatalf("state: got %q, want %q", got, StateTokenInvalid)
		}
	})

	t.Run("pending", func(t *testing.T) {
		fixture := newTestService(t, true)

		if err := fixture.svc.refreshMe(context.Background()); err != nil {
			t.Fatalf("refreshMe: %v", err)
		}

		if _, err := fixture.svc.StartLink(context.Background()); err != nil {
			t.Fatalf("StartLink: %v", err)
		}

		status := fixture.status(t)

		if status.State != StatePending {
			t.Fatalf("state: got %q, want %q", status.State, StatePending)
		}

		want := testNow.Add(LinkValidity).UnixMilli()
		if status.PendingExpiresAt == nil || *status.PendingExpiresAt != want {
			t.Fatalf("pendingExpiresAt: got %v, want %d", status.PendingExpiresAt, want)
		}
	})

	t.Run("pending expired without a chat", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.ensure(t)

		err := fixture.q.SetTelegramPending(context.Background(), store.SetTelegramPendingParams{
			PendingCodeHash:  []byte("hash"),
			PendingExpiresAt: sql.NullInt64{Int64: testNow.Add(-time.Minute).UnixMilli(), Valid: true},
			UpdatedAt:        testNow.UnixMilli(),
		})
		if err != nil {
			t.Fatalf("SetTelegramPending: %v", err)
		}

		status := fixture.status(t)

		if status.State != StateNone {
			t.Fatalf("state: got %q, want %q", status.State, StateNone)
		}

		if status.PendingExpiresAt != nil {
			t.Fatalf("pendingExpiresAt: got %d, want null", *status.PendingExpiresAt)
		}
	})

	t.Run("pending expired with a chat", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.link(t, 777)
		fixture.setChatID(t, 777)

		err := fixture.q.SetTelegramPending(context.Background(), store.SetTelegramPendingParams{
			PendingCodeHash:  []byte("hash"),
			PendingExpiresAt: sql.NullInt64{Int64: testNow.Add(-time.Minute).UnixMilli(), Valid: true},
			UpdatedAt:        testNow.UnixMilli(),
		})
		if err != nil {
			t.Fatalf("SetTelegramPending: %v", err)
		}

		if got := fixture.status(t).State; got != StateLinked {
			t.Fatalf("state: got %q, want %q", got, StateLinked)
		}
	})

	t.Run("linked", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.link(t, 777)

		status := fixture.status(t)

		if status.State != StateLinked {
			t.Fatalf("state: got %q, want %q", status.State, StateLinked)
		}

		if status.DisplayName != "@owner" {
			t.Fatalf("displayName: got %q, want %q", status.DisplayName, "@owner")
		}

		if status.LinkedAt == nil || *status.LinkedAt != testNow.UnixMilli() {
			t.Fatalf("linkedAt: got %v, want %d", status.LinkedAt, testNow.UnixMilli())
		}
	})

	t.Run("blocked", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.link(t, 777)

		rows, err := fixture.q.SetTelegramBlocked(context.Background(), store.SetTelegramBlockedParams{
			UpdatedAt: testNow.UnixMilli(),
			ChatID:    sql.NullInt64{Int64: 777, Valid: true},
		})
		if err != nil {
			t.Fatalf("SetTelegramBlocked: %v", err)
		}

		if rows != 1 {
			t.Fatalf("SetTelegramBlocked: affected %d rows, want 1", rows)
		}

		if got := fixture.status(t).State; got != StateBlocked {
			t.Fatalf("state: got %q, want %q", got, StateBlocked)
		}
	})
}

// TestStartLink proves AC-2: the stored hash, the shape of the code, the expiry
// and the two refusals that write nothing.
func TestStartLink(t *testing.T) {
	t.Run("without a token", func(t *testing.T) {
		fixture := newTestService(t, false)

		if _, err := fixture.svc.StartLink(context.Background()); !errors.Is(err, ErrNotConfigured) {
			t.Fatalf("StartLink: got %v, want ErrNotConfigured", err)
		}

		if row := fixture.row(t); row.State != string(StateNone) {
			t.Fatalf("state: got %q, want %q", row.State, StateNone)
		}
	})

	t.Run("without a username", func(t *testing.T) {
		fixture := newTestService(t, true)

		if _, err := fixture.svc.StartLink(context.Background()); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("StartLink: got %v, want ErrUnavailable", err)
		}

		if row := fixture.row(t); row.State != string(StateNone) || row.PendingCodeHash != nil {
			t.Fatalf("row: got state %q, hash %v; want none and no hash", row.State, row.PendingCodeHash)
		}
	})

	t.Run("with a rejected token", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.api.GetMeErr = fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized")

		if err := fixture.svc.refreshMe(context.Background()); err == nil {
			t.Fatal("refreshMe: got nil, want a 401")
		}

		if _, err := fixture.svc.StartLink(context.Background()); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("StartLink: got %v, want ErrUnavailable", err)
		}
	})

	t.Run("stores only the hash", func(t *testing.T) {
		fixture := newTestService(t, true)

		if err := fixture.svc.refreshMe(context.Background()); err != nil {
			t.Fatalf("refreshMe: %v", err)
		}

		link, err := fixture.svc.StartLink(context.Background())
		if err != nil {
			t.Fatalf("StartLink: %v", err)
		}

		prefix := "https://t.me/" + testBotUsername + "?start="
		if len(link.DeepLink) <= len(prefix) || link.DeepLink[:len(prefix)] != prefix {
			t.Fatalf("deepLink: got %q, want the prefix %q", link.DeepLink, prefix)
		}

		code := link.DeepLink[len(prefix):]
		if len(code) != 32 {
			t.Fatalf("code %q: got %d characters, want 32", code, len(code))
		}

		decoded, err := base64.RawURLEncoding.DecodeString(code)
		if err != nil {
			t.Fatalf("code %q is not URL-safe base64: %v", code, err)
		}

		if len(decoded) != linkCodeBytes {
			t.Fatalf("code: got %d bytes, want %d", len(decoded), linkCodeBytes)
		}

		wantExpiry := testNow.Add(15 * time.Minute).UnixMilli()
		if link.ExpiresAt != wantExpiry {
			t.Fatalf("expiresAt: got %d, want %d", link.ExpiresAt, wantExpiry)
		}

		row := fixture.row(t)
		wantHash := sha256.Sum256([]byte(code))

		if row.State != string(StatePending) {
			t.Fatalf("state: got %q, want %q", row.State, StatePending)
		}

		if string(row.PendingCodeHash) != string(wantHash[:]) {
			t.Fatalf("pendingCodeHash: got %x, want the SHA-256 %x", row.PendingCodeHash, wantHash)
		}

		if len(row.PendingCodeHash) != sha256.Size {
			t.Fatalf("pendingCodeHash: got %d bytes, want %d", len(row.PendingCodeHash), sha256.Size)
		}

		if !row.PendingExpiresAt.Valid || row.PendingExpiresAt.Int64 != wantExpiry {
			t.Fatalf("pendingExpiresAt: got %v, want %d", row.PendingExpiresAt, wantExpiry)
		}

		if row.UpdatedAt != testNow.UnixMilli() {
			t.Fatalf("updatedAt: got %d, want %d", row.UpdatedAt, testNow.UnixMilli())
		}

		// A second call replaces the code; nothing else changes.
		second, err := fixture.svc.StartLink(context.Background())
		if err != nil {
			t.Fatalf("second StartLink: %v", err)
		}

		if second.DeepLink == link.DeepLink {
			t.Fatal("second StartLink: got the same code, want a new one")
		}
	})
}

// TestEscapeHTML proves AC-7.
func TestEscapeHTML(t *testing.T) {
	cases := map[string]string{
		"a<b>&c":     "a&lt;b&gt;&amp;c",
		"<b>x</b>":   "&lt;b&gt;x&lt;/b&gt;",
		"&amp;":      "&amp;amp;",
		"план":       "план",
		"a > b & c":  "a &gt; b &amp; c",
		"no special": "no special",
	}

	for input, want := range cases {
		if got := EscapeHTML(input); got != want {
			t.Errorf("EscapeHTML(%q): got %q, want %q", input, got, want)
		}
	}

	// The Bot strings carry no markup that escaping would change, and the test
	// message of «Отправить тест» goes out verbatim.
	if got := EscapeHTML(TextLinked); got != TextLinked {
		t.Errorf("EscapeHTML(TextLinked): got %q, want %q", got, TextLinked)
	}
}
