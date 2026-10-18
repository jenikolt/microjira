// daily_test.go proves the automatic daily copy of P-21 (AC-4, AC-5, AC-6,
// AC-7): the 03:00 moment in the Owner time zone, the same-day catch-up, UTC
// until the zone is set, the keep-7 rotation, and the one-hour retry after a
// failure.
package backup_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// moscow is the Owner time zone of AC-4 to AC-7.
const moscow = "Europe/Moscow"

// setOwnerZone writes the Owner time zone of the Instance.
func (f *fixture) setOwnerZone(t *testing.T, zone string) {
	t.Helper()

	if _, err := f.db.ExecContext(t.Context(),
		`UPDATE settings SET time_zone = ? WHERE id = 1`, zone); err != nil {
		t.Fatalf("set Owner time zone %q: %v", zone, err)
	}
}

// setLastBackupAt writes the automatic-copy moment of the settings row.
func (f *fixture) setLastBackupAt(t *testing.T, ms int64) {
	t.Helper()

	if _, err := f.db.ExecContext(t.Context(),
		`UPDATE settings SET last_backup_at = ? WHERE id = 1`, ms); err != nil {
		t.Fatalf("set last_backup_at: %v", err)
	}
}

// lastBackupAt reads the automatic-copy moment of the settings row.
func (f *fixture) lastBackupAt(t *testing.T) sql.NullInt64 {
	t.Helper()

	var value sql.NullInt64

	if err := f.db.QueryRowContext(t.Context(),
		`SELECT last_backup_at FROM settings WHERE id = 1`).Scan(&value); err != nil {
		t.Fatalf("read last_backup_at: %v", err)
	}

	return value
}

// tickAt moves the fake clock to moment and runs one scheduler pass.
func (f *fixture) tickAt(t *testing.T, moment time.Time) (bool, error) {
	t.Helper()

	f.clock.Set(moment)

	return f.service.Tick(context.Background())
}

// fileNames answers the sorted names of one directory of the data directory; a
// missing directory is empty.
func (f *fixture) fileNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(f.dataDir, dir))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		t.Fatalf("read %s/: %v", dir, err)
	}

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	sort.Strings(names)

	return names
}

