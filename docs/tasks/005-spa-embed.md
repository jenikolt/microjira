# 005 — Embedded SPA and dev mode

## Context

A-1 and A-3 ship one binary: the Go server serves the built SPA from `web/dist`, embedded with `//go:embed` behind the build tag `embedspa`, while plain `go build ./...` and `go test ./...` work on a fresh clone without the SPA. 001 provides `internal/app` (a `ServeMux` with `GET /healthz` and a JSON 404 Problem for any `/api/` path, access log and `X-Request-Id` middleware, graceful shutdown), `cmd/microjira`, the Taskfile `build` (Go build with the git-describe version) and the `air` tool in `go.mod`; 002 opens the database and makes `/healthz` run `SELECT 1`; 003 provides `web/`, whose `npm run build` writes `web/dist` (`index.html`, `color-scheme.js`, hashed files in `assets/`), and the Taskfile tasks `build:web` (first command of `build`) and `setup:web`. This task adds the Go package `web` (embed and stub), `internal/spa` (file serving, `index.html` fallback, A-7 cache headers, stub page), mounts it at `/`, and adds the embedding build flags, `dev` (air + Vite) and a README dev section. Later: 006 mounts `/api/v1/` (more specific than `/`), 007 wraps the whole mux with CSRF protection and the security headers (CSP), 029 builds the same way in Docker, 032 runs `bin/microjira` in e2e.

## Goal

`go tool task build` writes `bin/microjira`, which serves the SPA with the A-7 cache headers and the `index.html` fallback, and `go tool task dev` runs the Go server under air next to the Vite dev server.

## Dependencies

- 002 and 003 are `done` (001 through them). Assumed facts:
  - `app.NewHandler(app.HandlerDeps{Config, DB, Clock, Logger, Version})` in `internal/app/handler.go` builds the `*http.ServeMux` (`GET /healthz`, `/api/` with any method and a JSON 404 Problem with `code` `not_found`) and returns it wrapped by `withRequestLog` (001, 002). Tests build it with `newTestHandler(t)` (`internal/app/handler_test.go`; DB from `newTestDB(t)`, 002; fake clock).
  - `Taskfile.yml`: `build` runs `task: build:web`, then `go build … -ldflags "-X main.version={{.VERSION}}" -o bin/microjira …` with `{{.VERSION}}` (001, D11: top-level Taskfile var `VERSION` = `git describe --tags --always --dirty`); `go.mod` has the tool `github.com/air-verse/air` v1.67.4 and the directive `ignore ./web/node_modules`.
  - `npm run build` in `web/` writes `web/dist/index.html`, `web/dist/color-scheme.js` and `web/dist/assets/*`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `web/embed.go` and `web/embed_stub.go` (Go package `web`, A-3).
- `internal/spa`: `Handler`, `StubMessage`, unit tests.
- Mount at `/` in `internal/app`; integration test through the real handler.
- Taskfile: `build` with `-tags embedspa,timetzdata` and `{{exeExt}}`; new `dev`, `dev:api`, `dev:web` (A-4).
- `.air.toml`; `tmp/` in `.gitignore`; README "Development" section.

## Out of scope

- `/api/v1` and its handlers — 006; CSRF, CSP and security headers — 007; Dockerfile — 029; Playwright runs — 032.
- Compression, ETags, service worker or PWA (P-1: no PWA in v1).
- Any change to the Vite build or `web/src` — 003 owns them.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/embed.go` | create | `//go:build embedspa`, `//go:embed all:dist`, `DistFS` |
| `web/embed_stub.go` | create | `//go:build !embedspa`, empty `DistFS` |
| `internal/spa/spa.go` | create | `Handler`, `StubMessage` |
| `internal/spa/spa_test.go` | create | `TestHandler` |
| `internal/app/handler.go` | modify | mount `/` (`mux.Handle("/", spa.Handler(web.DistFS()))` in `NewHandler`) |
| `internal/app/spa_test.go` | create | `TestSPAMounted` |
| `.air.toml` | create | air config |
| `Taskfile.yml` | modify | `build` flags, `dev`, `dev:api`, `dev:web` |
| `.gitignore` | modify | add `tmp/` (air output) |
| `README.md` | modify | "Development" section |

