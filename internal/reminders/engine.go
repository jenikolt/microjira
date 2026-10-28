// Package reminders is the Reminder and Digest engine of A-10 and
// P-16.2–P-16.5: one loop every 30 seconds that plans the before and due
// Reminders of timed Deadlines, the one missed message of a restart and the
// daily Digest, and sends each through telegram.Service. The 1.1 s spacing of
// P-16.5 stays inside that service; this engine adds none.
package reminders

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db/store"
	"microjira/internal/planstore"
	"microjira/internal/telegram"
	"microjira/internal/tz"
)

// tickInterval is the period of the engine loop (A-6, A-10).
const tickInterval = 30 * time.Second

// Sender is the part of telegram.Service this engine talks to (A-10). Sendable
// is the global gate of the pass; Send waits for the 1.1 s spacing itself.
type Sender interface {
	Sendable(ctx context.Context) (bool, error)
	Send(ctx context.Context, out telegram.OutMessage) (telegram.SendResult, error)
}

var _ Sender = (*telegram.Service)(nil)

// Options are the dependencies of an Engine.
type Options struct {
	DB        *sql.DB
	Clock     clock.Clock
	Telegram  Sender
	Logger    *slog.Logger
	StartedAt time.Time
	Sleep     func(ctx context.Context, d time.Duration) error
}

// Engine is the one sender goroutine of A-10.
type Engine struct {
	db        *sql.DB // the transaction of the morning Plan draft (rule 0)
	q         *store.Queries
	clock     clock.Clock
	telegram  Sender
	logger    *slog.Logger
	startedAt time.Time
	sleep     func(ctx context.Context, d time.Duration) error
}

// New builds the engine. A nil Logger discards, a nil Clock reads the real time
// and a nil Sleep waits with a timer; Serve passes all three.
func New(options Options) *Engine {
	logger := options.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	clk := options.Clock
	if clk == nil {
		clk = clock.Real{}
	}

	sleep := options.Sleep
	if sleep == nil {
		sleep = defaultSleep
	}

	startedAt := options.StartedAt
	if startedAt.IsZero() {
		startedAt = clk.Now()
	}

	return &Engine{
		db:        options.DB,
		q:         store.New(options.DB),
		clock:     clk,
		telegram:  options.Telegram,
		logger:    logger,
		startedAt: startedAt,
		sleep:     sleep,
	}
}

// Run is the engine loop of A-6 and A-10: stale `sending` rows of a crashed
// process become `failed` and are never resent, then one pass runs at once and
// every 30 s. An error of a pass is logged, never fatal. Run returns when ctx
// ends.
func (e *Engine) Run(ctx context.Context) {
	if err := e.q.FailStaleSending(ctx, e.clock.Now().UnixMilli()); err != nil {
		e.logger.ErrorContext(ctx, "reminders: fail stale sending rows", "err", err)
	}

	e.tickLogged(ctx)

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.tickLogged(ctx)
		}
	}
}

// tickLogged runs one pass and logs its error, unless the pass failed only
// because the process is shutting down.
func (e *Engine) tickLogged(ctx context.Context) {
	if err := e.Tick(ctx); err != nil && ctx.Err() == nil {
		e.logger.ErrorContext(ctx, "reminders: pass", "err", err)
	}
}

// passPlan is what one planning pass found: the messages to send, the rows to
// record as skipped, and the moments the missed message lists.
type passPlan struct {
	jobs    []deliverJob
	skipped []store.InsertReminderLogParams
	missed  []missedReminder
}

// missedReminder is one late moment that fell into downtime, in moment order.
type missedReminder struct {
	At   int64
	Item telegram.ReminderItem
}

