# Planned API (phases A–D, M)

This file holds the planned API (product.md P-1) that is not built yet: OpenAPI blocks for the server tasks of the
planning phases A–D (051–062, all moved) and of phase M, Agent access (081), one subsection per task Part. The blocks stay out of `api/openapi.yaml` on purpose.
`go tool task gen:check` regenerates the server and client code from that file, and an operation without a handler
does not compile (`strict-server`). `api/openapi.yaml` stays the contract (ADR 0004) for everything that is built;
this file is the plan of what is not built yet.

A server task moves the blocks of its Part into `api/openapi.yaml`, in the listed order, as "Where a block goes"
says. Then it runs `go tool task gen`, implements the operations and fields, and commits the spec, the generated code
and the implementation in one commit, so `go tool task gen:check` passes. In this file a moved block keeps its
heading line, and one line replaces its YAML:

```text
Block <id> — <where>:

Moved into `api/openapi.yaml` by task NNN Part X.
```

The YAML that lands in `api/openapi.yaml` is byte-identical to the block: the block is the oracle of the move.
Phase R (Postpone from the web) is web-only and has no block.

## Contract rules

These rules keep `go tool task verify` green on every server and web branch of phases A–D.

1. New operations, new schemas and new tags are free: generated hooks that no web code uses yet compile.
2. A new request field is optional. A PATCH field that can be cleared carries `x-go-type: nullable.Nullable[T]`
   (A-7).
3. A property added to a schema that exists before the task (`Settings`, `Task`, `Card`, `Column`, `Tag`, `DayPlan`)
   is **not** listed in `required`: web tests build these schemas as typed literals, and a new required field fails
   `tsc -b`. It carries `x-omitempty: false` (and, when it is not nullable, `x-go-type-skip-optional-pointer: true`),
   so its Go type is the one it will have once it is required, and the field is always on the wire (`null` stays
   `null`, lists stay `[]`). Its description says "Always sent; optional in the schema until the contract close lists
   it in `required`.", or "Always sent (planned field, as `<field>`)." when it follows another planned field.
   The fields stay optional through phases A–D. The contract close (section "Contract close") moves all of them into
   `required` after 062 and the last web task of phase D, and the Go code does not change then (verified:
   `TagIds []int64 json:"tagIds"`, `PlanDate *string json:"planDate"`, `IsPool bool json:"isPool"`,
   `EffectiveImportance Importance`). A brand-new schema lists every property in `required`, as A-7 does.
   - No web task edits `api/openapi.yaml`, `internal/apigen/`, `internal/db/store/` or `web/src/api/gen/`. The
     server task of each phase has already generated the client. `api/oapi-codegen.yaml` has `embedded-spec: true`,
     so any spec edit also rewrites the embedded spec in `internal/apigen/apigen.gen.go`. A web branch and the next
     server branch both start from the same server branch, and two spec edits there conflict for certain; the
     autopilot selector cannot see it, because `next-task.mjs` leaves the generated prefixes out of its
     disjointness check.
   - Web code reads a planned field as optional (`?? []`, `?? null`) until the contract close.
4. A `$ref` with extensions is wrapped in `allOf`: OpenAPI 3.0 ignores the siblings of a `$ref`.
5. No new `ErrorCode` or `FieldCode` value. `web/src/api/errors.ts` calls ``t(`errors.${code}`)`` with a typed key,
   so a new code fails `tsc` without a `ru.ts` string, and that string is UI copy. Mapping used everywhere:
   duplicate name → 409 `name_taken`; unknown id in a body or path → 404 `not_found`; Archived → 409
   `task_archived`; repeated list item → 400 `duplicate`; date before today → 400 `out_of_range`; date after today →
   400 `in_future`; Pool/Final clash and wrong-kind fields → 400 `invalid_format`; no Final column of the kind
   completion → 409 `no_final_column`.
   Phase M exception: no existing code fits the 21st Agent token, so block M/5 adds the `ErrorCode` value
   `too_many_agent_tokens`. Task 081 Part A adds its `ru.ts` string in the same commit, so `tsc -b` stays green. The
   string is the one the Owner approved in the design task 080 (P-30, brief 12.2), so 081 depends on 080.
6. No Cyrillic in `api/openapi.yaml`: its descriptions reach `web/src/api/gen`, where `npm run check:cyrillic`
   fails on them. The contract holds no UI text.
