// cycle.go implements the Cycle operations of P-29 on the cycle_* settings and
// the cycle_periods table: the Cycle with its prediction, the merge of its
// settings, the recorded periods and «Удалить все данные цикла», which deletes
// the Cycle data and compacts the database file (ADR 0007, F-4 (a)). Every
// other write records and ends Conflicts through cycleWrite (conflicts.go). No
// log line here carries a Cycle date or a Tag of the mapping (ADR 0007).
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/oapi-codegen/nullable"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// The ranges of the Cycle settings (F-2 (a), data-model.md 00016). The
// request validator answers them first; the checks here keep the database
// CHECKs from ever answering a 500.
const (
	cycleLengthMin    = 15
	cycleLengthMax    = 99
	cyclePeriodDayMin = 1
	cyclePeriodDayMax = 14
)

// GetCycle answers GET /api/v1/cycle (P-29): the settings, the recorded
// periods (newest start first) and the prediction at today in the Owner time
// zone (A-9), `null` without a period.
func (s *Server) GetCycle(ctx context.Context, _ apigen.GetCycleRequestObject) (apigen.GetCycleResponseObject, error) {
	today, err := s.cycleToday(ctx)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	cycle, err := readCycle(ctx, s.q, today)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	return apigen.GetCycle200JSONResponse(cycle), nil
}

// UpdateCycle answers PATCH /api/v1/cycle (P-23, P-29): a merge of the fields
// the body carries (A-7); `null` clears `periodTagId`, `preTagId` or
// `preDays`. The checks keep the order of the task contract: the ranges (400),
// then a given Tag that does not exist (404). The settings are one write with
// `updated_at` = now; every field counts as a Cycle change for the Conflicts
// (cycleWrite, F-5 (a)).
func (s *Server) UpdateCycle(ctx context.Context, request apigen.UpdateCycleRequestObject) (apigen.UpdateCycleResponseObject, error) {
	var patch apigen.CyclePatch

	if request.Body != nil {
		patch = *request.Body
	}

	location, now, err := s.cycleClock(ctx)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	var cycle apigen.Cycle

	err = s.inTx(ctx, func(q *store.Queries) error {
		err := cycleWrite(ctx, q, location, now, func() error {
			row, err := q.GetSettings(ctx)
			if err != nil {
				return err
			}

			params := mergeCyclePatch(&patch, row)
			params.UpdatedAt = now.UnixMilli()

			if err := checkCycleSettings(params); err != nil {
				return err
			}

			for _, tag := range []nullable.Nullable[int64]{patch.PeriodTagId, patch.PreTagId} {
				if tag.IsSpecified() && !tag.IsNull() {
					if _, err := q.GetTag(ctx, tag.MustGet()); err != nil {
						return err
					}
				}
			}

			return q.UpdateCycleSettings(ctx, params)
		})
		if err != nil {
			return err
		}

		cycle, err = readCycle(ctx, q, tz.LocalToday(location, now))

		return err
	})
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	return apigen.UpdateCycle200JSONResponse(cycle), nil
}

// DeleteCycleData answers DELETE /api/v1/cycle (P-29, F-4 (a), ADR 0007) with
// 204: one transaction deletes every recorded period and every Conflict and
// resets the Cycle settings to the 00016 defaults; after the commit VACUUM
// rewrites the file so freed pages keep no Cycle data, and a TRUNCATE
// checkpoint empties the WAL. Both run on the pool outside any transaction
// (SQLite refuses VACUUM inside one). A failure of either is logged and
// answered 500; the delete has committed by then, and a second call is
// harmless.
func (s *Server) DeleteCycleData(ctx context.Context, _ apigen.DeleteCycleDataRequestObject) (apigen.DeleteCycleDataResponseObject, error) {
	now := s.clock.Now().UnixMilli()

	err := s.inTx(ctx, func(q *store.Queries) error {
		if err := q.DeleteAllCyclePeriods(ctx); err != nil {
			return err
		}

		if err := q.DeleteAllPlanConflicts(ctx); err != nil {
			return err
		}

		return q.ResetCycleSettings(ctx, now)
	})
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	for _, statement := range []string{"VACUUM", "PRAGMA wal_checkpoint(TRUNCATE)"} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			slog.ErrorContext(ctx, "cycle data compaction failed", "statement", statement, "err", err)

			return nil, NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
		}
	}

	return apigen.DeleteCycleData204Response{}, nil
}

