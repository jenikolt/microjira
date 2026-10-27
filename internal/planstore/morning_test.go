// morning_test.go proves the morning Plan draft of task 058 AC-4 (P-25): the
// «Время дайджеста» gate, once per local date, the past drafts, the empty Day
// plan rule and the placed rule.
package planstore_test

import (
	"database/sql"
	"testing"
	"time"

	"microjira/internal/planstore"
	"microjira/internal/tz"
)

// morning runs EnsureMorningDraft at the UTC moment at, in Moscow.
func (f *fixture) morning(t *testing.T, at time.Time) bool {
	t.Helper()

	location, err := tz.LoadOwnerLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}

	built, err := planstore.EnsureMorningDraft(t.Context(), f.db, location, at)
	if err != nil {
		t.Fatalf("EnsureMorningDraft(%s): %v", at, err)
	}

	return built
}

// marker reads settings.last_morning_draft_date ("" = NULL).
func (f *fixture) marker(t *testing.T) string {
	t.Helper()

	var date sql.NullString
	if err := f.db.QueryRowContext(t.Context(), `SELECT last_morning_draft_date FROM settings WHERE id = 1`).Scan(&date); err != nil {
		t.Fatal(err)
	}

	return date.String
}

// The moments of the morning tests: 08:59 and 09:00:10 in Moscow (UTC+3).
var (
	beforeDigest = time.Date(2026, 10, 14, 5, 59, 0, 0, time.UTC)
	atDigest     = time.Date(2026, 10, 14, 6, 0, 10, 0, time.UTC)
)

// TestEnsureMorningDraft pins the morning draft check of P-25 (AC-4).
func TestEnsureMorningDraft(t *testing.T) {
	t.Run("builds once at Время дайджеста", func(t *testing.T) {
		f := newFixture(t)
		f.exec(t, `UPDATE settings SET digest_time = '09:00' WHERE id = 1`)
		first := f.task(t, taskSpec{column: f.todo, title: "Первая", position: 0})
		second := f.task(t, taskSpec{column: f.workPool, title: "Вторая", position: 0})
		old := f.task(t, taskSpec{column: f.todo, title: "Старая", position: 1, completed: true})
		f.exec(t, `INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at) VALUES (?, ?, 0, 1, 1)`, yesterday, old)

		if f.morning(t, beforeDigest) || f.marker(t) != "" || f.rows(t, today) != 0 {
			t.Fatalf("08:59: got a build, marker %q, rows %d; want none", f.marker(t), f.rows(t, today))
		}

		if !f.morning(t, atDigest) {
			t.Fatal("09:00:10: no build, want one")
		}

		if got := f.marker(t); got != today {
			t.Errorf("marker: got %q, want %s", got, today)
		}

		f.load(t)

		draft := f.draft(t, today)
		if draft == nil || len(draft.Items) != 2 || draft.Items[0].ID != first || draft.Items[1].ID != second ||
			!draft.Items[0].Placed || !draft.Items[1].Placed {
			t.Errorf("today's draft: got %v, want [%d %d] placed", draftItems(draft), first, second)
		}

		if got := f.rows(t, yesterday); got != 0 {
			t.Errorf("rows of yesterday: got %d, want 0", got)
		}

		f.exec(t, `DELETE FROM plan_draft_items`)

		if f.morning(t, atDigest.Add(time.Hour)) || f.rows(t, today) != 0 {
			t.Errorf("second call: got a build, want none")
		}
	})

	t.Run("a Task planned for today stops the build", func(t *testing.T) {
		f := newFixture(t)
		f.exec(t, `UPDATE settings SET digest_time = '09:00' WHERE id = 1`)
		f.task(t, taskSpec{column: f.todo, title: "Пул"})
		f.task(t, taskSpec{column: f.done, title: "Выполнена сегодня", planDate: today, completed: true})

		if f.morning(t, atDigest) || f.rows(t, today) != 0 {
			t.Errorf("got a build, want none")
		}

		if got := f.marker(t); got != today {
			t.Errorf("marker: got %q, want %s", got, today)
		}
	})

	t.Run("no placed Task stores nothing and keeps today's rows", func(t *testing.T) {
		f := newFixture(t)
		f.exec(t, `UPDATE settings SET digest_time = '09:00' WHERE id = 1`)
		big := f.task(t, taskSpec{column: f.todo, title: "Большая", estimate: 300})

		if f.morning(t, atDigest) || f.rows(t, today) != 0 {
			t.Errorf("got a build, want none")
		}

		f.exec(t, `UPDATE settings SET last_morning_draft_date = NULL WHERE id = 1`)
		f.exec(t, `INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at) VALUES (?, ?, 0, 0, 1)`, today, big)

		if f.morning(t, atDigest) || f.rows(t, today) != 1 {
			t.Errorf("got a build or lost the Owner's rows (rows %d), want none and 1", f.rows(t, today))
		}
	})
}
