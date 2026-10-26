// seed_test.go proves the dataset of docs/spec/seed.md in this package: the
// Summary and the rows of AC-1, the derived columns of AC-2, the two refusals of
// AC-3, the stored time zone of AC-4 and the generated image of AC-5.
package seed

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"io/fs"
	"log/slog"
	"os"
	"testing"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db"
)

// referenceNow is the fixed reference of seed.md: Wednesday 2026-10-14 11:00 Europe/Moscow.
var referenceNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// testPublicURL is the A-5 example address the refusal of AC-3 leaves alone.
const testPublicURL = "http://192.168.1.10:8080"

// testInstance is one started data directory of Part A: a real SQLite file with
// the migrations, a fake clock, the settings row and the data-directory root.
type testInstance struct {
	db    *sql.DB
	root  *os.Root
	clock *clock.Fake
}

// newTestInstance runs the 002 startup on a temp data dir. The root closes
// before the database: Windows cannot delete an open file.
func newTestInstance(t *testing.T, now time.Time) *testInstance {
	t.Helper()

	dataDir := t.TempDir()
	clk := clock.NewFake(now)

	handle, err := db.OpenDataDir(context.Background(), dataDir, clk, slog.New(slog.DiscardHandler))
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

	return &testInstance{db: handle.DB, root: root, clock: clk}
}

// run seeds the instance and fails the test on error.
func (i *testInstance) run(t *testing.T) Summary {
	t.Helper()

	summary, err := Run(t.Context(), i.db, i.root, i.clock)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	return summary
}

// count answers one COUNT(*) of the instance.
func (i *testInstance) count(t *testing.T, query string, args ...any) int {
	t.Helper()

	var count int

	if err := i.db.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}

	return count
}

