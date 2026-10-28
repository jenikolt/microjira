// cycle.go holds the Cycle of P-29 (phase D): the prediction of the next
// periods from the recorded ones, and the Tags the mapping gives to recorded and
// predicted dates. Dates are local `YYYY-MM-DD` strings (A-9); no clock, no
// location.

package planning

import (
	"cmp"
	"math"
	"slices"
	"time"

	"microjira/internal/tz"
)

const (
	// maxCycleLength is the longest cycle the prediction counts (P-29).
	maxCycleLength = 99
	// minRecordedCycles is the number of cycles from which the recorded values
	// replace the usual ones (P-29).
	minRecordedCycles = 3
	// cycleSample is the most recent cycles (and ended periods) a median uses.
	cycleSample = 6
	// predictedPeriods is the number of predicted periods (P-29, F-13 (b)).
	predictedPeriods = 3
	// narrowBandDeviation is the standard deviation below which the band is
	// ±1 day instead of ±2 (P-29).
	narrowBandDeviation = 1.5
)

// Period is one recorded period: its start and, when recorded, its last day.
type Period struct {
	Start string
	End   string // "" = not recorded
}

// PredictedPeriod is one predicted period, first to last day.
type PredictedPeriod struct {
	Start string
	End   string
}

// Prediction is what PredictCycle derives from the recorded periods. The zero
// value means no period is recorded.
type Prediction struct {
	CycleLengthDays int
	PeriodDays      int
	RecordedCycles  int
	BandDays        int // the band around a predicted start; it gives no Tags
	Periods         []PredictedPeriod
}

// PredictCycle predicts the next periods (P-29, F-3 (a), F-13 (b)):
//   - the cycle lengths are the days between consecutive starts, without the
//     ones above 99 days; each one left is a recorded cycle;
//   - from 3 recorded cycles the cycle length is the median of the last 6 at
//     most, with a band of ±1 day when their population standard deviation is
//     below 1.5 days, else ±2; before that usualLength stands in, band ±2;
//   - from 3 recorded cycles and 3 ended periods the period length is the
//     median of the last 6 ended periods at most, else usualPeriod;
//   - the predicted periods are the first 3 after the last start, a cycle
//     length apart, that end today or later, oldest first.
//
// No period gives the zero Prediction.
func PredictCycle(periods []Period, usualLength, usualPeriod int, today string) Prediction {
	if len(periods) == 0 {
		return Prediction{}
	}

	sorted := slices.Clone(periods)
	slices.SortFunc(sorted, func(a, b Period) int { return cmp.Compare(a.Start, b.Start) })

	lengths := make([]int, 0, len(sorted)-1)
	for i := 1; i < len(sorted); i++ {
		if length := daysBetween(sorted[i-1].Start, sorted[i].Start); length <= maxCycleLength {
			lengths = append(lengths, length)
		}
	}

	prediction := Prediction{
		CycleLengthDays: usualLength,
		PeriodDays:      usualPeriod,
		RecordedCycles:  len(lengths),
		BandDays:        2,
	}

	if prediction.RecordedCycles >= minRecordedCycles {
		recent := lastN(lengths, cycleSample)
		prediction.CycleLengthDays = median(recent)

		if populationDeviation(recent) < narrowBandDeviation {
			prediction.BandDays = 1
		}

		ended := make([]int, 0, len(sorted))
		for _, period := range sorted {
			if period.End != "" {
				ended = append(ended, daysBetween(period.Start, period.End)+1)
			}
		}

		if len(ended) >= minRecordedCycles {
			prediction.PeriodDays = median(lastN(ended, cycleSample))
		}
	}

	prediction.Periods = predictPeriods(
		sorted[len(sorted)-1].Start, prediction.CycleLengthDays, prediction.PeriodDays, today)

	return prediction
}

// predictPeriods returns the first predictedPeriods periods after lastStart,
// length days apart and periodDays long, whose last day is today or later.
func predictPeriods(lastStart string, length, periodDays int, today string) []PredictedPeriod {
	out := make([]PredictedPeriod, 0, predictedPeriods)
	if length < 1 {
		return out
	}

	// The smallest k ≥ 1 with lastStart + k·length + periodDays − 1 ≥ today.
	k := 1
	if behind := daysBetween(lastStart, today) - (periodDays - 1); behind > length {
		k = (behind + length - 1) / length
	}

	for ; len(out) < predictedPeriods; k++ {
		start := AddDays(lastStart, k*length)
		end := AddDays(start, periodDays-1)

		if end >= today {
			out = append(out, PredictedPeriod{Start: start, End: end})
		}
	}

	return out
}

// CycleMapping is the mapping of P-29: «Дни менструации → тег …» and «За N
// дней до начала → тег …». 0 = not set; the pre mapping is active only when
// PreTag and PreDays are both set.
type CycleMapping struct {
	PeriodTag int64
	PreTag    int64
	PreDays   int
}

