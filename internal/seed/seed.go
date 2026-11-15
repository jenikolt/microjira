// Package seed writes the demo dataset of docs/spec/seed.md into an empty
// database: the `microjira seed` command of P-22 and the derived-value test of
// 028. Every value lives in data.go; the derived columns come from the shared
// helpers (internal/tz, internal/markdown), so a seeded Instance looks exactly
// like one the app wrote.
package seed

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
	"microjira/internal/tz"
)

// ErrNotEmpty reports that the database already holds a Project; P-22 lets the
// command write into an empty database only.
var ErrNotEmpty = errors.New("seed: the database already has projects")

// defaultTimeZone is the Owner time zone seed.md writes when none is stored.
const defaultTimeZone = "Europe/Moscow"

// createdHoursAgo is the seed.md rule `createdAt` = now − 240 h for every
// Project, Column and Task.
const createdHoursAgo = 240

// agentTokenBytes is the length of a seeded Agent token value: 32 random bytes
// whose SHA-256 the table stores (P-30, A-8).
const agentTokenBytes = 32

// Summary counts what one Run wrote.
type Summary struct {
	Projects    int
	Columns     int
	Tasks       int
	TimeEntries int
	Attachments int
}

// Run writes the dataset of seed.md into an empty database (P-22) in one
// transaction, and its six PNG images under `attachments/<taskId>/<id>.png` of
// root. A database that holds a Project stops it with ErrNotEmpty, and then
// nothing changes. A failed run removes the Attachment files it wrote.
func Run(ctx context.Context, db *sql.DB, root *os.Root, clk clock.Clock) (Summary, error) {
	now := clk.Now()

	images, err := datasetImages()
	if err != nil {
		return Summary{}, err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Summary{}, fmt.Errorf("seed: begin: %w", err)
	}

	// Commit ends the transaction; every other path rolls it back. The failures
	// after the transaction roll back explicitly, before they remove the files.
	defer func() { _ = tx.Rollback() }()

	queries := store.New(db).WithTx(tx)

	count, err := queries.SeedCountProjects(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("seed: count projects: %w", err)
	}

	if count > 0 {
		return Summary{}, ErrNotEmpty
	}

	location, err := seedSettings(ctx, queries, now)
	if err != nil {
		return Summary{}, err
	}

	summary, dirs, err := writeDataset(ctx, queries, root, now, location, images)
	if err != nil {
		_ = tx.Rollback()
		removeTaskDirs(root, dirs)

		return Summary{}, err
	}

	if err := tx.Commit(); err != nil {
		removeTaskDirs(root, dirs)

		return Summary{}, fmt.Errorf("seed: commit: %w", err)
	}

	return summary, nil
}

// datasetImages draws every image of the dataset once, by file name.
func datasetImages() (map[string][]byte, error) {
	images := make(map[string][]byte)

	for _, project := range dataset {
		for _, task := range project.Tasks {
			for _, image := range task.Images {
				if _, ok := images[image.Name]; ok {
					continue
				}

				data, err := gradientPNG(image.Top, image.Bottom)
				if err != nil {
					return nil, fmt.Errorf("seed: image %s: %w", image.Name, err)
				}

				images[image.Name] = data
			}
		}
	}

	return images, nil
}

// seedSettings keeps the stored Owner time zone or writes Europe/Moscow, then
// writes the P-16 defaults of seed.md and the Day capacity of 4 ч (phase C1);
// the public URL stays untouched. It
// answers the location every dataset date is built in.
func seedSettings(ctx context.Context, queries *store.Queries, now time.Time) (*time.Location, error) {
	stored, err := queries.SeedGetTimeZone(ctx)
	if err != nil {
		return nil, fmt.Errorf("seed: read the time zone: %w", err)
	}

	zone := defaultTimeZone
	if stored.Valid && strings.TrimSpace(stored.String) != "" {
		zone = stored.String
	}

	location, err := tz.LoadOwnerLocation(zone)
	if err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}

	if err := queries.SeedUpdateSettings(ctx, store.SeedUpdateSettingsParams{
		TimeZone:  sql.NullString{String: zone, Valid: true},
		UpdatedAt: now.UnixMilli(),
	}); err != nil {
		return nil, fmt.Errorf("seed: update the settings: %w", err)
	}

	return location, nil
}

