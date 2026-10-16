// Package tz is the one place that turns the Owner time zone into local dates
// and Deadline moments (A-9). It is pure Go: no database, no clock, and never
// time.Local.
package tz

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// LocalDateLayout is the layout of a local date on the wire and in the schema.
const LocalDateLayout = "2006-01-02"

// localZoneName is the one name time.LoadLocation accepts but A-9 forbids: it
// would make the machine's own zone the clock of the Instance.
const localZoneName = "Local"

// timeOfDayPattern matches a local time `HH:mm` in 24 h form. time.Parse is too
// permissive here: it accepts a one-digit hour such as `9:00`.
var timeOfDayPattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// isoWeekPattern matches an ISO week identifier `YYYY-Www`.
var isoWeekPattern = regexp.MustCompile(`^(\d{4})-W(\d{2})$`)

// LoadOwnerLocation returns the time zone an Instance runs on (A-9). The empty
// name means "not set yet" and yields UTC; `Local` is an error, because every
// moment of the Instance must be independent of the machine it runs on.
func LoadOwnerLocation(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}

	if name == localZoneName {
		return nil, fmt.Errorf("owner time zone %q is not a fixed IANA name", name)
	}

	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("owner time zone %q: %w", name, err)
	}

	return location, nil
}

// LocalToday returns the local date of now in location as `YYYY-MM-DD`: the
// "today" of P-7, of Time entry dates and of the Digest.
func LocalToday(location *time.Location, now time.Time) string {
	return now.In(location).Format(LocalDateLayout)
}

// DeadlineAt resolves the wall clock of a Deadline to its one absolute moment in
// location (A-9, P-7). An empty timeOfDay is a date-only Deadline and means
// 00:00 of the next local day; otherwise date and timeOfDay are the wall clock
// as written. A local moment the clock skips (DST gap) moves forward by the gap,
// and an ambiguous one (DST overlap) takes the earlier moment.
func DeadlineAt(date, timeOfDay string, location *time.Location) (time.Time, error) {
	day, err := time.Parse(LocalDateLayout, date)
	if err != nil {
		return time.Time{}, fmt.Errorf("deadline date %q: %w", date, err)
	}

	year, month, dayOfMonth := day.Date()

	if timeOfDay == "" {
		next := day.AddDate(0, 0, 1)
		year, month, dayOfMonth = next.Date()

		return resolveWallClock(year, month, dayOfMonth, 0, 0, location), nil
	}

	if !timeOfDayPattern.MatchString(timeOfDay) {
		return time.Time{}, fmt.Errorf("deadline time %q: want HH:mm", timeOfDay)
	}

	hour, _ := strconv.Atoi(timeOfDay[0:2])
	minute, _ := strconv.Atoi(timeOfDay[3:5])

	return resolveWallClock(year, month, dayOfMonth, hour, minute, location), nil
}

// IsoWeek returns the ISO week that holds a local date, as `YYYY-Www` (P-9).
func IsoWeek(date string) (string, error) {
	day, err := time.Parse(LocalDateLayout, date)
	if err != nil {
		return "", fmt.Errorf("iso week date %q: %w", date, err)
	}

	year, week := day.ISOWeek()

	return fmt.Sprintf("%04d-W%02d", year, week), nil
}

// WeekDates returns Monday … Sunday of an ISO week as local dates. week is
// `YYYY-Www`, and a number outside 1 … the number of ISO weeks of that year is
// an error. All arithmetic happens in UTC, which has no transitions.
func WeekDates(week string) ([7]string, error) {
	matches := isoWeekPattern.FindStringSubmatch(week)
	if matches == nil {
		return [7]string{}, fmt.Errorf("iso week %q: want YYYY-Www", week)
	}

	year, _ := strconv.Atoi(matches[1])
	number, _ := strconv.Atoi(matches[2])

	if weeks := weeksInYear(year); number < 1 || number > weeks {
		return [7]string{}, fmt.Errorf("iso week %q: year %d has %d weeks", week, year, weeks)
	}

	monday := weekOneMonday(year).AddDate(0, 0, 7*(number-1))

	var dates [7]string

	for index := range dates {
		dates[index] = monday.AddDate(0, 0, index).Format(LocalDateLayout)
	}

	return dates, nil
}

// resolveWallClock resolves one local wall clock to an absolute moment (A-9).
// time.Date moves a skipped moment (DST gap) forward by the gap; on an overlap
// it may answer the later of the two moments, so a moment that sits inside a
// zone interval which began with a backward jump is moved back by the jump.
func resolveWallClock(year int, month time.Month, day, hour, minute int, location *time.Location) time.Time {
	moment := time.Date(year, month, day, hour, minute, 0, 0, location)

	if start, _ := moment.ZoneBounds(); !start.IsZero() {
		_, offset := moment.Zone()

		_, offsetBefore := start.Add(-time.Second).Zone()

		if back := time.Duration(offsetBefore-offset) * time.Second; back > 0 && moment.Sub(start) < back {
			moment = moment.Add(-back)
		}
	}

	return moment
}

// weekOneMonday is the Monday of ISO week 1 of year: the Monday of the week
// that holds 4 January.
func weekOneMonday(year int) time.Time {
	januaryFourth := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	offset := (int(januaryFourth.Weekday()) + 6) % 7 // Monday = 0 … Sunday = 6

	return januaryFourth.AddDate(0, 0, -offset)
}

// weeksInYear is the number of ISO weeks of year: the week that holds
// 28 December is always the last one.
func weeksInYear(year int) int {
	_, week := time.Date(year, 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()

	return week
}
