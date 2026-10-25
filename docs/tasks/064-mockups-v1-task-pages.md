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

## Report

### What changed

- Part A (`274debe`), Task modal frames 50–59:
  - The recorder `internal/httpapi/mockfixtures_test.go` reads `instances` from `requests.json`. Each Instance has `name`, `seed` and setup steps. A setup step is an API call with `{kind:name}` placeholders and an optional JSON body. A setup step that does not answer 2xx fails the run.
  - A request can now be a write with a JSON `body`. Its answer is recorded whatever its status.
  - The `task-conflict` Instance: seed, then a PATCH of «Написать ТЗ на лендинг» to «Написать ТЗ на лендинг (v2)» (`version` 1). It records the second save, «Написать ТЗ на лендинг для акции» with `version` 1, which answers 409 `version_conflict` with `currentVersion` 2.
  - New requests: the four Tasks of §8.5 with their Time entries and Attachments; the image files `макет-лендинга.png`, `схема.png` and `кран.png`; the «Дом» Project and its Archive (`limit=50`).
  - Fixture API (`src/fixtures/api.ts`): every `/api/v1/attachments/<id>` in a recorded JSON body points at the recorded image file of the Instance. An `<img>` loads its `src` without `fetch`, so the fixture API never sees that request. An Attachment URL without a recording logs a `[mockups]` warning.
  - Play steps gain `press` (one key, such as `Enter`) in `src/frame/play.ts` and `scripts/shots.ts`.
  - Entries in `src/frames/task-modal.ts`. Frame 54 loads the seed version, and its play steps type « для акции» and press Enter. Its one PATCH answers the 409 that `task-conflict` recorded.
- Part B, Archive, Timesheet and Settings frames 60–81:
  - Instances can also have `telegram`, a Bot state of P-16.1. The recorder then runs the Bot service on `telegramtest.FakeAPI` with its poller, the same way as `newTestAPIWithTelegram`, and reaches the state through the API:
    - `none`: getMe;
    - `pending`: `startTelegramLink`;
    - `linked`: the `/start <code>` update;
    - `blocked`: a test message that gets 403;
    - `token_invalid`: getMe answers 401.
  - Instances can also have `backup`. The recorder sets the fake clock to 03:00 Europe/Moscow of the seed day and runs the daily-copy Tick of P-21, then sets the clock back to the seed `now`.
  - Instance `settings-linked`: seed, `linked`, `PATCH /settings` with `publicUrl` «http://192.168.1.10:8080», and `backup`.
  - Instances `telegram-token-invalid`, `telegram-none`, `telegram-pending` and `telegram-blocked`: no seed; each records only `getTelegramStatus`.
  - Requests for the «Работа» Project and its Archive, and for `timesheet?week=2026-W42` and `week=2026-W43`.
  - Runtime additions:
    - `RequestOverride.body`: a fixed JSON answer;
    - `FrameDef.element`: a design-only sheet rendered inside the product providers;
    - `FrameDef.fullPage`: `mockups:shots` sets the viewport to the height of the rendered `#root` and captures the full page.
  - Entries: `archive.ts`, `timesheet.ts`, `settings.ts`. Sheet `TelegramStatesSheet.tsx`: the product `TelegramSection` five times in a 640 px column at 24 px padding, 32 px apart. Each section has its own QueryClient, filled with the status that its Instance recorded. Its query is disabled, so the fixture API is not asked and `pending` does not poll. One play step clicks «Подключить Telegram» in the `pending` section. Its POST answers the MOCKCODE deep link of §10.5, so the section shows «Открыть в Telegram» and the QR.

### Decisions

- The Instance format (`instances`, `name`, `seed`, `setup`, `runMockSetup`), the sheet `element` and `RequestOverride.body` copy the code of the parallel branch `task/063-mockups-v1-shell-board` line for line. So a merge of 063 and 064 meets the same hunks. That branch was only read, never merged. The 064 additions (`telegram`, `backup`, request bodies, `press`, `fullPage`, Attachment URLs) are new.
- Frame 54 uses `seed` as its own Instance, so the modal loads the old version, as §13 says. The scenario Instance names the Task «Написать ТЗ на лендинг (v2)», because its ids are read after the setup step.
- Sheet 81 does not get its statuses from the fixture API. The fixture API answers one status per frame, so each section reads the recorded `get_telegram.json` of its own Instance. `not_configured` comes from `seed`.
- The deep link of a real `startTelegramLink` carries a random code, so recording it would change the recorded folder on every run. The sheet overrides only that one POST, with `https://t.me/microjira_home_bot?start=MOCKCODE` (§10.5) and the recorded `pendingExpiresAt`.
- The fake Bot sleep of the recorder returns at once below one minute (the 1.1 s spacing of P-16.5). It waits for the end of the run at one minute or more (the A-11 backoff of a rejected token), so the poller does not spin on getMe.
- A full-page frame takes the height of `#root`, not `scrollHeight`, so sheet 81 is cut to its content (825 px) as well as grown to it.

### Deviations

