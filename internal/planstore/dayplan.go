// dayplan.go builds the Day plan of P-24 (phase C1) from the store: the rows of
// one date, the group of earlier Plan dates on today, the Pool Tasks, and the
// Slack, warnings and order of internal/planning.

package planstore

import (
	"context"
	"database/sql"
	"fmt"

	"microjira/internal/db/store"
	"microjira/internal/planning"
)

// Warnings is why the Plan date does not suit a Task (P-24). All empty and false
// for a Completed Task and for a NotDone row.
type Warnings struct {
	MissingTagIDs      []int64 // binding Tags of the Task the date lacks, name order
	IncompatibleTagIDs []int64 // date Tags incompatible with a Tag of the Task, name order
	AfterDeadline      bool    // the Plan date is after the Deadline date
	ExceedsDayCapacity bool    // WorkMinutes is above the Day capacity of the Plan date
}

// DayPlanTask is one row of a Day plan.
type DayPlanTask struct {
	ID                  int64
	Title               string
	ProjectID           int64
	ProjectName         string
	ProjectColor        string
	ColumnID            int64
	ColumnName          string
	PlanDate            string
	CompletedAt         *int64
	DeadlineDate        *string
	DeadlineTime        *string
	DeadlineAt          *int64
	Overdue             bool
	EstimateMinutes     *int
	SpentMinutes        int
	WorkMinutes         int  // remaining work for the capacity total (30 without an Estimate)
	SlackDays           *int // nil without a Deadline or when Completed
	EffectiveImportance planning.Importance
	TagIDs              []int64 // name order
	Warnings            Warnings
	Version             int64
}

// Plan is the Day plan of one date.
type Plan struct {
	Date                 string
	Today                string
	DateTagIDs           []int64 // name order
	PredictedTagIDs      []int64 // the Tags of DateTagIDs only a predicted Cycle date gives, name order
	DayCapacityMinutes   int
	CapacityTotalMinutes int // WorkMinutes of the Planned rows that are not Completed
	Planned              []DayPlanTask
	NotDone              []DayPlanTask // only when Date is Today
}

// PoolTask is one Task offered for planning: a Task of a Pool column that is
// not Completed, not Archived and has no Plan date.
type PoolTask struct {
	ID                  int64
	Title               string
	ProjectID           int64
	ProjectName         string
	ProjectColor        string
	ColumnID            int64
	ColumnName          string
	DeadlineDate        *string
	DeadlineTime        *string
	DeadlineAt          *int64
	EstimateMinutes     *int
	SpentMinutes        int
	EffectiveImportance planning.Importance
	TagIDs              []int64 // name order
	Version             int64
}

