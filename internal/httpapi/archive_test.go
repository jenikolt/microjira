// archive_test.go proves the Archive of P-13 over the real router (AC-1 to
// AC-7): the archive and restore of one Task, the archive-all of a Final column,
// the paged Archive list with its search and its cursor, and every answer of the
// contract — 404, 409 and 400. The Tasks go through createTask, so `search_text`
// is the real column of 013 (A-13).
package httpapi_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// archiveTaskURL is the path of the archive of one Task (A-7).
func archiveTaskURL(taskID int64) string {
	return taskURL(taskID) + "/archive"
}

// restoreTaskURL is the path of the restore of one Task (A-7).
func restoreTaskURL(taskID int64) string {
	return taskURL(taskID) + "/restore"
}

// archiveAllURL is the path of the archive-all of one Column (A-7).
func archiveAllURL(columnID int64) string {
	return columnURL(columnID) + "/archive-all"
}

// archivePath is the path of the Archive of one Project (A-7).
func archivePath(projectID int64) string {
	return projectURL(projectID) + "/archive"
}

// finalColumnOf answers the Final column of a Board; P-2 gives every new Project
// the Column «Готово» as its Final one.
func finalColumnOf(t *testing.T, board apigen.Board) apigen.Column {
	t.Helper()

	for _, column := range board.Columns {
		if column.IsFinal {
			return column
		}
	}

	t.Fatalf("board %q holds no Final column", board.Project.Name)

	return apigen.Column{}
}

// completedTask creates one Completed Task: a Task created in a Final column is
// Completed at once (P-6).
func completedTask(t *testing.T, a *testAPI, board apigen.Board, title string) apigen.Task {
	t.Helper()

	return createTask(t, a, map[string]any{
		"projectId": board.Project.Id,
		"columnId":  finalColumnOf(t, board).Id,
		"title":     title,
	})
}

// sendArchiveTask sends POST /tasks/{taskId}/archive and answers the raw
// response.
func sendArchiveTask(a *testAPI, taskID int64) apiResponse {
	return a.do(http.MethodPost, archiveTaskURL(taskID), nil)
}