7. The planned API lives in this file. A server task moves its Part's blocks into `api/openapi.yaml` (see the top of
   this file), runs `go tool task gen`, implements them and commits all of it in the same commit (`gen:check`).

## Where a block goes

A block id is `<phase>/<n>` (`A/1`, `C1/17`, `P/6a`); it is not a product rule (`P-n`) or an architecture section
(`A-n`). Each block heading names its kind and its place:

| Block kind | Where it goes in `api/openapi.yaml` |
|---|---|
| tags | append to the top-level `tags:` list (right before `paths:`) |
| paths | append at the end of `paths:` (right before `components:`) |
| parameters | append at the end of `components/parameters` (right before `  headers:`) |
| schemas | append at the end of `components/schemas` (end of the file) |
| props of X | append to `properties` of schema X (after its last property); `required` unchanged |
| description of operation X | replace the whole `description: >-` block of operation X |
| description of property X.p | replace the `description` of property p of schema X |
| insert into operation X | insert the lines right before the `Rules:` line of X's description, then replace that `Rules:` line with the given one |
| response of operation X | insert the lines after the named response of X |
| enum value of X | append the lines to the `enum` list of schema X (after its last value) |
| description of response X | replace the whole `description: >-` block of `components/responses/X` |
| info description | replace the named paragraph of `info.description` |

The Parts are moved in task order, and the blocks of a Part in the listed order. A description or `Rules:` line that a
block replaces is the one the blocks of earlier Parts left.

## New operations

| Phase / task | Method and path | operationId | Request | 2xx | Errors | Block |
|---|---|---|---|---|---|---|
| B 052 A | GET `/tags` | listTags | — | 200 `Tag[]` name order | 401, 500 | B/2 |
| B 052 A | POST `/tags` | createTag | `TagCreate` | 201 `Tag` | 400, 401, 404 (incompatible id), 409 `name_taken`, 500 | B/2 |
| B 052 A | PATCH `/tags/{tagId}` | updateTag | `TagPatch` | 200 `Tag` | 400 (`duplicate`, `invalid_format` self), 401, 404, 409 `name_taken`, 500 | B/2 |
| B 052 A | DELETE `/tags/{tagId}` | deleteTag | — | 204 | 401, 404, 500 | B/2 |
| C1 053 B | GET `/day-rules` | listDayRules | — | 200 `DayRule[]` creation order | 401, 500 | C1/9 |
| C1 053 B | POST `/day-rules` | createDayRule | `DayRuleCreate` | 201 `DayRule` | 400 (`required`, `out_of_range`, `duplicate`), 401, 404 (tagId), 500 | C1/9 |
| C1 053 B | PATCH `/day-rules/{ruleId}` | updateDayRule | `DayRulePatch` | 200 `DayRule` | 400, 401, 404, 500 | C1/9 |
| C1 053 B | DELETE `/day-rules/{ruleId}` | deleteDayRule | — | 204 | 401, 404, 500 | C1/9 |
| C1 054 B | GET `/plan?date=` | getDayPlan | query `date` (LocalDate, default today) | 200 `DayPlan` | 400, 401, 500 | C1/19 |
| C1 054 B | GET `/plan/pool` | listPoolTasks | — | 200 `PoolTask[]` | 401, 500 | C1/19 |
| C1 054 B | POST `/plan/tasks` | planTasks | `PlanTasksRequest {date, taskIds}` | 204 | 400 (`out_of_range`, `duplicate`), 401, 404, 409 `task_archived`, 500 | C1/19 |
| C2 058 B | POST `/plan/drafts` | buildPlanDraft | `BuildPlanDraftRequest {date}` | 200 `PlanDraft` | 400 (`out_of_range`), 401, 500 | C2/2 |
| C2 058 B | POST `/plan/drafts/{date}/accept` | acceptPlanDraft | — | 204 | 401, 404 (no draft), 500 | C2/2 |
| C2 058 B | POST `/plan/drafts/{date}/items/{taskId}/accept` | acceptPlanDraftItem | — | 204 | 401, 404 (not a placed item), 500 | C2/2 |
| C2 058 B | DELETE `/plan/drafts/{date}/items/{taskId}` | removePlanDraftItem | — | 204 | 401, 404, 500 | C2/2 |
| E 060 B | GET `/statistics?weeks=` | getStatistics | query `weeks` 4/8/12 (default 8) | 200 `Statistics` | 400, 401, 500 | E/9 |
| D 061 B | GET `/cycle` | getCycle | — | 200 `Cycle` | 401, 500 | D/2 |
| D 061 B | PATCH `/cycle` | updateCycle | `CyclePatch` | 200 `Cycle` | 400, 401, 404 (Tag), 500 | D/2 |
| D 061 B | DELETE `/cycle` | deleteCycleData | — | 204 | 401, 500 | D/2 |
| D 061 B | POST `/cycle/periods` | createCyclePeriod | `CyclePeriodCreate` | 201 `CyclePeriod` | 400 (`in_future`, `duplicate`, `out_of_range`), 401, 500 | D/2 |
| D 061 B | PATCH `/cycle/periods/{periodId}` | updateCyclePeriod | `CyclePeriodPatch` | 200 `CyclePeriod` | 400, 401, 404, 500 | D/2 |
| D 061 B | DELETE `/cycle/periods/{periodId}` | deleteCyclePeriod | — | 204 | 401, 404, 500 | D/2 |
| D 062 B | GET `/plan/conflicts` | listPlanConflicts | — | 200 `PlanConflict[]` | 401, 500 | D/10 |
| M 081 A | GET `/agent-tokens` | listAgentTokens | — | 200 `AgentToken[]` creation order | 401, 500 | M/2 |
| M 081 A | POST `/agent-tokens` | createAgentToken | `AgentTokenCreate` | 201 `AgentTokenCreated` | 400, 401, 409 (`name_taken`, `too_many_agent_tokens`), 500 | M/2 |
| M 081 A | DELETE `/agent-tokens/{tokenId}` | revokeAgentToken | — | 204 | 401, 404, 500 | M/2 |

