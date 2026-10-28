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
// the clock, the Day rules with the Day capacity setting and the Cycle days, the
// Tags, the binding Tags and the last predicted date of the Cycle.
type Inputs struct {
	Today             string
	Now               int64
	Calendar          planning.Calendar
	Tags              planning.Tags
	Binding           map[int64]bool
	LastPredictedDate string // the last day of the last predicted period; "" without one or while the Cycle is off
}

// Load reads the planning inputs: the setting «Время на задачи в день», every
// Tag with its incompatible Tags, every Day rule and, while «Учитывать цикл» is
// on, the Cycle (P-29): its recorded and predicted dates carry the mapped Tags,
// and the mapped Tags bind (P-23, phase D). today is tz.LocalToday of now in loc
// (A-9).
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

	in := Inputs{
		Today:    tz.LocalToday(loc, now),
		Now:      now.UnixMilli(),
		Calendar: planning.Calendar{Rules: rules, DefaultCapacity: int(settings.DayCapacityMinutes)},
		Tags:     tags,
		Binding:  planning.Binding(rules),
	}

	if settings.CycleEnabled == 0 {
		return in, nil
	}

	if err := in.loadCycle(ctx, q, settings); err != nil {
		return Inputs{}, err
	}

	return in, nil
}

// loadCycle adds the Cycle to in: the Cycle days under the mapping into the
// Calendar, the mapped Tags into the binding set and the last predicted date.
func (in *Inputs) loadCycle(ctx context.Context, q *store.Queries, settings store.Setting) error {
	rows, err := q.ListCyclePeriods(ctx)
	if err != nil {
		return fmt.Errorf("planstore: cycle periods: %w", err)
	}

	// The query answers the newest start first; the prediction wants the
	// oldest first.
	periods := make([]planning.Period, len(rows))

	for i, row := range rows {
		periods[len(rows)-1-i] = planning.Period{Start: row.StartDate, End: row.EndDate.String}
	}

	prediction := planning.PredictCycle(
		periods, int(settings.CycleUsualLengthDays), int(settings.CycleUsualPeriodDays), in.Today)

	mapping := planning.CycleMapping{PeriodTag: settings.CyclePeriodTagID.Int64}

	if settings.CyclePreTagID.Valid && settings.CyclePreDays.Valid {
		mapping.PreTag = settings.CyclePreTagID.Int64
		mapping.PreDays = int(settings.CyclePreDays.Int64)
	}

	in.Calendar.Cycle = planning.NewCycleDays(periods, prediction, mapping)

	for _, id := range in.Calendar.Cycle.MappedTags() {
		in.Binding[id] = true
	}

	if n := len(prediction.Periods); n > 0 {
		in.LastPredictedDate = prediction.Periods[n-1].End
	}

	return nil
}
