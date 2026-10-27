package reminders

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/db/store"
	"microjira/internal/telegram"
	"microjira/internal/telegram/telegramtest"
	"microjira/internal/tz"
)

// The values of the AC block of docs/tasks/025-reminders.md.
var (
	// testDeadlineSetAt is 2026-10-14T08:00:00Z: when the AC-1 Deadline was set.
	testDeadlineSetAt = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)
	// testMorning is 13:30Z, before the 14:00Z before moment of AC-1.
	testMorning = time.Date(2026, 10, 14, 13, 30, 0, 0, time.UTC)
)

const (
	testChatID    = 555
	testUserID    = 777
	testPublicURL = "http://192.168.1.10:8080"
)

// env is one Reminder engine over a real database, the fake Bot client and the
// fake clock of A-15.
type env struct {
	t        *testing.T
	db       *sql.DB
	q        *store.Queries
	clock    *clock.Fake
	api      *telegramtest.FakeAPI
	svc      *telegram.Service
	engine   *Engine
	location *time.Location
	// engineSleeps and serviceSleeps record every Sleep of the two seams.
	engineSleeps  []time.Duration
	serviceSleeps []time.Duration
}

// newEnv opens a data directory with the real migrations and builds the engine
// and the Bot service over it. It closes the database in t.Cleanup: Windows
// cannot delete an open file.
func newEnv(t *testing.T, start time.Time) *env {
	t.Helper()

	ctx := context.Background()
	clk := clock.NewFake(start)
	logger := slog.New(slog.DiscardHandler)

	handle, err := db.OpenDataDir(ctx, t.TempDir(), clk, logger)
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	api := &telegramtest.FakeAPI{}

	svc := telegram.NewService(telegram.Options{
		API:        api,
		DB:         handle.DB,
		Clock:      clk,
		Logger:     logger,
		Configured: true,
	})

	e := &env{
		t:        t,
		db:       handle.DB,
		q:        store.New(handle.DB),
		clock:    clk,
		api:      api,
		svc:      svc,
		location: mustLocation(t, "Europe/Moscow"),
	}

	// The service records the 1.1 s spacing and the engine records its retry
	// waits; both advance the fake clock instead of sleeping (A-15).
	svc.SetSleep(func(_ context.Context, d time.Duration) error {
		e.serviceSleeps = append(e.serviceSleeps, d)
		clk.Advance(d)

		return nil
	})

	e.engine = New(Options{
		DB:        handle.DB,
		Clock:     clk,
		Telegram:  svc,
		Logger:    logger,
		StartedAt: start,
		Sleep: func(_ context.Context, d time.Duration) error {
			e.engineSleeps = append(e.engineSleeps, d)
			clk.Advance(d)

			return nil
		},
	})

	e.settingsRow("Europe/Moscow", testPublicURL, localDate(e.location, start))

	return e
}

// mustLocation loads an IANA zone or fails the test.
func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()

	location, err := tz.LoadOwnerLocation(name)
	if err != nil {
		t.Fatalf("LoadOwnerLocation(%q): %v", name, err)
	}

	return location
}

// localDate is the local date of an instant.
func localDate(location *time.Location, moment time.Time) string {
	return tz.LocalToday(location, moment)
}

// exec runs one statement of the fixture.
func (e *env) exec(query string, args ...any) {
	e.t.Helper()

	if _, err := e.db.ExecContext(context.Background(), query, args...); err != nil {
		e.t.Fatalf("exec %q: %v", query, err)
	}
}

// settingsRow rewrites the notification settings of the test.
func (e *env) settingsRow(timeZone, publicURL, lastDigestDate string) {
	e.t.Helper()

	e.location = mustLocation(e.t, timeZone)

	e.exec(
		`UPDATE settings SET time_zone = ?, public_url = ?, last_digest_date = ?, updated_at = ? WHERE id = 1`,
		timeZone, publicURL, lastDigestDate, e.clock.Now().UnixMilli(),
	)
}

// lead sets «Напоминать до срока».
func (e *env) lead(minutes int64) {
	e.t.Helper()

	e.exec(`UPDATE settings SET reminder_lead_minutes = ?, updated_at = ? WHERE id = 1`,
		minutes, e.clock.Now().UnixMilli())
}

