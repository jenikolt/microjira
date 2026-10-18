// backup_internal_test.go proves the two unexported pieces of downloadBackup:
// the response object that aborts a failed stream (AC-10) and the lifted write
// deadline (AC-11).
package httpapi

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// errStream is the failure a test archive body reports after its first bytes.
var errStream = errors.New("archive stream failed")

// failingBody serves a fixed number of bytes and then fails.
type failingBody struct {
	remaining int
}

// Read serves the bytes that are left, then errStream.
func (b *failingBody) Read(p []byte) (int, error) {
	if b.remaining == 0 {
		return 0, errStream
	}

	n := min(len(p), b.remaining)

	for index := range p[:n] {
		p[index] = 'a'
	}

	b.remaining -= n

	return n, nil
}

// Close reports a successful close.
func (b *failingBody) Close() error {
	return nil
}

// quiet is the logger of the response under test.
func quiet() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// TestDownloadBackupResponse proves that a failed stream never ends as a
// Problem body (AC-10).
func TestDownloadBackupResponse(t *testing.T) {
	t.Run("stream_error_aborts", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = downloadBackupResponse{
				name: "microjira-backup.tar",
				body: &failingBody{remaining: 1024},
				log:  quiet(),
			}.VisitDownloadBackupResponse(w)
		}))
		t.Cleanup(srv.Close)

		res, err := srv.Client().Get(srv.URL)
		if err != nil {
			t.Fatalf("GET: %v", err)
		}

		defer func() { _ = res.Body.Close() }()

		if res.StatusCode != http.StatusOK {
			t.Fatalf("status: got %d, want %d", res.StatusCode, http.StatusOK)
		}

		data, readErr := io.ReadAll(res.Body)
		if readErr == nil {
			t.Fatalf("the aborted stream ended cleanly (body %q)", data)
		}
		if bytes.Contains(data, []byte(`"code"`)) {
			t.Fatalf("a Problem followed the aborted stream: %q", data)
		}
	})

	t.Run("complete", func(t *testing.T) {
		payload := []byte("a complete archive body")

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = downloadBackupResponse{
				name: "microjira-backup.tar",
				body: io.NopCloser(bytes.NewReader(payload)),
				log:  quiet(),
			}.VisitDownloadBackupResponse(w)
		}))
		t.Cleanup(srv.Close)

		res, err := srv.Client().Get(srv.URL)
		if err != nil {
			t.Fatalf("GET: %v", err)
		}

		defer func() { _ = res.Body.Close() }()

		data, readErr := io.ReadAll(res.Body)
		if readErr != nil {
			t.Fatalf("read the body: %v", readErr)
		}
		if !bytes.Equal(data, payload) {
			t.Fatalf("body: got %q, want %q", data, payload)
		}
	})
}

// TestClearWriteDeadline proves that the wrapper beats a WriteTimeout the
// handler outlives (AC-11).
func TestClearWriteDeadline(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("done"))
	})

	tests := []struct {
		name    string
		handler http.Handler
		lifted  bool
	}{
		{name: "lifted", handler: clearWriteDeadline(slow), lifted: true},
		{name: "not_lifted", handler: slow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewUnstartedServer(tt.handler)
			srv.Config.WriteTimeout = 100 * time.Millisecond
			srv.Start()
			t.Cleanup(srv.Close)

			res, err := srv.Client().Get(srv.URL + backupArchivePath)
			if err != nil {
				if tt.lifted {
					t.Fatalf("GET: %v", err)
				}

				return
			}

			defer func() { _ = res.Body.Close() }()

			data, readErr := io.ReadAll(res.Body)

			if !tt.lifted {
				if readErr == nil && string(data) == "done" {
					t.Fatalf("the handler without clearWriteDeadline beat the 100 ms WriteTimeout")
				}

				return
			}

			if readErr != nil {
				t.Fatalf("read the body: %v", readErr)
			}
			if got, want := string(data), "done"; got != want {
				t.Fatalf("body: got %q, want %q", got, want)
			}
		})
	}
}
