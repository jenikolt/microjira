// bot_actions.go implements the Task logic of the Reminder buttons of P-16.4
// (026, 055): a press completes, postpones, mutes, plans or moves a Task
// through the very rules and write paths the API uses. Quick capture (056)
// creates a Task the way createTask does.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
	"microjira/internal/planstore"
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
	copies, err := s.newRecurrenceCopies(ctx)
	if err != nil {
		return telegram.ButtonOutcome{}, err
	}

	now := s.clock.Now().UnixMilli()

	var changed bool

	err = s.inTx(ctx, func(q *store.Queries) error {
		var err error

		changed, err = completeTaskTx(ctx, q, copies, taskID, now)

		return err
	})
	if err != nil {
		copies.discard()
	}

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

// botPress is the shared frame of the Task buttons of P-16.4 (T). It reads the
// Owner time zone before the transaction (A-9), takes the clock once and runs
// one transaction (A-6). Inside it the press rule comes first: no Task is
// OutcomeDeleted, a Completed or Archived Task OutcomeAlreadyCompleted, and
// neither writes. Then apply decides the outcome and its one write.
func (s *Server) botPress(
	ctx context.Context,
	taskID int64,
	apply func(q *store.Queries, row store.Task, location *time.Location, now time.Time) (telegram.ButtonOutcome, error),
) (telegram.ButtonOutcome, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return telegram.ButtonOutcome{}, err
	}

	now := s.clock.Now()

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

		// A Completed or Archived Task takes no change from a button (P-6, P-13).
		if row.CompletedAt.Valid || row.ArchivedAt.Valid {
			outcome = telegram.ButtonOutcome{Kind: telegram.OutcomeAlreadyCompleted}

			return nil
		}

		outcome, err = apply(q, row, location, now)

		return err
	})
	if err != nil {
		return telegram.ButtonOutcome{}, err
	}

	return outcome, nil
}

// PostponeFromBot moves one Task's Deadline by one step (P-16.4, P-16.4 (T),
// A-9): «На завтра» to the Owner's tomorrow and «Через неделю» to the Owner's
// today + 7 days, both keeping the time of day and giving a Task without a
// Deadline a date-only one; «Через 1 ч» to one hour after a timed Deadline, or
// to now + 1 h when the Deadline has no time or is gone (F-9 (a)). The new
// `deadline_at` comes from tz.DeadlineAt and `deadline_set_at = now` re-arms
// the Reminders (P-16.5); the one write goes through UpdateTaskFields and bumps
// `version` once.
func (s *Server) PostponeFromBot(ctx context.Context, taskID int64, step telegram.PostponeStep) (telegram.ButtonOutcome, error) {
	return s.botPress(ctx, taskID, func(q *store.Queries, row store.Task, location *time.Location, now time.Time) (telegram.ButtonOutcome, error) {
		date, timeOfDay, err := postponeTarget(row, step, location, now)
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		moment, err := tz.DeadlineAt(date, timeOfDay, location)
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		params := taskFieldsOf(row, now.UnixMilli())
		params.DeadlineDate = sql.NullString{String: date, Valid: true}
		params.DeadlineTime = sql.NullString{String: timeOfDay, Valid: timeOfDay != ""}
		params.DeadlineAt = sql.NullInt64{Int64: moment.UnixMilli(), Valid: true}
		params.DeadlineSetAt = sql.NullInt64{Int64: now.UnixMilli(), Valid: true}

		if err := q.UpdateTaskFields(ctx, params); err != nil {
			return telegram.ButtonOutcome{}, err
		}

		// A `monthly` Recurrence without a day number takes the day of this
		// first Deadline (P-27); it rides with the write above.
		recurrence, err := taskRecurrence(ctx, q, row.ID)
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		if err := captureMonthDay(ctx, q, recurrence, params.DeadlineDate, now.UnixMilli()); err != nil {
			return telegram.ButtonOutcome{}, err
		}

		return telegram.ButtonOutcome{
			Kind:         telegram.OutcomePostponed,
			DeadlineDate: date,
			DeadlineTime: timeOfDay,
			Today:        tz.LocalToday(location, now),
		}, nil
	})
}