// link runs the linking path of 024: a pending code, then the /start that
// consumes it.
func (e *env) link() {
	e.t.Helper()

	ctx := context.Background()
	now := e.clock.Now().UnixMilli()

	if err := e.q.EnsureTelegramLink(ctx, now); err != nil {
		e.t.Fatalf("EnsureTelegramLink: %v", err)
	}

	hash := sha256.Sum256([]byte("test-code"))

	err := e.q.SetTelegramPending(ctx, store.SetTelegramPendingParams{
		PendingCodeHash:  hash[:],
		PendingExpiresAt: sql.NullInt64{Int64: now + 900000, Valid: true},
		UpdatedAt:        now,
	})
	if err != nil {
		e.t.Fatalf("SetTelegramPending: %v", err)
	}

	rows, err := e.q.LinkTelegramChat(ctx, store.LinkTelegramChatParams{
		ChatID:      sql.NullInt64{Int64: testChatID, Valid: true},
		UserID:      sql.NullInt64{Int64: testUserID, Valid: true},
		DisplayName: sql.NullString{String: "@owner", Valid: true},
		LinkedAt:    sql.NullInt64{Int64: now, Valid: true},
		UpdatedAt:   now,
		CodeHash:    hash[:],
		Now:         sql.NullInt64{Int64: now, Valid: true},
	})
	if err != nil {
		e.t.Fatalf("LinkTelegramChat: %v", err)
	}

	if rows != 1 {
		e.t.Fatalf("LinkTelegramChat: affected %d rows, want 1", rows)
	}
}

