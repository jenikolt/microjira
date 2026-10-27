// columns_test.go proves the Column operations of P-3 and the Completed state
// rules of P-6 over the real router: the create at the end of the Board, the
// delete with its guards and the Task move with the recomputed states.
package httpapi_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// columnURL is the path of one Column (A-7).
func columnURL(id int64) string {
	return "/api/v1/columns/" + strconv.FormatInt(id, 10)
}

// projectColumnsURL is the path that adds a Column to a Project (A-7).
func projectColumnsURL(projectID int64) string {
	return projectURL(projectID) + "/columns"
}

// deleteColumnURL is the path of the delete of one Column, with its target when
// the test sends one (A-7).
func deleteColumnURL(id int64, target *int64) string {
	if target == nil {
		return columnURL(id)
	}

	return columnURL(id) + "?targetColumnId=" + strconv.FormatInt(*target, 10)
}

// createColumn adds one Column through the API and answers it.
func createColumn(t *testing.T, a *testAPI, projectID int64, body map[string]any) apigen.Column {
	t.Helper()

	res := a.do(http.MethodPost, projectColumnsURL(projectID), body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create column: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.Column](t, res)
}

// wantNoContent proves a 204 answer with an empty body.
func wantNoContent(t *testing.T, res apiResponse) {
	t.Helper()

	if res.Status != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if len(res.Body) != 0 {
		t.Errorf("body: got %q, want empty", res.Body)
	}
}

// wantConflict proves the 409 with the code the contract names (A-7).
func wantConflict(t *testing.T, res apiResponse, code apigen.ErrorCode) {
	t.Helper()

	if res.Status != http.StatusConflict {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
	}

	if got := readProblem(t, res).Code; got != code {
		t.Fatalf("code: got %q, want %q (body %q)", got, code, res.Body)
	}
}

// wantNotFound proves the 404 `not_found` of A-7.
func wantNotFound(t *testing.T, res apiResponse) {
	t.Helper()

	if res.Status != http.StatusNotFound {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
	}

	if got, want := readProblem(t, res).Code, apigen.ErrorCodeNotFound; got != want {
		t.Errorf("code: got %q, want %q", got, want)
	}
}

// wantInvalidTarget proves the 400 `targetColumnId = invalid_format` of the
// `deleteColumn` description.
func wantInvalidTarget(t *testing.T, res apiResponse) {
	t.Helper()

	wantValidation(t, res, map[string]apigen.FieldCode{"targetColumnId": apigen.FieldCodeInvalidFormat})
}

