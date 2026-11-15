# 080 — Agent access design: the Settings section «Агенты» (phase M)

## Context

Phase M (product.md P-1, P-30, ADR 0009) lets an AI Agent work with Projects and Tasks through the MCP endpoint `/mcp`, with an Agent token. The Owner creates and revokes Agent tokens in a new Settings section «Агенты» (P-18). The section, its three dialogs and their copy are new, and every string is **pending** (P-30, brief 10.5, 9.22–9.24, 12.2). This task draws them in the mockup app (ADR 0008), in one Part, with the Owner's review in the gallery. The server (081) waits for it, because it adds the `ru.ts` string of the new error `too_many_agent_tokens`, which this task approves. The web task 082 moves the overrides into the product.

No server operation of phase M exists yet. So the token list, the created token and the revoke are planned data: the frame overrides or planned data under `web/mockups/planned/` (brief §14 rule 3), with the types of blocks M/4 of `docs/spec/api-planned.md`.

## Goal

The frames of phase M in brief §13 (80 with «Агенты», 86, 87, 88) are drawn in the mockup app, and the Owner approved them in the gallery.

## Dependencies

- 079 (the gallery with captured thumbnails).
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1). The task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- The Settings section «Агенты» of brief 10.5 in a planned override of the Settings page: description with the address, rows, trash, «Создать токен», the hint at 20, the empty text, mobile.
- 80-settings, all four variants: «Агенты» between «Резервные копии» and «Безопасность», with the two seed rows of `docs/spec/seed.md` "Agent tokens".
- 86-settings-agent-token-new (D/L): 9.22 with «Cursor».
- 87-settings-agent-token-created (D/L, M/L), design-only: 9.23 with the frame 87 value and the Claude Code command (`docs/spec/mcp.md` section 7).
- 88-settings-agent-token-revoke (D/L): 9.24 on «Codex».
- The copy ActionIcon of 9.23 with the A-8 copy rule (`document.execCommand('copy')`, no `navigator.clipboard`).
- The pending strings of P-30 in the planned dictionary.

## Out of scope

- Any file under `web/src/` (brief §14 rule 4), `api/` or `internal/`; product.md, seed.md, mcp.md. If the Owner changes a string or a rule, the change goes into the brief (rule 11) and into the P-30 copy list. P-30 is the one product.md edit this task may make, and only for an Owner-changed string.
- The empty state and the hint at 20 as frames: the brief describes them, and no §13 row shows them.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Settings page and the «Агенты» section and dialogs; the `AgentToken` types of block M/4; pending strings; planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 80, 86, 87, 88 (rule 6) |
| `docs/design/README.md` | modify | §1 rows of 80, 86, 87, 88; §3 deviations; §4 copy |
| `docs/design/brief.md` | modify | approved marks of phase M (rule 11) |
| `docs/spec/product.md` | modify if the Owner changes copy | P-30 copy list |
| `docs/tasks/080-agents-design.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

One Part. Commit: `feat(mockups): Agent token settings [task-080]`.

## Steps

1. Start check (brief §14 rule 2). Read brief 9.1, 9.22–9.24, 10.5 («Агенты»), 12.2 (phase M rows), §13 rows 80 and 86–88, §5 (copy); product.md P-18, P-30; seed.md "Agent tokens"; `docs/spec/api-planned.md` block M/4; `docs/spec/mcp.md` section 7.
2. Build the section in the planned override of the Settings page, then the three dialogs. 87 is a design-only sheet with its own `element` that renders 9.23 with the frame 87 value (§13).
3. Register 86, 87 and 88 with `play` steps that reach their states (86: «Создать токен» click, «Cursor» typed; 88: trash of «Codex»), and the planned data for 80.
4. Gate (rule 9), review in the gallery with the Owner (rule 10). Rule 11, Report, commit, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 80 shows «Агенты» between «Резервные копии» and «Безопасность» with the description and the two seed rows «Claude Code» and «Codex» with their details, in all four variants. | brief 10.5, seed.md "Agent tokens", P-30; the Owner |
| AC-2 | 86 shows 9.22 with «Cursor» and «Создать» enabled. | brief 9.22; the Owner |
| AC-3 | 87 shows 9.23 with the frame 87 value and the command `claude mcp add --transport http microjira http://192.168.1.10:8080/mcp --header "Authorization: Bearer mj_MOCK…"`, D/L and M/L. | brief 9.23, mcp.md section 7; the Owner |
| AC-4 | 88 shows 9.24 «Отозвать токен «Codex»?». | brief 9.24; the Owner |
| AC-5 | No source under `web/mockups/` or `web/src/` calls `navigator.clipboard`. | A-8; `grep` |
| AC-6 | README §1 has rows 86, 87, 88 and the updated row 80; the registry has them with their §13 variants; `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |
| AC-7 | After the approval, no phase M string of brief 12.2 is still **pending**, and the approval line names every approved string. | brief 12.2, rule 11; the Owner |

## Verify

```
go tool task verify
go tool task mockups:shots
```
