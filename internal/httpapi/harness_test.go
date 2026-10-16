// Package httpapi_test drives the real root handler over HTTP: every later API
// task builds its tests on newTestAPI and the helpers below (A-15).
package httpapi_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/app"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
)

const (
	// testPassword is the Owner password of the test Instance (007 logs in).
	testPassword = "test-password-1"
	// testVersion is the version GET /healthz and getMeta report.
	testVersion = "test"
	// contentTypeJSON is the media type of every JSON body of the API.
	contentTypeJSON = "application/json"
	// contentTypeProblem is the media type of an RFC 9457 Problem (A-7).
	contentTypeProblem = "application/problem+json"
)

// testNow is the fixed start of the fake clock: 2026-10-14T08:00:00Z.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// testAPI is one started Instance: a data directory with real migrations, a
// fake clock, the real root handler behind httptest and a client with a cookie
// jar (the session cookie of 007 travels through it).
type testAPI struct {
	db     *sql.DB
	clock  *clock.Fake
	srv    *httptest.Server
	client *http.Client
}

// apiResponse is one answer of the Instance, fully read.
type apiResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

// newTestAPI starts a data directory in a temp dir and the real root handler.
// It closes the server, the client and the database in t.Cleanup, in that
// order: Windows cannot delete an open file.
func newTestAPI(t *testing.T) *testAPI {
	t.Helper()

	clk := clock.NewFake(testNow)
	logger := slog.New(slog.DiscardHandler)
	dataDir := t.TempDir()
	cfg := config.Config{Password: testPassword, DataDir: dataDir}

	handle, err := db.OpenDataDir(context.Background(), dataDir, clk, logger)
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	services, err := app.NewServices(context.Background(), cfg, handle.DB, clk, logger)
	if err != nil {
		t.Fatalf("app.NewServices: %v", err)
	}

	handler := app.NewHandler(app.HandlerDeps{
		Config:   cfg,
		DB:       handle.DB,
		Clock:    clk,
		Logger:   logger,
		Version:  testVersion,
		Services: services,
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}

	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	t.Cleanup(client.CloseIdleConnections)

	return &testAPI{db: handle.DB, clock: clk, srv: srv, client: client}
}

// do sends one request with a JSON body, marshalled with encoding/json. A test
// that needs raw bytes, another media type or a header uses doRaw.
func (a *testAPI) do(method, path string, jsonBody any) apiResponse {
	var body io.Reader

	if jsonBody != nil {
		encoded, err := json.Marshal(jsonBody)
		if err != nil {
			panic(fmt.Sprintf("httpapi: marshal the body of %s %s: %v", method, path, err))
		}

		body = bytes.NewReader(encoded)
	}

	return a.doRaw(method, path, contentTypeJSON, body, nil)
}

// doRaw sends one request as it is and reads the whole answer.
func (a *testAPI) doRaw(method, path, contentType string, body io.Reader, header http.Header) apiResponse {
	req, err := http.NewRequestWithContext(context.Background(), method, a.srv.URL+path, body)
	if err != nil {
		panic(fmt.Sprintf("httpapi: build %s %s: %v", method, path, err))
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	for name, values := range header {
		req.Header[name] = values
	}

	res, err := a.client.Do(req)
	if err != nil {
		panic(fmt.Sprintf("httpapi: %s %s: %v", method, path, err))
	}

	defer func() {
		_ = res.Body.Close()
	}()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		panic(fmt.Sprintf("httpapi: read %s %s: %v", method, path, err))
	}

	return apiResponse{Status: res.StatusCode, Header: res.Header.Clone(), Body: data}
}

// decodeJSON decodes the body of res into T.
func decodeJSON[T any](t *testing.T, res apiResponse) T {
	t.Helper()

	var value T

	if err := json.Unmarshal(res.Body, &value); err != nil {
		t.Fatalf("decode %q: %v", res.Body, err)
	}

	return value
}

// readProblem decodes res as the RFC 9457 Problem it must be.
func readProblem(t *testing.T, res apiResponse) apigen.Problem {
	t.Helper()

	if got := res.Header.Get("Content-Type"); got != contentTypeProblem {
		t.Fatalf("Content-Type: got %q, want %q (body %q)", got, contentTypeProblem, res.Body)
	}

	return decodeJSON[apigen.Problem](t, res)
}
