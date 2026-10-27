// recurrence_test.go proves the Recurrence copy of task 057 (P-27): exactly one
// copy on every completion path (AC-5) and what the copy carries and where it
// goes (AC-6), over the real router.
package httpapi_test

import (
	"bytes"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// copiesOf answers the ids of the Recurrence copies of one Task: the other
// Tasks with its Title (every test gives its Tasks distinct Titles).
func copiesOf(t *testing.T, a *testAPI, source apigen.Task) []int64 {
	t.Helper()

	rows, err := a.db.QueryContext(t.Context(),
		`SELECT id FROM tasks WHERE title = ? AND id <> ? ORDER BY id`, source.Title, source.Id)
	if err != nil {
		t.Fatalf("list copies of %q: %v", source.Title, err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close rows: %v", err)
		}
	}()

	var ids []int64

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan copy: %v", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("list copies of %q: %v", source.Title, err)
	}

	return ids
}

// wantCopies proves the number of copies of one Task and answers them.
func wantCopies(t *testing.T, a *testAPI, source apigen.Task, want int, what string) []int64 {
	t.Helper()

	ids := copiesOf(t, a, source)

	if len(ids) != want {
		t.Errorf("%s: %d copies of %q, want %d", what, len(ids), source.Title, want)
	}

	return ids
}

// recurringTask creates one Task in a Column with a Deadline and the rule
// «Каждый день».
func recurringTask(t *testing.T, a *testAPI, board apigen.Board, column apigen.Column, title string) apigen.Task {
	t.Helper()

	task := createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": column.Id, "title": title})

	return updatedTask(t, a, task.Id, map[string]any{
		"version": task.Version, "deadlineDate": "2026-10-20", "recurrence": recurrenceRule("daily", nil, nil),
	})
}

// plainTask creates one Task without a Recurrence in a Column.
func plainTask(t *testing.T, a *testAPI, board apigen.Board, column apigen.Column, title string) apigen.Task {
	t.Helper()

	return createTask(t, a, map[string]any{"projectId": board.Project.Id, "columnId": column.Id, "title": title})
}