// writeDataset inserts the Projects, Columns, Tasks, Time entries and
// Attachments of the dataset in seed.md order. It answers the Summary and the
// Task ids whose Attachment directory it created, which the caller removes when
// the transaction fails.
func writeDataset(ctx context.Context, queries *store.Queries, root *os.Root, now time.Time, location *time.Location, images map[string][]byte) (Summary, []int64, error) {
	createdAt := hoursAgo(now, createdHoursAgo)

	summary := Summary{}
	var dirs []int64

	tagIDs, err := insertTags(ctx, queries, createdAt)
	if err != nil {
		return Summary{}, dirs, err
	}

	if err := insertDayRules(ctx, queries, tagIDs, now, location, createdAt); err != nil {
		return Summary{}, dirs, err
	}

	if err := insertAgentTokens(ctx, queries, now); err != nil {
		return Summary{}, dirs, err
	}

	for projectIndex, project := range dataset {
		projectID, err := queries.SeedInsertProject(ctx, store.SeedInsertProjectParams{
			Name:      project.Name,
			NameKey:   nameKey(project.Name),
			Color:     project.Color,
			Position:  int64(projectIndex),
			CreatedAt: createdAt,
			UpdatedAt: createdAt,
		})
		if err != nil {
			return Summary{}, dirs, fmt.Errorf("seed: project %q: %w", project.Name, err)
		}

		summary.Projects++

		columnIDs := make(map[string]int64, len(project.Columns))

		for columnIndex, column := range project.Columns {
			columnID, err := queries.SeedInsertColumn(ctx, store.SeedInsertColumnParams{
				ProjectID: projectID,
				Name:      column.Name,
				NameKey:   nameKey(column.Name),
				IsFinal:   boolInt(column.Final),
				FinalKind: finalKind(column),
				IsPool:    boolInt(column.Pool),
				Position:  int64(columnIndex),
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			})
			if err != nil {
				return Summary{}, dirs, fmt.Errorf("seed: column %q: %w", column.Name, err)
			}

			columnIDs[column.Name] = columnID
			summary.Columns++
		}

		positions := make(map[string]int, len(project.Columns))

		for _, task := range project.Tasks {
			columnID, ok := columnIDs[task.Column]
			if !ok {
				return Summary{}, dirs, fmt.Errorf("seed: task %q: the dataset has no Column %q", task.Title, task.Column)
			}

			taskID, err := insertTask(ctx, queries, projectID, columnID, positions[task.Column], task, now, location, createdAt)
			if err != nil {
				return Summary{}, dirs, err
			}

			positions[task.Column]++
			summary.Tasks++

			if err := setTaskPlanning(ctx, queries, taskID, task, tagIDs); err != nil {
				return Summary{}, dirs, err
			}

			if err := setPlanDate(ctx, queries, taskID, task, now, location); err != nil {
				return Summary{}, dirs, err
			}

			if err := insertRecurrence(ctx, queries, taskID, task, now, location, createdAt); err != nil {
				return Summary{}, dirs, err
			}

			for _, entry := range task.Entries {
				if err := queries.SeedInsertTimeEntry(ctx, store.SeedInsertTimeEntryParams{
					TaskID:    taskID,
					WorkDate:  localDate(now, location, entry.Days),
					Minutes:   int64(entry.Minutes),
					Note:      entry.Note,
					CreatedAt: now.UnixMilli(),
					UpdatedAt: now.UnixMilli(),
				}); err != nil {
					return Summary{}, dirs, fmt.Errorf("seed: time entry of %q: %w", task.Title, err)
				}

				summary.TimeEntries++
			}

			attachments, wrote, err := insertAttachments(ctx, queries, root, taskID, task, images, now)
			if wrote {
				dirs = append(dirs, taskID)
			}

			if err != nil {
				return Summary{}, dirs, err
			}

			summary.Attachments += len(attachments)

			if err := setDescription(ctx, queries, taskID, task, attachments); err != nil {
				return Summary{}, dirs, err
			}
		}
	}

	return summary, dirs, nil
}

