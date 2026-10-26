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
	settings, err := readSettings(ctx, s.q)
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	return apigen.GetSettings200JSONResponse(settings), nil
}

// readSettings reads the settings row and the resolved capture target (P-26.1)
// through q, so the answer of updateSettings can read inside its transaction.
func readSettings(ctx context.Context, q *store.Queries) (apigen.Settings, error) {
	row, err := q.GetSettings(ctx)
	if err != nil {
		return apigen.Settings{}, err
	}

	projectID, columnID, err := resolveCaptureTarget(ctx, q)
	if err != nil {
		return apigen.Settings{}, err
	}

	return toAPISettings(row, projectID, columnID), nil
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

	// A button may appear once in a list (P-26.3); the validator has checked the
	// length and the ids already.
	if patch.ReminderButtonsBefore != nil && hasRepeatedButton(*patch.ReminderButtonsBefore) {
		fields["reminderButtonsBefore"] = apigen.FieldCodeDuplicate
	}

	if patch.ReminderButtonsDue != nil && hasRepeatedButton(*patch.ReminderButtonsDue) {
		fields["reminderButtonsDue"] = apigen.FieldCodeDuplicate
	}

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	if !anySettingsField(&patch) {
		// No field at all: the row is the answer, and nothing is written.
		settings, err := readSettings(ctx, s.q)
		if err != nil {
			return nil, s.settingsError(ctx, err)
		}

		return apigen.UpdateSettings200JSONResponse(settings), nil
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

	// «Задачи из Telegram» (P-26.1): a Column that does not exist is 404 and
	// nothing is written; `null` returns to the default.
	if patch.TelegramCaptureColumnId.IsSpecified() {
		row.CaptureColumnID = sql.NullInt64{}

		if !patch.TelegramCaptureColumnId.IsNull() {
			column, err := queries.GetColumn(ctx, patch.TelegramCaptureColumnId.MustGet())
			if errors.Is(err, sql.ErrNoRows) {
				return nil, NotFound()
			}

			if err != nil {
				return nil, s.settingsError(ctx, err)
			}

			row.CaptureColumnID = sql.NullInt64{Int64: column.ID, Valid: true}
		}
	}

	if patch.ReminderButtonsBefore != nil {
		row.ReminderButtonsBefore = joinButtons(*patch.ReminderButtonsBefore)
	}

	if patch.ReminderButtonsDue != nil {
		row.ReminderButtonsDue = joinButtons(*patch.ReminderButtonsDue)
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
		TimeZone:              row.TimeZone,
		PublicUrl:             row.PublicUrl,
		NotificationsEnabled:  row.NotificationsEnabled,
		DigestTime:            row.DigestTime,
		ReminderLeadMinutes:   row.ReminderLeadMinutes,
		QuietEnabled:          row.QuietEnabled,
		QuietFrom:             row.QuietFrom,
		QuietTo:               row.QuietTo,
		AutoArchiveDays:       row.AutoArchiveDays,
		DayCapacityMinutes:    row.DayCapacityMinutes,
		CaptureColumnID:       row.CaptureColumnID,
		ReminderButtonsBefore: row.ReminderButtonsBefore,
		ReminderButtonsDue:    row.ReminderButtonsDue,
		UpdatedAt:             row.UpdatedAt,
	})
	if err != nil {
		return nil, s.settingsError(ctx, err)
	}

	settings, err := readSettings(ctx, queries)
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

	return apigen.UpdateSettings200JSONResponse(settings), nil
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
		patch.DayCapacityMinutes != nil ||
		patch.TelegramCaptureColumnId.IsSpecified() ||
		patch.ReminderButtonsBefore != nil ||
		patch.ReminderButtonsDue != nil
}

// hasRepeatedButton reports whether a button list names one id twice (field
// code `duplicate`, P-26.3).
func hasRepeatedButton(buttons []apigen.ReminderButton) bool {
	seen := make(map[apigen.ReminderButton]bool, len(buttons))

	for _, button := range buttons {
		if seen[button] {
			return true
		}

		seen[button] = true
	}

	return false
}

// joinButtons stores a button list as its ids joined with `,` in list order;
// an empty list is the empty string (no button, P-26.3).
func joinButtons(buttons []apigen.ReminderButton) string {
	ids := make([]string, len(buttons))

	for i, button := range buttons {
		ids[i] = string(button)
	}

	return strings.Join(ids, ",")
}

// splitButtons reads a stored button list: the empty string is the empty
// list, never [""]. The list is never nil, so it is sent as `[]`.
func splitButtons(stored string) []apigen.ReminderButton {
	buttons := []apigen.ReminderButton{}

	if stored == "" {
		return buttons
	}

	for _, id := range strings.Split(stored, ",") {
		buttons = append(buttons, apigen.ReminderButton(id))
	}

	return buttons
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

// toAPISettings maps the settings row and the resolved capture target to the
// API schema (P-18, P-26): a NULL column is `null`, a 0/1 column is a boolean,
// and every planned field is set, so it is always sent.
func toAPISettings(row store.Setting, captureProjectID, captureColumnID *int64) apigen.Settings {
	return apigen.Settings{
		TelegramCaptureProjectId: captureProjectID,
		TelegramCaptureColumnId:  captureColumnID,
		ReminderButtonsBefore:    splitButtons(row.ReminderButtonsBefore),
		ReminderButtonsDue:       splitButtons(row.ReminderButtonsDue),
		TimeZone:                 nullableString(row.TimeZone),
		PublicUrl:                nullableString(row.PublicUrl),
		NotificationsEnabled:     row.NotificationsEnabled != 0,
		DigestTime:               row.DigestTime,
		ReminderLeadMinutes:      apigen.ReminderLead(row.ReminderLeadMinutes),
		QuietEnabled:             row.QuietEnabled != 0,
		QuietFrom:                row.QuietFrom,
		QuietTo:                  row.QuietTo,
		LastBackupAt:             nullableInt64(row.LastBackupAt),
		AutoArchiveDays:          apigen.AutoArchiveDays(row.AutoArchiveDays),
		DayCapacityMinutes:       int32(row.DayCapacityMinutes),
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
