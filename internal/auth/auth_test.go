// Package auth_test tests the password fingerprint, the sessions, the cookie
// and the login throttle of A-8 on a real SQLite file (A-15).
package auth_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"log/slog"
	"net/netip"
	"strings"
	"testing"
	"time"

	"microjira/internal/auth"
	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/db/store"
)

// testNow is the start of every fake clock in this package.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// testLogger is the logger of the tests: it keeps every line for inspection.
type testLogger struct {
	buf bytes.Buffer
}

// logger returns the slog.Logger that writes into the buffer.
func (l *testLogger) logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(&l.buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// lines returns every log line written so far.
func (l *testLogger) lines() string {
	return l.buf.String()
}

// openTestDataDir starts a data directory with real migrations and the settings
// row of 002 and closes it in cleanup.
func openTestDataDir(t *testing.T, clk clock.Clock) *db.Handle {
	t.Helper()

	handle, err := db.OpenDataDir(context.Background(), t.TempDir(), clk, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	return handle
}

// newTestService builds the auth.Service of a fresh Instance.
func newTestService(t *testing.T, clk clock.Clock, password string, logger *slog.Logger) (*auth.Service, *db.Handle) {
	t.Helper()

	handle := openTestDataDir(t, clk)

	svc, err := auth.New(context.Background(), store.New(handle.DB), handle.DB, clk, password, logger)
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}

	return svc, handle
}

// sessionRows counts the rows of the sessions table.
func sessionRows(t *testing.T, handle *db.Handle) int {
	t.Helper()

	var count int
	if err := handle.DB.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sessions").Scan(&count); err != nil {
		t.Fatalf("count sessions: %v", err)
	}

	return count
}

// TestFingerprintChangeWipesSessions proves AC-6: the same password keeps the
// sessions, a different one stores its own fingerprint and ends every session,
// and no log line ever holds a password.
func TestFingerprintChangeWipesSessions(t *testing.T) {
	const (
		passwordA = "owner-password-A"
		passwordB = "owner-password-B"
	)

	ctx := t.Context()
	clk := clock.NewFake(testNow)
	logs := &testLogger{}
	logger := logs.logger()

	handle := openTestDataDir(t, clk)
	queries := store.New(handle.DB)

	first, err := auth.New(ctx, queries, handle.DB, clk, passwordA, logger)
	if err != nil {
		t.Fatalf("auth.New(A): %v", err)
	}

	if strings.Contains(logs.lines(), "password changed") {
		t.Errorf("the first start logged a password change: %q", logs.lines())
	}

	token, err := first.CreateSession(ctx)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// The same password again: the session of the first Service still works.
	second, err := auth.New(ctx, queries, handle.DB, clk, passwordA, logger)
	if err != nil {
		t.Fatalf("auth.New(A) again: %v", err)
	}

	session, _, err := second.Validate(ctx, token)
	if err != nil {
		t.Fatalf("Validate after the same password: %v", err)
	}
	if session.ID == 0 {
		t.Error("the session did not survive a start with the same password")
	}

	third, err := auth.New(ctx, queries, handle.DB, clk, passwordB, logger)
	if err != nil {
		t.Fatalf("auth.New(B): %v", err)
	}

	session, _, err = third.Validate(ctx, token)
	if err != nil {
		t.Fatalf("Validate after the password change: %v", err)
	}
	if session.ID != 0 {
		t.Errorf("the session survived the password change: %+v", session)
	}
	if got := sessionRows(t, handle); got != 0 {
		t.Errorf("sessions after the password change: got %d, want 0", got)
	}

	settings, err := queries.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}

	want := base64.StdEncoding.EncodeToString(auth.Fingerprint(passwordB, settings.PasswordSalt))
	if settings.PasswordFingerprint.String != want {
		t.Errorf("stored fingerprint: got %q, want %q", settings.PasswordFingerprint.String, want)
	}

	if !third.CheckPassword(passwordB) {
		t.Error("CheckPassword rejects the configured password")
	}
	if third.CheckPassword(passwordA) {
		t.Error("CheckPassword accepts the old password")
	}

	if !strings.Contains(logs.lines(), "password changed: all sessions ended") {
		t.Errorf("the password change was not logged: %q", logs.lines())
	}
	for _, secret := range []string{passwordA, passwordB, settings.PasswordFingerprint.String} {
		if strings.Contains(logs.lines(), secret) {
			t.Errorf("a log line holds %q: %q", secret, logs.lines())
		}
	}
}

