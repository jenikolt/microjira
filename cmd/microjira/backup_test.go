package main

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"microjira/internal/clock"
	"microjira/internal/db"
)

// tarNames reads a tar archive to io.EOF and answers its entry names.
func tarNames(t *testing.T, data []byte) []string {
	t.Helper()

	var names []string

	reader := tar.NewReader(bytes.NewReader(data))

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return names
		}

		if err != nil {
			t.Fatalf("read the archive: %v", err)
		}

		names = append(names, header.Name)
	}
}

// TestRunBackup proves the archive command of P-21 (AC-13): the usage error,
// the missing database, and the archive of a data directory whose `.lock` a
// running serve holds.
func TestRunBackup(t *testing.T) {
	t.Run("needs_out", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("MICROJIRA_DATA_DIR", t.TempDir())
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		var stderr bytes.Buffer

		if got := runBackup(t.Context(), nil, &stderr); got != 2 {
			t.Fatalf("run backup without --out: got exit %d, want 2", got)
		}

		if !strings.Contains(stderr.String(), "--out") {
			t.Fatalf("stderr %q does not show the --out usage", stderr.String())
		}
	})

	t.Run("extra_arguments", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("MICROJIRA_DATA_DIR", t.TempDir())
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		var stderr bytes.Buffer

		if got := runBackup(t.Context(), []string{"--out", "x.tar", "extra"}, &stderr); got != 2 {
			t.Fatalf("run backup with an extra argument: got exit %d, want 2", got)
		}
	})

	t.Run("empty_data_dir", func(t *testing.T) {
		clearEnv(t)

		dataDir := t.TempDir()
		t.Setenv("MICROJIRA_DATA_DIR", dataDir)
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		out := filepath.Join(t.TempDir(), "backup.tar")

		var stderr bytes.Buffer

		if got := runBackup(t.Context(), []string{"--out", out}, &stderr); got != 1 {
			t.Fatalf("run backup on an empty data dir: got exit %d, want 1", got)
		}

		if want := filepath.Join(dataDir, db.FileName); !strings.Contains(stderr.String(), want) {
			t.Fatalf("stderr %q does not name %s", stderr.String(), want)
		}

		if _, err := os.Stat(out); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("a failed backup left %s: %v", out, err)
		}
	})

	t.Run("held_lock", func(t *testing.T) {
		clearEnv(t)

		dataDir := t.TempDir()
		t.Setenv("MICROJIRA_DATA_DIR", dataDir)
		t.Setenv("MICROJIRA_PASSWORD", "test-password-1")

		// The started Instance holds `.lock` until the test ends: the command
		// must not need it.
		handle, err := db.OpenDataDir(context.Background(), dataDir, clock.Real{}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatalf("OpenDataDir: %v", err)
		}

		t.Cleanup(func() {
			if err := handle.Close(); err != nil {
				t.Errorf("close data dir: %v", err)
			}
		})

		out := filepath.Join(t.TempDir(), "backup.tar")

		var stderr bytes.Buffer

		if got := runBackup(t.Context(), []string{"--out", out}, &stderr); got != 0 {
			t.Fatalf("run backup next to serve: got exit %d, want 0 (stderr %q)", got, stderr.String())
		}

		if !strings.Contains(stderr.String(), "backup written to "+out) {
			t.Fatalf("stderr %q does not report the archive", stderr.String())
		}

		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatalf("read the archive: %v", err)
		}

		names := tarNames(t, data)
		if len(names) == 0 || names[0] != db.FileName {
			t.Fatalf("first entry: got %v, want %s first", names, db.FileName)
		}

		if _, err := os.Stat(out + ".partial"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("a .partial file is left next to the archive: %v", err)
		}
	})
}