// postponeTarget is the new local Deadline of one Postpone step: the date and
// the time, "" for a date-only Deadline.
func postponeTarget(row store.Task, step telegram.PostponeStep, location *time.Location, now time.Time) (string, string, error) {
	switch step {
	case telegram.PostponeTomorrow:
		tomorrow, err := tomorrowOf(location, now)

		return tomorrow, row.DeadlineTime.String, err
	case telegram.PostponeWeek:
		today, err := time.Parse(tz.LocalDateLayout, tz.LocalToday(location, now))
		if err != nil {
			return "", "", err
		}

		return today.AddDate(0, 0, 7).Format(tz.LocalDateLayout), row.DeadlineTime.String, nil
	case telegram.PostponeHour:
		// A timed Deadline moves by one hour of real time, so 23:30 becomes
		// 00:30 of the next date and a DST change is crossed correctly; without
		// a time the Deadline becomes now + 1 h (F-9 (a)).
		base := now
		if row.DeadlineTime.Valid && row.DeadlineAt.Valid {
			base = time.UnixMilli(row.DeadlineAt.Int64)
		}

		local := base.Add(time.Hour).In(location)

		return local.Format(tz.LocalDateLayout), local.Format("15:04"), nil
	default:
		return "", "", fmt.Errorf("postpone step %d: unknown", step)
	}
}

// MuteFromBot mutes one Task from «Не напоминать» (P-16.4 (T)): `muted = 1`
// through UpdateTaskFields with every other column copied, one `version + 1`.
// An already Muted Task answers OutcomeMuted without a write.
func (s *Server) MuteFromBot(ctx context.Context, taskID int64) (telegram.ButtonOutcome, error) {
	return s.botPress(ctx, taskID, func(q *store.Queries, row store.Task, _ *time.Location, now time.Time) (telegram.ButtonOutcome, error) {
		if row.Muted != 0 {
			return telegram.ButtonOutcome{Kind: telegram.OutcomeMuted}, nil
		}

		params := taskFieldsOf(row, now.UnixMilli())
		params.Muted = 1

		if err := q.UpdateTaskFields(ctx, params); err != nil {
			return telegram.ButtonOutcome{}, err
		}

		return telegram.ButtonOutcome{Kind: telegram.OutcomeMuted}, nil
	})
}

// PlanTodayFromBot sets the Plan date of one Task to the Owner's today from «В
// план на сегодня» (P-16.4 (T), P-24) through SetTaskPlanDate, one `version +
// 1`. A Plan date that is today already answers OutcomePlanned without a write.
func (s *Server) PlanTodayFromBot(ctx context.Context, taskID int64) (telegram.ButtonOutcome, error) {
	return s.botPress(ctx, taskID, func(q *store.Queries, row store.Task, location *time.Location, now time.Time) (telegram.ButtonOutcome, error) {
		today := tz.LocalToday(location, now)

		if row.PlanDate.Valid && row.PlanDate.String == today {
			return telegram.ButtonOutcome{Kind: telegram.OutcomePlanned}, nil
		}

		err := q.SetTaskPlanDate(ctx, store.SetTaskPlanDateParams{
			PlanDate:  sql.NullString{String: today, Valid: true},
			UpdatedAt: now.UnixMilli(),
			ID:        row.ID,
		})
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		return telegram.ButtonOutcome{Kind: telegram.OutcomePlanned}, nil
	})
}

