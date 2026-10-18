// time_entries.go implements the four Time entry operations of P-9 on the
// time_entries table: the list of a Task newest first, the create, the merge of
// updateTimeEntry and the delete. It also owns the two totals every Card and
// every Task answer carries (Spent time and the Time entry count), so the
// board, the Task modal and the Timesheet read one derivation.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// The P-9 limits of a Time entry: whole minutes from 1 to 1440 (24 h) and a
// note of at most 500 Unicode code points after trimming.
const (
	timeEntryMinutesMin = 1
	timeEntryMinutesMax = 1440
	timeEntryNoteMax    = 500
)

// timeTotals is the pair every Card and every Task answer carries: the sum of
// the Task's Time entry minutes and their count, both 0 without entries.
type timeTotals struct {
	spent int32
	count int32
}

// ListTimeEntries answers GET /api/v1/tasks/{taskId}/time-entries (P-9) with the
// Time entries of one Task, newest `work_date` first and then newest `created_at`
// and `id` (A-7). An unknown Task is the 404 of A-7 and a Task without entries
// answers `[]`, never `null` (A-7); Archived Tasks are listed too, since the
// modal opens them read-only (P-13). A read needs no transaction (A-6).
func (s *Server) ListTimeEntries(ctx context.Context, request apigen.ListTimeEntriesRequestObject) (apigen.ListTimeEntriesResponseObject, error) {
	if _, err := s.q.GetTaskArchivedAt(ctx, request.TaskId); err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	rows, err := s.q.ListTimeEntriesByTask(ctx, request.TaskId)
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	// make, never nil: a Task without a Time entry answers `[]` (A-7).
	entries := make([]apigen.TimeEntry, 0, len(rows))

	for _, row := range rows {
		entries = append(entries, toAPITimeEntry(row))
	}

	return apigen.ListTimeEntries200JSONResponse(entries), nil
}

// CreateTimeEntry answers POST /api/v1/tasks/{taskId}/time-entries (P-7, P-9)
// with 201 and the new Time entry. The checks keep the order of the contract —
// the Task (404), its Archived state (409 `task_archived`) and the fields (400)
// — and the insert is one transaction (A-6). `created_at` and `updated_at` are
// the same `clock.Now()`; the Task row is not touched, so its `version` and
// `updatedAt` stay (api/openapi.yaml Task.version).
func (s *Server) CreateTimeEntry(ctx context.Context, request apigen.CreateTimeEntryRequestObject) (apigen.CreateTimeEntryResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	note := ""
	if body.Note != nil {
		note = *body.Note
	}

	// The Owner time zone and "today" are read before the transaction, so the
	// one write transaction stays short (A-6, A-9).
	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	now := s.clock.Now()
	millis := now.UnixMilli()
	entry := timeEntryFields{workDate: body.WorkDate, minutes: int64(body.Minutes), note: note}

	var row store.TimeEntry

	err = s.inTx(ctx, func(q *store.Queries) error {
		archived, err := q.GetTaskArchivedAt(ctx, request.TaskId)
		if err != nil {
			return err
		}

		// An Archived Task is read-only (P-13).
		if archived.Valid {
			return Conflict(apigen.ErrorCodeTaskArchived)
		}

		if err := checkTimeEntryFields(&entry, location, now); err != nil {
			return err
		}

		row, err = q.InsertTimeEntry(ctx, store.InsertTimeEntryParams{
			TaskID:    request.TaskId,
			WorkDate:  entry.workDate,
			Minutes:   entry.minutes,
			Note:      entry.note,
			CreatedAt: millis,
			UpdatedAt: millis,
		})

		return err
	})
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	return apigen.CreateTimeEntry201JSONResponse(toAPITimeEntry(row)), nil
}

// UpdateTimeEntry answers PATCH /api/v1/time-entries/{entryId} (P-9) with the
// Time entry after the merge of A-7: an absent field keeps its stored value and
// `note: ""` clears it. The checks keep the order of the contract — the entry
// (404), its Task's Archived state (409) and the fields (400) — and they run on
// the whole entry, so a stored value that a later rule would reject is caught
// too. A body without a field writes nothing and answers the entry.
func (s *Server) UpdateTimeEntry(ctx context.Context, request apigen.UpdateTimeEntryRequestObject) (apigen.UpdateTimeEntryResponseObject, error) {
	var patch apigen.TimeEntryPatch

	if request.Body != nil {
		patch = *request.Body
	}

	location, err := s.ownerLocation(ctx)
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	now := s.clock.Now()

	var row store.TimeEntry

	err = s.inTx(ctx, func(q *store.Queries) error {
		stored, err := q.GetTimeEntryForWrite(ctx, request.EntryId)
		if err != nil {
			return err
		}

		if stored.TaskArchivedAt.Valid {
			return Conflict(apigen.ErrorCodeTaskArchived)
		}

		entry := timeEntryFields{
			workDate: stored.WorkDate,
			minutes:  stored.Minutes,
			note:     stored.Note,
		}

		if patch.WorkDate != nil {
			entry.workDate = *patch.WorkDate
		}

		if patch.Minutes != nil {
			entry.minutes = int64(*patch.Minutes)
		}

		if patch.Note != nil {
			entry.note = *patch.Note
		}

		if err := checkTimeEntryFields(&entry, location, now); err != nil {
			return err
		}

		// A body without a field answers the stored entry and writes nothing.
		if entry.workDate == stored.WorkDate && entry.minutes == stored.Minutes && entry.note == stored.Note {
			row = store.TimeEntry{
				ID:        stored.ID,
				TaskID:    stored.TaskID,
				WorkDate:  stored.WorkDate,
				Minutes:   stored.Minutes,
				Note:      stored.Note,
				CreatedAt: stored.CreatedAt,
				UpdatedAt: stored.UpdatedAt,
			}

			return nil
		}

		row, err = q.UpdateTimeEntry(ctx, store.UpdateTimeEntryParams{
			WorkDate:  entry.workDate,
			Minutes:   entry.minutes,
			Note:      entry.note,
			UpdatedAt: now.UnixMilli(),
			ID:        stored.ID,
		})

		return err
	})
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	return apigen.UpdateTimeEntry200JSONResponse(toAPITimeEntry(row)), nil
}

