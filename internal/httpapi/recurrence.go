// recurrence.go holds the Recurrence of a Task (P-27, data-model.md 00013): the
// read of its task_recurrences row, the field checks of block P/1, the write of
// updateTask and the `month_day` capture of «Каждый месяц».
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/oapi-codegen/nullable"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// The F-1 (a) range of N in «Через N дней после выполнения» (P-27).
const (
	recurrenceIntervalMin = 1
	recurrenceIntervalMax = 365
)

// Field names of the Recurrence checks (block P/1), as the validator names
// them: the JSON pointer joined with dots.
const (
	recurrenceWeekdaysField = "recurrence.weekdays"
	recurrenceIntervalField = "recurrence.intervalDays"
)

// taskRecurrence reads the Recurrence row of one Task; nil = none.
func taskRecurrence(ctx context.Context, q *store.Queries, taskID int64) (*store.TaskRecurrence, error) {
	row, err := q.GetTaskRecurrence(ctx, taskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &row, nil
}

// recurrenceOf maps a task_recurrences row to the Recurrence schema (A-7):
// nil is `null`, `weekdays` is ascending and `[]` for every kind but
// `weekdays`, `intervalDays` is `null` unless `after_completion`.
func recurrenceOf(row *store.TaskRecurrence) *apigen.Recurrence {
	if row == nil {
		return nil
	}

	rule := apigen.Recurrence{
		Kind:     apigen.RecurrenceKind(row.Kind),
		Weekdays: weekdayList(row.Weekdays.Int64),
	}

	if row.IntervalDays.Valid {
		interval := int32(row.IntervalDays.Int64)
		rule.IntervalDays = &interval
	}

	return &rule
}

// checkRecurrence adds the field errors of a non-null Recurrence a request
// carries (block P/1): weekdays on another kind than `weekdays` are
// `invalid_format`, none on `weekdays` `required`, a repeat `duplicate`; an
// `intervalDays` on another kind than `after_completion` is `invalid_format`,
// none on `after_completion` `required`. The validator already answers a
// weekday outside 1–7 and an interval outside 1–365; the range checks here keep
// the database CHECKs from ever answering a 500.
func checkRecurrence(rule apigen.Recurrence, fields map[string]apigen.FieldCode) {
	switch {
	case rule.Kind != apigen.RecurrenceKindWeekdays && len(rule.Weekdays) > 0:
		fields[recurrenceWeekdaysField] = apigen.FieldCodeInvalidFormat
	case rule.Kind == apigen.RecurrenceKindWeekdays && len(rule.Weekdays) == 0:
		fields[recurrenceWeekdaysField] = apigen.FieldCodeRequired
	default:
		seen := make(map[apigen.IsoWeekday]bool, len(rule.Weekdays))

		for _, day := range rule.Weekdays {
			switch {
			case day < isoMonday || day > isoSunday:
				fields[recurrenceWeekdaysField] = apigen.FieldCodeOutOfRange
			case seen[day]:
				fields[recurrenceWeekdaysField] = apigen.FieldCodeDuplicate
			}

			seen[day] = true
		}
	}

	switch {
	case rule.Kind != apigen.RecurrenceKindAfterCompletion && rule.IntervalDays != nil:
		fields[recurrenceIntervalField] = apigen.FieldCodeInvalidFormat
	case rule.Kind == apigen.RecurrenceKindAfterCompletion && rule.IntervalDays == nil:
		fields[recurrenceIntervalField] = apigen.FieldCodeRequired
	case rule.IntervalDays != nil && (*rule.IntervalDays < recurrenceIntervalMin || *rule.IntervalDays > recurrenceIntervalMax):
		fields[recurrenceIntervalField] = apigen.FieldCodeOutOfRange
	}
}

// recurrenceColumns maps a checked Recurrence to its columns: the kind, the
// weekday bitmask (NULL for every kind but `weekdays`) and the interval (NULL
// for every kind but `after_completion`).
func recurrenceColumns(rule apigen.Recurrence) (string, sql.NullInt64, sql.NullInt64) {
	var weekdays, interval sql.NullInt64

	if rule.Kind == apigen.RecurrenceKindWeekdays {
		weekdays = sql.NullInt64{Int64: weekdayMask(rule.Weekdays), Valid: true}
	}

	if rule.Kind == apigen.RecurrenceKindAfterCompletion && rule.IntervalDays != nil {
		interval = sql.NullInt64{Int64: int64(*rule.IntervalDays), Valid: true}
	}

	return string(rule.Kind), weekdays, interval
}

// recurrenceChanged reports whether the Recurrence a PATCH carries differs
// from the stored row (nil = none): a rule that differs in kind, weekdays or
// interval, or `null` over a stored row. An absent field changes nothing.
func recurrenceChanged(value nullable.Nullable[apigen.Recurrence], stored *store.TaskRecurrence) bool {
	if !value.IsSpecified() {
		return false
	}

	if value.IsNull() {
		return stored != nil
	}

	if stored == nil {
		return true
	}

	kind, weekdays, interval := recurrenceColumns(value.MustGet())

	return kind != stored.Kind || weekdays != stored.Weekdays || interval != stored.IntervalDays
}

// writeRecurrence applies the Recurrence of one updateTask request inside its
// transaction, after the checks: a changed rule is upserted, `null` deletes
// the stored row (`recurrence_copied_at` stays), an equal rule writes nothing.
// deadlineDate is the Deadline date the request leaves. A new `monthly` rule
// (no row, or another kind before) takes its day, NULL without a Deadline; a
// stored `monthly` row without a day takes it once a Deadline is there (P-27).
func writeRecurrence(
	ctx context.Context,
	q *store.Queries,
	taskID int64,
	value nullable.Nullable[apigen.Recurrence],
	stored *store.TaskRecurrence,
	deadlineDate sql.NullString,
	now int64,
) error {
	if !recurrenceChanged(value, stored) {
		return captureMonthDay(ctx, q, stored, deadlineDate, now)
	}

	if value.IsNull() {
		return q.DeleteTaskRecurrence(ctx, taskID)
	}

	kind, weekdays, interval := recurrenceColumns(value.MustGet())

	var monthDay sql.NullInt64

	if kind == string(apigen.RecurrenceKindMonthly) {
		day, err := dayOfDate(deadlineDate)
		if err != nil {
			return err
		}

		monthDay = day
	}

	return q.UpsertTaskRecurrence(ctx, store.UpsertTaskRecurrenceParams{
		TaskID:       taskID,
		Kind:         kind,
		Weekdays:     weekdays,
		IntervalDays: interval,
		MonthDay:     monthDay,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

// captureMonthDay gives a stored `monthly` row without a day number the day of
// deadlineDate (P-27 «Каждый месяц»: the first Deadline set after the
// Recurrence). Any other row, a row that has its day and a missing Deadline
// write nothing; a later Deadline change never moves the day.
func captureMonthDay(ctx context.Context, q *store.Queries, stored *store.TaskRecurrence, deadlineDate sql.NullString, now int64) error {
	if stored == nil || stored.Kind != string(apigen.RecurrenceKindMonthly) || stored.MonthDay.Valid || !deadlineDate.Valid {
		return nil
	}

	day, err := dayOfDate(deadlineDate)
	if err != nil {
		return err
	}

	return q.SetRecurrenceMonthDay(ctx, store.SetRecurrenceMonthDayParams{
		MonthDay:  day,
		UpdatedAt: now,
		TaskID:    stored.TaskID,
	})
}

// dayOfDate is the day number of a local `YYYY-MM-DD` date; NULL stays NULL.
func dayOfDate(date sql.NullString) (sql.NullInt64, error) {
	if !date.Valid {
		return sql.NullInt64{}, nil
	}

	parsed, err := time.Parse(tz.LocalDateLayout, date.String)
	if err != nil {
		return sql.NullInt64{}, err
	}

	return sql.NullInt64{Int64: int64(parsed.Day()), Valid: true}, nil
}

// projectRecurrenceSet answers the ids of the Tasks of one Project that have
// a Recurrence, from one query per Board (Card.hasRecurrence).
func projectRecurrenceSet(ctx context.Context, q *store.Queries, projectID int64) (map[int64]bool, error) {
	ids, err := q.ListProjectRecurrenceTaskIDs(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set := make(map[int64]bool, len(ids))

	for _, id := range ids {
		set[id] = true
	}

	return set, nil
}
