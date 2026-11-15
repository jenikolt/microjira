// seed_test.go proves the derived values of docs/spec/seed.md (AC-6 to AC-11)
// through the real router: the Projects with their Overdue badges and the Owner
// time zone, the Agenda, the three Boards, the Archive, a Description with its
// Attachment and the Timesheet. Ids are found by name or Title, never by number.
package httpapi_test

import (
	"bytes"
	"image/png"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"microjira/internal/apigen"
	"microjira/internal/seed"
)

// TestSeedDerivedValues seeds the Instance of the harness at the reference now of
// seed.md (Wed 2026-10-14 11:00 Europe/Moscow) and reads the result through the
// logged-in client. The harness leaves the Owner time zone unset, so the command
// writes Europe/Moscow itself.
func TestSeedDerivedValues(t *testing.T) {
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

	// 054 AC-9: the command writes the Day capacity 240 over any stored value.
	if _, err := a.db.ExecContext(t.Context(), `UPDATE settings SET day_capacity_minutes = 60 WHERE id = 1`); err != nil {
		t.Fatalf("set day_capacity_minutes: %v", err)
	}

	summary, err := seed.Run(t.Context(), a.db, root, a.clock)
	if err != nil {
		t.Fatalf("seed.Run: %v", err)
	}

	if want := (seed.Summary{Projects: 3, Columns: 13, Tasks: 20, TimeEntries: 10, Attachments: 6}); summary != want {
		t.Fatalf("summary: got %+v, want %+v", summary, want)
	}

	t.Run("projects_and_settings", func(t *testing.T) {
		res := a.do(http.MethodGet, "/api/v1/projects", nil)

		if res.Status != http.StatusOK {
			t.Fatalf("list projects: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		projects := decodeJSON[[]apigen.Project](t, res)

		want := []struct {
			name  string
			color apigen.ProjectColor
		}{
			{"Дом", "teal"},
			{"Работа", "blue"},
			{"Ремонт", "orange"},
		}

		if len(projects) != len(want) {
			t.Fatalf("projects: got %d, want %d", len(projects), len(want))
		}

		for index, item := range want {
			project := projects[index]

			if project.Name != item.name {
				t.Errorf("projects[%d].name = %q, want %q", index, project.Name, item.name)
			}

			if project.Color != item.color {
				t.Errorf("%s: color = %q, want %q", item.name, project.Color, item.color)
			}

			if project.Position != int32(index) {
				t.Errorf("%s: position = %d, want %d", item.name, project.Position, index)
			}

			if project.OverdueCount != 1 {
				t.Errorf("%s: overdueCount = %d, want 1", item.name, project.OverdueCount)
			}
		}

		settings := decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil))

		if settings.TimeZone == nil || *settings.TimeZone != "Europe/Moscow" {
			t.Errorf("settings.timeZone = %v, want Europe/Moscow", settings.TimeZone)
		}
	})

	t.Run("agenda", func(t *testing.T) {
		agenda, _ := getAgenda(t, a)

		wantTitles(t, "overdue", agenda.Overdue,
			"Купить краску", "Обновить презентацию для клиента", "Оплатить коммунальные услуги")

		if agenda.OverdueTotal != 3 {
			t.Errorf("overdueTotal = %d, want 3", agenda.OverdueTotal)
		}

		wantTitles(t, "today", agenda.Today, "Починить кран на кухне", "Созвон с подрядчиком")

		if got := agenda.Today[0].DeadlineTime; got == nil || *got != "18:00" {
			t.Errorf("today[0].deadlineTime = %v, want 18:00", got)
		}

		if got := agenda.Today[1].DeadlineTime; got != nil {
			t.Errorf("today[1].deadlineTime = %q, want null", *got)
		}

		want := []struct {
			title string
			date  string
			time  string
		}{
			{"Написать ТЗ на лендинг", "2026-10-15", "10:00"},
			{"Купить продукты на неделю", "2026-10-15", ""},
			{"Выбрать плитку для ванной", "2026-10-16", ""},
			{"Подготовить отчёт за квартал", "2026-10-17", "12:00"},
			{"Покрасить стены в спальне", "2026-10-18", ""},
			{"Разобрать балкон", "2026-10-19", ""},
			{"Настроить резервное копирование ноутбука", "2026-10-21", ""},
		}

		if len(agenda.Upcoming) != len(want) {
			t.Fatalf("upcoming: got %d rows, want %d", len(agenda.Upcoming), len(want))
		}

		for index, item := range want {
			row := agenda.Upcoming[index]

			if row.Title != item.title {
				t.Errorf("upcoming[%d].title = %q, want %q", index, row.Title, item.title)
			}

			if date := string(row.DeadlineDate); date != item.date {
				t.Errorf("upcoming[%d].deadlineDate = %q, want %q", index, date, item.date)
			}

			if got := row.DeadlineTime; (got == nil) != (item.time == "") || (got != nil && *got != item.time) {
				t.Errorf("upcoming[%d].deadlineTime = %v, want %q", index, got, item.time)
			}
		}
	})

	t.Run("boards", func(t *testing.T) {
		home := seedBoard(t, a, "Дом")

		wantColumns(t, home, []columnWant{
			{name: "Сделать", tasks: 4},
			{name: "В работе", tasks: 1},
			{name: "Готово", final: true, tasks: 1, archived: 1},
		})

		products := seedCard(t, home, "Купить продукты на неделю")

		if products.ChecklistTotal != 5 || products.ChecklistDone != 2 {
			t.Errorf("Купить продукты на неделю: checklist = %d/%d, want 2/5",
				products.ChecklistDone, products.ChecklistTotal)
		}

		faucet := seedCard(t, home, "Починить кран на кухне")

		if faucet.ChecklistTotal != 3 || faucet.ChecklistDone != 1 {
			t.Errorf("Починить кран на кухне: checklist = %d/%d, want 1/3",
				faucet.ChecklistDone, faucet.ChecklistTotal)
		}

		if faucet.SpentMinutes != 30 {
			t.Errorf("Починить кран на кухне: spentMinutes = %d, want 30", faucet.SpentMinutes)
		}

		if faucet.EstimateMinutes == nil || *faucet.EstimateMinutes != 60 {
			t.Errorf("Починить кран на кухне: estimateMinutes = %v, want 60", faucet.EstimateMinutes)
		}

		if faucet.AttachmentCount != 1 {
			t.Errorf("Починить кран на кухне: attachmentCount = %d, want 1", faucet.AttachmentCount)
		}

		work := seedBoard(t, a, "Работа")

		wantColumns(t, work, []columnWant{
			{name: "Бэклог", tasks: 2},
			{name: "Сделать", tasks: 2},
			{name: "В работе", tasks: 1},
			{name: "На проверке", tasks: 1},
			{name: "Готово", final: true, tasks: 1},
			{name: "Отменено", final: true, tasks: 1},
		})

		presentation := seedCard(t, work, "Обновить презентацию для клиента")

		if presentation.SpentMinutes != 180 {
			t.Errorf("Обновить презентацию для клиента: spentMinutes = %d, want 180", presentation.SpentMinutes)
		}

		if presentation.EstimateMinutes == nil || *presentation.EstimateMinutes != 120 {
			t.Errorf("Обновить презентацию для клиента: estimateMinutes = %v, want 120", presentation.EstimateMinutes)
		}

		if brief := seedCard(t, work, "Написать ТЗ на лендинг"); brief.AttachmentCount != 2 {
			t.Errorf("Написать ТЗ на лендинг: attachmentCount = %d, want 2", brief.AttachmentCount)
		}

		renovation := seedBoard(t, a, "Ремонт")

		wantColumns(t, renovation, []columnWant{
			{name: "Идеи", tasks: 1},
			{name: "Закупка", tasks: 2},
			{name: "Работы", tasks: 1},
			{name: "Готово", final: true, tasks: 1},
		})

		if paint := seedCard(t, renovation, "Купить краску"); !paint.Muted {
			t.Error("Купить краску: muted = false, want true")
		}

		if tiles := seedCard(t, renovation, "Выбрать плитку для ванной"); tiles.AttachmentCount != 3 {
			t.Errorf("Выбрать плитку для ванной: attachmentCount = %d, want 3", tiles.AttachmentCount)
		}

		demolition := seedCard(t, renovation, "Демонтаж старой плитки")

		if demolition.SpentMinutes != 330 {
			t.Errorf("Демонтаж старой плитки: spentMinutes = %d, want 330", demolition.SpentMinutes)
		}

		if demolition.EstimateMinutes == nil || *demolition.EstimateMinutes != 300 {
			t.Errorf("Демонтаж старой плитки: estimateMinutes = %v, want 300", demolition.EstimateMinutes)
		}

		if want := testNow.Add(-144 * time.Hour).UnixMilli(); demolition.CompletedAt == nil || *demolition.CompletedAt != want {
			t.Errorf("Демонтаж старой плитки: completedAt = %v, want %d", demolition.CompletedAt, want)
		}
	})

	// Task 059 AC-4: seed.md "Planning data", "Columns" (P-22, phase E): «Отменено»
	// of «Работа» is cancellation, the three «Готово» are completion, and every
	// Column that is not Final answers `null`.
	t.Run("final_kinds", func(t *testing.T) {
		want := map[string]map[string]string{
			"Дом":    {"Готово": "completion"},
			"Работа": {"Готово": "completion", "Отменено": "cancellation"},
			"Ремонт": {"Готово": "completion"},
		}

		for project, kinds := range want {
			for _, column := range seedBoard(t, a, project).Columns {
				if got := finalKindOf(column); got != kinds[column.Name] {
					t.Errorf("%s / %s finalKind: got %q, want %q", project, column.Name, got, kinds[column.Name])
				}
			}
		}
	})

	t.Run("archive", func(t *testing.T) {
		home := seedProject(t, a, "Дом")

		page, _ := seedArchive(t, a, home.Id)

		if len(page.Items) != 1 || page.Items[0].Title != "Вызвать мастера по стиральной машине" {
			t.Fatalf("Дом: got %+v, want the one Archived Task of seed.md", page.Items)
		}

		if got, want := page.Items[0].CompletedAt, testNow.Add(-96*time.Hour).UnixMilli(); got != want {
			t.Errorf("Дом: completedAt = %d, want %d", got, want)
		}

		if got, want := page.Items[0].ArchivedAt, testNow.Add(-24*time.Hour).UnixMilli(); got != want {
			t.Errorf("Дом: archivedAt = %d, want %d", got, want)
		}

		if page.NextCursor != nil {
			t.Errorf("Дом: nextCursor = %q, want null", *page.NextCursor)
		}

		for _, name := range []string{"Работа", "Ремонт"} {
			project := seedProject(t, a, name)

			page, res := seedArchive(t, a, project.Id)

			if got, want := strings.TrimSpace(string(res.Body)), `{"items":[],"nextCursor":null}`; got != want {
				t.Errorf("%s: body = %s, want %s", name, got, want)
			}

			if len(page.Items) != 0 || page.NextCursor != nil {
				t.Errorf("%s: got %+v, want an empty page", name, page)
			}
		}
	})

	t.Run("description_and_attachment", func(t *testing.T) {
		home := seedBoard(t, a, "Дом")
		card := seedCard(t, home, "Починить кран на кухне")

		task := getTask(t, a, card.Id)

		res := a.do(http.MethodGet, attachmentsURL(task.Id), nil)

		if res.Status != http.StatusOK {
			t.Fatalf("list attachments: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		attachments := decodeJSON[[]apigen.Attachment](t, res)

		if len(attachments) != 1 || attachments[0].FileName != "кран.png" {
			t.Fatalf("attachments: got %+v, want the one «кран.png» of seed.md", attachments)
		}

		attachment := attachments[0]

		if want := descriptionBWith(attachment.Id); task.Description != want {
			t.Errorf("description: got %q, want %q", task.Description, want)
		}

		if got, want := task.CreatedAt, testNow.Add(-240*time.Hour).UnixMilli(); got != want {
			t.Errorf("createdAt = %d, want %d", got, want)
		}

		if !attachment.UsedInDescription {
			t.Error("usedInDescription = false, want true")
		}

		file := a.do(http.MethodGet, attachmentURL(attachment.Id), nil)

		if file.Status != http.StatusOK {
			t.Fatalf("get the Attachment file: status %d, want %d (body %q)", file.Status, http.StatusOK, file.Body)
		}

		if got := file.Header.Get("Content-Type"); got != "image/png" {
			t.Errorf("Content-Type = %q, want image/png", got)
		}

		img, err := png.Decode(bytes.NewReader(file.Body))
		if err != nil {
			t.Fatalf("decode the Attachment: %v", err)
		}

		if bounds := img.Bounds(); bounds.Dx() != 1200 || bounds.Dy() != 800 {
			t.Errorf("image bounds = %v, want 1200×800", bounds)
		}
	})

	t.Run("timesheet", func(t *testing.T) {
		res := a.do(http.MethodGet, "/api/v1/timesheet?week=2026-W42", nil)

		if res.Status != http.StatusOK {
			t.Fatalf("get the Timesheet: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
		}

		sheet := decodeJSON[apigen.Timesheet](t, res)

		if sheet.TotalMinutes != 655 {
			t.Errorf("totalMinutes = %d, want 655", sheet.TotalMinutes)
		}

		wantMinutes := []int32{310, 225, 120, 0, 0, 0, 0}

		if len(sheet.Days) != len(wantMinutes) {
			t.Fatalf("days: got %d, want 7", len(sheet.Days))
		}

		for index, want := range wantMinutes {
			if got := sheet.Days[index].TotalMinutes; got != want {
				t.Errorf("days[%d] (%s): totalMinutes = %d, want %d", index, sheet.Days[index].Date, got, want)
			}
		}

		// Monday's rows follow the table order of seed.md (brief 10.4): the
		// created_at stamps are equal, so their ids order them.
		monday := []string{"Заменить лампочку в коридоре", "Обновить презентацию для клиента", "Покрасить стены в спальне"}
		entries := sheet.Days[0].Entries

		if len(entries) != len(monday) {
			t.Fatalf("Monday: got %d entries, want %d", len(entries), len(monday))
		}

		for index, title := range monday {
			if got := entries[index].TaskTitle; got != title {
				t.Errorf("Monday[%d].taskTitle = %q, want %q", index, got, title)
			}
		}
	})

	// 060 AC-3: seed.md "Statistics (phase E)"; before the subtests that write.
	t.Run("statistics", func(t *testing.T) {
		seedStatisticsValues(t, a)
	})

	// 052 AC-8 (API): seed.md "Card Tag chips", "Importance" and "Tag use"
	// (phase B). Tags are found by name and Tasks by Title.
	t.Run("tags", func(t *testing.T) {
		tags := listTags(t, a)

		wantNames := []string{"выходной", "дача", "дом", "здоровье", "нет сил", "работа", "спорт", "тяжёлое"}
		wantCounts := []int32{1, 1, 5, 1, 0, 6, 0, 3}

		if len(tags) != len(wantNames) {
			t.Fatalf("tags: got %d, want %d", len(tags), len(wantNames))
		}

		names := make(map[int64]string, len(tags))
		ids := make(map[string]int64, len(tags))

		for index, tag := range tags {
			names[tag.Id] = tag.Name
			ids[tag.Name] = tag.Id

			if tag.Name != wantNames[index] {
				t.Errorf("tags[%d].name = %q, want %q", index, tag.Name, wantNames[index])
			}

			if tag.TaskCount != wantCounts[index] {
				t.Errorf("%s: taskCount = %d, want %d", tag.Name, tag.TaskCount, wantCounts[index])
			}

			high := tag.DefaultImportance != nil && *tag.DefaultImportance == apigen.ImportanceHigh

			if tag.Name == "здоровье" && !high || tag.Name != "здоровье" && tag.DefaultImportance != nil {
				t.Errorf("%s: defaultImportance = %v, want high only on «здоровье»", tag.Name, tag.DefaultImportance)
			}
		}

		for _, tag := range tags {
			var want []int64
			if tag.Name == "нет сил" {
				want = []int64{ids["спорт"], ids["тяжёлое"]}
			}

			wantIDList(t, tag.Name+" incompatibleTagIds", tag.IncompatibleTagIds, want...)
		}

		chips := map[string][]string{
			"Оплатить коммунальные услуги":     {"дом"},
			"Купить продукты на неделю":        {"дом"},
			"Записаться к стоматологу":         {"здоровье"},
			"Разобрать балкон":                 {"выходной", "дом", "тяжёлое"},
			"Починить кран на кухне":           {"дом"},
			"Заменить лампочку в коридоре":     {"дом"},
			"Созвон с подрядчиком":             {"работа"},
			"Написать ТЗ на лендинг":           {"работа"},
			"Подготовить отчёт за квартал":     {"работа"},
			"Обновить презентацию для клиента": {"работа"},
			"Перейти на новую CRM":             {"работа"},
			"Покрасить стены в спальне":        {"дача", "тяжёлое"},
			"Демонтаж старой плитки":           {"тяжёлое"},
			"Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок": {"работа"},
		}

		effective := map[string]apigen.Importance{
			"Записаться к стоматологу":         apigen.ImportanceHigh,
			"Подготовить отчёт за квартал":     apigen.ImportanceHigh,
			"Обновить презентацию для клиента": apigen.ImportanceHigh,
			"Заменить лампочку в коридоре":     apigen.ImportanceLow,
		}

		own := map[string]apigen.Importance{
			"Подготовить отчёт за квартал":     apigen.ImportanceHigh,
			"Обновить презентацию для клиента": apigen.ImportanceHigh,
			"Заменить лампочку в коридоре":     apigen.ImportanceLow,
		}

		cards := 0

		for _, name := range []string{"Дом", "Работа", "Ремонт"} {
			for _, card := range seedBoard(t, a, name).Cards {
				cards++

				var got []string
				for _, id := range card.TagIds {
					got = append(got, names[id])
				}

				if strings.Join(got, ", ") != strings.Join(chips[card.Title], ", ") {
					t.Errorf("%q: tags = %v, want %v", card.Title, got, chips[card.Title])
				}

				if len(card.TagIds) > 3 {
					t.Errorf("%q: %d Tags, want at most 3 (no «+N»)", card.Title, len(card.TagIds))
				}

				wantEffective := apigen.ImportanceNormal
				if value, ok := effective[card.Title]; ok {
					wantEffective = value
				}

				if card.EffectiveImportance != wantEffective {
					t.Errorf("%q: card effectiveImportance = %q, want %q", card.Title, card.EffectiveImportance, wantEffective)
				}

				task := getTask(t, a, card.Id)

				if task.EffectiveImportance != wantEffective {
					t.Errorf("%q: task effectiveImportance = %q, want %q", card.Title, task.EffectiveImportance, wantEffective)
				}

				if want, ok := own[card.Title]; ok != (task.Importance != nil) || (ok && *task.Importance != want) {
					t.Errorf("%q: importance = %v, want %q (empty = null)", card.Title, task.Importance, want)
				}
			}
		}

		if cards != 19 {
			t.Errorf("cards: got %d, want the 19 non-Archived Tasks", cards)
		}

		// The Archived Task has no Tag and no Importance (seed.md).
		page, _ := seedArchive(t, a, seedProject(t, a, "Дом").Id)

		if len(page.Items) != 1 {
			t.Fatalf("archive of «Дом»: got %d items, want 1", len(page.Items))
		}

		for _, item := range page.Items {
			task := getTask(t, a, item.Id)

			if len(task.TagIds) != 0 || task.Importance != nil || task.EffectiveImportance != apigen.ImportanceNormal {
				t.Errorf("Archived %q: tags %v, importance %v, effective %q; want none, null, normal",
					task.Title, task.TagIds, task.Importance, task.EffectiveImportance)
			}
		}
	})

	// 061 AC-6: the seed has no Cycle data (P-22 phase D), so the Cycle holds
	// the 00016 defaults and no Tag is used by the Cycle mapping.
	t.Run("cycle", func(t *testing.T) {
		wantDefaultCycle(t, getCycle(t, a))

		for _, tag := range listTags(t, a) {
			if tag.UsedByCycle {
				t.Errorf("tag %q usedByCycle: got true, want false", tag.Name)
			}
		}
	})

	t.Run("day_plan", func(t *testing.T) {
		seedDayPlanValues(t, a)
	})

	// 081 AC-3: the two Agent tokens of seed.md, in creation order. Their
	// values are random and unavailable; only distinct 32-byte hashes remain.
	t.Run("agent_tokens", func(t *testing.T) {
		tokens, _ := listAgentTokens(t, a)
		if len(tokens) != 2 {
			t.Fatalf("Agent tokens: got %d, want 2", len(tokens))
		}

		wantNames := []string{"Claude Code", "Codex"}
		wantCreated := []int64{
			testNow.Add(-240 * time.Hour).UnixMilli(),
			testNow.Add(-48 * time.Hour).UnixMilli(),
		}
		wantLastUsed := []*int64{nil, nil}
		claudeLastUsed := testNow.Add(-18 * time.Minute).UnixMilli()
		wantLastUsed[0] = &claudeLastUsed

		for index, token := range tokens {
			if token.Name != wantNames[index] {
				t.Errorf("Agent token %d name = %q, want %q", index, token.Name, wantNames[index])
			}
			if token.CreatedAt != wantCreated[index] {
				t.Errorf("%s createdAt = %d, want %d", token.Name, token.CreatedAt, wantCreated[index])
			}
			if (token.LastUsedAt == nil) != (wantLastUsed[index] == nil) ||
				(token.LastUsedAt != nil && wantLastUsed[index] != nil && *token.LastUsedAt != *wantLastUsed[index]) {
				t.Errorf("%s lastUsedAt = %v, want %v", token.Name, token.LastUsedAt, wantLastUsed[index])
			}
			if index > 0 && token.Id <= tokens[index-1].Id {
				t.Errorf("Agent token ids are not in creation order: %d then %d", tokens[index-1].Id, token.Id)
			}
		}

		rows, err := a.db.QueryContext(t.Context(),
			`SELECT token_hash FROM agent_tokens ORDER BY id`)
		if err != nil {
			t.Fatalf("read seed Agent token hashes: %v", err)
		}
		defer func() {
			if err := rows.Close(); err != nil {
				t.Errorf("close seed Agent token hashes: %v", err)
			}
		}()

		var hashes [][]byte
		for rows.Next() {
			var hash []byte
			if err := rows.Scan(&hash); err != nil {
				t.Fatalf("scan seed Agent token hash: %v", err)
			}
			if len(hash) != 32 {
				t.Errorf("seed token hash length = %d, want 32", len(hash))
			}
			hashes = append(hashes, hash)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read seed Agent token hashes: %v", err)
		}
		if len(hashes) != 2 {
			t.Fatalf("seed token hashes: got %d, want 2", len(hashes))
		}
		if bytes.Equal(hashes[0], hashes[1]) {
			t.Error("the two fresh random seed token hashes are identical")
		}
	})

	// Last: it completes a seed Task and writes its copy.
	t.Run("recurrence", func(t *testing.T) {
		seedRecurrenceValues(t, a)
	})
}

// seedRecurrenceValues proves 057 AC-7 on the seeded Instance: seed.md
// "Recurrence (phase P)" and "Tasks (phases B, C1, P)".
func seedRecurrenceValues(t *testing.T, a *testAPI) {
	t.Helper()

	const title = "Оплатить коммунальные услуги"

	board := seedBoard(t, a, "Дом")

	for _, card := range board.Cards {
		if want := card.Title == title; card.HasRecurrence != want {
			t.Errorf("card %q hasRecurrence: got %v, want %v", card.Title, card.HasRecurrence, want)
		}
	}

	source := getTask(t, a, seedCard(t, board, title).Id)

	if r := source.Recurrence; r == nil || r.Kind != apigen.RecurrenceKindMonthly || r.Weekdays == nil ||
		len(r.Weekdays) != 0 || r.IntervalDays != nil {
		t.Errorf("recurrence: got %+v, want {monthly [] null}", source.Recurrence)
	}

	completeTask(t, a, source.Id)

	ids := wantCopies(t, a, source, 1, "completeTask")
	if len(ids) != 1 {
		return
	}

	copied := getTask(t, a, ids[0])

	if copied.DeadlineDate == nil || *copied.DeadlineDate != "2026-11-13" || copied.DeadlineTime != nil {
		t.Errorf("deadline: got %v %v, want 2026-11-13 null", copied.DeadlineDate, copied.DeadlineTime)
	}

	var home int64

	for _, tag := range listTags(t, a) {
		if tag.Name == "дом" {
			home = tag.Id
		}
	}

	if len(copied.TagIds) != 1 || copied.TagIds[0] != home {
		t.Errorf("tagIds: got %v, want [%d] (дом)", copied.TagIds, home)
	}

	if copied.EstimateMinutes != nil || copied.PlanDate != nil {
		t.Errorf("estimate and plan date: got %v, %v; want null, null", copied.EstimateMinutes, copied.PlanDate)
	}

	todo := board.Columns[0]
	if todo.Name != "Сделать" {
		t.Fatalf("first Column of «Дом»: got %q, want «Сделать»", todo.Name)
	}

	wantAtEnd(t, a, copied.Id, todo, "the copy")

	moveTask(t, a, source.Id, map[string]any{"columnId": todo.Id, "placement": "end"})
	completeTask(t, a, source.Id)
	wantCopies(t, a, source, 1, "the second completion")
}

// seedDayPlanValues proves 054 AC-8 and AC-9 on the seeded Instance: the Day
// plans of seed.md "Expected derived values" (phase C1), the Pool list, the
// Pool columns, the Day rules with their Tag use and the Day capacity setting.
func seedDayPlanValues(t *testing.T, a *testAPI) {
	t.Helper()

	tagIDs := make(map[string]int64)
	for _, tag := range listTags(t, a) {
		tagIDs[tag.Name] = tag.Id

		want := int32(0)
		if tag.Name == "выходной" || tag.Name == "дача" || tag.Name == "работа" {
			want = 1
		}

		if tag.DayRuleCount != want {
			t.Errorf("%s: dayRuleCount = %d, want %d", tag.Name, tag.DayRuleCount, want)
		}
	}

	const (
		report = "Подготовить отчёт за квартал"
		tap    = "Починить кран на кухне"
		tiles  = "Выбрать плитку для ванной"
		bulb   = "Заменить лампочку в коридоре"
		dent   = "Записаться к стоматологу"
		walls  = "Покрасить стены в спальне"
	)

	today := getDayPlan(t, a, "")

	if today.Date != "2026-10-14" || today.Today != "2026-10-14" {
		t.Errorf("today: date %q, today %q, want 2026-10-14", today.Date, today.Today)
	}

	wantIDList(t, "today dateTagIds", today.DateTagIds, tagIDs["работа"])

	if today.DayCapacityMinutes != 240 || today.CapacityTotalMinutes != 210 {
		t.Errorf("today capacity: %d of %d, want 210 of 240", today.CapacityTotalMinutes, today.DayCapacityMinutes)
	}

	if got, want := planTitles(today.NotDone), []string{dent}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("today notDone: got %v, want %v", got, want)
	}

	if row := planRow(t, today.NotDone, dent); row.SlackDays != nil || row.EffectiveImportance != apigen.ImportanceHigh {
		t.Errorf("%s: slackDays %v, effectiveImportance %q; want null, high", dent, row.SlackDays, row.EffectiveImportance)
	}

	if got, want := planTitles(today.Planned), []string{report, tap, tiles, bulb}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("today planned: got %v, want %v", got, want)
	}

	wantSlack := func(row apigen.DayPlanTask, want int32) {
		t.Helper()

		if row.SlackDays == nil || *row.SlackDays != want {
			t.Errorf("%s: slackDays %v, want %d", row.Title, row.SlackDays, want)
		}
	}

	reportRow := planRow(t, today.Planned, report)
	wantSlack(reportRow, 3)

	if reportRow.EffectiveImportance != apigen.ImportanceHigh || reportRow.WorkMinutes != 150 {
		t.Errorf("%s: effectiveImportance %q, workMinutes %d; want high, 150", report, reportRow.EffectiveImportance, reportRow.WorkMinutes)
	}

	tapRow := planRow(t, today.Planned, tap)
	wantSlack(tapRow, 0)

	if tapRow.WorkMinutes != 30 {
		t.Errorf("%s: workMinutes %d, want 30", tap, tapRow.WorkMinutes)
	}

	tilesRow := planRow(t, today.Planned, tiles)
	wantSlack(tilesRow, 3)

	if tilesRow.EstimateMinutes != nil || tilesRow.WorkMinutes != 30 {
		t.Errorf("%s: estimateMinutes %v, workMinutes %d; want null, 30", tiles, tilesRow.EstimateMinutes, tilesRow.WorkMinutes)
	}

	bulbRow := planRow(t, today.Planned, bulb)
	if bulbRow.CompletedAt == nil || bulbRow.EffectiveImportance != apigen.ImportanceLow || bulbRow.SlackDays != nil {
		t.Errorf("%s: completedAt %v, effectiveImportance %q, slackDays %v; want set, low, null",
			bulb, bulbRow.CompletedAt, bulbRow.EffectiveImportance, bulbRow.SlackDays)
	}

	for _, row := range slices.Concat(today.Planned, today.NotDone) {
		wantPlanWarnings(t, row, nil, nil, false, false)
	}

	yesterday := getDayPlan(t, a, "2026-10-13")
	if got := planTitles(yesterday.Planned); strings.Join(got, "|") != dent || len(yesterday.NotDone) != 0 {
		t.Errorf("2026-10-13: planned %v, notDone %v; want [%s], []", got, planTitles(yesterday.NotDone), dent)
	}

	tomorrow := getDayPlan(t, a, "2026-10-15")
	if len(tomorrow.Planned) != 0 || len(tomorrow.NotDone) != 0 {
		t.Errorf("2026-10-15: planned %v, notDone %v; want [], []", planTitles(tomorrow.Planned), planTitles(tomorrow.NotDone))
	}

	friday := getDayPlan(t, a, "2026-10-16")
	if got := planTitles(friday.Planned); strings.Join(got, "|") != walls {
		t.Errorf("2026-10-16 planned: got %v, want [%s]", got, walls)
	} else {
		wantSlack(friday.Planned[0], 4)
	}

	if friday.CapacityTotalMinutes != 180 || friday.DayCapacityMinutes != 240 {
		t.Errorf("2026-10-16 capacity: %d of %d, want 180 of 240", friday.CapacityTotalMinutes, friday.DayCapacityMinutes)
	}

	wantIDList(t, "2026-10-16 dateTagIds", friday.DateTagIds, tagIDs["дача"], tagIDs["работа"])

	saturday := getDayPlan(t, a, "2026-10-17")
	if len(saturday.Planned) != 0 || saturday.DayCapacityMinutes != 120 {
		t.Errorf("2026-10-17: planned %v, dayCapacityMinutes %d; want [], 120", planTitles(saturday.Planned), saturday.DayCapacityMinutes)
	}

	wantIDList(t, "2026-10-17 dateTagIds", saturday.DateTagIds, tagIDs["выходной"], tagIDs["дача"])

	pool := decodeJSON[[]apigen.PoolTask](t, a.do(http.MethodGet, planURL+"/pool", nil))

	poolTitles := make([]string, 0, len(pool))
	for _, task := range pool {
		poolTitles = append(poolTitles, task.Title)
	}

	wantPool := []string{
		"Оплатить коммунальные услуги", "Купить продукты на неделю", "Разобрать балкон",
		"Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок",
		"Настроить резервное копирование ноутбука",
	}
	if strings.Join(poolTitles, "|") != strings.Join(wantPool, "|") {
		t.Errorf("pool: got %v, want %v", poolTitles, wantPool)
	}

	pools := map[string]struct {
		column string
		count  int32
	}{"Дом": {"Сделать", 4}, "Работа": {"Бэклог", 2}, "Ремонт": {}}

	for project, want := range pools {
		for _, column := range seedBoard(t, a, project).Columns {
			isPool := column.Name == want.column

			if column.IsPool != isPool {
				t.Errorf("%s · %s: isPool %v, want %v", project, column.Name, column.IsPool, isPool)
			}

			if isPool && column.TaskCount != want.count {
				t.Errorf("%s · %s: taskCount %d, want %d", project, column.Name, column.TaskCount, want.count)
			}
		}
	}

	rules := listDayRules(t, a)
	if len(rules) != 3 {
		t.Fatalf("day rules: got %d, want 3", len(rules))
	}

	wantIDList(t, "day rule tags", []int64{rules[0].TagId, rules[1].TagId, rules[2].TagId},
		tagIDs["работа"], tagIDs["выходной"], tagIDs["дача"])
	wantDayRule(t, rules[0], []apigen.IsoWeekday{1, 2, 3, 4, 5}, "", "", -1)
	wantDayRule(t, rules[1], []apigen.IsoWeekday{6, 7}, "", "", 120)
	wantDayRule(t, rules[2], []apigen.IsoWeekday{}, "2026-10-16", "2026-10-18", -1)

	settings := decodeJSON[apigen.Settings](t, a.do(http.MethodGet, "/api/v1/settings", nil))
	if settings.DayCapacityMinutes != 240 {
		t.Errorf("settings.dayCapacityMinutes = %d, want 240", settings.DayCapacityMinutes)
	}
}

// seedStatisticsValues proves 060 AC-3 on the seeded Instance: seed.md
// "Expected derived values", Statistics (phase E), through getStatistics. Tags
// and Projects are found by name. «Перейти на новую CRM» is Completed in the
// cancellation column «Отменено» in 2026-W41, so that week counts 3, not 4.
func seedStatisticsValues(t *testing.T, a *testAPI) {
	t.Helper()

	tagIDs := make(map[string]int64)
	for _, tag := range listTags(t, a) {
		tagIDs[tag.Name] = tag.Id
	}

	home := seedProject(t, a, "Дом").Id
	work := seedProject(t, a, "Работа").Id
	repair := seedProject(t, a, "Ремонт").Id

	// October: «Заменить лампочку в коридоре» 10 / 15 and «Демонтаж старой
	// плитки» 330 / 300.
	october := (10.0/15.0 + 330.0/300.0) / 2

	stats, _ := getStatistics(t, a, "")

	if stats.Period != apigen.StatisticsPeriodWeeks8 || stats.From != "2026-08-24" || stats.To != "2026-10-18" {
		t.Errorf("period: got %d, %s … %s; want 8, 2026-08-24 … 2026-10-18", stats.Period, stats.From, stats.To)
	}

	wantStatisticsSeries(t, "tagSeries", stats.TagSeries,
		statisticsSeries{apigen.StatisticsSeriesKindTag, tagIDs["тяжёлое"], 630},
		statisticsSeries{apigen.StatisticsSeriesKindTag, tagIDs["работа"], 435},
		statisticsSeries{apigen.StatisticsSeriesKindTag, tagIDs["дача"], 300},
		statisticsSeries{apigen.StatisticsSeriesKindTag, tagIDs["дом"], 40},
		statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0},
		statisticsSeries{apigen.StatisticsSeriesKindUntagged, 0, 0})

	wantStatisticsSeries(t, "projectSeries", stats.ProjectSeries,
		statisticsSeries{apigen.StatisticsSeriesKindProject, repair, 630},
		statisticsSeries{apigen.StatisticsSeriesKindProject, work, 435},
		statisticsSeries{apigen.StatisticsSeriesKindProject, home, 40},
		statisticsSeries{apigen.StatisticsSeriesKindOther, 0, 0})

	recent := map[string]statisticsWeekWant{
		"2026-W41": {tags: []int32{450, 0, 120, 0, 0, 0}, projects: []int32{450, 0, 0, 0}, completed: 3, withDeadline: 3},
		"2026-W42": {tags: []int32{180, 435, 180, 40, 0, 0}, projects: []int32{180, 435, 40, 0}, completed: 1, withDeadline: 1},
	}

	wantStatisticsWeeks(t, stats, []string{
		"2026-W35", "2026-W36", "2026-W37", "2026-W38", "2026-W39", "2026-W40", "2026-W41", "2026-W42",
	}, recent)

	wantStatisticsMonths(t, stats,
		statisticsMonthWant{"2026-08", 0, nil},
		statisticsMonthWant{"2026-09", 0, nil},
		statisticsMonthWant{"2026-10", 2, &october})

	// The W42 Project values together are the Timesheet total of W42 (655).
	res := a.do(http.MethodGet, "/api/v1/timesheet?week=2026-W42", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("get the Timesheet: status %d (body %q)", res.Status, res.Body)
	}

	var w42 int32
	for _, minutes := range stats.Weeks[len(stats.Weeks)-1].ProjectMinutes {
		w42 += minutes
	}

	if sheet := decodeJSON[apigen.Timesheet](t, res); w42 != sheet.TotalMinutes || w42 != 655 {
		t.Errorf("2026-W42 projectMinutes sum %d, Timesheet total %d; want both 655", w42, sheet.TotalMinutes)
	}

	four, _ := getStatistics(t, a, "weeks=4")

	if four.Period != apigen.StatisticsPeriodWeeks4 || four.From != "2026-09-21" || four.To != "2026-10-18" {
		t.Errorf("weeks=4: got %d, %s … %s; want 4, 2026-09-21 … 2026-10-18", four.Period, four.From, four.To)
	}

	wantStatisticsWeeks(t, four, []string{"2026-W39", "2026-W40", "2026-W41", "2026-W42"}, recent)
	wantStatisticsMonths(t, four,
		statisticsMonthWant{"2026-09", 0, nil},
		statisticsMonthWant{"2026-10", 2, &october})
}

