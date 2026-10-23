# 029 — Docker image, compose example and deploy guide

## Context

ADR 0005 targets a home server or NAS: one container, plain HTTP on the LAN, Telegram by long polling. A-16 fixes the image: a Node stage builds the SPA, a Go stage cross-compiles the binary with the SPA embedded, and a distroless `nonroot` runtime runs it with `/data` as the data directory and the `healthcheck` subcommand as the Docker health check. Earlier tasks provide everything the image runs: 005 the `embedspa` build (`web/embed.go`, Taskfile `build` with the git-describe version), 001 the `serve`, `healthcheck` and `version` subcommands and A-5 configuration, 002 the writable-data-dir check that names the process UID and the compose `user:` fix, 027 the `backup` subcommand and the README "Backup and restore" section, 028 the `seed` subcommand. This task adds `Dockerfile`, `.dockerignore`, `compose.example.yaml`, the Taskfile tasks `docker` and `docker:smoke`, an automated container smoke test and the README deploy section. 032 later adds Playwright e2e against the local binary, not the image.

## Goal

`docker buildx` builds a linux/amd64 + linux/arm64 image per A-16 whose container becomes healthy, and the README tells the Owner how to deploy it.

## Dependencies

- 005, 027 and 028 are `done` (and through them 001, 002, 003, 017). Assumed facts:
  - `Taskfile.yml` has the top-level variable `VERSION` = `git describe --tags --always --dirty` (001), which `build` passes to `-X main.version`; every task sees it, so `docker` uses it too. `npm run build` in `web/` writes `web/dist` (003, 005).
  - `cmd/microjira seed` (028) takes the `.lock`, so it cannot run next to `serve`.
  - `cmd/microjira`: `healthcheck` GETs `http://127.0.0.1:<port>/healthz` (port from `MICROJIRA_LISTEN_ADDR`, default `:8080`) and exits 0/1; `version` prints `main.version`; `backup --out <file>` works while `serve` runs (027).
  - `.gitignore` already ignores `bin/`, `data/`, `web/node_modules/`, `web/dist/` (001).
- Docker with Buildx must be installed on the dev machine. If `docker version` fails, stop and ask (AGENTS.md, Ambiguity: dependency).

## In scope

- `Dockerfile` (A-16), `.dockerignore`, `compose.example.yaml` (A-16).
- Taskfile tasks `docker` (A-4) and `docker:smoke`.
- `cmd/microjira/docker_smoke_test.go` behind the build tag `dockersmoke`.
- README section "Deploy with Docker": environment variables, local-disk volume, NAS UID `user:`, public URL, Telegram setup with BotFather incl. `/setjoingroups` → Disable, updates.

## Out of scope

- Publishing images to a registry, CI pipelines, image signing: not in v1.
- Playwright e2e and screenshots — 032.
- TLS or a reverse proxy in the image: HTTPS is the Owner's own proxy (ADR 0005); the README only names `MICROJIRA_TRUSTED_PROXIES`.
- Backup and restore text — done in 027 (link to it).
- Any change to the Go server or the SPA. If the image needs one, stop and ask.

## Files

| Path | Action | Purpose |
|---|---|---|
| `Dockerfile` | create | three stages (A-16) |
| `.dockerignore` | create | keep the build context small |
| `compose.example.yaml` | create | one service (A-16) |
| `Taskfile.yml` | modify | tasks `docker`, `docker:smoke` |
| `cmd/microjira/docker_smoke_test.go` | create | `TestDockerSmoke` (`//go:build dockersmoke`) |
| `README.md` | modify | "Deploy with Docker" |

No generated files.

## Contracts

### Image (A-16)

`Dockerfile`, exactly these stages and instructions:

