// deliver.go is the sending half of the reminders engine: the `sending` row
// before the send (at-most-once) and the `sent` or `failed` status after it.
// 025 Part C completes the re-read and retry rules of A-10 here.
package reminders

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"microjira/internal/db/store"
	"microjira/internal/telegram"
)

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

// deliver sends one planned message (A-10): the row goes in first, so no code
// path sends without one, then the message goes out once.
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

	out := job.out
	out.Silent = e.silent(settings, location)

	result, sendErr := e.telegram.Send(ctx, out)
	if sendErr != nil {
		return e.markStatus(ctx, id, "failed", 1)
	}

	return e.markSent(ctx, id, result.MessageID, 1)
}

// silent is the `disable_notification` of a message: inside the quiet window the
// message arrives without sound (P-16.2).
func (e *Engine) silent(settings store.Setting, location *time.Location) bool {
	if settings.QuietEnabled == 0 {
		return false
	}

	return inQuietHours(e.clock.Now().In(location).Format("15:04"), settings.QuietFrom, settings.QuietTo)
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