// seedProject answers the Project of one name through listProjects.
func seedProject(t *testing.T, a *testAPI, name string) apigen.Project {
	t.Helper()

	res := a.do(http.MethodGet, "/api/v1/projects", nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list projects: status %d, want %d (body %q)", res.Status, http.StatusOK, res.Body)
	}

	for _, project := range decodeJSON[[]apigen.Project](t, res) {
		if project.Name == name {
			return project
		}
	}

	t.Fatalf("no Project %q in %s", name, res.Body)

	return apigen.Project{}
}

// seedBoard answers the Board of the Project of one name.
func seedBoard(t *testing.T, a *testAPI, name string) apigen.Board {
	t.Helper()

	return getBoard(t, a, seedProject(t, a, name).Id)
}

// seedCard answers one Card of a Board by Title.
func seedCard(t *testing.T, board apigen.Board, title string) apigen.Card {
	t.Helper()

	for _, card := range board.Cards {
		if card.Title == title {
			return card
		}
	}

	t.Fatalf("board %q holds no Card %q", board.Project.Name, title)

	return apigen.Card{}
}

// seedArchive answers one page of the Archive of a Project.
func seedArchive(t *testing.T, a *testAPI, projectID int64) (apigen.ArchivePage, apiResponse) {
	t.Helper()

	res := a.do(http.MethodGet, archivePath(projectID), nil)

	if res.Status != http.StatusOK {
		t.Fatalf("list the archive of project %d: status %d, want %d (body %q)",
			projectID, res.Status, http.StatusOK, res.Body)
	}

	return decodeJSON[apigen.ArchivePage](t, res), res
}

