// agenda_test.go proves getAgenda (AC-1 to AC-6 of P-8) over the real router:
// the seed groups and their order, the ties by Project name and Title, the
// boundaries of Overdue and «Скоро», the Owner time zone that changes the group
// of one Deadline, the fields an item carries and the `[]` of an empty Agenda.
package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// agendaURL is the path of getAgenda (A-7).
const agendaURL = "/api/v1/agenda"

// getAgenda reads the Agenda and answers the schema with the whole response, so
// a test can read the raw body as well.
func getAgenda(t *testing.T, a *testAPI) (apigen.Agenda, apiResponse) {
	t.Helper()

	res := a.do(http.MethodGet, agendaURL, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get agenda: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Agenda](t, res), res
}

// agendaTitles is the Title of every item of one group, in API order.
func agendaTitles(items []apigen.AgendaItem) []string {
	titles := make([]string, 0, len(items))

	for _, item := range items {
		titles = append(titles, item.Title)
	}

	return titles
}

// wantAgendaGroup proves one group by the Titles it holds, in order.
func wantAgendaGroup(t *testing.T, group string, items []apigen.AgendaItem, want ...string) {
	t.Helper()

	if got := agendaTitles(items); !equalStrings(got, want) {
		t.Errorf("%s: got %v, want %v", group, got, want)
	}
}

// equalStrings tells whether two string slices hold the same values in order.
func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}

	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}

	return true
}

// agendaTaskIn creates one Task of one Column of a Board with a Deadline and
// answers it. An empty clock is a date-only Deadline (P-7).
func agendaTaskIn(t *testing.T, a *testAPI, board apigen.Board, column int, title, date, clock string) apigen.Task {
	t.Helper()

	task := createTask(t, a, map[string]any{
		"projectId": board.Project.Id,
		"columnId":  board.Columns[column].Id,
		"title":     title,
	})

	body := map[string]any{"version": task.Version, "deadlineDate": date}
	if clock != "" {
		body["deadlineTime"] = clock
	}

	return updatedTask(t, a, task.Id, body)
}

// createAgendaSeed writes the seed Agenda of docs/spec/seed.md at the reference
// now (Wed 2026-10-14 11:00 Europe/Moscow) and answers the three Boards. Besides
// the visible rows it creates the excluded Tasks: a Completed one with a past
// Deadline, an Archived one, one without a Deadline and one at D+8.
func createAgendaSeed(t *testing.T, a *testAPI) (home, work, repair apigen.Board) {
	t.Helper()

	home = getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом", "color": "teal"}).Id)
	work = getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа", "color": "blue"}).Id)
	repair = getBoard(t, a, newProject(t, a, map[string]any{"name": "Ремонт", "color": "orange"}).Id)

	// «Просрочено»: D-3, D-1 15:00, D-1. «Купить краску» is Muted, and P-8
	// includes it anyway.
	muted := deadlineTask(t, a, repair, "Купить краску", "2026-10-11", "")
	updatedTask(t, a, muted.Id, map[string]any{"version": muted.Version, "muted": true})

	deadlineTask(t, a, work, "Обновить презентацию для клиента", "2026-10-13", "15:00")
	deadlineTask(t, a, home, "Оплатить коммунальные услуги", "2026-10-13", "")

	// «Сегодня»: D+0 18:00, D+0.
	deadlineTask(t, a, home, "Починить кран на кухне", "2026-10-14", "18:00")
	deadlineTask(t, a, work, "Созвон с подрядчиком", "2026-10-14", "")

	// «Скоро»: D+1 10:00, D+1, D+2, D+3 12:00, D+4, D+5, D+7.
	deadlineTask(t, a, work, "Написать ТЗ на лендинг", "2026-10-15", "10:00")
	deadlineTask(t, a, home, "Купить продукты на неделю", "2026-10-15", "")
	deadlineTask(t, a, repair, "Выбрать плитку для ванной", "2026-10-16", "")
	deadlineTask(t, a, work, "Подготовить отчёт за квартал", "2026-10-17", "12:00")
	deadlineTask(t, a, repair, "Покрасить стены в спальне", "2026-10-18", "")
	deadlineTask(t, a, home, "Разобрать балкон", "2026-10-19", "")
	deadlineTask(t, a, work, "Настроить резервное копирование ноутбука", "2026-10-21", "")

	// Excluded: a Completed Task with a past Deadline, an Archived one, one
	// without a Deadline and one at D+8.
	completed := deadlineTask(t, a, home, "Заменить лампочку в коридоре", "2026-10-12", "")
	moveTask(t, a, completed.Id, map[string]any{"columnId": home.Columns[2].Id, "placement": "end"})

	archived := deadlineTask(t, a, home, "Вызвать мастера по стиральной машине", "2026-10-10", "12:00")
	moveTask(t, a, archived.Id, map[string]any{"columnId": home.Columns[2].Id, "placement": "end"})
	archiveTaskRow(t, a, archived.Id, a.clock.Now().UnixMilli())

	newTask(t, a, home, "Записаться к стоматологу")
	deadlineTask(t, a, work, "Позвонить в банк", "2026-10-22", "")

	return home, work, repair
}

