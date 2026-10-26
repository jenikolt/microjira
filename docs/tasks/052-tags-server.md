# 052 — Tags and Importance on the server

## Context

P-23 (phase B) adds global **Tags** (name, default **Importance**, incompatible Tags) and the Task's own Importance, with the effective Importance derived from both. v1 has no Tag. The Task read and write paths exist since 013: `taskView` in `internal/httpapi/tasks.go` builds every Task answer from `GetTaskView`, and `UpdateTask` merges a `TaskPatch` with `mergeTaskPatch` and writes it with one `UpdateTaskFields` (`version = version + 1`, `updated_at`). 011 and 014 build the Board: `GetBoard` in `internal/httpapi/board.go` reads `ListBoardCards` and per-Board maps (`projectAttachmentCounts`, `projectTimeTotals`), and `toAPICard` maps each row, never with a query per Card. 026's `PostponeFromBot` in `internal/httpapi/bot_actions.go` builds the `UpdateTaskFields` params by hand from the `GetTask` row. 028 seeds the demo data (`internal/seed`). 051 created `internal/planning` (pure rules, A-3) and moved the first blocks of `docs/spec/api-planned.md` into `api/openapi.yaml`.

This task adds migration 00010, the Tag operations `listTags`, `createTag`, `updateTag`, `deleteTag`, the Task fields `tagIds`, `importance` and `effectiveImportance`, the Card fields `tagIds` and `effectiveImportance`, `planning.EffectiveImportance`, and the seed Tags of seed.md (P-22, phase B). The Tag parts of P-23 for dates (binding and incompatible suitability, Day rules) are task 054 (phase C1) and task 062 (phase D). The web task of phase B uses `listTags`, `createTag`, `updateTag`, `deleteTag`, `getBoard` (`Card.tagIds`, `effectiveImportance`) and `getTask` / `updateTask` (`tagIds`, `importance`).

## Goal

Global Tags with a default Importance and incompatible lists exist; a Task has at most 10 Tags and its own Importance; the Board and the Task answer the effective Importance; the seed holds the Tags of seed.md.

## Dependencies

- 051 is `done` (or its branch `task/051-auto-archive` exists). Assumed facts:
  - `internal/planning` exists (051: `archive.go`, `AutoArchiveCutoff`); migration 00009 is the newest; `docs/spec/api-planned.md` holds blocks B/1…B/9 under "Phase B" ("Task 052 Part A", "Task 052 Part B"); `docs/spec/data-model.md` holds the 00010 subsection.
  - `internal/httpapi`: `(*Server).inTx(ctx, func(q *store.Queries) error) error`; `NotFound()`, `Conflict(code)`, `Validation(map[string]apigen.FieldCode)`; `projectNameKey(name) string` (`strings.ToLower(strings.TrimSpace(name))`, the `name_key` rule of data-model.md); `checkColumnName` as the pattern of a trimmed name check; `tasksError`, `projectsError`; `isProblem` (`bot_actions.go`).
  - `UpdateTask` reads the Owner location before `inTx`, then inside it `GetTask` → Archived check (409) → `mergeTaskPatch(&patch, row, location, now)` (400 fields, then 409 `version_conflict` for a changed Title or Description) → `UpdateTaskFields` when `changed`.
  - `GetBoard` → `columnsWithCounts`, `ListBoardCards`, `overdueCounts`, `projectAttachmentCounts`, `projectTimeTotals`, then `toAPICard(row, attachmentCount, totals)`.
  - `PostponeFromBot` writes `store.UpdateTaskFieldsParams{…}` field by field from `row`.
  - `internal/seed`: `Run` → `seedSettings`, `writeDataset` (Projects → Columns → Tasks with `insertTask`, Time entries, Attachments, `setDescription`), `nameKey`, `hoursAgo`, `createdHoursAgo = 240`; `data.go` types `projectSpec`, `columnSpec`, `taskSpec`; tests `internal/seed/seed_test.go` `TestRun` and `internal/httpapi/seed_test.go` `TestSeedDerivedValues` (helpers `seedBoard`, `seedCard`).
  - Test helpers of `internal/httpapi`: `newTestAPI`, `a.do`, `decodeJSON`, `readProblem`, `createTask`, `patchTask`, `getTask`, `getBoard`, `botServer`, `botWorkBoard`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Migration 00010: `tags`, `tag_incompatibilities`, `task_tags`, `tasks.importance`.
- Tag operations: list, create, change, delete (P-23).
- Task Tags (at most 10) and the Task's own Importance through `updateTask`; `tagIds`, `importance`, `effectiveImportance` in every Task answer; `tagIds`, `effectiveImportance` on every Card (P-4, P-23).
- `planning.EffectiveImportance` and the shared Tag types of `internal/planning`.
- `PostponeFromBot` keeps the Importance.
- The seed Tags, incompatible Tags, Task Tags and Task Importance of seed.md (P-22, phase B).
- The status marks of this task in `docs/spec/data-model.md` and `docs/spec/architecture.md`.

## Out of scope

