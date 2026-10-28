// plan_test.go proves the Day plan operations of P-24 over the real router
// (task 054 AC-5, AC-6, AC-7): getDayPlan with its groups, capacity total and
// warnings, listPoolTasks and planTasks.
package httpapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// planURL is the path of the Day plan (A-7).
const planURL = "/api/v1/plan"

// getDayPlan reads the Day plan; date "" leaves the parameter out.
func getDayPlan(t *testing.T, a *testAPI, date string) apigen.DayPlan {
	t.Helper()

	path := planURL
	if date != "" {
		path += "?date=" + date
	}

	res := a.do(http.MethodGet, path, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get day plan %q: status %d, want %d (body %q)", date, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.DayPlan](t, res)
}

// planTasks sends one planTasks request and answers the raw response.
func planTasks(a *testAPI, date string, ids ...int64) apiResponse {
	return a.do(http.MethodPost, planURL+"/tasks", map[string]any{"date": date, "taskIds": ids})
}

// planTitles answers the Titles of Day plan rows, in order.
func planTitles(rows []apigen.DayPlanTask) []string {
	titles := make([]string, 0, len(rows))
	for _, row := range rows {
		titles = append(titles, row.Title)
	}

	return titles
}

// planRow answers the row with title.
func planRow(t *testing.T, rows []apigen.DayPlanTask, title string) apigen.DayPlanTask {
	t.Helper()

	for _, row := range rows {
		if row.Title == title {
			return row
		}
	}

	t.Fatalf("no row %q in %v", title, planTitles(rows))

	return apigen.DayPlanTask{}
}

// wantPlanWarnings proves the warnings of one row; nil lists mean empty.
func wantPlanWarnings(t *testing.T, row apigen.DayPlanTask, missing, incompatible []int64, after, exceeds bool) {
	t.Helper()

	w := row.Warnings
	if w.MissingTagIds == nil || w.IncompatibleTagIds == nil {
		t.Errorf("%q warnings: a list is null: %+v", row.Title, w)
	}

	if !slices.Equal(w.MissingTagIds, missing) || !slices.Equal(w.IncompatibleTagIds, incompatible) ||
		w.AfterDeadline != after || w.ExceedsDayCapacity != exceeds {
		t.Errorf("%q warnings: got %+v, want missing %v, incompatible %v, afterDeadline %v, exceedsDayCapacity %v",
			row.Title, w, missing, incompatible, after, exceeds)
	}
}

// TestGetDayPlan is AC-5 and AC-7: the groups and the capacity total of today
// and of other dates, and the warnings of a date that does not suit a Task.
func TestGetDayPlan(t *testing.T) {
	t.Run("groups and capacity", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		final := board.Columns[2].Id

		past := newTask(t, a, board, "Вчерашняя")
		setPlanDate(t, a, past.Id, "2026-10-13")

		completed := newTask(t, a, board, "Сделанная")
		setPlanDate(t, a, completed.Id, "2026-10-14")
		moveTask(t, a, completed.Id, map[string]any{"columnId": final, "placement": "end"})

		archived := newTask(t, a, board, "Архивная")
		setPlanDate(t, a, archived.Id, "2026-10-14")
		moveTask(t, a, archived.Id, map[string]any{"columnId": final, "placement": "end"})

		if _, err := a.db.ExecContext(t.Context(), `UPDATE tasks SET archived_at = 1 WHERE id = ?`, archived.Id); err != nil {
			t.Fatalf("archive: %v", err)
		}

		estimated := newTask(t, a, board, "Оценка")
		estimated = updatedTask(t, a, estimated.Id, map[string]any{"version": estimated.Version, "estimateMinutes": 60, "planDate": "2026-10-14"})
		postTimeEntry(t, a, estimated.Id, map[string]any{"workDate": "2026-10-14", "minutes": 20})

		unestimated := newTask(t, a, board, "Без оценки")
		updatedTask(t, a, unestimated.Id, map[string]any{"version": unestimated.Version, "planDate": "2026-10-14"})

		plan := getDayPlan(t, a, "")

		if plan.Date != "2026-10-14" || plan.Today != "2026-10-14" {
			t.Errorf("date, today: got %q, %q, want 2026-10-14", plan.Date, plan.Today)
		}

		if got, want := planTitles(plan.NotDone), []string{"Вчерашняя"}; !slices.Equal(got, want) {
			t.Errorf("notDone: got %v, want %v", got, want)
		}

		planned := planTitles(plan.Planned)
		slices.Sort(planned)

		if want := []string{"Без оценки", "Оценка", "Сделанная"}; !slices.Equal(planned, want) {
			t.Errorf("planned: got %v, want %v", planned, want)
		}

		if plan.CapacityTotalMinutes != 70 {
			t.Errorf("capacityTotalMinutes: got %d, want 70", plan.CapacityTotalMinutes)
		}

		if got := planRow(t, plan.Planned, "Оценка").WorkMinutes; got != 40 {
			t.Errorf("Оценка workMinutes: got %d, want 40", got)
		}

		if got := planRow(t, plan.Planned, "Без оценки").WorkMinutes; got != 30 {
			t.Errorf("Без оценки workMinutes: got %d, want 30", got)
		}

		if planRow(t, plan.Planned, "Сделанная").CompletedAt == nil {
			t.Error("Сделанная completedAt: got null")
		}

		yesterday := getDayPlan(t, a, "2026-10-13")
		if got := planTitles(yesterday.Planned); !slices.Equal(got, []string{"Вчерашняя"}) {
			t.Errorf("2026-10-13 planned: got %v, want [Вчерашняя]", got)
		}

		for _, date := range []string{"2026-10-13", "2026-10-12", "2026-10-15"} {
			other := getDayPlan(t, a, date)
			if other.NotDone == nil || len(other.NotDone) != 0 {
				t.Errorf("%s notDone: got %v, want []", date, planTitles(other.NotDone))
			}
		}

		wantValidation(t, a.do(http.MethodGet, planURL+"?date=2026-02-30", nil),
			map[string]apigen.FieldCode{"date": apigen.FieldCodeInvalidFormat})
	})

	t.Run("warnings", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		if res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"dayCapacityMinutes": 240}); res.Status != http.StatusOK {
			t.Fatalf("set day capacity: status %d (body %q)", res.Status, res.Body)
		}

		dacha := newTag(t, a, "дача")
		heavy := newTag(t, a, "тяжёлое")
		noEnergy := createTag(t, a, map[string]any{"name": "нет сил", "incompatibleTagIds": []int64{heavy.Id}})

		createDayRule(t, a, map[string]any{"tagId": dacha.Id, "startDate": "2026-10-19", "endDate": "2026-10-19"})
		createDayRule(t, a, map[string]any{"tagId": noEnergy.Id, "startDate": "2026-10-15", "endDate": "2026-10-15"})

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
		tags := []int64{dacha.Id, heavy.Id}

		late := newTask(t, a, board, "Мимо")
		late = updatedTask(t, a, late.Id, map[string]any{
			"version": late.Version, "tagIds": tags, "estimateMinutes": 300, "deadlineDate": "2026-10-14", "planDate": "2026-10-15",
		})

		plain := newTask(t, a, board, "Без тегов")
		updatedTask(t, a, plain.Id, map[string]any{"version": plain.Version, "estimateMinutes": 60, "planDate": "2026-10-15"})

		past := newTask(t, a, board, "Вчерашняя")
		updatedTask(t, a, past.Id, map[string]any{"version": past.Version, "tagIds": tags})
		setPlanDate(t, a, past.Id, "2026-10-13")

		plan := getDayPlan(t, a, "2026-10-15")

		if !slices.Equal(plan.DateTagIds, []int64{noEnergy.Id}) || plan.DayCapacityMinutes != 240 {
			t.Errorf("dateTagIds %v, dayCapacityMinutes %d; want [%d], 240", plan.DateTagIds, plan.DayCapacityMinutes, noEnergy.Id)
		}

		wantPlanWarnings(t, planRow(t, plan.Planned, "Мимо"), []int64{dacha.Id}, []int64{noEnergy.Id}, true, true)
		wantPlanWarnings(t, planRow(t, plan.Planned, "Без тегов"), nil, nil, false, false)
		wantPlanWarnings(t, planRow(t, getDayPlan(t, a, "").NotDone, "Вчерашняя"), nil, nil, false, false)

		moveTask(t, a, late.Id, map[string]any{"columnId": board.Columns[2].Id, "placement": "end"})

		done := planRow(t, getDayPlan(t, a, "2026-10-15").Planned, "Мимо")
		wantPlanWarnings(t, done, nil, nil, false, false)

		if done.SlackDays != nil {
			t.Errorf("Completed slackDays: got %d, want null", *done.SlackDays)
		}
	})
}

