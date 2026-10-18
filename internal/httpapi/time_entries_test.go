// time_entries_test.go proves the four Time entry operations of P-9 over the
// real router (AC-1 to AC-8): the created entry, the Owner time zone that
// decides "today", the field checks, the read-only Archived Task, the 404 of an
// unknown Task or entry, the list order, the merge of updateTimeEntry, the
// delete, and the Spent time every Card and every Task answer carries.
package httpapi_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// cardOf answers the Card of one Task of a Board (P-3).
func cardOf(t *testing.T, board apigen.Board, taskID int64) apigen.Card {
	t.Helper()

	for _, card := range board.Cards {
		if card.Id == taskID {
			return card
		}
	}

	t.Fatalf("board %q holds no Card for task %d", board.Project.Name, taskID)

	return apigen.Card{}
}

// timeEntriesURL is the path of the Time entries of one Task (A-7).
func timeEntriesURL(taskID int64) string {
	return taskURL(taskID) + "/time-entries"
}

// timeEntryURL is the path of one Time entry (A-7).
func timeEntryURL(entryID int64) string {
	return "/api/v1/time-entries/" + strconv.FormatInt(entryID, 10)
}

// postTimeEntry creates one Time entry through the API and answers the entry of
// the 201.
func postTimeEntry(t *testing.T, a *testAPI, taskID int64, body map[string]any) apigen.TimeEntry {
	t.Helper()

	res := a.do(http.MethodPost, timeEntriesURL(taskID), body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create time entry on task %d: status %d, want %d (body %q)",
			taskID, res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.TimeEntry](t, res)
}

