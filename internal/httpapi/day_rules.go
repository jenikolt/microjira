// day_rules.go implements the Day rule operations of P-24 on the day_rules
// table: a rule gives one Tag, and optionally its own Day capacity, to some
// weekdays, a date range, or both. A Day rule write changes no Task.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// The P-24 limits of a Day rule: ISO weekdays 1 (Monday) to 7 (Sunday), and an
// own Day capacity of 0 to 24 hours.
const (
	isoMonday          = 1
	isoSunday          = 7
	dayCapacityMaximum = 1440
)

// dayRuleDraft is a Day rule as its checks see it: the request merged over the
// stored rule (createDayRule merges over nothing).
type dayRuleDraft struct {
	tagID     int64
	weekdays  []apigen.IsoWeekday
	startDate sql.NullString
	endDate   sql.NullString
	capacity  sql.NullInt64
}

// ListDayRules answers GET /api/v1/day-rules (P-24): every Day rule in creation
// order; an Instance without a rule answers `[]`, never `null` (A-7).
func (s *Server) ListDayRules(ctx context.Context, _ apigen.ListDayRulesRequestObject) (apigen.ListDayRulesResponseObject, error) {
	rows, err := s.q.ListDayRules(ctx)
	if err != nil {
		return nil, s.dayRulesError(ctx, err)
	}

	rules := make([]apigen.DayRule, 0, len(rows))

	for _, row := range rows {
		rules = append(rules, toAPIDayRule(row))
	}

	return apigen.ListDayRules200JSONResponse(rules), nil
}

// CreateDayRule answers POST /api/v1/day-rules (P-23, P-24). The checks keep
// the order of the contract: the fields (400, all together), then the unknown
// Tag (404). A failed request writes nothing. The Conflicts that end with the
// new rule are deleted in the same transaction (P-29); a rule records none.
func (s *Server) CreateDayRule(ctx context.Context, request apigen.CreateDayRuleRequestObject) (apigen.CreateDayRuleResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	draft := dayRuleDraft{tagID: body.TagId}

	if body.Weekdays != nil {
		draft.weekdays = *body.Weekdays
	}

	if body.StartDate != nil {
		draft.startDate = sql.NullString{String: *body.StartDate, Valid: true}
	}

	if body.EndDate != nil {
		draft.endDate = sql.NullString{String: *body.EndDate, Valid: true}
	}

	if body.CapacityMinutes != nil {
		draft.capacity = sql.NullInt64{Int64: int64(*body.CapacityMinutes), Valid: true}
	}

	if err := checkDayRule(draft); err != nil {
		return nil, err
	}

	now := s.clock.Now().UnixMilli()

	var created store.DayRule

	err := s.inTxEndingConflicts(ctx, now, func(q *store.Queries) error {
		if _, err := q.GetTag(ctx, draft.tagID); err != nil {
			return err
		}

		var err error

		created, err = q.InsertDayRule(ctx, store.InsertDayRuleParams{
			TagID:           draft.tagID,
			Weekdays:        weekdayMask(draft.weekdays),
			StartDate:       draft.startDate,
			EndDate:         draft.endDate,
			CapacityMinutes: draft.capacity,
			CreatedAt:       now,
			UpdatedAt:       now,
		})

		return err
	})
	if err != nil {
		return nil, s.dayRulesError(ctx, err)
	}

	return apigen.CreateDayRule201JSONResponse(toAPIDayRule(created)), nil
}

