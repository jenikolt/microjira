// slack_test.go proves AC-2 of task 054 with the seed inputs of seed.md.

package planning

import (
	"testing"
	"time"

	"microjira/internal/tz"
)

// TestSlack pins the Slack of seed.md "Slack (phase C1)" and the edge cases of
// the P-24 Slack rule (AC-2).
func TestSlack(t *testing.T) {
	cal := seedCalendar()

	vacation := Calendar{
		Rules:           append(seedRules(), Rule{TagID: tagHome, Start: "2026-10-15", End: "2026-10-16", Capacity: intPtr(0)}),
		DefaultCapacity: 240,
	}

	cases := []struct {
		name     string
		deadline string
		overdue  bool
		estimate *int
		spent    int
		cal      Calendar
		want     int
	}{
		{"Подготовить отчёт за квартал", "2026-10-17", false, intPtr(360), 210, cal, 3},
		{"Починить кран на кухне", "2026-10-14", false, intPtr(60), 30, cal, 0},
		{"Выбрать плитку для ванной", "2026-10-16", false, nil, 0, cal, 3},
		{"Покрасить стены в спальне", "2026-10-18", false, intPtr(480), 300, cal, 4},
		{"Overdue, no remaining work", "2026-10-13", true, nil, 0, cal, 0},
		{"Overdue, Spent time over the Estimate", "2026-10-13", true, intPtr(60), 90, cal, 0},
		{"Overdue, 300 minutes left", "2026-10-13", true, intPtr(300), 0, cal, -2},
		{"Deadline today, 300 minutes left", "2026-10-14", false, intPtr(300), 0, cal, -1},
		{"Deadline D+3, no remaining work", "2026-10-17", false, nil, 0, cal, 4},
		{"Deadline D+3, capacity 0 on D+1 and D+2", "2026-10-17", false, nil, 0, vacation, 2},
		{"Deadline D+3, work over the capacity 0 dates", "2026-10-17", false, intPtr(300), 0, vacation, 0},
		{"Deadline D+3, 600 minutes, 240 short", "2026-10-17", false, intPtr(600), 0, vacation, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			remaining := RemainingMinutes(tc.estimate, tc.spent)
			if got := Slack(seedToday, tc.deadline, tc.overdue, remaining, tc.cal); got != tc.want {
				t.Errorf("Slack(%s, remaining %d): got %d, want %d", tc.deadline, remaining, got, tc.want)
			}
		})
	}

	t.Run("the weekly count past the rule dates equals the walk", func(t *testing.T) {
		// The work fills 2026-10-14 to 2026-10-16 (3 × 240); 2026-10-17 and
		// 2026-10-18 are walked (the last rule date), then 2026-10-19 to
		// 2027-10-17 are 52 weeks of 7 dates with capacity.
		got := Slack(seedToday, "2027-10-17", false, 720, cal)
		if want := 2 + 52*7; got != want {
			t.Errorf("Slack: got %d, want %d", got, want)
		}

		weekdaysOnly := Calendar{Rules: []Rule{{TagID: tagHome, Weekdays: 96, Capacity: intPtr(0)}}, DefaultCapacity: 240}
		// 2026-10-14 (Wed) to 2026-10-27 (Tue): 14 dates, 4 of them weekend.
		if got := Slack(seedToday, "2026-10-27", false, 0, weekdaysOnly); got != 10 {
			t.Errorf("Slack weekdays only: got %d, want 10", got)
		}
	})

	t.Run("work past the rule dates skips whole weeks like the walk", func(t *testing.T) {
		weekdaysOnly := Calendar{Rules: []Rule{{TagID: tagHome, Weekdays: 96, Capacity: intPtr(0)}}, DefaultCapacity: 240}

		for i, c := range []Calendar{cal, vacation, weekdaysOnly} {
			for _, deadline := range []string{"2026-10-20", "2026-12-31", "2028-02-29"} {
				for _, remaining := range []int{1, 240, 1200, 1201, 6000, 50000, 500000} {
					got := Slack(seedToday, deadline, false, remaining, c)
					if want := walkSlack(t, deadline, remaining, c); got != want {
						t.Errorf("calendar %d: Slack(%s, remaining %d): got %d, want %d", i, deadline, remaining, got, want)
					}
				}
			}
		}
	})

	t.Run("no capacity past the rule dates ends the count", func(t *testing.T) {
		// Every date has capacity 0: the far Deadline is not walked date by
		// date, and all the work is left.
		none := Calendar{Rules: []Rule{{TagID: tagHome, Weekdays: 127, Capacity: intPtr(0)}}, DefaultCapacity: 240}
		if got := Slack(seedToday, "9999-12-31", false, 300, none); got != -2 {
			t.Errorf("Slack no capacity: got %d, want -2", got)
		}

		// Work over 100 weeks of weekdays, the Deadline in year 9999.
		weekdaysOnly := Calendar{Rules: []Rule{{TagID: tagHome, Weekdays: 96, Capacity: intPtr(0)}}, DefaultCapacity: 240}
		if got, want := Slack(seedToday, "9999-12-31", false, 100*1200, weekdaysOnly), walkSlack(t, "9999-12-31", 100*1200, weekdaysOnly); got != want {
			t.Errorf("Slack year 9999: got %d, want %d", got, want)
		}
	})
}

// walkSlack is the P-24 Slack rule walked date by date, the reference of the
// weekly shortcuts of Slack.
func walkSlack(t *testing.T, deadline string, remaining int, cal Calendar) int {
	t.Helper()

	start, err := time.Parse(tz.LocalDateLayout, seedToday)
	if err != nil {
		t.Fatal(err)
	}

	end, err := time.Parse(tz.LocalDateLayout, deadline)
	if err != nil {
		t.Fatal(err)
	}

	left, free := remaining, 0

	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		capacity := cal.CapacityOn(day.Format(tz.LocalDateLayout))
		switch {
		case capacity <= 0:
		case left > 0:
			left -= min(left, capacity)
		default:
			free++
		}
	}

	if left > 0 {
		return -ceilDiv(left, max(cal.DefaultCapacity, 1))
	}

	return free
}

// TestWorkMinutes pins the remaining work of P-24.
func TestWorkMinutes(t *testing.T) {
	cases := []struct {
		estimate        *int
		spent           int
		remaining, work int
	}{
		{intPtr(60), 20, 40, 40},
		{nil, 0, 0, 30},
		{nil, 45, 0, 30},
		{intPtr(60), 90, 0, 0},
	}

	for _, tc := range cases {
		if got := RemainingMinutes(tc.estimate, tc.spent); got != tc.remaining {
			t.Errorf("RemainingMinutes(%v, %d): got %d, want %d", tc.estimate, tc.spent, got, tc.remaining)
		}

		if got := WorkMinutes(tc.estimate, tc.spent); got != tc.work {
			t.Errorf("WorkMinutes(%v, %d): got %d, want %d", tc.estimate, tc.spent, got, tc.work)
		}
	}
}
