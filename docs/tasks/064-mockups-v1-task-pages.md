# 064 — Mockups of the v1 frames: Task modal, Archive, Timesheet and Settings

## Context

044 built the mockup app (ADR 0008) and 063 registered the v1 shell and Board frames. This task registers the remaining v1 frames of brief §13: the Task modal (50–59), the Archive (60–61), the Timesheet (70–71) and Settings (80–81). After it, the gallery shows the whole v1 app, and the planning tasks 045–050 change these frames through planned overrides.

## Goal

The gallery shows every v1 frame of brief §13 from 50 to 81 in its variants, and each one matches its §13 row.

## Dependencies

- 044. 063 is not needed: the two tasks touch different frames and may run in parallel; both edit `requests.json`, so the later one rebases its list on the earlier one.

## In scope

- Part A — Task modal: 50-task-modal (D/L, D/D, M/L, M/D), 51-task-modal-checklist, 52-task-deadline-picker, 53-task-overrun, 54-task-conflict, 55-task-archived, 56-task-lightbox, 57-task-delete, 58-task-move-project, 59-task-new.
  - The recorder records the Task, its Time entries and its Attachments, with the Attachment files and thumbnails, so the editor shows the seed images.
  - 54 uses a scenario instance: the Title saved through the API as «Написать ТЗ на лендинг (v2)» after the Task modal loaded the old version. The `play` steps then edit the Title to «Написать ТЗ на лендинг для акции» and save it with Enter. The fixture API answers this one save with the recorded 409 of the scenario.
- Part B — pages: 60-archive-list (D/L, M/L), 61-archive-empty, 70-timesheet-week (D/L, M/L), 71-timesheet-empty, 80-settings (D/L, D/D, M/L, M/D), and the design-only sheet 81-settings-telegram-states.
  - 80: the Telegram status `linked` and «Адрес приложения» «http://192.168.1.10:8080» come from a scenario instance (settings written through the API; the Telegram status of the harness fake Bot API). The last backup dated today 03:00 comes from the harness backup directory. When the harness cannot give a value, the frame shows the recorded real state, and the Report says which value is missing.
  - 81: a registry entry with its own element: the Telegram section of `web/src/features/settings/` five times, stacked as its §13 row says, each fed by a recorded or overridden status (`not_configured`, `token_invalid`, `none`, `pending`, `blocked`).

## Out of scope

- Any file under `web/src/` (as 063: a difference from §13 is a product bug in Follow-ups).
- Planning additions (045–050), the frames of 063.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/fixtures/requests.json` | modify | requests and scenario instances |
| `internal/httpapi/mockfixtures_test.go` | modify | scenarios of 54 and 80; binary Attachment answers |
| `web/mockups/fixtures/recorded/**` | generate | recorded answers |
| `web/mockups/src/frames/task-modal.ts` | create | Part A entries |
| `web/mockups/src/frames/archive.ts`, `timesheet.ts`, `settings.ts` | create | Part B entries |
| `web/mockups/src/frames/TelegramStatesSheet.tsx` | create | Part B sheet 81 |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Task modal | 1–3 | AC-1–AC-3, AC-6 | about 3 |
| B — Archive, Timesheet, Settings | 4–6 | AC-1, AC-4–AC-6 | about 5 |

Commits: `feat(mockups): Task modal frames [task-064 part A]`, `feat(mockups): Archive, Timesheet and Settings frames [task-064 part B]`.

## Steps

1. Read brief §8, §9.9, §9.12, §10.3–§10.5, §13 (the rows of this task) and seed.md.
2. Part A: the Task requests with Attachments, the scenario of 54, the entries and their `play` steps.
3. Check each variant in the gallery against its §13 row; screenshots into `docs/tasks/064-screens/part-A/`; commit Part A.
4. Part B: the Archive and Timesheet requests (`week=2026-W42`, `week=2026-W43`), the Settings scenario, sheet 81.
5. Check, screenshots into `part-B/`.
6. Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Each frame of the Part shows the "Shows" text of its brief §13 row with the seed values (8.5 rows 1–4, 10.3, 10.4, 10.5), in exactly the variants of its Files column. | brief §13, §8.5 and seed.md; the Owner in the gallery |
| AC-2 | 50 and 56 show the seed images of «Написать ТЗ на лендинг»; 53 shows the overrun Progress of «Обновить презентацию для клиента». | seed.md; brief 8.4, 8.5 |
| AC-3 | 54 shows the conflict `Alert` with «Загрузить новую версию», «Перезаписать» and the indicator «Не сохранено», reached by `play` steps over the recorded scenario. | brief §13 row 54; the Owner |
| AC-4 | 70 shows «Итого за неделю» «10 ч 55 мин»; 71 shows «19–25 окт.» and its `EmptyState`. | seed.md; brief §13 rows 70, 71 |
| AC-5 | 80 shows the four variants at full content height; 81 shows the five Telegram states in the §13 order. | brief §13 rows 80, 81, §10.5; the Owner |
| AC-6 | No frame logs a request warning; the registry guard of 044 passes. | browser console; `go tool task verify` |

## Verify

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. Recorded files are generated. Screenshots stay git-ignored.

## Notes for the worker

- A full-page frame (80) is captured at its content height, not at 900 px: the screenshot command takes the full page of the frame iframe.
- The Attachment files are binary recordings; keep them as the seed writes them (small generated images), so the recorded folder stays small.
