// settings.go implements the two Settings operations of P-7, P-16.2 and P-18:
// reading the row, and merging a patch into it in one transaction.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/tz"
)

// publicURLSchemes are the two schemes a public URL may carry: Telegram accepts
// no button with another one (A-11).
var publicURLSchemes = map[string]bool{"http": true, "https": true}

// GetSettings answers GET /api/v1/settings with the settings row (P-7, P-16.2,
// P-18, P-21): a NULL column is `null`, a 0/1 column is a boolean.
func (s *Server) GetSettings(ctx context.Context, _ apigen.GetSettingsRequestObject) (apigen.GetSettingsResponseObject, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	return apigen.GetSettings200JSONResponse(toAPISettings(row)), nil
}

// UpdateSettings answers PATCH /api/v1/settings (P-7, P-16.2, P-18). The request
// validator has already checked the format of every field the contract can
// express; this handler adds the two checks it cannot: a time zone must load,
// and a public URL must normalize. Both are reported together, and a rejected
// request writes nothing.
func (s *Server) UpdateSettings(ctx context.Context, request apigen.UpdateSettingsRequestObject) (apigen.UpdateSettingsResponseObject, error) {
	var patch apigen.SettingsPatch

	if request.Body != nil {
		patch = *request.Body
	}

	fields := make(map[string]apigen.FieldCode)

	timeZone := ""
	if patch.TimeZone != nil {
		timeZone = strings.TrimSpace(*patch.TimeZone)

		if _, err := tz.LoadOwnerLocation(timeZone); err != nil || timeZone == "" {
			fields["timeZone"] = apigen.FieldCodeInvalidFormat
		}
	}

	publicURL := ""
	if patch.PublicUrl.IsSpecified() && !patch.PublicUrl.IsNull() {
		normalized, err := normalizePublicURL(patch.PublicUrl.MustGet())
		if err != nil {
			fields["publicUrl"] = apigen.FieldCodeInvalidFormat
		} else {
			publicURL = normalized
		}
	}

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	if !anySettingsField(&patch) {
		// No field at all: the row is the answer, and nothing is written.
		row, err := s.q.GetSettings(ctx)
		if err != nil {
			return nil, s.settingsError(ctx, err)
		}

		return apigen.UpdateSettings200JSONResponse(toAPISettings(row)), nil
	}

	return s.mergeSettings(ctx, &patch, timeZone, publicURL)
}

// mergeSettings merges the patch into the settings row in one transaction (A-6,
// A-7) and answers the row after the change.
func (s *Server) mergeSettings(
	ctx context.Context,
	patch *apigen.SettingsPatch,
	timeZone string,
	publicURL string,
) (apigen.UpdateSettingsResponseObject, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	queries := s.q.WithTx(tx)

	row, err := queries.GetSettings(ctx)
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	stored := row.PublicUrl.String
	storedZone := row.TimeZone

	if patch.TimeZone != nil {
		row.TimeZone = sql.NullString{String: timeZone, Valid: true}
	}

	if patch.PublicUrl.IsSpecified() {
		row.PublicUrl = sql.NullString{String: publicURL, Valid: !patch.PublicUrl.IsNull()}
	}

	if patch.NotificationsEnabled != nil {
		row.NotificationsEnabled = boolColumn(*patch.NotificationsEnabled)
	}

	if patch.DigestTime != nil {
		row.DigestTime = *patch.DigestTime
	}

	if patch.ReminderLeadMinutes != nil {
		row.ReminderLeadMinutes = int64(*patch.ReminderLeadMinutes)
	}

	if patch.QuietEnabled != nil {
		row.QuietEnabled = boolColumn(*patch.QuietEnabled)
	}

	if patch.QuietFrom != nil {
		row.QuietFrom = *patch.QuietFrom
	}

	if patch.QuietTo != nil {
		row.QuietTo = *patch.QuietTo
	}

	// The marker of the last check stays: a new value applies at the next local
	// midnight (P-13).
	if patch.AutoArchiveDays != nil {
		row.AutoArchiveDays = int64(*patch.AutoArchiveDays)
	}

	if patch.DayCapacityMinutes != nil {
		row.DayCapacityMinutes = int64(*patch.DayCapacityMinutes)
	}

	row.UpdatedAt = s.clock.Now().UnixMilli()

	// A changed Owner time zone keeps every Deadline on its wall clock and moves
	// its moment with the new zone (P-7, A-9).
	if patch.TimeZone != nil && (!storedZone.Valid || storedZone.String != timeZone) {
		if err := recomputeDeadlines(ctx, queries, timeZone); err != nil {
			return nil, s.settingsError(ctx, err)
		}
	}

	err = queries.UpdateSettings(ctx, store.UpdateSettingsParams{
		TimeZone:             row.TimeZone,
		PublicUrl:            row.PublicUrl,
		NotificationsEnabled: row.NotificationsEnabled,
		DigestTime:           row.DigestTime,
		ReminderLeadMinutes:  row.ReminderLeadMinutes,
		QuietEnabled:         row.QuietEnabled,
		QuietFrom:            row.QuietFrom,
		QuietTo:              row.QuietTo,
		AutoArchiveDays:      row.AutoArchiveDays,
		DayCapacityMinutes:   row.DayCapacityMinutes,
		UpdatedAt:            row.UpdatedAt,
	})
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, s.settingsError(ctx, err)
	}

	if patch.PublicUrl.IsSpecified() && publicURL != stored {
		// The CSRF guard trusts one more origin from now on (A-8); a normalized
		// URL cannot fail here, so the line is a log and not an answer.
		if err := s.csrf.SetPublicURL(publicURL); err != nil {
			slog.ErrorContext(ctx, "settings: trusted origin", "err", err)
		}
	}

	return apigen.UpdateSettings200JSONResponse(toAPISettings(row)), nil
}

