//go:build mockfixtures

// mockfixtures_test.go records the fixtures of the mockup app (task 044, ADR
// 0008): it reads web/mockups/fixtures/requests.json, answers every request
// through the real router of the harness at the seed now, and writes each
// answer under web/mockups/fixtures/recorded/<instance>/. The recorded folder is
// generated: `go tool task mockups:fixtures` rewrites it, nobody edits it.
package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"microjira/internal/apigen"
	"microjira/internal/seed"
)

const (
	// mockRequestsFile is the request list, relative to this package.
	mockRequestsFile = "../../web/mockups/fixtures/requests.json"
	// mockRecordedDir is the generated folder, relative to this package.
	mockRecordedDir = "../../web/mockups/fixtures/recorded"
	// mockInstanceSeed is an Instance seeded with seed.md at the harness clock.
	mockInstanceSeed = "seed"
	// mockInstanceFresh is an Instance without any data.
	mockInstanceFresh = "fresh"
)

// mockRequest is one entry of requests.json.
type mockRequest struct {
	Instance string `json:"instance"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Query    string `json:"query,omitempty"`
}

// mockRecording is one entry of recorded/<instance>/index.json: the request
// with its placeholders resolved, and the answer. File is the body file next
// to index.json, empty for an answer without a body.
type mockRecording struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Query       string `json:"query"`
	Status      int    `json:"status"`
	ContentType string `json:"contentType"`
	File        string `json:"file"`
}

// mockIDs maps the names of one Instance to their ids. A Column is named
// "<Project>/<Column>", because Column names repeat across Projects.
type mockIDs struct {
	Projects    map[string]int64 `json:"projects"`
	Columns     map[string]int64 `json:"columns"`
	Tasks       map[string]int64 `json:"tasks"`
	Attachments map[string]int64 `json:"attachments"`
}

// mockPlaceholder is `{kind:name}` inside a path or a query.
var mockPlaceholder = regexp.MustCompile(`\{(project|column|task|attachment):([^}]+)\}`)

// TestRecordMockFixtures writes the recorded fixtures. It runs only with the
// build tag `mockfixtures`.
func TestRecordMockFixtures(t *testing.T) {
	raw, err := os.ReadFile(mockRequestsFile)
	if err != nil {
		t.Fatalf("read the request list: %v", err)
	}

	var list struct {
		Requests []mockRequest `json:"requests"`
	}

	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode the request list: %v", err)
	}

	byInstance := map[string][]mockRequest{}

	for index, request := range list.Requests {
		if request.Instance != mockInstanceSeed && request.Instance != mockInstanceFresh {
			t.Fatalf("requests[%d]: instance %q, want %q or %q", index, request.Instance, mockInstanceSeed, mockInstanceFresh)
		}

		if request.Method != http.MethodGet {
			t.Fatalf("requests[%d]: method %q, want GET", index, request.Method)
		}

		if !strings.HasPrefix(request.Path, "/api/v1/") {
			t.Fatalf("requests[%d]: path %q does not start with /api/v1/", index, request.Path)
		}

		byInstance[request.Instance] = append(byInstance[request.Instance], request)
	}

	// The folder is generated as a whole, so a request removed from the list
	// leaves no stale file behind.
	if err := os.RemoveAll(mockRecordedDir); err != nil {
		t.Fatalf("clear the recorded folder: %v", err)
	}

	for _, instance := range []string{mockInstanceSeed, mockInstanceFresh} {
		requests := byInstance[instance]
		if len(requests) == 0 {
			continue
		}

		t.Run(instance, func(t *testing.T) {
			recordMockInstance(t, instance, requests)
		})
	}
}

// recordMockInstance starts one harness Instance, resolves the names and
// writes every answer of requests and ids.json into recorded/<instance>/.
func recordMockInstance(t *testing.T, instance string, requests []mockRequest) {
	a := newTestAPI(t)

	if instance == mockInstanceSeed {
		root, err := os.OpenRoot(a.dataDir)
		if err != nil {
			t.Fatalf("open the data dir root: %v", err)
		}

		t.Cleanup(func() {
			if err := root.Close(); err != nil {
				t.Errorf("close the data dir root: %v", err)
			}
		})

		if _, err := seed.Run(t.Context(), a.db, root, a.clock); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	ids := collectMockIDs(t, a)
	dir := filepath.Join(mockRecordedDir, instance)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create %s: %v", dir, err)
	}

	recordings := make([]mockRecording, 0, len(requests))
	files := map[string]string{}

	for _, request := range requests {
		path := resolveMockNames(t, request.Path, ids, false)
		query := resolveMockNames(t, request.Query, ids, true)

		target := path
		if query != "" {
			target += "?" + query
		}

		res := a.do(request.Method, target, nil)
		contentType := res.Header.Get("Content-Type")
		recording := mockRecording{
			Method:      request.Method,
			Path:        path,
			Query:       query,
			Status:      res.Status,
			ContentType: contentType,
		}

		if len(res.Body) > 0 {
			recording.File = mockFileName(request.Method, path, query) + mockExtension(contentType)

			if previous, ok := files[recording.File]; ok {
				t.Fatalf("%s %s and %s write the same file %s", request.Method, target, previous, recording.File)
			}

			files[recording.File] = target

			writeMockFile(t, filepath.Join(dir, recording.File), mockBody(t, contentType, res.Body))
		}

		recordings = append(recordings, recording)
	}

	writeMockFile(t, filepath.Join(dir, "index.json"), mockJSON(t, recordings))
	writeMockFile(t, filepath.Join(dir, "ids.json"), mockJSON(t, ids))
}

// collectMockIDs reads every name of the Instance through the API: the
// Projects, the Columns and Cards of each Board, the Archived Tasks and the
// Attachments of every Task.
func collectMockIDs(t *testing.T, a *testAPI) mockIDs {
	t.Helper()

	ids := mockIDs{
		Projects:    map[string]int64{},
		Columns:     map[string]int64{},
		Tasks:       map[string]int64{},
		Attachments: map[string]int64{},
	}

	projects := decodeJSON[[]apigen.Project](t, mockGet(t, a, "/api/v1/projects"))

	for _, project := range projects {
		ids.Projects[project.Name] = project.Id

		board := decodeJSON[apigen.Board](t, mockGet(t, a, fmt.Sprintf("/api/v1/projects/%d/board", project.Id)))

		for _, column := range board.Columns {
			ids.Columns[project.Name+"/"+column.Name] = column.Id
		}

		for _, card := range board.Cards {
			addMockName(t, ids.Tasks, "task", card.Title, card.Id)
		}

		cursor := ""

		for {
			path := fmt.Sprintf("/api/v1/projects/%d/archive", project.Id)
			if cursor != "" {
				path += "?cursor=" + url.QueryEscape(cursor)
			}

			page := decodeJSON[apigen.ArchivePage](t, mockGet(t, a, path))

			for _, item := range page.Items {
				addMockName(t, ids.Tasks, "task", item.Title, item.Id)
			}

			if page.NextCursor == nil {
				break
			}

			cursor = *page.NextCursor
		}
	}

	for _, taskID := range ids.Tasks {
		attachments := decodeJSON[[]apigen.Attachment](t, mockGet(t, a, fmt.Sprintf("/api/v1/tasks/%d/attachments", taskID)))

		for _, attachment := range attachments {
			addMockName(t, ids.Attachments, "attachment", attachment.FileName, attachment.Id)
		}
	}

	return ids
}

// mockGet answers one GET that must succeed.
func mockGet(t *testing.T, a *testAPI, path string) apiResponse {
	t.Helper()

	res := a.do(http.MethodGet, path, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("GET %s: status %d, want %d (body %q)", path, res.Status, http.StatusOK, res.Body)
	}

	return res
}

// addMockName adds one name; a name that repeats cannot be a placeholder.
func addMockName(t *testing.T, names map[string]int64, kind, name string, id int64) {
	t.Helper()

	if previous, ok := names[name]; ok && previous != id {
		t.Fatalf("%s name %q is not unique (ids %d and %d)", kind, name, previous, id)
	}

	names[name] = id
}

// resolveMockNames replaces every `{kind:name}` with its id; inQuery escapes
// the id for a query (an id is digits, so this changes nothing today).
func resolveMockNames(t *testing.T, value string, ids mockIDs, inQuery bool) string {
	t.Helper()

	return mockPlaceholder.ReplaceAllStringFunc(value, func(match string) string {
		parts := mockPlaceholder.FindStringSubmatch(match)
		kind, name := parts[1], parts[2]

		var names map[string]int64

		switch kind {
		case "project":
			names = ids.Projects
		case "column":
			names = ids.Columns
		case "task":
			names = ids.Tasks
		default:
			names = ids.Attachments
		}

		id, ok := names[name]
		if !ok {
			t.Fatalf("placeholder %s: no %s named %q", match, kind, name)
		}

		text := fmt.Sprintf("%d", id)
		if inQuery {
			return url.QueryEscape(text)
		}

		return text
	})
}

// mockFileName is the body file name of one request: the method and the path
// below /api/v1, and the query when there is one, in safe characters.
func mockFileName(method, path, query string) string {
	name := strings.ToLower(method) + "_" + strings.ReplaceAll(strings.TrimPrefix(path, "/api/v1/"), "/", "_")
	if query != "" {
		name += "__" + query
	}

	return regexp.MustCompile(`[^A-Za-z0-9_.-]+`).ReplaceAllString(name, "-")
}

// mockExtension is the file extension of a body by its media type.
func mockExtension(contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ".bin"
	}

	switch {
	case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"):
		return ".json"
	case mediaType == "image/png":
		return ".png"
	case mediaType == "image/jpeg":
		return ".jpg"
	case mediaType == "image/gif":
		return ".gif"
	case mediaType == "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}

// mockBody indents a JSON body, so a review sees one field per line; any
// other body is written byte for byte.
func mockBody(t *testing.T, contentType string, body []byte) []byte {
	t.Helper()

	if mockExtension(contentType) != ".json" {
		return body
	}

	var out bytes.Buffer

	if err := json.Indent(&out, body, "", "  "); err != nil {
		t.Fatalf("indent a %s body: %v", contentType, err)
	}

	out.WriteByte('\n')

	return out.Bytes()
}

// mockJSON marshals one generated file with two-space indent.
func mockJSON(t *testing.T, value any) []byte {
	t.Helper()

	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	return append(data, '\n')
}

// writeMockFile writes one generated file.
func writeMockFile(t *testing.T, path string, data []byte) {
	t.Helper()

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