// CreateCyclePeriod answers POST /api/v1/cycle/periods (P-29, F-14 (a)) with
// the 201 period; the checks are those of checkCyclePeriod, all together. The
// write records and ends Conflicts (cycleWrite).
func (s *Server) CreateCyclePeriod(ctx context.Context, request apigen.CreateCyclePeriodRequestObject) (apigen.CreateCyclePeriodResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	draft := cyclePeriodDraft{start: request.Body.StartDate}

	if request.Body.EndDate != nil {
		draft.end = sql.NullString{String: *request.Body.EndDate, Valid: true}
	}

	location, now, err := s.cycleClock(ctx)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	today := tz.LocalToday(location, now)

	var created store.CyclePeriod

	err = s.inTx(ctx, func(q *store.Queries) error {
		if err := checkCyclePeriod(ctx, q, draft, 0, today); err != nil {
			return err
		}

		return cycleWrite(ctx, q, location, now, func() error {
			var err error

			created, err = q.InsertCyclePeriod(ctx, store.InsertCyclePeriodParams{
				StartDate: draft.start,
				EndDate:   draft.end,
				CreatedAt: now.UnixMilli(),
				UpdatedAt: now.UnixMilli(),
			})

			return err
		})
	})
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	return apigen.CreateCyclePeriod201JSONResponse(toAPICyclePeriod(created)), nil
}

// UpdateCyclePeriod answers PATCH /api/v1/cycle/periods/{periodId} (P-29): the
// path period (404), then the merge over the stored period (`endDate: null`
// clears it) and the checks of createCyclePeriod on the merged values, where
// `duplicate` means another period holds the start. A request that changes
// nothing writes nothing; a change records and ends Conflicts (cycleWrite).
func (s *Server) UpdateCyclePeriod(ctx context.Context, request apigen.UpdateCyclePeriodRequestObject) (apigen.UpdateCyclePeriodResponseObject, error) {
	var patch apigen.CyclePeriodPatch

	if request.Body != nil {
		patch = *request.Body
	}

	location, now, err := s.cycleClock(ctx)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	today := tz.LocalToday(location, now)

	var updated store.CyclePeriod

	err = s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetCyclePeriod(ctx, request.PeriodId)
		if err != nil {
			return err
		}

		draft := cyclePeriodDraft{start: row.StartDate, end: row.EndDate}

		if patch.StartDate != nil {
			draft.start = *patch.StartDate
		}

		if patch.EndDate.IsSpecified() {
			draft.end = sql.NullString{}

			if !patch.EndDate.IsNull() {
				draft.end = sql.NullString{String: patch.EndDate.MustGet(), Valid: true}
			}
		}

		if err := checkCyclePeriod(ctx, q, draft, row.ID, today); err != nil {
			return err
		}

		if draft.start == row.StartDate && draft.end == row.EndDate {
			updated = row

			return nil
		}

		return cycleWrite(ctx, q, location, now, func() error {
			updated, err = q.UpdateCyclePeriod(ctx, store.UpdateCyclePeriodParams{
				StartDate: draft.start,
				EndDate:   draft.end,
				UpdatedAt: now.UnixMilli(),
				ID:        row.ID,
			})

			return err
		})
	})
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	return apigen.UpdateCyclePeriod200JSONResponse(toAPICyclePeriod(updated)), nil
}

// DeleteCyclePeriod answers DELETE /api/v1/cycle/periods/{periodId} (P-29)
// with 204; an unknown id is the 404 of A-7. The delete records and ends
// Conflicts (cycleWrite).
func (s *Server) DeleteCyclePeriod(ctx context.Context, request apigen.DeleteCyclePeriodRequestObject) (apigen.DeleteCyclePeriodResponseObject, error) {
	location, now, err := s.cycleClock(ctx)
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	err = s.inTx(ctx, func(q *store.Queries) error {
		return cycleWrite(ctx, q, location, now, func() error {
			deleted, err := q.DeleteCyclePeriod(ctx, request.PeriodId)
			if err != nil {
				return err
			}

			if deleted == 0 {
				return NotFound()
			}

			return nil
		})
	})
	if err != nil {
		return nil, s.cycleError(ctx, err)
	}

	return apigen.DeleteCyclePeriod204Response{}, nil
}

