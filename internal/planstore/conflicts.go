// conflicts.go holds the Conflicts of P-29 (phase D): a Cycle write records the
// Tasks that suited their Plan date before it and no longer do; the ending rule
// deletes the rows that no longer hold; the list orders them and suggests a
// date. No function here logs a Tag, a Cycle date or a Title (ADR 0007).

package planstore

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"microjira/internal/db/store"
	"microjira/internal/planning"
)

// Candidate is a Task a Cycle write may put in conflict: not Completed, not
// Archived, with a Plan date today or later.
type Candidate struct {
	ID       int64
	PlanDate string
	TagIDs   []int64 // name order
}

// Candidates reads the Tasks a Cycle write may put in conflict at today.
func Candidates(ctx context.Context, q *store.Queries, today string) ([]Candidate, error) {
	day := sql.NullString{String: today, Valid: true}

	rows, err := q.ListConflictCandidates(ctx, day)
	if err != nil {
		return nil, fmt.Errorf("planstore: conflict candidates: %w", err)
	}

	tagRows, err := q.ListConflictCandidateTags(ctx, day)
	if err != nil {
		return nil, fmt.Errorf("planstore: conflict candidate tags: %w", err)
	}

	tags := groupTags(tagRows)
	candidates := make([]Candidate, 0, len(rows))

	for _, row := range rows {
		candidates = append(candidates, Candidate{ID: row.ID, PlanDate: row.PlanDate.String, TagIDs: tagList(tags[row.ID])})
	}

	return candidates, nil
}

// DetectConflicts records a Conflict for every candidate that suited its Plan
// date under before and does not under after (P-29). A candidate that did not
// suit before never becomes one. The caller runs it only while the Cycle is on
// after the write.
func DetectConflicts(ctx context.Context, q *store.Queries, before, after Inputs, candidates []Candidate, now int64) error {
	for _, c := range candidates {
		if !before.suits(c.TagIDs, c.PlanDate) || after.suits(c.TagIDs, c.PlanDate) {
			continue
		}

		if err := q.UpsertPlanConflict(ctx, store.UpsertPlanConflictParams{TaskID: c.ID, PlanDate: c.PlanDate, CreatedAt: now}); err != nil {
			return fmt.Errorf("planstore: record conflict: %w", err)
		}
	}

	return nil
}

// EndConflicts deletes every Conflict that has ended under in (P-29): its Task
// is Completed or Archived, its Task's Plan date is none or another date, its
// Plan date is before today, or its Task suits the date again.
func EndConflicts(ctx context.Context, q *store.Queries, in Inputs) error {
	rows, err := q.ListPlanConflictStates(ctx)
	if err != nil {
		return fmt.Errorf("planstore: conflict states: %w", err)
	}

	if len(rows) == 0 {
		return nil
	}

	tagRows, err := q.ListPlanConflictTaskTags(ctx)
	if err != nil {
		return fmt.Errorf("planstore: conflict task tags: %w", err)
	}

	tags := groupTags(tagRows)

	for _, row := range rows {
		ended := row.CompletedAt.Valid || row.ArchivedAt.Valid ||
			!row.PlanDate.Valid || row.PlanDate.String != row.ConflictDate ||
			row.ConflictDate < in.Today ||
			in.suits(tagList(tags[row.TaskID]), row.ConflictDate)
		if !ended {
			continue
		}

		if err := q.DeletePlanConflict(ctx, row.TaskID); err != nil {
			return fmt.Errorf("planstore: end conflict: %w", err)
		}
	}

	return nil
}

