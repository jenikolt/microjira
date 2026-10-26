// slack.go holds the Slack of P-24 (phase C1).

package planning

import (
	"time"

	"microjira/internal/tz"
)

// Slack returns the Slack of a Task in days (P-24). Take the dates from today
// to deadlineDate, both included, whose Day capacity is above 0; spend
// remaining over them date by date, at most each date's capacity; Slack = the
// dates that took no work. When work is left after the last date, Slack is
// −ceil(left / the setting). An Overdue Task has no dates: 0 without remaining
// work, else −ceil(remaining / the setting). Dates that do not parse give 0.
func Slack(today, deadlineDate string, overdue bool, remaining int, cal Calendar) int {
	setting := max(cal.DefaultCapacity, 1)
	left := max(remaining, 0)

	if overdue {
		return -ceilDiv(left, setting)
	}

	start, err := time.Parse(tz.LocalDateLayout, today)
	if err != nil {
		return 0
	}

	end, err := time.Parse(tz.LocalDateLayout, deadlineDate)
	if err != nil {
		return 0
	}

	horizon := cal.horizon()
	free := 0

	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		date := day.Format(tz.LocalDateLayout)

		// With no work left past the last rule date, the calendar repeats
		// weekly: count the remaining dates without walking each one.
		if left == 0 && date > horizon {
			free += cal.workDatesFrom(day, end)

			break
		}

		capacity := cal.capacityOn(date, isoWeekday(day))
		if capacity <= 0 {
			continue
		}

		if left > 0 {
			left -= min(left, capacity)

			continue
		}

		free++
	}

	if left > 0 {
		return -ceilDiv(left, setting)
	}

	return free
}

// ceilDiv divides a ≥ 0 by b > 0, rounding up.
func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}