## Contracts

### API

Package `web` (import path `microjira/web`):

- `web/embed.go`: `//go:build embedspa`; `//go:embed all:dist` on `var dist embed.FS`; `func DistFS() fs.FS` returns `fs.Sub(dist, "dist")` (panic on the error; it cannot happen).
- `web/embed_stub.go`: `//go:build !embedspa`; `func DistFS() fs.FS` returns `emptyFS{}`, whose `Open(name)` returns `&fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}`.

Package `internal/spa`:

- ``const StubMessage = "SPA is not embedded: run `go tool task dev` or build with -tags embedspa"`` (the backticks are part of the text).
- `func Handler(fsys fs.FS) http.Handler` reads `index.html` once with `fs.ReadFile`. Not found → the stub handler; else the file handler.
- Both handlers: a method other than GET and HEAD → 405 with `Allow: GET, HEAD` (`http.Error(w, http.StatusText(405), 405)`).
- Stub handler: every GET and HEAD → 200, `Content-Type: text/plain; charset=utf-8`, `Cache-Control: no-cache`, body `StubMessage` (none for HEAD).
- File handler: `name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")`; then:

| Request | Status | `Cache-Control` | `Content-Type` | Body |
|---|---|---|---|---|
| name `""` or `index.html` | 200 | `no-cache` | `text/html; charset=utf-8` | `index.html` |
| a regular file under `assets/` | 200 | `public, max-age=31536000, immutable` | by extension | the file |
| any other regular file (`color-scheme.js`) | 200 | `no-cache` | by extension | the file |
| missing or a directory, and the name starts with `assets/` or its last segment contains `.` (`favicon.ico`) | 404 | `no-cache` | `text/plain; charset=utf-8` | `404 page not found` (`http.NotFound`) |
| any other name (`projects/12`, `tasks/5`, `settings`, `assets`) | 200 | `no-cache` | `text/html; charset=utf-8` | `index.html` |

- Content type by extension, set before serving: `.html` `text/html; charset=utf-8`, `.js` `text/javascript; charset=utf-8`, `.css` `text/css; charset=utf-8`, `.woff2` `font/woff2`, `.svg` `image/svg+xml`, `.png` `image/png`, `.ico` `image/x-icon`; any other extension: `http.ServeContent`'s default. Serve every body with `http.ServeContent` (HEAD, Range); embedded files have a zero mod time, so no `Last-Modified`. An open error other than not-exist → 500.
- Query strings never change the result (A-7: "Other GET paths that match no file return `index.html`").

Mount (A-3, A-7): in `NewHandler` (`internal/app/handler.go`), `mux.Handle("/", spa.Handler(web.DistFS()))`. The pattern is `/` without a method: `/api/`, `GET /healthz` and 006's `/api/v1/…` patterns stay more specific, so `/api/x` keeps its JSON 404 Problem.

Taskfile (A-4):

- `build`: after `task: build:web`, the Go command becomes `go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version={{.VERSION}}" -o bin/microjira{{exeExt}} ./cmd/microjira` with `{{.VERSION}}` (001, D11).
- `dev` (`desc`: air on :8080 and Vite on :5173): `deps: [dev:api, dev:web]` (Task runs deps in parallel).
- `dev:api`: `requires: { vars: [MICROJIRA_PASSWORD] }`; cmd `go tool air -c .air.toml`.
- `dev:web`: `dir: web`; cmd `npm run dev`.

`.air.toml` (air v1.67.4):

