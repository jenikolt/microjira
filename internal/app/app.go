// Package app wires configuration, the clock and the HTTP server of the Instance.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"microjira/internal/clock"
	"microjira/internal/config"
	"microjira/internal/db"
)

// shutdownTimeout is how long Serve drains in-flight requests (A-6).
const shutdownTimeout = 8 * time.Second

// NewLogger builds the process logger, text or JSON per the configuration (A-17).
func NewLogger(w io.Writer, cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}

	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(w, opts)
	} else {
		handler = slog.NewTextHandler(w, opts)
	}

	return slog.New(handler)
}

// NewServer builds the http.Server with the timeouts of A-6.
func NewServer(h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       120 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}

// Serve starts the data directory, then listens on cfg.ListenAddr and serves
// until ctx is done. The caller logs the returned error and exits 1; Serve logs
// nothing itself except the startup line (A-5).
func Serve(ctx context.Context, cfg config.Config, logger *slog.Logger, version string) error {
	h, err := db.OpenDataDir(ctx, cfg.DataDir, clock.Real{}, logger)
	if err != nil {
		return fmt.Errorf("open data dir: %w", err)
	}

	// Runs after serveOn has drained and after every background loop returned,
	// and also on the error paths below (A-6, D8).
	defer func() {
		if err := h.Close(); err != nil {
			logger.Warn("close database", "err", err)
		}
	}()

	services, err := NewServices(ctx, cfg, h.DB, clock.Real{}, logger)
	if err != nil {
		return fmt.Errorf("services: %w", err)
	}

	// The attachment root of A-12 closes before the database and after every
	// background loop, the same moment the data directory is released.
	defer func() {
		if err := services.Close(); err != nil {
			logger.Warn("close services", "err", err)
		}
	}()

	// The background loops of A-6 run on their own context: serve shuts them
	// down and waits for them before the deferred close of the database.
	loopCtx, stopLoops := context.WithCancel(ctx)

	var loops sync.WaitGroup

	defer func() {
		stopLoops()
		loops.Wait()
	}()

	loops.Add(1)

	go func() {
		defer loops.Done()

		services.Auth.RunCleanup(loopCtx)
	}()

	// The Telegram poller of A-11 runs on the same context: serve stops it and
	// waits for it before the deferred close of the database. Without a bot
	// token its Run returns at once.
	loops.Add(1)

	go func() {
		defer loops.Done()

		services.Telegram.Run(loopCtx)
	}()

	// The Reminder and Digest engine of A-10 is its own 30 s loop; the same
	// WaitGroup waits for it before the database closes (D8).
	loops.Add(1)

	go func() {
		defer loops.Done()

		services.Reminders.Run(loopCtx)
	}()

	// Interrupted snapshots of an earlier copy go before the first tick; a
	// failure is a log line and never a failed start (P-21).
	if err := services.Backup.CleanupStale(); err != nil {
		logger.Warn("backup cleanup", "err", err)
	}

	// The daily copy of P-21 owns its loop like the A-6 scheduler loops: the
	// same context and WaitGroup, so wg.Wait() covers it before the DB closes.
	loops.Add(1)

	go func() {
		defer loops.Done()

		services.Backup.Loop(loopCtx)
	}()

	// The midnight auto-archive of P-13 (phase A) is one more A-6 loop: the
	// same context and WaitGroup, so wg.Wait() covers it before the DB closes.
	loops.Add(1)

	go func() {
		defer loops.Done()

		services.AutoArchive.Loop(loopCtx)
	}()

	ln, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	logger.Info("listening", "addr", cfg.ListenAddr, "version", version)

	deps := HandlerDeps{
		Config:   cfg,
		DB:       h.DB,
		Clock:    clock.Real{},
		Logger:   logger,
		Version:  version,
		Services: services,
	}

	return serveOn(ctx, NewServer(NewHandler(deps), logger), ln, logger)
}

// serveOn serves ln until ctx is done, then drains for shutdownTimeout and
// closes. It returns nil on a clean shutdown.
func serveOn(ctx context.Context, srv *http.Server, ln net.Listener, logger *slog.Logger) error {
	errc := make(chan error, 1)
	go func() {
		errc <- srv.Serve(ln)
	}()

	select {
	case err := <-errc:
		return dropErrServerClosed(err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown timed out", "error", err)
		_ = srv.Close()
	}

	return dropErrServerClosed(<-errc)
}

// dropErrServerClosed drops the expected http.ErrServerClosed.
func dropErrServerClosed(err error) error {
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
