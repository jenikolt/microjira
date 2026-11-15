// server.go builds the /mcp endpoint of docs/spec/mcp.md: the go-sdk server, its
// tool registry, the transport options of section 1 and the order section 5
// presents the tools in.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"microjira/internal/apigen"
	"microjira/internal/auth"
	"microjira/internal/httpapi"
)

// bodyLimit is the request body limit of /mcp (mcp.md 1): a 10 MiB image in
// base64 inside the JSON-RPC envelope is about 13.4 MiB.
const bodyLimit int64 = 16 << 20

// Deps are the dependencies of the endpoint. The REST caller shares the /api/v1
// pipeline of the process with the browser, so a tool runs exactly the
// operations the web app runs (mcp.md 3).
type Deps struct {
	API     http.Handler
	Auth    *auth.Service
	Logger  *slog.Logger
	Version string
}

// endpoint is the MCP server of the Instance and the layers in front of it.
type endpoint struct {
	api    *apiClient
	auth   *auth.Service
	logger *slog.Logger
	// order lists the tool names in the order of mcp.md section 5, the order
	// tools/list answers with.
	order []string
}

// New builds the handler of /mcp: the body limit, the Agent token check and the
// stateless go-sdk Streamable HTTP handler with the read tools of section 5.
// Parts C add the write tools to the same registry.
func New(d Deps) http.Handler {
	e := &endpoint{
		api:    newAPIClient(d.API),
		auth:   d.Auth,
		logger: d.Logger,
	}

	server := sdk.NewServer(
		&sdk.Implementation{Name: "microjira", Version: d.Version},
		&sdk.ServerOptions{
			Instructions: instructions,
			// Tools only: no resources, prompts, sampling, completions or logging
			// capability (mcp.md 1).
			Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}},
			Logger:       d.Logger,
		},
	)
	e.registerReadTools(server)

	streamable := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{
			Stateless: true,
			// One JSON answer per request, no SSE stream (mcp.md 1).
			JSONResponse: true,
			// A reverse proxy on the same host arrives from loopback with the public
			// Host; the bearer token already stops DNS rebinding (mcp.md 1).
			DisableLocalhostProtection: true,
			MaxRequestBodyBytes:        bodyLimit,
			Logger:                     d.Logger,
		},
	)

	var handler http.Handler = streamable
	handler = e.restoreToolOrder(handler)
	handler = e.requireAgentToken(handler)
	handler = limitBody(handler)

	return handler
}

// outcome is what one tool answers: the structured output of the table in
// mcp.md section 5, or, for get_attachment, hand-built contents.
type outcome struct {
	structured any
	content    []sdk.Content
}

// structuredOut is the outcome of every tool of section 5 but get_attachment.
func structuredOut(value any) outcome {
	return outcome{structured: value}
}

// toolFunc runs one tool with its validated input.
type toolFunc[In any] func(ctx context.Context, in In) (outcome, *failure)

// addTool registers one tool. The input template is the JSON schema the go-sdk
// would derive from In, so clients see the REST field types and descriptions
// (mcp.md 5, Notes); the arguments are validated here, by the same resolved
// schema, so a bad argument becomes the validation_failed tool result of
// section 3 instead of the SDK's own error text.
func (e *endpoint) addTool[In any](server *sdk.Server, tool *sdk.Tool, run toolFunc[In]) {
	schema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("mcp: input schema of %s: %v", tool.Name, err))
	}

	resolved, err := schema.Resolve(nil)
	if err != nil {
		panic(fmt.Sprintf("mcp: resolve the input schema of %s: %v", tool.Name, err))
	}

	tool.InputSchema = schema

	server.AddTool(tool, func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		recordToolName(ctx, tool.Name)

		arguments := json.RawMessage(nil)
		if req.Params != nil {
			arguments = req.Params.Arguments
		}

		var generic any = map[string]any{}
		if len(arguments) > 0 {
			// jsonschema-go reads the decoded float64 form; its json.Number
			// handling reports every number as a string. The raw arguments are
			// unmarshaled into In below, so no id is rounded anywhere.
			if err := json.Unmarshal(arguments, &generic); err != nil {
				return failureResult(validationFailure()), nil
			}
		}

		if err := resolved.Validate(generic); err != nil {
			return failureResult(validationFailure()), nil
		}

		var in In
		if len(arguments) > 0 {
			if err := json.Unmarshal(arguments, &in); err != nil {
				return failureResult(validationFailure()), nil
			}
		}

		out, fail := run(ctx, in)
		if fail != nil {
			return failureResult(fail), nil
		}

		return successResult(out)
	})

	e.order = append(e.order, tool.Name)
}