// archivedTask archives one Task and answers the Task of the 200.
func archivedTask(t *testing.T, a *testAPI, taskID int64) apigen.Task {
	t.Helper()

	res := sendArchiveTask(a, taskID)

	if res.Status != http.StatusOK {
		t.Fatalf("archive task %d: status %d, want %d (body %q)", taskID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// restoredTask restores one Task and answers the Task of the 200.
func restoredTask(t *testing.T, a *testAPI, taskID int64) apigen.Task {
	t.Helper()

	res := a.do(http.MethodPost, restoreTaskURL(taskID), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("restore task %d: status %d, want %d (body %q)", taskID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Task](t, res)
}

// sendArchiveAll sends POST /columns/{columnId}/archive-all and answers the raw
// response.
func sendArchiveAll(a *testAPI, columnID int64) apiResponse {
	return a.do(http.MethodPost, archiveAllURL(columnID), nil)
}

// wantArchivedCount proves the 200 of archiveColumn and its count.
func wantArchivedCount(t *testing.T, res apiResponse, count int32) {
	t.Helper()

	if res.Status != http.StatusOK {
		t.Fatalf("archive column: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if got := decodeJSON[apigen.ArchiveColumnResult](t, res).ArchivedCount; got != count {
		t.Errorf("archivedCount: got %d, want %d (body %q)", got, count, res.Body)
	}
}

// sendListArchive sends one Archive request and answers the raw response.
func sendListArchive(a *testAPI, projectID int64, query url.Values) apiResponse {
	path := archivePath(projectID)

	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	return a.do(http.MethodGet, path, nil)
}

// archivePageOf reads one page of the Archive of a Project; any status but 200
// fails the test.
func archivePageOf(t *testing.T, a *testAPI, projectID int64, query url.Values) (apigen.ArchivePage, apiResponse) {
	t.Helper()

	res := sendListArchive(a, projectID, query)

	if res.Status != http.StatusOK {
		t.Fatalf("list archive of project %d: status %d, want %d (body %q)",
			projectID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.ArchivePage](t, res), res
}

// archiveIDs answers the ids of one page in its order.
func archiveIDs(page apigen.ArchivePage) []int64 {
	ids := make([]int64, 0, len(page.Items))

	for _, item := range page.Items {
		ids = append(ids, item.Id)
	}

	return ids
}

// wantArchiveIDs proves the ids of one page in the order of the contract.
func wantArchiveIDs(t *testing.T, page apigen.ArchivePage, want ...int64) {
	t.Helper()

	got := archiveIDs(page)

	if len(got) != len(want) {
		t.Fatalf("archive ids: got %v, want %v", got, want)
	}

	for index, id := range want {
		if got[index] != id {
			t.Fatalf("archive ids: got %v, want %v", got, want)
		}
	}
}

// insertAttachmentRow writes one attachments row of a Task without a file: the
// Archive list only counts the rows (P-13, 017's schema).
func insertAttachmentRow(t *testing.T, a *testAPI, taskID int64) {
	t.Helper()

	const insert = `INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
		VALUES (?, 'a.png', 'image/png', 'png', 1, 1, 1, 1)`

	if _, err := a.db.ExecContext(t.Context(), insert, taskID); err != nil {
		t.Fatalf("insert attachment of task %d: %v", taskID, err)
	}
}

// wantTaskArchivedAt proves the stored `archived_at` of one Task.
func wantTaskArchivedAt(t *testing.T, a *testAPI, taskID int64, want int64) {
	t.Helper()

	if got := readTask(t, a.db, taskID).ArchivedAt; !got.Valid || got.Int64 != want {
		t.Errorf("task %d archived_at: got %v, want %d", taskID, got, want)
	}
}

// TestArchiveTask is AC-1 and AC-2.
func TestArchiveTask(t *testing.T) {
	t.Run("archives_completed_task", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		final := finalColumnOf(t, board)

		completedTask(t, a, board, "Заменить лампочку в коридоре")
		target := completedTask(t, a, board, "Вызвать мастера по стиральной машине")

		// The search of P-12 finds the Completed Task before it is Archived.
		wantIDs(t, searchTaskIDs(t, a, board.Project.Id, "мастера"), target.Id)

		before := readTask(t, a.db, target.Id)

		a.clock.Advance(time.Hour)
		now := a.clock.Now().UnixMilli()

		task := archivedTask(t, a, target.Id)

		if task.ArchivedAt == nil || *task.ArchivedAt != now {
			t.Errorf("archivedAt: got %v, want %d", task.ArchivedAt, now)
		}

		if task.CompletedAt == nil {
			t.Error("completedAt: got null, want the Completed moment")
		}

		if got, want := task.Version, before.Version+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		if got := readTask(t, a.db, target.Id); got.Position != before.Position {
			t.Errorf("position: got %d, want %d (the Position never changes)", got.Position, before.Position)
		}

		// The Board no longer lists the Card and its Column counts it Archived.
		board = getBoard(t, a, board.Project.Id)

		for _, card := range board.Cards {
			if card.Id == target.Id {
				t.Errorf("board still lists the Archived Task %d", target.Id)
			}
		}

		for _, column := range board.Columns {
			if column.Id != final.Id {
				continue
			}

			if got, want := column.ArchivedCount, int32(1); got != want {
				t.Errorf("column archivedCount: got %d, want %d", got, want)
			}

			if got, want := column.TaskCount, int32(1); got != want {
				t.Errorf("column taskCount: got %d, want %d", got, want)
			}
		}

		// The Board search never answers an Archived Task (P-12, P-13), while
		// the Task itself still opens read-only (P-13).
		if got := searchTaskIDs(t, a, board.Project.Id, "мастера"); len(got) != 0 {
			t.Errorf("search after archive: got %v, want no id", got)
		}

		read := getTask(t, a, target.Id)

		if read.ArchivedAt == nil || *read.ArchivedAt != now {
			t.Errorf("getTask archivedAt: got %v, want %d", read.ArchivedAt, now)
		}
	})

	t.Run("not_completed_gives_409", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		// A Task of the non-Final Column «Сделать» is not Completed (P-6).
		task := newTask(t, a, board, "Разобрать балкон")
		before := readTask(t, a.db, task.Id)

		wantConflict(t, sendArchiveTask(a, task.Id), apigen.ErrorCodeTaskNotCompleted)

		if got := readTask(t, a.db, task.Id); got.ArchivedAt.Valid || got.Version != before.Version {
			t.Errorf("row after the 409: got %+v, want an unchanged row", got)
		}
	})

	t.Run("already_archived_is_unchanged", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		target := completedTask(t, a, board, "Вызвать мастера по стиральной машине")

		first := archivedTask(t, a, target.Id)

		// A later clock would show up in `archivedAt` and `updatedAt` if the
		// second call wrote anything (P-13).
		a.clock.Advance(2 * time.Hour)

		second := archivedTask(t, a, target.Id)

		if second.ArchivedAt == nil || first.ArchivedAt == nil || *second.ArchivedAt != *first.ArchivedAt {
			t.Errorf("archivedAt: got %v, want %v", second.ArchivedAt, first.ArchivedAt)
		}

		if second.Version != first.Version {
			t.Errorf("version: got %d, want %d", second.Version, first.Version)
		}

		if second.UpdatedAt != first.UpdatedAt {
			t.Errorf("updatedAt: got %d, want %d", second.UpdatedAt, first.UpdatedAt)
		}
	})

	t.Run("unknown_task_gives_404", func(t *testing.T) {
		a := newTestAPI(t)

		wantNotFound(t, sendArchiveTask(a, 4242))
	})
}

// TestRestoreTask is AC-3.
func TestRestoreTask(t *testing.T) {
	t.Run("moves_to_end_of_column", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		final := finalColumnOf(t, board)

		// Three Completed Tasks at Positions 0, 1 and 2; the first one is
		// Archived at Position 0 (P-13).
		first := completedTask(t, a, board, "Вызвать мастера по стиральной машине")
		second := completedTask(t, a, board, "Заменить лампочку в коридоре")
		third := completedTask(t, a, board, "Постирать шторы")

		target := archivedTask(t, a, first.Id)
		versions := map[int64]int64{
			target.Id: readTask(t, a.db, target.Id).Version,
			second.Id: readTask(t, a.db, second.Id).Version,
			third.Id:  readTask(t, a.db, third.Id).Version,
		}

		if got := readTask(t, a.db, target.Id).Position; got != 0 {
			t.Fatalf("archived position: got %d, want 0", got)
		}

		restored := restoredTask(t, a, target.Id)

		if restored.ArchivedAt != nil {
			t.Errorf("archivedAt: got %v, want null", restored.ArchivedAt)
		}

		if restored.CompletedAt == nil || target.CompletedAt == nil || *restored.CompletedAt != *target.CompletedAt {
			t.Errorf("completedAt: got %v, want %v (a restore keeps it, P-6)", restored.CompletedAt, target.CompletedAt)
		}

		if got, want := restored.Version, versions[target.Id]+1; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		wantColumnPositions(t, a, map[int64]int64{second.Id: 0, third.Id: 1, target.Id: 2})

		// The shifted Tasks keep their `version` (P-13).
		for _, id := range []int64{second.Id, third.Id} {
			if got := readTask(t, a.db, id).Version; got != versions[id] {
				t.Errorf("task %d version after the shift: got %d, want %d", id, got, versions[id])
			}
		}

		if got, want := restored.Position, int32(2); got != want {
			t.Errorf("position: got %d, want %d", got, want)
		}

		// The Column still counts its Tasks as Completed (P-6).
		board = getBoard(t, a, board.Project.Id)

		for _, column := range board.Columns {
			if column.Id == final.Id && column.ArchivedCount != 0 {
				t.Errorf("column archivedCount: got %d, want 0", column.ArchivedCount)
			}
		}
	})

	t.Run("not_archived_is_unchanged", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		task := completedTask(t, a, board, "Заменить лампочку в коридоре")
		before := readTask(t, a.db, task.Id)

		a.clock.Advance(time.Hour)

		restored := restoredTask(t, a, task.Id)

		if restored.Version != task.Version {
			t.Errorf("version: got %d, want %d", restored.Version, task.Version)
		}

		if restored.UpdatedAt != task.UpdatedAt {
			t.Errorf("updatedAt: got %d, want %d", restored.UpdatedAt, task.UpdatedAt)
		}

		if got := readTask(t, a.db, task.Id); got.Position != before.Position {
			t.Errorf("position: got %d, want %d", got.Position, before.Position)
		}
	})

	t.Run("unknown_task_gives_404", func(t *testing.T) {
		a := newTestAPI(t)

		wantNotFound(t, a.do(http.MethodPost, restoreTaskURL(4242), nil))
	})
}

// wantColumnPositions proves the Position every named Task of one Column holds.
func wantColumnPositions(t *testing.T, a *testAPI, want map[int64]int64) {
	t.Helper()

	for id, position := range want {
		if got := readTask(t, a.db, id).Position; got != position {
			t.Errorf("task %d position: got %d, want %d", id, got, position)
		}
	}
}

// TestArchiveColumn is AC-4.
func TestArchiveColumn(t *testing.T) {
	t.Run("archives_all_non_archived_tasks", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		final := finalColumnOf(t, board)

		first := completedTask(t, a, board, "Заменить лампочку в коридоре")
		second := completedTask(t, a, board, "Постирать шторы")
		third := completedTask(t, a, board, "Вызвать мастера по стиральной машине")

		// One Task is already Archived at an earlier moment: it keeps it.
		a.clock.Advance(time.Hour)
		earlier := a.clock.Now().UnixMilli()

		archivedTask(t, a, third.Id)

		version := readTask(t, a.db, third.Id).Version

		a.clock.Advance(time.Hour)
		now := a.clock.Now().UnixMilli()

		wantArchivedCount(t, sendArchiveAll(a, final.Id), 2)

		for _, id := range []int64{first.Id, second.Id} {
			wantTaskArchivedAt(t, a, id, now)
		}

		wantTaskArchivedAt(t, a, third.Id, earlier)

		if got := readTask(t, a.db, third.Id).Version; got != version {
			t.Errorf("already Archived task version: got %d, want %d", got, version)
		}

		// A second call has nothing left to archive.
		wantArchivedCount(t, sendArchiveAll(a, final.Id), 0)
	})

	t.Run("non_final_gives_409", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		wantConflict(t, sendArchiveAll(a, board.Columns[0].Id), apigen.ErrorCodeColumnNotFinal)
	})

	t.Run("empty_final_column_gives_zero", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Работа")

		wantArchivedCount(t, sendArchiveAll(a, finalColumnOf(t, board).Id), 0)
	})

	t.Run("unknown_column_gives_404", func(t *testing.T) {
		a := newTestAPI(t)

		wantNotFound(t, sendArchiveAll(a, 4242))
	})
}