```dockerfile
FROM --platform=$BUILDPLATFORM node:24.21.0-bookworm-slim AS web
ARG VERSION=dev
WORKDIR /src/web
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN VITE_APP_VERSION=$VERSION npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.2-trixie AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -tags embedspa,timetzdata -trimpath \
      -ldflags "-X main.version=${VERSION}" \
      -o /out/microjira ./cmd/microjira \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/microjira /microjira
COPY --from=build --chown=65532:65532 /out/data /data
ENV MICROJIRA_DATA_DIR=/data
EXPOSE 8080
VOLUME /data
HEALTHCHECK CMD ["/microjira","healthcheck"]
ENTRYPOINT ["/microjira"]
```

Reasons the worker must keep:

- `--platform=$BUILDPLATFORM` on both builder stages (A-16 states it for `build`; the `web` stage gets it too because the SPA is platform-independent): npm and Go run natively and Go cross-compiles, so the arm64 image needs no QEMU. Record this under Decisions.
- `/data` is created in the build stage and copied with owner `65532:65532` (the distroless `nonroot` user) before `VOLUME /data`: a new anonymous or named volume copies this owner, so the default container can write its data directory. Distroless has no shell, so `RUN mkdir` is impossible in the runtime stage.
- `VERSION` comes from the Taskfile; without it the binary reports `dev`. Both stages declare `ARG VERSION`, so `main.version` and the SPA's `VITE_APP_VERSION` carry the same string, as `go tool task build` does (031 reads `VITE_APP_VERSION` for the new-version banner; until 031 lands the variable is unused and harmless).

`.dockerignore` (one pattern per line): `.git`, `bin/`, `data/`, `docs/`, `tools/`, `tmp/`, `**/*.db`, `**/*.db-wal`, `**/*.db-shm`, `web/node_modules/`, `web/dist/`, `web/e2e/__screens__/`, `web/test-results/`, `web/playwright-report/`.

`compose.example.yaml` (A-16: one service, port 8080, volume `./data:/data`, env vars, commented `user:`):

- `services.microjira`: `build: .`, `image: microjira:local`, `container_name: microjira`, `restart: unless-stopped`, `ports: ["8080:8080"]`, `volumes: ["./data:/data"]`.
- `environment`: `MICROJIRA_PASSWORD: "change-me"` active; commented lines for `MICROJIRA_PASSWORD_FILE`, `MICROJIRA_TELEGRAM_TOKEN`, `MICROJIRA_TELEGRAM_TOKEN_FILE`, `MICROJIRA_TELEGRAM_API_URL`, `MICROJIRA_TRUSTED_PROXIES`, `MICROJIRA_LOG_LEVEL`, `MICROJIRA_LOG_FORMAT`, `HTTPS_PROXY`, `NO_PROXY` (A-5 names, empty or default values).
- A comment `# NAS: run as the owner of ./data (UID:GID from "id" on the NAS)` followed by `# user: "1026:100"`.

Taskfile (`Taskfile.yml`):

| Task | desc | cmds |
|---|---|---|
| `docker` | `Build the image for linux/amd64 and linux/arm64 (build cache only)` | `docker buildx build --platform linux/amd64,linux/arm64 --build-arg VERSION={{.VERSION}} -t microjira:dev .` |
| `docker:smoke` | `Build the linux/amd64 image, run it and wait for a healthy container` | `go test -tags dockersmoke -run TestDockerSmoke -count=1 -timeout 20m ./cmd/microjira` |

`docker` is the A-4 command plus the version build argument. Neither task is part of `verify`.

### Smoke test

`cmd/microjira/docker_smoke_test.go`, first line `//go:build dockersmoke`, package `main`. Helper `func runDocker(t *testing.T, args ...string) string` runs `exec.Command("docker", args...)`, returns the combined output, and calls `t.Fatalf` with the output on a non-zero exit. `TestDockerSmoke` runs these subtests in order (a failing subtest stops the rest with `t.FailNow` from the parent):