// TestListPoolTasks is AC-5: the Tasks without a Plan date of every Pool column,
// in the sidebar order of their Projects, then by Position.
func TestListPoolTasks(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	res := a.do(http.MethodGet, planURL+"/pool", nil)
	if res.Status != http.StatusOK || strings.TrimSpace(string(res.Body)) != "[]" {
		t.Errorf("empty pool: status %d, body %q; want 200 []", res.Status, res.Body)
	}

	home := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	work := getBoard(t, a, newProject(t, a, map[string]any{"name": "Работа"}).Id)

	updateColumn(t, a, home.Columns[0].Id, map[string]any{"isPool": true})
	updateColumn(t, a, work.Columns[1].Id, map[string]any{"isPool": true})

	workTask := createTask(t, a, map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[1].Id, "title": "Пул работы"})
	createTask(t, a, map[string]any{"projectId": work.Project.Id, "columnId": work.Columns[0].Id, "title": "Не пул"})

	first := newTask(t, a, home, "Первая")
	second := newTask(t, a, home, "Вторая")
	moveTask(t, a, second.Id, map[string]any{"columnId": home.Columns[0].Id, "placement": "start"})

	planned := newTask(t, a, home, "С планом")
	updatedTask(t, a, planned.Id, map[string]any{"version": planned.Version, "planDate": "2026-10-20"})

	createTask(t, a, map[string]any{"projectId": home.Project.Id, "columnId": home.Columns[1].Id, "title": "В работе"})

	pool := decodeJSON[[]apigen.PoolTask](t, a.do(http.MethodGet, planURL+"/pool", nil))

	titles := make([]string, 0, len(pool))
	for _, task := range pool {
		titles = append(titles, task.Title)
	}

	if want := []string{"Вторая", "Первая", "Пул работы"}; !slices.Equal(titles, want) {
		t.Fatalf("pool: got %v, want %v", titles, want)
	}

	if pool[1].TaskId != first.Id || pool[2].TaskId != workTask.Id || pool[2].ColumnName != work.Columns[1].Name {
		t.Errorf("pool rows: got %+v", pool)
	}

	if pool[0].TagIds == nil || pool[0].EffectiveImportance != apigen.ImportanceNormal {
		t.Errorf("Вторая: tagIds %v, effectiveImportance %q; want [], normal", pool[0].TagIds, pool[0].EffectiveImportance)
	}
}

