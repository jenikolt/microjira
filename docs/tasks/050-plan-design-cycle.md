# 050 — Planning design: the Cycle and Conflicts (phase D), closing check

## Context

Last group of the planning design in the mockup app (ADR 0008; brief §13 "Mockup order", brief §14 "Mockup session rules"). Phase D adds the Cycle: the Owner's period start dates, the predicted periods and the Tags they give to dates; a planned Task that no longer suits its Tags after a Cycle change becomes a Conflict (product.md P-29, ADR 0007). Cycle data stays local and never reaches Telegram. Both new frames are design-only: the screenshot spec does not capture them (brief §13). This task builds the last shared part, the Conflicts group bar, and closes the planning design.

## Goal

The frames of phase D in brief §13 are registered in the mockup app, the Owner approved them, and the whole planning design is complete: every §13 frame variant is registered and in the README.

## Dependencies

- 049.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- the Conflicts group bar (fill `--mantine-color-orange-light`, triangle-alert 14; 10.7), in the Plan page override of 047.
- 19-plan-conflicts (D/L), new, design-only (`/plan`, today): the 10.7 Conflicts data: day header «работа», «≈ нет сил», «4 ч из 4 ч»; «Конфликты (2)» with «Перенести на 19 окт.», «Перенести на 18 окт.», «Вернуть в пул», one «Отменить»; «План (5)» with the warning line «План позже срока».
- 85-settings-cycle (D/L), new, design-only sheet: the «Цикл» section on, with the frame 85 data of 10.5. Frame as 81.
- 80-settings, all four variants: the «Цикл» section with the switch off only.
- Closing check of tasks 045–050 (steps 4 and 6).

## Out of scope

- The 9.21 delete dialog as a frame (§13 has none; its text is approved, brief 12.2).
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Plan page and the Settings page, the «Цикл» sheet; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 19, 80, 85 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows 19, 80, 85; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phase D (rule 11); §13 "Mockup order" bullet: done |
| `docs/tasks/050-plan-design-cycle.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Steps

1. Start check (brief §14 rule 2). Read brief 9.21, 10.5 «Цикл» and the frame 85 data, 10.7 (Conflicts block and data), 12.1 #23 and #28, §13 rows 19, 80, 85; product.md P-29; ADR 0007; the `docs/spec/api-planned.md` blocks of phase D.
2. Build the Conflicts group bar, then 19 (a design-only row: its registry entry may set `element`, rule 6) (rules 3–8).
3. Build 85 in the 81 frame format, then the «Цикл» row with the switch off on 80 in four variants.
4. Closing check, registry: compare the registered frames and their variants with the Variants column of brief §13 (`go tool task mockups:shots` writes one PNG per registered variant): every variant is registered once. Fix every gap now, so the review covers the fixes.
5. Gate (rule 9), review in the gallery (rule 10), rule 11.
6. Closing check, documents: README §1 has one row per §13 ID in §13 order; brief has no **pending** next to a phase mark, except the values the Owner kept open (list them in the Report); the 12.2 sentence «Every string below is **pending**» reads as approved or names what stays open; the brief §13 bullet "(phases A–D) Mockup order" says the order is done by tasks 045–050.
7. Report, status `review`, commit `feat(mockups): Cycle and Conflicts frames, closing check [task-050]` (rule 12).

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 19 shows the 10.7 Conflicts data: «≈ нет сил», «Конфликты (2)» with its buttons, «План (5)» with «План позже срока». | brief 10.7, product.md P-29; the Owner |
| AC-2 | 85 shows the «Цикл» section on with the frame 85 data; 80 shows «Цикл» off in all four variants. | brief 10.5; the Owner |
| AC-3 | Every variant of brief §13 is registered with its frame name. | the PNG list of `go tool task mockups:shots` in the Report vs brief §13 |
| AC-4 | README §1 has a row for every §13 ID, in §13 order. | `rg -c` of the IDs in README §1 vs brief §13; `registry.test.ts` |
| AC-5 | No **pending** mark next to a phase mark is left in brief.md, except those the Report lists as kept open by the Owner. | the Verify `awk` line prints only the lines that define the mark (brief §1 and the 12.1 and 12.2 intros) and the lines the Report lists; the Owner |
| AC-6 | `go tool task mockups:shots` writes the PNGs of 19 and 85. | Verify commands |

## Verify

```
go tool task verify
go tool task mockups:shots
awk '/^#/{h=$0} /\*\*pending\*\*/ && (/phase/ || h ~ /phase/) {print NR": "$0}' docs/design/brief.md
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the commit (brief §14 rule 12).

## Notes for the worker

- The ±1/±2 day band of the prediction gives no Tags (planning decision Q34); that keeps 19 as drawn: «Перенести на 18 окт.» is a band day.
- Conflicts come only from a Cycle change (planning decision Q33); a Day rule edit shows only as the warning line of a Day plan row.
- Never put real Cycle data into the mockup: the frame 85 data of brief 10.5 is the only source.
