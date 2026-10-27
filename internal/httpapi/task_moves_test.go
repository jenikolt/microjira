// task_moves_test.go proves the two moves of P-5 and P-6 over the real router
// (AC-10, AC-11, AC-12): the placements of a Task, the Completed state a move
// recomputes and the Task that goes to the leftmost Final column.
package httpapi_test

import (
	"net/http"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// moveURL is the path of the move of one Task (A-7).
func moveURL(id int64) string {
	return taskURL(id) + "/move"
}

// completeURL is the path of the complete of one Task (A-7).
func completeURL(id int64) string {
	return taskURL(id) + "/complete"
}

// moveTaskErr sends one move of a Task and answers the raw response.
func moveTaskErr(a *testAPI, id int64, body map[string]any) apiResponse {
	return a.do(http.MethodPost, moveURL(id), body)
}

// moveTask sends one move of a Task and answers the Task of the 200.
func moveTask(t *testing.T, a *testAPI, id int64, body map[string]any) apigen.Task {
	t.Helper()

	res := moveTaskErr(a, id, body)

	if res.Status != http.StatusOK {
		t.Fatalf("move task %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// completeTask sends one complete of a Task and answers the Task of the 200.
func completeTask(t *testing.T, a *testAPI, id int64) apigen.Task {
	t.Helper()

	// A request without a body carries no Content-Type (A-8).
	res := a.doRaw(http.MethodPost, completeURL(id), "", nil, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("complete task %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// placedTask is one Task of a Column as the tests of a move read it back.
type placedTask struct {
	Title    string
	Position int64
	Version  int64
	UpdateAt int64
}

// columnRows reads the Tasks of one Column in Position order.
func columnRows(t *testing.T, a *testAPI, columnID int64) []placedTask {
	t.Helper()

	rows, err := a.db.QueryContext(t.Context(),
		`SELECT title, position, version, updated_at FROM tasks WHERE column_id = ? ORDER BY position`, columnID)
	if err != nil {
		t.Fatalf("read column %d: %v", columnID, err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close column %d: %v", columnID, err)
		}
	}()

	var tasks []placedTask

	for rows.Next() {
		var task placedTask

		if err := rows.Scan(&task.Title, &task.Position, &task.Version, &task.UpdateAt); err != nil {
			t.Fatalf("scan task of column %d: %v", columnID, err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read column %d: %v", columnID, err)
	}

	return tasks
}

// wantColumnOrder proves the Titles of one Column in Position order and that its
// Positions are the dense 0..n-1 of P-5.
func wantColumnOrder(t *testing.T, a *testAPI, columnID int64, titles []string) []placedTask {
	t.Helper()

	rows := columnRows(t, a, columnID)

	if len(rows) != len(titles) {
		t.Fatalf("column %d: got %d Tasks, want %d (%+v)", columnID, len(rows), len(titles), rows)
	}

	for index, row := range rows {
		if row.Title != titles[index] {
			t.Errorf("column %d Task %d: got %q, want %q", columnID, index, row.Title, titles[index])
		}

		if row.Position != int64(index) {
			t.Errorf("column %d Task %q: got position %d, want %d", columnID, row.Title, row.Position, index)
		}
	}

	return rows
}

// TestMoveTask is AC-10 and AC-11.
func TestMoveTask(t *testing.T) {
	// Task 053 AC-3: leaving a Pool column, also for a Final column, keeps the
	// Plan date (P-24 lifecycle).
	t.Run("keeps_the_Plan_date", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		pool, doing, done := board.Columns[0], board.Columns[1], board.Columns[2]

		updateColumn(t, a, pool.Id, map[string]any{"isPool": true})

		task := newTask(t, a, board, "Покрасить забор")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-15"})

		moved := moveTask(t, a, task.Id, map[string]any{"columnId": doing.Id, "placement": "end"})
		wantPlanDate(t, "moved out of the Pool column", moved.PlanDate, "2026-10-15")

		final := moveTask(t, a, task.Id, map[string]any{"columnId": done.Id, "placement": "end"})
		wantPlanDate(t, "moved into a Final column", final.PlanDate, "2026-10-15")

		if final.CompletedAt == nil {
			t.Error("completedAt: got null, want the move into the Final column to complete the Task")
		}
	})

	t.Run("within_column", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		todo, doing := board.Columns[0], board.Columns[1]

		first := newTask(t, a, board, "Первый")
		second := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": todo.Id, "title": "Второй"})
		third := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": todo.Id, "title": "Третий"})

		wantColumnOrder(t, a, todo.Id, []string{"Первый", "Второй", "Третий"})

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		// `start`: the Tasks behind the moved one close the gap.
		moved := moveTask(t, a, third.Id, map[string]any{"columnId": todo.Id, "placement": "start"})

		rows := wantColumnOrder(t, a, todo.Id, []string{"Третий", "Первый", "Второй"})

		if got, want := moved.Version, third.Version+1; got != want {
			t.Errorf("version of the moved Task: got %d, want %d", got, want)
		}

		if got := rows[0].UpdateAt; got != now {
			t.Errorf("updated_at of the moved Task: got %d, want %d", got, now)
		}

		// Only the moved Task changes: the other two keep their `version` and
		// their timestamp, though their Position moved.
		if rows[1].Version != first.Version || rows[2].Version != second.Version {
			t.Errorf("versions of the Tasks that stayed: got %d and %d, want %d and %d",
				rows[1].Version, rows[2].Version, first.Version, second.Version)
		}

		if rows[1].UpdateAt != first.UpdatedAt || rows[2].UpdateAt != second.UpdatedAt {
			t.Errorf("updated_at of the Tasks that stayed: got %d and %d, want %d and %d",
				rows[1].UpdateAt, rows[2].UpdateAt, first.UpdatedAt, second.UpdatedAt)
		}

		// `end`: the Task goes last.
		moved = moveTask(t, a, third.Id, map[string]any{"columnId": todo.Id, "placement": "end"})

		wantColumnOrder(t, a, todo.Id, []string{"Первый", "Второй", "Третий"})

		if got, want := moved.Version, third.Version+2; got != want {
			t.Errorf("version after the second move: got %d, want %d", got, want)
		}

		// `after`: the Task goes right behind the anchor.
		moved = moveTask(t, a, third.Id, map[string]any{
			"columnId": todo.Id, "placement": "after", "afterTaskId": first.Id,
		})

		wantColumnOrder(t, a, todo.Id, []string{"Первый", "Третий", "Второй"})

		if got, want := moved.Version, third.Version+3; got != want {
			t.Errorf("version after the third move: got %d, want %d", got, want)
		}

		// Into another Column at its end: the source Column closes its gap too.
		moved = moveTask(t, a, first.Id, map[string]any{"columnId": doing.Id, "placement": "end"})

		if got, want := moved.ColumnId, doing.Id; got != want {
			t.Errorf("columnId: got %d, want %d", got, want)
		}

		if got, want := moved.Version, first.Version+1; got != want {
			t.Errorf("version of the moved Task: got %d, want %d", got, want)
		}

		wantColumnOrder(t, a, todo.Id, []string{"Третий", "Второй"})
		rows = wantColumnOrder(t, a, doing.Id, []string{"Первый"})

		if rows[0].UpdateAt != now {
			t.Errorf("updated_at of the moved Task: got %d, want %d", rows[0].UpdateAt, now)
		}
	})

	t.Run("no_change", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		todo := board.Columns[0]

		first := newTask(t, a, board, "Первый")
		second := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": todo.Id, "title": "Второй"})

		a.clock.Advance(time.Hour)
		before := columnRows(t, a, todo.Id)

		// The second Task is already right behind the first: nothing to write.
		moved := moveTask(t, a, second.Id, map[string]any{
			"columnId": todo.Id, "placement": "after", "afterTaskId": first.Id,
		})

		if got, want := moved.Version, second.Version; got != want {
			t.Errorf("version: got %d, want the unchanged %d", got, want)
		}

		after := columnRows(t, a, todo.Id)

		for index, row := range after {
			if row != before[index] {
				t.Errorf("Task %d: got %+v, want the unchanged %+v", index, row, before[index])
			}
		}
	})

	t.Run("completion", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		todo, final := board.Columns[0], board.Columns[2]
		cancelled := createColumn(t, a, board.Project.Id, map[string]any{"name": "Отменено", "isFinal": true})

		task := newTask(t, a, board, "Починить кран")

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		// non-Final → Final sets `completedAt` (P-6).
		moved := moveTask(t, a, task.Id, map[string]any{"columnId": final.Id, "placement": "end"})

		if moved.CompletedAt == nil || *moved.CompletedAt != now {
			t.Errorf("completedAt: got %v, want %d", moved.CompletedAt, now)
		}

		if !moved.ColumnIsFinal {
			t.Error("columnIsFinal: got false, want true")
		}

		// Final → Final keeps it.
		a.clock.Advance(time.Hour)

		moved = moveTask(t, a, task.Id, map[string]any{"columnId": cancelled.Id, "placement": "end"})

		if moved.CompletedAt == nil || *moved.CompletedAt != now {
			t.Errorf("completedAt after a Final to Final move: got %v, want the kept %d", moved.CompletedAt, now)
		}

		// Final → non-Final clears it.
		moved = moveTask(t, a, task.Id, map[string]any{"columnId": todo.Id, "placement": "end"})

		if moved.CompletedAt != nil {
			t.Errorf("completedAt: got %d, want null", *moved.CompletedAt)
		}

		if moved.ColumnIsFinal {
			t.Error("columnIsFinal: got true, want false")
		}
	})

	t.Run("errors", func(t *testing.T) {
		a := newTestAPI(t)

		home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		other := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

		todo, doing := home.Columns[0], home.Columns[1]
		task := newTask(t, a, home, "Задача")
		neighbour := createTask(t, a, map[string]any{"projectId": home.Project.Id, "columnId": todo.Id, "title": "Сосед"})
		elsewhere := createTask(t, a, map[string]any{"projectId": home.Project.Id, "columnId": doing.Id, "title": "В работе"})

		// `after` without an anchor id.
		res := moveTaskErr(a, task.Id, map[string]any{"columnId": todo.Id, "placement": "after"})

		wantValidation(t, res, map[string]apigen.FieldCode{"afterTaskId": apigen.FieldCodeRequired})

		// The moved Task and an anchor of another Column are no anchors (A-7).
		for name, anchor := range map[string]int64{"itself": task.Id, "other_column": elsewhere.Id} {
			res := moveTaskErr(a, task.Id, map[string]any{
				"columnId": todo.Id, "placement": "after", "afterTaskId": anchor,
			})

			if res.Status != http.StatusConflict {
				t.Errorf("%s: status %d, want %d (body %q)", name, res.Status, http.StatusConflict, res.Body)

				continue
			}

			if got, want := readProblem(t, res).Code, apigen.ErrorCodeAnchorNotFound; got != want {
				t.Errorf("%s: code %q, want %q", name, got, want)
			}
		}

		// The anchor of the target Column works, so the two answers above are
		// about the anchor and not about the rest of the request.
		moved := moveTask(t, a, task.Id, map[string]any{
			"columnId": todo.Id, "placement": "after", "afterTaskId": neighbour.Id,
		})

		if got, want := moved.Position, int32(1); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}

		// A Column of another Project is the 400 of D6.
		res = moveTaskErr(a, task.Id, map[string]any{"columnId": other.Columns[0].Id, "placement": "end"})

		wantValidation(t, res, map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})

		// An unknown Column and an unknown Task are the 404 of A-7.
		res = moveTaskErr(a, task.Id, map[string]any{"columnId": 999, "placement": "end"})

		wantNotFound(t, res)

		res = moveTaskErr(a, 999, map[string]any{"columnId": todo.Id, "placement": "end"})

		wantNotFound(t, res)

		// An Archived Task cannot be moved (P-13).
		done := a.clock.Now().UnixMilli()
		archivedID := insertTask(t, a.db, taskFixture{
			ProjectID: home.Project.Id, ColumnID: todo.Id, Position: 9, Title: "В архиве",
			CompletedAt: &done, ArchivedAt: &done,
		})

		res = moveTaskErr(a, archivedID, map[string]any{"columnId": doing.Id, "placement": "end"})

		wantConflict(t, res, apigen.ErrorCodeTaskArchived)
	})
}

// twoFinalColumns answers the Board of AC-12: «Готово» at Position 4 and
// «Отменено» at Position 5 are its two Final columns.
func twoFinalColumns(t *testing.T, a *testAPI) apigen.Board {
	t.Helper()

	project := newProject(t, a, map[string]any{"name": "Дом"})
	board := getBoard(t, a, project.Id)
	done := board.Columns[2]

	createColumn(t, a, project.Id, map[string]any{"name": "Бэклог"})
	review := createColumn(t, a, project.Id, map[string]any{"name": "Ревью"})
	createColumn(t, a, project.Id, map[string]any{"name": "Отменено", "isFinal": true})

	res := moveColumn(a, done.Id, map[string]any{"placement": "after", "afterColumnId": review.Id})

	if res.Status != http.StatusOK {
		t.Fatalf("move column %d: status %d, want %d (body %q)", done.Id, res.Status, http.StatusOK, res.Body)
	}

	board = getBoard(t, a, project.Id)

	want := []string{"Сделать", "В работе", "Бэклог", "Ревью", "Готово", "Отменено"}

	if len(board.Columns) != len(want) {
		t.Fatalf("columns: got %d, want %d", len(board.Columns), len(want))
	}

	for index, column := range board.Columns {
		if column.Name != want[index] {
			t.Fatalf("column %d: got %q, want %q", index, column.Name, want[index])
		}

		if index >= 4 && !column.IsFinal {
			t.Fatalf("column %q: got a non-Final column, want a Final one", column.Name)
		}
	}

	return board
}

// TestCompleteTask is AC-12.
func TestCompleteTask(t *testing.T) {
	// Task 053 AC-3: completion keeps the Plan date (P-24 lifecycle).
	t.Run("keeps_the_Plan_date", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Починить кран")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-15"})

		wantPlanDate(t, "completeTask", completeTask(t, a, task.Id).PlanDate, "2026-10-15")
		wantPlanDate(t, "getTask", getTask(t, a, task.Id).PlanDate, "2026-10-15")
	})

	t.Run("leftmost_final_column", func(t *testing.T) {
		a := newTestAPI(t)

		board := twoFinalColumns(t, a)
		task := newTask(t, a, board, "Починить кран")

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		completed := completeTask(t, a, task.Id)

		if got, want := completed.ColumnId, board.Columns[4].Id; got != want {
			t.Errorf("columnId: got %d, want the leftmost Final column %d", got, want)
		}

		if got, want := completed.ColumnName, "Готово"; got != want {
			t.Errorf("columnName: got %q, want %q", got, want)
		}

		if !completed.ColumnIsFinal {
			t.Error("columnIsFinal: got false, want true")
		}

		if completed.CompletedAt == nil || *completed.CompletedAt != now {
			t.Errorf("completedAt: got %v, want %d", completed.CompletedAt, now)
		}

		if got, want := completed.Position, int32(0); got != want {
			t.Errorf("position: got %d, want the end of the Final column %d", got, want)
		}

		if got, want := completed.Version, task.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		// A second Task goes behind the first, and the source Column closes its
		// gap.
		other := createTask(t, a, map[string]any{
			"projectId": board.Project.Id, "columnId": board.Columns[0].Id, "title": "Хлеб",
		})

		second := completeTask(t, a, other.Id)

		if got, want := second.Position, int32(1); got != want {
			t.Errorf("second position: got %d, want %d", got, want)
		}

		wantColumnOrder(t, a, board.Columns[0].Id, []string{})

		// An already Completed Task comes back unchanged (P-6).
		again := completeTask(t, a, task.Id)

		if got, want := again.Version, completed.Version; got != want {
			t.Errorf("version of a Completed Task: got %d, want the unchanged %d", got, want)
		}

		if again.CompletedAt == nil || *again.CompletedAt != now {
			t.Errorf("completedAt: got %v, want the kept %d", again.CompletedAt, now)
		}
	})

	t.Run("no_final_column", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := newTask(t, a, board, "Задача")

		// The Project loses its only Final column.
		updateColumn(t, a, board.Columns[2].Id, map[string]any{"isFinal": false})

		res := a.doRaw(http.MethodPost, completeURL(task.Id), "", nil, nil)

		wantConflict(t, res, apigen.ErrorCodeNoFinalColumn)
	})

	t.Run("archived", func(t *testing.T) {
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

		done := a.clock.Now().UnixMilli()
		archivedID := insertTask(t, a.db, taskFixture{
			ProjectID: board.Project.Id, ColumnID: board.Columns[2].Id, Position: 0, Title: "В архиве",
			CompletedAt: &done, ArchivedAt: &done,
		})

		res := a.doRaw(http.MethodPost, completeURL(archivedID), "", nil, nil)

		wantConflict(t, res, apigen.ErrorCodeTaskArchived)

		// An unknown Task is the 404 of A-7.
		wantNotFound(t, a.doRaw(http.MethodPost, completeURL(999), "", nil, nil))
	})
}

