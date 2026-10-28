// conflicts_test.go pins the Conflict rules of P-29 (task 062 AC-3, AC-4) at the
// store level: which candidates a Cycle write records, which rows the ending
// rule deletes, and the order and suggested date of the list.
package planstore_test

import (
	"slices"
	"testing"

	"microjira/internal/planstore"
)

// cycleOn turns the Cycle on with «Дни менструации → тег нет сил» and no
// recorded period.
func (f *fixture) cycleOn(t *testing.T) {
	t.Helper()

	f.exec(t, `UPDATE settings SET cycle_enabled = 1, cycle_period_tag_id = ? WHERE id = 1`, f.noEnergy)
}

// conflictRows answers the stored Conflicts as task id → Plan date.
func (f *fixture) conflictRows(t *testing.T) map[int64]string {
	t.Helper()

	rows, err := f.db.QueryContext(t.Context(), `SELECT task_id, plan_date FROM plan_conflicts`)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = rows.Close() }()

	got := make(map[int64]string)

	for rows.Next() {
		var (
			id   int64
			date string
		)

		if err := rows.Scan(&id, &date); err != nil {
			t.Fatal(err)
		}

		got[id] = date
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return got
}

// TestDetectConflicts pins the detection of AC-3: a period logged from today
// (2026-10-14 – 2026-10-18 at the usual 5 days) puts in conflict only the
// candidates that suited their Plan date before it and no longer do.
func TestDetectConflicts(t *testing.T) {
	f := newFixture(t)
	f.cycleOn(t)

	heavy := []int64{f.heavy}
	conflict := f.task(t, taskSpec{column: f.todo, title: "Тяжёлое 16", planDate: "2026-10-16", tags: heavy})
	f.task(t, taskSpec{column: f.todo, title: "Тяжёлое 15", planDate: "2026-10-15", tags: heavy})                             // «нет сил» by a Day rule: did not suit before
	f.task(t, taskSpec{column: f.todo, title: "Дача 16", planDate: "2026-10-16", tags: []int64{f.dacha}})                     // «дача» binds and 10-16 lacks it: did not suit before
	f.task(t, taskSpec{column: f.todo, title: "Тяжёлое 20", planDate: "2026-10-20", tags: heavy})                             // after the period: still suits
	f.task(t, taskSpec{column: f.todo, title: "Без тегов", planDate: "2026-10-16"})                                           // suits every date
	f.task(t, taskSpec{column: f.done, title: "Сделано", planDate: "2026-10-16", tags: heavy, completed: true})               // Completed: no candidate
	f.task(t, taskSpec{column: f.done, title: "Архив", planDate: "2026-10-16", tags: heavy, completed: true, archived: true}) // Archived: no candidate
	f.task(t, taskSpec{column: f.todo, title: "Вчера", planDate: "2026-10-13", tags: heavy})                                  // before today: no candidate
	f.task(t, taskSpec{column: f.todo, title: "Пул", tags: heavy})                                                            // no Plan date: no candidate

	f.load(t)
	before := f.in

	candidates, err := planstore.Candidates(t.Context(), f.q, before.Today)
	if err != nil {
		t.Fatalf("Candidates: %v", err)
	}

	if len(candidates) != 5 {
		t.Errorf("candidates: got %d, want 5 (%+v)", len(candidates), candidates)
	}

	f.exec(t, `INSERT INTO cycle_periods (start_date, created_at, updated_at) VALUES ('2026-10-14', 1, 1)`)
	f.load(t)

	if err := planstore.DetectConflicts(t.Context(), f.q, before, f.in, candidates, now.UnixMilli()); err != nil {
		t.Fatalf("DetectConflicts: %v", err)
	}

	if got := f.conflictRows(t); len(got) != 1 || got[conflict] != "2026-10-16" {
		t.Errorf("conflicts: got %v, want only task %d on 2026-10-16", got, conflict)
	}

	// A second detection over the same inputs records nothing new: the Task no
	// longer suited before it.
	candidates, err = planstore.Candidates(t.Context(), f.q, f.in.Today)
	if err != nil {
		t.Fatal(err)
	}

	if err := planstore.DetectConflicts(t.Context(), f.q, f.in, f.in, candidates, now.UnixMilli()); err != nil {
		t.Fatal(err)
	}

	if got := f.conflictRows(t); len(got) != 1 {
		t.Errorf("conflicts after a no-op detection: got %v, want 1 row", got)
	}
}

