# 033 — Login throttle: no global lockout for the Owner

## Context

A-8 gives the login throttle two limits: 5 failures per client IP per 15 minutes and 30 failures globally per 15 minutes. The global limit blocks **every** client, including the Owner with the correct password. Anyone who sends 30 wrong passwords inside 15 minutes — six IPs with 5 attempts each is enough — locks the Owner out of the Instance for up to 15 minutes, and can repeat it.

Found in production on 2026-10-19 on the public deployment of this repository (port 8080 over plain HTTP): five wrong passwords answer 401, the sixth answers 429 with `Retry-After: 900`, and the correct password sent from the same moment also answers 429. On that host fail2ban bans an attacker IP at the firewall after 5 failures, which lowers the risk there, but that is a deployment detail: a LAN or NAS install (ADR 0005) has no such layer, and a botnet that spreads attempts over many IPs reaches the global limit anyway. A restart of the process is the only current remedy, because the throttle lives in memory (A-8).

Task 007 owns the current code: `internal/auth/throttle.go` (the `Throttle` of A-8), the `Login` handler in `internal/httpapi/auth.go` that calls `Blocked` before the password check and `Fail` after a wrong one, `internal/auth/auth_test.go` (throttle unit tests, around lines 190–280), `internal/httpapi/auth_test.go` (`throttled_per_ip`, around line 204), and `internal/httpapi/harness_test.go` (`newAnonTestAPI`, `testOption` applied after `NewServices`, `a.do`, the fake clock `a.clock.Advance`).

## Goal

The Owner can always log in. An IP that has completed a login since the process started is trusted and never throttled; every other IP keeps exactly the limits A-8 sets today.

## Dependencies

- 007 is `done` (through it 001–006). Assumed facts:
  - `throttlePerIPLimit = 5`, `throttleGlobalLimit = 30` and `throttleWindow = 15 * time.Minute` are unexported constants in `internal/auth/throttle.go`; `Throttle` is built by `NewThrottle(clk)` inside `auth.New` and reached by handlers through `s.auth.Throttle()` (`internal/auth/service.go`).
  - `Blocked(ip) (retryAfterSeconds int32, blocked bool)` and `Fail(ip)` take `netip.Addr`; `auth_test.go` drives them with a fake clock. A blocked attempt is not a failure; a successful login clears nothing (A-8 today).
  - `httpapi.Login` (`internal/httpapi/auth.go`) calls `security.ClientFromContext(ctx)` for `client.IP`, checks `Blocked` first, then `CheckPassword`, then `CreateSession`; a wrong password logs `login failed ip=<HOST>` at WARN (a fail2ban jail on the deployment matches that line, so its format must not change).
  - `internal/httpapi/harness_test.go`: `newTestAPIWith(t, login, options ...testOption)` builds `cfg := config.Config{Password: testPassword, DataDir: dataDir}`, `app.NewServices`, then `app.NewHandler`, then `httptest.NewServer`; a `testOption` receives `*harnessDeps{DB, Clock, Services}` between `NewServices` and `NewHandler`, so a test can capture `Services.Auth.Throttle()` into a variable of its own scope.
  - The 429 Problem, its `too_many_attempts` code and `Retry-After` are already proven by `throttled_per_ip` and do not change.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `auth.Throttle`: a trusted-IP set, `Trust(netip.Addr)`, the exemption in `Blocked`, the exemption in `Fail`, and the cap below.
- `httpapi.Login`: trust the client IP after the password check succeeds in this process.
- A-8 text updated to the new rule.
- Unit tests for the throttle and one handler-level test of the lockout scenario.

## Out of scope

