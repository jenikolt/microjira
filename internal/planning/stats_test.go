// stats_test.go proves AC-1 and AC-2 of task 060 with the seed inputs of
// seed.md (reference now Wed 2026-10-14 11:00 Europe/Moscow) and the edge cases
// of P-28 and blocks E/9 and E/10.

package planning

import (
	"math"
	"slices"
	"testing"
	"time"

	"microjira/internal/tz"
)

// The seed Projects in sidebar order (seed.md "Projects").
const (
	projectHome   int64 = 1 // «Дом»
	projectWork   int64 = 2 // «Работа»
	projectRepair int64 = 3 // «Ремонт»
)

// The seed Task ids of the Statistics inputs, in seed creation order: «Дом» 1–7,
// «Работа» 8–15, «Ремонт» 16–20.
const (
	statsTaskTap        int64 = 5  // «Починить кран на кухне»
	statsTaskBulb       int64 = 6  // «Заменить лампочку в коридоре»
	statsTaskWasher     int64 = 7  // «Вызвать мастера по стиральной машине», Archived
	statsTaskSpec       int64 = 11 // «Написать ТЗ на лендинг»
	statsTaskReport     int64 = 12 // «Подготовить отчёт за квартал»
	statsTaskSlides     int64 = 13 // «Обновить презентацию для клиента»
	statsTaskVacation   int64 = 14 // «Согласовать отпуск»
	statsTaskPaint      int64 = 19 // «Покрасить стены в спальне»
	statsTaskDemolition int64 = 20 // «Демонтаж старой плитки»
)

// The seed reference now, its default period (P-28: 8 weeks) and test units.
const (
	statsSeedNowMoscow         = "2026-10-14 11:00"
	statsSeedPeriodWeeks       = 8
	statsSeedPeriodFrom        = "2026-08-24"
	statsSeedPeriodTo          = "2026-10-18"
	statsMedianTolerance       = 1e-9
	statsHourMs          int64 = 3_600_000
)

// seedStatsInput returns the seed inputs of the Statistics over period: every
// seed Time entry (seed.md "Projects", `D±n` at 2026-10-14), the Task Tags of
// the Tasks with Time entries or completions, and the four Tasks Completed in
// a «Готово» column of the kind completion. «Перейти на новую CRM» sits in the
// cancellation column «Отменено», so the completion read leaves it out.
func seedStatsInput(t *testing.T, from, to string) StatsInput {
	t.Helper()

	now := *moment(t, statsSeedNowMoscow)
	location, err := tz.LoadOwnerLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}

	// completed returns the completion of a Task Completed hours before now,
	// with its local date in Europe/Moscow.
	completed := func(taskID int64, hours int64, deadline *int64, estimate *int, spent int) StatsCompletion {
		at := now - hours*statsHourMs

		return StatsCompletion{
			TaskID:      taskID,
			Date:        tz.LocalToday(location, time.UnixMilli(at)),
			CompletedAt: at,
			DeadlineAt:  deadline,
			Estimate:    estimate,
			Spent:       spent,
		}
	}

	return StatsInput{
		From: from,
		To:   to,
		Entries: []StatsEntry{
			{TaskID: statsTaskTap, ProjectID: projectHome, Date: "2026-10-14", Minutes: 30},
			{TaskID: statsTaskBulb, ProjectID: projectHome, Date: "2026-10-12", Minutes: 10},
			{TaskID: statsTaskSpec, ProjectID: projectWork, Date: "2026-10-13", Minutes: 45},
			{TaskID: statsTaskReport, ProjectID: projectWork, Date: "2026-10-13", Minutes: 120},
			{TaskID: statsTaskReport, ProjectID: projectWork, Date: "2026-10-14", Minutes: 90},
			{TaskID: statsTaskSlides, ProjectID: projectWork, Date: "2026-10-12", Minutes: 120},
			{TaskID: statsTaskSlides, ProjectID: projectWork, Date: "2026-10-13", Minutes: 60},
			{TaskID: statsTaskPaint, ProjectID: projectRepair, Date: "2026-10-11", Minutes: 120},
			{TaskID: statsTaskPaint, ProjectID: projectRepair, Date: "2026-10-12", Minutes: 180},
			{TaskID: statsTaskDemolition, ProjectID: projectRepair, Date: "2026-10-08", Minutes: 330},
		},
		TaskTags: map[int64][]int64{
			statsTaskTap:        {tagHome},
			statsTaskBulb:       {tagHome},
			statsTaskSpec:       {tagWork},
			statsTaskReport:     {tagWork},
			statsTaskSlides:     {tagWork},
			statsTaskVacation:   nil,
			statsTaskPaint:      {tagDacha, tagHeavy},
			statsTaskDemolition: {tagHeavy},
		},
		TagOrder:     []int64{tagWeekend, tagDacha, tagHome, tagHealth, tagNoEnergy, tagWork, tagSport, tagHeavy},
		ProjectOrder: []int64{projectHome, projectWork, projectRepair},
		Completions: []StatsCompletion{
			// «Заменить лампочку в коридоре»: now − 48 h, Deadline D-2 (date only).
			completed(statsTaskBulb, 48, moment(t, "2026-10-13 00:00"), intPtr(15), 10),
			// «Вызвать мастера по стиральной машине»: now − 96 h, Deadline D-4 12:00, Archived.
			completed(statsTaskWasher, 96, moment(t, "2026-10-10 12:00"), nil, 0),
			// «Согласовать отпуск»: now − 72 h, Deadline D-3 (date only).
			completed(statsTaskVacation, 72, moment(t, "2026-10-12 00:00"), nil, 0),
			// «Демонтаж старой плитки»: now − 144 h, Deadline D-6 (date only).
			completed(statsTaskDemolition, 144, moment(t, "2026-10-09 00:00"), intPtr(300), 330),
		},
	}
}