// Tick runs one pass of A-10: the morning Plan draft, the checks, the Reminder
// plan, the missed message, the Reminders by moment then Task id, and the
// Digest, in that order.
func (e *Engine) Tick(ctx context.Context) error {
	nowTime := e.clock.Now()
	now := nowTime.UnixMilli()

	settings, err := e.q.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(settings.TimeZone.String)
	if err != nil {
		return fmt.Errorf("owner time zone: %w", err)
	}

	today := tz.LocalToday(location, nowTime)

	// Rule 0: the morning Plan draft (P-25) sets no Bot condition, so it runs
	// before the checks of rule 1. Its error is logged and the pass goes on.
	if _, err := planstore.EnsureMorningDraft(ctx, e.db, location, nowTime); err != nil && ctx.Err() == nil {
		e.logger.ErrorContext(ctx, "reminders: morning plan draft", "err", err)
	}

	// Rule 1: notifications off or no usable Linked chat writes nothing.
	if settings.NotificationsEnabled == 0 {
		return nil
	}

	sendable, err := e.telegram.Sendable(ctx)
	if err != nil {
		return fmt.Errorf("check the bot: %w", err)
	}

	if !sendable {
		return nil
	}

	plan, err := e.plan(ctx, settings, now, today)
	if err != nil {
		return err
	}

	if err := e.recordSkipped(ctx, plan.skipped); err != nil {
		return err
	}

	if len(plan.missed) > 0 {
		if err := e.sendMissed(ctx, plan.missed, today, settings, location, now); err != nil {
			return err
		}
	}

	for _, job := range plan.jobs {
		if err := e.deliver(ctx, job, settings, location); err != nil {
			return err
		}
	}

	return e.sendDigest(ctx, settings, location, today, now)
}

// plannedMoment is one considered moment together with the Task it belongs to.
type plannedMoment struct {
	task   candidate
	moment moment
	// pair marks the two considered moments of one Task: its before moment is
	// recorded as skipped and its due moment is handled (rule 4).
	pair bool
}

// plan is rules 2–5 of Tick: the candidates, their considered moments, the pair
// rule, the late rule and the order Reminders go out in.
func (e *Engine) plan(ctx context.Context, settings store.Setting, now int64, today string) (*passPlan, error) {
	horizon := now + settings.ReminderLeadMinutes*minuteMillis

	rows, err := e.q.ListReminderCandidates(ctx, sql.NullInt64{Int64: horizon, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("list the reminder candidates: %w", err)
	}

	tasks := make([]candidate, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, candidateFromList(row))
	}

	sort.SliceStable(tasks, func(i, j int) bool { return tasks[i].TaskID < tasks[j].TaskID })

	plan := &passPlan{}
	planned := make([]plannedMoment, 0, len(tasks)*2)

	for _, task := range tasks {
		considered := make([]moment, 0, 2)

		for _, candidateMoment := range momentsFor(task, settings.ReminderLeadMinutes) {
			if candidateMoment.At > now {
				continue
			}

			// P-16.2: a moment that was already past when the Deadline was set
			// is never sent; a NULL deadline_set_at skips nothing.
			if task.HasDeadlineSet && candidateMoment.At <= task.DeadlineSetAt {
				continue
			}

			exists, err := e.q.ReminderKeyExists(ctx, candidateMoment.Key)
			if err != nil {
				return nil, fmt.Errorf("check the key %s: %w", candidateMoment.Key, err)
			}

			if exists != 0 {
				continue
			}

			considered = append(considered, candidateMoment)
		}

		// Rule 4: when both moments are due in one pass, the due message is
		// handled and the before one is only recorded as skipped.
		pair := len(considered) == 2

		for _, consideredMoment := range considered {
			planned = append(planned, plannedMoment{
				task:   task,
				moment: consideredMoment,
				pair:   pair,
			})
		}
	}

	sort.SliceStable(planned, func(i, j int) bool {
		if planned[i].moment.At != planned[j].moment.At {
			return planned[i].moment.At < planned[j].moment.At
		}

		if planned[i].moment.TaskID != planned[j].moment.TaskID {
			return planned[i].moment.TaskID < planned[j].moment.TaskID
		}

		return planned[i].moment.Kind < planned[j].moment.Kind
	})

	startedAt := e.startedAt.UnixMilli()

	for _, entry := range planned {
		piece := entry.moment

		if entry.pair && piece.Kind == kindBefore {
			plan.skipped = append(plan.skipped, skippedRow(piece, now))

			continue
		}

		if isLate(now, piece.At) {
			plan.skipped = append(plan.skipped, skippedRow(piece, now))

			// P-16.5: only a moment that was missed while the server was down
			// joins the one missed message; a late moment after the start is
			// skipped silently.
			if piece.At < startedAt {
				plan.missed = append(plan.missed, missedReminder{At: piece.At, Item: entry.task.item()})
			}

			continue
		}

		plan.jobs = append(plan.jobs, deliverJob{
			kind:       piece.Kind,
			taskID:     sql.NullInt64{Int64: piece.TaskID, Valid: true},
			key:        piece.Key,
			fireAt:     piece.At,
			deadlineAt: piece.DeadlineAt,
			out:        e.reminderMessage(ctx, entry.task, piece, settings, today),
		})
	}

	sort.SliceStable(plan.missed, func(i, j int) bool {
		if plan.missed[i].At != plan.missed[j].At {
			return plan.missed[i].At < plan.missed[j].At
		}

		return plan.missed[i].Item.TaskID < plan.missed[j].Item.TaskID
	})

	return plan, nil
}

