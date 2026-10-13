package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if got := run(t.Context(), []string{"version"}, &stdout, &stderr); got != 0 {
		t.Fatalf("run version: got exit %d, want 0", got)
	}
	if got, want := stdout.String(), "dev\n"; got != want {
		t.Fatalf("run version stdout: got %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("run version stderr: got %q, want empty", stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	for _, arg := range []string{"frobnicate", "help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if got := run(t.Context(), []string{arg}, &stdout, &stderr); got != 2 {
				t.Fatalf("run %q: got exit %d, want 2", arg, got)
			}
			if !strings.Contains(stderr.String(), `unknown command "`+arg+`"`) {
				t.Fatalf("stderr %q does not name the unknown command %q", stderr.String(), arg)
			}
			if !strings.Contains(stderr.String(), "usage: microjira [command]") {
				t.Fatalf("stderr %q does not contain the usage line", stderr.String())
			}
		})
	}
}
