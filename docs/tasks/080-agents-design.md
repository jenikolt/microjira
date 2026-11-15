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

## Report

### What changed

One Part, commit `feat(mockups): Agent token settings [task-080]`:

- Added the phase M planned dictionary and translation overrides, the `AgentToken` types of api-planned.md M/4 and the two seed rows plus the fixed frame 87 value in planned data.
- Added the planned Settings override: «Агенты» between backups and security, token rows, create and created dialogs, A-8 copy controls and revoke confirmation. The list uses local planned data because the server operations do not exist yet.
- Registered 80 with phase M, 86 and 88 with their play steps, and design-only 87 with its own sheet; updated README §1 and added deviation 33.
- The Owner approved every registered variant and all phase M copy on 2026-11-15. Brief 9.22–9.24, 10.5 and 12.2 now record that approval. No product, API, server or seed file changed.

### Decisions

- The Owner approved the frames without changes: 80 D/L, D/D, M/L, M/D; 86 D/L; 87 D/L and M/L; 88 D/L.
- The fixed token and Claude Code command of frame 87, the mobile wrapping, the copy feedback and the empty/limit/error copy are approved together with the visible frames.
- Mockup-only ids are 1 «Claude Code», 2 «Codex» and 3 «Cursor» (README §3, deviation 33); they are never displayed.

### Deviations

- README §3, deviation 33: planned local state stands in for the missing phase M API; no fixture recording was added or changed.
- Two ordinary `go tool task verify` runs hit unrelated, random Windows `TempDir RemoveAll` cleanup failures in existing Go tests. The complete unskipped gate passed with Go package parallelism disabled: `GOFLAGS=-p=1 go tool task verify` (78 Vitest files, 526 tests, plus all Go tests, lint, typecheck and builds). No server source was changed to work around the host issue.

### Follow-ups

- Task 081 implements the token operations and `/mcp`; it moves the approved `too_many_agent_tokens` string into the product error dictionary.
- Task 082 moves the phase M parts of `web/mockups/planned/src/features/settings/SettingsPage.tsx` and `web/mockups/planned/src/i18n/ru.ts` into the product, then removes the now-unneeded `web/mockups/planned/src/i18n/t.ts` override. It replaces `web/mockups/planned/data/agentTokens.ts` and local dialog state with the real API; the design-only value stays mockup-only.
- Task 082 keeps frames 80 and 86–88 and proves them against this approved commit.

### Acceptance evidence

| Criterion | Oracle and evidence |
|---|---|
| AC-1 | Brief 10.5, seed.md "Agent tokens", P-30 and the Owner's approval of 2026-11-15. PNGs: `docs/tasks/080-screens/part-A/80-settings D light.png`, `80-settings D dark.png`, `80-settings M light.png`, `80-settings M dark.png`. |
| AC-2 | Brief 9.22 and the Owner's approval: «Cursor» and enabled «Создать». PNG: `docs/tasks/080-screens/part-A/86-settings-agent-token-new D light.png`. |
| AC-3 | Brief 9.23, mcp.md §7 and the Owner's approval of the exact token and command. PNGs: `docs/tasks/080-screens/part-A/87-settings-agent-token-created D light.png` and `87-settings-agent-token-created M light.png`. The live viewer also returned both exact input values; copy showed the check and retained the full selection. |
| AC-4 | Brief 9.24 and the Owner's approval. PNG: `docs/tasks/080-screens/part-A/88-settings-agent-token-revoke D light.png`. |
| AC-5 | A-8; search of `web/mockups` and `web/src` for `navigator.clipboard`: no matches. The live copy button used `document.execCommand('copy')`. |
| AC-6 | README §1 rows 80, 86, 87, 88; `registry.test.ts` in the passing gate; `go tool task mockups:shots` wrote all 88 registered variants with no mockup warning or page error. |
| AC-7 | Brief 12.2 approval line dated 2026-11-15 names every approved phase M string and the fixed values; the Owner explicitly approved them. Pending marks are removed from 9.22–9.24 and 10.5. |
