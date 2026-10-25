# 045 — Planning design: auto-archive (phase A) and Postpone from the web (phase R)

## Context

First group of the planning design in the mockup app (ADR 0008): the frames of brief §13 that the planning session of 2026-10-23 added or changed (product.md P-1), drawn as planned overrides in phase order (brief §13, "Mockup order"), under the "Mockup session rules" of brief §14. Phase A archives a Completed Task that has not changed for the Owner-set number of days (P-13) and tells the Task modal when a save hits a Task archived meanwhile (P-15). Phase R adds «Перенести срок» to the web app (P-7): «На завтра», «На понедельник», «Через неделю», for Tasks with a Deadline that are not Completed.

## Goal

The frames of phases A and R in brief §13 are registered in the mockup app or show their phase changes there, and the Owner approved them in the gallery.

## Dependencies

- 063, 064 and 065: the v1 frames in the mockup app (044, ADR 0008), and the documents and runners of the mockup process.
- Worked with `/design-mockup-task` and the Owner in the session (brief §14 rule 1); the task-orchestrator, the DeepSeek autopilot and the pi loop never run it.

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
- Any file under `web/src/` (brief §14 rule 4), `api/`, `internal/`; product.md, seed.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/planned/**` | create, modify | planned overrides of the Settings page, the Task modal and the Agenda and Card menus; planned types, pending strings and planned data (brief §14 rule 3) |
| `web/mockups/src/frames/*.ts` | modify | registry entries of 11, 29, 35, 48, 80 (rule 6) |
| `web/mockups/fixtures/requests.json`, `web/mockups/fixtures/recorded/**` | modify, generate | only when a frame needs a new v1 recording (rule 4) |
| `docs/design/README.md` | modify | §1 rows 11, 29, 35, 48, 80; §3 deviations |
| `docs/design/brief.md` | modify | approved marks of phases A and R (rule 11) |
| `docs/tasks/045-plan-design-archive-postpone.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — phase A | 1–3 | AC-1, AC-2, AC-5 | about 8 |
| B — phase R | 4–6 | AC-3–AC-5 | about 8 |

Commits: `feat(mockups): auto-archive frames [task-045 part A]`, `feat(mockups): Postpone from the web frames [task-045 part B]`.

## Steps

1. Start check (brief §14 rule 2). Read brief 8.9, 10.5 «Архив», §13 rows 48 and 80, product.md P-13 and P-15, and the `docs/spec/api-planned.md` blocks of phase A.
2. Build 80 «Архив» in the four variants and 48 (rules 3–8).
3. Gate (rule 9), review in the gallery (rule 10), rule 11, commit Part A (rule 12).
4. Start check. Read brief 9.3, 9.4, 9.15, 12.1 #16, §13 rows 11, 29 and 35, product.md P-7.
5. Build 11, 35 and the R change of 29 (rules 3–8).
6. Gate, review, rule 11, Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | 80 shows «Архив» «Через 7 дней» with its description in all four variants. | brief 10.5 and §13 row 80; the Owner |
| AC-2 | 48 shows the 8.9 notification text and the Archived Task modal of «Заменить лампочку в коридоре». | brief 8.9, product.md P-15; the Owner |
| AC-3 | 11 and 29 show «Перенести срок» per 9.4 and 9.15; 29 mobile shows the label and three items. | brief 9.4, 9.15; the Owner |
| AC-4 | 35 shows the sub-menu «На завтра», «На понедельник», «Через неделю» from the ⋯ of «Оплатить коммунальные услуги». | brief 9.15, §13 row 35; the Owner |
| AC-5 | README §1 has rows 35 and 48 and updated rows 11, 29, 80; the registry has 35 and 48 with their §13 variants, and `go tool task mockups:shots` writes their PNGs. | README diff, `registry.test.ts`; Verify commands |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. No product code: no file under `web/src/`. Every acceptance criterion names its oracle in the Report; the Owner approves the frames at the Part commit (brief §14 rule 12).

## Notes for the worker

- 48 reaches its state through its registry entry: the save of the edited Title answers the `task_archived` Problem through a frame override, and a planned override of the Task modal shows 8.9. The frame looks the same as an auto-archive.
- «Перенести срок» shows only for a Task with a Deadline that is not Completed (P-7): «Оплатить коммунальные услуги» and «Написать ТЗ на лендинг» both qualify.

## Report

### What changed

- **Part A — phase A** (`0c994b1`, `feat(mockups): auto-archive frames [task-045 part A]`):
  - 80-settings (D/L, D/D, M/L, M/D): the planned override `web/mockups/planned/src/features/settings/SettingsPage.tsx` adds the section «Архив» after «Уведомления» (P-18 order): «Архивировать выполненные задачи», a 200 px `Select` with the five P-13 options, the description under the input (400 px), saved at once like the notification fields. The value «Через 7 дней» comes from the frame override of `GET /api/v1/settings`: the recorded `settings-linked` answer plus `autoArchiveDays: 7` (api-planned.md A/2).
  - 48-task-auto-archived (D/L), new: the planned override `web/mockups/planned/src/features/task/useTaskAutosave.ts` handles 409 `task_archived` (brief 8.9): the patch is dropped, the red notification «Задача ушла в архив. Изменения не сохранены.» (triangle-alert) shows, the refetch brings the Archived view of 55. The 409 and the Archived Task are real recordings of the new instance `task-archived` (seed, then «В архив» on «Заменить лампочку в коридоре»; `requests.json`).
  - Planned strings: the planned overrides `web/mockups/planned/src/i18n/ru.ts` (the product dictionary plus the planned keys) and `i18n/t.ts` (a typed `t` over it).
  - Mockup infrastructure: `RequestOverride.after` (`web/mockups/src/frames/types.ts`, `src/fixtures/api.ts`): an override applies only once the frame page has sent a given request (48: the Archived GET after the PATCH). The frame page keeps notifications open (`<Notifications autoClose={false} />`, `src/frame/FrameApp.tsx`).
  - Docs: README §1 rows 48 (new) and 80, §3 deviations 16 and 17; brief §12.2 approval line.
- **Part B — phase R** (this commit, `feat(mockups): Postpone from the web frames [task-045 part B]`):
  - The planned override `web/mockups/planned/src/features/board/CardMenu.tsx`: `PostponeItems`, «Перенести срок» of 9.15 (calendar-chevrons-right) right after «Открыть», only for a Task with a Deadline that is not Completed; a desktop `Menu.Sub` of 180 px, a `Menu.Label` with three inline items on a touch layout. The targets come from the product `deadlinePresets` (tomorrow, next Monday, a week from today), so they follow the P-7 popover rule; a pick sends one PATCH with the new `deadlineDate`, the kept `deadlineTime` and `version`, then refreshes Task, Board, Agenda and Projects.
  - The planned override `web/mockups/planned/src/features/agenda/AgendaRow.tsx`: the ⋯ on every row (12.1 #16), «Готово» only with a Final column, then `PostponeItems`.
  - Frames: 11-agenda-row-menu and 29-board-card-menu get `phases: ['R']`; 35-card-postpone (D/L) is new (`web/mockups/src/frames/board-menus.ts`).
  - Planned strings `postpone.title`, `postpone.tomorrow`, `postpone.nextMonday`; «Через неделю» is the product key `deadline.inWeek`.
  - Docs: README §1 rows 11, 29 and 35 (new); brief 9.4 pending mark removed, §12.2 approval line.
- Outside the Parts, on the Owner's word, two product tasks found in review: `d6e3e37` adds 066 (the transparent desktop header shows a scrolled page through it) and `1845bf9` adds 067 (the mobile filter row scrollbar; a `Menu.Sub` without blur).

### Decisions

- 2026-10-25, Part A review: the Owner approved 48 and 80 as drawn. The scroll-under-header defect (v1, brief 6.1) goes to a task of its own, 066, with glass while scrolled (the Owner's option A); no product change inside 045 (brief §14 rule 4).
- 2026-10-25, Part B review: the Owner approved 11, 29 and 35 as drawn. The scrollbar under the mobile filter chips (frame 29 M/L; desktop Chromium at 390 px, not a phone) and the unblurred sub-menu (29, 35) go to task 067: hide the scrollbar on the mobile row, blur the sub-menu.
- Full-copy overrides: each planned module is the product module with `@product/` imports and the phase insert, so the web task of the phase can diff it against `web/src`.
- 48 reaches its state with real server answers (instance `task-archived`) instead of a hand-written 409, and with the new `after` trigger instead of a planned module that fakes the refetch.
- One `PostponeItems` for the Card and the Agenda menus, in the Card menu override; the Agenda override imports it relatively.

### Deviations

- README §3 16: frame 48 has no second tab; the recorded instance `task-archived` stands in for it, and the edit text « (v2)» (not shown in the frame) follows 54.
- README §3 17: a notification in a frame never closes by itself.
- `web/mockups/src/fixtures/api.ts`, `src/frames/types.ts`, `src/frame/FrameApp.tsx` changed although the task's Files table lists only `planned/**`, `frames/*.ts` and the fixtures: the `after` trigger and the open notification that 48 needs.
- The Task modal ⋯ menu of 8.1 also gets «Перенести срок» (9.15) but has no frame in §13; it is not drawn.

### Follow-ups

- The web task of phase A moves into the product: `planned/src/features/settings/SettingsPage.tsx` (ArchiveSection, the `autoArchiveDays` types from api-planned.md A/1–A/3), `planned/src/features/task/useTaskAutosave.ts` (the `task_archived` branch), the phase A keys of `planned/src/i18n/ru.ts`.
- The web task of phase R moves into the product: `planned/src/features/board/CardMenu.tsx` (`PostponeItems`), `planned/src/features/agenda/AgendaRow.tsx`, the phase R keys of `planned/src/i18n/ru.ts`; it also adds «Перенести срок» to the Task modal ⋯ menu (8.1, 9.15), which no frame shows.
- `planned/src/i18n/t.ts` stays until the last planned key moves into `web/src/i18n/ru.ts`.
- Tasks 066 and 067 (product, found in this session).
- README «Макеты»: the running `go tool task mockups` does not pick up a new override file; restart it after adding one.
- The gallery with every cell at once once timed out on a Task modal play step (`Название` not found) under the load of 60 iframes; each frame alone passes.

### Oracles

| ID | Proof | Oracle |
|---|---|---|
| AC-1 | 80 D/L, D/D, M/L, M/D: «Архив», «Через 7 дней», the description; `docs/tasks/045-screens/part-A/80-settings {D light,D dark,M light,M dark}.png` | brief 10.5, §13 row 80; the Owner, approved 2026-10-25 at `0c994b1` |
| AC-2 | 48 D/L: the 8.9 notification over the Archived view of «Заменить лампочку в коридоре»; `docs/tasks/045-screens/part-A/48-task-auto-archived D light.png` | brief 8.9, P-15; the Owner, approved 2026-10-25 at `0c994b1` |
| AC-3 | 11 D/L and 29 D/L: «Перенести срок» with its chevron; 29 M/L: the label and three inline items; `docs/tasks/045-screens/part-B/11-agenda-row-menu D light.png`, `29-board-card-menu D light.png`, `29-board-card-menu M light.png` | brief 9.4, 9.15; the Owner, approved 2026-10-25 at the Part B commit |
| AC-4 | 35 D/L: the sub-menu «На завтра», «На понедельник», «Через неделю» from the ⋯ of «Оплатить коммунальные услуги»; `docs/tasks/045-screens/part-B/35-card-postpone D light.png` | brief 9.15, §13 row 35; the Owner, approved 2026-10-25 at the Part B commit |
| AC-5 | README §1 rows 35 and 48 added, 11, 29, 80 updated; `registry.test.ts` green; `go tool task mockups:shots` exit 0, 62 variants, PNGs of 35 and 48 written | README diff, `registry.test.ts`; Verify commands (`go tool task verify` exit 0, `go tool task mockups:shots` exit 0) |

The review PNGs stay git-ignored in `docs/tasks/045-screens/`.
