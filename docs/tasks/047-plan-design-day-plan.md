# 047 — Planning design: the Day plan and Pool columns (phase C1)

## Context

Third group of the planning design in the mockup app (ADR 0008; brief §13 "Mockup order", brief §14 "Mockup session rules"). Phase C1 adds the Plan date of a Task, the Pool column of a Project, Day rules with Day capacity, Slack and the page «План» at `/plan` (product.md P-24, P-3, ADR 0006). This task builds the shared parts that phase C1 shows first: the sidebar item «План», the Day plan parts of brief 10.7, the Pool icon in the Column header and the mobile tab, and the Task modal row «План».

## Goal

The frames of phase C1 in brief §13 are registered in the mockup app or show their phase changes there, and the Owner approved them in the gallery.

## Dependencies

- 046.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- Part A — the Plan page (sidebar «План» active on every frame of it):
  - the sidebar item «План» (calendar-days) after «Сроки», no Badge (brief 6.1, P-19), on every frame with the sidebar or the mobile Drawer;
  - the Day plan parts of 10.7: the day header with Tag chips and the capacity bar (`Progress.Root`) and «3 ч 30 мин из 4 ч»; the desktop row (40 px) and the row with a warning line (56 px); the Completed row; the mobile two-line row;
  - 14-plan-today (D/L, D/D, M/L, M/D), new: the 10.7 Day plan data: toolbar «‹ Сегодня ›», «Предложить план» (the C2 button is drawn here, as §13 row 14 says), «Правила дней»; day header «работа», «3 ч 30 мин из 4 ч»; «Не сделано раньше (1)» with «На сегодня» and «Убрать из плана»; «План (4)» with Slack, «без оценки» and the dimmed Completed «Заменить лампочку в коридоре»; «Добавить из пула».
  - 15-plan-empty (D/L), new: «Завтра», «работа», «0 мин из 4 ч», the empty track, `EmptyState` «На этот день задач нет» + «Добавить из пула».
  - 17-plan-add-pool (D/L), new: 9.16 with five rows, «Разобрать балкон» and «Настроить резервное копирование ноутбука» checked, «Добавить» enabled.
  - 18-plan-day-rules (D/L), new: 9.17 with «4 ч» and the three seed rules under 9.18 for «выходной»: «Правило дня», pill «выходной», «Сб» and «Вс» checked, no dates, «2 ч».
- Part B — Board and Task modal:
  - 20-board-work (D/L, D/D) and 21-board-home (D/L, M/L, M/D): the Pool icon `inbox` 14 dimmed in the place of the Final icon on «Бэклог» and on «Сделать», also in the mobile tab «Сделать 4» (7.2, 7.6).
  - 28-board-column-menu (D/L): «Пул для плана» disabled (9.2).
  - 29-board-card-menu (D/L, M/L): «В план…» (calendar-plus) after «Открыть» (9.3).
  - 36-column-menu-pool (D/L), new: ⋯ of «Сделать» on «Дом»: «Переименовать», «Финальная колонка» disabled, «Пул для плана» checked, «Сдвинуть влево» disabled, «Сдвинуть вправо», «Удалить»; the inbox icon in the «Сделать» header.
  - 46-task-plan-picker (D/L), new: 8.6 on «Написать ТЗ на лендинг»: presets «Сегодня», «Завтра», «Понедельник», «Убрать»; «Октябрь 2026», the days before 14 Oct disabled, no day selected.
  - 50-task-modal (D/L, D/D, M/L, M/D): the planned row «План» «Не запланирована» of 8.5 (Button row with calendar-days 16, in the style of «Срок»), in the Task modal override of 046.

## Out of scope

- The Plan draft (049) and the Conflicts block (050); the Final kind items of 28 (049); the rows «Важность», «Теги» (046) and «Повтор» (048) of 50.
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the router, the sidebar, the Plan page, the Column header and menus, the Card menu and the Task modal; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 14, 15, 17, 18, 20, 21, 28, 29, 36, 46, 50 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phase C1 (rule 11) |
| `docs/tasks/047-plan-design-day-plan.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Plan page | 1–3 | AC-1–AC-4, AC-9 | about 12 |
| B — Board and Task modal | 4–6 | AC-5–AC-8, AC-10 | about 10 |

Commits: `feat(mockups): Day plan page frames [task-047 part A]`, `feat(mockups): Pool columns and planning from the Board [task-047 part B]`.

## Steps

1. Start check (brief §14 rule 2). Read brief 6.1, 10.7 (the Day plan parts, the mobile layout and the "Day plan data" table), 9.16, 9.17, 9.18, 12.1 #22 and #29, §13 rows 14, 15, 17, 18; product.md P-24; seed.md "Day rules (phase C1)", "Day capacity and date Tags", "Today's Day plan", "Slack", "Other Day plans", "Pool columns"; the `docs/spec/api-planned.md` blocks of phase C1.
2. Build the sidebar item, the route `/plan` and the Day plan parts; then 14 in four variants, 15, 17 and 18 (9.18 opens over 9.17, `Modal.Stack`) (rules 3–8).
3. Gate (rule 9), review in the gallery (rule 10), rule 11, commit Part A (rule 12).
4. Start check. Read brief 7.2, 7.6, 8.1, 8.5, 8.6, 9.2, 9.3, 12.1 #26, §13 rows 20, 21, 28, 29, 36, 46, 50; product.md P-3.
5. Build the Pool icon, the two menu items, 36, 46 and the row «План» of 50.
6. Gate, review, rule 11, Report, commit Part B, status `review`.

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
| AC-8 | README §1 has rows 14, 15, 17, 18, 36, 46 and updated rows 20, 21, 28, 29, 50; the registry has 14, 15, 17, 18, 36 and 46 with their §13 variants, and `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |
| AC-9 | Every frame with the sidebar or the mobile Drawer shows «План» after «Сроки» (6.1). | brief 6.1; the Owner, from the PNGs of 10, 21 M/L, 80 D/D and 94 |
| AC-10 | 50 shows the row «План» «Не запланирована» in all four variants. | brief 8.5; the Owner |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the Part commit (brief §14 rule 12).

## Notes for the worker

- The Day plan values hold at the seed `now`, a Wednesday (brief §13 bullet on weekdays); the mockup always shows that day.
- A Plan date has no state colors (8.1); only Slack below 0 and «Просрочена» use `--mj-overdue` (10.7). No seed Task on the Day plan of 14 is Overdue.
- The sidebar item changes every frame with the sidebar (brief §13: «План» on every such frame); that is the planned change of phase C1. The Pool icon shows only on a Pool column: a frame without one looks as before (rule 5).
- `Progress`, `SegmentedControl`, `NumberInput` and `Chip` are used stock.
