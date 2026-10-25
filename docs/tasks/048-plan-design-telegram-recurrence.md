# 048 — Planning design: Telegram settings (phase T) and Recurrence (phase P)

## Context

Fourth group of the planning design in the mockup app (ADR 0008; brief §13 "Mockup order", brief §14 "Mockup session rules"). Phase T adds quick capture from the Linked chat with its target Column, `/today` and the Owner's choice of Reminder buttons (product.md P-26); only the Settings part has a frame, the Bot messages have none. Phase P adds the Recurrence of a Task (P-27). This task builds the shared parts these phases show first: the bot button item of «Кнопки в напоминаниях», the Recurrence icon on the Card and the Task modal row «Повтор».

## Goal

The frames of phases T and P in brief §13 are registered in the mockup app or show their phase changes there, and the Owner approved them in the gallery.

## Dependencies

- 047.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

## In scope

- Part A — phase T:
  - the bot button item of «Кнопки в напоминаниях» (10.5): the label with arrow-left, arrow-right and x ActionIcons, 14 dimmed;
  - 80-settings, all four variants: in the Telegram section, `linked` state, the 10.5 additions with their defaults: «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях».
  - 84-settings-bot-buttons (D/L), new, design-only sheet: the Telegram section in the `linked` state with the 10.5 additions and the frame 84 data: «До срока» three buttons and «Добавить кнопку», «Срок наступил» six buttons. Frame as 81: 1440 wide, height = content, body background, no app shell, a 640 px column at 24 px padding, no captions.
- Part B — phase P:
  - 47-task-recurrence (D/L), new: 8.7 on «Оплатить коммунальные услуги» of «Дом»: «Каждый месяц» checked; the row reads «Каждый месяц».
  - 21-board-home (D/L, M/L, M/D): the `repeat` icon on «Оплатить коммунальные услуги», 12 px between meta items 4 and 5 (7.3).
  - 39-card-states (D/L, D/D): the `repeat` icon on «Оплатить коммунальные услуги».
  - 50-task-modal (D/L, D/D, M/L, M/D): the planned row «Повтор» «Без повтора» of 8.5 (Button row with repeat 16, in the style of «Срок»), in the Task modal override of 046.

## Out of scope

- Bot message mockups (no frame in §13); the other sections of 80; the rows «Важность», «Теги» (046) and «План» (047) of 50.
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Settings Telegram section, the Card and the Task modal; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 21, 39, 47, 50, 80, 84 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows of those frames; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases T and P (rule 11) |
| `docs/tasks/048-plan-design-telegram-recurrence.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase T | 1–3 | AC-1, AC-2, AC-5 | about 8 |
| B — phase P | 4–6 | AC-3–AC-6 | about 9 |

Commits: `feat(mockups): Telegram capture and Reminder button settings [task-048 part A]`, `feat(mockups): Recurrence frames [task-048 part B]`.

## Steps

1. Start check (brief §14 rule 2). Read brief 10.5 (Telegram additions, frame 84 data), 12.1 #20, §13 rows 80 and 84; product.md P-16.4, P-26.1, P-26.3; the `docs/spec/api-planned.md` blocks of phase T.
2. Build the bot button item, the Telegram additions of 80 in four variants and 84 (a design-only sheet with its own `element`, as 81) (rules 3–8).
3. Gate (rule 9), review in the gallery (rule 10). The Bot strings of P-16.4 and P-26 have no frame; the Owner approved them on 2026-10-23 (brief 12.2, Q37). Rule 11, commit Part A (rule 12).
4. Start check. Read brief 7.3, 8.1, 8.5, 8.7, 12.1 #27, §13 rows 21, 39, 47, 50; product.md P-27; seed.md "Recurrence".
5. Build 47, the Recurrence icon on 21 and 39, and the row «Повтор» of 50.
6. Gate, review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 80 shows «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях» with the P-26.3 defaults, only in the `linked` state, in all four variants. | brief 10.5, product.md P-26.1, P-26.3; the Owner |
| AC-2 | 84 shows the frame 84 data in the 81 frame format. | brief 10.5, §13 row 84; the Owner |
| AC-3 | 47 shows «Каждый месяц» checked and the row label «Каждый месяц». | brief 8.7, seed.md "Recurrence"; the Owner |
| AC-4 | 21 (three variants) and 39 (two variants) show `repeat` on «Оплатить коммунальные услуги» between meta items 4 and 5. | brief 7.3; the Owner |
| AC-5 | README §1 has rows 47, 84 and updated rows 21, 39, 50, 80; the registry has 47 and 84 with their §13 variants, and `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |
| AC-6 | 50 shows the row «Повтор» «Без повтора» in all four variants. | brief 8.5; the Owner |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the Part commit (brief §14 rule 12).

## Notes for the worker

- 84 and 81 are design-only sheets: no app shell, and the A-15 screenshot spec skips them; `mockups:shots` still writes their PNGs.
- The Owner asked for the Reminder button setting in the planning session (Q11): P-26.3 gives the button list, its order and the limit of 6, two per row.
- The Recurrence icon shows only on a Task with a Recurrence: every other Card looks as before (rule 5).