// TestCompleteTaskFinalKind is task 059 AC-2, «Готово» half: completeTask
// targets the leftmost Final column of the kind completion (P-6 phase E, P-8,
// block E/5), and a Project whose Final columns are all of the kind
// cancellation has no Final column for «Готово».
func TestCompleteTaskFinalKind(t *testing.T) {
	t.Run("skips_the_cancellation_column", func(t *testing.T) {
		a := newTestAPI(t)

		k, _, _ := finalKindBoards(t, a)
		cancelled, done := k.Columns[1], k.Columns[2]

		// «Готово» already holds one Task, so the end is Position 1.
		createTask(t, a, map[string]any{"projectId": k.Project.Id, "columnId": done.Id, "title": "Уже сделано"})

		task := newTask(t, a, k, "Починить кран")

		if !task.HasFinalColumn {
			t.Error("hasFinalColumn in K: got false, want true")
		}

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		completed := completeTask(t, a, task.Id)

		if got, want := completed.ColumnName, "Готово"; got != want {
			t.Errorf("columnName: got %q, want %q", got, want)
		}

		if got, want := completed.Position, int32(1); got != want {
			t.Errorf("position: got %d, want the end of «Готово» %d", got, want)
		}

		if completed.CompletedAt == nil || *completed.CompletedAt != now {
			t.Errorf("completedAt: got %v, want %d", completed.CompletedAt, now)
		}

		wantColumnOrder(t, a, cancelled.Id, []string{})

		// A Task in «Отменено» is Completed already and comes back unchanged.
		other := createTask(t, a, map[string]any{"projectId": k.Project.Id, "columnId": cancelled.Id, "title": "Отменено"})
		again := completeTask(t, a, other.Id)

		if again.ColumnId != cancelled.Id || again.Version != other.Version {
			t.Errorf("Completed in «Отменено»: got column %d version %d, want the unchanged %d and %d",
				again.ColumnId, again.Version, cancelled.Id, other.Version)
		}
	})

	t.Run("only_cancellation_is_no_final_column", func(t *testing.T) {
		a := newTestAPI(t)

		_, c, _ := finalKindBoards(t, a)
		task := newTask(t, a, c, "Задача")

		if task.HasFinalColumn {
			t.Error("hasFinalColumn in C: got true, want false")
		}

		if getTask(t, a, task.Id).HasFinalColumn {
			t.Error("getTask hasFinalColumn in C: got true, want false")
		}

		wantConflict(t, a.doRaw(http.MethodPost, completeURL(task.Id), "", nil, nil), apigen.ErrorCodeNoFinalColumn)

		if row := readTask(t, a.db, task.Id); row.ColumnID != c.Columns[0].Id || row.CompletedAt.Valid || row.Version != task.Version {
			t.Errorf("the refused complete changed the Task: %+v", row)
		}
	})
}

