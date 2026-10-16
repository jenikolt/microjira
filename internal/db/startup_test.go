package db

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db/store"
)

// testNow is the fixed start time of these tests, 1791964800000 in Unix ms.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// instanceIDPattern is the instance id of the settings row: 8 lower-case hex
// chars (data-model.md).
var instanceIDPattern = regexp.MustCompile(`^[0-9a-f]{8}$`)

// testLogger discards every log line.
func testLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// mapFS returns every embedded migration plus one synthetic migration one
// version above them, which creates the `extra` table. The upgrade and the
// downgrade tests therefore keep working when a task adds a migration.
func mapFS(t *testing.T) fstest.MapFS {
	t.Helper()

	files := fstest.MapFS{}

	entries, err := fs.ReadDir(embeddedMigrations(), ".")
	if err != nil {
		t.Fatalf("read embedded migrations: %v", err)
	}

	for _, entry := range entries {
		up, err := fs.ReadFile(embeddedMigrations(), entry.Name())
		if err != nil {
			t.Fatalf("read embedded migration %s: %v", entry.Name(), err)
		}

		files[entry.Name()] = &fstest.MapFile{Data: up}
	}

	files[migrationName(t, newestMigrationVersion(t)+1, "test")] = &fstest.MapFile{
		Data: []byte("-- +goose Up\nCREATE TABLE extra (id INTEGER PRIMARY KEY);\n"),
	}

	return files
}

// newestMigrationVersion is the highest version of the embedded migrations, the
// version a fresh data directory ends up at.
func newestMigrationVersion(t *testing.T) int64 {
	t.Helper()

	entries, err := fs.ReadDir(embeddedMigrations(), ".")
	if err != nil {
		t.Fatalf("read embedded migrations: %v", err)
	}

	var newest int64

	for _, entry := range entries {
		prefix, _, ok := strings.Cut(strings.TrimSuffix(entry.Name(), ".sql"), "_")
		if !ok {
			continue
		}

		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			t.Fatalf("migration %s: %v", entry.Name(), err)
		}

		if version > newest {
			newest = version
		}
	}

	if newest == 0 {
		t.Fatal("the embedded migrations hold no NNNNN_slug.sql file")
	}

	return newest
}

// migrationName builds the NNNNN_slug.sql name of a migration version.
func migrationName(t *testing.T, version int64, slug string) string {
	t.Helper()

	return fmt.Sprintf("%05d_%s.sql", version, slug)
}

// startOpenDataDir opens dir through OpenDataDir, the sequence serve uses, and
// closes the handle in cleanup. Close is idempotent, so a test may close the
// handle itself as well.
func startOpenDataDir(t *testing.T, dir string, clk clock.Clock) *Handle {
	t.Helper()

	h, err := OpenDataDir(t.Context(), dir, clk, testLogger())
	if err != nil {
		t.Fatalf("OpenDataDir(%s): %v", dir, err)
	}

	return closeInCleanup(t, dir, h)
}

// startDataDir opens dir through openDataDir with migrations and closes the
// handle in cleanup.
func startDataDir(t *testing.T, dir string, clk clock.Clock, migrations fs.FS) *Handle {
	t.Helper()

	h, err := openDataDir(t.Context(), dir, clk, testLogger(), migrations)
	if err != nil {
		t.Fatalf("openDataDir(%s): %v", dir, err)
	}

	return closeInCleanup(t, dir, h)
}

// closeInCleanup registers the handle close and returns it.
func closeInCleanup(t *testing.T, dir string, h *Handle) *Handle {
	t.Helper()

	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Errorf("Close(%s): %v", dir, err)
		}
	})

	return h
}

// relativeToAbs resolves the absolute form of dir, the form startup uses.
func relativeToAbs(t *testing.T, dir string) string {
	t.Helper()

	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("abs %s: %v", dir, err)
	}

	return abs
}

// queryInt returns one integer column of the first row.
func queryInt(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()

	var n int64
	if err := db.QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}

	return n
}

// queryString returns one text column of the first row.
func queryString(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()

	var s string
	if err := db.QueryRowContext(t.Context(), query, args...).Scan(&s); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}

	return s
}

// tableCount returns how many tables of name exist.
func tableCount(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()

	return queryInt(t, db, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name)
}

// names lists the sorted file names in dir; a missing directory is empty.
func names(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		t.Fatalf("read %s: %v", dir, err)
	}

	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Name())
	}

	sort.Strings(out)

	return out
}

// preMigrateNames lists the pre-migration copy names in dir, sorted.
func preMigrateNames(t *testing.T, dir string) []string {
	t.Helper()

	var out []string

	for _, name := range names(t, dir) {
		if strings.HasPrefix(name, "pre-migrate-") {
			out = append(out, name)
		}
	}

	return out
}