// UpdateDayRule answers PATCH /api/v1/day-rules/{ruleId} (P-23, P-24): the path
// rule (404), then the merge over the stored rule and the createDayRule checks
// on the merged rule (400), then the Tag when the request names one (404).
// `startDate: null` removes the range together with its `endDate`, `endDate:
// null` makes the range open, `capacityMinutes: null` clears the own Day
// capacity. A request that changes nothing writes nothing. The Conflicts that
// end with the change are deleted in the same transaction (P-29).
func (s *Server) UpdateDayRule(ctx context.Context, request apigen.UpdateDayRuleRequestObject) (apigen.UpdateDayRuleResponseObject, error) {
	var patch apigen.DayRulePatch

	if request.Body != nil {
		patch = *request.Body
	}

	now := s.clock.Now().UnixMilli()

	var updated store.DayRule

	err := s.inTxEndingConflicts(ctx, now, func(q *store.Queries) error {
		row, err := q.GetDayRule(ctx, request.RuleId)
		if err != nil {
			return err
		}

		draft := mergeDayRulePatch(&patch, row)

		if err := checkDayRule(draft); err != nil {
			return err
		}

		if patch.TagId != nil {
			if _, err := q.GetTag(ctx, draft.tagID); err != nil {
				return err
			}
		}

		params := store.UpdateDayRuleParams{
			TagID:           draft.tagID,
			Weekdays:        weekdayMask(draft.weekdays),
			StartDate:       draft.startDate,
			EndDate:         draft.endDate,
			CapacityMinutes: draft.capacity,
			UpdatedAt:       now,
			ID:              row.ID,
		}

		if params.TagID == row.TagID && params.Weekdays == row.Weekdays && params.StartDate == row.StartDate &&
			params.EndDate == row.EndDate && params.CapacityMinutes == row.CapacityMinutes {
			updated = row

			return nil
		}

		updated, err = q.UpdateDayRule(ctx, params)

		return err
	})
	if err != nil {
		return nil, s.dayRulesError(ctx, err)
	}

	return apigen.UpdateDayRule200JSONResponse(toAPIDayRule(updated)), nil
}

// DeleteDayRule answers DELETE /api/v1/day-rules/{ruleId} (P-24) with 204; an
// unknown id is the 404 of A-7. The Conflicts that end with the rule are
// deleted in the same transaction (P-29).
func (s *Server) DeleteDayRule(ctx context.Context, request apigen.DeleteDayRuleRequestObject) (apigen.DeleteDayRuleResponseObject, error) {
	err := s.inTxEndingConflicts(ctx, s.clock.Now().UnixMilli(), func(q *store.Queries) error {
		deleted, err := q.DeleteDayRule(ctx, request.RuleId)
		if err != nil {
			return err
		}

		if deleted == 0 {
			return NotFound()
		}

		return nil
	})
	if err != nil {
		return nil, s.dayRulesError(ctx, err)
	}

	return apigen.DeleteDayRule204Response{}, nil
}

// mergeDayRulePatch merges the fields a PATCH carries over the stored rule.
// `startDate: null` takes the `endDate` with it before an `endDate` of the same
// request applies, so `{startDate: null, endDate: …}` fails the range check.
func mergeDayRulePatch(patch *apigen.DayRulePatch, row store.DayRule) dayRuleDraft {
	draft := dayRuleDraft{
		tagID:     row.TagID,
		weekdays:  weekdayList(row.Weekdays),
		startDate: row.StartDate,
		endDate:   row.EndDate,
		capacity:  row.CapacityMinutes,
	}

	if patch.TagId != nil {
		draft.tagID = *patch.TagId
	}

	if patch.Weekdays != nil {
		draft.weekdays = *patch.Weekdays
	}

	if patch.StartDate.IsSpecified() {
		if patch.StartDate.IsNull() {
			draft.startDate = sql.NullString{}
			draft.endDate = sql.NullString{}
		} else {
			draft.startDate = sql.NullString{String: patch.StartDate.MustGet(), Valid: true}
		}
	}

	if patch.EndDate.IsSpecified() {
		draft.endDate = sql.NullString{}

		if !patch.EndDate.IsNull() {
			draft.endDate = sql.NullString{String: patch.EndDate.MustGet(), Valid: true}
		}
	}

	if patch.CapacityMinutes.IsSpecified() {
		draft.capacity = sql.NullInt64{}

		if !patch.CapacityMinutes.IsNull() {
			draft.capacity = sql.NullInt64{Int64: int64(patch.CapacityMinutes.MustGet()), Valid: true}
		}
	}

	return draft
}

