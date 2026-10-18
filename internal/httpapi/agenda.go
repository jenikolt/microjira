// agenda.go implements getAgenda (P-6, P-7, P-8, P-13): every Task with a
// Deadline that is neither Completed nor Archived, from all Projects, in the
// three groups of the Agenda. The rows come from ListAgendaCandidates and the
// grouping, the order and the Overdue total are built here, in the Owner time
// zone that decides "today".
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// GetAgenda answers GET /api/v1/agenda (P-6, P-7, P-8, P-13). The Owner time
// zone gives "today", tomorrow and the last day of «Скоро»; the clock gives the
// moment an Overdue Deadline has passed. The query drops Completed, Archived and
// Deadline-less Tasks, and buildAgenda puts every remaining candidate into the
// first group that matches it. Reads need no transaction (A-6).
func (s *Server) GetAgenda(ctx context.Context, _ apigen.GetAgendaRequestObject) (apigen.GetAgendaResponseObject, error) {
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.agendaError(ctx, err)
	}

	now := s.clock.Now()
	nowMs := now.UnixMilli()
	today := tz.LocalToday(location, now)
	tomorrow := agendaDateAfter(today, 1)
	last := agendaDateAfter(today, 7)

	rows, err := s.q.ListAgendaCandidates(ctx, store.ListAgendaCandidatesParams{
		NowMs:    sql.NullInt64{Int64: nowMs, Valid: true},
		LastDate: sql.NullString{String: last, Valid: true},
	})
	if err != nil {
		return nil, s.agendaError(ctx, err)
	}

	return apigen.GetAgenda200JSONResponse(buildAgenda(rows, nowMs, today, tomorrow, last)), nil
}

// agendaDateAfter moves a local date by days through UTC date arithmetic, so no
// DST transition can change the result (A-9). today always comes from
// tz.LocalToday, so the parse cannot fail; a value it rejects stays as it is.
func agendaDateAfter(date string, days int) string {
	parsed, err := time.Parse(tz.LocalDateLayout, date)
	if err != nil {
		return date
	}

	return parsed.AddDate(0, 0, days).Format(tz.LocalDateLayout)
}

// agendaCandidate is one AgendaItem with the tie key of its Project. The key is
// not part of the schema: the Agenda sorts by it and drops it afterwards.
type agendaCandidate struct {
	item           apigen.AgendaItem
	projectNameKey string
}

// buildAgenda groups the candidates into the Agenda schema (api/openapi.yaml
// Agenda) and sorts each group. It is pure: no clock, no database, and every
// boundary is decided by the caller. A candidate goes into the first matching
// group and is dropped when it matches none:
//
//  1. overdue: the Deadline moment is not later than now (the 013 Overdue rule,
//     so overdueTotal is the sum of the Projects' overdueCount);
//  2. today: the Deadline date is today;
//  3. upcoming: the Deadline date is tomorrow … today + 7 (string compares).
//
// The three arrays are make'd, never nil, so an empty group answers `[]` (A-7).
func buildAgenda(rows []store.ListAgendaCandidatesRow, nowMs int64, today, tomorrow, last string) apigen.Agenda {
	overdue := make([]agendaCandidate, 0)
	dueToday := make([]agendaCandidate, 0)
	upcoming := make([]agendaCandidate, 0)

	for _, row := range rows {
		candidate := agendaCandidate{item: toAPIAgendaItem(row), projectNameKey: row.ProjectNameKey}

		switch {
		case row.DeadlineAt.Valid && row.DeadlineAt.Int64 <= nowMs:
			overdue = append(overdue, candidate)
		case row.DeadlineDate.String == today:
			dueToday = append(dueToday, candidate)
		case row.DeadlineDate.String >= tomorrow && row.DeadlineDate.String <= last:
			upcoming = append(upcoming, candidate)
		}
	}

	// Overdue: oldest moment first; a date-only Deadline's moment is the end of
	// its day, which `deadline_at` already is (A-9). Ties follow the P-8 rule.
	sort.SliceStable(overdue, func(i, j int) bool {
		if overdue[i].item.DeadlineAt != overdue[j].item.DeadlineAt {
			return overdue[i].item.DeadlineAt < overdue[j].item.DeadlineAt
		}

		return agendaTieLess(overdue[i], overdue[j])
	})

	// Today: timed before date-only, timed by local time, then the tie rule.
	sort.SliceStable(dueToday, func(i, j int) bool {
		return agendaTimedLess(dueToday[i], dueToday[j])
	})

	// Upcoming: by date, then timed before date-only, then by local time, then
	// the tie rule.
	sort.SliceStable(upcoming, func(i, j int) bool {
		left, right := upcoming[i], upcoming[j]

		if left.item.DeadlineDate != right.item.DeadlineDate {
			return left.item.DeadlineDate < right.item.DeadlineDate
		}

		return agendaTimedLess(left, right)
	})

	return apigen.Agenda{
		Overdue:      agendaItems(overdue),
		Today:        agendaItems(dueToday),
		Upcoming:     agendaItems(upcoming),
		OverdueTotal: int32(len(overdue)),
	}
}

