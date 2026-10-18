// attachments.go implements the Attachment operations of P-10, P-11 and P-13 on
// top of internal/attachments (A-12): the upload that sniffs its own content,
// the list, the served image and the delete that also rewrites the Description.
// It also holds the body limit of an upload.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"

	"microjira/internal/apigen"
	"microjira/internal/attachments"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
)

// attachmentUploadPath is the one route whose body is not validated by the
// contract validator: the part's client Content-Type must not decide anything
// (A-7, AC-6 `unregistered_part_type`). LimitUploadBody still bounds its body.
var attachmentUploadPath = regexp.MustCompile(`^/api/v1/tasks/\d+/attachments$`)

// attachmentCacheControl is the immutable private cache policy of an Attachment
// (A-7, A-12). It wins over the API-wide `no-store`.
const attachmentCacheControl = "private, max-age=31536000, immutable"

// attachmentURL is the relative URL the Description links an Attachment by
// (P-10, api/openapi.yaml Attachment.url).
func attachmentURL(id int64) string {
	return fmt.Sprintf("/api/v1/attachments/%d", id)
}

// UploadAttachment answers POST /api/v1/tasks/{taskId}/attachments (P-10,
// P-11, A-12). The checks keep the order of the contract — the Task (404), its
// Archived state (409), the P-11 count (409), the `file` part (400), the bytes
// (413, 415, 422) and the second check of the Archived state and the count in
// the transaction — and the write, the rename and the commit are one unit: any
// failure removes the file.
func (s *Server) UploadAttachment(ctx context.Context, request apigen.UploadAttachmentRequestObject) (apigen.UploadAttachmentResponseObject, error) {
	if _, err := s.checkAttachmentRoom(ctx, s.q, request.TaskId); err != nil {
		return nil, s.attachmentsError(ctx, err)
	}

	if request.Body == nil {
		return nil, missingFilePart()
	}

	file, fileName, err := filePart(request.Body)
	if err != nil {
		return nil, s.uploadReadError(ctx, err)
	}

	if file == nil {
		return nil, missingFilePart()
	}

	staged, err := s.attachments.Stage(file)
	if err != nil {
		return nil, s.stageError(ctx, err)
	}

	var (
		inserted    store.Attachment
		description string
		committed   bool
	)

	err = s.inTx(ctx, func(q *store.Queries) error {
		task, err := s.checkAttachmentRoom(ctx, q, request.TaskId)
		if err != nil {
			return err
		}

		description = task.Description

		inserted, err = q.InsertAttachment(ctx, store.InsertAttachmentParams{
			TaskID:      request.TaskId,
			FileName:    attachments.SanitizeFileName(fileName, staged.Ext),
			ContentType: staged.ContentType,
			Ext:         staged.Ext,
			SizeBytes:   staged.Size,
			Width:       int64(staged.Width),
			Height:      int64(staged.Height),
			CreatedAt:   s.clock.Now().UnixMilli(),
		})
		if err != nil {
			return err
		}

		if err := s.attachments.Commit(staged, request.TaskId, inserted.ID); err != nil {
			return err
		}

		committed = true

		return nil
	})
	if err != nil {
		if committed {
			s.attachments.RemoveFile(request.TaskId, inserted.ID, staged.Ext)
		} else {
			s.attachments.Discard(staged)
		}

		return nil, s.attachmentsError(ctx, err)
	}

	return apigen.UploadAttachment201JSONResponse(toAPIAttachment(inserted, description)), nil
}

// ListAttachments answers GET /api/v1/tasks/{taskId}/attachments (P-11) with
// the Attachments of the Task, oldest first. An unknown Task is the 404 of A-7
// and a Task without one answers `[]`, never `null`.
func (s *Server) ListAttachments(ctx context.Context, request apigen.ListAttachmentsRequestObject) (apigen.ListAttachmentsResponseObject, error) {
	task, err := s.q.GetTaskForAttachment(ctx, request.TaskId)
	if err != nil {
		return nil, s.attachmentsError(ctx, err)
	}

	rows, err := s.q.ListAttachmentsByTask(ctx, request.TaskId)
	if err != nil {
		return nil, s.attachmentsError(ctx, err)
	}

	items := make([]apigen.Attachment, 0, len(rows))

	for _, row := range rows {
		items = append(items, toAPIAttachment(row, task.Description))
	}

	return apigen.ListAttachments200JSONResponse(items), nil
}

