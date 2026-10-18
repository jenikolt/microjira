// archive.go implements the Archive of P-13 on the tasks table: the one-Task
// archive and restore, the archive-all of a Final column and the paged Archive
// list of a Project. No migration belongs to it — the columns it writes exist
// since 013 (internal/db/queries/archive.sql, internal/db/store/store.go).
package httpapi

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"math"
	"strconv"
	"strings"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
)

// defaultArchiveLimit is the page size of listArchive when the request names
// none: oapi-codegen never applies the `default: 50` of the contract, and the
// validator only enforces the 1–100 range (P-13, A-7).
const defaultArchiveLimit = 50

// errInvalidCursor is the internal reason decodeArchiveCursor refuses a cursor;
// the handler answers the 400 `errors.cursor = invalid_format` of the contract.
var errInvalidCursor = errors.New("archive: invalid cursor")

// encodeArchiveCursor builds the opaque `nextCursor` of a page (P-13): the
// base64url text of `<archivedAt>:<id>` without padding, so no character of it
// needs URL escaping. Both numbers are decimal int64.
func encodeArchiveCursor(archivedAt, id int64) string {
	text := strconv.FormatInt(archivedAt, 10) + ":" + strconv.FormatInt(id, 10)

	return base64.RawURLEncoding.EncodeToString([]byte(text))
}

// decodeArchiveCursor reads a cursor back. It rejects invalid base64, a text
// that is not exactly two `:`-separated parts, a part that is not a decimal
// int64 and a value below 1 — an `archived_at` and an id are always positive.
func decodeArchiveCursor(cursor string) (archivedAt, id int64, err error) {
	text, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, 0, errInvalidCursor
	}

	parts := strings.Split(string(text), ":")
	if len(parts) != 2 {
		return 0, 0, errInvalidCursor
	}

	archivedAt, err = strconv.ParseInt(parts[0], 10, 64)
	if err != nil || archivedAt < 1 {
		return 0, 0, errInvalidCursor
	}

	id, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil || id < 1 {
		return 0, 0, errInvalidCursor
	}

	return archivedAt, id, nil
}

// ArchiveTask answers POST /api/v1/tasks/{taskId}/archive (P-13). The checks
// keep the order of the contract: the Task (404 `not_found`), an already
// Archived Task — answered unchanged, with no write at all, so `archivedAt`,
// `version` and `updatedAt` keep their values — and `completed_at` NULL
// (409 `task_not_completed`). The write and the answer are one transaction
// (A-6); the Position never changes, and `completed_at` is never touched
// (P-6, data-model.md).
func (s *Server) ArchiveTask(ctx context.Context, request apigen.ArchiveTaskRequestObject) (apigen.ArchiveTaskResponseObject, error) {
	now := s.clock.Now().UnixMilli()

	var task apigen.Task

	err := s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetTaskForArchive(ctx, request.TaskId)
		if err != nil {
			return err
		}

		if !row.ArchivedAt.Valid {
			if !row.CompletedAt.Valid {
				return Conflict(apigen.ErrorCodeTaskNotCompleted)
			}

			if err := q.ArchiveTaskRow(ctx, store.ArchiveTaskRowParams{
				ArchivedAt: sql.NullInt64{Int64: now, Valid: true},
				UpdatedAt:  now,
				ID:         row.ID,
			}); err != nil {
				return err
			}
		}

		task, err = taskView(ctx, q, row.ID)

		return err
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.ArchiveTask200JSONResponse(task), nil
}

// RestoreTask answers POST /api/v1/tasks/{taskId}/restore (P-6, P-13): the Task
// exists (404) and a Task that is not Archived is answered unchanged, with no
// write. Otherwise its Column closes the gap its Position leaves
// (`ShiftTasksAfterPosition`), the Task goes last, and `archived_at` is cleared
// while `completed_at` stays: the Column is Final, so the Task stays Completed
// (P-6). The shifted Tasks keep their `version`. One transaction (A-6).
func (s *Server) RestoreTask(ctx context.Context, request apigen.RestoreTaskRequestObject) (apigen.RestoreTaskResponseObject, error) {
	now := s.clock.Now().UnixMilli()

	var task apigen.Task

	err := s.inTx(ctx, func(q *store.Queries) error {
		row, err := q.GetTaskForArchive(ctx, request.TaskId)
		if err != nil {
			return err
		}

		if row.ArchivedAt.Valid {
			if err := q.ShiftTasksAfterPosition(ctx, store.ShiftTasksAfterPositionParams{
				ColumnID: row.ColumnID,
				Position: row.Position,
			}); err != nil {
				return err
			}

			count, err := q.CountColumnTasks(ctx, row.ColumnID)
			if err != nil {
				return err
			}

			// The end of the Column counts its Archived Tasks too
			// (data-model.md); the Position was just vacated by the shift.
			if err := q.MoveTaskRow(ctx, store.MoveTaskRowParams{
				ColumnID:    row.ColumnID,
				Position:    count - 1,
				CompletedAt: row.CompletedAt,
				UpdatedAt:   now,
				ID:          row.ID,
			}); err != nil {
				return err
			}
		}

		task, err = taskView(ctx, q, row.ID)

		return err
	})
	if err != nil {
		return nil, s.tasksError(ctx, err)
	}

	return apigen.RestoreTask200JSONResponse(task), nil
}