// agendaTimedLess is the P-8 order of one group when the group does not sort by
// date: timed before date-only, two timed ones by local time, and otherwise the
// tie rule of `agendaTieLess`.
func agendaTimedLess(left, right agendaCandidate) bool {
	switch {
	case left.item.DeadlineTime != nil && right.item.DeadlineTime == nil:
		return true
	case left.item.DeadlineTime == nil && right.item.DeadlineTime != nil:
		return false
	case left.item.DeadlineTime != nil && right.item.DeadlineTime != nil:
		if *left.item.DeadlineTime != *right.item.DeadlineTime {
			return *left.item.DeadlineTime < *right.item.DeadlineTime
		}
	}

	return agendaTieLess(left, right)
}

// agendaTieLess is the P-8 tie rule: Project name (the Go-lower-cased
// `project_name_key` of data-model.md), then Title ignoring case, then the Task
// id, which makes the order total.
func agendaTieLess(left, right agendaCandidate) bool {
	if left.projectNameKey != right.projectNameKey {
		return left.projectNameKey < right.projectNameKey
	}

	leftTitle := strings.ToLower(left.item.Title)
	rightTitle := strings.ToLower(right.item.Title)

	if leftTitle != rightTitle {
		return leftTitle < rightTitle
	}

	return left.item.TaskId < right.item.TaskId
}

// agendaItems drops the sort key and answers the schema rows.
func agendaItems(candidates []agendaCandidate) []apigen.AgendaItem {
	items := make([]apigen.AgendaItem, 0, len(candidates))

	for _, candidate := range candidates {
		items = append(items, candidate.item)
	}

	return items
}

// toAPIAgendaItem maps one ListAgendaCandidates row to the AgendaItem schema
// (A-7): `deadlineTime` and `estimateMinutes` are `null` when the column is
// NULL, `spentMinutes` is the sum of the Time entry minutes, and
// `hasFinalColumn` tells whether the done action can work (P-8).
func toAPIAgendaItem(row store.ListAgendaCandidatesRow) apigen.AgendaItem {
	return apigen.AgendaItem{
		TaskId:          row.ID,
		Title:           row.Title,
		ProjectId:       row.ProjectID,
		ProjectName:     row.ProjectName,
		ProjectColor:    apigen.ProjectColor(row.ProjectColor),
		ColumnId:        row.ColumnID,
		ColumnName:      row.ColumnName,
		DeadlineDate:    apigen.LocalDate(row.DeadlineDate.String),
		DeadlineTime:    nullableString(row.DeadlineTime),
		DeadlineAt:      row.DeadlineAt.Int64,
		EstimateMinutes: nullableInt32(row.EstimateMinutes),
		SpentMinutes:    int32(row.SpentMinutes),
		HasFinalColumn:  row.FinalColumnCount > 0,
		Version:         row.Version,
	}
}

// agendaError maps err to the API error of getAgenda: the *Error a handler
// already built, and anything else as a logged 500 that carries no database
// details.
func (s *Server) agendaError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	slog.ErrorContext(ctx, "agenda failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
