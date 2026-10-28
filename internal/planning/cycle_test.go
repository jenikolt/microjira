// cycle_test.go proves AC-1 and AC-2 of task 061: the Cycle prediction and the
// Tags of Cycle days (P-29, F-3 (a), F-13 (b), F-14 (a)). The expected values
// are the ones the task file computes from the P-29 rules.

package planning

import (
	"reflect"
	"slices"
	"testing"
)

// starts returns periods with the given starts and no end.
func starts(dates ...string) []Period {
	out := make([]Period, 0, len(dates))
	for _, date := range dates {
		out = append(out, Period{Start: date})
	}

	return out
}

// TestPredictCycle pins AC-1.
func TestPredictCycle(t *testing.T) {
	t.Parallel()

	regular := starts("2026-06-01", "2026-06-29", "2026-07-27", "2026-08-24")

	cases := []struct {
		name        string
		periods     []Period
		usualLength int
		usualPeriod int
		today       string
		want        Prediction
	}{
		{
			name:        "three recorded cycles of 28 days",
			periods:     regular,
			usualLength: 28, usualPeriod: 5, today: "2026-08-25",
			want: Prediction{
				CycleLengthDays: 28, PeriodDays: 5, RecordedCycles: 3, BandDays: 1,
				Periods: []PredictedPeriod{
					{Start: "2026-09-21", End: "2026-09-25"},
					{Start: "2026-10-19", End: "2026-10-23"},
					{Start: "2026-11-16", End: "2026-11-20"},
				},
			},
		},
		{
			name:        "a predicted period that ends today still counts",
			periods:     regular,
			usualLength: 28, usualPeriod: 5, today: "2026-10-23",
			want: Prediction{
				CycleLengthDays: 28, PeriodDays: 5, RecordedCycles: 3, BandDays: 1,
				Periods: []PredictedPeriod{
					{Start: "2026-10-19", End: "2026-10-23"},
					{Start: "2026-11-16", End: "2026-11-20"},
					{Start: "2026-12-14", End: "2026-12-18"},
				},
			},
		},
		{
			name: "no period predicts nothing",
			want: Prediction{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := PredictCycle(tc.periods, tc.usualLength, tc.usualPeriod, tc.today)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("PredictCycle = %+v, want %+v", got, tc.want)
			}
		})
	}

	type lengthCase struct {
		name           string
		periods        []Period
		usualLength    int
		wantLength     int
		wantBand       int
		wantRecorded   int
		wantPeriodDays int
	}

	lengthCases := []lengthCase{
		{
			name:        "median of 26 31 29 35, deviation about 3.27",
			periods:     starts("2026-01-01", "2026-01-27", "2026-02-27", "2026-03-28", "2026-05-02"),
			usualLength: 28, wantLength: 30, wantBand: 2, wantRecorded: 4, wantPeriodDays: 5,
		},
		{
			name:        "median of 28 29 28 29 rounds half up",
			periods:     starts("2026-01-01", "2026-01-29", "2026-02-27", "2026-03-27", "2026-04-25"),
			usualLength: 28, wantLength: 29, wantBand: 1, wantRecorded: 4, wantPeriodDays: 5,
		},
		{
			name:        "a cycle of 120 days is ignored",
			periods:     starts("2026-01-01", "2026-05-01", "2026-05-29", "2026-06-26", "2026-07-24"),
			usualLength: 28, wantLength: 28, wantBand: 1, wantRecorded: 3, wantPeriodDays: 5,
		},
		{
			name:        "two recorded cycles keep the usual length",
			periods:     starts("2026-06-01", "2026-06-29", "2026-07-27"),
			usualLength: 30, wantLength: 30, wantBand: 2, wantRecorded: 2, wantPeriodDays: 5,
		},
	}

	for _, tc := range lengthCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := PredictCycle(tc.periods, tc.usualLength, 5, "2026-08-25")
			if got.CycleLengthDays != tc.wantLength || got.BandDays != tc.wantBand ||
				got.RecordedCycles != tc.wantRecorded || got.PeriodDays != tc.wantPeriodDays {
				t.Errorf("PredictCycle = length %d band %d recorded %d period %d, want %d %d %d %d",
					got.CycleLengthDays, got.BandDays, got.RecordedCycles, got.PeriodDays,
					tc.wantLength, tc.wantBand, tc.wantRecorded, tc.wantPeriodDays)
			}
		})
	}

	threeEnded := []Period{
		{Start: "2026-06-01", End: "2026-06-04"},
		{Start: "2026-06-29", End: "2026-07-04"},
		{Start: "2026-07-27", End: "2026-07-31"},
	}
	fourEnded := append(slices.Clone(threeEnded), Period{Start: "2026-08-24", End: "2026-08-28"})
	twoEnded := slices.Clone(fourEnded)
	twoEnded[2].End, twoEnded[3].End = "", ""

	periodCases := []struct {
		name    string
		periods []Period
		want    int
	}{
		{name: "two recorded cycles keep the usual duration", periods: threeEnded, want: 4},
		{name: "median of 4 6 5 5", periods: fourEnded, want: 5},
		{name: "two ended periods keep the usual duration", periods: twoEnded, want: 4},
	}

	for _, tc := range periodCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := PredictCycle(tc.periods, 28, 4, "2026-08-25").PeriodDays; got != tc.want {
				t.Errorf("PeriodDays = %d, want %d", got, tc.want)
			}
		})
	}

	t.Run("the input order does not matter", func(t *testing.T) {
		t.Parallel()

		reversed := slices.Clone(regular)
		slices.Reverse(reversed)

		if got, want := PredictCycle(reversed, 28, 5, "2026-08-25"), PredictCycle(regular, 28, 5, "2026-08-25"); !reflect.DeepEqual(got, want) {
			t.Errorf("PredictCycle(reversed) = %+v, want %+v", got, want)
		}
	})
}