```toml
root = "."
tmp_dir = "tmp"

[build]
cmd = "go build -tags timetzdata -o ./tmp/microjira ./cmd/microjira"
entrypoint = ["./tmp/microjira", "serve"]
include_ext = ["go", "sql"]
exclude_dir = ["web", "tmp", "bin", "data", "docs", "tools", "testdata"]
exclude_regex = ["_test\\.go"]
delay = 500
stop_on_error = true
send_interrupt = true
kill_delay = 2000

[build.windows]
cmd = "go build -tags timetzdata -o ./tmp/microjira.exe ./cmd/microjira"
entrypoint = ["tmp\\microjira.exe", "serve"]

[misc]
clean_on_exit = true
```

README "Development" section (English; replaces 001's quick-start placeholder): prerequisites (Go ≥ 1.24 with network once, `GOTOOLCHAIN=auto` fetches go1.27.2; Node 24, `web/.node-version`); `go tool task setup`; set the password in the shell (PowerShell `$env:MICROJIRA_PASSWORD = "<password>"`, Git Bash `export MICROJIRA_PASSWORD=<password>`); `go tool task dev`, then open `http://localhost:5173` (Vite with hot reload, `/api` proxied to `:8080`; `http://localhost:8080` serves only the API and the stub page in dev; data in `./data`); `go tool task build` writes `bin/microjira` (`bin\microjira.exe` on Windows) with the SPA inside, run it with the same variable and open `http://localhost:8080`; `go tool task verify` before every commit.

## Steps

1. Create `web/embed_stub.go` and `web/embed.go` (package `web`) as in Contracts.
2. Create `internal/spa/spa.go` with `StubMessage` and `Handler` as in Contracts.
3. Create `internal/spa/spa_test.go`: `TestHandler` with the subtests named in AC-1 to AC-6, on `fstest.MapFS{"index.html", "color-scheme.js", "assets/index-abc123.js", "assets/index-abc123.css", "assets/inter-x-ab12.woff2"}` (short fixed contents) and `fstest.MapFS{}` for the stub; requests through `httptest.NewRecorder` and `httptest.NewRequest`.
4. Run Verify line 1 until it passes.
5. In `NewHandler` (`internal/app/handler.go`) add `mux.Handle("/", spa.Handler(web.DistFS()))` after the 001 routes (`GET /healthz`, `/api/`).
6. Create `internal/app/spa_test.go` with `//go:build !embedspa` and `TestSPAMounted` (AC-7), on the handler built with `newTestHandler(t)` (`newTestDB` already closes its handle in `t.Cleanup`).
7. Run Verify line 2 until it passes.
8. In `Taskfile.yml`, change the Go command of `build` and add `dev`, `dev:api`, `dev:web` as in Contracts.
9. Create `.air.toml` as in Contracts.
10. Add the line `tmp/` to `.gitignore`.
11. Write the README "Development" section.
12. Run `go tool task build`; start `bin/microjira` with `MICROJIRA_PASSWORD` set and `MICROJIRA_DATA_DIR` pointing to a temp dir; collect headers with `curl.exe -sI <url>` (PowerShell) or `curl -sI <url>` (Git Bash) for `/`, `/projects/1`, one `/assets/*.js` and `/color-scheme.js`; take the AC-8 screenshot; stop the binary.
13. Delete `web/dist`, run `go tool task test`, confirm it passes without the SPA, then rebuild with `go tool task build`.
14. Run `go tool task dev` with `MICROJIRA_PASSWORD` set; take the AC-9 screenshots; stop it with Ctrl+C.
15. Run `go tool task verify`; write the Report.

## Acceptance criteria

- AC-1: `/`, `/index.html`, `/projects/12`, `/tasks/5?x=1`, `/settings` and `/assets` answer 200, `text/html; charset=utf-8`, `Cache-Control: no-cache`, the `index.html` bytes, and no `Last-Modified`. Proof: `internal/spa/spa_test.go` `TestHandler/index_and_fallback`.
- AC-2: `/assets/index-abc123.js` → 200, `public, max-age=31536000, immutable`, `text/javascript; charset=utf-8`; the `.css` file → `text/css; charset=utf-8`; the `.woff2` file → `font/woff2`. Proof: `TestHandler/assets`.
- AC-3: `/color-scheme.js` → 200, `no-cache`, `text/javascript; charset=utf-8`. Proof: `TestHandler/public_files`.
- AC-4: `/assets/missing.js`, `/assets/nodot` and `/favicon.ico` → 404, `no-cache`, `text/plain; charset=utf-8`. Proof: `TestHandler/missing_files`.
- AC-5: `HEAD /projects/1` → 200 with the index headers and an empty body; `POST /` → 405 with `Allow: GET, HEAD`. Proof: `TestHandler/methods`.
- AC-6: with `fstest.MapFS{}`, GET `/`, `/projects/1` and `/assets/x.js` → 200, `text/plain; charset=utf-8`, body equal to `StubMessage`; `POST /` → 405. Proof: `TestHandler/stub_mode`.
- AC-7: through the app handler of a default build: `GET /` and `GET /projects/1` → 200 with `StubMessage`; `GET /api/x` → 404 `application/problem+json` with `code` `not_found`; `GET /healthz` → 200 JSON with `status` `ok`; `POST /` → 405. Proof: `internal/app/spa_test.go` `TestSPAMounted`.
- AC-8 (visual): the Report contains a screenshot of `bin/microjira` at `http://localhost:8080/nope` (1440×900, light) showing the 003 shell like frame `90-not-found`, and lists the `curl -sI` headers of Step 12 (immutable for the asset, `no-cache` for the others).
- AC-9 (visual): the Report contains screenshots of `go tool task dev`: `http://localhost:5173/` with the shell and «Сроки», and `http://localhost:8080/` with the stub message.

## Verify

```
go tool task test:go:one PKG=./internal/spa RUN=TestHandler
go tool task test:go:one PKG=./internal/app RUN=TestSPAMounted
go tool task build
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `go build ./...` and `go test ./...` pass with `web/dist` absent (Step 13); the production build embeds the SPA only through `-tags embedspa`.
- No password, token or other secret in `Taskfile.yml`, `.air.toml` or the README.
- `go tool task --list` shows `dev`, `dev:api` and `dev:web` with a `desc`.

## Notes for the worker

- Go 1.22+ `ServeMux`: registering `GET /` next to `/api/` panics (checked: "GET / matches fewer methods than /api/, but has a more general path pattern"). Register `/` without a method and check the method inside the handler.
- `//go:embed all:dist` compiles only with `-tags embedspa` and an existing, non-empty `web/dist`; `build` runs `build:web` first. `all:` keeps files whose names start with `.` or `_`.
- Do not use `http.FileServerFS` or `http.ServeFileFS`: they redirect `/index.html` and list directories. `http.ServeContent` with an explicit name avoids both.
- Go's built-in MIME table has no `.woff2`, and on Windows the registry can override types; the explicit extension map keeps results identical on every OS.
- The behavior table was checked with a prototype on `fstest.MapFS` (Go 1.24 standard library, same APIs as 1.27).
- Windows: `{{exeExt}}` gives `bin/microjira.exe` (checked with go-task v3.54.0; 032 starts that file). air uses the `[build.windows]` overrides and stops the old process with TASKKILL (no graceful shutdown in dev; the OS releases the `.lock`).
- Task treats environment variables as variables, so `requires: { vars: [MICROJIRA_PASSWORD] }` stops `dev:api` with "missing required variables" when the shell has none (checked with v3.54.0). Never echo the password.
- 003's Vite proxy uses `changeOrigin: false`, so the `Host` stays `localhost:5173` and 007's `CrossOriginProtection` sees same-origin requests in dev.
- In dev, `http://localhost:8080/` shows the stub on purpose: open `:5173`.
- If `go test ./...` lists packages under `web/node_modules`, 001's `ignore ./web/node_modules` directive is missing: stop and report.
- The 404 row of the file handler table narrows A-7 ("Other GET paths that match no file return `index.html`"; plan 005: fallback only for non-file paths), so a missing hashed asset never gets HTML with an immutable cache. Record it under Decisions in the Report.
- Do not add compression, ETags, a custom 404 page for assets, or caching for `index.html`.
