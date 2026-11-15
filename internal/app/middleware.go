// middleware.go holds the request id and the access log (A-17).
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"

	"microjira/internal/clock"
	mcpserver "microjira/internal/mcp"
)

// requestIDLength is the length of a generated X-Request-Id.
const requestIDLength = 16

// requestIDKey is the context key of the request id; unexported on purpose.
type requestIDKey struct{}

// withRequestLog is the outermost layer of the handler: it sets X-Request-Id and
// writes one log record per request after the inner handler returns (A-17). The
// MCP endpoint records the Agent token and the tool name in the request
// metadata this layer owns, so the record carries them without a second line
// (mcp.md 2).
func withRequestLog(next http.Handler, clk clock.Clock, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := requestID(r.Header.Get("X-Request-Id"))
		w.Header().Set("X-Request-Id", id)

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		meta := mcpserver.NewLogMeta()
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = mcpserver.WithLogMeta(ctx, meta)
		start := clk.Now()
		next.ServeHTTP(rec, r.WithContext(ctx))
		elapsed := clk.Now().Sub(start)

		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", elapsed.Milliseconds(),
			"request_id", id,
		}

		if tokenID, toolName := meta.Fields(); tokenID != 0 || toolName != "" {
			if tokenID != 0 {
				attrs = append(attrs, "agentTokenId", tokenID)
			}

			if toolName != "" {
				attrs = append(attrs, "toolName", toolName)
			}
		}

		logger.Info("http request", attrs...)
	})
}

// requestID keeps an incoming id that is 1 to 128 bytes of 0x21 to 0x7E, and
// generates 16 random bytes as 32 lower-case hex characters otherwise (A-17).
func requestID(incoming string) string {
	if validRequestID(incoming) {
		return incoming
	}

	var buf [requestIDLength]byte
	// crypto/rand.Read fills buf entirely and returns no error.
	_, _ = rand.Read(buf[:])

	return hex.EncodeToString(buf[:])
}

// validRequestID reports whether id is 1 to 128 bytes of printable ASCII.
func validRequestID(id string) bool {
	if len(id) < 1 || len(id) > 128 {
		return false
	}

	for i := range len(id) {
		if id[i] < 0x21 || id[i] > 0x7E {
			return false
		}
	}

	return true
}

// statusRecorder records the status the inner handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

// WriteHeader records the first status and passes it on.
func (r *statusRecorder) WriteHeader(status int) {
	r.record(status)
	r.ResponseWriter.WriteHeader(status)
}

// Write records an implicit 200 and passes the body on.
func (r *statusRecorder) Write(b []byte) (int, error) {
	r.record(http.StatusOK)

	return r.ResponseWriter.Write(b)
}

// Unwrap returns the wrapped writer so http.NewResponseController keeps working
// through it (027 flushes and hijacks through this layer).
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *statusRecorder) record(status int) {
	if !r.wrote {
		r.status = status
		r.wrote = true
	}
}
