// store.go holds the queries sqlc cannot generate, in the style of the
// generated files next to it (A-6): same `Queries` receiver, same parameter
// struct, same row handling. `sqlc generate` leaves this file alone.
package store

import (
	"context"
	"database/sql"
)

// searchTaskIDs answers the ids of the non-Archived Tasks of a Project whose
// `search_text` holds the pattern (P-12, A-13). The pattern is a literal text
// already normalized and LIKE-escaped by internal/markdown; the raw string
// literal keeps `'\'` one backslash, because an SQLite string has no escapes.
//
// hand-written: sqlc cannot parse LIKE ... ESCAPE (sqlc v1.31.1, SQLite engine)
const searchTaskIDs = `SELECT id FROM tasks
WHERE project_id = ? AND archived_at IS NULL
  AND search_text LIKE '%' || ? || '%' ESCAPE '\'
ORDER BY id`

// SearchTaskIDsParams are the arguments of SearchTaskIDs.
type SearchTaskIDsParams struct {
	ProjectID int64
	Pattern   string
}

// SearchTaskIDs returns the ids of the matching Tasks in ascending id order; no
// match is an empty slice, which the caller turns into `[]`, never `null` (A-7).
func (q *Queries) SearchTaskIDs(ctx context.Context, arg SearchTaskIDsParams) ([]int64, error) {
	rows, err := q.db.QueryContext(ctx, searchTaskIDs, arg.ProjectID, arg.Pattern)
	if err != nil {
		return nil, err
	}
	// The deferred close is the safeword for an early return; the checked one
	// below is the answer of the sqlc style (and of sqlclosecheck).
	defer func() {
		_ = rows.Close()
	}()
	var items []int64
	for rows.Next() {
		var i int64
		if err := rows.Scan(&i); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// listArchivedTasks answers one page of the Archived Tasks of a Project (P-13):
// newest `archived_at` first, then highest id first, with the three derived
// numbers of an Archive row. The cursor pair binds twice, because each `?` takes
// one value; the pattern is a literal text already normalized and LIKE-escaped
// by internal/markdown, and the raw string literal keeps `'\'` one backslash,
// because an SQLite string has no escapes. `RowLimit` is the caller's page size
// plus one, so it can tell a next page from the last one.
//
// hand-written: sqlc cannot parse LIKE ... ESCAPE (sqlc v1.31.1, SQLite engine)
const listArchivedTasks = `SELECT t.id, t.title, t.completed_at, t.archived_at,
       CAST(COALESCE((SELECT SUM(te.minutes) FROM time_entries AS te WHERE te.task_id = t.id), 0) AS INTEGER) AS spent_minutes,
       CAST((SELECT COUNT(*) FROM time_entries AS te WHERE te.task_id = t.id) AS INTEGER) AS time_entry_count,
       CAST((SELECT COUNT(*) FROM attachments AS a WHERE a.task_id = t.id) AS INTEGER) AS attachment_count
FROM tasks AS t
WHERE t.project_id = ?
  AND t.archived_at IS NOT NULL
  AND t.search_text LIKE '%' || ? || '%' ESCAPE '\'
  AND (t.archived_at < ? OR (t.archived_at = ? AND t.id < ?))
ORDER BY t.archived_at DESC, t.id DESC
LIMIT ?`

// ListArchivedTasksParams are the arguments of ListArchivedTasks.
type ListArchivedTasksParams struct {
	ProjectID        int64
	Pattern          string
	BeforeArchivedAt int64
	BeforeID         int64
	RowLimit         int64
}

// ListArchivedTasksRow is one row of the Archive list (P-13). `completed_at` and
// `archived_at` are nullable the way sqlc types them for the SQLite engine, even
// though the WHERE clause keeps `archived_at` non-NULL here.
type ListArchivedTasksRow struct {
	ID              int64
	Title           string
	CompletedAt     sql.NullInt64
	ArchivedAt      sql.NullInt64
	SpentMinutes    int64
	TimeEntryCount  int64
	AttachmentCount int64
}

// ListArchivedTasks returns the rows of one page; no row is an empty slice, which
// the caller turns into `[]`, never `null` (A-7).
func (q *Queries) ListArchivedTasks(ctx context.Context, arg ListArchivedTasksParams) ([]ListArchivedTasksRow, error) {
	rows, err := q.db.QueryContext(ctx, listArchivedTasks, arg.ProjectID, arg.Pattern,
		arg.BeforeArchivedAt, arg.BeforeArchivedAt, arg.BeforeID, arg.RowLimit)
	if err != nil {
		return nil, err
	}
	// The deferred close is the safeword for an early return; the checked one
	// below is the answer of the sqlc style (and of sqlclosecheck).
	defer func() {
		_ = rows.Close()
	}()

	var items []ListArchivedTasksRow
	for rows.Next() {
		var row ListArchivedTasksRow
		if err := rows.Scan(&row.ID, &row.Title, &row.CompletedAt, &row.ArchivedAt,
			&row.SpentMinutes, &row.TimeEntryCount, &row.AttachmentCount); err != nil {
			return nil, err
		}

		items = append(items, row)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
