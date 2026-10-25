# 050 — Planning design: the Cycle and Conflicts (phase D), closing check

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Last group of the planning design (044 has the context and the "Pencil session rules"). Phase D adds the Cycle: the Owner's period start dates, the predicted periods and the Tags they give to dates; a planned Task that no longer suits its Tags after a Cycle change becomes a Conflict (product.md P-29, ADR 0007). Cycle data stays local and never reaches Telegram. Both new frames are design-only: the screenshot spec does not capture them (brief §13).

## Goal

The frames of phase D in brief §13 exist, the Owner approved them, and the whole planning design is complete: every §13 frame variant is on the canvas and in the README.

## Dependencies

- 049.
- The Pencil session of 044 "Pencil session rules".

## In scope

- 19-plan-conflicts (D/L), new, design-only (`/plan`, today): the 10.7 Conflicts data: day header «работа», «≈ нет сил», «4 ч из 4 ч»; «Конфликты (2)» with «Перенести на 19 окт.», «Перенести на 18 окт.», «Вернуть в пул», one «Отменить»; «План (5)» with the warning line «План позже срока».
- 85-settings-cycle (D/L), new, design-only sheet: the «Цикл» section on, with the frame 85 data of 10.5. Frame as 81.
- 80-settings, all four variants: the «Цикл» section with the switch off only.
- Closing check of tasks 044–050 (steps 5–7).

## Out of scope

- The 9.21 delete dialog as a frame (§13 has none; its text is approved, brief 12.2).
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 19, 80, 85 |
| `docs/design/README.md` | modify | §1 rows 19, 80, 85; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phase D (044 rule 11); §13 "Pencil order" bullet: done |
| `docs/tasks/050-plan-design-cycle.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Steps

1. Start check (044 rule 2). Read brief 9.21, 10.5 «Цикл» and the frame 85 data, 10.7 (Conflicts block and data), 12.1 #23 and #28, §13 rows 19, 80, 85; product.md P-29; ADR 0007.
2. Draw 19 from the Day plan parts and the orange-light header bar of 044.
3. Draw 85 in the 81 frame format, then the «Цикл» row with the switch off on 80 in four variants.
4. Closing check, canvas: list the root frames with `Get` and compare with the Variants column of brief §13: every variant exists once, with its `<ID> <D|M> <light|dark>` name, and no root frame has `placeholder: true`. Fix every gap now, so the review covers the fixes.
5. Review (rule 10), rule 11.
6. Closing check, documents: README §1 has one row per §13 ID in §13 order; brief has no **pending** next to a phase mark, except the values the Owner kept open (list them in the Report); the 12.2 sentence «Every string below is **pending**» reads as approved or names what stays open; the brief §13 bullet "(phases A–D) Pencil order" says the order is done by tasks 044–050.
7. Report, status `review`, commit `docs(design): Cycle and Conflicts frames, closing check [task-050]`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 19 shows the 10.7 Conflicts data: «≈ нет сил», «Конфликты (2)» with its buttons, «План (5)» with «План позже срока». | brief 10.7, product.md P-29; the Owner |
| AC-2 | 85 shows the «Цикл» section on with the frame 85 data; 80 shows «Цикл» off in all four variants. | brief 10.5; the Owner |
| AC-3 | Every variant of brief §13 is a root frame with its name; none is a placeholder. | the root frame list in the Report vs brief §13 |
| AC-4 | README §1 has a row for every §13 ID, in §13 order. | `rg -c` of the IDs in README §1 vs brief §13 |
| AC-5 | No **pending** mark next to a phase mark is left in brief.md, except those the Report lists as kept open by the Owner. | the Verify `awk` line prints only the lines that define the mark (brief §1 and the 12.1 and 12.2 intros) and the lines the Report lists; the Owner |
| AC-6 | The saved `design.pen` exports frame 19 headless. | Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<19 node id>\"], \"png\", \".dsh/.state/design/050\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/050/scratch.pen --in docs/design/design.pen
awk '/^#/{h=$0} /\*\*pending\*\*/ && (/phase/ || h ~ /phase/) {print NR": "$0}' docs/design/brief.md
```

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- The ±1/±2 day band of the prediction gives no Tags (planning decision Q34); that keeps 19 as drawn: «Перенести на 18 окт.» is a band day.
- Conflicts come only from a Cycle change (planning decision Q33); a Day rule edit shows only as the warning line of a Day plan row.
- Never put real Cycle data into the mockup: the frame 85 data of brief 10.5 is the only source.