// updateColumn sends a PATCH of one Column and answers the Column of the 200.
func updateColumn(t *testing.T, a *testAPI, id int64, body map[string]any) apigen.Column {
	t.Helper()

	res := a.do(http.MethodPatch, columnURL(id), body)

	if res.Status != http.StatusOK {
		t.Fatalf("update column %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Column](t, res)
}

// moveColumn sends one move of a Column and answers the response.
func moveColumn(a *testAPI, id int64, body map[string]any) apiResponse {
	return a.do(http.MethodPost, columnURL(id)+"/move", body)
}

// columnUpdatedAt reads the `updated_at` of one Column row: the schema of a
// Column does not carry it, and P-5 says a move changes no timestamp.
func columnUpdatedAt(t *testing.T, a *testAPI, id int64) int64 {
	t.Helper()

	var updatedAt int64

	if err := a.db.QueryRowContext(t.Context(), `SELECT updated_at FROM columns WHERE id = ?`, id).Scan(&updatedAt); err != nil {
		t.Fatalf("read updated_at of column %d: %v", id, err)
	}

	return updatedAt
}

// columnNames answers the names of a Column list, in order.
func columnNames(columns []apigen.Column) []string {
	names := make([]string, 0, len(columns))

	for _, column := range columns {
		names = append(names, column.Name)
	}

	return names
}

// TestUpdateColumnRename is AC-4.
func TestUpdateColumnRename(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{"name": "Дом"})
	board := getBoard(t, a, project.Id)

	first, second := board.Columns[0], board.Columns[1]

	a.clock.Advance(time.Second)
	now := a.clock.Now().UnixMilli()

	renamed := updateColumn(t, a, first.Id, map[string]any{"name": "  Бэклог  "})

	if got, want := renamed.Name, "Бэклог"; got != want {
		t.Errorf("name: got %q, want %q", got, want)
	}

	if got, want := renamed.Id, first.Id; got != want {
		t.Errorf("id: got %d, want %d", got, want)
	}

	if renamed.IsFinal != first.IsFinal || renamed.Position != first.Position {
		t.Errorf("the rename changed another field: got %+v, want %+v", renamed, first)
	}

	if got, want := columnUpdatedAt(t, a, first.Id), now; got != want {
		t.Errorf("updated_at: got %d, want %d", got, want)
	}

	// A case-only change of its own name is allowed.
	if got := updateColumn(t, a, first.Id, map[string]any{"name": "БЭКЛОГ"}).Name; got != "БЭКЛОГ" {
		t.Errorf("case-only rename: got %q, want %q", got, "БЭКЛОГ")
	}

	// The name of another Column of the same Project is taken.
	wantConflict(t, a.do(http.MethodPatch, columnURL(first.Id), map[string]any{"name": second.Name}),
		apigen.ErrorCodeNameTaken)

	// A body without a field writes nothing.
	before := columnUpdatedAt(t, a, first.Id)
	a.clock.Advance(time.Second)

	stored := updateColumn(t, a, first.Id, map[string]any{})

	if got, want := stored.Name, "БЭКЛОГ"; got != want {
		t.Errorf("name after `{}`: got %q, want %q", got, want)
	}

	if got := columnUpdatedAt(t, a, first.Id); got != before {
		t.Errorf("updated_at after `{}`: got %d, want %d", got, before)
	}

	// The rejected rename wrote nothing either.
	if got, want := columnNames(getBoard(t, a, project.Id).Columns), []string{"БЭКЛОГ", second.Name, "Готово"}; !slices.Equal(got, want) {
		t.Errorf("columns: got %v, want %v", got, want)
	}
}

// TestUpdateColumnFinalFlag is AC-5: P-6 applied to the Tasks of the Column.
func TestUpdateColumnFinalFlag(t *testing.T) {
	t.Run("set_final", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})
		board := getBoard(t, a, project.Id)
		column := board.Columns[0]

		if column.IsFinal {
			t.Fatalf("column %q isFinal: got true, want false", column.Name)
		}

		first := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: column.Id, Position: 0, Title: "A"})
		second := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: column.Id, Position: 1, Title: "B"})

		a.clock.Advance(time.Second)
		now := a.clock.Now().UnixMilli()

		updated := updateColumn(t, a, column.Id, map[string]any{"isFinal": true})

		if !updated.IsFinal {
			t.Error("isFinal: got false, want true")
		}

		if got, want := updated.TaskCount, int32(2); got != want {
			t.Errorf("taskCount: got %d, want %d", got, want)
		}

		for index, id := range []int64{first, second} {
			row := readTask(t, a.db, id)

			if !row.CompletedAt.Valid || row.CompletedAt.Int64 != now {
				t.Errorf("Task %d completedAt: got %v, want %d", index, row.CompletedAt, now)
			}

			if row.ArchivedAt.Valid {
				t.Errorf("Task %d archivedAt: got %v, want NULL", index, row.ArchivedAt)
			}

			if got, want := row.Version, int64(2); got != want {
				t.Errorf("Task %d version: got %d, want %d", index, got, want)
			}
		}
	})

	t.Run("clear_final", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})
		column := getBoard(t, a, project.Id).Columns[2]

		if !column.IsFinal {
			t.Fatalf("column %q isFinal: got false, want true", column.Name)
		}

		result := a.clock.Now().UnixMilli()

		completed := insertTask(t, a.db, taskFixture{
			ProjectID: project.Id, ColumnID: column.Id, Position: 0, Title: "Сделано", CompletedAt: &result,
		})
		archived := insertTask(t, a.db, taskFixture{
			ProjectID: project.Id, ColumnID: column.Id, Position: 1, Title: "В архиве",
			CompletedAt: &result, ArchivedAt: &result,
		})

		updated := updateColumn(t, a, column.Id, map[string]any{"isFinal": false})

		if updated.IsFinal {
			t.Error("isFinal: got true, want false")
		}

		if updated.TaskCount != 2 || updated.ArchivedCount != 0 {
			t.Errorf("counts: got %d/%d, want 2/0", updated.TaskCount, updated.ArchivedCount)
		}

		for index, id := range []int64{completed, archived} {
			row := readTask(t, a.db, id)

			if row.CompletedAt.Valid || row.ArchivedAt.Valid {
				t.Errorf("Task %d: got completedAt %v, archivedAt %v, want NULL and NULL",
					index, row.CompletedAt, row.ArchivedAt)
			}

			if got, want := row.Version, int64(2); got != want {
				t.Errorf("Task %d version: got %d, want %d", index, got, want)
			}
		}
	})

	t.Run("stored_value", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})
		column := getBoard(t, a, project.Id).Columns[0]

		task := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: column.Id, Position: 0, Title: "A"})

		updated := updateColumn(t, a, column.Id, map[string]any{"isFinal": false})

		if updated.IsFinal {
			t.Error("isFinal: got true, want false")
		}

		if row := readTask(t, a.db, task); row.Version != 1 || row.CompletedAt.Valid || row.ArchivedAt.Valid {
			t.Errorf("the Task changed: got version %d, completedAt %v, archivedAt %v",
				row.Version, row.CompletedAt, row.ArchivedAt)
		}
	})
}

// wantPoolFlags proves the `isPool` of every Column of a Board, by name.
func wantPoolFlags(t *testing.T, columns []apigen.Column, want map[string]bool) {
	t.Helper()

	for _, column := range columns {
		if got := column.IsPool; got != want[column.Name] {
			t.Errorf("column %q isPool: got %v, want %v", column.Name, got, want[column.Name])
		}
	}
}

