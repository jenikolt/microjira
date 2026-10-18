package httpapi_test

import (
	"net/http"
	"reflect"
	"testing"

	"microjira/internal/apigen"
)

// metaServerTime is 2026-10-14T08:00:00Z, the start of the fake clock, in Unix
// milliseconds.
const metaServerTime = 1791964800000

// TestGetMeta proves the only operation of this task: GET /api/v1/meta answers
// the version of GET /healthz and the server time (AC-2).
func TestGetMeta(t *testing.T) {
	a := newTestAPI(t)

	res := a.do(http.MethodGet, "/api/v1/meta", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}
	if got, want := res.Header.Get("Content-Type"), contentTypeJSON; got != want {
		t.Fatalf("Content-Type: got %q, want %q", got, want)
	}

	body := decodeJSON[map[string]any](t, res)

	want := map[string]any{"version": testVersion, "serverTime": float64(metaServerTime)}
	if !reflect.DeepEqual(body, want) {
		t.Fatalf("body: got %v, want %v", body, want)
	}
}

// TestStubReturns501 of task 006 (AC-7) went away with the last 501 stub: the
// Owner merged 021–023, which implemented the remaining stubs, and 027
// implemented downloadBackup, so no operation answers 501 any more and
// internal/httpapi/stubs.go was deleted with this test.

// TestUnknownAPIPath proves that an unknown path, a method the path does not
// have and another API version all answer one 404 Problem (AC-8).
func TestUnknownAPIPath(t *testing.T) {
	a := newTestAPI(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "unknown_path", method: http.MethodGet, path: "/api/v1/nope"},
		{name: "wrong_method", method: http.MethodDelete, path: "/api/v1/meta"},
		{name: "wrong_version", method: http.MethodGet, path: "/api/v2/x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := a.do(tt.method, tt.path, nil)

			if res.Status != http.StatusNotFound {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
			}

			problem := readProblem(t, res)

			if got, want := problem.Code, apigen.ErrorCodeNotFound; got != want {
				t.Fatalf("code: got %q, want %q", got, want)
			}
			if got, want := problem.Status, int32(http.StatusNotFound); got != want {
				t.Fatalf("status: got %d, want %d", got, want)
			}
		})
	}
}

// TestAPIResponsesAreNoStore proves that a success and a validation failure both
// carry Cache-Control: no-store (AC-9).
func TestAPIResponsesAreNoStore(t *testing.T) {
	a := newTestAPI(t)

	tests := []struct {
		name       string
		method     string
		path       string
		body       any
		wantStatus int
	}{
		{
			name:       "get_meta_200",
			method:     http.MethodGet,
			path:       "/api/v1/meta",
			wantStatus: http.StatusOK,
		},
		{
			name:       "validation_failed_400",
			method:     http.MethodPost,
			path:       "/api/v1/projects",
			body:       map[string]any{},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := a.do(tt.method, tt.path, tt.body)

			if res.Status != tt.wantStatus {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, tt.wantStatus, res.Body)
			}
			if got, want := res.Header.Get("Cache-Control"), "no-store"; got != want {
				t.Fatalf("Cache-Control: got %q, want %q", got, want)
			}
		})
	}
}
