# 081 — Agent access on the server: Agent tokens and the MCP endpoint (phase M)

## Context

Phase M (product.md P-1, P-30, ADR 0009) lets an AI Agent work with Projects and Tasks on the Owner's request. The binary serves the MCP endpoint `/mcp` (Streamable HTTP, `github.com/modelcontextprotocol/go-sdk` v1.8.0, A-2). An Agent authenticates with an Agent token, which the Owner creates and revokes in Settings through three cookie-only operations. `docs/spec/mcp.md` is the oracle of the endpoint: transport, authentication, the in-process REST calls, the instructions text and the 19 tools. The token operations are blocks M/1–M/7 of `docs/spec/api-planned.md`; the table is 00017 of `docs/spec/data-model.md`.

Nothing of this exists. The pieces it builds on:

- `internal/auth`: the session tokens (`newToken`, `hashToken`, `encodeToken`, `decodeToken` in `password.go`), `Service.New` with the fingerprint check that runs `DeleteAllSessions` on a password change (`service.go`), and the login throttle `Throttle` (`Blocked`, `Fail`, `Trust`, `throttle.go`).
- `internal/app/handler.go`: the mux. `/api/v1/` is the session middleware around `httpapi.NewHandler` (no-store, request validator, strict server). `/` is the SPA.
- `internal/httpapi`: one file per resource, the Problem helpers in `problem.go`, the harness `newTestAPI(t)` and the seed test.
- `internal/seed`: `Run` writes the demo dataset; seed.md "Agent tokens" adds two tokens.

## Goal

The Owner creates an Agent token through the API and gives it to an Agent. The Agent reads and changes Projects and Tasks through `/mcp` with exactly the tools of `docs/spec/mcp.md`, and it cannot delete anything.

## Dependencies

- 080 is `done` (or its branch `task/080-agents-design` exists). The Owner approved the string of `too_many_agent_tokens` there (brief 12.2), and Part A adds it to `ru.ts` (api-planned.md, contract rule 5, phase M exception).
- 078 is `done` (the contract close; phases A–D built).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity).

## In scope

- Part A — Agent tokens: migration 00017; queries; the token functions in `internal/auth`; blocks M/1–M/7 moved into `api/openapi.yaml`; `listAgentTokens`, `createAgentToken`, `revokeAgentToken`; the `ru.ts` string of `too_many_agent_tokens`; a password change deletes every Agent token; the seed tokens.
- Part B — the endpoint and the read tools: the go-sdk dependency; `/mcp` with the bearer check, the throttle, `last_used_at`, the body limit and the access log fields; the JSON 404 of `/.well-known/*`; the in-process REST caller; the server info and `instructions`; the read tools `list_projects`, `get_board`, `search_tasks`, `get_agenda`, `list_tags`, `get_day_plan`, `get_task`, `get_attachment`, `get_timesheet`.
- Part C — the write tools: `create_project`, `create_task`, `update_task`, `move_task`, `complete_task`, `archive_task`, `restore_task`, `add_attachment`, `log_time`, `update_time_entry`; the `README.md` section «Подключение ИИ-агента»; the "built" marks in the specs.

## Out of scope

- The Settings section «Агенты» and its dialogs: web task 082.
- Every tool of `docs/spec/mcp.md` section 6 ("Not exposed").
- OAuth, a stdio proxy, a CLI client (ADR 0009).
- Any change of an existing REST operation's behavior.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00017_agent_tokens.sql` | create | A | data-model 00017, verbatim |
| `internal/db/queries/agent_tokens.sql` | create | A | the queries below |
| `internal/auth/agent_tokens.go` | create | A | create, list, revoke, verify, touch |
| `internal/auth/service.go` | modify | A | the fingerprint change also deletes the Agent tokens |
| `internal/auth/agent_tokens_test.go` | create | A | hash only, verify, revoke, the password change |
| `internal/httpapi/agent_tokens.go` | create | A | the three operations |
| `internal/httpapi/agent_tokens_test.go` | create | A | AC-1, AC-2 |
| `internal/seed/seed.go`, `internal/seed/data.go` | modify | A | the two seed tokens |
| `internal/httpapi/seed_test.go` | modify | A | subtest `agent_tokens` |
| `api/openapi.yaml` | modify | A | blocks M/1–M/7 |
| `docs/spec/api-planned.md` | modify | A | blocks M/1–M/7 moved out |
| `web/src/i18n/ru.ts` | modify | A | `errors.too_many_agent_tokens`, the string approved in 080 |
| `go.mod`, `go.sum` | modify | B | go-sdk v1.8.0 |
| `internal/mcp/server.go` | create | B | server info, instructions, tool registration, the Streamable HTTP handler |
| `internal/mcp/auth.go` | create | B | bearer check, throttle, `last_used_at`, body limit, log fields |
| `internal/mcp/rest.go` | create | B | the in-process REST caller and the Problem → tool error mapping |
| `internal/mcp/read_tools.go` | create | B | the nine read tools |
| `internal/mcp/mcp_test.go` | create | B, C | tools through a real MCP client (`mcp.NewClient` over the HTTP transport) against `httptest` |
| `internal/app/handler.go` | modify | B | mount `/mcp` and `/.well-known/` |
| `internal/app/handler_test.go` | modify | B | `/.well-known/x` → JSON 404 |
| `internal/mcp/write_tools.go` | create | C | the write tools |
| `README.md` | modify | C | «Подключение ИИ-агента» |
| `docs/spec/data-model.md`, `docs/spec/architecture.md`, `docs/spec/mcp.md` | modify | C | "built (task 081)" marks |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/agent_tokens.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks M/1–M/7 (`docs/spec/api-planned.md`, Phase M, Task 081 Part A) into `api/openapi.yaml` in the listed order, then `go tool task gen`.

