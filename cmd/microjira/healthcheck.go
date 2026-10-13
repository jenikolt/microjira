package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"microjira/internal/config"
)

// healthcheckTimeout is the client timeout of the healthcheck subcommand (A-4).
const healthcheckTimeout = 5 * time.Second

// healthcheckURL builds the local healthz URL from the listen address.
func healthcheckURL(listenAddr string) (string, error) {
	_, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "", fmt.Errorf("%s: %w", listenAddr, err)
	}

	return "http://127.0.0.1:" + port + "/healthz", nil
}

// runHealthcheck asks the local server for /healthz. It prints nothing and exits
// 0 when the server answers 200.
func runHealthcheck(ctx context.Context, args []string, stderr io.Writer) int {
	if len(args) > 0 {
		_, _ = fmt.Fprintf(stderr, "microjira: healthcheck takes no arguments\n")
		usage(stderr)

		return 2
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "healthcheck: %v\n", err)

		return 1
	}

	url, err := healthcheckURL(cfg.ListenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "healthcheck: %v\n", err)

		return 1
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "healthcheck: %v\n", err)

		return 1
	}

	resp, err := (&http.Client{Timeout: healthcheckTimeout}).Do(req)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "healthcheck: %v\n", err)

		return 1
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = fmt.Fprintf(stderr, "healthcheck: status %d\n", resp.StatusCode)

		return 1
	}

	return 0
}
