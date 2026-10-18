// search_test.go proves searchTasks over the real router (AC-1 to AC-5): the
// match over Title and Description ignoring case with «ё» equal to «е», the
// LIKE metacharacters that stay literal, the Archived Tasks and the Tasks of
// other Projects that never match, the empty answer and the 400/404 answers of
// the contract. The Tasks are written through createTask and updateTask, so
// `search_text` is the real column of 013 (A-13).
package httpapi_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"microjira/internal/apigen"
)

// searchPath is the path of one Board search without a query (A-7).
func searchPath(projectID int64) string {
	return projectURL(projectID) + "/search"
}

// searchURL is the path of one Board search with its `q`.
func searchURL(projectID int64, q string) string {
	return searchPath(projectID) + "?" + url.Values{"q": {q}}.Encode()
}

// search sends one Board search and answers the raw response.
func search(a *testAPI, projectID int64, path string) apiResponse {
	return a.do(http.MethodGet, path, nil)
}

// searchTaskIDs sends one search and answers the ids of the 200; any other
// status fails the test.
func searchTaskIDs(t *testing.T, a *testAPI, projectID int64, q string) []int64 {
	t.Helper()

	res := search(a, projectID, searchURL(projectID, q))

	if res.Status != http.StatusOK {
		t.Fatalf("search %q: status %d, want %d (body %q)", q, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.SearchResult](t, res).TaskIds
}

// wantIDs proves the ids of one search answer, in the ascending id order of the
// contract.
func wantIDs(t *testing.T, got []int64, want ...int64) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("ids: got %v, want %v", got, want)
	}

	for index, id := range want {
		if got[index] != id {
			t.Fatalf("ids: got %v, want %v", got, want)
		}
	}
}

// newBoardProject creates one Project with its three default Columns and
// answers its Board, which carries the Column ids a Task needs.
func newBoardProject(t *testing.T, a *testAPI, name string) apigen.Board {
	t.Helper()

	project := newProject(t, a, map[string]any{"name": name})

	return getBoard(t, a, project.Id)
}

// newTaskWithDescription creates one Task in the first Column of a Board and
// writes its Description through updateTask: no create carries a Description
// (P-4), and the Description must reach `search_text`.
func newTaskWithDescription(t *testing.T, a *testAPI, board apigen.Board, title, description string) apigen.Task {
	t.Helper()

	task := newTask(t, a, board, title)

	if description == "" {
		return task
	}

	return updatedTask(t, a, task.Id, map[string]any{
		"description": description,
		"version":     task.Version,
	})
}

// TestSearchTasks is AC-1 to AC-5.
func TestSearchTasks(t *testing.T) {
	t.Run("matches_title_and_description_ignoring_case", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		task := newTaskWithDescription(t, a, board, "Починить кран на кухне",
			"Капает кран на кухне, нужен новый картридж 35 мм.")

		// The Title matches whatever the case of the query (P-12).
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "КРАН"), task.Id)
		// The Description matches too, and a query without a match is empty.
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "картридж"), task.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "пылесос"))
	})

	t.Run("yo_equals_ie", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		yo := newTask(t, a, board, "Ёлка")
		ie := newTask(t, a, board, "елка")

		// «ё» and «е» are one letter on both sides (P-12, A-13).
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "елка"), yo.Id, ie.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "ЁЛКА"), yo.Id, ie.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "ёлка"), yo.Id, ie.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "Ёж"))
	})

	t.Run("like_wildcards_are_literal", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		plain := newTask(t, a, board, "a1b")
		percent := newTask(t, a, board, "a%b")
		underscore := newTask(t, a, board, "a_b")
		path := newTask(t, a, board, `c:\temp`)
		// `c:temp` is the Task a pattern with an unescaped backslash would also
		// match: under `ESCAPE '\'` the `\` of the query is one literal one.
		colon := newTask(t, a, board, "c:temp")

		// `%` and `_` match themselves and never a group of characters.
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "a%b"), percent.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "a_b"), underscore.Id)
		// A backslash of the query is literal too: `c:\t` skips `c:temp`.
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, `c:\t`), path.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "a1b"), plain.Id)
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "c:t"), colon.Id)
	})

	t.Run("archived_and_other_projects_excluded", func(t *testing.T) {
		a := newTestAPI(t)
		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		// A Task of another Project with the same word is never an answer.
		other := newTask(t, a, work, "Починить кран на кухне")
		mine := newTask(t, a, home, "Починить кран на кухне")

		// An Archived Task leaves the Board and the Board search (P-13): 013
		// completes a Task of a Final column, and the Archive is its
		// `archived_at`.
		archived := createTask(t, a, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  home.Columns[2].Id,
			"title":     "Починить кран в ванной",
		})

		if _, err := a.db.ExecContext(t.Context(),
			`UPDATE tasks SET archived_at = completed_at WHERE id = ?`, archived.Id); err != nil {
			t.Fatalf("archive task %d: %v", archived.Id, err)
		}

		wantIDs(t, searchTaskIDs(t, a, home.Project.Id, "кран"), mine.Id)
		wantIDs(t, searchTaskIDs(t, a, work.Project.Id, "кран"), other.Id)
	})

	t.Run("no_match_returns_empty_array", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		newTask(t, a, board, "Починить кран на кухне")

		res := search(a, board.Project.Id, searchURL(board.Project.Id, "пылесос"))

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		// The raw body proves `[]`, never `null` (A-7).
		if !strings.Contains(string(res.Body), `"taskIds":[]`) {
			t.Errorf("body: got %q, want an empty taskIds array", res.Body)
		}
	})

	t.Run("unknown_project_gives_404", func(t *testing.T) {
		a := newTestAPI(t)

		res := search(a, 99, searchURL(99, "кран"))

		if res.Status != http.StatusNotFound {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
		}

		if got, want := readProblem(t, res).Code, apigen.ErrorCodeNotFound; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
	})

	t.Run("missing_or_empty_q_gives_required", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		for _, path := range []string{
			searchPath(board.Project.Id),
			searchPath(board.Project.Id) + "?q=",
		} {
			res := search(a, board.Project.Id, path)

			if res.Status != http.StatusBadRequest {
				t.Fatalf("%s: status %d, want %d (body %q)", path, res.Status, http.StatusBadRequest, res.Body)
			}

			problem := readProblem(t, res)

			if got, want := problem.Code, apigen.ErrorCodeValidationFailed; got != want {
				t.Errorf("%s: code: got %q, want %q", path, got, want)
			}

			if problem.Errors == nil || (*problem.Errors)["q"] != apigen.FieldCodeRequired {
				t.Errorf("%s: errors: got %v, want q=required", path, problem.Errors)
			}
		}
	})

	t.Run("long_q_gives_too_long", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		// 200 characters pass, 201 give the field code of the contract.
		long := strings.Repeat("к", 200)

		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, long))

		res := search(a, board.Project.Id, searchURL(board.Project.Id, long+"р"))

		if res.Status != http.StatusBadRequest {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusBadRequest, res.Body)
		}

		problem := readProblem(t, res)

		if got, want := problem.Code, apigen.ErrorCodeValidationFailed; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}

		if problem.Errors == nil || (*problem.Errors)["q"] != apigen.FieldCodeTooLong {
			t.Errorf("errors: got %v, want q=too_long", problem.Errors)
		}
	})
}
