// draft.go keeps the Plan draft of P-25 (phase C2) in the store: it builds a
// date's draft with the pure rules of internal/planning, reads it back with the
// values computed at read time, and accepts or removes its Tasks. Every
// function runs inside the caller's transaction (q). Only an accept writes a
// Plan date (ADR 0006).

package planstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"microjira/internal/db/store"
	"microjira/internal/planning"
)

// ErrNoDraft is the answer when the date has no draft, or the draft holds no
// such Task, as the read filter sees it: the 404 of the draft operations.
var ErrNoDraft = errors.New("planstore: no draft")

// DraftTask is one Task of a Plan draft as a read answers it. Placement and
// order are the ones of the build; the other derived values are computed at
// read time.
type DraftTask struct {
	ID                  int64
	Title               string
	ProjectID           int64
	ProjectName         string
	ProjectColor        string
	ColumnID            int64
	ColumnName          string
	Placed              bool // false: larger than the whole Day capacity, never accepted
	DeadlineDate        *string
	DeadlineTime        *string
	DeadlineAt          *int64
	Overdue             bool
	EstimateMinutes     *int
	SpentMinutes        int
	WorkMinutes         int  // remaining work (30 without an Estimate)
	SlackDays           *int // nil without a Deadline
	EffectiveImportance planning.Importance
	TagIDs              []int64 // name order
	Reason              planning.Reason
	Version             int64
}

// PlanDraft is the Plan draft of one date.
type PlanDraft struct {
	Date  string
	Items []DraftTask // draft order, never nil
}

// BuildDraft builds the Plan draft of date (P-25) and replaces any earlier
// draft of it: the Tasks already in the date's Day plan use their part of the
// Day capacity first, then the candidates in draft order. A result without
// items stores nothing and leaves no draft; a result with only items that are
// not placed is stored (F-12 (a)). now is the build moment in Unix ms.
func BuildDraft(ctx context.Context, q *store.Queries, in Inputs, date string, now int64) error {
	items, err := draftItems(ctx, q, in, date, now)
	if err != nil {
		return err
	}

	return storeDraft(ctx, q, date, items, now)
}

