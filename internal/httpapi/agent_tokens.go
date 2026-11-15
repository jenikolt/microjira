// agent_tokens.go implements the three cookie-only operations of P-30 that
// manage the Agent tokens of the MCP endpoint: the list, the create with its
// one-time value, and the revoke. It is the only place the Owner sees a value;
// every other answer carries the metadata of the row alone.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/auth"
	"microjira/internal/db/store"
)

// agentTokenNameMaxLength is the 1–100 code point limit of P-30.
const agentTokenNameMaxLength = 100

// ListAgentTokens answers GET /api/v1/agent-tokens (P-30) in creation order,
// without a value; an Instance without an Agent token answers `[]`, never
// `null` (A-7).
func (s *Server) ListAgentTokens(ctx context.Context, _ apigen.ListAgentTokensRequestObject) (apigen.ListAgentTokensResponseObject, error) {
	rows, err := s.auth.ListAgentTokens(ctx)
	if err != nil {
		return nil, s.agentTokensError(ctx, err)
	}

	return apigen.ListAgentTokens200JSONResponse(toAPIAgentTokens(rows)), nil
}

// CreateAgentToken answers POST /api/v1/agent-tokens (P-30): the name is
// trimmed and 1 to 100 code points, a name another Agent token holds ignoring
// case is 409 `name_taken`, the 21st token is 409 `too_many_agent_tokens`. The
// answer is the row and the only copy of the value.
func (s *Server) CreateAgentToken(ctx context.Context, request apigen.CreateAgentTokenRequestObject) (apigen.CreateAgentTokenResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	}

	name := strings.TrimSpace(request.Body.Name)

	fields := make(map[string]apigen.FieldCode)

	switch count := utf8.RuneCountInString(name); {
	case count == 0:
		fields["name"] = apigen.FieldCodeRequired
	case count > agentTokenNameMaxLength:
		fields["name"] = apigen.FieldCodeTooLong
	}

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	created, value, err := s.auth.CreateAgentToken(ctx, name)
	if err != nil {
		return nil, s.agentTokensError(ctx, err)
	}

	return apigen.CreateAgentToken201JSONResponse{
		Token: toAPIAgentToken(created),
		Value: value,
	}, nil
}

// RevokeAgentToken answers DELETE /api/v1/agent-tokens/{tokenId} (P-30) with
// 204; an unknown id is the 404 of A-7.
func (s *Server) RevokeAgentToken(ctx context.Context, request apigen.RevokeAgentTokenRequestObject) (apigen.RevokeAgentTokenResponseObject, error) {
	deleted, err := s.auth.RevokeAgentToken(ctx, request.TokenId)
	if err != nil {
		return nil, s.agentTokensError(ctx, err)
	}

	if !deleted {
		return nil, NotFound()
	}

	return apigen.RevokeAgentToken204Response{}, nil
}

// agentTokensError maps err to the API error of an Agent token operation: the
// *Error a handler already built, the two P-30 conflicts of internal/auth, and
// anything else as a logged 500 that carries no database details.
func (s *Server) agentTokensError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	switch {
	case errors.Is(err, auth.ErrAgentTokenNameTaken):
		return Conflict(apigen.ErrorCodeNameTaken)
	case errors.Is(err, auth.ErrTooManyAgentTokens):
		return Conflict(apigen.ErrorCodeTooManyAgentTokens)
	}

	slog.ErrorContext(ctx, "agent tokens failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}

// toAPIAgentToken maps one row to the API schema of M/4; a NULL last_used_at
// becomes `null` (A-7).
func toAPIAgentToken(row store.AgentToken) apigen.AgentToken {
	token := apigen.AgentToken{
		Id:        row.ID,
		Name:      row.Name,
		CreatedAt: row.CreatedAt,
	}

	if row.LastUsedAt.Valid {
		lastUsedAt := row.LastUsedAt.Int64
		token.LastUsedAt = &lastUsedAt
	}

	return token
}

// toAPIAgentTokens maps a list; the answer is make'd, never nil (A-7).
func toAPIAgentTokens(rows []store.AgentToken) []apigen.AgentToken {
	tokens := make([]apigen.AgentToken, 0, len(rows))

	for _, row := range rows {
		tokens = append(tokens, toAPIAgentToken(row))
	}

	return tokens
}
