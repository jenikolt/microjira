// deliver.go is the sending half of the reminders engine: the `sending` row
// before every send (at-most-once), the Task re-read before every try, the 429
// and retry waits, and the 403 that ends the pass while the Bot is blocked
// (A-10, P-16.5).
package reminders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-telegram/bot"

	"microjira/internal/db/store"
	"microjira/internal/telegram"
	"microjira/internal/tz"
)

// maxAttempts is the try count of A-10: one first try and at most four retries.
const maxAttempts = 5

// errStopped ends the pass when the Bot cannot send any more (P-16.5): the
// Telegram API rejected the token or the chat blocked the Bot.
var errStopped = errors.New("reminders: sending stopped")

// deliverJob is one message to send: the row data, the Task a Reminder re-reads
// before every try (taskID invalid for the Digest and the missed message) and
// the rendered message.
type deliverJob struct {
	kind       string
	taskID     sql.NullInt64
	key        string
	fireAt     int64
	deadlineAt int64
	out        telegram.OutMessage
}

// deliver sends one planned message (A-10). The row goes in first, so no code
// path sends without one; then up to 5 tries run. A returned error ends the
// pass; a `failed` or `skipped` row returns nil, so the pass continues.
func (e *Engine) deliver(ctx context.Context, job deliverJob, settings store.Setting, location *time.Location) error {
	now := e.clock.Now().UnixMilli()

	id, err := e.q.InsertReminderLog(ctx, store.InsertReminderLogParams{
		TaskID:    job.taskID,
		Kind:      job.kind,
		DedupeKey: job.key,
		FireAt:    job.fireAt,
		Status:    "sending",
		Attempts:  0,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return fmt.Errorf("insert the reminder log row %s: %w", job.key, err)
	}

	var attempts int64

	for {
		// Immediately before every try: the Task may be completed, archived,
		// muted or deleted, or its Deadline may have changed.
		skip, err := e.taskChanged(ctx, job)
		if err != nil {
			return err
		}

		if skip {
			return e.markStatus(ctx, id, "skipped", attempts)
		}

		out := job.out
		out.Silent = e.silent(settings, location)

		result, sendErr := e.telegram.Send(ctx, out)

		attempts++

		if sendErr == nil {
			return e.markSent(ctx, id, result.MessageID, attempts)
		}

		if isStopError(sendErr) {
			if err := e.markStatus(ctx, id, "failed", attempts); err != nil {
				return err
			}

			return errStopped
		}

		if isPermanentError(sendErr) {
			return e.markStatus(ctx, id, "failed", attempts)
		}

		delay := retryDelay(sendErr, attempts)

		if attempts >= maxAttempts {
			return e.markStatus(ctx, id, "failed", attempts)
		}

		if err := e.sleep(ctx, delay); err != nil {
			if markErr := e.markStatus(ctx, id, "failed", attempts); markErr != nil {
				return markErr
			}

			return fmt.Errorf("wait for the next try: %w", err)
		}
	}
}

// retryDelay is the wait before the next try (A-10): the `retry_after` of a 429,
// or 2, 4, 8, 16 s after a network error. The caller checks maxAttempts before
// using it.
func retryDelay(sendErr error, attempts int64) time.Duration {
	var tooMany *bot.TooManyRequestsError
	if errors.As(sendErr, &tooMany) {
		return time.Duration(tooMany.RetryAfter) * time.Second
	}

	return time.Duration(1<<attempts) * time.Second
}

// taskChanged reports whether a Reminder must not be sent any more: the Task is
// gone, Completed, Archived or Muted, or its Deadline moment changed since the
// plan (A-10). The Digest and the missed message have no Task to re-read.
func (e *Engine) taskChanged(ctx context.Context, job deliverJob) (bool, error) {
	if job.kind != kindBefore && job.kind != kindDue {
		return false, nil
	}

	row, err := e.q.GetReminderTask(ctx, job.taskID.Int64)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}

	if err != nil {
		return false, fmt.Errorf("re-read the task %d: %w", job.taskID.Int64, err)
	}

	if row.CompletedAt.Valid || row.ArchivedAt.Valid || row.Muted != 0 {
		return true, nil
	}

	return !row.DeadlineAt.Valid || row.DeadlineAt.Int64 != job.deadlineAt, nil
}

// isStopError reports the errors that end the whole pass (P-16.5): the Bot is
// blocked, the token is rejected, or no chat is linked any more.
func isStopError(err error) bool {
	return errors.Is(err, bot.ErrorForbidden) ||
		errors.Is(err, bot.ErrorUnauthorized) ||
		errors.Is(err, telegram.ErrNotLinked) ||
		errors.Is(err, telegram.ErrNotConfigured)
}

// isPermanentError reports the answers retrying cannot fix (A-10): a malformed
// message or a missing chat.
func isPermanentError(err error) bool {
	return errors.Is(err, bot.ErrorBadRequest) || errors.Is(err, bot.ErrorNotFound)
}

// silent is the `disable_notification` of a message, computed per try: inside
// the quiet window the message arrives without sound (P-16.2).
func (e *Engine) silent(settings store.Setting, location *time.Location) bool {
	if settings.QuietEnabled == 0 {
		return false
	}

	return inQuietHours(e.clock.Now().In(location).Format("15:04"), settings.QuietFrom, settings.QuietTo)
}

var _ telegram.QuietSource = (*Engine)(nil)

// QuietNow answers whether a message sent now arrives without sound (P-16.2):
// the silent rule of the Reminders over the settings row and the Owner time
// zone. The capture and `/today` replies of the Bot read it (P-26).
func (e *Engine) QuietNow(ctx context.Context) (bool, error) {
	settings, err := e.q.GetSettings(ctx)
	if err != nil {
		return false, fmt.Errorf("read settings: %w", err)
	}

	location, err := tz.LoadOwnerLocation(settings.TimeZone.String)
	if err != nil {
		return false, fmt.Errorf("owner time zone: %w", err)
	}

	return e.silent(settings, location), nil
}

// markSent records a sent message and its Telegram id.
func (e *Engine) markSent(ctx context.Context, id, messageID, attempts int64) error {
	err := e.q.MarkReminderSent(ctx, store.MarkReminderSentParams{
		MessageID: sql.NullInt64{Int64: messageID, Valid: true},
		Attempts:  attempts,
		UpdatedAt: e.clock.Now().UnixMilli(),
		ID:        id,
	})
	if err != nil {
		return fmt.Errorf("mark the reminder sent: %w", err)
	}

	return nil
}

// markStatus records a final status other than `sent`.
func (e *Engine) markStatus(ctx context.Context, id int64, status string, attempts int64) error {
	err := e.q.MarkReminderStatus(ctx, store.MarkReminderStatusParams{
		Status:    status,
		Attempts:  attempts,
		UpdatedAt: e.clock.Now().UnixMilli(),
		ID:        id,
	})
	if err != nil {
		return fmt.Errorf("mark the reminder %s: %w", status, err)
	}

	return nil
}
