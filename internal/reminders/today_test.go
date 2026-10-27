package reminders

import (
	"os"
	"testing"
	"time"

	"microjira/internal/seed"
	"microjira/internal/telegram"
)

// todayLine is the part of one ReminderItem the `/today` reply shows.
type todayLine struct {
	Title, Project, Time string
}

// todayLines reduces the items to what `/today` renders.
func todayLines(items []telegram.ReminderItem) []todayLine {
	lines := make([]todayLine, 0, len(items))

	for _, item := range items {
		lines = append(lines, todayLine{Title: item.Title, Project: item.ProjectName, Time: item.DeadlineTime})
	}

	return lines
}

// wantTodayLines compares two line lists.
func wantTodayLines(t *testing.T, what string, got []telegram.ReminderItem, want []todayLine) {
	t.Helper()

	lines := todayLines(got)

	if len(lines) != len(want) {
		t.Fatalf("%s: got %+v, want %+v", what, lines, want)
	}

	for index := range want {
		if lines[index] != want[index] {
			t.Errorf("%s[%d]: got %+v, want %+v", what, index, lines[index], want[index])
		}
	}
}

// TestTodayLists proves 056 AC-4 in the engine (seed.md "Digest and /today",
// P-26.2): today's Day plan without its Completed Task and the Due today Tasks
// of the Digest, also while «Уведомления» is off.
func TestTodayLists(t *testing.T) {
	t.Run("seeded", func(t *testing.T) {
		// The reference now of seed.md: Wed 2026-10-14 11:00 in Moscow.
		e := newEnv(t, time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))

		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatalf("open the root: %v", err)
		}

		t.Cleanup(func() {
			if err := root.Close(); err != nil {
				t.Errorf("close the root: %v", err)
			}
		})

		if _, err := seed.Run(t.Context(), e.db, root, e.clock); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}

		for _, enabled := range []int64{1, 0} {
			e.exec(`UPDATE settings SET notifications_enabled = ? WHERE id = 1`, enabled)

			plan, dueToday, today, err := e.engine.TodayLists(t.Context())
			if err != nil {
				t.Fatalf("TodayLists: %v", err)
			}

			if today != "2026-10-14" {
				t.Errorf("today: got %q, want 2026-10-14", today)
			}

			wantTodayLines(t, "plan", plan, []todayLine{
				{Title: "Подготовить отчёт за квартал"},
				{Title: "Починить кран на кухне"},
				{Title: "Выбрать плитку для ванной"},
			})

			wantTodayLines(t, "dueToday", dueToday, []todayLine{
				{Title: "Починить кран на кухне", Project: "Дом", Time: "18:00"},
				{Title: "Созвон с подрядчиком", Project: "Работа"},
			})
		}
	})

	t.Run("an Overdue Task of today is not Due today", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))

		home := e.project("Дом")
		column := e.column(home, "Сделать", false, 0)
		e.task(home, column, "Утром", "2026-10-14", "09:00", testDeadlineSetAt)
		e.task(home, column, "Вечером", "2026-10-14", "20:00", testDeadlineSetAt)
		e.task(home, column, "Завтра", "2026-10-15", "", testDeadlineSetAt)

		plan, dueToday, _, err := e.engine.TodayLists(t.Context())
		if err != nil {
			t.Fatalf("TodayLists: %v", err)
		}

		if len(plan) != 0 {
			t.Errorf("plan: got %+v, want none", todayLines(plan))
		}

		wantTodayLines(t, "dueToday", dueToday, []todayLine{{Title: "Вечером", Project: "Дом", Time: "20:00"}})
	})

	t.Run("an empty day", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))

		plan, dueToday, _, err := e.engine.TodayLists(t.Context())
		if err != nil {
			t.Fatalf("TodayLists: %v", err)
		}

		if len(plan) != 0 || len(dueToday) != 0 {
			t.Errorf("lists: got %d and %d items, want none", len(plan), len(dueToday))
		}
	})
}
