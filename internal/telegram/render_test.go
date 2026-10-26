package telegram

import (
	"strings"
	"testing"
)

// The fixed "today" and public URL of the rendering tests: the AC values of
// docs/tasks/025-reminders.md.
const (
	testToday     = "2026-10-14"
	testPublicURL = "http://192.168.1.10:8080"
)

// testItem is the Task of AC-1: Project «Дом», Column «В работе», a Final column
// in the Project and a timed Deadline today at 18:00.
func testItem() ReminderItem {
	return ReminderItem{
		TaskID:         7,
		Title:          "Починить кран на кухне",
		ProjectName:    "Дом",
		ColumnName:     "В работе",
		DeadlineDate:   testToday,
		DeadlineTime:   "18:00",
		HasFinalColumn: true,
	}
}

// buttonTexts returns the texts of one button row, so a test compares copy
// without the data of each button.
func buttonTexts(buttons []Button) []string {
	texts := make([]string, 0, len(buttons))
	for _, button := range buttons {
		texts = append(texts, button.Text)
	}

	return texts
}

// TestRenderReminders proves the Reminder texts and buttons of AC-11: the exact
// copy of AC-1, escaping, the 200-rune cut, the date words of P-7, and the two
// rules that drop buttons.
func TestRenderReminders(t *testing.T) {
	t.Run("before matches AC-1", func(t *testing.T) {
		out := RenderBefore(testItem(), 60, testToday, testPublicURL)

		want := "⏰ Через 1 ч срок: <b>Починить кран на кухне</b>\n" +
			"Дом · В работе\n" +
			"Срок: сегодня, 18:00"
		if out.Text != want {
			t.Errorf("text:\n got %q\nwant %q", out.Text, want)
		}

		wantCallbacks := []Button{
			{Text: "Готово", Data: "v1:done:7"},
		}
		if !equalButtons(out.CallbackButtons, wantCallbacks) {
			t.Errorf("callback buttons: got %+v, want %+v", out.CallbackButtons, wantCallbacks)
		}

		wantURLs := []Button{
			{Text: "Открыть", Data: "http://192.168.1.10:8080/tasks/7"},
		}
		if !equalButtons(out.URLButtons, wantURLs) {
			t.Errorf("url buttons: got %+v, want %+v", out.URLButtons, wantURLs)
		}
	})

	t.Run("due matches AC-1", func(t *testing.T) {
		out := RenderDue(testItem(), testToday, testPublicURL)

		want := "⚠️ Срок наступил: <b>Починить кран на кухне</b>\nДом · В работе"
		if out.Text != want {
			t.Errorf("text:\n got %q\nwant %q", out.Text, want)
		}

		gotCallbacks := buttonTexts(out.CallbackButtons)
		wantCallbacks := []string{"Готово", "На завтра"}
		if strings.Join(gotCallbacks, "|") != strings.Join(wantCallbacks, "|") {
			t.Errorf("callback buttons: got %v, want %v", gotCallbacks, wantCallbacks)
		}

		if len(out.CallbackButtons) != 2 || out.CallbackButtons[1].Data != "v1:postpone:7" {
			t.Errorf("postpone button: got %+v, want v1:postpone:7", out.CallbackButtons)
		}
	})

	t.Run("escapes Title, Project and Column", func(t *testing.T) {
		item := testItem()
		item.Title = "a <b>&</b>"
		item.ProjectName = "A&B"
		item.ColumnName = "C<D>"

		out := RenderBefore(item, 60, testToday, "")

		want := "⏰ Через 1 ч срок: <b>a &lt;b&gt;&amp;&lt;/b&gt;</b>\n" +
			"A&amp;B · C&lt;D&gt;\n" +
			"Срок: сегодня, 18:00"
		if out.Text != want {
			t.Errorf("text:\n got %q\nwant %q", out.Text, want)
		}
	})

	t.Run("cuts a Title to 200 runes", func(t *testing.T) {
		item := testItem()
		item.Title = strings.Repeat("я", 250)

		out := RenderBefore(item, 60, testToday, "")

		start := strings.Index(out.Text, "<b>")
		end := strings.Index(out.Text, "</b>")
		if start < 0 || end < start {
			t.Fatalf("text has no bold Title: %q", out.Text)
		}

		title := out.Text[start+len("<b>") : end]
		if count := len([]rune(title)); count != maxTitleRunes {
			t.Errorf("Title runes: got %d, want %d", count, maxTitleRunes)
		}
	})

	t.Run("date words and months of P-7", func(t *testing.T) {
		cases := []struct {
			name string
			date string
			time string
			want string
		}{
			{"yesterday with time", "2026-10-13", "15:00", "Срок: вчера, 15:00"},
			{"tomorrow", "2026-10-15", "", "Срок: завтра"},
			{"same year", "2026-10-20", "", "Срок: 20 окт."},
			{"other year", "2027-10-20", "", "Срок: 20 окт. 2027"},
			{"summer month", "2026-06-05", "", "Срок: 5 июня"},
		}

		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				item := testItem()
				item.DeadlineDate = testCase.date
				item.DeadlineTime = testCase.time

				out := RenderBefore(item, 60, testToday, "")
				if !strings.Contains(out.Text, "\n"+testCase.want) {
					t.Errorf("text %q does not contain %q", out.Text, testCase.want)
				}
			})
		}
	})

	t.Run("lead labels", func(t *testing.T) {
		cases := map[int64]string{
			15:   "⏰ Через 15 мин срок:",
			60:   "⏰ Через 1 ч срок:",
			180:  "⏰ Через 3 ч срок:",
			1440: "⏰ Через 1 день срок:",
		}

		for lead, prefix := range cases {
			if out := RenderBefore(testItem(), lead, testToday, ""); !strings.HasPrefix(out.Text, prefix) {
				t.Errorf("lead %d: text %q does not start with %q", lead, out.Text, prefix)
			}
		}
	})

	t.Run("no Final column hides Готово", func(t *testing.T) {
		item := testItem()
		item.HasFinalColumn = false

		before := RenderBefore(item, 60, testToday, testPublicURL)
		if len(before.CallbackButtons) != 0 {
			t.Errorf("before callbacks: got %+v, want none", before.CallbackButtons)
		}

		due := RenderDue(item, testToday, testPublicURL)
		if got := buttonTexts(due.CallbackButtons); strings.Join(got, "|") != "На завтра" {
			t.Errorf("due callbacks: got %v, want «На завтра» only", got)
		}
	})

	t.Run("no public URL hides the URL buttons", func(t *testing.T) {
		for name, out := range map[string]OutMessage{
			"before": RenderBefore(testItem(), 60, testToday, ""),
			"due":    RenderDue(testItem(), testToday, ""),
			"digest": RenderDigest(DigestData{Overdue: []ReminderItem{testItem()}}, testToday, ""),
		} {
			if len(out.URLButtons) != 0 {
				t.Errorf("%s url buttons: got %+v, want none", name, out.URLButtons)
			}
		}
	})

	t.Run("utf16Len counts astral runes twice", func(t *testing.T) {
		if got := utf16Len("😀"); got != 2 {
			t.Errorf("utf16Len(😀): got %d, want 2", got)
		}
	})
}

