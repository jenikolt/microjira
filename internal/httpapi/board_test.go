// board_test.go proves getBoard over the real router (AC-2): the Columns of a
// Project by Position with their counts, the Cards of the non-Archived Tasks by
// Column Position and then Task Position, the derived counts of a Task without
// Time entries or Attachments and the 404 of an unknown Project.
package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"microjira/internal/apigen"
)

// boardURL is the path of one Project's Board (A-7).
func boardURL(projectID int64) string {
	return projectURL(projectID) + "/board"
}

// getBoard reads the Board of one Project through the API (P-3) and fails the
// test on anything but 200.
func getBoard(t *testing.T, a *testAPI, projectID int64) apigen.Board {
	t.Helper()

	res := a.do(http.MethodGet, boardURL(projectID), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get board of project %d: status %d, want %d (body %q)", projectID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Board](t, res)
}

// TestGetBoard is AC-2.
func TestGetBoard(t *testing.T) {
	t.Run("unknown_project", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodGet, boardURL(99), nil)

		if res.Status != http.StatusNotFound {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusNotFound, res.Body)
		}

		if got, want := readProblem(t, res).Code, apigen.ErrorCodeNotFound; got != want {
			t.Errorf("code: got %q, want %q", got, want)
		}
	})

	t.Run("new_project", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})

		res := a.do(http.MethodGet, boardURL(project.Id), nil)

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		// A Project without a Task answers `cards: []`, never `null` (A-7).
		if !strings.Contains(string(res.Body), `"cards":[]`) {
			t.Errorf("body: got %q, want an empty cards array", res.Body)
		}

		board := decodeJSON[apigen.Board](t, res)

		if got, want := board.Project.Id, project.Id; got != want {
			t.Errorf("project.id: got %d, want %d", got, want)
		}

		if got, want := board.Project.OverdueCount, int32(0); got != want {
			t.Errorf("project.overdueCount: got %d, want %d", got, want)
		}

		if got, want := len(board.Columns), 3; got != want {
			t.Fatalf("columns: got %d, want %d", got, want)
		}

		for index, column := range board.Columns {
			if got := column.Position; got != int32(index) {
				t.Errorf("column %d position: got %d, want %d", index, got, index)
			}

			if got := column.TaskCount; got != 0 {
				t.Errorf("column %q taskCount: got %d, want 0", column.Name, got)
			}

			if got := column.ArchivedCount; got != 0 {
				t.Errorf("column %q archivedCount: got %d, want 0", column.Name, got)
			}
		}

		if got, want := board.Columns[2].IsFinal, true; got != want {
			t.Errorf("the third Column isFinal: got %v, want %v", got, want)
		}

		if board.Cards == nil {
			t.Error("cards: got null, want []")
		}

		if got := len(board.Cards); got != 0 {
			t.Errorf("cards: got %d, want 0", got)
		}
	})

	t.Run("columns_and_cards", func(t *testing.T) {
		a := newTestAPI(t)

		project := newProject(t, a, map[string]any{"name": "Дом"})
		empty := getBoard(t, a, project.Id)

		done := a.clock.Now().UnixMilli()
		todoID := empty.Columns[0].Id
		doingID := empty.Columns[1].Id
		finalID := empty.Columns[2].Id

		// The Tasks are inserted out of order and with a gap: the Board orders
		// them by Position, not by insertion (P-5). The Archived Task counts in
		// its Column and is never a Card (P-13).
		insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: todoID, Position: 3, Title: "Позже"})
		insertTask(t, a.db, taskFixture{
			ProjectID: project.Id, ColumnID: todoID, Position: 0, Title: "В архиве",
			CompletedAt: &done, ArchivedAt: &done,
		})
		insertTask(t, a.db, taskFixture{ProjectID: project.Id, ColumnID: doingID, Position: 0, Title: "В работе"})
		insertTask(t, a.db, taskFixture{
			ProjectID: project.Id, ColumnID: finalID, Position: 0, Title: "Сделано", CompletedAt: &done,
		})

		board := getBoard(t, a, project.Id)

		wantTitles := []string{"Позже", "В работе", "Сделано"}
		wantColumns := []int64{todoID, doingID, finalID}

		if got := len(board.Cards); got != len(wantTitles) {
			t.Fatalf("cards: got %d, want %d", got, len(wantTitles))
		}

		for index, card := range board.Cards {
			if got := card.Title; got != wantTitles[index] {
				t.Errorf("card %d title: got %q, want %q", index, got, wantTitles[index])
			}

			if got := card.ColumnId; got != wantColumns[index] {
				t.Errorf("card %d columnId: got %d, want %d", index, got, wantColumns[index])
			}

			if got := card.ProjectId; got != project.Id {
				t.Errorf("card %d projectId: got %d, want %d", index, got, project.Id)
			}

			if got := card.Version; got != 1 {
				t.Errorf("card %d version: got %d, want 1", index, got)
			}

			if card.SpentMinutes != 0 || card.AttachmentCount != 0 || card.TimeEntryCount != 0 {
				t.Errorf("card %d derived counts: got %d/%d/%d, want 0/0/0",
					index, card.SpentMinutes, card.AttachmentCount, card.TimeEntryCount)
			}

			if card.Muted {
				t.Errorf("card %d muted: got true, want false", index)
			}

			if card.EstimateMinutes != nil || card.DeadlineDate != nil || card.DeadlineAt != nil {
				t.Errorf("card %d: got an Estimate or a Deadline, want none", index)
			}

			if card.ChecklistTotal != 0 || card.ChecklistDone != 0 {
				t.Errorf("card %d checklist: got %d/%d, want 0/0", index, card.ChecklistDone, card.ChecklistTotal)
			}
		}

		if got, want := board.Cards[0].Position, int32(3); got != want {
			t.Errorf("card 0 position: got %d, want %d", got, want)
		}

		if got, want := board.Cards[2].CompletedAt, &done; got == nil || *got != *want {
			t.Errorf("card 2 completedAt: got %v, want %d", got, done)
		}

		wantCounts := [][2]int32{{1, 1}, {1, 0}, {1, 0}}

		for index, column := range board.Columns {
			if index >= len(wantCounts) || column.TaskCount != wantCounts[index][0] || column.ArchivedCount != wantCounts[index][1] {
				t.Errorf("column %d counts: got %d/%d, want %d/%d",
					index, column.TaskCount, column.ArchivedCount, wantCounts[index][0], wantCounts[index][1])
			}
		}
	})

	t.Run("column_of_another_project", func(t *testing.T) {
		a := newTestAPI(t)

		first := newProject(t, a, map[string]any{"name": "Дом"})
		second := newProject(t, a, map[string]any{"name": "Работа"})

		firstBoard := getBoard(t, a, first.Id)

		insertTask(t, a.db, taskFixture{
			ProjectID: first.Id, ColumnID: firstBoard.Columns[0].Id, Position: 0, Title: "Дом",
		})

		board := getBoard(t, a, second.Id)

		if got := len(board.Cards); got != 0 {
			t.Errorf("cards of the second Project: got %d, want 0", got)
		}
	})
}

