//go:build !embedspa

package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"microjira/internal/spa"
)

// TestSPAMounted proves the mount of internal/spa at "/" and that the more
// specific routes still win (A-3, A-7). The build tag keeps it out of the
// production binary, whose "/" serves the embedded SPA instead of the stub.
func TestSPAMounted(t *testing.T) {
	h := newTestHandler(t)

	t.Run("stub root and client route", func(t *testing.T) {
		for _, path := range []string{"/", "/projects/1"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d, want %d", path, rec.Code, http.StatusOK)
			}
			if got, want := rec.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
				t.Errorf("GET %s: Content-Type %q, want %q", path, got, want)
			}
			if got := rec.Body.String(); got != spa.StubMessage {
				t.Errorf("GET %s: body %q, want %q", path, got, spa.StubMessage)
			}
		}
	})

	t.Run("api stays a problem", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/x", nil))

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusNotFound)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/problem+json"; got != want {
			t.Fatalf("Content-Type %q, want %q", got, want)
		}

		var body struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body %q: %v", rec.Body.String(), err)
		}
		if body.Code != "not_found" {
			t.Fatalf("code %q, want %q", body.Code, "not_found")
		}
	})

	t.Run("healthz stays json", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusOK)
		}

		var body struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body %q: %v", rec.Body.String(), err)
		}
		if body.Status != "ok" {
			t.Fatalf("status %q, want %q", body.Status, "ok")
		}
	})

	t.Run("method not allowed", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if got, want := rec.Header().Get("Allow"), "GET, HEAD"; got != want {
			t.Fatalf("Allow %q, want %q", got, want)
		}
	})
}