// GetAttachmentFile answers GET /api/v1/attachments/{attachmentId} (P-10,
// P-11, A-12) with the stored bytes, the sniffed content type, the inline name
// and the private immutable cache policy. A row without its file is a logged
// 404.
func (s *Server) GetAttachmentFile(ctx context.Context, request apigen.GetAttachmentFileRequestObject) (apigen.GetAttachmentFileResponseObject, error) {
	row, err := s.q.GetAttachment(ctx, request.AttachmentId)
	if err != nil {
		return nil, s.attachmentsError(ctx, err)
	}

	file, err := s.attachments.Open(row.TaskID, row.ID, row.Ext)
	if err != nil {
		slog.WarnContext(ctx, "attachment file is missing", "id", row.ID, "err", err)

		return nil, NotFound()
	}

	headers := apigen.GetAttachmentFile200ResponseHeaders{
		CacheControl:       attachmentCacheControl,
		ContentDisposition: contentDisposition(row.FileName),
	}

	switch apigen.AttachmentContentType(row.ContentType) {
	case apigen.AttachmentContentTypeImagepng:
		return apigen.GetAttachmentFile200ImagepngResponse{Body: file, Headers: headers, ContentLength: row.SizeBytes}, nil
	case apigen.AttachmentContentTypeImagejpeg:
		return apigen.GetAttachmentFile200ImagejpegResponse{Body: file, Headers: headers, ContentLength: row.SizeBytes}, nil
	case apigen.AttachmentContentTypeImagegif:
		return apigen.GetAttachmentFile200ImagegifResponse{Body: file, Headers: headers, ContentLength: row.SizeBytes}, nil
	case apigen.AttachmentContentTypeImagewebp:
		return apigen.GetAttachmentFile200ImagewebpResponse{Body: file, Headers: headers, ContentLength: row.SizeBytes}, nil
	default:
		// The CHECK of data-model.md keeps the column to these four values.
		_ = file.Close()

		return nil, NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
	}
}

// DeleteAttachment answers DELETE /api/v1/attachments/{attachmentId} (P-11,
// P-13, P-15): the row and, in the same transaction, the Description without
// its images, the derived fields and a new Task `version`; the file goes after
// the commit. The description is rewritten even when it never showed the image
// (the contract always bumps the version).
func (s *Server) DeleteAttachment(ctx context.Context, request apigen.DeleteAttachmentRequestObject) (apigen.DeleteAttachmentResponseObject, error) {
	var (
		row  store.Attachment
		task apigen.Task
	)

	err := s.inTx(ctx, func(q *store.Queries) error {
		var err error

		row, err = q.GetAttachment(ctx, request.AttachmentId)
		if err != nil {
			return err
		}

		stored, err := q.GetTaskForAttachment(ctx, row.TaskID)
		if err != nil {
			return err
		}

		// An Archived Task is read-only (P-13).
		if stored.ArchivedAt.Valid {
			return Conflict(apigen.ErrorCodeTaskArchived)
		}

		if err := q.DeleteAttachment(ctx, row.ID); err != nil {
			return err
		}

		description := markdown.RemoveAttachmentImages(stored.Description, row.ID)
		total, done := markdown.CountChecklist(description)

		if err := q.RewriteTaskDescription(ctx, store.RewriteTaskDescriptionParams{
			Description:    description,
			SearchText:     markdown.SearchText(stored.Title, description),
			ChecklistTotal: int64(total),
			ChecklistDone:  int64(done),
			UpdatedAt:      s.clock.Now().UnixMilli(),
			ID:             stored.ID,
		}); err != nil {
			return err
		}

		task, err = taskView(ctx, q, stored.ID)

		return err
	})
	if err != nil {
		return nil, s.attachmentsError(ctx, err)
	}

	s.attachments.RemoveFile(row.TaskID, row.ID, row.Ext)

	return apigen.DeleteAttachment200JSONResponse(task), nil
}

// checkAttachmentRoom is the P-11 rule of the upload: no new Attachment on an
// Archived Task and none after the 100th. It answers the Task row, so the
// caller also gets the Description the new Attachment is checked against.
func (s *Server) checkAttachmentRoom(ctx context.Context, q *store.Queries, taskID int64) (store.GetTaskForAttachmentRow, error) {
	task, err := q.GetTaskForAttachment(ctx, taskID)
	if err != nil {
		return store.GetTaskForAttachmentRow{}, err
	}

	if task.ArchivedAt.Valid {
		return store.GetTaskForAttachmentRow{}, Conflict(apigen.ErrorCodeTaskArchived)
	}

	count, err := q.CountAttachmentsByTask(ctx, taskID)
	if err != nil {
		return store.GetTaskForAttachmentRow{}, err
	}

	if count >= attachments.MaxPerTask {
		return store.GetTaskForAttachmentRow{}, Conflict(apigen.ErrorCodeTooManyAttachments)
	}

	return task, nil
}