New tags: `tags`, `day-rules`, `plan`, `statistics`, `cycle`; (phase M) `agent-tokens`. New path parameters: `TagId`, `RuleId`, `DraftDate`,
`PeriodId`; (phase M) `TokenId`. No new error code in phases A–D (contract rule 5); `updateSettings` gains a 404
response in phase T. Phase M adds one error code, `too_many_agent_tokens` (contract rule 5, phase M exception).

## Changed schemas and operations

| Phase / task | Schema / operation | Change | Blocks |
|---|---|---|---|
| A 051 A | `Settings`, `SettingsPatch` | `autoArchiveDays` (enum `AutoArchiveDays` 0/3/7/14/30) | A/1, A/2, A/3 |
| A 051 A | `updateTask` | the order of P-15 (A): `task_archived` is checked before `version_conflict` | A/6 |
| A 051 A | `Task.version` | auto-archive raises it (P-13 A) | A/7 |
| A 051 A | `getSettings`, `updateSettings` | name the setting; P-13 | A/4, A/5 |
| B 052 B | `Task` | `tagIds`, `importance` (nullable), `effectiveImportance` | B/5 |
| B 052 B | `Card` | `tagIds`, `effectiveImportance` | B/6 |
| B 052 B | `TaskPatch` | `tagIds` (≤ 10), `importance` (nullable, clearable) | B/7 |
| B 052 B | `Task.version`, `updateTask` | Tag and Importance changes count; `deleteTag` does not | B/8, B/9 |
| C1 053 A | `Column` / `ColumnPatch` | `isPool`; `updateColumn` Pool rules | C1/1, C1/2, C1/3 |
| C1 053 A | `Task`, `Card` / `TaskPatch` | `planDate` (clearable; a changed value is today or later) | C1/4…C1/7 |
| C1 053 B | `Settings` / `SettingsPatch` | `dayCapacityMinutes` 1–1440 | C1/12, C1/13, C1/16, C1/17 |
| C1 053 B | `Tag`, `deleteTag` | `dayRuleCount`; Day rules deleted with the Tag | C1/14, C1/15 |
| T 055 A | `Settings` | `telegramCaptureProjectId`, `telegramCaptureColumnId` (resolved target), `reminderButtonsBefore`, `reminderButtonsDue` | T/1, T/2, T/4 |
| T 055 A | `SettingsPatch`, `updateSettings` | `telegramCaptureColumnId` (clearable), the two button lists; 404 response | T/3, T/5, T/6 |
| P 057 A | `Task` / `Card` / `TaskPatch` | `recurrence` / `hasRecurrence` / `recurrence` (schema `Recurrence`, clearable) | P/1…P/4 |
| P 057 A | `updateTask`, `moveTask`, `completeTask`, `moveTaskToProject`, `updateColumn`, `deleteColumn` | the copy on completion (P-27) | P/5, P/6a…P/6e |
| C2 058 B | `DayPlan`, `getDayPlan` | `draft` (nullable `PlanDraft`) | C2/4, C2/5 |
| E 059 A | `Column` / `ColumnPatch`, `updateColumn` | `finalKind` | E/1…E/4 |
| E 059 A | `completeTask`, `Task.hasFinalColumn`, `AgendaItem.hasFinalColumn` | the kind completion is the target of the done action | E/5, E/6, E/7 |
| D 061 B | `Tag`, `deleteTag` | `usedByCycle`; cleared from the mapping | D/5, D/6 |
| D 062 A | `DayPlan`, `getDayPlan`, `buildPlanDraft` | `predictedTagIds`; Cycle Tags in suitability | D/7, D/8, D/9 |
| D 062 B | `updateTask` | a `planDate` or `tagIds` change ends the Conflict | D/12 |

