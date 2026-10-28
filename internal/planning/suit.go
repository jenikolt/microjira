// suit.go holds the Tag rules of P-23 (phase C1): which Tags bind their Tasks
// and whether a date suits a Task.

package planning

import (
	"cmp"
	"slices"
)

// Binding returns the binding Tags of the Day rules (P-23): the Tag of every
// Day rule. planstore.Load adds the Tags of the active Cycle mapping.
func Binding(rules []Rule) map[int64]bool {
	binding := make(map[int64]bool, len(rules))

	for _, rule := range rules {
		binding[rule.TagID] = true
	}

	return binding
}

// Fit is why a date does not suit a Task (P-23, P-24): the Task's binding Tags
// when the date carries none of them, and the date Tags whose incompatible list
// holds a Tag of the Task. Both lists are in name order.
type Fit struct{ Missing, Incompatible []int64 }

// OK reports whether the date suits the Task.
func (f Fit) OK() bool {
	return len(f.Missing) == 0 && len(f.Incompatible) == 0
}

// Suit checks the Tags of a Task against the Tags of a date (P-23). A Task
// without Tags suits every date. The direction of an incompatible list is
// date Tag → Task Tags.
func Suit(taskTags, dateTags []int64, binding map[int64]bool, tags Tags) Fit {
	fit := Fit{Missing: []int64{}, Incompatible: []int64{}}

	carried := false

	for _, id := range taskTags {
		if !binding[id] {
			continue
		}

		fit.Missing = append(fit.Missing, id)

		if slices.Contains(dateTags, id) {
			carried = true
		}
	}

	if carried {
		fit.Missing = fit.Missing[:0]
	}

	for _, dateTag := range dateTags {
		for _, id := range taskTags {
			if slices.Contains(tags[dateTag].Incompatible, id) {
				fit.Incompatible = append(fit.Incompatible, dateTag)

				break
			}
		}
	}

	fit.Missing = InNameOrder(fit.Missing, tags)
	fit.Incompatible = InNameOrder(fit.Incompatible, tags)

	return fit
}

// InNameOrder returns a copy of ids in the Tag name order of ListTags: by
// NameKey in code-point order, then by id. An id missing from tags has the
// empty name key.
func InNameOrder(ids []int64, tags Tags) []int64 {
	ordered := slices.Clone(ids)
	if ordered == nil {
		ordered = []int64{}
	}

	slices.SortFunc(ordered, func(a, b int64) int {
		return cmp.Or(cmp.Compare(tags[a].NameKey, tags[b].NameKey), cmp.Compare(a, b))
	})

	return ordered
}
