// deadlines_test.go proves the Overdue rule of P-6 and P-7 (AC-13) and the
// recompute of every `deadline_at` when the Owner time zone changes (AC-14).
package httpapi_test

import (
	"net/http"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// deadlineTask creates one Task of a Board with a Deadline and answers it. An
// empty clock means a date-only Deadline (P-7).
func deadlineTask(t *testing.T, a *testAPI, board apigen.Board, title, date, clock string) apigen.Task {
	t.Helper()

	task := newTask(t, a, board, title)

	body := map[string]any{"version": task.Version, "deadlineDate": date}
	if clock != "" {
		body["deadlineTime"] = clock
	}

	return updatedTask(t, a, task.Id, body)
}

// archiveTaskRow marks one Task Archived the way 021 will, without going through
// the API of a later task; P-6 keeps `completed_at` set.
func archiveTaskRow(t *testing.T, a *testAPI, id int64, now int64) {
	t.Helper()

	if _, err := a.db.ExecContext(t.Context(),
		`UPDATE tasks SET archived_at = ? WHERE id = ?`, now, id); err != nil {
		t.Fatalf("archive task %d: %v", id, err)
	}
}

// wantOverdueCounts proves the Sidebar badge of every Project (P-8).
func wantOverdueCounts(t *testing.T, a *testAPI, want map[int64]int32) {
	t.Helper()

	res := a.do(http.MethodGet, "/api/v1/projects", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list projects: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	got := make(map[int64]int32)

	for _, project := range decodeJSON[[]apigen.Project](t, res) {
		got[project.Id] = project.OverdueCount
	}

	for id, count := range want {
		if got[id] != count {
			t.Errorf("project %d overdueCount: got %d, want %d", id, got[id], count)
		}
	}
}

// TestOverdueCount is AC-13.
func TestOverdueCount(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	work := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	// The fake clock stands at 2026-10-14T08:00:00Z, so the local wall clock of
	// the Owner is 11:00 in the UTC+3 of Europe/Moscow.
	deadlineTask(t, a, home, "Вчерашний срок", "2026-10-13", "")
	deadlineTask(t, a, home, "Утро", "2026-10-14", "10:00")
	deadlineTask(t, a, home, "Ровно сейчас", "2026-10-14", "11:00")

	// Due today: the moment of a date-only Deadline is the end of that day.
	deadlineTask(t, a, home, "Сегодня", "2026-10-14", "")

	// A Completed Task is never Overdue, an Archived one neither (P-6, P-13).
	completed := deadlineTask(t, a, home, "Сделанное", "2026-10-12", "")
	moveTask(t, a, completed.Id, map[string]any{"columnId": home.Columns[2].Id, "placement": "end"})

	deadlineTask(t, a, work, "Просроченная", "2026-10-13", "")

	archived := deadlineTask(t, a, work, "В архиве", "2026-10-12", "")
	moveTask(t, a, archived.Id, map[string]any{"columnId": work.Columns[2].Id, "placement": "end"})
	archiveTaskRow(t, a, archived.Id, a.clock.Now().UnixMilli())

	wantOverdueCounts(t, a, map[int64]int32{home.Project.Id: 3, work.Project.Id: 1})

	// getProject answers the same count.
	res := a.do(http.MethodGet, projectURL(home.Project.Id), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get project: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if got, want := decodeJSON[apigen.Project](t, res).OverdueCount, int32(3); got != want {
		t.Errorf("getProject overdueCount: got %d, want %d", got, want)
	}

	// So does the Project of a Board.
	if got := getBoard(t, a, home.Project.Id).Project.OverdueCount; got != 3 {
		t.Errorf("getBoard overdueCount: got %d, want 3", got)
	}

	if got := getBoard(t, a, work.Project.Id).Project.OverdueCount; got != 1 {
		t.Errorf("getBoard overdueCount: got %d, want 1", got)
	}
}

// TestTimeZoneChangeRecomputesDeadlines is AC-14.
func TestTimeZoneChangeRecomputesDeadlines(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

	timed := deadlineTask(t, a, board, "Созвон", "2026-10-20", "14:30")
	dateOnly := deadlineTask(t, a, board, "Купить краску", "2026-10-20", "")
	noDeadline := newTask(t, a, board, "Без срока")

	// Completed and Archived Tasks keep their Deadline too (P-6, P-13).
	completed := deadlineTask(t, a, board, "Сделанное", "2026-10-20", "14:30")
	moveTask(t, a, completed.Id, map[string]any{"columnId": board.Columns[2].Id, "placement": "end"})

	archived := deadlineTask(t, a, board, "В архиве", "2026-10-20", "")
	moveTask(t, a, archived.Id, map[string]any{"columnId": board.Columns[2].Id, "placement": "end"})
	archiveTaskRow(t, a, archived.Id, a.clock.Now().UnixMilli())

	moscow := map[int64]int64{
		timed.Id:     time.Date(2026, 10, 20, 11, 30, 0, 0, time.UTC).UnixMilli(),
		dateOnly.Id:  time.Date(2026, 10, 20, 21, 0, 0, 0, time.UTC).UnixMilli(),
		completed.Id: time.Date(2026, 10, 20, 11, 30, 0, 0, time.UTC).UnixMilli(),
		archived.Id:  time.Date(2026, 10, 20, 21, 0, 0, 0, time.UTC).UnixMilli(),
	}

	before := make(map[int64]storedTask, len(moscow))

	for id, want := range moscow {
		before[id] = readStoredTask(t, a, id)

		if !before[id].DeadlineAt.Valid || before[id].DeadlineAt.Int64 != want {
			t.Errorf("task %d deadline_at in Europe/Moscow: got %v, want %d", id, before[id].DeadlineAt, want)
		}
	}

	// Europe/Berlin is UTC+2 until 2026-10-25, so every moment moves by an hour.
	setTimeZone(t, a, "Europe/Berlin")

	berlin := map[int64]int64{
		timed.Id:     time.Date(2026, 10, 20, 12, 30, 0, 0, time.UTC).UnixMilli(),
		dateOnly.Id:  time.Date(2026, 10, 20, 22, 0, 0, 0, time.UTC).UnixMilli(),
		completed.Id: time.Date(2026, 10, 20, 12, 30, 0, 0, time.UTC).UnixMilli(),
		archived.Id:  time.Date(2026, 10, 20, 22, 0, 0, 0, time.UTC).UnixMilli(),
	}

	after := make(map[int64]storedTask, len(berlin))

	for id, want := range berlin {
		after[id] = readStoredTask(t, a, id)

		if !after[id].DeadlineAt.Valid || after[id].DeadlineAt.Int64 != want {
			t.Errorf("task %d deadline_at in Europe/Berlin: got %v, want %d", id, after[id].DeadlineAt, want)
		}

		// The wall clock of the Deadline and the moment it was set stay, and a
		// derived value is no change of the Task (A-7).
		if after[id].DeadlineDate != before[id].DeadlineDate || after[id].DeadlineTime != before[id].DeadlineTime {
			t.Errorf("task %d deadline: got %v %v, want the unchanged %v %v",
				id, after[id].DeadlineDate, after[id].DeadlineTime,
				before[id].DeadlineDate, before[id].DeadlineTime)
		}

		if after[id].DeadlineSetAt != before[id].DeadlineSetAt {
			t.Errorf("task %d deadline_set_at: got %v, want the unchanged %v",
				id, after[id].DeadlineSetAt, before[id].DeadlineSetAt)
		}

		if after[id].Version != before[id].Version {
			t.Errorf("task %d version: got %d, want the unchanged %d", id, after[id].Version, before[id].Version)
		}
	}

	// A Task without a Deadline keeps its NULL moment.
	if got := readStoredTask(t, a, noDeadline.Id); got.DeadlineAt.Valid {
		t.Errorf("task %d deadline_at: got %d, want NULL", noDeadline.Id, got.DeadlineAt.Int64)
	}

	// The same time zone again changes no Task.
	setTimeZone(t, a, "Europe/Berlin")

	for id := range berlin {
		same := readStoredTask(t, a, id)

		if same.DeadlineAt != after[id].DeadlineAt || same.Version != after[id].Version {
			t.Errorf("task %d after the same time zone: got %v (version %d), want the unchanged %v (version %d)",
				id, same.DeadlineAt, same.Version, after[id].DeadlineAt, after[id].Version)
		}
	}
}