// writeBackup writes an empty file into the backups directory of dir.
func writeBackup(t *testing.T, dir, name string) {
	t.Helper()

	backups := filepath.Join(dir, "backups")
	if err := os.MkdirAll(backups, 0o700); err != nil {
		t.Fatalf("mkdir backups: %v", err)
	}
	if err := os.WriteFile(filepath.Join(backups, name), nil, 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// openDB opens path with the A-6 DSN and closes it in cleanup.
func openDB(t *testing.T, path string) *sql.DB {
	t.Helper()

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close(%s): %v", path, err)
		}
	})

	return db
}

func TestOpenDataDir(t *testing.T) {
	t.Run("fresh", func(t *testing.T) {
		dir := t.TempDir()
		h := startOpenDataDir(t, dir, clock.NewFake(testNow))

		if got, want := queryInt(t, h.DB, "SELECT MAX(version_id) FROM goose_db_version"), newestMigrationVersion(t); got != want {
			t.Errorf("migration version: got %d, want %d", got, want)
		}

		settings, err := store.New(h.DB).GetSettings(t.Context())
		if err != nil {
			t.Fatalf("GetSettings: %v", err)
		}

		if settings.ID != 1 {
			t.Errorf("settings.ID: got %d, want 1", settings.ID)
		}
		if !instanceIDPattern.MatchString(settings.InstanceID) {
			t.Errorf("settings.InstanceID: got %q, want 8 lower-case hex chars", settings.InstanceID)
		}
		if len(settings.PasswordSalt) != 16 {
			t.Errorf("len(settings.PasswordSalt): got %d, want 16", len(settings.PasswordSalt))
		}
		if settings.UpdatedAt != 1791964800000 {
			t.Errorf("settings.UpdatedAt: got %d, want %d", settings.UpdatedAt, 1791964800000)
		}
		for name, valid := range map[string]bool{
			"TimeZone":            settings.TimeZone.Valid,
			"PublicUrl":           settings.PublicUrl.Valid,
			"PasswordFingerprint": settings.PasswordFingerprint.Valid,
			"LastDigestDate":      settings.LastDigestDate.Valid,
			"LastBackupAt":        settings.LastBackupAt.Valid,
		} {
			if valid {
				t.Errorf("settings.%s: got a value, want NULL", name)
			}
		}
		if settings.NotificationsEnabled != 1 || settings.QuietEnabled != 1 {
			t.Errorf("notification switches: got %d/%d, want 1/1",
				settings.NotificationsEnabled, settings.QuietEnabled)
		}
		if settings.DigestTime != "09:00" || settings.QuietFrom != "23:00" || settings.QuietTo != "08:00" {
			t.Errorf("times: got %q/%q/%q, want 09:00/23:00/08:00",
				settings.DigestTime, settings.QuietFrom, settings.QuietTo)
		}
		if settings.ReminderLeadMinutes != 60 {
			t.Errorf("settings.ReminderLeadMinutes: got %d, want 60", settings.ReminderLeadMinutes)
		}

		if got := queryString(t, h.DB, "PRAGMA journal_mode"); got != "wal" {
			t.Errorf("PRAGMA journal_mode: got %q, want %q", got, "wal")
		}
		if got := queryInt(t, h.DB, "PRAGMA foreign_keys"); got != 1 {
			t.Errorf("PRAGMA foreign_keys: got %d, want 1", got)
		}
		if got := queryInt(t, h.DB, "PRAGMA busy_timeout"); got != 5000 {
			t.Errorf("PRAGMA busy_timeout: got %d, want 5000", got)
		}
		if got := queryInt(t, h.DB, "PRAGMA synchronous"); got != 1 {
			t.Errorf("PRAGMA synchronous: got %d, want 1 (NORMAL)", got)
		}

		abs := relativeToAbs(t, dir)

		for _, path := range []string{
			filepath.Join(abs, ".lock"),
			filepath.Join(abs, "backups", fmt.Sprintf("pre-migrate-0-%d-20261014-0800.db", newestMigrationVersion(t))),
		} {
			if _, err := os.Stat(path); err != nil {
				t.Errorf("stat %s: %v", path, err)
			}
		}
	})

	t.Run("restart_is_idempotent", func(t *testing.T) {
		dir := t.TempDir()
		clk := clock.NewFake(testNow)

		first := startOpenDataDir(t, dir, clk)

		before, err := store.New(first.DB).GetSettings(t.Context())
		if err != nil {
			t.Fatalf("GetSettings: %v", err)
		}
		if err := first.Close(); err != nil {
			t.Fatalf("first Close: %v", err)
		}

		clk.Advance(time.Hour)

		second := startOpenDataDir(t, dir, clk)

		after, err := store.New(second.DB).GetSettings(t.Context())
		if err != nil {
			t.Fatalf("GetSettings: %v", err)
		}

		if after.InstanceID != before.InstanceID {
			t.Errorf("instance id: got %q, want %q", after.InstanceID, before.InstanceID)
		}
		if !reflect.DeepEqual(after.PasswordSalt, before.PasswordSalt) {
			t.Errorf("password salt: got %x, want %x", after.PasswordSalt, before.PasswordSalt)
		}
		if after.UpdatedAt != 1791964800000 {
			t.Errorf("updated at: got %d, want %d", after.UpdatedAt, 1791964800000)
		}
		if got := queryInt(t, second.DB, "SELECT COUNT(*) FROM settings"); got != 1 {
			t.Errorf("settings rows: got %d, want 1", got)
		}
		if got, want := queryInt(t, second.DB, "SELECT MAX(version_id) FROM goose_db_version"), newestMigrationVersion(t); got != want {
			t.Errorf("migration version: got %d, want %d", got, want)
		}

		backups := filepath.Join(relativeToAbs(t, dir), "backups")
		if got := names(t, backups); len(got) != 1 {
			t.Errorf("backups: got %v, want exactly one file", got)
		}

		if err := second.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}
		if err := second.Close(); err != nil {
			t.Fatalf("third Close: got %v, want nil (the first result)", err)
		}
	})

	t.Run("lock_contention", func(t *testing.T) {
		dir := t.TempDir()
		clk := clock.NewFake(testNow)

		first := startOpenDataDir(t, dir, clk)

		_, err := OpenDataDir(t.Context(), dir, clk, testLogger())
		if !errors.Is(err, ErrLocked) {
			t.Fatalf("second OpenDataDir: got %v, want ErrLocked", err)
		}

		lockPath := filepath.Join(relativeToAbs(t, dir), ".lock")
		if !strings.Contains(err.Error(), lockPath) {
			t.Errorf("error %q does not contain %q", err, lockPath)
		}

		if err := first.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		startOpenDataDir(t, dir, clk)
	})

	t.Run("downgrade_guard", func(t *testing.T) {
		dir := t.TempDir()
		clk := clock.NewFake(testNow)

		ahead := startDataDir(t, dir, clk, mapFS(t))
		if err := ahead.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		backups := filepath.Join(relativeToAbs(t, dir), "backups")
		before := names(t, backups)

		_, err := OpenDataDir(t.Context(), dir, clk, testLogger())
		if !errors.Is(err, ErrDatabaseNewer) {
			t.Fatalf("OpenDataDir on a newer database: got %v, want ErrDatabaseNewer", err)
		}

		want := fmt.Sprintf("database is newer than this binary: database version %d, newest migration %d",
			newestMigrationVersion(t)+1, newestMigrationVersion(t))
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}

		if after := names(t, backups); !reflect.DeepEqual(after, before) {
			t.Errorf("backups changed: got %v, want %v", after, before)
		}

		// The failed start released the lock.
		startDataDir(t, dir, clk, mapFS(t))
	})

	t.Run("pre-migrate_copy_keeps_3", func(t *testing.T) {
		dir := t.TempDir()

		first := startDataDir(t, dir, clock.NewFake(time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC)), embeddedMigrations())
		if err := first.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		for _, name := range []string{
			"pre-migrate-0-1-20261002-0300.db",
			"pre-migrate-0-1-20261003-0300.db",
			"microjira-20261001-0300.db",
			"notes.txt",
		} {
			writeBackup(t, dir, name)
		}

		second := startDataDir(t, dir, clock.NewFake(testNow), mapFS(t))

		backups := filepath.Join(relativeToAbs(t, dir), "backups")
		newest := newestMigrationVersion(t)
		copyName := fmt.Sprintf("pre-migrate-%d-%d-20261014-0800.db", newest, newest+1)
		copyPath := filepath.Join(backups, copyName)

		if _, err := os.Stat(copyPath); err != nil {
			t.Fatalf("stat %s: %v", copyPath, err)
		}

		want := []string{
			"pre-migrate-0-1-20261002-0300.db",
			"pre-migrate-0-1-20261003-0300.db",
			copyName,
		}
		if got := preMigrateNames(t, backups); !reflect.DeepEqual(got, want) {
			t.Errorf("pre-migrate copies: got %v, want %v", got, want)
		}

		for _, name := range []string{"microjira-20261001-0300.db", "notes.txt"} {
			if _, err := os.Stat(filepath.Join(backups, name)); err != nil {
				t.Errorf("stat %s: %v", name, err)
			}
		}

		if got, want := queryInt(t, second.DB, "SELECT MAX(version_id) FROM goose_db_version"), newest+1; got != want {
			t.Errorf("migration version: got %d, want %d", got, want)
		}
		if got := tableCount(t, second.DB, "extra"); got != 1 {
			t.Errorf("table extra: got %d, want 1", got)
		}

		// The copy was taken before p.Up: the embedded version, no `extra` table.
		copyDB := openDB(t, copyPath)

		if got, want := queryInt(t, copyDB, "SELECT MAX(version_id) FROM goose_db_version"), newest; got != want {
			t.Errorf("copy migration version: got %d, want %d", got, want)
		}
		if got := tableCount(t, copyDB, "extra"); got != 0 {
			t.Errorf("copy table extra: got %d, want 0", got)
		}
	})

	t.Run("pre-migrate_out_of_range_name_kept", func(t *testing.T) {
		// A hand-made name whose number does not fit an int. It matches no
		// rotation candidate, so it cannot push a neighbour out of keep-3 and
		// rotation cannot delete on an out-of-range conversion.
		const handmade = "pre-migrate-99999999999-1-20261020-2359.db"

		if preMigrateName.MatchString(handmade) {
			t.Fatalf("preMigrateName matches %q, want no match", handmade)
		}

		dir := t.TempDir()

		for _, name := range []string{
			handmade,
			"pre-migrate-0-1-20261002-0300.db",
			"pre-migrate-0-1-20261003-0300.db",
		} {
			writeBackup(t, dir, name)
		}

		startDataDir(t, dir, clock.NewFake(testNow), mapFS(t))

		backups := filepath.Join(relativeToAbs(t, dir), "backups")

		newest := newestMigrationVersion(t)

		want := []string{
			"pre-migrate-0-1-20261002-0300.db",
			"pre-migrate-0-1-20261003-0300.db",
			fmt.Sprintf("pre-migrate-0-%d-20261014-0800.db", newest+1),
			handmade,
		}
		if got := preMigrateNames(t, backups); !reflect.DeepEqual(got, want) {
			t.Errorf("pre-migrate copies: got %v, want %v", got, want)
		}
	})

	t.Run("not_writable", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "a-file")
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatalf("write %s: %v", file, err)
		}

		_, err := OpenDataDir(t.Context(), file, clock.NewFake(testNow), testLogger())
		if !errors.Is(err, ErrDataDirNotWritable) {
			t.Fatalf("OpenDataDir on a file: got %v, want ErrDataDirNotWritable", err)
		}
		for _, want := range []string{"uid", "user:"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not contain %q", err, want)
			}
		}
	})
}

