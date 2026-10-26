// suit_test.go proves AC-3 of task 054 with the seed Tags and Day rules.

package planning

import (
	"slices"
	"testing"
)

// TestSuit pins the binding and incompatible rules of P-23 (phase C1) (AC-3).
func TestSuit(t *testing.T) {
	tags := seedTags()
	cal := seedCalendar()
	binding := Binding(cal.Rules)

	t.Run("binding Tags are the Tags of the Day rules", func(t *testing.T) {
		want := map[int64]bool{tagWork: true, tagWeekend: true, tagDacha: true}
		if len(binding) != len(want) {
			t.Fatalf("Binding: got %v, want %v", binding, want)
		}

		for id := range want {
			if !binding[id] {
				t.Errorf("Binding: Tag %d missing in %v", id, binding)
			}
		}
	})

	balcony := []int64{tagWeekend, tagHome, tagHeavy} // «Разобрать балкон»
	walls := []int64{tagDacha, tagHeavy}              // «Покрасить стены в спальне»

	cases := []struct {
		name         string
		cal          Calendar
		task         []int64
		date         string
		missing      []int64
		incompatible []int64
	}{
		{"Разобрать балкон on D+1", cal, balcony, "2026-10-15", []int64{tagWeekend}, nil},
		{"Разобрать балкон on D+3", cal, balcony, "2026-10-17", nil, nil},
		{"Покрасить стены в спальне on D+2", cal, walls, "2026-10-16", nil, nil},
		{"Покрасить стены в спальне on D+1", cal, walls, "2026-10-15", []int64{tagDacha}, nil},
		{
			"спорт on a date with нет сил",
			Calendar{Rules: append(seedRules(), Rule{TagID: tagNoEnergy, Start: "2026-10-15", End: "2026-10-15"}), DefaultCapacity: 240},
			[]int64{tagSport},
			"2026-10-15", nil,
			[]int64{tagNoEnergy},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fit := Suit(tc.task, tc.cal.TagsOn(tc.date), Binding(tc.cal.Rules), tags)

			if !slices.Equal(fit.Missing, tc.missing) {
				t.Errorf("Missing: got %v, want %v", fit.Missing, tc.missing)
			}

			if !slices.Equal(fit.Incompatible, tc.incompatible) {
				t.Errorf("Incompatible: got %v, want %v", fit.Incompatible, tc.incompatible)
			}

			if want := len(tc.missing) == 0 && len(tc.incompatible) == 0; fit.OK() != want {
				t.Errorf("OK: got %v, want %v", fit.OK(), want)
			}
		})
	}

	t.Run("a Task without Tags fits every date", func(t *testing.T) {
		for date := seedToday; date <= "2026-10-21"; date = AddDays(date, 1) {
			if fit := Suit(nil, cal.TagsOn(date), binding, tags); !fit.OK() {
				t.Errorf("%s: got %+v, want a fit", date, fit)
			}
		}
	})

	t.Run("the lists come in name order", func(t *testing.T) {
		both := []Rule{{TagID: tagWork, Weekdays: 127}, {TagID: tagDacha, Weekdays: 127}}
		fit := Suit([]int64{tagWork, tagDacha}, []int64{tagHome}, Binding(both), tags)

		if !slices.Equal(fit.Missing, []int64{tagDacha, tagWork}) {
			t.Errorf("Missing: got %v, want [%d %d]", fit.Missing, tagDacha, tagWork)
		}
	})

	t.Run("InNameOrder", func(t *testing.T) {
		got := InNameOrder([]int64{tagHeavy, tagWork, tagWeekend, tagHealth}, tags)
		if want := []int64{tagWeekend, tagHealth, tagWork, tagHeavy}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}

		same := Tags{10: {NameKey: "a"}, 9: {NameKey: "a"}}
		if got := InNameOrder([]int64{10, 9}, same); !slices.Equal(got, []int64{9, 10}) {
			t.Errorf("equal names: got %v, want [9 10]", got)
		}
	})
}
