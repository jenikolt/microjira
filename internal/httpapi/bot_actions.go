// bot_actions.go implements the Task logic of the two Bot buttons of P-16.4
// (026): a press completes a Task or moves its Deadline to tomorrow through the
// very rules and write paths the API uses.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/telegram"
	"microjira/internal/tz"
)

var _ telegram.TaskActions = (*Server)(nil)

// CompleteFromBot completes one Task from the «Готово» button (P-16.4). It runs
// completeTaskTx, the body of CompleteTask, inside one transaction (A-6), so the
// two paths cannot drift. The four contract failures become the line of the
// edited message instead of a Problem: a missing Task is OutcomeDeleted, an
// Archived or already Completed one OutcomeAlreadyCompleted, and a Project
// without a Final column OutcomeNoFinalColumn. Any other error goes back to the
// caller.
func (s *Server) CompleteFromBot(ctx context.Context, taskID int64) (telegram.ButtonOutcome, error) {
	now := s.clock.Now().UnixMilli()

	var changed bool

	err := s.inTx(ctx, func(q *store.Queries) error {
		var err error

		changed, err = completeTaskTx(ctx, q, taskID, now)

		return err
	})

	switch {
	case isProblem(err, apigen.ErrorCodeNotFound):
		return telegram.ButtonOutcome{Kind: telegram.OutcomeDeleted}, nil
	case isProblem(err, apigen.ErrorCodeTaskArchived):
		return telegram.ButtonOutcome{Kind: telegram.OutcomeAlreadyCompleted}, nil
	case isProblem(err, apigen.ErrorCodeNoFinalColumn):
		return telegram.ButtonOutcome{Kind: telegram.OutcomeNoFinalColumn}, nil
	case err != nil:
		return telegram.ButtonOutcome{}, err
	case !changed:
		return telegram.ButtonOutcome{Kind: telegram.OutcomeAlreadyCompleted}, nil
	default:
		return telegram.ButtonOutcome{Kind: telegram.OutcomeDone}, nil
	}
}

// PostponeFromBot moves one Task's Deadline to tomorrow in the Owner time zone
// (P-16.4, A-9). It keeps the time of day, keeps a date-only Deadline date-only
// and gives a Task without a Deadline a date-only one; "tomorrow" is the Owner's
// local tomorrow, not the stored date plus one. A Completed or Archived Task
// answers OutcomeAlreadyCompleted without a write, a missing one OutcomeDeleted.
// The Deadline gets a new `deadline_at` and `deadline_set_at = now`, so 025
// re-arms the Reminders (P-16.5); the one write goes through 013's
// UpdateTaskFields and bumps `version` once.
func (s *Server) PostponeFromBot(ctx context.Context, taskID int64) (telegram.ButtonOutcome, error) {
	// The Owner time zone is read before the transaction, so the one write
	// transaction stays one statement per row (A-6, A-9).
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return telegram.ButtonOutcome{}, err
	}

	now := s.clock.Now()
	nowMillis := now.UnixMilli()

	var outcome telegram.ButtonOutcome

	err = s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetTask(ctx, taskID)
		if errors.Is(err, sql.ErrNoRows) {
			outcome = telegram.ButtonOutcome{Kind: telegram.OutcomeDeleted}

			return nil
		}

		if err != nil {
			return err
		}

		// A Completed or Archived Task takes no new Deadline (P-6, P-13).
		if row.CompletedAt.Valid || row.ArchivedAt.Valid {
			outcome = telegram.ButtonOutcome{Kind: telegram.OutcomeAlreadyCompleted}

			return nil
		}

		tomorrow, err := tomorrowOf(location, now)
		if err != nil {
			return err
		}

		moment, err := tz.DeadlineAt(tomorrow, row.DeadlineTime.String, location)
		if err != nil {
			return err
		}

		// «На завтра» changes only the Deadline: every other column, the Plan
		// date too (P-24), is copied from the row.
		err = q.UpdateTaskFields(ctx, store.UpdateTaskFieldsParams{
			Title:           row.Title,
			Description:     row.Description,
			SearchText:      row.SearchText,
			DeadlineDate:    sql.NullString{String: tomorrow, Valid: true},
			DeadlineTime:    row.DeadlineTime,
			DeadlineAt:      sql.NullInt64{Int64: moment.UnixMilli(), Valid: true},
			DeadlineSetAt:   sql.NullInt64{Int64: nowMillis, Valid: true},
			EstimateMinutes: row.EstimateMinutes,
			Muted:           row.Muted,
			ChecklistTotal:  row.ChecklistTotal,
			ChecklistDone:   row.ChecklistDone,
			Importance:      row.Importance,
			PlanDate:        row.PlanDate,
			UpdatedAt:       nowMillis,
			ID:              row.ID,
		})
		if err != nil {
			return err
		}

		outcome = telegram.ButtonOutcome{Kind: telegram.OutcomePostponed, DeadlineTime: row.DeadlineTime.String}

		return nil
	})
	if err != nil {
		return telegram.ButtonOutcome{}, err
	}

	return outcome, nil
}

// tomorrowOf returns the local date after today in location as `YYYY-MM-DD`
// (A-9): the Owner's tomorrow, not the stored Deadline date plus one.
func tomorrowOf(location *time.Location, now time.Time) (string, error) {
	today, err := time.Parse(tz.LocalDateLayout, tz.LocalToday(location, now))
	if err != nil {
		return "", err
	}

	return today.AddDate(0, 0, 1).Format(tz.LocalDateLayout), nil
}

// isProblem reports whether err is the *Error of one code. The Bot actions use
// it to turn the contract failures of a shared handler body into message lines
// instead of Problems.
func isProblem(err error, code apigen.ErrorCode) bool {
	var apiErr *Error

	return errors.As(err, &apiErr) && apiErr.Code == code
}
