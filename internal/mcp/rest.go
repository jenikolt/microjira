// rest.go runs the REST operations of api/openapi.yaml in-process for the MCP
// tools (mcp.md 3). A tool builds an http.Request and serves it through the
// /api/v1 pipeline of internal/app, so the request validator, the strict server
// and the Problem mapping are the ones the web app gets; no tool reaches the
// database by another path.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"microjira/internal/apigen"
)

// apiOrigin is the authority of the in-process requests; the /api/v1 pipeline
// routes on the path only.
const apiOrigin = "http://microjira.instance"

// apiClient calls the /api/v1 handler chain below the session check.
type apiClient struct {
	handler http.Handler
}

// newAPIClient returns a caller over the one API pipeline of the process.
func newAPIClient(handler http.Handler) *apiClient {
	return &apiClient{handler: handler}
}

// restResponse is the answer of one in-process call.
type restResponse struct {
	status int
	header http.Header
	body   []byte
}

// failure is the tool result of a failed call (mcp.md 3): the Problem fields as
// one JSON object. It is never an MCP protocol error, so the Agent sees the code
// and can correct itself.
type failure struct {
	payload map[string]any
}

// problemFailure maps a REST Problem to the tool result of mcp.md 3.
func problemFailure(problem apigen.Problem) *failure {
	payload := map[string]any{
		"code":   string(problem.Code),
		"status": int(problem.Status),
		"title":  problem.Title,
	}

	if problem.Errors != nil && len(*problem.Errors) > 0 {
		fields := make(map[string]any, len(*problem.Errors))
		for field, code := range *problem.Errors {
			fields[field] = string(code)
		}

		payload["errors"] = fields
	}

	if problem.CurrentVersion != nil {
		payload["currentVersion"] = *problem.CurrentVersion
	}

	return &failure{payload: payload}
}

// validationFailure is the 400 validation_failed of an argument that breaks the
// tool's input schema (mcp.md 3).
func validationFailure() *failure {
	return problemFailure(apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusBadRequest),
		Status: http.StatusBadRequest,
		Code:   apigen.ErrorCodeValidationFailed,
	})
}

// internalFailure is a call that produced no Problem at all: a broken pipeline,
// never a client mistake.
func internalFailure() *failure {
	return problemFailure(apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusInternalServerError),
		Status: http.StatusInternalServerError,
		Code:   apigen.ErrorCodeInternal,
	})
}

// get serves one GET operation with its query.
func (c *apiClient) get(ctx context.Context, path string, query url.Values) (restResponse, *failure) {
	return c.do(ctx, http.MethodGet, path, query, "", nil)
}

// do serves one request through the API pipeline and turns a Problem answer
// into the tool failure of mcp.md 3.
func (c *apiClient) do(ctx context.Context, method, path string, query url.Values, contentType string, body []byte) (restResponse, *failure) {
	target := apiOrigin + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var reader io.Reader

	if body != nil {
		reader = bytes.NewReader(body)
	}

	request, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return restResponse{}, internalFailure()
	}

	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	request.Header.Set("Accept", "application/json")

	recorder := &recordedResponse{header: make(http.Header)}
	c.handler.ServeHTTP(recorder, request)

	response := restResponse{
		status: recorder.statusCode(),
		header: recorder.header,
		body:   recorder.body.Bytes(),
	}

	if response.status >= http.StatusBadRequest {
		return response, problemFromBody(response.body)
	}

	return response, nil
}

// problemFromBody decodes the Problem of a failed call.
func problemFromBody(body []byte) *failure {
	var problem apigen.Problem

	if err := json.Unmarshal(body, &problem); err != nil || problem.Code == "" {
		return internalFailure()
	}

	return problemFailure(problem)
}

// recordedResponse is the http.ResponseWriter of one in-process call. The
// pipeline answers one complete body per request, so a buffer is enough.
type recordedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

// Header returns the header the pipeline writes.
func (r *recordedResponse) Header() http.Header {
	return r.header
}

// WriteHeader records the first status.
func (r *recordedResponse) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

// Write records the body and an implicit 200.
func (r *recordedResponse) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	return r.body.Write(data)
}

// statusCode is the status of the answer, 200 when the pipeline never set one.
func (r *recordedResponse) statusCode() int {
	if r.status == 0 {
		return http.StatusOK
	}

	return r.status
}
