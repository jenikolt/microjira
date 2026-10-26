// settings_test.go proves AC-3 to AC-6 over the real router: the settings row
// on the wire, the merge of a patch, the two checks the schema cannot express,
// the public URL normalization and the trusted origin the CSRF guard gains
// (P-7, P-16.2, P-18, A-8).
package httpapi_test

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/seed"
)

// defaultSettingsJSON is the fresh-Instance answer of Contracts → API: a NULL
// column is `null`, a 0/1 column is a boolean, and the defaults of the schema
// come back (A-7).
const defaultSettingsJSON = `{"autoArchiveDays":7,"dayCapacityMinutes":240,"digestTime":"09:00","lastBackupAt":null,"notificationsEnabled":true,` +
	`"publicUrl":null,"quietEnabled":true,"quietFrom":"23:00","quietTo":"08:00",` +
	`"reminderButtonsBefore":["done","open"],"reminderButtonsDue":["done","tomorrow","open"],` +
	`"reminderLeadMinutes":60,"telegramCaptureColumnId":null,"telegramCaptureProjectId":null,"timeZone":null}`

// seededSettingsAPI is the harness Instance with the demo dataset of seed.md,
// written at the reference now (Wed 2026-10-14 11:00 Europe/Moscow).
func seededSettingsAPI(t *testing.T) *testAPI {
	t.Helper()

	a := newTestAPI(t)

	root, err := os.OpenRoot(a.dataDir)
	if err != nil {
		t.Fatalf("open the data dir root: %v", err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close the data dir root: %v", err)
		}
	})

	if _, err := seed.Run(t.Context(), a.db, root, a.clock); err != nil {
		t.Fatalf("seed.Run: %v", err)
	}

	return a
}

// seededColumn finds one Column of a seeded Project by the two names, through
// the API: ids are never assumed.
func seededColumn(t *testing.T, a *testAPI, projectName, columnName string) apigen.Column {
	t.Helper()

	for _, project := range decodeJSON[[]apigen.Project](t, a.do(http.MethodGet, "/api/v1/projects", nil)) {
		if project.Name != projectName {
			continue
		}

		for _, column := range getBoard(t, a, project.Id).Columns {
			if column.Name == columnName {
				return column
			}
		}
	}

	t.Fatalf("no Column %q in Project %q", columnName, projectName)

	return apigen.Column{}
}

// wantCaptureTarget proves the two resolved ids of «Задачи из Telegram».
func wantCaptureTarget(t *testing.T, settings apigen.Settings, column *apigen.Column) {
	t.Helper()

	if column == nil {
		if settings.TelegramCaptureProjectId != nil || settings.TelegramCaptureColumnId != nil {
			t.Errorf("capture target: got %v / %v, want null / null",
				settings.TelegramCaptureProjectId, settings.TelegramCaptureColumnId)
		}

		return
	}

	if got := settings.TelegramCaptureProjectId; got == nil || *got != column.ProjectId {
		t.Errorf("telegramCaptureProjectId: got %v, want %d", got, column.ProjectId)
	}

	if got := settings.TelegramCaptureColumnId; got == nil || *got != column.Id {
		t.Errorf("telegramCaptureColumnId: got %v, want %d (%s)", got, column.Id, column.Name)
	}
}

// storedSettings reads the one settings row of the Instance.
func storedSettings(t *testing.T, a *testAPI) store.Setting {
	t.Helper()

	row, err := store.New(a.db).GetSettings(t.Context())
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}

	return row
}

