# Agent access through an in-binary MCP endpoint with Settings-managed Agent tokens

The Owner wants any AI Agent (Claude Code, Codex, Cursor and the like) to work with Projects and Tasks on request. The binary serves an MCP endpoint `/mcp` (Streamable HTTP) on its own port. An Agent authenticates with an **Agent token**, a bearer secret that the Owner creates and revokes in Settings. The Instance stores only the token's SHA-256. The endpoint offers a small set of scenario tools (`docs/spec/mcp.md`). Each tool runs one or two operations of `api/openapi.yaml` in-process, so the rules, validation and error codes are the REST API's. Planning session with the Owner, 2026-11-04.

## Considered options

- **CLI client plus a written instruction** (`microjira task list …`). It works with any Agent that has a shell, but the binary must be on the Agent's machine and must match the server version. We rejected it as the first form, because MCP needs nothing on the Agent's side. A CLI stays possible later as a client of the same tokens.
- **stdio MCP proxy** (`microjira mcp --url … --token …`). This is the same install problem. Only an Agent without HTTP MCP support needs it, so it is deferred.
- **Token in an environment variable** (`MICROJIRA_AGENT_TOKEN`, the pattern of A-5). It needs no schema and no UI. But there is one token for all Agents, and a revoke needs a restart. The Owner chose named, revocable tokens in Settings. This departs from the rule that secrets live only in the environment (P-18).
- **Agent logs in with the password and keeps a cookie.** The Owner password would sit in every Agent config. Rejected.
- **OAuth, so that cloud connectors (claude.ai, Claude Desktop custom connectors) reach the Instance.** That needs a public HTTPS address and an authorization server. It contradicts ADR 0005 (LAN-first). Only Agents that reach the Instance over the LAN, a VPN or the Owner's own address are in scope.
- **One MCP tool per REST operation** (about 40 tools). The tool list would mirror the contract, but more tools cost the model more tokens and more wrong picks. Rejected for 19 scenario tools (`docs/spec/mcp.md` section 5).

## Consequences

- New table `agent_tokens` (data-model.md, migration 00017), three cookie-only operations (`listAgentTokens`, `createAgentToken`, `revokeAgentToken`) and a Settings section «Агенты» with its frames. A token's value is shown once. It is never shown again, logged or returned.
- An Agent token opens `/mcp` only, never `/api/v1`. A session cookie never opens `/mcp`. An Agent cannot manage tokens.
- A password change revokes every Agent token, as it ends every session (P-17). If the password leaked, the tokens it could have created die with it. «Выйти на всех устройствах» ends sessions only.
- An Agent cannot delete anything. It archives, and the Owner restores. It changes no Settings and no Column structure.
- A failed token check counts in the login throttle (A-8), so a token cannot be brute-forced faster than a password.
- New dependency `github.com/modelcontextprotocol/go-sdk` (A-2).
- An Agent's changes look like the Owner's: there is no author mark and no history (P-1).