// insertTask writes one Task with the derived columns of seed.md and answers its
// id.
func insertTask(ctx context.Context, queries *store.Queries, projectID, columnID int64, position int, task taskSpec, now time.Time, location *time.Location, createdAt int64) (int64, error) {
	params := store.SeedInsertTaskParams{
		ProjectID:  projectID,
		ColumnID:   columnID,
		Position:   int64(position),
		Title:      task.Title,
		SearchText: markdown.SearchText(task.Title, ""),
		// 0 means "not set" in the dataset (the "—" cell of seed.md).
		EstimateMinutes: nullableInt(task.Estimate),
		Muted:           boolInt(task.Muted),
		CompletedAt:     nullableHoursAgo(now, task.CompletedHoursAgo),
		ArchivedAt:      nullableHoursAgo(now, task.ArchivedHoursAgo),
		CreatedAt:       createdAt,
	}

	if task.DeadlineDays != nil {
		date := localDate(now, location, *task.DeadlineDays)

		moment, err := tz.DeadlineAt(date, task.DeadlineTime, location)
		if err != nil {
			return 0, fmt.Errorf("seed: the deadline of %q: %w", task.Title, err)
		}

		params.DeadlineDate = sql.NullString{String: date, Valid: true}
		params.DeadlineAt = sql.NullInt64{Int64: moment.UnixMilli(), Valid: true}
		// A Deadline set now never fires the reminder of a past moment (P-16.2).
		params.DeadlineSetAt = sql.NullInt64{Int64: now.UnixMilli(), Valid: true}

		if task.DeadlineTime != "" {
			params.DeadlineTime = sql.NullString{String: task.DeadlineTime, Valid: true}
		}
	}

	params.UpdatedAt = latestStamp(params.CreatedAt, params.CompletedAt, params.ArchivedAt)

	taskID, err := queries.SeedInsertTask(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("seed: task %q: %w", task.Title, err)
	}

	return taskID, nil
}

// insertTags writes the Tags of seed.md "Tags (phase B)" in its order, then
// their incompatible pairs (date Tag → Task Tags, P-23), and answers the Tag id
// of every name. seed.md gives Tags no stamp, so they take the `createdAt` of
// the Projects and Columns.
func insertTags(ctx context.Context, queries *store.Queries, createdAt int64) (map[string]int64, error) {
	ids := make(map[string]int64, len(tags))

	for _, tag := range tags {
		id, err := queries.SeedInsertTag(ctx, store.SeedInsertTagParams{
			Name:              tag.Name,
			NameKey:           nameKey(tag.Name),
			DefaultImportance: nullableString(tag.Default),
			CreatedAt:         createdAt,
			UpdatedAt:         createdAt,
		})
		if err != nil {
			return nil, fmt.Errorf("seed: tag %q: %w", tag.Name, err)
		}

		ids[tag.Name] = id
	}

	for _, tag := range tags {
		for _, name := range tag.Incompatible {
			other, ok := ids[name]
			if !ok {
				return nil, fmt.Errorf("seed: tag %q: the dataset has no Tag %q", tag.Name, name)
			}

			if err := queries.SeedInsertTagIncompatibility(ctx, store.SeedInsertTagIncompatibilityParams{
				TagID:             ids[tag.Name],
				IncompatibleTagID: other,
			}); err != nil {
				return nil, fmt.Errorf("seed: the incompatible tag %q of %q: %w", name, tag.Name, err)
			}
		}
	}

	return ids, nil
}

