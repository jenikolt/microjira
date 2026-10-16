package spa

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// Contents of the four files of the test SPA; short and fixed.
const (
	testIndex  = "<!doctype html><title>microjira</title>\n"
	testScript = "console.log('app');\n"
	testCSS    = "body{margin:0}\n"
	testFont   = "wOF2-stub\n"
)

// testFS is a Vite build: index.html, color-scheme.js and three hashed files.
func testFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                {Data: []byte(testIndex)},
		"color-scheme.js":           {Data: []byte(testScript)},
		"assets/index-abc123.js":    {Data: []byte(testScript)},
		"assets/index-abc123.css":   {Data: []byte(testCSS)},
		"assets/inter-x-ab12.woff2": {Data: []byte(testFont)},
	}
}

// do sends one request through h and returns the recorder.
func do(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))

	return rec
}

// TestHandler covers the request table of A-7 and task 005.
func TestHandler(t *testing.T) {
	t.Run("index and fallback", func(t *testing.T) {
		h := Handler(testFS())

		for _, target := range []string{"/", "/index.html", "/projects/12", "/tasks/5?x=1", "/settings", "/assets"} {
			rec := do(h, http.MethodGet, target)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d, want %d", target, rec.Code, http.StatusOK)
			}
			if got, want := rec.Header().Get("Content-Type"), "text/html; charset=utf-8"; got != want {
				t.Errorf("GET %s: Content-Type %q, want %q", target, got, want)
			}
			if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
				t.Errorf("GET %s: Cache-Control %q, want %q", target, got, want)
			}
			if got := rec.Header().Get("Last-Modified"); got != "" {
				t.Errorf("GET %s: Last-Modified %q, want none", target, got)
			}
			if got := rec.Body.String(); got != testIndex {
				t.Errorf("GET %s: body %q, want %q", target, got, testIndex)
			}
		}
	})

	t.Run("assets", func(t *testing.T) {
		h := Handler(testFS())

		cases := []struct {
			target      string
			contentType string
			body        string
		}{
			{"/assets/index-abc123.js", "text/javascript; charset=utf-8", testScript},
			{"/assets/index-abc123.css", "text/css; charset=utf-8", testCSS},
			{"/assets/inter-x-ab12.woff2", "font/woff2", testFont},
		}

		for _, tc := range cases {
			rec := do(h, http.MethodGet, tc.target)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d, want %d", tc.target, rec.Code, http.StatusOK)
			}
			if got, want := rec.Header().Get("Cache-Control"), "public, max-age=31536000, immutable"; got != want {
				t.Errorf("GET %s: Cache-Control %q, want %q", tc.target, got, want)
			}
			if got := rec.Header().Get("Content-Type"); got != tc.contentType {
				t.Errorf("GET %s: Content-Type %q, want %q", tc.target, got, tc.contentType)
			}
			if got := rec.Body.String(); got != tc.body {
				t.Errorf("GET %s: body %q, want %q", tc.target, got, tc.body)
			}
			if got := rec.Header().Get("Last-Modified"); got != "" {
				t.Errorf("GET %s: Last-Modified %q, want none", tc.target, got)
			}
		}
	})

	t.Run("public files", func(t *testing.T) {
		rec := do(Handler(testFS()), http.MethodGet, "/color-scheme.js")

		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
			t.Errorf("Cache-Control %q, want %q", got, want)
		}
		if got, want := rec.Header().Get("Content-Type"), "text/javascript; charset=utf-8"; got != want {
			t.Errorf("Content-Type %q, want %q", got, want)
		}
		if got := rec.Body.String(); got != testScript {
			t.Errorf("body %q, want %q", got, testScript)
		}
	})

	t.Run("missing files", func(t *testing.T) {
		h := Handler(testFS())

		for _, target := range []string{"/assets/missing.js", "/assets/nodot", "/favicon.ico"} {
			rec := do(h, http.MethodGet, target)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s: status %d, want %d", target, rec.Code, http.StatusNotFound)
			}
			if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
				t.Errorf("GET %s: Cache-Control %q, want %q", target, got, want)
			}
			if got, want := rec.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
				t.Errorf("GET %s: Content-Type %q, want %q", target, got, want)
			}
			if got, want := rec.Body.String(), "404 page not found\n"; got != want {
				t.Errorf("GET %s: body %q, want %q", target, got, want)
			}
		}
	})

	t.Run("methods", func(t *testing.T) {
		h := Handler(testFS())

		rec := do(h, http.MethodHead, "/projects/1")

		if rec.Code != http.StatusOK {
			t.Fatalf("HEAD /projects/1: status %d, want %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Header().Get("Content-Type"), "text/html; charset=utf-8"; got != want {
			t.Errorf("HEAD /projects/1: Content-Type %q, want %q", got, want)
		}
		if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
			t.Errorf("HEAD /projects/1: Cache-Control %q, want %q", got, want)
		}
		if got := rec.Body.String(); got != "" {
			t.Errorf("HEAD /projects/1: body %q, want empty", got)
		}

		rec = do(h, http.MethodPost, "/")

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST /: status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if got, want := rec.Header().Get("Allow"), "GET, HEAD"; got != want {
			t.Errorf("POST /: Allow %q, want %q", got, want)
		}
	})

	t.Run("stub mode", func(t *testing.T) {
		h := Handler(fstest.MapFS{})

		for _, target := range []string{"/", "/projects/1", "/assets/x.js"} {
			rec := do(h, http.MethodGet, target)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status %d, want %d", target, rec.Code, http.StatusOK)
			}
			if got, want := rec.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
				t.Errorf("GET %s: Content-Type %q, want %q", target, got, want)
			}
			if got, want := rec.Header().Get("Cache-Control"), "no-cache"; got != want {
				t.Errorf("GET %s: Cache-Control %q, want %q", target, got, want)
			}
			if got := rec.Body.String(); got != StubMessage {
				t.Errorf("GET %s: body %q, want %q", target, got, StubMessage)
			}
		}

		if rec := do(h, http.MethodPost, "/"); rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST /: status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}
