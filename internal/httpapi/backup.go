// backup.go implements downloadBackup (P-21): the full archive of the database
// and its Attachment files, streamed as application/x-tar. Prepare runs before
// the first byte, so any error there is still a Problem; once the 200 headers
// are out, a failed copy can only abort the connection, never append a body.
package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/apigen"
)

// backupArchivePath is the one route whose write deadline is lifted (P-21): the
// 120 s WriteTimeout of A-6 would cut a large archive.
const backupArchivePath = "/api/v1/backup/archive"

// DownloadBackup answers GET /api/v1/backup/archive (P-21) with the same tar
// archive as `microjira backup --out`: a consistent snapshot of the database,
// then the Attachment files of that snapshot. The snapshot and the file list
// exist before the first byte, so a failure is still a 500 Problem. It never
// changes `settings.last_backup_at`: that column records the automatic copy
// only (data-model.md "backups").
func (s *Server) DownloadBackup(ctx context.Context, _ apigen.DownloadBackupRequestObject) (apigen.DownloadBackupResponseObject, error) {
	archive, err := s.backup.Prepare(ctx)
	if err != nil {
		return nil, s.backupError(ctx, err)
	}

	name, err := s.backup.ArchiveFileName(ctx)
	if err != nil {
		_ = archive.Close()

		return nil, s.backupError(ctx, err)
	}

	reader, writer := io.Pipe()

	// A client that disconnects unblocks the goroutine below, which then removes
	// the snapshot. The request context is cancelled as soon as ServeHTTP
	// returns, so the read end is the one that has to fail.
	context.AfterFunc(ctx, func() {
		_ = reader.CloseWithError(context.Canceled)
	})

	go func() {
		_, streamErr := archive.WriteTo(writer)
		closeErr := archive.Close()

		// The first error of the two ends the pipe; nil ends the tar cleanly.
		first := streamErr
		if first == nil {
			first = closeErr
		}

		_ = writer.CloseWithError(first)
	}()

	return downloadBackupResponse{name: name, body: reader, log: s.log}, nil
}

// downloadBackupResponse is the hand-written 200 of downloadBackup. The
// generated 200 type returns the io.Copy error to ResponseErrorHandlerFunc
// (006), which would append a Problem JSON to a tar body whose 200 headers are
// already out, and the browser would save a corrupt archive as a successful
// download. This type aborts the connection instead.
type downloadBackupResponse struct {
	name string
	body io.ReadCloser
	log  *slog.Logger
}

var _ apigen.DownloadBackupResponseObject = downloadBackupResponse{}

// VisitDownloadBackupResponse writes the 200 headers and streams the archive.
// A copy error is logged at error level and panics with http.ErrAbortHandler:
// net/http drops the connection without the final chunk, the client read fails,
// and no Problem is ever written into the tar. It returns nil only after a
// complete copy.
func (r downloadBackupResponse) VisitDownloadBackupResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/x-tar")
	w.Header().Set("Content-Disposition", `attachment; filename="`+r.name+`"`)
	w.WriteHeader(http.StatusOK)

	_, copyErr := io.Copy(w, r.body)
	closeErr := r.body.Close()

	if copyErr == nil && closeErr == nil {
		return nil
	}

	r.log.Error("backup archive stream", "err", errors.Join(copyErr, closeErr))

	panic(http.ErrAbortHandler)
}

// clearWriteDeadline lifts the write deadline of the archive download for this
// request (P-21). http.NewResponseController walks the Unwrap chain of the
// ResponseWriter to the connection, so one wrapper without Unwrap makes the
// call fail with ErrNotSupported: a warning here, a 120 s cut in production.
func clearWriteDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == backupArchivePath {
			if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil {
				slog.WarnContext(r.Context(), "backup archive: lift the write deadline", "err", err)
			}
		}

		next.ServeHTTP(w, r)
	})
}

// backupError logs err and answers 500 internal without its details (A-7): a
// database or filesystem message never reaches a client.
func (s *Server) backupError(ctx context.Context, err error) *Error {
	s.log.ErrorContext(ctx, "backup archive failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
