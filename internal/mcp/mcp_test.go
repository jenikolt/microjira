// Package mcp_test drives the MCP endpoint through the real root handler and
// the pinned Go SDK client. REST responses captured for the expected tool
// outputs are validated against api/openapi.yaml (A-15); the seed assertions
// come from docs/spec/seed.md, not from MCP implementation details.
package mcp_test

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"microjira/internal/apigen"
	"microjira/internal/app"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
	"microjira/internal/seed"
)

const (
	mcpTestPassword = "mcp-test-password"
	mcpTestVersion  = "test-version"
	mcpTestToken    = "MCP test"
	mcpInitialize   = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"contract-test","version":"1"}}}`
)

var mcpTestNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// mcpInstance is one real Instance. Its REST client has a session; MCP clients
// get only the Agent token created through createAgentToken.
type mcpInstance struct {
	db         *sql.DB
	clock      *clock.Fake
	handler    http.Handler
	server     *httptest.Server
	restClient *http.Client
	logs       *bytes.Buffer
	tokenID    int64
	tokenValue string
}

type capturedHTTPResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

func newMCPInstance(t *testing.T, seeded bool) *mcpInstance {
	t.Helper()

	dataDir := t.TempDir()
	clk := clock.NewFake(mcpTestNow)
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	cfg := config.Config{Password: mcpTestPassword, DataDir: dataDir}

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
		t.Fatalf("NewServices: %v", err)
	}
	t.Cleanup(func() {
		if err := services.Close(); err != nil {
			t.Errorf("close services: %v", err)
		}
	})

	if seeded {
		root, err := os.OpenRoot(dataDir)
		if err != nil {
			t.Fatalf("open seed root: %v", err)
		}
		_, seedErr := seed.Run(context.Background(), handle.DB, root, clk)
		closeErr := root.Close()
		if seedErr != nil {
			t.Fatalf("seed.Run: %v", seedErr)
		}
		if closeErr != nil {
			t.Fatalf("close seed root: %v", closeErr)
		}
	}

	handler := app.NewHandler(app.HandlerDeps{
		Config:   cfg,
		DB:       handle.DB,
		Clock:    clk,
		Logger:   logger,
		Version:  mcpTestVersion,
		Services: services,
	})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	restClient := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	t.Cleanup(restClient.CloseIdleConnections)

	instance := &mcpInstance{
		db:         handle.DB,
		clock:      clk,
		handler:    handler,
		server:     server,
		restClient: restClient,
		logs:       logs,
	}

	res := instance.doREST(t, http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"password":"`+mcpTestPassword+`"}`), "application/json")
	if res.Status != http.StatusNoContent {
		t.Fatalf("login: status %d, want 204 (body %q)", res.Status, res.Body)
	}

	created := instance.doREST(t, http.MethodPost, "/api/v1/agent-tokens", strings.NewReader(`{"name":"`+mcpTestToken+`"}`), "application/json")
	if created.Status != http.StatusCreated {
		t.Fatalf("create Agent token: status %d, want 201 (body %q)", created.Status, created.Body)
	}
	var value apigen.AgentTokenCreated
	decodeBody(t, created.Body, &value)
	instance.tokenID = value.Token.Id
	instance.tokenValue = value.Value

	return instance
}

func (i *mcpInstance) doREST(t *testing.T, method, path string, body io.Reader, contentType string) capturedHTTPResponse {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), method, i.server.URL+path, body)
	if err != nil {
		t.Fatalf("build REST request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := i.restClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read %s %s response: %v", method, path, err)
	}

	return capturedHTTPResponse{Status: res.StatusCode, Header: res.Header.Clone(), Body: data}
}

// rawMCP sends one JSON-RPC request through the outer root handler. A distinct
// RemoteAddr lets authentication tests exercise the throttle independently of
// the trusted address that logged in through REST.
func (i *mcpInstance) rawMCP(t *testing.T, remoteAddr, authorization string, body []byte, cookies ...*http.Cookie) capturedHTTPResponse {
	t.Helper()

	if body == nil {
		body = []byte(mcpInitialize)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.RemoteAddr = remoteAddr
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	i.handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read MCP response: %v", err)
	}

	return capturedHTTPResponse{Status: res.StatusCode, Header: res.Header.Clone(), Body: data}
}

type bearerRoundTripper struct {
	base  http.RoundTripper
	token string
}

func (r bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+r.token)
	return r.base.RoundTrip(clone)
}

func (i *mcpInstance) connect(t *testing.T) *sdk.ClientSession {
	t.Helper()

	httpClient := &http.Client{
		Transport: bearerRoundTripper{base: http.DefaultTransport, token: i.tokenValue},
		Timeout:   30 * time.Second,
	}
	t.Cleanup(httpClient.CloseIdleConnections)
	client := sdk.NewClient(&sdk.Implementation{Name: "contract-test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint:             i.server.URL + "/mcp",
		HTTPClient:           httpClient,
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Errorf("close MCP session: %v", err)
		}
	})

	return session
}

