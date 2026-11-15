# 086 — AI Tagging Stage B: OpenCode DeepSeek Tag proposals

## Context

Task 085 added OpenCode Stage A. This task implements Q4 Stage B: a separate general LLM behind `ai.Proposer`, called only on explicit Owner request after no-fit/low-confidence or from the approved proposal action.

Production uses `https://opencode.ai/inference/openai/v1/chat/completions` directly from Go, with `response_format: json_schema`. It never uses OMP or a vendor SDK. The live test model is exactly `deepseek-v4.1-flash-free`; the only credential source for a manual probe is `.tmp/opencode_keys.txt`.

## Goal

The Owner receives 1–5 validated new-Tag proposals with reasons. Nothing becomes a Tag before «Создать и принять»; accepting uses existing `createTag` and `updateTask(enforceVersion)` and has explicit partial-failure recovery.

## Dependencies

- 085 is `done` (or its branch exists).

## In scope

- OpenCode Chat Completions `ai.Proposer`, strict JSON schema and one call per click.
- Prompt and deterministic validation, Token/cost accounting, Stage-B key test and 5 s/6 s timeout amendment.
- Frame 90 product UI and every accept/recovery state.
- Optional exact-model live probe and Owner usability check.

## Out of scope

- Stage A changes, on-create/tuning, automatic repair re-ask, automatic retries, synonyms/stemming, paid or alternate models and batch proposals.
- Automatic compensating delete, accept/reject history and any new Tag write endpoint.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/ai/opencode/chat_completions.go` | create | OpenAI-compatible transport, strict schema and usage |
| `internal/ai/opencode/proposer.go` | create | `ai.Proposer` implementation |
| `internal/ai/opencode/proposer_test.go` | create | wire, timeout and malformed-answer tests |
| `internal/ai/opencode/live_test.go` | modify | exact-model synthetic Stage-B probe |
| `internal/ai/{prompt,validate,proposer}.go` | create | prompt, validators and port registration |
| `internal/ai/*_test.go` | modify | validation and partial-failure cases |
| `internal/httpapi/ai.go` | modify | `proposeTaskTags` and Stage-B key test |
| `internal/httpapi/ai_test.go` | modify | fake suite and no-row-before-accept proof |
| `api/openapi.yaml`, `docs/spec/api-planned.md` | modify | move the proposal operation |
| `web/src/features/task/TagProposals.tsx` | create | frame 90 and recovery |
| `web/src/features/task/TagProposals.test.tsx` | create | AC-4 through AC-6 |
| `web/src/features/task/*`, `web/mockups/planned/**` | modify/delete | integrate and remove approved overrides |
| `web/src/features/settings/AiSection.tsx` | modify | Stage-B test/configuration |
| `README.md`, `docs/spec/product.md`, `docs/spec/architecture.md` | modify | setup, free-tier limitation and built marks |
| `docs/tasks/086-ai-tagging-opencode-stage-b.md` | modify | Report and live evidence/blocker |

## Contracts

- Prompt follows Kimi §4: Tags are global reusable labels, not Project categories or statuses; 1–5 lowercase nominative Russian nouns; no facts beyond the supplied Task; reason is model-authored data, not server UI copy.
- Strict response root is `{tags:[{name,reason}]}` with no extra properties. The adapter sends no repair re-ask and accepts no Markdown envelope.
- Validation trims and rejects controls/Markdown, empty or over-40-code-point names, over-201-code-point reasons, more than five rows, exact `name_key` duplicates within the answer/catalog and empty-after-validation.
- Do not implement a prefix/stem/synonym filter. The prompt and Owner review carry the explicitly documented semantic limit.
- Provider deadline 5 s (below the 8 s shutdown drain), browser abort 6 s, target p95 4 s. One attempt; no hidden second charge.
- Stage B is offered only under the approved Stage-A conditions or explicit click. Empty Stage-B model hides the action; global off disables both stages.
- Accept validates every pre-create condition, creates each retained name once and performs one atomic `updateTask(enforceVersion:true)`.
- On create-success/attach-failure, retain the global unattached Tag and show «Тег создан, но не прикреплён». Retry attach only; never recreate the name and never auto-delete. A rejected uncreated proposal leaves no row.

## Live probe rules

Use the same secret-free environment pattern as 085. The live payload is synthetic and asks for a reusable Tag; it asserts strict JSON, 1–5 valid proposals and usage when supplied. It never sends Owner Task text. HTTP 401/403/429/451/5xx is reported verbatim by status/type, without key or full response prompt. No alternate model or provider is tried.

## Acceptance criteria

- AC-1: golden requests match the documented Chat Completions and strict JSON-schema shape; malformed, duplicate, long and extra-property answers are rejected without a database write.
- AC-2: timeout, shutdown, 401/403, 429+Retry-After, 451 and 5xx make exactly one call and map to the five approved errors; usage accounting never silently doubles.
- AC-3: no proposal is persisted before accept. Create/attach conflict leaves exactly one global Tag, no accidental Task attachment and the approved recovery state.
- AC-4: Stage-A accept-all includes act-band rows only; Stage-B accept-all includes every retained validated proposal. Every accept preserves concurrent Tags through `enforceVersion`.
- AC-5: UI matches frame 90, keeps the modal editable during flight and never displays a proposal as an already applied Tag.
- AC-6: the exact-model probe succeeds or records its external blocker. Before cloud enablement, the Owner verifies at least one usable name in four of five no-fit probes; seed behavior is not presented as a quality metric.
- AC-7: all ordinary tests are offline, the key never appears in logs/errors/responses/screenshots and `go tool task verify` passes.

## Verify

```
go tool task test:go:one PKG=./internal/ai/...
go tool task test:go:one PKG=./internal/httpapi/... RUN=AI
go tool task test:web:one FILE=src/features/task/TagProposals.test.tsx
go tool task verify
go tool task mockups:shots
```
