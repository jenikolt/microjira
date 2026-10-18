// Package backup makes and streams the copies of P-21: the full tar archive of
// the database and the Attachment files (the `microjira backup --out` command
// and the `downloadBackup` operation), and the daily database copy that runs at
// 03:00 Owner time with the 7 newest kept. Snapshots and temporary files live
// in tmp/ of the data directory, the daily copies in backups/ (A-5, A-6); every
// path goes through the one data-directory os.Root.
package backup

import (
	"archive/tar"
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
	"sync"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver of A-6

	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// The directories of A-5 inside the data directory.
const (
	tmpDir         = "tmp"
	attachmentsDir = "attachments"
)

// staleAge is how old an interrupted snapshot must be before CleanupStale
// removes it.
const staleAge = time.Hour

// Service makes the copies of P-21 from one started Instance: the open
// database, the data-directory root and the one time source (A-9).
type Service struct {
	database *sql.DB
	q        *store.Queries
	root     *os.Root
	dataDir  string
	clock    clock.Clock
	log      *slog.Logger

	// retryAt is the moment a failed daily copy may run again; mu guards it
	// (P-21, daily.go).
	mu      sync.Mutex
	retryAt time.Time
}

// New builds the backup service of one Instance. Every path of the service is
// relative to root, the data directory (A-5).
func New(database *sql.DB, root *os.Root, dataDir string, clk clock.Clock, log *slog.Logger) *Service {
	return &Service{
		database: database,
		q:        store.New(database),
		root:     root,
		dataDir:  dataDir,
		clock:    clk,
		log:      log,
	}
}

// Archive is one prepared full archive: a consistent snapshot of the database
// in tmp/ and the Attachment rows of that snapshot. WriteTo streams it, and
// Close removes the snapshot, so every caller must Close it.
type Archive struct {
	root  *os.Root
	log   *slog.Logger
	now   time.Time
	name  string // relative to the data directory: tmp/backup-<ms>-<hex>.db
	files []store.ListAttachmentFilesRow

	closeOnce sync.Once
	closeErr  error
}

// Prepare writes a consistent copy of the database into tmp/ and reads the
// Attachment rows of that copy. The copy comes from `VACUUM INTO`, which cannot
// run inside a transaction and fails when its target exists, so every call
// takes a fresh name. A failure removes the copy it started.
func (s *Service) Prepare(ctx context.Context) (*Archive, error) {
	// VACUUM INTO does not create its directory, and the first upload of 017 is
	// often the only writer that ever made tmp/.
	if err := s.root.MkdirAll(tmpDir, 0o700); err != nil {
		return nil, fmt.Errorf("prepare backup: %w", err)
	}

	name, err := tempName("backup-", s.clock.Now())
	if err != nil {
		return nil, err
	}

	if _, err := s.database.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(s.dataDir, tmpDir, name)); err != nil {
		removeTemp(s.root, s.log, tmpDir+"/"+name)

		return nil, fmt.Errorf("prepare backup: %w", err)
	}

	files, err := listAttachmentFiles(ctx, filepath.Join(s.dataDir, tmpDir, name))
	if err != nil {
		removeTemp(s.root, s.log, tmpDir+"/"+name)
		removeSidecars(s.root, s.log, tmpDir+"/"+name)

		return nil, err
	}

	// A read-only handle of a database in WAL mode may leave its WAL files
	// behind; they are not part of the archive.
	removeSidecars(s.root, s.log, tmpDir+"/"+name)

	return &Archive{
		root:  s.root,
		log:   s.log,
		now:   s.clock.Now(),
		name:  tmpDir + "/" + name,
		files: files,
	}, nil
}

// ArchiveFileName is the file name `downloadBackup` sends in its
// Content-Disposition: `microjira-backup-<YYYYMMDD-HHMM>.tar` in the Owner time
// zone of P-7, at the moment of the call.
func (s *Service) ArchiveFileName(ctx context.Context) (string, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return "", err
	}

	return "microjira-backup-" + s.clock.Now().In(location).Format("20060102-1504") + ".tar", nil
}

