// fixtures_test.go writes Task rows with direct SQL: no API operation creates a
// Task before 013, so every Board, Column, search, Archive and Time entry test
// starts from insertTask and reads its rows back with readTask.
package httpapi_test

import (
	"database/sql"
	"testing"
)

// taskFixture is the field set insertTask writes into the tasks table.
type taskFixture struct {
	ProjectID   int64
	ColumnID    int64
	Position    int
	Title       string
	CompletedAt *int64
	ArchivedAt  *int64
}

// taskRow is the part of a tasks row a test reads back (P-6: an Archived row
// always carries `completed_at` too, the CHECK of data-model.md).
type taskRow struct {
	ColumnID    int64
	Position    int64
	CompletedAt sql.NullInt64
	ArchivedAt  sql.NullInt64
	Version     int64
}

// insertTask writes one Task and answers its id. `created_at` and `updated_at`
// are 1 and `version` keeps the schema default 1: no test depends on a Task
// timestamp that 013 owns.
func insertTask(t *testing.T, db *sql.DB, f taskFixture) int64 {
	t.Helper()

	result, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (project_id, column_id, position, title, completed_at, archived_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 1, 1)`,
		f.ProjectID, f.ColumnID, f.Position, f.Title, f.CompletedAt, f.ArchivedAt)
	if err != nil {
		t.Fatalf("insert task %q: %v", f.Title, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("insert task %q: last id: %v", f.Title, err)
	}

	return id
}

// readTask reads the columns of one Task that a test asserts on.
func readTask(t *testing.T, db *sql.DB, id int64) taskRow {
	t.Helper()

	var row taskRow

	err := db.QueryRowContext(t.Context(),
		`SELECT column_id, position, completed_at, archived_at, version FROM tasks WHERE id = ?`, id).
		Scan(&row.ColumnID, &row.Position, &row.CompletedAt, &row.ArchivedAt, &row.Version)
	if err != nil {
		t.Fatalf("read task %d: %v", id, err)
	}

	return row
}
