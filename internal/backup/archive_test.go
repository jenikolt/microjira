// archive_test.go proves the full archive of P-21 (AC-1, AC-2, AC-3, AC-8): the
// entries and the bytes of the tar, the orphan and missing files, the removal of
// the snapshot by Close, and the sweep of stale temporary files.
package backup_test

import (
	"archive/tar"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"microjira/internal/backup"
	"microjira/internal/clock"
	"microjira/internal/db"
)

// testNow is the fake clock of every archive test: 2026-10-14T08:00:00Z.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// fixture is one data directory with the migrations of 002 run and its one
// backups service; the cleanup closes the root before the database handle, and
// both before the temp directory (Windows cannot delete open files).
type fixture struct {
	dataDir string
	db      *sql.DB
	root    *os.Root
	clock   *clock.Fake
	service *backup.Service
}

// newFixture starts the data directory the way serve does and closes it in
// cleanup.
func newFixture(t *testing.T) *fixture {
	t.Helper()

	dataDir := t.TempDir()
	clk := clock.NewFake(testNow)
	logger := slog.New(slog.DiscardHandler)

	handle, err := db.OpenDataDir(context.Background(), dataDir, clk, logger)
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	root, err := os.OpenRoot(dataDir)
	if err != nil {
		t.Fatalf("open data dir root: %v", err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close data dir root: %v", err)
		}
	})

	return &fixture{
		dataDir: dataDir,
		db:      handle.DB,
		root:    root,
		clock:   clk,
		service: backup.New(handle.DB, root, dataDir, clk, logger),
	}
}

// addTask inserts one Project, one Column and one Task with plain SQL, the way
// fixtures_test.go of internal/httpapi does, and answers the Task id.
func (f *fixture) addTask(t *testing.T) int64 {
	t.Helper()

	project := insertID(t, f.db,
		`INSERT INTO projects (name, name_key, position, created_at, updated_at)
		 VALUES ('Дом', 'дом', 1, 1, 1)`)
	column := insertID(t, f.db,
		`INSERT INTO columns (project_id, name, name_key, position, created_at, updated_at)
		 VALUES (?, 'Сделать', 'сделать', 1, 1, 1)`, project)

	return insertID(t, f.db,
		`INSERT INTO tasks (project_id, column_id, position, title, created_at, updated_at)
		 VALUES (?, ?, 1, 'Починить кран', 1, 1)`, project, column)
}

// addAttachment inserts one Attachment row of size bytes and answers its id.
func (f *fixture) addAttachment(t *testing.T, taskID int64, name, ext string, size int64) int64 {
	t.Helper()

	return insertID(t, f.db,
		`INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
		 VALUES (?, ?, 'image/png', ?, ?, 2, 2, 1)`, taskID, name, ext, size)
}

// insertID runs one INSERT and answers its row id.
func insertID(t *testing.T, database *sql.DB, query string, args ...any) int64 {
	t.Helper()

	result, err := database.ExecContext(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("insert: last id: %v", err)
	}

	return id
}

// writeAttachment writes the file of one Attachment under the data directory.
func (f *fixture) writeAttachment(t *testing.T, taskID, id int64, ext string, data []byte) {
	t.Helper()

	dir := filepath.Join(f.dataDir, "attachments", strconv.FormatInt(taskID, 10))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("create attachment dir: %v", err)
	}

	path := filepath.Join(dir, fmt.Sprintf("%d.%s", id, ext))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write attachment file %s: %v", path, err)
	}
}

// prepare runs Prepare and closes the archive in cleanup.
func (f *fixture) prepare(t *testing.T) *backup.Archive {
	t.Helper()

	archive, err := f.service.Prepare(context.Background())
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}

	t.Cleanup(func() {
		if err := archive.Close(); err != nil {
			t.Errorf("close archive: %v", err)
		}
	})

	return archive
}

// tarEntry is one entry of a read archive with its body.
type tarEntry struct {
	name string
	mode int64
	body []byte
}