// equalButtons compares two button rows by copy and data.
func equalButtons(got, want []Button) bool {
	if len(got) != len(want) {
		return false
	}

	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}

	return true
}

// TestRenderDigestLimits proves the Digest cut and the 4096-unit bound of AC-12,
// and the same cut of the missed message.
func TestRenderDigestLimits(t *testing.T) {
	t.Run("twenty overdue Tasks list 15 and five more", func(t *testing.T) {
		items := make([]ReminderItem, 0, 20)
		for index := range 20 {
			item := testItem()
			item.TaskID = int64(index + 1)
			item.Title = "Задача " + strings.Repeat("я", 5)
			item.DeadlineDate = "2026-10-13"
			items = append(items, item)
		}

		out := RenderDigest(DigestData{Overdue: items}, testToday, testPublicURL)

		if count := strings.Count(out.Text, "• "); count != 15 {
			t.Errorf("Task lines: got %d, want 15", count)
		}

		if !strings.Contains(out.Text, "и ещё 5") {
			t.Errorf("text %q does not end the section with «и ещё 5»", out.Text)
		}

		if !strings.HasPrefix(out.Text, "<b>Просрочено</b>\n") {
			t.Errorf("text %q does not start with the Overdue section", out.Text)
		}

		want := []Button{{Text: "Открыть «Сроки»", Data: testPublicURL + "/"}}
		if !equalButtons(out.URLButtons, want) {
			t.Errorf("url buttons: got %+v, want %+v", out.URLButtons, want)
		}
	})

	t.Run("forty-five long Titles stay within 4096 units", func(t *testing.T) {
		longTitle := strings.Repeat("Ж", 200)

		makeItems := func(day string) []ReminderItem {
			items := make([]ReminderItem, 0, 15)
			for index := range 15 {
				item := testItem()
				item.TaskID = int64(index + 1)
				item.Title = longTitle
				item.DeadlineDate = day
				items = append(items, item)
			}

			return items
		}

		overdue := makeItems("2026-10-13")
		dueToday := makeItems(testToday)
		dueTomorrow := makeItems("2026-10-15")

		out := RenderDigest(DigestData{Overdue: overdue, Today: dueToday, Tomorrow: dueTomorrow}, testToday, "")

		if got := utf16Len(out.Text); got > maxMessageLength {
			t.Errorf("Digest is %d UTF-16 units, want <= %d", got, maxMessageLength)
		}

		sections := strings.Split(out.Text, "\n\n")
		if len(sections) != 3 {
			t.Fatalf("sections: got %d, want 3: %q", len(sections), out.Text)
		}

		for index, section := range sections {
			lines := strings.Split(section, "\n")
			last := lines[len(lines)-1]
			if !strings.HasPrefix(last, "и ещё ") {
				t.Errorf("section %d ends with %q, want «и ещё N»", index, last)
			}
		}
	})

	t.Run("empty sections are left out", func(t *testing.T) {
		out := RenderDigest(DigestData{Today: []ReminderItem{testItem()}}, testToday, "")

		if !strings.HasPrefix(out.Text, "<b>Сегодня</b>\n") {
			t.Errorf("text %q does not start with the Today section", out.Text)
		}

		for _, absent := range []string{"Просрочено", "Завтра"} {
			if strings.Contains(out.Text, absent) {
				t.Errorf("text %q contains the empty section %q", out.Text, absent)
			}
		}
	})

	t.Run("missed is cut like a Digest section", func(t *testing.T) {
		items := make([]ReminderItem, 0, 20)
		for index := range 20 {
			item := testItem()
			item.TaskID = int64(index + 1)
			item.Title = strings.Repeat("Ж", 200)
			item.DeadlineDate = "2026-10-13"
			items = append(items, item)
		}

		out := RenderMissed(items, testToday)

		if !strings.HasPrefix(out.Text, "Пока сервер был недоступен, пропущены напоминания:\n") {
			t.Errorf("text %q does not start with the missed header", out.Text)
		}

		if count := strings.Count(out.Text, "• "); count != 15 {
			t.Errorf("Task lines: got %d, want 15", count)
		}

		if !strings.Contains(out.Text, "и ещё 5") {
			t.Errorf("text %q does not end with «и ещё 5»", out.Text)
		}

		if got := utf16Len(out.Text); got > maxMessageLength {
			t.Errorf("missed message is %d UTF-16 units, want <= %d", got, maxMessageLength)
		}

		if len(out.CallbackButtons) != 0 || len(out.URLButtons) != 0 {
			t.Errorf("missed buttons: got %+v / %+v, want none", out.CallbackButtons, out.URLButtons)
		}
	})
}

