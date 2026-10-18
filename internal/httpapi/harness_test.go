// Package httpapi_test drives the real root handler over HTTP: every later API
// task builds its tests on newTestAPI and the helpers below (A-15). The client
// of newTestAPI is logged in, so a test that needs an anonymous one asks for
// newAnonTestAPI.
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
	"microjira/internal/db/store"
	"microjira/internal/telegram"
	"microjira/internal/telegram/telegramtest"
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
	// loginPath is the one API path that needs no session (A-8).
	loginPath = "/api/v1/auth/login"
	// sessionCookiePrefix is the name prefix of the session cookie (A-8).
	sessionCookiePrefix = "mj_session_"
)

// testNow is the fixed start of the fake clock: 2026-10-14T08:00:00Z.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// testAPI is one started Instance: a data directory with real migrations, a
// fake clock, the real root handler behind httptest and a client with a cookie
// jar. instanceID is the settings suffix of the session cookie name.
type testAPI struct {
	db         *sql.DB
	clock      *clock.Fake
	srv        *httptest.Server
	client     *http.Client
	instanceID string
	// dataDir is the temp data directory the services and the root handler
	// share, so a test can check the files of A-12 (017) and of P-21 (027).
	dataDir string
	// handler is the root handler srv serves, so a test can serve it from a
	// server with other timeouts (AC-12).
	handler http.Handler
}

// apiResponse is one answer of the Instance, fully read.
type apiResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

// newTestAPI starts an Instance whose client is logged in.
func newTestAPI(t *testing.T) *testAPI {
	t.Helper()

	return newTestAPIWith(t, true)
}

// newAnonTestAPI starts an Instance whose client holds no session.
func newAnonTestAPI(t *testing.T) *testAPI {
	t.Helper()

	return newTestAPIWith(t, false)
}

// newTestAPIWith starts a data directory in a temp dir and the real root
// handler, built the way Serve builds it: NewServices first, then NewHandler.
// It logs the client in when login is true and closes the server, the client
// and the database in t.Cleanup, in that order: Windows cannot delete an open
// file. An option changes the Instance after NewServices and before the root
// handler, which is the one moment both see.
func newTestAPIWith(t *testing.T, login bool, options ...testOption) *testAPI {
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

	// The attachment root of A-12 closes before the temp dir of the test, the
	// way Serve closes it before the data directory (Windows cannot delete an
	// open handle).
	t.Cleanup(func() {
		if err := services.Close(); err != nil {
			t.Errorf("close services: %v", err)
		}
	})

	harness := &harnessDeps{DB: handle.DB, Clock: clk, Services: &services}

	for _, option := range options {
		option(harness)
	}

	settings, err := store.New(handle.DB).GetSettings(context.Background())
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}

	handler := app.NewHandler(app.HandlerDeps{
		Config:   cfg,
		DB:       handle.DB,
		Clock:    clk,
		Logger:   logger,
		Version:  testVersion,
		Services: *harness.Services,
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	instance := &testAPI{
		db:         handle.DB,
		clock:      clk,
		srv:        srv,
		client:     newTestClient(t),
		instanceID: settings.InstanceID,
		dataDir:    dataDir,
		handler:    handler,
	}

	if login {
		instance.login(t)
	}

	return instance
}

// harnessDeps is what one testOption sees: the database, the fake clock and the
// services the root handler is built from.
type harnessDeps struct {
	DB       *sql.DB
	Clock    *clock.Fake
	Services *app.Services
}

// testOption changes one Instance of newTestAPIWith before the root handler
// exists (A-15).
type testOption func(harness *harnessDeps)

// newTestAPIWithTelegram starts an Instance whose Bot client is fake, with the
// poller running and an instant sleep, and returns the service behind it, so a
// test can hand it updates and read what the Bot sent. The poller stops before
// the database closes (D8).
func newTestAPIWithTelegram(t *testing.T, fake *telegramtest.FakeAPI) (*testAPI, *telegram.Service) {
	t.Helper()

	var (
		service *telegram.Service
		ctx     context.Context
		cancel  context.CancelFunc
		poller  = make(chan struct{})
	)

	instance := newTestAPIWith(t, true, func(harness *harnessDeps) {
		ctx, cancel = context.WithCancel(context.Background())

		service = telegram.NewService(telegram.Options{
			API:        fake,
			DB:         harness.DB,
			Clock:      harness.Clock,
			Logger:     slog.New(slog.DiscardHandler),
			Configured: true,
		})
		// Neither the poll loop nor the 1.1 s spacing of P-16.5 may slow a test
		// down (A-15).
		service.SetSleep(func(ctx context.Context, _ time.Duration) error {
			return ctx.Err()
		})

		harness.Services.Telegram = service

		go func() {
			defer close(poller)

			service.Run(ctx)
		}()
	})

	t.Cleanup(func() {
		cancel()
		<-poller
	})

	return instance, service
}

// newTestClient returns a client with a fresh cookie jar.
func newTestClient(t *testing.T) *http.Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}

	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	t.Cleanup(client.CloseIdleConnections)

	return client
}

// newClient returns one more client of this Instance, logged in with its own
// session: two clients hold two sessions (P-17 «Выйти на всех устройствах»).
func (a *testAPI) newClient(t *testing.T) *http.Client {
	t.Helper()

	client := newTestClient(t)
	a.loginWith(t, client)

	return client
}

// use switches the client the helpers below send with.
func (a *testAPI) use(client *http.Client) {
	a.client = client
}

// login sends the Owner password through the client of the Instance.
func (a *testAPI) login(t *testing.T) {
	t.Helper()

	a.loginWith(t, a.client)
}

// loginWith sends the Owner password through client and expects the 204 of
// P-17; the cookie jar of client then holds the session.
func (a *testAPI) loginWith(t *testing.T, client *http.Client) {
	t.Helper()

	res := a.doWith(client, http.MethodPost, loginPath, contentTypeJSON,
		bytes.NewReader([]byte(`{"password":"`+testPassword+`"}`)), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("login: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}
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
	return a.doWith(a.client, method, path, contentType, body, header)
}

// doWith sends one request through client and reads the whole answer.
func (a *testAPI) doWith(client *http.Client, method, path, contentType string, body io.Reader, header http.Header) apiResponse {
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

	res, err := client.Do(req)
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
