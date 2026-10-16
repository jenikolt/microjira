// services.go builds the long-lived services of the Instance before the HTTP
// server starts (A-6). Later tasks add fields to Services only, so Serve and
// every test keep one wiring point.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db/store"
	"microjira/internal/security"
)

// Services holds the services one Instance runs: the request hardening of A-8
// here, and the loops that 017 to 027 add.
type Services struct {
	// CSRF guards every unsafe request; /api/v1 mounts its Handler (A-8).
	CSRF *security.CSRF
	// Proxies is the set of trusted proxy networks of the configuration.
	Proxies security.TrustedProxies
}

// NewServices builds every service from the configuration and the Instance
// database. An error never carries the password or the bot token (A-8); the
// caller logs it once and exits 1.
func NewServices(ctx context.Context, cfg config.Config, db *sql.DB, clk clock.Clock, logger *slog.Logger) (Services, error) {
	settings, err := store.New(db).GetSettings(ctx)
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

	return Services{
		CSRF:    csrf,
		Proxies: security.NewTrustedProxies(cfg.TrustedProxies),
	}, nil
}