func decodeBody(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode JSON %q: %v", data, err)
	}
}

func requireProblem(t *testing.T, res capturedHTTPResponse, status int, code string) apigen.Problem {
	t.Helper()
	if res.Status != status {
		t.Fatalf("status = %d, want %d (body %q)", res.Status, status, res.Body)
	}
	if got := res.Header.Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", got)
	}
	var problem apigen.Problem
	decodeBody(t, res.Body, &problem)
	if problem.Status != int32(status) || problem.Code != apigen.ErrorCode(code) {
		t.Fatalf("Problem = %s, want status %d and code %q", res.Body, status, code)
	}
	return problem
}

func requireUnauthorized(t *testing.T, res capturedHTTPResponse) {
	t.Helper()
	requireProblem(t, res, http.StatusUnauthorized, "unauthorized")
	if got := res.Header.Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want Bearer", got)
	}
}

func TestMCPAuthentication(t *testing.T) {
	instance := newMCPInstance(t, false)
	unknown := "mj_" + strings.Repeat("a", 43)

	tests := []struct {
		name          string
		authorization string
	}{
		{name: "absent"},
		{name: "wrong_scheme", authorization: "Basic " + unknown},
		{name: "empty_bearer", authorization: "Bearer"},
		{name: "malformed_token", authorization: "Bearer not-an-agent-token"},
		{name: "unknown_token", authorization: "Bearer " + unknown},
	}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := instance.rawMCP(t, fmt.Sprintf("192.0.2.%d:1000", index+1), test.authorization, nil)
			requireUnauthorized(t, res)
		})
	}

	t.Run("cookie_only", func(t *testing.T) {
		serverURL, err := url.Parse(instance.server.URL)
		if err != nil {
			t.Fatalf("parse server URL: %v", err)
		}
		var session *http.Cookie
		for _, cookie := range instance.restClient.Jar.Cookies(serverURL) {
			if strings.HasPrefix(cookie.Name, "mj_session_") {
				session = cookie
				break
			}
		}
		if session == nil {
			t.Fatal("REST login did not set a session cookie")
		}
		res := instance.rawMCP(t, "192.0.2.20:1000", "", nil, session)
		requireUnauthorized(t, res)
	})
}

