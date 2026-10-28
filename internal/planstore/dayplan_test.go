// dayplan_test.go proves AC-5 and AC-7 of task 054 at the store level: the Day
// plan groups, the capacity total, the warnings and the Pool list read from a
// real migrated data directory with fixture rows written by SQL.
package planstore_test

import (
	"database/sql"
	"log/slog"
	"slices"
	"testing"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db"
	"microjira/internal/db/store"
	"microjira/internal/planning"
	"microjira/internal/planstore"
	"microjira/internal/tz"
)

// now is the reference now of seed.md: 2026-10-14 11:00 in Moscow.
var now = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// fixture is one migrated data directory with the rows of the tests.
type fixture struct {
	db *sql.DB
	q  *store.Queries
	in planstore.Inputs

	todo, doing, done, backlog, workPool int64 // Column ids
	dacha, noEnergy, heavy, health       int64 // Tag ids
}

// exec runs one SQL write of the setup and answers the new row id.
func (f *fixture) exec(t *testing.T, query string, args ...any) int64 {
	t.Helper()

	result, err := f.db.ExecContext(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("last id: %v", err)
	}

	return id
}

// taskSpec is the part of a Task row a test sets; zero values are NULL.
type taskSpec struct {
	column       int64
	position     int
	title        string
	estimate     int
	deadlineDate string
	deadlineAt   int64
	planDate     string
	completed    bool
	archived     bool
	tags         []int64
}

// nullable turns a zero value into NULL.
func nullable[T comparable](value T) any {
	var zero T
	if value == zero {
		return nil
	}

	return value
}

// task writes one Task of the first Project that owns spec.column.
func (f *fixture) task(t *testing.T, spec taskSpec) int64 {
	t.Helper()

	var completedAt, archivedAt any
	if spec.completed {
		completedAt = now.UnixMilli()
	}

	if spec.archived {
		archivedAt = now.UnixMilli()
	}

	id := f.exec(t, `INSERT INTO tasks (project_id, column_id, position, title, estimate_minutes, deadline_date,
		deadline_at, plan_date, completed_at, archived_at, created_at, updated_at)
		VALUES ((SELECT project_id FROM columns WHERE id = ?), ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 1)`,
		spec.column, spec.column, spec.position, spec.title, nullable(spec.estimate), nullable(spec.deadlineDate),
		nullable(spec.deadlineAt), nullable(spec.planDate), completedAt, archivedAt)

	for _, tag := range spec.tags {
		f.exec(t, `INSERT INTO task_tags (task_id, tag_id) VALUES (?, ?)`, id, tag)
	}

	return id
}

// newFixture opens a data directory with two Projects («Дом»: «Сделать»
// (Pool), «В работе», «Готово» (Final); «Работа»: «Бэклог», «Сделать» (Pool)),
// the Tags «дача», «нет сил» (incompatible «тяжёлое»), «тяжёлое», «здоровье»
// (default high), and the Day rules «дача» on 2026-10-19 and «нет сил» on
// 2026-10-15; the Day capacity is 240.
func newFixture(t *testing.T) *fixture {
	t.Helper()

	handle, err := db.OpenDataDir(t.Context(), t.TempDir(), clock.NewFake(now), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close the data dir: %v", err)
		}
	})

	f := &fixture{db: handle.DB, q: store.New(handle.DB)}

	f.exec(t, `UPDATE settings SET time_zone = 'Europe/Moscow', day_capacity_minutes = 240 WHERE id = 1`)

	home := f.exec(t, `INSERT INTO projects (name, name_key, position, created_at, updated_at) VALUES ('Дом', 'дом', 0, 1, 1)`)
	work := f.exec(t, `INSERT INTO projects (name, name_key, position, created_at, updated_at) VALUES ('Работа', 'работа', 1, 1, 1)`)

	column := `INSERT INTO columns (project_id, name, name_key, is_final, is_pool, position, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, 1)`
	f.todo = f.exec(t, column, home, "Сделать", "сделать", 0, 1, 0)
	f.doing = f.exec(t, column, home, "В работе", "в работе", 0, 0, 1)
	f.done = f.exec(t, column, home, "Готово", "готово", 1, 0, 2)
	f.backlog = f.exec(t, column, work, "Бэклог", "бэклог", 0, 0, 0)
	f.workPool = f.exec(t, column, work, "Сделать", "сделать", 0, 1, 1)

	tag := `INSERT INTO tags (name, name_key, default_importance, created_at, updated_at) VALUES (?, ?, ?, 1, 1)`
	f.dacha = f.exec(t, tag, "дача", "дача", nil)
	f.noEnergy = f.exec(t, tag, "нет сил", "нет сил", nil)
	f.heavy = f.exec(t, tag, "тяжёлое", "тяжёлое", nil)
	f.health = f.exec(t, tag, "здоровье", "здоровье", "high")
	f.exec(t, `INSERT INTO tag_incompatibilities (tag_id, incompatible_tag_id) VALUES (?, ?)`, f.noEnergy, f.heavy)

	rule := `INSERT INTO day_rules (tag_id, start_date, end_date, created_at, updated_at) VALUES (?, ?, ?, 1, 1)`
	f.exec(t, rule, f.dacha, "2026-10-19", "2026-10-19")
	f.exec(t, rule, f.noEnergy, "2026-10-15", "2026-10-15")

	return f
}

