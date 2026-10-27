// callbacks.go handles the presses on the buttons of a Reminder (P-16.4, A-11):
// the access check, the answer, the Task change through TaskActions and the
// edit that replaces the keyboard with the result line.
package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// The callback actions of A-11; they are the middle element of the
// `v1:<action>:<taskId>` data the buttons carry. `done` and `postpone` are the
// 026 actions, the next five come with phase T (055), and `acceptplan` with
// phase C2 (058) carries a draft date `YYYYMMDD` in place of the Task id.
const (
	callbackDone       = "done"
	callbackPostpone   = "postpone"
	callbackHour       = "hour"
	callbackWeek       = "week"
	callbackMute       = "mute"
	callbackPlanToday  = "plantoday"
	callbackNextColumn = "next"
	callbackAcceptPlan = "acceptplan"
)

// callbackDateLayout is the draft date of `v1:acceptplan:<YYYYMMDD>`.
const callbackDateLayout = "20060102"

// press is one parsed callback_data value: the action and its Task id, or the
// draft date (YYYY-MM-DD) of `acceptplan`.
type press struct {
	action string
	taskID int64
	date   string
}

// parseCallbackData reads one callback_data value of A-11: exactly
// `v1:<action>:<id>` with one of the seven Task actions and a positive base-10
// int64 id, or `v1:acceptplan:<YYYYMMDD>` whose 8 digits form a real date.
// Anything else is no press of ours (P-16.4).
func parseCallbackData(data string) (press, bool) {
	parts := strings.Split(data, ":")
	if len(parts) != 3 || parts[0] != "v1" {
		return press{}, false
	}

	switch parts[1] {
	case callbackDone, callbackPostpone, callbackHour, callbackWeek, callbackMute, callbackPlanToday, callbackNextColumn:
	case callbackAcceptPlan:
		return parseAcceptPlan(parts[2])
	default:
		return press{}, false
	}

	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || id <= 0 {
		return press{}, false
	}

	return press{action: parts[1], taskID: id}, true
}

// parseAcceptPlan reads the `YYYYMMDD` of `v1:acceptplan`: 8 digits that form a
// real date.
func parseAcceptPlan(value string) (press, bool) {
	if len(value) != len(callbackDateLayout) || strings.Trim(value, "0123456789") != "" {
		return press{}, false
	}

	day, err := time.Parse(callbackDateLayout, value)
	if err != nil {
		return press{}, false
	}

	return press{action: callbackAcceptPlan, date: day.Format(time.DateOnly)}, true
}

// callbackTarget reads the chat and the message a press belongs to from the two
// pointers of MaybeInaccessibleMessage, never from its Type: the zero Type also
// stands for "no message came". accessible is false for an inaccessible message
// (an old message Telegram cannot edit) and ok is false when the query carries
// no message at all (inline mode).
func callbackTarget(query *models.CallbackQuery) (chatID int64, messageID int, accessible, ok bool) {
	switch {
	case query.Message.Message != nil:
		return query.Message.Message.Chat.ID, query.Message.Message.ID, true, true
	case query.Message.InaccessibleMessage != nil:
		return query.Message.InaccessibleMessage.Chat.ID, query.Message.InaccessibleMessage.MessageID, false, true
	default:
		return 0, 0, false, false
	}
}

// handleCallback handles one callback_query of the Bot (P-16.4, A-11), in the
// order of the contract: parse the data, check that the press comes from the
// Linked chat and its sender, answer the button, apply the Task change, then
// append the result line and remove the keyboard. A repeated press on a message
// that was already applied is answered and dropped.
func (s *Service) handleCallback(ctx context.Context, query *models.CallbackQuery) {
	parsed, ok := parseCallbackData(query.Data)
	if !ok {
		s.answerCallback(ctx, query.ID, "")

		return
	}

	chatID, messageID, accessible, hasMessage := callbackTarget(query)

	linkedChat, userID, linked, err := s.LinkedChat(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: read the linked chat", "err", err)
	}

	// No message, another sender, another chat or no Linked chat at all: the one
	// answer carries the text, and neither the Task nor the message changes. A
	// foreign chat's message must not be edited (P-16.4).
	if err != nil || !hasMessage || !linked || query.From.ID != userID || chatID != linkedChat {
		s.answerCallback(ctx, query.ID, TextNoAccessButton)

		return
	}

	// A-11 answers before the Task change, so the spinner stops at once and an
	// error of an old query does not stop the press.
	s.answerCallback(ctx, query.ID, "")

	if s.isHandled(chatID, messageID) {
		return
	}

	actions := s.taskActions()
	if actions == nil {
		s.logger.ErrorContext(ctx, "telegram: the bot task actions are not wired",
			"action", parsed.action, "taskId", parsed.taskID, "date", parsed.date)

		return
	}

	outcome, err := applyAction(ctx, actions, parsed)
	if err != nil {
		// The message keeps its buttons, so the Owner can press again.
		s.logger.ErrorContext(ctx, "telegram: apply the button press",
			"action", parsed.action, "taskId", parsed.taskID, "date", parsed.date, "err", err)

		return
	}

	line := outcomeLine(outcome)

	if accessible {
		s.editCallbackMessage(ctx, chatID, query.Message.Message, line)
	} else {
		// An inaccessible message cannot be edited; the Task change stands
		// (P-16.4).
		s.logger.InfoContext(ctx, "telegram: press on an inaccessible message",
			"id", query.ID, "messageId", messageID)
	}

	s.markHandled(chatID, messageID)
}

