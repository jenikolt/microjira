// texts.go holds every string the Bot sends and the one escaper of A-11. The
// strings are Go constants because the Bot speaks outside the SPA dictionary
// (A-14.4): they never reach web/src/i18n/ru.ts.
package telegram

import "strings"

// The four strings of the Bot (Contracts → Telegram behavior). TextLinked is
// also the text of «Отправить тест» (025 reuses it).
const (
	// TextLinked answers a valid /start code and confirms the Linked chat (P-16.1).
	TextLinked = "Готово! Сюда будут приходить напоминания microjira."
	// TextLinkExpired answers an old, used or wrong code (P-16.1).
	TextLinkExpired = "Ссылка устарела. Создайте новую в настройках microjira."
	// TextNoAccess is the one neutral answer to /start from a stranger (P-16.1).
	TextNoAccess = "Это личный бот. Доступа нет."
	// ButtonOpenAgenda is the URL button of the Digest and of the test message
	// (P-16.2); it points at `<public URL>/`.
	ButtonOpenAgenda = "Открыть «Сроки»"
)

// The Reminder, Digest and missed-message strings of 025 (P-16.2–P-16.5). The
// format verbs stand for escaped user text, except TextDate and TextDateYear,
// whose text is the Owner-facing date of P-7.
const (
	// TextBefore is the first line of a before Reminder (P-16.3).
	TextBefore = "⏰ Через %s срок: <b>%s</b>"
	// TextDue is the first line of a due Reminder (P-16.3).
	TextDue = "⚠️ Срок наступил: <b>%s</b>"
	// TextDeadlineLine is the third line of a before Reminder (P-16.3).
	TextDeadlineLine = "Срок: %s"

	// ButtonDone and ButtonTomorrow are the callback buttons of a Reminder
	// (P-16.3, P-16.4); ButtonOpen opens the Task in the web app.
	ButtonDone     = "Готово"
	ButtonTomorrow = "На завтра"
	ButtonOpen     = "Открыть"

	// The five Reminder buttons of phase T (P-26.3); the Owner picks them in
	// «Кнопки в напоминаниях».
	ButtonPlusHour   = "Через 1 ч"
	ButtonWeek       = "Через неделю"
	ButtonMute       = "Не напоминать"
	ButtonPlanToday  = "В план на сегодня"
	ButtonNextColumn = "В следующую колонку"

	// TextOverdue, TextTodayOn and TextTomorrowOn are the Digest sections
	// (P-16.2). They are named apart from the relative day words of P-7 so the
	// two sets of copy cannot drift into each other.
	TextOverdue    = "Просрочено"
	TextTodayOn    = "Сегодня"
	TextTomorrowOn = "Завтра"
	// TextPlanToday is the Digest section of today's Day plan (P-16.2, phase
	// C1).
	TextPlanToday = "План на сегодня"
	// TextSuggestToday is the Digest section of today's Plan draft in place of
	// TextPlanToday (P-16.2 (C2); the first person is an Owner exception of
	// P-20).
	TextSuggestToday = "Предлагаю на сегодня"
	// ButtonAcceptPlan is the callback button of the draft section (P-16.2
	// (C2), P-16.4 (C2)); ButtonOpenPlan opens the Plan page.
	ButtonAcceptPlan = "Принять план"
	ButtonOpenPlan   = "Открыть план"
	// TextConflicts is the last paragraph of a Digest while the plan has a
	// Conflict (P-16.2, phase D). It names no Task, Tag or date (ADR 0007).
	TextConflicts = "В плане есть конфликты"
	// TextMore ends a cut Digest section or missed list (P-16.2).
	TextMore = "и ещё %d"

	// TextMissedHeader opens the one message about downtime (P-16.5).
	TextMissedHeader = "Пока сервер был недоступен, пропущены напоминания:"

	// The lead labels of «Напоминать до срока» (P-16.2). TextLeadMinutes keeps
	// the rendering total for a value the settings cannot store.
	TextLead15      = "15 мин"
	TextLead60      = "1 ч"
	TextLead180     = "3 ч"
	TextLead1440    = "1 день"
	TextLeadMinutes = "%d мин"

	// The relative day words and absolute date forms of P-7, shared with the
	// web `formatDeadline` of 004.
	TextToday     = "сегодня"
	TextTomorrow  = "завтра"
	TextYesterday = "вчера"
	TextDate      = "%d %s"
	TextDateYear  = "%d %s %d"

	// TextSeparator joins the parts of a line; TextTimeSuffix appends a local
	// time to a date word (P-7).
	TextSeparator  = " · "
	TextTimeSuffix = ", %s"
)

