// store.go holds the queries sqlc cannot generate, in the style of the
// generated files next to it (A-6): same `Queries` receiver, same parameter
// struct, same row handling. `sqlc generate` leaves this file alone.
package store

import "context"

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