// DeleteTimeEntry answers DELETE /api/v1/time-entries/{entryId} (P-9) with 204.
// The entry and its Task are read first, so an unknown entry is the 404 of A-7
// and an Archived Task is read-only (409 `task_archived`); the delete is one
// transaction (A-6). The Task's `version` and `updatedAt` stay.
func (s *Server) DeleteTimeEntry(ctx context.Context, request apigen.DeleteTimeEntryRequestObject) (apigen.DeleteTimeEntryResponseObject, error) {
	err := s.inTx(ctx, func(q *store.Queries) error {
		stored, err := q.GetTimeEntryForWrite(ctx, request.EntryId)
		if err != nil {
			return err
		}

		if stored.TaskArchivedAt.Valid {
			return Conflict(apigen.ErrorCodeTaskArchived)
		}

		return q.DeleteTimeEntry(ctx, stored.ID)
	})
	if err != nil {
		return nil, s.timeEntriesError(ctx, err)
	}

	return apigen.DeleteTimeEntry204Response{}, nil
}

// timeEntryFields is the field set the checks and the writes of this file use.
type timeEntryFields struct {
	workDate string
	minutes  int64
	note     string
}

// checkTimeEntryFields applies the P-9 rules of the whole Time entry and reports
// every bad field together as the 400 of A-7: a `workDate` that is no real local
// date (`2026-02-30`, which the contract pattern accepts) is `invalid_format`, a
// `workDate` after today in the Owner time zone is `in_future`, `minutes`
// outside 1–1440 is `out_of_range` and a note over 500 code points is `too_long`.
// The note is trimmed in place, so a caller writes what was checked.
func checkTimeEntryFields(entry *timeEntryFields, location *time.Location, now time.Time) error {
	fields := make(map[string]apigen.FieldCode)

	if _, err := time.Parse(tz.LocalDateLayout, entry.workDate); err != nil {
		fields["workDate"] = apigen.FieldCodeInvalidFormat
	} else if entry.workDate > tz.LocalToday(location, now) {
		fields["workDate"] = apigen.FieldCodeInFuture
	}

	if entry.minutes < timeEntryMinutesMin || entry.minutes > timeEntryMinutesMax {
		fields["minutes"] = apigen.FieldCodeOutOfRange
	}

	entry.note = strings.TrimSpace(entry.note)
	if utf8.RuneCountInString(entry.note) > timeEntryNoteMax {
		fields["note"] = apigen.FieldCodeTooLong
	}

	if len(fields) > 0 {
		return Validation(fields)
	}

	return nil
}

// toAPITimeEntry maps one time_entries row to the API schema (A-7): `minutes`
// is the int32 of the contract and the timestamps stay Unix ms.
func toAPITimeEntry(row store.TimeEntry) apigen.TimeEntry {
	return apigen.TimeEntry{
		Id:        row.ID,
		TaskId:    row.TaskID,
		WorkDate:  row.WorkDate,
		Minutes:   int32(row.Minutes),
		Note:      row.Note,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

// taskTimeTotals answers the Spent time and the Time entry count of one Task
// (P-9). A Task without entries — and a Task that does not exist — answers zero
// and zero, since every caller has already proved the Task exists.
func taskTimeTotals(ctx context.Context, q *store.Queries, taskID int64) (timeTotals, error) {
	row, err := q.GetTaskTimeTotals(ctx, taskID)
	if err != nil {
		return timeTotals{}, err
	}

	return timeTotals{spent: int32(row.SpentMinutes), count: int32(row.TimeEntryCount)}, nil
}

// projectTimeTotals answers the Spent time and the Time entry count of every
// Task of one Project that has at least one Time entry (P-9). A Task id the map
// does not hold has no entries, so a Card reads zero and zero from it. It is one
// query for the whole Board, not one per Card.
func projectTimeTotals(ctx context.Context, q *store.Queries, projectID int64) (map[int64]timeTotals, error) {
	rows, err := q.ListProjectTimeTotals(ctx, projectID)
	if err != nil {
		return nil, err
	}

	totals := make(map[int64]timeTotals, len(rows))

	for _, row := range rows {
		totals[row.TaskID] = timeTotals{spent: int32(row.SpentMinutes), count: int32(row.TimeEntryCount)}
	}

	return totals, nil
}

// timeEntriesError maps err to the API error of a Time entry operation: the
// *Error a handler already built, `sql.ErrNoRows` as the 404 of A-7, anything
// else as a logged 500 that carries no database details.
func (s *Server) timeEntriesError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "time entries failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