// wantTitles proves the Titles of one Agenda group in order (P-8).
func wantTitles(t *testing.T, group string, items []apigen.AgendaItem, titles ...string) {
	t.Helper()

	if len(items) != len(titles) {
		t.Fatalf("%s: got %d rows, want %d", group, len(items), len(titles))
	}

	for index, title := range titles {
		if items[index].Title != title {
			t.Errorf("%s[%d].title = %q, want %q", group, index, items[index].Title, title)
		}
	}
}

// columnWant is one Column of a Board as seed.md and the contract describe it.
type columnWant struct {
	name     string
	final    bool
	tasks    int32
	archived int32
}

// wantColumns proves the Columns of a Board in Board order with their counts.
func wantColumns(t *testing.T, board apigen.Board, want []columnWant) {
	t.Helper()

	if len(board.Columns) != len(want) {
		t.Fatalf("%s: got %d Columns, want %d", board.Project.Name, len(board.Columns), len(want))
	}

	for index, item := range want {
		column := board.Columns[index]

		if column.Name != item.name {
			t.Errorf("%s: column %d = %q, want %q", board.Project.Name, index, column.Name, item.name)
		}

		if column.IsFinal != item.final {
			t.Errorf("%s/%s: isFinal = %v, want %v", board.Project.Name, item.name, column.IsFinal, item.final)
		}

		if column.TaskCount != item.tasks {
			t.Errorf("%s/%s: taskCount = %d, want %d", board.Project.Name, item.name, column.TaskCount, item.tasks)
		}

		if column.ArchivedCount != item.archived {
			t.Errorf("%s/%s: archivedCount = %d, want %d", board.Project.Name, item.name, column.ArchivedCount, item.archived)
		}
	}
}

// descriptionBWith is Description B of seed.md with the Attachment id in its
// image link. The text is transcribed here, so the implementation cannot grade
// its own transcription.
func descriptionBWith(attachmentID int64) string {
	return "Капает кран на кухне, нужен новый картридж 35 мм.\n\n" +
		"- [x] Купить картридж\n" +
		"- [ ] Перекрыть воду\n" +
		"- [ ] Заменить картридж\n\n" +
		"![кран.png](/api/v1/attachments/" + strconv.FormatInt(attachmentID, 10) + ")"
}