func TestMCPBearerDoesNotOpenREST(t *testing.T) {
	instance := newMCPInstance(t, false)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, instance.server.URL+"/api/v1/projects", nil)
	if err != nil {
		t.Fatalf("build REST request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+instance.tokenValue)
	client := &http.Client{Timeout: 30 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("bearer-only REST request: %v", err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read REST response: %v", err)
	}
	requireProblem(t, capturedHTTPResponse{Status: res.StatusCode, Header: res.Header, Body: body}, http.StatusUnauthorized, "unauthorized")
}

func TestMCPRevokedToken(t *testing.T) {
	instance := newMCPInstance(t, false)
	path := "/api/v1/agent-tokens/" + strconv.FormatInt(instance.tokenID, 10)
	res := instance.doREST(t, http.MethodDelete, path, nil, "")
	if res.Status != http.StatusNoContent {
		t.Fatalf("revoke Agent token: status %d, want 204 (body %q)", res.Status, res.Body)
	}
	requireUnauthorized(t, instance.rawMCP(t, "192.0.2.30:1000", "Bearer "+instance.tokenValue, nil))
}

func TestMCPThrottle(t *testing.T) {
	instance := newMCPInstance(t, false)
	const remoteAddr = "192.0.2.40:1000"
	for range 5 {
		res := instance.rawMCP(t, remoteAddr, "Bearer invalid", nil)
		requireUnauthorized(t, res)
	}
	res := instance.rawMCP(t, remoteAddr, "Bearer invalid", nil)
	problem := requireProblem(t, res, http.StatusTooManyRequests, "too_many_attempts")
	if got := res.Header.Get("Retry-After"); got != "900" {
		t.Errorf("Retry-After = %q, want 900", got)
	}
	if problem.RetryAfterSeconds == nil || *problem.RetryAfterSeconds != 900 {
		t.Errorf("retryAfterSeconds = %v, want 900", problem.RetryAfterSeconds)
	}
}

func TestMCPGlobalThrottle(t *testing.T) {
	instance := newMCPInstance(t, false)
	for attempt := range 30 {
		remoteAddr := fmt.Sprintf("198.51.100.%d:1000", attempt+1)
		requireUnauthorized(t, instance.rawMCP(t, remoteAddr, "Bearer invalid", nil))
	}
	res := instance.rawMCP(t, "203.0.113.1:1000", "Bearer invalid", nil)
	requireProblem(t, res, http.StatusTooManyRequests, "too_many_attempts")
	if res.Header.Get("Retry-After") == "" {
		t.Error("global throttle response has no Retry-After")
	}
}

func TestMCPValidTokenTrustsClientIP(t *testing.T) {
	instance := newMCPInstance(t, false)
	const remoteAddr = "192.0.2.50:1000"
	res := instance.rawMCP(t, remoteAddr, "Bearer "+instance.tokenValue, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("valid initialize: status %d, want 200 (body %q)", res.Status, res.Body)
	}
	for range 6 {
		res := instance.rawMCP(t, remoteAddr, "Bearer invalid", nil)
		requireUnauthorized(t, res)
	}
}

func TestMCPAgentTokenTouch(t *testing.T) {
	instance := newMCPInstance(t, false)
	const remoteAddr = "192.0.2.60:1000"
	readLastUsed := func() sql.NullInt64 {
		t.Helper()
		var value sql.NullInt64
		if err := instance.db.QueryRowContext(context.Background(),
			`SELECT last_used_at FROM agent_tokens WHERE id = ?`, instance.tokenID).Scan(&value); err != nil {
			t.Fatalf("read last_used_at: %v", err)
		}
		return value
	}

	res := instance.rawMCP(t, remoteAddr, "Bearer "+instance.tokenValue, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("initial request: status %d, want 200 (body %q)", res.Status, res.Body)
	}
	first := readLastUsed()
	if !first.Valid || first.Int64 != mcpTestNow.UnixMilli() {
		t.Fatalf("initial last_used_at = %+v, want %d", first, mcpTestNow.UnixMilli())
	}

	instance.clock.Advance(59 * time.Second)
	res = instance.rawMCP(t, remoteAddr, "Bearer "+instance.tokenValue, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("request at +59s: status %d, want 200 (body %q)", res.Status, res.Body)
	}
	if got := readLastUsed(); !got.Valid || got.Int64 != first.Int64 {
		t.Errorf("last_used_at changed at +59s: got %+v, want %d", got, first.Int64)
	}

	instance.clock.Advance(time.Second)
	res = instance.rawMCP(t, remoteAddr, "Bearer "+instance.tokenValue, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("request at +60s: status %d, want 200 (body %q)", res.Status, res.Body)
	}
	if got, want := readLastUsed(), instance.clock.Now().UnixMilli(); !got.Valid || got.Int64 != want {
		t.Errorf("last_used_at at +60s = %+v, want %d", got, want)
	}
}

func TestMCPBodyLimit(t *testing.T) {
	instance := newMCPInstance(t, false)
	body := make([]byte, 16<<20+1)
	res := instance.rawMCP(t, "192.0.2.70:1000", "Bearer "+instance.tokenValue, body)
	requireProblem(t, res, http.StatusRequestEntityTooLarge, "payload_too_large")
}

const expectedMCPInstructions = `microjira is the Owner's personal task tracker. Words have fixed meanings:
- A Project has one Board: its Columns from left to right, each holding Tasks in order.
- A Column is Owner-named. A Final column marks its Tasks as Completed. A Column is never a "status".
- A Task has a Title, a Markdown Description (checklists are "- [ ]" lines), an optional Deadline
  (deadlineDate, optional deadlineTime), an Estimate and Time entries (minutes on a date).
- Archived Tasks are hidden from the Board; restore_task brings them back.
Rules:
- Read before you write: get_task returns "version". update_task needs it; when Title or Description
  changed meanwhile you get code "version_conflict": read the Task again, merge, retry.
- Find ids with list_projects, get_board and search_tasks; Tag ids for tagIds with list_tags.
  Never guess an id.
- get_day_plan shows the Day plan of a date: the Tasks whose planDate is that date.
- Nothing can be deleted through this server. To drop a Task, archive it.
- Dates are local dates of the Owner time zone. "Today" is the server's today, not yours.
- Images: add_attachment returns a Markdown image line; put it into the Description with update_task
  if the Owner wants the image shown there.
Answer the Owner in the language the Owner uses.`

func TestMCPInitializeAndTools(t *testing.T) {
	instance := newMCPInstance(t, false)
	session := instance.connect(t)
	initialized := session.InitializeResult()
	if initialized.ServerInfo == nil || initialized.ServerInfo.Name != "microjira" || initialized.ServerInfo.Version != mcpTestVersion {
		t.Errorf("serverInfo = %+v, want microjira %s", initialized.ServerInfo, mcpTestVersion)
	}
	if initialized.Instructions != expectedMCPInstructions {
		t.Errorf("instructions differ from mcp.md section 4\ngot:\n%s", initialized.Instructions)
	}
	capabilities := initialized.Capabilities
	if capabilities == nil || capabilities.Tools == nil {
		t.Fatal("tools capability is missing")
	}
	if capabilities.Resources != nil || capabilities.Prompts != nil || capabilities.Completions != nil || len(capabilities.Experimental) != 0 || len(capabilities.Extensions) != 0 {
		t.Errorf("capabilities = %+v, want tools only", capabilities)
	}
	encodedCapabilities, err := json.Marshal(capabilities)
	if err != nil {
		t.Fatalf("marshal capabilities: %v", err)
	}
	var capabilityWire map[string]json.RawMessage
	decodeBody(t, encodedCapabilities, &capabilityWire)
	if _, present := capabilityWire["logging"]; present {
		t.Error("capabilities advertise the deprecated logging feature")
	}

	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	wantNames := []string{
		"list_projects", "get_board", "search_tasks", "get_agenda", "list_tags",
		"get_day_plan", "get_task", "get_attachment", "get_timesheet",
	}
	if len(listed.Tools) != len(wantNames) {
		t.Fatalf("tools: got %d, want %d", len(listed.Tools), len(wantNames))
	}
	for index, tool := range listed.Tools {
		if tool.Name != wantNames[index] {
			t.Errorf("tools[%d].name = %q, want %q", index, tool.Name, wantNames[index])
		}
		if tool.Description == "" {
			t.Errorf("%s: description is empty", tool.Name)
		}
		annotations := tool.Annotations
		if annotations == nil {
			t.Errorf("%s: annotations are missing", tool.Name)
			continue
		}
		if !annotations.ReadOnlyHint {
			t.Errorf("%s: readOnlyHint = false, want true", tool.Name)
		}
		if annotations.DestructiveHint == nil || *annotations.DestructiveHint {
			t.Errorf("%s: destructiveHint = %v, want explicit false", tool.Name, annotations.DestructiveHint)
		}
		if annotations.IdempotentHint {
			t.Errorf("%s: idempotentHint = true, want false", tool.Name)
		}
		if annotations.OpenWorldHint == nil || *annotations.OpenWorldHint {
			t.Errorf("%s: openWorldHint = %v, want explicit false", tool.Name, annotations.OpenWorldHint)
		}
	}
}

func callTool(t *testing.T, session *sdk.ClientSession, name string, arguments any) *sdk.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return result
}

func requireToolSuccess(t *testing.T, result *sdk.CallToolResult) []byte {
	t.Helper()
	if result.IsError {
		t.Fatalf("tool returned isError: %+v", result.Content)
	}
	if result.StructuredContent == nil {
		t.Fatal("successful tool has no structuredContent")
	}
	structured, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structuredContent: %v", err)
	}
	if len(result.Content) != 1 {
		t.Fatalf("content: got %d items, want one compact JSON text", len(result.Content))
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("content[0] = %T, want TextContent", result.Content[0])
	}
	if text.Text != string(structured) {
		t.Errorf("text content is not compact JSON of structuredContent\ntext: %s\njson: %s", text.Text, structured)
	}
	return structured
}

