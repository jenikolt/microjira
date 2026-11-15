// handler.go builds the root HTTP handler of the Instance.
package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/auth"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/httpapi"
	mcpserver "microjira/internal/mcp"
	"microjira/internal/security"
	"microjira/internal/spa"
	"microjira/web"
)

// HandlerDeps are the dependencies of the root handler. 005 to 007 add routes
// and layers inside NewHandler; Services carries what Serve started first.
type HandlerDeps struct {
	Config   config.Config
	DB       *sql.DB
	Clock    clock.Clock
	Logger   *slog.Logger
	Version  string
	Services Services
}

// NewHandler builds the one ServeMux of the process and wraps it in the
// middleware layers of A-8, outermost first: request log, security headers,
// client address, CSRF, mux. Serve and every test build the handler only
// through this function.
func NewHandler(d HandlerDeps) http.Handler {
	// 081: the /api/v1 pipeline is built once and shared. The browser reaches it
	// through the session middleware; the MCP tools of /mcp call it in-process
	// below that check (mcp.md 3). LimitUploadBody sits outside the request
	// validator of 006, so a huge upload is a 413 before any part is parsed
	// (A-12).
	api := httpapi.LimitUploadBody(newAPIHandler(newAPIServer(d)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", d.healthz)
	mux.HandleFunc("/api/", apiNotFound)
	mux.Handle("/api/v1/", security.RequireBodyMediaType(unsupportedMediaType)(
		auth.Middleware(d.Services.Auth, unauthorized)(api)))
	// /mcp is outside /api/v1 and outside the OpenAPI contract; its bearer check,
	// body limit and tools live in internal/mcp (mcp.md 1, 2).
	mux.Handle("/mcp", mcpserver.New(mcpserver.Deps{
		API:     api,
		Auth:    d.Services.Auth,
		Logger:  d.Logger,
		Version: d.Version,
	}))
	// A client looks here for OAuth metadata after a 401; an SPA answer would be
	// HTML (mcp.md 1).
	mux.HandleFunc("/.well-known/", wellKnownNotFound)
	// The SPA is the least specific pattern, so /healthz, /api/ and the routes
	// of 006 stay in front of it (A-3, A-7). It is registered without a method
	// because `GET /` next to `/api/` would panic in Go 1.22+.
	mux.Handle("/", spa.Handler(web.DistFS()))

	handler := d.Services.CSRF.Handler(mux)
	handler = security.ClientInfo(d.Services.Proxies)(handler)
	handler = security.Headers(handler)

	return withRequestLog(handler, d.Clock, d.Logger)
}

// unsupportedMediaType answers a body that a request which changes state may
// not carry (A-8, 415 unsupported_media_type).
func unsupportedMediaType(w http.ResponseWriter, r *http.Request) {
	httpapi.WriteProblem(w, r, httpapi.NewError(http.StatusUnsupportedMediaType, apigen.ErrorCodeUnsupportedMediaType))
}

// unauthorized is the 401 of every /api/v1 request without a valid session
// (A-8). Only POST /api/v1/auth/login passes the session check.
func unauthorized(w http.ResponseWriter, r *http.Request) {
	httpapi.WriteProblem(w, r, httpapi.ErrUnauthorized)
}

// newAPIServer builds the strict server of /api/v1. Serve and every test build
// it only through NewHandler, so the MCP tools and the browser share one
// instance (mcp.md 3).
func newAPIServer(d HandlerDeps) *httpapi.Server {
	server := httpapi.New(httpapi.Deps{
		DB:          d.DB,
		Clock:       d.Clock,
		Version:     d.Version,
		Auth:        d.Services.Auth,
		CSRF:        d.Services.CSRF,
		Telegram:    d.Services.Telegram,
		Attachments: d.Services.Attachments,
		Backup:      d.Services.Backup,
		Logger:      d.Logger,
	})

	// 026: the two Reminder buttons apply through the same Task logic as the
	// API. internal/telegram never imports internal/httpapi, so the one place
	// both exist wires the service to the server.
	if d.Services.Telegram != nil {
		d.Services.Telegram.SetTaskActions(server)
	}

	return server
}

// newAPIHandler builds the /api/v1 pipeline of A-7 and panics on its error: the
// only cause is an unreadable embedded spec, which is a broken build.
func newAPIHandler(server *httpapi.Server) http.Handler {
	handler, err := httpapi.NewHandler(server)
	if err != nil {
		panic(fmt.Sprintf("app: build the API handler: %v", err))
	}

	return handler
}

// wellKnownNotFound answers every /.well-known/ path with a 404 Problem: an MCP
// client may look there for OAuth metadata after a 401 and must not read the
// SPA document (mcp.md 1).
func wellKnownNotFound(w http.ResponseWriter, r *http.Request) {
	httpapi.WriteProblem(w, r, httpapi.NotFound())
}

// healthz answers 200 with the version after one SELECT 1 through the
// database, or 503 with a Problem when the check fails (A-17).
func (d HandlerDeps) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthzTimeout)
	defer cancel()

	var one int
	if err := d.DB.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		d.Logger.Warn("healthz: database check failed", "err", err)
		// One writer makes every Problem (A-7), including the one /healthz sends
		// when its database check fails.
		httpapi.WriteProblem(w, r, httpapi.NewError(http.StatusServiceUnavailable, apigen.ErrorCodeInternal))

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(healthzResponse{Status: "ok", Version: d.Version}); err != nil {
		d.Logger.Warn("healthz response", "error", err)
	}
}

// healthzTimeout bounds the SELECT 1 of healthz (A-17).
const healthzTimeout = 2 * time.Second

// healthzResponse is the body of GET /healthz, which is outside api/openapi.yaml.
type healthzResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// apiNotFound answers every unmatched /api/ path with a 404 Problem (A-7).
func apiNotFound(w http.ResponseWriter, r *http.Request) {
	httpapi.WriteProblem(w, r, httpapi.NotFound())
}
