// conflicts_test.go proves the Conflicts of P-29 over the real router on a
// database seeded at the reference now of seed.md (task 062 AC-3, AC-4): which
// writes record them, the list with its order, suggested date and cancellation
// column, and every write that ends one.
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

// conflictsURL is the path of the Conflicts (A-7).
const conflictsURL = planURL + "/conflicts"

// The seed Titles of the Conflicts of AC-3.
const (
	titleCall  = "Созвон с подрядчиком"
	titlePaint = "Покрасить стены в спальне"
)

// listConflicts reads the Conflicts through the API.
func listConflicts(t *testing.T, a *testAPI) []apigen.PlanConflict {
	t.Helper()

	res := a.do(http.MethodGet, conflictsURL, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list conflicts: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[[]apigen.PlanConflict](t, res)
}

// conflictTitles answers the Titles of the Conflicts, in order.
func conflictTitles(conflicts []apigen.PlanConflict) []string {
	titles := make([]string, 0, len(conflicts))
	for _, c := range conflicts {
		titles = append(titles, c.Title)
	}

	return titles
}

// wantConflicts proves the Titles of the Conflicts, in order.
func wantConflicts(t *testing.T, a *testAPI, what string, titles ...string) []apigen.PlanConflict {
	t.Helper()

	conflicts := listConflicts(t, a)
	if got := conflictTitles(conflicts); !slices.Equal(got, titles) {
		t.Errorf("%s: conflicts %v, want %v", what, got, titles)
	}

	return conflicts
}

// conflictState is the seeded Instance in the state of AC-3: the Cycle on
// with «Дни менструации → тег нет сил»; «Созвон с подрядчиком» has the Tags
// «работа», «тяжёлое» and the Plan date D+2, «Разобрать балкон» the Plan date
// D+1; then a period logged from D+0 (2026-10-14 – 2026-10-18 at the usual 5
// days). It answers the Instance and the id of «нет сил».
func conflictState(t *testing.T) (*testAPI, int64) {
	t.Helper()

	a := seededSettingsAPI(t)
	noEnergy := seedTagID(t, a, "нет сил")

	updatedCycle(t, a, map[string]any{"enabled": true, "periodTagId": noEnergy})
	retagTask(t, a, titleCall, []int64{seedTagID(t, a, "работа"), seedTagID(t, a, "тяжёлое")}, "2026-10-16")

	balcony := seedTaskID(t, a, "Разобрать балкон")
	updatedTask(t, a, balcony, map[string]any{"version": getTask(t, a, balcony).Version, "planDate": "2026-10-15"})

	createCyclePeriod(t, a, map[string]any{"startDate": "2026-10-14"})

	return a, noEnergy
}

// TestConflictsFromCycle is AC-3: a logged start records the Tasks that
// suited their Plan date before it and no longer do; a Day rule never records
// one, and neither does the write that turns the Cycle off.
func TestConflictsFromCycle(t *testing.T) {
	t.Run("a logged start", func(t *testing.T) {
		a, _ := conflictState(t)

		for _, c := range wantConflicts(t, a, "after the start", titleCall, titlePaint) {
			if c.PlanDate != "2026-10-16" {
				t.Errorf("%q planDate: got %q, want 2026-10-16", c.Title, c.PlanDate)
			}
		}
	})

	t.Run("a Day rule records none", func(t *testing.T) {
		a := seededSettingsAPI(t)
		noEnergy := seedTagID(t, a, "нет сил")

		retagTask(t, a, "Заказать доставку мебели", []int64{seedTagID(t, a, "тяжёлое")}, "2026-10-19")
		createDayRule(t, a, map[string]any{"tagId": noEnergy, "startDate": "2026-10-19"})

		plan := getDayPlan(t, a, "2026-10-19")
		wantPlanWarnings(t, planRow(t, plan.Planned, "Заказать доставку мебели"), []int64{}, []int64{noEnergy}, false, false)
		wantConflicts(t, a, "after the Day rule")
	})

	t.Run("turning the Cycle off records none", func(t *testing.T) {
		a, noEnergy := cycleOnAPI(t)

		retagTask(t, a, "Заказать доставку мебели", []int64{noEnergy}, "2026-10-20")
		createDayRule(t, a, map[string]any{"tagId": noEnergy, "startDate": "2026-10-26"})
		updatedCycle(t, a, map[string]any{"enabled": false})

		plan := getDayPlan(t, a, "2026-10-20")
		wantPlanWarnings(t, planRow(t, plan.Planned, "Заказать доставку мебели"), []int64{noEnergy}, []int64{}, false, false)
		wantConflicts(t, a, "after turning the Cycle off")
	})
}

// TestConflictsEnd is AC-4: the list of the AC-3 state with its order,
// suggested dates and cancellation columns, and each write that ends a
// Conflict.
func TestConflictsEnd(t *testing.T) {
	t.Run("the list", func(t *testing.T) {
		a, _ := conflictState(t)
		cancelled := seededColumn(t, a, "Работа", "Отменено").Id

		conflicts := wantConflicts(t, a, "the AC-3 state", titleCall, titlePaint)
		if len(conflicts) != 2 {
			return
		}

		call, paint := conflicts[0], conflicts[1]

		if call.SuggestedDate == nil || *call.SuggestedDate != "2026-10-19" || call.CancelColumnId == nil || *call.CancelColumnId != cancelled {
			t.Errorf("%q: suggestedDate %v, cancelColumnId %v; want 2026-10-19, %d", titleCall, call.SuggestedDate, call.CancelColumnId, cancelled)
		}

		if paint.SuggestedDate != nil || paint.CancelColumnId != nil {
			t.Errorf("%q: suggestedDate %v, cancelColumnId %v; want null, null", titlePaint, paint.SuggestedDate, paint.CancelColumnId)
		}

		if want := []int64{seedTagID(t, a, "работа"), seedTagID(t, a, "тяжёлое")}; !slices.Equal(call.TagIds, want) {
			t.Errorf("%q tagIds: got %v, want %v", titleCall, call.TagIds, want)
		}

		if call.TaskId != seedTaskID(t, a, titleCall) || call.ProjectName != "Работа" || call.ColumnName != "Сделать" ||
			call.Version != getTask(t, a, call.TaskId).Version {
			t.Errorf("%q: got %+v", titleCall, call)
		}

		// The wire carries the nullable fields as `null`, never absent.
		body := string(a.do(http.MethodGet, conflictsURL, nil).Body)
		for _, want := range []string{`"suggestedDate":null`, `"cancelColumnId":null`} {
			if !strings.Contains(body, want) {
				t.Errorf("body %s lacks %s", body, want)
			}
		}
	})

	t.Run("a new Plan date", func(t *testing.T) {
		a, _ := conflictState(t)
		id := seedTaskID(t, a, titleCall)

		updatedTask(t, a, id, map[string]any{"version": getTask(t, a, id).Version, "planDate": "2026-10-19"})
		wantConflicts(t, a, "after updateTask planDate", titlePaint)
	})

	t.Run("new Tags", func(t *testing.T) {
		a, _ := conflictState(t)
		id := seedTaskID(t, a, titleCall)

		updatedTask(t, a, id, map[string]any{"version": getTask(t, a, id).Version, "tagIds": []int64{seedTagID(t, a, "работа")}})
		wantConflicts(t, a, "after updateTask tagIds", titlePaint)
	})

	t.Run("cancelled and moved back", func(t *testing.T) {
		a, _ := conflictState(t)
		id := seedTaskID(t, a, titleCall)

		moveTask(t, a, id, map[string]any{"columnId": seededColumn(t, a, "Работа", "Отменено").Id, "placement": "end"})
		moveTask(t, a, id, map[string]any{"columnId": seededColumn(t, a, "Работа", "Сделать").Id, "placement": "end"})
		wantConflicts(t, a, "after the cancel and the move back", titlePaint)
	})

	t.Run("a Tag edit and its undo", func(t *testing.T) {
		a, noEnergy := conflictState(t)
		sport := seedTagID(t, a, "спорт")
		heavy := seedTagID(t, a, "тяжёлое")

		for _, list := range [][]int64{{sport}, {sport, heavy}} {
			res := a.do(http.MethodPatch, tagsURL+"/"+strconv.FormatInt(noEnergy, 10), map[string]any{"incompatibleTagIds": list})
			wantStatus(t, res, http.StatusOK, "update tag")
		}

		wantConflicts(t, a, "after the Tag edit and its undo")
	})

	t.Run("the Plan date passed", func(t *testing.T) {
		a, _ := conflictState(t)

		a.clock.Advance(3 * 24 * time.Hour)
		wantConflicts(t, a, "at D+3")
	})
}
