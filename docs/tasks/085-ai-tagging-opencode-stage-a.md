# 085 — AI Tagging Stage A: OpenCode Jev classifier

## Context

Task 084 shipped the offline baseline, key vault, contracts and Task-modal UI. This task adds the first cloud adapter: OpenCode Console System One, documented at `https://opencode.ai/docs/console/models` and `https://opencode.ai/docs/console/harnesses`.

Production calls use the documented endpoint `https://opencode.ai/inference/systemone/v1/systemone` directly from Go. They do not use OMP, an OMP provider, an agent model role or a vendor SDK. The live test model is exactly `jev-1.13-free`; the only credential source for a manual live probe is `.tmp/opencode_keys.txt`.

## Goal

Stage A returns calibrated per-Tag probabilities for the closed catalog, applies the approved bands and Suit filter, records Token usage and remains independently usable through the local baseline when OpenCode cannot answer.

## Dependencies

- 084 is `done` (or its branch exists).

## In scope

- `ai.Classifier` implementation for OpenCode System One using stdlib `net/http` and `ProxyFromEnvironment`.
- One Noul per Tag plus `fits_any`, deterministic `t_<tagId>` question ids, native probability mapping and the 120-question cap including the companion question.
- `testAiConnection` for Stage A with a fixed synthetic state and no Task/catalog data.
- Metered/subscription/free accounting, timeout/error mapping and no automatic retry or local fallback.
- Optional manual live probe and a 20-Task Owner live measurement; neither is part of the offline gate.

## Out of scope

- Stage B, on-create, quality tuning, paid or alternate models, TypeSafe-direct/OpenRouter adapters, OMP configuration and tasks 080–082.
- Two-request catalog splitting, silent truncation and a second provider call on failure.

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/ai/opencode/systemone.go` | create | authenticated System One transport and typed answer |
| `internal/ai/opencode/classifier.go` | create | `ai.Classifier` adapter |
| `internal/ai/opencode/systemone_test.go` | create | golden request, response, errors and no-retry transport tests |
| `internal/ai/opencode/live_test.go` | create | opt-in exact-model live probe; skips without env |
| `internal/ai/{questions,classifier}.go` | create/modify | whitelist question construction and registration |
| `internal/ai/*_test.go` | modify | cap, band, fits_any and golden-payload cases |
| `internal/httpapi/ai.go` | modify | model method, timeout and key test |
| `internal/httpapi/ai_test.go` | modify | fake provider and API behavior |
| `api/openapi.yaml`, `docs/spec/api-planned.md` | modify | move `testAiConnection` and Stage-A fields |
| `web/src/features/settings/AiSection.tsx` | modify | Stage-A key test and errors |
| `web/src/features/settings/AiSection.test.tsx` | modify | connection states |
| `internal/app/app.go` | modify | adapter registration only; no startup discovery/call |
| `docs/spec/product.md`, `docs/spec/architecture.md`, `README.md` | modify | OpenCode setup, endpoint, free-tier limits and built marks |
| `docs/tasks/085-ai-tagging-opencode-stage-a.md` | modify | Report with live evidence or external blocker |

## Contracts

- Request: `model:"jev-1.13-free"`, whitelist `state` and `questions`. The model setting is Owner-editable, but tests and the live probe never substitute another model.
- At most 119 Tags plus `fits_any` (120 questions total). Above that, answer the visible `catalog_too_large` state and offer baseline; never select a subset for a cloud call.
- Tag criteria contain only name and Owner Description. Default Importance is UI context, not topical-fit evidence.
- Provider deadline 1.7 s, handler deadline 1.9 s, browser abort 2.5 s. Zero retries. A late answer is discarded; incurred usage is still aggregated when available.
- `nothingFits = max(fits_any_probability, max_tag_probability) < 0.30`. Stage B is separately offered when `nothingFits`, no act-band row exists, or `fits_any < 0.50`; freeze the complete truth table and boundary tests before implementation.
- 401/403 → `ai_key_invalid`; local off/missing configuration → `ai_disabled`/`ai_not_configured`; timeout/network/5xx/malformed answer → `ai_unavailable`; upstream 429 → `ai_unavailable` with Retry-After; local budget guard → `ai_budget_exceeded`.
- No automatic baseline substitution. The Owner explicitly chooses `method:"baseline"` after an error.
- With AI off, only the explicit synthetic key test may decrypt a key and make a call.

## Live probe rules

- Normal tests use fakes and never read `.tmp` or open a socket.
- The opt-in live test reads `OPENCODE_API_KEY`; when unset it skips. It uses no fallback model, no paid request and no Task/private data.
- Run it only with the key from `.tmp/opencode_keys.txt`, loaded into the environment without printing it. The Report records model, HTTP status, latency and usage, never the key or full prompt.
- A provider failure is recorded as an external blocker; it must not be hidden by a fake success or another provider. Cloud enablement requires a successful Owner probe.

Example command shape (Taskfile equivalent may be added):

```
OPENCODE_API_KEY="$(awk '/^oc_sk_/{print; exit}' .tmp/opencode_keys.txt)" go tool task test:go:one PKG=./internal/ai/opencode RUN=Live
```

## Acceptance criteria

- AC-1: the golden request matches the documented System One shape and contains every eligible Tag exactly once plus `fits_any`; response ids map only to real Tags.
- AC-2: cap, band, no-fit, current-Tag, Suit and Description privacy tests pass, including the D1–D12 corrections.
- AC-3: timeout, 401/403, 429+Retry-After, 451, 5xx and malformed answers produce the contracted codes with one outbound call and no baseline fallback.
- AC-4: free/subscription bypass the money cap but record Tokens; metered requires prices and enforces warning/projected cap in Owner-local months.
- AC-5: the key test uses only synthetic state and works before `aiEnabled` is turned on; no other off-state call decrypts a key.
- AC-6: the manual probe either succeeds with `jev-1.13-free` or records the exact external blocker. The Owner is the oracle for cloud enablement; generated schemas and OpenCode documentation are the transport oracle.
- AC-7: the 20-Task live Report states p50/p95, input/output Tokens and failures without claiming quality from the seed. Missing Owner data is reported, never replaced with invented metrics.

## Verify

```
go tool task test:go:one PKG=./internal/ai/...
go tool task test:go:one PKG=./internal/httpapi/... RUN=AI
go tool task test:web:one FILE=src/features/settings/AiSection.test.tsx
go tool task verify
```
