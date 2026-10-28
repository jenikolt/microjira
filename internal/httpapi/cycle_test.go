// cycle_test.go proves the Cycle operations of P-29 over the real router (task
// 061 AC-3 to AC-5): the checks of a recorded period, the prediction of
// getCycle, the merge of the settings, the full delete with VACUUM and the
// Cycle mapping of the Tags. The harness clock is 2026-10-14T08:00:00Z with no
// time zone set, so today is 2026-10-14 (UTC).
package httpapi_test

import (
	"database/sql"
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"microjira/internal/apigen"
	"microjira/internal/planning"
)

// cycleURL is the path of the Cycle (A-7).
const cycleURL = "/api/v1/cycle"

// cyclePeriodsURL is the path of the recorded periods (A-7).
const cyclePeriodsURL = cycleURL + "/periods"

// cyclePeriodURL is the path of one recorded period (A-7).
func cyclePeriodURL(id int64) string {
	return cyclePeriodsURL + "/" + strconv.FormatInt(id, 10)
}

// getCycle reads the Cycle through the API.
func getCycle(t *testing.T, a *testAPI) apigen.Cycle {
	t.Helper()

	res := a.do(http.MethodGet, cycleURL, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get cycle: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Cycle](t, res)
}

// updatedCycle sends one PATCH of the Cycle and answers the 200 Cycle.
func updatedCycle(t *testing.T, a *testAPI, body map[string]any) apigen.Cycle {
	t.Helper()

	res := a.do(http.MethodPatch, cycleURL, body)

	if res.Status != http.StatusOK {
		t.Fatalf("patch cycle: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Cycle](t, res)
}

// createCyclePeriod records one period through the API and answers the 201
// period.
func createCyclePeriod(t *testing.T, a *testAPI, body map[string]any) apigen.CyclePeriod {
	t.Helper()

	res := a.do(http.MethodPost, cyclePeriodsURL, body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create cycle period: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.CyclePeriod](t, res)
}

// wantDefaultCycle proves the Cycle of an Instance without Cycle data: the
// 00016 defaults, no mapping, no period and no prediction (AC-4, AC-6).
func wantDefaultCycle(t *testing.T, cycle apigen.Cycle) {
	t.Helper()

	if cycle.Enabled || cycle.UsualLengthDays != 28 || cycle.UsualPeriodDays != 5 {
		t.Errorf("cycle settings: got enabled %v, length %d, period %d; want false, 28, 5",
			cycle.Enabled, cycle.UsualLengthDays, cycle.UsualPeriodDays)
	}

	if cycle.PeriodTagId != nil || cycle.PreTagId != nil || cycle.PreDays != nil {
		t.Errorf("cycle mapping: got %v, %v, %v; want null, null, null", cycle.PeriodTagId, cycle.PreTagId, cycle.PreDays)
	}

	if cycle.Periods == nil || len(cycle.Periods) != 0 {
		t.Errorf("cycle periods: got %v, want []", cycle.Periods)
	}

	if cycle.Prediction != nil {
		t.Errorf("cycle prediction: got %+v, want null", *cycle.Prediction)
	}
}

// TestCyclePeriods proves AC-3 for the periods: the checks of
// createCyclePeriod and updateCyclePeriod and the prediction of getCycle.
func TestCyclePeriods(t *testing.T) {
	a := newTestAPI(t)

	t.Run("checks", func(t *testing.T) {
		cases := []struct {
			name string
			body map[string]any
			want map[string]apigen.FieldCode
		}{
			{
				"start after today",
				map[string]any{"startDate": "2026-10-15"},
				map[string]apigen.FieldCode{"startDate": apigen.FieldCodeInFuture},
			},
			{
				"end after today",
				map[string]any{"startDate": "2026-10-01", "endDate": "2026-10-15"},
				map[string]apigen.FieldCode{"endDate": apigen.FieldCodeInFuture},
			},
			{
				"end before start",
				map[string]any{"startDate": "2026-10-01", "endDate": "2026-09-30"},
				map[string]apigen.FieldCode{"endDate": apigen.FieldCodeOutOfRange},
			},
			{
				"start not a calendar date",
				map[string]any{"startDate": "2026-02-30"},
				map[string]apigen.FieldCode{"startDate": apigen.FieldCodeInvalidFormat},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				wantValidation(t, a.do(http.MethodPost, cyclePeriodsURL, tc.body), tc.want)
			})
		}

		if got := countRows(t, a, `SELECT COUNT(*) FROM cycle_periods`); got != 0 {
			t.Errorf("cycle_periods after the failed creates: got %d rows, want 0", got)
		}
	})

	first := createCyclePeriod(t, a, map[string]any{"startDate": "2026-09-01"})

	if first.StartDate != "2026-09-01" || first.EndDate != nil {
		t.Errorf("created period: got %s…%v, want 2026-09-01…null", first.StartDate, first.EndDate)
	}

	if first.CreatedAt != testNow.UnixMilli() || first.UpdatedAt != testNow.UnixMilli() {
		t.Errorf("created period timestamps: got %d, %d; want %d", first.CreatedAt, first.UpdatedAt, testNow.UnixMilli())
	}

	wantValidation(t, a.do(http.MethodPost, cyclePeriodsURL, map[string]any{"startDate": "2026-09-01"}),
		map[string]apigen.FieldCode{"startDate": apigen.FieldCodeDuplicate})

	second := createCyclePeriod(t, a, map[string]any{"startDate": "2026-09-29", "endDate": "2026-10-03"})

	t.Run("prediction", func(t *testing.T) {
		cycle := getCycle(t, a)

		if len(cycle.Periods) != 2 || cycle.Periods[0].Id != second.Id || cycle.Periods[1].Id != first.Id {
			t.Fatalf("periods: got %+v, want 2026-09-29 then 2026-09-01", cycle.Periods)
		}

		want := apigen.CyclePrediction{
			CycleLengthDays: 28,
			BandDays:        2,
			RecordedCycles:  1,
			PeriodDays:      5,
			Periods: []apigen.PredictedPeriod{
				{StartDate: "2026-10-27", EndDate: "2026-10-31"},
				{StartDate: "2026-11-24", EndDate: "2026-11-28"},
				{StartDate: "2026-12-22", EndDate: "2026-12-26"},
			},
		}

		if cycle.Prediction == nil || !reflect.DeepEqual(*cycle.Prediction, want) {
			t.Errorf("prediction: got %+v, want %+v", cycle.Prediction, want)
		}
	})

	t.Run("update", func(t *testing.T) {
		res := a.do(http.MethodPatch, cyclePeriodURL(second.Id), map[string]any{"endDate": nil})

		if res.Status != http.StatusOK {
			t.Fatalf("clear endDate: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if cleared := decodeJSON[apigen.CyclePeriod](t, res); cleared.EndDate != nil || cleared.StartDate != "2026-09-29" {
			t.Errorf("cleared period: got %s…%v, want 2026-09-29…null", cleared.StartDate, cleared.EndDate)
		}

		wantValidation(t, a.do(http.MethodPatch, cyclePeriodURL(second.Id), map[string]any{"startDate": "2026-09-01"}),
			map[string]apigen.FieldCode{"startDate": apigen.FieldCodeDuplicate})

		wantValidation(t, a.do(http.MethodPatch, cyclePeriodURL(first.Id), map[string]any{"endDate": "2026-08-31"}),
			map[string]apigen.FieldCode{"endDate": apigen.FieldCodeOutOfRange})

		// Its own start is no duplicate.
		res = a.do(http.MethodPatch, cyclePeriodURL(first.Id), map[string]any{"startDate": "2026-09-01", "endDate": "2026-09-05"})
		if res.Status != http.StatusOK {
			t.Fatalf("patch own start: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if ended := decodeJSON[apigen.CyclePeriod](t, res); ended.EndDate == nil || *ended.EndDate != "2026-09-05" {
			t.Errorf("ended period: got %v, want 2026-09-05", ended.EndDate)
		}

		wantProblem(t, a.do(http.MethodPatch, cyclePeriodURL(second.Id+100), map[string]any{"endDate": nil}),
			http.StatusNotFound, apigen.ErrorCodeNotFound)
	})

	t.Run("delete", func(t *testing.T) {
		wantProblem(t, a.do(http.MethodDelete, cyclePeriodURL(second.Id+100), nil), http.StatusNotFound, apigen.ErrorCodeNotFound)

		if res := a.do(http.MethodDelete, cyclePeriodURL(second.Id), nil); res.Status != http.StatusNoContent {
			t.Fatalf("delete period: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
		}

		if cycle := getCycle(t, a); len(cycle.Periods) != 1 || cycle.Periods[0].Id != first.Id {
			t.Errorf("periods after the delete: got %+v, want only 2026-09-01", cycle.Periods)
		}
	})
}

// TestCycleSettings proves AC-3 for the settings: the 404 of an unknown Tag,
// the range check and the merge of the clearable fields.
func TestCycleSettings(t *testing.T) {
	a := newTestAPI(t)

	wantDefaultCycle(t, getCycle(t, a))

	tag := newTag(t, a, "цикл")

	wantProblem(t, a.do(http.MethodPatch, cycleURL, map[string]any{"periodTagId": tag.Id + 100}),
		http.StatusNotFound, apigen.ErrorCodeNotFound)
	wantProblem(t, a.do(http.MethodPatch, cycleURL, map[string]any{"preTagId": tag.Id + 100}),
		http.StatusNotFound, apigen.ErrorCodeNotFound)

	wantValidation(t, a.do(http.MethodPatch, cycleURL, map[string]any{"usualLengthDays": 14}),
		map[string]apigen.FieldCode{"usualLengthDays": apigen.FieldCodeOutOfRange})
	wantValidation(t, a.do(http.MethodPatch, cycleURL, map[string]any{"usualPeriodDays": 15}),
		map[string]apigen.FieldCode{"usualPeriodDays": apigen.FieldCodeOutOfRange})
	wantValidation(t, a.do(http.MethodPatch, cycleURL, map[string]any{"preDays": 0}),
		map[string]apigen.FieldCode{"preDays": apigen.FieldCodeOutOfRange})

	wantDefaultCycle(t, getCycle(t, a))

	cycle := updatedCycle(t, a, map[string]any{"preTagId": tag.Id, "preDays": 3, "enabled": true, "usualLengthDays": 30})

	if cycle.PreTagId == nil || *cycle.PreTagId != tag.Id || cycle.PreDays == nil || *cycle.PreDays != 3 ||
		!cycle.Enabled || cycle.UsualLengthDays != 30 || cycle.UsualPeriodDays != 5 || cycle.PeriodTagId != nil {
		t.Errorf("after the first patch: got %+v", cycle)
	}

	cycle = updatedCycle(t, a, map[string]any{"preDays": nil})

	if cycle.PreDays != nil || cycle.PreTagId == nil || *cycle.PreTagId != tag.Id || !cycle.Enabled || cycle.UsualLengthDays != 30 {
		t.Errorf("after preDays null: got preDays %v, preTagId %v, enabled %v, length %d; want null, %d, true, 30",
			cycle.PreDays, cycle.PreTagId, cycle.Enabled, cycle.UsualLengthDays, tag.Id)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM settings WHERE updated_at = ?`, testNow.UnixMilli()); got != 1 {
		t.Errorf("settings.updated_at: got %d rows at now, want 1", got)
	}

	// The usual values are what the prediction uses before 3 cycles.
	createCyclePeriod(t, a, map[string]any{"startDate": "2026-10-01"})

	if p := getCycle(t, a).Prediction; p == nil || p.CycleLengthDays != 30 || len(p.Periods) != 3 ||
		p.Periods[0].StartDate != planning.AddDays("2026-10-01", 30) {
		t.Errorf("prediction with the usual length 30: got %+v", p)
	}
}

// TestCycleDelete proves AC-4: «Удалить все данные цикла» deletes every
// period and Conflict, resets the settings and compacts the file.
func TestCycleDelete(t *testing.T) {
	a := newTestAPI(t)

	tag := newTag(t, a, "цикл")
	updatedCycle(t, a, map[string]any{"enabled": true, "periodTagId": tag.Id, "preTagId": tag.Id, "preDays": 2, "usualLengthDays": 30})

	for i := range 200 {
		if _, err := a.db.ExecContext(t.Context(),
			`INSERT INTO cycle_periods (start_date, end_date, created_at, updated_at) VALUES (?, ?, 1, 1)`,
			planning.AddDays("2010-01-01", 28*i), planning.AddDays("2010-01-01", 28*i+4)); err != nil {
			t.Fatalf("insert period %d: %v", i, err)
		}
	}

	project := newProject(t, a, map[string]any{"name": "Дом"})
	task := newTask(t, a, getBoard(t, a, project.Id), "Задача")

	if _, err := a.db.ExecContext(t.Context(),
		`INSERT INTO plan_conflicts (task_id, plan_date, created_at) VALUES (?, '2026-10-20', 1)`, task.Id); err != nil {
		t.Fatalf("insert plan conflict: %v", err)
	}

	if res := a.do(http.MethodDelete, cycleURL, nil); res.Status != http.StatusNoContent {
		t.Fatalf("delete cycle data: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM cycle_periods`); got != 0 {
		t.Errorf("cycle_periods: got %d rows, want 0", got)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM plan_conflicts`); got != 0 {
		t.Errorf("plan_conflicts: got %d rows, want 0", got)
	}

	var (
		enabled, length, period int64
		periodTag, preTag, pre  sql.NullInt64
	)

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT cycle_enabled, cycle_usual_length_days, cycle_usual_period_days,
		        cycle_period_tag_id, cycle_pre_tag_id, cycle_pre_days
		 FROM settings WHERE id = 1`).Scan(&enabled, &length, &period, &periodTag, &preTag, &pre); err != nil {
		t.Fatalf("read cycle settings: %v", err)
	}

	if enabled != 0 || length != 28 || period != 5 || periodTag.Valid || preTag.Valid || pre.Valid {
		t.Errorf("cycle_* columns: got %d, %d, %d, %v, %v, %v; want 0, 28, 5, NULL, NULL, NULL",
			enabled, length, period, periodTag, preTag, pre)
	}

	wantDefaultCycle(t, getCycle(t, a))

	if got := countRows(t, a, `PRAGMA freelist_count`); got != 0 {
		t.Errorf("PRAGMA freelist_count: got %d, want 0 (VACUUM ran)", got)
	}

	// The Task and the Tag stay: only Cycle data is deleted.
	if got := countRows(t, a, `SELECT COUNT(*) FROM tasks WHERE id = ?`, task.Id); got != 1 {
		t.Errorf("tasks: got %d rows of the Task, want 1", got)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM tags WHERE id = ?`, tag.Id); got != 1 {
		t.Errorf("tags: got %d rows of the Tag, want 1", got)
	}

	// A second call is harmless.
	if res := a.do(http.MethodDelete, cycleURL, nil); res.Status != http.StatusNoContent {
		t.Fatalf("second delete: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}
}

// TestCycleTagMapping proves AC-5: `usedByCycle` follows the stored mapping on
// every Tag path, and a Tag delete clears only its own side of the mapping.
func TestCycleTagMapping(t *testing.T) {
	a := newTestAPI(t)

	tagA := newTag(t, a, "А")
	tagB := newTag(t, a, "Б")
	tagC := newTag(t, a, "В")

	if tagA.UsedByCycle {
		t.Errorf("created Tag: usedByCycle true before any mapping")
	}

	// The switch stays off: the mapping counts whatever the switch.
	updatedCycle(t, a, map[string]any{"periodTagId": tagA.Id, "preTagId": tagB.Id})

	want := map[int64]bool{tagA.Id: true, tagB.Id: true, tagC.Id: false}

	for _, tag := range listTags(t, a) {
		if tag.UsedByCycle != want[tag.Id] {
			t.Errorf("listTags %q usedByCycle: got %v, want %v", tag.Name, tag.UsedByCycle, want[tag.Id])
		}
	}

	if got := updatedTag(t, a, tagB.Id, map[string]any{"name": "Б2"}); !got.UsedByCycle {
		t.Errorf("updateTag of the pre Tag: usedByCycle false, want true")
	}

	if got := updatedTag(t, a, tagC.Id, map[string]any{"name": "В2"}); got.UsedByCycle {
		t.Errorf("updateTag of an unmapped Tag: usedByCycle true, want false")
	}

	if res := a.do(http.MethodDelete, tagURL(tagA.Id), nil); res.Status != http.StatusNoContent {
		t.Fatalf("delete tag A: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	cycle := getCycle(t, a)

	if cycle.PeriodTagId != nil || cycle.PreTagId == nil || *cycle.PreTagId != tagB.Id {
		t.Errorf("after deleting Tag A: periodTagId %v, preTagId %v; want null, %d", cycle.PeriodTagId, cycle.PreTagId, tagB.Id)
	}
}
