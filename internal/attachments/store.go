// Package attachments stores the image Attachments of a Task under the data
// directory (A-12): uploads are streamed into tmp/, checked by content, renamed
// into attachments/<taskId>/<id>.<ext> after the row is written, and swept at
// start. Every path is relative to the one os.Root of the data directory (A-5),
// so no call can reach a file outside it.
package attachments

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"
	"unicode"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"microjira/internal/clock"
)

// The P-11 limits of one Attachment and of the upload body (A-12). The body
// carries the multipart framing next to the file, so it is 64 KiB larger.
const (
	// MaxFileBytes is the largest image P-11 accepts.
	MaxFileBytes int64 = 10 << 20
	// MaxBodyBytes is the largest upload request body; LimitUploadBody uses it.
	MaxBodyBytes int64 = MaxFileBytes + 64<<10
	// MaxSide is the largest accepted width or height in pixels.
	MaxSide = 20000
	// MaxPixels is the largest accepted width × height.
	MaxPixels int64 = 50_000_000
	// MaxPerTask is the largest accepted number of Attachments per Task.
	MaxPerTask = 100
)

// stagedLifetime is how old an unknown file or a staged upload must be before
// the startup sweep removes it (A-12).
const stagedLifetime = time.Hour

// maxNameRunes bounds the sanitized display name of an Attachment.
const maxNameRunes = 200

// The directories of A-5 inside the data directory.
const (
	tmpDir         = "tmp"
	attachmentsDir = "attachments"
)

// ErrTooLarge reports an upload larger than MaxFileBytes.
var ErrTooLarge = errors.New("attachment is too large")

// ErrUnsupported reports bytes that are not one of the four image types of P-11.
var ErrUnsupported = errors.New("attachment type is not supported")

// ErrImageTooLarge reports an image past MaxSide or MaxPixels.
var ErrImageTooLarge = errors.New("attachment image is too large")

// imageExts maps every accepted sniffed content type to the extension of A-12.
var imageExts = map[string]string{
	"image/png":  "png",
	"image/jpeg": "jpg",
	"image/gif":  "gif",
	"image/webp": "webp",
}

// Store is the Attachment storage of one Instance: the data-directory root, the
// time source and the logger the sweep reports through.
type Store struct {
	root *os.Root
	clk  clock.Clock
	log  *slog.Logger

	closeOnce sync.Once
	closeErr  error
}

// Staged is one upload written into tmp/ and checked, before its row exists.
type Staged struct {
	TmpName     string
	ContentType string
	Ext         string
	Size        int64
	Width       int
	Height      int
}

// New builds the Store over the one data-directory root (A-5, A-12).
func New(root *os.Root, clk clock.Clock, log *slog.Logger) *Store {
	return &Store{root: root, clk: clk, log: log}
}

// Close releases the data-directory root. The first call closes it; every later
// call returns the same result, so shutdown and a test cleanup may both ask.
func (s *Store) Close() error {
	s.closeOnce.Do(func() {
		s.closeErr = s.root.Close()
	})

	return s.closeErr
}

// Stage writes r into tmp/upload-<16 hex>.part, sniffs its type, checks its size
// and reads its dimensions (A-12). Any error removes the file it wrote; the
// caller Discards a Staged it does not Commit.
func (s *Store) Stage(r io.Reader) (*Staged, error) {
	if err := s.root.MkdirAll(tmpDir, 0o700); err != nil {
		return nil, fmt.Errorf("stage: %w", err)
	}

	name, err := tempName()
	if err != nil {
		return nil, err
	}

	file, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("stage: %w", err)
	}

	staged, err := writeStaged(file, r)

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		s.discard(name)

		return nil, err
	}

	staged.TmpName = name

	if err := s.readDimensions(staged); err != nil {
		s.discard(name)

		return nil, err
	}

	return staged, nil
}

// writeStaged sniffs the first 512 bytes, rejects anything but the four image
// types, copies the rest within MaxFileBytes and answers the staged fields.
func writeStaged(file *os.File, r io.Reader) (*Staged, error) {
	header := make([]byte, 512)

	read, err := io.ReadFull(r, header)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, stageError(err)
	}

	contentType := http.DetectContentType(header[:read])

	ext, ok := imageExts[contentType]
	if !ok {
		return nil, ErrUnsupported
	}

	if _, err := file.Write(header[:read]); err != nil {
		return nil, fmt.Errorf("stage: %w", err)
	}

	size := int64(read)

	written, err := io.CopyN(file, r, MaxFileBytes+1-size)
	size += written

	if err != nil && !errors.Is(err, io.EOF) {
		return nil, stageError(err)
	}

	if size > MaxFileBytes {
		return nil, ErrTooLarge
	}

	return &Staged{ContentType: contentType, Ext: ext, Size: size}, nil
}