// TestGetSettings is AC-3: a fresh Instance answers the default settings, a
// change comes back, and the two strings of P-18 are stored as given.
func TestGetSettings(t *testing.T) {
	a := newTestAPI(t)

	res := a.do(http.MethodGet, "/api/v1/settings", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	if got := strings.TrimSpace(string(res.Body)); got != defaultSettingsJSON {
		t.Errorf("body:\n got %s\nwant %s", got, defaultSettingsJSON)
	}

	settings := decodeJSON[apigen.Settings](t, res)

	if settings.TimeZone != nil || settings.PublicUrl != nil || settings.LastBackupAt != nil {
		t.Errorf("fresh Instance: got %+v, want three nulls", settings)
	}

	if !settings.NotificationsEnabled || !settings.QuietEnabled {
		t.Errorf("fresh Instance switches: got %+v, want both on", settings)
	}

	if got, want := settings.ReminderLeadMinutes, apigen.ReminderLead(60); got != want {
		t.Errorf("reminderLeadMinutes: got %d, want %d", got, want)
	}

	// 051 AC-1: the DEFAULT of migration 00009 (P-13).
	if got, want := settings.AutoArchiveDays, apigen.AutoArchiveDaysDays7; got != want {
		t.Errorf("autoArchiveDays: got %d, want %d", got, want)
	}

	// 053 AC-5: the DEFAULT of migration 00011, 4 ч (P-24).
	if got, want := settings.DayCapacityMinutes, int32(240); got != want {
		t.Errorf("dayCapacityMinutes: got %d, want %d", got, want)
	}

	// 055 AC-1: on the seeded Instance the capture target is the Pool column
	// «Сделать» of «Дом», the first Project (P-26.1, seed.md), and the button
	// lists are the defaults of migration 00012 (P-16.3).
	t.Run("seeded", func(t *testing.T) {
		a := seededSettingsAPI(t)

		res := a.do(http.MethodGet, "/api/v1/settings", nil)

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		settings := decodeJSON[apigen.Settings](t, res)
		pool := seededColumn(t, a, "Дом", "Сделать")

		if !pool.IsPool {
			t.Errorf("«Сделать» of «Дом»: isPool false, want the Pool column")
		}

		wantCaptureTarget(t, settings, &pool)

		wantButtons(t, "reminderButtonsBefore", settings.ReminderButtonsBefore, "done", "open")
		wantButtons(t, "reminderButtonsDue", settings.ReminderButtonsDue, "done", "tomorrow", "open")
	})
}

// wantButtons proves one button list of the settings answer, in order.
func wantButtons(t *testing.T, name string, got []apigen.ReminderButton, want ...apigen.ReminderButton) {
	t.Helper()

	if got == nil || !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

// TestUpdateSettings is AC-3, AC-4 and AC-5: the merge of A-7, the fields the
// handler checks itself, and the one stored form of a public URL.
func TestUpdateSettings(t *testing.T) {
	t.Run("merge", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{
			"notificationsEnabled": false,
			"digestTime":           "07:30",
			"reminderLeadMinutes":  15,
			"quietEnabled":         false,
			"quietFrom":            "22:00",
			"quietTo":              "07:00",
		})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		settings := decodeJSON[apigen.Settings](t, res)

		if settings.NotificationsEnabled || settings.QuietEnabled {
			t.Errorf("switches: got %+v, want both off", settings)
		}

		if got, want := settings.DigestTime, "07:30"; got != want {
			t.Errorf("digestTime: got %q, want %q", got, want)
		}

		if got, want := settings.QuietFrom, "22:00"; got != want {
			t.Errorf("quietFrom: got %q, want %q", got, want)
		}

		if got, want := settings.QuietTo, "07:00"; got != want {
			t.Errorf("quietTo: got %q, want %q", got, want)
		}

		// The two nullable fields nothing patched stay null.
		if settings.TimeZone != nil || settings.PublicUrl != nil {
			t.Errorf("untouched fields: got %+v, want null", settings)
		}

		row := storedSettings(t, a)

		if got, want := row.UpdatedAt, testNow.UnixMilli(); got != want {
			t.Errorf("updated_at: got %d, want %d", got, want)
		}

		if row.TimeZone.Valid || row.PublicUrl.Valid {
			t.Errorf("stored row: got %+v, want two NULLs", row)
		}
	})

	t.Run("empty_body", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"digestTime": "07:30"})
		if res.Status != http.StatusOK {
			t.Fatalf("first PATCH: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		before := storedSettings(t, a)

		a.clock.Advance(time.Hour)

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{})

		if res.Status != http.StatusOK {
			t.Fatalf("empty PATCH: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if got, want := decodeJSON[apigen.Settings](t, res).DigestTime, "07:30"; got != want {
			t.Errorf("digestTime: got %q, want %q", got, want)
		}

		after := storedSettings(t, a)

		if after.UpdatedAt != before.UpdatedAt {
			t.Errorf("updated_at: got %d, want the unchanged %d", after.UpdatedAt, before.UpdatedAt)
		}

		if after.DigestTime != before.DigestTime {
			t.Errorf("digest_time: got %q, want the unchanged %q", after.DigestTime, before.DigestTime)
		}
	})

	t.Run("invalid_time_zone", func(t *testing.T) {
		a := newTestAPI(t)

		for _, body := range []map[string]any{
			{"timeZone": "Mars/Olympus"},
			{"timeZone": "Local"},
			{"timeZone": nil},
			{"timeZone": "   "},
		} {
			res := a.do(http.MethodPatch, "/api/v1/settings", body)

			wantValidation(t, res, map[string]apigen.FieldCode{"timeZone": apigen.FieldCodeInvalidFormat})
		}

		// The contract rejects an empty name before the handler runs (D5).
		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"timeZone": ""})

		wantValidation(t, res, map[string]apigen.FieldCode{"timeZone": apigen.FieldCodeRequired})

		if row := storedSettings(t, a); row.TimeZone.Valid {
			t.Errorf("time_zone: got %q, want NULL", row.TimeZone.String)
		}
	})

	t.Run("several_errors", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{
			"timeZone":  "Nope/Zone",
			"publicUrl": "ftp://x",
		})

		wantValidation(t, res, map[string]apigen.FieldCode{
			"timeZone":  apigen.FieldCodeInvalidFormat,
			"publicUrl": apigen.FieldCodeInvalidFormat,
		})

		row := storedSettings(t, a)

		if row.TimeZone.Valid || row.PublicUrl.Valid {
			t.Errorf("stored row: got %+v, want two NULLs", row)
		}
	})

	t.Run("public_url_normalized", func(t *testing.T) {
		a := newTestAPI(t)

		for raw, want := range map[string]string{
			"http://192.168.1.10:8080/":     "http://192.168.1.10:8080",
			" https://NAS.example.com/mj/ ": "https://nas.example.com/mj",
			"http://nas.local:8080":         "http://nas.local:8080",
		} {
			res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"publicUrl": raw})

			if res.Status != http.StatusOK {
				t.Fatalf("PATCH %q: got %d, want %d (body %q)", raw, res.Status, http.StatusOK, res.Body)
			}

			settings := decodeJSON[apigen.Settings](t, res)
			if settings.PublicUrl == nil {
				t.Fatalf("PATCH %q: publicUrl is null", raw)
			}

			if got := *settings.PublicUrl; got != want {
				t.Errorf("PATCH %q: got %q, want %q", raw, got, want)
			}

			if got := storedSettings(t, a).PublicUrl.String; got != want {
				t.Errorf("PATCH %q: stored %q, want %q", raw, got, want)
			}
		}

		// `null` clears the URL again (A-7).
		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"publicUrl": nil})

		if res.Status != http.StatusOK {
			t.Fatalf("clear: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if settings := decodeJSON[apigen.Settings](t, res); settings.PublicUrl != nil {
			t.Errorf("clear: got %q, want null", *settings.PublicUrl)
		}

		if row := storedSettings(t, a); row.PublicUrl.Valid {
			t.Errorf("clear: stored %q, want NULL", row.PublicUrl.String)
		}
	})

	// 051 AC-1: autoArchiveDays is merged alone, read back, and a value outside
	// the enum is rejected by the request validator without a write (P-13).
	t.Run("auto_archive_days", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"autoArchiveDays": 14})

		if res.Status != http.StatusOK {
			t.Fatalf("PATCH 14: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if got, want := decodeJSON[apigen.Settings](t, res).AutoArchiveDays, apigen.AutoArchiveDaysDays14; got != want {
			t.Errorf("PATCH 14: got %d, want %d", got, want)
		}

		res = a.do(http.MethodGet, "/api/v1/settings", nil)

		if got, want := decodeJSON[apigen.Settings](t, res).AutoArchiveDays, apigen.AutoArchiveDaysDays14; got != want {
			t.Errorf("GET after PATCH 14: got %d, want %d", got, want)
		}

		before := storedSettings(t, a)

		a.clock.Advance(time.Hour)

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"autoArchiveDays": 5})

		wantValidation(t, res, map[string]apigen.FieldCode{"autoArchiveDays": apigen.FieldCodeInvalidFormat})

		after := storedSettings(t, a)

		if after.AutoArchiveDays != 14 || after.UpdatedAt != before.UpdatedAt {
			t.Errorf("after PATCH 5: got days %d, updated_at %d; want 14, %d",
				after.AutoArchiveDays, after.UpdatedAt, before.UpdatedAt)
		}

		// updateSettings never touches the marker of the last check (P-13).
		if after.LastAutoArchiveDate.Valid {
			t.Errorf("last_auto_archive_date: got %q, want NULL", after.LastAutoArchiveDate.String)
		}
	})

	// 053 AC-5: the Day capacity setting is 1 мин to 24 ч (P-24); a value
	// outside it is rejected by the request validator without a write.
	t.Run("day_capacity_minutes", func(t *testing.T) {
		a := newTestAPI(t)

		before := storedSettings(t, a)

		a.clock.Advance(time.Hour)

		for _, minutes := range []int{0, 1441} {
			res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"dayCapacityMinutes": minutes})

			wantValidation(t, res, map[string]apigen.FieldCode{"dayCapacityMinutes": apigen.FieldCodeOutOfRange})
		}

		if after := storedSettings(t, a); after.DayCapacityMinutes != 240 || after.UpdatedAt != before.UpdatedAt {
			t.Errorf("after the rejected PATCHes: got minutes %d, updated_at %d; want 240, %d",
				after.DayCapacityMinutes, after.UpdatedAt, before.UpdatedAt)
		}

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"dayCapacityMinutes": 1440})

		if res.Status != http.StatusOK {
			t.Fatalf("PATCH 1440: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if got, want := decodeJSON[apigen.Settings](t, res).DayCapacityMinutes, int32(1440); got != want {
			t.Errorf("PATCH 1440: got %d, want %d", got, want)
		}

		if got := storedSettings(t, a).DayCapacityMinutes; got != 1440 {
			t.Errorf("day_capacity_minutes: got %d, want 1440", got)
		}
	})

	// 055 AC-2: at most 6 buttons, each once, 0 allowed (P-26.3).
	t.Run("reminder_buttons", func(t *testing.T) {
		a := newTestAPI(t)

		before := storedSettings(t, a)

		a.clock.Advance(time.Hour)

		seven := []string{"done", "tomorrow", "plus_hour", "week", "mute", "plan_today", "next_column"}
		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"reminderButtonsDue": seven})

		wantValidation(t, res, map[string]apigen.FieldCode{"reminderButtonsDue": apigen.FieldCodeTooLong})

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{
			"reminderButtonsBefore": []string{"done", "done"},
			"reminderButtonsDue":    []string{"open", "mute", "open"},
			"timeZone":              "Nope/Zone",
		})

		wantValidation(t, res, map[string]apigen.FieldCode{
			"reminderButtonsBefore": apigen.FieldCodeDuplicate,
			"reminderButtonsDue":    apigen.FieldCodeDuplicate,
			"timeZone":              apigen.FieldCodeInvalidFormat,
		})

		if after := storedSettings(t, a); after.UpdatedAt != before.UpdatedAt ||
			after.ReminderButtonsBefore != "done,open" || after.ReminderButtonsDue != "done,tomorrow,open" {
			t.Errorf("after the rejected PATCHes: got %+v, want the defaults unchanged", after)
		}

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{
			"reminderButtonsBefore": []string{},
			"reminderButtonsDue":    []string{"next_column", "plus_hour", "mute"},
		})

		if res.Status != http.StatusOK {
			t.Fatalf("PATCH lists: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		if !strings.Contains(string(res.Body), `"reminderButtonsBefore":[]`) {
			t.Errorf("empty list on the wire: body %s, want []", res.Body)
		}

		settings := decodeJSON[apigen.Settings](t, res)
		wantButtons(t, "reminderButtonsBefore", settings.ReminderButtonsBefore)
		wantButtons(t, "reminderButtonsDue", settings.ReminderButtonsDue, "next_column", "plus_hour", "mute")

		row := storedSettings(t, a)

		if row.ReminderButtonsBefore != "" || row.ReminderButtonsDue != "next_column,plus_hour,mute" {
			t.Errorf("stored lists: got %q / %q, want \"\" / \"next_column,plus_hour,mute\"",
				row.ReminderButtonsBefore, row.ReminderButtonsDue)
		}

		// A PATCH of another field keeps both stored lists.
		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"digestTime": "08:00"})

		settings = decodeJSON[apigen.Settings](t, res)
		wantButtons(t, "reminderButtonsBefore", settings.ReminderButtonsBefore)
		wantButtons(t, "reminderButtonsDue", settings.ReminderButtonsDue, "next_column", "plus_hour", "mute")
	})

	// 055 AC-2: «Задачи из Telegram» (P-26.1): an unknown Column is 404 and
	// writes nothing, a chosen Column wins, `null` and a deleted Column return
	// to the default.
	t.Run("capture_column", func(t *testing.T) {
		a := seededSettingsAPI(t)

		pool := seededColumn(t, a, "Дом", "Сделать")
		work := seededColumn(t, a, "Работа", "В работе")

		before := storedSettings(t, a)

		a.clock.Advance(time.Hour)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{
			"telegramCaptureColumnId": 999999,
			"digestTime":              "06:00",
		})

		wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

		if after := storedSettings(t, a); after.CaptureColumnID.Valid || after.DigestTime != before.DigestTime ||
			after.UpdatedAt != before.UpdatedAt {
			t.Errorf("after the 404: got %+v, want the row unchanged", after)
		}

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"telegramCaptureColumnId": work.Id})

		if res.Status != http.StatusOK {
			t.Fatalf("choose «В работе»: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, res), &work)
		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil)), &work)

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"telegramCaptureColumnId": nil})

		if res.Status != http.StatusOK {
			t.Fatalf("clear: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, res), &pool)

		if storedSettings(t, a).CaptureColumnID.Valid {
			t.Errorf("clear: capture_column_id is set, want NULL")
		}

		// A chosen Column that is deleted gives the default again (ON DELETE SET NULL).
		extra := createColumn(t, a, work.ProjectId, map[string]any{"name": "Входящие"})

		res = a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"telegramCaptureColumnId": extra.Id})
		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, res), &extra)

		wantNoContent(t, a.do(http.MethodDelete, deleteColumnURL(extra.Id, nil), nil))

		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil)), &pool)
	})

	// 055 AC-2: with no Project the capture target is null / null (P-26.1).
	t.Run("capture_without_project", func(t *testing.T) {
		a := newTestAPI(t)

		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"telegramCaptureColumnId": nil})

		if res.Status != http.StatusOK {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, res), nil)

		// A Project without a Pool column gives its Column at Position 0.
		project := newProject(t, a, map[string]any{"name": "Дом"})
		first := getBoard(t, a, project.Id).Columns[0]

		wantCaptureTarget(t, decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil)), &first)
	})

	t.Run("public_url_rejected", func(t *testing.T) {
		a := newTestAPI(t)

		for _, raw := range []string{
			"ftp://x",
			"192.168.1.10:8080",
			"/relative",
			"http://x/?a=1",
			"http://x/#top",
			"http://user:pw@x",
			"http://",
			"",
		} {
			res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"publicUrl": raw})

			wantValidation(t, res, map[string]apigen.FieldCode{"publicUrl": apigen.FieldCodeInvalidFormat})
		}

		if row := storedSettings(t, a); row.PublicUrl.Valid {
			t.Errorf("public_url: got %q, want NULL", row.PublicUrl.String)
		}
	})
}

