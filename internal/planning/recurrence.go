// recurrence.go holds the next-Deadline rule of a Recurrence (P-27): which local
// date the one copy of a Completed Task gets. It works on `YYYY-MM-DD` strings
// with no clock (A-9); the caller keeps the time of day.

package planning

import (
	"time"

	"microjira/internal/tz"
)

// The kinds of a Recurrence (P-27, data-model.md 00013 `task_recurrences.kind`).
const (
	RecurrenceDaily           = "daily"
	RecurrenceWeekdays        = "weekdays"
	RecurrenceMonthly         = "monthly"
	RecurrenceAfterCompletion = "after_completion"
)

// daysPerWeek bounds the weekday search: within seven days every set bit
// appears once.
const daysPerWeek = 7

// Recurrence is one rule of P-27 as the next-Deadline rule reads it: the kind,
// the weekday bitmask of `weekdays` (bit n − 1 = ISO weekday n), the N of
// `after_completion` and the day number of `monthly` (0 = none yet: the day
// of the previous Deadline).
type Recurrence struct {
	Kind         string
	Weekdays     uint8
	IntervalDays int
	MonthDay     int
}

// NextDeadlineDate answers the local Deadline date of the copy (P-27) from the
// previous Deadline date, the local date of the completion and today, all
// `YYYY-MM-DD`:
//
//   - daily: the later of prev + 1 and today;
//   - weekdays: the first date after prev with its weekday bit set, and the
//     next such dates while the date is before today;
//   - monthly: from the month of prev on, the day min(MonthDay, last day of the
//     month); the first such date after prev and not before today;
//   - after_completion: completedDate + IntervalDays.
//
// A date that does not parse, an unknown kind or a `weekdays` rule without a
// bit gives "".
func NextDeadlineDate(r Recurrence, prevDate, completedDate, today string) string {
	switch r.Kind {
	case RecurrenceDaily:
		next := AddDays(prevDate, 1)
		if next == "" || next >= today {
			return next
		}

		return today
	case RecurrenceWeekdays:
		return nextWeekday(r.Weekdays, prevDate, today)
	case RecurrenceMonthly:
		return nextMonthDay(r.MonthDay, prevDate, today)
	case RecurrenceAfterCompletion:
		return AddDays(completedDate, r.IntervalDays)
	default:
		return ""
	}
}

// nextWeekday is the weekdays rule: the first date after prev whose bit is
// set, then on while that date is before today.
func nextWeekday(mask uint8, prevDate, today string) string {
	if mask == 0 {
		return ""
	}

	date := prevDate

	for {
		date = nextWeekdayAfter(mask, date)
		if date == "" || date >= today {
			return date
		}
	}
}

// nextWeekdayAfter is the first date after date whose ISO weekday bit is set
// in mask; "" for a date that does not parse.
func nextWeekdayAfter(mask uint8, date string) string {
	for step := 1; step <= daysPerWeek; step++ {
		next := AddDays(date, step)
		if next == "" {
			return ""
		}

		if mask&(1<<(IsoWeekday(next)-1)) != 0 {
			return next
		}
	}

	return ""
}

// nextMonthDay is the monthly rule. The search starts in the month of prev: a
// Deadline moved before the day number leaves a match later in that month.
func nextMonthDay(monthDay int, prevDate, today string) string {
	prev, err := time.Parse(tz.LocalDateLayout, prevDate)
	if err != nil {
		return ""
	}

	if monthDay == 0 {
		monthDay = prev.Day()
	}

	year, month := prev.Year(), prev.Month()

	for {
		date := clampedDate(year, month, monthDay).Format(tz.LocalDateLayout)
		if date > prevDate && date >= today {
			return date
		}

		month++
		if month > time.December {
			month = time.January
			year++
		}
	}
}

// clampedDate is day of the month, or the last day of a shorter month.
func clampedDate(year int, month time.Month, day int) time.Time {
	// Day 0 of the next month is the last day of this one.
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	return time.Date(year, month, min(day, last), 0, 0, 0, 0, time.UTC)
}