- `createAgentToken`: trim the name; empty → 400 `required`; over 100 code points → 400 `too_long`; `name_key` taken → 409 `name_taken`; 20 rows → 409 `too_many_agent_tokens`. The count check and the insert run in one transaction. Value = `mj_` + `encodeToken(newToken())`; store `hashToken`. Answer 201 `{token, value}`.
- `listAgentTokens`: `ORDER BY id`.
- `revokeAgentToken`: 0 rows → 404.

### Database

`internal/db/queries/agent_tokens.sql`: `ListAgentTokens` (`:many`), `CountAgentTokens` (`:one`), `InsertAgentToken` (`:one`, `RETURNING *`), `DeleteAgentToken` (`:execrows`), `DeleteAllAgentTokens` (`:exec`), `GetAgentTokenByHash` (`:one`), `TouchAgentToken` (`:exec`, `UPDATE agent_tokens SET last_used_at = ? WHERE id = ? AND (last_used_at IS NULL OR last_used_at <= ?)`, with now − 60 000 ms as the third argument).

### MCP

`docs/spec/mcp.md` in full. Points that are easy to miss:

- The in-process caller serves the request through `httpapi.NewHandler`'s pipeline, the same handler that `internal/app` wraps with the session middleware, but without that middleware. The validator, the strict server and the Problem mapping are therefore the REST ones (mcp.md 3).
- `/mcp` gets its own body limit (16 MiB); `/api/v1` keeps its limits.
- `StreamableHTTPOptions{Stateless: true, JSONResponse: true, DisableLocalhostProtection: true}` (mcp.md 1).
- The bearer check runs before the go-sdk handler. A 401 or 429 there is a JSON Problem, not a JSON-RPC error.
- `get_attachment` returns `ImageContent`, so a client that supports images sees the picture.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Agent tokens | 1–6 | AC-1, AC-2, AC-3 | 10 (≈ 350 lines) |
| B — endpoint and read tools | 7–11 | AC-4, AC-5, AC-6, AC-7 | 7 (≈ 600 lines) |
| C — write tools and docs | 12–14 | AC-8, AC-9, AC-10 | 5 (≈ 450 lines) |

Commits: `feat(auth): Agent tokens [task-081 part A]`, `feat(mcp): MCP endpoint with read tools [task-081 part B]`, `feat(mcp): write tools and the Agent guide [task-081 part C]`.

## Steps

Part A

1. Migration 00017 verbatim from data-model.md; mark its status "built (task 081)".
2. Queries and `internal/auth/agent_tokens.go`; `service.go` runs `DeleteAllAgentTokens` next to `DeleteAllSessions` in the fingerprint-change transaction.
3. Move blocks M/1–M/7; `go tool task gen`; implement the three operations.
4. Add `errors.too_many_agent_tokens` to `web/src/i18n/ru.ts` with the string the Owner approved in 080 (brief 12.2). Until 080 lands it reads «Можно создать не больше 20 токенов» (P-30).
5. Seed: the two tokens of seed.md "Agent tokens". The value is random and never printed.
6. Tests; Verify; commit Part A.

Part B

7. `go get github.com/modelcontextprotocol/go-sdk@v1.8.0`; `go mod tidy`. Record the resolved indirect versions in the Report.
8. `internal/mcp/auth.go`, `rest.go`, `server.go` with the instructions of mcp.md 4, verbatim.
9. The nine read tools with the input and output of mcp.md 5.
10. Mount `/mcp` and `/.well-known/` in `internal/app/handler.go`.
11. Tests (AC-4 to AC-7); Verify; commit Part B.

Part C

