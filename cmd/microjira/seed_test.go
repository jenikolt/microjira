package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"microjira/internal/db"
	"microjira/internal/db/store"
)

// TestRunSeed proves the command of P-22 (AC-12): an argument is a usage error,
// a fresh data directory is seeded, and a second run refuses.
func TestRunSeed(t *testing.T) {
	t.Run("an_argument_is_a_usage_error", func(t *testing.T) {
		t.Setenv("MICROJIRA_DATA_DIR", t.TempDir())
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		var stderr bytes.Buffer

		if got := runSeed(t.Context(), []string{"--reset"}, &stderr); got != 2 {
			t.Fatalf("run seed with an argument: got exit %d, want 2 (stderr %q)", got, stderr.String())
		}

		for _, want := range []string{"takes no arguments", "usage: microjira"} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), want)
			}
		}
	})

	t.Run("a_fresh_data_dir_is_seeded_once", func(t *testing.T) {
		clearEnv(t)

		dataDir := t.TempDir()
		t.Setenv("MICROJIRA_DATA_DIR", dataDir)
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		var stderr bytes.Buffer

		if got := runSeed(t.Context(), nil, &stderr); got != 0 {
			t.Fatalf("run seed: got exit %d, want 0 (stderr %q)", got, stderr.String())
		}

		// The startup sequence of A-6 logs to stderr too, so the summary is the
		// last line of the command.
		want := "seeded 3 projects, 13 columns, 20 tasks, 10 time entries, 6 attachments\n"
		if got := stderr.String(); !strings.HasSuffix(got, want) {
			t.Errorf("stderr: got %q, want it to end with %q", got, want)
		}

		if got := countProjects(t, dataDir); got != 3 {
			t.Errorf("Projects: got %d, want 3", got)
		}

		// The second run refuses and changes nothing (P-22).
		stderr.Reset()

		if got := runSeed(t.Context(), nil, &stderr); got != 1 {
			t.Fatalf("second run: got exit %d, want 1 (stderr %q)", got, stderr.String())
		}

		if !strings.Contains(stderr.String(), "already has projects") {
			t.Errorf("second run stderr: got %q, want the refusal line", stderr.String())
		}

		if got := countProjects(t, dataDir); got != 3 {
			t.Errorf("Projects after the refusal: got %d, want 3", got)
		}
	})
}

// countProjects opens the database of a data directory and counts its Projects.
func countProjects(t *testing.T, dataDir string) int64 {
	t.Helper()

	conn, err := db.Open(filepath.Join(dataDir, db.FileName))
	if err != nil {
		t.Fatalf("open the database: %v", err)
	}

	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close the database: %v", err)
		}
	})

	count, err := store.New(conn).CountProjects(context.Background())
	if err != nil {
		t.Fatalf("count the Projects: %v", err)
	}

	return count
}