The P-15 (A) order and the P-13 (A) version bump are blocks A/6 and A/7. The order is already the code's order
(`UpdateTask` reads the row and answers `task_archived` before `mergeTaskPatch` checks `version`); task 051 adds the
sentence and a regression test (Archived Task, stale `version`, changed `title` → 409 `task_archived`).

## Blocks

### Phase A

#### Task 051 Part A

Block A/1 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/2 — props of `Settings` — append to its `properties`:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/3 — props of `SettingsPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/4 — description of operation `getSettings` — replace its whole `description` block:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/5 — description of operation `updateSettings` — replace its whole `description` block:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/6 — description of operation `updateTask` — replace its whole `description` block:

Moved into `api/openapi.yaml` by task 051 Part A.

Block A/7 — description of property `Task.version` — replace it:

Moved into `api/openapi.yaml` by task 051 Part A.

### Phase B

#### Task 052 Part A

Block B/1 — tags — append to the top-level `tags:` list:

Moved into `api/openapi.yaml` by task 052 Part A.

Block B/2 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 052 Part A.

Block B/3 — parameters — append at the end of `components/parameters`:

Moved into `api/openapi.yaml` by task 052 Part A.

Block B/4 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 052 Part A.

#### Task 052 Part B

Block B/5 — props of `Task` — append to its `properties`:

Moved into `api/openapi.yaml` by task 052 Part B.

Block B/6 — props of `Card` — append to its `properties`:

Moved into `api/openapi.yaml` by task 052 Part B.

Block B/7 — props of `TaskPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 052 Part B.

Block B/8 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23.`:

Moved into `api/openapi.yaml` by task 052 Part B.

Block B/9 — description of property `Task.version` — replace it:

Moved into `api/openapi.yaml` by task 052 Part B.

### Phase C1

#### Task 053 Part A

Block C1/1 — props of `Column` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/2 — props of `ColumnPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/3 — description of operation `updateColumn` — replace its whole `description` block:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/4 — props of `Task` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/5 — props of `Card` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/6 — props of `TaskPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part A.

Block C1/7 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24.`:

Moved into `api/openapi.yaml` by task 053 Part A.

#### Task 053 Part B

Block C1/8 — tags — append to the top-level `tags:` list:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/9 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/10 — parameters — append at the end of `components/parameters`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/11 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/12 — props of `Settings` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/13 — props of `SettingsPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/14 — props of `Tag` — append to its `properties`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/15 — insert into operation `deleteTag` — before its `Rules:` line; that line becomes `Rules: P-23, P-24.`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/16 — insert into operation `getSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-21, P-24.`:

Moved into `api/openapi.yaml` by task 053 Part B.

Block C1/17 — insert into operation `updateSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-24.`:

Moved into `api/openapi.yaml` by task 053 Part B.

#### Task 054 Part B

Block C1/18 — tags — append to the top-level `tags:` list:

Moved into `api/openapi.yaml` by task 054 Part B.

Block C1/19 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 054 Part B.

Block C1/20 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 054 Part B.

### Phase T

#### Task 055 Part A

Block T/1 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 055 Part A.

Block T/2 — props of `Settings` — append to its `properties`:

Moved into `api/openapi.yaml` by task 055 Part A.

Block T/3 — props of `SettingsPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 055 Part A.