// series is a short form of one expected series: id 0 = `other` / `untagged`.
type series struct {
	kind  StatsSeriesKind
	id    int64
	total int
}

// checkSeries compares got with want.
func checkSeries(t *testing.T, name string, got []StatsSeries, want []series) {
	t.Helper()

	if got == nil {
		t.Errorf("%s: nil, want []", name)
	}

	short := make([]series, 0, len(got))

	for _, item := range got {
		var id int64
		if item.ID != nil {
			id = *item.ID
		}

		short = append(short, series{kind: item.Kind, id: id, total: item.TotalMinutes})

		if (item.ID == nil) != (item.Kind == StatsSeriesOther || item.Kind == StatsSeriesUntagged) {
			t.Errorf("%s: series %s has id %v", name, item.Kind, item.ID)
		}
	}

	if !slices.Equal(short, want) {
		t.Errorf("%s: got %v, want %v", name, short, want)
	}
}

// weekOf returns the week of stats with the given `YYYY-Www`.
func weekOf(t *testing.T, stats Stats, week string) StatsWeek {
	t.Helper()

	for _, item := range stats.Weeks {
		if item.Week == week {
			return item
		}
	}

	t.Fatalf("week %s missing from %v", week, stats.Weeks)

	return StatsWeek{}
}

// checkMonth compares one month with its task count and median (nil = null).
func checkMonth(t *testing.T, got StatsMonth, month string, count int, median *float64) {
	t.Helper()

	if got.Month != month || got.TaskCount != count {
		t.Errorf("month: got %s (%d), want %s (%d)", got.Month, got.TaskCount, month, count)
	}

	switch {
	case median == nil && got.MedianRatio != nil:
		t.Errorf("month %s: median %v, want null", month, *got.MedianRatio)
	case median != nil && got.MedianRatio == nil:
		t.Errorf("month %s: median null, want %v", month, *median)
	case median != nil && math.Abs(*got.MedianRatio-*median) >= statsMedianTolerance:
		t.Errorf("month %s: median %v, want %v", month, *got.MedianRatio, *median)
	}
}

// floatPtr returns a pointer to v.
func floatPtr(v float64) *float64 {
	return &v
}

