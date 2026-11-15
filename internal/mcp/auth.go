// auth.go is the Agent token check of /mcp and the log metadata the endpoint
// adds to the access log (mcp.md 2, A-8): bearer only, the login throttle, the
// minute stamp and never a token or an argument in a log line.
package mcp

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
	"sync"

	"microjira/internal/apigen"
	"microjira/internal/httpapi"
	"microjira/internal/security"
)

// bearerPrefix opens the one header /mcp accepts.
const bearerPrefix = "Bearer "

// requireAgentToken answers every request without a valid Agent token with the
// 401 Problem of mcp.md 2 and every request of a throttled client IP with the
// 429, both before the go-sdk sees the body. A valid token trusts its client IP,
// as a completed login does, and stamps last_used_at at most once a minute.
func (e *endpoint) requireAgentToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := security.ClientFromContext(r.Context())

		if retryAfter, blocked := e.auth.Throttle().Blocked(client.IP); blocked {
			httpapi.WriteProblem(w, r, httpapi.TooManyAttempts(retryAfter))

			return
		}

		value, ok := bearerValue(r)
		if !ok {
			e.unauthorized(w, r, client.IP)

			return
		}

		token, valid, err := e.auth.VerifyAgentToken(r.Context(), value)
		if err != nil {
			e.logger.ErrorContext(r.Context(), "Agent token check failed", "err", err)
			httpapi.WriteProblem(w, r, httpapi.NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal))

			return
		}

		if !valid {
			e.unauthorized(w, r, client.IP)

			return
		}

		e.auth.Throttle().Trust(client.IP)

		if err := e.auth.TouchAgentToken(r.Context(), token.ID); err != nil {
			e.logger.WarnContext(r.Context(), "Agent token touch failed", "err", err)
		}

		if meta := LogMetaFromContext(r.Context()); meta != nil {
			meta.RecordAgentToken(token.ID)
		}

		next.ServeHTTP(w, r)
	})
}

// unauthorized answers one failed check and counts it as a login failure of the
// client IP (mcp.md 2). The header is the plain `Bearer` challenge a client
// reads before it looks for OAuth metadata.
func (e *endpoint) unauthorized(w http.ResponseWriter, r *http.Request, ip netip.Addr) {
	e.auth.Throttle().Fail(ip)

	w.Header().Set("WWW-Authenticate", "Bearer")
	httpapi.WriteProblem(w, r, httpapi.ErrUnauthorized)
}

// bearerValue reads the one header /mcp accepts: `Bearer ` and a non-empty
// value. A missing header, another scheme and an empty value are all the 401.
func bearerValue(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")

	value, ok := strings.CutPrefix(header, bearerPrefix)
	if !ok || value == "" || strings.ContainsAny(value, " \t") {
		return "", false
	}

	return value, true
}

// LogMeta is the part of the /mcp access log record only the endpoint knows:
// the Agent token that authenticated the request and, for a tool call, the tool
// name. The outer access log of internal/app creates it, puts it into the
// request context and reads it once the handler returned; the values are read
// and written under a mutex because the go-sdk may dispatch the call in another
// goroutine.
type LogMeta struct {
	mu       sync.Mutex
	tokenID  int64
	toolName string
}

// NewLogMeta returns empty metadata for one request.
func NewLogMeta() *LogMeta {
	return &LogMeta{}
}

// logMetaKey is the context key of the LogMeta; unexported on purpose.
type logMetaKey struct{}

// WithLogMeta stores meta in ctx for the layers of the endpoint.
func WithLogMeta(ctx context.Context, meta *LogMeta) context.Context {
	return context.WithValue(ctx, logMetaKey{}, meta)
}

// LogMetaFromContext returns the LogMeta of the request, or nil when the
// endpoint runs without the access log of internal/app.
func LogMetaFromContext(ctx context.Context) *LogMeta {
	meta, _ := ctx.Value(logMetaKey{}).(*LogMeta)

	return meta
}

// RecordAgentToken names the Agent token that authenticated the request.
func (m *LogMeta) RecordAgentToken(id int64) {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.tokenID = id
}

// RecordTool names the tool of a tools/call. It takes the registered name only,
// never an argument (mcp.md 2).
func (m *LogMeta) RecordTool(name string) {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.toolName = name
}

// Fields returns the recorded token id and tool name; zero and "" mean "not
// recorded".
func (m *LogMeta) Fields() (int64, string) {
	if m == nil {
		return 0, ""
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	return m.tokenID, m.toolName
}

// recordToolName records the validated tool name in the request context's log
// metadata.
func recordToolName(ctx context.Context, name string) {
	LogMetaFromContext(ctx).RecordTool(name)
}
