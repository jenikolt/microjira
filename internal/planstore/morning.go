// morning.go builds the morning Plan draft of P-25 (phase C2): once per local
// date, at «Время дайджеста», today's draft when today's Day plan is empty. The
// Reminders Tick runs it as rule 0 (A-10). It writes draft rows and the marker
// only; it never sets a Plan date (ADR 0006).

package planstore

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// EnsureMorningDraft runs the morning draft check of P-25 at now in loc. From
// «Время дайджеста» on, once per local date, one transaction records today in
// `last_morning_draft_date`, deletes the drafts of past dates and, when today's
// Day plan is empty (Completed Tasks count), builds today's draft. That build is
// stored only when it places a Task: a morning build that places none inserts
// no row and leaves today's rows as they are. built reports a stored draft.
func EnsureMorningDraft(ctx context.Context, db *sql.DB, loc *time.Location, now time.Time) (built bool, err error) {
	q := store.New(db)

	settings, err := q.GetSettings(ctx)
	if err != nil {
		return false, fmt.Errorf("planstore: morning draft: settings: %w", err)
	}

	today := tz.LocalToday(loc, now)

	if !morningDue(settings, today, now.In(loc).Format("15:04")) {
		return false, nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("planstore: morning draft: begin: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	qtx := q.WithTx(tx)

	// The read before the transaction takes no write lock; this one decides.
	settings, err = qtx.GetSettings(ctx)
	if err != nil {
		return false, fmt.Errorf("planstore: morning draft: settings: %w", err)
	}

	if !morningDue(settings, today, now.In(loc).Format("15:04")) {
		return false, nil
	}

	built, err = morningDraft(ctx, qtx, loc, now, today)
	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("planstore: morning draft: commit: %w", err)
	}

	return built, nil
}

// morningDue reports whether the morning check runs: the local time hhmm is at
// or after «Время дайджеста» and today has not been checked yet.
func morningDue(settings store.Setting, today, hhmm string) bool {
	if hhmm < settings.DigestTime {
		return false
	}

	return !settings.LastMorningDraftDate.Valid || settings.LastMorningDraftDate.String != today
}

// morningDraft is the body of the morning transaction: the marker, the past
// drafts, and today's draft when the Day plan is empty and a Task is placed.
func morningDraft(ctx context.Context, q *store.Queries, loc *time.Location, now time.Time, today string) (bool, error) {
	err := q.SetLastMorningDraftDate(ctx, store.SetLastMorningDraftDateParams{
		LastMorningDraftDate: sql.NullString{String: today, Valid: true},
		UpdatedAt:            now.UnixMilli(),
	})
	if err != nil {
		return false, fmt.Errorf("planstore: morning draft: record the date: %w", err)
	}

	if err := q.DeleteDraftsBefore(ctx, today); err != nil {
		return false, fmt.Errorf("planstore: morning draft: delete past drafts: %w", err)
	}

	planned, err := q.ListDayPlanTasks(ctx, sql.NullString{String: today, Valid: true})
	if err != nil {
		return false, fmt.Errorf("planstore: morning draft: day plan tasks: %w", err)
	}

	if len(planned) > 0 {
		return false, nil
	}

	in, err := Load(ctx, q, loc, now)
	if err != nil {
		return false, err
	}

	items, err := draftItems(ctx, q, in, today, in.Now)
	if err != nil {
		return false, err
	}

	if !slices.ContainsFunc(items, func(item planning.DraftItem) bool { return item.Placed }) {
		return false, nil
	}

	if err := storeDraft(ctx, q, today, items, in.Now); err != nil {
		return false, err
	}

	return true, nil
}
