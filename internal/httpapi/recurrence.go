// recurrence.go holds the Recurrence of a Task (P-27, data-model.md 00013): the
// read of its task_recurrences row, the field checks of block P/1, the write of
// updateTask, the `month_day` capture of «Каждый месяц» and the one next copy a
// Task makes when it becomes Completed.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/oapi-codegen/nullable"

	"microjira/internal/apigen"
	"microjira/internal/attachments"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// The F-1 (a) range of N in «Через N дней после выполнения» (P-27).
const (
	recurrenceIntervalMin = 1
	recurrenceIntervalMax = 365
)

// Field names of the Recurrence checks (block P/1), as the validator names
// them: the JSON pointer joined with dots.
const (
	recurrenceWeekdaysField = "recurrence.weekdays"
	recurrenceIntervalField = "recurrence.intervalDays"
)

// taskRecurrence reads the Recurrence row of one Task; nil = none.
func taskRecurrence(ctx context.Context, q *store.Queries, taskID int64) (*store.TaskRecurrence, error) {
	row, err := q.GetTaskRecurrence(ctx, taskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &row, nil
}

// recurrenceOf maps a task_recurrences row to the Recurrence schema (A-7):
// nil is `null`, `weekdays` is ascending and `[]` for every kind but
// `weekdays`, `intervalDays` is `null` unless `after_completion`.
func recurrenceOf(row *store.TaskRecurrence) *apigen.Recurrence {
	if row == nil {
		return nil
	}

	rule := apigen.Recurrence{
		Kind:     apigen.RecurrenceKind(row.Kind),
		Weekdays: weekdayList(row.Weekdays.Int64),
	}

	if row.IntervalDays.Valid {
		interval := int32(row.IntervalDays.Int64)
		rule.IntervalDays = &interval
	}

	return &rule
}

// checkRecurrence adds the field errors of a non-null Recurrence a request
// carries (block P/1): weekdays on another kind than `weekdays` are
// `invalid_format`, none on `weekdays` `required`, a repeat `duplicate`; an
// `intervalDays` on another kind than `after_completion` is `invalid_format`,
// none on `after_completion` `required`. The validator already answers a
// weekday outside 1–7 and an interval outside 1–365; the range checks here keep
// the database CHECKs from ever answering a 500.
func checkRecurrence(rule apigen.Recurrence, fields map[string]apigen.FieldCode) {
	switch {
	case rule.Kind != apigen.RecurrenceKindWeekdays && len(rule.Weekdays) > 0:
		fields[recurrenceWeekdaysField] = apigen.FieldCodeInvalidFormat
	case rule.Kind == apigen.RecurrenceKindWeekdays && len(rule.Weekdays) == 0:
		fields[recurrenceWeekdaysField] = apigen.FieldCodeRequired
	default:
		seen := make(map[apigen.IsoWeekday]bool, len(rule.Weekdays))

		for _, day := range rule.Weekdays {
			switch {
			case day < isoMonday || day > isoSunday:
				fields[recurrenceWeekdaysField] = apigen.FieldCodeOutOfRange
			case seen[day]:
				fields[recurrenceWeekdaysField] = apigen.FieldCodeDuplicate
			}

			seen[day] = true
		}
	}

	switch {
	case rule.Kind != apigen.RecurrenceKindAfterCompletion && rule.IntervalDays != nil:
		fields[recurrenceIntervalField] = apigen.FieldCodeInvalidFormat
	case rule.Kind == apigen.RecurrenceKindAfterCompletion && rule.IntervalDays == nil:
		fields[recurrenceIntervalField] = apigen.FieldCodeRequired
	case rule.IntervalDays != nil && (*rule.IntervalDays < recurrenceIntervalMin || *rule.IntervalDays > recurrenceIntervalMax):
		fields[recurrenceIntervalField] = apigen.FieldCodeOutOfRange
	}
}

// recurrenceColumns maps a checked Recurrence to its columns: the kind, the
// weekday bitmask (NULL for every kind but `weekdays`) and the interval (NULL
// for every kind but `after_completion`).
func recurrenceColumns(rule apigen.Recurrence) (string, sql.NullInt64, sql.NullInt64) {
	var weekdays, interval sql.NullInt64

	if rule.Kind == apigen.RecurrenceKindWeekdays {
		weekdays = sql.NullInt64{Int64: weekdayMask(rule.Weekdays), Valid: true}
	}

	if rule.Kind == apigen.RecurrenceKindAfterCompletion && rule.IntervalDays != nil {
		interval = sql.NullInt64{Int64: int64(*rule.IntervalDays), Valid: true}
	}

	return string(rule.Kind), weekdays, interval
}

// recurrenceChanged reports whether the Recurrence a PATCH carries differs
// from the stored row (nil = none): a rule that differs in kind, weekdays or
// interval, or `null` over a stored row. An absent field changes nothing.
func recurrenceChanged(value nullable.Nullable[apigen.Recurrence], stored *store.TaskRecurrence) bool {
	if !value.IsSpecified() {
		return false
	}

	if value.IsNull() {
		return stored != nil
	}

	if stored == nil {
		return true
	}

	kind, weekdays, interval := recurrenceColumns(value.MustGet())

	return kind != stored.Kind || weekdays != stored.Weekdays || interval != stored.IntervalDays
}

// writeRecurrence applies the Recurrence of one updateTask request inside its
// transaction, after the checks: a changed rule is upserted, `null` deletes
// the stored row (`recurrence_copied_at` stays), an equal rule writes nothing.
// deadlineDate is the Deadline date the request leaves. A new `monthly` rule
// (no row, or another kind before) takes its day, NULL without a Deadline; a
// stored `monthly` row without a day takes it once a Deadline is there (P-27).
func writeRecurrence(
	ctx context.Context,
	q *store.Queries,
	taskID int64,
	value nullable.Nullable[apigen.Recurrence],
	stored *store.TaskRecurrence,
	deadlineDate sql.NullString,
	now int64,
) error {
	if !recurrenceChanged(value, stored) {
		return captureMonthDay(ctx, q, stored, deadlineDate, now)
	}

	if value.IsNull() {
		return q.DeleteTaskRecurrence(ctx, taskID)
	}

	kind, weekdays, interval := recurrenceColumns(value.MustGet())

	var monthDay sql.NullInt64

	if kind == string(apigen.RecurrenceKindMonthly) {
		day, err := dayOfDate(deadlineDate)
		if err != nil {
			return err
		}

		monthDay = day
	}

	return q.UpsertTaskRecurrence(ctx, store.UpsertTaskRecurrenceParams{
		TaskID:       taskID,
		Kind:         kind,
		Weekdays:     weekdays,
		IntervalDays: interval,
		MonthDay:     monthDay,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

// captureMonthDay gives a stored `monthly` row without a day number the day of
// deadlineDate (P-27 «Каждый месяц»: the first Deadline set after the
// Recurrence). Any other row, a row that has its day and a missing Deadline
// write nothing; a later Deadline change never moves the day.
func captureMonthDay(ctx context.Context, q *store.Queries, stored *store.TaskRecurrence, deadlineDate sql.NullString, now int64) error {
	if stored == nil || stored.Kind != string(apigen.RecurrenceKindMonthly) || stored.MonthDay.Valid || !deadlineDate.Valid {
		return nil
	}

	day, err := dayOfDate(deadlineDate)
	if err != nil {
		return err
	}

	return q.SetRecurrenceMonthDay(ctx, store.SetRecurrenceMonthDayParams{
		MonthDay:  day,
		UpdatedAt: now,
		TaskID:    stored.TaskID,
	})
}

// dayOfDate is the day number of a local `YYYY-MM-DD` date; NULL stays NULL.
func dayOfDate(date sql.NullString) (sql.NullInt64, error) {
	if !date.Valid {
		return sql.NullInt64{}, nil
	}

	parsed, err := time.Parse(tz.LocalDateLayout, date.String)
	if err != nil {
		return sql.NullInt64{}, err
	}

	return sql.NullInt64{Int64: int64(parsed.Day()), Valid: true}, nil
}

// projectRecurrenceSet answers the ids of the Tasks of one Project that have
// a Recurrence, from one query per Board (Card.hasRecurrence).
func projectRecurrenceSet(ctx context.Context, q *store.Queries, projectID int64) (map[int64]bool, error) {
	ids, err := q.ListProjectRecurrenceTaskIDs(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set := make(map[int64]bool, len(ids))

	for _, id := range ids {
		set[id] = true
	}

	return set, nil
}

// errNoAttachmentStore reports a copy with Attachments on a Server built
// without the storage of A-12; the completion rolls back.
var errNoAttachmentStore = errors.New("recurrence copy: no attachment store")

// recurrenceCopies is what one completing transaction needs for the copies of
// P-27: the Attachment storage, the Owner time zone the caller read before the
// transaction (A-9), and the Tasks the copies created, so the caller can
// remove their files when the transaction rolls back.
type recurrenceCopies struct {
	files   *attachments.Store
	loc     *time.Location
	created []int64
}

// newRecurrenceCopies reads the Owner time zone before a completing
// transaction (A-9) and answers the copies of that transaction.
func (s *Server) newRecurrenceCopies(ctx context.Context) (*recurrenceCopies, error) {
	loc, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, err
	}

	return &recurrenceCopies{files: s.attachments, loc: loc}, nil
}

// spawn makes the one copy of a Task that has just become Completed at
// completedAt (spawnRecurrenceCopy) and remembers the Task it created.
func (c *recurrenceCopies) spawn(ctx context.Context, q *store.Queries, taskID, completedAt, excludeColumnID int64) error {
	id, err := spawnRecurrenceCopy(ctx, q, c.files, taskID, completedAt, excludeColumnID, c.loc)
	if id != 0 {
		c.created = append(c.created, id)
	}

	return err
}

// discard removes the Attachment files of every copy after the transaction
// that created them rolled back (the seed precedent): the rows are gone, and a
// later Task may get the same id.
func (c *recurrenceCopies) discard() {
	if c == nil || c.files == nil {
		return
	}

	for _, id := range c.created {
		c.files.RemoveTaskDir(id)
	}

	c.created = nil
}

// spawnRecurrenceCopy makes the one next copy of a Task that has just become
// Completed (P-27), inside the transaction of the completing write, and
// answers its id; 0 with a nil error when the Task has no Recurrence or made
// its copy already. The copy carries the Title, the Description with every
// Checklist item unchecked and its images pointing at the copied Attachments,
// the next Deadline (the time kept), the Estimate, Muted, the Importance, the
// Tags, the Recurrence and the Attachments; not the Time entries and not the
// Plan date. It goes to the end of the Pool column of the Project, else of its
// Column at Position 0, never into excludeColumnID (the source of a running
// deleteColumn). In a Final column it is created Completed and makes no copy
// itself. The source gets `recurrence_copied_at` without a `version` bump.
// Every local date is in loc (A-9).
func spawnRecurrenceCopy(
	ctx context.Context,
	q *store.Queries,
	files *attachments.Store,
	taskID, completedAt, excludeColumnID int64,
	loc *time.Location,
) (int64, error) {
	row, err := q.GetTask(ctx, taskID)
	if err != nil {
		return 0, err
	}

	rule, err := taskRecurrence(ctx, q, taskID)
	if err != nil || rule == nil || row.RecurrenceCopiedAt.Valid {
		return 0, err
	}

	deadline, err := nextDeadline(row, rule, completedAt, loc)
	if err != nil {
		return 0, err
	}

	target, err := recurrenceTarget(ctx, q, row.ProjectID, excludeColumnID)
	if err != nil {
		return 0, err
	}

	// The end of the target counts its Archived Tasks too (P-13).
	position, err := q.CountColumnTasks(ctx, target.ID)
	if err != nil {
		return 0, err
	}

	var completed sql.NullInt64
	if target.IsFinal != 0 {
		completed = sql.NullInt64{Int64: completedAt, Valid: true}
	}

	description := markdown.UncheckAll(row.Description)
	total, done := markdown.CountChecklist(description)

	id, err := q.InsertRecurrenceCopy(ctx, store.InsertRecurrenceCopyParams{
		ProjectID:       row.ProjectID,
		ColumnID:        target.ID,
		Position:        position,
		Title:           row.Title,
		Description:     description,
		SearchText:      markdown.SearchText(row.Title, description),
		DeadlineDate:    deadline.date,
		DeadlineTime:    deadline.time,
		DeadlineAt:      deadline.at,
		DeadlineSetAt:   deadline.setAt,
		EstimateMinutes: row.EstimateMinutes,
		Muted:           row.Muted,
		ChecklistTotal:  int64(total),
		ChecklistDone:   int64(done),
		CompletedAt:     completed,
		Importance:      row.Importance,
		CreatedAt:       completedAt,
		UpdatedAt:       completedAt,
	})
	if err != nil {
		return 0, err
	}

	if err := copyTaskTags(ctx, q, taskID, id); err != nil {
		return id, err
	}

	if err := q.UpsertTaskRecurrence(ctx, store.UpsertTaskRecurrenceParams{
		TaskID:       id,
		Kind:         rule.Kind,
		Weekdays:     rule.Weekdays,
		IntervalDays: rule.IntervalDays,
		MonthDay:     rule.MonthDay,
		CreatedAt:    completedAt,
		UpdatedAt:    completedAt,
	}); err != nil {
		return id, err
	}

	newIDs, err := copyAttachments(ctx, q, files, taskID, id, completedAt)
	if err != nil {
		return id, err
	}

	// The image links point at the copies (P-27); a copy without one keeps the
	// Description it was inserted with.
	if linked := markdown.ReplaceAttachmentIDs(description, newIDs); linked != description {
		total, done := markdown.CountChecklist(linked)

		if err := q.SetCopiedDescription(ctx, store.SetCopiedDescriptionParams{
			Description:    linked,
			SearchText:     markdown.SearchText(row.Title, linked),
			ChecklistTotal: int64(total),
			ChecklistDone:  int64(done),
			ID:             id,
		}); err != nil {
			return id, err
		}
	}

	return id, q.SetRecurrenceCopied(ctx, store.SetRecurrenceCopiedParams{
		RecurrenceCopiedAt: sql.NullInt64{Int64: completedAt, Valid: true},
		ID:                 taskID,
	})
}

// copyDeadline is the Deadline of a copy: all NULL without one.
type copyDeadline struct {
	date, time sql.NullString
	at, setAt  sql.NullInt64
}

// nextDeadline is the Deadline of the copy of row (P-27): none without a
// Deadline; else the date of planning.NextDeadlineDate, the time of row, the
// moment of tz.DeadlineAt in loc and `deadline_set_at = completedAt`.
func nextDeadline(row store.Task, rule *store.TaskRecurrence, completedAt int64, loc *time.Location) (copyDeadline, error) {
	if !row.DeadlineDate.Valid {
		return copyDeadline{}, nil
	}

	completed := time.UnixMilli(completedAt)
	localCompleted := completed.In(loc).Format(tz.LocalDateLayout)

	date := planning.NextDeadlineDate(planning.Recurrence{
		Kind:         rule.Kind,
		Weekdays:     uint8(rule.Weekdays.Int64),
		IntervalDays: int(rule.IntervalDays.Int64),
		MonthDay:     int(rule.MonthDay.Int64),
	}, row.DeadlineDate.String, localCompleted, tz.LocalToday(loc, completed))
	if date == "" {
		return copyDeadline{}, fmt.Errorf("recurrence copy of task %d: no next Deadline after %s", row.ID, row.DeadlineDate.String)
	}

	moment, err := tz.DeadlineAt(date, row.DeadlineTime.String, loc)
	if err != nil {
		return copyDeadline{}, err
	}

	return copyDeadline{
		date:  sql.NullString{String: date, Valid: true},
		time:  row.DeadlineTime,
		at:    sql.NullInt64{Int64: moment.UnixMilli(), Valid: true},
		setAt: sql.NullInt64{Int64: completedAt, Valid: true},
	}, nil
}

// recurrenceTarget is the Column a copy goes to (P-27): the Pool column of the
// Project, else its first Column by Position; when that one is
// excludeColumnID, the first other Column by Position. Without that rule a
// copy would land in the Column deleteColumn removes, whose `tasks.column_id`
// has no cascade.
func recurrenceTarget(ctx context.Context, q *store.Queries, projectID, excludeColumnID int64) (store.Column, error) {
	columns, err := q.ListColumnsByProject(ctx, projectID)
	if err != nil {
		return store.Column{}, err
	}

	for _, column := range columns {
		if column.IsPool != 0 && column.ID != excludeColumnID {
			return column, nil
		}
	}

	for _, column := range columns {
		if column.ID != excludeColumnID {
			return column, nil
		}
	}

	return store.Column{}, fmt.Errorf("recurrence copy: project %d has no column", projectID)
}

// copyTaskTags gives the copy the Tags of its source (P-27).
func copyTaskTags(ctx context.Context, q *store.Queries, sourceID, copyID int64) error {
	tags, err := q.ListTaskTagIDs(ctx, sourceID)
	if err != nil {
		return err
	}

	for _, tag := range tags {
		if err := q.InsertTaskTag(ctx, store.InsertTaskTagParams{TaskID: copyID, TagID: tag.TagID}); err != nil {
			return err
		}
	}

	return nil
}

// copyAttachments copies every Attachment of the source, oldest first: a row
// with the same name, type, size and dimensions, then its file (A-12). It
// answers the old id to new id map of the image links. A failed file copy
// fails the completion, so there is never a half copy.
func copyAttachments(
	ctx context.Context,
	q *store.Queries,
	files *attachments.Store,
	sourceID, copyID, completedAt int64,
) (map[int64]int64, error) {
	rows, err := q.ListAttachmentsByTask(ctx, sourceID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	if files == nil {
		return nil, errNoAttachmentStore
	}

	ids := make(map[int64]int64, len(rows))

	for _, row := range rows {
		created, err := q.InsertAttachment(ctx, store.InsertAttachmentParams{
			TaskID:      copyID,
			FileName:    row.FileName,
			ContentType: row.ContentType,
			Ext:         row.Ext,
			SizeBytes:   row.SizeBytes,
			Width:       row.Width,
			Height:      row.Height,
			CreatedAt:   completedAt,
		})
		if err != nil {
			return nil, err
		}

		if err := files.CopyFile(sourceID, row.ID, copyID, created.ID, row.Ext); err != nil {
			return nil, err
		}

		ids[row.ID] = created.ID
	}

	return ids, nil
}