// TestMoveTaskFinalKind is task 059 AC-2, Completed half: both kinds make a
// Task Completed alike (ADR 0002, P-6 phase E), so a move into a cancellation
// column completes the Task, «В архив» takes it and its Recurrence makes its
// one copy (P-27, F-10 (a)).
func TestMoveTaskFinalKind(t *testing.T) {
	t.Run("completed_and_archived", func(t *testing.T) {
		a := newTestAPI(t)

		k, _, _ := finalKindBoards(t, a)
		cancelled := k.Columns[1]

		task := newTask(t, a, k, "Отменить подписку")

		a.clock.Advance(time.Minute)
		now := a.clock.Now().UnixMilli()

		moved := moveTask(t, a, task.Id, map[string]any{"columnId": cancelled.Id, "placement": "end"})

		if moved.CompletedAt == nil || *moved.CompletedAt != now {
			t.Errorf("completedAt: got %v, want %d", moved.CompletedAt, now)
		}

		if !moved.ColumnIsFinal {
			t.Error("columnIsFinal: got false, want true")
		}

		archived := archivedTask(t, a, task.Id)

		if archived.ArchivedAt == nil {
			t.Error("archivedAt: got nil, want set")
		}
	})

	t.Run("recurrence_copy", func(t *testing.T) {
		a := newTestAPI(t)

		k, _, _ := finalKindBoards(t, a)
		source := recurringTask(t, a, k, k.Columns[0], "Полить цветы")

		moveTask(t, a, source.Id, map[string]any{"columnId": k.Columns[1].Id, "placement": "end"})

		wantCopies(t, a, source, 1, "move into «Отменено»")
	})
}