1. `build`: repo root = `filepath.Abs("../..")`; `docker buildx build --platform linux/amd64 --load --build-arg VERSION=smoke -t microjira:smoke <root>`.
2. `image_config`: `docker image inspect --format "{{json .Config}}" microjira:smoke`, unmarshal into a struct with `User string`, `Env []string`, `Entrypoint []string`, `ExposedPorts map[string]struct{}`, `Volumes map[string]struct{}`, `Healthcheck *struct{ Test []string }`. Expect: `User` not empty, not `0`, not `root`; `Env` contains `MICROJIRA_DATA_DIR=/data`; `Entrypoint` = `["/microjira"]`; `ExposedPorts` has `8080/tcp`; `Volumes` has `/data`; `Healthcheck.Test` = `["CMD","/microjira","healthcheck"]`.
3. `healthy`: name = `microjira-smoke-<os.Getpid()>`; `docker run -d --name <name> -e MICROJIRA_PASSWORD=smoke-password microjira:smoke`; `t.Cleanup` runs `docker rm -f -v <name>` (ignore its error). Poll `docker inspect --format "{{.State.Health.Status}}" <name>` up to 60 times, 2 s apart (`time.Sleep`): `healthy` → pass; `unhealthy` or 60 polls → fail with `docker logs <name>` in the message. Docker's default health interval is 30 s, so expect about 30 s.
4. `cli_in_container`: `docker exec <name> /microjira version` output contains `smoke`; `docker exec <name> /microjira backup --out /data/smoke.tar` exits 0 while `serve` runs (027).
5. `multi_platform`: read `<root>/Dockerfile` and require the lines `FROM --platform=$BUILDPLATFORM node:24.21.0-bookworm-slim AS web` and `FROM --platform=$BUILDPLATFORM golang:1.27.2-trixie AS build` (Docker Desktop ships QEMU, so a successful build alone does not prove native builder stages); then `docker buildx build --platform linux/amd64,linux/arm64 --build-arg VERSION=smoke <root>` (no tag, no `--load`) exits 0. It needs a builder that supports several platforms (Step 7).

## Steps

1. Create `.dockerignore` with the patterns of Contracts.
2. Create `Dockerfile` exactly as in Contracts (LF line endings; `.gitattributes` enforces them).
3. Create `compose.example.yaml` as in Contracts.
4. In `Taskfile.yml`, add the tasks `docker` and `docker:smoke`; `docker` uses the top-level `VERSION` variable (001).
5. Create `cmd/microjira/docker_smoke_test.go` as in Contracts.
6. Run `go tool task docker:smoke` until the subtests `build` to `cli_in_container` pass.
7. Run `go tool task docker`, then `go tool task docker:smoke` again until `multi_platform` passes too. If Buildx answers that the `docker` driver cannot build several platforms, enable the containerd image store in Docker Desktop (Settings → General) or run `docker buildx create --name microjira --driver docker-container --use` once, then rerun; record which one you used.
8. Add the README section "Deploy with Docker" after the dev section and before "Backup and restore", with these sub-sections:
   - Requirements: Docker with Compose v2 on a linux/amd64 or linux/arm64 host.
   - First start: clone the repo; `cp compose.example.yaml compose.yaml`; set `MICROJIRA_PASSWORD` (or `MICROJIRA_PASSWORD_FILE` with a mounted secret file); `mkdir data`; on a Linux host or NAS `sudo chown 65532:65532 data` (or uncomment `user:` and set it to the output of `id -u`:`id -g`), because the container runs as UID 65532 and a bind mount keeps the host owner, so the writable check stops the start and the container never becomes healthy; Docker Desktop on Windows and macOS needs neither; `docker compose up -d --build`; `docker compose ps` shows `healthy`; open `http://<host>:8080`.
   - Data directory: keep `./data` on a local disk of the host, not on NFS or SMB (SQLite locking; the server warns at start). The container runs as UID 65532: either `sudo chown -R 65532:65532 data`, or set `user: "<uid>:<gid>"` to the owner of `data` (a Synology NAS user is often `1026:100`; `id` shows it). A wrong owner stops the start with a message that names the UID.
   - Environment variables: the A-5 table (name, default, meaning) with `/data` as the Docker default of `MICROJIRA_DATA_DIR`; the password and the token never appear in the UI (P-18).
   - Public URL: the first login stores the browser address as «Адрес приложения»; change it in «Настройки» to an address the phone can open over the LAN or a VPN, because the Bot's «Открыть» buttons use it; plain HTTP works (ADR 0005); behind an HTTPS reverse proxy set `MICROJIRA_TRUSTED_PROXIES` to the proxy's CIDR.
   - Telegram: in BotFather send `/newbot`, choose a name and a username, copy the token; send `/setjoingroups`, choose the bot, choose `Disable`; put the token into `MICROJIRA_TELEGRAM_TOKEN` (or `_FILE`) and run `docker compose up -d`; in «Настройки» press «Подключить Telegram», open the link or scan the QR code, press Start; check with «Отправить тест». The container needs outgoing HTTPS to `api.telegram.org` (`HTTPS_PROXY`, `NO_PROXY`); `MICROJIRA_TELEGRAM_API_URL` points to a self-hosted Bot API server.
   - CLI in the container: distroless has no shell; run subcommands as `docker exec microjira /microjira <command>` (for example `backup --out /data/backup.tar`, see "Backup and restore"). `seed` (P-22, only on an empty database) needs the server stopped, because `serve` holds the `.lock`: `docker compose stop`, `docker compose run --rm microjira seed`, `docker compose up -d`.
   - Update: `git pull`, then `docker compose up -d --build`; pending migrations run at start after a `pre-migrate-*.db` copy in `data/backups/`; an older binary refuses a newer database.
   - Multi-arch build: `go tool task docker` builds linux/amd64 and linux/arm64.
