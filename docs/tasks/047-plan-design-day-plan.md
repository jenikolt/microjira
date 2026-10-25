# 047 — Planning design: the Day plan and Pool columns (phase C1)

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Fourth group of the planning design (044 has the context and the "Pencil session rules"). Phase C1 adds the Plan date of a Task, the Pool column of a Project, Day rules with Day capacity, Slack and the page «План» at `/plan` (product.md P-24, P-3, ADR 0006). 044 built the Day plan parts, the Pool icon and the «План» row; this task draws the page and turns the Pool icon on.

## Goal

The frames of phase C1 in brief §13 exist or show their phase changes, and the Owner approved them.

## Dependencies

- 046.
- The Pencil session of 044 "Pencil session rules".

## In scope

- Part A — the Plan page (sidebar «План» active on every frame of it):
  - 14-plan-today (D/L, D/D, M/L, M/D), new: the 10.7 Day plan data: toolbar «‹ Сегодня ›», «Предложить план» (the C2 button is drawn here, as §13 row 14 says), «Правила дней»; day header «работа», «3 ч 30 мин из 4 ч»; «Не сделано раньше (1)» with «На сегодня» and «Убрать из плана»; «План (4)» with Slack, «без оценки» and the dimmed Completed «Заменить лампочку в коридоре»; «Добавить из пула».
  - 15-plan-empty (D/L), new: «Завтра», «работа», «0 мин из 4 ч», the empty track, `EmptyState` «На этот день задач нет» + «Добавить из пула».
  - 17-plan-add-pool (D/L), new: 9.16 with five rows, «Разобрать балкон» and «Настроить резервное копирование ноутбука» checked, «Добавить» enabled.
  - 18-plan-day-rules (D/L), new: 9.17 with «4 ч» and the three seed rules under 9.18 for «выходной»: «Правило дня», pill «выходной», «Сб» and «Вс» checked, no dates, «2 ч».
- Part B — Board and Task modal:
  - 20-board-work (D/L, D/D) and 21-board-home (D/L, M/L, M/D): the Pool icon on «Бэклог» and on «Сделать», also in the mobile tab «Сделать 4».
  - 28-board-column-menu (D/L): «Пул для плана» disabled (9.2).
  - 29-board-card-menu (D/L, M/L): «В план…» (calendar-plus) after «Открыть» (9.3).
  - 36-column-menu-pool (D/L), new: ⋯ of «Сделать» on «Дом»: «Переименовать», «Финальная колонка» disabled, «Пул для плана» checked, «Сдвинуть влево» disabled, «Сдвинуть вправо», «Удалить»; the inbox icon in the «Сделать» header.
  - 46-task-plan-picker (D/L), new: 8.6 on «Написать ТЗ на лендинг»: presets «Сегодня», «Завтра», «Понедельник», «Убрать»; «Октябрь 2026», the days before 14 Oct disabled, no day selected.

## Out of scope

- The Plan draft (049) and the Conflicts block (050); the Final kind items of 28 (049); the rows of 50 (drawn in 046).
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 14, 15, 17, 18, 20, 21, 28, 29, 36, 46 |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phase C1 (044 rule 11) |
| `docs/tasks/047-plan-design-day-plan.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Plan page | 1–3 | AC-1–AC-4 | 3 (+ `design.pen`) |
| B — Board and Task modal | 4–6 | AC-5–AC-8 | 4 (+ `design.pen`) |

Commits: `docs(design): Day plan page frames [task-047 part A]`, `docs(design): Pool columns and planning from the Board [task-047 part B]`.

## Steps

1. Start check (044 rule 2). Read brief 6.1, 10.7 (the Day plan parts, the mobile layout and the "Day plan data" table), 9.16, 9.17, 9.18, 12.1 #22 and #29, §13 rows 14, 15, 17, 18; product.md P-24; seed.md "Day rules (phase C1)", "Day capacity and date Tags", "Today's Day plan", "Slack", "Other Day plans", "Pool columns".
2. Draw 14 in four variants, then 15, 17 and 18 (9.18 opens over 9.17, `Modal.Stack`).
3. Review (rule 10), rule 11, commit Part A.
4. Start check. Read brief 7.2, 7.6, 8.6, 9.2, 9.3, 12.1 #26, §13 rows 20, 21, 28, 29, 36, 46; product.md P-3.
5. Enable the Pool icon per instance (044 rule 4); add the two menu items; draw 36 and 46.
6. Review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 14 shows the 10.7 Day plan data in all four variants: header «работа» «3 ч 30 мин из 4 ч», «Не сделано раньше (1)», «План (4)» in the seed order with «Запас 3 д», «Запас 0 д», «Запас 3 д» and the dimmed Completed row. | seed.md "Today's Day plan", "Slack"; the Owner |
| AC-2 | 15 shows «Завтра», «0 мин из 4 ч» and the `EmptyState`. | seed.md "Other Day plans"; the Owner |
| AC-3 | 17 shows the five pool Tasks in seed order, two checked. | seed.md "Pool columns"; the Owner |
| AC-4 | 18 shows 9.17 with the three seed rules and 9.18 for «выходной». | seed.md "Day rules"; the Owner |
| AC-5 | 20 and 21 show the inbox icon on the two Pool columns, the mobile tab included. | seed.md "Pool columns"; the Owner |
| AC-6 | 28 shows «Пул для плана» disabled; 36 shows the §13 row 36 menu. | brief 9.2; the Owner |
| AC-7 | 29 shows «В план…» after «Открыть»; 46 shows the 8.6 presets and the disabled past days. | brief 8.6, 9.3; the Owner |
| AC-8 | README §1 has rows 14, 15, 17, 18, 36, 46 and updated rows 20, 21, 28, 29; the saved `design.pen` exports frame 14 D/L headless. | README diff; Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<14 D light node id>\"], \"png\", \".dsh/.state/design/047\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/047/scratch.pen --in docs/design/design.pen
```

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- The Day plan values hold at the seed `now`, a Wednesday (brief §13 bullet on weekdays); the mockup always shows that day.
- A Plan date has no state colors (8.1); only Slack below 0 and «Просрочена» use `--mj-overdue` (10.7). No seed Task on the Day plan of 14 is Overdue.
