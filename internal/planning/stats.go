// stats.go holds the Statistics of P-28 (phase E): the period of the last ISO
// weeks and the pure aggregation of Spent time, completions and Estimate
// accuracy over it. Statistics are aggregated per request; nothing is stored.

package planning

import (
	"slices"

	"microjira/internal/tz"
)

// statsTopSeries is the number of Tags or Projects that get a series of their
// own (P-28); the rest go into the series `other`.
const statsTopSeries = 6

// StatsSeriesKind is the kind of one Statistics series (block E/10).
type StatsSeriesKind string

const (
	StatsSeriesTag      StatsSeriesKind = "tag"
	StatsSeriesProject  StatsSeriesKind = "project"
	StatsSeriesOther    StatsSeriesKind = "other"
	StatsSeriesUntagged StatsSeriesKind = "untagged"
)

// StatsEntry is one Time entry dated inside the period, with the Project of
// its Task.
type StatsEntry struct {
	TaskID    int64
	ProjectID int64
	Date      string // work_date, a local date
	Minutes   int
}

// StatsCompletion is one Task Completed inside the period in a Final column of
// the kind completion.
type StatsCompletion struct {
	TaskID      int64
	Date        string // the local date of CompletedAt
	CompletedAt int64  // Unix ms
	DeadlineAt  *int64 // the Deadline moment in Unix ms; nil = no Deadline
	Estimate    *int   // minutes; nil = no Estimate
	Spent       int    // the total Spent time of the Task, all its Time entries
}

// StatsInput is everything Aggregate reads: the period, the rows of the five
// reads and the orders that break ties.
type StatsInput struct {
	From, To     string // the period, Monday … Sunday of its first and last weeks
	Entries      []StatsEntry
	TaskTags     map[int64][]int64 // the Tag set of every Task
	TagOrder     []int64           // every Tag, name order
	ProjectOrder []int64           // every Project, sidebar order
	Completions  []StatsCompletion
}

// StatsSeries is one series of a stacked bar: a Tag or a Project (ID), or the
// series `other` / `untagged` (ID nil), with its Spent time over the period.
type StatsSeries struct {
	Kind         StatsSeriesKind
	ID           *int64
	TotalMinutes int
}

// StatsWeek is one ISO week of the period. TagMinutes and ProjectMinutes hold
// one value per series, in the series order.
type StatsWeek struct {
	Week                       string // `YYYY-Www`
	From                       string // its Monday
	TagMinutes                 []int
	ProjectMinutes             []int
	CompletedCount             int
	CompletedWithDeadlineCount int
	CompletedLateCount         int
}

// StatsMonth is one calendar month that overlaps the period: the completions
// of the month that have an Estimate and the median of Spent / Estimate over
// them (nil when there are none).
type StatsMonth struct {
	Month       string // `YYYY-MM`
	TaskCount   int
	MedianRatio *float64
}

// Stats is the answer of Aggregate. Every list is non-nil.
type Stats struct {
	TagSeries     []StatsSeries
	ProjectSeries []StatsSeries
	Weeks         []StatsWeek
	Months        []StatsMonth
}

// StatsRange returns the period of the last `weeks` ISO weeks that end with the
// week of today (P-28): from = the Monday weeks − 1 weeks before the Monday of
// today's week, to = the Sunday of today's week.
func StatsRange(today string, weeks int) (from, to string) {
	monday := AddDays(today, 1-IsoWeekday(today))

	return AddDays(monday, -7*(weeks-1)), AddDays(monday, 6)
}

// Aggregate computes the four Statistics blocks of P-28 over in (blocks E/9 and
// E/10). It is pure: no clock, no location, no database. An entry or a
// completion dated outside From … To is not counted.
func Aggregate(in StatsInput) Stats {
	weeks, weekIndex := statsWeeks(in.From, in.To)

	// The entries of the period with the index of their week.
	type datedEntry struct {
		entry StatsEntry
		week  int
	}

	entries := make([]datedEntry, 0, len(in.Entries))

	for _, entry := range in.Entries {
		if index, ok := statsWeekOf(entry.Date, weekIndex); ok {
			entries = append(entries, datedEntry{entry: entry, week: index})
		}
	}

	// Totals over the period, by Tag (each Tag of a Task in full) and by Project.
	tagTotals := map[int64]int{}
	projectTotals := map[int64]int{}

	for _, dated := range entries {
		for _, tagID := range in.TaskTags[dated.entry.TaskID] {
			tagTotals[tagID] += dated.entry.Minutes
		}

		projectTotals[dated.entry.ProjectID] += dated.entry.Minutes
	}

	topTags := statsTop(tagTotals, in.TagOrder)
	topProjects := statsTop(projectTotals, in.ProjectOrder)

	tagSeries := statsSeries(StatsSeriesTag, topTags, true)
	projectSeries := statsSeries(StatsSeriesProject, topProjects, false)

	tagSlot := statsSlots(topTags)
	projectSlot := statsSlots(topProjects)
	tagOther, tagUntagged := len(topTags), len(topTags)+1
	projectOther := len(topProjects)

	for index := range weeks {
		weeks[index].TagMinutes = make([]int, len(tagSeries))
		weeks[index].ProjectMinutes = make([]int, len(projectSeries))
	}

	for _, dated := range entries {
		week := &weeks[dated.week]
		minutes := dated.entry.Minutes

		tags := in.TaskTags[dated.entry.TaskID]
		if len(tags) == 0 {
			week.TagMinutes[tagUntagged] += minutes
		}

		for _, tagID := range tags {
			if slot, ok := tagSlot[tagID]; ok {
				week.TagMinutes[slot] += minutes
			} else {
				week.TagMinutes[tagOther] += minutes
			}
		}

		if slot, ok := projectSlot[dated.entry.ProjectID]; ok {
			week.ProjectMinutes[slot] += minutes
		} else {
			week.ProjectMinutes[projectOther] += minutes
		}
	}

	for _, week := range weeks {
		for slot, minutes := range week.TagMinutes {
			tagSeries[slot].TotalMinutes += minutes
		}

		for slot, minutes := range week.ProjectMinutes {
			projectSeries[slot].TotalMinutes += minutes
		}
	}

	months, monthIndex := statsMonths(in.From, in.To)
	ratios := make([][]float64, len(months))

	for _, completion := range in.Completions {
		index, ok := statsWeekOf(completion.Date, weekIndex)
		if !ok {
			continue
		}

		week := &weeks[index]
		week.CompletedCount++

		if completion.DeadlineAt != nil {
			week.CompletedWithDeadlineCount++

			if completion.CompletedAt > *completion.DeadlineAt {
				week.CompletedLateCount++
			}
		}

		if completion.Estimate != nil && *completion.Estimate > 0 {
			if month, ok := monthIndex[completion.Date[:7]]; ok {
				ratios[month] = append(ratios[month], float64(completion.Spent)/float64(*completion.Estimate))
			}
		}
	}

	for index := range months {
		months[index].TaskCount = len(ratios[index])
		months[index].MedianRatio = statsMedian(ratios[index])
	}

	return Stats{
		TagSeries:     tagSeries,
		ProjectSeries: projectSeries,
		Weeks:         weeks,
		Months:        months,
	}
}

