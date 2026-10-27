// plan_drafts.go implements the Plan draft operations of P-25 (phase C2):
// buildPlanDraft, acceptPlanDraft, acceptPlanDraftItem and removePlanDraftItem.
// The rules live in internal/planstore; this file checks the fields, opens the
// transaction and maps the result. Only an accept writes a Plan date (ADR 0006).
package httpapi

import (
	"context"
	"errors"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/planstore"
	"microjira/internal/tz"
)

// BuildPlanDraft answers POST /api/v1/plan/drafts (P-23, P-24, P-25) with the
// new draft of `date`: not a real date is 400 `invalid_format`, a date before
// today 400 `out_of_range`. An empty build answers the date with no items.
func (s *Server) BuildPlanDraft(ctx context.Context, request apigen.BuildPlanDraftRequestObject) (apigen.BuildPlanDraftResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	date := request.Body.Date

	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	now := s.clock.Now()

	if _, err := time.Parse(tz.LocalDateLayout, date); err != nil {
		return nil, Validation(map[string]apigen.FieldCode{"date": apigen.FieldCodeInvalidFormat})
	}

	if date < tz.LocalToday(location, now) {
		return nil, Validation(map[string]apigen.FieldCode{"date": apigen.FieldCodeOutOfRange})
	}

	var draft *planstore.PlanDraft

	err = s.inTx(ctx, func(q *store.Queries) error {
		in, err := planstore.Load(ctx, q, location, now)
		if err != nil {
			return err
		}

		if err := planstore.BuildDraft(ctx, q, in, date, now.UnixMilli()); err != nil {
			return err
		}

		draft, err = planstore.Draft(ctx, q, in, date)

		return err
	})
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	if draft == nil {
		draft = &planstore.PlanDraft{Date: date}
	}

	return apigen.BuildPlanDraft200JSONResponse(toAPIPlanDraft(*draft)), nil
}

// AcceptPlanDraft answers POST /api/v1/plan/drafts/{date}/accept (P-25): 204
// once every placed Task has the Plan date, 404 when the draft has none.
func (s *Server) AcceptPlanDraft(ctx context.Context, request apigen.AcceptPlanDraftRequestObject) (apigen.AcceptPlanDraftResponseObject, error) {
	err := s.inDraftTx(ctx, func(q *store.Queries, in planstore.Inputs) error {
		return planstore.AcceptDraft(ctx, q, in, request.Date, in.Now)
	})
	if err != nil {
		return nil, s.draftError(ctx, err)
	}

	return apigen.AcceptPlanDraft204Response{}, nil
}

// AcceptPlanDraftItem answers POST
// /api/v1/plan/drafts/{date}/items/{taskId}/accept (P-25): 204 once the Task
// has the Plan date, 404 when it is not a placed Task of the draft.
func (s *Server) AcceptPlanDraftItem(ctx context.Context, request apigen.AcceptPlanDraftItemRequestObject) (apigen.AcceptPlanDraftItemResponseObject, error) {
	err := s.inDraftTx(ctx, func(q *store.Queries, in planstore.Inputs) error {
		return planstore.AcceptDraftItem(ctx, q, in, request.Date, request.TaskId, in.Now)
	})
	if err != nil {
		return nil, s.draftError(ctx, err)
	}

	return apigen.AcceptPlanDraftItem204Response{}, nil
}

// RemovePlanDraftItem answers DELETE /api/v1/plan/drafts/{date}/items/{taskId}
// (P-25, «Убрать»): 204 once the Task is out of the draft, which leaves the
// Task as it is; 404 when it is not in the draft.
func (s *Server) RemovePlanDraftItem(ctx context.Context, request apigen.RemovePlanDraftItemRequestObject) (apigen.RemovePlanDraftItemResponseObject, error) {
	err := s.inDraftTx(ctx, func(q *store.Queries, in planstore.Inputs) error {
		return planstore.RemoveDraftItem(ctx, q, in, request.Date, request.TaskId)
	})
	if err != nil {
		return nil, s.draftError(ctx, err)
	}

	return apigen.RemovePlanDraftItem204Response{}, nil
}

// inDraftTx reads the Owner location before the transaction (A-9), then runs fn
// inside one transaction with the planning inputs loaded there.
func (s *Server) inDraftTx(ctx context.Context, fn func(q *store.Queries, in planstore.Inputs) error) error {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return err
	}

	now := s.clock.Now()

	return s.inTx(ctx, func(q *store.Queries) error {
		in, err := planstore.Load(ctx, q, location, now)
		if err != nil {
			return err
		}

		return fn(q, in)
	})
}

// draftError maps planstore.ErrNoDraft to the 404 of A-7 and anything else as
// planError does.
func (s *Server) draftError(ctx context.Context, err error) *Error {
	if errors.Is(err, planstore.ErrNoDraft) {
		return NotFound()
	}

	return s.planError(ctx, err)
}

// toAPIPlanDraft maps a planstore.PlanDraft to the PlanDraft schema; every list
// is `[]`, never `null` (A-7).
func toAPIPlanDraft(draft planstore.PlanDraft) apigen.PlanDraft {
	items := make([]apigen.PlanDraftItem, 0, len(draft.Items))

	for _, item := range draft.Items {
		var reasonDate *string

		var reasonTagID *int64

		if item.Reason.Date != "" {
			date := item.Reason.Date
			reasonDate = &date
		}

		if item.Reason.TagID != 0 {
			id := item.Reason.TagID
			reasonTagID = &id
		}

		items = append(items, apigen.PlanDraftItem{
			TaskId:              item.ID,
			Title:               item.Title,
			ProjectId:           item.ProjectID,
			ProjectName:         item.ProjectName,
			ProjectColor:        apigen.ProjectColor(item.ProjectColor),
			ColumnId:            item.ColumnID,
			ColumnName:          item.ColumnName,
			Placed:              item.Placed,
			DeadlineDate:        item.DeadlineDate,
			DeadlineTime:        item.DeadlineTime,
			DeadlineAt:          item.DeadlineAt,
			Overdue:             item.Overdue,
			EstimateMinutes:     minutesPtr(item.EstimateMinutes),
			SpentMinutes:        int32(item.SpentMinutes),
			WorkMinutes:         int32(item.WorkMinutes),
			SlackDays:           minutesPtr(item.SlackDays),
			EffectiveImportance: apigen.Importance(item.EffectiveImportance),
			TagIds:              idList(item.TagIDs),
			Reason:              apigen.PlanDraftReason(item.Reason.Kind),
			ReasonDate:          reasonDate,
			ReasonTagId:         reasonTagID,
			Version:             item.Version,
		})
	}

	return apigen.PlanDraft{Date: draft.Date, Items: items}
}