func TestMCPValidationAndProtocolErrors(t *testing.T) {
	instance := newMCPInstance(t, false)
	session := instance.connect(t)

	result := callTool(t, session, "get_task", map[string]any{"taskId": "not-an-integer"})
	if !result.IsError {
		t.Fatal("invalid arguments did not return an error tool result")
	}
	if result.StructuredContent != nil {
		t.Errorf("invalid arguments returned structuredContent: %#v", result.StructuredContent)
	}
	if len(result.Content) != 1 {
		t.Fatalf("invalid arguments content: got %d items, want one", len(result.Content))
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("invalid arguments content[0] = %T, want TextContent", result.Content[0])
	}
	var problem struct {
		Code   string `json:"code"`
		Status int    `json:"status"`
		Title  string `json:"title"`
	}
	decodeBody(t, []byte(text.Text), &problem)
	if problem.Code != "validation_failed" || problem.Status != http.StatusBadRequest || problem.Title == "" {
		t.Errorf("invalid arguments Problem = %s, want validation_failed, status 400 and a title", text.Text)
	}

	result = callTool(t, session, "get_task", map[string]any{"taskId": 999999})
	if !result.IsError || result.StructuredContent != nil || len(result.Content) != 1 {
		t.Fatalf("REST Problem mapping: isError=%t structured=%#v content=%d", result.IsError, result.StructuredContent, len(result.Content))
	}
	text, ok = result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("REST Problem content[0] = %T, want TextContent", result.Content[0])
	}
	requireJSONEqual(t, []byte(text.Text), []byte(`{"code":"not_found","status":404,"title":"Not Found"}`))

	unknown, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "not_a_tool", Arguments: map[string]any{}})
	if err == nil {
		t.Fatalf("unknown tool returned a tool result instead of a JSON-RPC error: %+v", unknown)
	}
}