// TestPlanTasks is AC-6: the field checks, the 404 and 409 that change nothing,
// and one `version` step per Task whose Plan date changes.
func TestPlanTasks(t *testing.T) {
	a := newTestAPI(t)
	setTimeZone(t, a, "Europe/Moscow")

	board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)
	first := newTask(t, a, board, "Первая")
	second := newTask(t, a, board, "Вторая")

	archived := newTask(t, a, board, "Архивная")
	moveTask(t, a, archived.Id, map[string]any{"columnId": board.Columns[2].Id, "placement": "end"})

	if _, err := a.db.ExecContext(t.Context(), `UPDATE tasks SET archived_at = 1 WHERE id = ?`, archived.Id); err != nil {
		t.Fatalf("archive: %v", err)
	}

	wantUnchanged := func(t *testing.T) {
		t.Helper()

		for _, task := range []apigen.Task{first, second} {
			got := getTask(t, a, task.Id)
			wantPlanDate(t, got.Title, got.PlanDate, "")

			if got.Version != task.Version {
				t.Errorf("%q version: got %d, want %d", got.Title, got.Version, task.Version)
			}
		}
	}

	t.Run("yesterday", func(t *testing.T) {
		wantValidation(t, planTasks(a, "2026-10-13", first.Id), map[string]apigen.FieldCode{"date": apigen.FieldCodeOutOfRange})
	})

	t.Run("not a real date", func(t *testing.T) {
		wantValidation(t, planTasks(a, "2026-02-30", first.Id), map[string]apigen.FieldCode{"date": apigen.FieldCodeInvalidFormat})
	})

	t.Run("an id twice", func(t *testing.T) {
		wantValidation(t, planTasks(a, "2026-10-15", first.Id, first.Id), map[string]apigen.FieldCode{"taskIds": apigen.FieldCodeDuplicate})
	})

	t.Run("no id", func(t *testing.T) {
		if res := planTasks(a, "2026-10-15"); res.Status != http.StatusBadRequest {
			t.Errorf("status: got %d, want 400 (body %q)", res.Status, res.Body)
		}
	})

	t.Run("archived", func(t *testing.T) {
		wantProblemCode(t, planTasks(a, "2026-10-15", first.Id, archived.Id), http.StatusConflict, apigen.ErrorCodeTaskArchived)
		wantUnchanged(t)
	})

	t.Run("unknown", func(t *testing.T) {
		wantProblemCode(t, planTasks(a, "2026-10-15", first.Id, 999999), http.StatusNotFound, apigen.ErrorCodeNotFound)
		wantUnchanged(t)
	})

	a.clock.Advance(time.Second)
	now := a.clock.Now().UnixMilli()

	wantNoContent(t, planTasks(a, "2026-10-15", first.Id, second.Id))

	for _, task := range []apigen.Task{first, second} {
		got := getTask(t, a, task.Id)
		wantPlanDate(t, got.Title, got.PlanDate, "2026-10-15")

		if got.Version != task.Version+1 {
			t.Errorf("%q version: got %d, want %d", got.Title, got.Version, task.Version+1)
		}

		if stored := readStoredTask(t, a, task.Id); stored.UpdatedAt != now {
			t.Errorf("%q updated_at: got %d, want %d", got.Title, stored.UpdatedAt, now)
		}
	}

	t.Run("the same call again", func(t *testing.T) {
		wantNoContent(t, planTasks(a, "2026-10-15", first.Id, second.Id))

		for _, task := range []apigen.Task{first, second} {
			if got := getTask(t, a, task.Id).Version; got != task.Version+1 {
				t.Errorf("%q version: got %d, want %d", task.Title, got, task.Version+1)
			}
		}
	})

	t.Run("a Completed Task", func(t *testing.T) {
		completed := moveTask(t, a, second.Id, map[string]any{"columnId": board.Columns[2].Id, "placement": "end"})

		wantNoContent(t, planTasks(a, "2026-10-14", completed.Id))

		got := getTask(t, a, completed.Id)
		wantPlanDate(t, "Completed", got.PlanDate, "2026-10-14")
	})
}

