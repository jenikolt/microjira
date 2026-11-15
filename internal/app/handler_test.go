package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
)

// newTestDB starts a data directory in a temp dir and closes it in cleanup.
func newTestDB(t *testing.T) *db.Handle {
	t.Helper()

	h, err := db.OpenDataDir(context.Background(), t.TempDir(), clock.NewFake(testNow), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	return h
}

// newTestHandler builds the root handler the way Serve does.
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	return NewHandler(testHandlerDeps(t, newTestDB(t), config.Config{}))
}

// testHandlerDeps builds the HandlerDeps of the root handler the way Serve
// does: the services first, then the handler with them.
func testHandlerDeps(t *testing.T, handle *db.Handle, cfg config.Config) HandlerDeps {
	t.Helper()

	clk := clock.NewFake(testNow)
	logger := slog.New(slog.DiscardHandler)

	// NewServices opens the attachment root of A-12 on the data directory; the
	// tests that do not care about files give it a temp dir of their own.
	if cfg.DataDir == "" {
		cfg.DataDir = t.TempDir()
	}

	services, err := NewServices(context.Background(), cfg, handle.DB, clk, logger)
	if err != nil {
		t.Fatalf("NewServices: %v", err)
	}

	t.Cleanup(func() {
		if err := services.Close(); err != nil {
			t.Errorf("close services: %v", err)
		}
	})

	return HandlerDeps{
		Config:   cfg,
		DB:       handle.DB,
		Clock:    clk,
		Logger:   logger,
		Version:  "test",
		Services: services,
	}
}

func TestHealthz(t *testing.T) {
	h := newTestHandler(t)

	t.Run("get", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
			t.Fatalf("Content-Type: got %q, want %q", got, want)
		}
		if rec.Header().Get("X-Request-Id") == "" {
			t.Error("X-Request-Id is empty")
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body %q: %v", rec.Body.String(), err)
		}

		want := map[string]any{"status": "ok", "version": "test"}
		if len(body) != len(want) {
			t.Fatalf("body keys: got %v, want %v", body, want)
		}
		for key, value := range want {
			if body[key] != value {
				t.Errorf("body field %q: got %v, want %v", key, body[key], value)
			}
		}
	})

	t.Run("head", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("post", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/healthz", nil))

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status: got %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}

func TestWellKnownNotFound(t *testing.T) {
	h := newTestHandler(t)

	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/x"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNotFound)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("Content-Type: got %q, want application/problem+json", got)
			}

			want := map[string]any{
				"type":   "about:blank",
				"title":  "Not Found",
				"status": float64(http.StatusNotFound),
				"code":   "not_found",
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %q: %v", rec.Body.String(), err)
			}
			if !reflect.DeepEqual(body, want) {
				t.Errorf("body: got %v, want %v", body, want)
			}
		})
	}
}

func TestAPINotFound(t *testing.T) {
	h := newTestHandler(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "get_unknown", method: http.MethodGet, path: "/api/x"},
		// /api/v1/ belongs to the generated API of 006 now; this path stays
		// with the catch-all.
		{name: "post_below_v1", method: http.MethodPost, path: "/api/projects"},
		{name: "delete_root", method: http.MethodDelete, path: "/api/"},
	}

	want := map[string]any{
		"type":   "about:blank",
		"title":  "Not Found",
		"status": float64(http.StatusNotFound),
		"code":   "not_found",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNotFound)
			}
			if got, wantCT := rec.Header().Get("Content-Type"), "application/problem+json"; got != wantCT {
				t.Fatalf("Content-Type: got %q, want %q", got, wantCT)
			}
			if got, wantCC := rec.Header().Get("Cache-Control"), "no-store"; got != wantCC {
				t.Fatalf("Cache-Control: got %q, want %q", got, wantCC)
			}
			if rec.Header().Get("X-Request-Id") == "" {
				t.Error("X-Request-Id is empty")
			}

			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %q: %v", rec.Body.String(), err)
			}
			if len(body) != len(want) {
				t.Fatalf("body keys: got %v, want %v", body, want)
			}
			for key, value := range want {
				if body[key] != value {
					t.Errorf("body field %q: got %v, want %v", key, body[key], value)
				}
			}
		})
	}
}
