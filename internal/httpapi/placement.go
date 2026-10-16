// placement.go holds the one rule every move of the Instance shares (A-7): a
// move sends a placement with an optional anchor id, never an index. 011 reuses
// placeID for moveColumn and 013 for moveTask.
package httpapi

import (
	"errors"
	"slices"

	"microjira/internal/apigen"
)

// errAnchorRequired and errAnchorNotFound are the two failures of placeID. Each
// caller maps them to its own anchor field name and to the 409 `anchor_not_found`
// of A-7 (A-14.3: the client refetches after that answer).
var (
	errAnchorRequired = errors.New("placement after requires an anchor id")
	errAnchorNotFound = errors.New("the anchor is not in the target scope")
)

// placeID returns ids with moved inserted where the placement says: at index 0
// (`start`), at the end (`end`), or right after `*afterID` (`after`). ids is the
// target scope in order and without moved. The answer is a new slice, so the
// caller's own slice keeps its order.
func placeID(ids []int64, moved int64, placement apigen.Placement, afterID *int64) ([]int64, error) {
	order := make([]int64, 0, len(ids)+1)

	switch placement {
	case apigen.PlacementStart:
		order = append(order, moved)
		order = append(order, ids...)
	case apigen.PlacementAfter:
		if afterID == nil {
			return nil, errAnchorRequired
		}

		index := slices.Index(ids, *afterID)
		if index < 0 {
			return nil, errAnchorNotFound
		}

		order = append(order, ids[:index+1]...)
		order = append(order, moved)
		order = append(order, ids[index+1:]...)
	default:
		// PlacementEnd, and anything else the contract cannot send.
		order = append(order, ids...)
		order = append(order, moved)
	}

	return order, nil
}