// DayPlan reads the Day plan of date (P-24): Planned, the Tasks whose Plan date
// is date, Completed ones included; NotDone, only when date is today, the Tasks
// that are not Completed and have a Plan date before today. Both lists are in
// Day plan order. Slack always counts from today. Warnings are set only on the
// Planned rows that are not Completed.
func DayPlan(ctx context.Context, q *store.Queries, in Inputs, date string) (Plan, error) {
	notDoneBefore := ""
	if date == in.Today {
		notDoneBefore = in.Today
	}

	plannedRows, tags, err := readPlanned(ctx, q, date, notDoneBefore)
	if err != nil {
		return Plan{}, err
	}

	var notDoneRows []store.ListNotDoneTasksRow

	if notDoneBefore != "" {
		notDoneRows, err = q.ListNotDoneTasks(ctx, sql.NullString{String: notDoneBefore, Valid: true})
		if err != nil {
			return Plan{}, fmt.Errorf("planstore: not done tasks: %w", err)
		}
	}

	dateTags := in.Calendar.TagsOn(date)
	capacity := in.Calendar.CapacityOn(date)

	plan := Plan{
		Date:               date,
		Today:              in.Today,
		DateTagIDs:         planning.InNameOrder(dateTags, in.Tags),
		PredictedTagIDs:    planning.InNameOrder(in.Calendar.PredictedOn(date), in.Tags),
		DayCapacityMinutes: capacity,
		Planned:            make([]DayPlanTask, 0, len(plannedRows)),
		NotDone:            make([]DayPlanTask, 0, len(notDoneRows)),
	}

	for _, row := range plannedRows {
		task := in.dayPlanTask(row, tags[row.ID])

		if task.CompletedAt == nil {
			fit := planning.Suit(task.TagIDs, dateTags, in.Binding, in.Tags)
			task.Warnings = Warnings{
				MissingTagIDs:      fit.Missing,
				IncompatibleTagIDs: fit.Incompatible,
				AfterDeadline:      task.DeadlineDate != nil && date > *task.DeadlineDate,
				ExceedsDayCapacity: task.WorkMinutes > capacity,
			}
			plan.CapacityTotalMinutes += task.WorkMinutes
		}

		plan.Planned = append(plan.Planned, task)
	}

	for _, row := range notDoneRows {
		plan.NotDone = append(plan.NotDone, in.dayPlanTask(store.ListDayPlanTasksRow(row), tags[row.ID]))
	}

	sortDayPlan(plan.Planned)
	sortDayPlan(plan.NotDone)

	return plan, nil
}

// TodayPlan reads the Planned rows of today that are not Completed, in Day plan
// order, Muted Tasks included: the plan section of the Digest (P-16.2).
func TodayPlan(ctx context.Context, q *store.Queries, in Inputs) ([]DayPlanTask, error) {
	rows, tags, err := readPlanned(ctx, q, in.Today, "")
	if err != nil {
		return nil, err
	}

	tasks := make([]DayPlanTask, 0, len(rows))

	for _, row := range rows {
		if row.CompletedAt.Valid {
			continue
		}

		tasks = append(tasks, in.dayPlanTask(row, tags[row.ID]))
	}

	sortDayPlan(tasks)

	return tasks, nil
}

// PoolTasks reads the Tasks offered for planning (P-24) in the sidebar order of
// their Projects, then by Position.
func PoolTasks(ctx context.Context, q *store.Queries, in Inputs) ([]PoolTask, error) {
	rows, err := q.ListPoolTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("planstore: pool tasks: %w", err)
	}

	tagRows, err := q.ListPoolTaskTags(ctx)
	if err != nil {
		return nil, fmt.Errorf("planstore: pool task tags: %w", err)
	}

	tags := groupTags(tagRows)
	tasks := make([]PoolTask, 0, len(rows))

	for _, row := range rows {
		tagIDs := tagList(tags[row.ID])

		tasks = append(tasks, PoolTask{
			ID:                  row.ID,
			Title:               row.Title,
			ProjectID:           row.ProjectID,
			ProjectName:         row.ProjectName,
			ProjectColor:        row.ProjectColor,
			ColumnID:            row.ColumnID,
			ColumnName:          row.ColumnName,
			DeadlineDate:        stringPtr(row.DeadlineDate),
			DeadlineTime:        stringPtr(row.DeadlineTime),
			DeadlineAt:          int64Ptr(row.DeadlineAt),
			EstimateMinutes:     intPtr(row.EstimateMinutes),
			SpentMinutes:        int(row.SpentMinutes),
			EffectiveImportance: planning.EffectiveImportance(planning.Importance(row.Importance.String), tagIDs, in.Tags),
			TagIDs:              tagIDs,
			Version:             row.Version,
		})
	}

	return tasks, nil
}