9. Run `go tool task verify`; write the Report with the outputs of Steps 6 and 7.

## Acceptance criteria

- AC-1: the linux/amd64 image builds with `--load` and its config has a non-root `User`, `MICROJIRA_DATA_DIR=/data`, entrypoint `/microjira`, exposed `8080/tcp`, volume `/data` and the health check `["CMD","/microjira","healthcheck"]`. Proof: `cmd/microjira/docker_smoke_test.go` `TestDockerSmoke/build`, `TestDockerSmoke/image_config`.
- AC-2: a container started with only `MICROJIRA_PASSWORD` (anonymous `/data` volume) reaches health status `healthy` within 120 s. Proof: `TestDockerSmoke/healthy`.
- AC-3: inside the running container `version` prints the build-arg version and `backup --out /data/smoke.tar` exits 0. Proof: `TestDockerSmoke/cli_in_container`.
- AC-4: the `web` and `build` stages of `Dockerfile` both start with `FROM --platform=$BUILDPLATFORM` (so they run natively, without QEMU), and the image builds for `linux/amd64,linux/arm64` with exit 0. Proof: `TestDockerSmoke/multi_platform` (reads the Dockerfile and checks both lines, then builds); `go tool task docker` (A-4) also exits 0.

## Verify

```
go tool task docker:smoke
go tool task docker
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `Dockerfile` uses exactly the A-2 images `node:24.21.0-bookworm-slim`, `golang:1.27.2-trixie` and `gcr.io/distroless/static-debian13:nonroot`.
- `.dockerignore` keeps `.git`, `data/`, `web/node_modules/` and `web/dist/` out of the build context.
- `compose.example.yaml` has one service, port 8080, `./data:/data`, the A-5 variables except `MICROJIRA_DATA_DIR` (set by the image) and `MICROJIRA_LISTEN_ADDR` (fixed `:8080`, see `ports`), and the commented `user: "1026:100"`.
- The image passes one `VERSION` to `-X main.version` and to `VITE_APP_VERSION`.
- README "Deploy with Docker" covers requirements, first start (with the `chown` step), data directory and UID, environment variables, public URL, Telegram with `/setjoingroups` → Disable, CLI in the container (with the stopped-server `seed` form), update, multi-arch build.
- `go tool task verify` does not run the Docker tasks and still passes without Docker.

## Notes for the worker

- Docker evaluates `{{.State.Health.Status}}` itself; the smoke test passes the format string as one `exec.Command` argument, so no shell or Task templating touches it. Do not put that `docker inspect` line into `Taskfile.yml`: Task would expand the braces as its own template.
- A multi-platform build without `--load`/`--push` stays in the Buildx cache; that is what `docker` (A-4) does. Only the single-platform build in the smoke test is loaded into the local image store.
- `HEALTHCHECK` keeps Docker's defaults (interval 30 s, timeout 30 s, 3 retries) as A-16 writes it; do not add `--start-interval` (needs Docker Engine 25+).
- The `healthcheck` subcommand reads the same configuration as `serve`; the container env (`MICROJIRA_PASSWORD`) is visible to it.
- Official `golang` images set `GOTOOLCHAIN=local`; `go.mod` asks for `toolchain go1.27.2`, which the image has, so no download happens.
- `npm ci` honours `web/.npmrc` (`engine-strict=true`); Node 24.21.0 satisfies `engines.node`. The build needs no Playwright browsers.
- Windows: the build context is sent from the repo root; `.gitattributes` keeps `Dockerfile` in LF. Docker Desktop must run Linux containers.
- `go test -race` stays out of this task even though Docker could run it (A-4: not used locally).
- Do not add a registry push, a CI workflow, a reverse proxy or a second compose file.

## Report

### What changed

- `Dockerfile` (new): the three A-16 stages, instruction for instruction as the contract writes them.
  `web` (`node:24.21.0-bookworm-slim`) runs `npm ci` and `npm run build` with
  `VITE_APP_VERSION=$VERSION`; `build` (`golang:1.27.2-trixie`) cross-compiles with
  `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH`, `-tags embedspa,timetzdata` and
  `-ldflags "-X main.version=${VERSION}"`, and takes the SPA from the `web` stage; the runtime stage
  is `gcr.io/distroless/static-debian13:nonroot` with `/data` owned by `65532:65532`,
  `MICROJIRA_DATA_DIR=/data`, `EXPOSE 8080`, `VOLUME /data`, the `healthcheck` health check and the
  binary as the entrypoint.
- `.dockerignore` (new): the contract's 14 patterns, so `.git`, `bin/`, `data/`, `docs/`, `tools/`,
  `tmp/`, database files, `web/node_modules/`, `web/dist/` and the Playwright output never enter the
  build context.
- `compose.example.yaml` (new): one `microjira` service with `build: .`, `image: microjira:local`,
  `container_name: microjira`, `restart: unless-stopped`, `ports: ["8080:8080"]`,
  `volumes: ["./data:/data"]`, the A-5 variables (with `MICROJIRA_DATA_DIR` left to the image and
  `MICROJIRA_LISTEN_ADDR` to the port mapping) and the commented NAS `# user: "1026:100"`.
