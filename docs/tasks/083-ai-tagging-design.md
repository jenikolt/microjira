# 083 — AI Tagging design: Settings «ИИ» and Tag suggestions

## Context

The AI Tagging RFP (`docs/rfp/ai-tagging-rfp.md`, Owner decisions 2026-11-12) adds two explicit Owner-triggered capabilities: Stage A classifies a Task against the closed Tag catalog, and Stage B proposes new Tag names. `docs/rfp/ai-tagging-analysis.md` selects the hybrid: Kimi's contract/privacy/accept shape, Qwen's local-first rollout, and the defects in `docs/rfp/analysis/03-design.md` are fixed input, not optional reading.

The Owner decided on 2026-11-15:

- OpenCode is the first cloud provider. Stage A uses `jev-1.13-free` through System One; Stage B uses `deepseek-v4.1-flash-free` through OpenAI Chat Completions.
- Five new error codes are approved for design: `ai_disabled`, `ai_not_configured`, `ai_key_invalid`, `ai_unavailable`, `ai_budget_exceeded`.
- Stage A keeps the 2 s budget. Stage B gets a separate ADR amendment: p95 at most 4 s, server deadline 5 s, browser abort 6 s.
- The closed set is never silently truncated. One request holds at most 120 questions including `fits_any`; a larger catalog gets a visible state and the local baseline.
- No accept/reject history is stored. «Принять всё» accepts act-band rows only.
- AI implementation follows 082. Migrations start at 00018 after `agent_tokens` (00017).

## Goal

The Owner approves the AI Settings, Task-modal suggestion/proposal states and every new user-facing string in the mockup gallery. Tasks 084–087 implement only these approved frames and the RFP.

## Dependencies

- 079 (captured gallery thumbnails).
- Worked with `/design-mockup-task` and the Owner. The task-orchestrator, DeepSeek autopilot and pi loop never run it.

## In scope

- Settings «ИИ»: global toggle, on-create toggle, Stage A provider/model/key/test, Stage B provider/model/key/test, `metered|subscription|free` billing, monthly budget, four nullable prices, act/ask thresholds, monthly usage, clear-key actions and unavailable encryption state.
- Settings «Теги»: optional Description, trimmed 0–200 Unicode code points.
- Frame 89 `task-ai-tag-suggestions`: idle, loading, act/ask/weak rows, local rows without invented probabilities, no-fit, low-confidence, filtered-by-Suit, stale, error, offline/no-key and archived states. Weak rows have no «Принять».
- Frame 90 `task-ai-tag-proposals`: Stage B offer, loading, 1–5 new-name rows with model-authored reasons as data, create-and-accept, partial create/attach failure recovery and empty-after-validation.
- Frame 91 `settings-ai`: configured/unconfigured, key test, free/subscription/metered budget variants and monthly usage.
- D/L and M/L variants where the overlay or layout differs. Every string starts **pending** until the Owner approves it.
- The new P-31 product rule and its pending copy list. The approval includes all five error strings.

## Out of scope

- Tasks 080–082 and every phase-M string or frame.
- Any file under `web/src/`, `api/` or `internal/`; migrations, ADR 0010, provider calls and live model tests.
- Batch Tagging, Telegram, MCP tools, model training, accept/reject history, Tag colors, synonyms or hierarchy.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned AI Settings, Tag description and Task-modal overrides |
| `web/mockups/src/frames/*.ts` | modify | registry entries 89–91 and their variants |
| `docs/design/brief.md` | modify | brief rules and approved P-31 strings |
| `docs/design/README.md` | modify | frame rows and deviations |
| `docs/spec/product.md` | modify | P-31 and its pending/approved copy list |
| `docs/tasks/083-ai-tagging-design.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Steps

1. Read the RFP §§6–12, both proposals' privacy/accept/rollout sections, the analysis hybrid and all D1–D32 defects. Read brief §14 and the current Task modal, Tags and Settings frames.
2. Draw the local baseline first, then the same surfaces with cloud data. Do not give local matches a fabricated probability or confidence band.
3. Show that no Tag is created or attached before an Owner click. Show act-only «Принять всё» and per-row ask acceptance.
4. Show the Stage B «Тег создан, но не прикреплён» recovery without an automatic compensating delete.
5. Run the gate, capture the frames and review every pending string with the Owner. Record approval by commit.

## Acceptance criteria

- AC-1: frames 89–91 cover every state of RFP §7.5 and the five approved errors; the Owner approves them at a commit.
- AC-2: local rows carry `matchScore`, never a model probability; model rows use act/ask/weak with boundaries 0.70/0.45/0.30 and weak has no accept action.
- AC-3: Description opt-in is transient per call, false by default, and the preview shows exactly what leaves the Instance.
- AC-4: no UI implies a cloud call on startup, login, Task save or plan read. Archived Tasks have no suggestion action.
- AC-5: P-31 contains the five approved error strings, the Stage B latency decision and the approved Settings copy. No P-31 string remains pending after approval.
- AC-6: `go tool task mockups:shots` writes every registered variant; no source calls `navigator.clipboard`.

## Verify

```
go tool task verify
go tool task mockups:shots
```