// setTaskPlanning writes the Tags and the Importance of one Task (seed.md
// "Tasks (phases B, C1, P)"). Neither write touches `version` or `updated_at`
// (seed.md "Time base").
func setTaskPlanning(ctx context.Context, queries *store.Queries, taskID int64, task taskSpec, tagIDs map[string]int64) error {
	for _, name := range task.Tags {
		tagID, ok := tagIDs[name]
		if !ok {
			return fmt.Errorf("seed: task %q: the dataset has no Tag %q", task.Title, name)
		}

		if err := queries.SeedInsertTaskTag(ctx, store.SeedInsertTaskTagParams{TaskID: taskID, TagID: tagID}); err != nil {
			return fmt.Errorf("seed: the tag %q of %q: %w", name, task.Title, err)
		}
	}

	if task.Importance == "" {
		return nil
	}

	if err := queries.SeedSetTaskImportance(ctx, store.SeedSetTaskImportanceParams{
		Importance: nullableString(task.Importance),
		ID:         taskID,
	}); err != nil {
		return fmt.Errorf("seed: the importance of %q: %w", task.Title, err)
	}

	return nil
}

// setPlanDate writes the Plan date `D+n` of one Task (seed.md "Tasks (phases
// B, C1, P)"), the past date D-1 included: the command writes it directly. The
// write touches neither `version` nor `updated_at` (seed.md "Time base").
func setPlanDate(ctx context.Context, queries *store.Queries, taskID int64, task taskSpec, now time.Time, location *time.Location) error {
	if task.PlanDays == nil {
		return nil
	}

	if err := queries.SeedSetTaskPlanDate(ctx, store.SeedSetTaskPlanDateParams{
		PlanDate: sql.NullString{String: localDate(now, location, *task.PlanDays), Valid: true},
		ID:       taskID,
	}); err != nil {
		return fmt.Errorf("seed: the plan date of %q: %w", task.Title, err)
	}

	return nil
}

// insertRecurrence writes the Recurrence of one Task (seed.md "Tasks (phases
// B, C1, P)", P-27): `monthly` keeps the day of the Task's Deadline date as
// its `month_day`, NULL without a Deadline. seed.md gives it no stamp, so it
// takes the `createdAt` of the Projects and Columns; `version` and
// `updated_at` of the Task stay (seed.md "Time base").
func insertRecurrence(ctx context.Context, queries *store.Queries, taskID int64, task taskSpec, now time.Time, location *time.Location, createdAt int64) error {
	if task.Recurrence == "" {
		return nil
	}

	var monthDay sql.NullInt64

	if task.Recurrence == recurrenceMonthly && task.DeadlineDays != nil {
		date, err := time.Parse(tz.LocalDateLayout, localDate(now, location, *task.DeadlineDays))
		if err != nil {
			return fmt.Errorf("seed: the recurrence of %q: %w", task.Title, err)
		}

		monthDay = sql.NullInt64{Int64: int64(date.Day()), Valid: true}
	}

	if err := queries.SeedInsertTaskRecurrence(ctx, store.SeedInsertTaskRecurrenceParams{
		TaskID:    taskID,
		Kind:      task.Recurrence,
		MonthDay:  monthDay,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}); err != nil {
		return fmt.Errorf("seed: the recurrence of %q: %w", task.Title, err)
	}

	return nil
}

