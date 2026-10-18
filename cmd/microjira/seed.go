package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
	"microjira/internal/seed"
)

// rejectionText is the answer of P-22 when the database already holds a Project.
const rejectionText = "seed: the database already has projects; nothing changed\n"

// runSeed writes the demo dataset of P-22 into an empty database. It runs the
// A-6 startup sequence of `serve` up to the settings row, so a running server
// (its held `.lock`) makes it exit 1. The root and the database are closed
// before it returns, which releases the lock.
func runSeed(ctx context.Context, args []string, stderr io.Writer) int {
	if rejectArgs("seed", args, stderr) {
		return 2
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fail("seed", err, stderr)
	}

	handle, err := db.OpenDataDir(ctx, cfg.DataDir, clock.Real{}, slog.New(slog.NewTextHandler(stderr, nil)))
	if err != nil {
		return fail("seed", err, stderr)
	}

	defer func() { _ = handle.Close() }()

	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return fail("seed", err, stderr)
	}

	summary, seedErr := seed.Run(ctx, handle.DB, root, clock.Real{})

	if err := root.Close(); seedErr == nil {
		seedErr = err
	}

	switch {
	case errors.Is(seedErr, seed.ErrNotEmpty):
		_, _ = io.WriteString(stderr, rejectionText)

		return 1
	case seedErr != nil:
		return fail("seed", seedErr, stderr)
	}

	_, _ = fmt.Fprintf(stderr, "seeded %d projects, %d columns, %d tasks, %d time entries, %d attachments\n",
		summary.Projects, summary.Columns, summary.Tasks, summary.TimeEntries, summary.Attachments)

	return 0
}
