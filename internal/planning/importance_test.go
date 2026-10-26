// importance_test.go proves AC-5 of task 052 on the pure rule.

package planning

import "testing"

// TestEffectiveImportance pins the P-23 formula: the Task's own value wins, else
// the highest default of its Tags, else normal (AC-5).
func TestEffectiveImportance(t *testing.T) {
	const (
		tagA       = 1 // default high
		tagB       = 2 // default low
		tagNone    = 3 // no default
		tagNormal  = 4 // default normal
		tagUnknown = 99
	)

	tags := Tags{
		tagA:      {NameKey: "a", Default: ImportanceHigh},
		tagB:      {NameKey: "b", Default: ImportanceLow},
		tagNone:   {NameKey: "c"},
		tagNormal: {NameKey: "d", Default: ImportanceNormal},
	}

	cases := []struct {
		name string
		own  Importance
		ids  []int64
		want Importance
	}{
		{"A and B inherit the highest", "", []int64{tagA, tagB}, ImportanceHigh},
		{"B and A in another order", "", []int64{tagB, tagA}, ImportanceHigh},
		{"B alone", "", []int64{tagB}, ImportanceLow},
		{"no Tags", "", nil, ImportanceNormal},
		{"a Tag without a default", "", []int64{tagNone}, ImportanceNormal},
		{"low and none", "", []int64{tagNone, tagB}, ImportanceLow},
		{"normal beats low", "", []int64{tagB, tagNormal}, ImportanceNormal},
		{"an unknown Tag has no default", "", []int64{tagUnknown}, ImportanceNormal},
		{"own low wins over A", ImportanceLow, []int64{tagA}, ImportanceLow},
		{"own high without Tags", ImportanceHigh, nil, ImportanceHigh},
		{"own normal over A", ImportanceNormal, []int64{tagA}, ImportanceNormal},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EffectiveImportance(tc.own, tc.ids, tags); got != tc.want {
				t.Errorf("EffectiveImportance(%q, %v): got %q, want %q", tc.own, tc.ids, got, tc.want)
			}
		})
	}
}
