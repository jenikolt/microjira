// completion.go holds the one P-6 rule every Column change and every Task move
// shares: a Task is Completed exactly when it is in a Final column.
package httpapi

import "database/sql"

// completionOnMove answers the Completed and Archived state of a Task that moves
// from a Column whose Final flag is fromFinal into one whose flag is toFinal
// (P-6, ADR 0002):
//
//   - non-Final to Final: `completedAt` = now, `archivedAt` unchanged;
//   - Final to non-Final: both NULL, so an Archived Task returns to the Board;
//   - Final to Final and non-Final to non-Final: both unchanged.
//
// deleteColumn and updateColumn use it here; 013 reuses it for moveTask,
// completeTask and restoreTask, and 022 for moveTaskToProject.
func completionOnMove(fromFinal, toFinal bool, completedAt, archivedAt sql.NullInt64, now int64) (sql.NullInt64, sql.NullInt64) {
	switch {
	case !fromFinal && toFinal:
		return sql.NullInt64{Int64: now, Valid: true}, archivedAt
	case fromFinal && !toFinal:
		return sql.NullInt64{}, sql.NullInt64{}
	default:
		return completedAt, archivedAt
	}
}