// TestUpdateColumnPool is task 053 AC-1: at most one Pool column per Project,
// never a Final column (P-3, phase C1), in the API and in the database.
func TestUpdateColumnPool(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{"name": "Дом"})
	board := getBoard(t, a, project.Id)
	todo, doing, done := board.Columns[0], board.Columns[1], board.Columns[2]

	wantPoolFlags(t, board.Columns, map[string]bool{})

	if !updateColumn(t, a, todo.Id, map[string]any{"isPool": true}).IsPool {
		t.Errorf("column %q isPool: got false, want true", todo.Name)
	}

	a.clock.Advance(time.Second)
	now := a.clock.Now().UnixMilli()

	if !updateColumn(t, a, doing.Id, map[string]any{"isPool": true}).IsPool {
		t.Errorf("column %q isPool: got false, want true", doing.Name)
	}

	wantPoolFlags(t, getBoard(t, a, project.Id).Columns, map[string]bool{doing.Name: true})

	if got := columnUpdatedAt(t, a, todo.Id); got != now {
		t.Errorf("updated_at of the former Pool column: got %d, want %d", got, now)
	}

	t.Run("pool on a final column", func(t *testing.T) {
		wantValidation(t, a.do(http.MethodPatch, columnURL(done.Id), map[string]any{"isPool": true}),
			map[string]apigen.FieldCode{"isPool": apigen.FieldCodeInvalidFormat})
	})

	t.Run("final on the pool column", func(t *testing.T) {
		wantValidation(t, a.do(http.MethodPatch, columnURL(doing.Id), map[string]any{"isFinal": true}),
			map[string]apigen.FieldCode{"isFinal": apigen.FieldCodeInvalidFormat})
	})

	t.Run("both on a plain column", func(t *testing.T) {
		wantValidation(t, a.do(http.MethodPatch, columnURL(todo.Id), map[string]any{"isPool": true, "isFinal": true}),
			map[string]apigen.FieldCode{
				"isPool":  apigen.FieldCodeInvalidFormat,
				"isFinal": apigen.FieldCodeInvalidFormat,
			})
	})

	// The rejected requests wrote nothing.
	wantPoolFlags(t, getBoard(t, a, project.Id).Columns, map[string]bool{doing.Name: true})

	t.Run("a new column is not a pool column", func(t *testing.T) {
		if createColumn(t, a, project.Id, map[string]any{"name": "Позже"}).IsPool {
			t.Error("new column isPool: got true, want false")
		}
	})

	t.Run("database guards", func(t *testing.T) {
		if _, err := a.db.ExecContext(t.Context(), `UPDATE columns SET is_pool = 1 WHERE id = ?`, todo.Id); err == nil {
			t.Error("a second Pool column in one Project: got no error, want a constraint error")
		}

		if _, err := a.db.ExecContext(t.Context(), `UPDATE columns SET is_pool = 1 WHERE id = ?`, done.Id); err == nil {
			t.Error("is_pool = 1 on a Final column: got no error, want a constraint error")
		}
	})

	if updateColumn(t, a, doing.Id, map[string]any{"isPool": false}).IsPool {
		t.Errorf("column %q isPool after false: got true, want false", doing.Name)
	}

	wantPoolFlags(t, getBoard(t, a, project.Id).Columns, map[string]bool{})
}

