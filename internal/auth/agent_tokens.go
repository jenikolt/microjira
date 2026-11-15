// agent_tokens.go owns the Agent tokens of P-30 and ADR 0009: the one-time
// value, its SHA-256, the list, the revoke and the two checks the MCP endpoint
// of internal/mcp calls. After CreateAgentToken returns the value, no other
// function of this package ever sees it again (A-8).
package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"microjira/internal/db/store"
)

// Agent token rules of P-30 and mcp.md 2.
const (
	// AgentTokenPrefix opens every Agent token value (A-8).
	AgentTokenPrefix = "mj_"
	// agentTokenBytes is the 32 random bytes after the prefix; their base64url
	// form is 43 characters.
	agentTokenBytes = 32
	// agentTokenMaxCount is the most Agent tokens one Instance holds (P-30).
	agentTokenMaxCount = 20
	// agentTokenTouchInterval is the minute after which a request may write
	// last_used_at again (mcp.md 2).
	agentTokenTouchInterval = int64(60 * 1000)
)

var (
	// ErrAgentTokenNameTaken reports a name another Agent token already holds,
	// ignoring case (P-30).
	ErrAgentTokenNameTaken = errors.New("auth: an Agent token holds the name")
	// ErrTooManyAgentTokens reports the 20-token limit of P-30.
	ErrTooManyAgentTokens = errors.New("auth: the Instance holds 20 Agent tokens")
)

// CreateAgentToken inserts one Agent token and answers the row and the only
// copy of its value, `mj_` + base64url of 32 random bytes. The count check, the
// name uniqueness and the insert share one immediate transaction, so
// concurrent creates cannot pass the 20-token limit (P-30, A-6).
func (s *Service) CreateAgentToken(ctx context.Context, name string) (store.AgentToken, string, error) {
	token, err := newToken()
	if err != nil {
		return store.AgentToken{}, "", fmt.Errorf("agent token: %w", err)
	}

	var created store.AgentToken

	err = s.inAgentTokenTx(ctx, func(q *store.Queries) error {
		count, err := q.CountAgentTokens(ctx)
		if err != nil {
			return fmt.Errorf("count Agent tokens: %w", err)
		}

		if count >= agentTokenMaxCount {
			return ErrTooManyAgentTokens
		}

		created, err = q.InsertAgentToken(ctx, store.InsertAgentTokenParams{
			Name:      strings.TrimSpace(name),
			NameKey:   agentTokenNameKey(name),
			TokenHash: hashToken(token),
			CreatedAt: s.clk.Now().UnixMilli(),
		})
		if err != nil {
			if isUniqueViolation(err) {
				return ErrAgentTokenNameTaken
			}

			return fmt.Errorf("insert Agent token: %w", err)
		}

		return nil
	})
	if err != nil {
		return store.AgentToken{}, "", err
	}

	return created, AgentTokenPrefix + encodeToken(token), nil
}

// ListAgentTokens answers every Agent token in creation order, without a value
// (P-30).
func (s *Service) ListAgentTokens(ctx context.Context) ([]store.AgentToken, error) {
	rows, err := s.q.ListAgentTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("list Agent tokens: %w", err)
	}

	return rows, nil
}

// RevokeAgentToken deletes one Agent token and reports whether a row existed;
// an unknown id is not an error (P-30).
func (s *Service) RevokeAgentToken(ctx context.Context, id int64) (bool, error) {
	deleted, err := s.q.DeleteAgentToken(ctx, id)
	if err != nil {
		return false, fmt.Errorf("revoke Agent token: %w", err)
	}

	return deleted > 0, nil
}

// VerifyAgentToken turns a bearer value into the Agent token it names. It
// answers false for a value that is not `mj_` + base64url of 32 bytes and for
// an unknown one, so a malformed secret never reaches the database (A-8).
func (s *Service) VerifyAgentToken(ctx context.Context, value string) (store.AgentToken, bool, error) {
	token, ok := parseAgentToken(value)
	if !ok {
		return store.AgentToken{}, false, nil
	}

	row, err := s.q.GetAgentTokenByHash(ctx, hashToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		return store.AgentToken{}, false, nil
	}
	if err != nil {
		return store.AgentToken{}, false, fmt.Errorf("read Agent token: %w", err)
	}

	return row, true, nil
}

// TouchAgentToken writes last_used_at at most once a minute: the SQL keeps the
// row when the stored moment is younger than agentTokenTouchInterval
// (mcp.md 2).
func (s *Service) TouchAgentToken(ctx context.Context, id int64) error {
	now := s.clk.Now().UnixMilli()

	if err := s.q.TouchAgentToken(ctx, store.TouchAgentTokenParams{
		LastUsedAt:   sql.NullInt64{Int64: now, Valid: true},
		ID:           id,
		LastUsedAt_2: sql.NullInt64{Int64: now - agentTokenTouchInterval, Valid: true},
	}); err != nil {
		return fmt.Errorf("touch Agent token: %w", err)
	}

	return nil
}

// inAgentTokenTx runs fn in one immediate transaction of the Instance database,
// the pattern of handler.writeTx for a service that owns no HTTP route (A-6).
func (s *Service) inAgentTokenTx(ctx context.Context, fn func(q *store.Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// agentTokenNameKey is the one normalized form of a name (data-model.md
// Conventions): strings.ToLower folds Cyrillic and SQLite lower() does not.
func agentTokenNameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// parseAgentToken accepts exactly the value CreateAgentToken returns; anything
// else is malformed and is treated like an unknown token (A-8).
func parseAgentToken(value string) ([]byte, bool) {
	if !strings.HasPrefix(value, AgentTokenPrefix) {
		return nil, false
	}

	token, err := decodeToken(strings.TrimPrefix(value, AgentTokenPrefix))
	if err != nil || len(token) != agentTokenBytes {
		return nil, false
	}

	return token, true
}

// isUniqueViolation reports the UNIQUE constraint of INSERT agent_tokens. The
// name check is inside the insert transaction (A-6), so this error is the only
// way a taken name_key reaches the caller; SQLite answers with the extended
// SQLITE_CONSTRAINT_UNIQUE code.
func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error

	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