// readArchive reads every entry of a tar archive into memory.
func readArchive(t *testing.T, data []byte) []tarEntry {
	t.Helper()

	var entries []tarEntry

	reader := tar.NewReader(bytes.NewReader(data))

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return entries
		}

		if err != nil {
			t.Fatalf("read archive: %v", err)
		}

		body, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read archive entry %q: %v", header.Name, err)
		}

		entries = append(entries, tarEntry{name: header.Name, mode: header.Mode, body: body})
	}
}

// entryNames answers the names of the entries in archive order.
func entryNames(entries []tarEntry) []string {
	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		names = append(names, entry.name)
	}

	return names
}

// findEntry answers the entry with name.
func findEntry(t *testing.T, entries []tarEntry, name string) tarEntry {
	t.Helper()

	for _, entry := range entries {
		if entry.name == name {
			return entry
		}
	}

	t.Fatalf("archive has no entry %q (entries %v)", name, entryNames(entries))

	return tarEntry{}
}

// countAttachmentRows opens the database file at path and counts its
// Attachment rows.
func countAttachmentRows(t *testing.T, path string) int {
	t.Helper()

	handle, err := db.Open(path)
	if err != nil {
		t.Fatalf("open extracted database: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close extracted database: %v", err)
		}
	})

	var count int

	if err := handle.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM attachments").Scan(&count); err != nil {
		t.Fatalf("count attachments: %v", err)
	}

	return count
}

// TestArchive proves the archive format of P-21.
func TestArchive(t *testing.T) {
	t.Run("contains_snapshot_and_attachment_files", func(t *testing.T) {
		f := newFixture(t)
		taskID := f.addTask(t)

		first := []byte("first png bytes")
		second := []byte("second png bytes")

		firstID := f.addAttachment(t, taskID, "1.png", "png", int64(len(first)))
		secondID := f.addAttachment(t, taskID, "2.png", "png", int64(len(second)))

		f.writeAttachment(t, taskID, firstID, "png", first)
		f.writeAttachment(t, taskID, secondID, "png", second)

		archive := f.prepare(t)

		var buffer bytes.Buffer

		written, err := archive.WriteTo(&buffer)
		if err != nil {
			t.Fatalf("WriteTo: %v", err)
		}

		if int64(buffer.Len()) != written {
			t.Errorf("bytes written: got %d, want %d", written, buffer.Len())
		}

		entries := readArchive(t, buffer.Bytes())

		firstFile := fmt.Sprintf("attachments/%d/%d.png", taskID, firstID)
		secondFile := fmt.Sprintf("attachments/%d/%d.png", taskID, secondID)
		taskDir := fmt.Sprintf("attachments/%d/", taskID)

		want := []string{"microjira.db", "attachments/", taskDir, firstFile, secondFile}
		if got := entryNames(entries); !equalStrings(got, want) {
			t.Fatalf("entries: got %v, want %v", got, want)
		}

		if got := findEntry(t, entries, firstFile).body; !bytes.Equal(got, first) {
			t.Errorf("%s: got %q, want %q", firstFile, got, first)
		}

		if got := findEntry(t, entries, secondFile).body; !bytes.Equal(got, second) {
			t.Errorf("%s: got %q, want %q", secondFile, got, second)
		}

		for _, entry := range entries {
			wantMode := int64(0o600)
			if entry.name[len(entry.name)-1] == '/' {
				wantMode = 0o700
			}

			if entry.mode != wantMode {
				t.Errorf("%s: mode %o, want %o", entry.name, entry.mode, wantMode)
			}
		}

		// The extracted snapshot is a database of its own (AC-1).
		database := findEntry(t, entries, "microjira.db")
		path := filepath.Join(t.TempDir(), "extracted.db")

		if err := os.WriteFile(path, database.body, 0o600); err != nil {
			t.Fatalf("write extracted database: %v", err)
		}

		if got := countAttachmentRows(t, path); got != 2 {
			t.Errorf("attachments rows: got %d, want 2", got)
		}
	})

	t.Run("orphan_files_excluded_and_missing_files_skipped", func(t *testing.T) {
		f := newFixture(t)
		taskID := f.addTask(t)

		f.addAttachment(t, taskID, "1.png", "png", 4)
		f.writeAttachment(t, taskID, 1, "png", []byte("kept"))

		// A row written after its file was deleted, and a file without a row.
		f.addAttachment(t, taskID, "3.png", "png", 4)
		f.writeAttachment(t, taskID, 99, "png", []byte("orphan"))

		archive := f.prepare(t)

		var buffer bytes.Buffer

		if _, err := archive.WriteTo(&buffer); err != nil {
			t.Fatalf("WriteTo: %v", err)
		}

		names := entryNames(readArchive(t, buffer.Bytes()))

		for _, name := range names {
			if name == fmt.Sprintf("attachments/%d/3.png", taskID) {
				t.Errorf("archive holds the file of a missing row: %v", names)
			}

			if name == fmt.Sprintf("attachments/%d/99.png", taskID) {
				t.Errorf("archive holds a file without a row: %v", names)
			}
		}

		if len(names) != 4 {
			t.Fatalf("entries: got %v, want the snapshot, attachments/, the task dir and one file", names)
		}
	})

	t.Run("close_removes_snapshot", func(t *testing.T) {
		f := newFixture(t)

		tmp := filepath.Join(f.dataDir, "tmp")
		if _, err := os.Stat(tmp); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tmp/ exists before Prepare: %v", err)
		}

		archive, err := f.service.Prepare(context.Background())
		if err != nil {
			t.Fatalf("Prepare without tmp/: %v", err)
		}

		var buffer bytes.Buffer

		if _, err := archive.WriteTo(&buffer); err != nil {
			t.Fatalf("WriteTo: %v", err)
		}

		if err := archive.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		if err := archive.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}

		entries, err := os.ReadDir(tmp)
		if err != nil {
			t.Fatalf("read tmp/: %v", err)
		}

		for _, entry := range entries {
			if len(entry.Name()) >= len("backup-") && entry.Name()[:len("backup-")] == "backup-" {
				t.Errorf("tmp/ still holds the snapshot %q", entry.Name())
			}
		}
	})
}