- Hand-written files outside the Files table, all of them small extensions of the 044 runtime: `web/mockups/src/frames/registry.ts` (registration), `types.ts`, `src/fixtures/api.ts`, `src/frame/play.ts`, `src/frame/FrameApp.tsx`, `src/frame/main.tsx` and `scripts/shots.ts`. That is more than the 3 extra files of the AGENTS.md budget. A split would not lower the count, because each Part needs its own part of the runtime. Both commits stay inside 15 files and 500 hand-written lines: Part A has 9 files and +358 lines, Part B has 12 files and +430 lines. 063 changed the same runtime files the same way.
- 80: the harness gives every value except the version. The harness reports `test`, so «О программе» reads «Версия test» and not «Версия 1.0.0». The frame shows the recorded real value (task rule).

### Follow-ups

- Product (no file under `web/src/` was changed):
  - 50 M/L, M/D: the editor toolbar wraps onto two rows. Brief 8.3 says it scrolls horizontally.
  - 50–55: the ⋯ ActionIcon of the Task modal header has the focus ring on open, because the Mantine focus trap focuses the first control. Brief 8.1 shows no focus there.
  - 80 D: the content is 1041 px high. §13 row 80 expects about 1120 in v1, but no section is missing. 80 M is 1017 px.
- Mockup runtime:
  - The mobile variants run without touch emulation. Actions shown only on hover are hidden on them, for example the pencil and trash of the Time entry rows on 70 M/L, which brief 10.4 shows always on touch layouts. A `hasTouch` context in `mockups:shots` and the gallery would show them. That is a 044 runtime decision for the Owner.
  - Merge of 063: `requests.json`, `types.ts` (the `Instance` union), `registry.ts` and `mockfixtures_test.go` will conflict in the lists. Join both lists, then run `go tool task mockups:fixtures` again.

### Acceptance criteria and oracles

| AC | Oracle and evidence |
|---|---|
| AC-1 | Brief §13 rows 50–81, §8.5 rows 1–4, 10.3, 10.4, 10.5 and seed.md; the Owner in the gallery. The variants equal the Files column of `docs/design/README.md`: `registry.test.ts` checks this in `verify`. Screens: `docs/tasks/064-screens/part-A/` and `part-B/`, plus `gallery.png`. Examples: 50 «Работа / Сделать», «Сохранено», «Завтра, 10:00», «3 ч», «45 мин», «Осталось 2 ч 15 мин», «Вчера · 45 мин · Структура», «Создана 4 окт.». 51: checklist with «Купить картридж» checked, orange «Сегодня, 18:00». 52: 14 Oct selected, «Указать время» on, «18:00». 55: «Задача в архиве», «Восстановить», «Удалить», «10 окт., 12:00», «Создана 4 окт.», «Выполнена 10 окт.». 57: «Удалить задачу?», «Записи времени (1) и вложения (2) тоже будут удалены.». 58: «Дом», «Сделать». 59: «Название» empty and focused, «Работа», «Бэклог». 60: «Вызвать мастера по стиральной машине · 10 окт. · —». 61: «В архиве пусто». |
| AC-2 | seed.md (Images) and brief 8.4, 8.5. 50 and 56 show the purple `макет-лендинга.png` in the Description, the thumbnails `макет-лендинга.png` and `схема.png`, and the lightbox titled «макет-лендинга.png». The image bytes are the recorded seed files. 53 «Обновить презентацию для клиента»: «2 ч», «3 ч», a primary and a red Progress section, red «Перерасход 1 ч». |
| AC-3 | Brief §13 row 54; the Owner. `54-task-conflict D light.png`: orange Alert «Задача изменена в другом окне» with «Загрузить новую версию» and «Перезаписать»; Title «Написать ТЗ на лендинг для акции» as plain text; «Не сохранено» without «Повторить». The state comes only from the play steps: the 409 is the recorded answer of `task-conflict` (`patch_tasks_11.json`). The same state appears with the in-page play steps (gallery) and with Playwright (`mockups:shots`). |
| AC-4 | seed.md (Time entries, Expected derived values) and brief 10.4. 70: «12–18 окт.», «Итого за неделю» «10 ч 55 мин», day totals «5 ч 10 мин», «3 ч 45 мин», «2 ч», with the rows of 10.4 in order. 71: «19–25 окт.», `EmptyState` «За эту неделю записей нет». |
| AC-5 | Brief §13 rows 80, 81, §10.5; the Owner. `mockups:shots` writes 80 D/L and D/D at 1440×1041 and M/L and M/D at 390×1017, each at full content height: «Подключено: @owner», «http://192.168.1.10:8080», «Последняя копия: сегодня, 03:00». 81 is 1440×825 and shows `not_configured`, `token_invalid`, `none`, `pending` (button + QR) and `blocked` in the §13 order, with no captions. |
| AC-6 | `go tool task verify` passes (the registry guard is in `registry.test.ts`, 391 tests). `go tool task mockups:shots` fails on any `[mockups]` warning or page error, and it wrote all 31 PNGs without either. A second check opened each of the 31 variants with the in-page play steps (the gallery path) and logged no console warning or error. |

The Design spec was `none`. The frames come from the brief §13 rows and the `docs/design/README.md` frame table. No `.pen` file was opened.

Screenshots (git-ignored, in this worktree): `docs/tasks/064-screens/part-A/` (13 PNGs), `docs/tasks/064-screens/part-B/` (11 PNGs), `docs/tasks/064-screens/gallery.png`; `web/mockups/__screens__/` (all 31).
