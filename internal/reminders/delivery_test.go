package reminders

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-telegram/bot"
)

// TestSkippedTasks proves AC-3: Completed, Archived and Muted Tasks and
// date-only Deadlines get no Reminder and no row, and a Task completed during
// the retry wait becomes `skipped` with one try and one send.
func TestSkippedTasks(t *testing.T) {
	// prepare builds one Project with a Final column and a timed Task at the AC
	// Deadline; the caller makes the Task Completed, Archived or Muted.
	prepare := func(t *testing.T) (*env, int64) {
		t.Helper()

		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		task := e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

		// 18:00 local (15:00Z) is due; the pass runs ten seconds later.
		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))

		return e, task
	}

	t.Run("Completed", func(t *testing.T) {
		e, task := prepare(t)
		e.exec(`UPDATE tasks SET completed_at = ? WHERE id = ?`, e.clock.Now().UnixMilli(), task)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("Archived", func(t *testing.T) {
		e, task := prepare(t)
		now := e.clock.Now().UnixMilli()
		e.exec(`UPDATE tasks SET completed_at = ?, archived_at = ? WHERE id = ?`, now, now, task)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("Muted", func(t *testing.T) {
		e, task := prepare(t)
		e.exec(`UPDATE tasks SET muted = 1 WHERE id = ?`, task)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("date-only Deadline", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.task(project, column, "Без времени", "2026-10-14", "", testDeadlineSetAt)

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("completed during the retry wait", func(t *testing.T) {
		e, task := prepare(t)

		e.api.SendErrs = []error{errors.New("connection reset by peer")}

		// The test completes the Task inside the engine's own Sleep, which is
		// the retry wait after the first failed try.
		e.engine.sleep = func(_ context.Context, d time.Duration) error {
			e.engineSleeps = append(e.engineSleeps, d)
			e.clock.Advance(d)
			e.exec(`UPDATE tasks SET completed_at = ?, version = version + 1 WHERE id = ?`,
				e.clock.Now().UnixMilli(), task)

			return nil
		}

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want exactly 1", len(sent))
		}

		row := e.logRowOf(dueKeyOf(e, task))
		if row.Status != "skipped" {
			t.Errorf("row status: got %q, want skipped", row.Status)
		}

		if row.Attempts != 1 {
			t.Errorf("row attempts: got %d, want 1", row.Attempts)
		}
	})
}

// TestDeliveryRetries proves AC-9: the 1.1 s spacing between two messages of one
// pass, the 429 wait, the five network tries and the 403 that ends the pass.
func TestDeliveryRetries(t *testing.T) {
	t.Run("two messages keep the service spacing", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)

		e.task(project, column, "Первая", "2026-10-14", "18:00", testDeadlineSetAt)
		e.task(project, column, "Вторая", "2026-10-14", "18:00", testDeadlineSetAt)

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 2 {
			t.Fatalf("sends: got %d, want 2", got)
		}

		if len(e.serviceSleeps) != 1 || e.serviceSleeps[0] != 1100*time.Millisecond {
			t.Errorf("service sleeps: got %v, want one 1100 ms wait", e.serviceSleeps)
		}

		if len(e.engineSleeps) != 0 {
			t.Errorf("engine sleeps: got %v, want none", e.engineSleeps)
		}
	})

	t.Run("429 retry_after waits and counts", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		task := e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

		e.api.SendErrs = []error{&bot.TooManyRequestsError{RetryAfter: 3}}

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		if len(e.engineSleeps) != 1 || e.engineSleeps[0] != 3*time.Second {
			t.Errorf("engine sleeps: got %v, want one 3 s wait", e.engineSleeps)
		}

		row := e.logRowOf(dueKeyOf(e, task))
		if row.Status != "sent" || row.Attempts != 2 || !row.MessageID.Valid {
			t.Errorf("row: got status %q attempts %d message id %v, want sent/2/valid",
				row.Status, row.Attempts, row.MessageID)
		}
	})

	t.Run("five network errors fail after 2, 4, 8 and 16 s", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		task := e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

		network := errors.New("dial tcp: connection refused")
		e.api.SendErrs = []error{network, network, network, network, network}

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))
		e.tick()

		want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
		if len(e.engineSleeps) != len(want) {
			t.Fatalf("engine sleeps: got %v, want %v", e.engineSleeps, want)
		}

		for index := range want {
			if e.engineSleeps[index] != want[index] {
				t.Errorf("engine sleep %d: got %s, want %s", index, e.engineSleeps[index], want[index])
			}
		}

		row := e.logRowOf(dueKeyOf(e, task))
		if row.Status != "failed" || row.Attempts != 5 || row.MessageID.Valid {
			t.Errorf("row: got status %q attempts %d message id %v, want failed/5/no id",
				row.Status, row.Attempts, row.MessageID)
		}

		if len(e.api.SentMessages()) != 5 {
			t.Errorf("SendMessage calls: got %d, want 5", len(e.api.SentMessages()))
		}
	})

	t.Run("403 ends the pass and marks the Bot blocked", func(t *testing.T) {
		e := newEnv(t, testMorning)
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		e.column(project, "Готово", true, 1)
		first := e.task(project, column, "Первая", "2026-10-14", "18:00", testDeadlineSetAt)
		e.task(project, column, "Вторая", "2026-10-14", "18:00", testDeadlineSetAt)

		e.api.SendErrs = []error{bot.ErrorForbidden}

		e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))

		err := e.engine.Tick(context.Background())
		if !errors.Is(err, errStopped) {
			t.Errorf("Tick error: got %v, want errStopped", err)
		}

		if got := len(e.api.SentMessages()); got != 1 {
			t.Errorf("SendMessage calls: got %d, want exactly 1", got)
		}

		if row := e.logRowOf(dueKeyOf(e, first)); row.Status != "failed" {
			t.Errorf("first row status: got %q, want failed", row.Status)
		}

		if got := e.logCount(); got != 1 {
			t.Errorf("reminder_log rows: got %d, want 1 (no row for the second message)", got)
		}

		if got := e.telegramState(); got != "blocked" {
			t.Errorf("telegram state: got %q, want blocked", got)
		}
	})
}