// ownerLocation is the Owner time zone of A-9: the stored one, or UTC until the
// Owner sets it.
func (s *Service) ownerLocation(ctx context.Context) (*time.Location, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("backup: read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(row.TimeZone.String)
	if err != nil {
		return nil, fmt.Errorf("backup: owner time zone: %w", err)
	}

	return location, nil
}

// WriteTo writes the archive format of P-21 and the task file: the database
// snapshot first, then the Attachment files of the snapshot in Task and id
// order. A row whose file is gone is skipped with a warning, so the archive
// stays valid; a file on disk without a row is never included. The tar writer
// is finalized before WriteTo returns.
func (a *Archive) WriteTo(w io.Writer) (int64, error) {
	counted := &countingWriter{w: w}
	writer := tar.NewWriter(counted)

	if err := a.writeDatabase(writer); err != nil {
		return counted.n, err
	}

	if err := a.writeAttachments(writer); err != nil {
		return counted.n, err
	}

	if err := writer.Close(); err != nil {
		return counted.n, fmt.Errorf("backup: finish archive: %w", err)
	}

	return counted.n, nil
}

// Close removes the snapshot and its sidecar files. The first call removes
// them; every later call returns the same result.
func (a *Archive) Close() error {
	a.closeOnce.Do(func() {
		if err := a.root.Remove(a.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			a.closeErr = fmt.Errorf("backup: remove snapshot: %w", err)
		}

		removeSidecars(a.root, a.log, a.name)
	})

	return a.closeErr
}

// writeDatabase writes the snapshot as `microjira.db`, the first entry of every
// archive; its ModTime is the moment Prepare ran.
func (a *Archive) writeDatabase(writer *tar.Writer) error {
	file, err := a.root.Open(a.name)
	if err != nil {
		return fmt.Errorf("backup: open snapshot: %w", err)
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("backup: stat snapshot: %w", err)
	}

	header := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     db.FileName,
		Mode:     0o600,
		Size:     info.Size(),
		ModTime:  a.now,
	}
	if err := writer.WriteHeader(header); err != nil {
		return fmt.Errorf("backup: write %s: %w", db.FileName, err)
	}

	if _, err := io.Copy(writer, file); err != nil {
		return fmt.Errorf("backup: write %s: %w", db.FileName, err)
	}

	return nil
}

// writeAttachments writes `attachments/`, then one directory per Task before
// the files of that Task, in the order of the snapshot query: by `task_id`,
// then id.
func (a *Archive) writeAttachments(writer *tar.Writer) error {
	if len(a.files) == 0 {
		return nil
	}

	if err := a.writeDir(writer, attachmentsDir); err != nil {
		return err
	}

	taskID := a.files[0].TaskID

	if err := a.writeDir(writer, fmt.Sprintf("%s/%d", attachmentsDir, taskID)); err != nil {
		return err
	}

	for _, row := range a.files {
		if row.TaskID != taskID {
			taskID = row.TaskID

			if err := a.writeDir(writer, fmt.Sprintf("%s/%d", attachmentsDir, taskID)); err != nil {
				return err
			}
		}

		if err := a.writeAttachment(writer, row); err != nil {
			return err
		}
	}

	return nil
}

// writeAttachment writes one Attachment file of the snapshot; a file deleted
// after the snapshot is skipped with a warning naming its path.
func (a *Archive) writeAttachment(writer *tar.Writer, row store.ListAttachmentFilesRow) error {
	name := fmt.Sprintf("%s/%d/%d.%s", attachmentsDir, row.TaskID, row.ID, row.Ext)

	file, err := a.root.Open(name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			a.log.Warn("backup: attachment file is missing", "file", name)

			return nil
		}

		return fmt.Errorf("backup: open %s: %w", name, err)
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("backup: stat %s: %w", name, err)
	}

	header := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     name,
		Mode:     0o600,
		Size:     info.Size(),
		ModTime:  info.ModTime(),
	}
	if err := writer.WriteHeader(header); err != nil {
		return fmt.Errorf("backup: write %s: %w", name, err)
	}

	if _, err := io.Copy(writer, file); err != nil {
		return fmt.Errorf("backup: write %s: %w", name, err)
	}

	return nil
}

