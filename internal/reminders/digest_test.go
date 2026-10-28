package reminders

import (
	"context"
	"database/sql"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/seed"
	"microjira/internal/tz"
)

// digestTextOrder returns the index of each needle in text, so a test proves
// the section order of P-16.2.
func digestTextOrder(t *testing.T, text string, needles []string) []int {
	t.Helper()

	indexes := make([]int, 0, len(needles))

	for _, needle := range needles {
		index := strings.Index(text, needle)
		if index < 0 {
			t.Fatalf("text %q does not contain %q", text, needle)
		}

		indexes = append(indexes, index)
	}

	return indexes
}

// TestDigest proves AC-6: the Daily Digest at 09:00 local, once a day, with the
// P-8 section order, the Muted Tasks included and the two tied Projects ordered
// by Title, then Task id.
func TestDigest(t *testing.T) {
	t.Run("one Digest with the three sections", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 5, 59, 0, 0, time.UTC))
		e.link()
		e.lead(0)
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		home := e.project("Дом")
		done := e.column(home, "Готово", true, 1)
		work := e.column(home, "В работе", false, 0)

		e.task(home, work, "Просроченная", "2026-10-13", "18:00", testDeadlineSetAt)
		e.task(home, work, "Сегодня вечером", "2026-10-14", "18:00", testDeadlineSetAt)
		e.task(home, work, "Сегодня без времени", "2026-10-14", "", testDeadlineSetAt)
		e.task(home, work, "Завтра утром", "2026-10-15", "09:00", testDeadlineSetAt)
		e.task(home, work, "Завтра без времени", "2026-10-15", "", testDeadlineSetAt)
		muted := e.task(home, work, "Тихая", "2026-10-14", "20:00", testDeadlineSetAt)
		completed := e.task(home, done, "Выполненная", "2026-10-14", "17:00", testDeadlineSetAt)
		archived := e.task(home, done, "В архиве", "2026-10-14", "16:00", testDeadlineSetAt)

		e.exec(`UPDATE tasks SET muted = 1 WHERE id = ?`, muted)

		now := e.clock.Now().UnixMilli()
		e.exec(`UPDATE tasks SET completed_at = ? WHERE id = ?`, now, completed)
		e.exec(`UPDATE tasks SET completed_at = ?, archived_at = ? WHERE id = ?`, now, now, archived)

		// Exactly 09:00 local: the Digest is due.
		e.clock.Set(time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1", len(sent))
		}

		text := sent[0].Text

		order := digestTextOrder(t, text, []string{"<b>Просрочено</b>", "<b>Сегодня</b>", "<b>Завтра</b>"})
		if order[0] >= order[1] || order[1] >= order[2] {
			t.Errorf("section order: got %v, want Просрочено < Сегодня < Завтра", order)
		}

		for _, title := range []string{
			"Просроченная", "Сегодня вечером", "Сегодня без времени",
			"Завтра утром", "Завтра без времени", "Тихая",
		} {
			if !strings.Contains(text, title) {
				t.Errorf("Digest %q does not list %q", text, title)
			}
		}

		for _, title := range []string{"Выполненная", "В архиве"} {
			if strings.Contains(text, title) {
				t.Errorf("Digest %q lists %q, which is Completed or Archived", text, title)
			}
		}

		// Today: the timed Task by time, then the date-only one.
		todayOrder := digestTextOrder(t, text, []string{"Сегодня вечером", "Сегодня без времени"})
		if todayOrder[0] >= todayOrder[1] {
			t.Errorf("Today order: got %v, want the timed Task before the date-only one", todayOrder)
		}

		// The muted Task is there, and the row is the one planned Digest.
		row := e.logRowOf("digest:2026-10-14")
		if row.Status != "sent" || !row.MessageID.Valid || row.Kind != kindDigest {
			t.Errorf("digest row: got kind %q status %q message id %v", row.Kind, row.Status, row.MessageID)
		}

		wantFireAt, err := tz.DeadlineAt("2026-10-14", "09:00", e.location)
		if err != nil {
			t.Fatalf("DeadlineAt: %v", err)
		}

		if row.FireAt != wantFireAt.UnixMilli() {
			t.Errorf("fire_at: got %d, want %d", row.FireAt, wantFireAt.UnixMilli())
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}

		// A second pass the same day sends nothing.
		e.clock.Set(time.Date(2026, 10, 14, 6, 30, 0, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 1 {
			t.Errorf("sends after a second pass: got %d, want 1", got)
		}
	})

	t.Run("an empty day records the date and sends nothing", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}

		if got := e.logCount(); got != 0 {
			t.Errorf("reminder_log rows: got %d, want 0", got)
		}
	})

	t.Run("a start at noon sends the Digest of the same local date", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC))
		e.link()
		e.lead(0)
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		home := e.project("Дом")
		column := e.column(home, "В работе", false, 0)
		e.task(home, column, "Сегодня вечером", "2026-10-14", "18:00", testDeadlineSetAt)

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1 Digest", len(sent))
		}

		if !strings.Contains(sent[0].Text, "Сегодня вечером") {
			t.Errorf("Digest %q does not list the Task due today", sent[0].Text)
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}
	})

	t.Run("ties order by Project key, Title, then Task id", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
		e.link()
		e.lead(0)
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		// `projects.name_key` is UNIQUE, so the AC's «дом» / «Дом » pair cannot
		// exist in the schema; two distinct keys prove the first sort key, and
		// the tasks of one Project prove the two ties behind it.
		home := e.project("Дом")
		work := e.project("Работа")
		homeColumn := e.column(home, "В работе", false, 0)
		workColumn := e.column(work, "В работе", false, 0)

		// «дом» sorts before «работа», so all tasks of Дом come first; inside
		// Дом the Title decides, and the same Title falls back to the Task id.
		homeLast := e.task(home, homeColumn, "Я", "2026-10-14", "18:00", testDeadlineSetAt)
		workFirst := e.task(work, workColumn, "А", "2026-10-14", "18:00", testDeadlineSetAt)
		firstID := e.task(home, homeColumn, "А", "2026-10-14", "18:00", testDeadlineSetAt)
		secondID := e.task(home, homeColumn, "Б", "2026-10-14", "18:00", testDeadlineSetAt)
		thirdID := e.task(home, homeColumn, "В", "2026-10-14", "18:00", testDeadlineSetAt)
		fourthID := e.task(home, homeColumn, "В", "2026-10-14", "18:00", testDeadlineSetAt)

		rows, err := e.q.ListDigestTasks(context.Background(), sql.NullString{String: "2026-10-15", Valid: true})
		if err != nil {
			t.Fatalf("ListDigestTasks: %v", err)
		}

		_, dueToday, _ := digestSections(rows, e.clock.Now().UnixMilli(), "2026-10-14", "2026-10-15")

		var ids []int64

		for _, row := range dueToday {
			ids = append(ids, row.ID)
		}

		want := []int64{firstID, secondID, thirdID, fourthID, homeLast, workFirst}

		if len(ids) != len(want) {
			t.Fatalf("Today rows: got %d, want %d", len(ids), len(want))
		}

		for index := range want {
			if ids[index] != want[index] {
				t.Errorf("Today row %d: got id %d, want %d (order %v)", index, ids[index], want[index], ids)
			}
		}
	})
}

