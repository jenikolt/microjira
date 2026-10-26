// capture_target.go resolves the one target of quick capture (P-26.1): the
// Column of «Задачи из Telegram», else the default. getSettings, the answer of
// updateSettings and the capture of task 056 read it through this one function.
package httpapi

import (
	"context"
	"database/sql"
	"errors"

	"microjira/internal/db/store"
)

// resolveCaptureTarget answers the Column quick capture writes to and its
// Project (P-26.1). A chosen Column (`settings.capture_column_id`) wins. Else
// the first Project in sidebar order gives its Pool column, else its Column at
// Position 0. Without a Project both ids are nil. A deleted chosen Column is
// NULL already (`ON DELETE SET NULL`), so the default applies without code.
func resolveCaptureTarget(ctx context.Context, q *store.Queries) (projectID, columnID *int64, err error) {
	settings, err := q.GetSettings(ctx)
	if err != nil {
		return nil, nil, err
	}

	if settings.CaptureColumnID.Valid {
		column, err := q.GetColumn(ctx, settings.CaptureColumnID.Int64)
		if err == nil {
			return &column.ProjectID, &column.ID, nil
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return nil, nil, err
		}
	}

	projects, err := q.ListProjects(ctx)
	if err != nil {
		return nil, nil, err
	}

	if len(projects) == 0 {
		return nil, nil, nil
	}

	project := projects[0]

	columns, err := q.ListColumnsByProject(ctx, project.ID)
	if err != nil {
		return nil, nil, err
	}

	if len(columns) == 0 {
		// A Project keeps 1–20 Columns (P-3), so this is only a guard: the
		// target then names the Project alone.
		return &project.ID, nil, nil
	}

	target := columns[0]

	for _, column := range columns {
		if column.IsPool != 0 {
			target = column

			break
		}
	}

	return &project.ID, &target.ID, nil
}