// NextColumnFromBot moves one Task to the end of the Column right of its own
// from «В следующую колонку» (P-16.4 (T)) through moveTaskRow, the body of
// moveTask, so the effects of P-6 apply: a Final target of either kind makes
// the Task Completed. A Final target of the kind completion answers
// OutcomeDone; a Final target of the kind cancellation and any other target
// answer OutcomeMoved with its name (P-16.4, phase E). A Task in the last
// Column answers OutcomeLastColumn without a write.
// A Task that becomes Completed gets its one Recurrence copy (P-27); its files
// go again when the transaction rolls back.
func (s *Server) NextColumnFromBot(ctx context.Context, taskID int64) (telegram.ButtonOutcome, error) {
	var copies *recurrenceCopies

	outcome, err := s.botPress(ctx, taskID, func(q *store.Queries, row store.Task, location *time.Location, now time.Time) (telegram.ButtonOutcome, error) {
		copies = &recurrenceCopies{files: s.attachments, loc: location}

		columns, err := q.ListColumnsByProject(ctx, row.ProjectID)
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		next, ok := nextColumn(columns, row.ColumnID)
		if !ok {
			return telegram.ButtonOutcome{Kind: telegram.OutcomeLastColumn}, nil
		}

		err = moveTaskRow(ctx, q, copies, row, next, apigen.MoveTaskRequest{
			ColumnId:  next.ID,
			Placement: apigen.PlacementEnd,
		}, now.UnixMilli())
		if err != nil {
			return telegram.ButtonOutcome{}, err
		}

		if next.IsFinal != 0 && next.FinalKind == string(apigen.FinalKindCompletion) {
			return telegram.ButtonOutcome{Kind: telegram.OutcomeDone}, nil
		}

		return telegram.ButtonOutcome{Kind: telegram.OutcomeMoved, ColumnName: next.Name}, nil
	})
	if err != nil {
		copies.discard()
	}

	return outcome, err
}

// CaptureFromBot creates one Task from a quick capture message of the Linked
// chat (P-26.1, data-model.md 00012) in one transaction (A-6) with one clock
// read. A message id not above `telegram_link.last_capture_message_id` is a
// redelivery: CaptureRepeated, no write. Without a Project the id is stored and
// the answer is CaptureNoProject, so a redelivery gets no second answer. Else
// the Task goes to the end of the capture target the way createTask writes it
// (P-4, P-6: Completed at once in a Final column), with the Description and the
// Tags of ParseCapture, and the id is stored.
func (s *Server) CaptureFromBot(ctx context.Context, messageID int64, text string) (telegram.CaptureOutcome, error) {
	now := s.clock.Now().UnixMilli()

	var outcome telegram.CaptureOutcome

	err := s.inTx(ctx, func(q *store.Queries) error {
		link, err := q.GetTelegramLink(ctx)
		if err != nil {
			return err
		}

		if link.LastCaptureMessageID.Valid && messageID <= link.LastCaptureMessageID.Int64 {
			outcome = telegram.CaptureOutcome{Kind: telegram.CaptureRepeated}

			return nil
		}

		projectID, columnID, err := resolveCaptureTarget(ctx, q)
		if err != nil {
			return err
		}

		if projectID == nil {
			outcome = telegram.CaptureOutcome{Kind: telegram.CaptureNoProject}

			return storeCaptureMessageID(ctx, q, messageID, now)
		}

		if columnID == nil {
			// A Project keeps 1–20 Columns (P-3): the id stays unstored, so the
			// message is retried once the data is whole again.
			return fmt.Errorf("capture target: project %d has no column", *projectID)
		}

		outcome, err = insertCapturedTask(ctx, q, *projectID, *columnID, text, now)
		if err != nil {
			return err
		}

		return storeCaptureMessageID(ctx, q, messageID, now)
	})
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	return outcome, nil
}

