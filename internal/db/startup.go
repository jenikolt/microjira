package db

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"microjira/internal/clock"
	"microjira/internal/db/store"
)

// Startup errors of A-6, matched by callers with errors.Is.
var (
	ErrDataDirNotWritable = errors.New("data directory is not writable")
	ErrLocked             = errors.New("data directory is locked by another microjira process")
	ErrDatabaseNewer      = errors.New("database is newer than this binary")
)

// OpenDataDir runs the A-6 startup sequence on dataDir with the migrations
// embedded in this binary and returns the started Handle.
func OpenDataDir(ctx context.Context, dataDir string, clk clock.Clock, logger *slog.Logger) (*Handle, error) {
	return openDataDir(ctx, dataDir, clk, logger, embeddedMigrations())
}

// openDataDir is the A-6 sequence up to "ensure the settings row": writable
// check, exclusive `.lock`, network-filesystem warning, open, downgrade guard,
// pre-migration copy, migrate, settings row. Tests pass their own migrations.
func openDataDir(ctx context.Context, dataDir string, clk clock.Clock, logger *slog.Logger, migrations fs.FS) (*Handle, error) {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("data directory %s: %w", dataDir, err)
	}

	if err := checkWritable(abs); err != nil {
		return nil, err
	}

	lockPath := filepath.Join(abs, ".lock")

	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock %s: %w", lockPath, err)
	}

	if err := lockFile(lock); err != nil {
		_ = lock.Close()

		if errors.Is(err, errLockHeld) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, lockPath)
		}

		return nil, fmt.Errorf("lock %s: %w", lockPath, err)
	}

	if fsType, ok := networkFS(abs); ok {
		logger.Warn("data directory is on a network filesystem; SQLite needs a local disk", "dir", abs, "fs", fsType)
	}

	h := &Handle{lock: lock}

	conn, err := Open(filepath.Join(abs, FileName))
	if err != nil {
		return nil, closeOnError(h, fmt.Errorf("open database: %w", err))
	}
	h.DB = conn

	if err := migrate(ctx, conn, abs, clk, logger, migrations); err != nil {
		return nil, closeOnError(h, err)
	}

	if err := ensureSettings(ctx, conn, clk); err != nil {
		return nil, closeOnError(h, err)
	}

	return h, nil
}

// closeOnError releases a half-started Handle and returns err unchanged.
func closeOnError(h *Handle, err error) error {
	_ = h.Close()

	return err
}

// checkWritable proves that this process can create and remove a file in abs.
// The error names the process uid and the compose `user:` fix (A-6).
func checkWritable(abs string) error {
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return notWritable(abs, err)
	}

	f, err := os.CreateTemp(abs, ".write-check-*")
	if err != nil {
		return notWritable(abs, err)
	}

	name := f.Name()

	if err := f.Close(); err != nil {
		_ = os.Remove(name)

		return notWritable(abs, err)
	}

	if err := os.Remove(name); err != nil {
		return notWritable(abs, err)
	}

	return nil
}

// notWritable wraps cause in the A-6 message, which names the uid and the
// compose `user:` fix.
func notWritable(abs string, cause error) error {
	return fmt.Errorf(
		"%w: %s (process uid %d): give this uid write access to the directory, "+
			"or set user: in compose.yaml to the owner of the directory, for example user: \"1026:100\": %v",
		ErrDataDirNotWritable, abs, os.Getuid(), cause,
	)
}

// networkFSTypes are the filesystem types that warn on startup (A-6).
var networkFSTypes = map[string]bool{
	"nfs":   true,
	"nfs4":  true,
	"cifs":  true,
	"smb3":  true,
	"smbfs": true,
}

// networkFS reports the filesystem type of dir when it is a network one. It
// reads /proc/self/mountinfo and hands dir to parseMountinfo unchanged, so the
// caller passes a slash-separated path; a platform without that file (Windows,
// macOS) never warns.
func networkFS(dir string) (string, bool) {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()

	return parseMountinfo(f, dir)
}

// parseMountinfo reads Linux mountinfo lines and returns the filesystem type of
// the longest mount point that contains dir, when that type is a network one.
func parseMountinfo(r io.Reader, dir string) (string, bool) {
	var (
		bestPoint string
		bestType  string
	)

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		before, after, ok := strings.Cut(scanner.Text(), " - ")
		if !ok {
			continue
		}

		fields := strings.Fields(before)
		if len(fields) < 5 {
			continue
		}

		// Field 5 is the mount point; mountinfo escapes a space as \040.
		point := strings.ReplaceAll(fields[4], `\040`, " ")
		if !covers(point, dir) || len(point) <= len(bestPoint) {
			continue
		}

		types := strings.Fields(after)
		if len(types) == 0 {
			continue
		}

		bestPoint, bestType = point, types[0]
	}

	if !networkFSTypes[bestType] {
		return "", false
	}

	return bestType, true
}

// covers reports whether mount point point is dir itself or one of its parents.
func covers(point, dir string) bool {
	if point == dir {
		return true
	}

	return strings.HasPrefix(dir, strings.TrimSuffix(point, "/")+"/")
}

// ensureSettings inserts the single settings row on the first start (A-6). The
// caller passes the migrated database, so the row can only be missing on a
// fresh Instance.
func ensureSettings(ctx context.Context, db *sql.DB, clk clock.Clock) error {
	queries := store.New(db)

	switch _, err := queries.GetSettings(ctx); {
	case err == nil:
		return nil
	case !errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("read settings: %w", err)
	}

	instanceID := make([]byte, 4)
	if _, err := rand.Read(instanceID); err != nil {
		return fmt.Errorf("instance id: %w", err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("password salt: %w", err)
	}

	// PasswordFingerprint stays NULL; 007 sets it.
	if err := queries.InsertSettings(ctx, store.InsertSettingsParams{
		InstanceID:   hex.EncodeToString(instanceID),
		PasswordSalt: salt,
		UpdatedAt:    clk.Now().UnixMilli(),
	}); err != nil {
		return fmt.Errorf("insert settings: %w", err)
	}

	return nil
}
