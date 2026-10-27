// today.go answers the two lists of the `/today` reply (P-26.2) with the very
// selection of the Digest: today's Day plan of its section «План на сегодня»
// and the Due today Tasks of its section «Сегодня».
package reminders

import (
	"context"
	"database/sql"
	"fmt"

	"microjira/internal/planstore"
	"microjira/internal/telegram"
	"microjira/internal/tz"
)

var _ telegram.TodaySource = (*Engine)(nil)

// TodayLists answers today's Day plan without its Completed Tasks, in Day plan
// order, and the Due today Tasks, timed first by time and then date-only, with
// the Owner's local date (P-26.2, P-16.2). A Task whose Deadline moment has
// passed is Overdue, not Due today, as in the Digest. It reads no
// «Уведомления» flag: `/today` is an answer (P-26).
func (e *Engine) TodayLists(ctx context.Context) (plan, dueToday []telegram.ReminderItem, today string, err error) {
	settings, err := e.q.GetSettings(ctx)
	if err != nil {
		return nil, nil, "", fmt.Errorf("read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(settings.TimeZone.String)
	if err != nil {
		return nil, nil, "", fmt.Errorf("owner time zone: %w", err)
	}

	now := e.clock.Now()
	today = tz.LocalToday(location, now)
	tomorrow := nextDate(today)

	rows, err := e.q.ListDigestTasks(ctx, sql.NullString{String: tomorrow, Valid: true})
	if err != nil {
		return nil, nil, "", fmt.Errorf("list the Digest Tasks: %w", err)
	}

	_, dueRows, _ := digestSections(rows, now.UnixMilli(), today, tomorrow)

	inputs, err := planstore.Load(ctx, e.q, location, now)
	if err != nil {
		return nil, nil, "", fmt.Errorf("load the planning inputs: %w", err)
	}

	planned, err := planstore.TodayPlan(ctx, e.q, inputs)
	if err != nil {
		return nil, nil, "", fmt.Errorf("read today's Day plan: %w", err)
	}

	return planItems(planned), digestItems(dueRows), today, nil
}