// TestStatsRange pins the period of P-28 (AC-1, AC-2).
func TestStatsRange(t *testing.T) {
	cases := []struct {
		today    string
		weeks    int
		from, to string
	}{
		{seedToday, statsSeedPeriodWeeks, statsSeedPeriodFrom, statsSeedPeriodTo},
		{seedToday, 4, "2026-09-21", "2026-10-18"},
		{seedToday, 12, "2026-07-27", "2026-10-18"},
		{"2026-10-12", 1, "2026-10-12", "2026-10-18"},
		{"2026-10-18", 1, "2026-10-12", "2026-10-18"},
		{"2027-01-03", 4, "2026-12-07", "2027-01-03"},
	}

	for _, tc := range cases {
		from, to := StatsRange(tc.today, tc.weeks)
		if from != tc.from || to != tc.to {
			t.Errorf("StatsRange(%s, %d): got %s … %s, want %s … %s", tc.today, tc.weeks, from, to, tc.from, tc.to)
		}
	}

	t.Run("2026-W50 … 2026-W53 over the turn of the year", func(t *testing.T) {
		from, to := StatsRange("2027-01-03", 4)
		stats := Aggregate(StatsInput{From: from, To: to})

		weeks := make([]string, 0, len(stats.Weeks))
		for _, week := range stats.Weeks {
			weeks = append(weeks, week.Week+" "+week.From)
		}

		want := []string{"2026-W50 2026-12-07", "2026-W51 2026-12-14", "2026-W52 2026-12-21", "2026-W53 2026-12-28"}
		if !slices.Equal(weeks, want) {
			t.Errorf("weeks: got %v, want %v", weeks, want)
		}

		if len(stats.Months) != 2 {
			t.Fatalf("months: got %v, want 2026-12 and 2027-01", stats.Months)
		}

		checkMonth(t, stats.Months[0], "2026-12", 0, nil)
		checkMonth(t, stats.Months[1], "2027-01", 0, nil)
	})
}

