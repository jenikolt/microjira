# 049 — Planning design: the Plan draft (phase C2) and Statistics (phase E)

## Context

Fifth group of the planning design in the mockup app (ADR 0008; brief §13 "Mockup order", brief §14 "Mockup session rules"). Phase C2 adds the Plan draft: the Instance proposes Tasks for one date and the Owner accepts or removes each (product.md P-25, ADR 0006). Phase E adds the page «Статистика» at `/stats` (P-28) and the kind of a Final column, completion or cancellation (P-6). This task builds the shared parts these phases show first: the Plan draft group bar and the reason chip, the sidebar item «Статистика», the chart variables of brief 3.2 and the Statistics block with its chart, legend and tooltip.

## Goal

The frames of phases C2 and E in brief §13 are registered in the mockup app or show their phase changes there, and the Owner approved them in the gallery.

## Dependencies

- 048.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- Part A — phase C2:
  - the Plan draft group bar (fill `--mantine-color-blue-light`, sparkles 14 primary) and the reason chip (the Tag chip shape on `--mantine-color-blue-light`) with its overdue form (10.7);
  - 16-plan-draft (D/L), new: D+1 «Завтра» after «Предложить план»: the 10.7 Plan draft data: «Предложенный план» with five Tasks and their reason chips («Не сделано 13 окт.», red «Просрочена», «Запас 2 д», «Запас 7 д», «Тег дня: работа»), «Принять всё», «Принять», «Убрать»; «План (0)» with «Добавить из пула»; sidebar «План» active.
  - After the Owner approves the block title: add «Предложенный план» (Plan draft) to the P-20 labels of the planned terms in product.md (planning review finding 37).
- Part B — phase E:
  - the sidebar item «Статистика» (chart-column) after «Журнал времени», no Badge (brief 6.1), on every frame with the sidebar or the mobile Drawer;
  - the chart variables `--mj-chart-1` … `--mj-chart-6`, `--mj-chart-other`, `--mj-chart-none` with the light and dark values of brief 3.2, in a planned override of the theme module;
  - the Statistics block of 10.8 (glass, brief §2) with its title row and `Switch` «По проектам»; a stacked bar chart (bars at most 24 px wide, top radius 4, horizontal grid lines only, solid 1 px `--mj-border`, axis ticks 11/16 dimmed); the legend; the tooltip;
  - 72-stats-default (D/L, D/D, M/L), new: the 10.8 Statistics data: «8 недель»; «Время по тегам» with the note, four series and the legend; «По проектам» off; «Выполнено за неделю», «Выполнено после срока», «Точность оценок»; sidebar «Статистика» active.
  - 73-stats-empty (D/L), new: fresh Instance, no seed: «8 недель»; `EmptyState` «Пока мало данных»; the sidebar without Projects (as 13).
  - 28-board-column-menu (D/L): «Выполнено» checked and «Отменено» under «Финальная колонка» (9.2).

## Out of scope

- The Conflicts block (050); the C1 frames (047).
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; seed.md. product.md only for the P-20 label above.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Plan page, the router, the sidebar, the theme, the Statistics page and the Column menu; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 16, 28, 72, 73 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows of those frames; §2 the chart variables; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases C2 and E (rule 11) |
| `docs/spec/product.md` | modify | P-20: «Предложенный план» |
| `docs/tasks/049-plan-design-draft-stats.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase C2 | 1–3 | AC-1, AC-2 | about 8 |
| B — phase E | 4–6 | AC-3–AC-8 | about 12 |

Commits: `feat(mockups): Plan draft frame [task-049 part A]`, `feat(mockups): Statistics frames and Final column kinds [task-049 part B]`.

## Steps

1. Start check (brief §14 rule 2). Read brief 10.7 (Plan draft rules and the "Plan draft data" table), 12.1 #24, §13 row 16; product.md P-25; seed.md "Plan draft"; the `docs/spec/api-planned.md` blocks of phase C2.
2. Build the group bar and the reason chip in the Plan page override of 047, then 16 (rules 3–8).
3. Gate (rule 9), review in the gallery (rule 10), rule 11 and the P-20 label, commit Part A (rule 12).
4. Start check. Read brief 2, 3.2 (chart colors), 6.1, 9.2, 10.8, §11, 12.1 #18 and #25, §13 rows 28, 72, 73; product.md P-6, P-28; seed.md "Statistics"; the `docs/spec/api-planned.md` blocks of phase E.
5. Build the sidebar item, the chart variables, the route `/stats` and the Statistics parts; then 72 in three variants and 73; add the kind items to 28.
6. Gate, review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 16 shows the five draft Tasks in the seed order with their reason chips, «Просрочена» in `--mj-overdue`, and «План (0)». | seed.md "Plan draft", brief 10.7; the Owner |
| AC-2 | product.md P-20 lists «Предложенный план», and brief 12.2 no longer marks it **pending** (only after the Owner's approval). | product.md and brief diff; the Owner |
| AC-3 | 72 shows the four blocks with the seed values, in three variants; the series colors follow brief 3.2 and 10.8. | seed.md "Statistics", brief 10.8; the Owner |
| AC-4 | 73 shows «8 недель» and «Пока мало данных». | brief 10.8; the Owner |
| AC-5 | 28 shows «Выполнено» checked and «Отменено» under «Финальная колонка»; «Пул для плана» stays disabled. | brief 9.2, seed.md "Column ⋯ menus"; the Owner |
| AC-6 | README §1 has rows 16, 72, 73 and an updated row 28; the registry has 16, 72 and 73 with their §13 variants, and `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |
| AC-7 | Every frame with the sidebar or the mobile Drawer shows «Статистика» after «Журнал времени» (6.1). | brief 6.1; the Owner, from the PNGs of 10, 21 M/L, 80 D/D and 94 |
| AC-8 | The chart variables equal brief 3.2, light and dark, and README §2 lists them. | brief 3.2; README diff |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the Part commit (brief §14 rule 12).

## Notes for the worker

- The Statistics values hold at the seed `now`, a Wednesday; every seed Time entry and completion falls in W41 or W42 (seed.md "Statistics").
- Brief §11 names `@mantine/charts` `BarChart`, and brief 12.3 says that A-2 has no pin for it or for `recharts` yet. Adding them, even for the mockup app, is a dependency change: ask the Owner before Part B (AGENTS.md "Ambiguity"). Either way, keep the 10.8 numbers (bar width, radius, grid lines, ticks).
- The sidebar item changes every frame with the sidebar (brief §13: «Статистика» on every such frame); that is the planned change of phase E.