// TestThrottle proves AC-7: the per-IP limit, the global limit, the wait
// rounded up and the window that frees an IP again.
func TestThrottle(t *testing.T) {
	ip := func(s string) netip.Addr { return netip.MustParseAddr(s) }

	// attackers are the source addresses of the global-limit cases: five of them
	// keep the per-IP count of each one below its limit until the sixth IP
	// joins.
	attackers := []netip.Addr{
		ip("203.0.113.1"),
		ip("203.0.113.2"),
		ip("203.0.113.3"),
		ip("203.0.113.4"),
		ip("203.0.113.5"),
		ip("203.0.113.6"),
	}

	t.Run("below the limit is not blocked", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)

		for range 4 {
			throttle.Fail(ip("203.0.113.7"))
		}

		if seconds, blocked := throttle.Blocked(ip("203.0.113.7")); blocked {
			t.Fatalf("blocked after 4 failures: retryAfter %d", seconds)
		}
	})

	t.Run("per-IP limit rounds the wait up", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)

		for range 5 {
			throttle.Fail(ip("203.0.113.7"))
		}

		clk.Advance(5*time.Minute + 800*time.Millisecond)

		seconds, blocked := throttle.Blocked(ip("203.0.113.7"))
		if !blocked {
			t.Fatal("5 failures in the window do not block the IP")
		}
		// 15 min - 5 min 0.8 s = 599.2 s, rounded up to 600.
		if seconds != 600 {
			t.Errorf("retryAfterSeconds: got %d, want 600", seconds)
		}
	})

	t.Run("an IP is free again after the window", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)

		for range 5 {
			throttle.Fail(ip("203.0.113.7"))
		}

		clk.Advance(15 * time.Minute)

		if seconds, blocked := throttle.Blocked(ip("203.0.113.7")); blocked {
			t.Fatalf("blocked after the window: retryAfter %d", seconds)
		}
	})

	t.Run("global limit across six IPs", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)

		for _, attacker := range attackers {
			for range 5 {
				throttle.Fail(attacker)
			}
		}

		// A seventh IP has no failure of its own.
		seconds, blocked := throttle.Blocked(ip("198.51.100.9"))
		if !blocked {
			t.Fatal("30 failures in the window do not block a fresh IP")
		}
		if seconds != 900 {
			t.Errorf("retryAfterSeconds: got %d, want 900", seconds)
		}
	})

	t.Run("both limits take the later moment", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)

		// 25 failures at testNow from five IPs.
		for _, attacker := range attackers[:5] {
			for range 5 {
				throttle.Fail(attacker)
			}
		}

		// Five more, ten minutes later, all from one IP.
		clk.Advance(10 * time.Minute)

		target := ip("198.51.100.9")
		for range 5 {
			throttle.Fail(target)
		}

		// The IP hits its own limit 900 s from the last failure; the global
		// limit is older, so the longer wait wins.
		seconds, blocked := throttle.Blocked(target)
		if !blocked {
			t.Fatal("both limits hit but the IP is not blocked")
		}
		if seconds != 900 {
			t.Errorf("retryAfterSeconds: got %d, want 900", seconds)
		}
	})
}

