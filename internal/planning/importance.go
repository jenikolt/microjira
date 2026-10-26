// importance.go holds the Tag types shared by the planning rules and the
// effective Importance of P-23 (phase B); task 054 reuses the types.

package planning

// Importance is the Owner's rating of how much a Task matters (P-23): low,
// normal or high. The empty string means "not set".
type Importance string

// The three Importance values of P-23.
const (
	ImportanceLow    Importance = "low"
	ImportanceNormal Importance = "normal"
	ImportanceHigh   Importance = "high"
)

// TagInfo is what the planning rules know of one Tag (P-23): its name key for
// the name order, its default Importance ("" = none) and the Tags of Tasks that
// a date carrying it does not suit.
type TagInfo struct {
	NameKey      string
	Default      Importance
	Incompatible []int64
}

// Tags maps a Tag id to its TagInfo.
type Tags map[int64]TagInfo

// rank orders the Importance values; an unknown or empty value ranks below low.
func rank(value Importance) int {
	switch value {
	case ImportanceLow:
		return 1
	case ImportanceNormal:
		return 2
	case ImportanceHigh:
		return 3
	default:
		return 0
	}
}

// EffectiveImportance answers the effective Importance of a Task (P-23): its
// own value when set; else the highest default Importance among its Tags
// (high > normal > low); else normal. A Tag id missing from tags has no
// default.
func EffectiveImportance(own Importance, taskTags []int64, tags Tags) Importance {
	if own != "" {
		return own
	}

	var best Importance

	for _, id := range taskTags {
		if value := tags[id].Default; rank(value) > rank(best) {
			best = value
		}
	}

	if best == "" {
		return ImportanceNormal
	}

	return best
}
