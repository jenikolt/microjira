// statistics.go implements getStatistics (P-28): the Statistics of the last 4,
// 8 or 12 ISO weeks in the Owner time zone, aggregated per request by
// planning.Aggregate from five reads; nothing is stored.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/tz"
)

// localMidnight is the time of day of tz.DeadlineAt that resolves a local
// midnight.
const localMidnight = "00:00"

// GetStatistics answers GET /api/v1/statistics (P-28, block E/9). Without
// `weeks` the period is 8 weeks; a value outside 4, 8 and 12 is the 400 of the
// request validator, before this handler. The period ends with the current ISO
// week in the Owner time zone (A-9); a completion counts on its local date, and
// the bounds of the completion read are local midnights, so a DST transition
// moves no completion out of its week. A read needs no transaction (A-6).
func (s *Server) GetStatistics(ctx context.Context, request apigen.GetStatisticsRequestObject) (apigen.GetStatisticsResponseObject, error) {
	period := apigen.StatisticsPeriodWeeks8

	if request.Params.Weeks != nil {
		period = *request.Params.Weeks
	}

	if !period.Valid() {
		return nil, Validation(map[string]apigen.FieldCode{"weeks": apigen.FieldCodeOutOfRange})
	}

	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.statisticsError(ctx, err)
	}

	from, to := planning.StatsRange(tz.LocalToday(location, s.clock.Now()), int(period))

	fromMoment, err := tz.DeadlineAt(from, localMidnight, location)
	if err != nil {
		return nil, s.statisticsError(ctx, err)
	}

	toMoment, err := tz.DeadlineAt(planning.AddDays(to, 1), localMidnight, location)
	if err != nil {
		return nil, s.statisticsError(ctx, err)
	}

	in, err := s.readStatistics(ctx, from, to, fromMoment, toMoment, location)
	if err != nil {
		return nil, s.statisticsError(ctx, err)
	}

	return apigen.GetStatistics200JSONResponse(toAPIStatistics(period, from, to, planning.Aggregate(in))), nil
}

// readStatistics runs the five reads of the Statistics and builds the input of
// planning.Aggregate: the Time entries dated from … to, the completions between
// the two moments, every Task Tag, and the name order of Tags and the sidebar
// order of Projects. Archived Tasks are in every read (P-28).
func (s *Server) readStatistics(ctx context.Context, from, to string, fromMoment, toMoment time.Time, location *time.Location) (planning.StatsInput, error) {
	in := planning.StatsInput{From: from, To: to}

	entries, err := s.q.ListStatisticsTimeEntries(ctx, store.ListStatisticsTimeEntriesParams{FromDate: from, ToDate: to})
	if err != nil {
		return in, err
	}

	completions, err := s.q.ListStatisticsCompletions(ctx, store.ListStatisticsCompletionsParams{
		FromMs: sql.NullInt64{Int64: fromMoment.UnixMilli(), Valid: true},
		ToMs:   sql.NullInt64{Int64: toMoment.UnixMilli(), Valid: true},
	})
	if err != nil {
		return in, err
	}

	taskTags, err := s.q.ListAllTaskTags(ctx)
	if err != nil {
		return in, err
	}

	tags, err := s.q.ListTags(ctx)
	if err != nil {
		return in, err
	}

	projects, err := s.q.ListProjects(ctx)
	if err != nil {
		return in, err
	}

	in.Entries = make([]planning.StatsEntry, 0, len(entries))

	for _, row := range entries {
		in.Entries = append(in.Entries, planning.StatsEntry{
			TaskID:    row.TaskID,
			ProjectID: row.ProjectID,
			Date:      row.WorkDate,
			Minutes:   int(row.Minutes),
		})
	}

	in.Completions = make([]planning.StatsCompletion, 0, len(completions))

	for _, row := range completions {
		in.Completions = append(in.Completions, toStatsCompletion(row, location))
	}

	in.TaskTags = make(map[int64][]int64)

	for _, pair := range taskTags {
		in.TaskTags[pair.TaskID] = append(in.TaskTags[pair.TaskID], pair.TagID)
	}

	in.TagOrder = make([]int64, 0, len(tags))

	for _, tag := range tags {
		in.TagOrder = append(in.TagOrder, tag.ID)
	}

	in.ProjectOrder = make([]int64, 0, len(projects))

	for _, project := range projects {
		in.ProjectOrder = append(in.ProjectOrder, project.ID)
	}

	return in, nil
}

