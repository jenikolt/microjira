// calendar.go holds the Day rules of P-24 (phase C1): which dates a rule covers,
// the Tags a date carries and its Day capacity.

package planning

import (
	"slices"
	"time"

	"microjira/internal/tz"
)

// Rule is one Day rule (P-24): a Tag, a set of weekdays and/or a date range,
// and an optional own Day capacity.
type Rule struct {
	TagID    int64
	Weekdays uint8  // bit n−1 = ISO weekday n; 0 = no weekday
	Start    string // "" = no date range
	End      string // "" with a Start = an open range
	Capacity *int   // the rule's own Day capacity in minutes; nil = none
}

// Covers reports whether the rule gives its Tag to date (P-24): weekdays only →
// the weekday is chosen; a range only → the date is inside it; both → both.
func (r Rule) Covers(date string) bool {
	return r.covers(date, IsoWeekday(date))
}

// covers is Covers with the ISO weekday of date already known.
func (r Rule) covers(date string, weekday int) bool {
	if r.Weekdays == 0 && r.Start == "" {
		return false
	}

	if r.Weekdays != 0 && (weekday < 1 || r.Weekdays&(1<<(weekday-1)) == 0) {
		return false
	}

	if r.Start != "" && (date < r.Start || (r.End != "" && date > r.End)) {
		return false
	}

	return true
}

// Calendar is what the planning rules know of the dates: the Day rules, the
// setting «Время на задачи в день» and, while «Учитывать цикл» is on, the Cycle
// days (P-29).
type Calendar struct {
	Rules           []Rule
	DefaultCapacity int        // the setting «Время на задачи в день»
	Cycle           *CycleDays // nil while the Cycle is off
}

// TagsOn returns the Tags date carries: the Tag of every covering rule and the
// Cycle Tags of the date (P-29), ascending, each once. Callers order them with
// InNameOrder.
func (c Calendar) TagsOn(date string) []int64 {
	ids := c.ruleTagsOn(date)

	if c.Cycle != nil {
		cycleTags, _ := c.Cycle.TagsOn(date)
		ids = append(ids, cycleTags...)
	}

	slices.Sort(ids)

	return slices.Compact(ids)
}

// PredictedOn returns the Tags of date that only a predicted Cycle date gives
// (P-24, P-29): the predicted Cycle Tags minus the ones a Day rule also gives,
// ascending; empty while the Cycle is off.
func (c Calendar) PredictedOn(date string) []int64 {
	if c.Cycle == nil {
		return []int64{}
	}

	_, predicted := c.Cycle.TagsOn(date)
	ruleTags := c.ruleTagsOn(date)

	return slices.DeleteFunc(predicted, func(id int64) bool { return slices.Contains(ruleTags, id) })
}

// ruleTagsOn returns the Tag of every Day rule that covers date, in rule order.
func (c Calendar) ruleTagsOn(date string) []int64 {
	weekday := IsoWeekday(date)
	ids := make([]int64, 0, len(c.Rules)+2)

	for _, rule := range c.Rules {
		if rule.covers(date, weekday) {
			ids = append(ids, rule.TagID)
		}
	}

	return ids
}

// CapacityOn returns the Day capacity of date in minutes (P-24): the smallest
// own capacity among the covering rules that have one, else the setting. 0
// means no time for Tasks on that date.
func (c Calendar) CapacityOn(date string) int {
	return c.capacityOn(date, IsoWeekday(date))
}

// capacityOn is CapacityOn with the ISO weekday of date already known.
func (c Calendar) capacityOn(date string, weekday int) int {
	capacity, found := 0, false

	for _, rule := range c.Rules {
		if rule.Capacity == nil || !rule.covers(date, weekday) {
			continue
		}

		if !found || *rule.Capacity < capacity {
			capacity, found = *rule.Capacity, true
		}
	}

	if !found {
		return c.DefaultCapacity
	}

	return capacity
}

// horizon returns the latest start or end date of any rule ("" when no rule has
// a range). After it, whether a rule covers a date depends only on the weekday,
// so the calendar repeats every week.
func (c Calendar) horizon() string {
	latest := ""

	for _, rule := range c.Rules {
		latest = max(latest, rule.Start, rule.End)
	}

	return latest
}

// workDatesFrom counts the dates from day to end, both included, whose Day
// capacity is above 0. day must be after the horizon: the count then follows
// the weekly pattern and needs no walk over every date.
func (c Calendar) workDatesFrom(day, end time.Time) int {
	days := daysFrom(day, end)
	if days <= 0 {
		return 0
	}

	perWeek, extra := 0, 0

	for offset := range 7 {
		date := day.AddDate(0, 0, offset)
		if c.capacityOn(date.Format(tz.LocalDateLayout), isoWeekday(date)) <= 0 {
			continue
		}

		perWeek++

		if offset < days%7 {
			extra++
		}
	}

	return days/7*perWeek + extra
}

// weekCapacityFrom returns the Day capacity of the 7 dates from day on, in
// minutes. day must be after the horizon: every later week then has the same
// capacity.
func (c Calendar) weekCapacityFrom(day time.Time) int {
	total := 0

	for offset := range 7 {
		date := day.AddDate(0, 0, offset)
		total += max(c.capacityOn(date.Format(tz.LocalDateLayout), isoWeekday(date)), 0)
	}

	return total
}

// daysFrom counts the dates from day to end, both included; 0 when end is
// before day. Both are UTC midnights; Unix seconds keep the count exact past the
// ~292 years a time.Duration holds.
func daysFrom(day, end time.Time) int {
	return max(int((end.Unix()-day.Unix())/86400)+1, 0)
}
