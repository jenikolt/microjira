// dayplan_test.go proves AC-4 of task 054 with today's seed Day plan.

package planning

import (
	"slices"
	"testing"
	"time"
)

// moment returns the Unix ms of a Moscow wall-clock time (UTC+3, no DST).
func moment(t *testing.T, value string) *int64 {
	t.Helper()

	parsed, err := time.Parse("2006-01-02 15:04 -07:00", value+" +03:00")
	if err != nil {
		t.Fatal(err)
	}

	ms := parsed.UnixMilli()

	return &ms
}

// titles returns the Titles of rows.
func titles(rows []PlanRow) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Title)
	}

	return out
}

// TestSortDayPlan pins the P-24 order on seed.md "Today's Day plan (phase C1)"
// «План (4)» (AC-4).
func TestSortDayPlan(t *testing.T) {
	report := PlanRow{ID: 10, Title: "Подготовить отчёт за квартал", Importance: ImportanceHigh, DeadlineAt: moment(t, "2026-10-17 12:00")}
	tap := PlanRow{ID: 5, Title: "Починить кран на кухне", Importance: ImportanceNormal, DeadlineAt: moment(t, "2026-10-14 18:00")}
	tiles := PlanRow{ID: 13, Title: "Выбрать плитку для ванной", Importance: ImportanceNormal, DeadlineAt: moment(t, "2026-10-16 23:59")}
	bulb := PlanRow{ID: 6, Title: "Заменить лампочку в коридоре", Importance: ImportanceLow, DeadlineAt: moment(t, "2026-10-12 23:59")}

	want := []string{report.Title, tap.Title, tiles.Title, bulb.Title}

	orders := [][]PlanRow{
		{bulb, tiles, tap, report},
		{tap, report, bulb, tiles},
		{tiles, bulb, report, tap},
	}

	for _, rows := range orders {
		SortDayPlan(rows)

		if got := titles(rows); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}

	t.Run("equal Importance and Deadline: lower-case Title, then id", func(t *testing.T) {
		at := moment(t, "2026-10-15 10:00")
		rows := []PlanRow{
			{ID: 4, Title: "b", DeadlineAt: at, Importance: ImportanceNormal},
			{ID: 3, Title: "B", DeadlineAt: at, Importance: ImportanceNormal},
			{ID: 2, Title: "a", DeadlineAt: at, Importance: ImportanceNormal},
			{ID: 1, Title: "C", DeadlineAt: at, Importance: ImportanceNormal},
		}
		SortDayPlan(rows)

		ids := []int64{rows[0].ID, rows[1].ID, rows[2].ID, rows[3].ID}
		if want := []int64{2, 3, 4, 1}; !slices.Equal(ids, want) {
			t.Errorf("ids: got %v, want %v", ids, want)
		}
	})

	t.Run("no Deadline after every Deadline of the same Importance", func(t *testing.T) {
		rows := []PlanRow{
			{ID: 1, Title: "a", Importance: ImportanceNormal},
			{ID: 2, Title: "z", Importance: ImportanceNormal, DeadlineAt: moment(t, "2030-01-01 10:00")},
			{ID: 3, Title: "m", Importance: ImportanceLow, DeadlineAt: moment(t, "2026-10-14 10:00")},
		}
		SortDayPlan(rows)

		ids := []int64{rows[0].ID, rows[1].ID, rows[2].ID}
		if want := []int64{2, 1, 3}; !slices.Equal(ids, want) {
			t.Errorf("ids: got %v, want %v", ids, want)
		}
	})
}
