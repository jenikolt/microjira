package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"microjira/internal/backup"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
)

// backupUsage is the usage of the backup subcommand (A-5, P-21).
const backupUsage = "usage: microjira backup --out <file.tar>\n"

// runBackup writes the full archive of P-21 to --out. It works while serve
// runs: it takes no `.lock` and runs no migration (002's Open), and the
// `VACUUM INTO` snapshot is a read next to the running server in WAL mode. The
// archive is written to `<out>.partial` and renamed, so a failure never leaves
// a half archive under the final name.
func runBackup(ctx context.Context, args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	out := flags.String("out", "", "the tar file to write")

	if err := flags.Parse(args); err != nil || *out == "" || flags.NArg() > 0 {
		_, _ = io.WriteString(stderr, backupUsage)

		return 2
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fail("backup", err, stderr)
	}

	database := filepath.Join(cfg.DataDir, db.FileName)

	// modernc creates an empty database for a missing path, so the existence
	// check comes first.
	if _, err := os.Stat(database); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			_, _ = fmt.Fprintf(stderr, "backup: no database at %s\n", database)

			return 1
		}

		return fail("backup", err, stderr)
	}

	handle, err := db.Open(database)
	if err != nil {
		return fail("backup", err, stderr)
	}

	defer func() { _ = handle.Close() }()

	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return fail("backup", err, stderr)
	}

	defer func() { _ = root.Close() }()

	// The archive names skipped Attachment files; the command reports through
	// stderr, so its warnings go there too.
	service := backup.New(handle, root, cfg.DataDir, clock.Real{}, slog.New(slog.NewTextHandler(stderr, nil)))

	partial := *out + ".partial"

	file, err := os.Create(partial)
	if err != nil {
		return fail("backup", err, stderr)
	}

	err = writeArchive(ctx, service, file)

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(partial)

		return fail("backup", err, stderr)
	}

	// os.Rename replaces an existing file of the same name.
	if err := os.Rename(partial, *out); err != nil {
		_ = os.Remove(partial)

		return fail("backup", err, stderr)
	}

	_, _ = fmt.Fprintf(stderr, "backup written to %s\n", *out)

	return 0
}

// writeArchive prepares the archive, writes it to file and flushes it to the
// disk. The snapshot is removed whatever the result is.
func writeArchive(ctx context.Context, service *backup.Service, file *os.File) error {
	archive, err := service.Prepare(ctx)
	if err != nil {
		return err
	}

	_, err = archive.WriteTo(file)

	if closeErr := archive.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return err
	}

	return file.Sync()
}
