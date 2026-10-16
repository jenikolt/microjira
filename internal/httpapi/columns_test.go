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

// columnNames answers the names of a Column list, in order.
func columnNames(columns []apigen.Column) []string {
	names := make([]string, 0, len(columns))

	for _, column := range columns {
		names = append(names, column.Name)
	}

	return names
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