Block T/4 — insert into operation `getSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-21, P-24, P-26.`:

Moved into `api/openapi.yaml` by task 055 Part A.

Block T/5 — insert into operation `updateSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-24, P-26.`:

Moved into `api/openapi.yaml` by task 055 Part A.

Block T/6 — response of operation `updateSettings` — insert after the `'401'` response:

Moved into `api/openapi.yaml` by task 055 Part A.

### Phase P

#### Task 057 Part A

Block P/1 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/2 — props of `Task` — append to its `properties`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/3 — props of `Card` — append to its `properties`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/4 — props of `TaskPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/5 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/6a — insert into operation `moveTask` — before its `Rules:` line; that line becomes `Rules: P-5, P-6, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/6b — insert into operation `completeTask` — before its `Rules:` line; that line becomes `Rules: P-6, P-8, P-16.4, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/6c — insert into operation `moveTaskToProject` — before its `Rules:` line; that line becomes `Rules: P-6, P-11, P-14, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/6d — insert into operation `updateColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

Block P/6e — insert into operation `deleteColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

Moved into `api/openapi.yaml` by task 057 Part A.

### Phase C2

#### Task 058 Part B

Block C2/1 — parameters — append at the end of `components/parameters`:

Moved into `api/openapi.yaml` by task 058 Part B.

Block C2/2 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 058 Part B.

The keep rule for a draft whose Tasks are all not placed, in the descriptions of `buildPlanDraft`,
`acceptPlanDraft` and `removePlanDraftItem`, is option (a) of F-12 (settled, "Open decisions").

Block C2/3 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 058 Part B.

Block C2/4 — props of `DayPlan` — append to its `properties`:

Moved into `api/openapi.yaml` by task 058 Part B.

Block C2/5 — insert into operation `getDayPlan` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25.`:

Moved into `api/openapi.yaml` by task 058 Part B.

### Phase E

#### Task 059 Part A

Block E/1 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/2 — props of `Column` — append to its `properties`:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/3 — props of `ColumnPatch` — append to its `properties`:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/4 — insert into operation `updateColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/5 — description of operation `completeTask` — replace its whole `description` block:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/6 — description of property `Task.hasFinalColumn` — replace it:

Moved into `api/openapi.yaml` by task 059 Part A.

Block E/7 — description of property `AgendaItem.hasFinalColumn` — replace it:

Moved into `api/openapi.yaml` by task 059 Part A.

#### Task 060 Part B

Block E/8 — tags — append to the top-level `tags:` list:

Moved into `api/openapi.yaml` by task 060 Part B.

Block E/9 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 060 Part B.

Block E/10 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 060 Part B.

### Phase D

#### Task 061 Part B

Block D/1 — tags — append to the top-level `tags:` list:

Moved into `api/openapi.yaml` by task 061 Part B.

Block D/2 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 061 Part B.

The `in_future` rule of `createCyclePeriod` and `updateCyclePeriod` (start and end today or earlier) is option
(a) of F-14 (settled, "Open decisions").

Block D/3 — parameters — append at the end of `components/parameters`:

Moved into `api/openapi.yaml` by task 061 Part B.

Block D/4 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 061 Part B.

`CyclePrediction.periods` is option (b) of F-13 (settled, "Open decisions").

Block D/5 — props of `Tag` — append to its `properties`:

Moved into `api/openapi.yaml` by task 061 Part B.

Block D/6 — insert into operation `deleteTag` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-29.`:

Moved into `api/openapi.yaml` by task 061 Part B.

#### Task 062 Part A

Block D/7 — props of `DayPlan` — append to its `properties`:

Moved into `api/openapi.yaml` by task 062 Part A.

Block D/8 — insert into operation `getDayPlan` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25, P-29.`:

Moved into `api/openapi.yaml` by task 062 Part A.