// project inserts one Project and returns its id.
func (e *env) project(name string) int64 {
	e.t.Helper()

	var position int64

	if err := e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM projects`).Scan(&position); err != nil {
		e.t.Fatalf("count projects: %v", err)
	}

	now := e.clock.Now().UnixMilli()

	result, err := e.db.ExecContext(
		context.Background(),
		`INSERT INTO projects (name, name_key, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, strings.ToLower(strings.TrimSpace(name)), position, now, now,
	)
	if err != nil {
		e.t.Fatalf("insert project %q: %v", name, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		e.t.Fatalf("project id: %v", err)
	}

	return id
}

// column inserts one Column and returns its id.
func (e *env) column(projectID int64, name string, final bool, position int64) int64 {
	e.t.Helper()

	now := e.clock.Now().UnixMilli()

	result, err := e.db.ExecContext(
		context.Background(),
		`INSERT INTO columns (project_id, name, name_key, is_final, position, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		projectID, name, strings.ToLower(strings.TrimSpace(name)), boolColumn(final), position, now, now,
	)
	if err != nil {
		e.t.Fatalf("insert column %q: %v", name, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		e.t.Fatalf("column id: %v", err)
	}

	return id
}

// task inserts one Task and returns its id. date "" means no Deadline;
// timeOfDay "" means a date-only Deadline; setAt zero leaves deadline_set_at
// NULL.
func (e *env) task(projectID, columnID int64, title, date, timeOfDay string, setAt time.Time) int64 {
	e.t.Helper()

	var (
		deadlineDate sql.NullString
		deadlineTime sql.NullString
		deadlineAt   sql.NullInt64
		setAtValue   sql.NullInt64
	)

	if date != "" {
		deadlineDate = sql.NullString{String: date, Valid: true}

		if timeOfDay != "" {
			deadlineTime = sql.NullString{String: timeOfDay, Valid: true}
		}

		moment, err := tz.DeadlineAt(date, timeOfDay, e.location)
		if err != nil {
			e.t.Fatalf("DeadlineAt(%q, %q): %v", date, timeOfDay, err)
		}

		deadlineAt = sql.NullInt64{Int64: moment.UnixMilli(), Valid: true}
	}

	if !setAt.IsZero() {
		setAtValue = sql.NullInt64{Int64: setAt.UnixMilli(), Valid: true}
	}

	var position int64

	if err := e.db.QueryRowContext(
		context.Background(), `SELECT COUNT(*) FROM tasks WHERE column_id = ?`, columnID,
	).Scan(&position); err != nil {
		e.t.Fatalf("count tasks: %v", err)
	}

	now := e.clock.Now().UnixMilli()

	result, err := e.db.ExecContext(
		context.Background(),
		`INSERT INTO tasks (project_id, column_id, position, title, deadline_date, deadline_time,
		                    deadline_at, deadline_set_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, columnID, position, title, deadlineDate, deadlineTime, deadlineAt, setAtValue, now, now,
	)
	if err != nil {
		e.t.Fatalf("insert task %q: %v", title, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		e.t.Fatalf("task id: %v", err)
	}

	return id
}

// boolColumn turns a Go bool into the schema's 0/1.
func boolColumn(value bool) int64 {
	if value {
		return 1
	}

	return 0
}

// tick runs one pass and fails the test on an error.
func (e *env) tick() {
	e.t.Helper()

	if err := e.engine.Tick(context.Background()); err != nil {
		e.t.Fatalf("Tick: %v", err)
	}
}

// sent returns the recorded SendMessage calls.
func (e *env) sent() []*bot.SendMessageParams {
	e.t.Helper()

	return e.api.SentMessages()
}

// logRow is one reminder_log row as the tests read it.
type logRow struct {
	ID        int64
	TaskID    sql.NullInt64
	Kind      string
	DedupeKey string
	FireAt    int64
	Status    string
	Attempts  int64
	MessageID sql.NullInt64
}

// logRowOf returns the row with dedupeKey, or fails the test.
func (e *env) logRowOf(key string) logRow {
	e.t.Helper()

	var row logRow

	err := e.db.QueryRowContext(
		context.Background(),
		`SELECT id, task_id, kind, dedupe_key, fire_at, status, attempts, message_id
		 FROM reminder_log WHERE dedupe_key = ?`, key,
	).Scan(&row.ID, &row.TaskID, &row.Kind, &row.DedupeKey, &row.FireAt, &row.Status, &row.Attempts, &row.MessageID)
	if err != nil {
		e.t.Fatalf("read reminder_log %s: %v", key, err)
	}

	return row
}

// logCount is how many rows reminder_log holds.
func (e *env) logCount() int64 {
	e.t.Helper()

	var count int64

	if err := e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reminder_log`).Scan(&count); err != nil {
		e.t.Fatalf("count reminder_log: %v", err)
	}

	return count
}

// keyboardTexts lists the button texts of one sent message, row by row.
func keyboardTexts(t *testing.T, params *bot.SendMessageParams) []string {
	t.Helper()

	markup, ok := params.ReplyMarkup.(*models.InlineKeyboardMarkup)
	if !ok {
		return nil
	}

	var texts []string

	for _, row := range markup.InlineKeyboard {
		for _, button := range row {
			texts = append(texts, button.Text)
		}
	}

	return texts
}

// TestBeforeAndDue proves AC-1: one before message with the buttons of P-16.3,
// one due message with «На завтра», and nothing more on later ticks.
func TestBeforeAndDue(t *testing.T) {
	e := newEnv(t, testMorning)
	e.link()

	project := e.project("Дом")
	column := e.column(project, "В работе", false, 0)
	e.column(project, "Готово", true, 1)

	task := e.task(project, column, "Починить кран на кухне", "2026-10-14", "18:00", testDeadlineSetAt)

	e.clock.Set(time.Date(2026, 10, 14, 14, 0, 10, 0, time.UTC))
	e.tick()

	sent := e.sent()
	if len(sent) != 1 {
		t.Fatalf("sends after the before moment: got %d, want 1", len(sent))
	}

	wantBefore := "⏰ Через 1 ч срок: <b>Починить кран на кухне</b>\nДом · В работе\nСрок: сегодня, 18:00"
	if sent[0].Text != wantBefore {
		t.Errorf("before text:\n got %q\nwant %q", sent[0].Text, wantBefore)
	}

	if got := keyboardTexts(t, sent[0]); strings.Join(got, "|") != "Готово|Открыть" {
		t.Errorf("before buttons: got %v, want Готово|Открыть", got)
	}

	beforeKey := beforeKeyOf(e, task, 60)
	before := e.logRowOf(beforeKey)
	if before.Status != "sent" || !before.MessageID.Valid {
		t.Errorf("before row: got status %q message id %v, want sent with an id", before.Status, before.MessageID)
	}

	e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
	e.tick()

	sent = e.sent()
	if len(sent) != 2 {
		t.Fatalf("sends after the due moment: got %d, want 2", len(sent))
	}

	wantDue := "⚠️ Срок наступил: <b>Починить кран на кухне</b>\nДом · В работе"
	if sent[1].Text != wantDue {
		t.Errorf("due text:\n got %q\nwant %q", sent[1].Text, wantDue)
	}

	if got := keyboardTexts(t, sent[1]); strings.Join(got, "|") != "Готово|На завтра|Открыть" {
		t.Errorf("due buttons: got %v, want Готово|На завтра|Открыть", got)
	}

	due := e.logRowOf(dueKeyOf(e, task))
	if due.Status != "sent" || !due.MessageID.Valid {
		t.Errorf("due row: got status %q message id %v, want sent with an id", due.Status, due.MessageID)
	}

	e.clock.Set(time.Date(2026, 10, 14, 16, 0, 10, 0, time.UTC))
	e.tick()

	if got := len(e.sent()); got != 2 {
		t.Errorf("sends after the last deadline moment: got %d, want 2", got)
	}
}

// beforeKeyOf is the dedupe key of a Task's before moment.
func beforeKeyOf(e *env, taskID, lead int64) string {
	e.t.Helper()

	var deadlineAt int64

	if err := e.db.QueryRowContext(context.Background(),
		`SELECT deadline_at FROM tasks WHERE id = ?`, taskID).Scan(&deadlineAt); err != nil {
		e.t.Fatalf("deadline_at of %d: %v", taskID, err)
	}

	return beforeKey(taskID, deadlineAt, lead)
}

// dueKeyOf is the dedupe key of a Task's due moment.
func dueKeyOf(e *env, taskID int64) string {
	e.t.Helper()

	var deadlineAt int64

	if err := e.db.QueryRowContext(context.Background(),
		`SELECT deadline_at FROM tasks WHERE id = ?`, taskID).Scan(&deadlineAt); err != nil {
		e.t.Fatalf("deadline_at of %d: %v", taskID, err)
	}

	return dueKey(taskID, deadlineAt)
}

// beforeKey and dueKey spell the formats of data-model.md `reminder_log`.
func beforeKey(taskID, deadlineAt, lead int64) string {
	return "before:" + strconv.FormatInt(taskID, 10) + ":" + strconv.FormatInt(deadlineAt, 10) + ":" + strconv.FormatInt(lead, 10)
}

func dueKey(taskID, deadlineAt int64) string {
	return "due:" + strconv.FormatInt(taskID, 10) + ":" + strconv.FormatInt(deadlineAt, 10)
}

// TestDeadlineChangeAndPastDeadline proves AC-2: a changed Deadline re-arms
// both Reminders with new keys, a Deadline set in the past sends nothing, and a
// moment exactly at deadline_set_at is not considered (P-16.2 says after).
func TestDeadlineChangeAndPastDeadline(t *testing.T) {
	t.Run("a changed Deadline re-arms both Reminders", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		task := e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(time.Date(2026, 10, 14, 14, 0, 10, 0, time.UTC))
		e.tick()

		firstBefore := beforeKeyOf(e, task, 60)
		if row := e.logRowOf(firstBefore); row.Status != "sent" {
			t.Fatalf("first before row: got %q, want sent", row.Status)
		}

		// 19:00 local, set at 14:30Z: one new before and one new due moment.
		newSetAt := time.Date(2026, 10, 14, 14, 30, 0, 0, time.UTC)
		moment, err := tz.DeadlineAt("2026-10-14", "19:00", e.location)
		if err != nil {
			t.Fatalf("DeadlineAt: %v", err)
		}

		e.exec(
			`UPDATE tasks SET deadline_time = ?, deadline_at = ?, deadline_set_at = ? WHERE id = ?`,
			"19:00", moment.UnixMilli(), newSetAt.UnixMilli(), task,
		)

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		secondBefore := "before:" + strconv.FormatInt(task, 10) + ":" + strconv.FormatInt(moment.UnixMilli(), 10) + ":60"
		if row := e.logRowOf(secondBefore); row.Status != "sent" {
			t.Errorf("second before row: got %q, want sent", row.Status)
		}

		e.clock.Set(time.Date(2026, 10, 14, 16, 0, 10, 0, time.UTC))
		e.tick()

		newDue := "due:" + strconv.FormatInt(task, 10) + ":" + strconv.FormatInt(moment.UnixMilli(), 10)
		if row := e.logRowOf(newDue); row.Status != "sent" {
			t.Errorf("new due row: got %q, want sent", row.Status)
		}

		if got := len(e.sent()); got != 3 {
			t.Errorf("sends: got %d, want 3", got)
		}
	})

	t.Run("a Deadline set in the past sends nothing", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		// 10:00 local was already past at the 14:30Z set moment.
		setAt := time.Date(2026, 10, 14, 14, 30, 0, 0, time.UTC)
		e.task(project, column, "Просроченная", "2026-10-14", "10:00", setAt)

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("a Deadline set exactly at its before moment skips only that moment", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		// 18:00 local is 15:00Z, so the lead-60 before moment is 14:00Z; the
		// Deadline is set at that same moment. Rule 3 of A-10 considers a
		// moment only when it is strictly after deadline_set_at: the before
		// moment never goes out, and the later due moment still does.
		setAt := time.Date(2026, 10, 14, 14, 0, 0, 0, time.UTC)
		task := e.task(project, column, "Ровно в срок", "2026-10-14", "18:00", setAt)

		e.clock.Set(time.Date(2026, 10, 14, 14, 0, 10, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends at the before moment: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows at the before moment: got %d, want 0", got)
		}

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 1 {
			t.Fatalf("sends at the due moment: got %d, want 1", got)
		}

		if row := e.logRowOf(dueKeyOf(e, task)); row.Status != "sent" {
			t.Errorf("due row: got %q, want sent", row.Status)
		}

		if got := e.logCount(); got != 1 {
			t.Errorf("reminder_log rows: got %d, want 1 (the before moment is never considered)", got)
		}
	})
}

// TestGlobalGates proves AC-4: notifications off, no Linked chat and a blocked
// Bot each send nothing and write no row.
func TestGlobalGates(t *testing.T) {
	prepare := func(t *testing.T) *env {
		t.Helper()

		e := newEnv(t, testMorning)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)
		e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(time.Date(2026, 10, 14, 14, 0, 10, 0, time.UTC))

		return e
	}

	t.Run("notifications off", func(t *testing.T) {
		e := prepare(t)
		e.link()
		e.exec(`UPDATE settings SET notifications_enabled = 0 WHERE id = 1`)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("no Linked chat", func(t *testing.T) {
		e := prepare(t)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("the Bot is blocked", func(t *testing.T) {
		e := prepare(t)
		e.link()
		e.exec(`UPDATE telegram_link SET state = 'blocked' WHERE id = 1`)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})
}

// TestQuietHours proves AC-5: the 23:00–08:00 window of P-16.2 silences a
// message at 23:30 and 07:59 but not at 08:00 or 22:59, and an empty window is
// off.
func TestQuietHours(t *testing.T) {
	t.Run("the window crosses midnight", func(t *testing.T) {
		cases := []struct {
			name string
			at   string
			want bool
		}{
			{"inside the evening", "23:30", true},
			{"the start belongs to the window", "23:00", true},
			{"inside the morning", "07:59", true},
			{"the end is outside", "08:00", false},
			{"just before the window", "22:59", false},
		}

		for _, testCase := range cases {
			if got := inQuietHours(testCase.at, "23:00", "08:00"); got != testCase.want {
				t.Errorf("%s: inQuietHours(%q, 23:00, 08:00) = %t, want %t",
					testCase.name, testCase.at, got, testCase.want)
			}
		}

		if inQuietHours("12:00", "10:00", "10:00") {
			t.Error("inQuietHours with from = to: got true, want false")
		}
	})

	// A due moment at each local time is the one message of its pass; the
	// `disable_notification` flag of that call is the proof.
	cases := []struct {
		name  string
		local time.Time
		want  bool
	}{
		{"23:30", time.Date(2026, 10, 14, 23, 30, 10, 0, time.UTC), true},
		{"07:59", time.Date(2026, 10, 15, 7, 59, 10, 0, time.UTC), true},
		{"08:00", time.Date(2026, 10, 15, 8, 0, 10, 0, time.UTC), false},
		{"22:59", time.Date(2026, 10, 14, 22, 59, 10, 0, time.UTC), false},
	}

	for _, testCase := range cases {
		t.Run("DisableNotification at "+testCase.name, func(t *testing.T) {
			// The Local 23:30 of 14 Oct is 20:30Z; the local times are built in
			// Moscow (UTC+3), so every test moves the wall clock by -3 h.
			instant := testCase.local.Add(-3 * time.Hour)

			e := newEnv(t, instant)
			e.link()
			e.lead(0)

			project := e.project("Дом")
			column := e.column(project, "В работе", false, 0)
			e.column(project, "Готово", true, 1)

			date := testCase.local.Format(tz.LocalDateLayout)
			timeOfDay := testCase.local.Format("15:04")
			e.task(project, column, "Починить кран", date, timeOfDay, testDeadlineSetAt)

			e.tick()

			sent := e.sent()
			if len(sent) != 1 {
				t.Fatalf("sends: got %d, want 1", len(sent))
			}

			if sent[0].DisableNotification != testCase.want {
				t.Errorf("DisableNotification at %s: got %t, want %t",
					testCase.name, sent[0].DisableNotification, testCase.want)
			}
		})
	}
}

// keyboardRows lists the button texts of one sent message, a row as `a|b` and
// the rows joined by ` / `; "" is a message without a keyboard.
func keyboardRows(t *testing.T, params *bot.SendMessageParams) string {
	t.Helper()

	markup, ok := params.ReplyMarkup.(*models.InlineKeyboardMarkup)
	if !ok {
		return ""
	}

	rows := make([]string, 0, len(markup.InlineKeyboard))

	for _, row := range markup.InlineKeyboard {
		texts := make([]string, 0, len(row))
		for _, button := range row {
			texts = append(texts, button.Text)
		}

		rows = append(rows, strings.Join(texts, "|"))
	}

	return strings.Join(rows, " / ")
}

// TestReminderButtons is 055 AC-3, engine half: the keyboard of a before and a
// due Reminder follows «Кнопки в напоминаниях» (P-16.3 (T), P-26.3), 2 per row,
// and the buttons hidden at send time are dropped (P-16.4).
func TestReminderButtons(t *testing.T) {
	// beforeAt and dueAt are the before and due moments of the 18:00 Deadline of
	// 2026-10-14 in Europe/Moscow (lead 60).
	beforeAt := time.Date(2026, 10, 14, 14, 0, 10, 0, time.UTC)
	dueAt := time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC)

	// one sends the one Reminder of a Task in the given Column at the moment and
	// answers its keyboard.
	one := func(t *testing.T, e *env, project, column int64, at time.Time) string {
		t.Helper()

		e.task(project, column, "Починить кран на кухне", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(at)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1", len(sent))
		}

		return keyboardRows(t, sent[0])
	}

	t.Run("defaults keep the 025/026 buttons", func(t *testing.T) {
		for _, at := range []time.Time{beforeAt, dueAt} {
			e := newEnv(t, testMorning)
			e.link()

			project := e.project("Дом")
			column := e.column(project, "В работе", false, 0)
			e.column(project, "Готово", true, 1)

			want := "Готово|Открыть"
			if at.Equal(dueAt) {
				want = "Готово|На завтра / Открыть"
			}

			if got := one(t, e, project, column, at); got != want {
				t.Errorf("at %s: got %q, want %q", at.Format(time.RFC3339), got, want)
			}
		}
	})

	t.Run("the last Column hides next_column", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.exec(`UPDATE settings SET reminder_buttons_due = 'next_column,plus_hour,mute' WHERE id = 1`)

		project := e.project("Дом")
		e.column(project, "Сделать", false, 0)
		last := e.column(project, "В работе", false, 1)

		if got := one(t, e, project, last, dueAt); got != "Через 1 ч|Не напоминать" {
			t.Errorf("keyboard: got %q, want «Через 1 ч|Не напоминать»", got)
		}
	})

	t.Run("a Column on the right shows next_column", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.exec(`UPDATE settings SET reminder_buttons_due = 'next_column,plus_hour,mute' WHERE id = 1`)

		project := e.project("Дом")
		first := e.column(project, "Сделать", false, 0)
		e.column(project, "В работе", false, 1)

		if got := one(t, e, project, first, dueAt); got != "В следующую колонку|Через 1 ч / Не напоминать" {
			t.Errorf("keyboard: got %q, want «В следующую колонку|Через 1 ч / Не напоминать»", got)
		}
	})

	t.Run("no Final column and no public URL drop done and open", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.settingsRow("Europe/Moscow", "", localDate(e.location, testMorning))
		e.exec(`UPDATE settings SET reminder_buttons_before = 'done,open,week,bogus,mute' WHERE id = 1`)

		project := e.project("Дом")
		column := e.column(project, "Сделать", false, 0)

		if got := one(t, e, project, column, beforeAt); got != "Через неделю|Не напоминать" {
			t.Errorf("keyboard: got %q, want «Через неделю|Не напоминать»", got)
		}
	})

	t.Run("an empty list sends no keyboard", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.exec(`UPDATE settings SET reminder_buttons_due = '' WHERE id = 1`)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		e.task(project, column, "Починить кран на кухне", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(dueAt)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1", len(sent))
		}

		if sent[0].ReplyMarkup != nil {
			t.Errorf("replyMarkup: got %#v, want nil", sent[0].ReplyMarkup)
		}
	})
}

// TestQuietNow proves the Quiet hours answer of the Bot replies (056 AC-2,
// P-16.2): with 23:00–08:00 on, 23:30 local is quiet and 12:00 is not; with
// Quiet hours off nothing is; «Уведомления» off does not change the answer.
func TestQuietNow(t *testing.T) {
	cases := []struct {
		name    string
		at      time.Time // UTC; Moscow is UTC+3
		enabled int64
		want    bool
	}{
		{"23:30 local", time.Date(2026, 10, 14, 20, 30, 0, 0, time.UTC), 1, true},
		{"12:00 local", time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC), 1, false},
		{"23:30 local with quiet hours off", time.Date(2026, 10, 14, 20, 30, 0, 0, time.UTC), 0, false},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			e := newEnv(t, test.at)
			e.exec(`UPDATE settings SET quiet_enabled = ?, quiet_from = '23:00', quiet_to = '08:00',
			        notifications_enabled = 0 WHERE id = 1`, test.enabled)

			got, err := e.engine.QuietNow(t.Context())
			if err != nil {
				t.Fatalf("QuietNow: %v", err)
			}

			if got != test.want {
				t.Errorf("QuietNow: got %t, want %t", got, test.want)
			}
		})
	}
}

// draftMorning is 09:00:10 in Moscow on 2026-10-14: «Время дайджеста» 09:00 has
// just passed.
var draftMorning = time.Date(2026, 10, 14, 6, 0, 10, 0, time.UTC)

// poolTasks writes the Project «Дом» with the Pool column «Сделать» and two
// Tasks in it without a Deadline, and answers their ids.
func (e *env) poolTasks() (first, second int64) {
	e.t.Helper()

	home := e.project("Дом")
	todo := e.column(home, "Сделать", false, 0)
	e.exec(`UPDATE columns SET is_pool = 1 WHERE id = ?`, todo)

	return e.task(home, todo, "Первая", "", "", time.Time{}), e.task(home, todo, "Вторая", "", "", time.Time{})
}

// draftRows counts the Plan draft rows of date.
func (e *env) draftRows(date string) int {
	e.t.Helper()

	var count int
	if err := e.db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM plan_draft_items WHERE draft_date = ?`, date).Scan(&count); err != nil {
		e.t.Fatalf("count plan_draft_items: %v", err)
	}

	return count
}

// keyboardTargets lists the callback data or URL of every button of one sent
// message, in order.
func keyboardTargets(t *testing.T, params *bot.SendMessageParams) []string {
	t.Helper()

	markup, ok := params.ReplyMarkup.(*models.InlineKeyboardMarkup)
	if !ok {
		return nil
	}

	var targets []string

	for _, row := range markup.InlineKeyboard {
		for _, button := range row {
			targets = append(targets, button.CallbackData+button.URL)
		}
	}

	return targets
}

// TestMorningDraftDigest is 058 AC-4 in the engine: rule 0 builds today's Plan
// draft also with «Уведомления» off, and the Digest of that day offers it as
// «Предлагаю на сегодня» with «Принять план» (P-25, P-16.2 (C2), A-10).
func TestMorningDraftDigest(t *testing.T) {
	t.Run("rule 0 runs with Уведомления off", func(t *testing.T) {
		e := newEnv(t, draftMorning)
		e.poolTasks()
		e.exec(`UPDATE settings SET notifications_enabled = 0 WHERE id = 1`)

		e.tick()

		if got := e.draftRows("2026-10-14"); got != 2 {
			t.Errorf("draft rows: got %d, want 2", got)
		}

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}
	})

	t.Run("the Digest offers the draft", func(t *testing.T) {
		e := newEnv(t, draftMorning)
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")
		e.poolTasks()

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want the one Digest", len(sent))
		}

		if want := "<b>Предлагаю на сегодня</b>\n• Первая\n• Вторая"; sent[0].Text != want {
			t.Errorf("text: got %q, want %q", sent[0].Text, want)
		}

		if got, want := keyboardRows(t, sent[0]), "Принять план|Открыть план / Открыть «Сроки»"; got != want {
			t.Errorf("keyboard: got %q, want %q", got, want)
		}

		got := strings.Join(keyboardTargets(t, sent[0]), " ")
		if want := "v1:acceptplan:20261014 " + testPublicURL + "/plan " + testPublicURL + "/"; got != want {
			t.Errorf("targets: got %q, want %q", got, want)
		}
	})

	t.Run("without a public URL only Принять план", func(t *testing.T) {
		e := newEnv(t, draftMorning)
		e.link()
		e.settingsRow("Europe/Moscow", "", "2026-10-13")
		e.poolTasks()

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want the one Digest", len(sent))
		}

		if got := keyboardRows(t, sent[0]); got != "Принять план" {
			t.Errorf("keyboard: got %q, want %q", got, "Принять план")
		}

		if got := strings.Join(keyboardTargets(t, sent[0]), " "); got != "v1:acceptplan:20261014" {
			t.Errorf("targets: got %q, want v1:acceptplan:20261014", got)
		}
	})

	t.Run("a draft without a placed Task replaces nothing", func(t *testing.T) {
		e := newEnv(t, draftMorning)
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")
		first, _ := e.poolTasks()
		e.exec(`UPDATE settings SET last_morning_draft_date = '2026-10-14' WHERE id = 1`)
		e.exec(`INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at) VALUES ('2026-10-14', ?, 0, 0, 1)`, first)

		work := e.project("Работа")
		column := e.column(work, "Сделать", false, 0)
		e.task(work, column, "Созвон", "2026-10-14", "", time.Time{})

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want the one Digest", len(sent))
		}

		if want := "<b>Сегодня</b>\n• Созвон · Работа"; sent[0].Text != want {
			t.Errorf("text: got %q, want %q", sent[0].Text, want)
		}

		if got := keyboardRows(t, sent[0]); got != "Открыть «Сроки»" {
			t.Errorf("keyboard: got %q, want %q", got, "Открыть «Сроки»")
		}
	})

	t.Run("a Day plan keeps План на сегодня", func(t *testing.T) {
		e := newEnv(t, draftMorning)
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")
		first, _ := e.poolTasks()
		e.exec(`UPDATE tasks SET plan_date = '2026-10-14' WHERE id = ?`, first)

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want the one Digest", len(sent))
		}

		if want := "<b>План на сегодня</b>\n• Первая"; sent[0].Text != want {
			t.Errorf("text: got %q, want %q", sent[0].Text, want)
		}

		if got := e.draftRows("2026-10-14"); got != 0 {
			t.Errorf("draft rows: got %d, want 0", got)
		}
	})
}