// TestAggregate pins the four Statistics blocks of P-28 on the seed (AC-1) and
// the series, median and late rules of blocks E/9 and E/10 (AC-2).
func TestAggregate(t *testing.T) {
	t.Run("seed", func(t *testing.T) {
		from, to := StatsRange(seedToday, statsSeedPeriodWeeks)
		stats := Aggregate(seedStatsInput(t, from, to))

		// seed.md: «тяжёлое» 7 ч 30 мин + 3 ч, «работа» 7 ч 15 мин, «дача» 2 ч + 3 ч,
		// «дом» 40 мин; «Без тегов» 0.
		checkSeries(t, "tagSeries", stats.TagSeries, []series{
			{StatsSeriesTag, tagHeavy, 630},
			{StatsSeriesTag, tagWork, 435},
			{StatsSeriesTag, tagDacha, 300},
			{StatsSeriesTag, tagHome, 40},
			{StatsSeriesOther, 0, 0},
			{StatsSeriesUntagged, 0, 0},
		})

		checkSeries(t, "projectSeries", stats.ProjectSeries, []series{
			{StatsSeriesProject, projectRepair, 630},
			{StatsSeriesProject, projectWork, 435},
			{StatsSeriesProject, projectHome, 40},
			{StatsSeriesOther, 0, 0},
		})

		weeks := make([]string, 0, len(stats.Weeks))
		for _, week := range stats.Weeks {
			weeks = append(weeks, week.Week)
		}

		wantWeeks := []string{"2026-W35", "2026-W36", "2026-W37", "2026-W38", "2026-W39", "2026-W40", "2026-W41", "2026-W42"}
		if !slices.Equal(weeks, wantWeeks) {
			t.Fatalf("weeks: got %v, want %v", weeks, wantWeeks)
		}

		if stats.Weeks[0].From != statsSeedPeriodFrom || stats.Weeks[7].From != "2026-10-12" {
			t.Errorf("week Mondays: got %s, %s", stats.Weeks[0].From, stats.Weeks[7].From)
		}

		type counts struct {
			tags, projects                []int
			completed, withDeadline, late int
		}

		want := map[string]counts{
			"2026-W41": {[]int{450, 0, 120, 0, 0, 0}, []int{450, 0, 0, 0}, 3, 3, 0},
			"2026-W42": {[]int{180, 435, 180, 40, 0, 0}, []int{180, 435, 40, 0}, 1, 1, 0},
		}

		for _, week := range stats.Weeks {
			expected, ok := want[week.Week]
			if !ok {
				expected = counts{tags: make([]int, 6), projects: make([]int, 4)}
			}

			if !slices.Equal(week.TagMinutes, expected.tags) {
				t.Errorf("%s tagMinutes: got %v, want %v", week.Week, week.TagMinutes, expected.tags)
			}

			if !slices.Equal(week.ProjectMinutes, expected.projects) {
				t.Errorf("%s projectMinutes: got %v, want %v", week.Week, week.ProjectMinutes, expected.projects)
			}

			got := [3]int{week.CompletedCount, week.CompletedWithDeadlineCount, week.CompletedLateCount}
			if got != [3]int{expected.completed, expected.withDeadline, expected.late} {
				t.Errorf("%s completed / with Deadline / late: got %v, want %d %d %d", week.Week, got, expected.completed, expected.withDeadline, expected.late)
			}
		}

		if len(stats.Months) != 3 {
			t.Fatalf("months: got %v, want 2026-08, 2026-09, 2026-10", stats.Months)
		}

		checkMonth(t, stats.Months[0], "2026-08", 0, nil)
		checkMonth(t, stats.Months[1], "2026-09", 0, nil)
		checkMonth(t, stats.Months[2], "2026-10", 2, floatPtr((10.0/15.0+330.0/300.0)/2))
	})

	t.Run("series", func(t *testing.T) {
		from, to := StatsRange(seedToday, 1)

		t.Run("7 Tags give 6 tag series and other", func(t *testing.T) {
			in := StatsInput{From: from, To: to, TaskTags: map[int64][]int64{}, TagOrder: []int64{1, 2, 3, 4, 5, 6, 7, 8}}

			for tag := int64(1); tag <= 7; tag++ {
				in.Entries = append(in.Entries, StatsEntry{TaskID: 100 + tag, ProjectID: 1, Date: "2026-10-13", Minutes: int(80 - 10*tag)})
				in.TaskTags[100+tag] = []int64{tag}
			}

			stats := Aggregate(in)

			checkSeries(t, "tagSeries", stats.TagSeries, []series{
				{StatsSeriesTag, 1, 70},
				{StatsSeriesTag, 2, 60},
				{StatsSeriesTag, 3, 50},
				{StatsSeriesTag, 4, 40},
				{StatsSeriesTag, 5, 30},
				{StatsSeriesTag, 6, 20},
				{StatsSeriesOther, 0, 10},
				{StatsSeriesUntagged, 0, 0},
			})

			if got := stats.Weeks[0].TagMinutes; !slices.Equal(got, []int{70, 60, 50, 40, 30, 20, 10, 0}) {
				t.Errorf("tagMinutes: got %v", got)
			}
		})

		t.Run("ties in name order, no series without Spent time, untagged", func(t *testing.T) {
			// Name order puts Tag 9 before Tag 3; Tag 5 has no entry in the period.
			in := StatsInput{
				From: from, To: to,
				Entries: []StatsEntry{
					{TaskID: 1, ProjectID: 1, Date: "2026-10-12", Minutes: 25},
					{TaskID: 2, ProjectID: 1, Date: "2026-10-18", Minutes: 25},
					{TaskID: 3, ProjectID: 1, Date: "2026-10-14", Minutes: 15},
					{TaskID: 4, ProjectID: 1, Date: "2026-10-11", Minutes: 500}, // before the period
				},
				TaskTags: map[int64][]int64{1: {3}, 2: {9}, 4: {5}},
				TagOrder: []int64{9, 5, 3},
			}

			stats := Aggregate(in)

			checkSeries(t, "tagSeries", stats.TagSeries, []series{
				{StatsSeriesTag, 9, 25},
				{StatsSeriesTag, 3, 25},
				{StatsSeriesOther, 0, 0},
				{StatsSeriesUntagged, 0, 15},
			})

			checkSeries(t, "projectSeries", stats.ProjectSeries, []series{
				{StatsSeriesProject, 1, 65}, {StatsSeriesOther, 0, 0},
			})
		})

		t.Run("a Task with several Tags counts in full for each", func(t *testing.T) {
			in := StatsInput{
				From: from, To: to,
				Entries:  []StatsEntry{{TaskID: 1, ProjectID: 1, Date: "2026-10-13", Minutes: 40}},
				TaskTags: map[int64][]int64{1: {1, 2, 3, 4, 5, 6, 7}},
				TagOrder: []int64{1, 2, 3, 4, 5, 6, 7},
			}

			stats := Aggregate(in)

			if got := stats.Weeks[0].TagMinutes; !slices.Equal(got, []int{40, 40, 40, 40, 40, 40, 40, 0}) {
				t.Errorf("tagMinutes: got %v", got)
			}

			if got := stats.Weeks[0].ProjectMinutes; !slices.Equal(got, []int{40, 0}) {
				t.Errorf("projectMinutes: got %v", got)
			}
		})

		t.Run("7 Projects give 6 project series and other, ties in sidebar order", func(t *testing.T) {
			in := StatsInput{From: from, To: to, ProjectOrder: []int64{16, 15, 14, 13, 12, 11, 10}}

			for project := int64(10); project <= 16; project++ {
				in.Entries = append(in.Entries, StatsEntry{TaskID: project, ProjectID: project, Date: "2026-10-15", Minutes: 30})
			}

			stats := Aggregate(in)

			checkSeries(t, "projectSeries", stats.ProjectSeries, []series{
				{StatsSeriesProject, 16, 30},
				{StatsSeriesProject, 15, 30},
				{StatsSeriesProject, 14, 30},
				{StatsSeriesProject, 13, 30},
				{StatsSeriesProject, 12, 30},
				{StatsSeriesProject, 11, 30},
				{StatsSeriesOther, 0, 30},
			})

			checkSeries(t, "tagSeries", stats.TagSeries, []series{
				{StatsSeriesOther, 0, 0}, {StatsSeriesUntagged, 0, 210},
			})
		})

		t.Run("no entry at all", func(t *testing.T) {
			stats := Aggregate(StatsInput{From: from, To: to})

			checkSeries(t, "tagSeries", stats.TagSeries, []series{{StatsSeriesOther, 0, 0}, {StatsSeriesUntagged, 0, 0}})
			checkSeries(t, "projectSeries", stats.ProjectSeries, []series{{StatsSeriesOther, 0, 0}})

			if len(stats.Weeks) != 1 || !slices.Equal(stats.Weeks[0].TagMinutes, []int{0, 0}) || !slices.Equal(stats.Weeks[0].ProjectMinutes, []int{0}) {
				t.Errorf("weeks: got %+v", stats.Weeks)
			}

			if len(stats.Months) != 1 {
				t.Fatalf("months: got %v", stats.Months)
			}

			checkMonth(t, stats.Months[0], "2026-10", 0, nil)
		})
	})

	t.Run("medians_and_late", func(t *testing.T) {
		from, to := StatsRange("2026-11-04", 2) // 2026-10-26 … 2026-11-08
		deadline := *moment(t, "2026-10-27 18:00")

		in := StatsInput{
			From: from, To: to,
			Completions: []StatsCompletion{
				// October: 4 ratios 0.5, 3, 1, 2 → (1 + 2) / 2.
				{TaskID: 1, Date: "2026-10-27", CompletedAt: deadline, DeadlineAt: &deadline, Estimate: intPtr(60), Spent: 30},
				{TaskID: 2, Date: "2026-10-28", CompletedAt: deadline + 1, DeadlineAt: &deadline, Estimate: intPtr(20), Spent: 60},
				{TaskID: 3, Date: "2026-10-30", CompletedAt: deadline + statsHourMs, Estimate: intPtr(45), Spent: 45},
				{TaskID: 4, Date: "2026-10-31", CompletedAt: deadline + 2*statsHourMs, DeadlineAt: &deadline, Estimate: intPtr(15), Spent: 30},
				// No Estimate: counted as Completed, not in the month.
				{TaskID: 5, Date: "2026-10-29", CompletedAt: deadline - statsHourMs, DeadlineAt: &deadline},
				// November: 3 ratios 0, 4, 0.25 → 0.25.
				{TaskID: 6, Date: "2026-11-02", CompletedAt: deadline, Estimate: intPtr(30), Spent: 0},
				{TaskID: 7, Date: "2026-11-03", CompletedAt: deadline, Estimate: intPtr(10), Spent: 40},
				{TaskID: 8, Date: "2026-11-08", CompletedAt: deadline, Estimate: intPtr(40), Spent: 10},
				// Outside the period.
				{TaskID: 9, Date: "2026-11-09", CompletedAt: deadline, Estimate: intPtr(1), Spent: 100},
			},
		}

		stats := Aggregate(in)

		if len(stats.Weeks) != 2 {
			t.Fatalf("weeks: got %+v", stats.Weeks)
		}

		// Week 2026-W44: Tasks 1–5; with a Deadline 1, 2, 4, 5; late 2 and 4 (Task 1
		// is Completed at its Deadline moment, so it is not late).
		first := weekOf(t, stats, "2026-W44")
		if got := [3]int{first.CompletedCount, first.CompletedWithDeadlineCount, first.CompletedLateCount}; got != [3]int{5, 4, 2} {
			t.Errorf("2026-W44 completed / with Deadline / late: got %v, want [5 4 2]", got)
		}

		second := weekOf(t, stats, "2026-W45")
		if got := [3]int{second.CompletedCount, second.CompletedWithDeadlineCount, second.CompletedLateCount}; got != [3]int{3, 0, 0} {
			t.Errorf("2026-W45 completed / with Deadline / late: got %v, want [3 0 0]", got)
		}

		if len(stats.Months) != 2 {
			t.Fatalf("months: got %v", stats.Months)
		}

		checkMonth(t, stats.Months[0], "2026-10", 4, floatPtr(1.5))
		checkMonth(t, stats.Months[1], "2026-11", 3, floatPtr(0.25))
	})
}