// CountActiveConflicts deletes the ended Conflicts at now in loc and counts the
// rest, in one transaction on db (the Digest line of P-16.2, phase D).
func CountActiveConflicts(ctx context.Context, db *sql.DB, loc *time.Location, now time.Time) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("planstore: conflicts: begin: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	q := store.New(tx)

	in, err := Load(ctx, q, loc, now)
	if err != nil {
		return 0, err
	}

	if err := EndConflicts(ctx, q, in); err != nil {
		return 0, err
	}

	count, err := q.CountPlanConflicts(ctx)
	if err != nil {
		return 0, fmt.Errorf("planstore: count conflicts: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("planstore: conflicts: commit: %w", err)
	}

	return count, nil
}

// Conflict is one Conflict of the list (P-29).
type Conflict struct {
	TaskID         int64
	Title          string
	ProjectID      int64
	ProjectName    string
	ProjectColor   string
	ColumnID       int64
	ColumnName     string
	PlanDate       string
	TagIDs         []int64 // name order
	SuggestedDate  *string // the first suitable date from today to the last predicted date; nil = none
	CancelColumnID *int64  // the leftmost Final column of the kind cancellation; nil = none
	Version        int64
}

// Conflicts reads the Conflict rows, by Plan date, then in Day plan order.
// The caller ends the ended ones first (EndConflicts).
func Conflicts(ctx context.Context, q *store.Queries, in Inputs) ([]Conflict, error) {
	rows, err := q.ListPlanConflicts(ctx)
	if err != nil {
		return nil, fmt.Errorf("planstore: conflicts: %w", err)
	}

	tagRows, err := q.ListPlanConflictTaskTags(ctx)
	if err != nil {
		return nil, fmt.Errorf("planstore: conflict task tags: %w", err)
	}

	tags := groupTags(tagRows)
	cancel := make(map[int64]*int64)
	conflicts := make([]Conflict, 0, len(rows))
	order := make([]planning.PlanRow, 0, len(rows))

	for _, row := range rows {
		tagIDs := tagList(tags[row.ID])

		column, known := cancel[row.ProjectID]
		if !known {
			if column, err = cancelColumn(ctx, q, row.ProjectID); err != nil {
				return nil, err
			}

			cancel[row.ProjectID] = column
		}

		conflicts = append(conflicts, Conflict{
			TaskID:         row.ID,
			Title:          row.Title,
			ProjectID:      row.ProjectID,
			ProjectName:    row.ProjectName,
			ProjectColor:   row.ProjectColor,
			ColumnID:       row.ColumnID,
			ColumnName:     row.ColumnName,
			PlanDate:       row.PlanDate.String,
			TagIDs:         tagIDs,
			SuggestedDate:  in.suggestedDate(tagIDs),
			CancelColumnID: column,
			Version:        row.Version,
		})
		order = append(order, planning.PlanRow{
			ID:         row.ID,
			Title:      row.Title,
			Importance: planning.EffectiveImportance(planning.Importance(row.Importance.String), tagIDs, in.Tags),
			DeadlineAt: int64Ptr(row.DeadlineAt),
		})
	}

	planning.SortDayPlan(order)

	rank := make(map[int64]int, len(order))
	for index, row := range order {
		rank[row.ID] = index
	}

	slices.SortFunc(conflicts, func(a, b Conflict) int {
		return cmp.Or(cmp.Compare(a.PlanDate, b.PlanDate), cmp.Compare(rank[a.TaskID], rank[b.TaskID]))
	})

	return conflicts, nil
}

// suits reports whether date suits a Task with tagIDs under in (P-23).
func (in Inputs) suits(tagIDs []int64, date string) bool {
	return planning.Suit(tagIDs, in.Calendar.TagsOn(date), in.Binding, in.Tags).OK()
}

// suggestedDate answers the first date from today to the last predicted date,
// both included, that suits a Task with tagIDs; nil when none or without a
// predicted date (P-29).
func (in Inputs) suggestedDate(tagIDs []int64) *string {
	if in.LastPredictedDate == "" {
		return nil
	}

	for date := in.Today; date != "" && date <= in.LastPredictedDate; date = planning.AddDays(date, 1) {
		if in.suits(tagIDs, date) {
			return &date
		}
	}

	return nil
}

// cancelColumn answers the id of the leftmost Final column of the kind
// cancellation of a Project, nil without one.
func cancelColumn(ctx context.Context, q *store.Queries, projectID int64) (*int64, error) {
	column, err := q.GetLeftmostCancellationColumn(ctx, projectID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("planstore: cancellation column: %w", err)
	}

	return &column.ID, nil
}