// lastDigestDate reads settings.last_digest_date of the test Instance.
func (e *env) lastDigestDate() string {
	e.t.Helper()

	var date sql.NullString

	if err := e.db.QueryRowContext(context.Background(),
		`SELECT last_digest_date FROM settings WHERE id = 1`).Scan(&date); err != nil {
		e.t.Fatalf("read last_digest_date: %v", err)
	}

	return date.String
}

// TestDigestDST proves AC-7: in Europe/Berlin on the day Summer time starts the
// Digest fires at 07:00:00Z, and Quiet hours follow the local clock.
func TestDigestDST(t *testing.T) {
	e := newEnv(t, time.Date(2026, 3, 29, 5, 59, 10, 0, time.UTC))
	e.link()
	e.lead(0)
	e.settingsRow("Europe/Berlin", testPublicURL, "2026-03-28")

	project := e.project("Дом")
	column := e.column(project, "В работе", false, 0)

	// The Deadline was set the day before the March pass.
	marchSetAt := time.Date(2026, 3, 28, 8, 0, 0, 0, time.UTC)

	// 07:59 local is 05:59Z (Summer time already began), inside Quiet hours.
	e.task(project, column, "Ранняя", "2026-03-29", "07:59", marchSetAt)
	// 10:00 local is 08:00Z; the Digest lists it as due today.
	e.task(project, column, "Сегодня", "2026-03-29", "10:00", marchSetAt)

	e.tick()

	sent := e.sent()
	if len(sent) != 1 {
		t.Fatalf("sends at 07:59 local: got %d, want the one early Reminder", len(sent))
	}

	if !sent[0].DisableNotification {
		t.Errorf("the early Reminder is silent at 07:59 local, got DisableNotification false")
	}

	// 08:59 local: the Digest is not due yet.
	e.clock.Set(time.Date(2026, 3, 29, 6, 59, 59, 0, time.UTC))
	e.tick()

	if got := len(e.sent()); got != 1 {
		t.Errorf("sends at 08:59 local: got %d, want still 1", got)
	}

	// 09:00 local is 07:00:00Z on the day the clocks went forward.
	e.clock.Set(time.Date(2026, 3, 29, 7, 0, 0, 0, time.UTC))
	e.tick()

	sent = e.sent()
	if len(sent) != 2 {
		t.Fatalf("sends at 09:00 local: got %d, want the Digest as the second", len(sent))
	}

	if !strings.Contains(sent[1].Text, "<b>Сегодня</b>") {
		t.Errorf("Digest %q does not have the Today section", sent[1].Text)
	}

	if sent[1].DisableNotification {
		t.Errorf("the Digest at 09:00 local is outside Quiet hours, got DisableNotification true")
	}

	if got := e.lastDigestDate(); got != "2026-03-29" {
		t.Errorf("last_digest_date: got %q, want 2026-03-29", got)
	}
}

