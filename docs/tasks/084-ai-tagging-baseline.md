# 084 — AI Tagging baseline: contracts, key vault, local suggestions and web UI

## Context

Task 083 approved P-31 and frames 89–91. This task ships rollout phase 1 of `docs/rfp/ai-tagging-analysis.md`: a usable deterministic baseline with no cloud call, plus the schema, privacy boundary, encrypted provider keys and accept path needed by OpenCode tasks 085–086.

The implementation follows Kimi's contract and `enforceVersion`, with the corrections in `docs/rfp/analysis/03-design.md`. In particular: validate each accepted row, not only a greedy combined set; an unplanned Task needs at least one suitable date, not every date; local results have no fabricated probability; and the client-side version alone cannot guard Tag writes.

## Goal

With `aiEnabled=true` and no provider key or network, the Owner gets safe word-match Tag suggestions and accepts them without losing a concurrent Tag update. Provider keys are encrypted in SQLite and never returned. The feature is off by default.

## Dependencies

- 082 is `done` (or its branch exists). The Owner chose to start AI after phase M.
- 083 is `done`: P-31 and frames 89–91 are approved.

## In scope

- ADR 0010: P-18 key-storage departure, AES-256-GCM backup mitigation, the sole off-state key-test exception, Stage B 5 s/6 s deadlines and the five-error exception.
- Migration 00018 `tag_descriptions`; migration 00019 `ai_tagging`. DDL enters `docs/spec/data-model.md` first and is copied verbatim.
- Settings, Tag descriptions, write-only Stage A/B keys, monthly Token/cost aggregates, `TaskPatch.enforceVersion` and `suggestTaskTags` with the local baseline.
- AES-256-GCM using `MICROJIRA_AI_KEY_ENCRYPTION_KEY(_FILE)`; stdlib only. No plaintext fallback and no key fragments in API responses.
- The complete web baseline of frames 89 and 91, Tag Description editing and accept through existing `updateTask`.

## Out of scope

- Any outbound model call, OpenCode adapter, `testAiConnection`, `proposeTaskTags` or Stage B UI action.
- On-create triggering and quality tuning (087); MCP tools, batch operations and accept/reject events.
- Changes to existing REST behavior other than the opt-in `enforceVersion` and the new fields.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `docs/adr/0010-ai-tagging-and-provider-keys.md` | create | A | decisions and backup/latency/error exceptions |
| `docs/spec/data-model.md`, `docs/spec/product.md` | modify | A | 00018–00019 DDL and P-31 contract |
| `internal/db/migrations/00018_tag_descriptions.sql`, `00019_ai_tagging.sql` | create | A | schema |
| `internal/db/queries/{tags,settings,ai_usage}.sql` | modify/create | A | whitelist catalog, settings and monthly aggregates |
| `api/openapi.yaml`, `docs/spec/api-planned.md` | modify | A | move the baseline/settings blocks; leave 085/086 blocks planned |
| `internal/ai/{types,local,catalog,state,bands,suitfilter,vault,budget}.go` | create | A | ports, baseline, privacy and storage |
| `internal/ai/*_test.go` | create | A | golden privacy, Suit, band, vault and budget tests |
| `internal/httpapi/{ai,settings,tags,tasks}.go` | modify/create | A | baseline operation and changed operations |
| `internal/httpapi/ai_test.go` | create | A | offline API, accept race and planted-secret tests |
| `internal/config/config.go`, `internal/app/app.go` | modify | A | encryption key and ports wiring; no startup call |
| `internal/seed/{seed.go,data.go}` | modify | A | Tag descriptions, derived values unchanged |
| `web/src/i18n/ru.ts` | modify | A | five approved error strings |
| `web/src/features/settings/AiSection.tsx` | create | B | Settings «ИИ» and key management without test action |
| `web/src/features/settings/TagsSection.tsx` | modify | B | Tag Description |
| `web/src/features/task/TagSuggestions.tsx` | create | B | local/model result states and accept |
| `web/src/features/task/*` | modify | B | Task-modal integration and archived behavior |
| `web/src/features/{settings,task}/*test.tsx` | create/modify | B | AC-4 through AC-7 |
| `web/mockups/planned/**`, `web/mockups/src/frames/*.ts` | modify/delete | B | move the baseline overrides; keep only genuinely later overrides |
| `README.md` | modify | B | encryption-key setup, backup/restore and offline baseline |
| `docs/tasks/084-ai-tagging-baseline.md`, `docs/tasks/README.md` | modify | B | Report and status |