// TestRun proves AC-1 to AC-4, and AC-3 of task 051.
func TestRun(t *testing.T) {
	t.Run("fills_an_empty_database", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)

		summary := instance.run(t)

		if want := (Summary{Projects: 3, Columns: 13, Tasks: 20, TimeEntries: 10, Attachments: 6}); summary != want {
			t.Errorf("summary: got %+v, want %+v", summary, want)
		}

		for table, want := range map[string]int{
			"projects": 3, "columns": 13, "tasks": 20, "time_entries": 10, "attachments": 6,
		} {
			if got := instance.count(t, "SELECT COUNT(*) FROM "+table); got != want {
				t.Errorf("%s rows: got %d, want %d", table, got, want)
			}
		}

		// Every Attachment row has its file, of the recorded size (A-12).
		rows, err := instance.db.QueryContext(t.Context(),
			"SELECT id, task_id, size_bytes FROM attachments ORDER BY id")
		if err != nil {
			t.Fatalf("read the attachments: %v", err)
		}

		defer func() { _ = rows.Close() }()

		files := 0

		for rows.Next() {
			var id, taskID, size int64

			if err := rows.Scan(&id, &taskID, &size); err != nil {
				t.Fatalf("scan an attachment: %v", err)
			}

			name := attachmentFile(taskID, id)

			data, err := instance.root.ReadFile(name)
			if err != nil {
				t.Errorf("read %s: %v", name, err)

				continue
			}

			if int64(len(data)) != size {
				t.Errorf("%s: got %d bytes, want size_bytes %d", name, len(data), size)
			}

			files++
		}

		if err := rows.Err(); err != nil {
			t.Fatalf("read the attachments: %v", err)
		}

		if files != 6 {
			t.Errorf("attachment files: got %d, want 6", files)
		}
	})

	t.Run("derived_columns", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)
		instance.run(t)

		// Positions are dense per scope (data-model.md, Conventions).
		wantDense(t, "Projects", positions(t, instance.db, "SELECT position FROM projects ORDER BY position"))

		for _, projectID := range positions(t, instance.db, "SELECT id FROM projects ORDER BY position") {
			wantDense(t, fmt.Sprintf("Columns of Project %d", projectID), positions(t, instance.db,
				"SELECT position FROM columns WHERE project_id = ? ORDER BY position", projectID))
		}

		for _, columnID := range positions(t, instance.db, "SELECT id FROM columns ORDER BY project_id, position") {
			wantDense(t, fmt.Sprintf("Tasks of Column %d", columnID), positions(t, instance.db,
				"SELECT position FROM tasks WHERE column_id = ? ORDER BY position", columnID))
		}

		// completed_at is set exactly for the Tasks in a Final column (P-6).
		rows, err := instance.db.QueryContext(t.Context(),
			"SELECT t.completed_at, c.is_final FROM tasks AS t JOIN columns AS c ON c.id = t.column_id")
		if err != nil {
			t.Fatalf("read the completed Tasks: %v", err)
		}

		defer func() { _ = rows.Close() }()

		completed := 0

		for rows.Next() {
			var (
				completedAt sql.NullInt64
				isFinal     int64
			)

			if err := rows.Scan(&completedAt, &isFinal); err != nil {
				t.Fatalf("scan a Task: %v", err)
			}

			if completedAt.Valid != (isFinal == 1) {
				t.Errorf("task: completed_at %v next to is_final %d", completedAt, isFinal)
			}

			if completedAt.Valid {
				completed++
			}
		}

		if err := rows.Err(); err != nil {
			t.Fatalf("read the completed Tasks: %v", err)
		}

		if completed != 5 {
			t.Errorf("completed Tasks: got %d, want the 5 of the two Final columns of seed.md", completed)
		}

		// deadline_set_at is the seeding moment for the 16 Tasks with a Deadline
		// and NULL for the other 4 (P-16.2).
		now := referenceNow.UnixMilli()

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE deadline_date IS NOT NULL"); got != 16 {
			t.Errorf("Tasks with a Deadline: got %d, want 16", got)
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE deadline_set_at = ?", now); got != 16 {
			t.Errorf("Tasks with deadline_set_at = the clock: got %d, want 16", got)
		}

		if got := instance.count(t,
			"SELECT COUNT(*) FROM tasks WHERE deadline_date IS NULL AND deadline_set_at IS NOT NULL"); got != 0 {
			t.Errorf("Tasks without a Deadline and with deadline_set_at: got %d, want 0", got)
		}

		// created_at is the seeding moment − 240 h for every Project, Column and Task.
		createdAt := hoursAgo(referenceNow, createdHoursAgo)

		for _, table := range []string{"projects", "columns", "tasks"} {
			if got := instance.count(t, "SELECT COUNT(*) FROM "+table+" WHERE created_at <> ?", createdAt); got != 0 {
				t.Errorf("%s.created_at: got %d rows different from %d, want 0", table, got, createdAt)
			}
		}
	})

	t.Run("refuses_when_a_project_exists", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)

		// One Project of an earlier run, and a settings row the refusal leaves alone.
		if _, err := instance.db.ExecContext(t.Context(),
			`INSERT INTO projects (name, name_key, position, created_at, updated_at)
			 VALUES ('Существующий', 'существующий', 0, 1, 1)`); err != nil {
			t.Fatalf("insert a Project: %v", err)
		}

		if _, err := instance.db.ExecContext(t.Context(),
			"UPDATE settings SET public_url = ?, updated_at = 1 WHERE id = 1", testPublicURL); err != nil {
			t.Fatalf("update the settings: %v", err)
		}

		before := readSettings(t, instance.db)

		summary, err := Run(t.Context(), instance.db, instance.root, instance.clock)

		if !errors.Is(err, ErrNotEmpty) {
			t.Fatalf("Run: got %v, want ErrNotEmpty", err)
		}

		if summary != (Summary{}) {
			t.Errorf("summary: got %+v, want the zero Summary", summary)
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks"); got != 0 {
			t.Errorf("tasks: got %d, want 0", got)
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM columns"); got != 0 {
			t.Errorf("columns: got %d, want 0", got)
		}

		if _, err := instance.root.Stat("attachments"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("attachments directory: got %v, want fs.ErrNotExist", err)
		}

		if after := readSettings(t, instance.db); after != before {
			t.Errorf("settings: got %+v, want %+v", after, before)
		}
	})

	t.Run("second_run_refused", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)
		instance.run(t)

		summary, err := Run(t.Context(), instance.db, instance.root, instance.clock)

		if !errors.Is(err, ErrNotEmpty) {
			t.Fatalf("second Run: got %v, want ErrNotEmpty", err)
		}

		if summary != (Summary{}) {
			t.Errorf("summary: got %+v, want the zero Summary", summary)
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks"); got != 20 {
			t.Errorf("tasks: got %d, want the 20 of the first run", got)
		}
	})

	t.Run("keeps_time_zone_and_public_url", func(t *testing.T) {
		// Moscow and Berlin are on different dates at this moment (AC-4).
		now := time.Date(2026, 10, 13, 21, 30, 0, 0, time.UTC)
		instance := newTestInstance(t, now)

		if _, err := instance.db.ExecContext(t.Context(),
			"UPDATE settings SET time_zone = ?, public_url = ? WHERE id = 1", "Europe/Berlin", testPublicURL); err != nil {
			t.Fatalf("update the settings: %v", err)
		}

		instance.run(t)

		want := settingsRow{
			TimeZone:             "Europe/Berlin",
			PublicURL:            testPublicURL,
			NotificationsEnabled: 1,
			DigestTime:           "09:00",
			ReminderLeadMinutes:  60,
			QuietEnabled:         1,
			QuietFrom:            "23:00",
			QuietTo:              "08:00",
			AutoArchiveDays:      7,
			UpdatedAt:            now.UnixMilli(),
		}

		if got := readSettings(t, instance.db); got != want {
			t.Errorf("settings: got %+v, want %+v", got, want)
		}

		// Berlin is on 13 October: D-1 is the 12th and D+0 the 13th, where
		// Moscow would already be a day later (A-9, P-7).
		wantDeadline(t, instance, "Оплатить коммунальные услуги", "2026-10-12", "",
			time.Date(2026, 10, 12, 22, 0, 0, 0, time.UTC).UnixMilli())
		wantDeadline(t, instance, "Починить кран на кухне", "2026-10-13", "18:00",
			time.Date(2026, 10, 13, 16, 0, 0, 0, time.UTC).UnixMilli())
	})

	// 051 AC-3: the command writes «Через 7 дней» over any stored value
	// (seed.md "Settings written by the command", P-13).
	t.Run("writes_auto_archive_days", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)

		if _, err := instance.db.ExecContext(t.Context(),
			"UPDATE settings SET auto_archive_days = 30 WHERE id = 1"); err != nil {
			t.Fatalf("update the settings: %v", err)
		}

		instance.run(t)

		if got := readSettings(t, instance.db).AutoArchiveDays; got != 7 {
			t.Errorf("auto_archive_days: got %d, want 7", got)
		}
	})

	// 052 AC-8 (rows): the Tags of seed.md "Tags (phase B)", their incompatible
	// pairs, the Task Tags and the Task Importance of "Tasks (phases B, C1, P)";
	// no seed write moves a Task's version or updated_at ("Time base").
	t.Run("tags", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)
		instance.run(t)

		for table, want := range map[string]int{"tags": 8, "tag_incompatibilities": 2, "task_tags": 17} {
			if got := instance.count(t, "SELECT COUNT(*) FROM "+table); got != want {
				t.Errorf("%s rows: got %d, want %d", table, got, want)
			}
		}

		createdAt := hoursAgo(referenceNow, createdHoursAgo)

		var names []string

		rows, err := instance.db.QueryContext(t.Context(),
			"SELECT name, name_key, COALESCE(default_importance, ''), created_at, updated_at FROM tags ORDER BY id")
		if err != nil {
			t.Fatalf("read the tags: %v", err)
		}

		defer func() { _ = rows.Close() }()

		for rows.Next() {
			var (
				name, key, importance string
				created, updated      int64
			)

			if err := rows.Scan(&name, &key, &importance, &created, &updated); err != nil {
				t.Fatalf("scan a tag: %v", err)
			}

			names = append(names, name)

			if key != name {
				t.Errorf("tag %q: name_key %q, want the name", name, key)
			}

			if want := map[bool]string{true: "high", false: ""}[name == "здоровье"]; importance != want {
				t.Errorf("tag %q: default_importance %q, want %q", name, importance, want)
			}

			if created != createdAt || updated != createdAt {
				t.Errorf("tag %q: stamps %d/%d, want %d", name, created, updated, createdAt)
			}
		}

		if err := rows.Err(); err != nil {
			t.Fatalf("read the tags: %v", err)
		}

		if want := []string{"выходной", "дача", "дом", "здоровье", "нет сил", "работа", "спорт", "тяжёлое"}; fmt.Sprint(names) != fmt.Sprint(want) {
			t.Errorf("tags: got %v, want %v", names, want)
		}

		if got := instance.count(t, `SELECT COUNT(*) FROM tag_incompatibilities AS ti
			JOIN tags AS a ON a.id = ti.tag_id JOIN tags AS b ON b.id = ti.incompatible_tag_id
			WHERE a.name = 'нет сил' AND b.name IN ('спорт', 'тяжёлое')`); got != 2 {
			t.Errorf("incompatible pairs of «нет сил»: got %d, want спорт and тяжёлое", got)
		}

		for title, want := range map[string]string{
			"Подготовить отчёт за квартал":     "high",
			"Обновить презентацию для клиента": "high",
			"Заменить лампочку в коридоре":     "low",
		} {
			if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE title = ? AND importance = ?", title, want); got != 1 {
				t.Errorf("importance of %q: want %q", title, want)
			}
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE importance IS NOT NULL"); got != 3 {
			t.Errorf("Tasks with an Importance: got %d, want 3", got)
		}

		// version 1 and updated_at = the latest of created, completed and
		// archived on every Task.
		if got := instance.count(t, `SELECT COUNT(*) FROM tasks
			WHERE version <> 1 OR updated_at <> MAX(created_at, COALESCE(completed_at, 0), COALESCE(archived_at, 0))`); got != 0 {
			t.Errorf("Tasks with a moved version or updated_at: got %d, want 0", got)
		}
	})

	// 054 AC-9 (rows): the Pool columns, the Day capacity setting, the Day rules
	// and the Plan dates of seed.md "Planning data" (phase C1); no seed write
	// moves a Task's version or updated_at ("Time base").
	t.Run("day_plan", func(t *testing.T) {
		instance := newTestInstance(t, referenceNow)

		if _, err := instance.db.ExecContext(t.Context(),
			"UPDATE settings SET day_capacity_minutes = 60 WHERE id = 1"); err != nil {
			t.Fatalf("update the settings: %v", err)
		}

		instance.run(t)

		if got := instance.count(t, "SELECT day_capacity_minutes FROM settings WHERE id = 1"); got != 240 {
			t.Errorf("day_capacity_minutes: got %d, want 240", got)
		}

		if got := instance.count(t, `SELECT COUNT(*) FROM columns AS c JOIN projects AS p ON p.id = c.project_id
			WHERE c.is_pool = 1 AND ((p.name = 'Дом' AND c.name = 'Сделать') OR (p.name = 'Работа' AND c.name = 'Бэклог'))`); got != 2 {
			t.Errorf("Pool columns «Дом» · «Сделать» and «Работа» · «Бэклог»: got %d, want 2", got)
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM columns WHERE is_pool = 1"); got != 2 {
			t.Errorf("Pool columns: got %d, want 2", got)
		}

		createdAt := hoursAgo(referenceNow, createdHoursAgo)

		rules := []struct {
			tag        string
			weekdays   int64
			start, end sql.NullString
			capacity   sql.NullInt64
		}{
			{tag: "работа", weekdays: 31},
			{tag: "выходной", weekdays: 96, capacity: sql.NullInt64{Int64: 120, Valid: true}},
			{tag: "дача", start: sql.NullString{String: "2026-10-16", Valid: true}, end: sql.NullString{String: "2026-10-18", Valid: true}},
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM day_rules"); got != len(rules) {
			t.Fatalf("day_rules rows: got %d, want %d", got, len(rules))
		}

		for index, want := range rules {
			var (
				tag              string
				weekdays         int64
				start, end       sql.NullString
				capacity         sql.NullInt64
				created, updated int64
			)

			if err := instance.db.QueryRowContext(t.Context(), `SELECT tg.name, r.weekdays, r.start_date, r.end_date,
				r.capacity_minutes, r.created_at, r.updated_at
				FROM day_rules AS r JOIN tags AS tg ON tg.id = r.tag_id ORDER BY r.id LIMIT 1 OFFSET ?`, index).
				Scan(&tag, &weekdays, &start, &end, &capacity, &created, &updated); err != nil {
				t.Fatalf("read day rule %d: %v", index+1, err)
			}

			if tag != want.tag || weekdays != want.weekdays || start != want.start || end != want.end || capacity != want.capacity {
				t.Errorf("day rule %d: got %q %d %v %v %v, want %+v", index+1, tag, weekdays, start, end, capacity, want)
			}

			if created != createdAt || updated != createdAt {
				t.Errorf("day rule %d: stamps %d/%d, want %d", index+1, created, updated, createdAt)
			}
		}

		plans := map[string]string{
			"Записаться к стоматологу":     "2026-10-13",
			"Починить кран на кухне":       "2026-10-14",
			"Заменить лампочку в коридоре": "2026-10-14",
			"Подготовить отчёт за квартал": "2026-10-14",
			"Выбрать плитку для ванной":    "2026-10-14",
			"Покрасить стены в спальне":    "2026-10-16",
		}

		for title, date := range plans {
			if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE title = ? AND plan_date = ?", title, date); got != 1 {
				t.Errorf("plan_date of %q: want %s", title, date)
			}
		}

		if got := instance.count(t, "SELECT COUNT(*) FROM tasks WHERE plan_date IS NOT NULL"); got != len(plans) {
			t.Errorf("Tasks with a Plan date: got %d, want %d", got, len(plans))
		}

		if got := instance.count(t, `SELECT COUNT(*) FROM tasks
			WHERE version <> 1 OR updated_at <> MAX(created_at, COALESCE(completed_at, 0), COALESCE(archived_at, 0))`); got != 0 {
			t.Errorf("Tasks with a moved version or updated_at: got %d, want 0", got)
		}
	})
}