// TestMoveColumn is AC-6: the three placements rewrite the Positions of the
// Board, its anchors are checked against the same Project and a move changes no
// timestamp.
func TestMoveColumn(t *testing.T) {
	newBoard := func(t *testing.T) (*testAPI, apigen.Board) {
		t.Helper()

		a := newTestAPI(t)
		project := newProject(t, a, map[string]any{"name": "Дом"})
		createColumn(t, a, project.Id, map[string]any{"name": "Позже"})

		return a, getBoard(t, a, project.Id)
	}

	wantOrder := func(t *testing.T, a *testAPI, projectID int64, names []string, stamps map[int64]int64) {
		t.Helper()

		board := getBoard(t, a, projectID)

		if got := columnNames(board.Columns); !slices.Equal(got, names) {
			t.Fatalf("columns: got %v, want %v", got, names)
		}

		for index, column := range board.Columns {
			if got := column.Position; got != int32(index) {
				t.Errorf("column %q position: got %d, want %d", column.Name, got, index)
			}

			if got, want := columnUpdatedAt(t, a, column.Id), stamps[column.Id]; got != want {
				t.Errorf("column %q updated_at: got %d, want %d (a move writes none)", column.Name, got, want)
			}
		}
	}

	stamps := func(t *testing.T, a *testAPI, columns []apigen.Column) map[int64]int64 {
		t.Helper()

		read := make(map[int64]int64, len(columns))

		for _, column := range columns {
			read[column.Id] = columnUpdatedAt(t, a, column.Id)
		}

		return read
	}

	t.Run("start", func(t *testing.T) {
		a, board := newBoard(t)
		before := stamps(t, a, board.Columns)

		res := moveColumn(a, board.Columns[3].Id, map[string]any{"placement": "start"})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		moved := decodeJSON[[]apigen.Column](t, res)

		if got, want := columnNames(moved), []string{"Позже", "Сделать", "В работе", "Готово"}; !slices.Equal(got, want) {
			t.Errorf("the answer: got %v, want %v", got, want)
		}

		wantOrder(t, a, board.Project.Id, []string{"Позже", "Сделать", "В работе", "Готово"}, before)
	})

	t.Run("end", func(t *testing.T) {
		a, board := newBoard(t)
		before := stamps(t, a, board.Columns)

		res := moveColumn(a, board.Columns[0].Id, map[string]any{"placement": "end"})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		wantOrder(t, a, board.Project.Id, []string{"В работе", "Готово", "Позже", "Сделать"}, before)
	})

	t.Run("after", func(t *testing.T) {
		a, board := newBoard(t)
		before := stamps(t, a, board.Columns)

		anchor := board.Columns[2].Id

		res := moveColumn(a, board.Columns[0].Id, map[string]any{"placement": "after", "afterColumnId": anchor})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		wantOrder(t, a, board.Project.Id, []string{"В работе", "Готово", "Сделать", "Позже"}, before)
	})

	t.Run("guards", func(t *testing.T) {
		a, board := newBoard(t)
		other := newProject(t, a, map[string]any{"name": "Работа"})

		otherColumn := getBoard(t, a, other.Id).Columns[0].Id
		before := stamps(t, a, board.Columns)
		moved := board.Columns[0].Id
		itself := moved

		wantValidation(t, moveColumn(a, moved, map[string]any{"placement": "after"}),
			map[string]apigen.FieldCode{"afterColumnId": apigen.FieldCodeRequired})

		wantConflict(t, moveColumn(a, moved, map[string]any{"placement": "after", "afterColumnId": itself}),
			apigen.ErrorCodeAnchorNotFound)
		wantConflict(t, moveColumn(a, moved, map[string]any{"placement": "after", "afterColumnId": otherColumn}),
			apigen.ErrorCodeAnchorNotFound)
		wantNotFound(t, moveColumn(a, 9999, map[string]any{"placement": "start"}))

		// No rejected move wrote anything.
		wantOrder(t, a, board.Project.Id, columnNames(board.Columns), before)
	})
}

// TestCreateColumn is AC-3.
func TestCreateColumn(t *testing.T) {
	t.Run("appends_at_the_end", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})

		created := createColumn(t, a, project.Id, map[string]any{"name": "  На проверке  ", "isFinal": true})

		if got, want := created.Name, "На проверке"; got != want {
			t.Errorf("name: got %q, want %q", got, want)
		}

		if !created.IsFinal {
			t.Error("isFinal: got false, want true")
		}

		if got, want := created.ProjectId, project.Id; got != want {
			t.Errorf("projectId: got %d, want %d", got, want)
		}

		if got, want := created.Position, int32(3); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}

		if created.TaskCount != 0 || created.ArchivedCount != 0 {
			t.Errorf("counts: got %d/%d, want 0/0", created.TaskCount, created.ArchivedCount)
		}

		// `isFinal` defaults to false (ColumnCreate).
		if plain := createColumn(t, a, project.Id, map[string]any{"name": "Пусто"}); plain.IsFinal {
			t.Error("isFinal of a Column created without the field: got true, want false")
		}

		board := getBoard(t, a, project.Id)

		if got, want := len(board.Columns), 5; got != want {
			t.Fatalf("columns: got %d, want %d", got, want)
		}

		if got, want := board.Columns[3].Name, "На проверке"; got != want {
			t.Errorf("column 3: got %q, want %q", got, want)
		}

		if got, want := board.Columns[4].Name, "Пусто"; got != want {
			t.Errorf("column 4: got %q, want %q", got, want)
		}
	})

	t.Run("name_taken", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})

		for _, name := range []string{"готово", "ГОТОВО", "  Готово  "} {
			wantConflict(t, a.do(http.MethodPost, projectColumnsURL(project.Id), map[string]any{"name": name}),
				apigen.ErrorCodeNameTaken)
		}

		if got, want := len(getBoard(t, a, project.Id).Columns), 3; got != want {
			t.Errorf("columns after the rejected creates: got %d, want %d", got, want)
		}
	})

	t.Run("too_many_columns", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})

		// The three default Columns and these 17 make the limit of P-3.
		for index := 4; index <= 20; index++ {
			createColumn(t, a, project.Id, map[string]any{"name": "Колонка " + strconv.Itoa(index)})
		}

		wantConflict(t, a.do(http.MethodPost, projectColumnsURL(project.Id), map[string]any{"name": "Лишняя"}),
			apigen.ErrorCodeTooManyColumns)

		if got, want := len(getBoard(t, a, project.Id).Columns), 20; got != want {
			t.Errorf("columns: got %d, want %d", got, want)
		}
	})

	t.Run("validation", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})

		wantValidation(t, a.do(http.MethodPost, projectColumnsURL(project.Id), map[string]any{"name": "   "}),
			map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})

		wantValidation(t, a.do(http.MethodPost, projectColumnsURL(project.Id), map[string]any{"name": strings.Repeat("ё", 41)}),
			map[string]apigen.FieldCode{"name": apigen.FieldCodeTooLong})

		if got, want := len(getBoard(t, a, project.Id).Columns), 3; got != want {
			t.Errorf("columns after the rejected creates: got %d, want %d", got, want)
		}
	})

	t.Run("unknown_project", func(t *testing.T) {
		a := newTestAPI(t)

		wantNotFound(t, a.do(http.MethodPost, projectColumnsURL(9999), map[string]any{"name": "На проверке"}))
	})
}