// preActive reports whether the mapping «За N дней до начала» is set.
func (m CycleMapping) preActive() bool {
	return m.PreTag != 0 && m.PreDays > 0
}

// span is a closed range of local dates.
type span struct {
	from, to string
}

// contains reports whether date lies in the span.
func (s span) contains(date string) bool {
	return date >= s.from && date <= s.to
}

// spans are the date ranges that give one Tag, from recorded or from
// predicted periods.
type spans struct {
	period []span // the period days
	pre    []span // the PreDays dates before each start
}

// add records the period from start to end and its pre dates.
func (s *spans) add(start, end string, m CycleMapping) {
	s.period = append(s.period, span{from: start, to: end})

	if m.preActive() {
		s.pre = append(s.pre, span{from: AddDays(start, -m.PreDays), to: AddDays(start, -1)})
	}
}

// tagsOn appends the Tags the spans give to date.
func (s *spans) tagsOn(date string, m CycleMapping, ids []int64) []int64 {
	if m.PeriodTag != 0 && slices.ContainsFunc(s.period, func(sp span) bool { return sp.contains(date) }) {
		ids = append(ids, m.PeriodTag)
	}

	if m.preActive() && slices.ContainsFunc(s.pre, func(sp span) bool { return sp.contains(date) }) {
		ids = append(ids, m.PreTag)
	}

	return ids
}

// CycleDays answers which Cycle Tags a date carries (P-29, F-14 (a)).
type CycleDays struct {
	mapping   CycleMapping
	recorded  spans
	predicted spans
}

// NewCycleDays builds the Cycle days of the recorded periods and the
// prediction p under the mapping m. A recorded period without an end is a
// running one: it covers p.PeriodDays days from its start (F-14 (a)).
func NewCycleDays(periods []Period, p Prediction, m CycleMapping) *CycleDays {
	days := &CycleDays{mapping: m}

	for _, period := range periods {
		end := period.End
		if end == "" {
			end = AddDays(period.Start, p.PeriodDays-1)
		}

		days.recorded.add(period.Start, end, m)
	}

	for _, period := range p.Periods {
		days.predicted.add(period.Start, period.End, m)
	}

	return days
}

// TagsOn returns the Cycle Tags of date and, of those, the ones only predicted
// days give (a Tag a recorded day also gives on date is not predicted). The
// band around a predicted start gives no Tag. Both lists are ascending; callers
// order them with InNameOrder.
func (c *CycleDays) TagsOn(date string) (tags, predicted []int64) {
	recorded := c.recorded.tagsOn(date, c.mapping, nil)
	predicted = c.predicted.tagsOn(date, c.mapping, nil)

	tags = append(slices.Clone(recorded), predicted...)
	slices.Sort(tags)
	tags = slices.Compact(tags)

	predicted = slices.DeleteFunc(predicted, func(id int64) bool { return slices.Contains(recorded, id) })
	slices.Sort(predicted)
	predicted = slices.Compact(predicted)

	if tags == nil {
		tags = []int64{}
	}

	if predicted == nil {
		predicted = []int64{}
	}

	return tags, predicted
}

// MappedTags returns the Tags of the mapping: the period Tag and the active pre
// Tag, ascending, each once (the binding Tags of P-23, phase D).
func (c *CycleDays) MappedTags() []int64 {
	ids := make([]int64, 0, 2)

	if c.mapping.PeriodTag != 0 {
		ids = append(ids, c.mapping.PeriodTag)
	}

	if c.mapping.preActive() {
		ids = append(ids, c.mapping.PreTag)
	}

	slices.Sort(ids)

	return slices.Compact(ids)
}

// daysBetween returns the days from a to b (negative when b is before a). A
// date that does not parse counts as 0001-01-01.
func daysBetween(a, b string) int {
	from, _ := time.Parse(tz.LocalDateLayout, a)
	to, _ := time.Parse(tz.LocalDateLayout, b)

	return int(math.Round(to.Sub(from).Hours() / 24))
}

// lastN returns the last n values of values (all of them when fewer).
func lastN(values []int, n int) []int {
	if len(values) > n {
		return values[len(values)-n:]
	}

	return values
}

// median returns the median of values, the mean of the two middle values
// rounded half up for an even count. values is not empty and positive.
func median(values []int) int {
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}

	return (sorted[mid-1] + sorted[mid] + 1) / 2
}

// populationDeviation returns the population standard deviation of values.
func populationDeviation(values []int) float64 {
	var sum float64
	for _, v := range values {
		sum += float64(v)
	}

	mean := sum / float64(len(values))

	var squares float64
	for _, v := range values {
		squares += (float64(v) - mean) * (float64(v) - mean)
	}

	return math.Sqrt(squares / float64(len(values)))
}