// TestUpdateSettingsRefreshesTrustedOrigin is AC-6: after the public URL
// changed, the CSRF guard trusts its origin, and clearing the URL forgets it
// again (A-8).
func TestUpdateSettingsRefreshesTrustedOrigin(t *testing.T) {
	a := newTestAPI(t)

	const publicURL = "http://nas.local:8080"

	origin := http.Header{"Origin": {publicURL}}

	res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"publicUrl": publicURL})
	if res.Status != http.StatusOK {
		t.Fatalf("set the public URL: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	res = a.doRaw(http.MethodPost, "/api/v1/auth/logout", "", nil, origin)

	if res.Status != http.StatusNoContent {
		t.Fatalf("logout from the public origin: got %d, want %d (body %q)",
			res.Status, http.StatusNoContent, res.Body)
	}

	// The session of this client is gone, so the second half runs on a new one.
	second := a.newClient(t)

	res = a.doWith(second, http.MethodPatch, "/api/v1/settings", contentTypeJSON,
		strings.NewReader(`{"publicUrl":null}`), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("clear the public URL: got %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	res = a.doWith(second, http.MethodPost, "/api/v1/auth/logout", "", nil, origin)

	if res.Status != http.StatusForbidden {
		t.Fatalf("logout after the URL was cleared: got %d, want %d (body %q)",
			res.Status, http.StatusForbidden, res.Body)
	}
}
