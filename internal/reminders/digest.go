// digest.go selects and orders the Tasks of the daily Digest (P-16.2, P-8). It
// reads no clock and no database: the engine passes the rows, "now" and the two
// local dates.
package reminders

import (
	"sort"
	"strings"

	"microjira/internal/db/store"
	"microjira/internal/telegram"
)

// digestRow is the sqlc row of ListDigestTasks: a Task with a Deadline that is
// neither Completed nor Archived; Muted is included (P-16.2).
type digestRow = store.ListDigestTasksRow

// digestSections splits the rows into the three sections of P-16.2 and orders
// them: Overdue oldest first, Today and Tomorrow timed first and by time, then
// date-only. Ties follow P-8: Project name key, lower-case Title, Task id.
func digestSections(rows []digestRow, now int64, today, tomorrow string) (overdue, dueToday, dueTomorrow []digestRow) {
	for _, row := range rows {
		switch {
		case row.DeadlineAt.Valid && row.DeadlineAt.Int64 <= now:
			overdue = append(overdue, row)
		case row.DeadlineDate.String == today:
			dueToday = append(dueToday, row)
		case row.DeadlineDate.String == tomorrow:
			dueTomorrow = append(dueTomorrow, row)
		}
	}

	sort.SliceStable(overdue, func(left, right int) bool {
		leftAt, rightAt := overdue[left].DeadlineAt.Int64, overdue[right].DeadlineAt.Int64
		if leftAt != rightAt {
			return leftAt < rightAt
		}

		return digestTie(overdue[left], overdue[right])
	})

	sort.SliceStable(dueToday, func(left, right int) bool {
		return digestDayOrder(dueToday[left], dueToday[right])
	})

	sort.SliceStable(dueTomorrow, func(left, right int) bool {
		return digestDayOrder(dueTomorrow[left], dueTomorrow[right])
	})

	return overdue, dueToday, dueTomorrow
}

// digestDayOrder is the order of the Today and Tomorrow sections: Tasks with a
// time of day by that time, then the date-only ones; ties follow P-8.
func digestDayOrder(left, right digestRow) bool {
	if left.DeadlineTime.Valid != right.DeadlineTime.Valid {
		return left.DeadlineTime.Valid
	}

	if left.DeadlineTime.Valid && left.DeadlineTime.String != right.DeadlineTime.String {
		return left.DeadlineTime.String < right.DeadlineTime.String
	}

	return digestTie(left, right)
}

// digestTie is the P-8 tie-break: Project name key, then the lower-case Title,
// then the Task id.
func digestTie(left, right digestRow) bool {
	if left.ProjectNameKey != right.ProjectNameKey {
		return left.ProjectNameKey < right.ProjectNameKey
	}

	leftTitle, rightTitle := strings.ToLower(left.Title), strings.ToLower(right.Title)
	if leftTitle != rightTitle {
		return leftTitle < rightTitle
	}

	return left.ID < right.ID
}

// digestItems turns the selected rows into the rendering data of the message.
func digestItems(rows []digestRow) []telegram.ReminderItem {
	items := make([]telegram.ReminderItem, 0, len(rows))

	for _, row := range rows {
		items = append(items, telegram.ReminderItem{
			TaskID:         row.ID,
			Title:          row.Title,
			ProjectName:    row.ProjectName,
			ColumnName:     row.ColumnName,
			DeadlineDate:   row.DeadlineDate.String,
			DeadlineTime:   row.DeadlineTime.String,
			HasFinalColumn: row.HasFinalColumn != 0,
		})
	}

	return items
}
