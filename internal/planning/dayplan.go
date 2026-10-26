// dayplan.go holds the Day plan order of P-24 (phase C1).

package planning

import (
	"cmp"
	"slices"
	"strings"
)

// PlanRow is what the Day plan order needs of one Task.
type PlanRow struct {
	ID         int64
	Title      string
	Importance Importance // the effective Importance
	DeadlineAt *int64
}

// SortDayPlan sorts rows in the Day plan order (P-24): effective Importance
// high, normal, low; then the Deadline moment, no Deadline last; then the
// lower-case Title; then the id.
func SortDayPlan(rows []PlanRow) {
	slices.SortFunc(rows, func(a, b PlanRow) int {
		return cmp.Or(
			cmp.Compare(rank(b.Importance), rank(a.Importance)),
			compareDeadline(a.DeadlineAt, b.DeadlineAt),
			strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

// compareDeadline orders two Deadline moments ascending, with no Deadline last.
func compareDeadline(a, b *int64) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	default:
		return cmp.Compare(*a, *b)
	}
}
