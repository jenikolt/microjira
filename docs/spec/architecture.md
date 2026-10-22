# microjira — architecture and conventions

Source of truth for technical decisions. Product behavior: `docs/spec/product.md`. Schema: `docs/spec/data-model.md`. API: `api/openapi.yaml`. Each section has an ID (`A-n`) that task files cite.

## A-1 Overview

```
 Browser (React SPA, Mantine)                 Telegram
        │  HTTP, cookie session                  ▲  long polling (getUpdates)
        ▼                                         │  sendMessage / editMessage
 ┌──────────────────────── microjira (one Go binary) ─────────────────────────┐
 │ net/http ServeMux                                                          │
 │  ├─ /api/v1/*  generated strict server (oapi-codegen) → handlers → store  │
 │  ├─ /healthz                                                               │
 │  └─ /*         embedded SPA (index.html fallback)                          │
 │ scheduler (30 s tick): Reminders, Digest, daily backup                     │
 │ telegram poller: /start linking, button callbacks                          │
 │ store: sqlc queries + database/sql → SQLite (modernc, WAL)                 │
 └──────────────────────────────┬─────────────────────────────────────────────┘
                                ▼
                <data dir>/microjira.db, attachments/, backups/, tmp/, .lock
```

## A-2 Toolchain and pinned versions

Pin exactly these versions. Do not upgrade inside a task unless the task says so.

