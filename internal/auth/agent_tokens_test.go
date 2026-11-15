// agent_tokens_test.go proves the Agent token rules of P-17, P-30 and A-8 on
// real SQLite: only the SHA-256 of the 32 random bytes is stored, verification
// accepts exactly a live token, touches are conditional, and password changes
// revoke tokens without making logout-all do so.
package auth_test

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"microjira/internal/auth"
	"microjira/internal/clock"
	"microjira/internal/db/store"
)

var agentTokenValuePattern = regexp.MustCompile(`^mj_[A-Za-z0-9_-]{43}$`)

// TestAgentTokenHashAndVerify proves that create returns the only copy of the
// secret, the database holds SHA-256 of the decoded bytes, malformed and
// unknown values fail closed, and revoke frees the name immediately.
func TestAgentTokenHashAndVerify(t *testing.T) {
	ctx := t.Context()
	clk := clock.NewFake(testNow)
	logs := &testLogger{}
	svc, handle := newTestService(t, clk, "owner-password", logs.logger())

	created, value, err := svc.CreateAgentToken(ctx, "  Claude Code  ")
	if err != nil {
		t.Fatalf("CreateAgentToken: %v", err)
	}

	if !agentTokenValuePattern.MatchString(value) {
		t.Fatalf("value = %q, want mj_ followed by 43 base64url characters", value)
	}
	if created.Name != "Claude Code" {
		t.Errorf("name = %q, want the trimmed name", created.Name)
	}
	if created.CreatedAt != testNow.UnixMilli() {
		t.Errorf("createdAt = %d, want %d", created.CreatedAt, testNow.UnixMilli())
	}
	if created.LastUsedAt.Valid {
		t.Errorf("lastUsedAt = %v, want NULL", created.LastUsedAt)
	}

	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(value, "mj_"))
	if err != nil {
		t.Fatalf("decode the returned value: %v", err)
	}
	if len(raw) != 32 {
		t.Fatalf("decoded secret length = %d, want 32", len(raw))
	}

	wantHash := sha256.Sum256(raw)
	if !bytes.Equal(created.TokenHash, wantHash[:]) {
		t.Errorf("returned token hash is not SHA-256 of the decoded 32 bytes")
	}

	var storedHash []byte
	var storedNameKey string
	if err := handle.DB.QueryRowContext(ctx,
		`SELECT token_hash, name_key FROM agent_tokens WHERE id = ?`, created.ID).
		Scan(&storedHash, &storedNameKey); err != nil {
		t.Fatalf("read the stored Agent token: %v", err)
	}
	if !bytes.Equal(storedHash, wantHash[:]) || len(storedHash) != sha256.Size {
		t.Errorf("stored token_hash has length %d and does not match SHA-256", len(storedHash))
	}
	if storedNameKey != "claude code" {
		t.Errorf("stored name_key = %q, want %q", storedNameKey, "claude code")
	}
	if bytes.Contains(storedHash, raw) || strings.Contains(string(storedHash), value) {
		t.Error("the database contains the token value instead of only its hash")
	}

	verified, ok, err := svc.VerifyAgentToken(ctx, value)
	if err != nil {
		t.Fatalf("VerifyAgentToken(valid): %v", err)
	}
	if !ok || verified.ID != created.ID {
		t.Errorf("VerifyAgentToken(valid) = (%+v, %v), want id %d, true", verified, ok, created.ID)
	}

	unknown := "mj_" + base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x5a}, 32))
	for _, malformed := range []string{"", "mj_", "not-a-token", "mj_***", unknown} {
		verified, ok, err := svc.VerifyAgentToken(ctx, malformed)
		if err != nil {
			t.Errorf("VerifyAgentToken(%q): unexpected error %v", malformed, err)
		}
		if ok || verified.ID != 0 {
			t.Errorf("VerifyAgentToken(%q) = (%+v, %v), want zero, false", malformed, verified, ok)
		}
	}

	deleted, err := svc.RevokeAgentToken(ctx, created.ID)
	if err != nil {
		t.Fatalf("RevokeAgentToken: %v", err)
	}
	if !deleted {
		t.Error("RevokeAgentToken reported no deleted row")
	}
	if _, ok, err := svc.VerifyAgentToken(ctx, value); err != nil || ok {
		t.Errorf("VerifyAgentToken after revoke = (ok %v, err %v), want false, nil", ok, err)
	}

	deleted, err = svc.RevokeAgentToken(ctx, created.ID)
	if err != nil {
		t.Fatalf("RevokeAgentToken(unknown): %v", err)
	}
	if deleted {
		t.Error("RevokeAgentToken reported an unknown id as deleted")
	}

	reused, _, err := svc.CreateAgentToken(ctx, "CLAUDE CODE")
	if err != nil {
		t.Fatalf("CreateAgentToken after revoke: %v", err)
	}
	if reused.ID == created.ID {
		t.Error("the recreated token unexpectedly reused the revoked row id")
	}

	if strings.Contains(logs.lines(), value) {
		t.Error("an Agent token value appeared in the log")
	}
}

