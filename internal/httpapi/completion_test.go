// completion_test.go proves the P-6 table of completionOnMove. It lives in
// package httpapi because it tests the unexported helper the Column and Task
// handlers share.
package httpapi

import (
	"database/sql"
	"testing"
)

// TestCompletionOnMove is AC-1.
func TestCompletionOnMove(t *testing.T) {
	const now = int64(1_760_000_000_000)

	completed := sql.NullInt64{Int64: 1_759_000_000_000, Valid: true}
	archived := sql.NullInt64{Int64: 1_759_500_000_000, Valid: true}

	tests := []struct {
		name            string
		fromFinal       bool
		toFinal         bool
		completedAt     sql.NullInt64
		archivedAt      sql.NullInt64
		wantCompletedAt sql.NullInt64
		wantArchivedAt  sql.NullInt64
	}{
		{
			name:            "non_final_to_final",
			toFinal:         true,
			wantCompletedAt: sql.NullInt64{Int64: now, Valid: true},
		},
		{
			name:            "final_to_final",
			fromFinal:       true,
			toFinal:         true,
			completedAt:     completed,
			archivedAt:      archived,
			wantCompletedAt: completed,
			wantArchivedAt:  archived,
		},
		{
			name:        "final_to_non_final",
			fromFinal:   true,
			completedAt: completed,
			archivedAt:  archived,
		},
		{
			name: "non_final_to_non_final",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			completedAt, archivedAt := completionOnMove(
				test.fromFinal, test.toFinal, test.completedAt, test.archivedAt, now)

			if completedAt != test.wantCompletedAt {
				t.Errorf("completedAt: got %v, want %v", completedAt, test.wantCompletedAt)
			}

			if archivedAt != test.wantArchivedAt {
				t.Errorf("archivedAt: got %v, want %v", archivedAt, test.wantArchivedAt)
			}
		})
	}
}