Block D/9 — insert into operation `buildPlanDraft` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25, P-29.`:

Moved into `api/openapi.yaml` by task 062 Part A.

#### Task 062 Part B

Block D/10 — paths — append at the end of `paths:`:

Moved into `api/openapi.yaml` by task 062 Part B.

Block D/11 — schemas — append at the end of `components/schemas`:

Moved into `api/openapi.yaml` by task 062 Part B.

Block D/12 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24, P-27, P-29.`:

Moved into `api/openapi.yaml` by task 062 Part B.

### Phase M

Agent access (product.md P-30, ADR 0009). The MCP endpoint `/mcp` is not part of this contract: `docs/spec/mcp.md`
describes it. These blocks are the cookie-only operations that manage Agent tokens.

#### Task 081 Part A

Block M/1 — tags — append to the top-level `tags:` list:

```yaml
  - name: agent-tokens
    description: Agent tokens of the MCP endpoint (P-30, ADR 0009).
```

Block M/2 — paths — append at the end of `paths:`:

```yaml
  /agent-tokens:
    get:
      tags: [agent-tokens]
      operationId: listAgentTokens
      summary: List the Agent tokens
      description: >-
        Returns every Agent token in creation order (oldest first), without
        its value: the Instance stores only a hash of it.
        Rules: P-30.
      responses:
        '200':
          description: All Agent tokens in creation order.
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/AgentToken'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
    post:
      tags: [agent-tokens]
      operationId: createAgentToken
      summary: Create an Agent token
      description: >-
        Creates an Agent token and returns it with its value, once. The name
        is trimmed, 1 to 100 characters, and unique among Agent tokens
        ignoring case (409 `name_taken`). An Instance holds at most 20 Agent
        tokens (409 `too_many_agent_tokens`). The value opens the MCP
        endpoint `/mcp` only, never this API, and no operation returns it
        again.
        Rules: P-30.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/AgentTokenCreate'
      responses:
        '201':
          description: The new Agent token with its value.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AgentTokenCreated'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '409':
          $ref: '#/components/responses/Conflict'
        '500':
          $ref: '#/components/responses/Internal'
  /agent-tokens/{tokenId}:
    parameters:
      - $ref: '#/components/parameters/TokenId'
    delete:
      tags: [agent-tokens]
      operationId: revokeAgentToken
      summary: Revoke an Agent token
      description: >-
        Deletes the Agent token. The next `/mcp` request with its value gets
        401 at once; its name is free again.
        Rules: P-30.
      responses:
        '204':
          description: The Agent token is revoked.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
```

Block M/3 — parameters — append at the end of `components/parameters`:

```yaml
    TokenId:
      name: tokenId
      in: path
      required: true
      description: Agent token id.
      schema:
        type: integer
        format: int64
```

Block M/4 — schemas — append at the end of `components/schemas`:

```yaml
    AgentToken:
      type: object
      required: [id, name, createdAt, lastUsedAt]
      properties:
        id:
          type: integer
          format: int64
        name:
          type: string
          description: 1 to 100 characters, unique among Agent tokens ignoring case.
        createdAt:
          type: integer
          format: int64
        lastUsedAt:
          type: integer
          format: int64
          nullable: true
          description: >-
            The last `/mcp` request with this token, updated at most once a
            minute; `null` until the first one.
    AgentTokenCreate:
      type: object
      required: [name]
      properties:
        name:
          type: string
          description: Trimmed; 1 to 100 characters.
    AgentTokenCreated:
      type: object
      required: [token, value]
      properties:
        token:
          $ref: '#/components/schemas/AgentToken'
        value:
          type: string
          description: >-
            The secret, returned only here: `mj_` followed by the base64url
            form (no padding) of 32 random bytes, 46 characters in all. The
            client shows it once and keeps no copy.
```

Block M/5 — enum value of `ErrorCode` — append to its `enum`:

```yaml
        - too_many_agent_tokens
```

Block M/6 — description of response `Conflict` — replace its whole `description` block:

```yaml
      description: >-
        A conflict with the current state. The operation description names
        the possible codes: `version_conflict` (with `currentVersion`),
        `anchor_not_found`, `name_taken`, `too_many_columns`, `last_column`,
        `column_not_empty`, `column_not_final`, `task_archived`,
        `task_not_completed`, `no_final_column`, `too_many_attachments`,
        `telegram_not_configured`, `telegram_not_linked`,
        `too_many_agent_tokens`.
```