// draftItems reads the date's Day plan work and the candidates and runs the
// pure draft build.
func draftItems(ctx context.Context, q *store.Queries, in Inputs, date string, now int64) ([]planning.DraftItem, error) {
	planned, err := q.ListDayPlanTasks(ctx, sql.NullString{String: date, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("planstore: day plan tasks: %w", err)
	}

	plannedWork := 0

	for _, row := range planned {
		if !row.CompletedAt.Valid {
			plannedWork += planning.WorkMinutes(intPtr(row.EstimateMinutes), int(row.SpentMinutes))
		}
	}

	today := sql.NullString{String: in.Today, Valid: true}

	rows, err := q.ListDraftCandidates(ctx, today)
	if err != nil {
		return nil, fmt.Errorf("planstore: draft candidates: %w", err)
	}

	tagRows, err := q.ListDraftCandidateTags(ctx, today)
	if err != nil {
		return nil, fmt.Errorf("planstore: draft candidate tags: %w", err)
	}

	tags := groupTags(tagRows)
	candidates := make([]planning.Candidate, 0, len(rows))

	for _, row := range rows {
		candidates = append(candidates, in.candidate(candidateRow{
			id:           row.ID,
			planDate:     row.PlanDate,
			deadlineDate: row.DeadlineDate,
			deadlineAt:   row.DeadlineAt,
			estimate:     row.EstimateMinutes,
			spent:        row.SpentMinutes,
			importance:   row.Importance,
			createdAt:    row.CreatedAt,
		}, tagList(tags[row.ID]), now))
	}

	return planning.BuildDraft(date, in.Today, plannedWork, candidates, in.Calendar, in.Tags, in.Binding), nil
}

// storeDraft replaces the rows of date with items; no items store nothing.
func storeDraft(ctx context.Context, q *store.Queries, date string, items []planning.DraftItem, now int64) error {
	if err := q.DeleteDraft(ctx, date); err != nil {
		return fmt.Errorf("planstore: delete draft: %w", err)
	}

	for position, item := range items {
		placed := int64(0)
		if item.Placed {
			placed = 1
		}

		err := q.InsertDraftItem(ctx, store.InsertDraftItemParams{
			DraftDate: date,
			TaskID:    item.ID,
			Position:  int64(position),
			Placed:    placed,
			CreatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("planstore: insert draft item: %w", err)
		}
	}

	return nil
}

// Draft reads the Plan draft of date (P-25): nil when date is before today
// or no row passes the read filter; else the passing Tasks in draft order with
// their Slack, Overdue state, work, effective Importance, Tags in name order
// and reason chip, all computed now.
func Draft(ctx context.Context, q *store.Queries, in Inputs, date string) (*PlanDraft, error) {
	rows, err := draftRows(ctx, q, in, date)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	tagRows, err := q.ListDraftItemTags(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("planstore: draft item tags: %w", err)
	}

	tags := groupTags(tagRows)
	dateTags := in.Calendar.TagsOn(date)
	draft := &PlanDraft{Date: date, Items: make([]DraftTask, 0, len(rows))}

	for _, row := range rows {
		tagIDs := tagList(tags[row.TaskID])
		candidate := in.candidate(candidateRow{
			id:           row.TaskID,
			planDate:     row.PlanDate,
			deadlineDate: row.DeadlineDate,
			deadlineAt:   row.DeadlineAt,
			estimate:     row.EstimateMinutes,
			spent:        row.SpentMinutes,
			importance:   row.Importance,
			createdAt:    row.CreatedAt,
		}, tagIDs, in.Now)

		draft.Items = append(draft.Items, DraftTask{
			ID:                  row.TaskID,
			Title:               row.Title,
			ProjectID:           row.ProjectID,
			ProjectName:         row.ProjectName,
			ProjectColor:        row.ProjectColor,
			ColumnID:            row.ColumnID,
			ColumnName:          row.ColumnName,
			Placed:              row.Placed == 1,
			DeadlineDate:        stringPtr(row.DeadlineDate),
			DeadlineTime:        stringPtr(row.DeadlineTime),
			DeadlineAt:          int64Ptr(row.DeadlineAt),
			Overdue:             candidate.Overdue,
			EstimateMinutes:     intPtr(row.EstimateMinutes),
			SpentMinutes:        int(row.SpentMinutes),
			WorkMinutes:         candidate.Work,
			SlackDays:           candidate.Slack,
			EffectiveImportance: candidate.Effective,
			TagIDs:              tagIDs,
			Reason:              planning.DraftReason(candidate, date, in.Today, dateTags, in.Binding, in.Tags),
			Version:             row.Version,
		})
	}

	return draft, nil
}

// AcceptDraft accepts every placed Task of the draft of date (P-25): each gets
// date as its Plan date (one version step each), then the draft is discarded.
// ErrNoDraft when no placed Task passes the read filter; nothing is written
// then.
func AcceptDraft(ctx context.Context, q *store.Queries, in Inputs, date string, now int64) error {
	rows, err := draftRows(ctx, q, in, date)
	if err != nil {
		return err
	}

	accepted := 0

	for _, row := range rows {
		if row.Placed != 1 {
			continue
		}

		if err := setPlanDate(ctx, q, row.TaskID, date, now); err != nil {
			return err
		}

		accepted++
	}

	if accepted == 0 {
		return ErrNoDraft
	}

	return deleteDraft(ctx, q, date)
}

// AcceptDraftItem accepts one placed Task of the draft of date (P-25): it gets
// date as its Plan date and leaves the draft; the draft is discarded once no
// placed row is left. ErrNoDraft when the Task is not a placed item that
// passes the read filter: a Task that is not placed is never accepted.
func AcceptDraftItem(ctx context.Context, q *store.Queries, in Inputs, date string, taskID, now int64) error {
	row, err := draftRow(ctx, q, in, date, taskID)
	if err != nil {
		return err
	}

	if row.Placed != 1 {
		return ErrNoDraft
	}

	if err := setPlanDate(ctx, q, taskID, date, now); err != nil {
		return err
	}

	if err := deleteDraftItem(ctx, q, date, taskID); err != nil {
		return err
	}

	placed, err := q.CountPlacedDraftItems(ctx, date)
	if err != nil {
		return fmt.Errorf("planstore: count placed draft items: %w", err)
	}

	if placed == 0 {
		return deleteDraft(ctx, q, date)
	}

	return nil
}

// RemoveDraftItem takes one Task out of the draft of date (P-25, «Убрать») and
// leaves the Task as it is. The draft is discarded when this removal takes out
// its last placed row, or its last row of any kind (F-12 (a)). ErrNoDraft when
// the Task is not an item that passes the read filter.
func RemoveDraftItem(ctx context.Context, q *store.Queries, in Inputs, date string, taskID int64) error {
	row, err := draftRow(ctx, q, in, date, taskID)
	if err != nil {
		return err
	}

	if err := deleteDraftItem(ctx, q, date, taskID); err != nil {
		return err
	}

	placed, err := q.CountPlacedDraftItems(ctx, date)
	if err != nil {
		return fmt.Errorf("planstore: count placed draft items: %w", err)
	}

	total, err := q.CountDraftItems(ctx, date)
	if err != nil {
		return fmt.Errorf("planstore: count draft items: %w", err)
	}

	if (row.Placed == 1 && placed == 0) || total == 0 {
		return deleteDraft(ctx, q, date)
	}

	return nil
}

// draftRows reads the rows of the draft of date that pass the read filter, in
// draft order: none when date is before today.
func draftRows(ctx context.Context, q *store.Queries, in Inputs, date string) ([]store.ListDraftItemsRow, error) {
	if date < in.Today {
		return nil, nil
	}

	rows, err := q.ListDraftItems(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("planstore: draft items: %w", err)
	}

	passing := rows[:0]

	for _, row := range rows {
		if in.passes(row) {
			passing = append(passing, row)
		}
	}

	return passing, nil
}

// draftRow finds the row of taskID among the rows of date that pass the read
// filter; ErrNoDraft when there is none.
func draftRow(ctx context.Context, q *store.Queries, in Inputs, date string, taskID int64) (store.ListDraftItemsRow, error) {
	rows, err := draftRows(ctx, q, in, date)
	if err != nil {
		return store.ListDraftItemsRow{}, err
	}

	for _, row := range rows {
		if row.TaskID == taskID {
			return row, nil
		}
	}

	return store.ListDraftItemsRow{}, ErrNoDraft
}

// passes is the read filter of a draft row (P-25 candidate rule): the Task is
// neither Completed nor Archived and has no Plan date of today or later.
func (in Inputs) passes(row store.ListDraftItemsRow) bool {
	return !row.CompletedAt.Valid && !row.ArchivedAt.Valid &&
		(!row.PlanDate.Valid || row.PlanDate.String < in.Today)
}

// candidateRow is what a planning.Candidate needs of one Task row.
type candidateRow struct {
	id           int64
	planDate     sql.NullString
	deadlineDate sql.NullString
	deadlineAt   sql.NullInt64
	estimate     sql.NullInt64
	spent        int64
	importance   sql.NullString
	createdAt    int64
}

// candidate maps a Task row to a planning.Candidate: the Slack from today when
// the Task has a Deadline, Overdue as deadline_at <= now (Unix ms), the work
// and the effective Importance.
func (in Inputs) candidate(row candidateRow, tagIDs []int64, now int64) planning.Candidate {
	estimate := intPtr(row.estimate)
	spent := int(row.spent)
	overdue := row.deadlineAt.Valid && row.deadlineAt.Int64 <= now

	c := planning.Candidate{
		ID:        row.id,
		PlanDate:  row.planDate.String,
		TagIDs:    tagIDs,
		Effective: planning.EffectiveImportance(planning.Importance(row.importance.String), tagIDs, in.Tags),
		Overdue:   overdue,
		Work:      planning.WorkMinutes(estimate, spent),
		CreatedAt: row.createdAt,
	}

	if row.deadlineDate.Valid {
		slack := planning.Slack(in.Today, row.deadlineDate.String, overdue, planning.RemainingMinutes(estimate, spent), in.Calendar)
		c.Slack = &slack
	}

	return c
}

// setPlanDate writes date as the Plan date of one Task with one version step.
func setPlanDate(ctx context.Context, q *store.Queries, taskID int64, date string, now int64) error {
	err := q.SetTaskPlanDate(ctx, store.SetTaskPlanDateParams{
		PlanDate:  sql.NullString{String: date, Valid: true},
		UpdatedAt: now,
		ID:        taskID,
	})
	if err != nil {
		return fmt.Errorf("planstore: set plan date: %w", err)
	}

	return nil
}

// deleteDraft deletes every row of date.
func deleteDraft(ctx context.Context, q *store.Queries, date string) error {
	if err := q.DeleteDraft(ctx, date); err != nil {
		return fmt.Errorf("planstore: delete draft: %w", err)
	}

	return nil
}

// deleteDraftItem deletes the row of one Task of date.
func deleteDraftItem(ctx context.Context, q *store.Queries, date string, taskID int64) error {
	_, err := q.DeleteDraftItem(ctx, store.DeleteDraftItemParams{DraftDate: date, TaskID: taskID})
	if err != nil {
		return fmt.Errorf("planstore: delete draft item: %w", err)
	}

	return nil
}