// ArchiveColumn answers POST /api/v1/columns/{columnId}/archive-all (P-13) with
// the number of rows it archived. The Column exists (404 `not_found`) and must
// be Final (409 `column_not_final`); a Final column without a non-Archived Task
// answers `{"archivedCount":0}`. Every archived Task gets `version + 1` and the
// same `archivedAt` (P-13).
func (s *Server) ArchiveColumn(ctx context.Context, request apigen.ArchiveColumnRequestObject) (apigen.ArchiveColumnResponseObject, error) {
	column, err := s.q.GetColumn(ctx, request.ColumnId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	if column.IsFinal == 0 {
		return nil, Conflict(apigen.ErrorCodeColumnNotFinal)
	}

	now := s.clock.Now().UnixMilli()

	var archived int64

	err = s.inTx(ctx, func(q *store.Queries) error {
		var err error

		archived, err = q.ArchiveColumnTasks(ctx, store.ArchiveColumnTasksParams{
			ArchivedAt: sql.NullInt64{Int64: now, Valid: true},
			UpdatedAt:  now,
			ColumnID:   column.ID,
		})

		return err
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.ArchiveColumn200JSONResponse(apigen.ArchiveColumnResult{
		ArchivedCount: int32(archived),
	}), nil
}

// ListArchive answers GET /api/v1/projects/{projectId}/archive (P-13): one page
// of the Archived Tasks of a Project, newest `archivedAt` first and then
// highest id first, with `q` filtering Title and Description like Board search
// (A-13). The Project exists (404); `limit` absent means 50 and its 1–100 range
// is the validator's (A-7); `q` is neither trimmed here — the client sends it
// trimmed — nor does an empty one filter anything. A cursor the contract does
// not accept is the 400 `errors.cursor = invalid_format` of the contract.
func (s *Server) ListArchive(ctx context.Context, request apigen.ListArchiveRequestObject) (apigen.ListArchiveResponseObject, error) {
	// The Project is read first: the contract answers 404 for an unknown one
	// before it looks at any Task (010 provides the query).
	if _, err := s.q.GetProject(ctx, request.ProjectId); err != nil {
		return nil, s.projectsError(ctx, err)
	}

	limit := int64(defaultArchiveLimit)
	if request.Params.Limit != nil {
		limit = int64(*request.Params.Limit)
	}

	// An absent or empty `q` keeps the pattern empty: `LIKE '%%'` matches every
	// row, because `search_text` is never NULL (data-model.md).
	pattern := ""

	if request.Params.Q != nil && *request.Params.Q != "" {
		pattern = markdown.EscapeLike(markdown.NormalizeQuery(*request.Params.Q))
	}

	// The first page starts after every possible row (P-13).
	beforeArchivedAt := int64(math.MaxInt64)
	beforeID := int64(math.MaxInt64)

	if request.Params.Cursor != nil {
		archivedAt, id, err := decodeArchiveCursor(*request.Params.Cursor)
		if err != nil {
			return nil, Validation(map[string]apigen.FieldCode{"cursor": apigen.FieldCodeInvalidFormat})
		}

		beforeArchivedAt, beforeID = archivedAt, id
	}

	// One row over the page size tells a next page from the last one (P-13).
	rows, err := s.q.ListArchivedTasks(ctx, store.ListArchivedTasksParams{
		ProjectID:        request.ProjectId,
		Pattern:          pattern,
		BeforeArchivedAt: beforeArchivedAt,
		BeforeID:         beforeID,
		RowLimit:         limit + 1,
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	page := apigen.ArchivePage{Items: make([]apigen.ArchivedTask, 0, len(rows))}

	if int64(len(rows)) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		cursor := encodeArchiveCursor(last.ArchivedAt.Int64, last.ID)
		page.NextCursor = &cursor
	}

	for _, row := range rows {
		page.Items = append(page.Items, apigen.ArchivedTask{
			Id:              row.ID,
			Title:           row.Title,
			CompletedAt:     row.CompletedAt.Int64,
			ArchivedAt:      row.ArchivedAt.Int64,
			SpentMinutes:    int32(row.SpentMinutes),
			TimeEntryCount:  int32(row.TimeEntryCount),
			AttachmentCount: int32(row.AttachmentCount),
		})
	}

	return apigen.ListArchive200JSONResponse(page), nil
}
