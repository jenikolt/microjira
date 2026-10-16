// projects_test.go proves AC-1 to AC-6 over the real router: the create with the
// three default Columns, the case-insensitive name uniqueness, the field checks
// the schema cannot express, the list and the read, the merge and the delete
// with dense positions (P-2, P-5, A-6).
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

// projectURL is the path of one Project of the contract (A-7).
func projectURL(id int64) string {
	return "/api/v1/projects/" + strconv.FormatInt(id, 10)
}

// storedColumn is one row of the columns table as the test reads it.
type storedColumn struct {
	name     string
	nameKey  string
	isFinal  int64
	position int64
}

// storedColumns reads the Columns of one Project in Position order.
func storedColumns(t *testing.T, a *testAPI, projectID int64) []storedColumn {
	t.Helper()

	rows, err := a.db.QueryContext(t.Context(),
		`SELECT name, name_key, is_final, position FROM columns WHERE project_id = ? ORDER BY position`,
		projectID)
	if err != nil {
		t.Fatalf("read columns: %v", err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close columns: %v", err)
		}
	}()

	var columns []storedColumn

	for rows.Next() {
		var column storedColumn

		if err := rows.Scan(&column.name, &column.nameKey, &column.isFinal, &column.position); err != nil {
			t.Fatalf("scan column: %v", err)
		}

		columns = append(columns, column)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read columns: %v", err)
	}

	return columns
}

// newProject creates one Project through the API and answers the row it wrote.
func newProject(t *testing.T, a *testAPI, body map[string]any) apigen.Project {
	t.Helper()

	res := a.do(http.MethodPost, "/api/v1/projects", body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create project: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.Project](t, res)
}

// listProjectNames reads GET /api/v1/projects and answers the names in order.
func listProjectNames(t *testing.T, a *testAPI) []string {
	t.Helper()

	res := a.do(http.MethodGet, "/api/v1/projects", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list projects: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	projects := decodeJSON[[]apigen.Project](t, res)

	names := make([]string, 0, len(projects))

	for _, project := range projects {
		if project.OverdueCount != 0 {
			t.Errorf("project %q: overdueCount got %d, want 0", project.Name, project.OverdueCount)
		}

		names = append(names, project.Name)
	}

	return names
}

// TestCreateProject is AC-1 and AC-3: the trimmed name, the default color and
// Position, the three default Columns of P-2 and the field checks of the handler.
func TestCreateProject(t *testing.T) {
	t.Run("default_columns", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "  Дом  "})

		if got, want := project.Name, "Дом"; got != want {
			t.Errorf("name: got %q, want %q", got, want)
		}
		if got, want := project.Color, apigen.ProjectColorBlue; got != want {
			t.Errorf("color: got %q, want %q", got, want)
		}
		if got, want := project.Description, ""; got != want {
			t.Errorf("description: got %q, want %q", got, want)
		}
		if got, want := project.Position, int32(0); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}
		if got, want := project.OverdueCount, int32(0); got != want {
			t.Errorf("overdueCount: got %d, want %d", got, want)
		}
		if got, want := project.CreatedAt, testNow.UnixMilli(); got != want {
			t.Errorf("createdAt: got %d, want %d", got, want)
		}
		if got, want := project.UpdatedAt, testNow.UnixMilli(); got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}

		columns := storedColumns(t, a, project.Id)

		want := []storedColumn{
			{name: "Сделать", nameKey: "сделать", isFinal: 0, position: 0},
			{name: "В работе", nameKey: "в работе", isFinal: 0, position: 1},
			{name: "Готово", nameKey: "готово", isFinal: 1, position: 2},
		}

		if len(columns) != len(want) {
			t.Fatalf("columns: got %d, want %d (%+v)", len(columns), len(want), columns)
		}

		for index, column := range columns {
			if column != want[index] {
				t.Errorf("column %d: got %+v, want %+v", index, column, want[index])
			}
		}

		// A second Project goes to the end of the order (P-2, AC-1).
		second := newProject(t, a, map[string]any{"name": "Работа", "color": "teal", "description": "  Два часа  "})

		if got, want := second.Position, int32(1); got != want {
			t.Errorf("second position: got %d, want %d", got, want)
		}
		if got, want := second.Description, "Два часа"; got != want {
			t.Errorf("second description: got %q, want %q", got, want)
		}
		if got, want := second.Color, apigen.ProjectColor("teal"); got != want {
			t.Errorf("second color: got %q, want %q", got, want)
		}

		if got, want := len(storedColumns(t, a, second.Id)), 3; got != want {
			t.Errorf("second project columns: got %d, want %d", got, want)
		}
	})

	t.Run("validation", func(t *testing.T) {
		a := newTestAPI(t)

		tests := []struct {
			name   string
			body   map[string]any
			fields map[string]apigen.FieldCode
		}{
			{
				name:   "empty_name",
				body:   map[string]any{"name": ""},
				fields: map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired},
			},
			{
				name:   "blank_name",
				body:   map[string]any{"name": "   "},
				fields: map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired},
			},
			{
				name:   "name_61",
				body:   map[string]any{"name": strings.Repeat("Д", 61)},
				fields: map[string]apigen.FieldCode{"name": apigen.FieldCodeTooLong},
			},
			{
				name:   "description_2001",
				body:   map[string]any{"name": "Дом", "description": strings.Repeat("д", 2001)},
				fields: map[string]apigen.FieldCode{"description": apigen.FieldCodeTooLong},
			},
			{
				name:   "color_pink",
				body:   map[string]any{"name": "Дом", "color": "pink"},
				fields: map[string]apigen.FieldCode{"color": apigen.FieldCodeInvalidFormat},
			},
			{
				name:   "missing_name",
				body:   map[string]any{"description": "текст"},
				fields: map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				wantValidation(t, a.do(http.MethodPost, "/api/v1/projects", tt.body), tt.fields)
			})
		}

		// The limits themselves are accepted: 60 code points and 2000 characters.
		project := newProject(t, a, map[string]any{
			"name":        strings.Repeat("Д", 60),
			"description": strings.Repeat("д", 2000),
		})

		if got, want := len([]rune(project.Name)), 60; got != want {
			t.Errorf("name length: got %d, want %d", got, want)
		}
		if got, want := len([]rune(project.Description)), 2000; got != want {
			t.Errorf("description length: got %d, want %d", got, want)
		}

		if got, want := len(listProjectNames(t, a)), 1; got != want {
			t.Errorf("projects after the rejected bodies: got %d, want %d", got, want)
		}
	})
}