// TestCycleDays pins AC-2.
func TestCycleDays(t *testing.T) {
	t.Parallel()

	const (
		periodTag int64 = 1
		preTag    int64 = 2
	)

	ended := []Period{{Start: "2026-08-24", End: "2026-08-27"}}
	prediction := PredictCycle(ended, 28, 5, "2026-08-25")

	wantPredicted := []PredictedPeriod{
		{Start: "2026-09-21", End: "2026-09-25"},
		{Start: "2026-10-19", End: "2026-10-23"},
		{Start: "2026-11-16", End: "2026-11-20"},
	}
	if !reflect.DeepEqual(prediction.Periods, wantPredicted) {
		t.Fatalf("predicted periods = %+v, want %+v", prediction.Periods, wantPredicted)
	}

	type day struct {
		date      string
		tags      []int64
		predicted []int64
	}

	check := func(t *testing.T, days *CycleDays, want []day) {
		t.Helper()

		for _, d := range want {
			tags, predicted := days.TagsOn(d.date)
			if !slices.Equal(tags, d.tags) || !slices.Equal(predicted, d.predicted) {
				t.Errorf("TagsOn(%s) = %v, %v; want %v, %v", d.date, tags, predicted, d.tags, d.predicted)
			}
		}
	}

	none := []int64{}
	period := []int64{periodTag}
	pre := []int64{preTag}

	t.Run("with the pre mapping", func(t *testing.T) {
		t.Parallel()

		days := NewCycleDays(ended, prediction, CycleMapping{PeriodTag: periodTag, PreTag: preTag, PreDays: 2})
		check(t, days, []day{
			{"2026-08-21", none, none},
			{"2026-08-22", pre, none},
			{"2026-08-23", pre, none},
			{"2026-08-24", period, none},
			{"2026-08-25", period, none},
			{"2026-08-26", period, none},
			{"2026-08-27", period, none},
			{"2026-08-28", none, none},
			{"2026-09-18", none, none},
			{"2026-09-19", pre, pre},
			{"2026-09-20", pre, pre},
			{"2026-09-21", period, period},
			{"2026-09-22", period, period},
			{"2026-09-23", period, period},
			{"2026-09-24", period, period},
			{"2026-09-25", period, period},
			{"2026-09-26", none, none},
		})

		if got := days.MappedTags(); !slices.Equal(got, []int64{periodTag, preTag}) {
			t.Errorf("MappedTags = %v, want [1 2]", got)
		}
	})

	t.Run("a running period covers the period length", func(t *testing.T) {
		t.Parallel()

		running := []Period{{Start: "2026-08-24"}}
		days := NewCycleDays(running, PredictCycle(running, 28, 5, "2026-08-25"),
			CycleMapping{PeriodTag: periodTag, PreTag: preTag, PreDays: 2})
		check(t, days, []day{
			{"2026-08-24", period, none},
			{"2026-08-28", period, none},
			{"2026-08-29", none, none},
		})
	})

	for _, mapping := range []CycleMapping{
		{PeriodTag: periodTag},
		{PeriodTag: periodTag, PreTag: preTag},
	} {
		t.Run("without the pre mapping the band gives no Tag", func(t *testing.T) {
			t.Parallel()

			days := NewCycleDays(ended, prediction, mapping)
			check(t, days, []day{
				{"2026-08-22", none, none},
				{"2026-08-23", none, none},
				{"2026-09-19", none, none},
				{"2026-09-20", none, none},
				{"2026-09-21", period, period},
				{"2026-09-25", period, period},
				{"2026-09-26", none, none},
			})

			if got := days.MappedTags(); !slices.Equal(got, []int64{periodTag}) {
				t.Errorf("MappedTags = %v, want [1]", got)
			}
		})
	}

	t.Run("a recorded day keeps a Tag out of predicted", func(t *testing.T) {
		t.Parallel()

		// A recorded period overlapping a predicted one: the period Tag is
		// recorded on the shared days, so it is not in predicted there.
		overlap := []Period{{Start: "2026-08-24", End: "2026-08-27"}}
		p := Prediction{PeriodDays: 5, Periods: []PredictedPeriod{{Start: "2026-08-26", End: "2026-08-30"}}}
		days := NewCycleDays(overlap, p, CycleMapping{PeriodTag: periodTag})
		check(t, days, []day{
			{"2026-08-27", period, none},
			{"2026-08-28", period, period},
		})
	})
}
