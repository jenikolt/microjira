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

// fail writes one `<cmd>: <err>` line to stderr and returns the exit code 1.
func fail(cmd string, err error, stderr io.Writer) int {
	_, _ = fmt.Fprintf(stderr, "%s: %v\n", cmd, err)

	return 1
}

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
	if rejectArgs("healthcheck", args, stderr) {
		return 2
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fail("healthcheck", err, stderr)
	}

	url, err := healthcheckURL(cfg.ListenAddr)
	if err != nil {
		return fail("healthcheck", err, stderr)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fail("healthcheck", err, stderr)
	}

	resp, err := (&http.Client{Timeout: healthcheckTimeout}).Do(req)
	if err != nil {
		return fail("healthcheck", err, stderr)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = fmt.Fprintf(stderr, "healthcheck: status %d\n", resp.StatusCode)

		return 1
	}

	return 0
}
