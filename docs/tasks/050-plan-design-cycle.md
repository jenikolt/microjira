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

## Report

### What changed (one Part, commit `feat(mockups): Cycle and Conflicts frames, closing check [task-050]`)

- Planned API (`web/mockups/planned/api/`): `cycle.ts` holds the Cycle types and requests of blocks D/2 and D/4. `plan.ts` adds `predictedTagIds` (D/7), `PlanConflict` and `listPlanConflicts` (D/10, D/11).
- Planned data (`web/mockups/planned/data/`): `cycle.ts` holds the seed Cycle (off, no data) and the frame 85 Cycle. `plan.ts` holds the design-only data of frame 19 (brief 10.7: predicted «нет сил» on 14–17 Oct, the design-only Plan dates and Tag, the row warnings, the two Conflicts). `index.ts` connects them: phase D on `/plan`, and `getCycle` for every frame.
- Day plan override: the Conflicts group bar (`--mantine-color-orange-light`, triangle-alert 14, `--mantine-color-orange-text`) is the first block on every date while a Conflict exists. A new `ConflictRow` gives Project · Title with the warning line · Plan date · «Перенести на …», «Вернуть в пул», «Отменить». The day header shows the predicted Tags as «≈ нет сил».
- Settings: a new `CycleSection` (`planned/features/settings/`) comes after «Архив» in the Settings page override. A new sheet `CycleSheet` serves frame 85 in the 81 format.
- Registry: 19-plan-conflicts (D/L, route `/plan`, phases C1, C2, D), 85-settings-cycle (D/L, `element`, override `getCycle` = frame 85 data); phase D added to 80, 82, 83.
- Pending strings: the phase D keys in `planned/src/i18n/ru.ts` (`plan.*`, `settings.cycle.*`).
- Docs: README §1 has the rows 19 and 85 and an updated row 80; README §3 has deviations 28–32. In brief.md the phase D **pending** marks are removed (9.21, 10.5 «Цикл», 10.7 Conflicts), the 12.2 sentence now reads approved, the approval line «(task 050)» is added, the §13 "Mockup order" bullet says the order is done, and the frame 85 July value reads «июля».

### Decisions

- The Owner approved the frames and every phase D string and value shown on 2026-10-26, together with the 9.21 title «Удалить все данные цикла?» (no frame).
- Option (a) on the API gap: `PlanConflict` has no warnings, so a Conflict row reads them from `getDayPlan` of its Plan date (README §3 29).
- Frame 19 is design-only but has a route, not an `element` (rule 6 allows it): the phase D planned data gives `/plan` the frame 19 data, and no other `/plan` frame lists phase D (README §3 28).
- Phase D has no seed data, so `getCycle` answers the seed state (off, empty) for every frame, and frame 85 uses an override.

### Deviations

- README §3 28–32: the phase D data scope; the Conflict warnings from the Day plan; «июля» instead of «июл.» (P-7 of the product); the `TagsInput` field min-width of 40 px; a Cycle date deleted without a confirm, with its pencil and trash on hover.
- Budget: one commit holds 18 hand-written files and about 1,200 hand-written lines. The task has no Parts and its Files table lists these paths; the new code is one section, one row and the planned types and data.

### Closing check (steps 4 and 6)

- Registry: the 84 PNGs of `go tool task mockups:shots` equal the 84 variants of the brief §13 Variants column, one per variant. No variant is missing and none is extra, so there was nothing to fix.
- README §1 has 64 rows and brief §13 has 64 IDs, in the same order (script compare; `registry.test.ts` passes).
- brief: the awk line prints only 16 (the mark definition, §1 Marks), 1117 (the §12 intro), 1406 (rule 11 text) and two historical v1 marks, 838 («**pending** copy» of the Agenda without Projects) and 896 (the «Telegram» title). Those two were approved on 2026-10-13; awk prints them only because the same line has a phase remark. The Owner kept no phase value open.
- 12.2 «Every string below is **pending**» now reads «Every string below is approved … none stays open».

### Follow-ups

- The web task of phase D moves these into the product: `planned/api/cycle.ts` and the phase D part of `planned/api/plan.ts` (from `web/src/api/gen` once 061/062 are built); `ConflictRow.tsx`, and the Conflicts block and predicted Tags of `DayPlanPage.tsx`; `periodRangeText` of `DayRulesDialog.tsx`; `CycleSection.tsx` and its place in `SettingsPage.tsx`; the phase D keys of `planned/src/i18n/ru.ts`.
- Not drawn, but from product.md for the web task: the P-23 part «настройках цикла» of the Tag delete text (`usedByCycle`, D/5); the 9.21 dialog (no frame, text approved).
- Optional for the contract (task 062): `warnings: PlanWarnings` on `PlanConflict`, which saves one `getDayPlan` per Conflict Plan date (README §3 29).
- In the gallery, the play steps of the frames 48, 54, 57 and 58 failed while 82 cells loaded at once. Each frame passes alone and in `mockups:shots`.

### Acceptance criteria

| ID | Oracle and evidence |
|---|---|
| AC-1 | brief 10.7, P-29; the Owner approved 19-plan-conflicts D light on 2026-10-26 at this commit. PNG `docs/tasks/050-screens/19-plan-conflicts D light.png`. |
| AC-2 | brief 10.5; the Owner approved 85-settings-cycle D light and 80-settings D light, D dark, M light, M dark on 2026-10-26 at this commit. PNGs `docs/tasks/050-screens/85-settings-cycle D light.png`, `80-settings {D,M} {light,dark}.png` (82, 83 too). |
| AC-3 | The PNG list of `go tool task mockups:shots` (84 files) equals the brief §13 Variants column (84 variants). |
| AC-4 | 64 README §1 rows vs 64 §13 IDs, same order; `registry.test.ts` passes in `go tool task verify`. |
| AC-5 | The Verify awk line prints 16, 838, 896, 1117, 1406 only: definitions and the two historical v1 marks listed above; no phase value kept open. |
| AC-6 | `go tool task mockups:shots` exit 0, writes `19-plan-conflicts D light.png` and `85-settings-cycle D light.png`, no `[mockups]` warning. |

Verify: `go tool task verify` exit 0; `go tool task mockups:shots` exit 0 (84 PNGs); the awk output is above. The review PNGs stay in the git-ignored `docs/tasks/050-screens/`.