// statsWeeks returns every ISO week from the week of from to the week of to,
// oldest first, and the index of each by its `YYYY-Www`.
func statsWeeks(from, to string) ([]StatsWeek, map[string]int) {
	weeks := make([]StatsWeek, 0)
	index := map[string]int{}

	if from == "" || to == "" || from > to {
		return weeks, index
	}

	for monday := AddDays(from, 1-IsoWeekday(from)); monday != "" && monday <= to; monday = AddDays(monday, 7) {
		week, err := tz.IsoWeek(monday)
		if err != nil {
			break
		}

		index[week] = len(weeks)
		weeks = append(weeks, StatsWeek{Week: week, From: monday})
	}

	return weeks, index
}

// statsWeekOf returns the index of the week that holds date.
func statsWeekOf(date string, weekIndex map[string]int) (int, bool) {
	week, err := tz.IsoWeek(date)
	if err != nil {
		return 0, false
	}

	index, ok := weekIndex[week]

	return index, ok
}

// statsMonths returns every calendar month that overlaps from … to, oldest
// first, and the index of each by its `YYYY-MM`.
func statsMonths(from, to string) ([]StatsMonth, map[string]int) {
	months := make([]StatsMonth, 0)
	index := map[string]int{}

	if len(from) < 10 || len(to) < 10 || from > to {
		return months, index
	}

	last := to[:7]

	for first := from[:8] + "01"; first != "" && first[:7] <= last; first = statsNextMonth(first) {
		index[first[:7]] = len(months)
		months = append(months, StatsMonth{Month: first[:7]})
	}

	return months, index
}

// statsNextMonth returns the first day of the month after the one that starts
// on first.
func statsNextMonth(first string) string {
	// 31 days after the 1st always lands in the next month.
	next := AddDays(first, 31)
	if next == "" {
		return ""
	}

	return next[:8] + "01"
}

// statsTop ranks the ids whose total is above 0 by total, most first, ties in
// order (P-28, block E/10), and returns the first statsTopSeries of them. An id
// missing from order ranks after those in it, ascending.
func statsTop(totals map[int64]int, order []int64) []int64 {
	ranked := make([]int64, 0, len(totals))
	seen := make(map[int64]bool, len(order))

	for _, id := range order {
		if !seen[id] && totals[id] > 0 {
			ranked = append(ranked, id)
		}

		seen[id] = true
	}

	extra := make([]int64, 0)

	for id, total := range totals {
		if !seen[id] && total > 0 {
			extra = append(extra, id)
		}
	}

	slices.Sort(extra)
	ranked = append(ranked, extra...)

	slices.SortStableFunc(ranked, func(a, b int64) int {
		return totals[b] - totals[a]
	})

	if len(ranked) > statsTopSeries {
		ranked = ranked[:statsTopSeries]
	}

	return ranked
}

// statsSeries returns the series of the top ids, then `other` and, for Tags,
// `untagged`; every total starts at 0.
func statsSeries(kind StatsSeriesKind, top []int64, untagged bool) []StatsSeries {
	series := make([]StatsSeries, 0, len(top)+2)

	for _, id := range top {
		series = append(series, StatsSeries{Kind: kind, ID: &id})
	}

	series = append(series, StatsSeries{Kind: StatsSeriesOther})

	if untagged {
		series = append(series, StatsSeries{Kind: StatsSeriesUntagged})
	}

	return series
}

// statsSlots maps each top id to its series index.
func statsSlots(top []int64) map[int64]int {
	slots := make(map[int64]int, len(top))

	for index, id := range top {
		slots[id] = index
	}

	return slots
}

// statsMedian returns the median of values, the mean of the two middle values
// for an even count, and nil for none.
func statsMedian(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}

	sorted := slices.Clone(values)
	slices.Sort(sorted)

	middle := len(sorted) / 2
	median := sorted[middle]

	if len(sorted)%2 == 0 {
		median = (sorted[middle-1] + sorted[middle]) / 2
	}

	return &median
}