// readPlanned reads the Tasks whose Plan date is date and the Tags of those
// rows; a non-empty notDoneBefore also reads the Tags of the earlier Plan dates
// that are not Completed.
func readPlanned(ctx context.Context, q *store.Queries, date, notDoneBefore string) ([]store.ListDayPlanTasksRow, map[int64][]int64, error) {
	rows, err := q.ListDayPlanTasks(ctx, sql.NullString{String: date, Valid: true})
	if err != nil {
		return nil, nil, fmt.Errorf("planstore: day plan tasks: %w", err)
	}

	tagRows, err := q.ListTaskTagsForPlan(ctx, store.ListTaskTagsForPlanParams{
		PlanDate:      sql.NullString{String: date, Valid: true},
		NotDoneBefore: sql.NullString{String: notDoneBefore, Valid: true},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("planstore: day plan task tags: %w", err)
	}

	return rows, groupTags(tagRows), nil
}

// dayPlanTask maps one row to a DayPlanTask with its derived values and empty
// warnings.
func (in Inputs) dayPlanTask(row store.ListDayPlanTasksRow, tags []int64) DayPlanTask {
	tagIDs := tagList(tags)
	estimate := intPtr(row.EstimateMinutes)
	spent := int(row.SpentMinutes)
	completed := row.CompletedAt.Valid
	overdue := !completed && row.DeadlineAt.Valid && row.DeadlineAt.Int64 <= in.Now

	task := DayPlanTask{
		ID:                  row.ID,
		Title:               row.Title,
		ProjectID:           row.ProjectID,
		ProjectName:         row.ProjectName,
		ProjectColor:        row.ProjectColor,
		ColumnID:            row.ColumnID,
		ColumnName:          row.ColumnName,
		PlanDate:            row.PlanDate.String,
		CompletedAt:         int64Ptr(row.CompletedAt),
		DeadlineDate:        stringPtr(row.DeadlineDate),
		DeadlineTime:        stringPtr(row.DeadlineTime),
		DeadlineAt:          int64Ptr(row.DeadlineAt),
		Overdue:             overdue,
		EstimateMinutes:     estimate,
		SpentMinutes:        spent,
		WorkMinutes:         planning.WorkMinutes(estimate, spent),
		EffectiveImportance: planning.EffectiveImportance(planning.Importance(row.Importance.String), tagIDs, in.Tags),
		TagIDs:              tagIDs,
		Warnings:            Warnings{MissingTagIDs: []int64{}, IncompatibleTagIDs: []int64{}},
		Version:             row.Version,
	}

	if row.DeadlineDate.Valid && !completed {
		slack := planning.Slack(in.Today, row.DeadlineDate.String, overdue, planning.RemainingMinutes(estimate, spent), in.Calendar)
		task.SlackDays = &slack
	}

	return task
}

// sortDayPlan puts tasks in the Day plan order of planning.SortDayPlan.
func sortDayPlan(tasks []DayPlanTask) {
	rows := make([]planning.PlanRow, 0, len(tasks))
	byID := make(map[int64]DayPlanTask, len(tasks))

	for _, task := range tasks {
		rows = append(rows, planning.PlanRow{
			ID:         task.ID,
			Title:      task.Title,
			Importance: task.EffectiveImportance,
			DeadlineAt: task.DeadlineAt,
		})
		byID[task.ID] = task
	}

	planning.SortDayPlan(rows)

	for index, row := range rows {
		tasks[index] = byID[row.ID]
	}
}

// groupTags groups task_tags rows by Task, keeping the name order of the query.
func groupTags(rows []store.TaskTag) map[int64][]int64 {
	tags := make(map[int64][]int64)

	for _, row := range rows {
		tags[row.TaskID] = append(tags[row.TaskID], row.TagID)
	}

	return tags
}

// tagList answers a Task's Tags as a non-nil list.
func tagList(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}

	return ids
}

// stringPtr maps a nullable TEXT column to a pointer.
func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	return &value.String
}

// int64Ptr maps a nullable INTEGER column to a pointer.
func int64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}

	return &value.Int64
}

// intPtr maps a nullable INTEGER column of minutes to a pointer.
func intPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}

	minutes := int(value.Int64)

	return &minutes
}