// load reads the planning inputs at now in Moscow.
func (f *fixture) load(t *testing.T) {
	t.Helper()

	location, err := tz.LoadOwnerLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}

	f.in, err = planstore.Load(t.Context(), f.q, location, now)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
}

// dayPlan reads the Day plan of date.
func (f *fixture) dayPlan(t *testing.T, date string) planstore.Plan {
	t.Helper()

	plan, err := planstore.DayPlan(t.Context(), f.q, f.in, date)
	if err != nil {
		t.Fatalf("DayPlan(%s): %v", date, err)
	}

	return plan
}

// titlesOf answers the Titles of Day plan rows, in order.
func titlesOf(tasks []planstore.DayPlanTask) []string {
	titles := make([]string, 0, len(tasks))
	for _, task := range tasks {
		titles = append(titles, task.Title)
	}

	return titles
}

// rowOf answers the row with title.
func rowOf(t *testing.T, tasks []planstore.DayPlanTask, title string) planstore.DayPlanTask {
	t.Helper()

	for _, task := range tasks {
		if task.Title == title {
			return task
		}
	}

	t.Fatalf("no row %q in %v", title, titlesOf(tasks))

	return planstore.DayPlanTask{}
}

// wantNoWarnings proves empty warning lists and false flags.
func wantNoWarnings(t *testing.T, task planstore.DayPlanTask) {
	t.Helper()

	w := task.Warnings
	if w.MissingTagIDs == nil || w.IncompatibleTagIDs == nil || len(w.MissingTagIDs)+len(w.IncompatibleTagIDs) > 0 ||
		w.AfterDeadline || w.ExceedsDayCapacity {
		t.Errorf("%q warnings: got %+v, want empty lists and false flags", task.Title, w)
	}
}

