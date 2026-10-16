# 007 — Password login, sessions and request hardening

## Context

P-17 requires a password for every Instance and 30-day sliding sessions; A-8 fixes the hashing, the cookie, the login throttle, CSRF, the security headers and the 415 rule for request bodies. Earlier tasks provide: 002 the `settings` row with `instance_id`, `password_salt` (16 random bytes) and a NULL `password_fingerprint`, plus `store.Queries.GetSettings`; 001 the password in config (`MICROJIRA_PASSWORD` / `_FILE`), `MICROJIRA_TRUSTED_PROXIES` parsed into `config.Config.TrustedProxies []netip.Prefix`, `clock.Clock` and the root middleware (request id, access log); 006 `internal/httpapi` (`WriteProblem`, `ErrUnauthorized`, `NewError`, `TooManyAttempts`), the stubs of `login`, `logout`, `logoutAll`, `getSession` in `internal/httpapi/stubs.go`, the `/api/v1/` handler, and the test harness `newTestAPI` with `testPassword`. This task adds migration `00002_sessions`, `internal/auth`, `internal/security`, the four operations and the middleware order. Later: 008 builds the `/login` page, the layout guard and «Выйти»; 009 calls `CSRF.SetPublicURL` when `updateSettings` changes `publicUrl`.

## Goal

Only a browser that logged in with the Owner password reaches `/api/v1`, on plain HTTP and behind an HTTPS proxy, with CSRF, brute-force and header protection per A-8.

## Dependencies

- 006 is `done` (and 001, 002 through it). Assumed facts:
  - `httpapi.WriteProblem(w, r, err)`, `httpapi.ErrUnauthorized`, `httpapi.NewError(status, code)`, `httpapi.TooManyAttempts(seconds)`; `httpapi.Deps{DB, Clock, Version}`; `app.NewHandler(app.HandlerDeps{Config, DB, Clock, Logger, Version}) http.Handler` in `internal/app/handler.go` (001, 002, 006), which builds `httpapi.New(httpapi.Deps{…})` and mounts it at `/api/v1/`; `app.Serve` in `internal/app/app.go` opens the data dir with `db.OpenDataDir`, defers `h.Close()` and calls `NewHandler` (002). `Serve`, `newTestHandler(t)` (`internal/app/handler_test.go`) and the 006 harness build the root handler only through `NewHandler`.
  - Harness `internal/httpapi/harness_test.go`: `newTestAPI(t) *testAPI` with fields `db *sql.DB`, `clock *clock.Fake`, `srv *httptest.Server`, `client *http.Client` (root handler, temp DB, fake clock at `2026-10-14T08:00:00Z`, cookie jar, config password `testPassword`); methods `do`, `doRaw`; helpers `readProblem`, `decodeJSON`.
  - 006 `problemFromValidation` already maps `password` errors (D5): missing or `""` → `required`, over 1024 → `too_long`.
  - 002: the settings row exists before the server starts; `GetSettings` returns `InstanceID`, `PasswordSalt`, `PasswordFingerprint` (nullable), `PublicUrl` (nullable).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration `00002_sessions`; sqlc queries for sessions and the password fingerprint.
- `internal/auth`: fingerprint and startup check, sessions (create, validate, slide, delete), cookie, middleware, login throttle, daily cleanup of expired sessions.
- `internal/security`: client IP and HTTPS detection with trusted proxies, CSRF with a replaceable trusted origin, security headers + CSP on every response, 415 for mutating requests whose body is not JSON or multipart.
- Operations `login`, `logout`, `logoutAll`, `getSession`; middleware order in `internal/app`; harness logs in by default.

## Out of scope

