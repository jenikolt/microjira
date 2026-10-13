package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"microjira/internal/config"
)

func TestNewLogger(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		var buf bytes.Buffer
		logger := NewLogger(&buf, config.Config{LogFormat: "json"})

		logger.Info("hello", "k", "v")

		out := buf.String()
		if got := strings.Count(out, "\n"); got != 1 {
			t.Fatalf("log output %q: got %d records, want 1", out, got)
		}

		var rec map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &rec); err != nil {
			t.Fatalf("log output %q is not JSON: %v", out, err)
		}

		want := map[string]any{"level": "INFO", "msg": "hello", "k": "v"}
		for key, value := range want {
			if rec[key] != value {
				t.Errorf("record field %q: got %v, want %v", key, rec[key], value)
			}
		}
		if _, ok := rec["time"]; !ok {
			t.Errorf("record %v has no time field", rec)
		}
		if len(rec) != len(want)+1 {
			t.Errorf("record keys: got %v, want time plus %v", rec, want)
		}
	})

	t.Run("level", func(t *testing.T) {
		var buf bytes.Buffer
		logger := NewLogger(&buf, config.Config{LogFormat: "text", LogLevel: slog.LevelWarn})

		logger.Info("dropped")
		logger.Warn("kept")

		out := buf.String()
		if strings.Contains(out, "dropped") {
			t.Errorf("log output %q holds the below-threshold record", out)
		}
		if !strings.Contains(out, "kept") {
			t.Errorf("log output %q does not hold the warn record", out)
		}
	})
}

func TestNewServer(t *testing.T) {
	h := http.NewServeMux()
	logger := slog.New(slog.DiscardHandler)

	srv := NewServer(h, logger)

	if srv.Handler != h {
		t.Error("Handler is not the handler passed in")
	}
	if got, want := srv.ReadHeaderTimeout, 10*time.Second; got != want {
		t.Errorf("ReadHeaderTimeout: got %v, want %v", got, want)
	}
	if got, want := srv.ReadTimeout, 120*time.Second; got != want {
		t.Errorf("ReadTimeout: got %v, want %v", got, want)
	}
	if got, want := srv.WriteTimeout, 120*time.Second; got != want {
		t.Errorf("WriteTimeout: got %v, want %v", got, want)
	}
	if got, want := srv.IdleTimeout, 120*time.Second; got != want {
		t.Errorf("IdleTimeout: got %v, want %v", got, want)
	}
	if srv.ErrorLog == nil {
		t.Error("ErrorLog is nil")
	}
}

func TestServeOnShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	addr := ln.Addr().String()
	release := make(chan struct{})
	started := make(chan struct{})

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("done"))
	})

	logger := slog.New(slog.DiscardHandler)
	serveCtx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- serveOn(serveCtx, NewServer(h, logger), ln, logger)
	}()

	type result struct {
		status int
		body   string
		err    error
	}

	got := make(chan result, 1)
	go func() {
		resp, err := newTestClient().Get("http://" + addr + "/")
		if err != nil {
			got <- result{err: err}

			return
		}
		defer func() { _ = resp.Body.Close() }()

		body, err := io.ReadAll(resp.Body)
		got <- result{status: resp.StatusCode, body: string(body), err: err}
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the request never reached the handler")
	}

	cancel()
	close(release)

	select {
	case res := <-got:
		if res.err != nil {
			t.Fatalf("in-flight request: %v", res.err)
		}
		if res.status != http.StatusOK || res.body != "done" {
			t.Fatalf("in-flight response: got %d %q, want 200 %q", res.status, res.body, "done")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the in-flight request did not finish within 10 s")
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serveOn: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serveOn did not return within 10 s")
	}

	resp, err := newTestClient().Get("http://" + addr + "/")
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("a new connection succeeded after shutdown")
	}
}

func newTestClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
		Timeout:   5 * time.Second,
	}
}