// writeFile writes one small file of a test data directory.
func writeFile(t *testing.T, path string) {
	t.Helper()

	if err := os.WriteFile(path, []byte("copy"), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// TestDaily proves the daily copy of P-21 and its rotation.
func TestDaily(t *testing.T) {
	t.Run("runs_at_0300_owner_time_once_per_day", func(t *testing.T) {
		f := newFixture(t)
		f.setOwnerZone(t, moscow)

		// The copy of the previous local day, 2026-10-13T03:00 Moscow.
		previous := time.Date(2026, 10, 13, 0, 0, 0, 0, time.UTC)
		f.setLastBackupAt(t, previous.UnixMilli())

		if ran, err := f.tickAt(t, time.Date(2026, 10, 13, 23, 59, 0, 0, time.UTC)); ran || err != nil {
			t.Fatalf("Tick at 02:59 Moscow: got (%v, %v), want (false, nil)", ran, err)
		}

		moment := time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC)

		ran, err := f.tickAt(t, moment)
		if !ran || err != nil {
			t.Fatalf("Tick at 03:00 Moscow: got (%v, %v), want (true, nil)", ran, err)
		}

		if _, err := os.Stat(filepath.Join(f.dataDir, "backups", "microjira-20261014-0300.db")); err != nil {
			t.Fatalf("daily copy: %v", err)
		}

		if got := f.lastBackupAt(t); !got.Valid || got.Int64 != moment.UnixMilli() {
			t.Fatalf("last_backup_at: got %v, want %d", got, moment.UnixMilli())
		}

		if ran, err := f.tickAt(t, moment.Add(30*time.Second)); ran || err != nil {
			t.Fatalf("second Tick on the same local day: got (%v, %v), want (false, nil)", ran, err)
		}
	})

	t.Run("same_day_catch_up", func(t *testing.T) {
		f := newFixture(t)
		f.setOwnerZone(t, moscow)

		// 10:00 Moscow without a copy: the Instance was down at 03:00.
		ran, err := f.tickAt(t, time.Date(2026, 10, 14, 7, 0, 0, 0, time.UTC))
		if !ran || err != nil {
			t.Fatalf("catch-up Tick: got (%v, %v), want (true, nil)", ran, err)
		}

		if _, err := os.Stat(filepath.Join(f.dataDir, "backups", "microjira-20261014-1000.db")); err != nil {
			t.Fatalf("catch-up copy: %v", err)
		}
	})

	t.Run("utc_until_time_zone_set", func(t *testing.T) {
		f := newFixture(t)

		if ran, err := f.tickAt(t, time.Date(2026, 10, 14, 2, 59, 0, 0, time.UTC)); ran || err != nil {
			t.Fatalf("Tick at 02:59 UTC: got (%v, %v), want (false, nil)", ran, err)
		}

		ran, err := f.tickAt(t, time.Date(2026, 10, 14, 3, 0, 0, 0, time.UTC))
		if !ran || err != nil {
			t.Fatalf("Tick at 03:00 UTC: got (%v, %v), want (true, nil)", ran, err)
		}

		if _, err := os.Stat(filepath.Join(f.dataDir, "backups", "microjira-20261014-0300.db")); err != nil {
			t.Fatalf("daily copy: %v", err)
		}
	})

	t.Run("keeps_seven_newest", func(t *testing.T) {
		f := newFixture(t)
		f.setOwnerZone(t, moscow)

		// The data directory starts with the pre-migration copy of 002; the
		// rotation test seeds its own files.
		backups := filepath.Join(f.dataDir, "backups")
		if err := os.RemoveAll(backups); err != nil {
			t.Fatalf("clear backups/: %v", err)
		}

		if err := os.MkdirAll(backups, 0o700); err != nil {
			t.Fatalf("create backups/: %v", err)
		}

		for day := 1; day <= 8; day++ {
			writeFile(t, filepath.Join(backups, fmt.Sprintf("microjira-202610%02d-0300.db", day)))
		}

		writeFile(t, filepath.Join(backups, "pre-migrate-1-2-20261001-0300.db"))
		writeFile(t, filepath.Join(backups, "notes.txt"))

		ran, err := f.tickAt(t, time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
		if !ran || err != nil {
			t.Fatalf("Tick: got (%v, %v), want (true, nil)", ran, err)
		}

		want := []string{
			"microjira-20261003-0300.db",
			"microjira-20261004-0300.db",
			"microjira-20261005-0300.db",
			"microjira-20261006-0300.db",
			"microjira-20261007-0300.db",
			"microjira-20261008-0300.db",
			"microjira-20261014-0300.db",
			"notes.txt",
			"pre-migrate-1-2-20261001-0300.db",
		}
		if got := f.fileNames(t, "backups"); !slices.Equal(got, want) {
			t.Fatalf("backups/: got %v, want %v", got, want)
		}
	})

	t.Run("failure_retries_after_one_hour", func(t *testing.T) {
		f := newFixture(t)
		f.setOwnerZone(t, moscow)

		// A backups/ that cannot be created: the copy fails at its first step.
		backups := filepath.Join(f.dataDir, "backups")
		if err := os.MkdirAll(backups, 0o700); err != nil {
			t.Fatalf("create backups/: %v", err)
		}

		if err := os.RemoveAll(backups); err != nil {
			t.Fatalf("remove backups/: %v", err)
		}

		writeFile(t, backups)

		moment := time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC)

		ran, err := f.tickAt(t, moment)
		if !ran || err == nil {
			t.Fatalf("failed Tick: got (%v, %v), want (true, error)", ran, err)
		}

		if got := f.lastBackupAt(t); got.Valid {
			t.Fatalf("last_backup_at after a failure: got %v, want NULL", got)
		}

		for _, name := range f.fileNames(t, "tmp") {
			if strings.HasPrefix(name, "daily-") {
				t.Errorf("tmp/ holds the failed copy %q", name)
			}
		}

		if ran, err := f.tickAt(t, moment.Add(30*time.Second)); ran || err != nil {
			t.Fatalf("Tick 30 s after the failure: got (%v, %v), want (false, nil)", ran, err)
		}

		if ran, err := f.tickAt(t, moment.Add(time.Hour)); !ran || err == nil {
			t.Fatalf("Tick one hour after the failure: got (%v, %v), want (true, error)", ran, err)
		}
	})
}
