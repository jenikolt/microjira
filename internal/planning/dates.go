// dates.go holds the date arithmetic of the planning rules (A-9): local dates are
// `YYYY-MM-DD` strings, and every step runs in UTC, so no DST transition shifts a
// date.

package planning

import (
	"time"

	"microjira/internal/tz"
)

// AddDays returns the local date n days after date (n < 0: before it). A date
// that does not parse gives "".
func AddDays(date string, n int) string {
	day, err := time.Parse(tz.LocalDateLayout, date)
	if err != nil {
		return ""
	}

	return day.AddDate(0, 0, n).Format(tz.LocalDateLayout)
}

// IsoWeekday returns the ISO weekday of date: 1 = Monday … 7 = Sunday. A date
// that does not parse gives 0.
func IsoWeekday(date string) int {
	day, err := time.Parse(tz.LocalDateLayout, date)
	if err != nil {
		return 0
	}

	return isoWeekday(day)
}

// isoWeekday maps a time.Weekday (Sunday = 0) to the ISO numbering.
func isoWeekday(day time.Time) int {
	if weekday := int(day.Weekday()); weekday != 0 {
		return weekday
	}

	return 7
}