12. The write tools of mcp.md 5.
13. README «Подключение ИИ-агента»: create a token in «Настройки» → «Агенты»; the Claude Code command of mcp.md 7; the Codex and Cursor configs, written from each client's current documentation (cite the source URL and date in the Report); the warnings «токен показывается один раз» and «смена пароля отзывает все токены»; plain HTTP only over the LAN or a VPN (ADR 0005).
14. Tests (AC-8, AC-9); the "built" marks; Verify; Report; commit Part C; status `review`.

## Acceptance criteria

- AC-1 (A): `createAgentToken` answers 201 with `value` matching `^mj_[A-Za-z0-9_-]{43}$`; the database holds only its SHA-256; `listAgentTokens` never contains the value; the name rules and the 21st token give the codes of the Contracts. Oracle: blocks M/2, M/4 through the generated validator; data-model 00017. Proof: `agent_tokens_test.go`.
- AC-2 (A): `revokeAgentToken` makes the next `/mcp` request with that value answer 401 (checked in Part B); an unknown id → 404. A start with a changed password deletes every Agent token. Oracle: P-30, P-17, A-8. Proof: `internal/auth/agent_tokens_test.go`, `agent_tokens_test.go`.
- AC-3 (A): after `microjira seed`, `listAgentTokens` returns «Claude Code» and «Codex» with the times of seed.md. Oracle: seed.md "Agent tokens". Proof: `seed_test.go`.
- AC-4 (B): `/mcp` without a token, with a malformed one, or with a revoked one → 401 Problem `unauthorized` with `WWW-Authenticate: Bearer`; a session cookie alone → 401; the bearer header on `/api/v1/projects` → 401; the 6th failure from one IP within 15 min → 429 `too_many_attempts`; a valid token sets `last_used_at` at most once a minute. Oracle: mcp.md 2, A-8. Proof: `mcp_test.go`.
- AC-5 (B): `tools/list` returns exactly the tools of mcp.md 5 that Parts B and C have built, with the annotations of mcp.md 3; `initialize` returns the server name `microjira`, the Instance version and the instructions of mcp.md 4, verbatim. Oracle: mcp.md. Proof: `mcp_test.go`.
- AC-6 (B): on the seeded Instance, every read tool answers with `structuredContent` whose REST parts validate against their `api/openapi.yaml` schemas (the kin-openapi response helper of A-15), and with the values of seed.md "Expected derived values": `get_agenda` lists «Купить краску» first in «Просрочено»; `search_tasks` `«кран»` finds «Починить кран на кухне» in «Дом» · «Сделать»; `list_tags` returns the seed Tags in name order; `get_day_plan` without `date` returns the Tasks of seed.md "Today's Day plan (phase C1), D+0" in that order; `get_attachment` of a seed image returns an `image/png` image content. Oracle: `api/openapi.yaml`, seed.md. Proof: `mcp_test.go`.
- AC-7 (B): `GET /.well-known/oauth-protected-resource` answers a JSON 404 Problem, not `index.html`. Oracle: mcp.md 1. Proof: `handler_test.go`.
- AC-8 (C): the write tools change the data exactly as their REST operations do: `create_task` without `columnId` puts the Task into the first Column; `update_task` with a stale `version` and a new Title gives an error result with `code` `version_conflict` and `currentVersion`; `move_task` to a Column of another Project moves the Task there (P-14); `complete_task` puts it into the leftmost Final column of the kind completion; `add_attachment` with a PNG returns the Attachment and the line `![name](/api/v1/attachments/<id>)`, and a 11 MiB file gives `payload_too_large`; `log_time` without `workDate` writes today in the Owner time zone. Oracle: mcp.md 5, P-4 to P-14, `api/openapi.yaml`. Proof: `mcp_test.go`.
- AC-9 (C): no tool calls a `delete*` operation or an operation of mcp.md 6: a test walks every tool against a recording of the operationIds it calls. Oracle: P-30, mcp.md 6. Proof: `mcp_test.go`; the reviewer.
- AC-10 (C): README «Подключение ИИ-агента» holds the Claude Code command of mcp.md 7 and the Codex and Cursor configs with their sources. Oracle: mcp.md 7; the reviewer.

## Notes for the worker

- G-1 (`docs/spec/mcp.md` section 8) is decided: `list_tags` and `get_day_plan` are read tools of Part B.
- Never log the `Authorization` header, a token value or tool arguments (A-8). A test greps the captured log for `mj_`.
- go-sdk derives input schemas from Go structs (`jsonschema` tags). Copy each field description from the REST schema (mcp.md 5, Notes).

## Verify

```
go tool task verify
go tool task test:go:one PKG=./internal/mcp/...
go tool task test:go:one PKG=./internal/httpapi/... RUN=AgentToken
```
