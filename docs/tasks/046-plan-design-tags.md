# 046 — Planning design: Tags and Importance (phase B)

## Context

Second group of the planning design in the mockup app (ADR 0008; brief §13 "Mockup order", brief §14 "Mockup session rules"). Phase B adds Tags on Tasks with a default Importance and incompatible Tags, the Importance of a Task (low, normal, high, or inherited from its Tags), the Board Tag filter and the Settings section «Теги» (product.md P-23, P-12, P-18). This task builds the shared parts that phase B shows first: the Card Tag row with Tag chips and «+N», the Importance icon on the Card, the Task modal rows «Важность» and «Теги», and the Tag row of «Теги» in Settings.

## Goal

The frames of phase B in brief §13 are registered in the mockup app or show their phase changes there, and the Owner approved them in the gallery.

## Dependencies

- 045.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- Part A — Board:
  - the Card Tag row (brief 7.3): Tag chips in name order (18 px pill, padding 0 6, 11/16), at most 3, then «+N»; the Importance icon before meta item 1 (12 px, text color), chosen with the Owner (chevrons-up is the proposal of brief §5); brief §5 and 7.3 name the choice;
  - 20-board-work (D/L, D/D), 21-board-home (D/L, M/L, M/D), 22-board-renovation (D/L): the Tag rows of seed.md "Card Tag chips", the Importance icon on the Cards of seed.md "Importance" (brief 7.7 planned additions), and the Tag filter «Все теги» (brief 7.1; mobile: after the chips, 7.6).
  - 39-card-states (D/L, D/D): the phase B part of §13 row 39: Tag rows, the Importance icon on «Обновить презентацию для клиента», the no-meta Card becomes «Заказать доставку мебели», «Разобрать балкон» shows «выходной», «дача», «дом», «+2».
  - 34-board-tag-filter (D/L), new: `?tag=<дом>` on «Дом»: the filter «дом» with its clear button, the hint, «Сделать» «3 из 4» without «Записаться к стоматологу», «В работе» «1 из 1», «Готово» «1 из 1».
- Part B — Task modal and Settings:
  - 45-task-tags (D/L), new: brief 8.8 on «Написать ТЗ на лендинг»: pill «работа», typed «д», suggestions «выходной», «дача», «дом», «здоровье».
  - 50-task-modal (D/L, D/D, M/L, M/D): the planned rows «Важность» «По тегам» and «Теги» «работа» of 8.5, in the planned override of the Task modal that 047 («План») and 048 («Повтор») extend.
  - 80-settings, all four variants: the section «Теги» with the eight seed Tags and their details (10.5), one Tag row each (name, details, trash).
  - 82-settings-tag-edit (D/L), new: 9.19 for «нет сил».
  - 83-settings-tag-delete (D/L), new: 9.20 for «работа»: «Тег используется в 6 задачах и 1 правиле дня. Удалить?» (the C1 count part is drawn here too: one frame, one string).

## Out of scope

- The Pool icon on 20 and 21 (047), the Recurrence icon on 21 and 39 (048), the rows «План» (047) and «Повтор» (048) of 50, the other sections of 80 (045, 048, 050).
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Card, the Board toolbar, the Task modal and the Settings page; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 20, 21, 22, 34, 39, 45, 50, 80, 82, 83 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | the Importance icon (§5, 7.3); approved marks of phase B (rule 11) |
| `docs/tasks/046-plan-design-tags.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Board | 1–3 | AC-1–AC-3, AC-8 | about 10 |
| B — Task modal and Settings | 4–6 | AC-4–AC-7 | about 10 |

Commits: `feat(mockups): Tags and Importance on the Board [task-046 part A]`, `feat(mockups): Tags in the Task modal and Settings [task-046 part B]`.

## Steps

1. Start check (brief §14 rule 2). Read brief §5, 7.1, 7.3, 7.6, 7.7, 12.1 #17, §13 rows 20–22, 34, 39; product.md P-12, P-23; seed.md "Card Tag chips", "Importance", "Tag filter"; the `docs/spec/api-planned.md` blocks of phase B.
2. Choose the Importance icon with the Owner. Build the Card Tag row and the Importance icon in the planned override of the Card, the Tag filter in the Board toolbar override, then 34 (rules 3–8).
3. Gate (rule 9), review in the gallery (rule 10), rule 11 (with the icon choice in brief §5 and 7.3), commit Part A (rule 12).
4. Start check. Read brief 8.1, 8.5, 8.8, 9.19, 9.20, 10.5 «Теги», 12.1 #21 and #30, §13 rows 45, 50, 80, 82, 83; seed.md "Tag use".
5. Build 45, the two rows of 50, «Теги» in 80, then 82 and 83.
6. Gate, review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Every Card of 20, 21, 22 shows the Tag chips and the Importance icon of seed.md; Cards without Tags show no Tag row. | seed.md "Card Tag chips", "Importance"; the Owner |
| AC-2 | 39 shows the phase B part of its §13 row. | brief §13 row 39; the Owner |
| AC-3 | 34 shows the filter «дом», the hint and the counts «3 из 4», «1 из 1», «1 из 1». | seed.md "Tag filter"; the Owner |
| AC-4 | 45 shows the 8.8 suggestions; 50 shows the rows «Важность» «По тегам» and «Теги» «работа» in all four variants. | brief 8.5, 8.8; the Owner |
| AC-5 | 80 shows «Теги» with eight rows in name order and their details. | seed.md "Tags (phase B)", brief 10.5; the Owner |
| AC-6 | 82 and 83 show 9.19 and 9.20 with the seed values. | brief 9.19, 9.20, seed.md "Tag use"; the Owner |
| AC-7 | README §1 has rows 34, 45, 82, 83 and updated rows 20, 21, 22, 39, 50, 80; the registry has 34, 45, 82 and 83 with their §13 variants, and `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |
| AC-8 | The Importance icon is chosen, and brief §5 and 7.3 name it without **pending**. | brief diff; the Owner |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the Part commit (brief §14 rule 12).

## Notes for the worker

- The Tag row and the Importance icon live in the planned override of the Card module: a Card without Tags and without high Importance looks as before (rule 5). Check the v1 Board frames and 39 in the gallery before the review.
- Tag chips are in name order, at most 3, then «+N» (P-23); no seed Card has more than 3 Tags, only the design-only «Разобрать балкон» of 39 shows «+2».
- `TagsInput` and `SegmentedControl` are used stock, with the Pill override of brief 3.1.
