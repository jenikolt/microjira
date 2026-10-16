package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/pressly/goose/v3"

	"microjira/internal/clock"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// embeddedMigrations returns the migration SQL of this binary. The Sub call
// cannot fail for the constant path above.
func embeddedMigrations() fs.FS {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		panic(err)
	}

	return sub
}

// migrate applies every pending migration and takes the A-6 pre-migration copy
// first. It never closes the goose Provider: that would close db.
func migrate(ctx context.Context, db *sql.DB, dataDir string, clk clock.Clock, logger *slog.Logger, migrations fs.FS) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}

	current, target, err := provider.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("database version: %w", err)
	}

	if current > target {
		return fmt.Errorf("%w: database version %d, newest migration %d", ErrDatabaseNewer, current, target)
	}

	pending, err := provider.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("pending migrations: %w", err)
	}

	if !pending {
		return nil
	}

	backupsDir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(backupsDir, 0o700); err != nil {
		return fmt.Errorf("backups directory: %w", err)
	}

	// UTC, because the Owner time zone may not exist before migrations run.
	name := fmt.Sprintf("pre-migrate-%d-%d-%s.db", current, target, clk.Now().UTC().Format("20060102-1504"))
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(backupsDir, name)); err != nil {
		return fmt.Errorf("pre-migrate copy %s: %w", name, err)
	}

	if err := rotatePreMigrate(backupsDir); err != nil {
		logger.Warn("pre-migrate rotation failed", "err", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	logger.Info("database migrated", "from", current, "to", target, "copy", name)

	return nil
}

// preMigrateName matches the pre-migration copy names of A-6 and the
// `### backups` section of docs/spec/data-model.md. Each numeric group holds at
// most 9 ASCII digits, so `999999999` is the largest value strconv.Atoi sees and
// it fits an int everywhere; a hand-made name with a longer number is no
// rotation candidate, so rotatePreMigrate leaves that file alone instead of
// sorting MaxInt into the keep-3 order it deletes from.
var preMigrateName = regexp.MustCompile(`^pre-migrate-(\d{1,9})-(\d{1,9})-(\d{8}-\d{4})\.db$`)

// preMigrateCopy is one parsed pre-migration copy name.
type preMigrateCopy struct {
	name string
	from int
	to   int
	ts   string
}

// rotatePreMigrate keeps the newest 3 pre-migration copies and removes the
// rest. Every other file in backupsDir is left alone.
func rotatePreMigrate(backupsDir string) error {
	entries, err := os.ReadDir(backupsDir)
	if err != nil {
		return err
	}

	var copies []preMigrateCopy

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		match := preMigrateName.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}

		// preMigrateName bounds each group to 9 ASCII digits, so both
		// conversions of match[1] and match[2] are provably in range.
		from, _ := strconv.Atoi(match[1])
		to, _ := strconv.Atoi(match[2])

		copies = append(copies, preMigrateCopy{name: entry.Name(), from: from, to: to, ts: match[3]})
	}

	sort.Slice(copies, func(i, j int) bool {
		if copies[i].ts != copies[j].ts {
			return copies[i].ts > copies[j].ts
		}
		if copies[i].to != copies[j].to {
			return copies[i].to > copies[j].to
		}

		return copies[i].from > copies[j].from
	})

	for _, old := range copies[min(3, len(copies)):] {
		if err := os.Remove(filepath.Join(backupsDir, old.name)); err != nil {
			return err
		}
	}

	return nil
}
