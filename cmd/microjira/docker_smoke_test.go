//go:build dockersmoke

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	// smokeImage is the tag of the linux/amd64 image the smoke test loads.
	smokeImage = "microjira:smoke"
	// healthPolls and healthPollInterval wait up to 120 s for Docker's default
	// 30 s health interval to report the container as healthy (AC-2).
	healthPolls        = 60
	healthPollInterval = 2 * time.Second
)

// runDocker runs one docker command and returns its combined output. A non-zero
// exit fails the current test with the output in the message.
func runDocker(t *testing.T, args ...string) string {
	t.Helper()

	out, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(args, " "), err, out)
	}

	return string(out)
}

// runStep runs one subtest and stops the parent when it fails, so the later
// subtests do not run against a broken image or a dead container.
func runStep(t *testing.T, name string, fn func(t *testing.T)) {
	t.Helper()

	if !t.Run(name, fn) {
		t.FailNow()
	}
}

// containerLogs returns the container's logs, or the error text when the
// container is already gone.
func containerLogs(name string) string {
	out, err := exec.Command("docker", "logs", name).CombinedOutput()
	if err != nil {
		return fmt.Sprintf("docker logs %s: %v\n%s", name, err, out)
	}

	return string(out)
}

// TestDockerSmoke proves AC-1 to AC-4 of task 029 against a real Docker daemon:
// the image is built and loaded (AC-1), its config matches A-16 (AC-1), a
// container with only the password becomes healthy (AC-2), the CLI works inside
// it (AC-3), and both platforms build from native builder stages (AC-4). It
// needs the dockersmoke build tag with Docker and Buildx installed;
// `go tool task docker:smoke` runs it.
func TestDockerSmoke(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Fatalf("docker is not installed: %v", err)
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve the repo root: %v", err)
	}

	runStep(t, "build", func(t *testing.T) {
		runDocker(t, "buildx", "build",
			"--platform", "linux/amd64", "--load",
			"--build-arg", "VERSION=smoke",
			"-t", smokeImage, root)
	})

	runStep(t, "image_config", func(t *testing.T) {
		checkImageConfig(t)
	})

	// The container outlives its subtest because cli_in_container uses it; the
	// parent test removes it, and the pid in the name keeps a killed run from
	// clashing with the next one.
	name := fmt.Sprintf("microjira-smoke-%d", os.Getpid())
	parent := t

	runStep(t, "healthy", func(t *testing.T) {
		parent.Cleanup(func() {
			_, _ = exec.Command("docker", "rm", "-f", "-v", name).CombinedOutput()
		})

		runDocker(t, "run", "-d", "--name", name,
			"-e", "MICROJIRA_PASSWORD=smoke-password", smokeImage)

		var status string

		for range healthPolls {
			status = strings.TrimSpace(runDocker(t, "inspect", "--format", "{{.State.Health.Status}}", name))

			switch status {
			case "healthy":
				return
			case "unhealthy":
				t.Fatalf("container %s is unhealthy:\n%s", name, containerLogs(name))
			}

			time.Sleep(healthPollInterval)
		}

		t.Fatalf("container %s is %q after %d polls (%s); want healthy:\n%s",
			name, status, healthPolls, healthPolls*healthPollInterval, containerLogs(name))
	})

	runStep(t, "cli_in_container", func(t *testing.T) {
		if out := runDocker(t, "exec", name, "/microjira", "version"); !strings.Contains(out, "smoke") {
			t.Fatalf("`microjira version` printed %q; want the build-arg version \"smoke\"", out)
		}

		runDocker(t, "exec", name, "/microjira", "backup", "--out", "/data/smoke.tar")
	})

	runStep(t, "multi_platform", func(t *testing.T) {
		checkBuildPlatforms(t, root)

		runDocker(t, "buildx", "build",
			"--platform", "linux/amd64,linux/arm64",
			"--build-arg", "VERSION=smoke", root)
	})
}

// imageConfig is the part of `docker image inspect` that A-16 fixes.
type imageConfig struct {
	User         string
	Env          []string
	Entrypoint   []string
	ExposedPorts map[string]struct{}
	Volumes      map[string]struct{}
	Healthcheck  *struct {
		Test []string
	}
}

// checkImageConfig asserts the runtime stage of the built image (AC-1).
func checkImageConfig(t *testing.T) {
	t.Helper()

	out := runDocker(t, "image", "inspect", "--format", "{{json .Config}}", smokeImage)

	var cfg imageConfig
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &cfg); err != nil {
		t.Fatalf("decode the image config: %v\n%s", err, out)
	}

	if cfg.User == "" || cfg.User == "0" || cfg.User == "root" {
		t.Errorf("image User is %q; want the distroless nonroot user", cfg.User)
	}

	if !slices.Contains(cfg.Env, "MICROJIRA_DATA_DIR=/data") {
		t.Errorf("image Env has no MICROJIRA_DATA_DIR=/data: %v", cfg.Env)
	}

	if want := []string{"/microjira"}; !slices.Equal(cfg.Entrypoint, want) {
		t.Errorf("image Entrypoint is %v; want %v", cfg.Entrypoint, want)
	}

	if _, ok := cfg.ExposedPorts["8080/tcp"]; !ok {
		t.Errorf("image ExposedPorts is %v; want 8080/tcp", cfg.ExposedPorts)
	}

	if _, ok := cfg.Volumes["/data"]; !ok {
		t.Errorf("image Volumes is %v; want /data", cfg.Volumes)
	}

	if cfg.Healthcheck == nil {
		t.Fatal("image has no Healthcheck")
	}

	if want := []string{"CMD", "/microjira", "healthcheck"}; !slices.Equal(cfg.Healthcheck.Test, want) {
		t.Errorf("image Healthcheck.Test is %v; want %v", cfg.Healthcheck.Test, want)
	}
}

// buildPlatformLines are the two builder-stage lines of A-16. Docker Desktop
// ships QEMU, so a successful arm64 build alone does not prove that the stages
// run natively; these lines do.
var buildPlatformLines = []string{
	"FROM --platform=$BUILDPLATFORM node:24.21.0-bookworm-slim AS web",
	"FROM --platform=$BUILDPLATFORM golang:1.27.2-trixie AS build",
}

// checkBuildPlatforms requires both builder stages to run on the build platform
// (AC-4).
func checkBuildPlatforms(t *testing.T, root string) {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(root, "Dockerfile"))
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}

	lines := strings.Split(string(data), "\n")

	for _, want := range buildPlatformLines {
		if !slices.ContainsFunc(lines, func(line string) bool { return strings.TrimSpace(line) == want }) {
			t.Fatalf("Dockerfile has no %q line: a builder stage would run under QEMU", want)
		}
	}
}
