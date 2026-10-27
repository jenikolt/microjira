// draft_test.go proves AC-1 of task 058 with the seed inputs of seed.md
// "Planning data" (reference now Wed 2026-10-14 11:00 Europe/Moscow).

package planning

import (
	"slices"
	"testing"
)

// The seed Task ids of the draft candidates, in seed creation order.
const (
	taskUtilities int64 = 1 // «Оплатить коммунальные услуги»
	taskGroceries int64 = 2 // «Купить продукты на неделю»
	taskDentist   int64 = 3 // «Записаться к стоматологу»
	taskBalcony   int64 = 4 // «Разобрать балкон»
	taskInbox     int64 = 8 // «Разобрать входящую почту за сентябрь…»
	taskBackup    int64 = 9 // «Настроить резервное копирование ноутбука»
)

// seedCreatedAt is the seed createdAt of every Task: now − 240 h, in Unix ms.
const seedCreatedAt int64 = 1_775_800_800_000

// seedCandidate is one seed Task as the store reads it for a draft.
type seedCandidate struct {
	id       int64
	planDate string
	tags     []int64
	deadline string // "" = no Deadline
	overdue  bool
	estimate *int
	spent    int
}

// seedCandidates returns the draft candidates of the seed at the reference now:
// the Pool Tasks of «Сделать» («Дом») and «Бэклог» («Работа») without a Plan
// date, and «Записаться к стоматологу» with its Plan date D-1.
func seedCandidates() []seedCandidate {
	return []seedCandidate{
		{id: taskUtilities, tags: []int64{tagHome}, deadline: "2026-10-13", overdue: true},
		{id: taskGroceries, tags: []int64{tagHome}, deadline: "2026-10-15"},
		{id: taskDentist, planDate: "2026-10-13", tags: []int64{tagHealth}},
		{id: taskBalcony, tags: []int64{tagWeekend, tagHome, tagHeavy}, deadline: "2026-10-19", estimate: intPtr(240)},
		{id: taskInbox, tags: []int64{tagWork}},
		{id: taskBackup, deadline: "2026-10-21", estimate: intPtr(120)},
	}
}

// candidate maps a seed Task to a Candidate the way the store does.
func (s seedCandidate) candidate(cal Calendar, tags Tags) Candidate {
	c := Candidate{
		ID:        s.id,
		PlanDate:  s.planDate,
		TagIDs:    s.tags,
		Effective: EffectiveImportance("", s.tags, tags),
		Overdue:   s.overdue,
		Work:      WorkMinutes(s.estimate, s.spent),
		CreatedAt: seedCreatedAt,
	}

	if s.deadline != "" {
		slack := Slack(seedToday, s.deadline, s.overdue, RemainingMinutes(s.estimate, s.spent), cal)
		c.Slack = &slack
	}

	return c
}

// seedDraftCandidates returns the seed candidates as Candidates.
func seedDraftCandidates(cal Calendar, tags Tags) []Candidate {
	seeds := seedCandidates()
	candidates := make([]Candidate, 0, len(seeds))

	for _, s := range seeds {
		candidates = append(candidates, s.candidate(cal, tags))
	}

	return candidates
}

