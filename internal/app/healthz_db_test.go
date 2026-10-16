package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"microjira/internal/clock"
	"microjira/internal/config"
)

// TestHealthzDatabase proves the SELECT 1 check of GET /healthz (A-17).
func TestHealthzDatabase(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		h := newTestHandler(t)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
			t.Fatalf("Content-Type: got %q, want %q", got, want)
		}

		var body struct {
			Status  string `json:"status"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body %q: %v", rec.Body.String(), err)
		}
		if body.Status != "ok" {
			t.Fatalf("status field: got %q, want %q", body.Status, "ok")
		}
	})

	t.Run("database_down", func(t *testing.T) {
		handle := newTestDB(t)

		h := NewHandler(HandlerDeps{
			Config:  config.Config{},
			DB:      handle.DB,
			Clock:   clock.NewFake(testNow),
			Logger:  slog.New(slog.DiscardHandler),
			Version: "test",
		})

		if err := handle.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status: got %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/problem+json"; got != want {
			t.Fatalf("Content-Type: got %q, want %q", got, want)
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body %q: %v", rec.Body.String(), err)
		}

		want := map[string]any{
			"type":   "about:blank",
			"title":  "Service Unavailable",
			"status": float64(http.StatusServiceUnavailable),
			"code":   "internal",
		}
		if !reflect.DeepEqual(body, want) {
			t.Fatalf("body: got %v, want %v", body, want)
		}
	})
}
