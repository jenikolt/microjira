# 001 — Repo bootstrap and Go server shell

## Context

Planning is complete and the Owner has run `git init -b main` and committed the planning docs; no code exists yet. Every later task needs the repo skeleton (A-3), the pinned Go toolchain and tools (A-2), the `go tool task` commands (A-4), configuration from environment variables (A-5), the time source `clock.Clock` (A-9) and an HTTP server that later tasks extend (A-6, A-7, A-17). This task creates exactly that: a binary `microjira` with the subcommands `serve`, `healthcheck` and `version`, a server with `GET /healthz`, a JSON 404 Problem for every `/api/` path, an access log with `X-Request-Id`, and graceful shutdown. Later tasks add the database, the `SELECT 1` health check and `gen` with sqlc (002), the `web/` workspace and the web parts of the Taskfile (003), the embedded SPA and `dev` (005), oapi-codegen and orval in `gen`, `gen:check` and `/api/v1` (006), and security middleware (007).

## Goal

A fresh clone runs `go tool task verify` green, and `bin/microjira` serves `GET /healthz` and JSON 404 Problems for `/api/` with an access log, request ids and graceful shutdown.

## Dependencies

None. Assumed facts:

- The repo has a `main` branch with at least one commit (the planning docs). `git describe --tags --always --dirty` needs a commit.
- Local Go is 1.24 with `GOTOOLCHAIN=auto` (the default) and network access: the first `go` command in the repo downloads go1.27.2 (AGENTS.md, Environment notes).
- No C compiler: `CGO_ENABLED` stays unset or `0`.

## In scope

- Repo files: `.gitattributes`, `.gitignore`, `.editorconfig`, `README.md`.
- `go.mod` (module `microjira`, `go 1.27.0`, `toolchain go1.27.2`, `ignore ./web/node_modules`) with the tools task, air, sqlc and oapi-codegen; `tools/golangci-lint.mod` with golangci-lint (A-2).
- `Taskfile.yml` with `setup`, `lint`, `test`, `test:go:one`, `build`, `verify` (Go parts only) and the top-level variable `VERSION` (D11).
- `.golangci.yml` (golangci-lint v2 config).
- `internal/clock`: `Clock`, `Real`, `Fake` (A-9).
- `internal/config`: every A-5 variable, defaults, validation, `_FILE` variants (A-5).
- `internal/app`: logger, root handler `NewHandler`, middleware (request id + access log), `GET /healthz`, `/api/` JSON 404 Problem, `http.Server` with timeouts, `Serve` with graceful shutdown ≤ 8 s.
- `cmd/microjira`: `serve` (default), `healthcheck`, `version`; any other subcommand → usage + exit 2.
- Tests for all of the above.

## Out of scope