// TestGradientPNG proves AC-5: the size, the two gradient ends and the circles.
func TestGradientPNG(t *testing.T) {
	top, bottom := rgb(0x4dabf7), rgb(0x1864ab)

	data, err := gradientPNG(top, bottom)
	if err != nil {
		t.Fatalf("gradientPNG: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode the image: %v", err)
	}

	if bounds := img.Bounds(); bounds.Dx() != 1200 || bounds.Dy() != 800 {
		t.Fatalf("bounds: got %v, want 1200×800", bounds)
	}

	if got := rgba(img.At(0, 0)); got != top {
		t.Errorf("pixel (0, 0): got %v, want %v", got, top)
	}

	if got := rgba(img.At(0, 799)); got != bottom {
		t.Errorf("pixel (0, 799): got %v, want %v", got, bottom)
	}

	if rgba(img.At(650, 300)) == rgba(img.At(0, 300)) {
		t.Error("pixel (650, 300) is the center of a circle and must differ from (0, 300)")
	}
}

// positions reads one integer column of a query in its order.
func positions(t *testing.T, db *sql.DB, query string, args ...any) []int64 {
	t.Helper()

	rows, err := db.QueryContext(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}

	defer func() { _ = rows.Close() }()

	var values []int64

	for rows.Next() {
		var value int64

		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan %q: %v", query, err)
		}

		values = append(values, value)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read %q: %v", query, err)
	}

	return values
}