Generated code is regenerated, never hand-edited.

## Contracts

### Schema and settings

- 00018 adds nullable `tags.description`; Go trims and validates 0–200 code points, storing empty as NULL. No SQL length CHECK.
- 00019 adds AI settings with boolean CHECKs, nullable price columns and `ai_usage_monthly(month, stage)`. Stage values are `a`, `b`, `test_a`, `test_b`; money is integer micro-USD, month is Owner-local `YYYY-MM`.
- Defaults: `aiEnabled=false`, `aiSuggestOnCreate=false`, Stage A provider `local`, Stage A model `jev-1.13-free`, Stage B provider `opencode`, Stage B model `deepseek-v4.1-flash-free`, both billing modes `free`, act 0.70, ask 0.45, monthly budget 5.00 USD, all prices NULL.
- Billing modes are `metered|subscription|free`. Only metered calls require positive Owner prices and obey the monthly guard. Free/subscription calls record Tokens with zero local cost.
- Keys are version || nonce || ciphertext/tag, with the stage as associated data. Clearing either key sets `aiEnabled=false`. A missing/wrong environment key blocks setting/testing/enabling cloud configuration, never startup or the local baseline.

### API

- `Tag`, `TagCreate`, `TagPatch` gain `description`.
- `SettingsPatch` accepts write-only `aiStageAKey` and `aiStageBKey`; GET exposes only `aiStage*KeyConfigured` booleans and public settings.
- `TaskPatch.enforceVersion` defaults false. When true, every requested change requires the supplied current version atomically inside `inTx`; AI accepts always set it.
- `suggestTaskTags`: `{version, includeDescription:false, method:"baseline|model"}`. This task fully implements baseline; model without a registered adapter answers 409 `ai_not_configured` with zero outbound calls.
- Error literals and statuses: `ai_disabled` 409; `ai_not_configured` 409; `ai_key_invalid` 502; `ai_unavailable` 502 or upstream 429 with Retry-After; `ai_budget_exceeded` 429.
- Local rows use `source:"baseline"`, `matchScore`, and null probability/confidence. Model fields stay nullable in the generated schema.
- No suggestion/job/prompt/rejection table or GET operation exists.

### Baseline and Suit

- Explicit normalized name/Title-token matching only; no silent fallback after a model failure and no near-duplicate stemmer.
- Current Tags are input but never output. Empty catalog and ten attached Tags return without a model call.
- Each candidate is checked as `current ∪ {candidate}`. A planned Task uses its Plan date; an unplanned Task needs at least one suitable date in the existing planning horizon. A candidate that clears a current conflict is allowed.
- Date Tags, Cycle, predicted Tags and Suit results never enter model input.

## Parts

| Part | Scope | Commit |
|---|---|---|
| A — contract and offline server | ADR, DDL, API, vault, baseline, accept and tests | `feat(ai): local Tag suggestion baseline [task-084 part A]` |
| B — web and documentation | approved UI, fixtures, screenshots, README and Report | `feat(web): AI Tagging baseline [task-084 part B]` |

## Acceptance criteria

- AC-1: with no key/network, baseline suggestions and accept work; no socket is opened and no key is read. Oracle: RFP N4/N7/N14 and a fake socket counter.
- AC-2: planted keys never occur in GET responses, logs, errors, database/backup plaintext or screenshots; AES-GCM round-trip and wrong-key behavior pass. Oracle: ADR 0010 and A-8/A-17.
- AC-3: the seed counterexamples D1–D6 pass, including per-row Suit acceptance, unplanned binding Tags and a concurrent Tag update producing 409 instead of a lost update. Oracle: `docs/spec/seed.md`, `planning.Suit` and the generated validator.
- AC-4: the five errors use their approved strings and statuses: disabled/not configured 409; invalid key 502; unavailable 502 or upstream 429 with Retry-After; budget 429.
- AC-5: Description opt-in is transient and false on the next call. Golden payloads contain Title only by default and never Project, Day-rule, Cycle, predicted-Tag, attachment or settings data.
- AC-6: Settings and Task modal match approved frames 89/91; local rows show no invented probability and weak rows have no accept.
- AC-7: ordinary tests and fixtures make no network call and need no real key. `git status` is clean after generation.

## Verify

```
go tool task verify
go tool task mockups:fixtures
go tool task test:go:one PKG=./internal/ai/...
go tool task test:go:one PKG=./internal/httpapi/... RUN=AI
go tool task mockups:shots
```
