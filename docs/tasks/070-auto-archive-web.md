# 070 — Auto-archive in the web app

## Context

P-13 (phase A) archives a Completed Task that has not changed for the Owner-set number of days; P-18 (phase A) adds the Settings section «Архив» with the setting «Архивировать выполненные задачи»; P-15 (phase A) says that a save on a Task archived meanwhile is not applied. Task 051 built the server: the setting `autoArchiveDays` in `getSettings` / `updateSettings` (blocks A/1…A/3, generated into `web/src/api/gen`), the midnight loop, and the contract text that `updateTask` answers 409 `task_archived` before it checks `version` (block A/6).

Task 045 Part A drew the phase as planned overrides in the mockup app (ADR 0008), approved by the Owner on 2026-10-25 at `0c994b1`:

- `web/mockups/planned/src/features/settings/SettingsPage.tsx`: `AutoArchiveDays`, `PlannedSettings`, `autoArchiveOptions` and `ArchiveSection` — a 200 px `Select` with the five P-13 options and the description under the input (`inputWrapperOrder`), saved at once, the stored value restored on a failed save. The same override also holds the phase B section «Теги» and the place of the phase D section «Цикл», which stay planned here.
- `web/mockups/planned/src/features/task/useTaskAutosave.ts`: the `task_archived` branch of `handleFailure` (brief 8.9): the patch is dropped, the queue is not halted, a red notification with triangle-alert says «Задача ушла в архив. Изменения не сохранены.», and the refetch brings the Archived view. Phase A only.
- the keys `settings.archive.*` and `task.archivedMeanwhile` in the planned dictionary `web/mockups/planned/src/i18n/ru.ts`.
- Frame 80 reads `autoArchiveDays: 7` from the frame override `plannedSettings` in `web/mockups/src/frames/settings.ts`; frame 48 reaches its state with real recordings of the instance `task-archived` and the `after` trigger of `RequestOverride`.

Every web task of phases A–D moves the planned overrides of its phase into the product modules they replace (ADR 0008) and proves with `go tool task mockups:shots` before and after the move that the frames still look the same. This task records no fixture again: no frame reads a recorded `autoArchiveDays` (frame 80 takes its whole Settings answer from `plannedSettings`, which also carries the phase T fields until task 073), and the 409 of frame 48 is recorded already. So every frame must stay byte-identical.

## Goal

The Owner sets «Архивировать выполненные задачи» in Settings, and an edit of a Task that was archived meanwhile shows the P-15 notification and the Archived view instead of a save error, in the product app.

## Dependencies

- 051 is `done` (or its branch `task/051-auto-archive` exists): the generated client has `AutoArchiveDays`, `Settings.autoArchiveDays` and `SettingsPatch.autoArchiveDays`.
- 069 is `done` (or its branch exists): the web tasks form one chain because they edit the same dictionary and planned overrides.
- 045 is `done` (the approved frames 48 and 80).
- Assumed facts:
  - `web/src/features/settings/SettingsPage.tsx` renders the sections general, Telegram, notifications, backups, security, about; each section with its own module (`GeneralSection.tsx`, `NotificationsSection.tsx`, `BackupSection.tsx`, …) and a `Section` helper (h2 title, 12 px, controls).
  - `web/src/features/settings/useSaveSettings.ts` `useSaveSettings()` returns `{ save(patch: SettingsPatch): Promise<…> }`.
  - `web/src/features/task/useTaskAutosave.ts` `handleFailure(error, failed)` handles 409 `version_conflict` and otherwise keeps the patch and shows `errorMessage(error)`; `ApiError.code` comes from `web/src/api/fetcher`.
  - `web/src/features/task/TaskModal.tsx` shows the Archived view (banner «Задача в архиве», «Восстановить», «Удалить», read-only, no indicator) when `task.archivedAt !== null`.
  - The generated `Settings.autoArchiveDays` is optional in the type until the contract close (`docs/spec/api-planned.md`, contract rule 3).
  - The mockup build resolves `web/mockups/planned/src/<path>` in place of `web/src/<path>`; `web/mockups/src/planned.test.ts` checks that an override exports every name of the module it replaces; a frame entry lists its planned `phases`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- The Settings section «Архив» (P-13, P-18, brief 10.5) after «Уведомления», as its own module.
