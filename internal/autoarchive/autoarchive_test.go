// autoarchive_test.go proves AC-4, AC-5, AC-7 and AC-8 of task 051 on a real
// migrated data directory: the midnight auto-archive of P-13 (phase A), its
// once-per-date marker, «Никогда», the first tick after the upgrade, the seed
// dataset and the loop of A-6.
package autoarchive

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"reflect"
	"testing"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/seed"
)

// AC-4 reference moments: 8 Oct 23:59 and 9 Oct 00:00 Moscow time, and the
// first tick of 16 Oct, 00:00:10 Moscow time.
var (
	beforeCutoff = time.Date(2026, 10, 8, 20, 59, 0, 0, time.UTC)
	atCutoff     = time.Date(2026, 10, 8, 21, 0, 0, 0, time.UTC)
	firstTick    = time.Date(2026, 10, 15, 21, 0, 10, 0, time.UTC)
	createdAt    = time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
)

// instance is one migrated data directory with a fake clock.
type instance struct {
	db    *sql.DB
	clock *clock.Fake
}

// newInstance runs the A-6 startup on a temp data dir; the handle closes in
// t.Cleanup (Windows cannot delete an open file).
func newInstance(t *testing.T, now time.Time) *instance {
	t.Helper()

	clk := clock.NewFake(now)

	handle, err := db.OpenDataDir(t.Context(), t.TempDir(), clk, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close the data dir: %v", err)
		}
	})

	return &instance{db: handle.DB, clock: clk}
}

// service builds the Service under test over the instance.
func (i *instance) service() *Service {
	return New(i.db, i.clock, slog.New(slog.DiscardHandler))
}

// exec runs one SQL write of the test setup.
func (i *instance) exec(t *testing.T, query string, args ...any) sql.Result {
	t.Helper()

	result, err := i.db.ExecContext(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}

	return result
}

// settings writes the Owner time zone, the setting and the marker.
func (i *instance) settings(t *testing.T, zone string, days int, marker any) {
	t.Helper()

	i.exec(t, "UPDATE settings SET time_zone = ?, auto_archive_days = ?, last_auto_archive_date = ? WHERE id = 1",
		zone, days, marker)
}

// marker reads `settings.last_auto_archive_date`.
func (i *instance) marker(t *testing.T) sql.NullString {
	t.Helper()

	var marker sql.NullString

	if err := i.db.QueryRowContext(t.Context(),
		"SELECT last_auto_archive_date FROM settings WHERE id = 1").Scan(&marker); err != nil {
		t.Fatalf("read the marker: %v", err)
	}

	return marker
}

// board creates one Project with a Final column and answers both ids.
func (i *instance) board(t *testing.T) (projectID, columnID int64) {
	t.Helper()

	result := i.exec(t, `INSERT INTO projects (name, name_key, position, created_at, updated_at)
		VALUES ('Дом', 'дом', 0, ?, ?)`, createdAt, createdAt)

	projectID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("project id: %v", err)
	}

	result = i.exec(t, `INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at)
		VALUES (?, 'Готово', 'готово', 1, 0, ?, ?)`, projectID, createdAt, createdAt)

	columnID, err = result.LastInsertId()
	if err != nil {
		t.Fatalf("column id: %v", err)
	}

	return projectID, columnID
}

// taskRow is the part of a tasks row auto-archive may change.
type taskRow struct {
	ID          int64
	Position    int64
	CompletedAt sql.NullInt64
	ArchivedAt  sql.NullInt64
	Version     int64
	UpdatedAt   int64
}

// insertTask writes one Task of the column at the next Position.
func (i *instance) insertTask(t *testing.T, projectID, columnID int64, row taskRow) int64 {
	t.Helper()

	result := i.exec(t, `INSERT INTO tasks (project_id, column_id, position, title, completed_at, archived_at,
		version, created_at, updated_at)
		VALUES (?, ?, (SELECT COUNT(*) FROM tasks WHERE column_id = ?), 'Задача', ?, ?, ?, ?, ?)`,
		projectID, columnID, columnID, row.CompletedAt, row.ArchivedAt, row.Version, createdAt, row.UpdatedAt)

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("task id: %v", err)
	}

	return id
}