// cyclePeriodDraft is a period as its checks see it: the request merged over
// the stored period (createCyclePeriod merges over nothing).
type cyclePeriodDraft struct {
	start string
	end   sql.NullString
}

// cycleClock is the Owner location and the clock of the Instance (A-9), read
// before any transaction.
func (s *Server) cycleClock(ctx context.Context) (*time.Location, time.Time, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}

	return location, s.clock.Now(), nil
}

// cycleToday is today in the Owner time zone (A-9), read before any
// transaction.
func (s *Server) cycleToday(ctx context.Context) (string, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return "", err
	}

	return tz.LocalToday(location, s.clock.Now()), nil
}

// readCycle reads the Cycle settings and periods and maps them, with the
// prediction at today, to the Cycle schema.
func readCycle(ctx context.Context, q *store.Queries, today string) (apigen.Cycle, error) {
	row, err := q.GetSettings(ctx)
	if err != nil {
		return apigen.Cycle{}, err
	}

	periods, err := q.ListCyclePeriods(ctx)
	if err != nil {
		return apigen.Cycle{}, err
	}

	return toAPICycle(row, periods, today), nil
}

// toAPICycle maps the settings row and the periods (newest start first) to
// the Cycle schema (A-7): a NULL mapping column is `null`, `periods` is `[]`,
// never `null`, and `prediction` is `null` without a period.
func toAPICycle(row store.Setting, periods []store.CyclePeriod, today string) apigen.Cycle {
	cycle := apigen.Cycle{
		Enabled:         row.CycleEnabled != 0,
		UsualLengthDays: int32(row.CycleUsualLengthDays),
		UsualPeriodDays: int32(row.CycleUsualPeriodDays),
		PeriodTagId:     nullableInt64(row.CyclePeriodTagID),
		PreTagId:        nullableInt64(row.CyclePreTagID),
		Periods:         make([]apigen.CyclePeriod, 0, len(periods)),
	}

	if row.CyclePreDays.Valid {
		preDays := int32(row.CyclePreDays.Int64)
		cycle.PreDays = &preDays
	}

	recorded := make([]planning.Period, 0, len(periods))

	for _, period := range periods {
		cycle.Periods = append(cycle.Periods, toAPICyclePeriod(period))
		recorded = append(recorded, planning.Period{Start: period.StartDate, End: period.EndDate.String})
	}

	if len(recorded) == 0 {
		return cycle
	}

	p := planning.PredictCycle(recorded, int(row.CycleUsualLengthDays), int(row.CycleUsualPeriodDays), today)

	prediction := apigen.CyclePrediction{
		CycleLengthDays: int32(p.CycleLengthDays),
		PeriodDays:      int32(p.PeriodDays),
		RecordedCycles:  int32(p.RecordedCycles),
		BandDays:        int32(p.BandDays),
		Periods:         make([]apigen.PredictedPeriod, 0, len(p.Periods)),
	}

	for _, period := range p.Periods {
		prediction.Periods = append(prediction.Periods, apigen.PredictedPeriod{StartDate: period.Start, EndDate: period.End})
	}

	cycle.Prediction = &prediction

	return cycle
}