// insertCapturedTask writes the Task of one capture at the end of the Column
// (P-6), with its Tags, and answers CaptureCreated with the names of the reply.
// A message without a non-space character gives no Title and writes nothing:
// the Bot never hands one over, so it answers CaptureRepeated (no reply).
func insertCapturedTask(ctx context.Context, q *store.Queries, projectID, columnID int64, text string, now int64) (telegram.CaptureOutcome, error) {
	tags, err := q.ListTags(ctx)
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	tagKeys := make(map[string]int64, len(tags))
	for _, tag := range tags {
		tagKeys[tag.NameKey] = tag.ID
	}

	capture := telegram.ParseCapture(text, tagKeys)
	if capture.Title == "" {
		return telegram.CaptureOutcome{Kind: telegram.CaptureRepeated}, nil
	}

	project, err := q.GetProject(ctx, projectID)
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	column, err := q.GetColumn(ctx, columnID)
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	// The end of the Column counts its Archived Tasks too (P-13).
	position, err := q.CountColumnTasks(ctx, column.ID)
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	completedAt := sql.NullInt64{}
	if column.IsFinal != 0 {
		completedAt = sql.NullInt64{Int64: now, Valid: true}
	}

	total, done := markdown.CountChecklist(capture.Description)

	id, err := q.InsertCapturedTask(ctx, store.InsertCapturedTaskParams{
		ProjectID:      project.ID,
		ColumnID:       column.ID,
		Position:       position,
		Title:          capture.Title,
		Description:    capture.Description,
		SearchText:     markdown.SearchText(capture.Title, capture.Description),
		ChecklistTotal: int64(total),
		ChecklistDone:  int64(done),
		CompletedAt:    completedAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		return telegram.CaptureOutcome{}, err
	}

	for _, tagID := range capture.TagIDs {
		if err := q.InsertTaskTag(ctx, store.InsertTaskTagParams{TaskID: id, TagID: tagID}); err != nil {
			return telegram.CaptureOutcome{}, err
		}
	}

	return telegram.CaptureOutcome{
		Kind:        telegram.CaptureCreated,
		TaskID:      id,
		Title:       capture.Title,
		ProjectName: project.Name,
		ColumnName:  column.Name,
	}, nil
}

// storeCaptureMessageID records the last handled capture message (data-model.md
// 00012), the guard against a redelivered update.
func storeCaptureMessageID(ctx context.Context, q *store.Queries, messageID, now int64) error {
	return q.SetLastCaptureMessageID(ctx, store.SetLastCaptureMessageIDParams{
		LastCaptureMessageID: sql.NullInt64{Int64: messageID, Valid: true},
		UpdatedAt:            now,
	})
}

// nextColumn is the Column right of the one with columnID: the first of the
// Project's Columns (Position order) with a higher Position.
func nextColumn(columns []store.Column, columnID int64) (store.Column, bool) {
	index := slices.IndexFunc(columns, func(column store.Column) bool { return column.ID == columnID })
	if index < 0 {
		return store.Column{}, false
	}

	for _, column := range columns[index+1:] {
		if column.Position > columns[index].Position {
			return column, true
		}
	}

	return store.Column{}, false
}

// taskFieldsOf copies every column of UpdateTaskFields from the row, the
// Importance and the Plan date too, so a Bot write changes only what it sets.
func taskFieldsOf(row store.Task, now int64) store.UpdateTaskFieldsParams {
	return store.UpdateTaskFieldsParams{
		Title:           row.Title,
		Description:     row.Description,
		SearchText:      row.SearchText,
		DeadlineDate:    row.DeadlineDate,
		DeadlineTime:    row.DeadlineTime,
		DeadlineAt:      row.DeadlineAt,
		DeadlineSetAt:   row.DeadlineSetAt,
		EstimateMinutes: row.EstimateMinutes,
		Muted:           row.Muted,
		ChecklistTotal:  row.ChecklistTotal,
		ChecklistDone:   row.ChecklistDone,
		Importance:      row.Importance,
		PlanDate:        row.PlanDate,
		UpdatedAt:       now,
		ID:              row.ID,
	}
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

// AcceptPlanFromBot accepts the Plan draft of date from «Принять план» (P-16.4
// (C2), P-25) through planstore.AcceptDraft, the body of acceptPlanDraft, in one
// transaction: every placed Task gets the Plan date with one `version + 1` and
// the draft is discarded, OutcomePlanAccepted. A draft with no placed Task left,
// or of a date that has passed, writes nothing and answers OutcomePlanGone
// (F-8 (a)).
func (s *Server) AcceptPlanFromBot(ctx context.Context, date string) (telegram.ButtonOutcome, error) {
	err := s.inDraftTx(ctx, func(q *store.Queries, in planstore.Inputs) error {
		return planstore.AcceptDraft(ctx, q, in, date, in.Now)
	})

	switch {
	case errors.Is(err, planstore.ErrNoDraft):
		return telegram.ButtonOutcome{Kind: telegram.OutcomePlanGone}, nil
	case err != nil:
		return telegram.ButtonOutcome{}, err
	default:
		return telegram.ButtonOutcome{Kind: telegram.OutcomePlanAccepted}, nil
	}
}
