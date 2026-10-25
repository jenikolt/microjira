// Command microjira is the single binary of the Instance (A-4, A-5).
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"microjira/internal/app"
	"microjira/internal/config"
	"microjira/web"
)

// version is the build stamp; `task build` sets it with -ldflags -X main.version.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run dispatches the subcommands and returns the process exit code. No argument
// means serve.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runServe(ctx, nil, stdout, stderr)
	}

	switch args[0] {
	case "serve":
		return runServe(ctx, args[1:], stdout, stderr)
	case "healthcheck":
		return runHealthcheck(ctx, args[1:], stderr)
	case "seed":
		return runSeed(ctx, args[1:], stderr)
	case "backup":
		return runBackup(ctx, args[1:], stderr)
	case "version":
		return runVersion(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "microjira: unknown command %q\n", args[0])
		usage(stderr)

		return 2
	}
}

// runServe loads the configuration and serves until ctx is done.
func runServe(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if rejectArgs("serve", args, stderr) {
		return 2
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		logger := slog.New(slog.NewTextHandler(stdout, nil))
		logger.Error("invalid configuration", "error", err)

		return 1
	}

	logger := app.NewLogger(stdout, cfg)

	// 034, A-16: a binary whose embedded SPA comes from another build stops
	// here, before the data directory opens. A stub build embeds no SPA.
	if spaVersion, embedded := web.SPAVersion(); embedded {
		if err := app.CheckBuildVersion(version, spaVersion); err != nil {
			logger.Error("build version mismatch", "error", err)

			return 1
		}
	}

	if err := app.Serve(ctx, cfg, logger, version); err != nil {
		logger.Error("server failed", "error", err)

		return 1
	}

	return 0
}

// runVersion prints the version and exits 0.
func runVersion(args []string, stdout, stderr io.Writer) int {
	if rejectArgs("version", args, stderr) {
		return 2
	}

	_, _ = fmt.Fprintln(stdout, version)

	return 0
}

// usage prints the exact usage text to w.
func usage(w io.Writer) {
	_, _ = io.WriteString(w, usageText)
}

// rejectArgs reports whether cmd was given extra arguments. It writes the
// `takes no arguments` line and the usage text to stderr when it was.
func rejectArgs(cmd string, args []string, stderr io.Writer) bool {
	if len(args) == 0 {
		return false
	}

	_, _ = fmt.Fprintf(stderr, "microjira: %s takes no arguments\n", cmd)
	usage(stderr)

	return true
}

const usageText = `usage: microjira [command]

commands:
  serve        run the server (default)
  healthcheck  GET /healthz on the local server; exit 0 when it answers 200
  seed         write the demo dataset into an empty database
  backup       write the database and the Attachments to a tar archive; needs --out <file.tar>
  version      print the version
`