// wantAtEnd proves a Task sits at the last Position of a Column.
func wantAtEnd(t *testing.T, a *testAPI, id int64, column apigen.Column, what string) {
	t.Helper()

	row := readTask(t, a.db, id)

	var count int64

	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM tasks WHERE column_id = ?`, column.Id).Scan(&count); err != nil {
		t.Fatalf("count column %d: %v", column.Id, err)
	}

	if row.ColumnID != column.Id || row.Position != count-1 {
		t.Errorf("%s: column %d position %d, want column %d (%q) position %d",
			what, row.ColumnID, row.Position, column.Id, column.Name, count-1)
	}
}

// TestRecurrenceCopyPaths is AC-5 of task 057, API paths.
func TestRecurrenceCopyPaths(t *testing.T) {
	t.Run("moveTask", func(t *testing.T) {
		a := newTestAPI(t)
		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		todo, done := board.Columns[0], board.Columns[2]

		task := recurringTask(t, a, board, todo, "Полить цветы")
		plain := plainTask(t, a, board, todo, "Вынести мусор")

		moveTask(t, a, task.Id, map[string]any{"columnId": done.Id, "placement": "end"})
		moveTask(t, a, plain.Id, map[string]any{"columnId": done.Id, "placement": "end"})

		ids := wantCopies(t, a, task, 1, "moveTask into Готово")
		wantCopies(t, a, plain, 0, "moveTask of a Task without a Recurrence")

		if len(ids) == 1 {
			wantAtEnd(t, a, ids[0], todo, "the copy")
		}

		// Leaving the Final column and completing again makes no second copy.
		moveTask(t, a, task.Id, map[string]any{"columnId": todo.Id, "placement": "start"})
		moveTask(t, a, task.Id, map[string]any{"columnId": done.Id, "placement": "end"})
		wantCopies(t, a, task, 1, "the second completion")

		// A move between two Final columns is no completion.
		canceled := createColumn(t, a, board.Project.Id, map[string]any{"name": "Отменено", "isFinal": true})
		final := recurringTask(t, a, board, done, "Сдать показания")
		moveTask(t, a, final.Id, map[string]any{"columnId": canceled.Id, "placement": "end"})
		wantCopies(t, a, final, 0, "a create in Готово and a move Готово → Отменено")
	})

	t.Run("completeTask", func(t *testing.T) {
		a := newTestAPI(t)
		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

		task := recurringTask(t, a, board, board.Columns[1], "Полить цветы")
		plain := plainTask(t, a, board, board.Columns[1], "Вынести мусор")

		completeTask(t, a, task.Id)
		completeTask(t, a, plain.Id)
		completeTask(t, a, task.Id)

		ids := wantCopies(t, a, task, 1, "completeTask twice")
		wantCopies(t, a, plain, 0, "completeTask of a Task without a Recurrence")

		if len(ids) == 1 {
			wantAtEnd(t, a, ids[0], board.Columns[0], "the copy")
		}

		moveTask(t, a, task.Id, map[string]any{"columnId": board.Columns[0].Id, "placement": "end"})
		completeTask(t, a, task.Id)
		wantCopies(t, a, task, 1, "completeTask after leaving Готово")
	})

	t.Run("moveTaskToProject", func(t *testing.T) {
		a := newTestAPI(t)
		home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		work := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

		task := recurringTask(t, a, home, home.Columns[0], "Полить цветы")
		plain := plainTask(t, a, home, home.Columns[0], "Вынести мусор")

		movedToProject(t, a, task.Id, map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[2].Id})
		movedToProject(t, a, plain.Id, map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[2].Id})

		ids := wantCopies(t, a, task, 1, "moveTaskToProject into Готово")
		wantCopies(t, a, plain, 0, "moveTaskToProject of a Task without a Recurrence")

		if len(ids) == 1 {
			wantAtEnd(t, a, ids[0], work.Columns[0], "the copy, in the new Project")
		}

		// Final to Final across Projects is no completion.
		movedToProject(t, a, task.Id, map[string]any{"projectId": home.Project.Id, "columnId": home.Columns[2].Id})
		wantCopies(t, a, task, 1, "a move between two Final columns")
	})

	t.Run("updateColumn", func(t *testing.T) {
		a := newTestAPI(t)
		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		doing := board.Columns[1]

		task := recurringTask(t, a, board, doing, "Полить цветы")
		plain := plainTask(t, a, board, doing, "Вынести мусор")

		updateColumn(t, a, doing.Id, map[string]any{"isFinal": true})

		ids := wantCopies(t, a, task, 1, "updateColumn isFinal true")
		wantCopies(t, a, plain, 0, "updateColumn of a Task without a Recurrence")

		if len(ids) == 1 {
			wantAtEnd(t, a, ids[0], board.Columns[0], "the copy")
		}

		updateColumn(t, a, doing.Id, map[string]any{"isFinal": false})
		updateColumn(t, a, doing.Id, map[string]any{"isFinal": true})
		wantCopies(t, a, task, 1, "the flag cleared and set again")
	})

	t.Run("updateColumn of the Column at Position 0", func(t *testing.T) {
		a := newTestAPI(t)
		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		todo := board.Columns[0]

		task := recurringTask(t, a, board, todo, "Полить цветы")

		updateColumn(t, a, todo.Id, map[string]any{"isFinal": true})

		ids := wantCopies(t, a, task, 1, "updateColumn isFinal true")
		if len(ids) != 1 {
			return
		}

		// The copy lands in the Column that is Final now: created Completed,
		// it makes no copy itself.
		wantAtEnd(t, a, ids[0], todo, "the copy")

		if row := readTask(t, a.db, ids[0]); !row.CompletedAt.Valid {
			t.Error("the copy in a Final column: completedAt null, want set")
		}
	})

	t.Run("deleteColumn", func(t *testing.T) {
		a := newTestAPI(t)
		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		doing, done := board.Columns[1], board.Columns[2]

		task := recurringTask(t, a, board, doing, "Полить цветы")
		plain := plainTask(t, a, board, doing, "Вынести мусор")

		wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(doing.Id, &done.Id), nil))

		ids := wantCopies(t, a, task, 1, "deleteColumn into Готово")
		wantCopies(t, a, plain, 0, "deleteColumn of a Task without a Recurrence")

		if len(ids) == 1 {
			wantAtEnd(t, a, ids[0], board.Columns[0], "the copy")
		}
	})

	// The copy never goes into the Column being deleted: the first remaining
	// Column by Position takes it (tasks.column_id has no cascade).
	for _, tc := range []struct {
		name string
		pool bool
	}{
		{"deleteColumn of the Pool column", true},
		{"deleteColumn of the Column at Position 0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestAPI(t)
			board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
			todo, doing, done := board.Columns[0], board.Columns[1], board.Columns[2]

			if tc.pool {
				updateColumn(t, a, todo.Id, map[string]any{"isPool": true})
			}

			task := recurringTask(t, a, board, todo, "Полить цветы")

			wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(todo.Id, &done.Id), nil))

			ids := wantCopies(t, a, task, 1, "deleteColumn into Готово")
			if len(ids) == 1 {
				wantAtEnd(t, a, ids[0], doing, "the copy")
			}

			var left int64

			if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM tasks WHERE column_id = ?`, todo.Id).Scan(&left); err != nil {
				t.Fatalf("count deleted column: %v", err)
			}

			if left != 0 {
				t.Errorf("Tasks in the deleted Column: got %d, want 0", left)
			}
		})
	}
}

