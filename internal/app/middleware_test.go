package app

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"microjira/internal/clock"
)

var (
	generatedIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	testNow            = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)
)

func newTestMiddleware(next http.Handler, clk clock.Clock, buf *bytes.Buffer) http.Handler {
	return withRequestLog(next, clk, slog.New(slog.NewJSONHandler(buf, nil)))
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func doGet(h http.Handler, incomingID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/things", nil)
	if incomingID != "" {
		req.Header.Set("X-Request-Id", incomingID)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func TestRequestID(t *testing.T) {
	t.Run("generated", func(t *testing.T) {
		var buf bytes.Buffer
		h := newTestMiddleware(okHandler(), clock.NewFake(testNow), &buf)

		first := doGet(h, "").Header().Get("X-Request-Id")
		second := doGet(h, "").Header().Get("X-Request-Id")

		if !generatedIDPattern.MatchString(first) {
			t.Fatalf("first generated id %q does not match %s", first, generatedIDPattern)
		}
		if !generatedIDPattern.MatchString(second) {
			t.Fatalf("second generated id %q does not match %s", second, generatedIDPattern)
		}
		if first == second {
			t.Fatalf("two requests got the same id %q", first)
		}
	})

	t.Run("echoed", func(t *testing.T) {
		var buf bytes.Buffer
		h := newTestMiddleware(okHandler(), clock.NewFake(testNow), &buf)

		if got := doGet(h, "abc-123").Header().Get("X-Request-Id"); got != "abc-123" {
			t.Fatalf("X-Request-Id: got %q, want %q", got, "abc-123")
		}
	})

	t.Run("too_long", func(t *testing.T) {
		var buf bytes.Buffer
		h := newTestMiddleware(okHandler(), clock.NewFake(testNow), &buf)

		if got := doGet(h, strings.Repeat("a", 129)).Header().Get("X-Request-Id"); !generatedIDPattern.MatchString(got) {
			t.Fatalf("129-byte id was not replaced: %q", got)
		}
	})

	t.Run("with_space", func(t *testing.T) {
		var buf bytes.Buffer
		h := newTestMiddleware(okHandler(), clock.NewFake(testNow), &buf)

		if got := doGet(h, "has space").Header().Get("X-Request-Id"); !generatedIDPattern.MatchString(got) {
			t.Fatalf("id with a space was not replaced: %q", got)
		}
	})

	t.Run("access_log_matches_header", func(t *testing.T) {
		var buf bytes.Buffer
		h := newTestMiddleware(okHandler(), clock.NewFake(testNow), &buf)

		header := doGet(h, "abc-123").Header().Get("X-Request-Id")

		record := decodeLogRecords(t, &buf)
		if len(record) != 1 {
			t.Fatalf("got %d log records, want 1", len(record))
		}
		if got := record[0]["request_id"]; got != header {
			t.Fatalf("log request_id: got %v, want the response header %q", got, header)
		}
	})
}

func TestAccessLog(t *testing.T) {
	t.Run("details", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		var buf bytes.Buffer
		rec := httptest.NewRecorder()

		var unwrapMatches bool

		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			unwrapper, ok := w.(interface{ Unwrap() http.ResponseWriter })
			if !ok {
				t.Error("the inner handler got a writer without Unwrap")

				return
			}
			unwrapMatches = unwrapper.Unwrap() == rec

			clk.Advance(1500 * time.Millisecond)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("ok"))
		})

		h := newTestMiddleware(next, clk, &buf)
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/things?q=secret", nil))

		if !unwrapMatches {
			t.Error("Unwrap does not return the original writer")
		}
		if strings.Contains(buf.String(), "secret") {
			t.Errorf("the access log contains the query string: %s", buf.String())
		}

		records := decodeLogRecords(t, &buf)
		if len(records) != 1 {
			t.Fatalf("got %d log records, want 1", len(records))
		}

		record := records[0]
		want := map[string]any{
			"msg":         "http request",
			"method":      "GET",
			"path":        "/things",
			"status":      float64(http.StatusCreated),
			"duration_ms": float64(1500),
		}
		for key, value := range want {
			if record[key] != value {
				t.Errorf("log field %q: got %v, want %v", key, record[key], value)
			}
		}
		if id, ok := record["request_id"].(string); !ok || !generatedIDPattern.MatchString(id) {
			t.Errorf("log field request_id: got %v, want a generated id", record["request_id"])
		}
		if got := rec.Code; got != http.StatusCreated {
			t.Errorf("response status: got %d, want %d", got, http.StatusCreated)
		}
	})

	t.Run("implicit_status", func(t *testing.T) {
		var buf bytes.Buffer
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("body"))
		})

		h := newTestMiddleware(next, clock.NewFake(testNow), &buf)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/things", nil))

		records := decodeLogRecords(t, &buf)
		if len(records) != 1 {
			t.Fatalf("got %d log records, want 1", len(records))
		}
		if got := records[0]["status"]; got != float64(http.StatusOK) {
			t.Fatalf("log field status: got %v, want %d", got, http.StatusOK)
		}
	})
}

// decodeLogRecords returns the JSON log records of buf.
func decodeLogRecords(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	var records []map[string]any

	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}

		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line %q is not JSON: %v", line, err)
		}

		records = append(records, record)
	}

	return records
}
