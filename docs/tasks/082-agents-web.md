# 082 — The Settings section «Агенты» in the web app (phase M)

## Context

Phase M (product.md P-30, ADR 0009). Task 081 built the server: `listAgentTokens`, `createAgentToken` (201 `{token, value}`, 409 `name_taken` and `too_many_agent_tokens`) and `revokeAgentToken`, the generated client, the seed tokens «Claude Code» and «Codex», and the `ru.ts` string of `too_many_agent_tokens`. Task 080 drew the section and its dialogs as planned overrides in the mockup app (frames 80, 86, 87, 88), approved by the Owner at its commit. This task moves those overrides into the product, the same way the web tasks of phases A–D did (ADR 0008). It proves the move with `go tool task mockups:shots` before and after.

## Goal

The Owner creates, copies and revokes Agent tokens in Settings, in the product app.

## Dependencies

- 081 is `done` (or its branch `task/081-agent-access-server` exists): the generated `agent-tokens` endpoints and the seed tokens.
- 080 is `done` (the approved frames).
- Assumed facts: the Settings page `web/src/features/settings/SettingsPage.tsx` renders the sections in P-18 order; the «Теги» rows (`TagsSection.tsx`) give the row pattern; `useIsMobile` comes from `web/src/lib/useIsMobile`; the fixture recorder (`go tool task mockups:fixtures`) seeds the Instance at the seed `now`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- `AgentsSection` in Settings between «Резервные копии» and «Безопасность»: brief 10.5 «Агенты».
- The dialogs 9.22 «Новый токен», 9.23 «Токен создан» and 9.24 revoke.
- A shared copy field: a read-only `TextInput` with the copy ActionIcon, built on the A-8 rule (`document.execCommand('copy')`, no `navigator.clipboard`).
- The phase M keys moved from the planned dictionary into `web/src/i18n/ru.ts`.
- The fixtures recorded again, so frame 80 reads the recorded token list; the planned overrides of phase M deleted; `M` removed from the registry `phases` lists. Frame 87 keeps its design-only value.
- Tests.

## Out of scope

- Any server, spec or generated change.
- The MCP endpoint itself (081).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/settings/AgentsSection.tsx` | create | the section |
| `web/src/features/settings/AgentTokenDialogs.tsx` | create | 9.22, 9.23, 9.24 |
| `web/src/components/CopyField.tsx` | create | read-only field with copy (A-8) |
| `web/src/features/settings/AgentsSection.test.tsx` | create | AC-2, AC-3 |
| `web/src/components/CopyField.test.tsx` | create | AC-4 |
| `web/src/features/settings/SettingsPage.tsx` | modify | render the section in P-18 order |
| `web/src/i18n/ru.ts` | modify | the phase M keys |
| `web/mockups/planned/**` | modify, delete | the phase M overrides and keys removed |
| `web/mockups/src/frames/settings.ts` | modify | planned data removed from 80, 86, 88; `M` removed from `phases` |
| `web/mockups/fixtures/requests.json` | modify | `GET /api/v1/agent-tokens` for the seed instance |

Generated (do not edit by hand): `web/mockups/fixtures/recorded/**`.

## Steps

1. On the branch start, `go tool task mockups:shots` into `docs/tasks/082-screens/before/` (git-ignored).
2. Add `GET /api/v1/agent-tokens` to `requests.json`; `go tool task mockups:fixtures`; check that the recorded list holds «Claude Code» and «Codex» with the seed.md times (a difference is a question to the Owner).
3. Move the overrides of 080 into the files above, with the generated types and hooks; the 9.23 value comes from the `createAgentToken` answer and lives only in the dialog state. Closing the dialog drops it.
4. Move the keys; delete the phase M overrides; remove the planned data of 80, 86, 88 and the `M` phase marks.
5. Tests; `go tool task mockups:shots` into `after/`; compare; Verify; Report; commit; status `review`.

Commit: `feat(web): Agent tokens in Settings [task-082]`.

## Acceptance criteria

- AC-1: `go tool task mockups:shots` writes the same set of PNGs before and after, and 80 (four variants), 86, 87 (D/L, M/L) and 88 are byte-identical (`sha256sum`). Every other changed PNG is listed in the Report with its cause. Oracle: the frames approved at the 080 commit (ADR 0008); the reviewer.
- AC-2: the section lists the tokens in creation order with «Создан …» and «Использован …» / «Не использовался»; trash opens 9.24, and «Отозвать» sends `revokeAgentToken` and removes the row; at 20 tokens «Создать токен» is hidden and the hint shows; with no tokens «Токенов пока нет». Oracle: P-30, brief 10.5, 9.24; seed.md "Agent tokens". Proof: `AgentsSection.test.tsx`.
- AC-3: «Создать» sends `createAgentToken {name}` and turns the dialog into 9.23 with the value and the command built from «Адрес приложения» + `/mcp` (mcp.md 7); 409 `name_taken` shows the error under «Название»; 409 `too_many_agent_tokens` shows its notification; after «Готово» no DOM node and no query cache entry holds the value. Oracle: P-30, brief 9.22–9.23, block M/2. Proof: `AgentsSection.test.tsx`.
- AC-4: the copy button selects the field text and calls `document.execCommand('copy')`; when that returns `false`, the text stays selected and no error shows; no file under `web/src/` uses `navigator.clipboard`. Oracle: A-8, ADR 0005. Proof: `CopyField.test.tsx`; `grep`.
- AC-5: no phase M override or key is left under `web/mockups/planned/`, and no frame lists `M`. Oracle: ADR 0008. Proof: `git diff --stat`, `grep`.

## Verify

```
go tool task mockups:fixtures
go tool task test:web:one FILE=src/features/settings/AgentsSection.test.tsx
go tool task test:web:one FILE=src/components/CopyField.test.tsx
go tool task verify
go tool task mockups:shots
```