// TestStaleSendingFailed proves AC-10: a row left in `sending` by a crashed
// process becomes `failed` at start and is never sent again.
func TestStaleSendingFailed(t *testing.T) {
	e := newEnv(t, testMorning)
	e.link()
	e.lead(0)

	project := e.project("Дом")
	column := e.column(project, "В работе", false, 0)
	task := e.task(project, column, "Починить кран", "2026-10-14", "18:00", testDeadlineSetAt)

	// The row of the due moment is still `sending`: the process died after the
	// insert and before the send.
	key := dueKeyOf(e, task)
	now := e.clock.Now().UnixMilli()
	e.exec(
		`INSERT INTO reminder_log (task_id, kind, dedupe_key, fire_at, status, attempts, created_at, updated_at)
		 VALUES (?, 'due', ?, ?, 'sending', 3, ?, ?)`,
		task, key, now, now, now,
	)

	e.clock.Set(time.Date(2026, 10, 14, 15, 0, 10, 0, time.UTC))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		e.engine.Run(ctx)
	}()

	waitFor(t, func() bool { return e.logRowOf(key).Status == "failed" })

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after the context ended")
	}

	row := e.logRowOf(key)
	if row.Status != "failed" || row.Attempts != 3 {
		t.Errorf("stale row: got status %q attempts %d, want failed/3", row.Status, row.Attempts)
	}

	if got := len(e.api.SentMessages()); got != 0 {
		t.Errorf("SendMessage calls: got %d, want 0 (the row is never resent)", got)
	}
}

// telegramState reads the state column of the one telegram_link row.
func (e *env) telegramState() string {
	e.t.Helper()

	var state string

	if err := e.db.QueryRowContext(context.Background(),
		`SELECT state FROM telegram_link WHERE id = 1`).Scan(&state); err != nil {
		e.t.Fatalf("read telegram state: %v", err)
	}

	return state
}

// waitFor polls condition for at most two seconds; the wall clock of the test
// process only paces the poll, it never feeds the engine.
func waitFor(t *testing.T, condition func() bool) {
	t.Helper()

	for range 400 {
		if condition() {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("condition did not hold within 2 s")
}
