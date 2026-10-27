// draft.go holds the Plan draft rules of P-25 (phase C2): which candidates a
// date's draft lists, in which order, which of them fit the Day capacity, and
// the reason chip of each.

package planning

import (
	"cmp"
	"slices"
)

// Candidate is what the draft rules know of one Task the store offers for a
// draft: a Task that is neither Completed nor Archived and has a Plan date
// before today, or sits in a Pool column without a Plan date.
type Candidate struct {
	ID        int64
	PlanDate  string     // "" = no Plan date
	TagIDs    []int64    // the Task's Tags
	Effective Importance // effective Importance (P-23)
	Slack     *int       // nil = no Deadline
	Overdue   bool
	Work      int // WorkMinutes: 30 without an Estimate
	CreatedAt int64
}

// DraftItem is one Task of a built draft. Placed false: larger than the whole
// Day capacity of the date, listed and never accepted.
type DraftItem struct {
	ID     int64
	Placed bool
}

// The reason chips of P-25.
const (
	ReasonNotDone        = "not_done"
	ReasonSlack          = "slack"
	ReasonHighImportance = "high_importance"
	ReasonDayTag         = "day_tag"
	ReasonNone           = "none"
)

// BuildDraft builds the Plan draft of date (P-25). plannedWork is the capacity
// total of the date's Day plan: the WorkMinutes of its Tasks that are not
// Completed. The candidates that do not suit the date by their Tags are
// dropped; the rest are sorted (a Plan date before today; Slack 0 or below,
// lowest first; effective Importance, high first; Slack, lowest first, none
// last; creation time, then id) and placed in that order while their work
// fits in the capacity left. A candidate larger than the whole Day capacity is
// listed not placed; any other candidate that does not fit is left out.
func BuildDraft(date, today string, plannedWork int, candidates []Candidate, cal Calendar, tags Tags, binding map[int64]bool) []DraftItem {
	dateTags := cal.TagsOn(date)

	suited := make([]Candidate, 0, len(candidates))

	for _, c := range candidates {
		if Suit(c.TagIDs, dateTags, binding, tags).OK() {
			suited = append(suited, c)
		}
	}

	slices.SortFunc(suited, func(a, b Candidate) int {
		return compareCandidates(a, b, today)
	})

	capacity := cal.CapacityOn(date)
	left := capacity - plannedWork
	items := make([]DraftItem, 0, len(suited))

	for _, c := range suited {
		switch {
		case c.Work > capacity:
			items = append(items, DraftItem{ID: c.ID, Placed: false})
		case c.Work <= left:
			items = append(items, DraftItem{ID: c.ID, Placed: true})
			left -= c.Work
		}
	}

	return items
}

// compareCandidates is the draft order of P-25; the first difference decides.
func compareCandidates(a, b Candidate, today string) int {
	return cmp.Or(
		compareFirst(notDone(a, today), notDone(b, today)),
		compareFirst(behind(a), behind(b)),
		compareBehindSlack(a, b),
		cmp.Compare(rank(b.Effective), rank(a.Effective)),
		compareSlack(a.Slack, b.Slack),
		cmp.Compare(a.CreatedAt, b.CreatedAt),
		cmp.Compare(a.ID, b.ID),
	)
}

// notDone reports whether the candidate has a Plan date before today.
func notDone(c Candidate, today string) bool {
	return c.PlanDate != "" && c.PlanDate < today
}

// behind reports whether the candidate has a Slack of 0 or below.
func behind(c Candidate) bool {
	return c.Slack != nil && *c.Slack <= 0
}

// compareFirst orders the true side first.
func compareFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}

// compareBehindSlack orders two candidates that both have a Slack of 0 or
// below by the lower Slack; any other pair is equal here.
func compareBehindSlack(a, b Candidate) int {
	if !behind(a) || !behind(b) {
		return 0
	}

	return cmp.Compare(*a.Slack, *b.Slack)
}

// compareSlack orders two Slacks ascending, with no Slack last.
func compareSlack(a, b *int) int {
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

// Reason is the one reason chip of a draft Task (P-25).
type Reason struct {
	Kind  string // ReasonNotDone, ReasonSlack, ReasonHighImportance, ReasonDayTag or ReasonNone
	Date  string // the Plan date of ReasonNotDone; else ""
	TagID int64  // the Tag of ReasonDayTag; else 0
}

// DraftReason answers the reason chip of a draft Task (P-25), the first rule
// that applies: a Plan date before today; a Slack of 0 or below; effective
// Importance high; a binding Tag of the Task that the date carries, the first
// in name order; a Slack; else none. An Overdue Task has a Slack of 0 or below,
// so its reason is the Slack one.
func DraftReason(c Candidate, date, today string, dateTags []int64, binding map[int64]bool, tags Tags) Reason {
	switch {
	case notDone(c, today):
		return Reason{Kind: ReasonNotDone, Date: c.PlanDate}
	case behind(c):
		return Reason{Kind: ReasonSlack}
	case c.Effective == ImportanceHigh:
		return Reason{Kind: ReasonHighImportance}
	}

	carried := make([]int64, 0, len(c.TagIDs))

	for _, id := range c.TagIDs {
		if binding[id] && slices.Contains(dateTags, id) {
			carried = append(carried, id)
		}
	}

	if len(carried) > 0 {
		return Reason{Kind: ReasonDayTag, TagID: InNameOrder(carried, tags)[0]}
	}

	if c.Slack != nil {
		return Reason{Kind: ReasonSlack}
	}

	return Reason{Kind: ReasonNone}
}