// TestDeleteColumn is AC-7 (the guards) and AC-8 (the move of the Tasks).
func TestDeleteColumn(t *testing.T) {
	t.Run("empty_column", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})
		board := getBoard(t, a, project.Id)

		wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(board.Columns[1].Id, nil), nil))

		after := getBoard(t, a, project.Id)

		if got, want := columnNames(after.Columns), []string{"Сделать", "Готово"}; !slices.Equal(got, want) {
			t.Fatalf("columns: got %v, want %v", got, want)
		}

		for index, column := range after.Columns {
			if got, want := column.Position, int32(index); got != want {
				t.Errorf("column %q position: got %d, want %d", column.Name, got, want)
			}
		}
	})

	t.Run("guards", func(t *testing.T) {
		t.Run("last_column", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			board := getBoard(t, a, project.Id)

			for _, column := range board.Columns[1:] {
				wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(column.Id, nil), nil))
			}

			wantConflict(t, a.do(http.MethodDelete, deleteColumnURL(board.Columns[0].Id, nil), nil),
				apigen.ErrorCodeLastColumn)

			if got, want := len(getBoard(t, a, project.Id).Columns), 1; got != want {
				t.Errorf("columns: got %d, want %d", got, want)
			}
		})

		t.Run("column_not_empty", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			board := getBoard(t, a, project.Id)

			// Only an Archived Task: it counts too (P-3).
			done := a.clock.Now().UnixMilli()

			insertTask(t, a.db, taskFixture{
				ProjectID: project.Id, ColumnID: board.Columns[2].Id, Position: 0, Title: "В архиве",
				CompletedAt: &done, ArchivedAt: &done,
			})

			wantConflict(t, a.do(http.MethodDelete, deleteColumnURL(board.Columns[2].Id, nil), nil),
				apigen.ErrorCodeColumnNotEmpty)
		})

		t.Run("targets", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			other := newProject(t, a, map[string]any{"name": "Работа"})

			board := getBoard(t, a, project.Id)
			otherBoard := getBoard(t, a, other.Id)

			source := board.Columns[0].Id
			itself := source
			stranger := otherBoard.Columns[0].Id
			unknown := int64(9999)

			wantInvalidTarget(t, a.do(http.MethodDelete, deleteColumnURL(source, &itself), nil))
			wantInvalidTarget(t, a.do(http.MethodDelete, deleteColumnURL(source, &stranger), nil))
			wantNotFound(t, a.do(http.MethodDelete, deleteColumnURL(source, &unknown), nil))
			wantNotFound(t, a.do(http.MethodDelete, deleteColumnURL(unknown, nil), nil))

			// No rejected delete wrote anything.
			if got, want := len(getBoard(t, a, project.Id).Columns), 3; got != want {
				t.Errorf("columns: got %d, want %d", got, want)
			}
		})
	})

	t.Run("moves_tasks_and_recomputes_completion", func(t *testing.T) {
		t.Run("non_final_to_final", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			board := getBoard(t, a, project.Id)

			source, target := board.Columns[0], board.Columns[2]

			if source.IsFinal || !target.IsFinal {
				t.Fatalf("the default Columns: got source isFinal %v, target isFinal %v", source.IsFinal, target.IsFinal)
			}

			first := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: source.Id, Position: 0, Title: "A"})
			second := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: source.Id, Position: 1, Title: "B"})
			done := a.clock.Now().UnixMilli()

			// The target holds two Tasks already: the moved ones go after them.
			insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: target.Id, Position: 0, Title: "C", CompletedAt: &done})
			kept := insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: target.Id, Position: 1, Title: "D", CompletedAt: &done})

			a.clock.Advance(time.Second)
			now := a.clock.Now().UnixMilli()

			wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(source.Id, &target.Id), nil))

			for index, id := range []int64{first, second} {
				row := readTask(t, a.db, id)

				if got, want := row.ColumnID, target.Id; got != want {
					t.Errorf("Task %d columnId: got %d, want %d", index, got, want)
				}

				if got, want := row.Position, int64(2+index); got != want {
					t.Errorf("Task %d position: got %d, want %d", index, got, want)
				}

				if !row.CompletedAt.Valid || row.CompletedAt.Int64 != now {
					t.Errorf("Task %d completedAt: got %v, want %d", index, row.CompletedAt, now)
				}

				if row.ArchivedAt.Valid {
					t.Errorf("Task %d archivedAt: got %v, want NULL", index, row.ArchivedAt)
				}

				if got, want := row.Version, int64(2); got != want {
					t.Errorf("Task %d version: got %d, want %d", index, got, want)
				}
			}

			// A Task of the target is untouched.
			if row := readTask(t, a.db, kept); row.Position != 1 || row.Version != 1 {
				t.Errorf("the Task of the target: got position %d, version %d, want 1 and 1", row.Position, row.Version)
			}
		})

		t.Run("final_to_non_final", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			board := getBoard(t, a, project.Id)

			source, target := board.Columns[2], board.Columns[0]

			result := a.clock.Now().UnixMilli()

			first := insertTask(t, a.db, taskFixture{
				ProjectID: project.Id, ColumnID: source.Id, Position: 0, Title: "Ладно",
				CompletedAt: &result, ArchivedAt: &result,
			})
			second := insertTask(t, a.db, taskFixture{
				ProjectID: project.Id, ColumnID: source.Id, Position: 1, Title: "Сделано", CompletedAt: &result,
			})
			third := insertTask(t, a.db, taskFixture{
				ProjectID: project.Id, ColumnID: source.Id, Position: 2, Title: "В архиве",
				CompletedAt: &result, ArchivedAt: &result,
			})
			insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: target.Id, Position: 0, Title: "Другое"})

			wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(source.Id, &target.Id), nil))

			for index, id := range []int64{first, second, third} {
				row := readTask(t, a.db, id)

				if row.CompletedAt.Valid || row.ArchivedAt.Valid {
					t.Errorf("Task %d: got completedAt %v, archivedAt %v, want NULL and NULL",
						index, row.CompletedAt, row.ArchivedAt)
				}

				if got, want := row.Version, int64(2); got != want {
					t.Errorf("Task %d version: got %d, want %d", index, got, want)
				}

				if got, want := row.ColumnID, target.Id; got != want {
					t.Errorf("Task %d columnId: got %d, want %d", index, got, want)
				}

				if got, want := row.Position, int64(1+index); got != want {
					t.Errorf("Task %d position: got %d, want %d", index, got, want)
				}
			}

			// The Archived Task returns to the Board (P-6): the counts of the
			// target show it as a normal Task again.
			counts := getBoard(t, a, project.Id).Columns[0]

			if counts.TaskCount != 4 || counts.ArchivedCount != 0 {
				t.Errorf("target counts: got %d/%d, want 4/0", counts.TaskCount, counts.ArchivedCount)
			}
		})

		t.Run("final_to_final", func(t *testing.T) {
			a := newTestAPI(t)

			project := newProject(t, a, map[string]any{"name": "Дом"})
			source := createColumn(t, a, project.Id, map[string]any{"name": "Готово 2", "isFinal": true})
			target := getBoard(t, a, project.Id).Columns[2]

			result := a.clock.Now().UnixMilli()

			insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: target.Id, Position: 0, Title: "Итог", CompletedAt: &result})
			moved := insertTask(t, a.db, taskFixture{
				ProjectID: project.Id, ColumnID: source.Id, Position: 0, Title: "Сделано",
				CompletedAt: &result, ArchivedAt: &result,
			})

			wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(source.Id, &target.Id), nil))

			row := readTask(t, a.db, moved)

			if !row.CompletedAt.Valid || row.CompletedAt.Int64 != result {
				t.Errorf("completedAt: got %v, want %d", row.CompletedAt, result)
			}

			if !row.ArchivedAt.Valid || row.ArchivedAt.Int64 != result {
				t.Errorf("archivedAt: got %v, want %d", row.ArchivedAt, result)
			}

			if got, want := row.Position, int64(1); got != want {
				t.Errorf("position: got %d, want %d", got, want)
			}

			if got, want := row.Version, int64(2); got != want {
				t.Errorf("version: got %d, want %d", got, want)
			}
		})
	})
}