// successResult turns an outcome into the tool result of mcp.md section 3: the
// object as structuredContent and the same object as one compact JSON text.
// Both are the same canonical JSON, so a client that re-marshals the structured
// content reads the text it got.
func successResult(out outcome) (*sdk.CallToolResult, error) {
	if out.content != nil {
		return &sdk.CallToolResult{Content: out.content}, nil
	}

	canonical, err := canonicalJSON(out.structured)
	if err != nil {
		return nil, fmt.Errorf("mcp: marshal the tool output: %w", err)
	}

	return &sdk.CallToolResult{
		StructuredContent: json.RawMessage(canonical),
		Content:           []sdk.Content{&sdk.TextContent{Text: string(canonical)}},
	}, nil
}

// failureResult is the isError tool result of a failed call: one text content
// with the JSON body, no structuredContent (mcp.md 3).
func failureResult(fail *failure) *sdk.CallToolResult {
	canonical, err := canonicalJSON(fail.payload)
	if err != nil {
		canonical = []byte(`{"code":"internal","status":500,"title":"Internal Server Error"}`)
	}

	return &sdk.CallToolResult{
		IsError: true,
		Content: []sdk.Content{&sdk.TextContent{Text: string(canonical)}},
	}
}

// canonicalJSON re-encodes value the way an MCP client reads it: numbers as
// JSON numbers, object keys sorted. The text content of a tool result and its
// structuredContent must be byte-identical after that round trip.
func canonicalJSON(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	var generic any
	if err := json.Unmarshal(encoded, &generic); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	return json.Marshal(generic)
}

// readAnnotations is the annotation set of every read tool of mcp.md 3:
// readOnlyHint true, destructiveHint and openWorldHint explicit false,
// idempotentHint false.
func readAnnotations() *sdk.ToolAnnotations {
	return annotations(true, false)
}

func annotations(readOnly, idempotent bool) *sdk.ToolAnnotations {
	destructive, openWorld := false, false

	return &sdk.ToolAnnotations{
		ReadOnlyHint:    readOnly,
		DestructiveHint: &destructive,
		IdempotentHint:  idempotent,
		OpenWorldHint:   &openWorld,
	}
}

// limitBody bounds the body of /mcp before any layer reads it (mcp.md 1). A
// Content-Length above the limit is the 413 at once; a streamed body runs into
// the same limit through http.MaxBytesReader.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > bodyLimit {
			httpapi.WriteProblem(w, r, httpapi.NewError(http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge))

			return
		}

		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
		}

		next.ServeHTTP(w, r)
	})
}

// restoreToolOrder answers tools/list in the order of mcp.md section 5. The
// go-sdk holds its tools in a set sorted by name, so the documented order is
// restored after the SDK wrote its one JSON answer; every other answer passes
// through untouched.
func (e *endpoint) restoreToolOrder(next http.Handler) http.Handler {
	rank := make(map[string]int, len(e.order))
	for index, name := range e.order {
		rank[name] = index
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &orderWriter{ResponseWriter: w, rank: rank}
		next.ServeHTTP(writer, r)
		writer.finish()
	})
}

// toolsListLimit bounds what orderWriter buffers while it decides whether the
// answer is a tools/list: the list of section 5 is far smaller.
const toolsListLimit = 64 << 10

