// timesheet.go implements getTimesheet (P-7, P-9): one ISO week Monday to
// Sunday in the Owner time zone, the Time entries of every Project or of one,
// grouped by day, with a total per day and for the week.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// GetTimesheet answers GET /api/v1/timesheet (P-9) with one ISO week of Time
// entries from all Projects, or from one Project when `projectId` is given.
// Without `week` the current week in the Owner time zone is the week (A-9).
// The week pattern is the contract's and the request validator has already run;
// a week the calendar does not have — week 00 or a week above the number of ISO
// weeks of its year — is the 400 `out_of_range` of that parameter. An unknown
// `projectId` is no error: it answers 7 empty days, since the contract has no
// 404 here. A read needs no transaction (A-6).
func (s *Server) GetTimesheet(ctx context.Context, request apigen.GetTimesheetRequestObject) (apigen.GetTimesheetResponseObject, error) {
	week := ""

	if request.Params.Week != nil {
		week = *request.Params.Week
	}

	if week == "" {
		location, err := s.ownerLocation(ctx)
		if err != nil {
			return nil, s.timesheetError(ctx, err)
		}

		week, err = tz.IsoWeek(tz.LocalToday(location, s.clock.Now()))
		if err != nil {
			return nil, s.timesheetError(ctx, err)
		}
	}

	days, err := tz.WeekDates(week)
	if err != nil {
		return nil, Validation(map[string]apigen.FieldCode{"week": apigen.FieldCodeOutOfRange})
	}

	// The zero value is "every Project"; sqlc writes `?3` twice (numbered
	// SQLite parameters bind one value), so both comparisons read this one.
	projectID := sql.NullInt64{}

	if request.Params.ProjectId != nil {
		projectID = sql.NullInt64{Int64: *request.Params.ProjectId, Valid: true}
	}

	rows, err := s.q.ListTimesheetEntries(ctx, store.ListTimesheetEntriesParams{
		FromDate:  days[0],
		ToDate:    days[6],
		ProjectID: projectID,
	})
	if err != nil {
		return nil, s.timesheetError(ctx, err)
	}

	return apigen.GetTimesheet200JSONResponse(buildTimesheet(week, days, rows)), nil
}

// buildTimesheet groups the rows of ListTimesheetEntries into the 7 days of a
// week (api/openapi.yaml Timesheet). It is pure: no clock, no database, and the
// rows arrive in query order, so every day keeps its entries oldest `createdAt`
// first. `days` is Monday … Sunday and every day is present, `entries: []` when
// it holds none (A-7); the rows of that day are the only ones counted, so the
// week total is the sum of the 7 day totals.
func buildTimesheet(week string, days [7]string, rows []store.ListTimesheetEntriesRow) apigen.Timesheet {
	sheet := apigen.Timesheet{
		Week: apigen.IsoWeek(week),
		From: apigen.LocalDate(days[0]),
		To:   apigen.LocalDate(days[6]),
		// make, never nil: `days` always has 7 items (A-7).
		Days: make([]apigen.TimesheetDay, 0, len(days)),
	}

	dayIndex := make(map[string]int, len(days))

	for index, date := range days {
		dayIndex[date] = index

		sheet.Days = append(sheet.Days, apigen.TimesheetDay{
			Date:    apigen.LocalDate(date),
			Entries: make([]apigen.TimesheetEntry, 0),
		})
	}

	for _, row := range rows {
		index, ok := dayIndex[row.WorkDate]
		if !ok {
			// The query range is Monday … Sunday, so a row outside it is a bug
			// rather than an answer; dropping it keeps the 7 days honest.
			continue
		}

		entry := toAPITimesheetEntry(row)

		sheet.Days[index].Entries = append(sheet.Days[index].Entries, entry)
		sheet.Days[index].TotalMinutes += entry.Minutes
		sheet.TotalMinutes += entry.Minutes
	}

	return sheet
}

// toAPITimesheetEntry maps one ListTimesheetEntries row to the TimesheetEntry
// schema (A-7): `minutes` is the int32 of the contract, the Archived state of
// the Task is its `archived_at` and `project_color` is a Mantine palette name.
func toAPITimesheetEntry(row store.ListTimesheetEntriesRow) apigen.TimesheetEntry {
	return apigen.TimesheetEntry{
		Id:           row.ID,
		TaskId:       row.TaskID,
		TaskTitle:    row.TaskTitle,
		TaskArchived: row.TaskArchivedAt.Valid,
		ProjectId:    row.ProjectID,
		ProjectName:  row.ProjectName,
		ProjectColor: apigen.ProjectColor(row.ProjectColor),
		WorkDate:     apigen.LocalDate(row.WorkDate),
		Minutes:      int32(row.Minutes),
		Note:         row.Note,
	}
}

// timesheetError maps err to the API error of getTimesheet: the *Error a handler
// already built, and anything else as a logged 500 that carries no database
// details.
func (s *Server) timesheetError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	slog.ErrorContext(ctx, "timesheet failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