func TestMCPAccessLog(t *testing.T) {
	instance := newMCPInstance(t, false)
	session := instance.connect(t)
	const argumentSentinel = "argument-sentinel-never-log"
	result := callTool(t, session, "search_tasks", map[string]any{"query": argumentSentinel})
	requireToolSuccess(t, result)

	logText := instance.logs.String()
	if strings.Contains(logText, "mj_") || strings.Contains(logText, instance.tokenValue) {
		t.Error("access log contains an Agent token value or Authorization secret")
	}
	if strings.Contains(logText, argumentSentinel) {
		t.Error("access log contains tool arguments")
	}

	found := false
	scanner := bufio.NewScanner(strings.NewReader(logText))
	for scanner.Scan() {
		var record map[string]json.RawMessage
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			continue
		}
		var message, path string
		_ = json.Unmarshal(record["msg"], &message)
		_ = json.Unmarshal(record["path"], &path)
		if message != "http request" || path != "/mcp" {
			continue
		}
		var toolName string
		_ = json.Unmarshal(record["toolName"], &toolName)
		if toolName != "search_tasks" {
			continue
		}
		if string(record["agentTokenId"]) != strconv.FormatInt(instance.tokenID, 10) {
			t.Errorf("agentTokenId = %s, want %d", record["agentTokenId"], instance.tokenID)
		}
		found = true
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan logs: %v", err)
	}
	if !found {
		t.Errorf("no /mcp access log record with toolName search_tasks and agentTokenId %d", instance.tokenID)
	}
}

// recordREST captures a reference REST response and validates status, media
// type, headers and body against the operation's OpenAPI response. Read-tool
// outputs below are composed from these unchanged response bodies.
func (i *mcpInstance) recordREST(t *testing.T, operationID, method, path string) capturedHTTPResponse {
	t.Helper()
	res := i.doREST(t, method, path, nil, "")

	spec, err := apigen.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatalf("build OpenAPI router: %v", err)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, "http://microjira.test"+path, nil)
	if err != nil {
		t.Fatalf("build validation request: %v", err)
	}
	route, pathParams, err := router.FindRoute(req)
	if err != nil {
		t.Fatalf("find OpenAPI route for %s %s: %v", method, path, err)
	}
	if route.Operation.OperationID != operationID {
		t.Fatalf("%s %s resolved to %s, want %s", method, path, route.Operation.OperationID, operationID)
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: pathParams, Route: route},
		Status:                 res.Status,
		Header:                 res.Header,
	}
	input.SetBodyBytes(res.Body)
	if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
		t.Errorf("%s response does not match OpenAPI: %v (body %q)", operationID, err, res.Body)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("%s: status %d, want 200 (body %q)", operationID, res.Status, res.Body)
	}
	return res
}

func normalizedJSON(t *testing.T, data []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode JSON %q: %v", data, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		t.Fatalf("JSON has trailing data: %q", data)
	}
	return value
}

func requireJSONEqual(t *testing.T, got, want []byte) {
	t.Helper()
	gotValue := normalizedJSON(t, got)
	wantValue := normalizedJSON(t, want)
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("JSON differs\ngot:  %s\nwant: %s", got, want)
	}
}

func requireToolJSON(t *testing.T, result *sdk.CallToolResult, expected any) []byte {
	t.Helper()
	got := requireToolSuccess(t, result)
	want, err := json.Marshal(expected)
	if err != nil {
		t.Fatalf("marshal expected tool output: %v", err)
	}
	requireJSONEqual(t, got, want)
	return got
}

func decodeStructured[T any](t *testing.T, result *sdk.CallToolResult) T {
	t.Helper()
	data := requireToolSuccess(t, result)
	var value T
	decodeBody(t, data, &value)
	return value
}

type rawProjectColumns struct {
	Project json.RawMessage `json:"project"`
	Columns json.RawMessage `json:"columns"`
}

type searchMatch struct {
	ProjectID   int64       `json:"projectId"`
	ProjectName string      `json:"projectName"`
	ColumnID    int64       `json:"columnId"`
	ColumnName  string      `json:"columnName"`
	Card        apigen.Card `json:"card"`
}

