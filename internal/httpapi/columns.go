// columns.go implements the Board Columns of P-3 and their Completed state per
// P-6, on the columns and tasks tables.
package httpapi

import (
	"context"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
)

// columnsWithCounts reads the Columns of one Project by Position, each with its
// Task counts (P-3): `taskCount` counts the non-Archived Tasks, `archivedCount`
// the Archived ones. A Column without a Task gets 0 and 0. The counts of the
// Project come in one query, so the Board read stays two queries wide.
func columnsWithCounts(ctx context.Context, q *store.Queries, projectID int64) ([]apigen.Column, error) {
	rows, err := q.ListColumnsByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	counts, err := q.ListColumnTaskCounts(ctx, projectID)
	if err != nil {
		return nil, err
	}

	byColumn := make(map[int64]store.ListColumnTaskCountsRow, len(counts))

	for _, count := range counts {
		byColumn[count.ColumnID] = count
	}

	columns := make([]apigen.Column, 0, len(rows))

	for _, row := range rows {
		count := byColumn[row.ID]
		columns = append(columns, toAPIColumn(row, int32(count.TaskCount), int32(count.ArchivedCount)))
	}

	return columns, nil
}

// toAPIColumn maps a columns row and its counts to the Column schema (A-7).
func toAPIColumn(row store.Column, taskCount, archivedCount int32) apigen.Column {
	return apigen.Column{
		Id:            row.ID,
		ProjectId:     row.ProjectID,
		Name:          row.Name,
		IsFinal:       row.IsFinal != 0,
		Position:      int32(row.Position),
		TaskCount:     taskCount,
		ArchivedCount: archivedCount,
	}
}