// skippedRow is the row of a moment that is considered but not sent.
func skippedRow(piece moment, now int64) store.InsertReminderLogParams {
	return store.InsertReminderLogParams{
		TaskID:    sql.NullInt64{Int64: piece.TaskID, Valid: true},
		Kind:      piece.Kind,
		DedupeKey: piece.Key,
		FireAt:    piece.At,
		Status:    "skipped",
		Attempts:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// reminderMessage renders one Reminder of a Task (P-16.3) with the buttons of
// «Кнопки в напоминаниях» for its kind (P-26.3): `reminder_buttons_before` for
// a before Reminder, `reminder_buttons_due` for a due one. An id outside the
// eight is skipped and logged.
func (e *Engine) reminderMessage(ctx context.Context, task candidate, piece moment, settings store.Setting, today string) telegram.OutMessage {
	stored := settings.ReminderButtonsDue
	if piece.Kind == kindBefore {
		stored = settings.ReminderButtonsBefore
	}

	buttons, unknown := telegram.ParseReminderButtons(stored)
	if len(unknown) > 0 {
		e.logger.WarnContext(ctx, "reminders: unknown reminder buttons skipped", "kind", piece.Kind, "ids", unknown)
	}

	if piece.Kind == kindBefore {
		return telegram.RenderBefore(task.item(), buttons, settings.ReminderLeadMinutes, today, settings.PublicUrl.String)
	}

	return telegram.RenderDue(task.item(), buttons, today, settings.PublicUrl.String)
}

// recordSkipped writes the rows of the moments the pass did not send.
func (e *Engine) recordSkipped(ctx context.Context, rows []store.InsertReminderLogParams) error {
	for _, row := range rows {
		if _, err := e.q.InsertReminderLog(ctx, row); err != nil {
			return fmt.Errorf("insert the skipped row %s: %w", row.DedupeKey, err)
		}
	}

	return nil
}

// sendMissed sends the one message about the moments missed in downtime
// (P-16.5). Its key is the process start, so at most one goes out per start.
func (e *Engine) sendMissed(ctx context.Context, missed []missedReminder, today string, settings store.Setting, location *time.Location, now int64) error {
	key := fmt.Sprintf("missed:%d", e.startedAt.UnixMilli())

	exists, err := e.q.ReminderKeyExists(ctx, key)
	if err != nil {
		return fmt.Errorf("check the missed key: %w", err)
	}

	if exists != 0 {
		return nil
	}

	items := make([]telegram.ReminderItem, 0, len(missed))
	for _, entry := range missed {
		items = append(items, entry.Item)
	}

	return e.deliver(ctx, deliverJob{
		kind:   kindMissed,
		key:    key,
		fireAt: now,
		out:    telegram.RenderMissed(items, today),
	}, settings, location)
}

// planItems turns today's Day plan rows into the lines of the plan section: the
// Title and the Task id (P-16.2, phase C1).
func planItems(tasks []planstore.DayPlanTask) []telegram.ReminderItem {
	items := make([]telegram.ReminderItem, 0, len(tasks))

	for _, task := range tasks {
		items = append(items, telegram.ReminderItem{TaskID: task.ID, Title: task.Title})
	}

	return items
}

// draftPlanItems answers the lines of the section «Предлагаю на сегодня» (P-16.2
// (C2), P-25): the placed Tasks of today's Plan draft in draft order, read only
// while today's Day plan is empty (Completed Tasks count). None means the Digest
// keeps its plan section and its keyboard.
func (e *Engine) draftPlanItems(ctx context.Context, inputs planstore.Inputs) ([]telegram.ReminderItem, error) {
	dayPlan, err := e.q.ListDayPlanTasks(ctx, sql.NullString{String: inputs.Today, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("read today's Day plan rows: %w", err)
	}

	if len(dayPlan) > 0 {
		return nil, nil
	}

	draft, err := planstore.Draft(ctx, e.q, inputs, inputs.Today)
	if err != nil || draft == nil {
		return nil, err
	}

	items := make([]telegram.ReminderItem, 0, len(draft.Items))

	for _, item := range draft.Items {
		if item.Placed {
			items = append(items, telegram.ReminderItem{TaskID: item.ID, Title: item.Title})
		}
	}

	return items, nil
}

// sendDigest is rule 7 of Tick: the daily Digest at «Время дайджеста», at most
// once per local date, skipped when every section is empty (the plan section
// included, P-16.2) but still recorded as done. Today's Day plan is read through
// internal/planstore, so it has the order of getDayPlan.
func (e *Engine) sendDigest(ctx context.Context, settings store.Setting, location *time.Location, today string, now int64) error {
	if e.clock.Now().In(location).Format("15:04") < settings.DigestTime {
		return nil
	}

	if settings.LastDigestDate.Valid && settings.LastDigestDate.String == today {
		return nil
	}

	tomorrow := nextDate(today)

	rows, err := e.q.ListDigestTasks(ctx, sql.NullString{String: tomorrow, Valid: true})
	if err != nil {
		return fmt.Errorf("list the Digest Tasks: %w", err)
	}

	inputs, err := planstore.Load(ctx, e.q, location, e.clock.Now())
	if err != nil {
		return fmt.Errorf("load the planning inputs: %w", err)
	}

	plan, err := planstore.TodayPlan(ctx, e.q, inputs)
	if err != nil {
		return fmt.Errorf("read today's Day plan: %w", err)
	}

	data := telegram.DigestData{Plan: planItems(plan)}

	// P-16.2 (C2): today's Plan draft stands in place of an empty Day plan.
	suggested, err := e.draftPlanItems(ctx, inputs)
	if err != nil {
		return fmt.Errorf("read today's Plan draft: %w", err)
	}

	if len(suggested) > 0 {
		data.Plan, data.PlanIsDraft, data.DraftDate = suggested, true, today
	}

	// P-16.2 (D): the line «В плане есть конфликты» once the ended Conflicts
	// are deleted; it names no Task, Tag or date (ADR 0007).
	conflicts, err := planstore.CountActiveConflicts(ctx, e.db, location, e.clock.Now())
	if err != nil {
		return fmt.Errorf("count the Conflicts: %w", err)
	}

	data.Conflicts = conflicts > 0

	// The skip rule of P-16.2: the plan section and the Conflict line count as
	// sections.
	if len(rows) == 0 && len(data.Plan) == 0 && !data.Conflicts {
		return e.setLastDigestDate(ctx, today)
	}

	overdue, dueToday, dueTomorrow := digestSections(rows, now, today, tomorrow)
	data.Overdue, data.Today, data.Tomorrow = digestItems(overdue), digestItems(dueToday), digestItems(dueTomorrow)

	out := telegram.RenderDigest(data, today, settings.PublicUrl.String)

	fireAt, err := tz.DeadlineAt(today, settings.DigestTime, location)
	if err != nil {
		return fmt.Errorf("the Digest moment: %w", err)
	}

	key := kindDigest + ":" + today

	exists, err := e.q.ReminderKeyExists(ctx, key)
	if err != nil {
		return fmt.Errorf("check the Digest key: %w", err)
	}

	var sendErr error
	if exists == 0 {
		sendErr = e.deliver(ctx, deliverJob{
			kind:   kindDigest,
			key:    key,
			fireAt: fireAt.UnixMilli(),
			out:    out,
		}, settings, location)
	}

	// The task file: last_digest_date is written whatever the send answered, so
	// a failed Digest is never retried on the same local date (P-16.5).
	if err := e.setLastDigestDate(ctx, today); err != nil {
		return err
	}

	return sendErr
}

// setLastDigestDate records the local date of the last Digest of the Instance.
func (e *Engine) setLastDigestDate(ctx context.Context, today string) error {
	err := e.q.SetLastDigestDate(ctx, store.SetLastDigestDateParams{
		LastDigestDate: sql.NullString{String: today, Valid: true},
		UpdatedAt:      e.clock.Now().UnixMilli(),
	})
	if err != nil {
		return fmt.Errorf("set the last Digest date: %w", err)
	}

	return nil
}

// nextDate returns the local date after today. All arithmetic happens in UTC,
// which has no transitions.
func nextDate(today string) string {
	day, err := time.Parse(tz.LocalDateLayout, today)
	if err != nil {
		return today
	}

	return day.AddDate(0, 0, 1).Format(tz.LocalDateLayout)
}

// defaultSleep waits d or until ctx ends, whichever comes first (A-9).
func defaultSleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