// TestRenderDigestPlan proves the section «План на сегодня» of task 054 AC-10
// (P-16.2, phase C1): after «Завтра», a line is the escaped Title only, at most
// 15 lines and then «и ещё N», and the length loop cuts it with the others.
func TestRenderDigestPlan(t *testing.T) {
	planItems := func(count int, title string) []ReminderItem {
		items := make([]ReminderItem, 0, count)
		for index := range count {
			items = append(items, ReminderItem{TaskID: int64(index + 1), Title: title})
		}

		return items
	}

	t.Run("seventeen plan items list 15 and two more", func(t *testing.T) {
		out := RenderDigest(DigestData{Plan: planItems(17, "План")}, testToday, testPublicURL)

		want := "<b>План на сегодня</b>\n" + strings.Repeat("• План\n", 15) + "и ещё 2"
		if out.Text != want {
			t.Errorf("text: got %q, want %q", out.Text, want)
		}

		if len(out.URLButtons) != 1 || out.URLButtons[0].Text != "Открыть «Сроки»" {
			t.Errorf("url buttons: got %+v, want «Открыть «Сроки»»", out.URLButtons)
		}
	})

	t.Run("the plan section comes after «Завтра»", func(t *testing.T) {
		tomorrow := testItem()
		tomorrow.DeadlineDate = "2026-10-15"

		out := RenderDigest(DigestData{
			Overdue:  []ReminderItem{testItem()},
			Today:    []ReminderItem{testItem()},
			Tomorrow: []ReminderItem{tomorrow},
			Plan:     []ReminderItem{{TaskID: 9, Title: "a < b & c"}},
		}, testToday, "")

		sections := strings.Split(out.Text, "\n\n")
		titles := make([]string, 0, len(sections))

		for _, section := range sections {
			titles = append(titles, strings.SplitN(section, "\n", 2)[0])
		}

		want := []string{"<b>Просрочено</b>", "<b>Сегодня</b>", "<b>Завтра</b>", "<b>План на сегодня</b>"}
		if strings.Join(titles, "|") != strings.Join(want, "|") {
			t.Fatalf("section titles: got %v, want %v", titles, want)
		}

		if got := sections[3]; got != "<b>План на сегодня</b>\n• a &lt; b &amp; c" {
			t.Errorf("plan section: got %q", got)
		}
	})

	t.Run("long plan Titles are cut with the other sections", func(t *testing.T) {
		long := strings.Repeat("Ж", 250)
		overdue := planItems(15, long)

		for index := range overdue {
			overdue[index].DeadlineDate = "2026-10-13"
		}

		out := RenderDigest(DigestData{Overdue: overdue, Plan: planItems(15, long)}, testToday, "")

		if got := utf16Len(out.Text); got > maxMessageLength {
			t.Errorf("Digest is %d UTF-16 units, want <= %d", got, maxMessageLength)
		}

		sections := strings.Split(out.Text, "\n\n")
		if len(sections) != 2 {
			t.Fatalf("sections: got %d, want 2", len(sections))
		}

		overdueLines := strings.Count(sections[0], "• ")
		if planLines := strings.Count(sections[1], "• "); planLines != overdueLines || planLines >= 15 {
			t.Errorf("lines: overdue %d, plan %d; want the same cut below 15", overdueLines, planLines)
		}

		if strings.Contains(sections[1], strings.Repeat("Ж", 201)) {
			t.Error("a plan Title is longer than 200 runes")
		}
	})
}