// listTimeEntries reads the Time entries of one Task and answers the whole
// answer, so a test can read the raw body as well as the entries.
func listTimeEntries(t *testing.T, a *testAPI, taskID int64) ([]apigen.TimeEntry, apiResponse) {
	t.Helper()

	res := a.do(http.MethodGet, timeEntriesURL(taskID), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list time entries of task %d: status %d, want %d (body %q)",
			taskID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[[]apigen.TimeEntry](t, res), res
}

// patchTimeEntry sends one PATCH of a Time entry and answers the raw response.
func patchTimeEntry(a *testAPI, entryID int64, body map[string]any) apiResponse {
	return a.do(http.MethodPatch, timeEntryURL(entryID), body)
}

// archiveCompletedTask makes one already Completed Task Archived the way P-13
// does: `archived_at` follows its `completed_at`, which the schema requires
// (data-model.md). attachments_test.go owns the full-flow `archiveTask`, which
// moves the Task into the Final column first.
func archiveCompletedTask(t *testing.T, a *testAPI, taskID int64) {
	t.Helper()

	if _, err := a.db.ExecContext(t.Context(),
		`UPDATE tasks SET archived_at = completed_at WHERE id = ?`, taskID); err != nil {
		t.Fatalf("archive task %d: %v", taskID, err)
	}
}

// countTaskTimeEntries answers how many time_entries rows one Task holds.
func countTaskTimeEntries(t *testing.T, a *testAPI, taskID int64) int {
	t.Helper()

	var count int

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM time_entries WHERE task_id = ?`, taskID).Scan(&count); err != nil {
		t.Fatalf("count time entries of task %d: %v", taskID, err)
	}

	return count
}

// wantProblemCode proves a Problem answer of one status and one code (A-7).
func wantProblemCode(t *testing.T, res apiResponse, status int, code apigen.ErrorCode) {
	t.Helper()

	if res.Status != status {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, status, res.Body)
	}

	if got := readProblem(t, res).Code; got != code {
		t.Errorf("code: got %q, want %q (body %q)", got, code, res.Body)
	}
}

// TestCreateTimeEntry is AC-1, AC-2 and AC-3: the created entry with its trimmed
// note and one timestamp pair, "today" as the Owner local date, and the field
// checks of the contract and of the handler.
func TestCreateTimeEntry(t *testing.T) {
	t.Run("valid_entry", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := newTask(t, a, board, "Написать ТЗ на лендинг")
		now := a.clock.Now().UnixMilli()

		entry := postTimeEntry(t, a, task.Id, map[string]any{
			"workDate": "2026-10-14",
			"minutes":  75,
			"note":     "  Структура  ",
		})

		// AC-1: the trimmed note and one timestamp pair of the fake clock.
		if got, want := entry.Note, "Структура"; got != want {
			t.Errorf("note: got %q, want %q", got, want)
		}

		if got, want := entry.CreatedAt, now; got != want {
			t.Errorf("createdAt: got %d, want %d", got, want)
		}

		if got, want := entry.UpdatedAt, now; got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}

		if got, want := entry.WorkDate, "2026-10-14"; got != want {
			t.Errorf("workDate: got %q, want %q", got, want)
		}

		if got, want := entry.Minutes, int32(75); got != want {
			t.Errorf("minutes: got %d, want %d", got, want)
		}

		if got, want := entry.TaskId, task.Id; got != want {
			t.Errorf("taskId: got %d, want %d", got, want)
		}

		// No Time entry writes the tasks row (api/openapi.yaml Task.version).
		if got, want := readTask(t, a.db, task.Id).Version, int64(1); got != want {
			t.Errorf("task version: got %d, want %d", got, want)
		}
	})

	t.Run("today_in_owner_time_zone", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := newTask(t, a, board, "Написать ТЗ на лендинг")
		setTimeZone(t, a, "Europe/Moscow")

		// 21:30 UTC on 14 October is 00:30 on 15 October in Moscow, so today is
		// the 15th for the Owner and the 16th is the future (P-7, A-9).
		a.clock.Set(time.Date(2026, 10, 14, 21, 30, 0, 0, time.UTC))

		entry := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-15", "minutes": 45})

		if got, want := entry.WorkDate, "2026-10-15"; got != want {
			t.Errorf("workDate: got %q, want %q", got, want)
		}

		res := a.do(http.MethodPost, timeEntriesURL(task.Id), map[string]any{
			"workDate": "2026-10-16",
			"minutes":  45,
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"workDate": apigen.FieldCodeInFuture})
	})

	t.Run("utc_until_time_zone_set", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := newTask(t, a, board, "Написать ТЗ на лендинг")

		// Without a stored zone the Owner time zone is UTC (A-9): the clock reads
		// 14 October, so the 15th is already the future.
		res := a.do(http.MethodPost, timeEntriesURL(task.Id), map[string]any{
			"workDate": "2026-10-15",
			"minutes":  45,
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"workDate": apigen.FieldCodeInFuture})
	})

	t.Run("field_errors", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := newTask(t, a, board, "Написать ТЗ на лендинг")
		longNote := strings.Repeat("я", 500)

		cases := []struct {
			name   string
			body   map[string]any
			fields map[string]apigen.FieldCode
		}{
			{
				// The pattern of the contract accepts this date; the calendar does
				// not (P-9).
				name:   "impossible_date",
				body:   map[string]any{"workDate": "2026-02-30", "minutes": 45},
				fields: map[string]apigen.FieldCode{"workDate": apigen.FieldCodeInvalidFormat},
			},
			{
				name:   "zero_minutes",
				body:   map[string]any{"workDate": "2026-10-14", "minutes": 0},
				fields: map[string]apigen.FieldCode{"minutes": apigen.FieldCodeOutOfRange},
			},
			{
				// `minutes` is the contract's own range, so the request validator
				// answers before the handler sees the body (A-7, D5).
				name:   "too_many_minutes",
				body:   map[string]any{"workDate": "2026-10-14", "minutes": 1441},
				fields: map[string]apigen.FieldCode{"minutes": apigen.FieldCodeOutOfRange},
			},
			{
				name:   "missing_work_date",
				body:   map[string]any{"minutes": 45},
				fields: map[string]apigen.FieldCode{"workDate": apigen.FieldCodeRequired},
			},
			{
				name:   "missing_minutes",
				body:   map[string]any{"workDate": "2026-10-14"},
				fields: map[string]apigen.FieldCode{"minutes": apigen.FieldCodeRequired},
			},
			{
				name:   "note_too_long",
				body:   map[string]any{"workDate": "2026-10-14", "minutes": 45, "note": longNote + "я"},
				fields: map[string]apigen.FieldCode{"note": apigen.FieldCodeTooLong},
			},
		}

		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				res := a.do(http.MethodPost, timeEntriesURL(task.Id), testCase.body)

				wantValidation(t, res, testCase.fields)
			})
		}

		// 500 code points of Cyrillic are exactly the limit and are accepted.
		entry := postTimeEntry(t, a, task.Id, map[string]any{
			"workDate": "2026-10-14",
			"minutes":  45,
			"note":     longNote,
		})

		if got, want := len([]rune(entry.Note)), 500; got != want {
			t.Errorf("note length: got %d, want %d", got, want)
		}

		// A rejected request writes nothing.
		if got, want := countTaskTimeEntries(t, a, task.Id), 1; got != want {
			t.Errorf("stored entries: got %d, want %d", got, want)
		}
	})
}

// TestTimeEntriesArchivedAndCompleted is AC-4: an Archived Task is read-only for
// create, update and delete while it still lists its Time entries (P-13), and a
// Completed Task accepts all four operations (P-9).
func TestTimeEntriesArchivedAndCompleted(t *testing.T) {
	t.Run("archived_task_is_read_only", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		done := board.Columns[2]

		task := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  done.Id,
			"title":     "Вызвать мастера по стиральной машине",
		})

		first := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})
		postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 60})

		archiveCompletedTask(t, a, task.Id)

		// A list works and holds both entries.
		entries, response := listTimeEntries(t, a, task.Id)

		if got, want := len(entries), 2; got != want {
			t.Fatalf("entries: got %d, want %d (body %q)", got, want, response.Body)
		}

		res := a.do(http.MethodPost, timeEntriesURL(task.Id), map[string]any{
			"workDate": "2026-10-14",
			"minutes":  15,
		})
		wantProblemCode(t, res, http.StatusConflict, apigen.ErrorCodeTaskArchived)

		res = patchTimeEntry(a, first.Id, map[string]any{"minutes": 90})
		wantProblemCode(t, res, http.StatusConflict, apigen.ErrorCodeTaskArchived)

		res = a.do(http.MethodDelete, timeEntryURL(first.Id), nil)
		wantProblemCode(t, res, http.StatusConflict, apigen.ErrorCodeTaskArchived)

		if got, want := countTaskTimeEntries(t, a, task.Id), 2; got != want {
			t.Errorf("stored entries: got %d, want %d", got, want)
		}
	})

	t.Run("completed_task_accepts_all", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

		task := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  board.Columns[2].Id,
			"title":     "Согласовать отпуск",
		})

		if task.CompletedAt == nil {
			t.Fatal("completedAt: got null, want the moment of the create in a Final column")
		}

		entry := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})

		entries, _ := listTimeEntries(t, a, task.Id)

		if got, want := len(entries), 1; got != want {
			t.Fatalf("entries: got %d, want %d", got, want)
		}

		res := patchTimeEntry(a, entry.Id, map[string]any{"note": "Правки"})

		if res.Status != http.StatusOK {
			t.Fatalf("patch: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		res = a.do(http.MethodDelete, timeEntryURL(entry.Id), nil)

		if res.Status != http.StatusNoContent {
			t.Fatalf("delete: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}
	})
}

// TestTimeEntriesNotFound is AC-5: an unknown Task on list and create, and an
// unknown entry on update and delete, are the 404 of A-7.
func TestTimeEntriesNotFound(t *testing.T) {
	a := newTestAPI(t)

	getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	res := a.do(http.MethodGet, timeEntriesURL(99), nil)
	wantProblemCode(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

	res = a.do(http.MethodPost, timeEntriesURL(99), map[string]any{
		"workDate": "2026-10-14",
		"minutes":  45,
	})
	wantProblemCode(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

	res = patchTimeEntry(a, 99, map[string]any{"minutes": 45})
	wantProblemCode(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

	res = a.do(http.MethodDelete, timeEntryURL(99), nil)
	wantProblemCode(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)
}

// TestListTimeEntries is AC-6: the list order (`workDate` desc, then `createdAt`
// desc, then `id` desc), the raw `[]` of a Task without entries, and the `[]`
// of a fresh list.
func TestListTimeEntries(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
	task := newTask(t, a, board, "Написать ТЗ на лендинг")

	// The first row is the newest date; the second and third share that date but
	// not their `createdAt`; the fourth shares both, so its id decides.
	first := postTimeEntry(t, a, task.Id, map[string]any{
		"workDate": "2026-10-14", "minutes": 15, "note": "Сегодня",
	})
	a.clock.Advance(time.Minute)
	second := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-12", "minutes": 60})
	a.clock.Advance(time.Minute)
	third := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-12", "minutes": 30})
	a.clock.Advance(time.Minute)
	fourth := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-12", "minutes": 90})

	entries, _ := listTimeEntries(t, a, task.Id)

	got := make([]int64, 0, len(entries))
	for _, entry := range entries {
		got = append(got, entry.Id)
	}

	want := []int64{first.Id, fourth.Id, third.Id, second.Id}

	if len(got) != len(want) {
		t.Fatalf("entries: got %v, want %v", got, want)
	}

	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("entries: got %v, want %v", got, want)
		}
	}

	// A Task without a Time entry answers `[]`, never `null` (A-7).
	empty := newTask(t, a, board, "Хлеб")

	_, response := listTimeEntries(t, a, empty.Id)

	if body := string(response.Body); body != "[]\n" {
		t.Errorf("body: got %q, want an empty array", body)
	}
}

// TestUpdateTimeEntry is AC-7: the merge of A-7, the cleared note, the field
// checks on the merged entry and the body without a field.
func TestUpdateTimeEntry(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
	task := newTask(t, a, board, "Написать ТЗ на лендинг")

	entry := postTimeEntry(t, a, task.Id, map[string]any{
		"workDate": "2026-10-14", "minutes": 45, "note": "Структура",
	})

	// `{}` answers the stored entry and writes nothing, so `updatedAt` stays.
	res := patchTimeEntry(a, entry.Id, map[string]any{})

	if res.Status != http.StatusOK {
		t.Fatalf("patch {}: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	unchanged := decodeJSON[apigen.TimeEntry](t, res)

	if got, want := unchanged.UpdatedAt, entry.UpdatedAt; got != want {
		t.Errorf("updatedAt of {}: got %d, want the unchanged %d", got, want)
	}

	// One minute later, so the new `updatedAt` is distinguishable from the one
	// the create wrote.
	a.clock.Advance(time.Minute)
	now := a.clock.Now().UnixMilli()

	// Only `note` is sent: the date and the minutes stay.
	res = patchTimeEntry(a, entry.Id, map[string]any{"note": "Черновик"})

	if res.Status != http.StatusOK {
		t.Fatalf("patch note: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	noted := decodeJSON[apigen.TimeEntry](t, res)

	if got, want := noted.Note, "Черновик"; got != want {
		t.Errorf("note: got %q, want %q", got, want)
	}

	if noted.WorkDate != entry.WorkDate || noted.Minutes != entry.Minutes {
		t.Errorf("date and minutes: got %q/%d, want the unchanged %q/%d",
			noted.WorkDate, noted.Minutes, entry.WorkDate, entry.Minutes)
	}

	if got, want := noted.UpdatedAt, now; got != want {
		t.Errorf("updatedAt: got %d, want the clock's %d", got, want)
	}

	if noted.CreatedAt != entry.CreatedAt {
		t.Errorf("createdAt: got %d, want the unchanged %d", noted.CreatedAt, entry.CreatedAt)
	}

	// `note: ""` clears the note.
	res = patchTimeEntry(a, entry.Id, map[string]any{"note": ""})

	if res.Status != http.StatusOK {
		t.Fatalf("patch empty note: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if cleared := decodeJSON[apigen.TimeEntry](t, res); cleared.Note != "" {
		t.Errorf("note: got %q, want an empty note", cleared.Note)
	}

	// Both fields together, and the Task keeps its version.
	res = patchTimeEntry(a, entry.Id, map[string]any{"workDate": "2026-10-12", "minutes": 90})

	if res.Status != http.StatusOK {
		t.Fatalf("patch both fields: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	merged := decodeJSON[apigen.TimeEntry](t, res)

	if got, want := merged.WorkDate, "2026-10-12"; got != want {
		t.Errorf("workDate: got %q, want %q", got, want)
	}

	if got, want := merged.Minutes, int32(90); got != want {
		t.Errorf("minutes: got %d, want %d", got, want)
	}

	// The merge rules apply to the whole entry, exactly as on create.
	res = patchTimeEntry(a, entry.Id, map[string]any{"workDate": "2026-10-15"})
	wantValidation(t, res, map[string]apigen.FieldCode{"workDate": apigen.FieldCodeInFuture})

	res = patchTimeEntry(a, entry.Id, map[string]any{"minutes": 1441})
	wantValidation(t, res, map[string]apigen.FieldCode{"minutes": apigen.FieldCodeOutOfRange})

	res = patchTimeEntry(a, entry.Id, map[string]any{"workDate": "2026-02-30"})
	wantValidation(t, res, map[string]apigen.FieldCode{"workDate": apigen.FieldCodeInvalidFormat})

	if got, want := readTask(t, a.db, task.Id).Version, int64(1); got != want {
		t.Errorf("task version: got %d, want %d", got, want)
	}
}

// TestDeleteTimeEntry is AC-7: 204 and the entry is gone from the list.
func TestDeleteTimeEntry(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
	task := newTask(t, a, board, "Написать ТЗ на лендинг")

	keep := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})
	drop := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 60})

	res := a.do(http.MethodDelete, timeEntryURL(drop.Id), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("delete: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	entries, _ := listTimeEntries(t, a, task.Id)

	if got, want := len(entries), 1; got != want {
		t.Fatalf("entries: got %d, want %d", got, want)
	}

	if got, want := entries[0].Id, keep.Id; got != want {
		t.Errorf("remaining entry: got %d, want %d", got, want)
	}
}

// TestSpentTimeOnBoardAndTask is AC-8: the Spent time and the Time entry count
// of every Card and every Task answer, the untouched Task version, and the
// cascade that takes the Time entries with a deleted Task.
func TestSpentTimeOnBoardAndTask(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{"name": "Работа"})
	board := getBoard(t, a, project.Id)
	other := newProject(t, a, map[string]any{"name": "Дом"})

	task := newTask(t, a, board, "Написать ТЗ на лендинг")
	neighbour := newTask(t, a, board, "Созвон с подрядчиком")
	foreign := newTask(t, a, getBoard(t, a, other.Id), "Разобрать балкон")
	version := readTask(t, a.db, task.Id).Version

	first := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})
	second := postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 60})

	// The two answers agree: the Board Card and the Task itself.
	board = getBoard(t, a, project.Id)

	card := cardOf(t, board, task.Id)

	if got, want := card.SpentMinutes, int32(90); got != want {
		t.Errorf("card spentMinutes: got %d, want %d", got, want)
	}

	if got, want := card.TimeEntryCount, int32(2); got != want {
		t.Errorf("card timeEntryCount: got %d, want %d", got, want)
	}

	read := getTask(t, a, task.Id)

	if got, want := read.SpentMinutes, int32(90); got != want {
		t.Errorf("task spentMinutes: got %d, want %d", got, want)
	}

	if got, want := read.TimeEntryCount, int32(2); got != want {
		t.Errorf("task timeEntryCount: got %d, want %d", got, want)
	}

	// A Task without Time entries stays at zero on both answers.
	if got := cardOf(t, board, neighbour.Id); got.SpentMinutes != 0 || got.TimeEntryCount != 0 {
		t.Errorf("neighbour card: got %d/%d, want 0/0", got.SpentMinutes, got.TimeEntryCount)
	}

	if got := getTask(t, a, neighbour.Id); got.SpentMinutes != 0 || got.TimeEntryCount != 0 {
		t.Errorf("neighbour task: got %d/%d, want 0/0", got.SpentMinutes, got.TimeEntryCount)
	}

	// Another Project never counts them.
	if got := cardOf(t, getBoard(t, a, other.Id), foreign.Id); got.SpentMinutes != 0 || got.TimeEntryCount != 0 {
		t.Errorf("foreign card: got %d/%d, want 0/0", got.SpentMinutes, got.TimeEntryCount)
	}

	// No Time entry operation touches the Task `version`.
	if got := readTask(t, a.db, task.Id).Version; got != version {
		t.Errorf("task version after create: got %d, want %d", got, version)
	}

	res := patchTimeEntry(a, first.Id, map[string]any{"minutes": 45})

	if res.Status != http.StatusOK {
		t.Fatalf("patch: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if got := readTask(t, a.db, task.Id).Version; got != version {
		t.Errorf("task version after update: got %d, want %d", got, version)
	}

	// The total follows the changed minutes.
	if got := getTask(t, a, task.Id).SpentMinutes; got != 105 {
		t.Errorf("spentMinutes after update: got %d, want 105", got)
	}

	res = a.do(http.MethodDelete, timeEntryURL(second.Id), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("delete: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if got := readTask(t, a.db, task.Id).Version; got != version {
		t.Errorf("task version after delete: got %d, want %d", got, version)
	}

	// Deleting the Task takes its Time entries with it (P-4, the cascade of
	// data-model.md).
	res = a.do(http.MethodDelete, taskURL(task.Id), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("delete task: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	var rows int

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM time_entries WHERE task_id = ?`, task.Id).Scan(&rows); err != nil {
		t.Fatalf("count time entries of the deleted task: %v", err)
	}

	if rows != 0 {
		t.Errorf("time_entries rows of the deleted Task: got %d, want 0", rows)
	}
}
