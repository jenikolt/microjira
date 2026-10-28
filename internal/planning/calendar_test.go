// calendar_test.go proves AC-1 of task 054 and holds the seed inputs the
// planning tests share, transcribed from seed.md "Planning data".

package planning

import (
	"slices"
	"testing"
)

// The seed Tags (seed.md "Tags (phase B)"), with ids 1–8 in name order.
const (
	tagWeekend  int64 = 1 // выходной
	tagDacha    int64 = 2 // дача
	tagHome     int64 = 3 // дом
	tagHealth   int64 = 4 // здоровье, default high
	tagNoEnergy int64 = 5 // нет сил, incompatible спорт, тяжёлое
	tagWork     int64 = 6 // работа
	tagSport    int64 = 7 // спорт
	tagHeavy    int64 = 8 // тяжёлое
)

// seedToday is D+0 of the seed.md reference now (Wednesday).
const seedToday = "2026-10-14"

// seedTags returns the eight seed Tags.
func seedTags() Tags {
	return Tags{
		tagWeekend:  {NameKey: "выходной"},
		tagDacha:    {NameKey: "дача"},
		tagHome:     {NameKey: "дом"},
		tagHealth:   {NameKey: "здоровье", Default: ImportanceHigh},
		tagNoEnergy: {NameKey: "нет сил", Incompatible: []int64{tagSport, tagHeavy}},
		tagWork:     {NameKey: "работа"},
		tagSport:    {NameKey: "спорт"},
		tagHeavy:    {NameKey: "тяжёлое"},
	}
}

// intPtr returns a pointer to v.
func intPtr(v int) *int {
	return &v
}

// seedRules returns the three seed Day rules (seed.md "Day rules (phase C1)")
// at today 2026-10-14: D+2 – D+4 = 2026-10-16 – 2026-10-18.
func seedRules() []Rule {
	return []Rule{
		{TagID: tagWork, Weekdays: 31},
		{TagID: tagWeekend, Weekdays: 96, Capacity: intPtr(120)},
		{TagID: tagDacha, Start: "2026-10-16", End: "2026-10-18"},
	}
}

// seedCalendar returns the seed Day rules with the Day capacity setting 240.
func seedCalendar() Calendar {
	return Calendar{Rules: seedRules(), DefaultCapacity: 240}
}

// TestCalendar pins the date Tags and Day capacity of seed.md "Day capacity and
// date Tags (phase C1)" (AC-1).
func TestCalendar(t *testing.T) {
	cal := seedCalendar()
	tags := seedTags()

	cases := []struct {
		date     string
		capacity int
		tags     []int64
	}{
		{"2026-10-14", 240, []int64{tagWork}},
		{"2026-10-15", 240, []int64{tagWork}},
		{"2026-10-16", 240, []int64{tagDacha, tagWork}},
		{"2026-10-17", 120, []int64{tagWeekend, tagDacha}},
		{"2026-10-18", 120, []int64{tagWeekend, tagDacha}},
		{"2026-10-19", 240, []int64{tagWork}},
		{"2026-10-20", 240, []int64{tagWork}},
		{"2026-10-21", 240, []int64{tagWork}},
	}

	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			if got := cal.CapacityOn(tc.date); got != tc.capacity {
				t.Errorf("CapacityOn: got %d, want %d", got, tc.capacity)
			}

			if got := InNameOrder(cal.TagsOn(tc.date), tags); !slices.Equal(got, tc.tags) {
				t.Errorf("InNameOrder(TagsOn): got %v, want %v", got, tc.tags)
			}
		})
	}

	t.Run("TagsOn is ascending and each Tag once", func(t *testing.T) {
		twice := Calendar{Rules: append(seedRules(), Rule{TagID: tagWork, Start: "2026-10-14"}), DefaultCapacity: 240}
		if got := twice.TagsOn("2026-10-16"); !slices.Equal(got, []int64{tagDacha, tagWork}) {
			t.Errorf("TagsOn: got %v, want [%d %d]", got, tagDacha, tagWork)
		}
	})

	t.Run("the smallest own capacity wins, 0 included", func(t *testing.T) {
		vacation := Calendar{
			Rules:           append(seedRules(), Rule{TagID: tagHome, Start: "2026-10-17", Capacity: intPtr(0)}),
			DefaultCapacity: 240,
		}
		if got := vacation.CapacityOn("2026-10-17"); got != 0 {
			t.Errorf("CapacityOn(2026-10-17): got %d, want 0", got)
		}

		if got := vacation.CapacityOn("2026-10-16"); got != 240 {
			t.Errorf("CapacityOn(2026-10-16): got %d, want 240", got)
		}
	})

	t.Run("Covers", func(t *testing.T) {
		both := Rule{TagID: tagDacha, Weekdays: 96, Start: "2026-10-16", End: "2026-10-25"}
		openRange := Rule{TagID: tagDacha, Start: "2026-10-16"}

		checks := []struct {
			name string
			rule Rule
			date string
			want bool
		}{
			{"both: a chosen weekday inside the range", both, "2026-10-17", true},
			{"both: another weekday inside the range", both, "2026-10-16", false},
			{"both: a chosen weekday after the range", both, "2026-10-31", false},
			{"open range: the start", openRange, "2026-10-16", true},
			{"open range: years later", openRange, "2030-01-01", true},
			{"open range: before the start", openRange, "2026-10-15", false},
			{"one date", Rule{Start: "2026-10-16", End: "2026-10-16"}, "2026-10-16", true},
			{"no weekday and no range", Rule{TagID: tagDacha}, "2026-10-16", false},
		}

		for _, check := range checks {
			if got := check.rule.Covers(check.date); got != check.want {
				t.Errorf("%s: Covers(%s) = %v, want %v", check.name, check.date, got, check.want)
			}
		}
	})
}