// insertDayRules writes the Day rules of seed.md "Day rules (phase C1)" in
// creation order; the date range moves with now. seed.md gives Day rules no
// stamp, so they take the `createdAt` of the Projects and Columns.
func insertDayRules(ctx context.Context, queries *store.Queries, tagIDs map[string]int64, now time.Time, location *time.Location, createdAt int64) error {
	for _, rule := range dayRules {
		tagID, ok := tagIDs[rule.Tag]
		if !ok {
			return fmt.Errorf("seed: day rule: the dataset has no Tag %q", rule.Tag)
		}

		params := store.SeedInsertDayRuleParams{
			TagID:     tagID,
			Weekdays:  rule.Weekdays,
			CreatedAt: createdAt,
			UpdatedAt: createdAt,
		}

		if rule.StartDays != nil {
			params.StartDate = sql.NullString{String: localDate(now, location, *rule.StartDays), Valid: true}
		}

		if rule.EndDays != nil {
			params.EndDate = sql.NullString{String: localDate(now, location, *rule.EndDays), Valid: true}
		}

		if rule.Capacity != nil {
			params.CapacityMinutes = sql.NullInt64{Int64: int64(*rule.Capacity), Valid: true}
		}

		if err := queries.SeedInsertDayRule(ctx, params); err != nil {
			return fmt.Errorf("seed: the day rule of %q: %w", rule.Tag, err)
		}
	}

	return nil
}

// insertAgentTokens writes the two Agent tokens of seed.md "Agent tokens"
// (phase M): each value is 32 fresh random bytes and only its SHA-256 is
// stored, so the seeded tokens open nothing. The values are discarded here and
// never printed or logged (P-30, A-8).
func insertAgentTokens(ctx context.Context, queries *store.Queries, now time.Time) error {
	for _, spec := range agentTokens {
		token := make([]byte, agentTokenBytes)
		if _, err := rand.Read(token); err != nil {
			return fmt.Errorf("seed: Agent token %q: %w", spec.Name, err)
		}

		hash := sha256.Sum256(token)

		if _, err := queries.InsertAgentToken(ctx, store.InsertAgentTokenParams{
			Name:       spec.Name,
			NameKey:    nameKey(spec.Name),
			TokenHash:  hash[:],
			CreatedAt:  hoursAgo(now, spec.CreatedHoursAgo),
			LastUsedAt: nullableMinutesAgo(now, spec.LastUsedMinutesAgo),
		}); err != nil {
			return fmt.Errorf("seed: Agent token %q: %w", spec.Name, err)
		}
	}

	return nil
}

// nullableString is a dataset text whose "" means "not set".
func nullableString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}

	return sql.NullString{String: value, Valid: true}
}

// insertAttachments inserts the Attachment rows of one Task in seed.md order and
// writes their PNG files. `wrote` reports whether it created the Task directory,
// which the caller removes when the transaction fails. The answer maps every
// file name to its Attachment id.
func insertAttachments(ctx context.Context, queries *store.Queries, root *os.Root, taskID int64, task taskSpec, images map[string][]byte, now time.Time) (map[string]int64, bool, error) {
	if len(task.Images) == 0 {
		return nil, false, nil
	}

	if err := root.MkdirAll(attachmentDir(taskID), 0o700); err != nil {
		return nil, false, fmt.Errorf("seed: the attachments of %q: %w", task.Title, err)
	}

	ids := make(map[string]int64, len(task.Images))

	for _, image := range task.Images {
		id, err := queries.SeedInsertAttachment(ctx, store.SeedInsertAttachmentParams{
			TaskID:    taskID,
			FileName:  image.Name,
			SizeBytes: int64(len(images[image.Name])),
			CreatedAt: now.UnixMilli(),
		})
		if err != nil {
			return ids, true, fmt.Errorf("seed: the attachment %q: %w", image.Name, err)
		}

		if err := root.WriteFile(attachmentFile(taskID, id), images[image.Name], 0o600); err != nil {
			return ids, true, fmt.Errorf("seed: the file of %q: %w", image.Name, err)
		}

		ids[image.Name] = id
	}

	return ids, true, nil
}

// setDescription writes the Description of one Task once its Attachments exist,
// with the Checklist count and the search text the app derives from it (A-13).
func setDescription(ctx context.Context, queries *store.Queries, taskID int64, task taskSpec, attachments map[string]int64) error {
	if task.Description == "" {
		return nil
	}

	description := replaceAttachmentRefs(task.Description, attachments)
	total, done := markdown.CountChecklist(description)

	if err := queries.SeedSetTaskDescription(ctx, store.SeedSetTaskDescriptionParams{
		Description:    description,
		SearchText:     markdown.SearchText(task.Title, description),
		ChecklistTotal: int64(total),
		ChecklistDone:  int64(done),
		ID:             taskID,
	}); err != nil {
		return fmt.Errorf("seed: the description of %q: %w", task.Title, err)
	}

	return nil
}

