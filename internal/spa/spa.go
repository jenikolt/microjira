// Package spa serves the built single-page application from an fs.FS (A-1:
// `/*  embedded SPA (index.html fallback)`, A-7: caching and the 404 rule).
package spa

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// StubMessage is the body of every page of a binary without the embedded SPA.
// The backticks are part of the text: the Owner pastes the command as printed.
const StubMessage = "SPA is not embedded: run `go tool task dev` or build with -tags embedspa"

// indexHTML is the file the SPA entry point is read from and served as.
const indexHTML = "index.html"

// assetsDir is the Vite output directory of the hashed, immutable files (A-7).
const assetsDir = "assets/"

// Content types of the files the Vite build writes (A-7). Go's built-in table
// has no .woff2, and Windows may add types from the registry, so the explicit
// map keeps the answers identical on every OS. Any other extension is left to
// http.ServeContent.
var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".woff2": "font/woff2",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
}

// Handler serves the SPA from fsys at the root of the ServeMux. It reads
// index.html once; when fsys has none (a stub FS of a default build) it returns
// the stub handler instead. The caller mounts it as `mux.Handle("/", …)`, so
// the method is checked here: `GET /` next to `/api/` would panic (A-3).
func Handler(fsys fs.FS) http.Handler {
	index, err := fs.ReadFile(fsys, indexHTML)
	if err != nil {
		return stubHandler{}
	}

	return fileHandler{fsys: fsys, index: index}
}

// fileHandler serves the files of an embedded SPA and falls back to index.html
// for the client-side routes of P-19.
type fileHandler struct {
	fsys  fs.FS
	index []byte
}

// ServeHTTP maps one request path to a file, an FS 404 or the index.html
// fallback, per the table of task 005.
func (h fileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGetHead(w, r) {
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == indexHTML {
		h.serveIndex(w, r)

		return
	}

	f, err := h.fsys.Open(name)
	switch {
	case err == nil:
		if h.serveOpened(w, r, name, f) {
			return
		}
		// The path is a directory: it is not a file, so the choice below
		// decides between the 404 and the fallback.
	case !errors.Is(err, fs.ErrNotExist):
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}

	if isFilePath(name) {
		w.Header().Set("Cache-Control", "no-cache")
		http.NotFound(w, r)

		return
	}

	h.serveIndex(w, r)
}

// serveOpened serves one opened regular file and reports whether it did. A
// directory is closed and left to the caller, which then answers 404 or
// index.html. There is no directory listing (A-7).
func (h fileHandler) serveOpened(w http.ResponseWriter, r *http.Request, name string, f fs.File) bool {
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return true
	}

	if !info.Mode().IsRegular() {
		return false
	}

	if strings.HasPrefix(name, assetsDir) {
		// Hashed Vite file names, so the bytes of one URL never change (A-7).
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}

	if ct, ok := contentTypes[strings.ToLower(path.Ext(name))]; ok {
		w.Header().Set("Content-Type", ct)
	}

	h.serveContent(w, r, name, f)

	return true
}

// serveIndex serves the SPA entry point: the root, index.html itself and every
// client route that matches no file (A-7).
func (h fileHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", contentTypes[".html"])
	http.ServeContent(w, r, indexHTML, time.Time{}, bytes.NewReader(h.index))
}

// serveContent writes one body with http.ServeContent, which answers HEAD and
// Range. The zero mod time is the mod time of an embedded file, so no response
// carries Last-Modified.
func (h fileHandler) serveContent(w http.ResponseWriter, r *http.Request, name string, f fs.File) {
	if rs, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, name, time.Time{}, rs)

		return
	}

	body, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}

	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}

// isFilePath reports whether name looks like a file: below the immutable assets
// directory or with a file extension in its last segment (favicon.ico). Such a
// name is a 404 when it matches no file, so a stale hashed asset or an icon
// never receives index.html with a long cache directive.
func isFilePath(name string) bool {
	return strings.HasPrefix(name, assetsDir) || strings.Contains(path.Base(name), ".")
}

// stubHandler answers every page of a binary without the embedded SPA: a 200
// with the StubMessage, so the process is useful at :8080 before task 006
// mounts the API.
type stubHandler struct{}

// ServeHTTP writes StubMessage for GET and HEAD.
func (stubHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGetHead(w, r) {
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.ServeContent(w, r, indexHTML, time.Time{}, strings.NewReader(StubMessage))
}

// allowGetHead reports whether the request is a read and writes the 405 answer
// (Allow: GET, HEAD) when it is not.
func allowGetHead(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}

	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

	return false
}
