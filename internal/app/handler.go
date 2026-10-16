// handler.go builds the root HTTP handler of the Instance.
package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/spa"
	"microjira/web"
)

// HandlerDeps are the dependencies of the root handler. 005 to 007 add routes
// and layers inside NewHandler.
type HandlerDeps struct {
	Config  config.Config
	DB      *sql.DB
	Clock   clock.Clock
	Logger  *slog.Logger
	Version string
}

// NewHandler builds the one ServeMux of the process and wraps it in the request
// log. Serve and every test build the handler only through this function.
func NewHandler(d HandlerDeps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", d.healthz)
	mux.HandleFunc("/api/", apiNotFound)
	// The SPA is the least specific pattern, so /healthz, /api/ and the routes
	// of 006 stay in front of it (A-3, A-7). It is registered without a method
	// because `GET /` next to `/api/` would panic in Go 1.22+.
	mux.Handle("/", spa.Handler(web.DistFS()))

	return withRequestLog(mux, d.Clock, d.Logger)
}

// healthz answers 200 with the version after one SELECT 1 through the
// database, or 503 with a Problem when the check fails (A-17).
func (d HandlerDeps) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthzTimeout)
	defer cancel()

	var one int
	if err := d.DB.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		d.Logger.Warn("healthz: database check failed", "err", err)
		writeProblem(w, http.StatusServiceUnavailable, "internal")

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
func apiNotFound(w http.ResponseWriter, _ *http.Request) {
	writeProblem(w, http.StatusNotFound, "not_found")
}

// writeProblem writes an RFC 9457 Problem (A-7). 006 replaces it with
// httpapi.WriteProblem.
func writeProblem(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	body := problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   code,
	}
	_ = json.NewEncoder(w).Encode(body)
}

// problem is the RFC 9457 body of A-7.
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Code   string `json:"code"`
}
