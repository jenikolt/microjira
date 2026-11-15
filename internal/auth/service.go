// service.go holds the one auth.Service of an Instance: the password
// fingerprint, the sessions, the cookies and the daily cleanup (A-8).
package auth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db/store"
)

// Session rules of A-8 and P-17, in milliseconds or seconds as the column and
// the cookie take them.
const (
	// sessionTokenBytes is the length of a session token; the cookie value is
	// its 43-character base64url form.
	sessionTokenBytes = 32
	// sessionLifetime is the 30 days of P-17 in milliseconds.
	sessionLifetime = int64(30 * 24 * 60 * 60 * 1000)
	// sessionTouchInterval is the hour after which a request may slide the
	// session again.
	sessionTouchInterval = int64(60 * 60 * 1000)
	// cleanupInterval is how often expired sessions are deleted (A-8, daily).
	cleanupInterval = 24 * time.Hour
)

// Session is one row of the sessions table as the handlers see it. The zero
// Session means "no session": Validate returns it for a cookie it does not
// accept.
type Session struct {
	ID int64
}

// Service owns the password check, the sessions and the login throttle of one
// Instance.
type Service struct {
	q           *store.Queries
	db          *sql.DB
	clk         clock.Clock
	logger      *slog.Logger
	throttle    *Throttle
	salt        []byte
	fingerprint []byte
	cookieName  string
}

// New builds the Service of one Instance: it reads the settings row, computes
// the fingerprint of the configured password and, when the stored one is NULL
// or different, stores the new one in one transaction that deletes every
// session (A-8, P-17).
func New(ctx context.Context, q *store.Queries, db *sql.DB, clk clock.Clock, password string, logger *slog.Logger) (*Service, error) {
	settings, err := q.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}

	svc := &Service{
		q:           q,
		db:          db,
		clk:         clk,
		logger:      logger,
		throttle:    NewThrottle(clk),
		salt:        settings.PasswordSalt,
		fingerprint: Fingerprint(password, settings.PasswordSalt),
		cookieName:  cookieName(settings.InstanceID),
	}

	stored := settings.PasswordFingerprint.String
	current := base64.StdEncoding.EncodeToString(svc.fingerprint)

	if settings.PasswordFingerprint.Valid && stored == current {
		return svc, nil
	}

	if err := svc.storeFingerprint(ctx, current); err != nil {
		return nil, err
	}

	if settings.PasswordFingerprint.Valid {
		// Only a real change is worth a log line; the first start is not one.
		logger.InfoContext(ctx, "password changed: all sessions ended")
	}

	return svc, nil
}

// storeFingerprint writes the new fingerprint and ends every session in one
// transaction: a changed password must not leave an old session behind (A-8).
func (s *Service) storeFingerprint(ctx context.Context, fingerprint string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	queries := s.q.WithTx(tx)

	if err := queries.UpdatePasswordFingerprint(ctx, store.UpdatePasswordFingerprintParams{
		PasswordFingerprint: sql.NullString{String: fingerprint, Valid: true},
		UpdatedAt:           s.clk.Now().UnixMilli(),
	}); err != nil {
		return fmt.Errorf("update password fingerprint: %w", err)
	}

	if err := queries.DeleteAllSessions(ctx); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}

	// P-30: a changed password revokes every Agent token too, in the same
	// transaction as the sessions (A-8).
	if err := queries.DeleteAllAgentTokens(ctx); err != nil {
		return fmt.Errorf("delete Agent tokens: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// CheckPassword reports whether p is the Owner password. The comparison runs in
// constant time (A-8).
func (s *Service) CheckPassword(p string) bool {
	return subtle.ConstantTimeCompare(Fingerprint(p, s.salt), s.fingerprint) == 1
}

// Throttle returns the login throttle of the Instance (A-8).
func (s *Service) Throttle() *Throttle {
	return s.throttle
}

// CookieName is the name of the session cookie of this Instance:
// mj_session_<instance_id> (A-8).
func (s *Service) CookieName() string {
	return s.cookieName
}

// CreateSession inserts one session and returns its cookie value. The table
// holds only the SHA-256 of the 32 random bytes (A-8).
func (s *Service) CreateSession(ctx context.Context) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", fmt.Errorf("session token: %w", err)
	}

	now := s.clk.Now().UnixMilli()

	if err := s.q.InsertSession(ctx, store.InsertSessionParams{
		TokenHash:  hashToken(token),
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  now + sessionLifetime,
	}); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}

	return encodeToken(token), nil
}

