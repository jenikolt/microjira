// tasks_test.go proves the Task create, read and delete of P-4, P-6, P-7 and
// P-13 over the real router (AC-2, AC-3, AC-4, AC-9): the Position at the end of
// a Column, the Completed state of a Final column, the field checks, the full
// Task of the read and the dense Positions of the delete.
package httpapi_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// tasksURL is the path of the Task collection (A-7).
const tasksURL = "/api/v1/tasks"

// taskURL is the path of one Task (A-7).
func taskURL(id int64) string {
	return tasksURL + "/" + strconv.FormatInt(id, 10)
}

// createTask creates one Task through the API and answers the Task of the 201.
func createTask(t *testing.T, a *testAPI, body map[string]any) apigen.Task {
	t.Helper()

	res := a.do(http.MethodPost, tasksURL, body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create task: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// newTask creates one Task in the first Column of a Board (P-4).
func newTask(t *testing.T, a *testAPI, board apigen.Board, title string) apigen.Task {
	t.Helper()

	return createTask(t, a, map[string]any{
		"projectId": board.Project.Id,
		"columnId":  board.Columns[0].Id,
		"title":     title,
	})
}

// getTask reads one Task through the API and fails the test on anything but 200.
func getTask(t *testing.T, a *testAPI, id int64) apigen.Task {
	t.Helper()

	res := a.do(http.MethodGet, taskURL(id), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get task %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// wantTaskPlaceholders proves the three derived counts of a Task that has no
// Time entry and no Attachment are zero (AC-4): spentMinutes and timeEntryCount
// come from 018, attachmentCount from 017.
func wantTaskPlaceholders(t *testing.T, task apigen.Task) {
	t.Helper()

	if task.SpentMinutes != 0 || task.AttachmentCount != 0 || task.TimeEntryCount != 0 {
		t.Errorf("derived counts: got %d/%d/%d, want 0/0/0",
			task.SpentMinutes, task.AttachmentCount, task.TimeEntryCount)
	}
}

// patchTask sends one PATCH of a Task and answers the raw response.
func patchTask(a *testAPI, id int64, body map[string]any) apiResponse {
	return a.do(http.MethodPatch, taskURL(id), body)
}

// updatedTask sends one PATCH of a Task and answers the Task of the 200.
func updatedTask(t *testing.T, a *testAPI, id int64, body map[string]any) apigen.Task {
	t.Helper()

	res := patchTask(a, id, body)

	if res.Status != http.StatusOK {
		t.Fatalf("patch task %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// storedTask is the part of a tasks row the tests of the Deadline, the derived
// fields and the version read back: the Task schema carries neither
// `search_text` nor `deadline_set_at`.
type storedTask struct {
	Title           string
	SearchText      string
	ChecklistTotal  int64
	ChecklistDone   int64
	DeadlineDate    sql.NullString
	DeadlineTime    sql.NullString
	DeadlineAt      sql.NullInt64
	DeadlineSetAt   sql.NullInt64
	EstimateMinutes sql.NullInt64
	Muted           int64
	Version         int64
	UpdatedAt       int64
}

// readStoredTask reads those columns of one Task row.
func readStoredTask(t *testing.T, a *testAPI, id int64) storedTask {
	t.Helper()

	var row storedTask

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT title, search_text, checklist_total, checklist_done, deadline_date, deadline_time,
		        deadline_at, deadline_set_at, estimate_minutes, muted, version, updated_at
		 FROM tasks WHERE id = ?`, id).
		Scan(&row.Title, &row.SearchText, &row.ChecklistTotal, &row.ChecklistDone, &row.DeadlineDate,
			&row.DeadlineTime, &row.DeadlineAt, &row.DeadlineSetAt, &row.EstimateMinutes, &row.Muted,
			&row.Version, &row.UpdatedAt); err != nil {
		t.Fatalf("read task %d: %v", id, err)
	}

	return row
}

// setTimeZone writes the Owner time zone through updateSettings (P-7).
func setTimeZone(t *testing.T, a *testAPI, zone string) {
	t.Helper()

	res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"timeZone": zone})

	if res.Status != http.StatusOK {
		t.Fatalf("set time zone %q: status %d, want %d (body %q)", zone, res.Status, http.StatusOK, res.Body)
	}
}

// wantDeadlineAt proves the absolute moment of a Deadline in the answered Task.
func wantDeadlineAt(t *testing.T, task apigen.Task, want time.Time) {
	t.Helper()

	if task.DeadlineAt == nil {
		t.Fatalf("deadlineAt: got null, want %d", want.UnixMilli())
	}

	if got := *task.DeadlineAt; got != want.UnixMilli() {
		t.Errorf("deadlineAt: got %d (%s), want %d (%s)",
			got, time.UnixMilli(got).UTC().Format(time.RFC3339), want.UnixMilli(), want.Format(time.RFC3339))
	}
}

// TestUpdateTask is AC-5 to AC-8.
func TestUpdateTask(t *testing.T) {
	t.Run("derived_fields", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Починить кран")

		a.clock.Advance(time.Hour)
		now := a.clock.Now().UnixMilli()

		description := "Капает кран.\n\n- [x] Купить картридж\n- [x] Перекрыть воду\n- [ ] Заменить картридж"

		updated := updatedTask(t, a, task.Id, map[string]any{
			"version":     task.Version,
			"description": description,
		})

		if got, want := updated.ChecklistTotal, int32(3); got != want {
			t.Errorf("checklistTotal: got %d, want %d", got, want)
		}

		if got, want := updated.ChecklistDone, int32(2); got != want {
			t.Errorf("checklistDone: got %d, want %d", got, want)
		}

		if got, want := updated.Version, task.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		if got, want := updated.UpdatedAt, now; got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}

		if got, want := updated.Description, description; got != want {
			t.Errorf("description: got %q, want %q", got, want)
		}

		// The stored search text is the normalized Title and Description (A-13).
		wantSearch := "починить кран\nкапает кран.\n\n- [x] купить картридж\n- [x] перекрыть воду\n- [ ] заменить картридж"

		if got := readStoredTask(t, a, task.Id).SearchText; got != wantSearch {
			t.Errorf("search_text: got %q, want %q", got, wantSearch)
		}

		// Sending the stored values back changes nothing and returns the same
		// `version` (A-7).
		a.clock.Advance(time.Minute)
		before := readStoredTask(t, a, task.Id)

		same := updatedTask(t, a, task.Id, map[string]any{
			"version":     updated.Version,
			"title":       "Починить кран",
			"description": description,
		})

		if got, want := same.Version, updated.Version; got != want {
			t.Errorf("version of an unchanged Task: got %d, want %d", got, want)
		}

		after := readStoredTask(t, a, task.Id)

		if after.Version != before.Version || after.UpdatedAt != before.UpdatedAt {
			t.Errorf("stored row after an unchanged PATCH: got version %d and updated_at %d, want %d and %d",
				after.Version, after.UpdatedAt, before.Version, before.UpdatedAt)
		}
	})

	t.Run("version_rule", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Починить кран")

		// One change first: the Task now stands at version 2, so version 1 is the
		// stale one P-15 describes.
		current := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "muted": true})

		// A changed Title with a stale `version` is the 409 of P-15 and writes
		// nothing.
		res := patchTask(a, task.Id, map[string]any{"version": 1, "title": "Другое"})

		wantConflict(t, res, apigen.ErrorCodeVersionConflict)

		problem := readProblem(t, res)

		if problem.CurrentVersion == nil || *problem.CurrentVersion != current.Version {
			t.Errorf("currentVersion: got %v, want %d", problem.CurrentVersion, current.Version)
		}

		if got := readStoredTask(t, a, task.Id).Title; got != "Починить кран" {
			t.Errorf("stored title: got %q, want %q", got, "Починить кран")
		}

		// The stored Title with the same stale `version` is no change at all.
		stored := updatedTask(t, a, task.Id, map[string]any{"version": 1, "title": "Починить кран"})

		if got, want := stored.Version, current.Version; got != want {
			t.Errorf("version: got %d, want the unchanged %d", got, want)
		}

		// A field other than the Title applies regardless of the `version`.
		muted := updatedTask(t, a, task.Id, map[string]any{"version": 1, "muted": false})

		if muted.Muted {
			t.Error("muted: got true, want false")
		}

		if got, want := muted.Version, current.Version+1; got != want {
			t.Errorf("version after a muted change: got %d, want %d", got, want)
		}
	})

	t.Run("deadline", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Купить продукты")

		// A date-only Deadline is the end of that local day (P-7).
		a.clock.Advance(time.Hour)
		now := a.clock.Now().UnixMilli()

		dateOnly := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "deadlineDate": "2026-10-20"})

		if dateOnly.DeadlineDate == nil || *dateOnly.DeadlineDate != "2026-10-20" {
			t.Errorf("deadlineDate: got %v, want 2026-10-20", dateOnly.DeadlineDate)
		}

		if dateOnly.DeadlineTime != nil {
			t.Errorf("deadlineTime: got %q, want null", *dateOnly.DeadlineTime)
		}

		wantDeadlineAt(t, dateOnly, time.Date(2026, 10, 20, 21, 0, 0, 0, time.UTC))

		if got := readStoredTask(t, a, task.Id).DeadlineSetAt; !got.Valid || got.Int64 != now {
			t.Errorf("deadline_set_at: got %v, want %d", got, now)
		}

		// A local time is that moment of the Owner time zone.
		timed := updatedTask(t, a, task.Id, map[string]any{"version": dateOnly.Version, "deadlineTime": "14:30"})

		if timed.DeadlineTime == nil || *timed.DeadlineTime != "14:30" {
			t.Errorf("deadlineTime: got %v, want 14:30", timed.DeadlineTime)
		}

		wantDeadlineAt(t, timed, time.Date(2026, 10, 20, 11, 30, 0, 0, time.UTC))

		// A Deadline in the past is accepted (P-7).
		task2 := newTask(t, a, board, "Оплатить услуги")
		past := updatedTask(t, a, task2.Id, map[string]any{"version": task2.Version, "deadlineDate": "2026-10-01"})

		wantDeadlineAt(t, past, time.Date(2026, 10, 1, 21, 0, 0, 0, time.UTC))

		// `null` clears the date, the time and the moment.
		cleared := updatedTask(t, a, task.Id, map[string]any{"version": timed.Version, "deadlineDate": nil})

		if cleared.DeadlineDate != nil || cleared.DeadlineTime != nil || cleared.DeadlineAt != nil {
			t.Errorf("cleared deadline: got %v/%v/%v, want three nulls",
				cleared.DeadlineDate, cleared.DeadlineTime, cleared.DeadlineAt)
		}

		if got := readStoredTask(t, a, task.Id).DeadlineDate; got.Valid {
			t.Errorf("stored deadline_date: got %q, want NULL", got.String)
		}

		// A `muted` change leaves `deadline_set_at` and the moment alone (P-16.2).
		setAt := readStoredTask(t, a, task2.Id).DeadlineSetAt
		muted := updatedTask(t, a, task2.Id, map[string]any{"version": past.Version, "muted": true})

		if got := readStoredTask(t, a, task2.Id).DeadlineSetAt; got != setAt {
			t.Errorf("deadline_set_at after a muted change: got %v, want the unchanged %v", got, setAt)
		}

		wantDeadlineAt(t, muted, time.Date(2026, 10, 1, 21, 0, 0, 0, time.UTC))

		// A local time needs a date: without one it is the 400 of P-7.
		task3 := newTask(t, a, board, "Без даты")
		res := patchTask(a, task3.Id, map[string]any{"version": task3.Version, "deadlineTime": "10:00"})

		wantValidation(t, res, map[string]apigen.FieldCode{"deadlineTime": apigen.FieldCodeInvalidFormat})

		// `2026-02-30` matches the pattern of the contract but is no date.
		res = patchTask(a, task3.Id, map[string]any{"version": task3.Version, "deadlineDate": "2026-02-30"})

		wantValidation(t, res, map[string]apigen.FieldCode{"deadlineDate": apigen.FieldCodeInvalidFormat})

		// A date cleared in the same request is no date for the time either.
		res = patchTask(a, task.Id, map[string]any{
			"version": cleared.Version, "deadlineDate": nil, "deadlineTime": "10:00",
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"deadlineTime": apigen.FieldCodeInvalidFormat})
	})

	t.Run("estimate", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Покрасить стены")

		estimate := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "estimateMinutes": 90})

		if estimate.EstimateMinutes == nil || *estimate.EstimateMinutes != 90 {
			t.Errorf("estimateMinutes: got %v, want 90", estimate.EstimateMinutes)
		}

		cleared := updatedTask(t, a, task.Id, map[string]any{"version": estimate.Version, "estimateMinutes": nil})

		if cleared.EstimateMinutes != nil {
			t.Errorf("estimateMinutes: got %d, want null", *cleared.EstimateMinutes)
		}

		// 0 and 59941 are outside the 1 … 59940 of the contract (D5).
		for _, value := range []int{0, 59941} {
			res := patchTask(a, task.Id, map[string]any{"version": cleared.Version, "estimateMinutes": value})

			wantValidation(t, res, map[string]apigen.FieldCode{"estimateMinutes": apigen.FieldCodeOutOfRange})
		}
	})

	t.Run("archived", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Демонтаж плитки")

		done := a.clock.Now().UnixMilli()

		if _, err := a.db.ExecContext(t.Context(),
			`UPDATE tasks SET completed_at = ?, archived_at = ? WHERE id = ?`, done, done, task.Id); err != nil {
			t.Fatalf("archive task %d: %v", task.Id, err)
		}

		res := patchTask(a, task.Id, map[string]any{"version": task.Version, "title": "Другое"})

		wantConflict(t, res, apigen.ErrorCodeTaskArchived)

		if got := readStoredTask(t, a, task.Id).Title; got != "Демонтаж плитки" {
			t.Errorf("stored title: got %q, want the unchanged %q", got, "Демонтаж плитки")
		}
	})
}

// TestUpdateTaskArchivedBeforeVersion is 051 AC-2: a stale save on a Task that
// was archived meanwhile (by the Owner or by auto-archive) answers 409
// `task_archived`, never `version_conflict`, and writes nothing (P-15, phase A).
func TestUpdateTaskArchivedBeforeVersion(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	task := newTask(t, a, board, "Демонтаж плитки")

	done := a.clock.Now().UnixMilli()

	if _, err := a.db.ExecContext(t.Context(),
		`UPDATE tasks SET completed_at = ?, archived_at = ?, version = 3, updated_at = ? WHERE id = ?`,
		done, done, done, task.Id); err != nil {
		t.Fatalf("archive task %d: %v", task.Id, err)
	}

	a.clock.Advance(time.Minute)

	res := patchTask(a, task.Id, map[string]any{"version": 2, "title": "Новое"})

	wantConflict(t, res, apigen.ErrorCodeTaskArchived)

	row := readStoredTask(t, a, task.Id)

	if row.Title != "Демонтаж плитки" || row.Version != 3 || row.UpdatedAt != done {
		t.Errorf("stored row: got title %q, version %d, updated_at %d; want %q, 3, %d",
			row.Title, row.Version, row.UpdatedAt, "Демонтаж плитки", done)
	}
}

// TestUpdateTaskTags is task 052 AC-4: the Tag set of `updateTask` (P-4, P-23):
// at most 10, each once, existing Tags only; a changed set joins the one
// `version` bump of the request and the stored set changes nothing.
func TestUpdateTaskTags(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	task := newTask(t, a, board, "Покрасить забор")

	garden := newTag(t, a, "дача")
	house := newTag(t, a, "дом")
	work := newTag(t, a, "работа")

	t.Run("more than 10", func(t *testing.T) {
		ids := []int64{garden.Id, house.Id, work.Id}
		for id := int64(100); len(ids) < 11; id++ {
			ids = append(ids, id)
		}

		res := patchTask(a, task.Id, map[string]any{"version": task.Version, "tagIds": ids})
		wantValidation(t, res, map[string]apigen.FieldCode{"tagIds": apigen.FieldCodeTooLong})
	})

	t.Run("duplicate", func(t *testing.T) {
		res := patchTask(a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{house.Id, house.Id}})
		wantValidation(t, res, map[string]apigen.FieldCode{"tagIds": apigen.FieldCodeDuplicate})
	})

	t.Run("unknown tag", func(t *testing.T) {
		before := readStoredTask(t, a, task.Id)

		wantNotFound(t, patchTask(a, task.Id, map[string]any{
			"version": task.Version, "title": "Другое", "importance": "high", "tagIds": []int64{house.Id, 9999},
		}))

		after := getTask(t, a, task.Id)
		stored := readStoredTask(t, a, task.Id)

		if after.Title != "Покрасить забор" || after.Importance != nil || stored.Version != before.Version ||
			stored.UpdatedAt != before.UpdatedAt {
			t.Errorf("task: got title %q, importance %v, version %d, updated_at %d; want it unchanged",
				after.Title, after.Importance, stored.Version, stored.UpdatedAt)
		}

		wantIDList(t, "tagIds", after.TagIds)
	})

	a.clock.Advance(time.Minute)

	updated := updatedTask(t, a, task.Id, map[string]any{
		"version": task.Version, "title": "Новое", "tagIds": []int64{house.Id, garden.Id},
	})

	wantIDList(t, "tagIds", updated.TagIds, garden.Id, house.Id)

	if got, want := updated.Version, task.Version+1; got != want {
		t.Errorf("version: got %d, want %d (one bump per request)", got, want)
	}

	if got, want := updated.UpdatedAt, a.clock.Now().UnixMilli(); got != want {
		t.Errorf("updatedAt: got %d, want %d", got, want)
	}

	t.Run("same set changes nothing", func(t *testing.T) {
		a.clock.Advance(time.Minute)

		same := updatedTask(t, a, task.Id, map[string]any{"version": updated.Version, "tagIds": []int64{garden.Id, house.Id}})

		if same.Version != updated.Version || same.UpdatedAt != updated.UpdatedAt {
			t.Errorf("version/updatedAt: got %d/%d, want %d/%d", same.Version, same.UpdatedAt, updated.Version, updated.UpdatedAt)
		}
	})

	t.Run("not guarded by version", func(t *testing.T) {
		stale := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{work.Id}})

		wantIDList(t, "tagIds", stale.TagIds, work.Id)

		if got, want := stale.Version, updated.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		cleared := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{}})

		wantIDList(t, "tagIds", cleared.TagIds)

		if got := countRows(t, a, `SELECT COUNT(*) FROM task_tags WHERE task_id = ?`, task.Id); got != 0 {
			t.Errorf("task_tags: got %d rows, want 0", got)
		}
	})
}

// TestUpdateTaskImportance is task 052 AC-5 through the API: the Task value
// wins, else the highest default of its Tags, else normal (P-23).
func TestUpdateTaskImportance(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

	res := a.do(http.MethodPost, tasksURL, map[string]any{
		"projectId": board.Project.Id, "columnId": board.Columns[0].Id, "title": "Без тегов",
	})

	if res.Status != http.StatusCreated {
		t.Fatalf("create task: status %d (body %q)", res.Status, res.Body)
	}

	// The raw body proves the three members are on the wire.
	var raw map[string]json.RawMessage

	if err := json.Unmarshal(res.Body, &raw); err != nil {
		t.Fatalf("decode %q: %v", res.Body, err)
	}

	for member, want := range map[string]string{"tagIds": "[]", "importance": "null", "effectiveImportance": `"normal"`} {
		if got := string(raw[member]); got != want {
			t.Errorf("createTask %s: got %s, want %s", member, got, want)
		}
	}

	tagA := createTag(t, a, map[string]any{"name": "A", "defaultImportance": "high"})
	tagB := createTag(t, a, map[string]any{"name": "B", "defaultImportance": "low"})

	task := decodeJSON[apigen.Task](t, res)

	want := func(task apigen.Task, own *apigen.Importance, effective apigen.Importance) {
		t.Helper()

		if (own == nil) != (task.Importance == nil) || (own != nil && *own != *task.Importance) {
			t.Errorf("importance: got %v, want %v", task.Importance, own)
		}

		if task.EffectiveImportance != effective {
			t.Errorf("effectiveImportance: got %q, want %q", task.EffectiveImportance, effective)
		}
	}

	low := apigen.ImportanceLow

	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{tagA.Id, tagB.Id}})
	want(task, nil, apigen.ImportanceHigh)

	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{tagB.Id}})
	want(task, nil, apigen.ImportanceLow)

	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "tagIds": []int64{}})
	want(task, nil, apigen.ImportanceNormal)

	before := task.Version

	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "importance": "low", "tagIds": []int64{tagA.Id}})
	want(task, &low, apigen.ImportanceLow)

	if got, want := task.Version, before+1; got != want {
		t.Errorf("version: got %d, want %d (one bump for Importance and Tags)", got, want)
	}

	// The same value changes nothing.
	same := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "importance": "low"})
	if same.Version != task.Version {
		t.Errorf("version after the same importance: got %d, want %d", same.Version, task.Version)
	}

	task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "importance": nil})
	want(task, nil, apigen.ImportanceHigh)

	if got := getTask(t, a, task.Id); got.EffectiveImportance != apigen.ImportanceHigh || got.Importance != nil {
		t.Errorf("getTask: got importance %v, effective %q; want null, high", got.Importance, got.EffectiveImportance)
	}

	t.Run("invalid value", func(t *testing.T) {
		res := patchTask(a, task.Id, map[string]any{"version": task.Version, "importance": "urgent"})

		if res.Status != http.StatusBadRequest {
			t.Errorf("status: got %d, want 400 (body %q)", res.Status, res.Body)
		}
	})
}

// wantPlanDate proves the `planDate` of an answered Task or Card; "" is `null`.
func wantPlanDate(t *testing.T, what string, got *string, want string) {
	t.Helper()

	switch {
	case want == "" && got != nil:
		t.Errorf("%s planDate: got %q, want null", what, *got)
	case want != "" && got == nil:
		t.Errorf("%s planDate: got null, want %q", what, want)
	case want != "" && *got != want:
		t.Errorf("%s planDate: got %q, want %q", what, *got, want)
	}
}

// setPlanDate writes the Plan date of one Task row by SQL, past dates too.
func setPlanDate(t *testing.T, a *testAPI, id int64, date string) {
	t.Helper()

	if _, err := a.db.ExecContext(t.Context(), `UPDATE tasks SET plan_date = ? WHERE id = ?`, date, id); err != nil {
		t.Fatalf("set plan_date of task %d: %v", id, err)
	}
}

// TestUpdateTaskPlanDate is task 053 AC-2: a Plan date set by hand is a real
// date, today or later in the Owner time zone (P-24, A-9); the stored value
// passes, also when it lies in the past.
func TestUpdateTaskPlanDate(t *testing.T) {
	a := newTestAPI(t)

	setTimeZone(t, a, "Europe/Moscow")

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	task := newTask(t, a, board, "Покрасить забор")

	wantPlanDate(t, "createTask", task.PlanDate, "")

	planned := updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-14"})

	wantPlanDate(t, "updateTask", planned.PlanDate, "2026-10-14")

	if got, want := planned.Version, task.Version+1; got != want {
		t.Errorf("version: got %d, want %d", got, want)
	}

	wantPlanDate(t, "card", getBoard(t, a, board.Project.Id).Cards[0].PlanDate, "2026-10-14")

	t.Run("yesterday", func(t *testing.T) {
		wantValidation(t, patchTask(a, task.Id, map[string]any{"version": planned.Version, "planDate": "2026-10-13"}),
			map[string]apigen.FieldCode{"planDate": apigen.FieldCodeOutOfRange})
	})

	t.Run("not a real date", func(t *testing.T) {
		wantValidation(t, patchTask(a, task.Id, map[string]any{"version": planned.Version, "planDate": "2026-02-30"}),
			map[string]apigen.FieldCode{"planDate": apigen.FieldCodeInvalidFormat})
	})

	cleared := updatedTask(t, a, task.Id, map[string]any{"version": planned.Version, "planDate": nil})

	wantPlanDate(t, "cleared", cleared.PlanDate, "")

	t.Run("today of the Owner time zone", func(t *testing.T) {
		// 2026-10-14T21:30:00Z is 15 Oct 00:30 in Moscow.
		a.clock.Set(time.Date(2026, 10, 14, 21, 30, 0, 0, time.UTC))
		t.Cleanup(func() { a.clock.Set(testNow) })

		wantValidation(t, patchTask(a, task.Id, map[string]any{"version": cleared.Version, "planDate": "2026-10-14"}),
			map[string]apigen.FieldCode{"planDate": apigen.FieldCodeOutOfRange})
	})

	t.Run("a stored past date passes", func(t *testing.T) {
		setPlanDate(t, a, task.Id, "2026-10-13")

		renamed := updatedTask(t, a, task.Id, map[string]any{"version": cleared.Version, "title": "Новое"})

		wantPlanDate(t, "after the title", renamed.PlanDate, "2026-10-13")

		same := updatedTask(t, a, task.Id, map[string]any{"version": renamed.Version, "planDate": "2026-10-13"})

		wantPlanDate(t, "the same date", same.PlanDate, "2026-10-13")
	})

	t.Run("archived", func(t *testing.T) {
		archived := newTask(t, a, board, "В архиве")
		done := a.clock.Now().UnixMilli()

		if _, err := a.db.ExecContext(t.Context(),
			`UPDATE tasks SET completed_at = ?, archived_at = ? WHERE id = ?`, done, done, archived.Id); err != nil {
			t.Fatalf("archive task %d: %v", archived.Id, err)
		}

		wantConflict(t, patchTask(a, archived.Id, map[string]any{"version": archived.Version, "planDate": "2026-10-15"}),
			apigen.ErrorCodeTaskArchived)
	})
}

// TestCreateTask is AC-2 and AC-3.
func TestCreateTask(t *testing.T) {
	t.Run("end_of_column", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		column := board.Columns[0]

		first := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  column.Id,
			"title":     "  Купить продукты  ",
		})

		if got, want := first.Title, "Купить продукты"; got != want {
			t.Errorf("title: got %q, want %q", got, want)
		}

		if got, want := first.Position, int32(0); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}

		if first.CompletedAt != nil {
			t.Errorf("completedAt: got %d, want null", *first.CompletedAt)
		}

		if got, want := first.Version, int64(1); got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		if got, want := first.CreatedAt, testNow.UnixMilli(); got != want {
			t.Errorf("createdAt: got %d, want %d", got, want)
		}

		if got, want := first.UpdatedAt, testNow.UnixMilli(); got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}

		if got, want := first.ProjectName, "Дом"; got != want {
			t.Errorf("projectName: got %q, want %q", got, want)
		}

		if got, want := first.ColumnName, column.Name; got != want {
			t.Errorf("columnName: got %q, want %q", got, want)
		}

		if first.ColumnIsFinal {
			t.Error("columnIsFinal: got true, want false")
		}

		if !first.HasFinalColumn {
			t.Error("hasFinalColumn: got false, want true")
		}

		wantTaskPlaceholders(t, first)

		// A second Task goes behind the first, at the Position the Column holds.
		second := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  column.Id,
			"title":     "Хлеб",
		})

		if got, want := second.Position, int32(1); got != want {
			t.Errorf("second position: got %d, want %d", got, want)
		}

		if row := readTask(t, a.db, second.Id); row.Position != 1 || row.Version != 1 {
			t.Errorf("stored second Task: got %+v, want position 1 and version 1", row)
		}

		// An Archived Task keeps its place in the Column, so the new Task goes
		// behind it (P-13).
		done := a.clock.Now().UnixMilli()
		insertTask(t, a.db, taskFixture{
			ProjectID: board.Project.Id, ColumnID: column.Id, Position: 5, Title: "В архиве",
			CompletedAt: &done, ArchivedAt: &done,
		})

		third := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  column.Id,
			"title":     "Кофе",
		})

		if got, want := third.Position, int32(3); got != want {
			t.Errorf("third position: got %d, want %d", got, want)
		}
	})

	t.Run("final_column_is_completed", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		final := board.Columns[2]

		if !final.IsFinal {
			t.Fatalf("column %q: got a non-Final column, want the default Final one", final.Name)
		}

		task := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  final.Id,
			"title":     "Сделано",
		})

		if task.CompletedAt == nil || *task.CompletedAt != testNow.UnixMilli() {
			t.Errorf("completedAt: got %v, want %d", task.CompletedAt, testNow.UnixMilli())
		}

		if !task.ColumnIsFinal {
			t.Error("columnIsFinal: got false, want true")
		}

		if got, want := task.Position, int32(0); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}
	})

	t.Run("validation", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

		base := func(title string) map[string]any {
			return map[string]any{"projectId": board.Project.Id, "columnId": board.Columns[0].Id, "title": title}
		}

		// The contract rejects the empty Title and the line break (D5); the
		// handler trims, so `"   "` is empty too, and counts the Title too long
		// at 201 code points.
		for _, test := range map[string]struct {
			body  map[string]any
			field apigen.FieldCode
		}{
			"empty":         {base(""), apigen.FieldCodeRequired},
			"spaces":        {base("   "), apigen.FieldCodeRequired},
			"line_break":    {base("a\nb"), apigen.FieldCodeInvalidFormat},
			"too_long":      {base(strings.Repeat("ж", 201)), apigen.FieldCodeTooLong},
			"too_long_trim": {base(" " + strings.Repeat("ж", 201) + " "), apigen.FieldCodeTooLong},
		} {
			res := a.do(http.MethodPost, tasksURL, test.body)

			wantValidation(t, res, map[string]apigen.FieldCode{"title": test.field})
		}

		// 200 code points are accepted.
		accepted := createTask(t, a, base(strings.Repeat("ж", 200)))

		if got, want := len([]rune(accepted.Title)), 200; got != want {
			t.Errorf("title length: got %d, want %d", got, want)
		}
	})

	t.Run("column_rules", func(t *testing.T) {
		a := newTestAPI(t)

		first := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		second := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

		// A Column of another Project is the 400 `invalid_format` of the
		// `createTask` description (D6).
		res := a.do(http.MethodPost, tasksURL, map[string]any{
			"projectId": first.Project.Id,
			"columnId":  second.Columns[0].Id,
			"title":     "Чужая задача",
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})

		for name, body := range map[string]map[string]any{
			"unknown_project": {"projectId": 999, "columnId": first.Columns[0].Id, "title": "Задача"},
			"unknown_column":  {"projectId": first.Project.Id, "columnId": 999, "title": "Задача"},
		} {
			res := a.do(http.MethodPost, tasksURL, body)

			if res.Status != http.StatusNotFound {
				t.Errorf("%s: status %d, want %d (body %q)", name, res.Status, http.StatusNotFound, res.Body)
			}
		}
	})
}

// TestGetTask is AC-4.
func TestGetTask(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{"name": "Дом", "color": "teal"})
	board := getBoard(t, a, project.Id)
	task := newTask(t, a, board, "Починить кран")

	a.clock.Advance(time.Hour)

	read := getTask(t, a, task.Id)

	if got, want := read.Id, task.Id; got != want {
		t.Errorf("id: got %d, want %d", got, want)
	}

	if got, want := read.ProjectName, "Дом"; got != want {
		t.Errorf("projectName: got %q, want %q", got, want)
	}

	if got, want := read.ProjectColor, apigen.ProjectColorTeal; got != want {
		t.Errorf("projectColor: got %q, want %q", got, want)
	}

	if got, want := read.ColumnName, board.Columns[0].Name; got != want {
		t.Errorf("columnName: got %q, want %q", got, want)
	}

	if read.ColumnIsFinal {
		t.Error("columnIsFinal: got true, want false")
	}

	if !read.HasFinalColumn {
		t.Error("hasFinalColumn: got false, want true")
	}

	if got, want := read.Title, "Починить кран"; got != want {
		t.Errorf("title: got %q, want %q", got, want)
	}

	if got, want := read.Description, ""; got != want {
		t.Errorf("description: got %q, want %q", got, want)
	}

	if read.DeadlineDate != nil || read.DeadlineTime != nil || read.DeadlineAt != nil {
		t.Errorf("deadline: got %v/%v/%v, want three nulls", read.DeadlineDate, read.DeadlineTime, read.DeadlineAt)
	}

	if read.EstimateMinutes != nil {
		t.Errorf("estimateMinutes: got %d, want null", *read.EstimateMinutes)
	}

	if read.Muted {
		t.Error("muted: got true, want false")
	}

	// A read changes nothing: the updated_at of the create stays.
	if got, want := read.UpdatedAt, task.UpdatedAt; got != want {
		t.Errorf("updatedAt: got %d, want the unchanged %d", got, want)
	}

	wantTaskPlaceholders(t, read)

	// An Archived Task answers 200 too (P-13): the modal opens it read-only.
	done := a.clock.Now().UnixMilli()
	archivedID := insertTask(t, a.db, taskFixture{
		ProjectID: project.Id, ColumnID: board.Columns[2].Id, Position: 0, Title: "В архиве",
		CompletedAt: &done, ArchivedAt: &done,
	})

	archived := getTask(t, a, archivedID)

	if archived.ArchivedAt == nil || *archived.ArchivedAt != done {
		t.Errorf("archivedAt: got %v, want %d", archived.ArchivedAt, done)
	}

	if archived.CompletedAt == nil || *archived.CompletedAt != done {
		t.Errorf("completedAt: got %v, want %d", archived.CompletedAt, done)
	}

	res := a.do(http.MethodGet, taskURL(999), nil)

	wantNotFound(t, res)
}

// TestDeleteTask is AC-9.
func TestDeleteTask(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	column := board.Columns[0]

	first := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": column.Id, "title": "Первый"})
	second := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": column.Id, "title": "Второй"})
	third := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": column.Id, "title": "Третий"})

	a.clock.Advance(time.Minute)

	wantNoContent(t, a.do(http.MethodDelete, taskURL(first.Id), nil))

	// The two Tasks that stay keep their order with dense Positions and their
	// own `version` (P-5): a Position shift is no change of the row.
	for want, id := range []int64{second.Id, third.Id} {
		row := readTask(t, a.db, id)

		if row.Position != int64(want) {
			t.Errorf("task %d position: got %d, want %d", id, row.Position, want)
		}

		if row.Version != 1 {
			t.Errorf("task %d version: got %d, want 1", id, row.Version)
		}
	}

	// A deleted Task is gone, so a second delete is the 404 of A-7.
	wantNotFound(t, a.do(http.MethodDelete, taskURL(first.Id), nil))

	// An Archived Task can be deleted too (P-13).
	done := a.clock.Now().UnixMilli()
	archivedID := insertTask(t, a.db, taskFixture{
		ProjectID: board.Project.Id, ColumnID: column.Id, Position: 2, Title: "В архиве",
		CompletedAt: &done, ArchivedAt: &done,
	})

	wantNoContent(t, a.do(http.MethodDelete, taskURL(archivedID), nil))

	if got := readTask(t, a.db, third.Id); got.Position != 1 {
		t.Errorf("third position after the archived delete: got %d, want 1", got.Position)
	}
}

// recurrenceRule is the JSON body of one Recurrence (block P/1).
func recurrenceRule(kind string, weekdays []int, interval any) map[string]any {
	if weekdays == nil {
		weekdays = []int{}
	}

	return map[string]any{"kind": kind, "weekdays": weekdays, "intervalDays": interval}
}

// storedMonthDay reads `task_recurrences.month_day` of one Task; a missing row
// fails the test.
func storedMonthDay(t *testing.T, a *testAPI, id int64) sql.NullInt64 {
	t.Helper()

	var day sql.NullInt64

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT month_day FROM task_recurrences WHERE task_id = ?`, id).Scan(&day); err != nil {
		t.Fatalf("read month_day of task %d: %v", id, err)
	}

	return day
}

// wantMonthDay proves the stored `month_day` of one Task; 0 is NULL.
func wantMonthDay(t *testing.T, a *testAPI, id int64, want int64, what string) {
	t.Helper()

	got := storedMonthDay(t, a, id)

	if (want == 0) != !got.Valid || (want != 0 && got.Int64 != want) {
		t.Errorf("%s: month_day got %v, want %d (0 = NULL)", what, got, want)
	}
}

// TestUpdateTaskRecurrence is task 057 AC-1 and the updateTask half of AC-2
// (P-27, block P/1, data-model.md 00013).
func TestUpdateTaskRecurrence(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	task := newTask(t, a, board, "Полить цветы")

	if task.Recurrence != nil {
		t.Errorf("createTask recurrence: got %+v, want null", task.Recurrence)
	}

	t.Run("field checks", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			rule map[string]any
			want map[string]apigen.FieldCode
		}{
			{
				"weekdays without days", recurrenceRule("weekdays", nil, nil),
				map[string]apigen.FieldCode{"recurrence.weekdays": apigen.FieldCodeRequired},
			},
			{
				"daily with days", recurrenceRule("daily", []int{1}, nil),
				map[string]apigen.FieldCode{"recurrence.weekdays": apigen.FieldCodeInvalidFormat},
			},
			{
				"after completion without N", recurrenceRule("after_completion", nil, nil),
				map[string]apigen.FieldCode{"recurrence.intervalDays": apigen.FieldCodeRequired},
			},
			{
				"monthly with N", recurrenceRule("monthly", nil, 3),
				map[string]apigen.FieldCode{"recurrence.intervalDays": apigen.FieldCodeInvalidFormat},
			},
			{
				"repeated weekday", recurrenceRule("weekdays", []int{1, 1}, nil),
				map[string]apigen.FieldCode{"recurrence.weekdays": apigen.FieldCodeDuplicate},
			},
			{
				"N above 365", recurrenceRule("after_completion", nil, 366),
				map[string]apigen.FieldCode{"recurrence.intervalDays": apigen.FieldCodeOutOfRange},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				wantValidation(t, patchTask(a, task.Id, map[string]any{"version": task.Version, "recurrence": tc.rule}), tc.want)
			})
		}

		if got := readStoredTask(t, a, task.Id).Version; got != task.Version {
			t.Errorf("version after the refused requests: got %d, want %d", got, task.Version)
		}
	})

	// A rule together with a Title change bumps `version` exactly once.
	updated := updatedTask(t, a, task.Id, map[string]any{
		"version": task.Version, "title": "Полить цветы утром", "recurrence": recurrenceRule("weekdays", []int{4, 1}, nil),
	})

	if got, want := updated.Version, task.Version+1; got != want {
		t.Errorf("version after title + recurrence: got %d, want %d", got, want)
	}

	read := getTask(t, a, task.Id)

	if read.Recurrence == nil || read.Recurrence.Kind != apigen.RecurrenceKindWeekdays ||
		len(read.Recurrence.Weekdays) != 2 || read.Recurrence.Weekdays[0] != 1 || read.Recurrence.Weekdays[1] != 4 ||
		read.Recurrence.IntervalDays != nil {
		t.Errorf("getTask recurrence: got %+v, want weekdays [1 4], intervalDays null", read.Recurrence)
	}

	if !cardOf(t, getBoard(t, a, board.Project.Id), task.Id).HasRecurrence {
		t.Error("getBoard hasRecurrence: got false, want true")
	}

	// The same rule changes nothing.
	same := updatedTask(t, a, task.Id, map[string]any{"version": updated.Version, "recurrence": recurrenceRule("weekdays", []int{1, 4}, nil)})
	if same.Version != updated.Version {
		t.Errorf("version after the same rule: got %d, want %d", same.Version, updated.Version)
	}

	// The raw answer carries the member on every Task (Always sent).
	res := patchTask(a, task.Id, map[string]any{"version": same.Version, "recurrence": nil})

	if res.Status != http.StatusOK {
		t.Fatalf("clear recurrence: status %d (body %q)", res.Status, res.Body)
	}

	var raw map[string]json.RawMessage

	if err := json.Unmarshal(res.Body, &raw); err != nil {
		t.Fatalf("decode %q: %v", res.Body, err)
	}

	if got := string(raw["recurrence"]); got != "null" {
		t.Errorf("recurrence after clear: got %s, want null", got)
	}

	if cleared := decodeJSON[apigen.Task](t, res); cleared.Version != same.Version+1 {
		t.Errorf("version after clear: got %d, want %d", cleared.Version, same.Version+1)
	}

	if cardOf(t, getBoard(t, a, board.Project.Id), task.Id).HasRecurrence {
		t.Error("getBoard hasRecurrence after clear: got true, want false")
	}

	// `null` without a row writes nothing.
	again := getTask(t, a, task.Id)
	if got := updatedTask(t, a, task.Id, map[string]any{"version": again.Version, "recurrence": nil}); got.Version != again.Version {
		t.Errorf("version after null over none: got %d, want %d", got.Version, again.Version)
	}

	t.Run("after completion answers its N", func(t *testing.T) {
		other := newTask(t, a, board, "Сменить фильтр")
		got := updatedTask(t, a, other.Id, map[string]any{"version": other.Version, "recurrence": recurrenceRule("after_completion", nil, 7)})

		if got.Recurrence == nil || got.Recurrence.IntervalDays == nil || *got.Recurrence.IntervalDays != 7 ||
			got.Recurrence.Weekdays == nil || len(got.Recurrence.Weekdays) != 0 {
			t.Errorf("recurrence: got %+v, want after_completion, weekdays [], intervalDays 7", got.Recurrence)
		}
	})

	t.Run("month day", func(t *testing.T) {
		monthly := recurrenceRule("monthly", nil, nil)

		// The day of the Deadline when the Recurrence is set.
		dated := deadlineTask(t, a, board, "Оплатить интернет", "2026-01-31", "")
		updatedTask(t, a, dated.Id, map[string]any{"version": dated.Version, "recurrence": monthly})
		wantMonthDay(t, a, dated.Id, 31, "monthly on 2026-01-31")

		// No Deadline: NULL, then the first Deadline set gives the day, and a
		// later Deadline change keeps it.
		plain := newTask(t, a, board, "Оплатить свет")
		plain = updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "recurrence": monthly})
		wantMonthDay(t, a, plain.Id, 0, "monthly without a Deadline")

		plain = updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "deadlineDate": "2026-11-20"})
		wantMonthDay(t, a, plain.Id, 20, "first Deadline 2026-11-20")

		plain = updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "deadlineDate": "2026-12-05"})
		wantMonthDay(t, a, plain.Id, 20, "later Deadline 2026-12-05")

		// A change of kind and back takes the day of the current Deadline.
		plain = updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "recurrence": recurrenceRule("daily", nil, nil)})
		wantMonthDay(t, a, plain.Id, 0, "daily")

		updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "recurrence": monthly})
		wantMonthDay(t, a, plain.Id, 5, "monthly again on 2026-12-05")
	})
}
