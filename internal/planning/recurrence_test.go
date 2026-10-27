// recurrence_test.go proves AC-3 of task 057: the next Deadline date of a
// Recurrence (P-27), with its example 31 Jan → 28 Feb → 31 Mar and the seed
// value 2026-11-13 of seed.md "Recurrence".
package planning

import "testing"

// TestNextDeadlineDate is AC-3.
func TestNextDeadlineDate(t *testing.T) {
	const (
		monday   uint8 = 1 << 0
		thursday uint8 = 1 << 3
	)

	cases := []struct {
		name      string
		rule      Recurrence
		prev      string
		completed string
		today     string
		want      string
	}{
		{"daily_catches_up_to_today", Recurrence{Kind: RecurrenceDaily}, "2026-10-10", "2026-10-14", "2026-10-14", "2026-10-14"},
		{"daily_next_day", Recurrence{Kind: RecurrenceDaily}, "2026-10-20", "2026-10-14", "2026-10-14", "2026-10-21"},
		{"weekdays_after_prev", Recurrence{Kind: RecurrenceWeekdays, Weekdays: monday | thursday}, "2026-10-15", "2026-10-14", "2026-10-14", "2026-10-19"},
		{"weekdays_keep_going_to_today", Recurrence{Kind: RecurrenceWeekdays, Weekdays: monday | thursday}, "2026-10-01", "2026-10-14", "2026-10-14", "2026-10-15"},
		{"monthly_31_to_february", Recurrence{Kind: RecurrenceMonthly, MonthDay: 31}, "2026-01-31", "2026-01-15", "2026-01-15", "2026-02-28"},
		{"monthly_back_to_31", Recurrence{Kind: RecurrenceMonthly, MonthDay: 31}, "2026-02-28", "2026-01-15", "2026-01-15", "2026-03-31"},
		{"monthly_seed", Recurrence{Kind: RecurrenceMonthly, MonthDay: 13}, "2026-10-13", "2026-10-14", "2026-10-14", "2026-11-13"},
		{"monthly_moved_earlier", Recurrence{Kind: RecurrenceMonthly, MonthDay: 20}, "2026-10-05", "2026-10-05", "2026-10-05", "2026-10-20"},
		{"monthly_31_in_february", Recurrence{Kind: RecurrenceMonthly, MonthDay: 31}, "2026-02-10", "2026-02-10", "2026-02-10", "2026-02-28"},
		{"monthly_without_day_takes_prev", Recurrence{Kind: RecurrenceMonthly}, "2026-10-13", "2026-10-14", "2026-10-14", "2026-11-13"},
		{"monthly_december_to_january", Recurrence{Kind: RecurrenceMonthly, MonthDay: 15}, "2026-12-15", "2026-12-15", "2026-12-15", "2027-01-15"},
		{"after_completion", Recurrence{Kind: RecurrenceAfterCompletion, IntervalDays: 7}, "2026-10-01", "2026-10-14", "2026-10-14", "2026-10-21"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NextDeadlineDate(tc.rule, tc.prev, tc.completed, tc.today); got != tc.want {
				t.Errorf("NextDeadlineDate(%+v, %s, %s, %s): got %q, want %q",
					tc.rule, tc.prev, tc.completed, tc.today, got, tc.want)
			}
		})
	}
}
