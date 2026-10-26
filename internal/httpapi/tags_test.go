// tags_test.go proves the Tag operations of P-23 over the real router (AC-1–
// AC-3): the trimmed unique name, the name order of the list, the incompatible
// list and the delete that removes the Tag from every Task without bumping it.
package httpapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// tagsURL is the path of the Tag collection (A-7).
const tagsURL = "/api/v1/tags"

// tagURL is the path of one Tag (A-7).
func tagURL(id int64) string {
	return tagsURL + "/" + strconv.FormatInt(id, 10)
}

// createTag creates one Tag through the API and answers the Tag of the 201.
func createTag(t *testing.T, a *testAPI, body map[string]any) apigen.Tag {
	t.Helper()

	res := a.do(http.MethodPost, tagsURL, body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create tag: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.Tag](t, res)
}

// newTag creates one Tag with only a name.
func newTag(t *testing.T, a *testAPI, name string) apigen.Tag {
	t.Helper()

	return createTag(t, a, map[string]any{"name": name})
}

// updatedTag sends one PATCH of a Tag and answers the Tag of the 200.
func updatedTag(t *testing.T, a *testAPI, id int64, body map[string]any) apigen.Tag {
	t.Helper()

	res := a.do(http.MethodPatch, tagURL(id), body)

	if res.Status != http.StatusOK {
		t.Fatalf("patch tag %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.Tag](t, res)
}

// listTags reads every Tag through the API.
func listTags(t *testing.T, a *testAPI) []apigen.Tag {
	t.Helper()

	res := a.do(http.MethodGet, tagsURL, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list tags: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[[]apigen.Tag](t, res)
}

// wantIDList fails the test unless got equals want in order.
func wantIDList(t *testing.T, what string, got []int64, want ...int64) {
	t.Helper()

	if want == nil {
		want = []int64{}
	}

	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// countRows answers the number of rows a COUNT query finds.
func countRows(t *testing.T, a *testAPI, query string, args ...any) int {
	t.Helper()

	var count int

	if err := a.db.QueryRowContext(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}

	return count
}

func TestTagCreate(t *testing.T) {
	a := newTestAPI(t)

	res := a.do(http.MethodPost, tagsURL, map[string]any{"name": "дача"})

	if res.Status != http.StatusCreated {
		t.Fatalf("create: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	// The raw body proves `null` and `[]` on the wire, not absent members.
	var raw map[string]json.RawMessage

	if err := json.Unmarshal(res.Body, &raw); err != nil {
		t.Fatalf("decode %q: %v", res.Body, err)
	}

	for member, want := range map[string]string{"taskCount": "0", "defaultImportance": "null", "incompatibleTagIds": "[]", "name": `"дача"`} {
		if got := string(raw[member]); got != want {
			t.Errorf("%s: got %s, want %s", member, got, want)
		}
	}

	tag := decodeJSON[apigen.Tag](t, res)

	if tag.CreatedAt != testNow.UnixMilli() || tag.UpdatedAt != testNow.UnixMilli() {
		t.Errorf("timestamps: got %d/%d, want %d", tag.CreatedAt, tag.UpdatedAt, testNow.UnixMilli())
	}

	t.Run("name taken ignoring case and spaces", func(t *testing.T) {
		wantConflict(t, a.do(http.MethodPost, tagsURL, map[string]any{"name": " Дача "}), apigen.ErrorCodeNameTaken)
	})

	t.Run("name too long", func(t *testing.T) {
		res := a.do(http.MethodPost, tagsURL, map[string]any{"name": strings.Repeat("я", 41)})
		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeTooLong})
	})

	t.Run("name of 40 characters", func(t *testing.T) {
		name := strings.Repeat("я", 40)

		if got := newTag(t, a, name).Name; got != name {
			t.Errorf("name: got %q, want %q", got, name)
		}
	})

	t.Run("name of spaces", func(t *testing.T) {
		res := a.do(http.MethodPost, tagsURL, map[string]any{"name": "   "})
		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("default importance and incompatible list", func(t *testing.T) {
		sport := newTag(t, a, "спорт")
		heavy := newTag(t, a, "тяжёлое")

		tag := createTag(t, a, map[string]any{
			"name":               "нет сил",
			"defaultImportance":  "high",
			"incompatibleTagIds": []int64{heavy.Id, sport.Id},
		})

		if tag.DefaultImportance == nil || *tag.DefaultImportance != apigen.ImportanceHigh {
			t.Errorf("defaultImportance: got %v, want high", tag.DefaultImportance)
		}

		wantIDList(t, "incompatibleTagIds", tag.IncompatibleTagIds, sport.Id, heavy.Id)
	})

	t.Run("incompatible list errors", func(t *testing.T) {
		before := countRows(t, a, `SELECT COUNT(*) FROM tags`)

		res := a.do(http.MethodPost, tagsURL, map[string]any{"name": "новый", "incompatibleTagIds": []int64{tag.Id, tag.Id}})
		wantValidation(t, res, map[string]apigen.FieldCode{"incompatibleTagIds": apigen.FieldCodeDuplicate})

		wantNotFound(t, a.do(http.MethodPost, tagsURL, map[string]any{"name": "новый", "incompatibleTagIds": []int64{tag.Id, 9999}}))

		if after := countRows(t, a, `SELECT COUNT(*) FROM tags`); after != before {
			t.Errorf("tags: got %d rows, want %d (a failed request writes nothing)", after, before)
		}
	})
}

func TestTagList(t *testing.T) {
	a := newTestAPI(t)

	if res := a.do(http.MethodGet, tagsURL, nil); string(res.Body) != "[]\n" && string(res.Body) != "[]" {
		t.Errorf("empty list: got %q, want []", res.Body)
	}

	for _, name := range []string{"работа", "дача", "Здоровье"} {
		newTag(t, a, name)
	}

	var names []string

	for _, tag := range listTags(t, a) {
		names = append(names, tag.Name)
	}

	if want := []string{"дача", "Здоровье", "работа"}; !slices.Equal(names, want) {
		t.Errorf("names: got %v, want %v", names, want)
	}
}

func TestTagUpdate(t *testing.T) {
	a := newTestAPI(t)

	tired := createTag(t, a, map[string]any{"name": "нет сил", "defaultImportance": "low"})
	sport := newTag(t, a, "спорт")
	heavy := newTag(t, a, "тяжёлое")

	t.Run("itself", func(t *testing.T) {
		res := a.do(http.MethodPatch, tagURL(tired.Id), map[string]any{"incompatibleTagIds": []int64{tired.Id}})
		wantValidation(t, res, map[string]apigen.FieldCode{"incompatibleTagIds": apigen.FieldCodeInvalidFormat})
	})

	t.Run("duplicate", func(t *testing.T) {
		res := a.do(http.MethodPatch, tagURL(tired.Id), map[string]any{"incompatibleTagIds": []int64{sport.Id, sport.Id}})
		wantValidation(t, res, map[string]apigen.FieldCode{"incompatibleTagIds": apigen.FieldCodeDuplicate})
	})

	t.Run("unknown id", func(t *testing.T) {
		wantNotFound(t, a.do(http.MethodPatch, tagURL(tired.Id), map[string]any{"incompatibleTagIds": []int64{sport.Id, 9999}}))
	})

	t.Run("unknown tag", func(t *testing.T) {
		wantNotFound(t, a.do(http.MethodPatch, tagURL(9999), map[string]any{"name": "x"}))
	})

	t.Run("name order", func(t *testing.T) {
		tag := updatedTag(t, a, tired.Id, map[string]any{"incompatibleTagIds": []int64{heavy.Id, sport.Id}})
		wantIDList(t, "incompatibleTagIds", tag.IncompatibleTagIds, sport.Id, heavy.Id)

		if got := countRows(t, a, `SELECT COUNT(*) FROM tag_incompatibilities WHERE tag_id = ?`, tired.Id); got != 2 {
			t.Errorf("rows: got %d, want 2", got)
		}

		// The list is replaced, not merged.
		tag = updatedTag(t, a, tired.Id, map[string]any{"incompatibleTagIds": []int64{heavy.Id}})
		wantIDList(t, "replaced incompatibleTagIds", tag.IncompatibleTagIds, heavy.Id)

		tag = updatedTag(t, a, tired.Id, map[string]any{"incompatibleTagIds": []int64{heavy.Id, sport.Id}})
		wantIDList(t, "restored incompatibleTagIds", tag.IncompatibleTagIds, sport.Id, heavy.Id)
	})

	t.Run("case of its own name", func(t *testing.T) {
		if got := updatedTag(t, a, tired.Id, map[string]any{"name": "Нет сил"}).Name; got != "Нет сил" {
			t.Errorf("name: got %q, want %q", got, "Нет сил")
		}
	})

	t.Run("name of another tag", func(t *testing.T) {
		wantConflict(t, a.do(http.MethodPatch, tagURL(tired.Id), map[string]any{"name": "СПОРТ"}), apigen.ErrorCodeNameTaken)
	})

	t.Run("name errors", func(t *testing.T) {
		res := a.do(http.MethodPatch, tagURL(tired.Id), map[string]any{"name": "  "})
		wantValidation(t, res, map[string]apigen.FieldCode{"name": apigen.FieldCodeRequired})
	})

	t.Run("clear default importance", func(t *testing.T) {
		tag := updatedTag(t, a, tired.Id, map[string]any{"defaultImportance": "high"})

		if tag.DefaultImportance == nil || *tag.DefaultImportance != apigen.ImportanceHigh {
			t.Fatalf("defaultImportance: got %v, want high", tag.DefaultImportance)
		}

		tag = updatedTag(t, a, tired.Id, map[string]any{"defaultImportance": nil})

		if tag.DefaultImportance != nil {
			t.Errorf("defaultImportance: got %v, want null", *tag.DefaultImportance)
		}

		// The other fields stay.
		if tag.Name != "Нет сил" {
			t.Errorf("name: got %q, want %q", tag.Name, "Нет сил")
		}

		wantIDList(t, "incompatibleTagIds", tag.IncompatibleTagIds, sport.Id, heavy.Id)
	})

	t.Run("empty body changes nothing", func(t *testing.T) {
		before := updatedTag(t, a, sport.Id, map[string]any{})
		a.clock.Advance(time.Minute)

		after := updatedTag(t, a, sport.Id, map[string]any{"name": "спорт"})

		if after.UpdatedAt != before.UpdatedAt {
			t.Errorf("updatedAt: got %d, want %d (no change)", after.UpdatedAt, before.UpdatedAt)
		}
	})
}

func TestTagDelete(t *testing.T) {
	a := newTestAPI(t)

	board := newBoardProject(t, a, "Дом")
	task := newTask(t, a, board, "Полить цветы")
	archived := newTask(t, a, board, "Старая задача")

	garden := newTag(t, a, "дача")
	tired := newTag(t, a, "нет сил")
	sport := newTag(t, a, "спорт")

	// garden is incompatible with sport, and tired with garden: both sides.
	updatedTag(t, a, garden.Id, map[string]any{"incompatibleTagIds": []int64{sport.Id}})
	updatedTag(t, a, tired.Id, map[string]any{"incompatibleTagIds": []int64{garden.Id, sport.Id}})

	for _, row := range [][2]int64{{task.Id, garden.Id}, {task.Id, sport.Id}, {archived.Id, garden.Id}} {
		if _, err := a.db.ExecContext(t.Context(), `INSERT INTO task_tags (task_id, tag_id) VALUES (?, ?)`, row[0], row[1]); err != nil {
			t.Fatalf("insert task_tags %v: %v", row, err)
		}
	}

	if _, err := a.db.ExecContext(t.Context(), `UPDATE tasks SET completed_at = ?, archived_at = ? WHERE id = ?`, testNow.UnixMilli(), testNow.UnixMilli(), archived.Id); err != nil {
		t.Fatalf("archive: %v", err)
	}

	if got := listTags(t, a)[0]; got.Id != garden.Id || got.TaskCount != 2 {
		t.Fatalf("taskCount of дача: got %d (tag %d), want 2 (Archived Task included)", got.TaskCount, got.Id)
	}

	before := readStoredTask(t, a, task.Id)

	a.clock.Advance(time.Minute)

	wantNoContent(t, a.do(http.MethodDelete, tagURL(garden.Id), nil))

	if got := countRows(t, a, `SELECT COUNT(*) FROM task_tags WHERE tag_id = ?`, garden.Id); got != 0 {
		t.Errorf("task_tags of the Tag: got %d, want 0", got)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM task_tags`); got != 1 {
		t.Errorf("task_tags: got %d, want 1 (the other Tag stays)", got)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM tag_incompatibilities WHERE tag_id = ? OR incompatible_tag_id = ?`, garden.Id, garden.Id); got != 0 {
		t.Errorf("tag_incompatibilities of the Tag: got %d, want 0", got)
	}

	if got := countRows(t, a, `SELECT COUNT(*) FROM tag_incompatibilities`); got != 1 {
		t.Errorf("tag_incompatibilities: got %d, want 1 (нет сил → спорт stays)", got)
	}

	after := readStoredTask(t, a, task.Id)

	if after.Version != before.Version || after.UpdatedAt != before.UpdatedAt {
		t.Errorf("task version/updated_at: got %d/%d, want %d/%d", after.Version, after.UpdatedAt, before.Version, before.UpdatedAt)
	}

	wantNotFound(t, a.do(http.MethodDelete, tagURL(garden.Id), nil))
}
