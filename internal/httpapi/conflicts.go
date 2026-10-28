// conflicts.go implements listPlanConflicts of P-29 (phase D) and the helpers
// the writes share to record and end Conflicts. The rules live in
// internal/planstore; no log line here carries a Tag, a Cycle date or a Title
// (ADR 0007).
package httpapi

import (
	"context"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/planstore"
)

// ListPlanConflicts answers GET /api/v1/plan/conflicts (P-29): in one
// transaction the ended Conflicts are deleted (derived state, evaluated on
// read), then the rest is listed by Plan date, then in Day plan order; none is
// `[]`, never `null` (A-7).
func (s *Server) ListPlanConflicts(ctx context.Context, _ apigen.ListPlanConflictsRequestObject) (apigen.ListPlanConflictsResponseObject, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	now := s.clock.Now()

	var conflicts []planstore.Conflict

	err = s.inTx(ctx, func(q *store.Queries) error {
		in, err := endConflicts(ctx, q, location, now)
		if err != nil {
			return err
		}

		conflicts, err = planstore.Conflicts(ctx, q, in)

		return err
	})
	if err != nil {
		return nil, s.planError(ctx, err)
	}

	items := make([]apigen.PlanConflict, 0, len(conflicts))

	for _, c := range conflicts {
		items = append(items, apigen.PlanConflict{
			TaskId:         c.TaskID,
			Title:          c.Title,
			ProjectId:      c.ProjectID,
			ProjectName:    c.ProjectName,
			ProjectColor:   apigen.ProjectColor(c.ProjectColor),
			ColumnId:       c.ColumnID,
			ColumnName:     c.ColumnName,
			PlanDate:       c.PlanDate,
			TagIds:         idList(c.TagIDs),
			SuggestedDate:  c.SuggestedDate,
			CancelColumnId: c.CancelColumnID,
			Version:        c.Version,
		})
	}

	return apigen.ListPlanConflicts200JSONResponse(items), nil
}

// endConflicts loads the planning inputs inside the transaction of q and
// deletes the Conflicts that have ended under them (P-29); it answers the
// inputs.
func endConflicts(ctx context.Context, q *store.Queries, location *time.Location, now time.Time) (planstore.Inputs, error) {
	in, err := planstore.Load(ctx, q, location, now)
	if err != nil {
		return planstore.Inputs{}, err
	}

	return in, planstore.EndConflicts(ctx, q, in)
}

// cycleWrite runs one Cycle write inside the transaction of q with the
// Conflict detection of P-29 around it: the inputs and the candidates before
// the write, the write, the inputs after it; only while the Cycle is on after
// the write, the candidates that stopped suiting their Plan date are recorded;
// then the ended Conflicts are deleted.
func cycleWrite(ctx context.Context, q *store.Queries, location *time.Location, now time.Time, write func() error) error {
	before, err := planstore.Load(ctx, q, location, now)
	if err != nil {
		return err
	}

	candidates, err := planstore.Candidates(ctx, q, before.Today)
	if err != nil {
		return err
	}

	if err := write(); err != nil {
		return err
	}

	after, err := planstore.Load(ctx, q, location, now)
	if err != nil {
		return err
	}

	if after.Calendar.Cycle != nil {
		if err := planstore.DetectConflicts(ctx, q, before, after, candidates, now.UnixMilli()); err != nil {
			return err
		}
	}

	return planstore.EndConflicts(ctx, q, after)
}

// inTxEndingConflicts is inTx for a write that may end Conflicts but never
// records one (P-29: a Day rule or Tag edit): fn runs first, then, in the same
// transaction, the Conflicts that have ended under the new inputs are deleted,
// so an ended Conflict does not come back before the next read. The Owner
// location is read before the transaction (A-9); now is the clock of the
// request in Unix milliseconds.
func (s *Server) inTxEndingConflicts(ctx context.Context, now int64, fn func(q *store.Queries) error) error {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return err
	}

	return s.inTx(ctx, func(q *store.Queries) error {
		if err := fn(q); err != nil {
			return err
		}

		_, err := endConflicts(ctx, q, location, time.UnixMilli(now))

		return err
	})
}
