// Package autoarchive runs the midnight auto-archive of P-13 (phase A): at the
// first tick of each local date it archives every Completed Task that has not
// changed for the Owner-set number of days (A-6). The local date of the last
// check in `settings.last_auto_archive_date` makes the check run once per date,
// also after downtime, because the cutoff depends only on today.
package autoarchive

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// tickInterval is the A-6 tick of the auto-archive loop.
const tickInterval = 30 * time.Second

// Service is the auto-archive loop of one Instance.
type Service struct {
	database *sql.DB
	q        *store.Queries
	clock    clock.Clock
	log      *slog.Logger
}

// New builds the auto-archive service over the Instance database.
func New(db *sql.DB, clk clock.Clock, logger *slog.Logger) *Service {
	return &Service{
		database: db,
		q:        store.New(db),
		clock:    clk,
		log:      logger,
	}
}

// Tick runs the check of the current local date when it has not run yet and
// answers the number of Tasks it archived. An error is logged here; Loop ignores
// it, and the next tick tries again.
func (s *Service) Tick(ctx context.Context) (int64, error) {
	archived, err := s.tick(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "auto-archive failed", "err", err)
	}

	return archived, err
}

// Loop runs Tick once and then on every tick of tickInterval until ctx is done.
// The A-6 scheduler of internal/app runs it on the serve context.
func (s *Service) Loop(ctx context.Context) {
	_, _ = s.Tick(ctx)

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.Tick(ctx)
		}
	}
}

// tick is one pass of the rules of P-13 (phase A) in their order: once per
// local date; the first check after the upgrade and «Никогда» only record the
// date; otherwise one transaction archives the Tasks and records the date.
func (s *Service) tick(ctx context.Context) (int64, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return 0, fmt.Errorf("auto-archive: read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(row.TimeZone.String)
	if err != nil {
		return 0, fmt.Errorf("auto-archive: owner time zone: %w", err)
	}

	now := s.clock.Now()
	today := tz.LocalToday(location, now)

	if row.LastAutoArchiveDate.Valid && row.LastAutoArchiveDate.String == today {
		return 0, nil
	}

	// No date yet (the first tick after the upgrade or on a fresh Instance) and
	// «Никогда» archive nothing: the first archive runs at the next local
	// midnight (P-13).
	if !row.LastAutoArchiveDate.Valid || row.AutoArchiveDays == 0 {
		if err := s.q.SetLastAutoArchiveDate(ctx, lastDate(today, now)); err != nil {
			return 0, fmt.Errorf("auto-archive: record the date: %w", err)
		}

		return 0, nil
	}

	cutoff, err := planning.AutoArchiveCutoff(today, int(row.AutoArchiveDays), location)
	if err != nil {
		return 0, fmt.Errorf("auto-archive: %w", err)
	}

	archived, err := s.archive(ctx, cutoff, today, now)
	if err != nil {
		return 0, err
	}

	if archived > 0 {
		s.log.InfoContext(ctx, "auto-archive", "archived", archived, "date", today)
	}

	return archived, nil
}

// archive archives every Completed, not Archived Task changed before cutoff and
// records today in one transaction (A-6): either both writes land or neither.
func (s *Service) archive(ctx context.Context, cutoff int64, today string, now time.Time) (int64, error) {
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("auto-archive: begin: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	queries := s.q.WithTx(tx)
	moment := now.UnixMilli()

	archived, err := queries.AutoArchiveTasks(ctx, store.AutoArchiveTasksParams{
		ArchivedAt: sql.NullInt64{Int64: moment, Valid: true},
		UpdatedAt:  moment,
		Cutoff:     cutoff,
	})
	if err != nil {
		return 0, fmt.Errorf("auto-archive: archive tasks: %w", err)
	}

	if err := queries.SetLastAutoArchiveDate(ctx, lastDate(today, now)); err != nil {
		return 0, fmt.Errorf("auto-archive: record the date: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("auto-archive: commit: %w", err)
	}

	return archived, nil
}

// lastDate is the write of the marker: the local date of the check, at now.
func lastDate(today string, now time.Time) store.SetLastAutoArchiveDateParams {
	return store.SetLastAutoArchiveDateParams{
		LastAutoArchiveDate: sql.NullString{String: today, Valid: true},
		UpdatedAt:           now.UnixMilli(),
	}
}
