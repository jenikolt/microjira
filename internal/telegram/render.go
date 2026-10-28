// render.go builds the Reminder, Digest and missed-message texts of 025
// (P-16.2–P-16.5, A-11) and the replies of phase T (P-26). Every function here is pure: it takes the data the
// reminders engine read, and no clock, no database and no Bot state reach it.
package telegram

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"microjira/internal/tz"
)

const (
	// maxTitleRunes is the cut of P-16.3: longer Titles end at 200 runes.
	maxTitleRunes = 200
	// maxMessageLength is the Telegram limit of A-11 in UTF-16 units.
	maxMessageLength = 4096
	// digestLineLimit is the per-section line count a Digest starts with
	// (P-16.2); the length loop lowers it one line at a time.
	digestLineLimit = 15
)

// ReminderItem is the Task data one line of a Reminder, the Digest or the missed
// message needs. DeadlineDate is a local date, DeadlineTime is a local time or
// "" for a date-only Deadline (P-7). HasFinalColumn says whether the Project has
// a Final column right now, which hides «Готово»; HasNextColumn whether a Column
// right of the Task's own exists, which hides «В следующую колонку» (P-16.4).
type ReminderItem struct {
	TaskID         int64
	Title          string
	ProjectName    string
	ColumnName     string
	DeadlineDate   string
	DeadlineTime   string
	HasFinalColumn bool
	HasNextColumn  bool
}

// ReminderButton is one id of «Кнопки в напоминаниях» (P-26.3), spelled as the
// API schema `ReminderButton` and the settings columns store it.
type ReminderButton string

// The eight Reminder buttons of P-26.3.
const (
	ReminderButtonDone       ReminderButton = "done"
	ReminderButtonTomorrow   ReminderButton = "tomorrow"
	ReminderButtonPlusHour   ReminderButton = "plus_hour"
	ReminderButtonWeek       ReminderButton = "week"
	ReminderButtonMute       ReminderButton = "mute"
	ReminderButtonPlanToday  ReminderButton = "plan_today"
	ReminderButtonNextColumn ReminderButton = "next_column"
	ReminderButtonOpen       ReminderButton = "open"
)

// reminderCallbacks are the label and callback data format of each callback
// button (A-11); «Открыть» is the one URL button and is built apart.
var reminderCallbacks = map[ReminderButton][2]string{
	ReminderButtonDone:       {ButtonDone, CallbackDone},
	ReminderButtonTomorrow:   {ButtonTomorrow, CallbackPostpone},
	ReminderButtonPlusHour:   {ButtonPlusHour, CallbackHour},
	ReminderButtonWeek:       {ButtonWeek, CallbackWeek},
	ReminderButtonMute:       {ButtonMute, CallbackMute},
	ReminderButtonPlanToday:  {ButtonPlanToday, CallbackPlanToday},
	ReminderButtonNextColumn: {ButtonNextColumn, CallbackNextColumn},
}

// ParseReminderButtons reads a stored button list (P-26.3): the ids joined with
// `,` in order, the empty string for no button. An id outside the eight is
// returned apart in unknown, so the caller can log it; it never reaches a
// keyboard.
func ParseReminderButtons(stored string) (buttons []ReminderButton, unknown []string) {
	if stored == "" {
		return nil, nil
	}

	for _, id := range strings.Split(stored, ",") {
		button := ReminderButton(id)

		if _, ok := reminderCallbacks[button]; ok || button == ReminderButtonOpen {
			buttons = append(buttons, button)
		} else {
			unknown = append(unknown, id)
		}
	}

	return buttons, unknown
}

// RenderBefore builds the before Reminder of P-16.3: the lead, the Title, the
// Project and Column, the Deadline, and the buttons of «Кнопки в напоминаниях»
// for a before Reminder. publicURL "" means no URL button.
func RenderBefore(it ReminderItem, buttons []ReminderButton, leadMinutes int64, today, publicURL string) OutMessage {
	text := strings.Join([]string{
		fmt.Sprintf(TextBefore, leadLabel(leadMinutes), escapeTitle(it.Title)),
		projectLine(it),
		fmt.Sprintf(TextDeadlineLine, formatDeadline(it.DeadlineDate, it.DeadlineTime, today)),
	}, "\n")

	return OutMessage{Text: text, Keyboard: reminderKeyboard(it, buttons, publicURL)}
}

