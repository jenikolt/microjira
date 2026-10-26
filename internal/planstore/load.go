// Package planstore is planning over the store (A-3): it loads the planning
// inputs and the Day plan rows and applies the pure rules of internal/planning
// to them. internal/httpapi and internal/reminders share it, so the Day plan
// has one loader and one order. It never imports internal/apigen.
package planstore

import (
	"context"
	"fmt"
	"time"

	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// Inputs are the planning inputs of one moment: today in the Owner time zone,
// the clock, the Day rules with the Day capacity setting, the Tags and the
// binding Tags.
type Inputs struct {
	Today    string
	Now      int64
	Calendar planning.Calendar
	Tags     planning.Tags
	Binding  map[int64]bool
}

// Load reads the planning inputs: the setting «Время на задачи в день», every
// Tag with its incompatible Tags, and every Day rule. today is tz.LocalToday
// of now in loc (A-9).
func Load(ctx context.Context, q *store.Queries, loc *time.Location, now time.Time) (Inputs, error) {
	settings, err := q.GetSettings(ctx)
	if err != nil {
		return Inputs{}, fmt.Errorf("planstore: settings: %w", err)
	}

	tagRows, err := q.ListTags(ctx)
	if err != nil {
		return Inputs{}, fmt.Errorf("planstore: tags: %w", err)
	}

	tags := make(planning.Tags, len(tagRows))

	for _, row := range tagRows {
		tags[row.ID] = planning.TagInfo{
			NameKey: row.NameKey,
			Default: planning.Importance(row.DefaultImportance.String),
		}
	}

	pairs, err := q.ListTagIncompatibilities(ctx)
	if err != nil {
		return Inputs{}, fmt.Errorf("planstore: tag incompatibilities: %w", err)
	}

	for _, pair := range pairs {
		info := tags[pair.TagID]
		info.Incompatible = append(info.Incompatible, pair.IncompatibleTagID)
		tags[pair.TagID] = info
	}

	ruleRows, err := q.ListDayRules(ctx)
	if err != nil {
		return Inputs{}, fmt.Errorf("planstore: day rules: %w", err)
	}

	rules := make([]planning.Rule, 0, len(ruleRows))

	for _, row := range ruleRows {
		rule := planning.Rule{
			TagID:    row.TagID,
			Weekdays: uint8(row.Weekdays),
			Start:    row.StartDate.String,
			End:      row.EndDate.String,
		}

		if row.CapacityMinutes.Valid {
			capacity := int(row.CapacityMinutes.Int64)
			rule.Capacity = &capacity
		}

		rules = append(rules, rule)
	}

	return Inputs{
		Today:    tz.LocalToday(loc, now),
		Now:      now.UnixMilli(),
		Calendar: planning.Calendar{Rules: rules, DefaultCapacity: int(settings.DayCapacityMinutes)},
		Tags:     tags,
		Binding:  planning.Binding(rules),
	}, nil
}
