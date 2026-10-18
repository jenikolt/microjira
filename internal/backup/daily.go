// daily.go makes the automatic daily copy of P-21: one database copy per local
// day at 03:00 Owner time, or at the first tick after the Instance is up again
// that day (the same-day catch-up of A-10), with the 7 newest kept.
package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	"microjira/internal/tz"
)

// The daily copy of P-21 and its scheduler (A-1, A-6).
const (
	// dailyHour is the Owner-time hour of the copy.
	dailyHour = 3
	// keepDaily is the number of automatic copies kept in backups/.
	keepDaily = 7
	// retryDelay is how long a failed copy waits before it tries again.
	retryDelay = time.Hour
	// tickInterval is the A-1 tick of the backup loop.
	tickInterval = 30 * time.Second
	// backupsDir is the data-directory directory of A-5 that holds the copies.
	backupsDir = "backups"
)

// dailyName matches the automatic copies of P-21; a pre-migration copy of 002
// and every other name never match.
var dailyName = regexp.MustCompile(`^microjira-\d{8}-\d{4}\.db$`)

// Tick makes the daily copy when it is due and answers whether it ran. A
// failure is logged here, delays the next attempt by retryDelay and leaves
// `settings.last_backup_at` unchanged; every error is already logged, so Loop
// ignores it.
func (s *Service) Tick(ctx context.Context) (bool, error) {
	ran, err := s.tick(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "daily backup failed", "err", err)
	}

	return ran, err
}

// Loop runs Tick once and then on every tick of the A-1 interval until ctx is
// done. The A-6 scheduler of internal/app runs it on the serve context.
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

// tick is one scheduler pass: read the settings, decide whether the copy is
// due, and make it.
func (s *Service) tick(ctx context.Context) (bool, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return false, fmt.Errorf("daily backup: read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(row.TimeZone.String)
	if err != nil {
		return false, fmt.Errorf("daily backup: owner time zone: %w", err)
	}

	now := s.clock.Now()
	local := now.In(location)

	if !s.due(row.LastBackupAt, local, now) {
		return false, nil
	}

	if err := s.copy(ctx, local, now); err != nil {
		s.waitRetry(now)

		return true, err
	}

	return true, nil
}

// due applies the P-21 rule: at or after 03:00 Owner time, on a local day
// without an automatic copy, and not inside the retry delay of a failure. A
// NULL `last_backup_at` is an Instance that never made one.
func (s *Service) due(lastBackupAt sql.NullInt64, local, now time.Time) bool {
	if local.Hour() < dailyHour {
		return false
	}

	if lastBackupAt.Valid {
		stored := time.UnixMilli(lastBackupAt.Int64).In(local.Location())
		if stored.Format(tz.LocalDateLayout) == local.Format(tz.LocalDateLayout) {
			return false
		}
	}

	return s.retryAllowed(now)
}

// copy writes the daily copy of one local moment: a fresh `VACUUM INTO` in
// tmp/, renamed into backups/, then recorded in the settings row and rotated.
func (s *Service) copy(ctx context.Context, local, now time.Time) error {
	if err := s.root.MkdirAll(tmpDir, 0o700); err != nil {
		return fmt.Errorf("daily backup: %w", err)
	}

	if err := s.root.MkdirAll(backupsDir, 0o700); err != nil {
		return fmt.Errorf("daily backup: %w", err)
	}

	name, err := tempName("daily-", now)
	if err != nil {
		return err
	}

	temporary := tmpDir + "/" + name
	target := backupsDir + "/microjira-" + local.Format("20060102-1504") + ".db"

	if _, err := s.database.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(s.dataDir, tmpDir, name)); err != nil {
		s.discard(temporary)

		return fmt.Errorf("daily backup: %w", err)
	}

	// tmp/ and backups/ are one filesystem, so the rename is atomic (P-21).
	if err := s.root.Rename(temporary, target); err != nil {
		s.discard(temporary)

		return fmt.Errorf("daily backup: %w", err)
	}

	if err := s.q.SetLastBackupAt(ctx, sql.NullInt64{Int64: now.UnixMilli(), Valid: true}); err != nil {
		return fmt.Errorf("daily backup: record the copy: %w", err)
	}

	if err := s.rotate(); err != nil {
		return fmt.Errorf("daily backup: rotate: %w", err)
	}

	return nil
}

// rotate keeps the keepDaily newest automatic copies and removes the rest. The
// pre-migration copies of 002 and every other name stay untouched.
func (s *Service) rotate() error {
	entries, err := fs.ReadDir(s.root.FS(), backupsDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}

	var names []string

	for _, entry := range entries {
		if entry.IsDir() || !dailyName.MatchString(entry.Name()) {
			continue
		}

		names = append(names, entry.Name())
	}

	// The YYYYMMDD-HHMM names sort the way the copies were made.
	sort.Sort(sort.Reverse(sort.StringSlice(names)))

	for _, name := range names[min(keepDaily, len(names)):] {
		if err := s.root.Remove(backupsDir + "/" + name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", name, err)
		}
	}

	return nil
}

// retryAllowed reports whether a copy that failed before may run again.
func (s *Service) retryAllowed(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return !now.Before(s.retryAt)
}

// waitRetry delays the next attempt by retryDelay after a failure.
func (s *Service) waitRetry(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.retryAt = now.Add(retryDelay)
}

// discard removes a failed temporary copy and its sidecar files.
func (s *Service) discard(name string) {
	removeTemp(s.root, s.log, name)
	removeSidecars(s.root, s.log, name)
}