// TestLateAndMissed proves AC-8: the one missed message per start lists the
// moments of downtime, a moment after the start is skipped silently and a
// second pass sends no second message.
func TestLateAndMissed(t *testing.T) {
	t.Run("old moments become one missed message", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 17, 0, 0, 0, time.UTC))
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)

		// Two hours, twenty minutes and ten minutes old at the start.
		e.task(project, column, "Двухчасовая", "2026-10-14", "18:00", testDeadlineSetAt)
		e.task(project, column, "Двадцатиминутная", "2026-10-14", "19:40", testDeadlineSetAt)
		tenMinutes := e.task(project, column, "Десятиминутная", "2026-10-14", "19:50", testDeadlineSetAt)

		e.tick()

		sent := e.sent()
		if len(sent) != 2 {
			t.Fatalf("sends: got %d, want the missed message and the 10-minute Reminder", len(sent))
		}

		missed := sent[0].Text
		if !strings.HasPrefix(missed, "Пока сервер был недоступен, пропущены напоминания:\n") {
			t.Errorf("missed message %q does not start with the header", missed)
		}

		order := digestTextOrder(t, missed, []string{"Двухчасовая", "Двадцатиминутная"})
		if order[0] >= order[1] {
			t.Errorf("missed order: got %v, want the 2 h moment before the 20 min one", order)
		}

		if strings.Contains(missed, "Десятиминутная") {
			t.Errorf("missed message %q lists the 10-minute moment, which is sent normally", missed)
		}

		if !strings.Contains(sent[1].Text, "Десятиминутная") {
			t.Errorf("second send %q is not the 10-minute Reminder", sent[1].Text)
		}

		// Two skipped rows, one missed row and the sent Reminder.
		if got := e.logCount(); got != 4 {
			t.Errorf("reminder_log rows: got %d, want 4", got)
		}

		if row := e.logRowOf("missed:" + strconvMillis(t, e.engine.startedAt)); row.Kind != kindMissed || row.Status != "sent" {
			t.Errorf("missed row: got kind %q status %q, want missed/sent", row.Kind, row.Status)
		}

		if !e.logRowOf(dueKeyOf(e, tenMinutes)).MessageID.Valid {
			t.Errorf("the 10-minute Reminder row has no message id")
		}

		// A second pass sends no second missed message.
		e.clock.Set(time.Date(2026, 10, 14, 17, 1, 0, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 2 {
			t.Errorf("sends after a second pass: got %d, want 2", got)
		}
	})

	t.Run("a late moment after the start is skipped silently", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 17, 0, 0, 0, time.UTC))
		e.link()
		e.lead(0)

		project := e.project("Дом")
		column := e.column(project, "В работе", false, 0)
		task := e.task(project, column, "Поздняя", "2026-10-14", "20:10", testDeadlineSetAt)

		// 20:10 local is 17:10Z; the pass runs 20 minutes later, after the start.
		e.clock.Set(time.Date(2026, 10, 14, 17, 30, 0, 0, time.UTC))
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		row := e.logRowOf(dueKeyOf(e, task))
		if row.Status != "skipped" {
			t.Errorf("row status: got %q, want skipped", row.Status)
		}

		var missed int64

		if err := e.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM reminder_log WHERE kind = 'missed'`).Scan(&missed); err != nil {
			t.Fatalf("count missed rows: %v", err)
		}

		if missed != 0 {
			t.Errorf("missed rows: got %d, want 0", missed)
		}
	})
}

// strconvMillis is the Unix milliseconds of a moment as a string.
func strconvMillis(t *testing.T, moment time.Time) string {
	t.Helper()

	return strconv.FormatInt(moment.UnixMilli(), 10)
}

// TestDigestDayPlan proves task 054 AC-10 in the engine: the section «План на
// сегодня» after «Завтра» with today's Day plan that is not Completed, in Day
// plan order, and the skip rule that counts it as a section (P-16.2, phase C1).
func TestDigestDayPlan(t *testing.T) {
	t.Run("seeded", func(t *testing.T) {
		// The reference now of seed.md: 11:00 in Moscow, the Digest time
		// 09:00 has passed.
		e := newEnv(t, time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))
		e.link()

		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatalf("open the root: %v", err)
		}

		t.Cleanup(func() {
			if err := root.Close(); err != nil {
				t.Errorf("close the root: %v", err)
			}
		})

		if _, err := seed.Run(t.Context(), e.db, root, e.clock); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}

		e.exec(`UPDATE settings SET last_digest_date = NULL WHERE id = 1`)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want the one Digest", len(sent))
		}

		text := sent[0].Text

		order := digestTextOrder(t, text, []string{
			"<b>Просрочено</b>", "<b>Сегодня</b>", "<b>Завтра</b>", "<b>План на сегодня</b>",
		})
		if order[0] >= order[1] || order[1] >= order[2] || order[2] >= order[3] {
			t.Errorf("section order: got %v, want Просрочено < Сегодня < Завтра < План на сегодня", order)
		}

		plan := text[order[3]:]
		want := "<b>План на сегодня</b>\n" +
			"• Подготовить отчёт за квартал\n" +
			"• Починить кран на кухне\n" +
			"• Выбрать плитку для ванной"

		if plan != want {
			t.Errorf("plan section: got %q, want %q", plan, want)
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}
	})

	t.Run("plan_only", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		home := e.project("Дом")
		column := e.column(home, "В работе", false, 0)
		id := e.task(home, column, "Без срока", "", "", time.Time{})
		e.exec(`UPDATE tasks SET plan_date = '2026-10-14' WHERE id = ?`, id)

		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1 Digest", len(sent))
		}

		if want := "<b>План на сегодня</b>\n• Без срока"; sent[0].Text != want {
			t.Errorf("text: got %q, want %q", sent[0].Text, want)
		}
	})

	t.Run("a Completed plan only is an empty day", func(t *testing.T) {
		e := newEnv(t, time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
		e.link()
		e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

		home := e.project("Дом")
		done := e.column(home, "Готово", true, 0)
		id := e.task(home, done, "Сделанная", "", "", time.Time{})
		e.exec(`UPDATE tasks SET plan_date = '2026-10-14', completed_at = 1 WHERE id = ?`, id)

		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}
	})
}

// conflictDay sets up the Instance of TestDigestConflicts at 09:00 in Moscow on
// 2026-10-14: the Cycle on with «Дни менструации → тег нет сил» («нет сил»
// holds «тяжёлое» in its incompatible list) and a period logged from today,
// and «Тяжёлая задача» with the Tag «тяжёлое», planned on 2026-10-16 and in
// conflict there. It answers the Task's Project, Column and id.
func conflictDay(t *testing.T) (*env, int64, int64, int64) {
	t.Helper()

	e := newEnv(t, time.Date(2026, 10, 14, 6, 0, 0, 0, time.UTC))
	e.link()
	e.settingsRow("Europe/Moscow", testPublicURL, "2026-10-13")

	tag := `INSERT INTO tags (name, name_key, created_at, updated_at) VALUES (?, ?, 1, 1)`
	e.exec(tag, "нет сил", "нет сил")
	e.exec(tag, "тяжёлое", "тяжёлое")
	e.exec(`INSERT INTO tag_incompatibilities (tag_id, incompatible_tag_id)
		SELECT a.id, b.id FROM tags AS a, tags AS b WHERE a.name = 'нет сил' AND b.name = 'тяжёлое'`)
	e.exec(`UPDATE settings SET cycle_enabled = 1, cycle_period_tag_id = (SELECT id FROM tags WHERE name = 'нет сил')
		WHERE id = 1`)
	e.exec(`INSERT INTO cycle_periods (start_date, created_at, updated_at) VALUES ('2026-10-14', 1, 1)`)

	home := e.project("Дом")
	column := e.column(home, "В работе", false, 0)
	id := e.task(home, column, "Тяжёлая задача", "", "", time.Time{})
	e.exec(`UPDATE tasks SET plan_date = '2026-10-16' WHERE id = ?`, id)
	e.exec(`INSERT INTO task_tags (task_id, tag_id) SELECT ?, id FROM tags WHERE name = 'тяжёлое'`, id)
	e.exec(`INSERT INTO plan_conflicts (task_id, plan_date, created_at) VALUES (?, '2026-10-16', 1)`, id)

	return e, home, column, id
}

// TestDigestConflicts proves task 062 AC-5: with an active Conflict the last
// paragraph of the Digest is «В плане есть конфликты», with no Tag, Cycle date
// or Title of the Conflict; a Digest of that line only is sent; once the
// Conflict has ended, an otherwise empty Digest is skipped (P-16.2 phase D,
// ADR 0007).
func TestDigestConflicts(t *testing.T) {
	t.Run("the line only", func(t *testing.T) {
		e, _, _, _ := conflictDay(t)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1 Digest", len(sent))
		}

		if want := "В плане есть конфликты"; sent[0].Text != want {
			t.Errorf("text: got %q, want %q", sent[0].Text, want)
		}

		for _, leak := range []string{"нет сил", "тяжёлое", "Тяжёлая задача", "2026", "16", "окт"} {
			if strings.Contains(sent[0].Text, leak) {
				t.Errorf("text %q shows %q", sent[0].Text, leak)
			}
		}
	})

	t.Run("the last paragraph after the sections", func(t *testing.T) {
		e, home, column, _ := conflictDay(t)
		e.task(home, column, "Сегодня вечером", "2026-10-14", "18:00", testDeadlineSetAt)
		e.tick()

		sent := e.sent()
		if len(sent) != 1 {
			t.Fatalf("sends: got %d, want 1 Digest", len(sent))
		}

		text := sent[0].Text
		if !strings.HasPrefix(text, "<b>Сегодня</b>") || !strings.HasSuffix(text, "\n\nВ плане есть конфликты") {
			t.Errorf("text: got %q, want the section «Сегодня», then the Conflict line last", text)
		}
	})

	t.Run("an ended Conflict leaves an empty day", func(t *testing.T) {
		e, _, _, id := conflictDay(t)

		// The Task suits its date again: it has no Tag left.
		e.exec(`DELETE FROM task_tags WHERE task_id = ?`, id)
		e.tick()

		if got := len(e.sent()); got != 0 {
			t.Errorf("sends: got %d, want 0", got)
		}

		if got := e.lastDigestDate(); got != "2026-10-14" {
			t.Errorf("last_digest_date: got %q, want 2026-10-14", got)
		}

		var rows int
		if err := e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM plan_conflicts`).Scan(&rows); err != nil {
			t.Fatal(err)
		}

		if rows != 0 {
			t.Errorf("plan_conflicts rows: got %d, want 0 (the ended Conflict is deleted)", rows)
		}
	})
}
