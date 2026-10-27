# 059 — Final column kind

## Context

P-6 (phase E) gives every Final column a kind: completion (the default) or cancellation. Both kinds make a Task Completed, so Reminders, «В архив» and auto-archive treat them alike; only the kind completion is the target of «Готово» (the Agenda, P-8; the Bot, P-16.4) and counts in Statistics (P-28, task 060). Today there is one kind. 011 stores `columns.is_final` and answers `Column.isFinal` through `toAPIColumn` in `internal/httpapi/columns.go`; `UpdateColumn` there applies a Final flag change to the Tasks of the Column through `completeColumnTasks` in one transaction (P-6, A-6). 013 and 026 complete a Task through `completeTaskTx` in `internal/httpapi/task_moves.go`, which targets `GetLeftmostFinalColumn` (`internal/db/queries/tasks.sql`). The "has a Final column" flags come from SQL: `has_final_column` of `GetTaskView` (`Task.hasFinalColumn`), `final_column_count` of `ListAgendaCandidates` (`AgendaItem.hasFinalColumn`, 023) and `has_final_column` of `ListReminderCandidates`, `GetReminderTask` and `ListDigestTasks` (`internal/db/queries/reminders.sql`; 025 shows the Reminder «Готово» only with a Final column). The planning tasks added more on top: the Pool flag in `UpdateColumn` (053 Part A), the Recurrence copy on every path where a Task becomes Completed (057 Part C, F-10 (a): a cancellation column also counts) and the Bot «В следующую колонку» (`NextColumnFromBot`, 055 Part C), which answers «✅ Выполнено» for every Final target. seed.md "Planning data", "Columns" makes «Отменено» of «Работа» the one cancellation column (P-22, phase E).

This task adds `columns.final_kind` (migration 00015), `Column.finalKind` and `ColumnPatch.finalKind`, filters «Готово» and every "has a Final column" flag by the kind completion, gives the Bot move line for a cancellation target and seeds the kind (ADR 0002 stays: a Task is Completed exactly when it is in a Final column). The Column menu radio «Выполнено» / «Отменено» is the web task of phase E; Statistics is 060; 062 uses `GetLeftmostCancellationColumn` for the Conflict action «Отменить».

## Goal

Every Final column has the kind completion or cancellation, and «Готово» on every path targets the leftmost Final column of the kind completion.

## Dependencies

- 058 is `done` (or its branch `task/058-plan-draft-server` exists), and through it 051–057. Assumed facts:
  - `columns.is_pool` exists (053 Part A, migration 00011); `UpdateColumn` in `internal/db/queries/columns.sql` writes `name`, `name_key`, `is_final`, `is_pool` and `updated_at` in one statement; `UpdateColumn` in `internal/httpapi/columns.go` answers 400 `invalid_format` for a Column that would be Pool and Final (053 Part A).
  - `completeTaskTx` and `moveTaskRow` (`internal/httpapi/task_moves.go`) take the `files` and `loc` arguments of 057 Part C and call `spawnRecurrenceCopy` (`internal/httpapi/recurrence.go`) when `completionOnMove` makes a Task Completed; `completeColumnTasks` does the same for `updateColumn` (057 Part C).
  - `NextColumnFromBot(ctx, taskID)` in `internal/httpapi/bot_actions.go` (055 Part C) moves the Task through `moveTaskRow` to the end of the Column right of its own and answers `telegram.OutcomeDone` for a Final target, else `telegram.OutcomeMoved` with `ButtonOutcome.ColumnName`; `outcomeLine` in `internal/telegram` renders `OutcomeMoved` with `LineMovedTo` («➡️ Перемещено в колонку «%s»») and `OutcomeDone` as «✅ Выполнено» (055 Part C).
  - `columnSpec` in `internal/seed/data.go` carries `Pool bool` and `SeedInsertColumn` (`internal/db/queries/seed.sql`) writes `is_pool` (054 Part C).
  - `TestSeedDerivedValues` in `internal/httpapi/seed_test.go` with `seedBoard`, `seedProject`, `seedCard` (028); the Reminders test env `newEnv` in `internal/reminders/engine_test.go` (025).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00015; the kind in the `UpdateColumn` query and handler; `Column.finalKind`, `ColumnPatch.finalKind` (blocks E/1…E/4).