// tasks reads every Task row in id order.
func (i *instance) tasks(t *testing.T) map[int64]taskRow {
	t.Helper()

	rows, err := i.db.QueryContext(t.Context(),
		"SELECT id, position, completed_at, archived_at, version, updated_at FROM tasks ORDER BY id")
	if err != nil {
		t.Fatalf("read tasks: %v", err)
	}

	defer func() { _ = rows.Close() }()

	tasks := map[int64]taskRow{}

	for rows.Next() {
		var row taskRow

		if err := rows.Scan(&row.ID, &row.Position, &row.CompletedAt, &row.ArchivedAt, &row.Version,
			&row.UpdatedAt); err != nil {
			t.Fatalf("scan task: %v", err)
		}

		tasks[row.ID] = row
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read tasks: %v", err)
	}

	return tasks
}

// ms is a moment as the nullable Unix ms of a tasks column.
func ms(moment time.Time) sql.NullInt64 {
	return sql.NullInt64{Int64: moment.UnixMilli(), Valid: true}
}

// fixture is the AC-4 and AC-5 setup: Moscow, 7 days, marker 15 Oct, and the
// four Tasks of the two criteria.
type fixture struct {
	*instance

	old, fresh, open, archived int64
}

// newFixture writes the AC-4 setup with the given setting.
func newFixture(t *testing.T, days int, marker any) fixture {
	t.Helper()

	i := newInstance(t, firstTick)
	i.settings(t, "Europe/Moscow", days, marker)

	projectID, columnID := i.board(t)
	done := ms(time.Date(2026, 10, 8, 10, 0, 0, 0, time.UTC))

	return fixture{
		instance: i,
		old:      i.insertTask(t, projectID, columnID, taskRow{CompletedAt: done, Version: 4, UpdatedAt: beforeCutoff.UnixMilli()}),
		fresh:    i.insertTask(t, projectID, columnID, taskRow{CompletedAt: done, Version: 2, UpdatedAt: atCutoff.UnixMilli()}),
		open:     i.insertTask(t, projectID, columnID, taskRow{Version: 3, UpdatedAt: beforeCutoff.UnixMilli()}),
		archived: i.insertTask(t, projectID, columnID, taskRow{
			CompletedAt: done, ArchivedAt: ms(time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC)),
			Version: 5, UpdatedAt: time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC).UnixMilli(),
		}),
	}
}

// tick runs one Tick and fails the test on an error.
func tick(t *testing.T, service *Service) int64 {
	t.Helper()

	archived, err := service.Tick(t.Context())
	if err != nil {
		t.Fatalf("Tick: %v", err)
	}

	return archived
}

// wantMarker proves the stored local date of the last check.
func wantMarker(t *testing.T, i *instance, want string) {
	t.Helper()

	if got := i.marker(t); !got.Valid || got.String != want {
		t.Errorf("last_auto_archive_date: got %v, want %q", got, want)
	}
}

