// services.go builds the long-lived services of the Instance before the HTTP
// server starts (A-6). Later tasks add fields to Services only, so Serve and
// every test keep one wiring point.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	"microjira/internal/attachments"
	"microjira/internal/auth"
	"microjira/internal/autoarchive"
	"microjira/internal/backup"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db/store"
	"microjira/internal/reminders"
	"microjira/internal/security"
	"microjira/internal/telegram"
)

// Services holds the services one Instance runs: the request hardening of A-8
// and the auth service of 007 here, and the loops that 017 to 027 add.
type Services struct {
	// Auth owns the password check, the sessions and the login throttle (A-8).
	Auth *auth.Service
	// CSRF guards every unsafe request; /api/v1 mounts its Handler (A-8).
	CSRF *security.CSRF
	// Proxies is the set of trusted proxy networks of the configuration.
	Proxies security.TrustedProxies
	// Telegram is the Bot of the Instance (P-16.1): its client exists only when
	// the configuration carries a token, and Serve runs its poller.
	Telegram *telegram.Service
	// Reminders is the Reminder and Digest engine of A-10; Serve runs its loop.
	Reminders *reminders.Engine
	// Attachments stores the image Attachments under the data directory (A-12).
	// Close releases the one os.Root it holds.
	Attachments *attachments.Store
	// Backup makes the copies of P-21; it shares the data-directory root of
	// Attachments, which owns its Close.
	Backup *backup.Service
	// AutoArchive archives the Completed Tasks of P-13 (phase A) at local
	// midnight; Serve runs its loop.
	AutoArchive *autoarchive.Service
}

// Close releases what the services hold: the attachment data-directory root.
// It is safe on a zero Services and may be called more than once.
func (s Services) Close() error {
	if s.Attachments == nil {
		return nil
	}

	return s.Attachments.Close()
}

// NewServices builds every service from the configuration and the Instance
// database. An error never carries the password or the bot token (A-8); the
// caller logs it once and exits 1.
func NewServices(ctx context.Context, cfg config.Config, db *sql.DB, clk clock.Clock, logger *slog.Logger) (Services, error) {
	queries := store.New(db)

	settings, err := queries.GetSettings(ctx)
	if err != nil {
		return Services{}, fmt.Errorf("read settings: %w", err)
	}

	csrf := security.NewCSRF()

	// The stored public URL is the one origin the CSRF guard trusts next to the
	// origin of the request itself; 009 refreshes it when updateSettings
	// changes the URL (A-8).
	if err := csrf.SetPublicURL(settings.PublicUrl.String); err != nil {
		return Services{}, fmt.Errorf("public url: %w", err)
	}

	// auth.New checks the password fingerprint and ends every session when the
	// configured password changed (A-8, P-17).
	authService, err := auth.New(ctx, queries, db, clk, cfg.Password, logger)
	if err != nil {
		return Services{}, fmt.Errorf("auth: %w", err)
	}

	botService, err := newTelegramService(cfg, db, clk, logger)
	if err != nil {
		return Services{}, err
	}

	// The files of A-12 follow the rows: the root is opened once here and swept
	// before the HTTP server listens (A-6). The copies of P-21 share it.
	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return Services{}, fmt.Errorf("data directory root: %w", err)
	}

	attachmentStore, err := newAttachmentStore(ctx, root, queries, clk, logger)
	if err != nil {
		_ = root.Close()

		return Services{}, err
	}

	// The engine owns the Quiet hours rule and the Digest selection, so the Bot
	// replies of P-26 read both from there (A-10, A-11).
	engine := newReminderEngine(db, botService, clk, logger)
	botService.SetQuietSource(engine)
	botService.SetTodaySource(engine)

	return Services{
		Auth:        authService,
		CSRF:        csrf,
		Proxies:     security.NewTrustedProxies(cfg.TrustedProxies),
		Telegram:    botService,
		Reminders:   engine,
		Attachments: attachmentStore,
		Backup:      backup.New(db, root, cfg.DataDir, clk, logger),
		AutoArchive: autoarchive.New(db, clk, logger),
	}, nil
}

// newReminderEngine builds the Reminder and Digest engine of A-10 over the one
// Bot service; Serve runs its loop with the other background loops.
func newReminderEngine(db *sql.DB, telegramService *telegram.Service, clk clock.Clock, logger *slog.Logger) *reminders.Engine {
	return reminders.New(reminders.Options{
		DB:        db,
		Clock:     clk,
		Telegram:  telegramService,
		Logger:    logger,
		StartedAt: clk.Now(),
		Sleep:     sleepContext,
	})
}

// sleepContext waits d or until ctx ends, whichever comes first (A-9); the
// engine's retry waits use it.
func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// newAttachmentStore builds the Attachment storage of A-12 over the one
// data-directory root of A-5 and runs its startup sweep: files without a row
// older than an hour go, and a row without its file gets one warning.
func newAttachmentStore(ctx context.Context, root *os.Root, queries *store.Queries, clk clock.Clock, logger *slog.Logger) (*attachments.Store, error) {
	service := attachments.New(root, clk, logger)

	refs, err := queries.ListAllAttachmentRefs(ctx)
	if err != nil {
		return nil, fmt.Errorf("attachment files: %w", err)
	}

	known := make(map[string]bool, len(refs))

	for _, ref := range refs {
		known[fmt.Sprintf("%d/%d.%s", ref.TaskID, ref.ID, ref.Ext)] = true
	}

	service.Sweep(known)

	return service, nil
}

// newTelegramService builds the Bot of the Instance (A-11). Without a token the
// service exists but stays disabled, so Settings can say «Бот не настроен»;
// with one it gets the long-polling client of NewBot. An error never carries the
// token (A-8).
func newTelegramService(cfg config.Config, db *sql.DB, clk clock.Clock, logger *slog.Logger) (*telegram.Service, error) {
	service := telegram.NewService(telegram.Options{
		DB:         db,
		Clock:      clk,
		Logger:     logger,
		Configured: cfg.TelegramToken != "",
	})

	if cfg.TelegramToken == "" {
		return service, nil
	}

	client, err := telegram.NewBot(cfg.TelegramToken, cfg.TelegramAPIURL, service)
	if err != nil {
		return nil, fmt.Errorf("telegram bot: %w", err)
	}

	service.SetAPI(client)

	return service, nil
}