func TestMCPSeededReadTools(t *testing.T) {
	instance := newMCPInstance(t, true)
	session := instance.connect(t)

	projectsResponse := instance.recordREST(t, "listProjects", http.MethodGet, "/api/v1/projects")
	var projects []apigen.Project
	decodeBody(t, projectsResponse.Body, &projects)
	var rawProjects []json.RawMessage
	decodeBody(t, projectsResponse.Body, &rawProjects)
	if len(projects) != 3 || projects[0].Name != "Дом" || projects[1].Name != "Работа" || projects[2].Name != "Ремонт" {
		t.Fatalf("seed Projects are not in sidebar order: %+v", projects)
	}

	boardResponses := make(map[int64]capturedHTTPResponse, len(projects))
	boards := make(map[int64]apigen.Board, len(projects))
	expectedProjectItems := make([]rawProjectColumns, 0, len(projects))
	for index, project := range projects {
		path := "/api/v1/projects/" + strconv.FormatInt(project.Id, 10) + "/board"
		response := instance.recordREST(t, "getBoard", http.MethodGet, path)
		boardResponses[project.Id] = response
		var board apigen.Board
		decodeBody(t, response.Body, &board)
		boards[project.Id] = board
		var rawBoard struct {
			Columns json.RawMessage `json:"columns"`
		}
		decodeBody(t, response.Body, &rawBoard)
		expectedProjectItems = append(expectedProjectItems, rawProjectColumns{Project: rawProjects[index], Columns: rawBoard.Columns})
	}

	t.Run("list_projects", func(t *testing.T) {
		result := callTool(t, session, "list_projects", map[string]any{})
		requireToolJSON(t, result, struct {
			Projects []rawProjectColumns `json:"projects"`
		}{Projects: expectedProjectItems})
	})

	home := projects[0]
	t.Run("get_board", func(t *testing.T) {
		result := callTool(t, session, "get_board", map[string]any{"projectId": home.Id})
		requireToolJSON(t, result, struct {
			Board json.RawMessage `json:"board"`
		}{Board: boardResponses[home.Id].Body})
		var output struct {
			Board apigen.Board `json:"board"`
		}
		decodeBody(t, requireToolSuccess(t, result), &output)
		if len(output.Board.Columns) != 3 || output.Board.Columns[0].Name != "Сделать" || output.Board.Columns[1].Name != "В работе" || output.Board.Columns[2].Name != "Готово" {
			t.Errorf("Дом Columns are not in Board order: %+v", output.Board.Columns)
		}
	})

	referenceSearch := func(query string, selected ...int64) []searchMatch {
		t.Helper()
		var expected []searchMatch
		for _, project := range projects {
			if len(selected) != 0 && project.Id != selected[0] {
				continue
			}
			projectPath := "/api/v1/projects/" + strconv.FormatInt(project.Id, 10)
			searchResponse := instance.recordREST(t, "searchTasks", http.MethodGet, projectPath+"/search?q="+url.QueryEscape(query))
			var ids apigen.SearchResult
			decodeBody(t, searchResponse.Body, &ids)
			matching := make(map[int64]bool, len(ids.TaskIds))
			for _, id := range ids.TaskIds {
				matching[id] = true
			}
			board := boards[project.Id]
			columnNames := make(map[int64]string, len(board.Columns))
			for _, column := range board.Columns {
				columnNames[column.Id] = column.Name
			}
			// Board order, not search response order, is the MCP contract.
			for _, card := range board.Cards {
				if matching[card.Id] {
					expected = append(expected, searchMatch{
						ProjectID: project.Id, ProjectName: project.Name,
						ColumnID: card.ColumnId, ColumnName: columnNames[card.ColumnId], Card: card,
					})
				}
			}
		}
		return expected
	}

	t.Run("search_tasks_in_project_and_board_order", func(t *testing.T) {
		expected := referenceSearch("а")
		if len(expected) < 5 {
			t.Fatalf("reference search has only %d matches; order is not exercised", len(expected))
		}
		result := callTool(t, session, "search_tasks", map[string]any{"query": "а"})
		requireToolJSON(t, result, struct {
			Matches []searchMatch `json:"matches"`
		}{Matches: expected})
	})

	t.Run("search_tasks_faucet_metadata", func(t *testing.T) {
		expected := referenceSearch("кран")
		result := callTool(t, session, "search_tasks", map[string]any{"query": "кран"})
		requireToolJSON(t, result, struct {
			Matches []searchMatch `json:"matches"`
		}{Matches: expected})
		var output struct {
			Matches []searchMatch `json:"matches"`
		}
		decodeBody(t, requireToolSuccess(t, result), &output)
		var match *searchMatch
		for index := range output.Matches {
			if output.Matches[index].Card.Title == "Починить кран на кухне" {
				match = &output.Matches[index]
				break
			}
		}
		if match == nil {
			t.Fatal("кран results do not contain Починить кран на кухне")
		}
		// seed.md wins the documented AC-6 conflict: the faucet is in В работе.
		if match.ProjectName != "Дом" || match.ColumnName != "В работе" {
			t.Errorf("faucet match = %+v, want Дом / В работе / Починить кран на кухне", match)
		}
		if match.Card.SpentMinutes != 30 || match.Card.EstimateMinutes == nil || *match.Card.EstimateMinutes != 60 || match.Card.AttachmentCount != 1 || match.Card.ChecklistDone != 1 || match.Card.ChecklistTotal != 3 {
			t.Errorf("faucet seed metadata = %+v", match.Card)
		}
	})

	t.Run("search_tasks_project_filter", func(t *testing.T) {
		expected := referenceSearch("кран", home.Id)
		result := callTool(t, session, "search_tasks", map[string]any{"query": "кран", "projectId": home.Id})
		requireToolJSON(t, result, struct {
			Matches []searchMatch `json:"matches"`
		}{Matches: expected})
	})

	t.Run("get_agenda", func(t *testing.T) {
		response := instance.recordREST(t, "getAgenda", http.MethodGet, "/api/v1/agenda")
		result := callTool(t, session, "get_agenda", map[string]any{})
		requireToolJSON(t, result, struct {
			Agenda json.RawMessage `json:"agenda"`
		}{Agenda: response.Body})
		output := decodeStructured[struct {
			Agenda apigen.Agenda `json:"agenda"`
		}](t, result)
		if len(output.Agenda.Overdue) == 0 || output.Agenda.Overdue[0].Title != "Купить краску" || output.Agenda.OverdueTotal != 3 {
			t.Errorf("Agenda overdue values = %+v, total %d", output.Agenda.Overdue, output.Agenda.OverdueTotal)
		}
	})

	t.Run("list_tags", func(t *testing.T) {
		response := instance.recordREST(t, "listTags", http.MethodGet, "/api/v1/tags")
		result := callTool(t, session, "list_tags", map[string]any{})
		requireToolJSON(t, result, struct {
			Tags json.RawMessage `json:"tags"`
		}{Tags: response.Body})
		output := decodeStructured[struct {
			Tags []apigen.Tag `json:"tags"`
		}](t, result)
		wantNames := []string{"выходной", "дача", "дом", "здоровье", "нет сил", "работа", "спорт", "тяжёлое"}
		if len(output.Tags) != len(wantNames) {
			t.Fatalf("Tags: got %d, want 8", len(output.Tags))
		}
		for index, name := range wantNames {
			if output.Tags[index].Name != name {
				t.Errorf("tags[%d].name = %q, want %q", index, output.Tags[index].Name, name)
			}
		}
	})

	t.Run("get_day_plan_defaults_to_today", func(t *testing.T) {
		response := instance.recordREST(t, "getDayPlan", http.MethodGet, "/api/v1/plan")
		result := callTool(t, session, "get_day_plan", map[string]any{})
		requireToolJSON(t, result, struct {
			DayPlan json.RawMessage `json:"dayPlan"`
		}{DayPlan: response.Body})
		output := decodeStructured[struct {
			DayPlan apigen.DayPlan `json:"dayPlan"`
		}](t, result)
		wantTitles := []string{"Подготовить отчёт за квартал", "Починить кран на кухне", "Выбрать плитку для ванной", "Заменить лампочку в коридоре"}
		if string(output.DayPlan.Date) != "2026-10-14" || len(output.DayPlan.Planned) != len(wantTitles) {
			t.Fatalf("Day plan date/planned = %s/%+v", output.DayPlan.Date, output.DayPlan.Planned)
		}
		for index, title := range wantTitles {
			if output.DayPlan.Planned[index].Title != title {
				t.Errorf("planned[%d].title = %q, want %q", index, output.DayPlan.Planned[index].Title, title)
			}
		}
	})

	var faucet apigen.Card
	for _, card := range boards[home.Id].Cards {
		if card.Title == "Починить кран на кухне" {
			faucet = card
			break
		}
	}
	if faucet.Id == 0 {
		t.Fatal("seed Board has no faucet Task")
	}
	var attachmentsResponse capturedHTTPResponse
	t.Run("get_task", func(t *testing.T) {
		taskPath := "/api/v1/tasks/" + strconv.FormatInt(faucet.Id, 10)
		taskResponse := instance.recordREST(t, "getTask", http.MethodGet, taskPath)
		attachmentsResponse = instance.recordREST(t, "listAttachments", http.MethodGet, taskPath+"/attachments")
		entriesResponse := instance.recordREST(t, "listTimeEntries", http.MethodGet, taskPath+"/time-entries")
		result := callTool(t, session, "get_task", map[string]any{"taskId": faucet.Id})
		requireToolJSON(t, result, struct {
			Task        json.RawMessage `json:"task"`
			Attachments json.RawMessage `json:"attachments"`
			TimeEntries json.RawMessage `json:"timeEntries"`
		}{Task: taskResponse.Body, Attachments: attachmentsResponse.Body, TimeEntries: entriesResponse.Body})
		output := decodeStructured[struct {
			Task        apigen.Task         `json:"task"`
			Attachments []apigen.Attachment `json:"attachments"`
			TimeEntries []apigen.TimeEntry  `json:"timeEntries"`
		}](t, result)
		if output.Task.Title != "Починить кран на кухне" || len(output.Attachments) != 1 || output.Attachments[0].FileName != "кран.png" || len(output.TimeEntries) != 1 || output.TimeEntries[0].Minutes != 30 {
			t.Errorf("faucet get_task output = %+v", output)
		}
	})

	t.Run("get_attachment", func(t *testing.T) {
		var attachments []apigen.Attachment
		decodeBody(t, attachmentsResponse.Body, &attachments)
		if len(attachments) != 1 {
			t.Fatalf("faucet Attachments = %d, want 1", len(attachments))
		}
		attachment := attachments[0]
		path := "/api/v1/attachments/" + strconv.FormatInt(attachment.Id, 10)
		fileResponse := instance.recordREST(t, "getAttachmentFile", http.MethodGet, path)
		result := callTool(t, session, "get_attachment", map[string]any{"attachmentId": attachment.Id})
		if result.IsError {
			t.Fatalf("get_attachment returned isError: %+v", result.Content)
		}
		if result.StructuredContent != nil {
			t.Errorf("get_attachment structuredContent = %#v, want none", result.StructuredContent)
		}
		if len(result.Content) != 2 {
			t.Fatalf("get_attachment content: got %d items, want image and text", len(result.Content))
		}
		image, ok := result.Content[0].(*sdk.ImageContent)
		if !ok {
			t.Fatalf("get_attachment content[0] = %T, want ImageContent", result.Content[0])
		}
		if image.MIMEType != "image/png" || !bytes.Equal(image.Data, fileResponse.Body) {
			t.Errorf("image content type/data = %q/%d bytes, want image/png/%d bytes", image.MIMEType, len(image.Data), len(fileResponse.Body))
		}
		decoded, err := png.Decode(bytes.NewReader(image.Data))
		if err != nil {
			t.Fatalf("decode returned PNG: %v", err)
		}
		if bounds := decoded.Bounds(); bounds.Dx() != 1200 || bounds.Dy() != 800 {
			t.Errorf("returned PNG dimensions = %dx%d, want 1200x800", bounds.Dx(), bounds.Dy())
		}
		text, ok := result.Content[1].(*sdk.TextContent)
		if !ok {
			t.Fatalf("get_attachment content[1] = %T, want TextContent", result.Content[1])
		}
		var metadata struct {
			AttachmentID int64  `json:"attachmentId"`
			FileName     string `json:"fileName"`
			ContentType  string `json:"contentType"`
			SizeBytes    int64  `json:"sizeBytes"`
			Width        int32  `json:"width"`
			Height       int32  `json:"height"`
		}
		decodeBody(t, []byte(text.Text), &metadata)
		if metadata.AttachmentID != attachment.Id || metadata.FileName != "кран.png" || metadata.ContentType != "image/png" || metadata.SizeBytes != int64(len(fileResponse.Body)) || metadata.Width != 1200 || metadata.Height != 800 {
			t.Errorf("Attachment metadata = %+v", metadata)
		}
	})

	t.Run("get_timesheet_current_week", func(t *testing.T) {
		response := instance.recordREST(t, "getTimesheet", http.MethodGet, "/api/v1/timesheet")
		result := callTool(t, session, "get_timesheet", map[string]any{})
		requireToolJSON(t, result, struct {
			Timesheet json.RawMessage `json:"timesheet"`
		}{Timesheet: response.Body})
		output := decodeStructured[struct {
			Timesheet apigen.Timesheet `json:"timesheet"`
		}](t, result)
		if string(output.Timesheet.Week) != "2026-W42" || output.Timesheet.TotalMinutes != 655 {
			t.Errorf("current Timesheet week/total = %s/%d, want 2026-W42/655", output.Timesheet.Week, output.Timesheet.TotalMinutes)
		}
	})

	t.Run("get_timesheet_project_filter", func(t *testing.T) {
		work := projects[1]
		path := "/api/v1/timesheet?projectId=" + strconv.FormatInt(work.Id, 10)
		response := instance.recordREST(t, "getTimesheet", http.MethodGet, path)
		result := callTool(t, session, "get_timesheet", map[string]any{"projectId": work.Id})
		requireToolJSON(t, result, struct {
			Timesheet json.RawMessage `json:"timesheet"`
		}{Timesheet: response.Body})
		output := decodeStructured[struct {
			Timesheet apigen.Timesheet `json:"timesheet"`
		}](t, result)
		if output.Timesheet.TotalMinutes != 435 {
			t.Errorf("Работа Timesheet total = %d, want 435", output.Timesheet.TotalMinutes)
		}
		for _, day := range output.Timesheet.Days {
			for _, entry := range day.Entries {
				if entry.ProjectId != work.Id {
					t.Errorf("Project filter returned entry of Project %d", entry.ProjectId)
				}
			}
		}
	})
}