// RenderDue builds the due Reminder of P-16.3: the Title, the Project and
// Column, and the buttons of «Кнопки в напоминаниях» for a due Reminder.
func RenderDue(it ReminderItem, buttons []ReminderButton, today, publicURL string) OutMessage {
	text := strings.Join([]string{
		fmt.Sprintf(TextDue, escapeTitle(it.Title)),
		projectLine(it),
	}, "\n")

	return OutMessage{Text: text, Keyboard: reminderKeyboard(it, buttons, publicURL)}
}

// DigestData is the content of one Digest (P-16.2): the three Deadline
// sections and the Titles of today's Day plan (phase C1). PlanIsDraft marks Plan
// as the placed Tasks of today's Plan draft, whose date is DraftDate (phase C2,
// task 058). Conflicts adds the line TextConflicts (phase D, task 062).
type DigestData struct {
	Overdue, Today, Tomorrow, Plan []ReminderItem
	PlanIsDraft                    bool
	DraftDate                      string // YYYY-MM-DD, with PlanIsDraft
	Conflicts                      bool   // the plan has a Conflict (P-29)
}

// RenderDigest builds the daily Digest of P-16.2: the sections «Просрочено»,
// «Сегодня», «Завтра» and TextPlanToday (phase C1), each with at most limit
// lines and «и ещё N» when it is cut, and the «Открыть «Сроки»» button. The
// limit falls by one for every section together while the text is too long for
// Telegram (A-11). With PlanIsDraft and a Plan line the plan section is titled
// TextSuggestToday and the keyboard is «Принять план», «Открыть план» and
// «Открыть «Сроки»», 2 per row; without a public URL only «Принять план»
// (P-16.2 (C2)). With Conflicts the last paragraph, after every section, is
// TextConflicts; the cut lowers only the sections (P-16.2, phase D).
func RenderDigest(data DigestData, today, publicURL string) OutMessage {
	draft := data.PlanIsDraft && len(data.Plan) > 0

	planTitle := TextPlanToday
	if draft {
		planTitle = TextSuggestToday
	}

	last := ""
	if data.Conflicts {
		last = TextConflicts
	}

	out := OutMessage{Text: fitSectionsWith([]digestSection{
		{TextOverdue, data.Overdue, lineOverdue},
		{TextTodayOn, data.Today, lineTimed},
		{TextTomorrowOn, data.Tomorrow, lineTimed},
		{planTitle, data.Plan, linePlan},
	}, today, last)}

	switch {
	case draft:
		buttons := []Button{{Text: ButtonAcceptPlan, Data: fmt.Sprintf(CallbackAcceptPlan, strings.ReplaceAll(data.DraftDate, "-", ""))}}
		if publicURL != "" {
			buttons = append(buttons,
				Button{Text: ButtonOpenPlan, URL: fmt.Sprintf(PlanURLFormat, publicURL)},
				Button{Text: ButtonOpenAgenda, URL: publicURL + "/"})
		}

		out.Keyboard = inRows(buttons)
	case publicURL != "":
		out.Keyboard = [][]Button{{{Text: ButtonOpenAgenda, URL: publicURL + "/"}}}
	}

	return out
}

// RenderMissed builds the one message about the moments that fell into downtime
// (P-16.5). items arrives in moment order; the lines are cut like a Digest
// section.
func RenderMissed(items []ReminderItem, today string) OutMessage {
	limit := digestLineLimit
	text := renderMissed(items, today, limit)

	for utf16Len(text) > maxMessageLength && limit > 0 {
		limit--
		text = renderMissed(items, today, limit)
	}

	return OutMessage{Text: text}
}

// RenderCaptured builds the reply to a created Task (P-26.1): the Title, the
// Project and Column, and one row with «Открыть» (only with a public URL) and
// «В план на сегодня». No Tag appears (ADR 0007).
func RenderCaptured(outcome CaptureOutcome, publicURL string) OutMessage {
	text := fmt.Sprintf(TextCaptured, escapeTitle(outcome.Title)) + "\n" +
		EscapeHTML(outcome.ProjectName) + TextSeparator + EscapeHTML(outcome.ColumnName)

	buttons := make([]Button, 0, 2)

	if publicURL != "" {
		buttons = append(buttons, Button{Text: ButtonOpen, URL: fmt.Sprintf(TaskURLFormat, publicURL, outcome.TaskID)})
	}

	buttons = append(buttons, Button{Text: ButtonPlanToday, Data: fmt.Sprintf(CallbackPlanToday, outcome.TaskID)})

	return OutMessage{Text: text, Keyboard: inRows(buttons)}
}