- `Taskfile.yml`: `docker` (A-4's command plus `--build-arg VERSION={{.VERSION}}`) and `docker:smoke`
  (`go test -tags dockersmoke -run TestDockerSmoke -count=1 -timeout 20m ./cmd/microjira`); neither is
  referenced by `verify`.
- `cmd/microjira/docker_smoke_test.go` (new, first line `//go:build dockersmoke`, package `main`):
  the `runDocker` helper and `TestDockerSmoke` with the five contract subtests `build`,
  `image_config`, `healthy`, `cli_in_container`, `multi_platform`.
- `README.md`: the "Deploy with Docker" section between the dev section and "Backup and restore":
  Requirements, First start, Data directory, Environment variables, Public URL, Telegram, CLI in the
  container, Update, Multi-arch build.

### Decisions

- `--platform=$BUILDPLATFORM` on both builder stages, as the contract asks to record: A-16 states it
  for `build`; `web` has it too because the SPA is platform-independent. npm and Go run natively and
  Go cross-compiles, so the arm64 image needs no QEMU. The build log confirms it: the arm64 binary is
  built by the amd64 builder stage (`[linux/amd64->arm64 build 5/5]`), and the `web` stage runs once.
- `/data` is created in the `build` stage and copied with `--chown=65532:65532` before
  `VOLUME /data`: distroless has no shell, so the runtime stage cannot `mkdir`, and a new anonymous or
  named volume copies the directory with this owner, which lets the default `nonroot` user write. The
  `healthy` subtest proves the write check passes with the anonymous volume and no `user:` override.
- `ARG VERSION=dev` sits in both builder stages, so `main.version` and `VITE_APP_VERSION` carry the
  same Taskfile string (A-4 `build`) and a plain `docker build` without the argument reports `dev`.
- In `TestDockerSmoke/healthy` the container removal is registered with the parent test's `t.Cleanup`,
  not the subtest's: the contract puts the cleanup in the `healthy` subtest, but `cli_in_container`
  needs the container after that subtest returns, and a subtest cleanup would run too early. The
  command and its ignored error are the contract's.
- A failing subtest stops the rest through the parent's `t.FailNow` (`runStep`), as the contract
  says; the parent cleanup still removes the container when a later subtest fails.
- The smoke test fails instead of skipping when `docker` is not on `PATH`: the task's Verify list
  runs it, and a skip would hide a missing dependency.
- `docker` and `docker:smoke` are appended after `verify`, in the A-4 table order; `verify` does not
  reference either.
- Design spec: `.dsh/.state/design/029-docker.md` does not exist and the task cites no design frame
  (it is an operations task, not a UI task). The README copy therefore follows the task file, A-5,
  P-18, P-21 and P-22 wording. No design gap affects the result.

### Deviations from the task file

- None. The `Dockerfile` was compared line by line with the contract block (identical), and
  `compose.example.yaml` parses with `docker compose -f compose.example.yaml config`.
- Step 7 needed no fallback: Docker Desktop 29.7.2 already uses the containerd image store
  (`docker info` driver `overlayfs`, status `io.containerd.snapshotter.v1`), so the default
  `desktop-linux` builder built both platforms and `go tool task docker` exited 0 without
  `docker buildx create` or a Settings change.
- The fresh worktree needed `go tool task setup` once (`npm ci`) before `verify`, as the worker rules
  allow; no project file changed for it.

### Acceptance criteria and their oracle

| AC | Proving test | Oracle |
|---|---|---|
| AC-1 | `TestDockerSmoke/build`, `TestDockerSmoke/image_config` | A-16 fixes the stage sequence, `EXPOSE 8080`, `VOLUME /data`, `ENV MICROJIRA_DATA_DIR=/data`, the health check and the entrypoint; A-2 fixes the three image tags. The assertion reads `.Config` of the image Docker built, not the Dockerfile text. |
| AC-2 | `TestDockerSmoke/healthy` | A-16 makes the `healthcheck` subcommand the Docker health check; A-4/A-5 define it as `GET http://127.0.0.1:<port>/healthz`, port from `MICROJIRA_LISTEN_ADDR`. The container gets only `MICROJIRA_PASSWORD`, so the anonymous `/data` volume must be writable by UID 65532. |
| AC-3 | `TestDockerSmoke/cli_in_container` | A-4 defines `version` (prints `main.version`) and `backup --out <file.tar>` (works while `serve` runs, P-21). The expected `smoke` comes from the test's own `--build-arg VERSION=smoke`, so the literal default `dev` cannot satisfy it. |
| AC-4 | `TestDockerSmoke/multi_platform` (reads both `FROM --platform=$BUILDPLATFORM` lines, then builds `linux/amd64,linux/arm64`), and `go tool task docker` exit 0 | A-16 lists the two platforms and the `$BUILDPLATFORM` builder stage; A-2 pins the image tags. The build log shows the arm64 binary compiled by the amd64 stage, so a successful build cannot be explained by QEMU alone. |

The README section has no acceptance criterion of its own: the Definition of Done list is checked by
the reviewer on a different model against Steps 8 and the DoD bullets. There is no visual criterion
in this task, so the Report names no screenshot.

### Verification

Step 6, `go tool task docker:smoke` — cold build (first run), exit code 0:

```
ok  	microjira/cmd/microjira	145.642s
```

Rerun of the same command after the tree settled, exit code 0:

```
ok  	microjira/cmd/microjira	38.051s
```

A verbose run of the same test shows every subtest separately (`go test -tags dockersmoke -run
TestDockerSmoke -count=1 -v ./cmd/microjira`, exit code 0):

```
--- PASS: TestDockerSmoke (39.69s)
    --- PASS: TestDockerSmoke/build (2.99s)
    --- PASS: TestDockerSmoke/image_config (0.09s)
    --- PASS: TestDockerSmoke/healthy (33.39s)
    --- PASS: TestDockerSmoke/cli_in_container (0.22s)
    --- PASS: TestDockerSmoke/multi_platform (2.71s)
```

`healthy` takes about 33 s because Docker's default health interval is 30 s. The loaded image's
config, read back from Docker (`docker image inspect --format '{{json .Config}}' microjira:smoke`):

```json
{"User":"65532","ExposedPorts":{"8080/tcp":{}},"Env":["PATH=…","SSL_CERT_FILE=…","MICROJIRA_DATA_DIR=/data"],"Entrypoint":["/microjira"],"Volumes":{"/data":{}},"WorkingDir":"/home/nonroot","Healthcheck":{"Test":["CMD","/microjira","healthcheck"]}}
```

Step 7, `go tool task docker` (`VERSION=7aee6e0-dirty` at the time), exit code 0:

```
#20 [linux/amd64 build 5/5] RUN … GOOS=linux GOARCH=amd64 … go build …        DONE 0.8s
#21 [linux/amd64->arm64 build 5/5] RUN … GOOS=linux GOARCH=arm64 … go build … DONE 0.8s
#26 exporting manifest list sha256:436a43de…  DONE 0.0s
#26 naming to docker.io/library/microjira:dev done
```

No fallback builder was created (see Deviations). Step 9, `go tool task verify`, exit code 0:

```
task: [gen:check] … git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen   (clean)
task: [gen:check] … test -z "$(… git ls-files --others --exclude-standard -- …)"                      (clean)
task: [lint] golangci-lint run                 → 0 issues
task: [lint:web] biome ci .                    → Checked 168 files in 71ms. No fixes applied.
task: [lint:web] tsc -b                        (clean)
task: [lint:web] node scripts/check-cyrillic.mjs  (clean)
task: [test] go test ./...                     → cmd/microjira, app, attachments, auth, backup, clock,
                                                 config, db, httpapi, markdown, reminders, security,
                                                 seed, spa, telegram, tz: ok
task: [test:web] vitest run                    → Test Files 53 passed (53), Tests 310 passed (310)
task: [build:web] vite build                   → built in 689ms
task: [build] go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version=7aee6e0-dirty" \
              -o bin/microjira.exe ./cmd/microjira
```

`verify` ran no Docker command, so it still passes without Docker (DoD).

### Follow-ups

- `README.md` "Dev mode" and "Production build" use `MICJIRA_PASSWORD` and `MICJIRA_DATA_DIR`; the
  real variables are `MICROJIRA_PASSWORD` and `MICROJIRA_DATA_DIR` (A-5). Those lines are outside this
  task's "Deploy with Docker" section, so they are left for a docs follow-up. Resolved later: `README.md`
  now uses the `MICROJIRA_*` names.
- The smoke test leaves the loaded `microjira:smoke` image and the Buildkit cache behind on purpose:
  they are the cache of the next run. The `microjira-smoke-<pid>` container is removed by the parent
  cleanup, and a killed run leaves a name that the pid suffix keeps out of the next run's way.
- 031 reads `VITE_APP_VERSION` for the new-version banner; the `web` stage already passes the
  Taskfile `VERSION` to it, so 031 needs no Dockerfile change.
