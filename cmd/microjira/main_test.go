package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db"
)

// microjiraEnv lists every A-5 variable so a dev shell cannot leak a value in.
var microjiraEnv = []string{
	"MICROJIRA_DATA_DIR",
	"MICROJIRA_LISTEN_ADDR",
	"MICROJIRA_PASSWORD",
	"MICROJIRA_PASSWORD_FILE",
	"MICROJIRA_TELEGRAM_TOKEN",
	"MICROJIRA_TELEGRAM_TOKEN_FILE",
	"MICROJIRA_TELEGRAM_API_URL",
	"MICROJIRA_TRUSTED_PROXIES",
	"MICROJIRA_LOG_LEVEL",
	"MICROJIRA_LOG_FORMAT",
}

// clearEnv unsets every MICROJIRA_ variable (an empty value counts as unset).
func clearEnv(t *testing.T) {
	t.Helper()

	for _, name := range microjiraEnv {
		t.Setenv(name, "")
	}
}

// freeAddr returns a loopback address that nothing listens on any more.
func freeAddr(t *testing.T) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	return ln.Addr().String()
}

// waitForHealth polls GET /healthz until it answers 200, for at most 5 s.
func waitForHealth(t *testing.T, addr string) {
	t.Helper()

	client := &http.Client{Timeout: time.Second}
	url := "http://" + addr + "/healthz"

	for range 100 {
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				return
			}
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatalf("GET %s did not answer 200 within 5 s", url)
}

func TestRunVersion(t *testing.T) {
	clearEnv(t)

	var stdout, stderr bytes.Buffer

	if got := run(t.Context(), []string{"version"}, &stdout, &stderr); got != 0 {
		t.Fatalf("run version: got exit %d, want 0", got)
	}
	if got, want := stdout.String(), "dev\n"; got != want {
		t.Fatalf("run version stdout: got %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("run version stderr: got %q, want empty", stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	clearEnv(t)

	for _, arg := range []string{"frobnicate", "help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if got := run(t.Context(), []string{arg}, &stdout, &stderr); got != 2 {
				t.Fatalf("run %q: got exit %d, want 2", arg, got)
			}
			if !strings.Contains(stderr.String(), `unknown command "`+arg+`"`) {
				t.Fatalf("stderr %q does not name the unknown command %q", stderr.String(), arg)
			}
			if !strings.Contains(stderr.String(), "usage: microjira [command]") {
				t.Fatalf("stderr %q does not contain the usage line", stderr.String())
			}
		})
	}
}

// reopenDataDir reopens dir the way serve does and closes the handle in
// cleanup. Callers use it to prove that a previous serve released the A-6
// `.lock`, or keeps it held until cleanup; the reopen fails while the lock is
// still held.
func reopenDataDir(t *testing.T, dir string) *db.Handle {
	t.Helper()

	h, err := db.OpenDataDir(context.Background(), dir, clock.Real{}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir(%s): %v", dir, err)
	}

	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Errorf("Close(%s): %v", dir, err)
		}
	})

	return h
}

func TestRunServe(t *testing.T) {
	clearEnv(t)
	t.Setenv("MICROJIRA_PASSWORD", "x")

	dataDir := t.TempDir()
	t.Setenv("MICROJIRA_DATA_DIR", dataDir)

	addr := freeAddr(t)
	t.Setenv("MICROJIRA_LISTEN_ADDR", addr)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var stdout, stderr bytes.Buffer

	done := make(chan int, 1)
	go func() { done <- run(ctx, nil, &stdout, &stderr) }()

	waitForHealth(t, addr)

	cancel()

	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("run: got exit %d, want 0 (stderr %q)", code, stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return within 10 s after the context was cancelled")
	}

	if !strings.Contains(stdout.String(), "msg=listening") {
		t.Fatalf("stdout %q does not contain the listening line", stdout.String())
	}

	// run returned only after the deferred handle Close, so the lock is free.
	reopenDataDir(t, dataDir)
}