// finalKindBoards builds the Projects of the AC block of task 059 through the
// API, so the kind rules of updateColumn run (P-6, phase E):
//   - K: «Сделать», «Отменено» (Final, cancellation), «Готово» (Final, completion);
//   - C: «Сделать», «Отменено» (Final, cancellation) only;
//   - P: «Сделать», «Готово» (Final, completion).
func finalKindBoards(t *testing.T, a *testAPI) (k, c, p apigen.Board) {
	t.Helper()

	cancellation := map[string]any{"name": "Отменено", "isFinal": true, "finalKind": "cancellation"}

	k = getBoard(t, a, newProject(t, a, map[string]any{"name": "K"}).Id)
	updateColumn(t, a, k.Columns[1].Id, cancellation)

	c = getBoard(t, a, newProject(t, a, map[string]any{"name": "C"}).Id)
	wantNoContent(t, a.do(http.MethodDelete, columnURL(c.Columns[2].Id), nil))
	updateColumn(t, a, c.Columns[1].Id, cancellation)

	p = getBoard(t, a, newProject(t, a, map[string]any{"name": "P"}).Id)
	wantNoContent(t, a.do(http.MethodDelete, columnURL(p.Columns[1].Id), nil))

	k = getBoard(t, a, k.Project.Id)
	c = getBoard(t, a, c.Project.Id)
	p = getBoard(t, a, p.Project.Id)

	wantFinalKinds(t, k.Columns, []string{"Сделать", "Отменено", "Готово"}, []string{"", "cancellation", "completion"})
	wantFinalKinds(t, c.Columns, []string{"Сделать", "Отменено"}, []string{"", "cancellation"})
	wantFinalKinds(t, p.Columns, []string{"Сделать", "Готово"}, []string{"", "completion"})

	return k, c, p
}