// TestEndConflicts pins the ending rule and the list of AC-4: a row ends when
// its Task is Completed or Archived, its Plan date moved or was cleared, the
// date passed, or the Task suits it again; the rest are listed by Plan date,
// then in Day plan order, with the first suitable date up to the last
// predicted one.
func TestEndConflicts(t *testing.T) {
	f := newFixture(t)
	f.cycleOn(t)
	f.exec(t, `INSERT INTO cycle_periods (start_date, created_at, updated_at) VALUES ('2026-10-14', 1, 1)`)

	heavy := []int64{f.heavy}
	early := now.UnixMilli() + 3_600_000
	kept := f.task(t, taskSpec{column: f.todo, title: "Б тяжёлое 16", planDate: "2026-10-16", tags: heavy})
	keptFirst := f.task(t, taskSpec{
		column: f.todo, title: "В тяжёлое 16", planDate: "2026-10-16", tags: heavy,
		deadlineDate: "2026-10-20", deadlineAt: early,
	})
	keptLater := f.task(t, taskSpec{column: f.todo, title: "А тяжёлое 17", planDate: "2026-10-17", tags: heavy})
	noRoom := f.task(t, taskSpec{column: f.todo, title: "Нет сил и тяжёлое", planDate: "2026-10-18", tags: []int64{f.noEnergy, f.heavy}})

	ended := map[string]int64{
		"completed": f.task(t, taskSpec{column: f.done, title: "Сделано", planDate: "2026-10-16", tags: heavy, completed: true}),
		"archived":  f.task(t, taskSpec{column: f.done, title: "Архив", planDate: "2026-10-16", tags: heavy, completed: true, archived: true}),
		"moved":     f.task(t, taskSpec{column: f.todo, title: "Перенесена", planDate: "2026-10-17", tags: heavy}),
		"cleared":   f.task(t, taskSpec{column: f.todo, title: "В пуле", tags: heavy}),
		"passed":    f.task(t, taskSpec{column: f.todo, title: "Вчера", planDate: "2026-10-13", tags: heavy}),
		"suits":     f.task(t, taskSpec{column: f.todo, title: "Без тегов", planDate: "2026-10-16"}),
	}

	conflict := `INSERT INTO plan_conflicts (task_id, plan_date, created_at) VALUES (?, ?, 1)`
	for _, id := range []int64{kept, keptFirst, ended["completed"], ended["archived"], ended["moved"], ended["cleared"], ended["suits"]} {
		f.exec(t, conflict, id, "2026-10-16")
	}

	f.exec(t, conflict, keptLater, "2026-10-17")
	f.exec(t, conflict, noRoom, "2026-10-18")
	f.exec(t, conflict, ended["passed"], "2026-10-13")

	f.load(t)

	if err := planstore.EndConflicts(t.Context(), f.q, f.in); err != nil {
		t.Fatalf("EndConflicts: %v", err)
	}

	got := f.conflictRows(t)
	for name, id := range ended {
		if _, found := got[id]; found {
			t.Errorf("the %s Conflict did not end", name)
		}
	}

	if len(got) != 4 {
		t.Errorf("rows left: got %v, want 4", got)
	}

	conflicts, err := planstore.Conflicts(t.Context(), f.q, f.in)
	if err != nil {
		t.Fatalf("Conflicts: %v", err)
	}

	ids := make([]int64, 0, len(conflicts))
	for _, c := range conflicts {
		ids = append(ids, c.TaskID)
	}

	if want := []int64{keptFirst, kept, keptLater, noRoom}; !slices.Equal(ids, want) {
		t.Errorf("order: got %v, want %v", ids, want)
	}

	// The recorded period covers 2026-10-14 – 2026-10-18; 2026-10-19 carries
	// only «дача» (a Day rule), so the heavy Tasks suit it first. «нет сил»
	// binds, and every date that carries it holds «тяжёлое» in its
	// incompatible list, up to the last predicted date.
	if c := conflicts[0]; c.SuggestedDate == nil || *c.SuggestedDate != "2026-10-19" || c.CancelColumnID != nil ||
		!slices.Equal(c.TagIDs, heavy) {
		t.Errorf("first: got suggested %v, cancel %v, tags %v; want 2026-10-19, nil, [тяжёлое]", c.SuggestedDate, c.CancelColumnID, c.TagIDs)
	}

	if c := conflicts[3]; c.SuggestedDate != nil {
		t.Errorf("%s: suggested %q, want nil", c.Title, *c.SuggestedDate)
	}

	if f.in.LastPredictedDate != "2027-01-10" {
		t.Errorf("LastPredictedDate: got %q, want 2027-01-04", f.in.LastPredictedDate)
	}
}