// applyAction dispatches one parsed press to its TaskActions method (P-16.4):
// the three Postpone actions share one method with their step.
func applyAction(ctx context.Context, actions TaskActions, parsed press) (ButtonOutcome, error) {
	taskID := parsed.taskID

	switch parsed.action {
	case callbackDone:
		return actions.CompleteFromBot(ctx, taskID)
	case callbackPostpone:
		return actions.PostponeFromBot(ctx, taskID, PostponeTomorrow)
	case callbackHour:
		return actions.PostponeFromBot(ctx, taskID, PostponeHour)
	case callbackWeek:
		return actions.PostponeFromBot(ctx, taskID, PostponeWeek)
	case callbackMute:
		return actions.MuteFromBot(ctx, taskID)
	case callbackPlanToday:
		return actions.PlanTodayFromBot(ctx, taskID)
	case callbackNextColumn:
		return actions.NextColumnFromBot(ctx, taskID)
	case callbackAcceptPlan:
		return actions.AcceptPlanFromBot(ctx, parsed.date)
	default:
		return ButtonOutcome{}, fmt.Errorf("callback action %q: unknown", parsed.action)
	}
}

// outcomeLine words one outcome of P-16.4 for the line the edited message gets.
// The edit sends no parse mode, so a Column name goes in as it is.
func outcomeLine(outcome ButtonOutcome) string {
	switch outcome.Kind {
	case OutcomeDone:
		return LineDone
	case OutcomePostponed:
		return fmt.Sprintf(LinePostponedTo, formatDeadline(outcome.DeadlineDate, outcome.DeadlineTime, outcome.Today))
	case OutcomeMuted:
		return LineMuted
	case OutcomePlanned:
		return LinePlanned
	case OutcomeMoved:
		return fmt.Sprintf(LineMovedTo, outcome.ColumnName)
	case OutcomeLastColumn:
		return TextLastColumn
	case OutcomeDeleted:
		return TextTaskDeleted
	case OutcomeAlreadyCompleted:
		return TextAlreadyCompleted
	case OutcomeNoFinalColumn:
		return TextNoFinalColumn
	case OutcomePlanAccepted:
		return LinePlanAccepted
	case OutcomePlanGone:
		return LinePlanGone
	default:
		return ""
	}
}

// editCallbackMessage appends line to the pressed message and removes its
// keyboard (P-16.4), inside the 1.1 s spacing of P-16.5. No parse mode is set:
// the original entities keep the bold Title. An empty non-nil keyboard is the
// only way to send "no buttons" (a nil markup is omitted from the request).
func (s *Service) editCallbackMessage(ctx context.Context, chatID int64, message *models.Message, line string) {
	params := &bot.EditMessageTextParams{
		ChatID:             chatID,
		MessageID:          message.ID,
		Text:               message.Text + "\n\n" + line,
		Entities:           message.Entities,
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ReplyMarkup:        &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{}},
	}

	err := s.withSpacing(ctx, func(ctx context.Context) error {
		api := s.currentAPI()
		if api == nil {
			return ErrUnavailable
		}

		_, err := api.EditMessageText(ctx, params)

		return err
	})
	if err != nil {
		s.logger.WarnContext(ctx, "telegram: edit the pressed message", "messageId", message.ID, "err", err)
	}
}

// answerCallback answers one button press (A-11) without the 1.1 s spacing: A-11
// answers before the Task change. An error (the query is older than about 15
// seconds) is logged at debug and ignored.
func (s *Service) answerCallback(ctx context.Context, id, text string) {
	api := s.currentAPI()
	if api == nil {
		return
	}

	_, err := api.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: id,
		Text:            text,
	})
	if err != nil {
		s.logger.DebugContext(ctx, "telegram: answer the button press", "id", id, "err", err)
	}
}