// The result lines a button press appends to its message and the one answer to
// a press from outside the Linked chat (P-16.4). TextNoAccess stays the answer
// to `/start` only.
const (
	// LineDone is the line of a completed Task (P-16.4).
	LineDone = "✅ Выполнено"
	// LinePostponedTo is the line of every Postpone (P-16.4 (T)): the verb takes
	// the new Deadline as P-7 words it in lower case (formatDeadline), so the
	// 026 lines «➡️ Перенесено на завтра, 18:00» and «➡️ Перенесено на
	// завтра» come out unchanged.
	LinePostponedTo = "➡️ Перенесено на %s"
	// LineMuted is the line of «Не напоминать» (P-16.4 (T)).
	LineMuted = "🔕 Напоминания выключены"
	// LinePlanned is the line of «В план на сегодня» (P-16.4 (T)).
	LinePlanned = "📅 Добавлено в план на сегодня"
	// LineMovedTo is the line of «В следующую колонку» to a Column that is not
	// Final; the verb takes the Column name as it is (P-16.4 (T)).
	LineMovedTo = "➡️ Перемещено в колонку «%s»"
	// TextLastColumn is the line of «В следующую колонку» on a Task in the last
	// Column (P-16.4 (T)).
	TextLastColumn = "Задача уже в последней колонке"
	// TextTaskDeleted is the line of a press on a deleted Task (P-16.4).
	TextTaskDeleted = "Задача удалена"
	// TextAlreadyCompleted is the line of a press on a Completed Task (P-16.4).
	TextAlreadyCompleted = "Уже выполнена"
	// TextNoFinalColumn is the line of a press when the Project has no Final
	// column (P-16.4).
	TextNoFinalColumn = "В проекте нет финальной колонки"
	// LinePlanAccepted is the line of «Принять план» (P-16.4 (C2)).
	LinePlanAccepted = "✅ План принят"
	// LinePlanGone is the line of «Принять план» when the draft has no placed
	// Task left or its date has passed (P-16.4 (C2), F-8 (a)).
	LinePlanGone = "Черновик плана уже устарел"
	// TextNoAccessButton is the one answer to a press from outside the Linked
	// chat (P-16.4).
	TextNoAccessButton = "Нет доступа"
)

// The replies of quick capture (P-26.1). They are answers, so «Уведомления»
// does not stop them (P-26).
const (
	// TextCaptured is the first line of the reply to a created Task; the verb
	// stands for the escaped Title.
	TextCaptured = "✅ Создана: <b>%s</b>"
	// TextNoProject answers a capture while no Project exists.
	TextNoProject = "Сначала создайте проект в microjira"
)

// The reply of `/today` (P-26.2); its plan section reuses TextPlanToday.
const (
	// TextDueToday is the section of the Due today Tasks.
	TextDueToday = "Сегодня срок"
	// TextNothingToday answers `/today` when both sections are empty.
	TextNothingToday = "На сегодня ничего нет"
)

// MonthsShort are the month abbreviations of P-7, January first. They match the
// dayjs `ru` locale `MMM` form that 004 uses: the short form carries a full stop
// except for May, June and July, which are written out.
var MonthsShort = [12]string{
	"янв.", "февр.", "мар.", "апр.", "мая", "июня",
	"июля", "авг.", "сент.", "окт.", "нояб.", "дек.",
}

// The callback data and URLs of the Reminder buttons (A-11). They are protocol,
// not copy, but they leave the Bot too, so they live in this file with the rest.
const (
	// CallbackDone is the «Готово» button data of P-16.4; 026 handles the press.
	CallbackDone = "v1:done:%d"
	// CallbackPostpone is the «На завтра» button data of P-16.4.
	CallbackPostpone = "v1:postpone:%d"
	// CallbackHour, CallbackWeek, CallbackMute, CallbackPlanToday and
	// CallbackNextColumn are the button data of phase T (A-11).
	CallbackHour       = "v1:hour:%d"
	CallbackWeek       = "v1:week:%d"
	CallbackMute       = "v1:mute:%d"
	CallbackPlanToday  = "v1:plantoday:%d"
	CallbackNextColumn = "v1:next:%d"
	// CallbackAcceptPlan is the «Принять план» button data of phase C2 (A-11):
	// the draft date as YYYYMMDD.
	CallbackAcceptPlan = "v1:acceptplan:%s"
	// TaskURLFormat is the «Открыть» target of A-11.
	TaskURLFormat = "%s/tasks/%d"
	// PlanURLFormat is the «Открыть план» target of P-16.2 (C2).
	PlanURLFormat = "%s/plan"
)

// escaper turns the three characters HTML mode reserves into entities (A-11).
// strings.Replacer runs in one pass, so the ampersands it writes are not
// escaped again.
var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// EscapeHTML escapes user text for the HTML parse mode (A-11). Only these three
// characters need escaping: Telegram accepts the rest as it is.
func EscapeHTML(s string) string {
	return escaper.Replace(s)
}