// TestSessionCookie proves AC-8: the Secure flag follows HTTPS, and both
// cookies carry the attributes of A-8 in the order the contract shows.
func TestSessionCookie(t *testing.T) {
	clk := clock.NewFake(testNow)
	svc, handle := newTestService(t, clk, "owner-password", slog.New(slog.DiscardHandler))

	settings, err := store.New(handle.DB).GetSettings(t.Context())
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}

	name := "mj_session_" + settings.InstanceID
	if got := svc.CookieName(); got != name {
		t.Fatalf("CookieName: got %q, want %q", got, name)
	}

	tests := []struct {
		name   string
		got    string
		want   string
		secure bool
	}{
		{
			name: "session over HTTP",
			got:  svc.SessionCookie("token", false).String(),
			want: name + "=token; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax",
		},
		{
			name: "session over HTTPS",
			got:  svc.SessionCookie("token", true).String(),
			want: name + "=token; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax",
		},
		{
			name: "clear over HTTP",
			got:  svc.ClearCookie(false).String(),
			want: name + "=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("cookie:\n got %q\nwant %q", tt.got, tt.want)
			}
		})
	}

	if got := svc.ClearCookie(true).String(); !strings.Contains(got, "; Secure;") {
		t.Errorf("clear cookie over HTTPS: got %q, want a Secure attribute", got)
	}
}

// TestCleanupExpired proves AC-8: only the rows that expired at or before now
// are deleted.
func TestCleanupExpired(t *testing.T) {
	ctx := t.Context()
	clk := clock.NewFake(testNow)
	svc, handle := newTestService(t, clk, "owner-password", slog.New(slog.DiscardHandler))

	now := clk.Now().UnixMilli()
	queries := store.New(handle.DB)

	rows := []struct {
		token  []byte
		expiry int64
	}{
		{token: []byte("expired"), expiry: now - 1},
		{token: []byte("expiring now"), expiry: now},
		{token: []byte("valid"), expiry: now + 1},
	}

	for _, row := range rows {
		if err := queries.InsertSession(ctx, store.InsertSessionParams{
			TokenHash:  row.token,
			CreatedAt:  now,
			LastSeenAt: now,
			ExpiresAt:  row.expiry,
		}); err != nil {
			t.Fatalf("InsertSession %q: %v", row.token, err)
		}
	}

	deleted, err := svc.CleanupExpired(ctx)
	if err != nil {
		t.Fatalf("CleanupExpired: %v", err)
	}
	if deleted != 2 {
		t.Errorf("deleted: got %d, want 2", deleted)
	}
	if got := sessionRows(t, handle); got != 1 {
		t.Errorf("rows left: got %d, want 1", got)
	}
	if _, err := queries.GetSessionByTokenHash(ctx, []byte("valid")); err != nil {
		t.Errorf("the valid session is gone: %v", err)
	}
}

// TestRunCleanupStopsOnCancel proves AC-8: RunCleanup cleans at start and
// returns when its context is cancelled, which is what Serve waits for.
func TestRunCleanupStopsOnCancel(t *testing.T) {
	clk := clock.NewFake(testNow)
	svc, handle := newTestService(t, clk, "owner-password", slog.New(slog.DiscardHandler))

	now := clk.Now().UnixMilli()
	if err := store.New(handle.DB).InsertSession(t.Context(), store.InsertSessionParams{
		TokenHash:  []byte("expired"),
		CreatedAt:  now - 1,
		LastSeenAt: now - 1,
		ExpiresAt:  now - 1,
	}); err != nil {
		t.Fatalf("InsertSession: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		svc.RunCleanup(ctx)
		close(done)
	}()

	waitForRows(t, handle, 0)

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RunCleanup did not return after its context was cancelled")
	}
}

// waitForRows waits until the sessions table holds want rows. It polls at most
// 400 times, which is longer than the start cleanup of RunCleanup can take
// without holding the test forever.
func waitForRows(t *testing.T, handle *db.Handle, want int) {
	t.Helper()

	for range 400 {
		if sessionRows(t, handle) == want {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatalf("sessions: got %d, want %d", sessionRows(t, handle), want)
}