// orderWriter buffers the first JSON answer of the SDK and reorders a
// tools/list result before it reaches the client.
type orderWriter struct {
	http.ResponseWriter

	rank map[string]int

	buffer  []byte
	status  int
	decided bool
	// mu serialises Write, Flush and finish: the go-sdk may answer from another
	// goroutine than the one that called ServeHTTP.
	mu sync.Mutex
}

// WriteHeader records the status until the answer is known to be a tools list.
func (w *orderWriter) WriteHeader(status int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.decided {
		if w.status == 0 {
			w.status = status
		}

		return
	}

	w.ResponseWriter.WriteHeader(status)
}

// Write buffers the answer until it is known to be a tools list. A body too
// large for one is passed through untouched, so a downloaded image is not
// copied.
func (w *orderWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.decided {
		return w.ResponseWriter.Write(data)
	}

	if len(w.buffer)+len(data) > toolsListLimit {
		w.flush()

		return w.ResponseWriter.Write(data)
	}

	w.buffer = append(w.buffer, data...)

	if _, ok := w.probe(); ok {
		w.flush()
	}

	return len(data), nil
}

// Flush sends what is buffered, so a streaming answer never waits for the
// order decision.
func (w *orderWriter) Flush() {
	w.mu.Lock()
	w.flush()
	w.mu.Unlock()

	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *orderWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// finish sends an answer the SDK never completed as JSON, such as a plain-text
// error.
func (w *orderWriter) finish() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.decided {
		return
	}

	w.flush()
}

// flush writes the buffered answer, reordered when it is a tools list.
func (w *orderWriter) flush() {
	if w.decided {
		return
	}

	w.decided = true

	body := w.buffer
	if _, ok := w.probe(); ok {
		if ordered, err := reorderTools(body, w.rank); err == nil {
			body = ordered
		}
	}

	if w.status != 0 {
		w.ResponseWriter.WriteHeader(w.status)
	}

	if len(body) > 0 {
		_, _ = w.ResponseWriter.Write(body)
	}
}

// probe reports whether the buffered bytes are a complete tools/list answer.
func (w *orderWriter) probe() (toolsListProbe, bool) {
	var probe toolsListProbe
	if len(w.buffer) == 0 || json.Unmarshal(w.buffer, &probe) != nil {
		return probe, false
	}

	return probe, probe.Result.Tools != nil
}

// toolsListProbe is the only part of a JSON-RPC answer orderWriter reads.
type toolsListProbe struct {
	Result struct {
		Tools []json.RawMessage `json:"tools"`
	} `json:"result"`
}

// reorderTools rewrites a tools/list answer with the tools in rank order.
func reorderTools(body []byte, rank map[string]int) ([]byte, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}

	var result map[string]json.RawMessage
	if err := json.Unmarshal(envelope["result"], &result); err != nil {
		return nil, err
	}

	var tools []json.RawMessage
	if err := json.Unmarshal(result["tools"], &tools); err != nil {
		return nil, err
	}

	type rankedTool struct {
		raw  json.RawMessage
		name string
		rank int
	}

	ranked := make([]rankedTool, 0, len(tools))

	for index, raw := range tools {
		var tool struct {
			Name string `json:"name"`
		}

		if err := json.Unmarshal(raw, &tool); err != nil {
			return nil, err
		}

		position, known := rank[tool.Name]
		if !known {
			position = len(rank) + index
		}

		ranked = append(ranked, rankedTool{raw: raw, name: tool.Name, rank: position})
	}

	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].rank < ranked[j].rank })

	ordered := make([]json.RawMessage, len(ranked))
	for index, tool := range ranked {
		ordered[index] = tool.raw
	}

	toolsJSON, err := json.Marshal(ordered)
	if err != nil {
		return nil, err
	}

	result["tools"] = toolsJSON

	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	envelope["result"] = resultJSON

	return json.Marshal(envelope)
}

// instructions is the server `instructions` string of mcp.md section 4,
// verbatim.
const instructions = `microjira is the Owner's personal task tracker. Words have fixed meanings:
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