- «Готово» to the leftmost Final column of the kind completion: `GetLeftmostFinalColumn`; the `completeTask` description (block E/5).
- The kind filter in every "has a Final column" flag: `GetTaskView`, `ListAgendaCandidates`, `ListReminderCandidates`, `GetReminderTask`, `ListDigestTasks`; the descriptions of `Task.hasFinalColumn` and `AgendaItem.hasFinalColumn` (blocks E/6, E/7).
- The query `GetLeftmostCancellationColumn` for 062.
- The Bot «В следующую колонку» into a cancellation column: the move line.
- Seed: «Отменено» of «Работа» is cancellation.

## Out of scope

- The Column ⋯ menu radio «Выполнено» / «Отменено», the default Column of «Переместить в проект…» for a Completed Task (P-6 phase E: the first Final column of the kind completion), and every web file except the regenerated `web/src/api/gen` — the web task of phase E.
- `getStatistics` and its completion-kind filter — task 060.
- `cancelColumnId` and the Conflict action «Отменить» — task 062.
- A kind in `createColumn`: `ColumnCreate` does not change, and a new Final Column gets the kind completion from the column default (P-6) — later.
- The Recurrence copy rules: a move into a cancellation column makes the copy like any completion (F-10 (a)), and no copy path changes here — task 057.

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00015_final_kind.sql` | create | A | `columns.final_kind` |
| `internal/db/queries/columns.sql` | modify | A | `UpdateColumn` writes `final_kind`; `GetLeftmostCancellationColumn` |
| `internal/db/queries/tasks.sql` | modify | A | `GetLeftmostFinalColumn` and `GetTaskView.has_final_column` read the kind completion |
| `internal/db/queries/agenda.sql` | modify | A | `final_column_count` reads the kind completion |
| `internal/db/queries/reminders.sql` | modify | A | `has_final_column` of `ListReminderCandidates`, `GetReminderTask`, `ListDigestTasks` reads the kind completion |
| `internal/httpapi/columns.go` | modify | A | `toAPIColumn` `finalKind`; the kind rules of `UpdateColumn` |
| `internal/httpapi/columns_test.go` | modify | A | `TestUpdateColumnFinalKind` |
| `internal/httpapi/task_moves_test.go` | modify | A | `TestCompleteTaskFinalKind`, `TestMoveTaskFinalKind` |
| `internal/httpapi/agenda_test.go` | modify | A | `TestGetAgendaFinalKind` |
| `internal/reminders/engine_test.go` | modify | A | `TestReminderFinalKind` |
| `api/openapi.yaml` | modify | A | blocks E/1…E/7 |
| `docs/spec/api-planned.md` | modify | A | blocks E/1…E/7 moved out |
| `docs/spec/data-model.md` | modify | A | 00015 "Status: built (task 059)" |
| `internal/httpapi/bot_actions.go` | modify | B | `NextColumnFromBot` answers by the kind |
| `internal/httpapi/bot_actions_test.go` | modify | B | `TestNextColumnFromBotFinalKind` |
| `internal/db/queries/seed.sql` | modify | B | `SeedInsertColumn` writes `final_kind` |
| `internal/seed/data.go` | modify | B | the kind of «Отменено» |
| `internal/seed/seed.go` | modify | B | pass the kind to `SeedInsertColumn` |
| `internal/httpapi/seed_test.go` | modify | B | subtest `final_kinds` |
| `docs/spec/architecture.md` | modify if needed | B | the marks of task 059 read "built" |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/columns.sql.go`, `internal/db/store/tasks.sql.go`, `internal/db/store/agenda.sql.go`, `internal/db/store/reminders.sql.go`, `internal/db/store/seed.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Move blocks E/1…E/7 of `docs/spec/api-planned.md` (Phase E, Task 059 Part A) into `api/openapi.yaml`, in the listed order, each to the place its heading names. They add:

- the schema `FinalKind` (`completion`, `cancellation`);
- `Column.finalKind`: `FinalKind`, nullable, `null` when the Column is not Final; always sent, optional in the schema until the contract close (`docs/spec/api-planned.md`, "Contract close");
- `ColumnPatch.finalKind`: `FinalKind`, optional;
- in `updateColumn`: the kind rules below (block E/4); its `Rules:` line becomes `Rules: P-3, P-6, P-27.`;
- new descriptions of `completeTask` (block E/5), `Task.hasFinalColumn` (E/6) and `AgendaItem.hasFinalColumn` (E/7): only a Final column of the kind completion is the target of «Готово».

No new operation and no new error code: `invalid_format` and `no_final_column` exist.

### Database

Migration `internal/db/migrations/00015_final_kind.sql`. DDL: `docs/spec/data-model.md`, Planned changes, 00015, copied verbatim below `-- +goose Up`.

| Query | Kind | Change |
|---|---|---|
| `UpdateColumn` (`columns.sql`) | `:one` | adds `final_kind = ?` to the one statement that writes `is_final`: one statement keeps the CHECK true when a cancellation column stops being Final (data-model 00015) |
| `GetLeftmostCancellationColumn` (`columns.sql`) | `:one` | new: `SELECT * FROM columns WHERE project_id = ? AND is_final = 1 AND final_kind = 'cancellation' ORDER BY position LIMIT 1`; first used by 062 (`cancelColumnId`) |
| `GetLeftmostFinalColumn` (`tasks.sql`) | `:one` | adds `AND final_kind = 'completion'` |
| `GetTaskView` (`tasks.sql`) | `:one` | `has_final_column`: `… AND f.is_final = 1 AND f.final_kind = 'completion'` |
| `ListAgendaCandidates` (`agenda.sql`) | `:many` | `final_column_count`: `… AND fc.is_final = 1 AND fc.final_kind = 'completion'` |
| `ListReminderCandidates`, `GetReminderTask`, `ListDigestTasks` (`reminders.sql`) | `:many`, `:one`, `:many` | `has_final_column`: `… AND f.is_final = 1 AND f.final_kind = 'completion'` |
| `SeedInsertColumn` (`seed.sql`, Part B) | `:one` | adds `final_kind` to the column list and the values |

Every other read of `is_final` stays as it is: a Task is Completed in a Final column of either kind (ADR 0002), so `completionOnMove`, `CompleteColumnTasks`, `UncompleteColumnTasks`, «В архив», «Архивировать все», auto-archive (`completed_at`) and the `completed_at IS NULL` filters of the Reminders do not change.

### Kind rules of `updateColumn` (block E/4, P-6 phase E)

Let `final` be `isFinal` of the request when it is given, else the stored flag.

1. `finalKind` is given and `final` is false → 400 `validation_failed` with `errors.finalKind = invalid_format`, nothing written (also for `{isFinal: false, finalKind: …}`).
2. The stored `final_kind` after the request:
   - `final` is false → `completion` (a Column that stops being Final loses its kind);
   - `finalKind` is given → that kind;
   - the Column becomes Final in this request → `completion`;
   - else → the stored kind.
3. The answer: `finalKind` = the stored kind when the Column is Final, else `null`. `toAPIColumn` sets it, so `getBoard`, `createColumn`, `updateColumn` and `moveColumn` all answer it.
4. A body whose only field is `finalKind` is a change: the early answer for a body without fields also checks `finalKind`.
5. A kind change of a Column that stays Final changes no Task (both kinds are Completed): `completeColumnTasks` runs only when `isFinal` changes, as before.
6. The checks of 053 Part A (a Column is never Pool and Final) and the name checks keep their order before these rules.

### «Готово» and the Final column flags

- `completeTask`, and through `completeTaskTx` the Bot «Готово»: the order stays — Archived → 409 `task_archived`; already Completed (in a Final column of either kind) → 200 unchanged; the Project has no Final column of the kind completion → 409 `no_final_column`; else the end of the leftmost Final column of the kind completion (P-6 phase E, P-8, P-16.4).
- `Task.hasFinalColumn`, `AgendaItem.hasFinalColumn` and `ReminderItem.HasFinalColumn` (the Reminder «Готово» is hidden "when the Project has no Final column at send time", P-16.4) follow the kind completion through the queries above. A Project whose Final columns are all of the kind cancellation counts as having no Final column for «Готово» (P-6 phase E). No Go change is needed for these flags beyond the generated code.

### Bot «В следующую колонку» (P-16.4 phase E, Part B)

`NextColumnFromBot`: a Final target of the kind completion → `OutcomeDone` («✅ Выполнено»); a Final target of the kind cancellation → `OutcomeMoved` with `ColumnName` = the target name («➡️ Перемещено в колонку «Отменено»» for the seed); a target that is not Final → `OutcomeMoved` as before. The move itself (Completed state, Recurrence copy) does not change. No new Bot string: both lines exist since 055 Part C.

### Seed (P-22 phase E, Part B)

seed.md "Planning data", "Columns": «Отменено» of «Работа» is cancellation; the three «Готово» columns are completion; every Column that is not Final keeps the stored `completion` and answers `null`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — the kind and «Готово» | 1–8 | AC-1, AC-2 | 13 (≈ 450 lines) |
| B — Bot line and seed | 9–14 | AC-3, AC-4 | 7 (≈ 250 lines) |

Commits: `feat(columns): add the Final column kind [task-059 part A]`, `feat(seed): seed the cancellation column and its Bot move line [task-059 part B]`.

- After A: Columns carry their kind, `updateColumn` edits it, «Готово» and every "has a Final column" flag read the kind completion; the seed has no cancellation column yet; verify is green.
- After B: the Bot «В следующую колонку» answers the move line for a cancellation column, the seed marks «Отменено», data-model.md and architecture.md read "built (task 059)"; verify is green; the Report is written.

## Steps

Part A — the kind and «Готово»

1. Move blocks E/1…E/7 of `docs/spec/api-planned.md` (Phase E, Task 059 Part A) into `api/openapi.yaml` as their headings say; in `api-planned.md` each block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 059 Part A.". Run `go tool task gen`.
2. Create `internal/db/migrations/00015_final_kind.sql`: the line `-- +goose Up`, then the 00015 block of data-model.md, byte for byte.
3. Change the Part A queries of Contracts, Database, and add `GetLeftmostCancellationColumn`; run `go tool task gen`.
4. In `internal/httpapi/columns.go`: `toAPIColumn` sets `FinalKind` (`nil` when `is_final` is 0, else a pointer to the stored kind); `UpdateColumn` applies the kind rules and passes `FinalKind` to the `UpdateColumn` query. `completeTaskTx`, the Agenda mapping (`row.FinalColumnCount > 0`) and the Reminders mapping keep their code: the queries carry the kind.
5. Tests (Acceptance criteria, Part A): `TestUpdateColumnFinalKind` in `internal/httpapi/columns_test.go`; `TestCompleteTaskFinalKind` and `TestMoveTaskFinalKind` in `internal/httpapi/task_moves_test.go`; `TestGetAgendaFinalKind` in `internal/httpapi/agenda_test.go`; `TestReminderFinalKind` in `internal/reminders/engine_test.go`. Build the fixture Projects through the API (`createProject`, `createColumn`, `updateColumn`), not by raw SQL, so the kind rules run.
6. In `docs/spec/data-model.md`, 00015: "Status: planned (task 059 Part A)" becomes "Status: built (task 059)".
7. Check that the migration matches data-model.md: extract the 00015 SQL block and `diff` it against the migration below its first line.
8. Run the Verify lines of Part A.

Part B — Bot line and seed

9. `SeedInsertColumn` in `internal/db/queries/seed.sql` writes `final_kind`; run `go tool task gen`.
10. `internal/seed/data.go`: `columnSpec` gains the kind (for example `Cancellation bool`), set only on «Отменено» of «Работа»; `internal/seed/seed.go` passes `cancellation` for it and `completion` for every other Column.
11. `NextColumnFromBot` in `internal/httpapi/bot_actions.go`: `OutcomeDone` only for a Final target of the kind completion, `OutcomeMoved` with the target name for a cancellation target (Contracts).
12. Tests: `TestNextColumnFromBotFinalKind` in `internal/httpapi/bot_actions_test.go`; the subtest `final_kinds` of `TestSeedDerivedValues` in `internal/httpapi/seed_test.go`.
13. In `docs/spec/architecture.md`, every mark of task 059 reads built: "(phase E, planned: task 059)" becomes "(phase E, built: task 059)", and a "Status: planned (task 059 Part X)" line becomes "Status: built (task 059)" (`grep -n "task 059" docs/spec/architecture.md docs/spec/data-model.md`).
14. Run the Verify lines of Part B; write the Report.

## Acceptance criteria

Fixtures: Project K with the Columns «Сделать», «Отменено» (Final, cancellation), «Готово» (Final, completion) in this order; Project C with «Сделать», «Отменено» (Final, cancellation) only; Project P with «Сделать», «Готово» (Final). Owner time zone Europe/Moscow, the harness clock.

- AC-1 (Part A): `updateColumn {finalKind: cancellation}` on «Отменено» of K (Final) → 200 with `finalKind` `cancellation`, stored `final_kind` `cancellation`; on «Сделать» (not Final) → 400 with `errors.finalKind = invalid_format` and the row unchanged; `{isFinal: true, finalKind: cancellation}` on a Column that is not Final → Final with `cancellation`; `{isFinal: true}` alone → `finalKind` `completion`; `{isFinal: false}` on a cancellation column → `finalKind` `null`, stored `completion`, its Tasks lose `completedAt` (P-6); a kind change of a Final column keeps `completedAt` and `version` of its Tasks; `getBoard` answers `finalKind` `null` on every Column that is not Final. Oracle: P-6 (phase E), block E/4, the CHECK of data-model 00015. Proof: `internal/httpapi/columns_test.go` `TestUpdateColumnFinalKind`.
- AC-2 (Part A): in K, `completeTask` on a Task of «Сделать» moves it to the end of «Готово», not «Отменено»; in C it answers 409 `no_final_column`, that Task's `hasFinalColumn` is false, its Agenda row has `hasFinalColumn` false and its due Reminder carries no «Готово» button. Both kinds stay Completed alike: a Task moved into «Отменено» with `moveTask` gets `completedAt` = now, gets no Reminder, and `archiveTask` archives it; a Task with a Recurrence moved there gets its one copy (F-10 (a)). Oracle: P-6 (phase E), P-8, P-16.4, P-27, block E/5. Proof: `internal/httpapi/task_moves_test.go` `TestCompleteTaskFinalKind`, `TestMoveTaskFinalKind`; `internal/httpapi/agenda_test.go` `TestGetAgendaFinalKind`; `internal/reminders/engine_test.go` `TestReminderFinalKind`.
- AC-3 (Part B): «В следующую колонку» on a Task of «Сделать» of K moves it to the end of «Отменено», Completed, and answers `OutcomeMoved` with `ColumnName` «Отменено», so the line is «➡️ Перемещено в колонку «Отменено»»; on a Task of «Сделать» of P it answers `OutcomeDone` («✅ Выполнено»). Oracle: P-16.4 (phase E). Proof: `internal/httpapi/bot_actions_test.go` `TestNextColumnFromBotFinalKind`.
- AC-4 (Part B): on the seeded DB at the reference now, `getBoard` «Работа» answers `finalKind` `cancellation` on «Отменено» and `completion` on «Готово»; «Готово» of «Дом» and of «Ремонт» answer `completion`; every other Column of the three Boards answers `null`. Oracle: seed.md "Planning data", "Columns"; P-22 (phase E). Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/final_kinds`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/db RUN=.
go tool task test:go:one PKG=./internal/httpapi RUN='TestUpdateColumn|TestCompleteTask|TestMoveTask|TestGetAgenda'
go tool task test:go:one PKG=./internal/reminders RUN=.
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN='FromBot|TestSeedDerivedValues'
go tool task test:go:one PKG=./internal/seed RUN=TestRun
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md 00015 below the goose annotation (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks E/1…E/7 (each keeps its heading and its "Moved into" line); `api/openapi.yaml` holds them byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- data-model.md 00015 reads "Status: built (task 059)", and every mark of task 059 in architecture.md reads "built (task 059)".
- A Final column of either kind makes its Tasks Completed; only `GetLeftmostFinalColumn` and the "has a Final column" flags read the kind.

## Notes for the worker

- A-9: never call `time.Now()`; one fake clock in tests; "today" and local dates come from the `tz` helpers in the Owner time zone. Close every DB handle in `t.Cleanup` (Windows).
- sqlc types a SQL expression loosely: keep the `CAST(EXISTS (…) AS INTEGER)` and `CAST((SELECT COUNT(*) …) AS INTEGER)` wrappers when you add the kind filter, or the generated field type changes. Give distinct `sqlc.arg` names to a nullable and a non-null use of one value (one name is typed `NullInt64` for both).
- `Column.finalKind` is always sent (`x-omitempty: false`): the one mapper `toAPIColumn` must set it on every path, and a Column that is not Final answers `null`, never an absent field.
- `UpdateColumn` writes `is_final` and `final_kind` in one statement on purpose: two statements would break the 00015 CHECK in the middle (a cancellation column that stops being Final).
- The moved YAML is copied contract text: it does not count in the line budget of Part A (about 36 lines; each line shows twice in the diff, added to `api/openapi.yaml` and removed from `api-planned.md`). Its oracle is the byte-identical move.
- This task relies on F-10 (docs/spec/api-planned.md, "Open decisions"). The Owner settled it on 2026-10-24 with the "Used now" option, as this file states it.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A, the kind and «Готово» (`58d16b9`):

- Migration `internal/db/migrations/00015_final_kind.sql`: `-- +goose Up` followed by the 00015 block of data-model.md. A `diff` of the extracted block against the migration (without its first line) is empty.
- Blocks E/1…E/7 moved into `api/openapi.yaml`, byte-identical and in the listed order: `FinalKind` at the end of `components/schemas`; `Column.finalKind` (nullable, `x-omitempty: false`); `ColumnPatch.finalKind`; the kind rules inserted before `Rules: P-3, P-6, P-27.` of `updateColumn` (the line was already `Rules: P-3, P-6, P-27.` from 057, so it stays the same); the `completeTask` description; `Task.hasFinalColumn`; `AgendaItem.hasFinalColumn`. In `docs/spec/api-planned.md` each block now holds only its heading and "Moved into `api/openapi.yaml` by task 059 Part A.".
- Queries: `UpdateColumn` writes `final_kind` in the same statement as `is_final`. New query `GetLeftmostCancellationColumn`. `GetLeftmostFinalColumn`, `GetTaskView.has_final_column`, `ListAgendaCandidates.final_column_count`, and `has_final_column` of `ListReminderCandidates`, `GetReminderTask` and `ListDigestTasks` now add `final_kind = 'completion'`. The `CAST(…)` wrappers stay, so the generated field types do not change.
- `internal/httpapi/columns.go`: `toAPIColumn` sets `FinalKind`, which is `nil` on a Column that is not Final. `UpdateColumn` applies rules 1–6: `finalKind` without a merged Final flag gives 400 `errors.finalKind = invalid_format`; `columnFinalKind` computes the stored kind; a body with only `finalKind` counts as a change; `completeColumnTasks` still runs only when `isFinal` changes.
- data-model.md 00015 now reads "Status: built (task 059)".

Part B, Bot line and seed:

- `NextColumnFromBot` answers `OutcomeDone` only for a Final target of the kind completion. A cancellation target answers `OutcomeMoved` with the target name. The move itself does not change.
- `SeedInsertColumn` writes `final_kind`. `columnSpec.Cancellation` is set only on «Отменено» of «Работа». `seed.go` `finalKind` gives `cancellation` for that Column and `completion` for every other Column.
- architecture.md: the one task 059 mark now reads "(phase E, built: task 059)".

### Acceptance criteria and oracles

- AC-1: the oracles are P-6 (phase E), block E/4 in `api/openapi.yaml` (moved byte-identical from api-planned.md), the generated request validator (it rejects a value outside the `FinalKind` enum), and the CHECK of data-model 00015 (the subtest `stops_being_Final` runs this CHECK in the real database). Proof: `internal/httpapi/columns_test.go` `TestUpdateColumnFinalKind`, with 6 subtests.
- AC-2: the oracles are P-6 (phase E), P-8, P-16.4, P-27, ADR 0002, block E/5 and the query changes of Contracts › Database. Proof: `TestCompleteTaskFinalKind` and `TestMoveTaskFinalKind` in `internal/httpapi/task_moves_test.go`, `TestGetAgendaFinalKind` in `internal/httpapi/agenda_test.go`, `TestReminderFinalKind` in `internal/reminders/engine_test.go`.
- AC-3: the oracles are P-16.4 (phase E), the string `telegram.LineMovedTo` (055 Part C) and the literal «➡️ Перемещено в колонку «Отменено»» from this task's Contracts. Proof: `internal/httpapi/bot_actions_test.go` `TestNextColumnFromBotFinalKind`.
- AC-4: the oracles are seed.md "Planning data", "Columns" and P-22 (phase E). Proof: `internal/httpapi/seed_test.go` `TestSeedDerivedValues/final_kinds`.

No criterion is visual, so there are no screenshots.

### Decisions

- The fixture Projects K, C and P are built through the API in one helper, `finalKindBoards` (`columns_test.go`). The other API tests of the task reuse it. K renames «В работе» to «Отменено» with `{isFinal: true, finalKind: cancellation}`. C deletes «Готово» first. P deletes «В работе».
- The Reminders test env `newEnv` has no HTTP API, so `TestReminderFinalKind` inserts its Columns with the existing raw-SQL helpers. The new helper `env.cancellationColumn` sets `final_kind`, and the 00015 CHECK still guards that write. The cancelled Task gets `completed_at` by SQL. `TestMoveTaskFinalKind` proves through the API that a move into «Отменено» sets `completedAt`.
- The helper type in `columns_test.go` is named `kindRow`, because `storedColumn` already exists in `projects_test.go`.
- `ListDigestTasks.has_final_column` has no test of its own. The digest renders no «Готово» button, and the query change is the same text as in the other two reminders queries, which `TestReminderFinalKind` covers through the send path.

### Deviations

None. Part A: about 70 production lines (Go and SQL) and 494 test lines. Part B: about 40 production lines and 81 test lines.

### Follow-ups

- The comment on `LineMovedTo` in `internal/telegram/texts.go` still says "to a Column that is not Final". Since phase E the line is also used for a cancellation column. The file is not in this task's Files table, so the comment is left as it is.
- The recorded mockup fixtures (`web/mockups/fixtures/recorded/**`) were not regenerated: this task changes no web file except `web/src/api/gen`. The next `go tool task mockups:fixtures` run will add `finalKind` to the recorded Columns.