// reminderKeyboard builds the keyboard of one Reminder (P-16.3 (T), P-16.4):
// one button per id, in list order, 2 per row (P-26.3). A button hidden at send
// time is skipped and leaves no hole: «Готово» without a Final column, «В
// следующую колонку» without a Column right of the Task's own, «Открыть»
// without a public URL. An unknown id is skipped too.
func reminderKeyboard(it ReminderItem, ids []ReminderButton, publicURL string) [][]Button {
	buttons := make([]Button, 0, len(ids))

	for _, id := range ids {
		switch {
		case id == ReminderButtonDone && !it.HasFinalColumn,
			id == ReminderButtonNextColumn && !it.HasNextColumn:
			continue
		case id == ReminderButtonOpen:
			if publicURL != "" {
				buttons = append(buttons, Button{Text: ButtonOpen, URL: fmt.Sprintf(TaskURLFormat, publicURL, it.TaskID)})
			}

			continue
		}

		callback, ok := reminderCallbacks[id]
		if !ok {
			continue
		}

		buttons = append(buttons, Button{Text: callback[0], Data: fmt.Sprintf(callback[1], it.TaskID)})
	}

	return inRows(buttons)
}

// The line forms of the Digest sections (P-16.2).
const (
	lineOverdue = iota // the whole Deadline
	lineTimed          // the time of day only: the section title names the day
	linePlan           // the Title only
)

// RenderToday builds the reply to `/today` (P-26.2): the section «План на
// сегодня» with the Titles of today's Day plan and «Сегодня срок» with the
// lines of the Digest section «Сегодня», each cut like a Digest section; with
// both empty, TextNothingToday. No keyboard: P-26.2 names no button.
func RenderToday(plan, dueToday []ReminderItem, today string) OutMessage {
	if len(plan) == 0 && len(dueToday) == 0 {
		return OutMessage{Text: TextNothingToday}
	}

	return OutMessage{Text: fitSections([]digestSection{
		{TextPlanToday, plan, linePlan},
		{TextDueToday, dueToday, lineTimed},
	}, today)}
}

// digestSection is one titled list of a Digest-style message (P-16.2): the
// title, its Tasks and the form of its lines.
type digestSection struct {
	title string
	items []ReminderItem
	form  int
}

// fitSections renders the sections with at most 15 lines each and lowers the
// limit by one line for every section together while the text is too long for
// Telegram (A-11).
func fitSections(sections []digestSection, today string) string {
	return fitSectionsWith(sections, today, "")
}

// fitSectionsWith is fitSections with a last paragraph after the sections
// ("" = none); the cut lowers only the sections, the last paragraph stays.
func fitSectionsWith(sections []digestSection, today, last string) string {
	render := func(limit int) string {
		parts := make([]string, 0, 2)

		for _, part := range []string{renderSections(sections, today, limit), last} {
			if part != "" {
				parts = append(parts, part)
			}
		}

		return strings.Join(parts, "\n\n")
	}

	limit := digestLineLimit
	text := render(limit)

	for utf16Len(text) > maxMessageLength && limit > 0 {
		limit--
		text = render(limit)
	}

	return text
}

// renderSections joins the non-empty sections with one empty line between them
// (P-16.2). today and tomorrow lines carry only the time of day: the section
// title already names the day. Plan section lines carry the Title only.
func renderSections(sections []digestSection, today string, limit int) string {
	parts := make([]string, 0, len(sections))

	for _, section := range sections {
		if len(section.items) == 0 {
			continue
		}

		lines := []string{"<b>" + section.title + "</b>"}

		shown := min(limit, len(section.items))
		for _, item := range section.items[:shown] {
			lines = append(lines, digestLine(item, today, section.form))
		}

		if cut := len(section.items) - shown; cut > 0 {
			lines = append(lines, fmt.Sprintf(TextMore, cut))
		}

		parts = append(parts, strings.Join(lines, "\n"))
	}

	return strings.Join(parts, "\n\n")
}

