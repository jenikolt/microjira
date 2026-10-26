// plan.go is the pure planning half of the reminders engine (A-10): which
// moments a Task has, whether a moment is late, and whether a local time sits
// inside the Quiet hours. It reads no clock and no database.
package reminders

import (
	"fmt"
	"time"

	"microjira/internal/db/store"
	"microjira/internal/telegram"
)

// The four kinds of a reminder_log row (data-model.md `reminder_log`).
const (
	kindBefore = "before"
	kindDue    = "due"
	kindDigest = "digest"
	kindMissed = "missed"
)

// lateGrace is the window of P-16.5 in which a due moment still goes out
// normally; an older one is skipped.
const lateGrace = 15 * time.Minute

// minuteMillis is one minute in the Unix milliseconds of the schema.
const minuteMillis = int64(time.Minute / time.Millisecond)

// moment is one planned Reminder moment of a Task (A-10): the kind, the Task,
// the moment itself, the Deadline it belongs to and its dedupe key.
type moment struct {
	Kind       string
	TaskID     int64
	At         int64
	DeadlineAt int64
	Key        string
}

// candidate is one Task the planner may Remind about. It carries the nullable
// sqlc values already resolved: only a Task with a timed Deadline that is not
// Completed, Archived or Muted reaches it.
type candidate struct {
	TaskID         int64
	Title          string
	ProjectName    string
	ColumnName     string
	DeadlineDate   string
	DeadlineTime   string
	DeadlineAt     int64
	DeadlineSetAt  int64
	HasDeadlineSet bool
	HasFinalColumn bool
	HasNextColumn  bool
}

// candidateFromList converts the ListReminderCandidates row of sqlc.
func candidateFromList(row store.ListReminderCandidatesRow) candidate {
	return candidate{
		TaskID:         row.ID,
		Title:          row.Title,
		ProjectName:    row.ProjectName,
		ColumnName:     row.ColumnName,
		DeadlineDate:   row.DeadlineDate.String,
		DeadlineTime:   row.DeadlineTime.String,
		DeadlineAt:     row.DeadlineAt.Int64,
		DeadlineSetAt:  row.DeadlineSetAt.Int64,
		HasDeadlineSet: row.DeadlineSetAt.Valid,
		HasFinalColumn: row.HasFinalColumn != 0,
		HasNextColumn:  row.HasNextColumn != 0,
	}
}

// item is the rendering data of the candidate (telegram.ReminderItem).
func (c candidate) item() telegram.ReminderItem {
	return telegram.ReminderItem{
		TaskID:         c.TaskID,
		Title:          c.Title,
		ProjectName:    c.ProjectName,
		ColumnName:     c.ColumnName,
		DeadlineDate:   c.DeadlineDate,
		DeadlineTime:   c.DeadlineTime,
		HasFinalColumn: c.HasFinalColumn,
		HasNextColumn:  c.HasNextColumn,
	}
}

// momentsFor returns the before and due moments of a Task, in time order. A lead
// of 0 has no before moment (P-16.2, «Нет»).
func momentsFor(row candidate, leadMinutes int64) []moment {
	moments := make([]moment, 0, 2)

	if leadMinutes > 0 {
		moments = append(moments, moment{
			Kind:       kindBefore,
			TaskID:     row.TaskID,
			At:         row.DeadlineAt - leadMinutes*minuteMillis,
			DeadlineAt: row.DeadlineAt,
			Key:        fmt.Sprintf("before:%d:%d:%d", row.TaskID, row.DeadlineAt, leadMinutes),
		})
	}

	moments = append(moments, moment{
		Kind:       kindDue,
		TaskID:     row.TaskID,
		At:         row.DeadlineAt,
		DeadlineAt: row.DeadlineAt,
		Key:        fmt.Sprintf("due:%d:%d", row.TaskID, row.DeadlineAt),
	})

	return moments
}

// inQuietHours reports whether the local time `HH:mm` is inside the window of
// P-16.2. The window may cross midnight; an empty window (from = to) is off.
func inQuietHours(t, from, to string) bool {
	switch {
	case from < to:
		return from <= t && t < to
	case from > to:
		return t >= from || t < to
	default:
		return false
	}
}

// isLate reports whether a due moment is older than the 15-minute grace of
// P-16.5.
func isLate(now, at int64) bool {
	return now-at > int64(lateGrace/time.Millisecond)
}