// wantDense proves that values are 0 … n−1 in order (data-model.md, Positions).
func wantDense(t *testing.T, label string, values []int64) {
	t.Helper()

	for index, value := range values {
		if value != int64(index) {
			t.Errorf("%s: got Position %d at index %d, want %d", label, value, index, index)
		}
	}
}

// settingsRow is the part of the settings row a seed run keeps and writes.
type settingsRow struct {
	TimeZone             string
	PublicURL            string
	NotificationsEnabled int64
	DigestTime           string
	ReminderLeadMinutes  int64
	QuietEnabled         int64
	QuietFrom            string
	QuietTo              string
	AutoArchiveDays      int64
	UpdatedAt            int64
}

// readSettings reads the columns above from the single settings row.
func readSettings(t *testing.T, db *sql.DB) settingsRow {
	t.Helper()

	var (
		row    settingsRow
		zone   sql.NullString
		public sql.NullString
	)

	err := db.QueryRowContext(t.Context(),
		`SELECT time_zone, public_url, notifications_enabled, digest_time, reminder_lead_minutes,
		        quiet_enabled, quiet_from, quiet_to, auto_archive_days, updated_at
		 FROM settings WHERE id = 1`).
		Scan(&zone, &public, &row.NotificationsEnabled, &row.DigestTime, &row.ReminderLeadMinutes,
			&row.QuietEnabled, &row.QuietFrom, &row.QuietTo, &row.AutoArchiveDays, &row.UpdatedAt)
	if err != nil {
		t.Fatalf("read the settings: %v", err)
	}

	row.TimeZone = zone.String
	row.PublicURL = public.String

	return row
}