- Database: open, pragmas, `.lock`, writable check, migrations, settings row, `/healthz` `SELECT 1` and 503 — 002.
- `web/`, Node, npm, and the Taskfile tasks `setup:web`, `lint:web`, `test:web`, `test:web:one`, `build:web`, the Cyrillic check — 003.
- Embedded SPA, `web/embed.go`, the `/` route, `-tags embedspa,timetzdata` in `build`, `.air.toml`, the `dev` task, README "Development" section — 005.
- `api/oapi-codegen.yaml`, `internal/apigen`, `internal/httpapi`, `httpapi.WriteProblem`, the `/api/v1/` mount — 006; `gen` (sqlc only) — 002; oapi-codegen and orval in `gen`, `gen:check`, and `gen:check` inside `verify` — 006.
- Security headers, CSP, CSRF, client info, trusted-proxy use, sessions, auth — 007 (001 only parses `MICROJIRA_TRUSTED_PROXIES`).
- Telegram client and use of the token and API URL — 024 (001 only parses them).
- `backup` subcommand — 027; `seed` subcommand — 028. Until then both are unknown commands (exit 2).
- `Dockerfile`, `compose.example.yaml`, `.dockerignore`, the `docker` task — 029; `e2e` and `screenshots` tasks — 032.
- CI configuration, `go test -race`, a `forbidigo` rule for `time.Now` (not in the plan's linter list).

## Files

| Path | Action | Purpose |
|---|---|---|
| `.gitattributes` | create | LF line endings, binary rules (A-3) |
| `.gitignore` | create | build output, data, web artifacts |
| `.editorconfig` | create | editor defaults |
| `README.md` | create | what microjira is, links, quick start placeholder |
| `go.mod` | create | module, toolchain, `ignore`, tool directives (A-2) |
| `tools/golangci-lint.mod` | create | separate modfile for golangci-lint (A-2) |
| `Taskfile.yml` | create | `setup`, `lint`, `test`, `test:go:one`, `build`, `verify`, var `VERSION` (A-4, D11) |
| `.golangci.yml` | create | linters and formatters |
| `internal/clock/clock.go` | create | `Clock`, `Real`, `Fake`, `NewFake` |
| `internal/clock/clock_test.go` | create | `TestReal`, `TestFake` |
| `internal/config/config.go` | create | `Config`, `Load` |
| `internal/config/config_test.go` | create | `TestLoad`, `TestLoadFileVariants`, `TestLoadSecretsNotInErrors` |
| `cmd/microjira/main.go` | create | `main`, `run`, `usage`, `runVersion`, `runServe` |
| `cmd/microjira/healthcheck.go` | create | `runHealthcheck`, `healthcheckURL` |
| `cmd/microjira/main_test.go` | create | CLI tests |
| `internal/app/app.go` | create | `NewLogger`, `NewServer`, `Serve`, `serveOn` |
| `internal/app/handler.go` | create | `HandlerDeps`, `NewHandler`, `healthz`, `apiNotFound`, `writeProblem` |
| `internal/app/middleware.go` | create | `withRequestLog`, request id, `statusRecorder` |
| `internal/app/app_test.go` | create | `TestNewServer`, `TestServeOnShutdown` |
| `internal/app/handler_test.go` | create | `TestHealthz`, `TestAPINotFound` |
| `internal/app/middleware_test.go` | create | `TestRequestID`, `TestAccessLog` |

Generated (do not edit): `go.sum`, `tools/golangci-lint.sum` (written by `go get`; lockfiles, outside the budget).

21 hand-written files, about 1 000 lines: above one commit budget, so the work is split into two Parts (below).

## Contracts

### API

Not in `api/openapi.yaml` (its header says `GET /healthz` is outside the contract). No `operationId` exists yet.

- `GET /healthz` (also `HEAD`, which `ServeMux` gives with `GET`): 200, `Content-Type: application/json`, body `{"status":"ok","version":"<HandlerDeps.Version>"}` (A-17). No DB check yet (002 adds `SELECT 1` and 503). Other methods → 405 from `ServeMux`.
- `/api/` and everything below it, any method: 404, `Content-Type: application/problem+json`, `Cache-Control: no-store` (A-7), body with the fields of `api/openapi.yaml#/components/schemas/Problem`: `{"type":"about:blank","title":"Not Found","status":404,"code":"not_found"}` (A-7). No `errors`, `currentVersion`, `retryAfterSeconds`. 006 replaces the writer with `httpapi.WriteProblem`.
- Any other path: `ServeMux` default 404 (plain text). 005 adds the SPA at `/`.
- Every response carries `X-Request-Id` (A-17). Incoming `X-Request-Id` is kept when it has 1–128 bytes, each in `0x21`–`0x7E`; otherwise (absent or invalid) the server generates 16 bytes from `crypto/rand`, hex-encoded (32 lower-case characters).
- Access log (A-17): one `slog` record per request, written after the inner handler returns: level Info, message `http request`, attributes in this order: `method`, `path` (`r.URL.Path`, never the query string), `status` (200 when the handler never called `WriteHeader`), `duration_ms` (int64, `clock.Now()` after minus before, in milliseconds), `request_id`.

### CLI (`cmd/microjira`, A-5)

- `microjira` with no argument = `microjira serve`.
- `serve`: `config.Load(os.Getenv)`; on error print one log line `level=ERROR msg="invalid configuration" error="<err>"` with a text `slog` logger on stdout and exit 1 (the error text names the variable). Otherwise `app.NewLogger(stdout, cfg)`, `app.Serve(ctx, cfg, logger, version)`; `Serve` error → log `server failed` and exit 1; clean shutdown → exit 0.
- `healthcheck`: `config.Load(os.Getenv)` (same configuration as `serve`; error → `healthcheck: <err>` on stderr, exit 1); GET `http://127.0.0.1:<port>/healthz`, `<port>` from `cfg.ListenAddr` (`net.SplitHostPort`); client timeout 5 s; status 200 → exit 0 with no output; other status → stderr `healthcheck: status <n>`, exit 1; request error → stderr `healthcheck: <err>`, exit 1. Close the response body.
- `version`: prints `version` + `\n` to stdout, exit 0. `var version = "dev"` in `main.go`, set by `-ldflags "-X main.version=..."`.
- Any of the three with extra arguments → stderr `microjira: <cmd> takes no arguments` + usage, exit 2.
- Any other first argument (including `help`, `-h`, `seed`, `backup`) → stderr `microjira: unknown command "<arg>"` + usage, exit 2.
- Usage text (stderr, exact):

```
usage: microjira [command]

commands:
  serve        run the server (default)
  healthcheck  GET /healthz on the local server; exit 0 when it answers 200
  version      print the version
```

### Configuration (`internal/config`, A-5)

`func Load(getenv func(string) string) (Config, error)`. An empty string counts as unset. Every error message starts with the variable name, then `: `. Errors never contain a password or token value.

| Field | Variable(s) | Default | Rule |
|---|---|---|---|
| `DataDir string` | `MICROJIRA_DATA_DIR` | `./data` | any non-empty string (002 checks it) |
| `ListenAddr string` | `MICROJIRA_LISTEN_ADDR` | `:8080` | `net.SplitHostPort` succeeds and the port is a decimal number 0–65535 |
| `Password string` | `MICROJIRA_PASSWORD`, `MICROJIRA_PASSWORD_FILE` | — | exactly one is set; both → error `MICROJIRA_PASSWORD: set only one of MICROJIRA_PASSWORD and MICROJIRA_PASSWORD_FILE`; neither → `MICROJIRA_PASSWORD: required (or MICROJIRA_PASSWORD_FILE)`; `_FILE` read error → `MICROJIRA_PASSWORD_FILE: <os error>`; value empty after the file trim → `MICROJIRA_PASSWORD_FILE: file is empty` |
| `TelegramToken string` | `MICROJIRA_TELEGRAM_TOKEN`, `MICROJIRA_TELEGRAM_TOKEN_FILE` | `""` (Bot disabled) | optional; both set → error `MICROJIRA_TELEGRAM_TOKEN: set only one of MICROJIRA_TELEGRAM_TOKEN and MICROJIRA_TELEGRAM_TOKEN_FILE`; `_FILE` read error → `MICROJIRA_TELEGRAM_TOKEN_FILE: <os error>`; `_FILE` value empty after the trim → `MICROJIRA_TELEGRAM_TOKEN_FILE: file is empty` (same rule as the password) |
| `TelegramAPIURL string` | `MICROJIRA_TELEGRAM_API_URL` | `""` (official) | `url.Parse` succeeds, scheme `http` or `https`, host not empty |
| `TrustedProxies []netip.Prefix` | `MICROJIRA_TRUSTED_PROXIES` | `nil` | split on `,`, trim spaces, skip empty items, `netip.ParsePrefix` each, store `.Masked()`; bad item → `MICROJIRA_TRUSTED_PROXIES: invalid CIDR "<item>"` |
| `LogLevel slog.Level` | `MICROJIRA_LOG_LEVEL` | `slog.LevelInfo` | exactly `debug`, `info`, `warn` or `error` (lower case) |
| `LogFormat string` | `MICROJIRA_LOG_FORMAT` | `text` | exactly `text` or `json` |

`Load` checks the variables in table order and returns the first error.

`_FILE` trim rule (A-5): remove one trailing `"\r\n"`, or else one trailing `"\n"`; nothing else. `HTTPS_PROXY`/`NO_PROXY` are not read here (`http.ProxyFromEnvironment` reads them in 024).

### Go names later tasks use

- `internal/clock`: `type Clock interface { Now() time.Time }`; `type Real struct{}` with `func (Real) Now() time.Time` (the only `time.Now()` call in the repo, A-9); `type Fake struct` (mutex-guarded); `func NewFake(t time.Time) *Fake`; methods `Now()`, `Set(t time.Time)`, `Advance(d time.Duration)`. Callers pass `clock.Real{}` or a `*clock.Fake`.
- `internal/config`: `Config` (fields above), `Load`.
- `internal/app/handler.go`: `type HandlerDeps struct { Config config.Config; Clock clock.Clock; Logger *slog.Logger; Version string }` and `func NewHandler(d HandlerDeps) http.Handler`: builds one `*http.ServeMux`, registers `GET /healthz` and `/api/`, and returns `withRequestLog(mux, d.Clock, d.Logger)` (outermost layer; 007 inserts its middleware between it and the mux). 002 adds `DB *sql.DB` to `HandlerDeps`; 005, 006, 007 add routes and layers inside `NewHandler`; `Serve` and every test build the handler only through `NewHandler`.
- `internal/app/app.go`: `func NewLogger(w io.Writer, cfg config.Config) *slog.Logger` (`slog.NewTextHandler` or `slog.NewJSONHandler` per `LogFormat`, `HandlerOptions{Level: cfg.LogLevel}`); `func NewServer(h http.Handler, logger *slog.Logger) *http.Server` with `ReadHeaderTimeout` 10 s, `ReadTimeout` 120 s, `WriteTimeout` 120 s, `IdleTimeout` 120 s and `ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn)`; `func Serve(ctx context.Context, cfg config.Config, logger *slog.Logger, version string) error`; `const shutdownTimeout = 8 * time.Second`.
- `Serve`: `net.Listen("tcp", cfg.ListenAddr)` (error → return it wrapped `listen: %w`), log Info `listening` with `addr` and `version`, `NewServer(NewHandler(HandlerDeps{Config: cfg, Clock: clock.Real{}, Logger: logger, Version: version}), logger)`, then `serveOn(ctx, srv, ln, logger)`.
- `serveOn(ctx, srv *http.Server, ln net.Listener, logger *slog.Logger) error`: runs `srv.Serve(ln)` in a goroutine; when `ctx` is done, log Info `shutting down`, call `srv.Shutdown` with a fresh `context.WithTimeout(context.Background(), shutdownTimeout)`; on timeout log Warn `shutdown timed out` and call `srv.Close()`; return nil. If `srv.Serve` returns an error other than `http.ErrServerClosed` first, return it.
- `internal/app/middleware.go`: `withRequestLog(next http.Handler, clk clock.Clock, logger *slog.Logger) http.Handler`; `statusRecorder` wraps `http.ResponseWriter`, records the status, and has `Unwrap() http.ResponseWriter` (027 needs `http.NewResponseController` through it); request id stored in the context under an unexported key.
- `internal/app/handler.go`: `writeProblem(w http.ResponseWriter, status int, code string)` writes the Problem above with `title` = `http.StatusText(status)`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — repo, tooling, config, clock | 0–17 | AC-1–AC-7 | 14 |
| B — HTTP server shell | 18–29 | AC-8–AC-15 | 9 (7 new, 2 modified) |

- After A: the tools build, `go tool task verify` is green, `bin/microjira version` prints the git-describe version; `microjira` with no argument prints usage and exits 2 until Part B adds `serve`. Commit: `chore(repo): bootstrap repo, tooling, config and clock [task-001]`.
- After B: `serve` and `healthcheck` work; `go tool task verify` is green. Commit: `feat(server): http server shell with healthz and access log [task-001]`, together with the Report and the status `review`.

## Steps

Part A

0. Run `git rev-parse --abbrev-ref HEAD` and `git log -1 --oneline`. If either fails, or the branch is not `main`, stop and ask (AGENTS.md Ambiguity): write `docs/tasks/001-repo-bootstrap.questions.md`. Do not run `git init` yourself. Otherwise create the branch `task/001-repo-bootstrap`.
1. Create `.gitattributes`: `* text=auto eol=lf`, then one `binary` line each for `*.png`, `*.jpg`, `*.jpeg`, `*.gif`, `*.webp`, `*.ico`, `*.pen`. Run `git add --renormalize .` so already committed files follow it.
2. Create `.gitignore` with these lines: `bin/`, `data/`, `web/node_modules/`, `web/dist/`, `web/e2e/__screens__/`, `web/test-results/`, `*.db*`.
3. Create `.editorconfig`: `root = true`; `[*]` `charset = utf-8`, `end_of_line = lf`, `insert_final_newline = true`, `trim_trailing_whitespace = true`, `indent_style = space`, `indent_size = 2`; `[*.go]` `indent_style = tab`; `[*.md]` `trim_trailing_whitespace = false`.
4. Create `README.md` (English): `# microjira`, the "What microjira is" paragraph of `AGENTS.md`, links to `AGENTS.md`, `DESCRIPTION.md`, `CONTEXT.md`, `docs/spec/`, and a section `## Quick start` with exactly: "Go 1.24+ with network once (`GOTOOLCHAIN=auto` fetches go1.27.2). Run `go tool task setup`, then `go tool task verify`. Full development guide: task 005." (005 replaces this section.)
5. Create `go.mod` by hand with exactly: `module microjira`, blank line, `go 1.27.0`, blank line, `toolchain go1.27.2`, blank line, `ignore ./web/node_modules`. Run `go version` from the repo root: it must print `go1.27.2` (the first run downloads it).
6. Add the tools, one command each: `go get -tool github.com/go-task/task/v3/cmd/task@v3.54.0`; `go get -tool github.com/air-verse/air@v1.67.4`; `go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1`; `go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0`.
7. Create `tools/golangci-lint.mod` by hand with exactly: `module microjira/tools/golangci-lint`, blank line, `go 1.27.0`, blank line, `toolchain go1.27.2`. Then run `go get -tool -modfile=tools/golangci-lint.mod github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0` (writes `tools/golangci-lint.sum`).
8. Check that every tool builds: `go tool task --version`, `go tool air -v`, `go tool sqlc version`, `go tool oapi-codegen -version`, `go tool -modfile=tools/golangci-lint.mod golangci-lint version`. If one fails to build (for example a cgo requirement), stop and ask (AGENTS.md Ambiguity: dependency; A-2).
9. Create `.golangci.yml` as in Notes → "Exact config files".
10. Create `Taskfile.yml` as in Notes → "Exact config files".
11. Create `internal/clock/clock.go` per Contracts → Go names.
12. Create `internal/clock/clock_test.go`: `TestReal` (two calls are non-decreasing), `TestFake` (AC-5).
13. Create `internal/config/config.go` per Contracts → Configuration.
14. Create `internal/config/config_test.go`: `TestLoad` (table, `t.Run` per case, getenv from a `map[string]string`; cases in AC-2, AC-3), `TestLoadFileVariants` (AC-4, files in `t.TempDir()`), `TestLoadSecretsNotInErrors` (AC-4).
15. Create `cmd/microjira/main.go`: `var version = "dev"`; `main` builds `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)` and calls `os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))`; `run(ctx context.Context, args []string, stdout, stderr io.Writer) int` dispatches `version` → `runVersion(args []string, stdout, stderr io.Writer) int`; no argument → usage on stderr, exit 2 (Part B turns it into `serve`); every other argument → unknown command (exit 2); `usage(w io.Writer)` prints the exact usage text (all three lines, although `serve` and `healthcheck` arrive in Part B).
16. Create `cmd/microjira/main_test.go`: `TestRunVersion`, `TestRunUnknownCommand` (AC-6).
17. Run `go tool -modfile=tools/golangci-lint.mod golangci-lint fmt`, then the Part A Verify lines until they pass; commit Part A.

Part B

18. Create `internal/app/middleware.go` per Contracts → API (request id, access log) and Go names.
19. Create `internal/app/middleware_test.go`: `TestRequestID`, `TestAccessLog` (AC-10, AC-11); logger = `slog.New(slog.NewJSONHandler(&buf, nil))`, clock = `clock.NewFake(time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))`.
20. Create `internal/app/handler.go`: `HandlerDeps`, `NewHandler`, `healthz` (method on `HandlerDeps` or closure), `apiNotFound`, `writeProblem`.
21. Create `internal/app/handler_test.go`: helper `newTestHandler(t) http.Handler` (`NewHandler` with `Version: "test"`, a fake clock, a discard logger `slog.New(slog.DiscardHandler)`); `TestHealthz` (AC-8), `TestAPINotFound` (AC-9); use `httptest.NewRecorder`.
22. Create `internal/app/app.go`: `NewLogger`, `NewServer`, `Serve`, `serveOn`, `shutdownTimeout`.
23. Create `internal/app/app_test.go`: `TestNewServer` (AC-12), `TestServeOnShutdown` (AC-13).
24. In `cmd/microjira/main.go`: dispatch `serve` and no argument → `runServe(ctx context.Context, args []string, stdout, stderr io.Writer) int`, `healthcheck` → `runHealthcheck(ctx context.Context, args []string, stderr io.Writer) int`; reject extra arguments for all three subcommands.
25. Create `cmd/microjira/healthcheck.go`: `runHealthcheck` and `healthcheckURL(listenAddr string) (string, error)` per Contracts → CLI.
26. In `cmd/microjira/main_test.go` add `TestRunHealthcheck` (AC-14), `TestRunServe` and `TestRunServeInvalidConfig`, `TestRunExtraArguments` (AC-15).
27. Run `go tool -modfile=tools/golangci-lint.mod golangci-lint fmt`.
28. Run `go tool task build`. Start `bin\microjira.exe` (`bin/microjira` in Git Bash) in the background with `MICROJIRA_PASSWORD=x` and `MICROJIRA_LISTEN_ADDR=127.0.0.1:8080`, stdout redirected to a file in the scratchpad (the loopback address avoids a Windows Firewall prompt). Run `curl.exe -i http://127.0.0.1:8080/healthz` and `curl.exe -i http://127.0.0.1:8080/api/x` (plain `curl` in Git Bash; in Windows PowerShell 5.1 `curl` is an alias of `Invoke-WebRequest`), then stop the process (`Stop-Process -Name microjira`). Paste the two responses and the `listening` and `http request` log lines into the Report. A forced stop skips graceful shutdown, so no `shutting down` line is expected here; AC-13 and AC-15 prove graceful shutdown.
29. Run the Part B Verify lines until they pass; write the Report; set the status to `review`; commit Part B.

## Acceptance criteria

Part A

- AC-1: Each tool builds and runs: `go tool task --version`, `go tool air -v`, `go tool sqlc version`, `go tool oapi-codegen -version`, `go tool -modfile=tools/golangci-lint.mod golangci-lint version`; `go tool task --list` shows exactly `build`, `lint`, `setup`, `test`, `test:go:one`, `verify`; `go version` prints `go1.27.2`. Proof: Verify (Part A) lines 1–7; the Report quotes their output.
- AC-2: With only `MICROJIRA_PASSWORD=p` set, `Load` returns `DataDir` `./data`, `ListenAddr` `:8080`, `Password` `p`, `TelegramToken` `""`, `TelegramAPIURL` `""`, `TrustedProxies` nil, `LogLevel` `slog.LevelInfo`, `LogFormat` `text`. With every variable set to a valid value (`/data`, `127.0.0.1:9090`, `debug`, `json`, token `t`, `http://localhost:8081`, proxies `" 10.0.0.0/8, ,192.168.1.7/24"`) every field holds it, and the proxies are `[10.0.0.0/8 192.168.1.0/24]`. Proof: `internal/config/config_test.go` `TestLoad/defaults`, `TestLoad/all_set`.
- AC-3: Each invalid input returns an error whose text starts with the named variable and `: `: no password (`MICROJIRA_PASSWORD`); both `MICROJIRA_PASSWORD` and `_FILE` (`MICROJIRA_PASSWORD`); listen addresses `8080`, `:70000`, `:http` (`MICROJIRA_LISTEN_ADDR`); log levels `INFO`, `trace` (`MICROJIRA_LOG_LEVEL`); log format `xml` (`MICROJIRA_LOG_FORMAT`); API URLs `ftp://x`, `http://` (`MICROJIRA_TELEGRAM_API_URL`); proxies `10.0.0.1` (`MICROJIRA_TRUSTED_PROXIES`, message contains `"10.0.0.1"`); both token variables (`MICROJIRA_TELEGRAM_TOKEN`). Each case sets `MICROJIRA_PASSWORD=p` plus the one invalid input, except the two password cases. Proof: `TestLoad`, one subtest per input.
- AC-4: `_FILE` contents map: `"secret\n"` → `secret`; `"secret\r\n"` → `secret`; `"secret\n\n"` → `"secret\n"`; `"  secret  "` → `"  secret  "`; token file `"tok\n"` → `tok`; a missing file → error starting `MICROJIRA_PASSWORD_FILE: `; an empty file and a file `"\n"` → `MICROJIRA_PASSWORD_FILE: file is empty`; a token file `"\n"` → `MICROJIRA_TELEGRAM_TOKEN_FILE: file is empty`. When both password variables hold `hunter2-secret`, or both token variables hold `123:ABC-token`, the error text contains neither value. Proof: `TestLoadFileVariants`, `TestLoadSecretsNotInErrors`.
- AC-5: `NewFake(t0).Now()` equals `t0`; after `Advance(90 * time.Second)` it equals `t0 + 90 s`; after `Set(t1)` it equals `t1`; 10 goroutines each calling `Advance(time.Second)` end at `+10 s`; `*Fake` and `Real` satisfy `Clock` (compile-time assertions). Proof: `internal/clock/clock_test.go` `TestFake`.
- AC-6: `run(ctx, []string{"version"}, …)` writes `dev\n` to stdout and returns 0; `run` with `frobnicate` and with `help` returns 2 and stderr contains `unknown command "<arg>"` and the line `usage: microjira [command]`. Proof: `cmd/microjira/main_test.go` `TestRunVersion`, `TestRunUnknownCommand`.
- AC-7: `go tool task build` writes `bin/microjira` (`bin\microjira.exe` on Windows), and `bin/microjira version` prints the same string as `git describe --tags --always --dirty`. Proof: Verify (Part A) lines 12–13; the Report quotes both outputs.

Part B

- AC-8: `GET /healthz` → 200, `Content-Type: application/json`, body decodes to `{"status":"ok","version":"test"}`; `HEAD /healthz` → 200; `POST /healthz` → 405. Proof: `internal/app/handler_test.go` `TestHealthz`.
- AC-9: `GET /api/x`, `POST /api/v1/projects` and `DELETE /api/` each → 404, `Content-Type: application/problem+json`, `Cache-Control: no-store`, and a body with exactly the keys `type`, `title`, `status`, `code` = `about:blank`, `Not Found`, `404`, `not_found`. Proof: `TestAPINotFound`.
- AC-10: Without `X-Request-Id` the response header matches `^[0-9a-f]{32}$` and two requests get different ids; `X-Request-Id: abc-123` is echoed; a 129-byte value and `has space` are replaced by a generated id; the access log `request_id` equals the response header. Proof: `internal/app/middleware_test.go` `TestRequestID`.
- AC-11: For a handler that advances the fake clock by 1 500 ms and writes 201, a request `GET /things?q=secret` logs one JSON record with `msg` `http request`, `method` `GET`, `path` `/things`, `status` 201, `duration_ms` 1500, `request_id`, and the record does not contain `secret`; a handler that only writes a body logs `status` 200; inside the handler, `w` has `Unwrap()` returning the original writer. Proof: `TestAccessLog`.
- AC-12: `NewServer(h, logger)` has `Handler` `h`, `ReadHeaderTimeout` 10 s, `ReadTimeout` 120 s, `WriteTimeout` 120 s, `IdleTimeout` 120 s and a non-nil `ErrorLog`. Proof: `internal/app/app_test.go` `TestNewServer`.
- AC-13: With `serveOn` on `127.0.0.1:0` and a handler that blocks until released, cancelling the context while a request is in flight lets that request finish with 200 after the release, `serveOn` returns nil within 10 s, and a new connection to the address then fails. Proof: `TestServeOnShutdown`.
- AC-14: `healthcheck` returns 0 against an `httptest` server answering 200 on `/healthz`, 1 against one answering 503 (stderr `healthcheck: status 503`), and 1 when nothing listens on the port. Proof: `cmd/microjira/main_test.go` `TestRunHealthcheck`.
- AC-15: `run` with no argument starts the server on `MICROJIRA_LISTEN_ADDR=127.0.0.1:<free port>`, `GET /healthz` answers 200 within 5 s, cancelling the context makes `run` return 0 within 10 s, and stdout contains `msg=listening`; with `MICROJIRA_LOG_LEVEL=loud`, `run` returns 1 and stdout contains `MICROJIRA_LOG_LEVEL`; `serve extra`, `healthcheck extra`, `version extra` each return 2 with `takes no arguments` on stderr. Proof: `TestRunServe`, `TestRunServeInvalidConfig`, `TestRunExtraArguments`.

## Verify

From the repo root. In PowerShell keep the double quotes around `"RUN=…|…"` (they work in Git Bash too).

After Part A:

```
go version
go tool task --version
go tool air -v
go tool sqlc version
go tool oapi-codegen -version
go tool -modfile=tools/golangci-lint.mod golangci-lint version
go tool task --list
go tool task test:go:one PKG=./internal/clock RUN=TestFake
go tool task test:go:one PKG=./internal/config RUN=TestLoad
go tool task test:go:one PKG=./cmd/microjira "RUN=TestRunVersion|TestRunUnknownCommand"
go tool task verify
bin/microjira version
git describe --tags --always --dirty
```

(`bin\microjira.exe version` in PowerShell.)

After Part B:

```
go tool task test:go:one PKG=./internal/app "RUN=TestRequestID|TestAccessLog"
go tool task test:go:one PKG=./internal/app "RUN=TestHealthz|TestAPINotFound"
go tool task test:go:one PKG=./internal/app "RUN=TestNewServer|TestServeOnShutdown"
go tool task test:go:one PKG=./cmd/microjira RUN=TestRun
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `go.mod` says `go 1.27.0`, `toolchain go1.27.2`, `ignore ./web/node_modules`, and has `tool` lines for task v3.54.0, air v1.67.4, sqlc v1.31.1, oapi-codegen v2.8.0; `tools/golangci-lint.mod` has golangci-lint v2.14.0; nothing else is required directly.
- No `time.Now()` or `time.Since(` in `*.go` outside `internal/clock` (`git grep -n --untracked -e "time.Now()" -e "time.Since(" -- "*.go" ":!internal/clock"` prints nothing).
- Two commits, one per Part, with the messages in Parts. The Report quotes the AC-1 and AC-7 outputs and the Step 28 responses and log lines.
- No UI text exists in this task; `web/` is not created.

## Notes for the worker

### Exact config files

`.golangci.yml`:

```yaml
version: "2"

linters:
  default: standard
  enable:
    - bodyclose
    - errorlint
    - misspell
    - rowserrcheck
    - sqlclosecheck

formatters:
  enable:
    - gofumpt
    - goimports
  settings:
    goimports:
      local-prefixes:
        - microjira
```

`Taskfile.yml` (D11; 003 appends web calls to `setup`, `lint`, `test` and puts `task: build:web` first in `build`; 005 changes the `build` command; 002 adds `gen` (sqlc); 006 extends `gen`, adds `gen:check` and puts it first in `verify`):

```yaml
version: '3'

vars:
  VERSION:
    sh: git describe --tags --always --dirty

tasks:
  setup:
    desc: Download Go modules and build the lint tool
    cmds:
      - go mod download
      - go tool -modfile=tools/golangci-lint.mod golangci-lint version

  lint:
    desc: Run the linters
    cmds:
      - go tool -modfile=tools/golangci-lint.mod golangci-lint run

  test:
    desc: Run all tests
    cmds:
      - go test ./...

  test:go:one:
    desc: Run Go tests matching RUN in package PKG
    requires:
      vars: [PKG, RUN]
    cmds:
      - go test {{.PKG}} -run '{{.RUN}}' -count=1

  build:
    desc: Build bin/microjira
    cmds:
      - go build -trimpath -ldflags "-X main.version={{.VERSION}}" -o bin/microjira{{exeExt}} ./cmd/microjira

  verify:
    desc: The gate for every task (lint, test, build)
    cmds:
      - task: lint
      - task: test
      - task: build
```

### Traps

- golangci-lint lives only in `tools/golangci-lint.mod` (A-2), never in `go.mod`, although the plan entry lists it with the other tools; A-2 wins. Always pass `-modfile=tools/golangci-lint.mod` to `go tool` and `go get` for it. Upstream calls `go tool` installs "not guaranteed to work": a build failure is a stop-and-ask (A-2).
- `ignore` in `go.mod` needs Go ≥ 1.25: write `go.mod` by hand (Step 5) before any other `go` command, so the go1.27.2 toolchain is selected first. Running `go mod tidy` later is fine: it keeps `tool` lines.
- Go 1.27 runs `encoding/json` on v2; plain struct encoding as used here behaves the same.
- `ServeMux` patterns: `GET /healthz` also matches `HEAD`; `/api/` (no method) matches every method and every path below `/api/`; a request for `/api` gets a redirect to `/api/` from `ServeMux` — leave it.
- errcheck (standard set; golangci-lint v2 does not enable the `std-error-handling` exclusion preset here) flags every unchecked error, including `Close`, `fmt.Fprint*` to an `io.Writer`, `Encode` and `w.Write`. Do not change `.golangci.yml`. Handle the error or discard it explicitly (`_ = fmt.Fprintln(...)`, `defer func() { _ = resp.Body.Close() }()`).
- `errorlint`: compare with `errors.Is(err, http.ErrServerClosed)`, never `==`. `bodyclose`: close every `resp.Body` in code and tests.
- A-9: no `time.Now()`/`time.Since` outside `internal/clock`, also not in tests (use fixed `time.Date(...)` values and `clock.NewFake`). The access log measures with `HandlerDeps.Clock`. `context.WithTimeout` and `http.Client.Timeout` are fine.
- Windows: Ctrl+C sends `os.Interrupt`; `syscall.SIGTERM` compiles on Windows. Tests close every server and listener in `t.Cleanup` (Windows cannot delete open files). `t.Setenv` forbids `t.Parallel()`; `cmd/microjira` tests first set every `MICROJIRA_*` variable to `""` (empty = unset) so the dev shell cannot leak values in; `TestRunHealthcheck`, `TestRunServe` and `TestRunServeInvalidConfig` then set `MICROJIRA_PASSWORD=x` with `t.Setenv`. `internal/config` tests pass a map-based `getenv` and may run in parallel.
- `TestRunServe` free port: `net.Listen("tcp", "127.0.0.1:0")`, read the port, close the listener, then start `run`. Read the stdout buffer only after `run` has returned.
- `.gitattributes` on a machine with `core.autocrlf=true`: after Step 1 run `git add --renormalize .`, so the docs commit is normalized in the Part A commit.
- `-dirty` in the version is expected while files are uncommitted; AC-7 compares both outputs at the same moment.
- Format with `go tool -modfile=tools/golangci-lint.mod golangci-lint fmt` (gofumpt + goimports with `microjira` as the local import group).
- Do not add `-tags embedspa,timetzdata`, `.air.toml`, `dev`, `gen`, a DB, `/` routes, security headers or a `test:go` sub-task: later tasks own them (Out of scope).

### Decisions already made (do not ask)

- Empty variable = unset; both a variable and its `_FILE` set = error; `TrustedProxies` parsed now as `[]netip.Prefix` (007 builds on it).
- `X-Request-Id` acceptance rule (1–128 bytes, `0x21`–`0x7E`) and the generated format (32 hex characters).
- `healthcheck` uses the full `config.Load`, so it needs the password variable like `serve` (029 relies on the container env); client timeout 5 s.
- `help`, `-h`, `seed` and `backup` are unknown commands until a task adds them.

### Names later tasks use

This file defines `app.NewHandler(app.HandlerDeps{…})`, `app.Serve`, `app.NewServer`, `app.NewLogger`, `config.Load(os.Getenv)`, `config.Config`, `clock.Clock`, `clock.Real{}`, `clock.NewFake`, `(*clock.Fake).Set/Advance`, `version` in `package main`, Taskfile var `VERSION`. Other spellings in later task files, for the cross-check:

- 005 (Dependencies): "one function in `internal/app` builds the `*http.ServeMux`" → it is `NewHandler`, which builds the mux inside and returns the wrapped `http.Handler`; 005's `mux.Handle("/", …)` goes inside `NewHandler`. 005 also says "001/002 tests build that handler on a temp data dir" → 001 tests use no data dir.
- 006 (Dependencies): `HandlerDeps{Config, DB *sql.DB, Clock clock.Clock, Version string}` → 001 has `Config`, `Clock`, `Logger`, `Version`; 002 adds `DB`.
- 006/007 harness: "config password `testPassword`" → `HandlerDeps.Config.Password`.
- 007: "If 001's config already parsed the CIDRs" → yes, `Config.TrustedProxies []netip.Prefix`.
- 024: `TelegramToken`, `TelegramAPIURL` → same names.
- 027/028: `runBackup(ctx, args, stderr) int`, `runSeed(ctx, args, stderr) int` → same shape as `runHealthcheck`; `runServe` also takes `stdout` (logs go to stdout, A-17). "`clock.Real`" → the value `clock.Real{}`.
- 027: "the access-log middleware wraps `http.ResponseWriter`" / `Unwrap` → `statusRecorder` already has `Unwrap()`.
- 002: "`startup failed`" log line / "001's error path" → 001 has no such line. `app.Serve` returns the wrapped error (for example `open data dir: %w`), and `runServe` writes the one `server failed` line with `error=<err>` and exits 1. Do not log inside `Serve` as well.
- A-4 describes `test` as `test:go` + `test:web` → 001 has no `test:go` task; `test` runs `go test ./...` directly and 003 appends `task: test:web`.

## Report

### What changed

Part A (commit `chore(repo): bootstrap repo, tooling, config and clock [task-001]`):

- Repo files: `.gitignore`, `.editorconfig`, `README.md` (Quick start text verbatim from the task file), `go.mod`
  (`module microjira`, `go 1.27.0`, `toolchain go1.27.2`, `ignore ./web/node_modules`, four `tool` lines),
  `tools/golangci-lint.mod` (+ generated `.sum`), `Taskfile.yml`, `.golangci.yml`.
  `go version` from the repo root prints `go1.27.2` (the first `go` command downloaded the toolchain).
- `internal/clock`: `Clock`, `Real` (the only `time.Now()` in the repo), `Fake` with `NewFake`/`Now`/`Set`/`Advance`,
  mutex-guarded.
- `internal/config`: `Config`, `Load(getenv)` for every A-5 variable, defaults, validation, `_FILE` variants with the
  A-5 trim rule, first-error-in-table-order, no secret in an error text.
- `cmd/microjira`: `main` with `signal.NotifyContext`, `run`, `usage`, `runVersion`; no argument printed usage and exited 2
  until Part B.

Part B (commit `feat(server): http server shell with healthz and access log [task-001]`):

- `internal/app/app.go`: `NewLogger`, `NewServer` (10/120/120/120 s, `ErrorLog` from the logger handler), `Serve`
  (`net.Listen` → `listening` log → `NewServer(NewHandler(...))` → `serveOn`), `serveOn` (serve in a goroutine,
  `shutting down` + `Shutdown` with a fresh 8 s context, `shutdown timed out` + `Close` on timeout, `nil` on a clean stop).
- `internal/app/handler.go`: `HandlerDeps`, `NewHandler` (one `ServeMux`, `GET /healthz`, `/api/`, wrapped in
  `withRequestLog`), `healthz`, `apiNotFound`, `writeProblem`, `problem`.
- `internal/app/middleware.go`: `withRequestLog` (X-Request-Id, one `http request` record after the inner handler,
  `request_id` in the context), `requestID` (1–128 bytes of `0x21`–`0x7E`, else 32 hex characters from `crypto/rand`),
  `statusRecorder` with `Unwrap()`.
- `cmd/microjira`: `run` dispatches `serve` (default), `healthcheck`, `version`, rejects extra arguments and unknown
  commands; `runServe` (config → logger → `app.Serve`); `healthcheck.go` with `runHealthcheck` and `healthcheckURL`.
- Tests: `internal/clock/clock_test.go`, `internal/config/config_test.go`, `internal/app/{middleware,handler,app}_test.go`,
  `cmd/microjira/main_test.go` — one test per acceptance criterion, plus `TestLoadSecretsNotInErrors`.

Hand-written files: **20 of the 21** in the Files table, not 21: `.gitattributes` was **not** created (see the open
items below). Part A touched 13 files, Part B touched 10 — 7 new plus 3 modified, `.golangci.yml` being the third
modified file and not a new one. `bin/` is git-ignored; the smoke-test log and the curl output were written to the OS
temp directory, not into the worktree.

### Review-fix pass (commit `fix(server): address review findings [task-001]`)

Five code fixes from the review: one input-validation fix (a leading sign is now rejected); CLI output text unchanged:

1. `internal/config/config.go`: the port check uses `strconv.ParseUint(port, 10, 16)` instead of `strconv.Atoi`, which
   accepted a sign, so `:+8080` passed AC-3. New `TestLoad` subtest `listen_addr_port_with_sign` (`:+8080`) requires the
   `MICROJIRA_LISTEN_ADDR: ` error and the text `invalid port "+8080"`; the other port cases (`8080`, `:70000`,
   `:http`) keep their errors (`ParseUint` rejects the sign and the range, `SplitHostPort` still rejects `8080`).
2. `internal/app/app.go`: `serverError` renamed to `dropErrServerClosed` (a Mysterious Name — it returns nil for the
   expected `http.ErrServerClosed`); doc comment kept, both call sites updated.
3. `cmd/microjira`: two helpers in `package main` replace the repeated shapes — `rejectArgs(cmd, args, stderr) bool`
   (was 3× in `main.go:51`, `main.go:79`, `healthcheck.go:31`) and `fail(cmd, err, stderr) int` (was 4× in
   `healthcheck.go:40,47,54,61`) — both take the command name first and the writer last, and `fail` sits in
   `healthcheck.go` next to its only caller. `fail` keeps the command name (the review's suggestion was
   `fail(stderr, err)`); without it the `healthcheck: ` prefix could not stay, and 027/028 reuse the same shape.
   Messages are byte-identical: `microjira: <cmd> takes no arguments` + usage, `<cmd>: <err>`; the status line
   `healthcheck: status <n>` is not an error and was left as it was.
4. `internal/app/handler_test.go`: `TestHealthz/get` now decodes the body into a map and requires exactly the keys
   `status` and `version` with the values `ok` and `test`, and asserts a non-empty `X-Request-Id`; `TestAPINotFound`
   asserts a non-empty `X-Request-Id` on every `/api/` 404 from `NewHandler`.
5. `internal/app/app_test.go`: new `TestNewLogger` — `LogFormat: "json"` must write exactly one parseable JSON record
   with the keys `time`, `level`, `msg` and the attribute, and `LogLevel: slog.LevelWarn` must drop an `Info` record
   while keeping a `Warn` one.

### Decisions

- **`X-Request-Id` is read from the incoming header and also put into the request context** under the unexported
  `requestIDKey`. The header is set before the inner handler runs, so the value in the context and in the response
  always agree.
- **`requestIDKey` in the request context stays** because `001-repo-bootstrap.md:131` names it ("request id stored in the
  context under an unexported key"); its consumer ships with task 007, which reads the id in its middleware and handlers.
- **`statusRecorder.status` starts at 200**, so a handler that only writes a body logs `status` 200 exactly as A-17
  requires; `Write`/`WriteHeader` keep the first status.
- **`serveOn` returns the `srv.Serve` error unless it is `http.ErrServerClosed`** (`errors.Is`), and after a timeout it
  still drains the `Serve` goroutine before returning, so no goroutine writes to the logger after `Serve` returns.
- **`healthcheck` attaches the serve context to the request** (`NewRequestWithContext`) instead of dropping it, and closes
  the response body with `defer`.
- **`Load` returns `Config{}` with the error** and builds its error with `%w`/named variables only, so no secret can leak
  into the text (proved by `TestLoadSecretsNotInErrors`).
- **Tests avoid `time.Now`/`time.Since`** (A-9): the serve tests poll `/healthz` at most 100 × 50 ms and bound the waits
  with `time.After(10 * time.Second)`.
- **`.gitattributes` was left untouched**, see the open items below.

### Deviations from the task file

1. **Step 0** (`git rev-parse --abbrev-ref HEAD` must be `main`, then create the branch): the run happens in a managed
   worktree whose branch is created by the harness, so the branch was renamed to `task/001-repo-bootstrap` as the worker
   instructions say and no `docs/tasks/001-repo-bootstrap.questions.md` was written.
2. **Part A `run` with no argument** prints usage and exits 2 (Step 15) and Part B turns it into `serve` (Step 24) — the
   intermediate state existed only inside Part A's commit, so `TestRunServe` (AC-15) is Part B's test set.
3. **Budget: both Parts exceed the hand-written line budget.** Real counts (insertions in the Part's own hand-written
   files, excluding the four module files `go.mod` (201 lines), `go.sum`, `tools/golangci-lint.mod` (221 lines) and
   `tools/golangci-lint.sum`, and the Report/index edits): **Part A ≈846 lines, Part B ≈1045 lines.** AGENTS.md allows "at most about 500 hand-written lines" per commit, and the task file's own
   estimate is "about 1 000 lines" for the whole task, so Part A is ≈1.7× and Part B ≈2.1× the per-commit budget, and
   the two Parts together ≈1.9× the task estimate. Nothing was cut to fit the budget: every In-scope file and test was
   written. If a smaller diff is required, the task needs more Parts (its `## Parts` table names two).

### Open items requiring Owner ratification

These two are **not** self-approved deviations. Both stand as they are in the branch, and the Owner decides whether they
stand or are reverted; the code fix that would revert either one is named for each.

1. **`.gitattributes` (Step 1) was not created: the repo already had one, committed in `2435136`.** It is a superset of
   Step 1 (`* text=auto eol=lf` plus the binary rules for png/jpg/jpeg/gif/webp/ico and more: avif/woff/woff2/ttf/otf/
   pdf/zip/wasm/db/sqlite, CRLF for `*.bat`/`*.cmd`, and `docs/design/design.pen text eol=lf`). Step 1 asks for
   `*.pen binary`, which would contradict that committed comment and make the Pencil source unreviewable; the Owner's
   committed file wins. `git add --renormalize .` was run as Step 1 requires and staged nothing (all tracked files are
   already LF in the index), so no line endings were rewritten. **Ratification needed:** `*.pen binary` was not added;
   the Owner's committed `docs/design/design.pen text eol=lf` line is the deliberate choice, and adding `binary` to it
   is a one-line change the Owner can ask for.
2. **`.golangci.yml`: one line was added beyond the Notes' exact text** —
   `formatters.settings.gofumpt.module-path: microjira`. The Notes' config as written cannot pass its own gate: for any
   file that imports a std package and a `microjira/...` package, `gofumpt` (invoked by golangci-lint without a module
   path) demands one single import group, while `goimports` with `local-prefixes: microjira` demands the separate local
   group, and golangci-lint checks each formatter on its own:
   - split group, Notes' config → `cmd/microjira/main.go:8:1: File is not properly formatted (gofumpt)` (3 files),
   - merged group, Notes' config → `internal/app/app.go:10:1: File is not properly formatted (goimports)` (3 files),
   - split group with `gofumpt.module-path: microjira` → `0 issues.`, and `golangci-lint fmt` then changes nothing
     (it is idempotent: with the Notes' config `fmt` merged the group and `run` still failed afterwards).
   Part A did not show this because no Part A file imports a `microjira/...` package next to std ones. The added line
   aligns gofumpt with the `goimports` local-prefix that the Notes themselves set; it disables no linter and no check.
   Everything else in `.golangci.yml` is byte-for-byte the Notes' text (errcheck was never weakened: every discarded
   error is an explicit `_ =` or `_ = fmt.Fprintf`). **Ratification needed:** this is one line beyond the Notes' exact
   config; dropping it and `formatters.settings.goimports.local-prefixes` together is the alternative the Owner can ask
   for (all imports in one group in every file).

### Acceptance criteria — proof

| AC | Proof |
|---|---|
| AC-1 | Part A Verify lines 1–7 (quoted below); `go tool task --list` lists exactly `build`, `lint`, `setup`, `test`, `verify`, `test:go:one` |
| AC-2 | `TestLoad/defaults`, `TestLoad/all_set` (`internal/config/config_test.go`) |
| AC-3 | `TestLoad` subtest per input: `password_missing`, `password_and_file`, `listen_addr_without_port`, `listen_addr_port_out_of_range`, `listen_addr_port_not_a_number`, `listen_addr_port_with_sign` (`:+8080`, added in the review-fix pass), `log_level_upper_case`, `log_level_unknown`, `log_format_unknown`, `telegram_api_url_wrong_scheme`, `telegram_api_url_without_host`, `trusted_proxies_without_mask` (message contains `"10.0.0.1"`), `telegram_token_and_file` |
| AC-4 | `TestLoadFileVariants` (`trailing_lf`, `trailing_crlf`, `two_trailing_lf`, `spaces_kept`, `token_file`, `missing_file`, `empty_file`, `newline_only`, `token_newline_only`), `TestLoadSecretsNotInErrors` |
| AC-5 | `TestFake` (`internal/clock/clock_test.go`): `NewFake`, `Advance(90s)`, `Set`, 10 goroutines × `Advance(1s)`, compile-time `Clock` assertions for `Real` and `*Fake` |
| AC-6 | `TestRunVersion`, `TestRunUnknownCommand` (`cmd/microjira/main_test.go`) |
| AC-7 | Part A Verify lines 12–13 (quoted below) |
| AC-8 | `TestHealthz/get` (200, `application/json`, non-empty `X-Request-Id`, body decoding to exactly the keys `status`/`version` = `ok`/`test`), `TestHealthz/head` (200), `TestHealthz/post` (405) |
| AC-9 | `TestAPINotFound/get_unknown`, `/post_below_v1`, `/delete_root`: 404, `application/problem+json`, `no-store`, non-empty `X-Request-Id`, body keys exactly `type`/`title`/`status`/`code` = `about:blank`/`Not Found`/404/`not_found` |
| AC-10 | `TestRequestID/generated`, `/echoed`, `/too_long` (129 bytes), `/with_space`, `/access_log_matches_header` |
| AC-11 | `TestAccessLog/details` (one JSON record, `msg`/`method`/`path`/`status` 201/`duration_ms` 1500/`request_id`, no `secret`, `Unwrap()` returns the original writer), `TestAccessLog/implicit_status` (200) |
| AC-12 | `TestNewServer` (`internal/app/app_test.go`); `TestNewLogger` proves the logger the same file's `NewLogger` builds (JSON record + level threshold) |
| AC-13 | `TestServeOnShutdown`: the in-flight request answers 200 after the release, `serveOn` returns nil, a new connection fails |
| AC-14 | `TestRunHealthcheck/ok` (0, no output), `/status_503` (1, `healthcheck: status 503`), `/nothing_listening` (1) |
| AC-15 | `TestRunServe` (200 within 5 s, `run` returns 0 within 10 s, stdout has `msg=listening`), `TestRunServeInvalidConfig` (exit 1, stdout names `MICROJIRA_LOG_LEVEL`), `TestRunExtraArguments` (`serve`/`healthcheck`/`version` + extra → 2 with `takes no arguments`) |

DoD extras: `go.mod` has no direct requirement besides the `tool` lines; `tools/golangci-lint.mod` has
`golangci-lint v2.14.0`; `git grep -n --untracked -e "time.Now()" -e "time.Since(" -- "*.go" ":!internal/clock"` prints
nothing (exit 1); `web/` does not exist, so no UI text; no screenshot criterion (no UI in this task).

### AC-1 and AC-7 outputs (Part A Verify)

```
### go version
go version go1.27.2 windows/amd64
### go tool task --version
3.54.0
### go tool air -v
v1.67.4, built with Go go1.27.2
### go tool sqlc version
v1.31.1
### go tool oapi-codegen -version
github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
v2.8.0
### golangci-lint version
golangci-lint has version 2.14.0 built with go1.27.2 from (unknown, modified: ?, mod sum: "h1:ot8QffRa4LzAAEgtvNYrVs9esxQ7xoTwoAv6uhp4ngA=") on (unknown)
### go tool task --list
* build:             Build bin/microjira
* lint:              Run the linters
* setup:             Download Go modules and build the lint tool
* test:              Run all tests
* verify:            The gate for every task (lint, test, build)
* test:go:one:       Run Go tests matching RUN in package PKG
### bin/microjira version
6fc4661
### git describe
6fc4661
```

(`go tool task test:go:one PKG=./internal/clock RUN=TestFake`, `… PKG=./internal/config RUN=TestLoad`,
`… PKG=./cmd/microjira "RUN=TestRunVersion|TestRunUnknownCommand"` and `go tool task verify` all printed `ok` / `0 issues.`
in the same run.)

### Part B Verify output (After Part B lines)

Run from the repo root in this worktree, on a **clean tree at the tip of this review-fix pass** (`c8b625c`), so the
`build` stamp below carries the commit sha without `-dirty`; the five lines of `Verify → After Part B`, with
`TestNewLogger` added to the third `-run` pattern. The last block is the gate `go tool task verify`.

```
task: [test:go:one] go test ./internal/app -run 'TestRequestID|TestAccessLog' -count=1
ok  	microjira/internal/app	1.972s
task: [test:go:one] go test ./internal/app -run 'TestHealthz|TestAPINotFound' -count=1
ok  	microjira/internal/app	1.949s
task: [test:go:one] go test ./internal/app -run 'TestNewServer|TestServeOnShutdown|TestNewLogger' -count=1
ok  	microjira/internal/app	1.939s
task: [test:go:one] go test ./cmd/microjira -run 'TestRun' -count=1
ok  	microjira/cmd/microjira	1.525s
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [test] go test ./...
ok  	microjira/cmd/microjira	(cached)
ok  	microjira/internal/app	(cached)
ok  	microjira/internal/clock	(cached)
ok  	microjira/internal/config	(cached)
task: [build] go build -trimpath -ldflags "-X main.version=c8b625c" -o bin/microjira.exe ./cmd/microjira
```

`go tool task verify` exited 0 (its last command, `build`, printed no error).

### Port-check proof (review-fix pass)

`strconv.Atoi` versus `strconv.ParseUint(p, 10, 16)`, run in a throwaway module outside the worktree:

```
+8080   Atoi: n=8080 err=<nil> | ParseUint: err=strconv.ParseUint: parsing "+8080": invalid syntax
8080    Atoi: n=8080 err=<nil> | ParseUint: err=<nil>
70000   Atoi: n=70000 err=<nil> | ParseUint: err=strconv.ParseUint: parsing "70000": value out of range
http    Atoi: n=0 err=strconv.Atoi: parsing "http": invalid syntax | ParseUint: err=strconv.ParseUint: parsing "http": invalid syntax
```

So `:+8080` passed AC-3 before the fix and the other three cases keep their errors after it.

### Step 28 responses and log lines

```
### curl -i http://127.0.0.1:8080/healthz
HTTP/1.1 200 OK
Content-Type: application/json
X-Request-Id: 1f96ff92c882bb9ccdc90be9949935c1
Date: Tue, 13 Oct 2026 19:18:26 GMT
Content-Length: 42

{"status":"ok","version":"a98714d-dirty"}

### curl -i http://127.0.0.1:8080/api/x
HTTP/1.1 404 Not Found
Cache-Control: no-store
Content-Type: application/problem+json
X-Request-Id: 38e511d79b271784b5d848538270d70e
Date: Tue, 13 Oct 2026 19:18:26 GMT
Content-Length: 75

{"type":"about:blank","title":"Not Found","status":404,"code":"not_found"}

### server log (stdout, text format, MICROJIRA_PASSWORD=x, MICROJIRA_LISTEN_ADDR=127.0.0.1:8080)
time=2026-10-13T23:18:24.407+04:00 level=INFO msg=listening addr=127.0.0.1:8080 version=a98714d-dirty
time=2026-10-13T23:18:26.125+04:00 level=INFO msg="http request" method=GET path=/healthz status=200 duration_ms=0 request_id=1f96ff92c882bb9ccdc90be9949935c1
time=2026-10-13T23:18:26.190+04:00 level=INFO msg="http request" method=GET path=/api/x status=404 duration_ms=0 request_id=38e511d79b271784b5d848538270d70e
```

The process was stopped with `kill` (a forced stop), so no `shutting down` line appears here; AC-13 (`TestServeOnShutdown`)
and AC-15 (`TestRunServe` cancels the context and expects exit 0) prove the graceful path.

### Screenshots

None: this task has no visual criterion and creates no UI (`web/` is out of scope).

### Follow-ups

- **Owner ratification is pending for the two open items above** (`.gitattributes` untouched and the one extra line in
  `.golangci.yml`). If the Owner prefers the Notes' `.golangci.yml` byte-for-byte, the alternative is to drop
  `goimports.local-prefixes` and `gofumpt.module-path` together and keep all imports in one group in every file; the
  current state is green and idempotent under `golangci-lint fmt`.
- The review-fix pass left no follow-up code work: `fail`/`rejectArgs` in `package main` are the helpers 027 (`runBackup`)
  and 028 (`runSeed`) reuse, and `dropErrServerClosed` is the single place that drops `http.ErrServerClosed`.
- 002 can rely on: `HandlerDeps.Config`, `HandlerDeps.Clock`, `HandlerDeps.Logger`, `HandlerDeps.Version` (it adds `DB`);
  `app.Serve` returns the error wrapped as `listen: %w`; `runServe` logs the single `server failed` line.
- A-2's runtime versions are untouched: this task added no runtime dependency, only the four `tool` lines, so `go.sum`
  holds tool dependencies only.