// TestAgentTokenTouch proves the SQL condition: the first request writes now,
// another at +59 seconds does not write, and one at +60 seconds does.
func TestAgentTokenTouch(t *testing.T) {
	ctx := t.Context()
	clk := clock.NewFake(testNow)
	svc, handle := newTestService(t, clk, "owner-password", slog.New(slog.DiscardHandler))

	created, _, err := svc.CreateAgentToken(ctx, "Claude Code")
	if err != nil {
		t.Fatalf("CreateAgentToken: %v", err)
	}

	lastUsed := func() sql.NullInt64 {
		t.Helper()

		var value sql.NullInt64
		if err := handle.DB.QueryRowContext(ctx,
			`SELECT last_used_at FROM agent_tokens WHERE id = ?`, created.ID).Scan(&value); err != nil {
			t.Fatalf("read last_used_at: %v", err)
		}

		return value
	}

	if got := lastUsed(); got.Valid {
		t.Fatalf("last_used_at after create = %v, want NULL", got)
	}

	if err := svc.TouchAgentToken(ctx, created.ID); err != nil {
		t.Fatalf("TouchAgentToken(initial): %v", err)
	}
	if got := lastUsed(); !got.Valid || got.Int64 != testNow.UnixMilli() {
		t.Fatalf("last_used_at after the first touch = %v, want %d", got, testNow.UnixMilli())
	}

	clk.Advance(59 * time.Second)
	if err := svc.TouchAgentToken(ctx, created.ID); err != nil {
		t.Fatalf("TouchAgentToken(+59s): %v", err)
	}
	if got := lastUsed(); got.Int64 != testNow.UnixMilli() {
		t.Errorf("last_used_at at +59s = %v, want the original %d", got, testNow.UnixMilli())
	}

	clk.Advance(time.Second)
	if err := svc.TouchAgentToken(ctx, created.ID); err != nil {
		t.Fatalf("TouchAgentToken(+60s): %v", err)
	}
	if got := lastUsed(); got.Int64 != clk.Now().UnixMilli() {
		t.Errorf("last_used_at at +60s = %v, want %d", got, clk.Now().UnixMilli())
	}
}

// TestAgentTokenPasswordChangeAndDeleteAll proves P-17 and P-18 together:
// logout-all deletes sessions but preserves Agent tokens, while a restart with
// a changed password deletes both in the fingerprint transaction.
func TestAgentTokenPasswordChangeAndDeleteAll(t *testing.T) {
	ctx := t.Context()
	clk := clock.NewFake(testNow)
	handle := openTestDataDir(t, clk)
	queries := store.New(handle.DB)
	logger := slog.New(slog.DiscardHandler)

	first, err := auth.New(ctx, queries, handle.DB, clk, "owner-password-A", logger)
	if err != nil {
		t.Fatalf("auth.New(A): %v", err)
	}

	created, value, err := first.CreateAgentToken(ctx, "Codex")
	if err != nil {
		t.Fatalf("CreateAgentToken: %v", err)
	}
	sessionValue, err := first.CreateSession(ctx)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if sessionValue == "" {
		t.Fatal("CreateSession returned an empty value")
	}

	if err := first.DeleteAll(ctx); err != nil {
		t.Fatalf("DeleteAll: %v", err)
	}
	if got := sessionRows(t, handle); got != 0 {
		t.Errorf("sessions after DeleteAll = %d, want 0", got)
	}
	if verified, ok, err := first.VerifyAgentToken(ctx, value); err != nil || !ok || verified.ID != created.ID {
		t.Errorf("Agent token after DeleteAll = (%+v, %v, %v), want the live token", verified, ok, err)
	}

	// A fresh session makes the password-change assertion independent of the
	// DeleteAll assertion above.
	sessionValue, err = first.CreateSession(ctx)
	if err != nil {
		t.Fatalf("CreateSession before the password change: %v", err)
	}
	if sessionValue == "" {
		t.Fatal("CreateSession returned an empty value")
	}

	second, err := auth.New(ctx, queries, handle.DB, clk, "owner-password-B", logger)
	if err != nil {
		t.Fatalf("auth.New(B): %v", err)
	}

	if got := sessionRows(t, handle); got != 0 {
		t.Errorf("sessions after the password change = %d, want 0", got)
	}
	if session, _, err := second.Validate(ctx, sessionValue); err != nil || session.ID != 0 {
		t.Errorf("session after the password change = (%+v, %v), want zero, nil", session, err)
	}
	if _, ok, err := second.VerifyAgentToken(ctx, value); err != nil || ok {
		t.Errorf("Agent token after the password change = (ok %v, err %v), want false, nil", ok, err)
	}
	if tokens, err := second.ListAgentTokens(ctx); err != nil || len(tokens) != 0 {
		t.Errorf("ListAgentTokens after the password change = (%v, %v), want empty, nil", tokens, err)
	}
}