| Area | Item | Version |
|---|---|---|
| Go | toolchain | go.mod `go 1.27.0`, `toolchain go1.27.2` (local Go 1.24 auto-downloads it via `GOTOOLCHAIN=auto`; needs network once) |
| Go | modernc.org/sqlite | v1.60.1 |
| Go | github.com/pressly/goose/v3 | v3.29.0 |
| Go | github.com/sqlc-dev/sqlc (tool) | v1.31.1 |
| Go | github.com/oapi-codegen/oapi-codegen/v2 (tool) | v2.8.0 |
| Go | github.com/oapi-codegen/runtime | v1.7.0 |
| Go | github.com/oapi-codegen/nethttp-middleware | v1.2.0 |
| Go | github.com/oapi-codegen/nullable | v1.2.0 |
| Go | github.com/getkin/kin-openapi (via embedded spec + validator) | v0.149.0 |
| Go | github.com/go-telegram/bot | v1.27.0 |
| Go | github.com/go-task/task/v3 (tool) | v3.54.0 |
| Go | github.com/air-verse/air (tool) | v1.67.4 |
| Go | github.com/golangci/golangci-lint/v2 (tool, separate modfile `tools/golangci-lint.mod`) | v2.14.0 |
| Go | golang.org/x/crypto (argon2) | v0.58.0 |
| Go | golang.org/x/image (webp DecodeConfig) | v0.47.0 |
| Go | github.com/google/go-cmp | v0.7.0 |
| Go | golang.org/x/sys (file lock on Windows) | the version `go mod tidy` resolves next to x/crypto v0.58.0 |
| Node | runtime | 24.21.0 (`web/.node-version`, `engines.node: ">=24.12 <25"`) |
| Node | package manager | npm (bundled with Node 24); `web/.npmrc` has `save-exact=true` and `engine-strict=true`; `package-lock.json` committed |
| Web | typescript | 6.0.3 (NOT 7.x: typescript-eslint/tooling needs the TS 6 API) |
| Web | react, react-dom | 19.3.0 |
| Web | @mantine/core, hooks, dates, notifications, modals, form, tiptap | 9.7.2 |
| Web | Tiptap packages (`@tiptap/*`) | 3.31.4, exact list in A-14 |
| Web | vite / @vitejs/plugin-react | 8.3.4 / 6.1.2 |
| Web | react-router | 8.4.0 |
| Web | @tanstack/react-query | 5.104.2 |
| Web | orval | 8.41.0 |
| Web | @dnd-kit/core / @dnd-kit/sortable / @dnd-kit/utilities | 6.3.1 / 10.0.0 / 3.2.2 (stable line; `@dnd-kit/react` 0.5.0 was rejected: pre-1.0 with an open React 19 StrictMode bug, dnd-kit #2116) |
| Web | motion | 13.5.1 (last release of the 13 line, 2026-10-02; peer `react ^18 \|\| ^19`; installed by task 041. Animates `transform` and `opacity` only, `backdrop-filter` stays static; use `LazyMotion` + `m`; brief §16 Motion) |
| Web | dayjs | 1.11.23 |
| Web | lucide-react | 1.55.0 |
| Web | @fontsource-variable/inter | 5.3.0 |
| Web | react-qr-code | 2.2.0 |
| Web | postcss / postcss-preset-mantine / postcss-simple-vars | 8.5.30 / 1.18.0 / 7.0.1 |
| Web | @types/react / @types/react-dom | 19.3.0 / 19.3.0 |
| Web | @biomejs/biome | 2.5.15 |
| Web | vitest | 5.0.4 |
| Web | @testing-library/react / dom / user-event / jest-dom | 16.3.3 / 10.4.2 / 14.6.7 / 7.0.1 |
| Web | jsdom | 30.1.2 |
| Web | msw | 3.0.3 |
| Web | @playwright/test | 1.64.0 (Chromium only) |
| Docker | build images | `node:24.21.0-bookworm-slim`, `golang:1.27.2-trixie` |
| Docker | runtime image | `gcr.io/distroless/static-debian13:nonroot` |

Go tools are declared with `go get -tool` and run with `go tool <name>`: task, air, sqlc and oapi-codegen live in the main `go.mod`. golangci-lint has a large dependency tree, so it lives in its own modfile, as its docs show: `go get -tool -modfile=tools/golangci-lint.mod github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0`, run as `go tool -modfile=tools/golangci-lint.mod golangci-lint run`. Upstream calls `go tool` installs "not guaranteed to work"; if it fails to build, stop and report (ambiguity protocol).

## A-3 Repository layout

```
/
├── AGENTS.md  CONTEXT.md  DESCRIPTION.md  README.md
├── go.mod  go.sum              module "microjira"; `ignore ./web/node_modules`
├── Taskfile.yml                all commands (A-4)
├── tools/golangci-lint.mod     separate modfile for the golangci-lint tool (+ .sum)
├── .golangci.yml  .gitattributes  .gitignore  .editorconfig
├── Dockerfile  .dockerignore  compose.example.yaml
├── api/
│   ├── openapi.yaml            OpenAPI 3.0.3, source of truth (ADR 0004)
│   └── oapi-codegen.yaml       codegen config
├── cmd/microjira/main.go       CLI: serve (default) | healthcheck | version | seed | backup
├── internal/
│   ├── apigen/                 GENERATED by oapi-codegen (do not edit)
│   ├── app/                    wiring: config → db → services → http server, scheduler, bot
│   ├── config/                 env parsing (A-5)
│   ├── clock/                  Clock interface + real and fake implementations
│   ├── db/                     open, pragmas, lock, migrate, snapshot
│   │   ├── migrations/         goose SQL files NNNNN_slug.sql (embedded)
│   │   ├── queries/            sqlc input *.sql
│   │   └── store/              GENERATED by sqlc (do not edit) + store.go (hand-written fallbacks)
│   ├── httpapi/                strict-server handler implementation, one file per resource
│   ├── auth/                   password fingerprint, sessions, middleware, login throttle
│   ├── security/               CSRF, CSP and security headers, trusted proxies
│   ├── tz/                     Owner time zone, deadline_at, local date helpers
│   ├── markdown/               checklist counting, attachment link removal, search text
│   ├── attachments/            storage under os.Root, sniffing, dimension check, sweep
│   ├── reminders/              planner + sender (A-10)
│   ├── telegram/               bot client, linking, callbacks, message rendering (A-11)
│   ├── backup/                 daily snapshot, tar archive
│   ├── seed/                   demo dataset (docs/spec/seed.md)
│   └── spa/                    SPA handler (fallback, cache headers)
├── web/
│   ├── embed.go  embed_stub.go Go package "web": //go:embed all:dist behind build tag `embedspa`
│   ├── package.json  package-lock.json  .npmrc  .node-version
│   ├── index.html  vite.config.ts  tsconfig.json  tsconfig.app.json  tsconfig.node.json
│   ├── postcss.config.cjs  biome.json  orval.config.ts  playwright.config.ts  vitest.config.ts
│   ├── e2e/                    Playwright specs + screenshots.spec.ts
│   └── src/
│       ├── main.tsx  App.tsx  router.tsx
│       ├── api/                fetcher.ts (orval mutator), errors.ts; gen/ = GENERATED by orval
│       ├── i18n/               ru.ts (dictionary), t.ts, plural.ts
│       ├── theme/              theme.ts (createTheme), global.css
│       ├── lib/                dates.ts, duration.ts, markdown.ts, hotkeys.ts
│       ├── components/         shared UI pieces
│       ├── features/           auth/ projects/ board/ task/ editor/ attachments/ time/ agenda/ archive/ timesheet/ settings/
│       └── test/               setup.ts, render.tsx, msw/ handlers
└── docs/  adr/  spec/  design/  tasks/
```

Rules:

- Generated directories (`internal/apigen`, `internal/db/store/*.sql.go`, `web/src/api/gen`) are committed and never edited by hand.
- `web/embed.go` has `//go:build embedspa` and `//go:embed all:dist`; `web/embed_stub.go` has `//go:build !embedspa` and exposes an empty FS. Production builds use `-tags embedspa,timetzdata`. Plain `go build ./...` and `go test ./...` work on a fresh clone without building the SPA.
- `.gitattributes`: `* text=auto eol=lf` plus binary rules for images. This machine has `core.autocrlf=true`.

## A-4 Commands

All commands run from the repo root through go-task: `go tool task <name>`. They work the same in PowerShell, Git Bash and Linux (Task uses its own shell interpreter). `make` is not used.

| Task | Does |
|---|---|
| `setup` | `go mod download`; `npm ci` in `web/`; `npx playwright install chromium` |
| `gen` | oapi-codegen, sqlc generate, orval |
| `gen:check` | snapshot the generated dirs (`internal/apigen`, `internal/db/store`, `web/src/api/gen`) into a temporary git index, run `gen`, fail if `gen` changed, added or removed a file there; works before the commit |
| `dev` | runs `dev:api` (air: rebuild + restart Go on :8080) and `dev:web` (Vite on :5173, proxy `/api` → :8080, `changeOrigin: false`) in parallel |
| `build` | `npm run build` in web, then `go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version=<git describe>" -o bin/microjira{{exeExt}} ./cmd/microjira` (`{{exeExt}}` is `.exe` on Windows) |
| `lint` | `go tool -modfile=tools/golangci-lint.mod golangci-lint run`; `npx biome ci .` in web; `npx tsc -b` in web; Cyrillic check (A-14.9) |
| `test` | `test:go` (`go test ./...`) and `test:web` (`npx vitest run`) |
| `test:go:one` | `go test {{.PKG}} -run '{{.RUN}}' -count=1` via `PKG` and `RUN` variables; `RUN` is quoted, so `RUN='TestA\|TestB'` works |
| `test:web:one` | `npx vitest run <file>` via `FILE` variable |
| `e2e` | `build`, then `npx playwright test` (starts `bin/microjira{{exeExt}}` on a temp data dir, seeds it) |
| `screenshots` | `build`, then `npx playwright test e2e/screenshots.spec.ts` → `web/e2e/__screens__/` |
| `verify` | `gen:check`, `lint`, `test`, `build` — the gate for every task |
| `docker` | `docker buildx build --platform linux/amd64,linux/arm64 -t microjira:dev .` |

`go test -race` is not used locally (no C compiler on the dev machine).

## A-5 Configuration, data directory, CLI

Environment variables (infrastructure and secrets only; everything else is in Settings, P-18):

| Variable | Default | Meaning |
|---|---|---|
| `MICROJIRA_DATA_DIR` | `./data` (Docker: `/data`) | data directory |
| `MICROJIRA_LISTEN_ADDR` | `:8080` | HTTP listen address |
| `MICROJIRA_PASSWORD` / `MICROJIRA_PASSWORD_FILE` | — (one is required) | Owner password; `_FILE` reads the file and trims one trailing newline |
| `MICROJIRA_TELEGRAM_TOKEN` / `MICROJIRA_TELEGRAM_TOKEN_FILE` | empty = Bot disabled | Bot token |
| `MICROJIRA_TELEGRAM_API_URL` | empty = official | custom Bot API server URL |
| `MICROJIRA_TRUSTED_PROXIES` | empty | comma-separated CIDRs whose `X-Forwarded-For` / `X-Forwarded-Proto` are trusted |
| `MICROJIRA_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `MICROJIRA_LOG_FORMAT` | `text` | `text` or `json` |
| `HTTPS_PROXY`, `NO_PROXY` | — | standard; used for Telegram calls |

Invalid values stop the start with one clear log line naming the variable.

Data directory: `microjira.db` (+ `-wal`, `-shm`), `attachments/<taskId>/<attachmentId>.<ext>`, `backups/`, `tmp/` (upload staging, same filesystem), `.lock`. All file access goes through one `os.Root` opened on the data directory.

CLI (`cmd/microjira`): `serve` (default when no argument), `healthcheck` (GET `http://127.0.0.1:<port>/healthz`, exit 0/1; used by Docker), `version`, `seed` (P-22), `backup --out <file.tar>` (P-21).

## A-6 Persistence

- Driver `modernc.org/sqlite`, driver name `sqlite`. DSN pragmas: `journal_mode(WAL)`, `foreign_keys(1)`, `busy_timeout(5000)`, `synchronous(NORMAL)`; `_txlock=immediate` so write transactions start with `BEGIN IMMEDIATE`.
- One `*sql.DB`; `SetMaxOpenConns(4)`.
- Queries: sqlc (`engine: sqlite`) from `internal/db/queries/*.sql` into `internal/db/store`. When sqlc cannot parse a query, write it by hand in `internal/db/store/store.go` with `database/sql`, in the same `Queries` style, and add a comment `// hand-written: sqlc cannot parse <reason>`.
- Migrations: goose v3 Provider (`goose.NewProvider(goose.DialectSQLite3, db, migrationsFS)`), embedded SQL, forward-only (no Down sections required), one transaction per file.
- Startup sequence: check that the data dir is writable (else exit 1 with a message that names the process UID and the compose `user:` fix) → take an exclusive lock on `.lock` (second process exits 1) → warn if the data dir is on NFS/CIFS → open DB → if the DB version > newest embedded migration: exit 1 «database is newer than this binary» → if migrations are pending: `VACUUM INTO backups/pre-migrate-<from>-<to>-<ts>.db` (keep 3), then migrate → ensure the settings row → password fingerprint check (A-8) → start scheduler and Telegram poller → listen.
- Shutdown on SIGINT/SIGTERM: stop accepting, drain up to 8 s, stop poller and scheduler, close DB.
- "Scheduler" means the background loops, not one shared type: each service owns its loop (`auth` session cleanup, daily; `reminders` engine, every 30 s; `backup` daily copy). `internal/app` starts each with the serve context and waits for all of them to return before the DB closes.
- Every multi-row change (moves, Final flag changes, Column delete, time zone change) runs in one transaction.

## A-7 HTTP API conventions

- Base path `/api/v1`. Contract: `api/openapi.yaml`, OpenAPI 3.0.3 (ADR 0004). Every operation has an `operationId` in lowerCamelCase; generated names derive from it.
- oapi-codegen config (`api/oapi-codegen.yaml`): `package: apigen`, `generate: {std-http-server: true, strict-server: true, models: true, embedded-spec: true}`, `compatibility: {always-prefix-enum-values: true}` (constants like `ReminderLeadHour1`, `PlacementAfter`); output `internal/apigen/apigen.gen.go`. Do not set `output-options.nullable-type`: nullable response fields generate as pointers (`nil` → `null`); the four PATCH fields that can be cleared (`TaskPatch.deadlineDate`, `deadlineTime`, `estimateMinutes`, `SettingsPatch.publicUrl`) carry `x-go-type: nullable.Nullable[T]` in the spec, so Go tells absent from `null` there.
- Request validation: `oapi-codegen/nethttp-middleware` against the embedded spec. Set `Options.AuthenticationFunc` to a no-op that returns nil (the session middleware does the real check; without it every cookie-secured operation fails with `ErrAuthenticationServiceMissing`). Register `openapi3filter.FileBodyDecoder` for `image/png`, `image/jpeg`, `image/gif`, `image/webp` (and `application/octet-stream`), or upload parts get 400 before the handler can answer 415.
- orval config (`web/orval.config.ts`): input `../api/openapi.yaml`; output `mode: 'tags-split'`, `target: 'src/api/gen/endpoints'`, `schemas: 'src/api/gen/model'`, `client: 'react-query'`, `httpClient: 'fetch'`, `baseUrl: { getBaseUrlFromSpecification: true }` (without it generated URLs lack `/api/v1`); `override.mutator: {path: 'src/api/fetcher.ts', name: 'customFetch'}`, `override.fetch.includeHttpResponseReturnType: false` (hooks return plain models), `override.query.version: 5`. The mutator signature is `customFetch<T>(url: string, options: RequestInit): Promise<T>`; it adds `credentials: 'same-origin'` and turns Problem responses into `ApiError`. `fetcher.ts` also exports the `ErrorType<E>` and `BodyType<B>` helper types that orval auto-imports.
- JSON: camelCase fields; ids are integers; timestamps are integers (Unix ms); local dates `YYYY-MM-DD`; local times `HH:mm`; durations are integer minutes.
- Lists always return `[]`, never `null`.
- PATCH is a merge: an absent field = unchanged; `null` = clear (only for nullable fields).
- Task PATCH requires `version`. If the request changes `title` or `description` and `version` is not the current one, the answer is 409 `version_conflict` with `currentVersion`. Other fields apply regardless of `version`. Every successful change returns the full Task with the new `version`.
- Moves send a placement, not an index: `{columnId, placement: "start" | "end" | "after", afterTaskId}` (`afterTaskId` required only for `after`); Columns use `{placement, afterColumnId}` and Projects `{placement, afterProjectId}`. An anchor outside the target scope gives 409 `anchor_not_found`; the client refetches.
- Errors: RFC 9457 `application/problem+json` with fields `type` (`about:blank`), `title` (English, for logs), `status`, `code` (stable machine code), optional `errors` (map field → field code), optional `currentVersion`, optional `retryAfterSeconds`. The client maps `code` to a Russian message from the dictionary; the server never sends UI text.
- Error codes: `validation_failed`, `unauthorized`, `invalid_password`, `too_many_attempts`, `not_found`, `version_conflict`, `anchor_not_found`, `name_taken`, `too_many_columns`, `last_column`, `column_not_empty`, `column_not_final`, `task_archived`, `task_not_completed`, `no_final_column`, `too_many_attachments`, `unsupported_media_type`, `payload_too_large`, `image_too_large`, `telegram_not_configured`, `telegram_not_linked`, `telegram_error`, `not_implemented` (501, only for operations whose task is not done yet), `internal`. Field codes: `required`, `too_long`, `invalid_format`, `out_of_range`, `in_future`, `duplicate`.
- Unknown `/api/*` paths return a JSON 404 Problem. Other GET paths that match no file return `index.html`.
- Caching: `index.html` `Cache-Control: no-cache`; hashed assets `public, max-age=31536000, immutable`; Attachments `private, max-age=31536000, immutable`; API responses `no-store`.

## A-8 Security

- Password: from `MICROJIRA_PASSWORD(_FILE)`. At start the server computes `argon2id(password, settings.password_salt, t=2, m=19 MiB, p=1, 32 bytes)`; if it differs from `settings.password_fingerprint`, it stores the new one and deletes all sessions. Login computes the same hash for the input and compares in constant time.
- Sessions: 32 random bytes, base64url, in cookie `mj_session_<instance_id>`; the DB stores only SHA-256. Cookie: `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age` 30 days; `Secure` only when the request is HTTPS (TLS, or `X-Forwarded-Proto: https` from a trusted proxy). Sliding expiry: `last_seen_at`/`expires_at` update at most once per hour. Expired sessions are deleted by the scheduler daily.
- Public endpoints: `POST /api/v1/auth/login`, `GET /healthz`, static SPA files. Everything else under `/api/v1` needs a session (401 `unauthorized`).
- Login throttle (in memory): 5 failures per client IP per 15 min and 30 failures globally per 15 min → 429 `too_many_attempts` with `Retry-After`. Client IP = remote address, or `X-Forwarded-For` only from trusted proxies.
- CSRF: wrap the whole mux in `http.CrossOriginProtection`; add the public URL origin with `AddTrustedOrigin` when set. Mutating requests that carry a body must be `application/json` (uploads: `multipart/form-data`), else 415 `unsupported_media_type`; mutating requests without a body (for example `completeTask`) carry no `Content-Type` and pass.
- Headers on every response: `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`. No HSTS. No CORS headers.
- Secrets (password, bot token, session tokens, linking codes) never appear in logs, errors or API responses. Telegram request URLs contain the token: never log them.
- The SPA must work on plain HTTP: no `crypto.randomUUID`, no `navigator.clipboard`, no other secure-context-only API.

## A-9 Time

- All code reads time through `clock.Clock` (`Now() time.Time`); tests use a fake clock. Never call `time.Now()` outside `internal/clock`.
- Never use `time.Local`. Load the Owner time zone with `time.LoadLocation(settings.time_zone)`; the binary embeds tzdata (`-tags timetzdata`). Until the time zone is set, use UTC.
- `deadline_at`: timed → the local date and time in the Owner time zone; date-only → 00:00 of the next local day. DST gap → `time.Date` normalization moves forward; DST overlap → the earlier moment.
- "Today" and Time entry dates are local dates in the Owner time zone. The client sends dates as `YYYY-MM-DD` strings; the server never reads the browser zone.

## A-10 Reminders engine

- `internal/reminders` runs one loop every 30 s (also once at start).
- Planner: for each Task with `deadline_time` set, not Completed, not Archived, not Muted, with notifications on and a Linked chat, compute the `before` moment (`deadline_at − lead`, if lead > 0) and the `due` moment (`deadline_at`). A moment is due when `moment ≤ now`. Skip a moment if `moment ≤ deadline_set_at` (P-16.2) or if a `reminder_log` row with its `dedupe_key` exists.
- Digest: due when local time ≥ `digest_time` and `settings.last_digest_date` ≠ today; content per P-16.2; empty → only `last_digest_date` is updated.
- Late handling: a due moment older than 15 min at planning time is not sent alone; all such moments found in one planning pass are sent as one `missed` message and each gets a `skipped` row. A Digest is skipped if its local date has passed.
- Sending: insert the `reminder_log` row (`sending`) first, then send, then set `sent` + `message_id`, or `failed` after 5 attempts. One sender goroutine; ≥ 1.1 s between sends; on 429 wait `retry_after`.
- Quiet hours: send with `disable_notification: true` when local time is inside the window (the window may cross midnight).
- Before sending, re-read the Task: if it became Completed, Archived, Muted or deleted, mark the row `skipped`.

## A-11 Telegram

- Library `github.com/go-telegram/bot` with long polling; `allowed_updates`: `message`, `callback_query`, `my_chat_member`. Bot username from `getMe` at start.
- Poller errors: 401 → state «Токен недействителен», back off 1 → 30 min; 409 (webhook set or a second poller) → log and back off; network errors → back off up to 1 min. Never crash.
- Linking (P-16.1): code = 24 random bytes base64url (32 chars); store only SHA-256 and expiry; `/start <code>` accepted only when `chat.type == "private"`.
- `my_chat_member` with status `kicked` → state `blocked`; `member` → `linked` again. Any 403 on send → `blocked`.
- Callbacks: `callback_data` = `v1:done:<taskId>` or `v1:postpone:<taskId>`. Always call `answerCallbackQuery` first (ignore its error if the query is too old), then apply, then edit the message (append the result line, remove the keyboard). Accept only `from.id == user_id` and `message.chat.id == chat_id`.
- Messages: `parse_mode: HTML`; escape `<`, `>`, `&` in all user text; link previews disabled; keep ≤ 4096 characters (Digest cuts sections with «и ещё N»).
- URL buttons use `<public URL>/tasks/<id>` or `<public URL>/`. If the public URL is not set, send no URL buttons. If Telegram answers 400 for the URL button, resend once without URL buttons and with the link in the text.
- Outgoing HTTP uses a client with `Proxy: http.ProxyFromEnvironment`; `MICROJIRA_TELEGRAM_API_URL` maps to the library's server URL option.

## A-12 Attachments (server)

- Upload: `multipart/form-data`, field `file`; body limit 10 MiB + 64 KiB. Stream to `tmp/`, sniff the first 512 bytes with `http.DetectContentType`; accept only PNG, JPEG, GIF, WebP. Read dimensions with `image.DecodeConfig` (register png, jpeg, gif and `golang.org/x/image/webp`); reject > 20 000 px per side or > 50 MP (`image_too_large`). Insert the row, then rename the file into `attachments/<taskId>/<id>.<ext>`.
- Serve `GET /api/v1/attachments/{id}` with the sniffed `Content-Type`, `Content-Disposition: inline; filename*=UTF-8''<name>`, `nosniff`, private immutable cache.
- Delete: in one transaction delete the row and rewrite the Task Description with `markdown.RemoveAttachmentImages(desc, id)` (bump `version`); after commit delete the file.
- Startup sweep: delete files under `attachments/` that have no row (older than 1 h); log rows without files.

## A-13 Server-side Markdown helpers (`internal/markdown`)

- `CountChecklist(md) (total, done int)`: counts lines matching `^\s*[-*+]\s+\[( |x|X)\](\s|$)` outside fenced code blocks.
- `RemoveAttachmentImages(md, id) string`: removes every image `![...](/api/v1/attachments/<id>)` (optional title) and the line if it becomes empty.
- `SearchText(title, desc) string`: first drop Markdown backslash escapes (a `\` before an ASCII punctuation character, which the editor writes for `_`, `*` and others) and decode the entities `&amp;`, `&lt;`, `&gt;`, `&quot;`, `&#39;`; then lower-case (`strings.ToLower`) and `ё`→`е`.
- Search query: lower-case and `ё`→`е` (no unescaping), escape `%`, `_` and `\`, then `search_text LIKE '%' || ? || '%' ESCAPE '\'`.

## A-14 Frontend

1. **Providers** (`main.tsx`): `MantineProvider` (theme from `theme/theme.ts`, `defaultColorScheme="auto"`). The CSP forbids inline scripts, so do not render `ColorSchemeScript`; put the same logic (read the Mantine color scheme from `localStorage`, resolve `auto` with `matchMedia`, set `data-mantine-color-scheme` on `<html>`) in `web/public/color-scheme.js` and load it with `<script src="/color-scheme.js"></script>` in the `<head>` of `index.html`. Then `DatesProvider` (locale `ru`, `firstDayOfWeek: 1`), `Notifications`, `ModalsProvider`, `QueryClientProvider` (retry: 2 for network errors, 0 for 4xx; `refetchOnWindowFocus: true`), `RouterProvider`.
2. **Routes** (`router.tsx`, React Router 8, imports from `react-router`): per P-19. A layout route checks the session (`GET /api/v1/auth/session`) and redirects to `/login?next=…` on 401. The Task modal reads `?task=` from any page.
3. **Data**: only orval-generated hooks and query keys. After a mutation, invalidate: Task change → its task, its Board, `agenda`, `projects` (badges); Time entry change → task's time entries, task, Board, `timesheet`; Attachment change → attachments, task, Board; archive/restore → Board, archive list, `agenda`; Column change → Board; settings change → settings, `agenda`. Optimistic updates only for drag & drop moves (`onMutate` reorders the Board cache, `onError` restores it and shows a notification, `onSettled` invalidates).
4. **i18n**: `i18n/ru.ts` exports a typed nested object; `t('board.addTask')` with params `{n}`; `plural(n, ['задача','задачи','задач'])` uses `Intl.PluralRules('ru')`. Error codes map to messages under `errors.*`.
5. **Dates**: dayjs with `utc`, `timezone`, `isoWeek`, `customParseFormat`, locale `ru`; every displayed date goes through `lib/dates.ts` with the Owner time zone from settings. Mantine date components use plain strings.
6. **Durations**: `lib/duration.ts` exports `parseDuration(input): number | null` (minutes, P-9 grammar) and `formatDuration(minutes): string` («2 ч 30 мин»). Fully unit-tested.
7. **Editor** (`features/editor`): Mantine `RichTextEditor` + Tiptap 3.31.4 + `@tiptap/markdown` 3.31.4.
   - Packages, all exactly 3.31.4: `@tiptap/core`, `@tiptap/pm`, `@tiptap/react`, `@tiptap/starter-kit`, `@tiptap/extension-link`, `@tiptap/extension-list` (TaskList, TaskItem), `@tiptap/extension-table` (TableKit), `@tiptap/extension-image`, `@tiptap/extensions` (Placeholder), `@tiptap/markdown`.
   - Setup: `StarterKit.configure({ link: false })` plus `Link` from `@mantine/tiptap`; TaskList registered through Mantine's `getTaskListExtension(TaskList)` with `TaskItem.configure({ nested: true })`; `useEditor({ shouldRerenderOnTransaction: true, contentType: 'markdown', content })`; read with `editor.getMarkdown()`; load with `editor.commands.setContent(md, { contentType: 'markdown' })`. Every node type the Markdown can contain must have its extension registered, or content is lost.
   - Images: `getUploadImageExtension(Image, { onImageUpload, onImageUploadError })` from `@mantine/tiptap`. `onImageUpload(file)` validates type and size, waits for a free slot (max 3 concurrent uploads), posts to `uploadAttachment`, and resolves to `{ src: attachment.url, alt: attachment.fileName }`. While uploading, Mantine shows the image dimmed with a spinner; it has no progress percentage. On failure Mantine removes the image and `onImageUploadError` shows the P-11 message.
   - Golden round-trip tests: `web/src/features/editor/__fixtures__/*.md` must survive parse → serialize unchanged, or match a committed `*.expected.md` where a normalization is accepted.
8. **Drag & drop**: `@dnd-kit/core` + `@dnd-kit/sortable` (multiple containers pattern) for Cards (within and across Columns), Column headers and sidebar Projects; `PointerSensor` with a 5 px activation distance and `KeyboardSensor` with `sortableKeyboardCoordinates` and `keyboardCodes: { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }` (Enter stays free for buttons and inputs); each draggable uses `setActivatorNodeRef` on its own drag surface so Space on a ⋯ button, a menu or the rename input never starts a drag; Column drag is off while a Column is being renamed; disabled below 48em and while a Board filter is active.
9. **Text rule**: no Cyrillic characters in `web/src/**/*.{ts,tsx}` except `web/src/i18n/**` and `*.test.tsx`; `task lint` checks this.
10. **Styling**: Mantine components and theme first; CSS Modules (`*.module.css`) only for Board, Column and Card layouts. Icons: `lucide-react` for every icon we place; Mantine components keep their built-in icons (chevrons, close buttons), except the RichTextEditor toolbar, whose controls get Lucide icons through their `icon` prop (brief §5). Font: `@fontsource-variable/inter`, CSS family `'Inter Variable'`, set in both `fontFamily` and `headings.fontFamily` (brief §3.1).
11. **Forms**: `@mantine/form` with plain validate functions; messages from the dictionary.

## A-15 Testing

- Go: stdlib `testing` + `httptest` through the real router; a real SQLite file in `t.TempDir()` with real migrations (no DB mocks); fake `clock.Clock`; a fake Telegram client interface; `go-cmp` for diffs. Close every DB, file and server in `t.Cleanup` (Windows cannot delete open files).
- Web: Vitest 5 + jsdom + Testing Library; `test/setup.ts` follows Mantine's Vitest guide (jest-dom, matchMedia, ResizeObserver, getComputedStyle, scrollIntoView mocks); `test/render.tsx` wraps in `MantineProvider env="test"` + `ModalsProvider` + `<Notifications />` + a fresh `QueryClient` (`retry: false`) + `MemoryRouter`; network mocked with MSW 3.
- Purpose: the suite is a regression net, not an acceptance oracle (AGENTS.md, Definition of Done). Acceptance proof comes from artifacts written before the code: `api/openapi.yaml` and its generated validator, the schema of `docs/spec/data-model.md` (real migrations and CHECK), the derived values of `docs/spec/seed.md`, the design frames, and the reviewer on a different model (or the Owner). A test written with the code pins a decision; it does not prove that the decision matches the spec. Where a response is checked, one helper validates the response body against the embedded spec (kin-openapi), not hand-written field asserts.
- e2e: Playwright 1.64, Chromium only, against the built binary on a fresh temp data dir after `microjira seed`; the server clock is real, seed dates are relative. Budget: one flow per seam that no lower layer reaches — the embedded SPA, the session cookie, drag & drop with real pointer events, a pasted image upload, a deep link. At most 6 smoke flows. No e2e for validation, error codes, sorting, permissions, edge cases or layout; the Go tests or the component tests prove them. A flow that fails twice in a row is deleted or made deterministic, never retried green. `e2e` stays out of `verify`, and the suite stays under 5 minutes.
- Screenshots: captures, not assertions. `e2e/screenshots.spec.ts` captures each frame listed in `docs/design/README.md`, only in the variants its Files column lists (viewport 1440×900 or 390×844, light or dark), and skips design-only rows; output goes to `web/e2e/__screens__/` (git-ignored). Dark variants run with Playwright `colorScheme: 'dark'` and the app theme on «Авто». Before the Settings frame, set the public URL through `updateSettings`; «Последняя копия» shows «нет» on a fresh Instance, an expected difference from the mockup. Frames that show a hover state (for example the Agenda row ⋯ of frame 11) hover the element before the capture. No pixel diff in v1.

## A-16 Build and Docker

- Dockerfile stages: `web` (`node:24.21.0-bookworm-slim`: `npm ci`, `npm run build`) → `build` (`golang:1.27.2-trixie`, `--platform=$BUILDPLATFORM`, `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -tags embedspa,timetzdata -trimpath`) → runtime `gcr.io/distroless/static-debian13:nonroot`, `EXPOSE 8080`, `VOLUME /data`, `ENV MICROJIRA_DATA_DIR=/data`, `HEALTHCHECK CMD ["/microjira","healthcheck"]`, `ENTRYPOINT ["/microjira"]`.
- `compose.example.yaml`: one service, port 8080, volume `./data:/data`, env vars, a commented `user: "1026:100"` example for NAS UIDs.
- Platforms: `linux/amd64`, `linux/arm64`.

## A-17 Logging

- `log/slog` to stdout; text or JSON per `MICROJIRA_LOG_FORMAT`.
- Access log per request: method, path (no query string), status, duration ms, request id (`X-Request-Id`, generated if absent).
- `GET /healthz`: `SELECT 1`, then 200 `{"status":"ok","version":"…"}` or 503. Telegram health is not part of it.
