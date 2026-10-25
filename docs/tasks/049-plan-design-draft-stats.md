# 049 — Planning design: the Plan draft (phase C2) and Statistics (phase E)

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Sixth group of the planning design (044 has the context and the "Pencil session rules"). Phase C2 adds the Plan draft: the Instance proposes Tasks for one date and the Owner accepts or removes each (product.md P-25, ADR 0006). Phase E adds the page «Статистика» at `/stats` (P-28) and the kind of a Final column, completion or cancellation (P-6).

## Goal

The frames of phases C2 and E in brief §13 exist or show their phase changes, and the Owner approved them.

## Dependencies

- 048.
- The Pencil session of 044 "Pencil session rules".

## In scope

- Part A — phase C2:
  - 16-plan-draft (D/L), new: D+1 «Завтра» after «Предложить план»: the 10.7 Plan draft data: «Предложенный план» with five Tasks and their reason chips («Не сделано 13 окт.», red «Просрочена», «Запас 2 д», «Запас 7 д», «Тег дня: работа»), «Принять всё», «Принять», «Убрать»; «План (0)» with «Добавить из пула»; sidebar «План» active.
  - After the Owner approves the block title: add «Предложенный план» (Plan draft) to the P-20 labels of the planned terms in product.md (planning review finding 37).
- Part B — phase E:
  - 72-stats-default (D/L, D/D, M/L), new: the 10.8 Statistics data: «8 недель»; «Время по тегам» with the note, four series and the legend; «По проектам» off; «Выполнено за неделю», «Выполнено после срока», «Точность оценок»; sidebar «Статистика» active.
  - 73-stats-empty (D/L), new: fresh Instance, no seed: «8 недель»; `EmptyState` «Пока мало данных»; the sidebar without Projects (as 13).
  - 28-board-column-menu (D/L): «Выполнено» checked and «Отменено» under «Финальная колонка» (9.2).

## Out of scope

- The Conflicts block (050); the C1 frames (047).
- Anything under `web/`, `api/`, `internal/`; seed.md. product.md only for the P-20 label above.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 16, 28, 72, 73 |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases C2 and E (044 rule 11) |
| `docs/spec/product.md` | modify | P-20: «Предложенный план» |
| `docs/tasks/049-plan-design-draft-stats.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase C2 | 1–3 | AC-1, AC-2 | 4 (+ `design.pen`) |
| B — phase E | 4–6 | AC-3–AC-6 | 4 (+ `design.pen`) |

Commits: `docs(design): Plan draft frame [task-049 part A]`, `docs(design): Statistics frames and Final column kinds [task-049 part B]`.

## Steps

1. Start check (044 rule 2). Read brief 10.7 (Plan draft rules and the "Plan draft data" table), 12.1 #24, §13 row 16; product.md P-25; seed.md "Plan draft".
2. Draw 16 from the Day plan parts and the blue-light header bar of 044.
3. Review (rule 10), rule 11 and the P-20 label, commit Part A.
4. Start check. Read brief 3.2 (chart colors), 9.2, 10.8, 12.1 #18 and #25, §13 rows 28, 72, 73; product.md P-6, P-28; seed.md "Statistics".
5. Draw 72 in three variants and 73 from the Statistics parts of 044; add the kind items to 28.
6. Review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 16 shows the five draft Tasks in the seed order with their reason chips, «Просрочена» in `--mj-overdue`, and «План (0)». | seed.md "Plan draft", brief 10.7; the Owner |
| AC-2 | product.md P-20 lists «Предложенный план», and brief 12.2 no longer marks it **pending** (only after the Owner's approval). | product.md and brief diff; the Owner |
| AC-3 | 72 shows the four blocks with the seed values, in three variants; the series colors follow brief 3.2 and 10.8. | seed.md "Statistics", brief 10.8; the Owner |
| AC-4 | 73 shows «8 недель» and «Пока мало данных». | brief 10.8; the Owner |
| AC-5 | 28 shows «Выполнено» checked and «Отменено» under «Финальная колонка»; «Пул для плана» stays disabled. | brief 9.2, seed.md "Column ⋯ menus"; the Owner |
| AC-6 | README §1 has rows 16, 72, 73 and an updated row 28; the saved `design.pen` exports frame 72 D/L headless. | README diff; Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<72 D light node id>\"], \"png\", \".dsh/.state/design/049\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/049/scratch.pen --in docs/design/design.pen
```

Part A exports the 16 D light node instead of 72: 72 is drawn only in Part B.

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- The Statistics values hold at the seed `now`, a Wednesday; every seed Time entry and completion falls in W41 or W42 (seed.md "Statistics").
- Pencil draws the bar chart from rectangles and text: keep the 10.8 numbers (bar width, radius, grid lines, ticks), not a chart library look.