// TestTick is AC-4, AC-5 and AC-7.
func TestTick(t *testing.T) {
	t.Run("archives_before_the_cutoff", func(t *testing.T) {
		f := newFixture(t, 7, "2026-10-15")
		service := f.service()
		before := f.tasks(t)

		if got := tick(t, service); got != 1 {
			t.Errorf("Tick at 16 Oct 00:00:10: got %d, want 1", got)
		}

		after := f.tasks(t)

		want := before[f.old]
		want.ArchivedAt = ms(firstTick)
		want.UpdatedAt = firstTick.UnixMilli()
		want.Version++

		if got := after[f.old]; got != want {
			t.Errorf("task changed 8 Oct 23:59: got %+v, want %+v", got, want)
		}

		if got := after[f.fresh]; got != before[f.fresh] {
			t.Errorf("task changed 9 Oct 00:00: got %+v, want the unchanged %+v", got, before[f.fresh])
		}

		wantMarker(t, f.instance, "2026-10-16")

		// The second tick of the same local date changes nothing.
		f.clock.Set(firstTick.Add(30 * time.Second))

		if got := tick(t, service); got != 0 {
			t.Errorf("second Tick: got %d, want 0", got)
		}

		if got := f.tasks(t); !reflect.DeepEqual(got, after) {
			t.Errorf("second Tick changed rows:\n got %+v\nwant %+v", got, after)
		}
	})

	t.Run("untouched_rows", func(t *testing.T) {
		f := newFixture(t, 7, "2026-10-15")
		before := f.tasks(t)

		tick(t, f.service())

		after := f.tasks(t)

		for _, id := range []int64{f.open, f.archived} {
			if after[id] != before[id] {
				t.Errorf("task %d: got %+v, want the unchanged %+v", id, after[id], before[id])
			}
		}
	})

	t.Run("never", func(t *testing.T) {
		f := newFixture(t, 0, "2026-10-15")
		before := f.tasks(t)

		if got := tick(t, f.service()); got != 0 {
			t.Errorf("Tick with «Никогда»: got %d, want 0", got)
		}

		if got := f.tasks(t); !reflect.DeepEqual(got, before) {
			t.Errorf("Tick with «Никогда» changed rows:\n got %+v\nwant %+v", got, before)
		}

		wantMarker(t, f.instance, "2026-10-16")
	})

	t.Run("first_tick", func(t *testing.T) {
		f := newFixture(t, 7, nil)
		before := f.tasks(t)

		if got := tick(t, f.service()); got != 0 {
			t.Errorf("first Tick: got %d, want 0", got)
		}

		if got := f.tasks(t); !reflect.DeepEqual(got, before) {
			t.Errorf("first Tick changed rows:\n got %+v\nwant %+v", got, before)
		}

		wantMarker(t, f.instance, "2026-10-16")
	})

	t.Run("seeded_database", func(t *testing.T) {
		// The reference now of seed.md: Wednesday 2026-10-14 11:00 Europe/Moscow.
		now := time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)
		dataDir := t.TempDir()
		clk := clock.NewFake(now)

		handle, err := db.OpenDataDir(t.Context(), dataDir, clk, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatalf("OpenDataDir: %v", err)
		}

		t.Cleanup(func() {
			if err := handle.Close(); err != nil {
				t.Errorf("close the data dir: %v", err)
			}
		})

		root, err := os.OpenRoot(dataDir)
		if err != nil {
			t.Fatalf("open the data dir root: %v", err)
		}

		t.Cleanup(func() {
			if err := root.Close(); err != nil {
				t.Errorf("close the data dir root: %v", err)
			}
		})

		if _, err := seed.Run(t.Context(), handle.DB, root, clk); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}

		i := &instance{db: handle.DB, clock: clk}
		i.exec(t, "UPDATE settings SET last_auto_archive_date = '2026-10-13' WHERE id = 1")

		if got := tick(t, i.service()); got != 0 {
			t.Errorf("Tick on the seed: got %d, want 0", got)
		}

		wantMarker(t, i, "2026-10-14")

		var (
			archivedAt sql.NullInt64
			updatedAt  int64
		)

		if err := i.db.QueryRowContext(t.Context(),
			"SELECT archived_at, updated_at FROM tasks WHERE title = 'Демонтаж старой плитки'").
			Scan(&archivedAt, &updatedAt); err != nil {
			t.Fatalf("read «Демонтаж старой плитки»: %v", err)
		}

		if archivedAt.Valid || updatedAt != now.Add(-144*time.Hour).UnixMilli() {
			t.Errorf("«Демонтаж старой плитки»: got archived_at %v, updated_at %d; want NULL, now − 144 h",
				archivedAt, updatedAt)
		}

		var archive []string

		rows, err := i.db.QueryContext(t.Context(),
			`SELECT p.name || ': ' || t.title FROM tasks t JOIN projects p ON p.id = t.project_id
			 WHERE t.archived_at IS NOT NULL ORDER BY t.id`)
		if err != nil {
			t.Fatalf("read the Archive: %v", err)
		}

		defer func() { _ = rows.Close() }()

		for rows.Next() {
			var entry string

			if err := rows.Scan(&entry); err != nil {
				t.Fatalf("scan the Archive: %v", err)
			}

			archive = append(archive, entry)
		}

		if err := rows.Err(); err != nil {
			t.Fatalf("read the Archive: %v", err)
		}

		if want := []string{"Дом: Вызвать мастера по стиральной машине"}; !reflect.DeepEqual(archive, want) {
			t.Errorf("Archived Tasks: got %q, want %q", archive, want)
		}
	})
}

// TestLoop is AC-8: one tick at start, and a prompt return after the context
// ends.
func TestLoop(t *testing.T) {
	i := newInstance(t, firstTick)
	i.settings(t, "Europe/Moscow", 7, nil)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		i.service().Loop(ctx)
	}()

	deadline := time.Now().Add(5 * time.Second)

	for !i.marker(t).Valid {
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatal("Loop did not tick at start within 5 s")
		}

		time.Sleep(10 * time.Millisecond)
	}

	wantMarker(t, i, "2026-10-16")

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Loop did not return within 5 s after its context ended")
	}
}
