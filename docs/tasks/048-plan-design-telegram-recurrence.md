# 048 — Planning design: Telegram settings (phase T) and Recurrence (phase P)

> **Status note (2026-10-25):** ADR 0008 moved the frames from `design.pen` to the mockup app (`web/mockups/`). Task 065 rewrites this file for it; until then the Pencil text below is history and the task does not start.

## Context

Fifth group of the planning design (044 has the context and the "Pencil session rules"). Phase T adds quick capture from the Linked chat with its target Column, `/today` and the Owner's choice of Reminder buttons (product.md P-26); only the Settings part has a frame, the Bot messages have none. Phase P adds the Recurrence of a Task (P-27).

## Goal

The frames of phases T and P in brief §13 exist or show their phase changes, and the Owner approved them.

## Dependencies

- 047.
- The Pencil session of 044 "Pencil session rules".

## In scope

- Part A — phase T:
  - 80-settings, all four variants: in the Telegram section, `linked` state, the 10.5 additions with their defaults: «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях».
  - 84-settings-bot-buttons (D/L), new, design-only sheet: the Telegram section in the `linked` state with the 10.5 additions and the frame 84 data: «До срока» three buttons and «Добавить кнопку», «Срок наступил» six buttons. Frame as 81: 1440 wide, height = content, body background, no app shell, a 640 px column at 24 px padding, no captions.
- Part B — phase P:
  - 47-task-recurrence (D/L), new: 8.7 on «Оплатить коммунальные услуги» of «Дом»: «Каждый месяц» checked; the row reads «Каждый месяц».
  - 21-board-home (D/L, M/L, M/D): the `repeat` icon on «Оплатить коммунальные услуги».
  - 39-card-states (D/L, D/D): the `repeat` icon on «Оплатить коммунальные услуги».

## Out of scope

- Bot message mockups (no frame in §13); the other sections of 80; the «Повтор» row of 50 (drawn in 046).
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | frames 21, 39, 47, 80, 84 |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases T and P (044 rule 11) |
| `docs/tasks/048-plan-design-telegram-recurrence.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase T | 1–3 | AC-1, AC-2, AC-5 | 3 (+ `design.pen`) |
| B — phase P | 4–6 | AC-3–AC-5 | 4 (+ `design.pen`) |

Commits: `docs(design): Telegram capture and Reminder button settings [task-048 part A]`, `docs(design): Recurrence frames [task-048 part B]`.

## Steps

1. Start check (044 rule 2). Read brief 10.5 (Telegram additions, frame 84 data), 12.1 #20, §13 rows 80 and 84; product.md P-16.4, P-26.1, P-26.3.
2. Add the Telegram additions to 80 in four variants; draw 84 from the bot button item of 044.
3. Review (rule 10). The Bot strings of P-16.4 and P-26 have no frame; the Owner approved them on 2026-10-23 (brief 12.2, Q37). Rule 11, commit Part A.
4. Start check. Read brief 7.3, 8.7, 12.1 #27, §13 rows 21, 39, 47; product.md P-27; seed.md "Recurrence".
5. Draw 47; enable the Recurrence icon per instance on 21 and 39 (044 rule 4).
6. Review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 80 shows «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях» with the P-26.3 defaults, only in the `linked` state, in all four variants. | brief 10.5, product.md P-26.1, P-26.3; the Owner |
| AC-2 | 84 shows the frame 84 data in the 81 frame format. | brief 10.5, §13 row 84; the Owner |
| AC-3 | 47 shows «Каждый месяц» checked and the row label «Каждый месяц». | brief 8.7, seed.md "Recurrence"; the Owner |
| AC-4 | 21 (three variants) and 39 (two variants) show `repeat` on «Оплатить коммунальные услуги» between meta items 4 and 5. | brief 7.3; the Owner |
| AC-5 | README §1 has rows 47, 84 and updated rows 21, 39, 80; the saved `design.pen` exports frame 84 headless. | README diff; Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<84 node id>\"], \"png\", \".dsh/.state/design/048\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/048/scratch.pen --in docs/design/design.pen
```

## Definition of Done

Global DoD in AGENTS.md. No code. Every acceptance criterion names its oracle in the Report.

## Notes for the worker

- 84 and 81 are design-only sheets: no app shell, and the A-15 screenshot spec skips them.
- The Owner asked for the Reminder button setting in the planning session (Q11): P-26.3 gives the button list, its order and the limit of 6, two per row.
