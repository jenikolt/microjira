// handler.go builds the root HTTP handler of the Instance.
package app

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"microjira/internal/clock"
	"microjira/internal/config"
)

// HandlerDeps are the dependencies of the root handler. 002 adds DB, 005 to 007
// add routes and layers inside NewHandler.
type HandlerDeps struct {
	Config  config.Config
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

	return withRequestLog(mux, d.Clock, d.Logger)
}

// healthz answers 200 with the version (A-17). 002 adds the SELECT 1 check and
// the 503 answer.
func (d HandlerDeps) healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(healthzResponse{Status: "ok", Version: d.Version}); err != nil {
		d.Logger.Warn("healthz response", "error", err)
	}
}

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