// TestListArchive is AC-5, AC-6 and AC-7.
func TestListArchive(t *testing.T) {
	t.Run("order_and_fields", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		first := completedTask(t, a, board, "Вызвать мастера по стиральной машине")
		second := completedTask(t, a, board, "Постирать шторы")
		third := completedTask(t, a, board, "Заменить лампочку в коридоре")

		// The derived fields of the oldest row: two Time entries and one
		// Attachment (P-9, P-11). They go in while the Task is still on the
		// Board — an Archived Task is read-only.
		postTimeEntry(t, a, first.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})
		postTimeEntry(t, a, first.Id, map[string]any{"workDate": "2026-10-13", "minutes": 60})
		insertAttachmentRow(t, a, first.Id)

		// One Task archived on its own, then two in one archive-all: the two
		// share an `archivedAt`, so the id decides their order (P-13).
		a.clock.Advance(time.Hour)
		newest := a.clock.Now().UnixMilli()

		archivedTask(t, a, first.Id)

		a.clock.Advance(time.Hour)
		latest := a.clock.Now().UnixMilli()

		wantArchivedCount(t, sendArchiveAll(a, finalColumnOf(t, board).Id), 2)

		// An Archived Task of another Project never appears.
		other := newBoardProject(t, a, "Работа")
		foreign := completedTask(t, a, other, "Согласовать отпуск")
		archivedTask(t, a, foreign.Id)

		page, _ := archivePageOf(t, a, board.Project.Id, nil)
		wantArchiveIDs(t, page, third.Id, second.Id, first.Id)

		if page.NextCursor != nil {
			t.Errorf("nextCursor: got %q, want null", *page.NextCursor)
		}

		oldest := page.Items[2]

		if got, want := oldest.Title, "Вызвать мастера по стиральной машине"; got != want {
			t.Errorf("title: got %q, want %q", got, want)
		}

		if got, want := oldest.ArchivedAt, newest; got != want {
			t.Errorf("archivedAt: got %d, want %d", got, want)
		}

		if oldest.CompletedAt == 0 {
			t.Error("completedAt: got 0, want the Completed moment")
		}

		if got, want := oldest.SpentMinutes, int32(90); got != want {
			t.Errorf("spentMinutes: got %d, want %d", got, want)
		}

		if got, want := oldest.TimeEntryCount, int32(2); got != want {
			t.Errorf("timeEntryCount: got %d, want %d", got, want)
		}

		if got, want := oldest.AttachmentCount, int32(1); got != want {
			t.Errorf("attachmentCount: got %d, want %d", got, want)
		}

		for _, item := range page.Items[:2] {
			if item.ArchivedAt != latest {
				t.Errorf("task %d archivedAt: got %d, want %d", item.Id, item.ArchivedAt, latest)
			}
		}

		for _, item := range page.Items {
			if item.Id == foreign.Id {
				t.Errorf("the Archive of «Дом» holds the Task %d of another Project", foreign.Id)
			}
		}
	})

	t.Run("empty_archive_returns_empty_items", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Ремонт")

		page, res := archivePageOf(t, a, board.Project.Id, nil)

		if len(page.Items) != 0 {
			t.Errorf("items: got %v, want none", archiveIDs(page))
		}

		if page.NextCursor != nil {
			t.Errorf("nextCursor: got %q, want null", *page.NextCursor)
		}

		// A-7: the list is `[]`, never `null`.
		if body := string(res.Body); !strings.Contains(body, `"items":[]`) {
			t.Errorf("body: got %q, want an empty items array", body)
		}
	})

	t.Run("pages_without_gaps_or_repeats", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		final := finalColumnOf(t, board)

		titles := []string{"Задача 1", "Задача 2", "Задача 3", "Задача 4", "Задача 5"}
		want := make([]int64, 0, len(titles))

		for _, title := range titles {
			want = append(want, completedTask(t, a, board, title).Id)
		}

		// One archive-all gives all five the same `archivedAt` (P-13).
		a.clock.Advance(time.Hour)

		wantArchivedCount(t, sendArchiveAll(a, final.Id), int32(len(titles)))

		var (
			got     []int64
			cursor  *string
			pageNum int
		)

		for {
			query := url.Values{"limit": {"2"}}
			if cursor != nil {
				query.Set("cursor", *cursor)
			}

			page, _ := archivePageOf(t, a, board.Project.Id, query)
			pageNum++

			if pageNum > 4 {
				t.Fatal("paging did not end after four pages")
			}

			got = append(got, archiveIDs(page)...)
			cursor = page.NextCursor

			if cursor == nil {
				if len(page.Items) != 1 {
					t.Errorf("last page: got %d rows, want 1", len(page.Items))
				}

				break
			}

			if len(page.Items) != 2 {
				t.Errorf("page %d: got %d rows, want 2", pageNum, len(page.Items))
			}
		}

		// `archived_at` desc, then id desc: the five ids in reverse order.
		for index := range want {
			if got[index] != want[len(want)-1-index] {
				t.Fatalf("paged ids: got %v, want the reverse of %v", got, want)
			}
		}
	})

	t.Run("search_filters_like_board_search", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")
		final := finalColumnOf(t, board)

		yolka := completedTask(t, a, board, "елка")
		percent := completedTask(t, a, board, "a%b")
		literal := completedTask(t, a, board, "a1b")

		a.clock.Advance(time.Hour)

		wantArchivedCount(t, sendArchiveAll(a, final.Id), 3)

		// «Ё» equals «е» (P-12, A-13).
		page, _ := archivePageOf(t, a, board.Project.Id, url.Values{"q": {"ЁЛКА"}})
		wantArchiveIDs(t, page, yolka.Id)

		// `%` and `_` of a query are literal (A-13).
		page, _ = archivePageOf(t, a, board.Project.Id, url.Values{"q": {"a%b"}})
		wantArchiveIDs(t, page, percent.Id)

		if literal.Id == percent.Id {
			t.Fatal("the two LIKE probes are the same Task")
		}
	})

	t.Run("invalid_cursor_gives_400", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		for _, cursor := range []string{"xyz", "", "MTIz", "MTIzOjQ1Njp4", "MDox"} {
			res := sendListArchive(a, board.Project.Id, url.Values{"cursor": {cursor}})

			if res.Status != http.StatusBadRequest {
				t.Errorf("cursor %q: status %d, want %d (body %q)", cursor, res.Status, http.StatusBadRequest, res.Body)

				continue
			}

			wantValidation(t, res, map[string]apigen.FieldCode{"cursor": apigen.FieldCodeInvalidFormat})
		}
	})

	t.Run("limit_out_of_range_gives_400", func(t *testing.T) {
		a := newTestAPI(t)
		board := newBoardProject(t, a, "Дом")

		res := sendListArchive(a, board.Project.Id, url.Values{"limit": {"0"}})

		if res.Status != http.StatusBadRequest {
			t.Fatalf("limit=0: status %d, want %d (body %q)", res.Status, http.StatusBadRequest, res.Body)
		}

		wantValidation(t, res, map[string]apigen.FieldCode{"limit": apigen.FieldCodeOutOfRange})
	})

	t.Run("unknown_project_gives_404", func(t *testing.T) {
		a := newTestAPI(t)

		wantNotFound(t, sendListArchive(a, 4242, nil))
	})
}