// TestGetAgenda is AC-1 to AC-6 of P-8.
func TestGetAgenda(t *testing.T) {
	t.Run("seed_groups_and_order", func(t *testing.T) {
		// AC-1: the seed Agenda of docs/spec/seed.md at the reference now, in
		// the documented order, and the Overdue total of the sidebar badge.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		createAgendaSeed(t, a)

		agenda, _ := getAgenda(t, a)

		wantAgendaGroup(t, "overdue", agenda.Overdue,
			"Купить краску",
			"Обновить презентацию для клиента",
			"Оплатить коммунальные услуги",
		)
		wantAgendaGroup(t, "today", agenda.Today,
			"Починить кран на кухне",
			"Созвон с подрядчиком",
		)
		wantAgendaGroup(t, "upcoming", agenda.Upcoming,
			"Написать ТЗ на лендинг",
			"Купить продукты на неделю",
			"Выбрать плитку для ванной",
			"Подготовить отчёт за квартал",
			"Покрасить стены в спальне",
			"Разобрать балкон",
			"Настроить резервное копирование ноутбука",
		)

		if got, want := agenda.OverdueTotal, int32(3); got != want {
			t.Errorf("overdueTotal: got %d, want %d", got, want)
		}
	})

	t.Run("ties_by_project_then_title", func(t *testing.T) {
		// AC-2: equal Deadlines order by the case-insensitive Project name, then
		// the case-insensitive Title, then the lowest Task id.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		// The lower-case name proves that the order uses the name_key, not the
		// stored name: a byte compare would put «Работа» first.
		lower := getBoard(t, a, newProject(t, a, map[string]any{"name": "дом"}).Id)
		work := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

		// The Title order ignores case too: «альфа» sorts before «Бета».
		deadlineTask(t, a, lower, "Бета", "2026-10-16", "")
		deadlineTask(t, a, lower, "альфа", "2026-10-16", "")
		firstDuplicate := deadlineTask(t, a, lower, "Дубль", "2026-10-16", "")
		secondDuplicate := deadlineTask(t, a, lower, "Дубль", "2026-10-16", "")
		deadlineTask(t, a, work, "Альфа", "2026-10-16", "")

		agenda, _ := getAgenda(t, a)

		wantAgendaGroup(t, "upcoming", agenda.Upcoming, "альфа", "Бета", "Дубль", "Дубль", "Альфа")

		if got, want := agenda.Upcoming[2].TaskId, firstDuplicate.Id; got != want {
			t.Errorf("first duplicate id: got %d, want %d", got, want)
		}

		if got, want := agenda.Upcoming[3].TaskId, secondDuplicate.Id; got != want {
			t.Errorf("second duplicate id: got %d, want %d", got, want)
		}
	})

	t.Run("boundaries", func(t *testing.T) {
		// AC-3: a timed Deadline equal to now is Overdue; a date-only Deadline
		// today and a timed one a minute later are due today; D+7 is upcoming and
		// D+8 is absent.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

		equal := deadlineTask(t, a, board, "Ровно сейчас", "2026-10-14", "11:00")
		dateOnly := deadlineTask(t, a, board, "Сегодня без времени", "2026-10-14", "")
		later := deadlineTask(t, a, board, "Через минуту", "2026-10-14", "11:01")
		lastDay := deadlineTask(t, a, board, "Последний день", "2026-10-21", "")
		beyond := deadlineTask(t, a, board, "Восьмой день", "2026-10-22", "")

		agenda, _ := getAgenda(t, a)

		if len(agenda.Overdue) != 1 || agenda.Overdue[0].TaskId != equal.Id {
			t.Errorf("overdue: got %v, want only %q", agendaTitles(agenda.Overdue), equal.Title)
		}

		wantAgendaGroup(t, "today", agenda.Today, later.Title, dateOnly.Title)
		wantAgendaGroup(t, "upcoming", agenda.Upcoming, lastDay.Title)

		for _, group := range [][]apigen.AgendaItem{agenda.Overdue, agenda.Today, agenda.Upcoming} {
			for _, item := range group {
				if item.TaskId == beyond.Id {
					t.Errorf("task %q (D+8) is in the Agenda", beyond.Title)
				}
			}
		}
	})

	t.Run("utc_until_time_zone_set", func(t *testing.T) {
		// AC-4: with no Owner time zone the local date is UTC; after the zone
		// change the same date-only Deadline is Overdue, because its moment is
		// recomputed to the next local midnight (P-7, A-9).
		a := newTestAPI(t)
		a.clock.Set(time.Date(2026, 10, 14, 22, 30, 0, 0, time.UTC))

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		task := deadlineTask(t, a, board, "Купить краску", "2026-10-14", "")

		agenda, _ := getAgenda(t, a)

		wantAgendaGroup(t, "today", agenda.Today, task.Title)

		setTimeZone(t, a, "Europe/Moscow")

		agenda, _ = getAgenda(t, a)

		wantAgendaGroup(t, "overdue", agenda.Overdue, task.Title)
		wantAgendaGroup(t, "today", agenda.Today)
	})

	t.Run("fields_and_flags", func(t *testing.T) {
		// AC-5: every item carries the derived Spent time, the Estimate, the
		// Project color, the Column name and the version; hasFinalColumn follows
		// the Final flag of the Project's Columns.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа", "color": "blue"}).Id)
		task := agendaTaskIn(t, a, board, 1, "Обновить презентацию для клиента", "2026-10-13", "15:00")

		updatedTask(t, a, task.Id, map[string]any{
			"version":         task.Version,
			"deadlineDate":    "2026-10-13",
			"deadlineTime":    "15:00",
			"estimateMinutes": 120,
		})

		postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-12", "minutes": 30})
		postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 60})

		agenda, _ := getAgenda(t, a)

		if len(agenda.Overdue) != 1 {
			t.Fatalf("overdue: got %d items, want 1", len(agenda.Overdue))
		}

		item := agenda.Overdue[0]

		if got, want := item.SpentMinutes, int32(90); got != want {
			t.Errorf("spentMinutes: got %d, want %d", got, want)
		}

		if item.EstimateMinutes == nil || *item.EstimateMinutes != 120 {
			t.Errorf("estimateMinutes: got %v, want 120", item.EstimateMinutes)
		}

		if got, want := item.ProjectColor, apigen.ProjectColor("blue"); got != want {
			t.Errorf("projectColor: got %q, want %q", got, want)
		}

		if got, want := item.ColumnName, "В работе"; got != want {
			t.Errorf("columnName: got %q, want %q", got, want)
		}

		stored := getTask(t, a, task.Id)

		if got, want := item.Version, stored.Version; got != want {
			t.Errorf("version: got %d, want %d", got, want)
		}

		if !item.HasFinalColumn {
			t.Error("hasFinalColumn: got false, want true")
		}

		// Removing the Final flag from the Project's only Final column takes the
		// done action away (P-8, brief 9.4).
		res := a.do(http.MethodPatch, columnURL(board.Columns[2].Id), map[string]any{"isFinal": false})
		if res.Status != http.StatusOK {
			t.Fatalf("remove the Final flag: status %d, want %d (body %q)",
				res.Status, http.StatusOK, res.Body)
		}

		agenda, _ = getAgenda(t, a)

		if len(agenda.Overdue) != 1 {
			t.Fatalf("overdue after the flag change: got %d items, want 1", len(agenda.Overdue))
		}

		if agenda.Overdue[0].HasFinalColumn {
			t.Error("hasFinalColumn after the flag change: got true, want false")
		}
	})

	t.Run("empty_lists_are_arrays", func(t *testing.T) {
		// AC-6: an Instance without Deadlines answers `[]` in all three groups,
		// never `null` (A-7), and a total of 0. The raw body is the only place
		// that tells the two apart.
		a := newTestAPI(t)

		agenda, res := getAgenda(t, a)

		if len(agenda.Overdue) != 0 || len(agenda.Today) != 0 || len(agenda.Upcoming) != 0 {
			t.Errorf("groups: got %d/%d/%d items, want 0/0/0",
				len(agenda.Overdue), len(agenda.Today), len(agenda.Upcoming))
		}

		if agenda.OverdueTotal != 0 {
			t.Errorf("overdueTotal: got %d, want 0", agenda.OverdueTotal)
		}

		body := string(res.Body)

		for _, want := range []string{`"overdue":[]`, `"today":[]`, `"upcoming":[]`, `"overdueTotal":0`} {
			if !strings.Contains(body, want) {
				t.Errorf("body %s does not contain %s", body, want)
			}
		}
	})

	t.Run("overdue_total_matches_project_badges", func(t *testing.T) {
		// AC-6: the Agenda total is the sum of the per-Project overdueCount that
		// listProjects answers, because both use the 013 Overdue rule.
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		createAgendaSeed(t, a)

		agenda, _ := getAgenda(t, a)

		res := a.do(http.MethodGet, "/api/v1/projects", nil)
		if res.Status != http.StatusOK {
			t.Fatalf("list projects: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		var sum int32

		for _, project := range decodeJSON[[]apigen.Project](t, res) {
			sum += project.OverdueCount
		}

		if got, want := agenda.OverdueTotal, sum; got != want {
			t.Errorf("overdueTotal: got %d, want the %d of the Project badges", got, want)
		}

		if sum != 3 {
			t.Errorf("sum of the Project badges: got %d, want 3", sum)
		}
	})
}

// TestGetAgendaFinalKind is task 059 AC-2, Agenda half: `hasFinalColumn` of an
// Agenda row follows the kind completion (P-6 phase E, P-8, block E/7).
func TestGetAgendaFinalKind(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	k, c, p := finalKindBoards(t, a)

	agendaTaskIn(t, a, k, 0, "Задача K", "2026-10-14", "")
	agendaTaskIn(t, a, c, 0, "Задача C", "2026-10-14", "")
	agendaTaskIn(t, a, p, 0, "Задача P", "2026-10-14", "")

	agenda, _ := getAgenda(t, a)

	wantAgendaGroup(t, "today", agenda.Today, "Задача C", "Задача K", "Задача P")

	want := map[string]bool{"Задача K": true, "Задача C": false, "Задача P": true}

	for _, item := range agenda.Today {
		if got := item.HasFinalColumn; got != want[item.Title] {
			t.Errorf("%q hasFinalColumn: got %v, want %v", item.Title, got, want[item.Title])
		}
	}
}