// TestCleanupStale proves the sweep of temporary files (AC-8).
func TestCleanupStale(t *testing.T) {
	f := newFixture(t)

	tmp := filepath.Join(f.dataDir, "tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		t.Fatalf("create tmp/: %v", err)
	}

	now := f.clock.Now()
	twoHoursAgo := now.Add(-2 * time.Hour)

	old := filepath.Join(tmp, "backup-1.db")
	fresh := filepath.Join(tmp, "backup-2.db")
	upload := filepath.Join(tmp, "upload-x")

	for _, file := range []string{old, fresh, upload} {
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatalf("write %s: %v", file, err)
		}
	}

	setModTime(t, old, twoHoursAgo)
	setModTime(t, fresh, now.Add(-10*time.Minute))
	setModTime(t, upload, twoHoursAgo)

	if err := f.service.CleanupStale(); err != nil {
		t.Fatalf("CleanupStale: %v", err)
	}

	if _, err := os.Stat(old); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stale snapshot %s was not removed: %v", old, err)
	}

	for _, file := range []string{fresh, upload} {
		if _, err := os.Stat(file); err != nil {
			t.Errorf("%s must survive the sweep: %v", file, err)
		}
	}
}

// setModTime writes the modification time of one test file.
func setModTime(t *testing.T, path string, modTime time.Time) {
	t.Helper()

	if err := os.Chtimes(path, modTime, modTime); err != nil {
		t.Fatalf("set ModTime of %s: %v", path, err)
	}
}

// equalStrings reports whether two string slices are equal.
func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}

	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}

	return true
}