- The numbers 5, 30 and the 15-minute window; the 429 shape, its code, `Retry-After` and the `too_many_attempts` message in `web/src/i18n/ru.ts`.
- Persisting trusted IPs across restarts (settings, database, an Owner allowlist in `/settings`). The set is in memory on purpose: a restart forgets the failures and the trust, so a restart always ends a lockout.
- fail2ban, the VPS deployment and any other perimeter control.
- `api/openapi.yaml`, generated code and every `web/` file: no API change and no UI change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/spec/architecture.md` | modify | A-8: trusted IPs, cap, restart rule |
| `internal/auth/throttle.go` | modify | trusted set, `Trust`, exemptions, doc comments |
| `internal/auth/throttle_test.go` | create | unit tests of the new rule (leave the 007 tests in `auth_test.go` untouched) |
| `internal/httpapi/auth.go` | modify | `Trust` after a successful password check |
| `internal/httpapi/auth_test.go` | modify | the handler-level lockout test |
| `internal/httpapi/harness_test.go` | modify only if the test needs a `testOption` that captures the throttle | test wiring |

Generated (do not edit): none. No dependency is added.

## Contracts

### A-8 (new wording)

The throttle keeps both limits for unknown clients and adds:

> A client IP that completed a login since the process started is trusted: it is never throttled and its failures are not counted. The trusted set holds at most 256 addresses, newest kept; a successful login also drops that address's recorded failures. The set is in memory and is lost on restart, like the failures, so a restart never leaves the Owner locked out.

### Behavior

- `Trust(ip)` adds `ip` to the trusted set and deletes its entry from the per-IP failures. When the set is full it evicts the least recently trusted address.
- `Blocked(ip)` returns `(0, false)` for a trusted IP, whatever the failures of other IPs are.
- `Fail(ip)` records nothing for a trusted IP.
- Everything else is unchanged: an untrusted IP is blocked after 5 failures in 15 minutes, and all untrusted IPs are blocked while the global count is at 30 or more.

### API

No change. `POST /api/v1/auth/login` keeps 204, 401 `invalid_password`, 429 `too_many_attempts` with `Retry-After`, 400 `validation_failed`.

## Steps

1. `docs/spec/architecture.md`: replace the A-8 login-throttle bullet with the paragraph in Contracts; keep the existing sentence about the failure counts and the 429 answer.
2. `internal/auth/throttle.go`: add `throttleTrustedIPs = 256`, a `trusted map[netip.Addr]struct{}` plus an insertion-order slice (or an ordered structure of the same cost), `Trust(ip netip.Addr)`, the two exemptions, and comments that name A-8.
3. `internal/httpapi/auth.go`: after `s.auth.CheckPassword(password)` returns true and before or after `CreateSession`, call `s.auth.Throttle().Trust(client.IP)`. Keep the `login failed` line exactly as it is.
4. `internal/auth/throttle_test.go`: table-driven tests over `NewThrottle(fakeClock)` — trusted IP is never blocked; its failures do not count toward the global limit; a wrong password from an untrusted IP after 30 global failures is blocked with the existing `Retry-After` seconds; the trusted set evicts the oldest address at 257; `Trust` clears that address's failures; the untrusted rules are unchanged (5/15 min, 30/15 min).
5. `internal/httpapi/auth_test.go`: one test that proves the lockout is gone end to end: log in successfully (the client IP becomes trusted), seed 30 failures from other addresses through a `testOption` that captures `Services.Auth.Throttle()`, then POST the correct password from the same client and require 204; in the same test require that an untrusted address would still be refused (call `Blocked` on it directly) and that the failure count did not include the trusted client.
6. Run the Verify commands.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | After a successful login, 30 failures from other addresses do not block the trusted client: the correct password answers 204. | `internal/httpapi/auth_test.go` test; A-8; reviewer |
| AC-2 | An untrusted IP is still blocked after 5 failures in 15 minutes, and every IP is blocked while 30 or more global failures are inside the window. | `internal/auth/throttle_test.go`; A-8 |
| AC-3 | A trusted IP's failures are not recorded: 10 wrong passwords from a trusted IP leave the global count at 0 and never block it. | `internal/auth/throttle_test.go`; A-8 |
| AC-4 | The trusted set never exceeds 256 addresses and evicts the oldest. | `internal/auth/throttle_test.go`; A-8 |
| AC-5 | A successful login drops that address's recorded failures. | `internal/auth/throttle_test.go`; A-8 |
| AC-6 | The `login failed ip=<HOST>` line keeps its text and level, so the deployment's fail2ban filter still matches. | reviewer reads the diff; the VPS jail already matches this line |
| AC-7 | No API, generated code or web change: `gen:check` is green and `api/openapi.yaml` is untouched. | `go tool task gen:check`; `git diff --stat` |
| AC-8 | The A-8 text and the code agree. | a reader of A-8 against the diff (the reviewer on another model) |

## Verify

```
go tool task test:go:one PKG=./internal/auth RUN=TestThrottle
go tool task test:go:one PKG=./internal/httpapi RUN=TestLogin
go tool task test:go:one PKG=./internal/httpapi RUN=.
go tool task gen:check
go tool task verify
```

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, generated code regenerated (none here), no dependency added, the Report written and the status set to `review`.

## Notes for the worker

- Names: `Trust`, `throttleTrustedIPs`. Do not rename `Blocked`, `Fail` or the existing constants.
- Do not touch `throttlePerIPLimit`, `throttleGlobalLimit` or `throttleWindow`. A larger global limit only moves the lockout; the ticket wants the exemption.
- The trusted set is a threat-model decision, state it in the Report: an address becomes trusted only by a successful login, so an attacker needs the password to become trusted, and an attacker with the password is past the throttle anyway.
- The trusted set is shared per process; on a NAT or a shared address a successful login makes that whole address trusted. That is accepted the same way A-8 already trusts `client.IP` behind `MICROJIRA_TRUSTED_PROXIES`; record it in the Report.
- Keep the `login failed` log line byte-for-byte: a fail2ban jail on the deployment matches `login failed ip=<HOST>` (033 is in the repository; the jail is not).
- If the Owner prefers the cheaper option (raise `throttleGlobalLimit`), stop and write `033-login-throttle-lockout.questions.md` with both options (AGENTS.md, Ambiguity: task scope).

## Report

Changed: `Throttle` gained a trusted set (`Trust`, cap `throttleTrustedIPs = 256`, least recently trusted evicted, re-trust refreshes), exemptions in `Blocked` and `Fail`; `Login` trusts `client.IP` after a correct password; A-8 updated. The `login failed ip=` line is untouched.

Decisions
- `Trust` removes the address's per-IP failures only; its entries already in the global list stay (they age out), as the Behavior section says. AC-5 is therefore pinned through eviction: after eviction, 4 earlier failures plus 1 do not block.
- Threat model: an address becomes trusted only by a successful login, so an attacker needs the password first, and with it is past the throttle anyway.
- Accepted: behind NAT or a shared address one successful login trusts the whole address, the same way A-8 already trusts `client.IP` from `MICROJIRA_TRUSTED_PROXIES`.
- Size: routine; no harness change needed (existing `testOption` suffices).

Deviations: none.

Oracles
- AC-1: `TestLoginTrustedIPSurvivesGlobalLockout` (`internal/httpapi/auth_test.go`); A-8; reviewer on a different model.
- AC-2, AC-3, AC-4, AC-5: `internal/auth/throttle_test.go` (`TestThrottleTrusted`); A-8. The 007 tests in `auth_test.go` still pass.
- AC-6: reviewer reads the diff (`internal/httpapi/auth.go` log call unchanged).
- AC-7: `go tool task gen:check`; `git diff --stat` shows no API, generated or web file.
- AC-8: reviewer compares A-8 with the diff.