// toAPICyclePeriod maps one period row to the CyclePeriod schema; a NULL end
// is `null`.
func toAPICyclePeriod(row store.CyclePeriod) apigen.CyclePeriod {
	return apigen.CyclePeriod{
		Id:        row.ID,
		StartDate: row.StartDate,
		EndDate:   nullableString(row.EndDate),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

// mergeCyclePatch merges the fields a PATCH carries over the stored settings;
// UpdatedAt is left to the caller.
func mergeCyclePatch(patch *apigen.CyclePatch, row store.Setting) store.UpdateCycleSettingsParams {
	params := store.UpdateCycleSettingsParams{
		CycleEnabled:         row.CycleEnabled,
		CycleUsualLengthDays: row.CycleUsualLengthDays,
		CycleUsualPeriodDays: row.CycleUsualPeriodDays,
		CyclePeriodTagID:     row.CyclePeriodTagID,
		CyclePreTagID:        row.CyclePreTagID,
		CyclePreDays:         row.CyclePreDays,
	}

	if patch.Enabled != nil {
		params.CycleEnabled = boolColumn(*patch.Enabled)
	}

	if patch.UsualLengthDays != nil {
		params.CycleUsualLengthDays = int64(*patch.UsualLengthDays)
	}

	if patch.UsualPeriodDays != nil {
		params.CycleUsualPeriodDays = int64(*patch.UsualPeriodDays)
	}

	if patch.PeriodTagId.IsSpecified() {
		params.CyclePeriodTagID = sql.NullInt64{}

		if !patch.PeriodTagId.IsNull() {
			params.CyclePeriodTagID = sql.NullInt64{Int64: patch.PeriodTagId.MustGet(), Valid: true}
		}
	}

	if patch.PreTagId.IsSpecified() {
		params.CyclePreTagID = sql.NullInt64{}

		if !patch.PreTagId.IsNull() {
			params.CyclePreTagID = sql.NullInt64{Int64: patch.PreTagId.MustGet(), Valid: true}
		}
	}

	if patch.PreDays.IsSpecified() {
		params.CyclePreDays = sql.NullInt64{}

		if !patch.PreDays.IsNull() {
			params.CyclePreDays = sql.NullInt64{Int64: int64(patch.PreDays.MustGet()), Valid: true}
		}
	}

	return params
}

// checkCycleSettings answers the 400 of A-7 with `out_of_range` for every
// Cycle setting outside its range (F-2 (a)), or nil.
func checkCycleSettings(params store.UpdateCycleSettingsParams) error {
	fields := make(map[string]apigen.FieldCode)

	if params.CycleUsualLengthDays < cycleLengthMin || params.CycleUsualLengthDays > cycleLengthMax {
		fields["usualLengthDays"] = apigen.FieldCodeOutOfRange
	}

	if params.CycleUsualPeriodDays < cyclePeriodDayMin || params.CycleUsualPeriodDays > cyclePeriodDayMax {
		fields["usualPeriodDays"] = apigen.FieldCodeOutOfRange
	}

	if params.CyclePreDays.Valid &&
		(params.CyclePreDays.Int64 < cyclePeriodDayMin || params.CyclePreDays.Int64 > cyclePeriodDayMax) {
		fields["preDays"] = apigen.FieldCodeOutOfRange
	}

	if len(fields) > 0 {
		return Validation(fields)
	}

	return nil
}

// checkCyclePeriod answers the 400 of A-7 with every field error of a period
// (P-29, F-14 (a)), or nil: a date that is not a calendar date is
// `invalid_format`; a start after today is `in_future`; a start another period
// than self (0 = none) holds is `duplicate`; an end before the start is
// `out_of_range`, an end after today `in_future`.
func checkCyclePeriod(ctx context.Context, q *store.Queries, draft cyclePeriodDraft, self int64, today string) error {
	fields := make(map[string]apigen.FieldCode)

	startOK := isLocalDate(draft.start)

	switch {
	case !startOK:
		fields["startDate"] = apigen.FieldCodeInvalidFormat
	case draft.start > today:
		fields["startDate"] = apigen.FieldCodeInFuture
	default:
		id, err := q.GetCyclePeriodIDByStart(ctx, draft.start)

		switch {
		case err == nil && id != self:
			fields["startDate"] = apigen.FieldCodeDuplicate
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}
	}

	if draft.end.Valid {
		// Both sides are `YYYY-MM-DD`, so the string order is the date order.
		switch end := draft.end.String; {
		case !isLocalDate(end):
			fields["endDate"] = apigen.FieldCodeInvalidFormat
		case startOK && end < draft.start:
			fields["endDate"] = apigen.FieldCodeOutOfRange
		case end > today:
			fields["endDate"] = apigen.FieldCodeInFuture
		}
	}

	if len(fields) > 0 {
		return Validation(fields)
	}

	return nil
}

// isLocalDate reports whether value is a calendar date `YYYY-MM-DD` (the
// contract pattern accepts `2026-02-30`).
func isLocalDate(value string) bool {
	_, err := time.Parse(tz.LocalDateLayout, value)

	return err == nil
}

// cycleError maps err to the API error of a Cycle operation: the *Error a
// handler already built, `sql.ErrNoRows` as the 404 of A-7, anything else as a
// logged 500 that carries no database details and no Cycle data.
func (s *Server) cycleError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "cycle failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