// cycleOnAPI is the seeded Instance with the Cycle of task 062 AC-1 on:
// «Дни менструации → тег нет сил» and a period from 2026-09-21, which at the
// usual 28 and 5 predicts 2026-10-19 – 2026-10-23, 2026-11-16 – 2026-11-20 and
// 2026-12-14 – 2026-12-18. It answers the Instance and the id of «нет сил».
func cycleOnAPI(t *testing.T) (*testAPI, int64) {
	t.Helper()

	a := seededSettingsAPI(t)
	noEnergy := seedTagID(t, a, "нет сил")

	updatedCycle(t, a, map[string]any{"enabled": true, "periodTagId": noEnergy})
	createCyclePeriod(t, a, map[string]any{"startDate": "2026-09-21"})

	return a, noEnergy
}

// retagTask sets the Tags and the Plan date of a seed Task through updateTask.
func retagTask(t *testing.T, a *testAPI, title string, tagIDs []int64, planDate string) int64 {
	t.Helper()

	id := seedTaskID(t, a, title)
	updatedTask(t, a, id, map[string]any{"version": getTask(t, a, id).Version, "tagIds": tagIDs, "planDate": planDate})

	return id
}

// TestGetDayPlanCycle is task 062 AC-1: while the Cycle is on, recorded and
// predicted Cycle dates carry the mapped Tag, `predictedTagIds` marks the
// predicted one, and the mapped Tag binds; off, none of it holds (P-23, P-29).
func TestGetDayPlanCycle(t *testing.T) {
	a, noEnergy := cycleOnAPI(t)
	work := seedTagID(t, a, "работа")
	sport := seedTagID(t, a, "спорт")

	retagTask(t, a, titleInbox, []int64{work, sport}, "2026-10-19")
	retagTask(t, a, "Заказать доставку мебели", []int64{noEnergy}, "2026-10-15")

	predicted := getDayPlan(t, a, "2026-10-19")
	if !slices.Equal(predicted.DateTagIds, []int64{noEnergy, work}) || !slices.Equal(predicted.PredictedTagIds, []int64{noEnergy}) {
		t.Errorf("2026-10-19: dateTagIds %v, predictedTagIds %v; want [нет сил, работа] and [нет сил]",
			predicted.DateTagIds, predicted.PredictedTagIds)
	}

	wantPlanWarnings(t, planRow(t, predicted.Planned, titleInbox), []int64{}, []int64{noEnergy}, false, false)

	recorded := getDayPlan(t, a, "2026-09-22")
	if !slices.Equal(recorded.DateTagIds, []int64{noEnergy, work}) || recorded.PredictedTagIds == nil || len(recorded.PredictedTagIds) != 0 {
		t.Errorf("2026-09-22: dateTagIds %v, predictedTagIds %#v; want [нет сил, работа] and []",
			recorded.DateTagIds, recorded.PredictedTagIds)
	}

	wantPlanWarnings(t, planRow(t, getDayPlan(t, a, "2026-10-15").Planned, "Заказать доставку мебели"),
		[]int64{noEnergy}, []int64{}, false, false)

	updatedCycle(t, a, map[string]any{"enabled": false})

	off := getDayPlan(t, a, "2026-10-19")
	if !slices.Equal(off.DateTagIds, []int64{work}) || off.PredictedTagIds == nil || len(off.PredictedTagIds) != 0 {
		t.Errorf("Cycle off, 2026-10-19: dateTagIds %v, predictedTagIds %#v; want [работа] and []", off.DateTagIds, off.PredictedTagIds)
	}

	wantPlanWarnings(t, planRow(t, off.Planned, titleInbox), []int64{}, []int64{}, false, false)
	wantPlanWarnings(t, planRow(t, getDayPlan(t, a, "2026-10-15").Planned, "Заказать доставку мебели"),
		[]int64{}, []int64{}, false, false)

	// The wire carries `predictedTagIds` as a list, never `null` or absent.
	if res := a.do(http.MethodGet, planURL+"?date=2026-10-19", nil); !strings.Contains(string(res.Body), `"predictedTagIds":[]`) {
		t.Errorf("Cycle off: body %s lacks \"predictedTagIds\":[]", res.Body)
	}
}
