// plan.go implements the Day plan operations of P-24 (phase C1): getDayPlan,
// listPoolTasks and planTasks. The reads go through internal/planstore, which
// holds the Day plan rules; this file maps its structs to the schemas.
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
	"microjira/internal/planstore"
	"microjira/internal/tz"
)

// GetDayPlan answers GET /api/v1/plan (P-23, P-24, P-25): the Day plan of
// `date`, today in the Owner time zone when it is absent, with the date's Plan
// draft or `null`. A `date` that is not a real date is the 400
// `invalid_format`; a past date is allowed and has no `notDone` rows and no
// draft.
func (s *Server) GetDayPlan(ctx context.Context, request apigen.GetDayPlanRequestObject) (apigen.GetDayPlanResponseObject, error) {
	if request.Params.Date != nil {
		if _, err := time.Parse(tz.LocalDateLayout, *request.Params.Date); err != nil {
			return nil, Validation(map[string]apigen.FieldCode{"date": apigen.FieldCodeInvalidFormat})
		}
	}

	in, err := s.planInputs(ctx)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	date := in.Today
	if request.Params.Date != nil {
		date = *request.Params.Date
	}

	plan, err := planstore.DayPlan(ctx, s.q, in, date)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	draft, err := planstore.Draft(ctx, s.q, in, date)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	answer := toAPIDayPlan(plan)

	if draft != nil {
		mapped := toAPIPlanDraft(*draft)
		answer.Draft = &mapped
	}

	return apigen.GetDayPlan200JSONResponse(answer), nil
}

// ListPoolTasks answers GET /api/v1/plan/pool (P-3, P-24): the Tasks offered
// for planning; none is `[]`, never `null` (A-7).
func (s *Server) ListPoolTasks(ctx context.Context, _ apigen.ListPoolTasksRequestObject) (apigen.ListPoolTasksResponseObject, error) {
	in, err := s.planInputs(ctx)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	tasks, err := planstore.PoolTasks(ctx, s.q, in)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	items := make([]apigen.PoolTask, 0, len(tasks))

	for _, task := range tasks {
		items = append(items, toAPIPoolTask(task))
	}

	return apigen.ListPoolTasks200JSONResponse(items), nil
}