// toStatsCompletion maps one ListStatisticsCompletions row to the input of
// planning.Aggregate: `completed_at` is non-NULL by the query, and its local
// date in the Owner time zone is the date the completion counts on.
func toStatsCompletion(row store.ListStatisticsCompletionsRow, location *time.Location) planning.StatsCompletion {
	completion := planning.StatsCompletion{
		TaskID:      row.ID,
		Date:        tz.LocalToday(location, time.UnixMilli(row.CompletedAt.Int64)),
		CompletedAt: row.CompletedAt.Int64,
		Spent:       int(row.SpentMinutes),
	}

	if row.DeadlineAt.Valid {
		deadline := row.DeadlineAt.Int64
		completion.DeadlineAt = &deadline
	}

	if row.EstimateMinutes.Valid {
		estimate := int(row.EstimateMinutes.Int64)
		completion.Estimate = &estimate
	}

	return completion
}

// toAPIStatistics maps the result of planning.Aggregate to the Statistics
// schema (block E/10). Every list is built with make, so an empty one is `[]`,
// never `null` (A-7); the id of `other` and `untagged` and the median of a
// month without Tasks stay nil, so they are `null`.
func toAPIStatistics(period apigen.StatisticsPeriod, from, to string, stats planning.Stats) apigen.Statistics {
	answer := apigen.Statistics{
		Period:        period,
		From:          apigen.LocalDate(from),
		To:            apigen.LocalDate(to),
		TagSeries:     toAPIStatisticsSeries(stats.TagSeries),
		ProjectSeries: toAPIStatisticsSeries(stats.ProjectSeries),
		Weeks:         make([]apigen.StatisticsWeek, 0, len(stats.Weeks)),
		Months:        make([]apigen.StatisticsMonth, 0, len(stats.Months)),
	}

	for _, week := range stats.Weeks {
		answer.Weeks = append(answer.Weeks, apigen.StatisticsWeek{
			Week:                       apigen.IsoWeek(week.Week),
			From:                       apigen.LocalDate(week.From),
			TagMinutes:                 toInt32s(week.TagMinutes),
			ProjectMinutes:             toInt32s(week.ProjectMinutes),
			CompletedCount:             int32(week.CompletedCount),
			CompletedWithDeadlineCount: int32(week.CompletedWithDeadlineCount),
			CompletedLateCount:         int32(week.CompletedLateCount),
		})
	}

	for _, month := range stats.Months {
		answer.Months = append(answer.Months, apigen.StatisticsMonth{
			Month:       month.Month,
			TaskCount:   int32(month.TaskCount),
			MedianRatio: month.MedianRatio,
		})
	}

	return answer
}

// toAPIStatisticsSeries maps the series of planning.Aggregate to the
// StatisticsSeries schema, in their order.
func toAPIStatisticsSeries(series []planning.StatsSeries) []apigen.StatisticsSeries {
	out := make([]apigen.StatisticsSeries, 0, len(series))

	for _, item := range series {
		out = append(out, apigen.StatisticsSeries{
			Kind:         apigen.StatisticsSeriesKind(item.Kind),
			Id:           item.ID,
			TotalMinutes: int32(item.TotalMinutes),
		})
	}

	return out
}

// toInt32s converts minutes to the int32 of the contract; the list is never nil.
func toInt32s(values []int) []int32 {
	out := make([]int32, 0, len(values))

	for _, value := range values {
		out = append(out, int32(value))
	}

	return out
}

// statisticsError maps err to the API error of getStatistics: the *Error a
// handler already built, and anything else as a logged 500 that carries no
// database details.
func (s *Server) statisticsError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	slog.ErrorContext(ctx, "statistics failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