// finalKindOf answers the `finalKind` of a Column as a string; "" is `null`.
func finalKindOf(column apigen.Column) string {
	if column.FinalKind == nil {
		return ""
	}

	return string(*column.FinalKind)
}

// wantFinalKinds proves the names and the `finalKind` of a Column list, in
// order; "" is `null`. A Column answers a kind exactly when it is Final.
func wantFinalKinds(t *testing.T, columns []apigen.Column, names, kinds []string) {
	t.Helper()

	if got := columnNames(columns); !slices.Equal(got, names) {
		t.Fatalf("columns: got %v, want %v", got, names)
	}

	for index, column := range columns {
		if got := finalKindOf(column); got != kinds[index] {
			t.Errorf("column %q finalKind: got %q, want %q", column.Name, got, kinds[index])
		}

		if column.IsFinal != (kinds[index] != "") {
			t.Errorf("column %q isFinal: got %v, want %v", column.Name, column.IsFinal, kinds[index] != "")
		}
	}
}

// kindRow is the part of a columns row the kind rules write.
type kindRow struct {
	IsFinal   int64
	FinalKind string
	UpdatedAt int64
}

// readKindRow reads `is_final`, `final_kind` and `updated_at` of one
// Column row (data-model 00015).
func readKindRow(t *testing.T, a *testAPI, id int64) kindRow {
	t.Helper()

	var row kindRow

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT is_final, final_kind, updated_at FROM columns WHERE id = ?`, id,
	).Scan(&row.IsFinal, &row.FinalKind, &row.UpdatedAt); err != nil {
		t.Fatalf("read column %d: %v", id, err)
	}

	return row
}

// TestUpdateColumnFinalKind is task 059 AC-1: the kind rules of updateColumn
// (P-6 phase E, block E/4) and the CHECK of data-model 00015.
func TestUpdateColumnFinalKind(t *testing.T) {
	t.Run("kind_of_a_Final_column", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "K"}).Id)
		column := board.Columns[1]

		// `{isFinal: true}` alone gives the kind completion.
		final := updateColumn(t, a, column.Id, map[string]any{"name": "Отменено", "isFinal": true})

		if got := finalKindOf(final); got != "completion" {
			t.Errorf("finalKind after {isFinal: true}: got %q, want completion", got)
		}

		a.clock.Advance(time.Second)
		now := a.clock.Now().UnixMilli()

		// A body whose only field is `finalKind` is a change.
		cancelled := updateColumn(t, a, column.Id, map[string]any{"finalKind": "cancellation"})

		if got := finalKindOf(cancelled); got != "cancellation" {
			t.Errorf("finalKind: got %q, want cancellation", got)
		}

		if !cancelled.IsFinal {
			t.Error("isFinal: got false, want true")
		}

		if got, want := readKindRow(t, a, column.Id), (kindRow{1, "cancellation", now}); got != want {
			t.Errorf("stored: got %+v, want %+v", got, want)
		}

		// The kind stays through a change of another field.
		if got := finalKindOf(updateColumn(t, a, column.Id, map[string]any{"name": "Отмена"})); got != "cancellation" {
			t.Errorf("finalKind after a rename: got %q, want cancellation", got)
		}

		if got := finalKindOf(updateColumn(t, a, column.Id, map[string]any{"isFinal": true})); got != "cancellation" {
			t.Errorf("finalKind after {isFinal: true} on a Final column: got %q, want cancellation", got)
		}
	})

	t.Run("not_Final_is_invalid_format", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "K"}).Id)
		todo, done := board.Columns[0], board.Columns[2]

		beforeTodo, beforeDone := readKindRow(t, a, todo.Id), readKindRow(t, a, done.Id)

		a.clock.Advance(time.Second)

		wantValidation(t, a.do(http.MethodPatch, columnURL(todo.Id), map[string]any{"finalKind": "cancellation"}),
			map[string]apigen.FieldCode{"finalKind": apigen.FieldCodeInvalidFormat})

		wantValidation(t, a.do(http.MethodPatch, columnURL(todo.Id), map[string]any{"name": "Новое", "finalKind": "completion"}),
			map[string]apigen.FieldCode{"finalKind": apigen.FieldCodeInvalidFormat})

		// {isFinal: false, finalKind: …} on a Final column is refused as well.
		wantValidation(t, a.do(http.MethodPatch, columnURL(done.Id), map[string]any{"isFinal": false, "finalKind": "cancellation"}),
			map[string]apigen.FieldCode{"finalKind": apigen.FieldCodeInvalidFormat})

		if got := readKindRow(t, a, todo.Id); got != beforeTodo {
			t.Errorf("«Сделать» row: got %+v, want the unchanged %+v", got, beforeTodo)
		}

		if got := readKindRow(t, a, done.Id); got != beforeDone {
			t.Errorf("«Готово» row: got %+v, want the unchanged %+v", got, beforeDone)
		}

		if got := columnNames(getBoard(t, a, board.Project.Id).Columns); !slices.Equal(got, []string{"Сделать", "В работе", "Готово"}) {
			t.Errorf("columns: got %v", got)
		}

		// A value outside the enum is refused by the contract.
		if res := a.do(http.MethodPatch, columnURL(done.Id), map[string]any{"finalKind": "bogus"}); res.Status != http.StatusBadRequest {
			t.Errorf("finalKind bogus: status %d, want %d (body %q)", res.Status, http.StatusBadRequest, res.Body)
		}
	})

	t.Run("becomes_Final_with_a_kind", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "K"}).Id)
		todo := board.Columns[0]

		updated := updateColumn(t, a, todo.Id, map[string]any{"isFinal": true, "finalKind": "cancellation"})

		if !updated.IsFinal || finalKindOf(updated) != "cancellation" {
			t.Errorf("got isFinal %v finalKind %q, want true and cancellation", updated.IsFinal, finalKindOf(updated))
		}

		if got := readKindRow(t, a, todo.Id); got.IsFinal != 1 || got.FinalKind != "cancellation" {
			t.Errorf("stored: got %+v, want is_final 1 and cancellation", got)
		}
	})

	t.Run("stops_being_Final", func(t *testing.T) {
		a := newTestAPI(t)

		k, _, _ := finalKindBoards(t, a)
		cancelled := k.Columns[1]

		task := newTask(t, a, k, "Отменённая задача")
		moved := moveTask(t, a, task.Id, map[string]any{"columnId": cancelled.Id, "placement": "end"})

		if moved.CompletedAt == nil {
			t.Fatal("completedAt in «Отменено»: got nil, want set")
		}

		updated := updateColumn(t, a, cancelled.Id, map[string]any{"isFinal": false})

		if updated.IsFinal || updated.FinalKind != nil {
			t.Errorf("got isFinal %v finalKind %q, want false and null", updated.IsFinal, finalKindOf(updated))
		}

		if got := readKindRow(t, a, cancelled.Id); got.IsFinal != 0 || got.FinalKind != "completion" {
			t.Errorf("stored: got %+v, want is_final 0 and completion", got)
		}

		if row := readTask(t, a.db, task.Id); row.CompletedAt.Valid {
			t.Errorf("completedAt: got %v, want NULL (P-6)", row.CompletedAt)
		}

		// The lost kind does not come back: Final again is completion.
		if got := finalKindOf(updateColumn(t, a, cancelled.Id, map[string]any{"isFinal": true})); got != "completion" {
			t.Errorf("finalKind when Final again: got %q, want completion", got)
		}
	})

	t.Run("kind_change_keeps_the_Tasks", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "K"}).Id)
		done := board.Columns[2]

		task := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": done.Id, "title": "Сделано"})
		before := readTask(t, a.db, task.Id)

		if !before.CompletedAt.Valid {
			t.Fatal("completedAt in «Готово»: got NULL, want set")
		}

		a.clock.Advance(time.Minute)

		for _, kind := range []string{"cancellation", "completion"} {
			if got := finalKindOf(updateColumn(t, a, done.Id, map[string]any{"finalKind": kind})); got != kind {
				t.Errorf("finalKind: got %q, want %q", got, kind)
			}

			row := readTask(t, a.db, task.Id)

			if row.CompletedAt != before.CompletedAt || row.Version != before.Version {
				t.Errorf("after %s: completedAt %v version %d, want the kept %v and %d",
					kind, row.CompletedAt, row.Version, before.CompletedAt, before.Version)
			}
		}
	})

	t.Run("getBoard_answers_null_off_Final", func(t *testing.T) {
		a := newTestAPI(t)

		k, c, p := finalKindBoards(t, a)

		for _, board := range []apigen.Board{k, c, p} {
			res := a.do(http.MethodGet, boardURL(board.Project.Id), nil)

			// `finalKind` is always sent: `null` on the Column «Сделать».
			if want := `"finalKind":null`; !strings.Contains(string(res.Body), want) {
				t.Errorf("board %q: body %q holds no %s", board.Project.Name, res.Body, want)
			}
		}
	})
}
