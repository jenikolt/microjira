// timesheet_test.go proves getTimesheet (AC-1 to AC-6) over the real router: the
// default week in the Owner time zone, the seven days with their totals, the
// order inside one day, the Project filter, the fields an entry carries and the
// `week` parameter of the contract (P-7, P-9).
package httpapi_test

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// week42 is the week of brief 10.4: Mon 12 – Sun 18 October 2026.
var week42 = [7]string{
	"2026-10-12", "2026-10-13", "2026-10-14", "2026-10-15",
	"2026-10-16", "2026-10-17", "2026-10-18",
}

// timesheetPath builds the path of the Timesheet of one week, with the Project
// filter of one test (A-7).
func timesheetPath(week string, projectID *int64) string {
	query := url.Values{}

	if week != "" {
		query.Set("week", week)
	}

	if projectID != nil {
		query.Set("projectId", strconv.FormatInt(*projectID, 10))
	}

	if len(query) == 0 {
		return "/api/v1/timesheet"
	}

	return "/api/v1/timesheet?" + query.Encode()
}

// getTimesheet reads one week and answers the sheet with the whole response, so
// a test can read the raw body as well.
func getTimesheet(t *testing.T, a *testAPI, week string, projectID *int64) (apigen.Timesheet, apiResponse) {
	t.Helper()

	res := a.do(http.MethodGet, timesheetPath(week, projectID), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get timesheet %q: status %d, want %d (body %q)", week, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Timesheet](t, res), res
}

// wantWeek proves the week and its seven dates, Monday first.
func wantWeek(t *testing.T, sheet apigen.Timesheet, week string, days [7]string) {
	t.Helper()

	if got := sheet.Week; got != week {
		t.Errorf("week: got %q, want %q", got, week)
	}

	if got, want := sheet.From, days[0]; got != want {
		t.Errorf("from: got %q, want %q", got, want)
	}

	if got, want := sheet.To, days[6]; got != want {
		t.Errorf("to: got %q, want %q", got, want)
	}

	if got := len(sheet.Days); got != 7 {
		t.Fatalf("days: got %d, want 7", got)
	}

	for index, date := range days {
		if got := sheet.Days[index].Date; got != date {
			t.Errorf("days[%d].date: got %q, want %q", index, got, date)
		}
	}
}

// wantTotals proves the total of every day and the week total of the sheet.
func wantTotals(t *testing.T, sheet apigen.Timesheet, days [7]int32, total int32) {
	t.Helper()

	for index, want := range days {
		if got := sheet.Days[index].TotalMinutes; got != want {
			t.Errorf("days[%d].totalMinutes: got %d, want %d", index, got, want)
		}
	}

	if got := sheet.TotalMinutes; got != total {
		t.Errorf("totalMinutes: got %d, want %d", got, total)
	}
}

// wantEntries proves the entries of one day by their notes, in order.
func wantEntries(t *testing.T, sheet apigen.Timesheet, index int, notes ...string) {
	t.Helper()

	entries := sheet.Days[index].Entries

	if len(entries) != len(notes) {
		t.Fatalf("days[%d]: got %d entries, want %d (%v)", index, len(entries), len(notes), entries)
	}

	for position, note := range notes {
		if got := entries[position].Note; got != note {
			t.Errorf("days[%d].entries[%d].note: got %q, want %q", index, position, got, note)
		}
	}
}

// newBoards creates the three Projects of brief 10.4 and answers their Boards by
// name, so a test can reach the Columns of each.
func newBoards(t *testing.T, a *testAPI) map[string]apigen.Board {
	t.Helper()

	projects := []struct{ name, color string }{
		{"Дом", "teal"},
		{"Работа", "blue"},
		{"Ремонт", "orange"},
	}

	boards := make(map[string]apigen.Board, len(projects))

	for _, project := range projects {
		created := newProject(t, a, map[string]any{"name": project.name, "color": project.color})
		boards[project.name] = getBoard(t, a, created.Id)
	}

	return boards
}

// timesheetFixture is one Time entry of the brief 10.4 week.
type timesheetFixture struct {
	project string
	title   string
	date    string
	minutes int
	note    string
}

// week42Fixture is the Table of brief 10.4 plus one entry on Sunday 11 October
// and one on Monday 19 October, which belong to the weeks 41 and 43 (P-9).
var week42Fixture = []timesheetFixture{
	{"Дом", "Заменить лампочку в коридоре", "2026-10-12", 10, ""},
	{"Работа", "Обновить презентацию для клиента", "2026-10-12", 120, ""},
	{"Ремонт", "Покрасить стены в спальне", "2026-10-12", 180, "Первый слой"},
	{"Работа", "Написать ТЗ на лендинг", "2026-10-13", 45, "Структура"},
	{"Работа", "Подготовить отчёт за квартал", "2026-10-13", 120, "Собрал данные"},
	{"Работа", "Обновить презентацию для клиента", "2026-10-13", 60, "Правки"},
	{"Дом", "Починить кран на кухне", "2026-10-14", 30, "Купил картридж"},
	{"Работа", "Подготовить отчёт за квартал", "2026-10-14", 90, "Черновик"},
	{"Дом", "Заменить лампочку в коридоре", "2026-10-11", 15, ""},
	{"Дом", "Заменить лампочку в коридоре", "2026-10-19", 25, ""},
}

// createWeek42 writes the brief 10.4 rows through the API and answers the Task
// ids by "Project/Title".
func createWeek42(t *testing.T, a *testAPI) map[string]apigen.Board {
	t.Helper()

	boards := newBoards(t, a)
	tasks := map[string]int64{}

	for _, row := range week42Fixture {
		key := row.project + "/" + row.title

		taskID, ok := tasks[key]
		if !ok {
			taskID = newTask(t, a, boards[row.project], row.title).Id
			tasks[key] = taskID
		}

		postTimeEntry(t, a, taskID, map[string]any{
			"workDate": row.date,
			"minutes":  row.minutes,
			"note":     row.note,
		})
	}

	return boards
}

// TestGetTimesheet is AC-1 to AC-6 of P-9.
func TestGetTimesheet(t *testing.T) {
	t.Run("default_week_in_owner_time_zone", func(t *testing.T) {
		// AC-1: 21:30 UTC on Sunday 18 October is already Monday the 19th in
		// Moscow, so the default week is 43 there and 42 in UTC (A-9).
		moscow := newTestAPI(t)
		setTimeZone(t, moscow, "Europe/Moscow")
		moscow.clock.Set(time.Date(2026, 10, 18, 21, 30, 0, 0, time.UTC))

		sheet, _ := getTimesheet(t, moscow, "", nil)

		wantWeek(t, sheet, "2026-W43", [7]string{
			"2026-10-19", "2026-10-20", "2026-10-21", "2026-10-22",
			"2026-10-23", "2026-10-24", "2026-10-25",
		})
		wantTotals(t, sheet, [7]int32{}, 0)

		utc := newTestAPI(t)
		utc.clock.Set(time.Date(2026, 10, 18, 21, 30, 0, 0, time.UTC))

		sheet, _ = getTimesheet(t, utc, "", nil)

		wantWeek(t, sheet, "2026-W42", week42)
	})

	t.Run("seven_days_with_totals", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		// The 19 October entry needs a clock that is already past it in the
		// Owner time zone (P-9: a Time entry is never in the future).
		a.clock.Set(time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC))

		createWeek42(t, a)

		sheet, res := getTimesheet(t, a, "2026-W42", nil)

		wantWeek(t, sheet, "2026-W42", week42)
		wantTotals(t, sheet, [7]int32{310, 225, 120, 0, 0, 0, 0}, 655)

		// The rows of each day are the Table rows of brief 10.4, in that order;
		// the entries of 11 and 19 October are in another week (P-9).
		wantEntries(t, sheet, 0, "", "", "Первый слой")
		wantEntries(t, sheet, 1, "Структура", "Собрал данные", "Правки")
		wantEntries(t, sheet, 2, "Купил картридж", "Черновик")

		for index := 3; index < 7; index++ {
			wantEntries(t, sheet, index)
		}

		for _, row := range sheet.Days {
			for _, entry := range row.Entries {
				if entry.WorkDate == "2026-10-11" || entry.WorkDate == "2026-10-19" {
					t.Errorf("day %s holds the out-of-week entry of %s", row.Date, entry.WorkDate)
				}
			}
		}

		// A-7: an empty day carries `[]`, never `null` — the raw body is the
		// only place that tells the two apart.
		if !strings.Contains(string(res.Body), `{"date":"2026-10-15","entries":[],"totalMinutes":0}`) {
			t.Errorf("empty day 2026-10-15: body %s", res.Body)
		}
	})

	t.Run("entry_order_within_day", func(t *testing.T) {
		// AC-3: inside one day the oldest `createdAt` comes first and an equal
		// `createdAt` falls back to the lowest id (api/openapi.yaml
		// TimesheetDay.entries).
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)
		task := newTask(t, a, board, "Написать ТЗ на лендинг")

		post := func(at time.Time, note string) {
			a.clock.Set(at)
			postTimeEntry(t, a, task.Id, map[string]any{
				"workDate": "2026-10-13",
				"minutes":  10,
				"note":     note,
			})
		}

		// «старая» is written last but carries the oldest `createdAt`; «первая»
		// and «третья» share one `createdAt`, so their ids decide.
		post(time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC), "первая")
		post(time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC), "старая")
		post(time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC), "третья")

		sheet, _ := getTimesheet(t, a, "2026-W42", nil)

		wantWeek(t, sheet, "2026-W42", week42)
		wantEntries(t, sheet, 1, "старая", "первая", "третья")
	})

	t.Run("project_filter", func(t *testing.T) {
		// AC-4: the filter keeps the entries and the totals of one Project; an
		// unknown id is 7 empty days, since the contract has no 404 here.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")
		a.clock.Set(time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC))

		boards := createWeek42(t, a)
		home := boards["Дом"].Project.Id

		sheet, _ := getTimesheet(t, a, "2026-W42", &home)

		wantWeek(t, sheet, "2026-W42", week42)
		wantTotals(t, sheet, [7]int32{10, 0, 30, 0, 0, 0, 0}, 40)
		wantEntries(t, sheet, 0, "")
		wantEntries(t, sheet, 1)
		wantEntries(t, sheet, 2, "Купил картридж")

		for _, day := range sheet.Days {
			for _, entry := range day.Entries {
				if got, want := entry.ProjectName, "Дом"; got != want {
					t.Errorf("day %s: entry of %q, want only %q", day.Date, got, want)
				}
			}
		}

		unknown := int64(9999)
		sheet, _ = getTimesheet(t, a, "2026-W42", &unknown)

		wantWeek(t, sheet, "2026-W42", week42)
		wantTotals(t, sheet, [7]int32{}, 0)

		for index := range sheet.Days {
			wantEntries(t, sheet, index)
		}
	})

	t.Run("fields_and_archived_flag", func(t *testing.T) {
		// AC-5: every entry carries the Task Title, the Project and its color,
		// and an entry of an Archived Task is read-only (P-9, P-13).
		a := newTestAPI(t)

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа", "color": "blue"}).Id)
		done := board.Columns[2]

		completed := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  done.Id,
			"title":     "Написать ТЗ на лендинг",
		})
		archived := createTask(t, a, map[string]any{
			"projectId": board.Project.Id,
			"columnId":  done.Id,
			"title":     "Вызвать мастера по стиральной машине",
		})

		postTimeEntry(t, a, completed.Id, map[string]any{
			"workDate": "2026-10-13",
			"minutes":  45,
			"note":     "Структура",
		})
		postTimeEntry(t, a, archived.Id, map[string]any{"workDate": "2026-10-14", "minutes": 30})

		archiveCompletedTask(t, a, archived.Id)

		sheet, _ := getTimesheet(t, a, "2026-W42", nil)

		entry := sheet.Days[1].Entries[0]

		if got, want := entry.TaskTitle, "Написать ТЗ на лендинг"; got != want {
			t.Errorf("taskTitle: got %q, want %q", got, want)
		}

		if got, want := entry.TaskId, completed.Id; got != want {
			t.Errorf("taskId: got %d, want %d", got, want)
		}

		if got, want := entry.ProjectName, "Работа"; got != want {
			t.Errorf("projectName: got %q, want %q", got, want)
		}

		if got, want := entry.ProjectId, board.Project.Id; got != want {
			t.Errorf("projectId: got %d, want %d", got, want)
		}

		if got, want := entry.ProjectColor, apigen.ProjectColor("blue"); got != want {
			t.Errorf("projectColor: got %q, want %q", got, want)
		}

		if got, want := entry.WorkDate, "2026-10-13"; got != want {
			t.Errorf("workDate: got %q, want %q", got, want)
		}

		if got, want := entry.Minutes, int32(45); got != want {
			t.Errorf("minutes: got %d, want %d", got, want)
		}

		if got, want := entry.Note, "Структура"; got != want {
			t.Errorf("note: got %q, want %q", got, want)
		}

		// A Completed Task is not an Archived one (P-6, P-13).
		if entry.TaskArchived {
			t.Error("taskArchived of a Completed Task: got true, want false")
		}

		archivedEntry := sheet.Days[2].Entries[0]

		if got, want := archivedEntry.TaskTitle, "Вызвать мастера по стиральной машине"; got != want {
			t.Errorf("archived taskTitle: got %q, want %q", got, want)
		}

		if !archivedEntry.TaskArchived {
			t.Error("taskArchived of an Archived Task: got false, want true")
		}
	})

	t.Run("week_parameter", func(t *testing.T) {
		// AC-6: the ISO weeks at the ends of a year, the weeks a year does not
		// have and a week the contract pattern rejects.
		a := newTestAPI(t)

		cases := []struct {
			week string
			from string
			to   string
		}{
			{"2026-W53", "2026-12-28", "2027-01-03"},
			{"2026-W01", "2025-12-29", "2026-01-04"},
		}

		for _, testCase := range cases {
			sheet, _ := getTimesheet(t, a, testCase.week, nil)

			if got := sheet.From; got != testCase.from {
				t.Errorf("%s: from got %q, want %q", testCase.week, got, testCase.from)
			}

			if got := sheet.To; got != testCase.to {
				t.Errorf("%s: to got %q, want %q", testCase.week, got, testCase.to)
			}

			if got := len(sheet.Days); got != 7 {
				t.Errorf("%s: days got %d, want 7", testCase.week, got)
			}
		}

		rejected := []struct {
			name  string
			week  string
			field apigen.FieldCode
		}{
			// 2027 has 52 ISO weeks and no week 53; week 00 exists in no year.
			{"week_53_missing", "2027-W53", apigen.FieldCodeOutOfRange},
			{"week_00", "2026-W00", apigen.FieldCodeOutOfRange},
			{"week_pattern", "2026-W7", apigen.FieldCodeInvalidFormat},
		}

		for _, testCase := range rejected {
			t.Run(testCase.name, func(t *testing.T) {
				res := a.do(http.MethodGet, timesheetPath(testCase.week, nil), nil)

				wantValidation(t, res, map[string]apigen.FieldCode{"week": testCase.field})
			})
		}
	})
}