// cancellationColumn inserts one Final column of the kind cancellation (P-6
// phase E, data-model 00015) and returns its id.
func (e *env) cancellationColumn(projectID int64, name string, position int64) int64 {
	e.t.Helper()

	id := e.column(projectID, name, true, position)

	e.exec(`UPDATE columns SET final_kind = 'cancellation' WHERE id = ?`, id)

	return id
}

// TestReminderFinalKind is task 059 AC-2, Reminder half: the Reminder «Готово»
// is shown only when the Project has a Final column of the kind completion
// (P-16.4, P-6 phase E), and a Task in a cancellation column is Completed and
// gets no Reminder.
func TestReminderFinalKind(t *testing.T) {
	// dueAt is the due moment of the 18:00 Deadline of 2026-10-14 in
	// Europe/Moscow.
	dueAt := time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC)

	// due sends the due Reminder of one Task of the Column and answers the
	// button texts of its keyboard.
	due := func(t *testing.T, e *env, project, column int64) []string {
		t.Helper()

		e.task(project, column, "Починить кран на кухне", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(dueAt)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1", len(sent))
		}

		return keyboardTexts(t, sent[0])
	}

	t.Run("K shows «Готово»", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("K")
		todo := e.column(project, "Сделать", false, 0)
		e.cancellationColumn(project, "Отменено", 1)
		e.column(project, "Готово", true, 2)

		if got := due(t, e, project, todo); !slices.Contains(got, "Готово") {
			t.Errorf("keyboard: got %q, want «Готово» in it", got)
		}
	})

	t.Run("C hides «Готово»", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("C")
		todo := e.column(project, "Сделать", false, 0)
		e.cancellationColumn(project, "Отменено", 1)

		got := due(t, e, project, todo)

		if slices.Contains(got, "Готово") {
			t.Errorf("keyboard: got %q, want no «Готово»", got)
		}

		if !slices.Contains(got, "На завтра") {
			t.Errorf("keyboard: got %q, want the other due buttons", got)
		}
	})

	t.Run("a cancelled Task gets no Reminder", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()

		project := e.project("K")
		e.column(project, "Сделать", false, 0)
		cancelled := e.cancellationColumn(project, "Отменено", 1)

		task := e.task(project, cancelled, "Отменённая встреча", "2026-10-14", "18:00", testDeadlineSetAt)
		e.exec(`UPDATE tasks SET completed_at = ? WHERE id = ?`, testDeadlineSetAt.UnixMilli(), task)

		e.clock.Set(dueAt)
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}
	})
}