// contentTask builds the source Task of AC-6 in «Сделать» of a fresh «Дом»: one
// Attachment shown by Description B, Tags [дом], Importance high, Estimate 60,
// Muted, Plan date today, 2 Time entries, the rule `weekdays` [1, 4] and the
// Deadline Thu 2026-10-15 18:00 (Europe/Moscow). It answers the Board, the Task
// and the Attachment.
func contentTask(t *testing.T, a *testAPI, title string, pool bool) (apigen.Board, apigen.Task, apigen.Attachment, apigen.Tag) {
	t.Helper()

	setTimeZone(t, a, "Europe/Moscow")

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

	if pool {
		updateColumn(t, a, board.Columns[1].Id, map[string]any{"isPool": true})
		board = getBoard(t, a, board.Project.Id)
	}

	home := createTag(t, a, map[string]any{"name": "дом"})
	task := newTask(t, a, board, title)
	attachment := uploadPNG(t, a, task.Id, "кран.png")

	description := "Капает кран на кухне, нужен новый картридж 35 мм.\n\n" +
		"- [x] Купить картридж\n- [ ] Перекрыть воду\n- [ ] Заменить картридж\n\n" +
		"![кран.png](/api/v1/attachments/" + strconv.FormatInt(attachment.Id, 10) + ")"

	task = updatedTask(t, a, task.Id, map[string]any{
		"version":         getTask(t, a, task.Id).Version,
		"description":     description,
		"tagIds":          []int64{home.Id},
		"importance":      "high",
		"estimateMinutes": 60,
		"muted":           true,
		"planDate":        "2026-10-14",
		"deadlineDate":    "2026-10-15",
		"deadlineTime":    "18:00",
		"recurrence":      recurrenceRule("weekdays", []int{1, 4}, nil),
	})

	postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 30})
	postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-14", "minutes": 15})

	return board, getTask(t, a, task.Id), attachment, home
}

// TestRecurrenceCopyContent is AC-6 of task 057.
func TestRecurrenceCopyContent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		pool   bool
		target int
	}{
		{"pool column", true, 1},
		{"column at position 0", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestAPI(t)
			board, source, attachment, home := contentTask(t, a, "Починить кран на кухне", tc.pool)

			completed := completeTask(t, a, source.Id)

			if got, want := completed.Version, source.Version+1; got != want {
				t.Errorf("source version: got %d, want %d", got, want)
			}

			var copiedAt sql.NullInt64

			if err := a.db.QueryRowContext(t.Context(),
				`SELECT recurrence_copied_at FROM tasks WHERE id = ?`, source.Id).Scan(&copiedAt); err != nil {
				t.Fatalf("read recurrence_copied_at: %v", err)
			}

			if !copiedAt.Valid || copiedAt.Int64 != testNow.UnixMilli() {
				t.Errorf("recurrence_copied_at: got %v, want %d", copiedAt, testNow.UnixMilli())
			}

			ids := wantCopies(t, a, source, 1, "completeTask")
			if len(ids) != 1 {
				return
			}

			copied := getTask(t, a, ids[0])

			wantAtEnd(t, a, copied.Id, board.Columns[tc.target], "the copy")
			wantCopyFields(t, a, copied, attachment, home)
		})
	}

	t.Run("a failed file copy rolls the completion back", func(t *testing.T) {
		a := newTestAPI(t)
		_, source, attachment, _ := contentTask(t, a, "Починить кран на кухне", false)

		if err := os.Remove(attachmentFile(a, source.Id, attachment.Id, "png")); err != nil {
			t.Fatalf("remove the source file: %v", err)
		}

		res := a.doRaw(http.MethodPost, completeURL(source.Id), "", nil, nil)
		if res.Status != http.StatusInternalServerError {
			t.Fatalf("completeTask: status %d, want 500 (body %q)", res.Status, res.Body)
		}

		if row := readTask(t, a.db, source.Id); row.CompletedAt.Valid || row.Version != source.Version {
			t.Errorf("source after the rollback: completedAt %v, version %d; want null, %d", row.CompletedAt, row.Version, source.Version)
		}

		wantCopies(t, a, source, 0, "the rolled back completion")

		entries, err := os.ReadDir(filepath.Join(a.dataDir, "attachments"))
		if err != nil {
			t.Fatalf("read attachments dir: %v", err)
		}

		if len(entries) != 1 || entries[0].Name() != strconv.FormatInt(source.Id, 10) {
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				names = append(names, entry.Name())
			}

			t.Errorf("attachment dirs after the rollback: got %v, want only the source's", names)
		}
	})
}

