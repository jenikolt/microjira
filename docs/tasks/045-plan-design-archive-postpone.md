# 045 — Planning design: auto-archive (phase A) and Postpone from the web (phase R)

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Second group of the planning design (044 has the context and the "Pencil session rules"). Phase A archives a Completed Task that has not changed for the Owner-set number of days (P-13) and tells the Task modal when a save hits a Task archived meanwhile (P-15). Phase R adds «Перенести срок» to the web app (P-7): «На завтра», «На понедельник», «Через неделю», for Tasks with a Deadline that are not Completed.

## Goal

The frames of phases A and R in brief §13 exist or show their phase changes, and the Owner approved them.

## Dependencies

- 063, 064 and 065: the v1 frames in the mockup app (044, ADR 0008), and this file rewritten for it.
- The Pencil session of 044 "Pencil session rules".

## In scope

- Part A — phase A:
  - 80-settings, all four variants (D/L, D/D, M/L, M/D): the section «Архив» of brief 10.5 with «Архивировать выполненные задачи» «Через 7 дней» and its description, in the P-18 section order. The frame height follows the content.
  - 48-task-auto-archived (D/L), new: brief 8.9 on «Заменить лампочку в коридоре» of «Дом»: the red notification «Задача ушла в архив. Изменения не сохранены.» and the Archived view of the Task modal («Задача в архиве», «Восстановить», «Удалить»), the layout of 55-task-archived.
- Part B — phase R:
  - 11-agenda-row-menu (D/L): the menu of 9.4 with «Готово» and «Перенести срок» (calendar-chevrons-right) with its chevron; the sub-menu closed.
  - 35-card-postpone (D/L), new: the «Дом» Board, ⋯ of «Оплатить коммунальные услуги» open (9.3), «Перенести срок» hovered with its sub-menu «На завтра», «На понедельник», «Через неделю» (9.15).
  - 29-board-card-menu (D/L, M/L): «Перенести срок» with its chevron (desktop); mobile: the label and the three inline items (9.15).

## Out of scope

- The other phase changes of 80 (T, B, D: 046, 048, 050) and of 29 («В план…», C1: 047).
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 11, 29, 35, 48, 80 |
| `docs/design/README.md` | modify | §1 rows 11, 29, 35, 48, 80; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases A and R (044 rule 11) |
| `docs/tasks/045-plan-design-archive-postpone.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase A | 1–3 | AC-1, AC-2, AC-5 | 3 (+ `design.pen`) |
| B — phase R | 4–6 | AC-3–AC-5 | 4 (+ `design.pen`) |

Commits: `docs(design): auto-archive frames [task-045 part A]`, `docs(design): Postpone from the web frames [task-045 part B]`.

## Steps

1. Start check (044 rule 2). Read brief 8.9, 10.5 «Архив», §13 rows 48 and 80, product.md P-13 and P-15.
2. Draw 80 «Архив» in the four variants; draw 48 (rules 6–9).
3. Review (rule 10), rule 11, commit Part A.
4. Start check. Read brief 9.3, 9.4, 9.15, 12.1 #16, §13 rows 11, 29 and 35, product.md P-7.
5. Draw 11, 35 and the R change of 29.
6. Review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 80 shows «Архив» «Через 7 дней» with its description in all four variants. | brief 10.5 and §13 row 80; the Owner |
| AC-2 | 48 shows the 8.9 notification text and the Archived Task modal of «Заменить лампочку в коридоре». | brief 8.9, product.md P-15; the Owner |
| AC-3 | 11 and 29 show «Перенести срок» per 9.4 and 9.15; 29 mobile shows the label and three items. | brief 9.4, 9.15; the Owner |
| AC-4 | 35 shows the sub-menu «На завтра», «На понедельник», «Через неделю» from the ⋯ of «Оплатить коммунальные услуги». | brief 9.15, §13 row 35; the Owner |
| AC-5 | README §1 has rows 35 and 48 and updated rows 11, 29, 80; the saved `design.pen` exports frame 48 headless. | README diff; Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<48 node id>\"], \"png\", \".dsh/.state/design/045\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/045/scratch.pen --in docs/design/design.pen
```

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- 48 reaches its state through a manual archive in a second tab (§13 row 48); the frame looks the same as an auto-archive.
- «Перенести срок» shows only for a Task with a Deadline that is not Completed (P-7): «Оплатить коммунальные услуги» and «Написать ТЗ на лендинг» both qualify.
