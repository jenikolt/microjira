// Command microjira is the single binary of the Instance (A-4, A-5).
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

// version is the build stamp; `task build` sets it with -ldflags -X main.version.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run dispatches the subcommands and returns the process exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)

		return 2
	}

	switch args[0] {
	case "version":
		return runVersion(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "microjira: unknown command %q\n", args[0])
		usage(stderr)

		return 2
	}
}

// runVersion prints the version and exits 0.
func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		_, _ = fmt.Fprintf(stderr, "microjira: version takes no arguments\n")
		usage(stderr)

		return 2
	}

	_, _ = fmt.Fprintln(stdout, version)

	return 0
}

// usage prints the exact usage text to w.
func usage(w io.Writer) {
	_, _ = io.WriteString(w, usageText)
}

const usageText = `usage: microjira [command]

commands:
  serve        run the server (default)
  healthcheck  GET /healthz on the local server; exit 0 when it answers 200
  version      print the version
`
