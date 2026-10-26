# 073 — Telegram settings in the web app

## Context

Phase T (P-1) adds two settings to the Telegram section of Settings (P-18 (T)): «Задачи из Telegram», the Project and Column of quick capture (P-26.1), and «Кнопки в напоминаниях», up to 6 buttons per Reminder kind in the order the Bot shows them (P-26.3). Task 055 built the server: the schema `ReminderButton` (block T/1), the resolved target `Settings.telegramCaptureProjectId` / `telegramCaptureColumnId` and the lists `Settings.reminderButtonsBefore` / `reminderButtonsDue` (T/2, always sent, optional in the schema until the contract close), and `SettingsPatch.telegramCaptureColumnId` (clearable) and the two lists (T/3, `maxItems: 6`). The patch has no Project field: the Project follows from the Column. Task 056 built the capture and `/today`; it has no web part.

Task 048 Part A drew the phase as one planned override in the mockup app (ADR 0008), approved by the Owner on 2026-10-26 at `0e992e0`:

- `web/mockups/planned/src/features/settings/TelegramSection.tsx` (phase T only): the product section, and in the `linked` state only (brief 12.1 #20), 16 px under the actions, `TelegramAdditions` with
  - `CaptureTarget`: two `Select`s of 196 px side by side (stacked at full width on mobile), aria-labels «Проект» and «Колонка»; a Project picked takes its Pool column, else its first Column, and saves `telegramCaptureColumnId` at once;
  - `ButtonList` per Reminder kind («До срока», «Срок наступил»): a 2-column grid of 480 px (the Owner widened it from 400 in review), each item with arrow-left, arrow-right and x `ActionIcon`s, then the `Select` «Добавить кнопку» with the buttons not chosen yet, hidden at 6; one item per row on mobile; each change saves at once and a failed save restores the stored list.
- the keys `settings.telegram.capture`, `reminderButtons`, `reminderButtonsHelp`, `before`, `due`, `addButton` and `settings.telegram.button.<ReminderButton>` in the planned dictionary.
- Frame 80 reads the phase T values from the frame override `plannedSettings` (`web/mockups/src/frames/settings.ts`, a whole Settings body), and the Column `Select` reads the «Дом» Board through the override `homeBoard` (a redirect to the `seed` recording). The design-only sheet 84 (`BotButtonsSheet.tsx`) renders the section with the frame 84 data of brief 10.5 (its own body: `plannedBody` with other button lists).

Every web task of phases A–D moves the planned overrides of its phase into the product modules they replace (ADR 0008) and proves with `go tool task mockups:shots` before and after the move that the frames still look the same. Once 055 is on the branch base, `go tool task mockups:fixtures` records the `settings-linked` answer with `autoArchiveDays` (051) and the phase T fields at their seed values («Дом» · «Сделать», the P-16.3 button defaults), so `plannedSettings` is no longer needed.

One defect of the override: `CaptureTarget` looks for the Pool column as `(column as { pool?: boolean }).pool`, but the field is `Column.isPool` (block C1/1). No frame shows it (the seed target is already the Pool column «Сделать»), and the product code reads `isPool`.

## Goal

The Owner chooses where Telegram quick capture puts a Task and which buttons each Reminder kind shows, from Settings, in the product app.

## Dependencies

- 055 is `done` (or its branch `task/055-reminder-buttons` exists): the generated client has `ReminderButton` and the phase T fields of `Settings` and `SettingsPatch`.
- 072 is `done` (or its branch exists): the web chain; `Column.isPool` is read by product code since 072.
- 048 is `done` (the approved frames 80 and 84).
- Assumed facts:
  - `web/src/features/settings/TelegramSection.tsx` (024) exports `TelegramSection`: the status line and actions of the five `TelegramStatus.state` values; `useGetTelegramStatus` comes from the generated `telegram` endpoints.
  - `useSaveSettings()` (`web/src/features/settings/useSaveSettings.ts`), `useGetSettings`, `useListProjects` (sidebar order) and `useGetBoard(projectId)` (Columns in Board order) exist; `useIsMobile` comes from `web/src/lib/useIsMobile`.
  - The existing labels reused by the override: `task.project` «Проект», `task.column` «Колонка», `board.column.moveLeft` «Сдвинуть влево», `board.column.moveRight` «Сдвинуть вправо», `deadline.clear` «Убрать».
  - `web/mockups/src/frames/TelegramStatesSheet.tsx` (frame 81) and `BotButtonsSheet.tsx` (frame 84) import `TelegramSection` by its `web/src` path, which the mockup build resolves to the planned override while it exists.
  - The planned `SettingsPage.tsx` imports `./TelegramSection` (the planned override) by a relative path.
  - The fixture recorder (`go tool task mockups:fixtures`, `internal/httpapi/mockfixtures_test.go`) seeds the `settings-linked` instance at the seed `now` and records every request of `web/mockups/fixtures/requests.json`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- «Задачи из Telegram» (Part A) and «Кнопки в напоминаниях» (Part B) in the product Telegram section, `linked` state only, with the mobile layout of brief 10.5.
- The phase T keys in `web/src/i18n/ru.ts`.
- The fixtures recorded again (Part A), so frames 80, 82 and 83 read the recorded Settings answer; frame 84 keeps its design-only data.
- The planned override `TelegramSection.tsx` reduced in Part A and deleted in Part B; the planned `SettingsPage.tsx` imports the product section; the phase T keys removed from the planned dictionary; `T` removed from the registry `phases` lists.
- Tests for both settings.

## Out of scope

- Quick capture, `/today`, the keyboards and the button actions — server, 055 and 056.
- The other Settings sections and every other planned item.
- A Project field in `SettingsPatch`, or any server, spec or generated change.
- A button that moves a Task to a chosen Column — none (P-26.3).

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `web/src/features/settings/CaptureTargetField.tsx` | create | A | «Задачи из Telegram» |
| `web/src/features/settings/CaptureTargetField.test.tsx` | create | A | AC-2 |
| `web/src/features/settings/TelegramSection.tsx` | modify | A, B | the additions under the actions in the `linked` state |
| `web/src/features/settings/TelegramSection.test.tsx` | modify | A | AC-2: no additions outside `linked` |
| `web/src/i18n/ru.ts` | modify | A, B | `settings.telegram.capture`; then the button keys |
| `web/mockups/planned/src/features/settings/TelegramSection.tsx` | modify, delete | A, B | A: the product section plus the button lists; B: deleted |
| `web/mockups/planned/src/features/settings/SettingsPage.tsx` | modify | B | imports `TelegramSection` from `@product/` |
| `web/mockups/planned/src/i18n/ru.ts` | modify | A, B | the moved keys removed |
| `web/mockups/fixtures/requests.json` | modify | A | only if a frame needs a request that is not recorded yet |
| `web/mockups/src/frames/settings.ts` | modify | A, B | A: `plannedSettings` removed from 80, 82, 83; 84 keeps its frame 84 body; B: `T` removed from `phases` |
| `web/src/features/settings/ReminderButtonsField.tsx` | create | B | «Кнопки в напоминаниях» |
| `web/src/features/settings/ReminderButtonsField.test.tsx` | create | B | AC-4 |

Generated (do not edit by hand): `web/mockups/fixtures/recorded/**` (by `go tool task mockups:fixtures`).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — capture target | 1–8 | AC-1 (Part A), AC-2, AC-3 | 9 (≈ 300 lines) |
| B — Reminder buttons | 9–15 | AC-1 (Part B), AC-4, AC-5 | 7 (≈ 350 lines) |

Commits: `feat(web): Telegram capture target in Settings [task-073 part A]`, `feat(web): Reminder buttons in Settings [task-073 part B]`.

- After A: the product section shows «Задачи из Telegram»; the planned override adds only «Кнопки в напоминаниях»; frames 80, 82, 83 read the recorded Settings; verify is green.
- After B: the planned `TelegramSection.tsx` is gone; no phase T key or `T` phase is left in the mockups; the Report is written.

## Steps

Part A — capture target

1. On the branch start, run `go tool task mockups:shots` and copy the PNGs into `docs/tasks/073-screens/part-A/before/` (git-ignored).
2. Run `go tool task mockups:fixtures`. Check that the recorded `settings-linked` answer of `GET /api/v1/settings` holds `autoArchiveDays` 7, `telegramCaptureProjectId` / `telegramCaptureColumnId` of «Дом» / «Сделать», `reminderButtonsBefore` `["done","open"]` and `reminderButtonsDue` `["done","tomorrow","open"]`, and that every other field equals `plannedBody` of `web/mockups/src/frames/settings.ts`. A difference is a question to the Owner (AGENTS.md, Ambiguity: two documents disagree), not a reason to keep the override.
3. In `web/mockups/src/frames/settings.ts` remove `plannedSettings` from 80, 82 and 83 (keep `homeBoard`, a recording redirect, not planned data). Frame 84 keeps an override body: the recorded values with the frame 84 buttons of brief 10.5; keep `plannedBody` renamed to what it now is (for example `frame84Base`), or build it from the recording if the fixture API allows; record the choice under Decisions.
4. Create `web/src/features/settings/CaptureTargetField.tsx` from `CaptureTarget` of the planned override, with the generated `Settings` and `SettingsPatch` types, the fields read as optional (`?? null`), and the Pool column found by `column.isPool === true` (Context: the override's `pool` is a defect; P-26.1).
5. Render it in the product `TelegramSection.tsx` 16 px under the actions, only in the `linked` state, inside a `Stack gap={16}` that Part B extends.
6. Rewrite the planned `TelegramSection.tsx` as the product section plus «Кнопки в напоминаниях» only (`ButtonList` and its types), still exporting every product name (`planned.test.ts`).
7. Move `settings.telegram.capture` into `web/src/i18n/ru.ts`; remove it from the planned dictionary. Write the tests of AC-2.
8. Run `go tool task mockups:shots`, copy into `part-A/after/`, compare (AC-1, AC-3); run Verify; commit Part A.

Part B — Reminder buttons

9. Run `go tool task mockups:shots` and copy into `docs/tasks/073-screens/part-B/before/`.
10. Create `web/src/features/settings/ReminderButtonsField.tsx` from `ButtonList` and the `Input.Wrapper` «Кнопки в напоминаниях» of the planned override, with the generated `ReminderButton` and its P-26.3 order (`done`, `tomorrow`, `plus_hour`, `week`, `mute`, `plan_today`, `next_column`, `open`); the lists read as optional (`?? []`).
11. Render it in the product `TelegramSection.tsx` under «Задачи из Telegram» (16 px apart).
12. Delete the planned `TelegramSection.tsx`; the planned `SettingsPage.tsx` imports `TelegramSection` from `@product/features/settings/TelegramSection`.
13. Move the remaining phase T keys into `web/src/i18n/ru.ts`; remove them from the planned dictionary. Remove `T` from the `phases` of 80, 82, 83 and 84.
14. Write the tests of AC-4.
15. Run `go tool task mockups:shots`, copy into `part-B/after/`, compare (AC-1); run Verify; write the Report; commit Part B.

## Acceptance criteria

- AC-1 (Parts A and B): for each Part, `go tool task mockups:shots` writes the same set of PNGs before and after; 80 D/L, D/D, M/L, M/D, 81 D/L, 82 D/L, 83 D/L and 84 D/L are byte-identical (`sha256sum`). Every other differing PNG is listed in the Report with the recorded field that causes it; a difference is allowed only from a field of a phase whose server task is on the branch base (the recording of Part A). Oracle: the frames approved by the Owner at `0e992e0` (ADR 0008: screenshots of both commits, taken by the same command); the reviewer for the listed differences.
- AC-2 (Part A): in the `linked` state the section shows «Задачи из Telegram» with the Projects in sidebar order and the Columns of the chosen Project in Board order; the seed shows «Дом» · «Сделать». Picking «Работа» sends `updateSettings {telegramCaptureColumnId: <id of «Бэклог»>}` (its Pool column), picking «Ремонт» sends the id of «Идеи» (no Pool column: its first Column), and picking a Column sends its id; the states `not_configured`, `token_invalid`, `none`, `pending` and `blocked` show no addition. Below 48em the two Selects stack at full width. Oracle: P-26.1, P-18 (T), brief 10.5 and 12.1 #20, seed.md "Settings written by the command" (phase T) and "Pool columns". Proof: `CaptureTargetField.test.tsx`, `TelegramSection.test.tsx`.
- AC-3 (Part A): frames 80, 82 and 83 have no `plannedSettings` override, and the recorded `settings-linked` Settings answer holds the values of step 2. Oracle: seed.md "Settings written by the command" through the real router (the recorder), blocks A/2 and T/2. Proof: `web/mockups/fixtures/recorded/**` diff, `web/mockups/src/frames/settings.ts`.
- AC-4 (Part B): «Кнопки в напоминаниях» with «До срока» and «Срок наступил» shows each stored list in order, two per row (one per row below 48em); arrow-left is disabled on the first item and arrow-right on the last; a move, an x and a pick in «Добавить кнопку» each send the whole new list at once (`reminderButtonsBefore` or `reminderButtonsDue`); «Добавить кнопку» offers only the buttons not chosen yet, in P-26.3 order, and is hidden at 6 buttons; an empty list is allowed; a rejected save shows the error and the stored list again. Oracle: P-26.3, P-16.3 (the defaults), brief 10.5. Proof: `ReminderButtonsField.test.tsx`.
- AC-5 (Part B): `web/mockups/planned/src/features/settings/TelegramSection.tsx` does not exist; no phase T key is in the planned dictionary; no frame lists `T`. Oracle: ADR 0008. Proof: `git diff --stat`, `grep`.

## Verify

Part A:

```
go tool task mockups:fixtures
go tool task test:web:one FILE=src/features/settings/CaptureTargetField.test.tsx
go tool task test:web:one FILE=src/features/settings/TelegramSection.test.tsx
go tool task verify
go tool task mockups:shots
```

Part B:

```
go tool task test:web:one FILE=src/features/settings/ReminderButtonsField.test.tsx
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/` or `web/src/api/gen/` changed (contract rule 3 of `docs/spec/api-planned.md`); `web/mockups/fixtures/recorded/**` changed only through `go tool task mockups:fixtures`.
- The Report lists, per Part, the PNG hash comparison of AC-1: the count of equal files and each differing file with its cause.

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference, including the Owner's 480 px grid and the stock disabled `ActionIcon`. Keep its comments, but drop the "planned" and "task 048" wording in the product copy. The one intended change is `isPool` (Context).
- `CaptureTarget` saves a Column at once when the chosen Project's Board has no Column with the stored id (a new Project pick). Keep that, but make sure it never saves on the first render of the seed state (the stored Column is on the Board); a test pins it.
- The phase T fields stay optional in the generated types until the contract close; never edit `web/src/api/gen`.
- 81 renders the product section in five states without `linked`; it must not change.
- Product module split: the two fields get their own modules (Files), so `TelegramSection.tsx` stays the status section of 024 plus two lines. If the code reads better another way, record it under Decisions.
- Recording again may also carry fields of later server tasks already on the base; the planned overrides of those phases render them on frames that do not list the phase. List each such difference with its field in the Report.