// stageError maps a read error of the upload body: the body limit of A-12 is
// ErrTooLarge, anything else is the error itself.
func stageError(err error) error {
	var tooLarge *http.MaxBytesError

	if errors.As(err, &tooLarge) {
		return ErrTooLarge
	}

	return fmt.Errorf("stage: %w", err)
}

// readDimensions reads the image header of the staged file and applies the two
// P-11 limits. A file the registered decoders cannot read is unsupported.
func (s *Store) readDimensions(staged *Staged) error {
	file, err := s.root.Open(staged.TmpName)
	if err != nil {
		return fmt.Errorf("stage: %w", err)
	}

	config, _, err := image.DecodeConfig(file)

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return ErrUnsupported
	}

	if config.Width > MaxSide || config.Height > MaxSide ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return ErrImageTooLarge
	}

	staged.Width, staged.Height = config.Width, config.Height

	return nil
}

// Commit renames the staged file into attachments/<taskID>/<id>.<ext> (A-12).
func (s *Store) Commit(staged *Staged, taskID, id int64) error {
	dir := taskDir(taskID)

	if err := s.root.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("commit attachment %d: %w", id, err)
	}

	if err := s.root.Rename(staged.TmpName, fileName(taskID, id, staged.Ext)); err != nil {
		return fmt.Errorf("commit attachment %d: %w", id, err)
	}

	return nil
}

// Discard removes a staged file the caller never committed. It never fails the
// request: a missing file is nothing to clean up, and any other error is logged.
func (s *Store) Discard(staged *Staged) {
	if staged == nil || staged.TmpName == "" {
		return
	}

	s.discard(staged.TmpName)
}

// RemoveFile removes the file of one deleted Attachment; a failure is logged
// only (the row is already gone).
func (s *Store) RemoveFile(taskID, id int64, ext string) {
	name := fileName(taskID, id, ext)

	if err := s.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.log.Warn("remove attachment file", "id", id, "file", name, "err", err)
	}
}

// RemoveTaskDir removes attachments/<taskID> after the Task or its Project is
// deleted; a failure is logged only.
func (s *Store) RemoveTaskDir(taskID int64) {
	if err := s.root.RemoveAll(taskDir(taskID)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.log.Warn("remove task attachments", "task", taskID, "err", err)
	}
}

// CopyFile copies the bytes of attachments/<oldTaskID>/<oldID>.<ext> to
// attachments/<newTaskID>/<newID>.<ext> (A-12) for the copy of a Recurrence
// (P-27). It creates the directory of the new Task (0o700), never overwrites a
// file, closes both files before it returns, and removes a partly written
// target on an error.
func (s *Store) CopyFile(oldTaskID, oldID, newTaskID, newID int64, ext string) error {
	if err := s.root.MkdirAll(taskDir(newTaskID), 0o700); err != nil {
		return fmt.Errorf("copy attachment %d: %w", oldID, err)
	}

	source, err := s.root.Open(fileName(oldTaskID, oldID, ext))
	if err != nil {
		return fmt.Errorf("copy attachment %d: %w", oldID, err)
	}

	defer func() {
		if closeErr := source.Close(); closeErr != nil {
			s.log.Warn("close attachment file", "id", oldID, "err", closeErr)
		}
	}()

	name := fileName(newTaskID, newID, ext)

	target, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("copy attachment %d: %w", oldID, err)
	}

	_, err = io.Copy(target, source)

	if closeErr := target.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		s.RemoveFile(newTaskID, newID, ext)

		return fmt.Errorf("copy attachment %d: %w", oldID, err)
	}

	return nil
}

// Open opens the file of one Attachment for GET /api/v1/attachments/{id}. The
// caller closes it after writing the answer.
func (s *Store) Open(taskID, id int64, ext string) (io.ReadCloser, error) {
	return s.root.Open(fileName(taskID, id, ext))
}

// Sweep removes files under attachments/ that have no row (older than one hour)
// and old staged uploads, drops the Task directories it emptied, and logs every
// row without its file (A-12). It runs once at start, after the migrations.
func (s *Store) Sweep(known map[string]bool) {
	now := s.clk.Now()
	seen := make(map[string]bool, len(known))

	s.sweepAttachments(known, seen, now)
	s.removeEmptyTaskDirs()
	s.sweepStaged(now)

	for key := range known {
		if seen[key] {
			continue
		}

		id := strings.TrimSuffix(path.Base(key), path.Ext(key))
		s.log.Warn("attachment row has no file", "id", id, "file", key)
	}
}