Block M/7 — info description — replace the paragraph that starts with `Every operation needs a session cookie`:

```yaml
    Every operation needs a session cookie (security scheme `cookieAuth`),
    except `login`. `GET /healthz` and the MCP endpoint `/mcp` (Agent
    tokens, P-30) are outside this contract.
```

## Contract close

Done by task 078: the planned response fields are `required` in `api/openapi.yaml`.

## Open decisions

Rules that product.md does not settle. Each row gives the options and the one that the blocks above and the server
tasks use ("Used now"). On 2026-10-24 the Owner settled every row with its "Used now" option and worded the result
line of F-8. A row added later stays pending until the Owner decides, and a server task that relies
on a pending row names it under "Notes for the worker" and stops before the Part that needs it (AGENTS.md,
Ambiguity).

The Owner settles the pending decisions of a task before the autopilot reaches that task. A task that stops keeps its
`task/NNN` branch, and `.dsh/skills/autopilot/next-task.mjs` counts an existing branch as a satisfied dependency
whatever its status, so the next task of the chain would start on top of the blocked one. A task count
(`/autopilot N`) does not prevent this: a blocked task is not a completed one. When a task does stop, answer its
questions file before the next autopilot run.

| # | Gap (phase) | Options | Used now | Status |
|---|---|---|---|---|
| F-1 | Range of N in «Через N дней после выполнения» (P) | (a) 1–365; (b) 1–99; (c) no upper limit | (a) 1–365: a yearly routine fits, the CHECK and the schema stay simple. Block P/1 (`Recurrence.intervalDays`). | settled: the Owner, 2026-10-24 |
| F-2 | Defaults and ranges of «Обычная длина цикла», «Обычная длительность» and the N of «За N дней до начала → тег …» (D) | (a) length 28 (15–99), duration 5 (1–14), N 1–14; (b) other values | (a): 99 matches the "longer than 99 days are ignored" rule; 28 and 5 are the common defaults. Block D/4 (`CyclePatch`). | settled: the Owner, 2026-10-24 |
| F-3 | The period length after 3 recorded cycles (D): P-29 gives only the cycle length rule | (a) once 3 cycles are recorded, the median of the last 3–6 periods that have an end date (at least 3), else the usual duration; (b) always the usual duration | (a), the same rule as the cycle length. Task 061. | settled: the Owner, 2026-10-24 |
| F-4 | What «Удалить все данные цикла» deletes (D) | (a) periods, Conflicts, usual values, mapping, and the switch goes off; (b) periods and Conflicts only | (a): every field of the section is Cycle data under ADR 0007; the Owner starts from zero. Block D/2 (`deleteCycleData`). | settled: the Owner, 2026-10-24 |
| F-5 | Which Cycle changes record Conflicts (D): P-29 names "the prediction shifts or a start date is logged". Two more cases: the write that turns the Cycle off, and the move of the predicted periods as days pass with no logged start (F-13 (b): a new predicted period appears and no write happens) | (a) every Cycle write (periods, usual values, mapping, turning the switch on); (b) only period writes and usual values. For the move as days pass: (c) it records no Conflict; (d) a once-per-date check (for example in the Reminders `Tick`) records the Tasks that suited the day before | (a) and (c): a new mapping or turning the Cycle on changes date Tags the same way; the write that turns it off records none (P-29: while it is off the Cycle makes no Conflicts); only a write records a Conflict, and Day rule edits never do (planning decision Q33). Block D/2 (`updateCycle`), task 062. | settled: the Owner, 2026-10-24 |
| F-6 | Does the Tag use count of the delete dialog include Archived Tasks (B)? seed.md avoids the case | (a) yes; (b) no | (a): the delete removes the Tag from Archived Tasks too, so the dialog must count them. Blocks B/2 (`listTags`) and B/4 (`Tag.taskCount`). | settled: the Owner, 2026-10-24 |
| F-7 | Quick capture with more than 10 matching `#tags` (T) | (a) the first 10 attach, the rest stay in the Title; (b) none attach; (c) the message is refused | (a). Task 056. | settled: the Owner, 2026-10-24 |
| F-8 | «Принять план» pressed when today's draft has no placed Task left or its date has passed (C2): P-16.4 has only «✅ План принят» | (a) a new result line whose text the Owner words; (b) answer with no line and leave the buttons | (a): the press changes nothing, removes the buttons and adds «Черновик плана уже устарел» (P-16.4). Task 058. | settled: the Owner, 2026-10-24 |
| F-9 | «Через 1 ч» pressed when the Deadline has lost its time or was removed after the message was sent (T) | (a) the Deadline becomes now + 1 h (timed), result line «➡️ Перенесено на <new Deadline>»; (b) no change, an «Уже выполнена»-style answer with a new text | (a): it uses only existing copy. Task 055. | settled: the Owner, 2026-10-24 |
| F-10 | Does a move into a Final column of the kind cancellation create the Recurrence copy (P, E)? The letter of P-6 (E) + P-27 says yes | (a) yes: cancelling one occurrence keeps the series; (b) no: cancelling ends the series | (a), the letter; the Owner clears the Recurrence to end a series. Tasks 057, 059. | settled: the Owner, 2026-10-24 |
| F-11 | Task 051 depends on 032–034 because P-1 says the phases come after them | (a) keep; (b) drop, so server work can start while 032 waits for its screenshots | (a) unless the Owner wants (b). | settled: P-1 says the phases come after 032–034; the Owner may drop the dependency |
| F-12 | An Owner-built Plan draft that places no Task (capacity 0, a full day, every candidate larger than the day) (C2). P-25 discards a draft "once no placed Task is left in it (each accepted or removed)" and P-24 says the draft lists a too-large Task with «Не помещается в день — разбейте задачу» | (a) keep it with its not-placed items until it is rebuilt, its date passes or its last item is removed; the "no placed Task left" discard applies to the accept or remove of the last placed item; the morning build still keeps no such draft; (b) do not keep it: the not-placed list is only in the `buildPlanDraft` answer and is gone on the next read | (a): the Owner sees why nothing was proposed and can «Убрать» the items; the parenthesis of P-25 ties the discard to the Owner handling items. Task 058 and block C2/2 (`buildPlanDraft`, `acceptPlanDraft`, `removePlanDraftItem`) use (a). | settled: the Owner, 2026-10-24 |
| F-13 | Which 3 cycles are predicted when the last recorded start is long ago (D). P-29 says only "predicts 3 cycles ahead" | (a) the 3 cycles after the last recorded start (k = 1..3), which can all lie before today after a gap in logging: no future date gets Cycle Tags and the move action of a Conflict finds no date; (b) keep stepping k until 3 predicted periods end today or later | (b): "ahead" reads as ahead of today, and the Conflict action needs a range that is not in the past. A period counts while its last day is today or later, so a predicted period under way today still gives today its Tags (a stricter "start on or after today" would drop it). Task 061 (the prediction) and `CyclePrediction.periods` in block D/4 use (b). | settled: the Owner, 2026-10-24 |
| F-14 | May a recorded period's end date lie in the future (D)? P-29 says only "each with an optional end date" | (a) no: start and end are today or earlier (`in_future`); a running period has no end yet and covers the period length of the prediction (`periodDays`: the usual duration until 3 cycles are recorded); (b) a future end date is allowed (the start stays today or earlier) | (a): logging, not planning; the end is added when the period ends. Task 061 and block D/2 (`createCyclePeriod`, `updateCyclePeriod`) use (a). | settled: the Owner, 2026-10-24 |
| F-15 | How the "Always sent" fields of contract rule 3 become `required` | (a) one contract-only change, the contract close, after 062 and the last web task of phase D; no web task edits the spec or a generated tree; (b) each phase's web task moves its fields, and each next server task depends on that web task (a strict server–web–server chain) | (a): with (b) as first written, a web branch and the next server branch both edit `api/openapi.yaml` and the embedded spec in `apigen.gen.go` (`embedded-spec: true`) and conflict for certain; (b) without the extra dependency is that conflict, with it the chain loses all parallel lanes. Contract rule 3 and "Contract close" use (a). | settled: planning decision Q41 (additive contract; the contract close) |

Server tasks and the decisions they rely on (all settled): 052 F-6; 055 F-9; 056 F-7; 057 F-1, F-10; 058 F-8, F-12; 059 F-10;
061 F-2, F-3, F-4, F-13, F-14; 062 F-5, F-13. Tasks 051, 053, 054 and 060 rely on none.