// PlanTasks answers POST /api/v1/plan/tasks (P-24) with 204. The checks keep the
// order of the contract: the fields (400: `date` not a real date or before
// today, an id given twice), then in one transaction every Task (404 unknown,
// 409 `task_archived`), and only then the writes. A Task that already has the
// Plan date keeps its `version`; any other Task, Completed ones and any Column
// included, gets the date, one `version` step and `updated_at` = now.
func (s *Server) PlanTasks(ctx context.Context, request apigen.PlanTasksRequestObject) (apigen.PlanTasksResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	now := s.clock.Now()

	if err := checkPlanTasks(body, tz.LocalToday(location, now)); err != nil {
		return nil, err
	}

	date := sql.NullString{String: body.Date, Valid: true}

	err = s.inTx(ctx, func(q *store.Queries) error {
		changed := make([]int64, 0, len(body.TaskIds))

		for _, id := range body.TaskIds {
			row, err := q.GetTask(ctx, id)
			if err != nil {
				return err
			}

			if row.ArchivedAt.Valid {
				return Conflict(apigen.ErrorCodeTaskArchived)
			}

			if row.PlanDate != date {
				changed = append(changed, id)
			}
		}

		for _, id := range changed {
			if err := q.SetTaskPlanDate(ctx, store.SetTaskPlanDateParams{PlanDate: date, UpdatedAt: now.UnixMilli(), ID: id}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	return apigen.PlanTasks204Response{}, nil
}

// checkPlanTasks answers the 400 of A-7 with every field error of a planTasks
// request, or nil: `date` must be a real date (`invalid_format`; the contract
// pattern accepts `2026-02-30`) and today or later (`out_of_range`, P-24); an
// id given twice is `duplicate` on `taskIds`.
func checkPlanTasks(body apigen.PlanTasksRequest, today string) error {
	fields := make(map[string]apigen.FieldCode)

	if _, err := time.Parse(tz.LocalDateLayout, body.Date); err != nil {
		fields["date"] = apigen.FieldCodeInvalidFormat
	} else if body.Date < today {
		// Both sides are `YYYY-MM-DD`, so the string order is the date order.
		fields["date"] = apigen.FieldCodeOutOfRange
	}

	seen := make(map[int64]bool, len(body.TaskIds))

	for _, id := range body.TaskIds {
		if seen[id] {
			fields["taskIds"] = apigen.FieldCodeDuplicate
		}

		seen[id] = true
	}

	if len(fields) > 0 {
		return Validation(fields)
	}

	return nil
}

// planInputs reads the Owner location before any read, then the planning
// inputs at the clock of the Instance.
func (s *Server) planInputs(ctx context.Context) (planstore.Inputs, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return planstore.Inputs{}, err
	}

	return planstore.Load(ctx, s.q, location, s.clock.Now())
}

// toAPIDayPlan maps a planstore.Plan to the DayPlan schema; every list is `[]`,
// never `null` (A-7).
func toAPIDayPlan(plan planstore.Plan) apigen.DayPlan {
	return apigen.DayPlan{
		Date:                 plan.Date,
		Today:                plan.Today,
		DateTagIds:           idList(plan.DateTagIDs),
		PredictedTagIds:      idList(plan.PredictedTagIDs),
		DayCapacityMinutes:   int32(plan.DayCapacityMinutes),
		CapacityTotalMinutes: int32(plan.CapacityTotalMinutes),
		Planned:              toAPIDayPlanTasks(plan.Planned),
		NotDone:              toAPIDayPlanTasks(plan.NotDone),
	}
}

// toAPIDayPlanTasks maps the rows of one Day plan group.
func toAPIDayPlanTasks(tasks []planstore.DayPlanTask) []apigen.DayPlanTask {
	items := make([]apigen.DayPlanTask, 0, len(tasks))

	for _, task := range tasks {
		items = append(items, apigen.DayPlanTask{
			TaskId:              task.ID,
			Title:               task.Title,
			ProjectId:           task.ProjectID,
			ProjectName:         task.ProjectName,
			ProjectColor:        apigen.ProjectColor(task.ProjectColor),
			ColumnId:            task.ColumnID,
			ColumnName:          task.ColumnName,
			PlanDate:            task.PlanDate,
			CompletedAt:         task.CompletedAt,
			DeadlineDate:        task.DeadlineDate,
			DeadlineTime:        task.DeadlineTime,
			DeadlineAt:          task.DeadlineAt,
			Overdue:             task.Overdue,
			EstimateMinutes:     minutesPtr(task.EstimateMinutes),
			SpentMinutes:        int32(task.SpentMinutes),
			WorkMinutes:         int32(task.WorkMinutes),
			SlackDays:           minutesPtr(task.SlackDays),
			EffectiveImportance: apigen.Importance(task.EffectiveImportance),
			TagIds:              idList(task.TagIDs),
			Warnings: apigen.PlanWarnings{
				MissingTagIds:      idList(task.Warnings.MissingTagIDs),
				IncompatibleTagIds: idList(task.Warnings.IncompatibleTagIDs),
				AfterDeadline:      task.Warnings.AfterDeadline,
				ExceedsDayCapacity: task.Warnings.ExceedsDayCapacity,
			},
			Version: task.Version,
		})
	}

	return items
}

// toAPIPoolTask maps a planstore.PoolTask to the PoolTask schema.
func toAPIPoolTask(task planstore.PoolTask) apigen.PoolTask {
	return apigen.PoolTask{
		TaskId:              task.ID,
		Title:               task.Title,
		ProjectId:           task.ProjectID,
		ProjectName:         task.ProjectName,
		ProjectColor:        apigen.ProjectColor(task.ProjectColor),
		ColumnId:            task.ColumnID,
		ColumnName:          task.ColumnName,
		DeadlineDate:        task.DeadlineDate,
		DeadlineTime:        task.DeadlineTime,
		DeadlineAt:          task.DeadlineAt,
		EstimateMinutes:     minutesPtr(task.EstimateMinutes),
		SpentMinutes:        int32(task.SpentMinutes),
		EffectiveImportance: apigen.Importance(task.EffectiveImportance),
		TagIds:              idList(task.TagIDs),
		Version:             task.Version,
	}
}

// idList copies ids into a list that is `[]`, never `null`, on the wire.
func idList(ids []int64) []int64 {
	list := make([]int64, 0, len(ids))

	return append(list, ids...)
}

// minutesPtr maps an optional int to the *int32 of the schema.
func minutesPtr(value *int) *int32 {
	if value == nil {
		return nil
	}

	converted := int32(*value)

	return &converted
}

// planError maps err to the API error of a Day plan operation: the *Error a
// handler already built, `sql.ErrNoRows` (an unknown Task) as the 404 of A-7,
// anything else as a logged 500 that carries no database details.
func (s *Server) planError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "plan failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
