// day_rules_test.go proves the Day rule operations of P-24 over the real router
// (task 053 AC-4, AC-6, AC-7): the checks of a rule, the weekday bitmask, the
// merge of a patch, the list in creation order and the delete with its Tag.
package httpapi_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"microjira/internal/apigen"
)

// dayRulesURL is the path of the Day rule collection (A-7).
const dayRulesURL = "/api/v1/day-rules"

// dayRuleURL is the path of one Day rule (A-7).
func dayRuleURL(id int64) string {
	return dayRulesURL + "/" + strconv.FormatInt(id, 10)
}

// createDayRule creates one Day rule through the API and answers the 201 rule.
func createDayRule(t *testing.T, a *testAPI, body map[string]any) apigen.DayRule {
	t.Helper()

	res := a.do(http.MethodPost, dayRulesURL, body)

	if res.Status != http.StatusCreated {
		t.Fatalf("create day rule: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.DayRule](t, res)
}

// updatedDayRule sends one PATCH of a Day rule and answers the 200 rule.
func updatedDayRule(t *testing.T, a *testAPI, id int64, body map[string]any) apigen.DayRule {
	t.Helper()

	res := a.do(http.MethodPatch, dayRuleURL(id), body)

	if res.Status != http.StatusOK {
		t.Fatalf("patch day rule %d: status %d, want %d (body %q)", id, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.DayRule](t, res)
}

// listDayRules reads every Day rule through the API.
func listDayRules(t *testing.T, a *testAPI) []apigen.DayRule {
	t.Helper()

	res := a.do(http.MethodGet, dayRulesURL, nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list day rules: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[[]apigen.DayRule](t, res)
}

// dayRuleIDs answers the ids of a rule list, in order.
func dayRuleIDs(rules []apigen.DayRule) []int64 {
	ids := make([]int64, 0, len(rules))

	for _, rule := range rules {
		ids = append(ids, rule.Id)
	}

	return ids
}

// wantDayRule proves the weekdays, the range and the own Day capacity of one
// answered rule; "" is a `null` date and -1 a `null` capacity.
func wantDayRule(t *testing.T, rule apigen.DayRule, weekdays []apigen.IsoWeekday, start, end string, capacity int32) {
	t.Helper()

	if rule.Weekdays == nil || !slices.Equal(rule.Weekdays, weekdays) {
		t.Errorf("weekdays: got %v, want %v", rule.Weekdays, weekdays)
	}

	wantPlanDate(t, "startDate", rule.StartDate, start)
	wantPlanDate(t, "endDate", rule.EndDate, end)

	switch {
	case capacity < 0 && rule.CapacityMinutes != nil:
		t.Errorf("capacityMinutes: got %d, want null", *rule.CapacityMinutes)
	case capacity >= 0 && (rule.CapacityMinutes == nil || *rule.CapacityMinutes != capacity):
		t.Errorf("capacityMinutes: got %v, want %d", rule.CapacityMinutes, capacity)
	}
}

// TestDayRuleCreate is task 053 AC-4: weekdays or a start date is required, a
// range ends no earlier than it starts, the own Day capacity is 0 to 24 ч
// (P-24), and the weekdays are stored as the bitmask of data-model.md 00011.
func TestDayRuleCreate(t *testing.T) {
	a := newTestAPI(t)

	tag := newTag(t, a, "дача")

	for name, test := range map[string]struct {
		body   map[string]any
		fields map[string]apigen.FieldCode
	}{
		"no weekday and no start": {
			body:   map[string]any{"tagId": tag.Id},
			fields: map[string]apigen.FieldCode{"weekdays": apigen.FieldCodeRequired},
		},
		"end without start": {
			body:   map[string]any{"tagId": tag.Id, "weekdays": []int{1}, "endDate": "2026-10-18"},
			fields: map[string]apigen.FieldCode{"startDate": apigen.FieldCodeRequired},
		},
		"end before start": {
			body:   map[string]any{"tagId": tag.Id, "startDate": "2026-10-18", "endDate": "2026-10-16"},
			fields: map[string]apigen.FieldCode{"endDate": apigen.FieldCodeOutOfRange},
		},
		"weekday twice": {
			body:   map[string]any{"tagId": tag.Id, "weekdays": []int{1, 1}},
			fields: map[string]apigen.FieldCode{"weekdays": apigen.FieldCodeDuplicate},
		},
		"capacity above 24 h": {
			body:   map[string]any{"tagId": tag.Id, "weekdays": []int{1}, "capacityMinutes": 1441},
			fields: map[string]apigen.FieldCode{"capacityMinutes": apigen.FieldCodeOutOfRange},
		},
		"not a real date": {
			body:   map[string]any{"tagId": tag.Id, "startDate": "2026-02-30"},
			fields: map[string]apigen.FieldCode{"startDate": apigen.FieldCodeInvalidFormat},
		},
	} {
		t.Run(name, func(t *testing.T) {
			wantValidation(t, a.do(http.MethodPost, dayRulesURL, test.body), test.fields)
		})
	}

	t.Run("unknown tag", func(t *testing.T) {
		wantNotFound(t, a.do(http.MethodPost, dayRulesURL, map[string]any{"tagId": 9999, "weekdays": []int{1}}))
	})

	// A failed request writes nothing.
	if got := countRows(t, a, `SELECT COUNT(*) FROM day_rules`); got != 0 {
		t.Fatalf("day_rules after the rejected requests: got %d rows, want 0", got)
	}

	weekend := createDayRule(t, a, map[string]any{"tagId": tag.Id, "weekdays": []int{7, 6}, "capacityMinutes": 120})

	wantDayRule(t, weekend, []apigen.IsoWeekday{6, 7}, "", "", 120)

	if weekend.TagId != tag.Id {
		t.Errorf("tagId: got %d, want %d", weekend.TagId, tag.Id)
	}

	if got, want := weekend.CreatedAt, a.clock.Now().UnixMilli(); got != want || weekend.UpdatedAt != want {
		t.Errorf("createdAt/updatedAt: got %d/%d, want %d", got, weekend.UpdatedAt, want)
	}

	if got := countRows(t, a, `SELECT weekdays FROM day_rules WHERE id = ?`, weekend.Id); got != 96 {
		t.Errorf("stored weekdays: got %d, want 96 (Sat–Sun)", got)
	}

	trip := createDayRule(t, a, map[string]any{"tagId": tag.Id, "startDate": "2026-10-16", "endDate": "2026-10-18"})

	wantDayRule(t, trip, []apigen.IsoWeekday{}, "2026-10-16", "2026-10-18", -1)
}

// TestDayRuleUpdate is task 053 AC-7 (updateDayRule): the merge over the stored
// rule, then the createDayRule checks on the merged rule (block C1/9, C1/11).
func TestDayRuleUpdate(t *testing.T) {
	a := newTestAPI(t)

	tag := newTag(t, a, "дача")

	monday := createDayRule(t, a, map[string]any{"tagId": tag.Id, "weekdays": []int{1}, "capacityMinutes": 60})

	a.clock.Advance(time.Minute)

	both := updatedDayRule(t, a, monday.Id, map[string]any{"startDate": "2026-10-16"})

	wantDayRule(t, both, []apigen.IsoWeekday{1}, "2026-10-16", "", 60)

	if got, want := both.UpdatedAt, a.clock.Now().UnixMilli(); got != want {
		t.Errorf("updatedAt: got %d, want %d", got, want)
	}

	t.Run("start null removes the range with its end", func(t *testing.T) {
		ranged := updatedDayRule(t, a, monday.Id, map[string]any{"endDate": "2026-10-20"})
		wantDayRule(t, ranged, []apigen.IsoWeekday{1}, "2026-10-16", "2026-10-20", 60)

		cleared := updatedDayRule(t, a, monday.Id, map[string]any{"startDate": nil})
		wantDayRule(t, cleared, []apigen.IsoWeekday{1}, "", "", 60)
	})

	t.Run("start null on a range-only rule", func(t *testing.T) {
		rangeOnly := createDayRule(t, a, map[string]any{"tagId": tag.Id, "startDate": "2026-10-16", "endDate": "2026-10-18"})

		wantValidation(t, a.do(http.MethodPatch, dayRuleURL(rangeOnly.Id), map[string]any{"startDate": nil}),
			map[string]apigen.FieldCode{"weekdays": apigen.FieldCodeRequired})

		// The rejected request wrote nothing.
		stored := listDayRules(t, a)[1]
		wantDayRule(t, stored, []apigen.IsoWeekday{}, "2026-10-16", "2026-10-18", -1)
	})

	t.Run("end null makes the range open", func(t *testing.T) {
		open := updatedDayRule(t, a, monday.Id, map[string]any{"startDate": "2026-10-16", "endDate": "2026-10-20"})
		open = updatedDayRule(t, a, open.Id, map[string]any{"endDate": nil})

		wantDayRule(t, open, []apigen.IsoWeekday{1}, "2026-10-16", "", 60)
	})

	t.Run("capacity null", func(t *testing.T) {
		cleared := updatedDayRule(t, a, monday.Id, map[string]any{"capacityMinutes": nil})

		wantDayRule(t, cleared, []apigen.IsoWeekday{1}, "2026-10-16", "", -1)
	})

	t.Run("checks on the merged rule", func(t *testing.T) {
		wantValidation(t, a.do(http.MethodPatch, dayRuleURL(monday.Id), map[string]any{"endDate": "2026-10-15"}),
			map[string]apigen.FieldCode{"endDate": apigen.FieldCodeOutOfRange})

		wantValidation(t, a.do(http.MethodPatch, dayRuleURL(monday.Id), map[string]any{"weekdays": []int{2, 2}}),
			map[string]apigen.FieldCode{"weekdays": apigen.FieldCodeDuplicate})
	})

	t.Run("tag", func(t *testing.T) {
		other := newTag(t, a, "дом")

		if got := updatedDayRule(t, a, monday.Id, map[string]any{"tagId": other.Id}).TagId; got != other.Id {
			t.Errorf("tagId: got %d, want %d", got, other.Id)
		}

		wantNotFound(t, a.do(http.MethodPatch, dayRuleURL(monday.Id), map[string]any{"tagId": 9999}))
	})

	t.Run("unknown rule", func(t *testing.T) {
		wantNotFound(t, a.do(http.MethodPatch, dayRuleURL(9999), map[string]any{"capacityMinutes": 30}))
	})
}

// TestDayRuleListDelete is task 053 AC-7 (listDayRules, deleteDayRule): every
// rule in creation order, and a delete that answers 204 once, then 404.
func TestDayRuleListDelete(t *testing.T) {
	a := newTestAPI(t)

	if got := listDayRules(t, a); got == nil || len(got) != 0 {
		t.Fatalf("fresh Instance: got %v, want []", got)
	}

	// A Tag named later in the name order still keeps the creation order.
	work := newTag(t, a, "работа")
	garden := newTag(t, a, "дача")

	first := createDayRule(t, a, map[string]any{"tagId": work.Id, "weekdays": []int{1, 2, 3, 4, 5}})
	second := createDayRule(t, a, map[string]any{"tagId": garden.Id, "weekdays": []int{6, 7}})
	third := createDayRule(t, a, map[string]any{"tagId": work.Id, "startDate": "2026-10-16"})

	rules := listDayRules(t, a)

	wantIDList(t, "listDayRules", dayRuleIDs(rules), first.Id, second.Id, third.Id)
	wantDayRule(t, rules[0], []apigen.IsoWeekday{1, 2, 3, 4, 5}, "", "", -1)

	wantNoContent(t, a.do(http.MethodDelete, dayRuleURL(second.Id), nil))
	wantNotFound(t, a.do(http.MethodDelete, dayRuleURL(second.Id), nil))

	wantIDList(t, "after the delete", dayRuleIDs(listDayRules(t, a)), first.Id, third.Id)
}

// TestDayRuleTagDelete is task 053 AC-6: a Tag counts the Day rules that give
// it, and deleting the Tag deletes them (P-23 phase C1, the cascade of 00011).
func TestDayRuleTagDelete(t *testing.T) {
	a := newTestAPI(t)

	garden := newTag(t, a, "дача")
	house := newTag(t, a, "дом")

	if garden.DayRuleCount != 0 {
		t.Errorf("createTag dayRuleCount: got %d, want 0", garden.DayRuleCount)
	}

	createDayRule(t, a, map[string]any{"tagId": garden.Id, "weekdays": []int{6, 7}})
	createDayRule(t, a, map[string]any{"tagId": garden.Id, "startDate": "2026-10-16"})
	kept := createDayRule(t, a, map[string]any{"tagId": house.Id, "weekdays": []int{1}})

	counts := map[int64]int32{}

	for _, tag := range listTags(t, a) {
		counts[tag.Id] = tag.DayRuleCount
	}

	if counts[garden.Id] != 2 || counts[house.Id] != 1 {
		t.Errorf("listTags dayRuleCount: got %v, want %d → 2, %d → 1", counts, garden.Id, house.Id)
	}

	if got := updatedTag(t, a, garden.Id, map[string]any{"name": "Дача"}).DayRuleCount; got != 2 {
		t.Errorf("updateTag dayRuleCount: got %d, want 2", got)
	}

	plain := newTag(t, a, "работа")

	for _, tag := range listTags(t, a) {
		if tag.Id == plain.Id && tag.DayRuleCount != 0 {
			t.Errorf("a Tag without a rule: got dayRuleCount %d, want 0", tag.DayRuleCount)
		}
	}

	wantNoContent(t, a.do(http.MethodDelete, tagURL(garden.Id), nil))

	wantIDList(t, "listDayRules after the Tag delete", dayRuleIDs(listDayRules(t, a)), kept.Id)
}
