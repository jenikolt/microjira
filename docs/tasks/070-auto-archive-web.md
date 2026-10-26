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