// Validate turns a cookie value into the Session it names. It returns the zero
// Session when the value is not base64url, is not 32 bytes, is unknown or has
// expired; needsTouch reports that the session must slide (A-8).
func (s *Service) Validate(ctx context.Context, cookieValue string) (session Session, needsTouch bool, err error) {
	token, err := decodeToken(cookieValue)
	if err != nil || len(token) != sessionTokenBytes {
		return Session{}, false, nil
	}

	row, err := s.q.GetSessionByTokenHash(ctx, hashToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("read session: %w", err)
	}

	now := s.clk.Now().UnixMilli()
	if row.ExpiresAt <= now {
		return Session{}, false, nil
	}

	return Session{ID: row.ID}, now-row.LastSeenAt >= sessionTouchInterval, nil
}

// Touch slides one session to now and thirty days from now (A-8).
func (s *Service) Touch(ctx context.Context, id int64) error {
	now := s.clk.Now().UnixMilli()

	if err := s.q.TouchSession(ctx, store.TouchSessionParams{
		LastSeenAt: now,
		ExpiresAt:  now + sessionLifetime,
		ID:         id,
	}); err != nil {
		return fmt.Errorf("touch session: %w", err)
	}

	return nil
}

// DeleteSession ends one session (logout).
func (s *Service) DeleteSession(ctx context.Context, id int64) error {
	if err := s.q.DeleteSession(ctx, id); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// DeleteAll ends every session of the Instance (logoutAll, P-18).
func (s *Service) DeleteAll(ctx context.Context) error {
	if err := s.q.DeleteAllSessions(ctx); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}

	return nil
}

// SessionCookie is the session cookie of P-17: 30 days, HttpOnly, SameSite=Lax
// and Secure only over HTTPS (A-8).
func (s *Service) SessionCookie(token string, https bool) *http.Cookie {
	return &http.Cookie{
		Name:     s.cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionLifetime / 1000),
		HttpOnly: true,
		Secure:   https,
		SameSite: http.SameSiteLaxMode,
	}
}

// ClearCookie is the cookie that deletes the session cookie in the browser: an
// empty value and Max-Age 0, which Go writes as `Max-Age=0` (A-8).
func (s *Service) ClearCookie(https bool) *http.Cookie {
	return &http.Cookie{
		Name:     s.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   https,
		SameSite: http.SameSiteLaxMode,
	}
}

// CleanupExpired deletes the sessions that expired at or before now and returns
// how many rows it removed.
func (s *Service) CleanupExpired(ctx context.Context) (int64, error) {
	deleted, err := s.q.DeleteExpiredSessions(ctx, s.clk.Now().UnixMilli())
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}

	return deleted, nil
}

// RunCleanup calls CleanupExpired once at start and then every 24 hours until
// ctx ends, and then returns: Serve waits for it before it closes the database
// (A-6, A-8). A failing cleanup is logged and never ends the loop.
func (s *Service) RunCleanup(ctx context.Context) {
	s.cleanupOnce(ctx)

	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.cleanupOnce(ctx)
		}
	}
}

// cleanupOnce runs one cleanup and logs its outcome; a deleted-count of zero
// stays silent.
func (s *Service) cleanupOnce(ctx context.Context) {
	deleted, err := s.CleanupExpired(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "session cleanup failed", "err", err)

		return
	}

	if deleted > 0 {
		s.logger.InfoContext(ctx, "expired sessions deleted", "count", deleted)
	}
}

// cookieName is the A-8 cookie name of an Instance.
func cookieName(instanceID string) string {
	return "mj_session_" + instanceID
}
