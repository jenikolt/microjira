# 087 — AI Tagging on-create, monthly usage and independent quality gate

## Context

Tasks 084–086 ship the local baseline, OpenCode Stage A and OpenCode Stage B. The remaining RFP rollout adds the browser-only on-create trigger, monthly usage visibility and the independent evidence needed to decide whether cloud Tagging deserves to stay enabled.

The seed has 15 Tasks and cannot prove model quality. The Owner supplies the labelled evaluation set and judges Russian proposal reasons. This task is worked with the Owner; the task-orchestrator does not run it.

## Goal

Task creation never waits for AI. The Owner can see monthly Tokens/cost and compare local versus OpenCode on an unchanged holdout, with plan-quality signals and an immediate off switch.

## Dependencies

- 086 is `done`.
- Worked with the Owner; the task-orchestrator does not run it.
- The Owner supplies a gitignored evaluation file with 100–150 real Tasks, at least 25 verified no-fit cases and an Archived case. No private Task text is committed.

## In scope

- `aiSuggestOnCreate`: browser starts Stage A only after successful `createTask` and only when both flags are on.
- Monthly usage in Settings «ИИ», 80% metered warning and retention cleanup on the first explicit AI operation of a later month.
- Repeatable evaluation harness for local/OpenCode on the same input, stratified train/holdout split and aggregate-only Report output.
- One threshold/prompt tuning pass on the training split; the holdout stays unchanged.
- Before/after `/stats` untagged series and `planstore.CountActiveConflicts` measurements.

## Out of scope

- New provider/model, server-side background jobs, queues, batch/all-Task refresh, fine-tuning, accept/reject event history and Telegram.
- Committing the evaluation set, prompts, Task text, keys or provider responses.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/task/useAiOnCreate.ts` | create | post-create trigger, cancellation and notification |
| `web/src/features/task/*` | modify | integrate after successful create only |
| `web/src/features/task/*test.tsx` | modify | non-blocking create and off/archived behavior |
| `web/src/features/settings/AiUsage.tsx` | create | monthly Tokens, cost and budget warning |
| `web/src/features/settings/AiUsage.test.tsx` | create | free/subscription/metered rendering |
| `internal/ai/eval.go` | create | metrics and aggregate evaluation types |
| `internal/ai/eval_test.go` | create | deterministic metric fixtures |
| `internal/ai/live_eval_test.go` | create | opt-in Owner dataset runner; skips without explicit env |
| `internal/ai/usage.go` | modify | 13-local-month cleanup and aggregate query |
| `internal/ai/usage_test.go` | modify | fake-clock retention tests |
| `README.md` | modify | evaluation/privacy commands and rollback |
| `docs/spec/product.md` | modify | final built marks if every oracle passes |
| `docs/tasks/087-ai-tagging-quality.md` | modify | aggregate Report, decisions and unresolved external gates |

## Contracts

- `createTask` returns first with unchanged latency. Only then may the SPA request suggestions. Closing the tab loses the transient answer; no server marker/job is written.
- With either toggle off, no call or key read occurs. The global toggle immediately disables on-create and both on-demand stages.
- Evaluation input path and live key come from explicit environment variables. The runner uses only the configured OpenCode models; no fallback and no paid substitution.
- Metrics on the unchanged holdout: precision@3 ≥0.70, recall@5 ≥0.80, no-fit precision ≥0.80, false-bind 0 after filtering, act-band correctness ≥0.90, weak-band correctness ≤0.35, new-Tag yield ≥0.40.
- Cloud must beat the local baseline on the identical holdout to justify enablement. No metric is computed from the seed.
- The Report contains only aggregate counts/metrics, p50/p95 and Token/cost totals. It names the evaluation-file hash, not its private contents.
- Any unsafe server result, key leak or stale overwrite blocks enablement regardless of aggregate quality.

## Acceptance criteria

- AC-1: a fake delayed classifier proves create completes first; Board/Agenda/Plan refetch after accept shows the new Tags. Off flags produce zero calls.
- AC-2: monthly usage separates `a`, `b`, `test_a`, `test_b`; free/subscription show zero local cost, metered warns at 80% and refuses projected overflow. Cleanup removes only rows older than 13 local months.
- AC-3: the evaluation harness reproduces every metric from a small public fixture and emits no private text or key.
- AC-4: the Owner runs the unchanged holdout and records all thresholds, local comparison, p50/p95 and cost. Unavailable provider/dataset is an explicit unresolved gate, not a fabricated pass.
- AC-5: the Report compares `/stats` untagged and active Conflicts before/after on the same Owner dataset; it does not claim improvement when the signals do not improve.
- AC-6: the Owner judges Stage-B Russian reasons and confirms the off switch restores manual-only behavior without restart.

## Verify

```
go tool task test:go:one PKG=./internal/ai/...
go tool task test:web:one FILE=src/features/settings/AiUsage.test.tsx
go tool task verify
```

The Owner-run evaluation command and its aggregate output are appended to the Report; the evaluation file and raw responses stay gitignored.