- `/login` page, layout guard, 401 redirect, sidebar «Выйти» — 008.
- `updateSettings` and refreshing the trusted origin when `publicUrl` changes — 009 (this task only provides `SetPublicURL` and loads the stored value at start).
- Any password change in the UI: the password lives only in the environment (P-18).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/db/migrations/00002_sessions.sql` | create | sessions table (verbatim DDL) |
| `internal/db/queries/sessions.sql` | create | session queries |
| `internal/db/queries/settings.sql` (002's settings query file) | modify | `UpdatePasswordFingerprint` |
| `internal/auth/password.go` | create | `Fingerprint` |
| `internal/auth/throttle.go` | create | `Throttle` |
| `internal/auth/service.go` | create | `Service`: startup check, password, sessions, cookies, cleanup |
| `internal/auth/middleware.go` | create | `Middleware`, `SessionFromContext` |
| `internal/auth/auth_test.go` | create | unit + DB tests, cleanup loop stop |
| `internal/security/client.go` | create | `TrustedProxies`, `ClientInfo`, `ClientFromContext` |
| `internal/security/security.go` | create | `Headers`, `RequireBodyMediaType`, `CSRF` |
| `internal/security/security_test.go` | create | unit tests |
| `internal/httpapi/auth.go` | create | the four handlers |
| `internal/httpapi/auth_test.go` | create | API tests |
| `internal/httpapi/stubs.go` | modify | delete `Login`, `Logout`, `LogoutAll`, `GetSession` |
| `internal/httpapi/server.go` | modify | `Deps.Auth *auth.Service`, `Deps.CSRF *security.CSRF` |
| `internal/httpapi/harness_test.go` | modify | `Services` from `app.NewServices` (Part A); log in by default; `newAnonTestAPI`, `newClient`, `instanceID` (Part C) |
| `internal/app/services.go` | create | `Services`, `NewServices` |
| `internal/app/handler.go` | modify | `HandlerDeps.Services`; middleware order (Part A), `auth.Middleware` and `httpapi.Deps.Auth`/`CSRF` (Part C) |
| `internal/app/app.go` | modify | `NewServices` at start (Part A); cleanup loop + WaitGroup before the DB closes (Part C) |
| `internal/app/handler_test.go` | modify | `newTestHandler` (and every other `NewHandler(` call in `internal/app/*_test.go`) passes `Services` from `NewServices` (Part A) |
| `go.mod`, `go.sum` | modify | `golang.org/x/crypto` |

Generated (do not edit): `internal/db/store/sessions.sql.go`, `internal/db/store/settings.sql.go`, `internal/db/store/models.go` (sqlc).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/LoginRequest`, `SessionStatus`, `Problem`; headers `SetSessionCookie`, `ClearSessionCookie`.

- `login` — `POST /api/v1/auth/login` (P-17, A-8), public. Order in the handler: (1) `client := security.ClientFromContext(ctx)`; (2) `Throttle.Blocked(client.IP)` → 429 `too_many_attempts` via `httpapi.TooManyAttempts(seconds)` (`Retry-After` header and `retryAfterSeconds`); (3) wrong password → `Throttle.Fail(client.IP)`, `slog.WarnContext(ctx, "login failed", "ip", client.IP.String())`, 401 `invalid_password`; (4) right password → new session, 204 with `Set-Cookie`. Missing or empty `password` → 400 `errors.password = required`, longer than 1024 → `too_long` (006 validator); a 400 is not a failure.
- `logout` — `POST /api/v1/auth/logout` (P-17, P-19): delete the current session (from the context), 204 with the clear cookie.
- `logoutAll` — `POST /api/v1/auth/logout-all` (P-17, P-18): delete every session, 204 with the clear cookie.
- `getSession` — `GET /api/v1/auth/session` (P-17): 200 `{"authenticated":true}`.
- All four: 500 `internal` on a DB error. Every other `/api/v1` request without a valid session → 401 `unauthorized` (also unknown paths and invalid bodies: the session check runs before the validator).

Cookies (`Service.SessionCookie(token string, https bool) *http.Cookie`, `Service.ClearCookie(https bool) *http.Cookie`), name `mj_session_<instance_id>`, `Path=/`, `HttpOnly`, `SameSite=Lax`, `Secure` only when `https`:

- session: value = token, `MaxAge: 2592000` → `mj_session_<id>=<token>; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax` (HTTPS: `…; HttpOnly; Secure; SameSite=Lax`);
- clear: value `""`, `MaxAge: -1` (Go writes `Max-Age=0`) → `mj_session_<id>=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax`.
- Handlers return `apigen.Login204Response{Headers: apigen.Login204ResponseHeaders{SetCookie: c.String()}}` (same shape for `Logout204Response`, `LogoutAll204Response`).

Sessions (A-8, times in Unix ms from `clock.Clock`):

- Token: 32 bytes from `crypto/rand`, cookie value `base64.RawURLEncoding` (43 characters); the DB stores `sha256.Sum256(raw 32 bytes)`. Insert `created_at = last_seen_at = now`, `expires_at = now + 2 592 000 000`.
- `Middleware(svc *Service, deny func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler`: `POST /api/v1/auth/login` passes untouched; otherwise read the cookie; missing, not base64url, not 32 bytes, unknown hash, or `expires_at <= now` → `deny`. If `now − last_seen_at ≥ 3 600 000` → `TouchSession(now, now + 2 592 000 000)` and `http.SetCookie(w, SessionCookie(token, client.HTTPS))`. Store `Session{ID int64}` in the context (`SessionFromContext(ctx) (Session, bool)`).
- Fingerprint (`password.go`): `Fingerprint(password string, salt []byte) []byte` = `argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)`; stored as `base64.StdEncoding`.
- `auth.New(ctx, q *store.Queries, db *sql.DB, clk clock.Clock, password string, logger *slog.Logger) (*Service, error)`: read settings; compute the fingerprint; if the stored one is NULL or different, in one transaction `UpdatePasswordFingerprint(new, now)` and `DeleteAllSessions`, and log at info `"password changed: all sessions ended"` only when a fingerprint existed before. Keep the fingerprint bytes and the cookie name in the `Service`.
- `Service.CheckPassword(p string) bool`: `subtle.ConstantTimeCompare(Fingerprint(p, salt), stored) == 1`.
- `Service.CleanupExpired(ctx) (int64, error)` runs `DeleteExpiredSessions(now)`; `Service.RunCleanup(ctx)` calls it at start and then every 24 h (`time.NewTicker`) until `ctx` ends, then returns (A-8: daily); errors are logged, never fatal.

Throttle (`throttle.go`, A-8; in memory, mutex, `clock.Clock`): window 15 min; a failure counts while `ts > now − 15 min`.

- `Blocked(ip netip.Addr) (retryAfterSeconds int32, blocked bool)`: blocked when the IP has ≥ 5 failures in the window or all IPs together have ≥ 30. Wait = (oldest counted failure of the hit limit) + 15 min − now; with both limits hit, the larger; seconds rounded up, at least 1.
- `Fail(ip netip.Addr)` records `now` for the IP and globally. A blocked attempt is not a failure; a success clears nothing. Prune old entries on every call.

`internal/security`:

- `NewTrustedProxies(p []netip.Prefix) TrustedProxies`, fed from `cfg.TrustedProxies` (001 already parses and validates `MICROJIRA_TRUSTED_PROXIES`; no second parser). `(TrustedProxies) Contains(netip.Addr) bool` (unmap IPv4-in-IPv6 first).
- `ClientInfo(t TrustedProxies) func(http.Handler) http.Handler` stores `Client{IP netip.Addr; HTTPS bool}` (`ClientFromContext(ctx) Client`). Peer = `netip.ParseAddrPort(r.RemoteAddr)` (unmapped; on error the zero `Addr`). Peer not trusted → IP = peer, HTTPS = `r.TLS != nil`. Peer trusted → walk all `X-Forwarded-For` entries right to left: the first entry not in `t` is the IP; all trusted → the left-most; an unparseable entry → the peer; HTTPS = `r.TLS != nil` or the first value of `X-Forwarded-Proto` equals `https` (case-insensitive).
- `Headers(next)`: on every response `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`. No HSTS, no CORS headers.
- `RequireBodyMediaType(deny func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler`: for `POST`, `PUT`, `PATCH`, `DELETE` with `r.ContentLength != 0` (−1 = unknown length counts as a body): the media type from `mime.ParseMediaType` must be `application/json` or `multipart/form-data`, else `deny`. Requests without a body pass with or without `Content-Type`.
- `NewCSRF() *CSRF` with `current atomic.Pointer[http.CrossOriginProtection]`; `SetPublicURL(publicURL string) error` builds a new `http.NewCrossOriginProtection()`, and for a non-empty URL adds `scheme + "://" + host` via `AddTrustedOrigin`, then swaps it in (the stdlib type cannot remove an origin, so it is replaced). `Handler(next)`: `if err := c.current.Load().Check(r); err != nil { http.Error(w, err.Error(), http.StatusForbidden); return }`.

Middleware order in `internal/app` (outermost first): 001 request id + access log → `security.Headers` → `security.ClientInfo(proxies)` → `csrf.Handler` → mux. Mux `/api/v1/` → `security.RequireBodyMediaType(unsupported)` → `auth.Middleware(svc, unauthorized)` → 006 handler, with `unauthorized = func(w, r) { httpapi.WriteProblem(w, r, httpapi.ErrUnauthorized) }` and `unsupported` writing `httpapi.NewError(415, apigen.ErrorCodeUnsupportedMediaType)`.

`internal/app/services.go`: `type Services struct { Auth *auth.Service; CSRF *security.CSRF; Proxies security.TrustedProxies }` and `NewServices(ctx context.Context, cfg config.Config, db *sql.DB, clk clock.Clock, logger *slog.Logger) (Services, error)`: `security.NewTrustedProxies(cfg.TrustedProxies)`, `auth.New` (fingerprint check), `NewCSRF()` + `SetPublicURL(settings.PublicUrl or "")`.

How the root handler gets the services: `HandlerDeps` gets the field `Services Services`. `Serve` calls `NewServices(ctx, cfg, h.DB, clock.Real{}, logger)` and passes the result in `HandlerDeps`; `NewHandler` builds `httpapi.New(httpapi.Deps{DB, Clock, Version, Auth: d.Services.Auth, CSRF: d.Services.CSRF})` and the middleware from `d.Services` (`ClientInfo(d.Services.Proxies)`, `d.Services.CSRF.Handler`, `auth.Middleware(d.Services.Auth, …)`). Tests build the services the same way: `newTestHandler(t)` calls `NewServices` on its test DB, and the harness `newTestAPIWith` calls `app.NewServices` (config password `testPassword`, `DataDir` = its temp dir, its fake clock), then `app.NewHandler`. Later tasks (017, 024, 027) add fields to `Services` only; `HandlerDeps` keeps one `Services` field.

`serve` order (A-6): `db.OpenDataDir` (002) → `NewServices` → start `svc.Auth.RunCleanup(ctx)` in a goroutine tracked by a `sync.WaitGroup` in `Serve` → `NewHandler` → listen. Shutdown: stop the server (001 drain), cancel ctx, `wg.Wait()`, then close the DB (D8, A-6), so cleanup never queries a closed DB. 025 and 027 add their loops to the same WaitGroup. `httpapi.Deps` gets `Auth` and `CSRF` (009 uses `CSRF`).

### Database

`internal/db/migrations/00002_sessions.sql` (goose annotation, then verbatim DDL from data-model.md; renumber per data-model.md "Migration order" if `00002` is taken):

```sql
-- +goose Up
CREATE TABLE sessions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  token_hash   BLOB    NOT NULL UNIQUE,   -- SHA-256 of the 32-byte random token
  created_at   INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,          -- updated at most once per hour
  expires_at   INTEGER NOT NULL           -- last_seen_at + 30 days
);
```

`internal/db/queries/sessions.sql`:

```sql
-- name: InsertSession :exec
INSERT INTO sessions (token_hash, created_at, last_seen_at, expires_at) VALUES (?, ?, ?, ?);

-- name: GetSessionByTokenHash :one
SELECT * FROM sessions WHERE token_hash = ?;

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = ?, expires_at = ? WHERE id = ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = ?;

-- name: DeleteAllSessions :exec
DELETE FROM sessions;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= ?;
```

Add to the settings query file: `-- name: UpdatePasswordFingerprint :exec` / `UPDATE settings SET password_fingerprint = ?, updated_at = ? WHERE id = 1;`.

### UI

None.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — request hardening | 1–5 | AC-9, AC-10, AC-11, AC-12 | 8 (`client.go`, `security.go`, `security_test.go`, `internal/app/services.go`, `internal/app/handler.go`, `internal/app/app.go`, `internal/app/handler_test.go`, `internal/httpapi/harness_test.go`) |
| B — auth package | 6–12 | AC-6, AC-7, AC-8 | 8 (migration, `sessions.sql`, settings query file, `password.go`, `throttle.go`, `service.go`, `middleware.go`, `auth_test.go`) |
| C — login API and wiring | 13–19 | AC-1, AC-2, AC-3, AC-4, AC-5, AC-13 | 8 (`server.go`, `stubs.go`, `httpapi/auth.go`, `httpapi/auth_test.go`, `harness_test.go`, `services.go`, `internal/app/handler.go`, `internal/app/app.go`) |

- After A: every response carries the A-8 headers; client IP and HTTPS come from `ClientInfo`; CSRF guards every unsafe request; `/api/v1` answers 415 to a body that is not JSON or multipart. No session check yet. `go tool task verify` is green.
- After B: `internal/auth` (fingerprint, sessions, cookies, throttle, middleware, cleanup loop) is built and tested, not yet wired. Migration `00002_sessions` runs. `go tool task verify` is green.
- After C: `/api/v1` needs a session except `login`; the four auth operations work; the cleanup loop runs and `serve` waits for it before the DB closes; the harness logs in. `go tool task verify` is green.

## Steps

Part A — request hardening

1. Create `internal/security/client.go` (`TrustedProxies`, `NewTrustedProxies`, `Contains`, `Client`, `ClientInfo`, `ClientFromContext`).
2. Create `internal/security/security.go` (`Headers`, `RequireBodyMediaType`, `CSRF`, `NewCSRF`, `SetPublicURL`, `Handler`).
3. Create `internal/security/security_test.go` with `TestClientInfo`, `TestCSRF`, `TestRequireBodyMediaType`, `TestHeaders` (AC-9 to AC-12); run Verify line 1.
4. Create `internal/app/services.go` with `Services{CSRF, Proxies}` and `NewServices` (`security.NewTrustedProxies(cfg.TrustedProxies)`; `NewCSRF()` + `SetPublicURL(stored publicUrl or "")`). In `internal/app/handler.go`, add `Services Services` to `HandlerDeps` and, in `NewHandler`, wire `security.Headers` → `security.ClientInfo(d.Services.Proxies)` → `d.Services.CSRF.Handler` → mux, and mux `/api/v1/` → `security.RequireBodyMediaType(unsupported)` → 006 handler (Contracts → middleware order, without `auth.Middleware`). In `internal/app/app.go`, `Serve` calls `NewServices(ctx, cfg, h.DB, clock.Real{}, logger)` after `db.OpenDataDir` and passes it in `HandlerDeps`; an error is returned wrapped (`services: %w`), so `runServe` logs it once and exits 1. In `internal/app/handler_test.go`, `newTestHandler` passes `Services` from `NewServices` on its test DB; run `git grep -n "NewHandler(" -- "internal/app/*_test.go"` and do the same for every other call. In `internal/httpapi/harness_test.go`, `newTestAPI` calls `app.NewServices` (its config, DB and fake clock) and passes the result to `app.NewHandler`.
5. Run `go tool task verify` (the 006 tests stay green: they send JSON bodies and no `Origin`). Commit Part A.

Part B — auth package

6. From the repo root run `go get golang.org/x/crypto@v0.58.0`. Run `go mod tidy` only after Step 9 imports `argon2`, then check that `go.mod` still pins x/crypto v0.58.0.
7. Create `internal/db/migrations/00002_sessions.sql` with the block in Contracts → Database.
8. Create `internal/db/queries/sessions.sql`; add `UpdatePasswordFingerprint` to the settings query file; run `go tool task gen`.
9. Create `internal/auth/password.go` and `internal/auth/throttle.go`.
10. Create `internal/auth/service.go` (`New`, `CheckPassword`, `CreateSession(ctx) (token string, err error)`, `Validate(ctx, cookieValue) (Session, needsTouch bool, err error)`, `Touch`, `DeleteSession`, `DeleteAll`, `SessionCookie`, `ClearCookie`, `CookieName`, `CleanupExpired`, `RunCleanup`, `Throttle()`).
11. Create `internal/auth/middleware.go`.
12. Create `internal/auth/auth_test.go` with `TestFingerprintChangeWipesSessions`, `TestThrottle`, `TestSessionCookie`, `TestCleanupExpired` and `TestRunCleanupStopsOnCancel` (`RunCleanup` returns after its ctx is cancelled) (open and migrate a DB in `t.TempDir()` with 002's function; ensure the settings row as 002 does); run Verify line 2, then `go tool task verify`. Commit Part B.

Part C — login API and wiring

13. In `internal/httpapi/server.go`, add `Auth` and `CSRF` to `Deps` and keep them in `Server`.
14. Delete `Login`, `Logout`, `LogoutAll`, `GetSession` from `internal/httpapi/stubs.go`.
15. Create `internal/httpapi/auth.go` with the four handlers (strict signatures from `internal/apigen`).
16. In `internal/app/services.go`, add `Auth` (`auth.New`: fingerprint check). In `NewHandler` (`internal/app/handler.go`), pass `Auth: d.Services.Auth, CSRF: d.Services.CSRF` in `httpapi.Deps` and put `auth.Middleware(d.Services.Auth, unauthorized)` between `RequireBodyMediaType` and the 006 handler; in `Serve` (`internal/app/app.go`), start `svc.Auth.RunCleanup(ctx)` in a goroutine tracked by a `sync.WaitGroup`; on shutdown stop the server, cancel ctx, `wg.Wait()`, then close the DB (D8). A `NewServices` error never prints the password.
17. In `internal/httpapi/harness_test.go`, split construction into `newTestAPIWith(t, login bool)` (it calls `app.NewServices` with config password `testPassword`, `DataDir` = its temp dir and its fake clock, then `app.NewHandler`): `newTestAPI(t)` logs in (POST `/api/v1/auth/login` with `testPassword`, expects 204) and `newAnonTestAPI(t)` does not; add `(a *testAPI) newClient(t) *http.Client` (fresh cookie jar, logged in) for multi-session tests; add the field `instanceID string` (the settings `instance_id`).
18. Create `internal/httpapi/auth_test.go` with the tests of AC-1 to AC-5 and AC-13.
19. Run Verify lines 3–8, then `go tool task verify`; write the Report. Commit Part C.

## Acceptance criteria

- AC-1: the right password → 204 with `Set-Cookie: mj_session_<instance_id>=<43 chars>; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax`, one `sessions` row whose `token_hash` is the SHA-256 of the decoded token; `getSession` then answers 200 `{"authenticated":true}`. A wrong password → 401 `invalid_password` and no cookie; an empty password → 400 `errors.password = required`. Proof: `internal/httpapi/auth_test.go` `TestLogin/success_sets_cookie`, `/wrong_password`, `/empty_password`.
- AC-2: five wrong passwords one minute apart from one IP, then a sixth attempt (even with the right password) at minute 5 → 429 `too_many_attempts`, `Retry-After: 600`, `retryAfterSeconds: 600`; at minute 15 the right password → 204. Proof: `TestLogin/throttled_per_ip`.
- AC-3: without a session `GET /api/v1/meta`, `POST /api/v1/projects` with `{}` and `GET /api/v1/nope` → 401 `unauthorized` Problems. Proof: `TestSessionRequired`.
- AC-4: 59 min after login a request gets 200 and no `Set-Cookie`, `last_seen_at` unchanged; at 61 min it gets `Set-Cookie` with `Max-Age=2592000` and `last_seen_at`/`expires_at` move to now / now + 30 days; 30 days after the last touch → 401. Proof: `TestSessionSliding`, `TestSessionExpiry`.
- AC-5: `logout` → 204 with `Set-Cookie: mj_session_<instance_id>=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax`, the row is gone and the old cookie gets 401; `logoutAll` from one of two sessions → both get 401 and `sessions` is empty. Proof: `TestLogout`, `TestLogoutAll`.
- AC-6: `auth.New` with password A stores a fingerprint; a session created after it survives a second `auth.New` with A and is deleted by `auth.New` with B, which also stores B's fingerprint. Proof: `internal/auth/auth_test.go` `TestFingerprintChangeWipesSessions`.
- AC-7: `Throttle`: per-IP limit 5, global limit 30 across 6 IPs, wait rounded up (599.2 s → 600), failures older than 15 min ignored. Proof: `TestThrottle`.
- AC-8: `SessionCookie(token, true)` contains `; Secure;`, `SessionCookie(token, false)` does not; `CleanupExpired` deletes only rows with `expires_at <= now`; `RunCleanup` returns after its ctx is cancelled. Proof: `TestSessionCookie`, `TestCleanupExpired`, `TestRunCleanupStopsOnCancel`.
- AC-9: `ClientInfo`: an untrusted peer ignores `X-Forwarded-For` and `X-Forwarded-Proto`; peer `10.0.0.2` in trusted `10.0.0.0/8` with `X-Forwarded-For: 203.0.113.7, 10.0.0.5` → IP `203.0.113.7`, and with `X-Forwarded-Proto: https` → `HTTPS` true (bad CIDRs are 001's AC-3). Proof: `internal/security/security_test.go` `TestClientInfo`.
- AC-10: CSRF: a POST with `Origin: http://evil.example` (Host `192.168.1.10:8080`) → 403; with `Sec-Fetch-Site: cross-site` → 403; with `Origin: http://192.168.1.10:8080` → passes; a GET with a foreign Origin → passes; after `SetPublicURL("http://nas.local:8080")` `Origin: http://nas.local:8080` passes, and after `SetPublicURL("")` it gets 403 again. Proof: `TestCSRF`.
- AC-11: `RequireBodyMediaType`: `text/plain` body → deny; `application/json; charset=utf-8` and `multipart/form-data; boundary=x` → pass; POST with no body and no `Content-Type` → pass; GET → pass. Proof: `TestRequireBodyMediaType`.
- AC-12: `Headers` sets the three A-8 headers with the exact CSP string and no `Strict-Transport-Security`. Proof: `TestHeaders`.
- AC-13: through the router: `POST /api/v1/projects` with `Content-Type: text/plain` and a session → 415 `unsupported_media_type`; a logged-in POST with `Origin: http://evil.example` → 403 and the session still works; `GET /healthz` and `GET /api/v1/meta` carry the CSP header. Proof: `internal/httpapi/auth_test.go` `TestRequestHardening`.

## Verify

```
go tool task test:go:one PKG=./internal/security RUN=.
go tool task test:go:one PKG=./internal/auth RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN=TestLogin
go tool task test:go:one PKG=./internal/httpapi RUN=TestSession
go tool task test:go:one PKG=./internal/httpapi RUN=TestLogout
go tool task test:go:one PKG=./internal/httpapi RUN=TestRequestHardening
go tool task test:go:one PKG=./internal/httpapi RUN=.
go tool task gen:check
go tool task verify
```

Part A: line 1, then `go tool task verify`. Part B: line 2, then `go tool task verify`. Part C: lines 3–9.

## Definition of Done

Global DoD in AGENTS.md, plus:

- `login`, `logout`, `logoutAll`, `getSession` no longer return 501; every 006 test still passes with the logged-in harness.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- No password, token, cookie value or `Cookie` header in any log line or error message (A-8).

## Notes for the worker

- The task is about 19 hand-written files and 1 300 lines, so it runs in the three Parts above, one commit each, without asking (D1).
- `RunCleanup` must return when ctx ends: `serve` waits for it (D8). Do not build a shared scheduler type; 025 and 027 own their loops.
- Conflict resolved by the spec: the task plan says "hourly cleanup of expired sessions"; A-8 says daily. Daily it is; record it under Decisions.
- Go `http.Cookie`: `MaxAge: -1` writes `Max-Age=0`; `MaxAge: 0` writes no Max-Age at all. `Cookie.String()` writes the attributes in the order `Path`, `Max-Age`, `HttpOnly`, `Secure`, `SameSite`, as the contract headers show.
- `argon2.IDKey` takes memory in KiB: 19 MiB = 19456. One hash takes tens of milliseconds; the harness hashes twice per test (start + login).
- `http.CrossOriginProtection` (Go 1.25+): safe methods always pass; requests with neither `Sec-Fetch-Site` nor `Origin` pass (so the Go test client passes); on a plain-HTTP LAN address browsers send no `Sec-Fetch-Site`, so the Origin-vs-Host check decides (ADR 0005). `AddTrustedOrigin` rejects anything but `scheme://host[:port]`.
- The contract has no 403 code: keep the stdlib text body for CSRF rejections; inventing an `ErrorCode` would change the contract (ask instead).
- The session check runs before the 006 validator, so an anonymous request never learns validation details; `login` stays reachable because the middleware lets exactly `POST /api/v1/auth/login` through.
- Strict handlers get only `ctx`: client IP and HTTPS come from `security.ClientFromContext(ctx)`, the session from `auth.SessionFromContext(ctx)`.
- `time.NewTicker` is fine for the cleanup loop; "now" always comes from `clock.Clock` (A-9).
- Close every DB and server in `t.Cleanup` (Windows). Do not build any UI, settings endpoint or Telegram code here.

## Report

### What changed

Login, sessions and request hardening per A-8, in the three Parts of this file.

**Part A — request hardening** (`f1e4e82`)

- `internal/security/client.go`: `TrustedProxies`/`NewTrustedProxies`/`Contains` (IPv4-in-IPv6 unmapped first), `Client{IP, HTTPS}`, `ClientInfo`, `ClientFromContext`. Peer from `netip.ParseAddrPort(r.RemoteAddr)`; an untrusted peer ignores `X-Forwarded-For`/`X-Forwarded-Proto`; a trusted peer walks `X-Forwarded-For` right to left (first untrusted hop, all-trusted → left-most, unparseable → peer) and takes HTTPS from `r.TLS` or `X-Forwarded-Proto`.
- `internal/security/security.go`: `Headers` (exact A-8 CSP, `X-Content-Type-Options`, `Referrer-Policy`; no HSTS, no CORS), `RequireBodyMediaType` (POST/PUT/PATCH/DELETE with `ContentLength != 0`, `-1` counts as a body, only `application/json` and `multipart/form-data` pass), `CSRF`/`NewCSRF`/`SetPublicURL`/`Handler` over `http.CrossOriginProtection` with an `atomic.Pointer` swap.
- `internal/app/services.go`: `Services{CSRF, Proxies}` and `NewServices` (settings `publicUrl` → `CSRF.SetPublicURL`).
- `internal/app/handler.go`: `HandlerDeps.Services`; middleware order request log → `Headers` → `ClientInfo` → `CSRF.Handler` → mux; `/api/v1/` → `RequireBodyMediaType` → 006 handler; `unsupportedMediaType` writes the 415 Problem.
- `internal/app/app.go`: `Serve` calls `NewServices` after `OpenDataDir` and wraps the error as `services: %w`.
- `internal/app/handler_test.go`, `internal/app/healthz_db_test.go`, `internal/httpapi/harness_test.go`: build `Services` from `NewServices` and pass them in `HandlerDeps`.

**Part B — auth package** (`3cbcc75`)

- `internal/db/migrations/00002_sessions.sql` (verbatim data-model DDL), `internal/db/queries/sessions.sql`, `UpdatePasswordFingerprint` in `internal/db/queries/settings.sql`; `go tool task gen` wrote `internal/db/store/sessions.sql.go`, `settings.sql.go` and `models.go` (`store.Session`). `golang.org/x/crypto` moved from indirect to direct, still pinned v0.58.0.
- `internal/auth/password.go`: `Fingerprint` (argon2id t=2, m=19 MiB, p=1, 32 bytes) and the token helpers (32 random bytes, base64url, SHA-256 in the DB).
- `internal/auth/throttle.go`: `Throttle` (5 failures per IP and 30 globally per 15-minute window, wait from the oldest counted failure of the hit limit, larger wait when both are hit, rounded up to at least one second, pruning on every call).
- `internal/auth/service.go`: `New` (fingerprint check, one transaction for a changed fingerprint that also ends every session, info log `"password changed: all sessions ended"` only when one existed), `CheckPassword` (constant time), `CreateSession`, `Validate`, `Touch`, `DeleteSession`, `DeleteAll`, `SessionCookie`, `ClearCookie`, `CookieName`, `CleanupExpired`, `RunCleanup`, `Throttle`.
- `internal/auth/middleware.go`: `Middleware`, `SessionFromContext`; `POST /api/v1/auth/login` passes, everything else needs a cookie; a session older than one hour slides and gets the refreshed cookie.
- `internal/auth/auth_test.go`: AC-6, AC-7, AC-8.
- `internal/db/startup_test.go` (002): made the migration-horizon assertions version-independent (see Decisions).

**Part C — login API and wiring** (this commit)

- `internal/httpapi/server.go`: `Deps.Auth`/`Deps.CSRF`, kept on `Server`.
- `internal/httpapi/auth.go`: `Login` (throttle → password → session → 204 with `Set-Cookie`), `Logout`, `LogoutAll`, `GetSession`, plus the shared 500-internal helper.
- `internal/httpapi/stubs.go`: the four stubs deleted.
- `internal/app/services.go`: `Services.Auth` from `auth.New`; `internal/app/handler.go`: `httpapi.Deps{Auth, CSRF}` and `auth.Middleware(d.Services.Auth, unauthorized)` between `RequireBodyMediaType` and the 006 handler; `internal/app/app.go`: `svc.Auth.RunCleanup` in a goroutine on a `WaitGroup` that `Serve` stops and waits for before the deferred database close.
- `internal/httpapi/harness_test.go`: `newTestAPIWith(t, login bool)`, `newTestAPI` (logged in), `newAnonTestAPI`, `newClient`, `use(client)`, `instanceID`, `doWith`.
- `internal/httpapi/auth_test.go`: AC-1 to AC-5 and AC-13.

### Decisions

- **D8 shutdown order**: `Serve` derives `loopCtx` from the serve context, starts `RunCleanup` in a `WaitGroup`-tracked goroutine, and a deferred function stops the loops and waits for them; it is registered after the database-close defer, so it runs first on every path (including a failed `net.Listen` and a failed `NewServices`). 025 and 027 add their loops to the same `WaitGroup` (outside the `defer` closure, to keep the order readable).
- **Cleanup interval**: daily (`24 * time.Hour`), not hourly — A-8 wins over the task plan wording, as the task file already noted.
- **Database error inside the session middleware**: `deny func(http.ResponseWriter, *http.Request)` has no channel for a 500, so the middleware logs the failure at error level and denies like a missing session (401). The four auth handlers answer 500 `internal` on their own database errors, which is what the contract asks for. Recorded as a follow-up below.
- **Invalid cookie representation**: `Validate` returns the zero `Session` (`ID == 0`) for a cookie it does not accept, because the contract's signature has no `ok` flag; the middleware tests `session.ID == 0`.
- **Token helpers**: `newToken`, `hashToken`, `encodeToken`, `decodeToken` live in `password.go` (no `session.go` in the Files table).
- **Test helpers beyond the Files table**: `(a *testAPI) use(client *http.Client)` (switch the client of the harness for the two-session tests) and `(a *testAPI) doWith(...)` in `harness_test.go`; local `sessionRow`/`sessions`/`sessionCookie` helpers and a `database_error` subtest in `auth_test.go` (500 `internal` on a closed database, which also proves the 500 body holds no password).
- **002's `internal/db/startup_test.go` was made migration-horizon independent** (one extra hand-written file beyond the Files table, AGENTS.md allows three): `mapFS` now copies every embedded migration and adds one synthetic migration above the newest one, and the version assertions and pre-migrate copy names are computed from `newestMigrationVersion(t)`. Adding `00002_sessions.sql` otherwise fails `TestOpenDataDir/fresh|restart_is_idempotent|downgrade_guard|pre-migrate_copy_keeps_3`, which hardcoded version 1. No production code changed.
- **`store` imported in the harness** to read `instance_id` for the cookie-name assertions.

### Deviations from the task file

- `internal/db/startup_test.go` is touched although it is not in the Files table (see Decisions; it is 002's test, not behaviour).
- The Report and the `docs/tasks/README.md` status cell are part of the Part C commit (Steps 18–19 write the Report and then commit Part C).

### Evidence

- `go tool task verify` — pass (gen:check, lint, Go and web tests, build) at the end of every Part.
- Part C Verify lines: `test:go:one PKG=./internal/security RUN=.`, `PKG=./internal/auth RUN=.`, `PKG=./internal/httpapi RUN=TestLogin|TestSession|TestLogout|TestRequestHardening`, `RUN=.` and `gen:check` — all pass.
- Smoke test on the built binary (`MICROJIRA_PASSWORD=smoke-pass`, fresh data dir, port 18099): login → `204` with `Set-Cookie: mj_session_62e70c73=…; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax`; `GET /api/v1/auth/session` without a cookie → `401`; with the cookie → `200 {"authenticated":true}`; wrong password → `401 invalid_password`; `POST /api/v1/projects` with `text/plain` → `415 unsupported_media_type`; the same POST with `Origin: http://evil.example` → `403`; logout → `204` with `mj_session_62e70c73=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax` and the old cookie → `401`. The server log holds neither the password nor the cookie value (`grep -c` → 0).
- The migration DDL is byte-identical to `docs/spec/data-model.md` below the goose annotation (scripted comparison → `IDENTICAL`).
- No visual criteria in this task; no screenshots.

### Follow-ups

- The session middleware turns a database failure into `401 unauthorized`; a later task could extend it with a 500 writer (it would import `internal/httpapi`'s Problem writer, which is why 007 kept the given `Middleware` signature).
- `Serve`'s own loop shutdown (start, wait, close order) is not covered end to end: only `auth.RunCleanup` and `serveOn` are tested separately today; `task e2e` (032) can observable-ise it.
- 009 must call `CSRF.SetPublicURL` when `updateSettings` changes `publicUrl`; the pointer received through `httpapi.Deps.CSRF` is the one this task wires.