// TestGetBoardTags is task 052 AC-6: every Card carries its Tag ids in name
// order and its effective Importance (P-4, P-23); a Card without a Tag answers
// `tagIds: []` and `normal`. The Tags of all Cards come from one query per
// Board (ListProjectTaskTags in GetBoard).
func TestGetBoardTags(t *testing.T) {
	a := newTestAPI(t)

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	other := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	garden := newTag(t, a, "дача")
	house := createTag(t, a, map[string]any{"name": "дом", "defaultImportance": "high"})
	work := createTag(t, a, map[string]any{"name": "работа", "defaultImportance": "low"})

	tagged := newTask(t, a, board, "Покрасить забор")
	tagged = updatedTask(t, a, tagged.Id, map[string]any{"version": tagged.Version, "tagIds": []int64{house.Id, garden.Id}})

	own := newTask(t, a, board, "Своя важность")
	updatedTask(t, a, own.Id, map[string]any{"version": own.Version, "importance": "low", "tagIds": []int64{house.Id}})

	plain := newTask(t, a, board, "Без тегов")

	// A Task of another Project with Tags stays off this Board.
	foreign := newTask(t, a, other, "Отчёт")
	updatedTask(t, a, foreign.Id, map[string]any{"version": foreign.Version, "tagIds": []int64{work.Id}})

	res := a.do(http.MethodGet, boardURL(board.Project.Id), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get board: status %d (body %q)", res.Status, res.Body)
	}

	got := decodeJSON[apigen.Board](t, res)

	card := cardOf(t, got, tagged.Id)
	wantIDList(t, "tagged tagIds", card.TagIds, garden.Id, house.Id)

	if card.EffectiveImportance != tagged.EffectiveImportance || card.EffectiveImportance != apigen.ImportanceHigh {
		t.Errorf("tagged effectiveImportance: got %q, want the Task's %q (high)", card.EffectiveImportance, tagged.EffectiveImportance)
	}

	if card := cardOf(t, got, own.Id); card.EffectiveImportance != apigen.ImportanceLow {
		t.Errorf("own effectiveImportance: got %q, want low (the Task value wins)", card.EffectiveImportance)
	}

	card = cardOf(t, got, plain.Id)
	wantIDList(t, "plain tagIds", card.TagIds)

	if card.EffectiveImportance != apigen.ImportanceNormal {
		t.Errorf("plain effectiveImportance: got %q, want normal", card.EffectiveImportance)
	}

	// The wire carries `[]`, never `null`, for a Card without a Tag.
	var raw struct {
		Cards []map[string]json.RawMessage `json:"cards"`
	}

	if err := json.Unmarshal(res.Body, &raw); err != nil {
		t.Fatalf("decode %q: %v", res.Body, err)
	}

	for _, card := range raw.Cards {
		if string(card["id"]) == strconv.FormatInt(plain.Id, 10) {
			if got := string(card["tagIds"]); got != "[]" {
				t.Errorf("plain tagIds on the wire: got %s, want []", got)
			}

			if got := string(card["effectiveImportance"]); got != `"normal"` {
				t.Errorf("plain effectiveImportance on the wire: got %s, want \"normal\"", got)
			}
		}
	}

	if card := cardOf(t, getBoard(t, a, other.Project.Id), foreign.Id); card.EffectiveImportance != apigen.ImportanceLow {
		t.Errorf("foreign effectiveImportance: got %q, want low", card.EffectiveImportance)
	}
}
