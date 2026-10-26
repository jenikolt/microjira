// work.go holds the remaining work of a Task (P-24, phase C1).

package planning

// unestimatedWorkMinutes is what a Task without an Estimate counts for in the
// capacity total of a date (P-24).
const unestimatedWorkMinutes = 30

// RemainingMinutes returns the remaining work of a Task for the Slack (P-24):
// Estimate − Spent time, not below 0; 0 without an Estimate.
func RemainingMinutes(estimate *int, spent int) int {
	if estimate == nil {
		return 0
	}

	return max(0, *estimate-spent)
}

// WorkMinutes returns the remaining work of a Task for the capacity total
// (P-24): RemainingMinutes, or 30 without an Estimate.
func WorkMinutes(estimate *int, spent int) int {
	if estimate == nil {
		return unestimatedWorkMinutes
	}

	return RemainingMinutes(estimate, spent)
}