// wantCopyFields proves the fields of the AC-6 copy: what P-27 carries and
// what it leaves out.
func wantCopyFields(t *testing.T, a *testAPI, copied apigen.Task, sourceAttachment apigen.Attachment, home apigen.Tag) {
	t.Helper()

	var copyAttachment int64

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT id FROM attachments WHERE task_id = ?`, copied.Id).Scan(&copyAttachment); err != nil {
		t.Fatalf("read the copied attachment: %v", err)
	}

	wantDescription := "Капает кран на кухне, нужен новый картридж 35 мм.\n\n" +
		"- [ ] Купить картридж\n- [ ] Перекрыть воду\n- [ ] Заменить картридж\n\n" +
		"![кран.png](/api/v1/attachments/" + strconv.FormatInt(copyAttachment, 10) + ")"

	if copied.Title != "Починить кран на кухне" || copied.Description != wantDescription {
		t.Errorf("title and description:\n got %q %q\nwant %q %q", copied.Title, copied.Description, "Починить кран на кухне", wantDescription)
	}

	if copied.ChecklistTotal != 3 || copied.ChecklistDone != 0 || copied.AttachmentCount != 1 {
		t.Errorf("checklist and attachments: got %d/%d, %d; want 3/0, 1", copied.ChecklistDone, copied.ChecklistTotal, copied.AttachmentCount)
	}

	source, err := os.ReadFile(attachmentFile(a, sourceAttachment.TaskId, sourceAttachment.Id, "png"))
	if err != nil {
		t.Fatalf("read source file: %v", err)
	}

	copiedFile, err := os.ReadFile(attachmentFile(a, copied.Id, copyAttachment, "png"))
	if err != nil {
		t.Fatalf("read copied file: %v", err)
	}

	if !bytes.Equal(source, copiedFile) {
		t.Error("the copied file holds other bytes than the source")
	}

	if len(copied.TagIds) != 1 || copied.TagIds[0] != home.Id {
		t.Errorf("tagIds: got %v, want [%d]", copied.TagIds, home.Id)
	}

	if copied.Importance == nil || *copied.Importance != apigen.ImportanceHigh {
		t.Errorf("importance: got %v, want high", copied.Importance)
	}

	if copied.EstimateMinutes == nil || *copied.EstimateMinutes != 60 || !copied.Muted {
		t.Errorf("estimate and muted: got %v, %v; want 60, true", copied.EstimateMinutes, copied.Muted)
	}

	if r := copied.Recurrence; r == nil || r.Kind != apigen.RecurrenceKindWeekdays || len(r.Weekdays) != 2 ||
		r.Weekdays[0] != 1 || r.Weekdays[1] != 4 || r.IntervalDays != nil {
		t.Errorf("recurrence: got %+v, want weekdays [1 4]", copied.Recurrence)
	}

	if copied.DeadlineDate == nil || *copied.DeadlineDate != "2026-10-19" ||
		copied.DeadlineTime == nil || *copied.DeadlineTime != "18:00" {
		t.Errorf("deadline: got %v %v, want 2026-10-19 18:00", copied.DeadlineDate, copied.DeadlineTime)
	}

	// 18:00 in Europe/Moscow is 15:00 UTC.
	wantDeadlineAt(t, copied, time.Date(2026, 10, 19, 15, 0, 0, 0, time.UTC))

	if copied.TimeEntryCount != 0 || copied.SpentMinutes != 0 || copied.PlanDate != nil {
		t.Errorf("time entries and plan date: got %d entries, %d min, %v; want 0, 0, null",
			copied.TimeEntryCount, copied.SpentMinutes, copied.PlanDate)
	}

	if copied.Version != 1 || copied.CompletedAt != nil || copied.CreatedAt != testNow.UnixMilli() {
		t.Errorf("version, completedAt, createdAt: got %d, %v, %d; want 1, null, %d",
			copied.Version, copied.CompletedAt, copied.CreatedAt, testNow.UnixMilli())
	}

	if !strings.Contains(readStoredTask(t, a, copied.Id).SearchText, "картридж") {
		t.Error("search_text of the copy misses the Description")
	}
}
