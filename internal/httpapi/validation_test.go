package httpapi_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"microjira/internal/apigen"
)

// TestValidationMapping proves the D5 mapping of validator errors to field
// codes: every 400 carries `code: validation_failed` and an `errors` member
// that names the bad fields (AC-3 to AC-6).
func TestValidationMapping(t *testing.T) {
	a := newTestAPI(t)

	t.Run("missing_field", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/projects", map[string]any{})

		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("empty_string", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/projects", map[string]any{"name": ""})

		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("too_long", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/projects", map[string]any{"name": strings.Repeat("a", 61)})

		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeTooLong})
	})

	t.Run("bad_pattern", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/tasks", map[string]any{
			"projectId": 1,
			"columnId":  1,
			"title":     "a\nb",
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"title": apigen.FieldCodeInvalidFormat})
	})

	t.Run("several_fields", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/tasks", map[string]any{})

		wantValidation(t, res, map[string]apigen.FieldCode{
			"projectId": apigen.FieldCodeRequired,
			"columnId":  apigen.FieldCodeRequired,
			"title":     apigen.FieldCodeRequired,
		})
	})

	t.Run("type_and_enum", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/projects", map[string]any{"name": 5, "color": "pink"})

		wantValidation(t, res, map[string]apigen.FieldCode{
			"name":  apigen.FieldCodeInvalidFormat,
			"color": apigen.FieldCodeInvalidFormat,
		})
	})

	t.Run("out_of_range", func(t *testing.T) {
		res := a.do(http.MethodPost, "/api/v1/tasks/1/time-entries", map[string]any{
			"workDate": "2026-10-14",
			"minutes":  0,
		})

		wantValidation(t, res, map[string]apigen.FieldCode{"minutes": apigen.FieldCodeOutOfRange})
	})

	t.Run("null_not_allowed", func(t *testing.T) {
		res := a.do(http.MethodPatch, "/api/v1/settings", map[string]any{"timeZone": nil})

		wantValidation(t, res, map[string]apigen.FieldCode{"timeZone": apigen.FieldCodeInvalidFormat})
	})

	t.Run("missing_query", func(t *testing.T) {
		res := a.do(http.MethodGet, "/api/v1/projects/1/search", nil)

		wantValidation(t, res, map[string]apigen.FieldCode{"q": apigen.FieldCodeRequired})
	})

	t.Run("bad_path_param", func(t *testing.T) {
		res := a.do(http.MethodGet, "/api/v1/tasks/abc", nil)

		wantValidation(t, res, map[string]apigen.FieldCode{"taskId": apigen.FieldCodeInvalidFormat})
	})

	t.Run("malformed_json", func(t *testing.T) {
		res := a.doRaw(http.MethodPatch, "/api/v1/settings", contentTypeJSON, strings.NewReader("{"), nil)

		wantValidation(t, res, nil)

		if strings.Contains(string(res.Body), "errors") {
			t.Fatalf("body: got %q, want no errors member", res.Body)
		}
	})
}

// wantValidation proves a 400 validation_failed answer: with fields, the exact
// `errors` member; with nil, no `errors` member at all.
func wantValidation(t *testing.T, res apiResponse, fields map[string]apigen.FieldCode) {
	t.Helper()

	if res.Status != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusBadRequest, res.Body)
	}

	problem := readProblem(t, res)

	if got, want := problem.Code, apigen.ErrorCodeValidationFailed; got != want {
		t.Fatalf("code: got %q, want %q (body %q)", got, want, res.Body)
	}

	if fields == nil {
		if problem.Errors != nil {
			t.Fatalf("errors: got %v, want no errors member", *problem.Errors)
		}

		return
	}

	got := map[string]apigen.FieldCode{}
	if problem.Errors != nil {
		got = *problem.Errors
	}

	if !reflect.DeepEqual(got, fields) {
		t.Fatalf("errors: got %v, want %v (body %q)", got, fields, res.Body)
	}
}
