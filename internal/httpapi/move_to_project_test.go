// move_to_project_test.go proves moveTaskToProject over the real router (AC-1 to
// AC-6): the Task at the end of the chosen Column of another Project with dense
// Positions in both Columns, the Completed state of P-6, the Time entries and
// Attachments that travel with it, the move inside its own Project, the 404/409
// and 400 answers of the contract, and the Overdue badges of the two Projects.
package httpapi_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// moveToProjectURL is the path of the move of one Task to another Project (A-7).
func moveToProjectURL(taskID int64) string {
	return taskURL(taskID) + "/move-to-project"
}

// moveToProject sends one move to another Project and answers the raw response.
func moveToProject(a *testAPI, taskID int64, body map[string]any) apiResponse {
	return a.do(http.MethodPost, moveToProjectURL(taskID), body)
}

// movedToProject sends one move and answers the Task of the 200.
func movedToProject(t *testing.T, a *testAPI, taskID int64, body map[string]any) apigen.Task {
	t.Helper()

	res := moveToProject(a, taskID, body)

	if res.Status != http.StatusOK {
		t.Fatalf("move task %d to another project: status %d, want %d (body %q)",
			taskID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// insertAttachmentRow writes one Attachment row the way 017 does, without a file:
// the move reads rows only (P-11).
func insertAttachmentRow(t *testing.T, a *testAPI, taskID int64, fileName string) int64 {
	t.Helper()

	result, err := a.db.ExecContext(t.Context(),
		`INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
		 VALUES (?, ?, 'image/png', 'png', 1, 1, 1, 1)`, taskID, fileName)
	if err != nil {
		t.Fatalf("insert attachment %q: %v", fileName, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("insert attachment %q: last id: %v", fileName, err)
	}

	return id
}

// wantPositions proves the dense Positions 0..n-1 of one Column (P-5,
// data-model.md Conventions), in the Board order of the project's Columns.
func wantPositions(t *testing.T, a *testAPI, projectID, columnID int64, want []int64) {
	t.Helper()

	res := a.do(http.MethodGet, "/api/v1/projects/"+strconv.FormatInt(projectID, 10)+"/board", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get board %d: status %d, want %d (body %q)", projectID, res.Status, http.StatusOK, res.Body)
	}

	got := []int64{}

	for _, card := range decodeJSON[apigen.Board](t, res).Cards {
		if card.ColumnId == columnID {
			got = append(got, int64(card.Position))
		}
	}

	if len(got) != len(want) {
		t.Fatalf("column %d positions: got %v, want %v", columnID, got, want)
	}

	for index, position := range want {
		if got[index] != position {
			t.Fatalf("column %d positions: got %v, want %v", columnID, got, want)
		}
	}
}

// TestMoveTaskToProject is AC-1 to AC-6.
func TestMoveTaskToProject(t *testing.T) {
	// Task 053 AC-3: moving to another Project keeps the Plan date (P-24
	// lifecycle).
	t.Run("keeps_the_Plan_date", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		task := newTask(t, a, home, "Покрасить забор")
		task = updatedTask(t, a, task.Id, map[string]any{"version": task.Version, "planDate": "2026-10-15"})

		moved := movedToProject(t, a, task.Id, map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[1].Id})

		wantPlanDate(t, "moveTaskToProject", moved.PlanDate, "2026-10-15")
	})

	t.Run("moves_to_end_of_target_column", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		// Project A: «Сделать» holds X at Position 0 and Y at Position 1.
		x := newTask(t, a, home, "Первый")
		y := newTask(t, a, home, "Второй")

		// Project B holds two Tasks in «Сделать»: the Task lands after them.
		newTask(t, a, work, "Чужой первый")
		newTask(t, a, work, "Чужой второй")

		target := work.Columns[0]

		moved := movedToProject(t, a, x.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  target.Id,
		})

		switch {
		case moved.ProjectId != work.Project.Id:
			t.Errorf("projectId: got %d, want %d", moved.ProjectId, work.Project.Id)
		case moved.ProjectName != "Работа":
			t.Errorf("projectName: got %q, want %q", moved.ProjectName, "Работа")
		case moved.ColumnId != target.Id:
			t.Errorf("columnId: got %d, want %d", moved.ColumnId, target.Id)
		case moved.ColumnName != target.Name:
			t.Errorf("columnName: got %q, want %q", moved.ColumnName, target.Name)
		case moved.ColumnIsFinal:
			t.Error("columnIsFinal: got true, want false")
		case moved.Position != 2:
			t.Errorf("position: got %d, want 2", moved.Position)
		case moved.Version != 2:
			t.Errorf("version: got %d, want 2", moved.Version)
		case moved.Title != "Первый":
			t.Errorf("title: got %q, want %q", moved.Title, "Первый")
		}

		// The gap in the source Column closes; the Task that shifted keeps its
		// `version` (api/openapi.yaml Task.version).
		if got := readTask(t, a.db, y.Id); got.Position != 0 || got.Version != 1 {
			t.Errorf("task Y: got position %d version %d, want 0 and 1", got.Position, got.Version)
		}

		wantPositions(t, a, home.Project.Id, home.Columns[0].Id, []int64{0})
		wantPositions(t, a, work.Project.Id, target.Id, []int64{0, 1, 2})

		// The source Board lacks the Task, the target Board lists it last.
		if got := len(getBoard(t, a, home.Project.Id).Cards); got != 1 {
			t.Errorf("board Дом: got %d cards, want 1", got)
		}

		cards := getBoard(t, a, work.Project.Id).Cards
		if last := cards[len(cards)-1]; last.Id != x.Id || last.Position != 2 {
			t.Errorf("board Работа: got last card %d at position %d, want %d at 2",
				last.Id, last.Position, x.Id)
		}
	})

	t.Run("completion_follows_p6", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		now := a.clock.Now().UnixMilli()

		// non-Final to Final sets `completedAt` to the moment of the move and
		// leaves `archivedAt` NULL.
		toFinal := newTask(t, a, home, "В финал")
		moved := movedToProject(t, a, toFinal.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[2].Id,
		})

		if moved.CompletedAt == nil || *moved.CompletedAt != now {
			t.Errorf("non-Final to Final: completedAt got %v, want %d", moved.CompletedAt, now)
		}

		// Final to Final keeps the old `completedAt`.
		a.clock.Advance(time.Hour)

		stillDone := movedToProject(t, a, toFinal.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[2].Id,
		})

		if stillDone.CompletedAt == nil || *stillDone.CompletedAt != now {
			t.Errorf("Final to Final: completedAt got %v, want the unchanged %d", stillDone.CompletedAt, now)
		}

		// Final to non-Final clears it.
		backToDoing := movedToProject(t, a, toFinal.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[1].Id,
		})

		if backToDoing.CompletedAt != nil {
			t.Errorf("Final to non-Final: completedAt got %d, want NULL", *backToDoing.CompletedAt)
		}

		// non-Final to non-Final keeps NULL.
		plain := newTask(t, a, home, "Без финала")
		stayed := movedToProject(t, a, plain.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[1].Id,
		})

		if stayed.CompletedAt != nil {
			t.Errorf("non-Final to non-Final: completedAt got %d, want NULL", *stayed.CompletedAt)
		}

		// The Deadline and the Estimate travel unchanged (Contracts → API).
		withFields := deadlineTask(t, a, home, "Со сроком", "2026-10-20", "14:30")
		estimated := updatedTask(t, a, withFields.Id, map[string]any{
			"version":         withFields.Version,
			"estimateMinutes": 90,
		})

		carried := movedToProject(t, a, estimated.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[0].Id,
		})

		switch {
		case carried.DeadlineDate == nil || *carried.DeadlineDate != "2026-10-20":
			t.Errorf("deadlineDate: got %v, want 2026-10-20", carried.DeadlineDate)
		case carried.DeadlineTime == nil || *carried.DeadlineTime != "14:30":
			t.Errorf("deadlineTime: got %v, want 14:30", carried.DeadlineTime)
		case carried.EstimateMinutes == nil || *carried.EstimateMinutes != 90:
			t.Errorf("estimateMinutes: got %v, want 90", carried.EstimateMinutes)
		}
	})

	t.Run("time_entries_and_attachments_move_with_task", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		task := newTask(t, a, home, "С записями")
		postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 30})
		attachmentID := insertAttachmentRow(t, a, task.Id, "кран.png")

		moved := movedToProject(t, a, task.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[0].Id,
		})

		// The rows keep their `task_id`, so the counts of the Task stay (P-11).
		switch {
		case moved.TimeEntryCount != 1 || moved.SpentMinutes != 30:
			t.Errorf("time entries: got %d entries and %d minutes, want 1 and 30",
				moved.TimeEntryCount, moved.SpentMinutes)
		case moved.AttachmentCount != 1:
			t.Errorf("attachmentCount: got %d, want 1", moved.AttachmentCount)
		}

		entries, _ := listTimeEntries(t, a, task.Id)
		if len(entries) != 1 || entries[0].Minutes != 30 {
			t.Errorf("listTimeEntries: got %v, want one entry of 30 minutes", entries)
		}

		res := a.do(http.MethodGet, attachmentsURL(task.Id), nil)

		if res.Status != http.StatusOK {
			t.Fatalf("list attachments: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		items := decodeJSON[[]apigen.Attachment](t, res)
		if len(items) != 1 || items[0].Id != attachmentID || items[0].TaskId != task.Id {
			t.Errorf("listAttachments: got %v, want the Attachment %d of task %d",
				items, attachmentID, task.Id)
		}
	})

	t.Run("same_project_moves_to_end", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")

		todo := home.Columns[0]
		doing := home.Columns[1]

		// «Сделать» holds the first Task at Position 0 and the second at 1.
		first := newTask(t, a, home, "Первый")
		second := newTask(t, a, home, "Второй")

		// Another Column of the Task's own Project: the target is empty, so the
		// Task takes the first place there.
		moved := movedToProject(t, a, first.Id, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  doing.Id,
		})

		if moved.ProjectId != home.Project.Id || moved.ColumnId != doing.Id || moved.Position != 0 {
			t.Errorf("own Project, other Column: got project %d column %d position %d, want %d %d 0",
				moved.ProjectId, moved.ColumnId, moved.Position, home.Project.Id, doing.Id)
		}

		// The source Column keeps dense Positions and the Task that shifted up
		// keeps its `version` (api/openapi.yaml Task.version).
		wantPositions(t, a, home.Project.Id, todo.Id, []int64{0})
		if got := readTask(t, a.db, second.Id); got.Position != 0 || got.Version != 1 {
			t.Errorf("task Y: got position %d version %d, want 0 and 1", got.Position, got.Version)
		}

		// Its own Column, with two Tasks already there: the Task goes last, so
		// the Positions stay dense 0..1 (data-model.md Conventions).
		secondDoing := createTask(t, a, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  doing.Id,
			"title":     "В работе второй",
		})

		stayed := movedToProject(t, a, first.Id, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  doing.Id,
		})

		if stayed.Position != 1 {
			t.Errorf("own Column with one other row: got position %d, want 1", stayed.Position)
		}

		wantPositions(t, a, home.Project.Id, doing.Id, []int64{0, 1})

		// A third Task of the Column, then the Task moves to its own Column
		// again: it goes last and the gap it leaves closes behind it.
		thirdDoing := createTask(t, a, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  doing.Id,
			"title":     "В работе третий",
		})

		last := movedToProject(t, a, first.Id, map[string]any{
			"projectId": home.Project.Id,
			"columnId":  doing.Id,
		})

		if last.Position != 2 {
			t.Errorf("own Column with two other rows: got position %d, want 2", last.Position)
		}

		wantPositions(t, a, home.Project.Id, doing.Id, []int64{0, 1, 2})

		// `version` grows with every move of this Task and no other Task moves.
		if got := readTask(t, a.db, first.Id).Version; got != 4 {
			t.Errorf("version after three moves: got %d, want 4", got)
		}

		for _, other := range []int64{second.Id, secondDoing.Id, thirdDoing.Id} {
			if got := readTask(t, a.db, other); got.Version != 1 {
				t.Errorf("untouched Task %d: got version %d, want 1", other, got.Version)
			}
		}
	})

	t.Run("archived_task_gives_409", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		now := a.clock.Now().UnixMilli()
		archived := insertTask(t, a.db, taskFixture{
			ProjectID:   home.Project.Id,
			ColumnID:    home.Columns[2].Id,
			Position:    0,
			Title:       "В архиве",
			CompletedAt: &now,
			ArchivedAt:  &now,
		})

		res := moveToProject(a, archived, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[0].Id,
		})

		wantConflict(t, res, apigen.ErrorCodeTaskArchived)

		// Nothing moved.
		if got := readTask(t, a.db, archived); got.ColumnID != home.Columns[2].Id || got.Version != 1 {
			t.Errorf("archived Task: got column %d version %d, want %d and 1",
				got.ColumnID, got.Version, home.Columns[2].Id)
		}
	})

	t.Run("errors", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")
		other := newBoardProject(t, a, "Ремонт")

		task := newTask(t, a, home, "Обычная")

		body := map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[0].Id}

		t.Run("unknown_task", func(t *testing.T) {
			wantNotFound(t, moveToProject(a, 9999, body))
		})

		t.Run("unknown_project", func(t *testing.T) {
			wantNotFound(t, moveToProject(a, task.Id, map[string]any{
				"projectId": 9999,
				"columnId":  work.Columns[0].Id,
			}))
		})

		t.Run("unknown_column", func(t *testing.T) {
			wantNotFound(t, moveToProject(a, task.Id, map[string]any{
				"projectId": work.Project.Id,
				"columnId":  9999,
			}))
		})

		// A Column of a third Project: the 400 `errors.columnId` of the contract.
		t.Run("foreign_column", func(t *testing.T) {
			wantValidation(t, moveToProject(a, task.Id, map[string]any{
				"projectId": work.Project.Id,
				"columnId":  other.Columns[0].Id,
			}), map[string]apigen.FieldCode{"columnId": apigen.FieldCodeInvalidFormat})
		})

		// The 006 request validator answers a body without `columnId`.
		t.Run("missing_column", func(t *testing.T) {
			wantValidation(t, moveToProject(a, task.Id, map[string]any{
				"projectId": work.Project.Id,
			}), map[string]apigen.FieldCode{"columnId": apigen.FieldCodeRequired})
		})

		// No rejected request changed the Task.
		if got := readTask(t, a.db, task.Id); got.ColumnID != home.Columns[0].Id || got.Version != 1 {
			t.Errorf("Task after the rejected requests: got column %d version %d, want %d and 1",
				got.ColumnID, got.Version, home.Columns[0].Id)
		}
	})

	t.Run("overdue_counts_follow_task", func(t *testing.T) {
		a := newTestAPI(t)

		home := newBoardProject(t, a, "Дом")
		work := newBoardProject(t, a, "Работа")

		// The fake clock stands at 2026-10-14T08:00:00Z, so a Deadline of the
		// 13th is Overdue (P-7).
		overdue := deadlineTask(t, a, home, "Просроченная", "2026-10-13", "")

		wantOverdueCounts(t, a, map[int64]int32{home.Project.Id: 1, work.Project.Id: 0})

		movedToProject(t, a, overdue.Id, map[string]any{
			"projectId": work.Project.Id,
			"columnId":  work.Columns[0].Id,
		})

		wantOverdueCounts(t, a, map[int64]int32{home.Project.Id: 0, work.Project.Id: 1})
	})
}
