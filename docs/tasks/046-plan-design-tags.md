# 046 — Planning design: Tags and Importance (phase B)

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Third group of the planning design (044 has the context and the "Pencil session rules"). Phase B adds Tags on Tasks with a default Importance and incompatible Tags, the Importance of a Task (low, normal, high, or inherited from its Tags), the Board Tag filter and the Settings section «Теги» (product.md P-23, P-12, P-18). 044 built the Card Tag row, the Importance icon and the inputs, all disabled on the frames; this task turns them on with the seed data.

## Goal

The frames of phase B in brief §13 exist or show their phase changes, and the Owner approved them.

## Dependencies

- 045.
- The Pencil session of 044 "Pencil session rules".

## In scope

- Part A — Board:
  - 20-board-work (D/L, D/D), 21-board-home (D/L, M/L, M/D), 22-board-renovation (D/L): the Tag rows of seed.md "Card Tag chips", the Importance icon on the Cards of seed.md "Importance" (brief 7.7 planned additions), and the Tag filter «Все теги» (brief 7.1; mobile: after the chips, 7.6).
  - 39-card-states (D/L, D/D): the phase B part of §13 row 39: Tag rows, the Importance icon on «Обновить презентацию для клиента», the no-meta Card becomes «Заказать доставку мебели», «Разобрать балкон» shows «выходной», «дача», «дом», «+2».
  - 34-board-tag-filter (D/L), new: `?tag=<дом>` on «Дом»: the filter «дом» with its clear button, the hint, «Сделать» «3 из 4» without «Записаться к стоматологу», «В работе» «1 из 1», «Готово» «1 из 1».
- Part B — Task modal and Settings:
  - 45-task-tags (D/L), new: brief 8.8 on «Написать ТЗ на лендинг»: pill «работа», typed «д», suggestions «выходной», «дача», «дом», «здоровье».
  - 50-task-modal (D/L, D/D, M/L, M/D): all four planned rows of 8.5 at once: «Повтор» «Без повтора», «План» «Не запланирована», «Важность» «По тегам», «Теги» «работа» (decision of this task: the modal is resized once; 047 and 048 do not touch 50).
  - 80-settings, all four variants: the section «Теги» with the eight seed Tags and their details (10.5).
  - 82-settings-tag-edit (D/L), new: 9.19 for «нет сил».
  - 83-settings-tag-delete (D/L), new: 9.20 for «работа»: «Тег используется в 6 задачах и 1 правиле дня. Удалить?» (the C1 count part is drawn here too: one frame, one string).

## Out of scope

- The Pool icon on 20 and 21 (047), the Recurrence icon on 21 and 39 (048), the other sections of 80 (045, 048, 050).
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 20, 21, 22, 34, 39, 45, 50, 80, 82, 83 |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phase B (044 rule 11) |
| `docs/tasks/046-plan-design-tags.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Board | 1–3 | AC-1–AC-3 | 3 (+ `design.pen`) |
| B — Task modal and Settings | 4–6 | AC-4–AC-7 | 4 (+ `design.pen`) |

Commits: `docs(design): Tags and Importance on the Board [task-046 part A]`, `docs(design): Tags in the Task modal and Settings [task-046 part B]`.

## Steps

1. Start check (044 rule 2). Read brief 7.1, 7.3, 7.6, 7.7, 12.1 #17, §13 rows 20–22, 34, 39; product.md P-12, P-23; seed.md "Card Tag chips", "Importance", "Tag filter".
2. Enable the Card parts through instance overrides (044 rule 4) and set the Tag text per Card; add the Tag filter; draw 34.
3. Review (rule 10), rule 11, commit Part A.
4. Start check. Read brief 8.1, 8.5, 8.8, 9.19, 9.20, 10.5 «Теги», 12.1 #21 and #30, §13 rows 45, 50, 80, 82, 83; seed.md "Tag use".
5. Draw 45, the four rows of 50, «Теги» in 80, then 82 and 83.
6. Review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Every Card of 20, 21, 22 shows the Tag chips and the Importance icon of seed.md; Cards without Tags show no Tag row. | seed.md "Card Tag chips", "Importance"; the Owner |
| AC-2 | 39 shows the phase B part of its §13 row. | brief §13 row 39; the Owner |
| AC-3 | 34 shows the filter «дом», the hint and the counts «3 из 4», «1 из 1», «1 из 1». | seed.md "Tag filter"; the Owner |
| AC-4 | 45 shows the 8.8 suggestions; 50 shows the four planned rows in all four variants. | brief 8.5, 8.8; the Owner |
| AC-5 | 80 shows «Теги» with eight rows in name order and their details. | seed.md "Tags (phase B)", brief 10.5; the Owner |
| AC-6 | 82 and 83 show 9.19 and 9.20 with the seed values. | brief 9.19, 9.20, seed.md "Tag use"; the Owner |
| AC-7 | README §1 has rows 34, 45, 82, 83 and updated rows 20, 21, 22, 39, 50, 80; the saved `design.pen` exports frame 34 headless. | README diff; Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<34 node id>\"], \"png\", \".dsh/.state/design/046\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/046/scratch.pen --in docs/design/design.pen
```

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- Enable the Tag row, the Importance icon and the chips per instance; never edit the Card component here. If the Card component needs a change, stop: rule 4 and the start check apply first, and the change goes into the Report.
- Tag chips are in name order, at most 3, then «+N» (P-23); no seed Card has more than 3 Tags, only the design-only «Разобрать балкон» of 39 shows «+2».