// TestDayPlan proves the groups, the capacity total and the warnings of the Day
// plan (AC-5, AC-7).
func TestDayPlan(t *testing.T) {
	f := newFixture(t)

	// Deadline 2026-10-14, date-only: its moment is 00:00 of 15 Oct in Moscow.
	endOfToday := time.Date(2026, 10, 14, 21, 0, 0, 0, time.UTC).UnixMilli()

	f.task(t, taskSpec{
		column: f.doing, title: "Мимо", estimate: 300, deadlineDate: "2026-10-14", deadlineAt: endOfToday,
		planDate: "2026-10-15", tags: []int64{f.dacha, f.heavy},
	})
	f.task(t, taskSpec{column: f.doing, position: 1, title: "Без тегов", estimate: 60, planDate: "2026-10-15"})
	f.task(t, taskSpec{column: f.doing, position: 2, title: "Вчерашняя", planDate: "2026-10-13", tags: []int64{f.dacha, f.heavy}})
	f.task(t, taskSpec{
		column: f.done, title: "Сделанная", estimate: 600, deadlineDate: "2026-10-01", deadlineAt: endOfToday,
		planDate: "2026-10-14", completed: true, tags: []int64{f.dacha},
	})
	f.task(t, taskSpec{column: f.done, position: 1, title: "Архивная", planDate: "2026-10-14", completed: true, archived: true})

	estimated := f.task(t, taskSpec{column: f.doing, position: 3, title: "Оценка", estimate: 60, planDate: "2026-10-14"})
	f.exec(t, `INSERT INTO time_entries (task_id, work_date, minutes, created_at, updated_at) VALUES (?, '2026-10-14', 20, 1, 1)`, estimated)

	f.task(t, taskSpec{column: f.doing, position: 4, title: "без оценки", planDate: "2026-10-14", tags: []int64{f.health}})
	f.load(t)

	t.Run("today", func(t *testing.T) {
		plan := f.dayPlan(t, "2026-10-14")

		if plan.Date != "2026-10-14" || plan.Today != "2026-10-14" {
			t.Errorf("date, today: got %q, %q", plan.Date, plan.Today)
		}

		// без оценки is high (здоровье); Сделанная has a Deadline, Оценка none.
		if got, want := titlesOf(plan.Planned), []string{"без оценки", "Сделанная", "Оценка"}; !slices.Equal(got, want) {
			t.Errorf("planned: got %v, want %v", got, want)
		}

		if got, want := titlesOf(plan.NotDone), []string{"Вчерашняя"}; !slices.Equal(got, want) {
			t.Errorf("notDone: got %v, want %v", got, want)
		}

		if plan.CapacityTotalMinutes != 70 || plan.DayCapacityMinutes != 240 {
			t.Errorf("capacity: got %d of %d, want 70 of 240", plan.CapacityTotalMinutes, plan.DayCapacityMinutes)
		}

		if got := rowOf(t, plan.Planned, "Оценка"); got.WorkMinutes != 40 || got.SpentMinutes != 20 {
			t.Errorf("Оценка: work %d, spent %d, want 40, 20", got.WorkMinutes, got.SpentMinutes)
		}

		unestimated := rowOf(t, plan.Planned, "без оценки")
		if unestimated.WorkMinutes != 30 || unestimated.EffectiveImportance != planning.ImportanceHigh {
			t.Errorf("без оценки: work %d, importance %q, want 30, high", unestimated.WorkMinutes, unestimated.EffectiveImportance)
		}

		completed := rowOf(t, plan.Planned, "Сделанная")
		if completed.CompletedAt == nil || completed.SlackDays != nil || completed.Overdue {
			t.Errorf("Сделанная: completedAt %v, slack %v, overdue %v", completed.CompletedAt, completed.SlackDays, completed.Overdue)
		}

		wantNoWarnings(t, completed)

		notDone := plan.NotDone[0]
		wantNoWarnings(t, notDone)

		if !slices.Equal(notDone.TagIDs, []int64{f.dacha, f.heavy}) {
			t.Errorf("Вчерашняя tags: got %v, want [%d %d]", notDone.TagIDs, f.dacha, f.heavy)
		}
	})

	t.Run("yesterday", func(t *testing.T) {
		plan := f.dayPlan(t, "2026-10-13")

		if got := titlesOf(plan.Planned); !slices.Equal(got, []string{"Вчерашняя"}) {
			t.Errorf("planned: got %v, want [Вчерашняя]", got)
		}

		if len(plan.NotDone) != 0 || plan.NotDone == nil {
			t.Errorf("notDone: got %v, want []", titlesOf(plan.NotDone))
		}
	})

	t.Run("tomorrow with warnings", func(t *testing.T) {
		plan := f.dayPlan(t, "2026-10-15")

		if got, want := titlesOf(plan.Planned), []string{"Мимо", "Без тегов"}; !slices.Equal(got, want) {
			t.Errorf("planned: got %v, want %v", got, want)
		}

		if len(plan.NotDone) != 0 {
			t.Errorf("notDone: got %v, want []", titlesOf(plan.NotDone))
		}

		if !slices.Equal(plan.DateTagIDs, []int64{f.noEnergy}) {
			t.Errorf("dateTagIds: got %v, want [%d]", plan.DateTagIDs, f.noEnergy)
		}

		late := rowOf(t, plan.Planned, "Мимо")
		w := late.Warnings

		if !slices.Equal(w.MissingTagIDs, []int64{f.dacha}) || !slices.Equal(w.IncompatibleTagIDs, []int64{f.noEnergy}) ||
			!w.AfterDeadline || !w.ExceedsDayCapacity {
			t.Errorf("Мимо warnings: got %+v, want missing [%d], incompatible [%d], both flags", w, f.dacha, f.noEnergy)
		}

		// Slack counts from today: 300 minutes on the one date 2026-10-14.
		if late.SlackDays == nil || *late.SlackDays != -1 {
			t.Errorf("Мимо slack: got %v, want -1", late.SlackDays)
		}

		wantNoWarnings(t, rowOf(t, plan.Planned, "Без тегов"))
	})
}

