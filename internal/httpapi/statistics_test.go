// statistics_test.go proves AC-3 of task 060 through the real router: the
// `weeks` rules of getStatistics, an empty Instance, the Owner time zone at a
// week boundary and at the start of the period, and Archived Tasks. The seed
// values are TestSeedDerivedValues/statistics.
package httpapi_test

import (
	"bytes"
	"math"
	"net/http"
	"slices"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// statisticsURL is the path of getStatistics.
const statisticsURL = "/api/v1/statistics"

// medianTolerance is how close a median ratio must be to the expected value.
const medianTolerance = 1e-9

// getStatistics reads the Statistics with an optional query and fails the test
// on anything but 200.
func getStatistics(t *testing.T, a *testAPI, query string) (apigen.Statistics, apiResponse) {
	t.Helper()

	path := statisticsURL
	if query != "" {
		path += "?" + query
	}

	res := a.do(http.MethodGet, path, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("get statistics %q: status %d, want %d (body %q)", query, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Statistics](t, res), res
}

// statisticsSeries is one expected series: id 0 = `null` (`other`, `untagged`).
type statisticsSeries struct {
	kind  apigen.StatisticsSeriesKind
	id    int64
	total int32
}

// wantStatisticsSeries fails the test unless got holds want in order.
func wantStatisticsSeries(t *testing.T, name string, got []apigen.StatisticsSeries, want ...statisticsSeries) {
	t.Helper()

	short := make([]statisticsSeries, 0, len(got))

	for _, item := range got {
		var id int64
		if item.Id != nil {
			id = *item.Id
		}

		short = append(short, statisticsSeries{kind: item.Kind, id: id, total: item.TotalMinutes})
	}

	if !slices.Equal(short, want) {
		t.Errorf("%s: got %v, want %v", name, short, want)
	}
}

// statisticsWeekWant is the expected content of one week; nil minutes = all 0.
type statisticsWeekWant struct {
	tags, projects                []int32
	completed, withDeadline, late int32
}

// wantStatisticsWeeks fails the test unless the weeks of stats are weeks, in
// order, each as want says (a week missing from want holds only zeros).
func wantStatisticsWeeks(t *testing.T, stats apigen.Statistics, weeks []string, want map[string]statisticsWeekWant) {
	t.Helper()

	got := make([]string, 0, len(stats.Weeks))
	for _, week := range stats.Weeks {
		got = append(got, string(week.Week))
	}

	if !slices.Equal(got, weeks) {
		t.Fatalf("weeks: got %v, want %v", got, weeks)
	}

	for _, week := range stats.Weeks {
		expected := want[string(week.Week)]

		if expected.tags == nil {
			expected.tags = make([]int32, len(stats.TagSeries))
		}

		if expected.projects == nil {
			expected.projects = make([]int32, len(stats.ProjectSeries))
		}

		if !slices.Equal(week.TagMinutes, expected.tags) {
			t.Errorf("%s tagMinutes: got %v, want %v", week.Week, week.TagMinutes, expected.tags)
		}

		if !slices.Equal(week.ProjectMinutes, expected.projects) {
			t.Errorf("%s projectMinutes: got %v, want %v", week.Week, week.ProjectMinutes, expected.projects)
		}

		counts := [3]int32{week.CompletedCount, week.CompletedWithDeadlineCount, week.CompletedLateCount}
		if counts != [3]int32{expected.completed, expected.withDeadline, expected.late} {
			t.Errorf("%s completed / with Deadline / late: got %v, want %d %d %d",
				week.Week, counts, expected.completed, expected.withDeadline, expected.late)
		}
	}
}

// statisticsMonthWant is one expected month; median nil = `null`.
type statisticsMonthWant struct {
	month  string
	count  int32
	median *float64
}

// wantStatisticsMonths fails the test unless the months of stats are want.
func wantStatisticsMonths(t *testing.T, stats apigen.Statistics, want ...statisticsMonthWant) {
	t.Helper()

	if len(stats.Months) != len(want) {
		t.Fatalf("months: got %+v, want %d months", stats.Months, len(want))
	}

	for index, item := range want {
		got := stats.Months[index]

		if got.Month != item.month || got.TaskCount != item.count {
			t.Errorf("months[%d]: got %s (%d), want %s (%d)", index, got.Month, got.TaskCount, item.month, item.count)
		}

		switch {
		case item.median == nil && got.MedianRatio != nil:
			t.Errorf("%s medianRatio: got %v, want null", item.month, *got.MedianRatio)
		case item.median != nil && got.MedianRatio == nil:
			t.Errorf("%s medianRatio: got null, want %v", item.month, *item.median)
		case item.median != nil && math.Abs(*got.MedianRatio-*item.median) >= medianTolerance:
			t.Errorf("%s medianRatio: got %v, want %v", item.month, *got.MedianRatio, *item.median)
		}
	}
}

// TestGetStatistics is AC-3 of task 060 outside the seed.
func TestGetStatistics(t *testing.T) {
	t.Run("weeks_on_an_empty_instance", func(t *testing.T) {
		a := newTestAPI(t)

		// Absent = 8 weeks, ending with the week of 2026-10-14.
		stats, res := getStatistics(t, a, "")

		if stats.Period != apigen.StatisticsPeriodWeeks8 || stats.From != "2026-08-24" || stats.To != "2026-10-18" {
			t.Errorf("period: got %d, %s … %s; want 8, 2026-08-24 … 2026-10-18", stats.Period, stats.From, stats.To)
		}

		wantStatisticsSeries(t, "tagSeries", stats.TagSeries,
			statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0},
			statisticsSeries{apigen.StatisticsSeriesKindUntagged, 0, 0})
		wantStatisticsSeries(t, "projectSeries", stats.ProjectSeries,
			statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0})
		wantStatisticsWeeks(t, stats, []string{
			"2026-W35", "2026-W36", "2026-W37", "2026-W38", "2026-W39", "2026-W40", "2026-W41", "2026-W42",
		}, nil)
		wantStatisticsMonths(t, stats,
			statisticsMonthWant{"2026-08", 0, nil},
			statisticsMonthWant{"2026-09", 0, nil},
			statisticsMonthWant{"2026-10", 0, nil})

		if stats.Weeks[0].From != "2026-08-24" || stats.Weeks[7].From != "2026-10-12" {
			t.Errorf("week Mondays: got %s, %s", stats.Weeks[0].From, stats.Weeks[7].From)
		}

		// A-7: the 3 series ids and the 3 medians are null, never 0, and they
		// are the only nulls, so no list is null.
		ids := bytes.Count(res.Body, []byte(`"id":null`))
		medians := bytes.Count(res.Body, []byte(`"medianRatio":null`))

		if ids != 3 || medians != 3 || bytes.Count(res.Body, []byte(`":null`)) != ids+medians {
			t.Errorf("nulls: %d ids, %d medians, want 3 and 3 and no other: %s", ids, medians, res.Body)
		}

		four, _ := getStatistics(t, a, "weeks=4")

		if four.Period != apigen.StatisticsPeriodWeeks4 || four.From != "2026-09-21" || four.To != "2026-10-18" {
			t.Errorf("weeks=4: got %d, %s … %s; want 4, 2026-09-21 … 2026-10-18", four.Period, four.From, four.To)
		}

		wantStatisticsWeeks(t, four, []string{"2026-W39", "2026-W40", "2026-W41", "2026-W42"}, nil)
		wantStatisticsMonths(t, four, statisticsMonthWant{"2026-09", 0, nil}, statisticsMonthWant{"2026-10", 0, nil})

		twelve, _ := getStatistics(t, a, "weeks=12")

		if twelve.Period != apigen.StatisticsPeriodWeeks12 || twelve.From != "2026-07-27" || len(twelve.Weeks) != 12 {
			t.Errorf("weeks=12: got %d, from %s, %d weeks; want 12, 2026-07-27, 12", twelve.Period, twelve.From, len(twelve.Weeks))
		}

		for _, query := range []string{"weeks=5", "weeks=0", "weeks=x"} {
			wantProblemCode(t, a.do(http.MethodGet, statisticsURL+"?"+query, nil),
				http.StatusBadRequest, apigen.ErrorCodeValidationFailed)
		}
	})

	t.Run("owner_time_zone_at_a_week_boundary", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		board := getBoard(t, a, newProject(t, a, map[string]any{"name": "Дом"}).Id)

		// Moscow is UTC+3: each pair is one hour apart in UTC and on two sides
		// of a local midnight. Every UTC moment here is still the earlier day.
		completions := []struct {
			title string
			at    time.Time
		}{
			{"До начала периода", time.Date(2026, 8, 23, 20, 30, 0, 0, time.UTC)},    // 2026-08-23 23:30
			{"Начало периода", time.Date(2026, 8, 23, 21, 30, 0, 0, time.UTC)},       // 2026-08-24 00:30, 2026-W35
			{"Воскресенье вечером", time.Date(2026, 10, 11, 20, 30, 0, 0, time.UTC)}, // 2026-10-11 23:30, 2026-W41
			{"Понедельник ночью", time.Date(2026, 10, 11, 21, 30, 0, 0, time.UTC)},   // 2026-10-12 00:30, 2026-W42
		}

		for _, completion := range completions {
			a.clock.Set(completion.at)
			completedTask(t, a, board, completion.title)
		}

		a.clock.Set(testNow)

		stats, _ := getStatistics(t, a, "")

		wantStatisticsWeeks(t, stats, []string{
			"2026-W35", "2026-W36", "2026-W37", "2026-W38", "2026-W39", "2026-W40", "2026-W41", "2026-W42",
		}, map[string]statisticsWeekWant{
			"2026-W35": {completed: 1},
			"2026-W41": {completed: 1},
			"2026-W42": {completed: 1},
		})
	})

	t.Run("archived_tasks_count", func(t *testing.T) {
		a := newTestAPI(t)
		setTimeZone(t, a, "Europe/Moscow")

		project := newProject(t, a, map[string]any{"name": "Дом"})
		board := getBoard(t, a, project.Id)

		task := completedTask(t, a, board, "Вызвать мастера по стиральной машине")
		postTimeEntry(t, a, task.Id, map[string]any{"workDate": "2026-10-13", "minutes": 45})
		archivedTask(t, a, task.Id)

		stats, _ := getStatistics(t, a, "weeks=4")

		wantStatisticsSeries(t, "tagSeries", stats.TagSeries,
			statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0},
			statisticsSeries{apigen.StatisticsSeriesKindUntagged, 0, 45})
		wantStatisticsSeries(t, "projectSeries", stats.ProjectSeries,
			statisticsSeries{apigen.StatisticsSeriesKindProject, project.Id, 45},
			statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0})
		wantStatisticsWeeks(t, stats, []string{"2026-W39", "2026-W40", "2026-W41", "2026-W42"},
			map[string]statisticsWeekWant{
				"2026-W42": {tags: []int32{0, 45}, projects: []int32{45, 0}, completed: 1},
			})
	})
}