// TestRunServeLocked proves the A-6 lock: a second serve on a held data
// directory exits 1 with the one `server failed` line of A-5.
func TestRunServeLocked(t *testing.T) {
	clearEnv(t)
	t.Setenv("MICROJIRA_PASSWORD", "p")
	t.Setenv("MICROJIRA_LISTEN_ADDR", "127.0.0.1:0")

	dataDir := t.TempDir()
	t.Setenv("MICROJIRA_DATA_DIR", dataDir)

	// The helper closes this handle in t.Cleanup, so the lock is held now.
	reopenDataDir(t, dataDir)

	var stdout, stderr bytes.Buffer

	if got := run(t.Context(), nil, &stdout, &stderr); got != 1 {
		t.Fatalf("run: got exit %d, want 1 (stderr %q)", got, stderr.String())
	}

	for _, want := range []string{"server failed", "locked by another microjira process"} {
		if got := strings.Count(stdout.String(), want); got != 1 {
			t.Fatalf("stdout %q: got %d lines with %q, want 1", stdout.String(), got, want)
		}
	}
}

func TestRunServeInvalidConfig(t *testing.T) {
	clearEnv(t)
	t.Setenv("MICROJIRA_PASSWORD", "x")
	t.Setenv("MICROJIRA_LOG_LEVEL", "loud")

	var stdout, stderr bytes.Buffer

	if got := run(t.Context(), nil, &stdout, &stderr); got != 1 {
		t.Fatalf("run: got exit %d, want 1", got)
	}
	if !strings.Contains(stdout.String(), "MICROJIRA_LOG_LEVEL") {
		t.Fatalf("stdout %q does not name MICROJIRA_LOG_LEVEL", stdout.String())
	}
}

func TestRunExtraArguments(t *testing.T) {
	clearEnv(t)

	for _, cmd := range []string{"serve", "healthcheck", "version"} {
		t.Run(cmd, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if got := run(t.Context(), []string{cmd, "extra"}, &stdout, &stderr); got != 2 {
				t.Fatalf("run %s extra: got exit %d, want 2", cmd, got)
			}
			if !strings.Contains(stderr.String(), "takes no arguments") {
				t.Fatalf("stderr %q does not contain %q", stderr.String(), "takes no arguments")
			}
		})
	}
}

func TestRunHealthcheck(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("MICROJIRA_PASSWORD", "x")

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/healthz" {
				http.NotFound(w, r)

				return
			}

			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(srv.Close)

		t.Setenv("MICROJIRA_LISTEN_ADDR", srv.Listener.Addr().String())

		var stderr bytes.Buffer

		if got := runHealthcheck(t.Context(), nil, &stderr); got != 0 {
			t.Fatalf("runHealthcheck: got exit %d, want 0 (stderr %q)", got, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("runHealthcheck stderr: got %q, want empty", stderr.String())
		}
	})

	t.Run("status_503", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("MICROJIRA_PASSWORD", "x")

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		t.Cleanup(srv.Close)

		t.Setenv("MICROJIRA_LISTEN_ADDR", srv.Listener.Addr().String())

		var stderr bytes.Buffer

		if got := runHealthcheck(t.Context(), nil, &stderr); got != 1 {
			t.Fatalf("runHealthcheck: got exit %d, want 1", got)
		}
		if got, want := stderr.String(), "healthcheck: status 503\n"; got != want {
			t.Fatalf("runHealthcheck stderr: got %q, want %q", got, want)
		}
	})

	t.Run("nothing_listening", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("MICROJIRA_PASSWORD", "x")
		t.Setenv("MICROJIRA_LISTEN_ADDR", freeAddr(t))

		var stderr bytes.Buffer

		if got := runHealthcheck(t.Context(), nil, &stderr); got != 1 {
			t.Fatalf("runHealthcheck: got exit %d, want 1", got)
		}
		if !strings.HasPrefix(stderr.String(), "healthcheck: ") {
			t.Fatalf("runHealthcheck stderr: got %q, want a healthcheck: line", stderr.String())
		}
	})
}
