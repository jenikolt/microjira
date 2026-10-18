// backup_test.go proves downloadBackup over the real router (AC-9, AC-12): the
// tar stream and its headers, the snapshot removed after the body, the untouched
// `last_backup_at`, the 401 without a session, and the lifted write deadline
// through the full 001/007 chain.
package httpapi_test

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// backupURL is the archive route of P-21 (A-7).
const backupURL = "/api/v1/backup/archive"

// readTarNames reads a tar archive to io.EOF and answers its entry names; a
// clean end of the stream is what the client must see.
func readTarNames(t *testing.T, data []byte) []string {
	t.Helper()

	var names []string

	reader := tar.NewReader(bytes.NewReader(data))

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return names
		}

		if err != nil {
			t.Fatalf("read the archive: %v", err)
		}

		names = append(names, header.Name)
	}
}

// TestDownloadBackup proves the archive stream of P-21.
func TestDownloadBackup(t *testing.T) {
	t.Run("streams_archive", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		// The moment of an earlier automatic copy: a download must not change
		// it (data-model.md "backups").
		previous := time.Date(2026, 10, 13, 0, 0, 0, 0, time.UTC).UnixMilli()
		if _, err := a.db.ExecContext(t.Context(),
			`UPDATE settings SET last_backup_at = ? WHERE id = 1`, previous); err != nil {
			t.Fatalf("set last_backup_at: %v", err)
		}

		res := a.do(http.MethodGet, backupURL, nil)

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}
		if got, want := res.Header.Get("Content-Type"), "application/x-tar"; got != want {
			t.Errorf("Content-Type: got %q, want %q", got, want)
		}
		if got, want := res.Header.Get("Content-Disposition"),
			`attachment; filename="microjira-backup-20261014-1100.tar"`; got != want {
			t.Errorf("Content-Disposition: got %q, want %q", got, want)
		}
		if got, want := res.Header.Get("Cache-Control"), "no-store"; got != want {
			t.Errorf("Cache-Control: got %q, want %q", got, want)
		}

		names := readTarNames(t, res.Body)

		if len(names) == 0 || names[0] != "microjira.db" {
			t.Fatalf("first entry: got %v, want microjira.db first", names)
		}

		entries, err := os.ReadDir(filepath.Join(a.dataDir, "tmp"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("read tmp/: %v", err)
		}

		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "backup-") {
				t.Errorf("tmp/ still holds the snapshot %q", entry.Name())
			}
		}

		settings := decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil))

		if settings.LastBackupAt == nil || *settings.LastBackupAt != previous {
			t.Errorf("lastBackupAt: got %v, want %d unchanged", settings.LastBackupAt, previous)
		}
	})

	t.Run("needs_session", func(t *testing.T) {
		a := newAnonTestAPI(t)

		res := a.do(http.MethodGet, backupURL, nil)

		if res.Status != http.StatusUnauthorized {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusUnauthorized, res.Body)
		}

		if problem := readProblem(t, res); problem.Code != apigen.ErrorCodeUnauthorized {
			t.Fatalf("code: got %q, want %q", problem.Code, apigen.ErrorCodeUnauthorized)
		}
	})

	t.Run("write_timeout_lifted", func(t *testing.T) {
		a := newTestAPI(t)

		srv := httptest.NewUnstartedServer(a.handler)
		srv.Config.WriteTimeout = time.Millisecond
		srv.Start()
		t.Cleanup(srv.Close)

		// The cookie jar of the harness is keyed by host, not by port: the
		// session cookies go to the second server explicitly.
		harness, err := url.Parse(a.srv.URL)
		if err != nil {
			t.Fatalf("parse the harness URL: %v", err)
		}

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+backupURL, nil)
		if err != nil {
			t.Fatalf("build the request: %v", err)
		}

		for _, cookie := range a.client.Jar.Cookies(harness) {
			req.AddCookie(cookie)
		}

		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", backupURL, err)
		}

		defer func() { _ = res.Body.Close() }()

		if res.StatusCode != http.StatusOK {
			t.Fatalf("status: got %d, want %d", res.StatusCode, http.StatusOK)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("read the archive: %v", err)
		}

		if names := readTarNames(t, data); len(names) == 0 || names[0] != "microjira.db" {
			t.Fatalf("first entry: got %v, want microjira.db first", names)
		}
	})
}
