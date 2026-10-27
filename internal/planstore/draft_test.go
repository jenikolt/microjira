// draft_test.go proves the store side of AC-3 of task 058: the build, the read
// filter, the accept and remove rules and the discard rules of the Plan draft
// (P-25, F-12 (a)) on a real migrated data directory.
package planstore_test

import (
	"errors"
	"slices"
	"testing"

	"microjira/internal/planning"
	"microjira/internal/planstore"
)

// The dates of the draft tests, at the reference now.
const (
	yesterday = "2026-10-13"
	today     = "2026-10-14"
	tomorrow  = "2026-10-15"
	dayAfter  = "2026-10-16"
)

// build builds the draft of date at now.
func (f *fixture) build(t *testing.T, date string) {
	t.Helper()

	if err := planstore.BuildDraft(t.Context(), f.q, f.in, date, now.UnixMilli()); err != nil {
		t.Fatalf("BuildDraft(%s): %v", date, err)
	}
}

// draft reads the draft of date.
func (f *fixture) draft(t *testing.T, date string) *planstore.PlanDraft {
	t.Helper()

	draft, err := planstore.Draft(t.Context(), f.q, f.in, date)
	if err != nil {
		t.Fatalf("Draft(%s): %v", date, err)
	}

	return draft
}

// rows counts the stored rows of date.
func (f *fixture) rows(t *testing.T, date string) int {
	t.Helper()

	var count int
	if err := f.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM plan_draft_items WHERE draft_date = ?`, date).Scan(&count); err != nil {
		t.Fatal(err)
	}

	return count
}

// planDateOf reads the Plan date and version of one Task ("" = none).
func (f *fixture) planDateOf(t *testing.T, id int64) (string, int64) {
	t.Helper()

	var planDate *string

	var version int64
	if err := f.db.QueryRowContext(t.Context(), `SELECT plan_date, version FROM tasks WHERE id = ?`, id).Scan(&planDate, &version); err != nil {
		t.Fatal(err)
	}

	if planDate == nil {
		return "", version
	}

	return *planDate, version
}

// draftItems answers the ids and placed flags of a draft, in order.
func draftItems(draft *planstore.PlanDraft) []planning.DraftItem {
	if draft == nil {
		return nil
	}

	items := make([]planning.DraftItem, 0, len(draft.Items))
	for _, item := range draft.Items {
		items = append(items, planning.DraftItem{ID: item.ID, Placed: item.Placed})
	}

	return items
}

// TestDraftStore pins the Plan draft store rules (AC-3).
func TestDraftStore(t *testing.T) {
	t.Run("build and read", func(t *testing.T) {
		f := newFixture(t)
		pool := f.task(t, taskSpec{column: f.todo, title: "Пул", estimate: 60})
		late := f.task(t, taskSpec{column: f.backlog, title: "Не сделано", planDate: yesterday})
		f.task(t, taskSpec{column: f.todo, title: "Тяжёлое", tags: []int64{f.heavy}}) // «нет сил» on D+1
		f.task(t, taskSpec{column: f.workPool, title: "Сегодня", planDate: today})
		f.task(t, taskSpec{column: f.backlog, title: "Не пул"})
		f.task(t, taskSpec{column: f.todo, title: "В архиве", completed: true, archived: true})
		f.load(t)

		f.build(t, tomorrow)

		draft := f.draft(t, tomorrow)
		if want := []planning.DraftItem{{ID: late, Placed: true}, {ID: pool, Placed: true}}; !slices.Equal(draftItems(draft), want) {
			t.Fatalf("items: got %v, want %v", draftItems(draft), want)
		}

		first := draft.Items[0]
		if first.Reason != (planning.Reason{Kind: planning.ReasonNotDone, Date: yesterday}) || first.WorkMinutes != 30 || first.TagIDs == nil {
			t.Errorf("first item: got %+v", first)
		}

		if draft.Items[1].WorkMinutes != 60 || draft.Items[1].Reason.Kind != planning.ReasonNone {
			t.Errorf("second item: got %+v", draft.Items[1])
		}

		f.build(t, tomorrow)

		if got := f.rows(t, tomorrow); got != 2 {
			t.Errorf("rows after a second build: got %d, want 2", got)
		}
	})

	t.Run("the Day plan uses its capacity first", func(t *testing.T) {
		f := newFixture(t)
		f.task(t, taskSpec{column: f.doing, title: "В плане", estimate: 200, planDate: dayAfter})
		f.task(t, taskSpec{column: f.doing, title: "Выполнена", estimate: 200, planDate: dayAfter, completed: true})
		small := f.task(t, taskSpec{column: f.todo, title: "Малая", estimate: 40})
		f.task(t, taskSpec{column: f.todo, title: "Большая", estimate: 60})
		f.load(t)

		f.build(t, dayAfter)

		if want := []planning.DraftItem{{ID: small, Placed: true}}; !slices.Equal(draftItems(f.draft(t, dayAfter)), want) {
			t.Errorf("items: got %v, want %v", draftItems(f.draft(t, dayAfter)), want)
		}
	})

	t.Run("an empty build stores nothing and replaces the earlier draft", func(t *testing.T) {
		f := newFixture(t)
		pool := f.task(t, taskSpec{column: f.todo, title: "Пул"})
		f.load(t)

		f.build(t, tomorrow)

		if got := f.rows(t, tomorrow); got != 1 {
			t.Fatalf("rows: got %d, want 1", got)
		}

		f.exec(t, `UPDATE tasks SET plan_date = ? WHERE id = ?`, today, pool)
		f.build(t, tomorrow)

		if got := f.rows(t, tomorrow); got != 0 {
			t.Errorf("rows after an empty build: got %d, want 0", got)
		}

		if draft := f.draft(t, tomorrow); draft != nil {
			t.Errorf("draft: got %+v, want nil", draft)
		}
	})

	t.Run("the read filter", func(t *testing.T) {
		f := newFixture(t)
		first := f.task(t, taskSpec{column: f.todo, title: "Первая", position: 0})
		second := f.task(t, taskSpec{column: f.todo, title: "Вторая", position: 1})
		third := f.task(t, taskSpec{column: f.todo, title: "Третья", position: 2})
		f.load(t)
		f.build(t, tomorrow)

		f.exec(t, `UPDATE tasks SET plan_date = ? WHERE id = ?`, dayAfter, first)
		f.exec(t, `UPDATE tasks SET completed_at = 1 WHERE id = ?`, second)

		if want := []planning.DraftItem{{ID: third, Placed: true}}; !slices.Equal(draftItems(f.draft(t, tomorrow)), want) {
			t.Errorf("items: got %v, want %v", draftItems(f.draft(t, tomorrow)), want)
		}

		err := planstore.AcceptDraftItem(t.Context(), f.q, f.in, tomorrow, first, now.UnixMilli())
		if !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("accept a planned Task: got %v, want ErrNoDraft", err)
		}

		f.exec(t, `DELETE FROM tasks WHERE id = ?`, third)

		if draft := f.draft(t, tomorrow); draft != nil {
			t.Errorf("draft: got %+v, want nil", draft)
		}

		if got := f.rows(t, tomorrow); got != 2 {
			t.Errorf("rows after the cascade: got %d, want 2", got)
		}
	})

	t.Run("a date before today is never read", func(t *testing.T) {
		f := newFixture(t)
		pool := f.task(t, taskSpec{column: f.todo, title: "Пул"})
		f.load(t)
		f.exec(t, `INSERT INTO plan_draft_items (draft_date, task_id, position, placed, created_at) VALUES (?, ?, 0, 1, 1)`, yesterday, pool)

		if draft := f.draft(t, yesterday); draft != nil {
			t.Errorf("draft: got %+v, want nil", draft)
		}

		if err := planstore.AcceptDraft(t.Context(), f.q, f.in, yesterday, now.UnixMilli()); !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("AcceptDraft: got %v, want ErrNoDraft", err)
		}

		if err := planstore.RemoveDraftItem(t.Context(), f.q, f.in, yesterday, pool); !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("RemoveDraftItem: got %v, want ErrNoDraft", err)
		}

		if planDate, version := f.planDateOf(t, pool); planDate != "" || version != 1 {
			t.Errorf("Task: got %q v%d, want no Plan date v1", planDate, version)
		}
	})

	t.Run("accept and remove, the last placed Task discards the draft", func(t *testing.T) {
		f := newFixture(t)
		a := f.task(t, taskSpec{column: f.todo, title: "А", position: 0})
		b := f.task(t, taskSpec{column: f.todo, title: "Б", position: 1})
		big := f.task(t, taskSpec{column: f.todo, title: "Большая", position: 2, estimate: 300})
		f.load(t)
		f.build(t, tomorrow)

		if want := []planning.DraftItem{{ID: a, Placed: true}, {ID: b, Placed: true}, {ID: big, Placed: false}}; !slices.Equal(draftItems(f.draft(t, tomorrow)), want) {
			t.Fatalf("items: got %v, want %v", draftItems(f.draft(t, tomorrow)), want)
		}

		if err := planstore.AcceptDraftItem(t.Context(), f.q, f.in, tomorrow, big, now.UnixMilli()); !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("accept a Task that is not placed: got %v, want ErrNoDraft", err)
		}

		if err := planstore.RemoveDraftItem(t.Context(), f.q, f.in, tomorrow, a); err != nil {
			t.Fatalf("RemoveDraftItem: %v", err)
		}

		if planDate, version := f.planDateOf(t, a); planDate != "" || version != 1 {
			t.Errorf("removed Task: got %q v%d, want unchanged", planDate, version)
		}

		if err := planstore.AcceptDraftItem(t.Context(), f.q, f.in, tomorrow, b, now.UnixMilli()); err != nil {
			t.Fatalf("AcceptDraftItem: %v", err)
		}

		if planDate, version := f.planDateOf(t, b); planDate != tomorrow || version != 2 {
			t.Errorf("accepted Task: got %q v%d, want %s v2", planDate, version, tomorrow)
		}

		if got := f.rows(t, tomorrow); got != 0 {
			t.Errorf("rows after the last placed Task: got %d, want 0", got)
		}
	})

	t.Run("AcceptDraft plans every placed Task", func(t *testing.T) {
		f := newFixture(t)
		a := f.task(t, taskSpec{column: f.todo, title: "А", position: 0})
		big := f.task(t, taskSpec{column: f.todo, title: "Большая", position: 1, estimate: 300})
		f.load(t)
		f.build(t, tomorrow)

		if err := planstore.AcceptDraft(t.Context(), f.q, f.in, tomorrow, now.UnixMilli()); err != nil {
			t.Fatalf("AcceptDraft: %v", err)
		}

		if planDate, version := f.planDateOf(t, a); planDate != tomorrow || version != 2 {
			t.Errorf("placed Task: got %q v%d, want %s v2", planDate, version, tomorrow)
		}

		if planDate, version := f.planDateOf(t, big); planDate != "" || version != 1 {
			t.Errorf("Task not placed: got %q v%d, want unchanged", planDate, version)
		}

		if got := f.rows(t, tomorrow); got != 0 {
			t.Errorf("rows: got %d, want 0", got)
		}

		if err := planstore.AcceptDraft(t.Context(), f.q, f.in, tomorrow, now.UnixMilli()); !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("second AcceptDraft: got %v, want ErrNoDraft", err)
		}
	})

	t.Run("a draft of only Tasks that are not placed (F-12 (a))", func(t *testing.T) {
		f := newFixture(t)
		x := f.task(t, taskSpec{column: f.todo, title: "Х", position: 0, estimate: 300})
		y := f.task(t, taskSpec{column: f.todo, title: "У", position: 1, estimate: 400})
		f.load(t)
		f.build(t, tomorrow)

		if want := []planning.DraftItem{{ID: x, Placed: false}, {ID: y, Placed: false}}; !slices.Equal(draftItems(f.draft(t, tomorrow)), want) {
			t.Fatalf("items: got %v, want %v", draftItems(f.draft(t, tomorrow)), want)
		}

		if err := planstore.AcceptDraft(t.Context(), f.q, f.in, tomorrow, now.UnixMilli()); !errors.Is(err, planstore.ErrNoDraft) {
			t.Errorf("AcceptDraft: got %v, want ErrNoDraft", err)
		}

		if err := planstore.RemoveDraftItem(t.Context(), f.q, f.in, tomorrow, x); err != nil {
			t.Fatalf("RemoveDraftItem: %v", err)
		}

		if want := []planning.DraftItem{{ID: y, Placed: false}}; !slices.Equal(draftItems(f.draft(t, tomorrow)), want) {
			t.Errorf("items after one removal: got %v, want %v", draftItems(f.draft(t, tomorrow)), want)
		}

		if err := planstore.RemoveDraftItem(t.Context(), f.q, f.in, tomorrow, y); err != nil {
			t.Fatalf("RemoveDraftItem: %v", err)
		}

		if draft := f.draft(t, tomorrow); draft != nil || f.rows(t, tomorrow) != 0 {
			t.Errorf("draft after the last removal: got %+v, want none", draft)
		}
	})
}