// sweepAttachments walks attachments/ through the root filesystem and removes
// every unknown file older than stagedLifetime. A missing directory is an
// Instance without Attachments.
func (s *Store) sweepAttachments(known, seen map[string]bool, now time.Time) {
	if _, err := s.root.Stat(attachmentsDir); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.log.Warn("sweep attachments", "err", err)
		}

		return
	}

	err := fs.WalkDir(s.root.FS(), attachmentsDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			s.log.Warn("sweep attachments", "file", name, "err", err)

			return nil
		}

		if entry.IsDir() {
			return nil
		}

		key := strings.TrimPrefix(name, attachmentsDir+"/")
		seen[key] = true

		if known[key] {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			s.log.Warn("sweep attachments", "file", name, "err", err)

			return nil
		}

		if now.Sub(info.ModTime()) <= stagedLifetime {
			return nil
		}

		if err := s.root.Remove(name); err != nil {
			s.log.Warn("sweep attachments", "file", name, "err", err)
		}

		return nil
	})
	if err != nil {
		s.log.Warn("sweep attachments", "err", err)
	}
}

// removeEmptyTaskDirs removes the Task directories the sweep emptied.
func (s *Store) removeEmptyTaskDirs() {
	entries, err := fs.ReadDir(s.root.FS(), attachmentsDir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.log.Warn("sweep attachments", "err", err)
		}

		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := attachmentsDir + "/" + entry.Name()

		children, err := fs.ReadDir(s.root.FS(), name)
		if err != nil {
			s.log.Warn("sweep attachments", "dir", name, "err", err)

			continue
		}

		if len(children) > 0 {
			continue
		}

		if err := s.root.Remove(name); err != nil {
			s.log.Warn("sweep attachments", "dir", name, "err", err)
		}
	}
}

// sweepStaged removes the staged uploads an interrupted request left behind.
func (s *Store) sweepStaged(now time.Time) {
	entries, err := fs.ReadDir(s.root.FS(), tmpDir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.log.Warn("sweep uploads", "err", err)
		}

		return
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "upload-") || !strings.HasSuffix(name, ".part") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			s.log.Warn("sweep uploads", "file", name, "err", err)

			continue
		}

		if now.Sub(info.ModTime()) <= stagedLifetime {
			continue
		}

		if err := s.root.Remove(tmpDir + "/" + name); err != nil {
			s.log.Warn("sweep uploads", "file", name, "err", err)
		}
	}
}

// SanitizeFileName is the display name of one Attachment (A-12): the part after
// the last path separator, without control characters, trimmed, at most 200
// code points, and `image.<ext>` when nothing is left.
func SanitizeFileName(name, ext string) string {
	if index := strings.LastIndexAny(name, `/\`); index >= 0 {
		name = name[index+1:]
	}

	var cleaned strings.Builder

	cleaned.Grow(len(name))

	for _, r := range name {
		if isControlRune(r) {
			continue
		}

		cleaned.WriteRune(r)
	}

	runes := []rune(strings.TrimSpace(cleaned.String()))
	if len(runes) > maxNameRunes {
		runes = runes[:maxNameRunes]
	}

	if len(runes) == 0 {
		return "image." + ext
	}

	return string(runes)
}

// isControlRune reports the C0, C1, U+2028 and U+2029 characters A-12 removes
// from a display name.
func isControlRune(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

// discard removes one staged file and logs a failure other than its absence.
func (s *Store) discard(name string) {
	if err := s.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.log.Warn("discard staged upload", "file", name, "err", err)
	}
}

// tempName is the path of one staged upload: `tmp/upload-<16 hex>.part`.
func tempName() (string, error) {
	random := make([]byte, 8)

	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("stage: %w", err)
	}

	return tmpDir + "/upload-" + hex.EncodeToString(random) + ".part", nil
}

// taskDir is the directory of one Task's Attachments (A-12).
func taskDir(taskID int64) string {
	return fmt.Sprintf("%s/%d", attachmentsDir, taskID)
}

// fileName is the path of one Attachment file (A-12).
func fileName(taskID, id int64, ext string) string {
	return fmt.Sprintf("%s/%d/%d.%s", attachmentsDir, taskID, id, ext)
}
