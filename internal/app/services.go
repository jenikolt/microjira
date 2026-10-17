// services.go builds the long-lived services of the Instance before the HTTP
// server starts (A-6). Later tasks add fields to Services only, so Serve and
// every test keep one wiring point.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"microjira/internal/auth"
	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db/store"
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

	return Services{
		Auth:     authService,
		CSRF:     csrf,
		Proxies:  security.NewTrustedProxies(cfg.TrustedProxies),
		Telegram: botService,
	}, nil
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