// filePart reads the multipart parts of an upload until the first one named
// `file` and answers its body and its file name. Every other part is skipped,
// and the body of the returned part is the caller's to close.
func filePart(reader *multipart.Reader) (io.ReadCloser, string, error) {
	for {
		part, err := reader.NextPart()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, "", nil
			}

			return nil, "", err
		}

		if part.FormName() != "file" {
			_ = part.Close()

			continue
		}

		return part, part.FileName(), nil
	}
}

// missingFilePart is the contract's 400 of an upload without the `file` part.
func missingFilePart() *Error {
	return Validation(map[string]apigen.FieldCode{"file": apigen.FieldCodeRequired})
}

// uploadReadError maps a failure to read the multipart body: the body limit of
// A-12 is the 413, anything else is a 400 the contract cannot name.
func (s *Server) uploadReadError(ctx context.Context, err error) *Error {
	var tooLarge *http.MaxBytesError

	if errors.As(err, &tooLarge) {
		return NewError(http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge)
	}

	slog.WarnContext(ctx, "attachment upload body", "err", err)

	return Validation(nil)
}

// stageError maps a staging error to the Problem of A-7: 413 for the body or
// the file limit, 415 for bytes no image decoder knows and 422 for the pixel
// limits.
func (s *Server) stageError(ctx context.Context, err error) *Error {
	var (
		apiErr   *Error
		tooLarge *http.MaxBytesError
	)

	switch {
	case errors.As(err, &apiErr):
		return apiErr
	case errors.Is(err, attachments.ErrTooLarge), errors.As(err, &tooLarge):
		return NewError(http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge)
	case errors.Is(err, attachments.ErrUnsupported):
		return NewError(http.StatusUnsupportedMediaType, apigen.ErrorCodeUnsupportedMediaType)
	case errors.Is(err, attachments.ErrImageTooLarge):
		return NewError(http.StatusUnprocessableEntity, apigen.ErrorCodeImageTooLarge)
	}

	slog.ErrorContext(ctx, "attachment upload failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}

// toAPIAttachment maps one attachments row to the Attachment schema (A-7). The
// URL is relative and the `usedInDescription` flag is the one rule of
// internal/markdown.
func toAPIAttachment(row store.Attachment, description string) apigen.Attachment {
	return apigen.Attachment{
		Id:                row.ID,
		TaskId:            row.TaskID,
		FileName:          row.FileName,
		ContentType:       apigen.AttachmentContentType(row.ContentType),
		SizeBytes:         row.SizeBytes,
		Width:             int32(row.Width),
		Height:            int32(row.Height),
		Url:               attachmentURL(row.ID),
		UsedInDescription: markdown.ContainsAttachmentImage(description, row.ID),
		CreatedAt:         row.CreatedAt,
	}
}

// contentDisposition is the `Content-Disposition` of A-12: `inline` with the
// RFC 8187 form of the name, every byte of a non-attr-char percent-encoded in
// upper-case hex.
func contentDisposition(name string) string {
	const prefix = "inline; filename*=UTF-8''"

	var out strings.Builder

	out.Grow(len(prefix) + len(name))
	out.WriteString(prefix)

	for _, r := range name {
		if isAttrChar(r) {
			out.WriteRune(r)

			continue
		}

		for _, b := range []byte(string(r)) {
			fmt.Fprintf(&out, "%%%02X", b)
		}
	}

	return out.String()
}

// isAttrChar is the RFC 8187 attr-char set: `A–Z a–z 0–9 ! # $ & + - . ^ _ ` |
// ~`.
func isAttrChar(r rune) bool {
	switch {
	case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		return true
	default:
		return strings.ContainsRune("!#$&+-.^_`|~", r)
	}
}

// LimitUploadBody bounds the body of POST /api/v1/tasks/{taskId}/attachments
// (A-12): a Content-Length above MaxBodyBytes is a 413 at once, and a streamed
// body runs into the same limit through http.MaxBytesReader. It wraps the
// contract validator, so a huge upload never reaches it.
func LimitUploadBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && attachmentUploadPath.MatchString(r.URL.Path) {
			if r.ContentLength > attachments.MaxBodyBytes {
				WriteProblem(w, r, NewError(http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge))

				return
			}

			r.Body = http.MaxBytesReader(w, r.Body, attachments.MaxBodyBytes)
		}

		next.ServeHTTP(w, r)
	})
}

// attachmentsError maps err to the API error of an Attachment operation: the
// *Error a handler already built, `sql.ErrNoRows` as the 404 of A-7, anything
// else as a logged 500 that carries no database details.
func (s *Server) attachmentsError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "attachments failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