- The `task_archived` branch of the Task modal autosave (P-15 phase A, brief 8.9).
- The phase A keys in `web/src/i18n/ru.ts`.
- The planned overrides: `useTaskAutosave.ts` deleted; `SettingsPage.tsx` without the phase A code (it renders the product «Архив» section); the phase A keys removed from the planned dictionary; `A` removed from the registry `phases` lists.
- Tests for both behaviors.

## Out of scope

- The Settings sections «Теги» (071), the Telegram additions (073) and «Цикл» (077), and every other planned item.
- The frame override `plannedSettings` of `web/mockups/src/frames/settings.ts`: it stays, with its `autoArchiveDays: 7`, because it replaces the whole Settings answer and still carries the phase T fields; task 073 replaces it with the recorded answer.
- Recording fixtures again (`go tool task mockups:fixtures`): not needed (Context).
- Any server, spec or generated change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/settings/ArchiveSection.tsx` | create | `ArchiveSection`: the «Архив» section of brief 10.5 |
| `web/src/features/settings/ArchiveSection.test.tsx` | create | AC-2 |
| `web/src/features/settings/SettingsPage.tsx` | modify | «Архив» after «Уведомления» |
| `web/src/features/task/useTaskAutosave.ts` | modify | the `task_archived` branch of `handleFailure` |
| `web/src/features/task/useTaskAutosave.test.tsx` | modify | AC-3 |
| `web/src/i18n/ru.ts` | modify | `settings.archive.*`, `task.archivedMeanwhile` |
| `web/mockups/planned/src/features/settings/SettingsPage.tsx` | modify | the phase A code removed; renders `ArchiveSection` from `@product/features/settings/ArchiveSection` |
| `web/mockups/planned/src/features/task/useTaskAutosave.ts` | delete | phase A only |
| `web/mockups/planned/src/i18n/ru.ts` | modify | the phase A keys removed |
| `web/mockups/src/frames/settings.ts`, `task-modal.ts` | modify | `A` removed from `phases`; the comment of `plannedSettings` says that `autoArchiveDays` is a built field kept because the override replaces the whole answer |

Generated (do not edit): none.

## Steps

1. On the branch start, run `go tool task mockups:shots` and copy `web/mockups/__screens__/*.png` into `docs/tasks/070-screens/before/` (git-ignored).
2. Create `web/src/features/settings/ArchiveSection.tsx` from `ArchiveSection` and `autoArchiveOptions` of the planned `SettingsPage.tsx`: the generated `AutoArchiveDays` and `Settings` / `SettingsPatch` replace the planned types; read the field as optional (`settings.autoArchiveDays ?? null`). If the product `SettingsPage.tsx` keeps `Section` private, export it from a small shared place or give the new module its own copy of the 12-line helper; record the choice under Decisions.
3. Render `<ArchiveSection settings={data} />` after `NotificationsSection` in `web/src/features/settings/SettingsPage.tsx`.
4. Rewrite the planned `SettingsPage.tsx` without the phase A code: it renders `ArchiveSection` from `@product/features/settings/ArchiveSection` at the same place (after «Теги», before «Цикл»), keeps the phase B and D code byte for byte, and still exports every product name.
5. Move the `task_archived` branch of the planned `useTaskAutosave.ts` into `web/src/features/task/useTaskAutosave.ts` (after the `version_conflict` branch, before the generic one); delete the planned file.
6. Move `settings.archive` and `task.archivedMeanwhile` into `web/src/i18n/ru.ts`; remove them from the planned dictionary.
7. Remove `A` from the `phases` of the frames 48, 80, 82 and 83; update the comment of `plannedSettings` (Files).
8. Write the tests of AC-2 and AC-3.
9. Run `go tool task mockups:shots`, copy the PNGs into `docs/tasks/070-screens/after/`, compare (AC-1); run Verify; write the Report.

Commit: `feat(web): auto-archive setting and the archived-meanwhile save [task-070]`.

## Acceptance criteria

- AC-1: `go tool task mockups:shots` writes the same set of PNGs before and after the move, and every PNG is byte-identical (`sha256sum` of `before/` and `after/`); 48 D/L and 80 D/L, D/D, M/L, M/D among them. Oracle: the frames approved by the Owner at `0c994b1` (ADR 0008: screenshots of both commits, taken by the same command).
- AC-2: the section «Архив» comes after «Уведомления»; its `Select` «Архивировать выполненные задачи» offers «Никогда», «Через 3 дня», «Через 7 дней», «Через 14 дней», «Через 30 дней» in this order, shows the stored value («Через 7 дней» for `autoArchiveDays` 7) and the description «Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.» under the input; a pick of «Через 14 дней» sends `updateSettings {autoArchiveDays: 14}` at once; a rejected save shows the error and the stored value again. Oracle: P-13 and P-18 (phase A), brief 10.5, seed.md "Settings written by the command" (7 days). Proof: `ArchiveSection.test.tsx`.
- AC-3: a save answered 409 `task_archived` drops the patch (no retry, no `version_conflict` alert, no «Не сохранено» indicator), shows the red notification «Задача ушла в архив. Изменения не сохранены.», and refetches the Task, so the modal shows the Archived view; a later save is not blocked by the failed one. Oracle: P-15 (phase A), brief 8.9, block A/6 (the Archived check comes before the version check). Proof: `useTaskAutosave.test.tsx`.
- AC-4: `web/mockups/planned/src/features/task/useTaskAutosave.ts` does not exist; the planned `SettingsPage.tsx` holds no `AutoArchiveDays`, `PlannedSettings` or `ArchiveSection` code of its own; no phase A key is in the planned dictionary; no frame lists `A`. Oracle: ADR 0008 (the web task moves and deletes the overrides of its phase). Proof: `git diff --stat`, `grep`.

## Verify

```
go tool task test:web:one FILE=src/features/settings/ArchiveSection.test.tsx
go tool task test:web:one FILE=src/features/task/useTaskAutosave.test.tsx
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No file under `api/`, `internal/`, `web/src/api/gen/` or `web/mockups/fixtures/` changed (contract rule 3 of `docs/spec/api-planned.md`; no recording in this task).
- The Report lists the PNG hash comparison of AC-1 (count of equal files, list of differing files: none expected).

## Notes for the worker

- Move code, do not redraw it: the approved override is the reference. Keep its comments, but drop the "planned" and "task 045" wording in the product copy.
- The planned `SettingsPage.tsx` keeps the phase B «Теги» and the phase D «Цикл» code byte for byte; only its phase A part goes, so frame 80 still shows «Теги» and «Цикл» in the mockups.
- `autoArchiveDays` stays optional in the generated type until the contract close; never add it to a `required` list and never edit `web/src/api/gen`.
- The P-15 order is the server's (block A/6): an Archived Task answers `task_archived` even with a stale `version`, so the client needs no version logic for it.
- If a frame PNG differs, find the cause before the Report; a phase A move that changes a pixel is a defect of the move, not an expected difference.

## Report

### What changed

- `web/src/features/settings/ArchiveSection.tsx` (new): `ArchiveSection` and `autoArchiveOptions`, moved from the planned `SettingsPage.tsx` (comments kept, the "planned" and "task 045" wording dropped). The generated `AutoArchiveDays`, `Settings` and `SettingsPatch` replace the planned types. The field is read as optional (`settings.autoArchiveDays ?? null`): a missing value shows an empty Select.
- `web/src/features/settings/SettingsPage.tsx`: `<ArchiveSection settings={data} />` after `NotificationsSection`, before `BackupSection`.
- `web/src/features/task/useTaskAutosave.ts`: the `task_archived` branch of `handleFailure`, after the `version_conflict` branch and before the generic one. It drops the patch, keeps the queue running (`halted = false`), and shows the red triangle-alert notification `task.archivedMeanwhile`. The Task refetch at the top of `handleFailure` brings the Archived Task.
- `web/src/i18n/ru.ts`: `settings.archive.*` (after `settings.notifications`) and `task.archivedMeanwhile`.
- Planned overrides (ADR 0008): `web/mockups/planned/src/features/task/useTaskAutosave.ts` is deleted. The planned `SettingsPage.tsx` has no phase A code now. It renders `ArchiveSection` from `@product/features/settings/ArchiveSection` at the same place (after «Теги», before «Цикл»). The phase B and D code is unchanged; only the unused imports (`Select`, `useEffect`, `useSaveSettings`, `Settings`/`SettingsPatch`) and the header comments changed. The phase A keys are gone from the planned dictionary. `A` is removed from the `phases` of frames 80, 82 and 83. Frame 48 had only `A`, so its `phases` line is gone, as 069 did for its R-only frames. The `plannedSettings` comment now says that `autoArchiveDays` is a built field. The field stays because the override replaces the whole Settings answer, until task 073.
- Tests: `ArchiveSection.test.tsx` (AC-2), `useTaskAutosave.test.tsx` 'AC-3 drops a save on a Task archived meanwhile', and `TaskModal.test.tsx` 'save on a Task archived meanwhile' (AC-3 at modal level).

### Decisions

- `Section` helper (Step 2): the product `SettingsPage.tsx` keeps `Section` private. `ArchiveSection` writes the same 12-line markup inline (`Box` > `Title order={2}` > `Stack gap={12} mt={12}`), as the sibling section modules `BackupSection`, `NotificationsSection` and `TelegramSection` do. No shared module was added. The DOM is the same as the `Section` of the approved override, and frame 80 is byte-identical.
- Frame 48: its only phase was `A`, so the `phases` property is removed, not left as `[]` (the gallery reads a missing list as `[]`; task 069 did the same).
- The modal-level AC-3 test is in `TaskModal.test.tsx`. That file is not in the Files table, but a test file does not count in the budget. The engine test in `useTaskAutosave.test.tsx` proves the queue: the patch is dropped, there is no retry, no conflict and no «Не сохранено» indicator, the refetch brings the Archived Task, and a later save goes out with the new version. Only the modal itself can show the Archived view (banner «Задача в архиве», «Восстановить», no indicator), so that proof needs the modal-level test.

### Deviations

- `web/mockups/planned/src/features/task/TaskProperties.tsx` is not in the Files table (1 file beyond it, a 1-line change). It imported the deleted override by relative path (`./useTaskAutosave`), so `tsc -b` failed. Now it imports the types from `@product/features/task/useTaskAutosave`. This follows the rule in the planned files: a sibling with no override comes from `@product/`.
- AC-1 (every PNG byte-identical) does not hold for every file, for the cause that 069 found: `go tool task mockups:shots` is not deterministic for dialog, modal and popover frames. Evidence (hash lists in `docs/tasks/070-screens/sha256-before.txt`, `sha256-after.txt`, `sha256-after2.txt`, git-ignored):
  - `before/` against `after/`: the same set of 84 PNGs. 73 are byte-identical and 11 differ: 02, 17, 18, 30, 32, 40, 53, 56, 57, 58, 81. This task changes none of these frames. All 11 are in the unstable set that 069 measured on unchanged base code (02, 17, 18, 30, 31, 32, 40, 41, 45, 50 D/D, 53, 56, 57, 58, 81, 94).
  - Two runs on the same changed code (`after` against `after2`) differ in 10 PNGs: 02, 17, 18, 25, 31, 32, 40, 41, 45, 81. `before` against `after2` differs in 9: 25, 30, 31, 41, 45, 53, 56, 57, 58. So 25 D/L, a loading-skeleton frame, is unstable too.
  - The frames of this phase are byte-identical in all three runs: 48 D/L `51f2fbe88e96…`, 80 D/L `2770f07708a2…`, 80 D/D `12291429b290…`, 80 M/L `fd3ce2e039ac…`, 80 M/D `8edaeab2de73…`. The same holds for the Settings frames that render the moved code (82 `5b32d2a5b99b…`, 83 `f28f2b2bd9bd…`, 84, 85) and for 55 (Archived view).
- Budget: about 110 hand-written production lines added and 100 removed (the move), 12 files. Well under the budget.

### Follow-ups

- The same as 069: make `mockups:shots` deterministic for dialog, modal, popover, drawer and loading frames, so that a byte comparison of every PNG can prove a move. The web tasks 071–078 have the same proof step.

### Acceptance criteria and oracles

| AC | Oracle | Proof |
|---|---|---|
| AC-1 | Frames 48 and 80 approved by the Owner at `0c994b1` (ADR 0008), from screenshots of the base and of the change, taken by the same command. | `docs/tasks/070-screens/before/` and `after/` (git-ignored) and the three hash lists: 84 = 84 files, 73 equal. The 11 differing files are not phase A frames; they are listed under Deviations with the evidence of nondeterminism. 48 D/L and 80 D/L, D/D, M/L, M/D are equal in every run. |
| AC-2 | P-13 and P-18 (phase A): the five values, the default and the help text are in `docs/spec/product.md`. Brief 10.5: the Select is saved at once, with the description under the input. `docs/spec/seed.md` "Settings written by the command": «Через 7 дней». `api/openapi.yaml`: `AutoArchiveDays` enum `[0, 3, 7, 14, 30]` and `SettingsPatch.autoArchiveDays`. Frame 80, approved at `0c994b1`, is the look. The task-reviewer runs on the implementation model and is not counted as an oracle. | `ArchiveSection.test.tsx`: the order «Уведомления» < «Архив» < «Резервные копии»; the value «Через 7 дней»; the description after the input and set as its accessible description; the five options in order. A pick of the selected option sends nothing. «Через 14 дней» sends `{autoArchiveDays: 14}` and «Никогда» sends `{autoArchiveDays: 0}`. A rejected save (400) shows «Проверьте введённые данные» and «Через 7 дней» again. A missing field shows an empty Select. |
| AC-3 | P-15 (phase A) and brief 8.9: the notification text and the Archived view. `api/openapi.yaml` `updateTask`, block A/6: 409 `task_archived` comes before the version check. Frame 48, approved at `0c994b1`, is the look; it is byte-identical. | `useTaskAutosave.test.tsx` 'AC-3 drops a save on a Task archived meanwhile': the notification text, `conflict` false, `status` `saved`, no pending field, the refetched Task has `archivedAt` set, exactly one request (no retry), and a later save is sent with `version: 2`. `TaskModal.test.tsx` 'save on a Task archived meanwhile': the notification, then the banner «Задача в архиве» with «Восстановить», the server Title, no «Сохранено» or «Не сохранено», no conflict alert. |
| AC-4 | ADR 0008: the web task moves and deletes the overrides of its phase. | `git diff --stat`: the planned `useTaskAutosave.ts` is deleted. A grep for `AutoArchiveDays`, `PlannedSettings`, `function ArchiveSection` and `autoArchiveOptions` in the planned `SettingsPage.tsx` finds 0. A grep for `archive: {` and `archivedMeanwhile` in the planned `ru.ts` finds 0. A grep for a `phases` list with `'A'` in `web/mockups/src/frames` finds 0. |

Verify: `go tool task test:web:one` passes for `ArchiveSection.test.tsx` (4 tests) and for `useTaskAutosave.test.tsx` (4 tests). `go tool task verify` passes (66 web test files, 407 tests). `go tool task mockups:shots` writes 84 PNGs. No file under `api/`, `internal/`, `web/src/api/gen/` or `web/mockups/fixtures/` changed.