// checkDayRule answers the 400 of A-7 with every field error of a Day rule
// (P-24), or nil: a weekday given twice is `duplicate`; a date that is not a
// real date is `invalid_format`; no weekday and no `startDate` is `required` on
// `weekdays`; an `endDate` without a `startDate` is `required` on `startDate`;
// an `endDate` before the `startDate` is `out_of_range`. The request validator
// already answers a weekday outside 1–7 and a capacity outside 0–1440; the
// checks here keep the database CHECKs from ever answering a 500.
func checkDayRule(rule dayRuleDraft) error {
	fields := make(map[string]apigen.FieldCode)

	seen := make(map[apigen.IsoWeekday]bool, len(rule.weekdays))

	for _, day := range rule.weekdays {
		switch {
		case day < isoMonday || day > isoSunday:
			fields["weekdays"] = apigen.FieldCodeOutOfRange
		case seen[day]:
			fields["weekdays"] = apigen.FieldCodeDuplicate
		}

		seen[day] = true
	}

	startOK := checkRuleDate("startDate", rule.startDate, fields)
	endOK := checkRuleDate("endDate", rule.endDate, fields)

	if len(rule.weekdays) == 0 && !rule.startDate.Valid {
		fields["weekdays"] = apigen.FieldCodeRequired
	}

	if rule.endDate.Valid && !rule.startDate.Valid {
		fields["startDate"] = apigen.FieldCodeRequired
	}

	// Both sides are `YYYY-MM-DD`, so the string order is the date order.
	if startOK && endOK && rule.startDate.Valid && rule.endDate.Valid && rule.endDate.String < rule.startDate.String {
		fields["endDate"] = apigen.FieldCodeOutOfRange
	}

	if rule.capacity.Valid && (rule.capacity.Int64 < 0 || rule.capacity.Int64 > dayCapacityMaximum) {
		fields["capacityMinutes"] = apigen.FieldCodeOutOfRange
	}

	if len(fields) > 0 {
		return Validation(fields)
	}

	return nil
}

// checkRuleDate adds `invalid_format` for a date that is not a real date (the
// contract pattern accepts `2026-02-30`) and reports whether the value can be
// compared; NULL is fine.
func checkRuleDate(field string, value sql.NullString, fields map[string]apigen.FieldCode) bool {
	if !value.Valid {
		return true
	}

	if _, err := time.Parse(tz.LocalDateLayout, value.String); err != nil {
		fields[field] = apigen.FieldCodeInvalidFormat

		return false
	}

	return true
}

// weekdayMask maps ISO weekdays to the bitmask of day_rules.weekdays: bit
// (n − 1) for weekday n, so Monday is 1 and Sunday 64 (data-model.md 00011).
func weekdayMask(days []apigen.IsoWeekday) int64 {
	var mask int64

	for _, day := range days {
		mask |= 1 << (day - 1)
	}

	return mask
}

// weekdayList maps the bitmask back to ISO weekdays, ascending; 0 is `[]`,
// never `null` (A-7).
func weekdayList(mask int64) []apigen.IsoWeekday {
	days := make([]apigen.IsoWeekday, 0, isoSunday)

	for day := apigen.IsoWeekday(isoMonday); day <= isoSunday; day++ {
		if mask&(1<<(day-1)) != 0 {
			days = append(days, day)
		}
	}

	return days
}

// toAPIDayRule maps one day_rules row to the DayRule schema (A-7).
func toAPIDayRule(row store.DayRule) apigen.DayRule {
	return apigen.DayRule{
		Id:              row.ID,
		TagId:           row.TagID,
		Weekdays:        weekdayList(row.Weekdays),
		StartDate:       nullableString(row.StartDate),
		EndDate:         nullableString(row.EndDate),
		CapacityMinutes: nullableInt32(row.CapacityMinutes),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

// dayRulesError maps err to the API error of a Day rule operation: the *Error a
// handler already built, `sql.ErrNoRows` (the path rule or the Tag) as the 404
// of A-7, anything else as a logged 500 that carries no database details.
func (s *Server) dayRulesError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "day rules failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