- The Settings section «Теги», the Tag edit dialog, the delete dialog «Тег используется в 6 задачах …» (and the choice to delete an unused Tag without a dialog), the Card chips, «+N» and the high icon, the Task modal rows «Теги» and «Важность», the Board Tag filter `?tag=<id>` (P-12, phase B) — the web task of phase B.
- Binding and incompatible suitability of dates, Day rules, `Tag.dayRuleCount` — 053, 054. The Cycle mapping and `Tag.usedByCycle` — 061, 062.
- Search by Tag name: none (P-12: search does not match Tag names).
- The seed Plan dates and Pool columns — 054; the seed Recurrence — 057.
- Listing the "Always sent" properties in `required` — later: the contract close (docs/spec/api-planned.md, "Contract close").

## Files

| Path | Action | Part | Purpose |
|---|---|---|---|
| `internal/db/migrations/00010_tags.sql` | create | A | the three tables and `tasks.importance` |
| `internal/db/queries/tags.sql` | create | A | Tag queries below |
| `api/openapi.yaml` | modify | A, B | blocks B/1…B/4 (A), B/5…B/9 (B) |
| `docs/spec/api-planned.md` | modify | A, B | the moved blocks leave their headings and the "Moved into" line |
| `internal/httpapi/tags.go` | create | A | `ListTags`, `CreateTag`, `UpdateTag`, `DeleteTag`, `toAPITag`, `tagsError` |
| `internal/httpapi/tags_test.go` | create | A | AC-1–AC-3 |
| `docs/spec/data-model.md` | modify | A | status of 00010 |
| `internal/planning/importance.go` | create | B | `Importance`, `TagInfo`, `Tags`, `EffectiveImportance` |
| `internal/planning/importance_test.go` | create | B | AC-5 (pure) |
| `internal/db/queries/tasks.sql` | modify | B | `GetTaskView` and `UpdateTaskFields` + `importance`; `ListTaskTagIDs`, `DeleteTaskTags`, `InsertTaskTag` |
| `internal/db/queries/board.sql` | modify | B | `ListBoardCards` + `importance`; `ListProjectTaskTags` |
| `internal/httpapi/tasks.go` | modify | B | `taskView`; `UpdateTask` and `mergeTaskPatch`: the Tag set and the Importance |
| `internal/httpapi/board.go` | modify | B | one Tag map per Board; `toAPICard` sets `tagIds`, `effectiveImportance` |
| `internal/httpapi/bot_actions.go` | modify | B | `PostponeFromBot` copies `importance` |
| `internal/httpapi/bot_actions_test.go` | modify | B | AC-7 |
| `internal/httpapi/tasks_test.go` | modify | B | AC-4, AC-5 |
| `internal/httpapi/board_test.go` | modify | B | AC-6 |
| `internal/db/queries/seed.sql` | modify | C | `SeedInsertTag`, `SeedInsertTagIncompatibility`, `SeedInsertTaskTag`, `SeedSetTaskImportance` |
| `internal/seed/data.go` | modify | C | the seed Tags; Tags and Importance per Task |
| `internal/seed/seed.go` | modify | C | write them in the seed transaction |
| `internal/seed/seed_test.go` | modify | C | AC-8 (rows) |
| `internal/httpapi/seed_test.go` | modify | C | AC-8 (API), subtest `tags` |
| `docs/spec/architecture.md` | modify if needed | A, B, C | the status mark of any planned convention that names task 052 |

Generated (do not edit): `internal/apigen/apigen.gen.go`, `internal/db/store/models.go`, `internal/db/store/tags.sql.go`, `internal/db/store/tasks.sql.go`, `internal/db/store/board.sql.go`, `internal/db/store/seed.sql.go`, `web/src/api/gen/**`.

## Contracts

### API

Part A: move blocks B/1…B/4 of `docs/spec/api-planned.md` (Phase B, Task 052 Part A) into `api/openapi.yaml`, each at the place its heading names, in the listed order. They add:

- tag `tags`; path parameter `TagId`;
- `GET /tags` `listTags` → 200 `Tag[]` in name order; `POST /tags` `createTag` (`TagCreate`) → 201 `Tag`; `PATCH /tags/{tagId}` `updateTag` (`TagPatch`) → 200 `Tag`; `DELETE /tags/{tagId}` `deleteTag` → 204; errors 400, 401, 404, 409 `name_taken`, 500 as each operation lists;
- schemas `Importance` (`low`, `normal`, `high`), `Tag` (`id`, `name`, `defaultImportance` nullable, `incompatibleTagIds`, `taskCount`, `createdAt`, `updatedAt`, all required), `TagCreate` (`name` required, 1–40), `TagPatch` (`defaultImportance` clearable through `nullable.Nullable[string]`).

Part B: move blocks B/5…B/9 (Phase B, Task 052 Part B). They add:

- `Task.tagIds` (name order), `Task.importance` (nullable; `null` = inherit), `Task.effectiveImportance`; `Card.tagIds`, `Card.effectiveImportance`: always sent, not in `required`;
- `TaskPatch.tagIds` (`maxItems: 10`, replaces the set) and `TaskPatch.importance` (clearable through `nullable.Nullable[string]`);
- two lines in the `updateTask` description (neither field is guarded by `version`; `Rules:` gains P-23) and the new `Task.version` description (the Tag set and Importance count; `deleteTag` does not).

No new error code or field code.

### Database

Migration `internal/db/migrations/00010_tags.sql` (Part A). DDL: `docs/spec/data-model.md`, Planned changes, 00010, copied verbatim below `-- +goose Up`. Deleting a Tag cascades its `task_tags` rows and both sides of `tag_incompatibilities`; deleting a Task cascades its `task_tags` rows.

| Query | File | Kind | Part | Purpose |
|---|---|---|---|---|
| `ListTags` | `tags.sql` | `:many` | A | every Tag with `task_count` = `CAST((SELECT COUNT(*) FROM task_tags WHERE tag_id = tg.id) AS INTEGER)` (Archived Tasks included), `ORDER BY name_key, id` |
| `ListTagIncompatibilities` | `tags.sql` | `:many` | A | every `(tag_id, incompatible_tag_id)` pair, ordered by `tag_id`, then the incompatible Tag's `name_key`, `id` |
| `GetTag` | `tags.sql` | `:one` | A | one Tag by id |
| `GetTagIDByNameKey` | `tags.sql` | `:one` | A | the id that holds a `name_key` |
| `InsertTag` | `tags.sql` | `:one` | A | `RETURNING *` |
| `UpdateTag` | `tags.sql` | `:one` | A | `name`, `name_key`, `default_importance`, `updated_at`; `RETURNING *` |
| `DeleteTag` | `tags.sql` | `:execrows` | A | 0 rows = 404 |
| `DeleteTagIncompatibilities` | `tags.sql` | `:exec` | A | the list of one `tag_id` |
| `InsertTagIncompatibility` | `tags.sql` | `:exec` | A | one pair |
| `ListTagIDs` | `tags.sql` | `:many` | A | the ids of `sqlc.slice(ids)` that exist (the 404 check of a list) |
| `GetTaskView` | `tasks.sql` | `:one`, modify | B | + `t.importance` |
| `UpdateTaskFields` | `tasks.sql` | `:exec`, modify | B | + `importance = ?` |
| `ListTaskTagIDs` | `tasks.sql` | `:many` | B | the Task's `tag_id` with the Tag's `default_importance`, `ORDER BY name_key, id` |
| `DeleteTaskTags` | `tasks.sql` | `:exec` | B | every `task_tags` row of one Task |
| `InsertTaskTag` | `tasks.sql` | `:exec` | B | one row |
| `ListBoardCards` | `board.sql` | `:many`, modify | B | + `t.importance` |
| `ListProjectTaskTags` | `board.sql` | `:many` | B | `task_id`, `tag_id`, `default_importance` of the non-Archived Tasks of one Project, by `task_id`, then the Tag's `name_key`, `id` |
| `SeedInsertTag` | `seed.sql` | `:one` | C | `RETURNING id` |
| `SeedInsertTagIncompatibility` | `seed.sql` | `:exec` | C | one pair |
| `SeedInsertTaskTag` | `seed.sql` | `:exec` | C | one row |
| `SeedSetTaskImportance` | `seed.sql` | `:exec` | C | `importance` of one Task; `version` and `updated_at` stay |

"Name order" of Tags (everywhere): `name_key` in code-point order, then `id`. SQLite compares TEXT bytewise, and UTF-8 byte order is code-point order, so `ORDER BY name_key, id` gives it; Go string comparison gives the same order.

### Tag rules (P-23)

- Name: trimmed, 1–40 code points after the trim (0 → field code `required`, more than 40 → `too_long`, the `checkColumnName` pattern); `name_key` = `strings.ToLower(strings.TrimSpace(name))`. Another Tag with the same `name_key` → 409 `name_taken`; a change of the case of its own name is allowed.
- `defaultImportance`: `low`, `normal`, `high`, or absent / `null` = none (NULL). `updateTag` with `null` clears it.
- `incompatibleTagIds`: each id once (400, `incompatibleTagIds` = `duplicate`); `updateTag` never lists the Tag itself (400, `incompatibleTagIds` = `invalid_format`); every id names an existing Tag (else 404 `not_found`). `updateTag` replaces the whole list (`DeleteTagIncompatibilities`, then `InsertTagIncompatibility` per id) in the transaction of the row write. The direction is date Tag → Task Tags: the row is `(tag_id = this Tag, incompatible_tag_id = listed Tag)`.
- Order of the checks: the path Tag (404, `updateTag`, `deleteTag`), the fields (400), the unknown listed ids (404), the name (409); a failed request writes nothing.
- Answer: `Tag` with `taskCount` = the number of Tasks that have it, Archived Tasks included (open decision F-6, recommendation (a)), and `incompatibleTagIds` in name order. `listTags`: every Tag in name order; lists are `[]`, never `null`.
- `deleteTag`: deletes the row; the cascades remove it from every Task, Archived ones included, and from every incompatible list. The Tasks keep their `version` and `updated_at` (data-model.md, Planned changes: a Tag delete bumps nothing).