// replaceAttachmentRefs substitutes every `{name}` of a Description with the id
// of the Attachment created for that file (seed.md, Descriptions).
func replaceAttachmentRefs(description string, attachments map[string]int64) string {
	for name, id := range attachments {
		description = strings.ReplaceAll(description, "{"+name+"}", strconv.FormatInt(id, 10))
	}

	return description
}

// removeTaskDirs removes the Attachment directories of a failed Run; the error
// of a removal is dropped, because the caller reports the failure itself.
func removeTaskDirs(root *os.Root, dirs []int64) {
	for _, taskID := range dirs {
		_ = root.RemoveAll(attachmentDir(taskID))
	}
}

// localDate is the `D+n` / `D-n` rule of seed.md: the local date n days from now
// in the Owner time zone, built at noon so no DST transition can move the day.
func localDate(now time.Time, location *time.Location, days int) string {
	local := now.In(location)

	return time.Date(local.Year(), local.Month(), local.Day()+days, 12, 0, 0, 0, location).Format(tz.LocalDateLayout)
}

// hoursAgo is the `ms(now − h h)` stamp of seed.md as Unix milliseconds.
func hoursAgo(now time.Time, hours int) int64 {
	return now.Add(-time.Duration(hours) * time.Hour).UnixMilli()
}

// nullableHoursAgo is one of the two hour offsets of seed.md; 0 means the cell
// is "—" and the column stays NULL.
func nullableHoursAgo(now time.Time, hours int) sql.NullInt64 {
	if hours == 0 {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: hoursAgo(now, hours), Valid: true}
}

// nullableMinutesAgo is the `lastUsedAt` cell of seed.md; 0 means the cell is
// "—" and the column stays NULL.
func nullableMinutesAgo(now time.Time, minutes int) sql.NullInt64 {
	if minutes == 0 {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: now.Add(-time.Duration(minutes) * time.Minute).UnixMilli(), Valid: true}
}

// nullableInt is a dataset number whose 0 means "not set" (seed.md estimates).
func nullableInt(value int) sql.NullInt64 {
	if value == 0 {
		return sql.NullInt64{}
	}

	return sql.NullInt64{Int64: int64(value), Valid: true}
}

// latestStamp is the `updated_at` of a Task: the latest of its created,
// completed and archived moments (seed.md, "Time base").
func latestStamp(createdAt int64, stamps ...sql.NullInt64) int64 {
	latest := createdAt

	for _, stamp := range stamps {
		if stamp.Valid && stamp.Int64 > latest {
			latest = stamp.Int64
		}
	}

	return latest
}

// nameKey is the normalized name of data-model.md, used for case-insensitive
// uniqueness.
func nameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// boolInt is the `0` / `1` of a boolean column.
func boolInt(value bool) int64 {
	if value {
		return 1
	}

	return 0
}

// finalKind is the stored kind of a Column (P-6 phase E, data-model 00015):
// `cancellation` for the cancellation column, `completion` for every other
// Column, Final or not.
func finalKind(column columnSpec) string {
	if column.Cancellation {
		return "cancellation"
	}

	return "completion"
}

// attachmentDir is the Attachment directory of one Task (A-5, A-12).
func attachmentDir(taskID int64) string {
	return "attachments/" + strconv.FormatInt(taskID, 10)
}

// attachmentFile is the file of one Attachment (A-5, A-12); the command
// generates PNG only, so the extension is always `png`.
func attachmentFile(taskID, id int64) string {
	return attachmentDir(taskID) + "/" + strconv.FormatInt(id, 10) + ".png"
}