// TestDates pins the UTC date arithmetic (AC-1).
func TestDates(t *testing.T) {
	if got := IsoWeekday("2026-10-14"); got != 3 {
		t.Errorf("IsoWeekday(2026-10-14): got %d, want 3", got)
	}

	if got := IsoWeekday("2026-10-18"); got != 7 {
		t.Errorf("IsoWeekday(2026-10-18): got %d, want 7", got)
	}

	cases := []struct {
		date string
		n    int
		want string
	}{
		{"2026-10-14", 7, "2026-10-21"},
		{"2026-12-31", 1, "2027-01-01"},
		{"2026-03-29", 1, "2026-03-30"},
		{"2026-10-14", -1, "2026-10-13"},
		{"not a date", 1, ""},
	}

	for _, tc := range cases {
		if got := AddDays(tc.date, tc.n); got != tc.want {
			t.Errorf("AddDays(%q, %d): got %q, want %q", tc.date, tc.n, got, tc.want)
		}
	}
}

// TestCalendarCycle pins the Cycle Tags of the Calendar (task 062 AC-1, P-29):
// the Cycle of AC-1 (period Tag «нет сил», a period from 2026-09-21, usual 28
// and 5) predicts 2026-10-19 – 2026-10-23.
func TestCalendarCycle(t *testing.T) {
	periods := []Period{{Start: "2026-09-21"}}
	prediction := PredictCycle(periods, 28, 5, seedToday)

	cal := seedCalendar()
	cal.Cycle = NewCycleDays(periods, prediction, CycleMapping{PeriodTag: tagNoEnergy})

	cases := []struct {
		date            string
		tags, predicted []int64
	}{
		{"2026-10-19", []int64{tagNoEnergy, tagWork}, []int64{tagNoEnergy}}, // predicted Monday
		{"2026-09-22", []int64{tagNoEnergy, tagWork}, []int64{}},            // recorded Tuesday
		{"2026-10-24", []int64{tagWeekend}, []int64{}},                      // after the period
	}

	for _, c := range cases {
		if got := cal.TagsOn(c.date); !slices.Equal(got, c.tags) {
			t.Errorf("TagsOn(%s) = %v, want %v", c.date, got, c.tags)
		}

		if got := cal.PredictedOn(c.date); !slices.Equal(got, c.predicted) {
			t.Errorf("PredictedOn(%s) = %v, want %v", c.date, got, c.predicted)
		}
	}

	// A predicted Tag a Day rule also gives is not predicted on that date.
	cal.Rules = append(cal.Rules, Rule{TagID: tagNoEnergy, Start: "2026-10-20", End: "2026-10-20"})

	if got := cal.PredictedOn("2026-10-20"); len(got) != 0 {
		t.Errorf("PredictedOn(2026-10-20) with a Day rule = %v, want []", got)
	}

	if got := cal.TagsOn("2026-10-20"); !slices.Equal(got, []int64{tagNoEnergy, tagWork}) {
		t.Errorf("TagsOn(2026-10-20) with a Day rule = %v, want each Tag once", got)
	}

	// No Cycle: the Day rule Tags only, and nothing predicted.
	cal.Cycle = nil

	if got := cal.TagsOn("2026-10-19"); !slices.Equal(got, []int64{tagWork}) {
		t.Errorf("TagsOn(2026-10-19) without the Cycle = %v, want [работа]", got)
	}

	if got := cal.PredictedOn("2026-10-19"); got == nil || len(got) != 0 {
		t.Errorf("PredictedOn(2026-10-19) without the Cycle = %#v, want []", got)
	}

	// The Cycle gives no Day capacity.
	if got := cal.CapacityOn("2026-10-19"); got != 240 {
		t.Errorf("CapacityOn(2026-10-19) = %d, want 240", got)
	}
}
