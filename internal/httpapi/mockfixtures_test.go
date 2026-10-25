//go:build mockfixtures

// mockfixtures_test.go records the fixtures of the mockup app (task 044, ADR
// 0008): it reads web/mockups/fixtures/requests.json, builds each Instance it
// declares (the seed or none, then its setup steps through the API, task 064),
// answers every request through the real router of the harness at the seed now,
// and writes each answer under web/mockups/fixtures/recorded/<instance>/. The
// recorded folder is generated: `go tool task mockups:fixtures` rewrites it,
// nobody edits it.
package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot"

	"microjira/internal/apigen"
	"microjira/internal/backup"
	"microjira/internal/seed"
	"microjira/internal/telegram"
	"microjira/internal/telegram/telegramtest"
)

const (
	// mockRequestsFile is the request list, relative to this package.
	mockRequestsFile = "../../web/mockups/fixtures/requests.json"
	// mockRecordedDir is the generated folder, relative to this package.
	mockRecordedDir = "../../web/mockups/fixtures/recorded"
)

// mockInstance is one entry of `instances` in requests.json: an Instance that
// starts empty or with seed.md at the harness clock, and then runs its setup
// steps (task 064: a scenario such as the Title saved from a second tab). A
// scenario adds steps; it never changes the seed itself.
//
// Telegram, when set, gives the Instance the fake Bot API of the harness and
// brings the Bot into that state of P-16.1 before the setup steps: `none`,
// `pending`, `linked`, `blocked` or `token_invalid`. Without it the Bot is not
// configured. Backup makes the daily copy of P-21 at 03:00 Owner time of the
// seed day after the setup steps (frame 80).
type mockInstance struct {
	Name     string          `json:"name"`
	Seed     bool            `json:"seed"`
	Setup    []mockSetupStep `json:"setup,omitempty"`
	Telegram string          `json:"telegram,omitempty"`
	Backup   bool            `json:"backup,omitempty"`
}

// mockSetupStep is one API call of a scenario. Path takes the `{kind:name}`
// placeholders of a request; Body is sent as JSON when present. Any answer
// other than 2xx fails the recording.
type mockSetupStep struct {
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Body   json.RawMessage `json:"body,omitempty"`
}