// TestBuildDraft pins the draft of seed.md "Plan draft (phase C2)" and the fill
// rule of P-25 (AC-1).
func TestBuildDraft(t *testing.T) {
	tags := seedTags()
	cal := seedCalendar()
	binding := Binding(cal.Rules)
	candidates := seedDraftCandidates(cal, tags)

	t.Run("D+1, empty Day plan", func(t *testing.T) {
		got := BuildDraft("2026-10-15", seedToday, 0, candidates, cal, tags, binding)
		want := []DraftItem{
			{ID: taskDentist, Placed: true},
			{ID: taskUtilities, Placed: true},
			{ID: taskGroceries, Placed: true},
			{ID: taskBackup, Placed: true},
			{ID: taskInbox, Placed: true},
		}

		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		work := 0

		for _, item := range got {
			for _, c := range candidates {
				if c.ID == item.ID {
					work += c.Work
				}
			}
		}

		if work != 240 {
			t.Errorf("work: got %d, want 240", work)
		}
	})

	t.Run("D+0, Day plan work 210 of 240", func(t *testing.T) {
		got := BuildDraft(seedToday, seedToday, 210, candidates, cal, tags, binding)
		if want := []DraftItem{{ID: taskDentist, Placed: true}}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("D+3 suits Разобрать балкон", func(t *testing.T) {
		// D+3 (Sat) carries «выходной» and «дача», capacity 120: «Работа»'s
		// «работа» Task does not suit, the Balcony does (its 240 min are over the
		// whole Day capacity, so it is listed not placed).
		got := BuildDraft("2026-10-17", seedToday, 0, candidates, cal, tags, binding)
		want := []DraftItem{
			{ID: taskDentist, Placed: true},
			{ID: taskUtilities, Placed: true},
			{ID: taskGroceries, Placed: true},
			{ID: taskBalcony, Placed: false},
		}

		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("larger than the Day capacity is listed, not placed", func(t *testing.T) {
		big := []Candidate{{ID: 50, Work: 300, CreatedAt: 1}, {ID: 51, Work: 240, CreatedAt: 2}}
		got := BuildDraft("2026-10-15", seedToday, 0, big, cal, tags, binding)

		if want := []DraftItem{{ID: 50, Placed: false}, {ID: 51, Placed: true}}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("a candidate that does not fit the capacity left is left out", func(t *testing.T) {
		rest := []Candidate{{ID: 60, Work: 60, CreatedAt: 1}, {ID: 61, Work: 30, CreatedAt: 2}}
		got := BuildDraft("2026-10-15", seedToday, 210, rest, cal, tags, binding)

		if want := []DraftItem{{ID: 61, Placed: true}}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("no candidate gives an empty draft", func(t *testing.T) {
		if got := BuildDraft("2026-10-15", seedToday, 0, nil, cal, tags, binding); len(got) != 0 {
			t.Errorf("got %v, want none", got)
		}
	})

	t.Run("the order rules, the first difference decides", func(t *testing.T) {
		slack := func(v int) *int { return &v }
		unlimited := Calendar{DefaultCapacity: 1440}
		in := []Candidate{
			{ID: 1, Effective: ImportanceNormal, CreatedAt: 1},                  // no Slack, normal
			{ID: 2, Effective: ImportanceLow, Slack: slack(1), CreatedAt: 1},    // low
			{ID: 3, Effective: ImportanceHigh, Slack: slack(9), CreatedAt: 1},   // high
			{ID: 4, Effective: ImportanceNormal, Slack: slack(0), CreatedAt: 9}, // behind, 0
			{ID: 5, Effective: ImportanceLow, Slack: slack(-2), CreatedAt: 9},   // behind, −2
			{ID: 6, PlanDate: "2026-10-01", Effective: ImportanceLow, CreatedAt: 9},
			{ID: 7, Effective: ImportanceNormal, Slack: slack(3), CreatedAt: 1},
			{ID: 8, Effective: ImportanceNormal, CreatedAt: 0}, // earlier than 1
			{ID: 9, Effective: ImportanceNormal, CreatedAt: 1}, // same as 1, higher id
			{ID: 10, PlanDate: "2026-10-14", Effective: ImportanceHigh, CreatedAt: 1},
		}

		got := BuildDraft("2026-10-15", seedToday, 0, in, unlimited, Tags{}, map[int64]bool{})
		ids := make([]int64, 0, len(got))

		for _, item := range got {
			ids = append(ids, item.ID)
		}

		if want := []int64{6, 5, 4, 3, 10, 7, 8, 1, 9, 2}; !slices.Equal(ids, want) {
			t.Errorf("order: got %v, want %v", ids, want)
		}
	})
}

// TestDraftReason pins the reason chips of seed.md "Plan draft (phase C2)" and
// the rule order of P-25 (AC-1).
func TestDraftReason(t *testing.T) {
	tags := seedTags()
	cal := seedCalendar()
	binding := Binding(cal.Rules)
	date := "2026-10-15"
	dateTags := cal.TagsOn(date)

	byID := make(map[int64]Candidate)
	for _, c := range seedDraftCandidates(cal, tags) {
		byID[c.ID] = c
	}

	cases := []struct {
		name string
		c    Candidate
		want Reason
	}{
		{"Записаться к стоматологу", byID[taskDentist], Reason{Kind: ReasonNotDone, Date: "2026-10-13"}},
		{"Оплатить коммунальные услуги", byID[taskUtilities], Reason{Kind: ReasonSlack}},
		{"Купить продукты на неделю", byID[taskGroceries], Reason{Kind: ReasonSlack}},
		{"Настроить резервное копирование ноутбука", byID[taskBackup], Reason{Kind: ReasonSlack}},
		{"Разобрать входящую почту", byID[taskInbox], Reason{Kind: ReasonDayTag, TagID: tagWork}},
		{"high Importance before the day Tag", Candidate{ID: 70, TagIDs: []int64{tagWork}, Effective: ImportanceHigh}, Reason{Kind: ReasonHighImportance}},
		{"the day Tag before a positive Slack", Candidate{ID: 71, TagIDs: []int64{tagWork}, Effective: ImportanceNormal, Slack: intPtr(3)}, Reason{Kind: ReasonDayTag, TagID: tagWork}},
		{"a Slack below 0 before high Importance", Candidate{ID: 72, Effective: ImportanceHigh, Slack: intPtr(-1)}, Reason{Kind: ReasonSlack}},
		{"no Tag, no Deadline", Candidate{ID: 73, Effective: ImportanceNormal}, Reason{Kind: ReasonNone}},
		{"a Plan date of today is not not_done", Candidate{ID: 74, PlanDate: seedToday, Effective: ImportanceNormal}, Reason{Kind: ReasonNone}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DraftReason(tc.c, date, seedToday, dateTags, binding, tags); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("the overdue seed Task has Slack 0", func(t *testing.T) {
		c := byID[taskUtilities]
		if !c.Overdue || c.Slack == nil || *c.Slack != 0 {
			t.Errorf("got Overdue %v, Slack %v; want true, 0", c.Overdue, c.Slack)
		}

		if got := *byID[taskGroceries].Slack; got != 2 {
			t.Errorf("Купить продукты Slack: got %d, want 2", got)
		}

		if got := *byID[taskBackup].Slack; got != 7 {
			t.Errorf("Настроить резервное копирование Slack: got %d, want 7", got)
		}
	})

	t.Run("the first carried binding Tag in name order", func(t *testing.T) {
		both := Calendar{Rules: []Rule{{TagID: tagWork, Weekdays: 127}, {TagID: tagDacha, Weekdays: 127}}, DefaultCapacity: 240}
		c := Candidate{ID: 75, TagIDs: []int64{tagWork, tagDacha}, Effective: ImportanceNormal}

		got := DraftReason(c, date, seedToday, both.TagsOn(date), Binding(both.Rules), tags)
		if want := (Reason{Kind: ReasonDayTag, TagID: tagDacha}); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}