// renderMissed joins the header and the at-most-limit lines of the missed list.
func renderMissed(items []ReminderItem, today string, limit int) string {
	lines := []string{TextMissedHeader}

	shown := min(limit, len(items))
	for _, item := range items[:shown] {
		lines = append(lines, missedLine(item, today))
	}

	if cut := len(items) - shown; cut > 0 {
		lines = append(lines, fmt.Sprintf(TextMore, cut))
	}

	return strings.Join(lines, "\n")
}

// digestLine is one Task line of a Digest section. An Overdue line names its
// whole Deadline; Today and Tomorrow name the time of day only, and no time at
// all for a date-only Deadline; a plan section line is the Title only
// (P-16.2).
func digestLine(it ReminderItem, today string, form int) string {
	if form == linePlan {
		return "• " + escapeTitle(it.Title)
	}

	line := "• " + escapeTitle(it.Title) + TextSeparator + EscapeHTML(it.ProjectName)

	if form == lineTimed {
		if it.DeadlineTime != "" {
			line += TextSeparator + it.DeadlineTime
		}

		return line
	}

	return line + TextSeparator + formatDeadline(it.DeadlineDate, it.DeadlineTime, today)
}

// missedLine is one Task line of the missed message (P-16.5): the same fields
// as an Overdue Digest line.
func missedLine(it ReminderItem, today string) string {
	return "• " + escapeTitle(it.Title) + TextSeparator + EscapeHTML(it.ProjectName) +
		TextSeparator + formatDeadline(it.DeadlineDate, it.DeadlineTime, today)
}

// projectLine is the `{project} · {column}` line of a Reminder (P-16.3).
func projectLine(it ReminderItem) string {
	return EscapeHTML(it.ProjectName) + TextSeparator + EscapeHTML(it.ColumnName)
}

// escapeTitle cuts a Title to 200 runes and escapes it (P-16.3). The cut comes
// first, so the limit counts the Owner's characters, not the entities.
func escapeTitle(title string) string {
	runes := []rune(title)
	if len(runes) > maxTitleRunes {
		title = string(runes[:maxTitleRunes])
	}

	return EscapeHTML(title)
}

// leadLabel is the `{lead}` of a before Reminder (P-16.2): the four settings
// labels, and a plain minute label for a value the settings cannot store.
func leadLabel(leadMinutes int64) string {
	switch leadMinutes {
	case 15:
		return TextLead15
	case 60:
		return TextLead60
	case 180:
		return TextLead180
	case 1440:
		return TextLead1440
	default:
		return fmt.Sprintf(TextLeadMinutes, leadMinutes)
	}
}

// formatDeadline is the one Deadline label of the Bot (P-7): «сегодня»,
// «завтра» or «вчера» where they fit, otherwise `D MMM` with the year only when
// it differs from today's. A timed Deadline gets `, HH:mm`; timeOrEmpty "" is a
// date-only Deadline. It matches the `formatDeadline` of 004 in the web client.
func formatDeadline(date, timeOrEmpty, today string) string {
	label := absoluteDate(date, today)

	if timeOrEmpty != "" {
		label += fmt.Sprintf(TextTimeSuffix, timeOrEmpty)
	}

	return label
}

// absoluteDate words the date part of formatDeadline. A date the layout rejects
// is returned as it came: the schema only stores `YYYY-MM-DD`, and a reminder
// must not fail on it.
func absoluteDate(date, today string) string {
	day, err := time.Parse(tz.LocalDateLayout, date)
	if err != nil {
		return date
	}

	current, err := time.Parse(tz.LocalDateLayout, today)
	if err != nil {
		return date
	}

	switch {
	case date == today:
		return TextToday
	case date == current.AddDate(0, 0, 1).Format(tz.LocalDateLayout):
		return TextTomorrow
	case date == current.AddDate(0, 0, -1).Format(tz.LocalDateLayout):
		return TextYesterday
	case day.Year() != current.Year():
		return fmt.Sprintf(TextDateYear, day.Day(), MonthsShort[day.Month()-1], day.Year())
	default:
		return fmt.Sprintf(TextDate, day.Day(), MonthsShort[day.Month()-1])
	}
}

// utf16Len counts the UTF-16 units of s, which is how Telegram measures the
// 4096 limit of A-11: an astral rune costs two units.
func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}