### Task Tags and Importance (P-4, P-23, A-7)

- `TaskPatch.tagIds` replaces the Tag set: more than 10 ids → 400 `tagIds` = `too_long` (the validator's `maxItems`; check it in Go too); an id twice → 400 `tagIds` = `duplicate`; an unknown id → 404 `not_found`. The set is written in the transaction of the Task write: `DeleteTaskTags`, then `InsertTaskTag` per id.
- `TaskPatch.importance`: `low`, `normal`, `high`; `null` stores NULL («По тегам», inherit).
- A changed Tag set or Importance is a change of the Task's own fields: it joins the one `UpdateTaskFields` write, so `version` + 1 and `updated_at` = now happen once per request, also together with a Title change. Neither field is guarded by `version` (A-7). A request that sends the stored set or value changes nothing.
- Order of the checks in `UpdateTask`: the Task (404), Archived (409 `task_archived`), the fields (400, `tagIds` included), the unknown Tag ids (404), `version` (409 `version_conflict`, only for a changed Title or Description).
- Answers: `Task.tagIds` and `Card.tagIds` in name order (`[]` without Tags, never `null`); `Task.importance` = the stored value or `null`; `effectiveImportance` = `planning.EffectiveImportance(own, tagIDs, tags)`.
- `planning.EffectiveImportance(own Importance, taskTags []int64, tags Tags) Importance`: `own` when it is set (`""` = not set); else the highest `Default` among the Task's Tags (`high` > `normal` > `low`); else `normal` (P-23 formula). Types in `internal/planning/importance.go`: `type Importance string` with the constants `low`, `normal`, `high`; `type TagInfo struct { NameKey string; Default Importance; Incompatible []int64 }`; `type Tags map[int64]TagInfo`. Task 054 reuses them.
- The Board read gets the Tags of all its Cards from `ListProjectTaskTags` (one query per Board), never one query per Card.
- `PostponeFromBot` copies `Importance: row.Importance` into its hand-built `UpdateTaskFieldsParams`; its Tag rows are untouched.
- Unchanged: `createTask` makes a Task without Tags and with `importance` NULL; moves, `moveTaskToProject` (P-14, phase B: Tags are global, the rows stay), archive and restore keep Tags and Importance.

### Seed (seed.md "Planning data", phase B)

- Tags, inserted in the order of seed.md "Tags" (that is name order): выходной, дача, дом, здоровье (default `high`), нет сил, работа, спорт, тяжёлое; incompatible pairs (нет сил → спорт), (нет сил → тяжёлое). `created_at = updated_at = now − 240 h`, as the Projects and Columns (seed.md gives no stamp for Tags; record it under Decisions).
- Task Tags and Importance: the Tags and Importance columns of seed.md "Tasks (phases B, C1, P)": 17 `task_tags` rows; `importance` `high` on «Подготовить отчёт за квартал» and «Обновить презентацию для клиента», `low` on «Заменить лампочку в коридоре», NULL on every other Task. The Plan date and Recurrence columns of that table belong to 054 and 057.
- The seed writes keep each Task's `version` (1) and `updated_at` (seed.md "Time base"): the 051 auto-archive test and the Archive values rely on them.
- `seed.Summary` and the CLI line keep their five counts.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — Tags | 1–7 | AC-1–AC-3 | 7 (≈ 500 lines) |
| B — Task Tags and Importance | 8–16 | AC-4–AC-7 | 12 (≈ 480 lines) |
| C — seed | 17–22 | AC-8 | 5 (≈ 320 lines) |

Commits: `feat(tags): add the Tag operations [task-052 part A]`, `feat(tasks): add Task Tags and Importance [task-052 part B]`, `feat(seed): seed the Tags of seed.md [task-052 part C]`.

- After A: Tags can be listed, created, changed and deleted; no Task shows them yet; verify is green.
- After B: Tasks and Cards carry `tagIds`, `importance` and `effectiveImportance`, and `updateTask` sets them; verify is green.
- After C: `microjira seed` writes the seed.md Tags; the derived Tag values hold through the API; verify is green; the Report is written.

## Steps

Part A — Tags

1. Move blocks B/1…B/4 from `docs/spec/api-planned.md` (Phase B, Task 052 Part A) into `api/openapi.yaml`, each where its heading says, byte for byte; each moved block leaves its heading line and the line "Moved into `api/openapi.yaml` by task 052 Part A.".
2. Create `internal/db/migrations/00010_tags.sql`: `-- +goose Up`, then the SQL block of data-model.md 00010 verbatim.
3. Create `internal/db/queries/tags.sql` with the Part A queries of Contracts. Run `go tool task gen`. If sqlc rejects `sqlc.slice`, hand-write `ListTagIDs` in `internal/db/store/store.go` with the A-6 comment.
4. Create `internal/httpapi/tags.go` with the four handlers, `toAPITag` and `tagsError` (a `*Error` passes, `sql.ErrNoRows` → 404, else a logged 500), following the Tag rules. Every write runs in `s.inTx`; the clock gives `created_at` / `updated_at`.
5. Create `internal/httpapi/tags_test.go` with `TestTagCreate`, `TestTagList`, `TestTagUpdate` and `TestTagDelete` (AC-1–AC-3; for AC-3 insert the `task_tags` rows by SQL).
6. In `docs/spec/data-model.md` replace "Status: planned (task 052 Part A)" of 00010 with "Status: built (task 052)"; replace any mark in `docs/spec/architecture.md` that names task 052 Part A the same way.
7. Run the Verify lines of Part A.

Part B — Task Tags and Importance

8. Move blocks B/5…B/9 (Phase B, Task 052 Part B) into `api/openapi.yaml` as in step 1, with the line "Moved into `api/openapi.yaml` by task 052 Part B.". For B/8, insert its lines before the `Rules:` line of the `updateTask` description and replace that line with the one the heading gives.
9. Change `internal/db/queries/tasks.sql` and `internal/db/queries/board.sql` as in Contracts; run `go tool task gen`.
10. Create `internal/planning/importance.go` (types and `EffectiveImportance`) and `internal/planning/importance_test.go` with `TestEffectiveImportance` (AC-5, pure).
11. In `internal/httpapi/tasks.go`: `taskView` reads `ListTaskTagIDs` and sets `TagIds` (a non-nil slice), `Importance` and `EffectiveImportance`. `UpdateTask` checks `tagIds` (count, repeats) with the other fields, checks the ids with `ListTagIDs` inside the transaction, merges `importance` in `mergeTaskPatch` (into `UpdateTaskFieldsParams.Importance` and the `changed` test), adds "the Tag set differs from `ListTaskTagIDs`" to `changed`, and rewrites the `task_tags` rows when the set differs.
12. In `internal/httpapi/board.go`: `GetBoard` reads `ListProjectTaskTags` once and builds `task id → tag ids` plus the `planning.Tags` defaults; `toAPICard` gets the Card's Tag ids and sets `TagIds` (a non-nil slice) and `EffectiveImportance`.
13. In `internal/httpapi/bot_actions.go` add `Importance: row.Importance` to the `UpdateTaskFieldsParams` of `PostponeFromBot`.
14. Tests: `TestUpdateTaskTags` and `TestUpdateTaskImportance` in `internal/httpapi/tasks_test.go`; `TestGetBoardTags` in `internal/httpapi/board_test.go`; a subtest of `TestPostponeFromBot` in `internal/httpapi/bot_actions_test.go` (AC-4–AC-7).
15. Replace any mark in `docs/spec/architecture.md` that names task 052 Part B (Contracts: none known when this file was written).
16. Run the Verify lines of Part B.

Part C — seed

17. Add the four seed queries to `internal/db/queries/seed.sql`; run `go tool task gen`.
18. In `internal/seed/data.go` add `var tags []tagSpec` (name, default Importance, incompatible Tag names) in seed.md order, and `Tags []string`, `Importance string` to `taskSpec`, filled from seed.md "Tasks (phases B, C1, P)".
19. In `internal/seed/seed.go` insert the Tags and their incompatible pairs in the seed transaction before the first Project, keep `name → id`, and after each `insertTask` write its `task_tags` rows and, when set, its Importance. Use `nameKey` for `name_key`.
20. In `internal/seed/seed_test.go` add the subtest `tags` to `TestRun`; in `internal/httpapi/seed_test.go` add the subtest `tags` to `TestSeedDerivedValues` (AC-8). Find Tags by name and Tasks by Title, never by id.
21. Replace any mark in `docs/spec/architecture.md` that names task 052 Part C.
22. Run the Verify lines of Part C; write the Report.

## Acceptance criteria

- AC-1 (Part A): `createTag {name: "дача"}` answers 201 with `taskCount` 0, `defaultImportance` null and `incompatibleTagIds` []; then `createTag {name: " Дача "}` answers 409 `name_taken`; a name of 41 characters answers 400 `name` = `too_long`; a name of three spaces answers 400 `name` = `required`. After creating «работа», «дача» and «Здоровье», `listTags` answers «дача», «Здоровье», «работа». Oracle: P-23 (name 1–40, trimmed, unique ignoring case), blocks B/2 and B/4 in `api/openapi.yaml`. Proof: `internal/httpapi/tags_test.go` `TestTagCreate`, `TestTagList`.
- AC-2 (Part A): `updateTag` of «нет сил» with `incompatibleTagIds` [its own id] answers 400 `incompatibleTagIds` = `invalid_format`; [id of «спорт», id of «спорт»] answers 400 `duplicate`; an unknown id answers 404; [id of «тяжёлое», id of «спорт»] answers 200 with `incompatibleTagIds` [спорт, тяжёлое] (name order); `{name: "Нет сил"}` is accepted (a case change of its own name); `{defaultImportance: null}` clears it. Oracle: block B/2 (`updateTag` description), P-23. Proof: `internal/httpapi/tags_test.go` `TestTagUpdate`.
- AC-3 (Part A): `deleteTag` answers 204 and removes the Tag's `task_tags` rows and both sides of its `tag_incompatibilities` rows; a Task that had it keeps its `version` and `updated_at`; a second `deleteTag` answers 404. Oracle: P-23 delete rule, data-model.md 00010 (CASCADE), data-model.md Planned changes (a Tag delete bumps nothing). Proof: `internal/httpapi/tags_test.go` `TestTagDelete`.
- AC-4 (Part B): with Tags «дача», «дом», «работа»: `updateTask {tagIds: <11 ids>}` answers 400 `tagIds` = `too_long`; `{tagIds: [id of дом, id of дом]}` answers 400 `duplicate`; an unknown id answers 404 and the Task is unchanged; `{version, title: "Новое", tagIds: [id of дом, id of дача]}` answers 200 with `tagIds` [дача, дом] and `version` + 1 exactly once; sending the same set again leaves `version` as it is. Oracle: P-4 (phase B) and P-23 (at most 10 Tags), block B/7, data-model.md Planned changes (one bump per request). Proof: `internal/httpapi/tasks_test.go` `TestUpdateTaskTags`.
- AC-5 (Part B): Tag «A» with default `high`, Tag «B» with default `low`: a Task with [A, B] and `importance` null has `effectiveImportance` `high`; with [B] `low`; without Tags `normal`; `{importance: "low"}` with [A] gives `importance` `low` and `effectiveImportance` `low` (the Task value wins); `{importance: null}` gives `importance` null and `effectiveImportance` `high` again; `createTask` answers `tagIds` [], `importance` null, `effectiveImportance` `normal`. Oracle: P-23 effective Importance formula. Proof: `internal/planning/importance_test.go` `TestEffectiveImportance`, `internal/httpapi/tasks_test.go` `TestUpdateTaskImportance`.
- AC-6 (Part B): `getBoard`: the Card of a Task with Tags «дом» and «дача» has `tagIds` [дача, дом] and the Task's `effectiveImportance`; a Card without Tags has `tagIds` [] (not null) and `effectiveImportance` `normal`; the Board read adds per-Board queries only, none per Card. Oracle: block B/6, A-7 (lists are `[]`); the reviewer checks the queries of `GetBoard`. Proof: `internal/httpapi/board_test.go` `TestGetBoardTags`.
- AC-7 (Part B): `PostponeFromBot` on a Task with `importance` `high` and Tags [дача] moves the Deadline and keeps `importance` `high` and `tagIds` [дача]. Oracle: P-16.4 («На завтра» changes only the Deadline). Proof: `internal/httpapi/bot_actions_test.go` `TestPostponeFromBot`.
- AC-8 (Part C): after `seed.Run` at the reference now: the database has 8 Tags, 2 `tag_incompatibilities` rows and 17 `task_tags` rows, and every Task keeps `version` 1 and its seeded `updated_at`; through the API, every Card's `tagIds` match seed.md "Card Tag chips (phase B)" in name order (no Card has more than 3); `effectiveImportance` is `high` on «Записаться к стоматологу», «Подготовить отчёт за квартал» and «Обновить презентацию для клиента», `low` on «Заменить лампочку в коридоре» and `normal` on every other Task; `getTask` `importance` is `high` on «Подготовить отчёт за квартал» and «Обновить презентацию для клиента», `low` on «Заменить лампочку в коридоре», null on every other Task; `listTags` answers the 8 Tags in the order выходной, дача, дом, здоровье, нет сил, работа, спорт, тяжёлое with `taskCount` 1, 1, 5, 1, 0, 6, 0, 3, `defaultImportance` `high` only on «здоровье», and `incompatibleTagIds` of «нет сил» = [спорт, тяжёлое]. Oracle: seed.md "Tags (phase B)", "Tasks (phases B, C1, P)" and "Expected derived values" ("Card Tag chips", "Importance", "Tag use"). Proof: `internal/seed/seed_test.go` `TestRun/tags`, `internal/httpapi/seed_test.go` `TestSeedDerivedValues/tags`.

## Verify

Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN=TestTag
go tool task verify
```

Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/planning RUN=TestEffectiveImportance
go tool task test:go:one PKG=./internal/httpapi RUN='TestUpdateTask|TestGetBoard|TestPostponeFromBot'
go tool task verify
```

Part C:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN=TestSeedDerivedValues
go tool task test:go:one PKG=./internal/seed RUN=TestRun
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The migration DDL is byte-identical to data-model.md 00010 below the `-- +goose Up` line (`diff`).
- `docs/spec/api-planned.md` no longer holds blocks B/1…B/9: only their headings and the "Moved into `api/openapi.yaml` by task 052 Part A." / "… Part B." lines remain; `api/openapi.yaml` holds the blocks byte-identical.
- No web file changed except the regenerated `web/src/api/gen`.
- `grep -nE 'planned(: | \()task 052' docs/spec/data-model.md docs/spec/architecture.md` finds nothing.
- `internal/planning` imports neither `database/sql`, `internal/db/…` nor `internal/clock`.

## Notes for the worker

- This task relies on F-6 (docs/spec/api-planned.md, "Open decisions"). The Owner settled it on 2026-10-24 with the "Used now" option, as this file states it.
- Wrap every count and flag of a query in `CAST(… AS INTEGER)`, so sqlc types it `int64` (`task_count`).
- Use distinct `sqlc.arg` names for a nullable and a non-null column: one name used for both is typed as the nullable type for both.
- `Task.tagIds`, `Task.importance`, `Task.effectiveImportance`, `Card.tagIds` and `Card.effectiveImportance` are "Always sent": the mappers must set each of them. A nil Go slice is sent as `null`, so build `tagIds` with `make([]int64, 0, n)`. They stay out of `required` until the contract close (docs/spec/api-planned.md, "Contract close").
- `PostponeFromBot` builds `UpdateTaskFieldsParams` by hand: a new column left out compiles and silently writes its zero value. Copy every column from `row` (AC-7 pins `importance`).
- A-9: timestamps come from `s.clock.Now()`; the seed uses its `now`. Close every DB handle and `os.Root` in `t.Cleanup`.
- The blocks moved from `api-planned.md` are copied contract text, not hand-written lines: they do not count in the budget, and their oracle is the byte-identical move. Part A moves ≈ 202 YAML lines, Part B ≈ 77 (each appears twice in the diff).
- `mergeTaskPatch` stays pure: the Tag id checks that need the database (`ListTagIDs`, `ListTaskTagIDs`) run in `UpdateTask` inside the transaction, around it.
- Work the Parts in order, one commit each; do not ask before starting them.

## Report

### What changed

Part A — Tags (`50cd6e0`):

- `api/openapi.yaml`: blocks B/1…B/4 moved from `docs/spec/api-planned.md`, each where its heading says, byte-identical (checked by a script: the text of every block of the original "Task 052 Part A" section is a substring of the new `openapi.yaml`). `api-planned.md` keeps each heading and the line "Moved into `api/openapi.yaml` by task 052 Part A.".
- `internal/db/migrations/00010_tags.sql`: `-- +goose Up` plus the 00010 block of `data-model.md`, written by extracting the block; `diff` against the spec is empty.
- `internal/db/queries/tags.sql`: the Part A queries of Contracts (sqlc accepts `sqlc.slice`, so `ListTagIDs` is generated) plus `GetTagTaskCount` and `ListTagIncompatibleIDs` (Decisions).
- `internal/httpapi/tags.go`: `ListTags`, `CreateTag`, `UpdateTag`, `DeleteTag`, `tagView`, `toAPITag`, `tagsError`, and the shared checks `checkTagName`, `checkImportance`, `checkIDList`, `requireTags`, `checkTagNameFree`, `sameIDSet`.
- `internal/httpapi/tags_test.go`: `TestTagCreate`, `TestTagList`, `TestTagUpdate`, `TestTagDelete`.
- data-model.md 00010: "Status: built (task 052)". architecture.md has no mark that names task 052.

Part B — Task Tags and Importance (`ef2a2d3`):

- `api/openapi.yaml`: blocks B/5…B/9 moved byte-identical (same script); B/8 inserted before the `Rules:` line of `updateTask`, which became `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23.`; B/9 replaced the `Task.version` description.
- Queries: `GetTaskView`, `UpdateTaskFields`, `ListBoardCards` gained `importance`; new `ListTaskTagIDs`, `DeleteTaskTags`, `InsertTaskTag`, `ListProjectTaskTags`.
- `internal/planning/importance.go`: `Importance` (+ `ImportanceLow/Normal/High`), `TagInfo`, `Tags`, `EffectiveImportance`; `importance_test.go` `TestEffectiveImportance`.
- `internal/httpapi/tasks.go`: `taskView` sets `TagIds` (non-nil), `Importance`, `EffectiveImportance`. `UpdateTask` calls `readTagPatch` (unknown id, changed set) inside the transaction; `mergeTaskPatch` (still pure) checks `tagIds` and `importance`, answers the 404 of an unknown Tag after the 400 and before `version_conflict`, merges `importance`, and counts both in `changed`; `writeTaskTags` rewrites the set after the one `UpdateTaskFields`.
- `internal/httpapi/board.go`: `projectTaskTags` (one `ListProjectTaskTags` per Board); `toAPICard` takes the Card's Tag ids and the Board's `planning.Tags`.
- `internal/httpapi/bot_actions.go`: `PostponeFromBot` copies `Importance: row.Importance`.
- Tests: `TestUpdateTaskTags`, `TestUpdateTaskImportance`, `TestGetBoardTags`, `TestPostponeFromBot/keeps_importance_and_tags`.

Part C — seed:

- `internal/db/queries/seed.sql`: `SeedInsertTag`, `SeedInsertTagIncompatibility`, `SeedInsertTaskTag`, `SeedSetTaskImportance` (writes only `importance`).
- `internal/seed/data.go`: `var tags []tagSpec` in seed.md order; `taskSpec.Tags`, `taskSpec.Importance` filled from seed.md "Tasks (phases B, C1, P)".
- `internal/seed/seed.go`: `insertTags` (before the first Project, then the incompatible pairs), `setTaskPlanning` after each `insertTask`, `nullableString`. `Summary` and the CLI line are unchanged.
- Tests: `TestRun/tags`, `TestSeedDerivedValues/tags`.

### Decisions

- Two queries beyond the Contracts table: `GetTagTaskCount` and `ListTagIncompatibleIDs` (one Tag's count and its incompatible ids in name order), used by `tagView` for the single-Tag answers of `createTag` and `updateTag`. `listTags` uses `ListTags` and `ListTagIncompatibilities` as listed.
- `updateTag` writes the row (and `updated_at`) only when the name, the default Importance or the incompatible set differs from the stored one; the incompatible rows are rewritten only when the set differs. A no-op PATCH answers the stored Tag, as `updateProject` does.
- In `checkIDList` the Tag's own id wins over a repeat: a list with both answers `invalid_format`.
- `defaultImportance` and `importance` are also checked in Go (`invalid_format`) after the request validator, so the database CHECK can never surface as a 500.
- `readTagPatch` skips the database lookup when the Tag list already fails the field checks (more than 10, a repeat): the 400 comes first either way.
- The request validator applies `maxLength: 40` to the untrimmed name, so a 40-character name with surrounding spaces answers 400 `too_long` (contract behavior; the test of a 40-character name sends it without spaces).
- Seed Tags take `created_at = updated_at = now − 240 h`, as the Projects and Columns (seed.md gives Tags no stamp).
- Internal names of the task file matched the code. New test helpers: `tagURL`, `createTag`, `newTag`, `updatedTag`, `listTags`, `wantIDList`, `countRows`.

### Deviations

- Budget: Part A has about 860 hand-written lines (`tags.go` 434, `tags_test.go` 348) and Part B about 690 (with the `gofmt` realignment of two struct literals), above the 500-line guide of AGENTS.md. The files stay inside the Files table; tests are about half of each Part.

### Follow-ups

- The recorded mockup fixtures (`web/mockups/fixtures/recorded/**`) predate this task, so their Task and Card answers lack `tagIds`, `importance` and `effectiveImportance`. This task changes no web file; the phase B web task re-records them with `go tool task mockups:fixtures`.

### Oracles

| AC | Oracle (independent of this session) | Regression proof |
|---|---|---|
| AC-1 | P-23 (name trimmed, 1–40, unique ignoring case); blocks B/2 and B/4 in `api/openapi.yaml` and the generated validator (`maxLength: 40` answers `too_long`); the Owner | `TestTagCreate`, `TestTagList` |
| AC-2 | block B/2 (`updateTag` description: `duplicate`, `invalid_format` for itself, 404, case change allowed, `null` clears) and B/4 (`incompatibleTagIds` in name order); P-23 | `TestTagUpdate` |
| AC-3 | data-model.md 00010 (`ON DELETE CASCADE` on `task_tags` and on both sides of `tag_incompatibilities`); data-model.md Planned changes ("No bump: a Tag delete"); block B/9 (`deleteTag` does not increment `Task.version`) | `TestTagDelete` |
| AC-4 | block B/7 (`maxItems: 10`, `too_long`, `duplicate`, 404) and B/8 (not guarded by `version`); data-model.md Planned changes (one bump per request); P-4, P-23 | `TestUpdateTaskTags` |
| AC-5 | P-23 effective Importance formula; block B/5 (`effectiveImportance` description) | `TestEffectiveImportance`, `TestUpdateTaskImportance` |
| AC-6 | block B/6 (`Card.tagIds` in name order, `effectiveImportance`, always sent); A-7 (lists are `[]`); "one query per Board": the Owner reads `GetBoard` (one `ListProjectTaskTags` call, no query inside the Card loop) | `TestGetBoardTags` |
| AC-7 | P-16.4 («На завтра» changes only the Deadline); data-model.md Planned changes ("A Bot action that edits fields … copies every other field from the row") | `TestPostponeFromBot/keeps_importance_and_tags` |
| AC-8 | seed.md "Tags (phase B)", "Tasks (phases B, C1, P)" and "Expected derived values" ("Card Tag chips", "Importance", "Tag use") | `TestRun/tags`, `TestSeedDerivedValues/tags` |

Task DoD: the migration DDL equals data-model.md 00010 (`diff` empty); `api-planned.md` keeps only the B/1…B/9 headings and the "Moved into" lines, and `api/openapi.yaml` holds the blocks byte-identical (script); no web file changed except `web/src/api/gen`; `grep -nE 'planned(: | \()task 052' docs/spec/data-model.md docs/spec/architecture.md` finds nothing; `internal/planning` imports none of `database/sql`, `internal/db/…`, `internal/clock`.

No visual criterion, so no screenshots.

### Verify

For all three Parts, `go tool task gen:check`, the Part's `test:go:one` lines and `go tool task verify` pass.