func TestParseMountinfo(t *testing.T) {
	// One line per mount, in the order Linux writes them.
	mountinfo := strings.Join([]string{
		"36 35 98:0 / / rw,noatime - ext4 /dev/root rw",
		"37 36 0:22 / /mnt/nas rw - nfs4 server:/export rw",
		"38 36 0:23 / /mnt/nas2 rw - cifs //server/share rw",
		`39 36 0:24 / /mnt/my\040share rw - smb3 //server/share2 rw`,
	}, "\n") + "\n"

	tests := []struct {
		dir  string
		want string
		ok   bool
	}{
		{dir: "/mnt/nas/data", want: "nfs4", ok: true},
		{dir: "/mnt/nas2", want: "cifs", ok: true},
		{dir: "/mnt/my share/data", want: "smb3", ok: true},
		{dir: "/mnt/nas2x/data", want: "", ok: false},
		{dir: "/home/owner", want: "", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			got, ok := parseMountinfo(strings.NewReader(mountinfo), tt.dir)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("parseMountinfo(%q): got (%q, %t), want (%q, %t)", tt.dir, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	dir := t.TempDir()
	startOpenDataDir(t, dir, clock.NewFake(testNow))

	// Open takes no lock, so it succeeds while the data dir is held.
	other := openDB(t, filepath.Join(dir, "other.db"))

	if got := queryString(t, other, "PRAGMA journal_mode"); got != "wal" {
		t.Errorf("PRAGMA journal_mode: got %q, want %q", got, "wal")
	}
	if got := queryInt(t, other, "PRAGMA foreign_keys"); got != 1 {
		t.Errorf("PRAGMA foreign_keys: got %d, want 1", got)
	}
	if got := tableCount(t, other, "goose_db_version"); got != 0 {
		t.Errorf("goose_db_version: got %d, want 0", got)
	}
}