// recomputeDeadlines writes the absolute moment of every Task again after a
// change of the Owner time zone (P-7, A-9): a Deadline keeps its local date and
// time, and its moment follows the new zone. Completed and Archived Tasks are
// recomputed as well; `deadline_set_at`, `version` and `updated_at` stay, since
// no Deadline value changed, only the derived moment. It runs inside the one
// transaction of updateSettings (A-6).
func recomputeDeadlines(ctx context.Context, q *store.Queries, timeZone string) error {
	location, err := tz.LoadOwnerLocation(timeZone)
	if err != nil {
		return err
	}

	deadlines, err := q.ListTaskDeadlines(ctx)
	if err != nil {
		return err
	}

	for _, deadline := range deadlines {
		moment, err := tz.DeadlineAt(deadline.DeadlineDate.String, deadline.DeadlineTime.String, location)
		if err != nil {
			return err
		}

		if err := q.SetTaskDeadlineAt(ctx, store.SetTaskDeadlineAtParams{
			DeadlineAt: sql.NullInt64{Int64: moment.UnixMilli(), Valid: true},
			ID:         deadline.ID,
		}); err != nil {
			return err
		}
	}

	return nil
}

// anySettingsField reports whether the patch carries at least one field: a body
// without one changes nothing (A-7).
func anySettingsField(patch *apigen.SettingsPatch) bool {
	return patch.TimeZone != nil ||
		patch.PublicUrl.IsSpecified() ||
		patch.NotificationsEnabled != nil ||
		patch.DigestTime != nil ||
		patch.ReminderLeadMinutes != nil ||
		patch.QuietEnabled != nil ||
		patch.QuietFrom != nil ||
		patch.QuietTo != nil ||
		patch.AutoArchiveDays != nil ||
		patch.DayCapacityMinutes != nil
}

// normalizePublicURL returns the one form of a public URL the API stores: an
// absolute `http`/`https` URL without credentials, query or fragment, with a
// lower-case scheme and host and without a trailing slash.
func normalizePublicURL(raw string) (string, error) {
	// A fragment never reaches Telegram, and a URL that carries one is a mistake
	// rather than a URL to shorten.
	if strings.Contains(raw, "#") {
		return "", errors.New("public url must not carry a fragment")
	}

	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}

	scheme := strings.ToLower(parsed.Scheme)

	if !publicURLSchemes[scheme] {
		return "", errors.New("public url must be http or https")
	}

	if parsed.Host == "" {
		return "", errors.New("public url must carry a host")
	}

	// Credentials would be copied into every Telegram button (P-16.3).
	if parsed.User != nil {
		return "", errors.New("public url must not carry credentials")
	}

	if parsed.Opaque != "" {
		return "", errors.New("public url must not be opaque")
	}

	if parsed.RawQuery != "" || parsed.ForceQuery {
		return "", errors.New("public url must not carry a query")
	}

	parsed.Scheme = scheme
	parsed.Host = strings.ToLower(parsed.Host)

	return strings.TrimRight(parsed.String(), "/"), nil
}

// ownerLocation is the time zone the Owner works in (A-9): the stored one, or
// UTC until the first login sets it. 013, 018, 019 and 023 read it.
func (s *Server) ownerLocation(ctx context.Context) (*time.Location, error) {
	row, err := s.q.GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	return tz.LoadOwnerLocation(row.TimeZone.String)
}

// toAPISettings maps the settings row to the API schema (P-18): a NULL column
// is `null`, a 0/1 column is a boolean.
func toAPISettings(row store.Setting) apigen.Settings {
	return apigen.Settings{
		TimeZone:             nullableString(row.TimeZone),
		PublicUrl:            nullableString(row.PublicUrl),
		NotificationsEnabled: row.NotificationsEnabled != 0,
		DigestTime:           row.DigestTime,
		ReminderLeadMinutes:  apigen.ReminderLead(row.ReminderLeadMinutes),
		QuietEnabled:         row.QuietEnabled != 0,
		QuietFrom:            row.QuietFrom,
		QuietTo:              row.QuietTo,
		LastBackupAt:         nullableInt64(row.LastBackupAt),
		AutoArchiveDays:      apigen.AutoArchiveDays(row.AutoArchiveDays),
		DayCapacityMinutes:   int32(row.DayCapacityMinutes),
	}
}

// nullableString maps a nullable TEXT column to the pointer the schema uses.
func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	stored := value.String

	return &stored
}

// nullableInt64 maps a nullable INTEGER column to the pointer the schema uses.
func nullableInt64(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}

	stored := value.Int64

	return &stored
}

// boolColumn maps a boolean of the API to the 0/1 of the schema.
func boolColumn(value bool) int64 {
	if value {
		return 1
	}

	return 0
}

// settingsError logs err and answers 500 internal without its details (A-7): a
// database message never reaches a client.
func (s *Server) settingsError(ctx context.Context, err error) *Error {
	slog.ErrorContext(ctx, "settings failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