// wantDeadline proves the three Deadline columns of one Task by Title.
func wantDeadline(t *testing.T, instance *testInstance, title, date, timeOfDay string, at int64) {
	t.Helper()

	var (
		gotDate sql.NullString
		gotTime sql.NullString
		gotAt   sql.NullInt64
	)

	err := instance.db.QueryRowContext(t.Context(),
		"SELECT deadline_date, deadline_time, deadline_at FROM tasks WHERE title = ?", title).
		Scan(&gotDate, &gotTime, &gotAt)
	if err != nil {
		t.Fatalf("read the Deadline of %q: %v", title, err)
	}

	if !gotDate.Valid || gotDate.String != date {
		t.Errorf("%s: deadline_date = %v, want %q", title, gotDate, date)
	}

	if gotTime.Valid != (timeOfDay != "") || gotTime.String != timeOfDay {
		t.Errorf("%s: deadline_time = %v, want %q", title, gotTime, timeOfDay)
	}

	if !gotAt.Valid || gotAt.Int64 != at {
		t.Errorf("%s: deadline_at = %v, want %d", title, gotAt, at)
	}
}

// rgba reads one pixel in the RGBA model, whatever model the decoder chose.
func rgba(c color.Color) color.RGBA {
	return color.RGBAModel.Convert(c).(color.RGBA)
}