// writeDir writes one directory entry of the archive format, mode 0o700.
func (a *Archive) writeDir(writer *tar.Writer, name string) error {
	header := &tar.Header{
		Typeflag: tar.TypeDir,
		Name:     name + "/",
		Mode:     0o700,
		ModTime:  a.now,
	}
	if err := writer.WriteHeader(header); err != nil {
		return fmt.Errorf("backup: write %s/: %w", name, err)
	}

	return nil
}

// CleanupStale removes the snapshots an interrupted copy left in tmp/ once
// they are older than staleAge; a missing tmp/ is an Instance that never made
// a copy.
func (s *Service) CleanupStale() error {
	entries, err := fs.ReadDir(s.root.FS(), tmpDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return fmt.Errorf("backup: clean up tmp: %w", err)
	}

	cutoff := s.clock.Now().Add(-staleAge)

	for _, entry := range entries {
		if entry.IsDir() || !staleTemp(entry.Name()) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			s.log.Warn("backup: clean up tmp", "file", entry.Name(), "err", err)

			continue
		}

		if !info.ModTime().Before(cutoff) {
			continue
		}

		removeTemp(s.root, s.log, tmpDir+"/"+entry.Name())
	}

	return nil
}

// listAttachmentFiles reads the Attachment rows of the snapshot, not of the
// live database: the archive describes the moment of the copy. The handle is
// closed before the caller removes the sidecar files.
func listAttachmentFiles(ctx context.Context, snapshotPath string) ([]store.ListAttachmentFilesRow, error) {
	handle, err := sql.Open("sqlite", snapshotPath+"?_pragma=query_only(1)")
	if err != nil {
		return nil, fmt.Errorf("backup: open snapshot: %w", err)
	}

	rows, queryErr := store.New(handle).ListAttachmentFiles(ctx)

	closeErr := handle.Close()

	if queryErr != nil {
		return nil, fmt.Errorf("backup: read snapshot: %w", queryErr)
	}

	if closeErr != nil {
		return nil, fmt.Errorf("backup: close snapshot: %w", closeErr)
	}

	return rows, nil
}

// tempName is one fresh temporary file name: `<prefix><unix ms>-<8 lower-case
// hex>.db`. The milliseconds and the random suffix keep two copies of one
// moment apart.
func tempName(prefix string, now time.Time) (string, error) {
	random := make([]byte, 4)

	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("backup: random file name: %w", err)
	}

	return fmt.Sprintf("%s%d-%s.db", prefix, now.UnixMilli(), hex.EncodeToString(random)), nil
}

// staleTemp reports whether name is a snapshot or a sidecar file of one: the
// `backup-*.db` and `daily-*.db` names of the two copies, with their `-wal` and
// `-shm` files. Every other file of tmp/ belongs to another feature.
func staleTemp(name string) bool {
	if !strings.HasPrefix(name, "backup-") && !strings.HasPrefix(name, "daily-") {
		return false
	}

	return strings.HasSuffix(name, ".db") ||
		strings.HasSuffix(name, ".db-wal") ||
		strings.HasSuffix(name, ".db-shm")
}

// removeTemp removes one file of the data directory and logs a failure other
// than its absence: a leftover snapshot must not fail a copy that worked.
func removeTemp(root *os.Root, log *slog.Logger, name string) {
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Warn("backup: remove temp file", "file", name, "err", err)
	}
}

// removeSidecars removes the `-wal` and `-shm` files SQLite may leave next to a
// snapshot.
func removeSidecars(root *os.Root, log *slog.Logger, name string) {
	for _, suffix := range []string{"-wal", "-shm"} {
		removeTemp(root, log, name+suffix)
	}
}

// countingWriter counts the bytes that reach the stream.
type countingWriter struct {
	w io.Writer
	n int64
}

// Write passes p on and adds its length to the count.
func (c *countingWriter) Write(p []byte) (int, error) {
	written, err := c.w.Write(p)
	c.n += int64(written)

	return written, err
}
