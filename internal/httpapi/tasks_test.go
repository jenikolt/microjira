// tasks_test.go proves the Task create, read and delete of P-4, P-6, P-7 and
// P-13 over the real router (AC-2, AC-3, AC-4, AC-9): the Position at the end of
// a Column, the Completed state of a Final column, the field checks, the full
// Task of the read and the dense Positions of the delete.
package httpapi_test

import (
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

// wantTaskPlaceholders proves the three derived counts an answer of this task
// carries before 017 and 018 (AC-4).
func wantTaskPlaceholders(t *testing.T, task apigen.Task) {
	t.Helper()

	if task.SpentMinutes != 0 || task.AttachmentCount != 0 || task.TimeEntryCount != 0 {
		t.Errorf("placeholders: got %d/%d/%d, want 0/0/0",
			task.SpentMinutes, task.AttachmentCount, task.TimeEntryCount)
	}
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
