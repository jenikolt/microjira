// Package planning holds the pure planning rules of the phases A–D (A-3): no
// database, no clock and no I/O. "Now" and "today" are parameters, and dates are
// local `YYYY-MM-DD` strings; only the auto-archive cutoff takes a
// *time.Location, because it returns a moment.
package planning

import (
	"fmt"
	"time"

	"microjira/internal/tz"
)

// midnight is the local time of day the auto-archive cutoff starts at (P-13).
const midnight = "00:00"

// AutoArchiveCutoff returns the cutoff of auto-archive (P-13, phase A) as Unix
// ms: 00:00 of the local date `days` days before today in loc. A Completed Task
// whose last change is strictly before it is archived. The date arithmetic runs
// on the `YYYY-MM-DD` strings in UTC, so no DST transition shifts the date; the
// local midnight is resolved by tz.DeadlineAt (A-9).
func AutoArchiveCutoff(today string, days int, loc *time.Location) (int64, error) {
	if days < 0 {
		return 0, fmt.Errorf("auto-archive cutoff: days %d is negative", days)
	}

	day, err := time.Parse(tz.LocalDateLayout, today)
	if err != nil {
		return 0, fmt.Errorf("auto-archive cutoff: today %q: %w", today, err)
	}

	date := day.AddDate(0, 0, -days).Format(tz.LocalDateLayout)

	moment, err := tz.DeadlineAt(date, midnight, loc)
	if err != nil {
		return 0, fmt.Errorf("auto-archive cutoff: %w", err)
	}

	return moment.UnixMilli(), nil
}