// mockInstanceName is the folder name of an Instance: lower case, digits and dashes.
var mockInstanceName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// mockRequest is one entry of requests.json. A write (task 064: the save that
// meets a version conflict) carries its JSON Body; the recording keeps the
// answer whatever its status.
type mockRequest struct {
	Instance string          `json:"instance"`
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Query    string          `json:"query,omitempty"`
	Body     json.RawMessage `json:"body,omitempty"`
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
		Instances []mockInstance `json:"instances"`
		Requests  []mockRequest  `json:"requests"`
	}

	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode the request list: %v", err)
	}

	instances := map[string]mockInstance{}

	for index, instance := range list.Instances {
		if !mockInstanceName.MatchString(instance.Name) {
			t.Fatalf("instances[%d]: name %q is not a folder name", index, instance.Name)
		}

		if _, ok := instances[instance.Name]; ok {
			t.Fatalf("instances[%d]: name %q repeats", index, instance.Name)
		}

		instances[instance.Name] = instance
	}

	byInstance := map[string][]mockRequest{}

	for index, request := range list.Requests {
		if _, ok := instances[request.Instance]; !ok {
			t.Fatalf("requests[%d]: instance %q is not in instances", index, request.Instance)
		}

		if request.Method != http.MethodGet && len(request.Body) == 0 {
			t.Fatalf("requests[%d]: a %s needs a body", index, request.Method)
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

	for _, instance := range list.Instances {
		requests := byInstance[instance.Name]
		if len(requests) == 0 {
			continue
		}

		t.Run(instance.Name, func(t *testing.T) {
			recordMockInstance(t, instance, requests)
		})
	}
}

// recordMockInstance starts one harness Instance, seeds it when asked, brings
// its Bot into its state, runs its setup steps, makes its daily copy, resolves
// the names and writes every answer of requests and ids.json into
// recorded/<instance>/.
func recordMockInstance(t *testing.T, instance mockInstance, requests []mockRequest) {
	a, harness := newMockAPI(t, instance.Telegram)

	if instance.Seed {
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

	reachMockTelegram(t, a, harness, instance.Telegram)
	runMockSetup(t, a, instance.Setup)

	if instance.Backup {
		makeMockBackup(t, a, harness.backup)
	}

	ids := collectMockIDs(t, a)
	dir := filepath.Join(mockRecordedDir, instance.Name)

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

		var body io.Reader
		if len(request.Body) > 0 {
			body = bytes.NewReader(request.Body)
		}

		res := a.doRaw(request.Method, target, contentTypeJSON, body, nil)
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

// runMockSetup sends the setup steps of a scenario in order. The names resolve
// against the Instance before the first step, so a step may name a Task that an
// earlier step changed.
func runMockSetup(t *testing.T, a *testAPI, steps []mockSetupStep) {
	t.Helper()

	if len(steps) == 0 {
		return
	}

	ids := collectMockIDs(t, a)

	for index, step := range steps {
		if !strings.HasPrefix(step.Path, "/api/v1/") {
			t.Fatalf("setup[%d]: path %q does not start with /api/v1/", index, step.Path)
		}

		path := resolveMockNames(t, step.Path, ids, false)

		var body io.Reader
		if len(step.Body) > 0 {
			body = bytes.NewReader(step.Body)
		}

		res := a.doRaw(step.Method, path, contentTypeJSON, body, nil)
		if res.Status < 200 || res.Status > 299 {
			t.Fatalf("setup[%d] %s %s: status %d (body %q)", index, step.Method, path, res.Status, res.Body)
		}
	}
}

// mockHarness is what a scenario drives besides the API of its Instance: the
// fake Bot API and the Bot service (nil without `telegram`), and the backup
// service of P-21.
type mockHarness struct {
	fake    *telegramtest.FakeAPI
	service *telegram.Service
	backup  *backup.Service
}

// newMockAPI starts a logged-in Instance. With a Telegram state it runs the Bot
// service on the fake Bot API with its poller, the way newTestAPIWithTelegram
// does; the poller stops before the database closes.
func newMockAPI(t *testing.T, telegramState string) (*testAPI, mockHarness) {
	t.Helper()

	var harness mockHarness

	options := []testOption{func(deps *harnessDeps) {
		harness.backup = deps.Services.Backup
	}}

	if telegramState != "" {
		harness.fake = &telegramtest.FakeAPI{}
		if telegramState == string(apigen.TelegramStateTokenInvalid) {
			harness.fake.GetMeErr = fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized")
		}

		options = append(options, func(deps *harnessDeps) {
			harness.service = telegram.NewService(telegram.Options{
				API:        harness.fake,
				DB:         deps.DB,
				Clock:      deps.Clock,
				Logger:     slog.New(slog.DiscardHandler),
				Configured: true,
			})
			// The 1.1 s spacing of P-16.5 returns at once; the backoff of a
			// rejected token (minutes, A-11) waits for the end of the recording,
			// so the poller does not spin on getMe.
			harness.service.SetSleep(func(ctx context.Context, wait time.Duration) error {
				if wait >= time.Minute {
					<-ctx.Done()
				}

				return ctx.Err()
			})

			deps.Services.Telegram = harness.service

			ctx, cancel := context.WithCancel(context.Background())
			poller := make(chan struct{})

			go func() {
				defer close(poller)

				harness.service.Run(ctx)
			}()

			t.Cleanup(func() {
				cancel()
				<-poller
			})
		})
	}

	return newTestAPIWith(t, true, options...), harness
}

// reachMockTelegram brings the Bot into state through the API and the fake Bot
// API, the way telegram_test.go walks the link flow (P-16.1).
func reachMockTelegram(t *testing.T, a *testAPI, harness mockHarness, state string) {
	t.Helper()

	switch state {
	case "":
		return
	case string(apigen.TelegramStateTokenInvalid):
		waitForTelegramStatus(t, a, func(status apigen.TelegramStatus) bool {
			return status.State == apigen.TelegramStateTokenInvalid
		})

		return
	case string(apigen.TelegramStateNone), string(apigen.TelegramStatePending),
		string(apigen.TelegramStateLinked), string(apigen.TelegramStateBlocked):
	default:
		t.Fatalf("telegram state %q, want none, pending, linked, blocked or token_invalid", state)
	}

	// The poller reads the username of the Bot first (getMe).
	waitForTelegramStatus(t, a, func(status apigen.TelegramStatus) bool {
		return status.BotUsername != nil
	})

	if state == string(apigen.TelegramStateNone) {
		return
	}

	link := startLink(t, a)

	if state == string(apigen.TelegramStatePending) {
		return
	}

	_, code, ok := strings.Cut(link.DeepLink, "?start=")
	if !ok {
		t.Fatalf("deep link %q has no start code", link.DeepLink)
	}

	harness.service.HandleUpdate(context.Background(), nil, startUpdate(code))

	waitForTelegramStatus(t, a, func(status apigen.TelegramStatus) bool {
		return status.State == apigen.TelegramStateLinked
	})

	if state == string(apigen.TelegramStateLinked) {
		return
	}

	// The Owner blocked the Bot: the next message gets the 403 of P-16.5.
	harness.fake.SendErrs = []error{fmt.Errorf("%w, %s", bot.ErrorForbidden, "bot was blocked by the user")}
	a.do(http.MethodPost, telegramTest, nil)

	waitForTelegramStatus(t, a, func(status apigen.TelegramStatus) bool {
		return status.State == apigen.TelegramStateBlocked
	})
}

// makeMockBackup makes the daily copy of P-21 at 03:00 Owner time of the seed
// day (00:00 UTC = 03:00 Europe/Moscow), then puts the clock back at the seed
// now, so getSettings answers «Последняя копия: сегодня, 03:00» (frame 80).
func makeMockBackup(t *testing.T, a *testAPI, service *backup.Service) {
	t.Helper()

	a.clock.Set(time.Date(testNow.Year(), testNow.Month(), testNow.Day(), 0, 0, 0, 0, time.UTC))

	ran, err := service.Tick(context.Background())
	if err != nil || !ran {
		t.Fatalf("daily backup: ran %v, err %v", ran, err)
	}

	a.clock.Set(testNow)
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
