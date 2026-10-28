// plan_drafts_test.go proves the Plan draft operations of P-25 over the real
// router on a database seeded at the reference now of seed.md (task 058 AC-2,
// AC-3).
package httpapi_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"microjira/internal/apigen"
)

// The seed Titles of the D+1 draft (seed.md "Plan draft (phase C2)").
const (
	titleDentist   = "Записаться к стоматологу"
	titleUtilities = "Оплатить коммунальные услуги"
	titleGroceries = "Купить продукты на неделю"
	titleBackup    = "Настроить резервное копирование ноутбука"
	titleInbox     = "Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок"
)

// draftsURL is the path of the Plan drafts (A-7).
const draftsURL = planURL + "/drafts"

// buildDraft sends one buildPlanDraft request.
func buildDraft(a *testAPI, date string) apiResponse {
	return a.do(http.MethodPost, draftsURL, map[string]any{"date": date})
}

// builtDraft builds the draft of date and answers it.
func builtDraft(t *testing.T, a *testAPI, date string) apigen.PlanDraft {
	t.Helper()

	res := buildDraft(a, date)
	if res.Status != http.StatusOK {
		t.Fatalf("build draft %s: status %d, want %d (body %q)", date, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.PlanDraft](t, res)
}

// acceptDraft sends one acceptPlanDraft request.
func acceptDraft(a *testAPI, date string) apiResponse {
	return a.do(http.MethodPost, draftsURL+"/"+date+"/accept", nil)
}

// acceptDraftItem sends one acceptPlanDraftItem request.
func acceptDraftItem(a *testAPI, date string, taskID int64) apiResponse {
	return a.do(http.MethodPost, draftsURL+"/"+date+"/items/"+strconv.FormatInt(taskID, 10)+"/accept", nil)
}

// removeDraftItem sends one removePlanDraftItem request.
func removeDraftItem(a *testAPI, date string, taskID int64) apiResponse {
	return a.do(http.MethodDelete, draftsURL+"/"+date+"/items/"+strconv.FormatInt(taskID, 10), nil)
}

// wantStatus proves the status of one response.
func wantStatus(t *testing.T, res apiResponse, status int, what string) {
	t.Helper()

	if res.Status != status {
		t.Fatalf("%s: status %d, want %d (body %q)", what, res.Status, status, res.Body)
	}
}

// seedTaskID finds the id of the seed Task with title: ids are never assumed.
func seedTaskID(t *testing.T, a *testAPI, title string) int64 {
	t.Helper()

	var id int64
	if err := a.db.QueryRowContext(t.Context(), `SELECT id FROM tasks WHERE title = ?`, title).Scan(&id); err != nil {
		t.Fatalf("seed Task %q: %v", title, err)
	}

	return id
}

// seedTagID finds the id of the seed Tag with name.
func seedTagID(t *testing.T, a *testAPI, name string) int64 {
	t.Helper()

	for _, tag := range listTags(t, a) {
		if tag.Name == name {
			return tag.Id
		}
	}

	t.Fatalf("no Tag %q", name)

	return 0
}

// draftTitles answers the Titles of the draft items, in order.
func draftTitles(draft *apigen.PlanDraft) []string {
	if draft == nil {
		return nil
	}

	titles := make([]string, 0, len(draft.Items))
	for _, item := range draft.Items {
		titles = append(titles, item.Title)
	}

	return titles
}

// draftItem answers the item with title.
func draftItem(t *testing.T, draft apigen.PlanDraft, title string) apigen.PlanDraftItem {
	t.Helper()

	for _, item := range draft.Items {
		if item.Title == title {
			return item
		}
	}

	t.Fatalf("no draft item %q in %v", title, draftTitles(&draft))

	return apigen.PlanDraftItem{}
}

// samePlanDate reports whether two Plan dates are equal (nil = none).
func samePlanDate(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// TestPlanDraftBuild is AC-2: the D+1 and D+0 drafts of seed.md, their
// fields, the replace rule and the date checks.
func TestPlanDraftBuild(t *testing.T) {
	a := seededSettingsAPI(t)
	work := seedTagID(t, a, "работа")

	draft := builtDraft(t, a, "2026-10-15")

	want := []string{titleDentist, titleUtilities, titleGroceries, titleBackup, titleInbox}
	if got := draftTitles(&draft); !slices.Equal(got, want) {
		t.Fatalf("items: got %v, want %v", got, want)
	}

	if draft.Date != "2026-10-15" {
		t.Errorf("date: got %q, want 2026-10-15", draft.Date)
	}

	reasons := []apigen.PlanDraftReason{
		apigen.PlanDraftReasonNotDone, apigen.PlanDraftReasonSlack, apigen.PlanDraftReasonSlack,
		apigen.PlanDraftReasonSlack, apigen.PlanDraftReasonDayTag,
	}
	works := []int32{30, 30, 30, 120, 30}

	for index, item := range draft.Items {
		if !item.Placed || item.Reason != reasons[index] || item.WorkMinutes != works[index] || item.TagIds == nil {
			t.Errorf("%q: got placed %v, reason %q, workMinutes %d, tagIds %v; want true, %q, %d, a list",
				item.Title, item.Placed, item.Reason, item.WorkMinutes, item.TagIds, reasons[index], works[index])
		}
	}

	if got := draft.Items[0].ReasonDate; got == nil || *got != "2026-10-13" {
		t.Errorf("reasonDate of %q: got %v, want 2026-10-13", titleDentist, got)
	}

	if got := draft.Items[4].ReasonTagId; got == nil || *got != work {
		t.Errorf("reasonTagId of the last item: got %v, want %d", got, work)
	}

	utilities := draftItem(t, draft, titleUtilities)
	if !utilities.Overdue || utilities.SlackDays == nil || *utilities.SlackDays != 0 {
		t.Errorf("%q: got overdue %v, slackDays %v; want true, 0", titleUtilities, utilities.Overdue, utilities.SlackDays)
	}

	if got := draftItem(t, draft, titleGroceries).SlackDays; got == nil || *got != 2 {
		t.Errorf("%q slackDays: got %v, want 2", titleGroceries, got)
	}

	if got := draftItem(t, draft, titleBackup).SlackDays; got == nil || *got != 7 {
		t.Errorf("%q slackDays: got %v, want 7", titleBackup, got)
	}

	if got := draftItem(t, draft, titleInbox); got.SlackDays != nil || got.ReasonDate != nil {
		t.Errorf("%q: got slackDays %v, reasonDate %v; want null", titleInbox, got.SlackDays, got.ReasonDate)
	}

	plan := getDayPlan(t, a, "2026-10-15")
	if plan.Draft == nil || !slices.Equal(draftTitles(plan.Draft), want) || plan.Draft.Items[0].Reason != apigen.PlanDraftReasonNotDone {
		t.Errorf("getDayPlan draft: got %v, want the built draft", draftTitles(plan.Draft))
	}

	builtDraft(t, a, "2026-10-15")

	var rows int
	if err := a.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM plan_draft_items WHERE draft_date = '2026-10-15'`).Scan(&rows); err != nil {
		t.Fatal(err)
	}

	if rows != 5 {
		t.Errorf("rows after a second build: got %d, want 5", rows)
	}

	wantValidation(t, buildDraft(a, "2026-10-13"), map[string]apigen.FieldCode{"date": apigen.FieldCodeOutOfRange})
	wantValidation(t, buildDraft(a, "2026-11-31"), map[string]apigen.FieldCode{"date": apigen.FieldCodeInvalidFormat})

	today := builtDraft(t, a, "2026-10-14")
	if got := draftTitles(&today); !slices.Equal(got, []string{titleDentist}) || !today.Items[0].Placed {
		t.Errorf("D+0 build: got %v, want [%s] placed", got, titleDentist)
	}

	plan = getDayPlan(t, a, "")
	if plan.Draft == nil || !slices.Equal(draftTitles(plan.Draft), []string{titleDentist}) || !plan.Draft.Items[0].Placed {
		t.Errorf("getDayPlan D+0 draft: got %v, want [%s] placed", draftTitles(plan.Draft), titleDentist)
	}

	if plan := getDayPlan(t, a, "2026-10-16"); plan.Draft != nil {
		t.Errorf("getDayPlan without a draft: got %v, want null", draftTitles(plan.Draft))
	}
}

// TestPlanDraftItems is AC-3: accept one, remove one, the discard of the last
// placed Task, acceptPlanDraft, and a past draft row.
func TestPlanDraftItems(t *testing.T) {
	t.Run("accept and remove items", func(t *testing.T) {
		a := seededSettingsAPI(t)
		builtDraft(t, a, "2026-10-15")

		groceries := getTask(t, a, seedTaskID(t, a, titleGroceries))
		wantStatus(t, acceptDraftItem(a, "2026-10-15", groceries.Id), http.StatusNoContent, "accept item")

		after := getTask(t, a, groceries.Id)
		if after.PlanDate == nil || *after.PlanDate != "2026-10-15" || after.Version != groceries.Version+1 {
			t.Errorf("accepted Task: got planDate %v, version %d; want 2026-10-15, %d", after.PlanDate, after.Version, groceries.Version+1)
		}

		draft := getDayPlan(t, a, "2026-10-15").Draft
		if draft == nil || slices.Contains(draftTitles(draft), titleGroceries) {
			t.Errorf("draft after the accept: got %v, want it without %q", draftTitles(draft), titleGroceries)
		}

		wantProblem(t, acceptDraftItem(a, "2026-10-15", groceries.Id), http.StatusNotFound, apigen.ErrorCodeNotFound)

		backup := getTask(t, a, seedTaskID(t, a, titleBackup))
		wantStatus(t, removeDraftItem(a, "2026-10-15", backup.Id), http.StatusNoContent, "remove item")

		if after := getTask(t, a, backup.Id); after.Version != backup.Version || after.PlanDate != nil {
			t.Errorf("removed Task: got planDate %v, version %d; want null, %d", after.PlanDate, after.Version, backup.Version)
		}

		wantStatus(t, acceptDraftItem(a, "2026-10-15", seedTaskID(t, a, titleDentist)), http.StatusNoContent, "accept dentist")
		wantStatus(t, removeDraftItem(a, "2026-10-15", seedTaskID(t, a, titleUtilities)), http.StatusNoContent, "remove utilities")

		if draft := getDayPlan(t, a, "2026-10-15").Draft; draft == nil || !slices.Equal(draftTitles(draft), []string{titleInbox}) {
			t.Errorf("draft before the last Task: got %v, want [%s]", draftTitles(draft), titleInbox)
		}

		wantStatus(t, acceptDraftItem(a, "2026-10-15", seedTaskID(t, a, titleInbox)), http.StatusNoContent, "accept the last")

		if draft := getDayPlan(t, a, "2026-10-15").Draft; draft != nil {
			t.Errorf("draft after the last placed Task: got %v, want null", draftTitles(draft))
		}

		wantProblem(t, acceptDraft(a, "2026-10-15"), http.StatusNotFound, apigen.ErrorCodeNotFound)
		wantProblem(t, removeDraftItem(a, "2026-10-15", backup.Id), http.StatusNotFound, apigen.ErrorCodeNotFound)
	})

	t.Run("accept the whole draft", func(t *testing.T) {
		a := seededSettingsAPI(t)
		draft := builtDraft(t, a, "2026-10-15")

		before := make(map[int64]int64, len(draft.Items))
		for _, item := range draft.Items {
			before[item.TaskId] = getTask(t, a, item.TaskId).Version
		}

		wantStatus(t, acceptDraft(a, "2026-10-15"), http.StatusNoContent, "accept draft")

		for id, version := range before {
			if task := getTask(t, a, id); task.PlanDate == nil || *task.PlanDate != "2026-10-15" || task.Version != version+1 {
				t.Errorf("Task %q: got planDate %v, version %d; want 2026-10-15, %d", task.Title, task.PlanDate, task.Version, version+1)
			}
		}

		if draft := getDayPlan(t, a, "2026-10-15").Draft; draft != nil {
			t.Errorf("draft after acceptPlanDraft: got %v, want null", draftTitles(draft))
		}

		wantProblem(t, acceptDraft(a, "2026-10-15"), http.StatusNotFound, apigen.ErrorCodeNotFound)
	})

	t.Run("a draft row of a past date is never returned", func(t *testing.T) {
		a := seededSettingsAPI(t)
		utilities := getTask(t, a, seedTaskID(t, a, titleUtilities))
		execSQL(t, a, `INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at) VALUES ('2026-10-13', ?, 0, 1, 1)`, utilities.Id)

		if draft := getDayPlan(t, a, "2026-10-13").Draft; draft != nil {
			t.Errorf("past draft: got %v, want null", draftTitles(draft))
		}

		wantProblem(t, acceptDraft(a, "2026-10-13"), http.StatusNotFound, apigen.ErrorCodeNotFound)
		wantProblem(t, acceptDraftItem(a, "2026-10-13", utilities.Id), http.StatusNotFound, apigen.ErrorCodeNotFound)

		if after := getTask(t, a, utilities.Id); after.Version != utilities.Version || after.PlanDate != nil {
			t.Errorf("Task: got planDate %v, version %d; want unchanged", after.PlanDate, after.Version)
		}
	})
}

// TestPlanDraftNotPlaced is AC-3 for a date whose own Day capacity is 0: every
// item is listed not placed and the draft lives until its last item is removed
// (F-12 (a)).
func TestPlanDraftNotPlaced(t *testing.T) {
	a := seededSettingsAPI(t)
	createDayRule(t, a, map[string]any{
		"tagId": seedTagID(t, a, "работа"), "startDate": "2026-10-15", "endDate": "2026-10-15", "capacityMinutes": 0,
	})

	draft := builtDraft(t, a, "2026-10-15")
	if len(draft.Items) == 0 {
		t.Fatal("items: got none, want the candidates not placed")
	}

	for _, item := range draft.Items {
		if item.Placed {
			t.Errorf("%q: placed, want not placed", item.Title)
		}
	}

	stored := getDayPlan(t, a, "2026-10-15").Draft
	if stored == nil || !slices.Equal(draftTitles(stored), draftTitles(&draft)) {
		t.Fatalf("getDayPlan draft: got %v, want %v", draftTitles(stored), draftTitles(&draft))
	}

	before := make(map[int64]apigen.Task, len(draft.Items))
	for _, item := range draft.Items {
		before[item.TaskId] = getTask(t, a, item.TaskId)
	}

	wantProblem(t, acceptDraft(a, "2026-10-15"), http.StatusNotFound, apigen.ErrorCodeNotFound)
	wantProblem(t, acceptDraftItem(a, "2026-10-15", draft.Items[0].TaskId), http.StatusNotFound, apigen.ErrorCodeNotFound)

	for id, was := range before {
		if task := getTask(t, a, id); task.Version != was.Version || !samePlanDate(task.PlanDate, was.PlanDate) {
			t.Errorf("Task %q: got planDate %v, version %d; want unchanged", task.Title, task.PlanDate, task.Version)
		}
	}

	for index, item := range draft.Items {
		wantStatus(t, removeDraftItem(a, "2026-10-15", item.TaskId), http.StatusNoContent, "remove item")

		left := getDayPlan(t, a, "2026-10-15").Draft
		if want := draftTitles(&draft)[index+1:]; len(want) == 0 {
			if left != nil {
				t.Errorf("draft after the last removal: got %v, want null", draftTitles(left))
			}
		} else if left == nil || !slices.Equal(draftTitles(left), want) {
			t.Errorf("draft after removing %q: got %v, want %v", item.Title, draftTitles(left), want)
		}
	}
}

// TestPlanDraftCycle is task 062 AC-2: «нет сил» on the predicted 2026-10-19
// holds «тяжёлое» in its incompatible list, so the draft leaves out «Купить
// продукты на неделю» once it has that Tag; with the Cycle off it is listed
// (P-25, P-29).
func TestPlanDraftCycle(t *testing.T) {
	a, _ := cycleOnAPI(t)
	groceries := seedTaskID(t, a, titleGroceries)

	updatedTask(t, a, groceries, map[string]any{
		"version": getTask(t, a, groceries).Version,
		"tagIds":  []int64{seedTagID(t, a, "дом"), seedTagID(t, a, "тяжёлое")},
	})

	if got := draftTitles(new(builtDraft(t, a, "2026-10-19"))); slices.Contains(got, titleGroceries) {
		t.Errorf("Cycle on: items %v hold %q", got, titleGroceries)
	}

	updatedCycle(t, a, map[string]any{"enabled": false})

	if got := draftTitles(new(builtDraft(t, a, "2026-10-19"))); !slices.Contains(got, titleGroceries) {
		t.Errorf("Cycle off: items %v lack %q", got, titleGroceries)
	}
}