// TestTodayPlan proves the Digest rows: today's Planned rows that are not
// Completed, in Day plan order.
func TestTodayPlan(t *testing.T) {
	f := newFixture(t)

	f.task(t, taskSpec{column: f.doing, title: "Б", planDate: "2026-10-14"})
	f.task(t, taskSpec{column: f.doing, position: 1, title: "а", planDate: "2026-10-14"})
	f.task(t, taskSpec{column: f.doing, position: 2, title: "Важная", planDate: "2026-10-14", tags: []int64{f.health}})
	f.task(t, taskSpec{column: f.done, title: "Готовая", planDate: "2026-10-14", completed: true})
	f.task(t, taskSpec{column: f.doing, position: 3, title: "Вчера", planDate: "2026-10-13"})
	f.load(t)

	tasks, err := planstore.TodayPlan(t.Context(), f.q, f.in)
	if err != nil {
		t.Fatalf("TodayPlan: %v", err)
	}

	if got, want := titlesOf(tasks), []string{"Важная", "а", "Б"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestPoolTasks proves the Pool list: the Tasks of every Pool column without a
// Plan date, in sidebar order, then by Position (AC-5).
func TestPoolTasks(t *testing.T) {
	f := newFixture(t)

	f.task(t, taskSpec{column: f.workPool, title: "Пул работы"})
	f.task(t, taskSpec{column: f.todo, position: 1, title: "Пул 1", tags: []int64{f.heavy, f.health}})
	f.task(t, taskSpec{column: f.todo, position: 0, title: "Пул 2"})
	f.task(t, taskSpec{column: f.todo, position: 2, title: "С планом", planDate: "2026-10-20"})
	f.task(t, taskSpec{column: f.doing, title: "Не пул"})
	f.task(t, taskSpec{column: f.backlog, title: "Бэклог не пул"})
	f.load(t)

	tasks, err := planstore.PoolTasks(t.Context(), f.q, f.in)
	if err != nil {
		t.Fatalf("PoolTasks: %v", err)
	}

	titles := make([]string, 0, len(tasks))
	for _, task := range tasks {
		titles = append(titles, task.Title)
	}

	if want := []string{"Пул 2", "Пул 1", "Пул работы"}; !slices.Equal(titles, want) {
		t.Fatalf("got %v, want %v", titles, want)
	}

	tagged := tasks[1]
	if !slices.Equal(tagged.TagIDs, []int64{f.health, f.heavy}) || tagged.EffectiveImportance != planning.ImportanceHigh {
		t.Errorf("Пул 1: tags %v, importance %q; want [%d %d], high", tagged.TagIDs, tagged.EffectiveImportance, f.health, f.heavy)
	}

	if tasks[0].TagIDs == nil || len(tasks[0].TagIDs) != 0 || tasks[0].EffectiveImportance != planning.ImportanceNormal {
		t.Errorf("Пул 2: tags %v, importance %q; want [], normal", tasks[0].TagIDs, tasks[0].EffectiveImportance)
	}
}

// TestDayPlanCycle pins the Cycle in Load and the Day plan (task 062 AC-1,
// P-23 phase D, P-29): a period from 2026-09-21 at the usual 28 and 5 predicts
// 2026-10-19 – 2026-10-23, 2026-11-16 – 2026-11-20 and 2026-12-14 – 2026-12-18;
// «нет сил» maps the period days, «здоровье» the 2 days before each start.
func TestDayPlanCycle(t *testing.T) {
	f := newFixture(t)

	f.exec(t, `UPDATE settings SET cycle_enabled = 1, cycle_period_tag_id = ?, cycle_pre_tag_id = ?, cycle_pre_days = 2
		WHERE id = 1`, f.noEnergy, f.health)
	f.exec(t, `INSERT INTO cycle_periods (start_date, created_at, updated_at) VALUES ('2026-09-21', 1, 1)`)

	heavy := f.task(t, taskSpec{column: f.todo, title: "Тяжёлое", planDate: "2026-10-20", tags: []int64{f.heavy}})
	health := f.task(t, taskSpec{column: f.todo, title: "Здоровье", planDate: "2026-10-16", tags: []int64{f.health}})

	f.load(t)

	if f.in.LastPredictedDate != "2026-12-18" {
		t.Errorf("LastPredictedDate = %q, want 2026-12-18", f.in.LastPredictedDate)
	}

	if !f.in.Binding[f.health] {
		t.Error("the mapped pre Tag «здоровье» does not bind")
	}

	cases := []struct {
		date            string
		tags, predicted []int64
	}{
		{"2026-10-19", []int64{f.dacha, f.noEnergy}, []int64{f.noEnergy}},
		{"2026-10-17", []int64{f.health}, []int64{f.health}},
		{"2026-09-22", []int64{f.noEnergy}, []int64{}}, // recorded: carried, not predicted
		{"2026-10-15", []int64{f.noEnergy}, []int64{}}, // a Day rule only
	}

	for _, c := range cases {
		plan := f.dayPlan(t, c.date)

		if !slices.Equal(plan.DateTagIDs, c.tags) || !slices.Equal(plan.PredictedTagIDs, c.predicted) {
			t.Errorf("%s: DateTagIDs %v PredictedTagIDs %v, want %v and %v",
				c.date, plan.DateTagIDs, plan.PredictedTagIDs, c.tags, c.predicted)
		}
	}

	if got := rowOf(t, f.dayPlan(t, "2026-10-20").Planned, "Тяжёлое").Warnings.IncompatibleTagIDs; !slices.Equal(got, []int64{f.noEnergy}) {
		t.Errorf("Тяжёлое on 2026-10-20: IncompatibleTagIDs %v, want [нет сил]", got)
	}

	if got := rowOf(t, f.dayPlan(t, "2026-10-16").Planned, "Здоровье").Warnings.MissingTagIDs; !slices.Equal(got, []int64{f.health}) {
		t.Errorf("Здоровье on 2026-10-16: MissingTagIDs %v, want [здоровье]", got)
	}

	// The Cycle off: no Cycle Tag, no mapped Tag binds, no last predicted date.
	f.exec(t, `UPDATE settings SET cycle_enabled = 0 WHERE id = 1`)
	f.load(t)

	plan := f.dayPlan(t, "2026-10-19")
	if !slices.Equal(plan.DateTagIDs, []int64{f.dacha}) || len(plan.PredictedTagIDs) != 0 || plan.PredictedTagIDs == nil {
		t.Errorf("Cycle off, 2026-10-19: DateTagIDs %v PredictedTagIDs %#v, want [дача] and []", plan.DateTagIDs, plan.PredictedTagIDs)
	}

	if f.in.Binding[f.health] || f.in.LastPredictedDate != "" {
		t.Errorf("Cycle off: binding %v, LastPredictedDate %q", f.in.Binding, f.in.LastPredictedDate)
	}

	for date, id := range map[string]int64{"2026-10-20": heavy, "2026-10-16": health} {
		for _, task := range f.dayPlan(t, date).Planned {
			if task.ID == id && (len(task.Warnings.MissingTagIDs) > 0 || len(task.Warnings.IncompatibleTagIDs) > 0) {
				t.Errorf("Cycle off, %s: %s has warnings %+v", date, task.Title, task.Warnings)
			}
		}
	}
}