// TestProjectNameTaken is AC-2: names are unique ignoring case, Cyrillic
// included, and a Project may change the case of its own name.
func TestProjectNameTaken(t *testing.T) {
	a := newTestAPI(t)

	home := newProject(t, a, map[string]any{"name": "Дом"})
	work := newProject(t, a, map[string]any{"name": "Работа"})

	for _, name := range []string{"ДОМ", "дом", "  Дом  ", "дОм"} {
		t.Run("create_"+name, func(t *testing.T) {
			res := a.do(http.MethodPost, "/api/v1/projects", map[string]any{"name": name})

			if res.Status != http.StatusConflict {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
			}

			problem := readProblem(t, res)

			if got, want := problem.Code, apigen.ErrorCodeNameTaken; got != want {
				t.Fatalf("code: got %q, want %q", got, want)
			}
		})
	}

	// Renaming «Дом» to «дом» keeps the same key and succeeds.
	res := a.do(http.MethodPatch, projectURL(home.Id), map[string]any{"name": "дом"})

	if res.Status != http.StatusOK {
		t.Fatalf("rename own name: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if got, want := decodeJSON[apigen.Project](t, res).Name, "дом"; got != want {
		t.Errorf("renamed: got %q, want %q", got, want)
	}

	// Renaming «Работа» to «ДОМ» hits the key of the first Project.
	res = a.do(http.MethodPatch, projectURL(work.Id), map[string]any{"name": "ДОМ"})

	if res.Status != http.StatusConflict {
		t.Fatalf("rename to a taken name: status %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
	}

	if got, want := readProblem(t, res).Code, apigen.ErrorCodeNameTaken; got != want {
		t.Errorf("code: got %q, want %q", got, want)
	}

	// A rejected create wrote nothing.
	if got, want := listProjectNames(t, a), []string{"дом", "Работа"}; !slices.Equal(got, want) {
		t.Errorf("projects: got %v, want %v", got, want)
	}
}

// TestListAndGetProjects is AC-4: an empty Instance answers `[]`, the list is in
// Position order, and an unknown id is a 404.
func TestListAndGetProjects(t *testing.T) {
	a := newTestAPI(t)

	if got, want := strings.TrimSpace(string(a.do(http.MethodGet, "/api/v1/projects", nil).Body)), "[]"; got != want {
		t.Fatalf("empty list: got %q, want %q", got, want)
	}

	names := []string{"Дом", "Работа", "Ремонт"}
	ids := make([]int64, 0, len(names))

	for _, name := range names {
		ids = append(ids, newProject(t, a, map[string]any{"name": name}).Id)
	}

	if got := listProjectNames(t, a); !slices.Equal(got, names) {
		t.Errorf("list: got %v, want %v", got, names)
	}

	res := a.do(http.MethodGet, projectURL(ids[1]), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	project := decodeJSON[apigen.Project](t, res)

	if got, want := project.Name, "Работа"; got != want {
		t.Errorf("name: got %q, want %q", got, want)
	}
	if got, want := project.Position, int32(1); got != want {
		t.Errorf("position: got %d, want %d", got, want)
	}

	res = a.do(http.MethodGet, "/api/v1/projects/9999", nil)

	if res.Status != http.StatusNotFound {
		t.Fatalf("unknown id: status %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
	}

	if got, want := readProblem(t, res).Code, apigen.ErrorCodeNotFound; got != want {
		t.Errorf("code: got %q, want %q", got, want)
	}
}

// TestUpdateProject is AC-5: the merge of A-7, the cleared description, the body
// without a field and the `updated_at` the clock sets (P-2).
func TestUpdateProject(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{
		"name":        "Дом",
		"description": "Квартира",
		"color":       "teal",
	})

	t.Run("merge", func(t *testing.T) {
		a.clock.Advance(time.Millisecond)

		res := a.do(http.MethodPatch, projectURL(project.Id), map[string]any{"color": "red"})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		updated := decodeJSON[apigen.Project](t, res)

		if got, want := updated.Color, apigen.ProjectColor("red"); got != want {
			t.Errorf("color: got %q, want %q", got, want)
		}
		if got, want := updated.Name, "Дом"; got != want {
			t.Errorf("name: got %q, want %q", got, want)
		}
		if got, want := updated.Description, "Квартира"; got != want {
			t.Errorf("description: got %q, want %q", got, want)
		}
		if got, want := updated.UpdatedAt, testNow.UnixMilli()+1; got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}
	})

	t.Run("clear_description", func(t *testing.T) {
		res := a.do(http.MethodPatch, projectURL(project.Id), map[string]any{"description": "   "})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if got, want := decodeJSON[apigen.Project](t, res).Description, ""; got != want {
			t.Errorf("description: got %q, want %q", got, want)
		}
	})

	t.Run("empty_body", func(t *testing.T) {
		// The state the two subtests above left behind: a body without a field
		// must not change it (A-7).
		before := decodeJSON[apigen.Project](t, a.do(http.MethodGet, projectURL(project.Id), nil))

		res := a.do(http.MethodPatch, projectURL(project.Id), map[string]any{})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		unchanged := decodeJSON[apigen.Project](t, res)

		if got, want := unchanged.UpdatedAt, before.UpdatedAt; got != want {
			t.Errorf("updatedAt: got %d, want %d", got, want)
		}
		if got, want := unchanged.Color, before.Color; got != want {
			t.Errorf("color: got %q, want %q", got, want)
		}
		if got, want := unchanged.Description, before.Description; got != want {
			t.Errorf("description: got %q, want %q", got, want)
		}
	})

	t.Run("blank_name", func(t *testing.T) {
		// The raw value passes the schema (minLength 1), so this is the check
		// the handler adds after trimming.
		res := a.do(http.MethodPatch, projectURL(project.Id), map[string]any{"name": "   "})

		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("several_errors", func(t *testing.T) {
		res := a.do(http.MethodPatch, projectURL(project.Id), map[string]any{
			"name":        "",
			"description": strings.Repeat("д", 2001),
		})

		wantValidation(t, res, map[string]apigen.FieldCode{
			"name":        apigen.FieldCodeRequired,
			"description": apigen.FieldCodeTooLong,
		})
	})

	t.Run("unknown_id", func(t *testing.T) {
		res := a.do(http.MethodPatch, "/api/v1/projects/9999", map[string]any{"name": "Нет"})

		if res.Status != http.StatusNotFound {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
		}
	})
}

// TestDeleteProject is AC-6: the middle of three Projects goes, its Columns go
// with it, the rest keeps its order with dense positions, and an unknown id is a
// 404.
func TestDeleteProject(t *testing.T) {
	a := newTestAPI(t)

	names := []string{"Дом", "Работа", "Ремонт"}
	ids := make([]int64, 0, len(names))

	for _, name := range names {
		ids = append(ids, newProject(t, a, map[string]any{"name": name}).Id)
	}

	res := a.do(http.MethodDelete, projectURL(ids[1]), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}
	if got, want := len(res.Body), 0; got != want {
		t.Errorf("body: got %q, want empty", res.Body)
	}

	if got, want := listProjectNames(t, a), []string{"Дом", "Ремонт"}; !slices.Equal(got, want) {
		t.Errorf("projects: got %v, want %v", got, want)
	}

	for index, id := range []int64{ids[0], ids[2]} {
		project := decodeJSON[apigen.Project](t, a.do(http.MethodGet, projectURL(id), nil))

		if got, want := project.Position, int32(index); got != want {
			t.Errorf("position of %q: got %d, want %d", project.Name, got, want)
		}
	}

	if got, want := len(storedColumns(t, a, ids[1])), 0; got != want {
		t.Errorf("columns of the deleted project: got %d, want %d", got, want)
	}

	if got, want := len(storedColumns(t, a, ids[0])), 3; got != want {
		t.Errorf("columns of the kept project: got %d, want %d", got, want)
	}

	res = a.do(http.MethodDelete, "/api/v1/projects/9999", nil)

	if res.Status != http.StatusNotFound {
		t.Fatalf("unknown id: status %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
	}
}

// TestDeleteProjectWithTasks is AC-9: the cascade of P-2 still works when the
// Project holds Tasks. `tasks.column_id` carries no cascade (data-model.md), but
// SQLite checks that key at the end of the deleting statement, when the Tasks are
// gone with their Columns; a Project without the check would fail here with a
// foreign-key error.
func TestDeleteProjectWithTasks(t *testing.T) {
	a := newTestAPI(t)

	project := newProject(t, a, map[string]any{"name": "Дом"})
	other := newProject(t, a, map[string]any{"name": "Работа"})

	board := getBoard(t, a, project.Id)

	for index, column := range board.Columns {
		insertTask(t, a.db, taskFixture{
			ProjectID: project.Id, ColumnID: column.Id, Position: index, Title: "Задача " + column.Name,
		})
	}

	keptBoard := getBoard(t, a, other.Id)
	kept := insertTask(t, a.db, taskFixture{
		ProjectID: other.Id, ColumnID: keptBoard.Columns[0].Id, Position: 0, Title: "Остаётся",
	})

	res := a.do(http.MethodDelete, projectURL(project.Id), nil)

	if res.Status != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	var tasks, columns int64

	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM tasks WHERE project_id = ?`, project.Id).Scan(&tasks); err != nil {
		t.Fatalf("count tasks: %v", err)
	}

	if tasks != 0 {
		t.Errorf("tasks of the deleted project: got %d, want 0", tasks)
	}

	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM columns WHERE project_id = ?`, project.Id).Scan(&columns); err != nil {
		t.Fatalf("count columns: %v", err)
	}

	if columns != 0 {
		t.Errorf("columns of the deleted project: got %d, want 0", columns)
	}

	if got, want := readTask(t, a.db, kept).ColumnID, keptBoard.Columns[0].Id; got != want {
		t.Errorf("the Task of the kept project: columnId got %d, want %d", got, want)
	}
}

// TestMoveProject is AC-7: the three placements rewrite every Position to
// 0..n-1, the anchor checks answer 400 and 409, and an unknown Project is a 404.
func TestMoveProject(t *testing.T) {
	names := []string{"Дом", "Работа", "Ремонт"}

	tests := []struct {
		name      string
		moved     string
		placement apigen.Placement
		after     string
		want      []string
	}{
		{name: "start", moved: "Ремонт", placement: apigen.PlacementStart, want: []string{"Ремонт", "Дом", "Работа"}},
		{name: "end", moved: "Дом", placement: apigen.PlacementEnd, want: []string{"Работа", "Ремонт", "Дом"}},
		{
			name:      "after_first",
			moved:     "Ремонт",
			placement: apigen.PlacementAfter,
			after:     "Дом",
			want:      []string{"Дом", "Ремонт", "Работа"},
		},
		{
			name:      "after_last",
			moved:     "Дом",
			placement: apigen.PlacementAfter,
			after:     "Ремонт",
			want:      []string{"Работа", "Ремонт", "Дом"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAPI(t)

			ids := map[string]int64{}

			for _, name := range names {
				ids[name] = newProject(t, a, map[string]any{"name": name}).Id
			}

			body := map[string]any{"placement": tt.placement}
			if tt.after != "" {
				body["afterProjectId"] = ids[tt.after]
			}

			res := a.do(http.MethodPost, projectURL(ids[tt.moved])+"/move", body)

			if res.Status != http.StatusOK {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
			}

			projects := decodeJSON[[]apigen.Project](t, res)

			if got := projectNames(projects); !slices.Equal(got, tt.want) {
				t.Fatalf("order: got %v, want %v", got, tt.want)
			}

			for index, project := range projects {
				if got, want := project.Position, int32(index); got != want {
					t.Errorf("%q position: got %d, want %d", project.Name, got, want)
				}
				if got, want := project.UpdatedAt, testNow.UnixMilli(); got != want {
					t.Errorf("%q updatedAt: got %d, want %d", project.Name, got, want)
				}
			}

			if got := listProjectNames(t, a); !slices.Equal(got, tt.want) {
				t.Errorf("list after the move: got %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("failures", func(t *testing.T) {
		a := newTestAPI(t)

		ids := map[string]int64{}

		for _, name := range names {
			ids[name] = newProject(t, a, map[string]any{"name": name}).Id
		}

		t.Run("after_without_anchor", func(t *testing.T) {
			res := a.do(http.MethodPost, projectURL(ids["Дом"])+"/move", map[string]any{"placement": "after"})

			wantValidation(t, res, map[string]apigen.FieldCode{"afterProjectId": apigen.FieldCodeRequired})
		})

		t.Run("anchor_is_the_moved_project", func(t *testing.T) {
			res := a.do(http.MethodPost, projectURL(ids["Дом"])+"/move", map[string]any{
				"placement":      "after",
				"afterProjectId": ids["Дом"],
			})

			wantAnchorNotFound(t, res)
		})

		t.Run("unknown_anchor", func(t *testing.T) {
			res := a.do(http.MethodPost, projectURL(ids["Дом"])+"/move", map[string]any{
				"placement":      "after",
				"afterProjectId": 9999,
			})

			wantAnchorNotFound(t, res)
		})

		t.Run("unknown_project", func(t *testing.T) {
			res := a.do(http.MethodPost, projectURL(9999)+"/move", map[string]any{"placement": "start"})

			if res.Status != http.StatusNotFound {
				t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
			}

			if got, want := readProblem(t, res).Code, apigen.ErrorCodeNotFound; got != want {
				t.Errorf("code: got %q, want %q", got, want)
			}
		})

		// Every rejected move wrote nothing.
		if got := listProjectNames(t, a); !slices.Equal(got, names) {
			t.Errorf("order after the rejected moves: got %v, want %v", got, names)
		}
	})
}

// wantAnchorNotFound proves the 409 `anchor_not_found` of A-7.
func wantAnchorNotFound(t *testing.T, res apiResponse) {
	t.Helper()

	if res.Status != http.StatusConflict {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusConflict, res.Body)
	}

	if got, want := readProblem(t, res).Code, apigen.ErrorCodeAnchorNotFound; got != want {
		t.Fatalf("code: got %q, want %q", got, want)
	}
}

// projectNames answers the names of a list answer, in order.
func projectNames(projects []apigen.Project) []string {
	names := make([]string, 0, len(projects))

	for _, project := range projects {
		names = append(names, project.Name)
	}

	return names
}
