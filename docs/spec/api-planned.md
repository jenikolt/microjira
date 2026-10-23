# Planned API (phases A–D)

This file holds the API of the planning phases A–D (product.md P-1) that is not built yet: OpenAPI blocks for the
server tasks 051–062, one subsection per task Part. The blocks stay out of `api/openapi.yaml` on purpose.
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

New tags: `tags`, `day-rules`, `plan`, `statistics`, `cycle`. New path parameters: `TagId`, `RuleId`, `DraftDate`,
`PeriodId`. No new error code (contract rule 5); `updateSettings` gains a 404 response in phase T.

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

```yaml
    AutoArchiveDays:
      type: integer
      format: int32
      enum: [0, 3, 7, 14, 30]
      x-enum-varnames: [Never, Days3, Days7, Days14, Days30]
      description: >-
        Days without a change after which the Instance archives a Completed
        Task at local midnight (auto-archive, P-13); 0 means never.
```

Block A/2 — props of `Settings` — append to its `properties`:

```yaml
        autoArchiveDays:
          allOf:
            - $ref: '#/components/schemas/AutoArchiveDays'
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            Auto-archive setting (P-13). Always sent; optional in the schema
            until the contract close lists it in `required`.
```

Block A/3 — props of `SettingsPatch` — append to its `properties`:

```yaml
        autoArchiveDays:
          $ref: '#/components/schemas/AutoArchiveDays'
```

Block A/4 — description of operation `getSettings` — replace its whole `description` block:

```yaml
      description: >-
        Returns the settings stored in the database: Owner time zone, public
        URL, notification settings, Quiet hours, the auto-archive setting and
        the time of the last automatic backup. The password and the bot token
        are never returned.
        Rules: P-7, P-13, P-16.2, P-18, P-21.
```

Block A/5 — description of operation `updateSettings` — replace its whole `description` block:

```yaml
      description: >-
        Merges the given fields into the settings. `timeZone` must be a known
        IANA name and cannot be cleared; a change recomputes the absolute
        moment of every Deadline in one transaction (wall-clock date and time
        stay). `publicUrl` must be an absolute `http`/`https` URL without query
        or fragment; a trailing slash is removed; `null` clears it. A change
        of `autoArchiveDays` takes effect at the next local midnight.
        Rules: P-7, P-13, P-16.2, P-18.
```

Block A/6 — description of operation `updateTask` — replace its whole `description` block:

```yaml
      description: >-
        Merges the given fields into the Task (autosave). `version` is
        required. An Archived Task is read-only: the answer is 409
        `task_archived`, and this check comes before the version check, so a
        stale save on a Task that was archived meanwhile (by the Owner or by
        auto-archive) always gets `task_archived`, never `version_conflict`.
        When the request changes `title` or `description` and `version` is
        not the current one, the answer is 409 `version_conflict` with
        `currentVersion`; other fields apply regardless of `version`.
        `deadlineTime` needs a `deadlineDate` (in the request or already
        stored), else 400 with field code `invalid_format`. Setting
        `deadlineDate` to `null` also clears `deadlineTime`. A Deadline in the
        past is accepted. `null` clears `estimateMinutes`. Every successful
        change returns the full Task with the new `version`.
        Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2.
```

Block A/7 — description of property `Task.version` — replace it:

```yaml
          description: >-
            Incremented on every change of this Task: its own fields, its own
            moves, its Completed or Archived state (auto-archive included,
            P-13), and the Description rewrite by `deleteAttachment`. Position
            shifts caused by moving, restoring or deleting other Tasks do not
            increment it; neither do Time entry changes or `uploadAttachment`
            (derived values such as `spentMinutes` and `attachmentCount` do
            not count). Send it back in `updateTask`.
```

### Phase B

#### Task 052 Part A

Block B/1 — tags — append to the top-level `tags:` list:

```yaml
  - name: tags
    description: Global Tags of Tasks and dates (P-23).
```

Block B/2 — paths — append at the end of `paths:`:

```yaml
  /tags:
    get:
      tags: [tags]
      operationId: listTags
      summary: List all Tags
      description: >-
        Returns every Tag in name order (case-insensitive name, then id) with
        its default Importance, its incompatible Tags and the number of Tasks
        that have it, Archived Tasks included.
        Rules: P-23.
      responses:
        '200':
          description: All Tags in name order.
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/Tag'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
    post:
      tags: [tags]
      operationId: createTag
      summary: Create a Tag
      description: >-
        Creates a Tag. The name is trimmed, 1 to 40 characters, and unique
        among Tags ignoring case (409 `name_taken`). `incompatibleTagIds`
        names existing Tags (an unknown id gives 404), each once (field code
        `duplicate`).
        Rules: P-23.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TagCreate'
      responses:
        '201':
          description: The new Tag.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Tag'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '409':
          $ref: '#/components/responses/Conflict'
        '500':
          $ref: '#/components/responses/Internal'
  /tags/{tagId}:
    parameters:
      - $ref: '#/components/parameters/TagId'
    patch:
      tags: [tags]
      operationId: updateTag
      summary: Change a Tag
      description: >-
        Merges the given fields into the Tag. A new name must be unique among
        Tags ignoring case (409 `name_taken`); a change of the case of its own
        name is allowed. `null` clears `defaultImportance`.
        `incompatibleTagIds` replaces the list: existing Tags only (an unknown
        id gives 404), each once (field code `duplicate`), never the Tag
        itself (field code `invalid_format`).
        Rules: P-23.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TagPatch'
      responses:
        '200':
          description: The Tag after the change.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Tag'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '409':
          $ref: '#/components/responses/Conflict'
        '500':
          $ref: '#/components/responses/Internal'
    delete:
      tags: [tags]
      operationId: deleteTag
      summary: Delete a Tag
      description: >-
        Deletes the Tag permanently. It is removed from every Task, Archived
        ones included (the Tasks keep their `version`), and from every
        incompatible list.
        Rules: P-23.
      responses:
        '204':
          description: The Tag is deleted.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
```

Block B/3 — parameters — append at the end of `components/parameters`:

```yaml
    TagId:
      name: tagId
      in: path
      required: true
      description: Tag id.
      schema:
        type: integer
        format: int64
```

Block B/4 — schemas — append at the end of `components/schemas`:

```yaml
    Importance:
      type: string
      enum: [low, normal, high]
      description: The Owner's rating of how much a Task matters (P-23).
    Tag:
      type: object
      required: [id, name, defaultImportance, incompatibleTagIds, taskCount, createdAt, updatedAt]
      properties:
        id:
          type: integer
          format: int64
        name:
          type: string
          description: 1 to 40 characters, unique among Tags ignoring case.
        defaultImportance:
          allOf:
            - $ref: '#/components/schemas/Importance'
          nullable: true
          description: >-
            The Importance a Task without its own value inherits from this
            Tag; `null` = none.
        incompatibleTagIds:
          type: array
          description: >-
            Tags of Tasks that a date carrying this Tag does not suit (the
            direction is date Tag to Task Tags), in name order.
          items:
            type: integer
            format: int64
        taskCount:
          type: integer
          format: int32
          description: Number of Tasks that have the Tag, Archived Tasks included.
        createdAt:
          type: integer
          format: int64
        updatedAt:
          type: integer
          format: int64
    TagCreate:
      type: object
      required: [name]
      properties:
        name:
          type: string
          minLength: 1
          maxLength: 40
        defaultImportance:
          allOf:
            - $ref: '#/components/schemas/Importance'
          nullable: true
          description: Absent or `null` = none.
        incompatibleTagIds:
          type: array
          items:
            type: integer
            format: int64
    TagPatch:
      type: object
      description: Fields to change; an absent field stays unchanged.
      properties:
        name:
          type: string
          minLength: 1
          maxLength: 40
        defaultImportance:
          type: string
          enum: [low, normal, high]
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: An Importance value (schema `Importance`); `null` clears it.
        incompatibleTagIds:
          type: array
          description: Replaces the list.
          items:
            type: integer
            format: int64
```

#### Task 052 Part B

Block B/5 — props of `Task` — append to its `properties`:

```yaml
        tagIds:
          type: array
          description: >-
            Ids of the Task's Tags (at most 10), in name order. Always sent;
            optional in the schema until the contract close lists it in
            `required`.
          items:
            type: integer
            format: int64
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
        importance:
          allOf:
            - $ref: '#/components/schemas/Importance'
          nullable: true
          x-omitempty: false
          description: >-
            The Task's own Importance; `null` = inherited from its Tags.
            Always sent (planned field, as `tagIds`).
        effectiveImportance:
          allOf:
            - $ref: '#/components/schemas/Importance'
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            The Task value when set, else the highest default Importance of
            its Tags, else `normal` (P-23). Always sent (planned field, as
            `tagIds`).
```

Block B/6 — props of `Card` — append to its `properties`:

```yaml
        tagIds:
          type: array
          description: >-
            Ids of the Task's Tags, in name order. Always sent; optional in the
            schema until the contract close lists it in `required`.
          items:
            type: integer
            format: int64
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
        effectiveImportance:
          allOf:
            - $ref: '#/components/schemas/Importance'
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            Effective Importance (see `Task.effectiveImportance`). Always sent
            (planned field, as `tagIds`).
```

Block B/7 — props of `TaskPatch` — append to its `properties`:

```yaml
        tagIds:
          type: array
          maxItems: 10
          description: >-
            Replaces the Tag set: at most 10 (field code `too_long`), each id
            once (`duplicate`); an unknown Tag gives 404.
          items:
            type: integer
            format: int64
        importance:
          type: string
          enum: [low, normal, high]
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: >-
            The Task's own Importance (schema `Importance`); `null` makes it
            inherit from its Tags.
```

Block B/8 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23.`:

```yaml
        `tagIds` replaces the Tag set and `importance` sets the Task's own
        Importance; neither is guarded by `version`.
```

Block B/9 — description of property `Task.version` — replace it:

```yaml
          description: >-
            Incremented on every change of this Task: its own fields (its Tag
            set and Importance included), its own moves, its Completed or
            Archived state (auto-archive included, P-13), and the Description
            rewrite by `deleteAttachment`. Position shifts caused by moving,
            restoring or deleting other Tasks do not increment it; neither do
            Time entry changes, `uploadAttachment` or `deleteTag` (derived
            values such as `spentMinutes` and `attachmentCount` do not count).
            Send it back in `updateTask`.
```

### Phase C1

#### Task 053 Part A

Block C1/1 — props of `Column` — append to its `properties`:

```yaml
        isPool:
          type: boolean
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            A Pool column: the Plan page offers its Tasks for planning. At most
            one per Project, never a Final column. Always sent; optional in the
            schema until the contract close lists it in `required`.
```

Block C1/2 — props of `ColumnPatch` — append to its `properties`:

```yaml
        isPool:
          type: boolean
          description: >-
            `true` makes this Column the Pool column of its Project and takes
            the flag off the other Column; `false` clears it.
```

Block C1/3 — description of operation `updateColumn` — replace its whole `description` block:

```yaml
      description: >-
        Merges the given fields into the Column. A new name must be unique
        within the Project, ignoring case (409 `name_taken`). A change of
        `isFinal` applies P-6 to every Task of the Column in one transaction:
        setting it makes them Completed (`completedAt` = now); clearing it
        clears `completedAt`, and Archived Tasks lose `archivedAt` and return
        to the Board. `isPool` `true` makes the Column the Pool column of its
        Project and clears the flag on the other Column in the same
        transaction. A Column is never a Pool column and a Final column at
        once: `isPool` `true` on a Final column, or `isFinal` `true` on a Pool
        column (in the request or stored), gives 400 `validation_failed` with
        field code `invalid_format` on that field.
        Rules: P-3, P-6.
```

Block C1/4 — props of `Task` — append to its `properties`:

```yaml
        planDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-omitempty: false
          description: >-
            Plan date (LocalDate): the local date the Owner intends to work on
            the Task; `null` = not planned. Always sent; optional in the schema
            until the contract close lists it in `required`.
```

Block C1/5 — props of `Card` — append to its `properties`:

```yaml
        planDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-omitempty: false
          description: >-
            Plan date (LocalDate); `null` = not planned. Always sent (planned
            field, as `Task.planDate`).
```

Block C1/6 — props of `TaskPatch` — append to its `properties`:

```yaml
        planDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: >-
            Plan date (LocalDate); `null` clears it. A changed Plan date must
            be today or later in the Owner time zone (field code
            `out_of_range`).
```

Block C1/7 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24.`:

```yaml
        `planDate` must be a real date; when it changes it must be today or
        later in the Owner time zone (field code `out_of_range`). The Plan
        date never changes by itself: completion and moves keep it.
```

#### Task 053 Part B

Block C1/8 — tags — append to the top-level `tags:` list:

```yaml
  - name: day-rules
    description: Day rules that give Tags and Day capacity to dates (P-24).
```

Block C1/9 — paths — append at the end of `paths:`:

```yaml
  /day-rules:
    get:
      tags: [day-rules]
      operationId: listDayRules
      summary: List the Day rules
      description: >-
        Returns every Day rule in creation order.
        Rules: P-24.
      responses:
        '200':
          description: All Day rules in creation order.
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/DayRule'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
    post:
      tags: [day-rules]
      operationId: createDayRule
      summary: Create a Day rule
      description: >-
        Creates a Day rule that gives one Tag to a set of dates: some
        weekdays, a date range, or both (then the chosen weekdays inside the
        range). Weekdays or a `startDate` is required (else field code
        `required` on `weekdays`); `endDate` needs a `startDate` (field code
        `required` on `startDate`) and is not before it (`out_of_range` on
        `endDate`); a repeated weekday gives `duplicate`. `capacityMinutes`
        is the rule's own Day capacity, 0 to 1440. An unknown `tagId` gives
        404.
        Rules: P-23, P-24.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DayRuleCreate'
      responses:
        '201':
          description: The new Day rule.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DayRule'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
  /day-rules/{ruleId}:
    parameters:
      - $ref: '#/components/parameters/RuleId'
    patch:
      tags: [day-rules]
      operationId: updateDayRule
      summary: Change a Day rule
      description: >-
        Merges the given fields into the Day rule and applies the checks of
        `createDayRule` to the merged rule. `null` clears `startDate`,
        `endDate` or `capacityMinutes`.
        Rules: P-23, P-24.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DayRulePatch'
      responses:
        '200':
          description: The Day rule after the change.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DayRule'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
    delete:
      tags: [day-rules]
      operationId: deleteDayRule
      summary: Delete a Day rule
      description: >-
        Deletes the Day rule.
        Rules: P-24.
      responses:
        '204':
          description: The Day rule is deleted.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
```

Block C1/10 — parameters — append at the end of `components/parameters`:

```yaml
    RuleId:
      name: ruleId
      in: path
      required: true
      description: Day rule id.
      schema:
        type: integer
        format: int64
```

Block C1/11 — schemas — append at the end of `components/schemas`:

```yaml
    IsoWeekday:
      type: integer
      format: int32
      minimum: 1
      maximum: 7
      description: An ISO weekday, 1 = Monday to 7 = Sunday.
    DayRule:
      type: object
      required: [id, tagId, weekdays, startDate, endDate, capacityMinutes, createdAt, updatedAt]
      properties:
        id:
          type: integer
          format: int64
        tagId:
          type: integer
          format: int64
          description: The Tag the rule gives to the dates it covers.
        weekdays:
          type: array
          description: Covered weekdays, ascending; empty = any weekday inside the range.
          items:
            $ref: '#/components/schemas/IsoWeekday'
        startDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: First date of the range (LocalDate); `null` = no range.
        endDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: Last date of the range (LocalDate); `null` with a `startDate` = an open range.
        capacityMinutes:
          type: integer
          format: int32
          nullable: true
          description: The rule's own Day capacity, 0 to 1440; `null` = the setting applies.
        createdAt:
          type: integer
          format: int64
        updatedAt:
          type: integer
          format: int64
    DayRuleCreate:
      type: object
      required: [tagId]
      properties:
        tagId:
          type: integer
          format: int64
        weekdays:
          type: array
          maxItems: 7
          items:
            $ref: '#/components/schemas/IsoWeekday'
        startDate:
          $ref: '#/components/schemas/LocalDate'
        endDate:
          $ref: '#/components/schemas/LocalDate'
        capacityMinutes:
          type: integer
          format: int32
          minimum: 0
          maximum: 1440
    DayRulePatch:
      type: object
      description: Fields to change; an absent field stays unchanged.
      properties:
        tagId:
          type: integer
          format: int64
        weekdays:
          type: array
          maxItems: 7
          items:
            $ref: '#/components/schemas/IsoWeekday'
        startDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: LocalDate; `null` removes the date range (and `endDate`).
        endDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: LocalDate; `null` makes the range open.
        capacityMinutes:
          type: integer
          format: int32
          minimum: 0
          maximum: 1440
          nullable: true
          x-go-type: nullable.Nullable[int32]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: '`null` clears the own Day capacity.'
```

Block C1/12 — props of `Settings` — append to its `properties`:

```yaml
        dayCapacityMinutes:
          type: integer
          format: int32
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            Day capacity setting in minutes, 1 to 1440 (P-24). Always sent;
            optional in the schema until the contract close lists it in
            `required`.
```

Block C1/13 — props of `SettingsPatch` — append to its `properties`:

```yaml
        dayCapacityMinutes:
          type: integer
          format: int32
          minimum: 1
          maximum: 1440
```

Block C1/14 — props of `Tag` — append to its `properties`:

```yaml
        dayRuleCount:
          type: integer
          format: int32
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            Number of Day rules that give the Tag. Always sent; optional in the
            schema until the contract close lists it in `required`.
```

Block C1/15 — insert into operation `deleteTag` — before its `Rules:` line; that line becomes `Rules: P-23, P-24.`:

```yaml
        The Day rules that give the Tag are deleted with it.
```

Block C1/16 — insert into operation `getSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-21, P-24.`:

```yaml
        It also returns the Day capacity setting (P-24).
```

Block C1/17 — insert into operation `updateSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-24.`:

```yaml
        `dayCapacityMinutes` is 1 to 1440 (P-24).
```

#### Task 054 Part B

Block C1/18 — tags — append to the top-level `tags:` list:

```yaml
  - name: plan
    description: The Day plan, its Plan drafts and Conflicts (P-24, P-25, P-29).
```

Block C1/19 — paths — append at the end of `paths:`:

```yaml
  /plan:
    get:
      tags: [plan]
      operationId: getDayPlan
      summary: Get the Day plan of one date
      description: >-
        Returns the Day plan of `date` (absent = today in the Owner time
        zone): the Tags the Day rules give to the date, in name order; its
        Day capacity; the capacity total, which sums `workMinutes` of its
        Tasks that are not Completed; `planned`, the Tasks whose Plan date is
        the date, Completed ones included, in Day plan order (effective
        Importance high first, then the Deadline moment with no Deadline
        last, then Title); and, only when the date is today, `notDone`, the
        Tasks from any Column that are not Completed and have a Plan date
        before today, in the same order. Archived Tasks are in no Day plan.
        Every row carries its Slack; a `planned` row that is not Completed
        carries its warnings.
        Rules: P-23, P-24.
      parameters:
        - name: date
          in: query
          required: false
          description: The local date; absent = today.
          schema:
            $ref: '#/components/schemas/LocalDate'
      responses:
        '200':
          description: The Day plan.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DayPlan'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
  /plan/pool:
    get:
      tags: [plan]
      operationId: listPoolTasks
      summary: List the Tasks offered for planning
      description: >-
        Returns the Tasks of every Pool column that are not Completed, not
        Archived and have no Plan date, in the sidebar order of their
        Projects, then by Position.
        Rules: P-3, P-24.
      responses:
        '200':
          description: The Pool Tasks.
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/PoolTask'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
  /plan/tasks:
    post:
      tags: [plan]
      operationId: planTasks
      summary: Set the Plan date of several Tasks
      description: >-
        Sets `date` as the Plan date of every listed Task in one transaction.
        `date` must be today or later in the Owner time zone (field code
        `out_of_range`); a repeated id gives `duplicate`. An unknown Task
        gives 404 and an Archived one 409 `task_archived`; then nothing
        changes. Each Task whose Plan date changes gets a new `version`.
        Rules: P-24.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PlanTasksRequest'
      responses:
        '204':
          description: The Plan dates are set.
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '409':
          $ref: '#/components/responses/Conflict'
        '500':
          $ref: '#/components/responses/Internal'
```

Block C1/20 — schemas — append at the end of `components/schemas`:

```yaml
    DayPlan:
      type: object
      required: [date, today, dateTagIds, dayCapacityMinutes, capacityTotalMinutes, planned, notDone]
      properties:
        date:
          $ref: '#/components/schemas/LocalDate'
        today:
          $ref: '#/components/schemas/LocalDate'
        dateTagIds:
          type: array
          description: Tags of the date, in name order.
          items:
            type: integer
            format: int64
        dayCapacityMinutes:
          type: integer
          format: int32
          description: >-
            Day capacity of the date: the smallest own value of the Day rules
            that cover it, else the setting.
        capacityTotalMinutes:
          type: integer
          format: int32
          description: Sum of `workMinutes` of the `planned` Tasks that are not Completed.
        planned:
          type: array
          description: The Tasks whose Plan date is the date, in Day plan order.
          items:
            $ref: '#/components/schemas/DayPlanTask'
        notDone:
          type: array
          description: >-
            Only when the date is today: the Tasks that are not Completed and
            have a Plan date before today, in Day plan order; else empty.
          items:
            $ref: '#/components/schemas/DayPlanTask'
    DayPlanTask:
      type: object
      required:
        - taskId
        - title
        - projectId
        - projectName
        - projectColor
        - columnId
        - columnName
        - planDate
        - completedAt
        - deadlineDate
        - deadlineTime
        - deadlineAt
        - overdue
        - estimateMinutes
        - spentMinutes
        - workMinutes
        - slackDays
        - effectiveImportance
        - tagIds
        - warnings
        - version
      properties:
        taskId:
          type: integer
          format: int64
        title:
          type: string
        projectId:
          type: integer
          format: int64
        projectName:
          type: string
        projectColor:
          $ref: '#/components/schemas/ProjectColor'
        columnId:
          type: integer
          format: int64
        columnName:
          type: string
        planDate:
          $ref: '#/components/schemas/LocalDate'
        completedAt:
          type: integer
          format: int64
          nullable: true
          description: When the Task became Completed; `null` = not Completed.
        deadlineDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: Deadline local date (LocalDate); `null` = no Deadline.
        deadlineTime:
          type: string
          pattern: '^([01]\d|2[0-3]):[0-5]\d$'
          nullable: true
          description: Deadline local time (LocalTime); `null` = date-only or no Deadline.
        deadlineAt:
          type: integer
          format: int64
          nullable: true
          description: Absolute Deadline moment, Unix ms (see `Card.deadlineAt`).
        overdue:
          type: boolean
          description: The Task is Overdue; the Overdue label stands in place of its Slack.
        estimateMinutes:
          type: integer
          format: int32
          nullable: true
          description: Estimate in minutes; `null` = no Estimate.
        spentMinutes:
          type: integer
          format: int32
        workMinutes:
          type: integer
          format: int32
          description: >-
            Remaining work for the capacity total: Estimate minus Spent time,
            not below 0; 30 when the Task has no Estimate.
        slackDays:
          type: integer
          format: int32
          nullable: true
          description: The Slack in days; `null` = no Slack (no Deadline, or Completed).
        effectiveImportance:
          $ref: '#/components/schemas/Importance'
        tagIds:
          type: array
          description: The Task's Tags, in name order.
          items:
            type: integer
            format: int64
        warnings:
          $ref: '#/components/schemas/PlanWarnings'
        version:
          type: integer
          format: int64
    PlanWarnings:
      type: object
      description: >-
        Why the Plan date does not suit the Task. All empty and false for a
        Completed Task and for a `notDone` row.
      required: [missingTagIds, incompatibleTagIds, afterDeadline, exceedsDayCapacity]
      properties:
        missingTagIds:
          type: array
          description: >-
            The Task's binding Tags, in name order, when the date carries none
            of them; else empty.
          items:
            type: integer
            format: int64
        incompatibleTagIds:
          type: array
          description: >-
            Tags of the date, in name order, whose incompatible list holds a
            Tag of the Task.
          items:
            type: integer
            format: int64
        afterDeadline:
          type: boolean
          description: The Plan date is after the Deadline date.
        exceedsDayCapacity:
          type: boolean
          description: '`workMinutes` is above the Day capacity of the Plan date.'
    PoolTask:
      type: object
      required:
        - taskId
        - title
        - projectId
        - projectName
        - projectColor
        - columnId
        - columnName
        - deadlineDate
        - deadlineTime
        - deadlineAt
        - estimateMinutes
        - spentMinutes
        - effectiveImportance
        - tagIds
        - version
      properties:
        taskId:
          type: integer
          format: int64
        title:
          type: string
        projectId:
          type: integer
          format: int64
        projectName:
          type: string
        projectColor:
          $ref: '#/components/schemas/ProjectColor'
        columnId:
          type: integer
          format: int64
        columnName:
          type: string
        deadlineDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: Deadline local date (LocalDate); `null` = no Deadline.
        deadlineTime:
          type: string
          pattern: '^([01]\d|2[0-3]):[0-5]\d$'
          nullable: true
          description: Deadline local time (LocalTime); `null` = date-only or no Deadline.
        deadlineAt:
          type: integer
          format: int64
          nullable: true
          description: Absolute Deadline moment, Unix ms (see `Card.deadlineAt`).
        estimateMinutes:
          type: integer
          format: int32
          nullable: true
          description: Estimate in minutes; `null` = no Estimate.
        spentMinutes:
          type: integer
          format: int32
        effectiveImportance:
          $ref: '#/components/schemas/Importance'
        tagIds:
          type: array
          description: The Task's Tags, in name order.
          items:
            type: integer
            format: int64
        version:
          type: integer
          format: int64
    PlanTasksRequest:
      type: object
      required: [date, taskIds]
      properties:
        date:
          $ref: '#/components/schemas/LocalDate'
        taskIds:
          type: array
          minItems: 1
          items:
            type: integer
            format: int64
```

### Phase T

#### Task 055 Part A

Block T/1 — schemas — append at the end of `components/schemas`:

```yaml
    ReminderButton:
      type: string
      enum: [done, tomorrow, plus_hour, week, mute, plan_today, next_column, open]
      description: >-
        A Reminder button (P-26.3): `done` completes the Task; `tomorrow`,
        `plus_hour` and `week` postpone it to tomorrow, by one hour, or to
        today + 7 days; `mute` mutes it; `plan_today` sets its Plan date to
        today; `next_column` moves it to the next Column; `open` opens it in
        the web app.
```

Block T/2 — props of `Settings` — append to its `properties`:

```yaml
        telegramCaptureProjectId:
          type: integer
          format: int64
          nullable: true
          x-omitempty: false
          description: >-
            Project of `telegramCaptureColumnId`; `null` when no Project exists.
            Always sent; optional in the schema until the contract close lists
            it in `required`.
        telegramCaptureColumnId:
          type: integer
          format: int64
          nullable: true
          x-omitempty: false
          description: >-
            The Column that quick capture writes to: the chosen one, else the
            Pool column of the first Project in sidebar order, else that
            Project's first Column; `null` when no Project exists. Always sent
            (planned field, as `telegramCaptureProjectId`).
        reminderButtonsBefore:
          type: array
          description: >-
            Buttons of a before Reminder, in order, at most 6 (shown 2 per
            row). Always sent (planned field, as `telegramCaptureProjectId`).
          items:
            $ref: '#/components/schemas/ReminderButton'
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
        reminderButtonsDue:
          type: array
          description: >-
            Buttons of a due Reminder, in order, at most 6 (shown 2 per row).
            Always sent (planned field, as `telegramCaptureProjectId`).
          items:
            $ref: '#/components/schemas/ReminderButton'
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
```

Block T/3 — props of `SettingsPatch` — append to its `properties`:

```yaml
        telegramCaptureColumnId:
          type: integer
          format: int64
          nullable: true
          x-go-type: nullable.Nullable[int64]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: >-
            An existing Column (else 404) that quick capture writes to;
            `null` returns to the default.
        reminderButtonsBefore:
          type: array
          maxItems: 6
          description: At most 6 (field code `too_long`), each once (`duplicate`).
          items:
            $ref: '#/components/schemas/ReminderButton'
        reminderButtonsDue:
          type: array
          maxItems: 6
          description: At most 6 (field code `too_long`), each once (`duplicate`).
          items:
            $ref: '#/components/schemas/ReminderButton'
```

Block T/4 — insert into operation `getSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-21, P-24, P-26.`:

```yaml
        It also returns the quick capture target and the Reminder buttons
        (P-26.1, P-26.3).
```

Block T/5 — insert into operation `updateSettings` — before its `Rules:` line; that line becomes `Rules: P-7, P-13, P-16.2, P-18, P-24, P-26.`:

```yaml
        A `telegramCaptureColumnId` that names no Column gives 404.
```

Block T/6 — response of operation `updateSettings` — insert after the `'401'` response:

```yaml
        '404':
          $ref: '#/components/responses/NotFound'
```

### Phase P

#### Task 057 Part A

Block P/1 — schemas — append at the end of `components/schemas`:

```yaml
    RecurrenceKind:
      type: string
      enum: [daily, weekdays, monthly, after_completion]
      description: >-
        `daily`: every day. `weekdays`: on the chosen weekdays. `monthly`: the
        same day number every month (a shorter month uses its last day).
        `after_completion`: the completion date plus `intervalDays`.
    Recurrence:
      type: object
      description: >-
        The Recurrence of a Task (P-27), in answers and in `TaskPatch`. In a
        request, `weekdays` is not empty for `weekdays` and empty for every
        other kind, and `intervalDays` is set for `after_completion` and
        `null` for every other kind; else field code `required` or
        `invalid_format` on `recurrence.weekdays` or `recurrence.intervalDays`.
        A repeated weekday gives `duplicate`.
      required: [kind, weekdays, intervalDays]
      properties:
        kind:
          $ref: '#/components/schemas/RecurrenceKind'
        weekdays:
          type: array
          maxItems: 7
          description: The weekdays of `weekdays`, ascending; empty for every other kind.
          items:
            $ref: '#/components/schemas/IsoWeekday'
        intervalDays:
          type: integer
          format: int32
          minimum: 1
          maximum: 365
          nullable: true
          description: The N of `after_completion`; `null` for every other kind.
```

Block P/2 — props of `Task` — append to its `properties`:

```yaml
        recurrence:
          allOf:
            - $ref: '#/components/schemas/Recurrence'
          nullable: true
          x-omitempty: false
          description: >-
            The Recurrence; `null` = none. Always sent; optional in the schema
            until the contract close lists it in `required`.
```

Block P/3 — props of `Card` — append to its `properties`:

```yaml
        hasRecurrence:
          type: boolean
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            The Task has a Recurrence. Always sent; optional in the schema until
            the contract close lists it in `required`.
```

Block P/4 — props of `TaskPatch` — append to its `properties`:

```yaml
        recurrence:
          allOf:
            - $ref: '#/components/schemas/Recurrence'
          nullable: true
          x-go-type: nullable.Nullable[Recurrence]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: Sets the Recurrence; `null` clears it.
```

Block P/5 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24, P-27.`:

```yaml
        `recurrence` sets or clears the Recurrence; for `monthly` the day
        number comes from the Deadline (now, or the first Deadline set later).
```

Block P/6a — insert into operation `moveTask` — before its `Rules:` line; that line becomes `Rules: P-5, P-6, P-27.`:

```yaml
        A Task with a Recurrence that becomes Completed here gets its one next
        copy in the same transaction (P-27).
```

Block P/6b — insert into operation `completeTask` — before its `Rules:` line; that line becomes `Rules: P-6, P-8, P-16.4, P-27.`:

```yaml
        A Task with a Recurrence that becomes Completed here gets its one next
        copy in the same transaction (P-27).
```

Block P/6c — insert into operation `moveTaskToProject` — before its `Rules:` line; that line becomes `Rules: P-6, P-11, P-14, P-27.`:

```yaml
        A Task with a Recurrence that becomes Completed here gets its one next
        copy in the same transaction (P-27).
```

Block P/6d — insert into operation `updateColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

```yaml
        A Task with a Recurrence that becomes Completed here gets its one next
        copy in the same transaction (P-27).
```

Block P/6e — insert into operation `deleteColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

```yaml
        A Task with a Recurrence that becomes Completed here gets its one next
        copy in the same transaction (P-27).
```

### Phase C2

#### Task 058 Part B

Block C2/1 — parameters — append at the end of `components/parameters`:

```yaml
    DraftDate:
      name: date
      in: path
      required: true
      description: The local date of the Plan draft (LocalDate).
      schema:
        type: string
        pattern: '^\d{4}-\d{2}-\d{2}$'
```

Block C2/2 — paths — append at the end of `paths:`:

```yaml
  /plan/drafts:
    post:
      tags: [plan]
      operationId: buildPlanDraft
      summary: Build the Plan draft of one date
      description: >-
        Builds the Plan draft of `date`, today or later in the Owner time zone
        (else field code `out_of_range`), and replaces any earlier draft of
        that date. Candidates are the Tasks that are neither Completed nor
        Archived and either have a Plan date before today (any Column) or are
        in a Pool column without a Plan date, minus the Tasks that do not
        suit the date by their Tags. Order: a Plan date before today first;
        then Slack 0 or below, lowest first; then effective Importance, high
        first; then Slack, lowest first, no Deadline last; then creation
        time. The Tasks already in the date's Day plan use their part of the
        Day capacity first; then each candidate in order is placed when its
        `workMinutes` fit in the capacity left. A candidate larger than the
        whole Day capacity is listed with `placed` = `false`; other
        candidates that do not fit are left out. A draft whose Tasks are all
        not placed is kept until it is replaced, its date passes or its last
        Task is removed; a draft without any Task is not kept.
        Rules: P-23, P-24, P-25.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/BuildPlanDraftRequest'
      responses:
        '200':
          description: The new Plan draft.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PlanDraft'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
  /plan/drafts/{date}/accept:
    post:
      tags: [plan]
      operationId: acceptPlanDraft
      summary: Accept every placed Task of a Plan draft
      description: >-
        Sets the draft date as the Plan date of every placed Task of the
        draft and discards the draft. A date whose draft has no placed Task
        (none built, every placed Task handled, only Tasks that are not
        placed, or the date has passed) gives 404 and changes nothing.
        Rules: P-25.
      parameters:
        - $ref: '#/components/parameters/DraftDate'
      responses:
        '204':
          description: The placed Tasks are planned.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
  /plan/drafts/{date}/items/{taskId}/accept:
    post:
      tags: [plan]
      operationId: acceptPlanDraftItem
      summary: Accept one Task of a Plan draft
      description: >-
        Sets the draft date as the Plan date of one placed Task of the draft
        and takes it out of the draft. A Task that is not a placed Task of
        the draft gives 404: a Task that is not placed is never accepted. The
        draft is discarded once no placed Task is left in it.
        Rules: P-25.
      parameters:
        - $ref: '#/components/parameters/DraftDate'
        - $ref: '#/components/parameters/TaskId'
      responses:
        '204':
          description: The Task is planned.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
  /plan/drafts/{date}/items/{taskId}:
    delete:
      tags: [plan]
      operationId: removePlanDraftItem
      summary: Remove one Task from a Plan draft
      description: >-
        Takes the Task out of the draft and leaves the Task as it is. A Task
        that is not in the draft gives 404. The draft is discarded when this
        removal takes out its last placed Task, or its last Task of any
        kind.
        Rules: P-25.
      parameters:
        - $ref: '#/components/parameters/DraftDate'
        - $ref: '#/components/parameters/TaskId'
      responses:
        '204':
          description: The Task is out of the draft.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
```

The keep rule for a draft whose Tasks are all not placed, in the descriptions of `buildPlanDraft`,
`acceptPlanDraft` and `removePlanDraftItem`, is option (a) of F-12 (settled, "Open decisions").

Block C2/3 — schemas — append at the end of `components/schemas`:

```yaml
    BuildPlanDraftRequest:
      type: object
      required: [date]
      properties:
        date:
          $ref: '#/components/schemas/LocalDate'
    PlanDraftReason:
      type: string
      enum: [not_done, slack, high_importance, day_tag, none]
      description: >-
        The one reason chip of a draft Task, the first that applies:
        `not_done` (a Plan date before today, see `reasonDate`); `slack` when
        the Slack is 0 or below; `high_importance`; `day_tag` (a binding Tag
        of the Task that the date carries, see `reasonTagId`); `slack` when
        the Task has a Deadline; else `none`. For an Overdue Task the Overdue
        label stands in place of its Slack.
    PlanDraft:
      type: object
      required: [date, items]
      properties:
        date:
          $ref: '#/components/schemas/LocalDate'
        items:
          type: array
          description: The draft Tasks in draft order, placed or not.
          items:
            $ref: '#/components/schemas/PlanDraftItem'
    PlanDraftItem:
      type: object
      required:
        - taskId
        - title
        - projectId
        - projectName
        - projectColor
        - columnId
        - columnName
        - placed
        - deadlineDate
        - deadlineTime
        - deadlineAt
        - overdue
        - estimateMinutes
        - spentMinutes
        - workMinutes
        - slackDays
        - effectiveImportance
        - tagIds
        - reason
        - reasonDate
        - reasonTagId
        - version
      properties:
        taskId:
          type: integer
          format: int64
        title:
          type: string
        projectId:
          type: integer
          format: int64
        projectName:
          type: string
        projectColor:
          $ref: '#/components/schemas/ProjectColor'
        columnId:
          type: integer
          format: int64
        columnName:
          type: string
        placed:
          type: boolean
          description: >-
            `false` = larger than the whole Day capacity: listed, never
            accepted.
        deadlineDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: Deadline local date (LocalDate); `null` = no Deadline.
        deadlineTime:
          type: string
          pattern: '^([01]\d|2[0-3]):[0-5]\d$'
          nullable: true
          description: Deadline local time (LocalTime); `null` = date-only or no Deadline.
        deadlineAt:
          type: integer
          format: int64
          nullable: true
          description: Absolute Deadline moment, Unix ms (see `Card.deadlineAt`).
        overdue:
          type: boolean
          description: The Task is Overdue.
        estimateMinutes:
          type: integer
          format: int32
          nullable: true
          description: Estimate in minutes; `null` = no Estimate.
        spentMinutes:
          type: integer
          format: int32
        workMinutes:
          type: integer
          format: int32
          description: Remaining work, 30 without an Estimate (see `DayPlanTask.workMinutes`).
        slackDays:
          type: integer
          format: int32
          nullable: true
          description: The Slack in days; `null` = no Deadline.
        effectiveImportance:
          $ref: '#/components/schemas/Importance'
        tagIds:
          type: array
          description: The Task's Tags, in name order.
          items:
            type: integer
            format: int64
        reason:
          $ref: '#/components/schemas/PlanDraftReason'
        reasonDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: The Plan date before today (`not_done`); else `null`.
        reasonTagId:
          type: integer
          format: int64
          nullable: true
          description: The binding Tag the date carries (`day_tag`); else `null`.
        version:
          type: integer
          format: int64
```

Block C2/4 — props of `DayPlan` — append to its `properties`:

```yaml
        draft:
          allOf:
            - $ref: '#/components/schemas/PlanDraft'
          nullable: true
          x-omitempty: false
          description: >-
            The Plan draft of the date; `null` = none. Always sent; optional in
            the schema until the contract close lists it in `required`.
```

Block C2/5 — insert into operation `getDayPlan` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25.`:

```yaml
        `draft` is the date's Plan draft, if one exists.
```

### Phase E

#### Task 059 Part A

Block E/1 — schemas — append at the end of `components/schemas`:

```yaml
    FinalKind:
      type: string
      enum: [completion, cancellation]
      description: >-
        The kind of a Final column (P-6). Both make a Task Completed; only
        `completion` is the target of the done action and counts in
        Statistics.
```

Block E/2 — props of `Column` — append to its `properties`:

```yaml
        finalKind:
          allOf:
            - $ref: '#/components/schemas/FinalKind'
          nullable: true
          x-omitempty: false
          description: >-
            The kind of a Final column; `null` when the Column is not Final.
            Always sent; optional in the schema until the contract close lists
            it in `required`.
```

Block E/3 — props of `ColumnPatch` — append to its `properties`:

```yaml
        finalKind:
          $ref: '#/components/schemas/FinalKind'
```

Block E/4 — insert into operation `updateColumn` — before its `Rules:` line; that line becomes `Rules: P-3, P-6, P-27.`:

```yaml
        `finalKind` needs a Final column (stored, or `isFinal` `true` in the
        same request), else field code `invalid_format`. A Column that
        becomes Final gets the kind `completion` unless the request gives
        one; a Column that stops being Final loses its kind.
```

Block E/5 — description of operation `completeTask` — replace its whole `description` block:

```yaml
      description: >-
        Moves the Task to the end of the leftmost Final column of the kind
        `completion` of its Project (the done action of the Agenda and of the
        Bot). An Archived Task gives 409 `task_archived` (checked first). A
        non-Archived Task that is already Completed is returned unchanged. A
        Project without a Final column of the kind `completion` gives 409
        `no_final_column`. A Task with a Recurrence that becomes Completed
        here gets its one next copy in the same transaction (P-27).
        Rules: P-6, P-8, P-16.4, P-27.
```

Block E/6 — description of property `Task.hasFinalColumn` — replace it:

```yaml
          description: >-
            The Project has at least one Final column of the kind
            `completion`, the target of the done action.
```

Block E/7 — description of property `AgendaItem.hasFinalColumn` — replace it:

```yaml
          description: >-
            The Project has a Final column of the kind `completion`, so the
            done action is shown.
```

#### Task 060 Part B

Block E/8 — tags — append to the top-level `tags:` list:

```yaml
  - name: statistics
    description: Statistics of recent weeks (P-28).
```

Block E/9 — paths — append at the end of `paths:`:

```yaml
  /statistics:
    get:
      tags: [statistics]
      operationId: getStatistics
      summary: Get the Statistics of recent weeks
      description: >-
        Returns the Statistics of the last `weeks` ISO weeks, Monday to Sunday
        in the Owner time zone, the current week included (absent = 8). Spent
        time per week by Time entry date, split by Tag (the 6 Tags with the
        most Spent time in the period, then all other Tags, then Tasks
        without Tags; a Task with several Tags counts in full for each) and
        by Project (the 6 Projects with the most Spent time, then all other
        Projects). Tasks Completed per week by completion date, counting only
        Tasks in a Final column of the kind `completion`, with how many of
        them had a Deadline and how many became Completed after it. Per
        calendar month of the period, the median of Spent time / Estimate
        over those Completed Tasks that have an Estimate. Archived Tasks
        count everywhere.
        Rules: P-6, P-28.
      parameters:
        - name: weeks
          in: query
          required: false
          description: Number of weeks; absent = 8.
          schema:
            $ref: '#/components/schemas/StatisticsPeriod'
      responses:
        '200':
          description: The Statistics.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Statistics'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
```

Block E/10 — schemas — append at the end of `components/schemas`:

```yaml
    StatisticsPeriod:
      type: integer
      format: int32
      enum: [4, 8, 12]
      x-enum-varnames: [Weeks4, Weeks8, Weeks12]
      description: The number of ISO weeks the Statistics cover.
    StatisticsSeriesKind:
      type: string
      enum: [tag, project, other, untagged]
      description: >-
        `tag` and `project`: one Tag or Project (`id`); `other`: every other
        Tag or Project; `untagged`: Tasks without Tags.
    StatisticsSeries:
      type: object
      required: [kind, id, totalMinutes]
      properties:
        kind:
          $ref: '#/components/schemas/StatisticsSeriesKind'
        id:
          type: integer
          format: int64
          nullable: true
          description: The Tag or Project id; `null` for `other` and `untagged`.
        totalMinutes:
          type: integer
          format: int32
          description: Spent time of the series over the whole period.
    StatisticsWeek:
      type: object
      required: [week, from, tagMinutes, projectMinutes, completedCount, completedWithDeadlineCount, completedLateCount]
      properties:
        week:
          $ref: '#/components/schemas/IsoWeek'
        from:
          $ref: '#/components/schemas/LocalDate'
        tagMinutes:
          type: array
          description: Spent time of the week for each `tagSeries` item, in the same order.
          items:
            type: integer
            format: int32
        projectMinutes:
          type: array
          description: Spent time of the week for each `projectSeries` item, in the same order.
          items:
            type: integer
            format: int32
        completedCount:
          type: integer
          format: int32
          description: Tasks Completed in the week in a Final column of the kind `completion`.
        completedWithDeadlineCount:
          type: integer
          format: int32
          description: Of `completedCount`, the Tasks that have a Deadline.
        completedLateCount:
          type: integer
          format: int32
          description: Of `completedWithDeadlineCount`, the Tasks Completed after the Deadline moment.
    StatisticsMonth:
      type: object
      required: [month, taskCount, medianRatio]
      properties:
        month:
          type: string
          pattern: '^\d{4}-\d{2}$'
          description: The calendar month `YYYY-MM`.
        taskCount:
          type: integer
          format: int32
          description: Tasks Completed in the month (inside the period) that have an Estimate.
        medianRatio:
          type: number
          format: double
          nullable: true
          description: Median of Spent time / Estimate over those Tasks; `null` when there are none.
    Statistics:
      type: object
      required: [period, from, to, tagSeries, projectSeries, weeks, months]
      properties:
        period:
          $ref: '#/components/schemas/StatisticsPeriod'
        from:
          $ref: '#/components/schemas/LocalDate'
        to:
          $ref: '#/components/schemas/LocalDate'
        tagSeries:
          type: array
          description: >-
            Up to 6 `tag` series by Spent time in the period (most first, ties
            in name order), then `other` and `untagged`, both always present.
          items:
            $ref: '#/components/schemas/StatisticsSeries'
        projectSeries:
          type: array
          description: >-
            Up to 6 `project` series by Spent time in the period (most first,
            ties in sidebar order), then `other`, always present.
          items:
            $ref: '#/components/schemas/StatisticsSeries'
        weeks:
          type: array
          description: The weeks of the period, oldest first.
          items:
            $ref: '#/components/schemas/StatisticsWeek'
        months:
          type: array
          description: Every calendar month that overlaps the period, oldest first.
          items:
            $ref: '#/components/schemas/StatisticsMonth'
```

### Phase D

#### Task 061 Part B

Block D/1 — tags — append to the top-level `tags:` list:

```yaml
  - name: cycle
    description: The Cycle; its data never reaches Telegram (P-29, ADR 0007).
```

Block D/2 — paths — append at the end of `paths:`:

```yaml
  /cycle:
    get:
      tags: [cycle]
      operationId: getCycle
      summary: Get the Cycle
      description: >-
        Returns the Cycle settings, the recorded periods (newest start
        first) and the prediction (`null` until a period is recorded).
        Rules: P-29.
      responses:
        '200':
          description: The Cycle.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Cycle'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
    patch:
      tags: [cycle]
      operationId: updateCycle
      summary: Change the Cycle settings
      description: >-
        Merges the given fields into the Cycle settings. A Tag of the mapping
        must exist (else 404); `null` clears it or `preDays`. A change that
        moves the Cycle Tags of dates records Conflicts (P-29).
        Rules: P-23, P-29.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CyclePatch'
      responses:
        '200':
          description: The Cycle after the change.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Cycle'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
    delete:
      tags: [cycle]
      operationId: deleteCycleData
      summary: Delete all Cycle data
      description: >-
        Deletes every recorded period and every Conflict, resets the Cycle
        settings to their defaults (off, no Tag mapping), then compacts the
        database file so freed pages keep no Cycle data. Backups made before
        keep it (ADR 0007).
        Rules: P-29.
      responses:
        '204':
          description: The Cycle data is deleted.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
  /cycle/periods:
    post:
      tags: [cycle]
      operationId: createCyclePeriod
      summary: Record a period start
      description: >-
        Records a period start date, today or earlier (field code
        `in_future`) and not recorded yet (`duplicate`), with an optional end
        date that is not before the start (`out_of_range`) and not after
        today (`in_future`). It records Conflicts as `updateCycle` does.
        Rules: P-29.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CyclePeriodCreate'
      responses:
        '201':
          description: The recorded period.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CyclePeriod'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
  /cycle/periods/{periodId}:
    parameters:
      - $ref: '#/components/parameters/PeriodId'
    patch:
      tags: [cycle]
      operationId: updateCyclePeriod
      summary: Change a recorded period
      description: >-
        Merges the given fields into the period with the checks of
        `createCyclePeriod`; `null` clears `endDate`. It records Conflicts as
        `updateCycle` does.
        Rules: P-29.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CyclePeriodPatch'
      responses:
        '200':
          description: The period after the change.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CyclePeriod'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
    delete:
      tags: [cycle]
      operationId: deleteCyclePeriod
      summary: Delete a recorded period
      description: >-
        Deletes the period. It records Conflicts as `updateCycle` does.
        Rules: P-29.
      responses:
        '204':
          description: The period is deleted.
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/Internal'
```

The `in_future` rule of `createCyclePeriod` and `updateCyclePeriod` (start and end today or earlier) is option
(a) of F-14 (settled, "Open decisions").

Block D/3 — parameters — append at the end of `components/parameters`:

```yaml
    PeriodId:
      name: periodId
      in: path
      required: true
      description: Cycle period id.
      schema:
        type: integer
        format: int64
```

Block D/4 — schemas — append at the end of `components/schemas`:

```yaml
    Cycle:
      type: object
      required: [enabled, usualLengthDays, usualPeriodDays, periodTagId, preTagId, preDays, periods, prediction]
      properties:
        enabled:
          type: boolean
          description: While `false` the Cycle gives no Tags and makes no Conflicts.
        usualLengthDays:
          type: integer
          format: int32
          description: Cycle length used until 3 cycles are recorded.
        usualPeriodDays:
          type: integer
          format: int32
          description: Period length used until 3 cycles are recorded.
        periodTagId:
          type: integer
          format: int64
          nullable: true
          description: The Tag of period days; `null` = none.
        preTagId:
          type: integer
          format: int64
          nullable: true
          description: The Tag of the `preDays` days before a start; `null` = none.
        preDays:
          type: integer
          format: int32
          nullable: true
          description: The N of the days before a start; `null` = none.
        periods:
          type: array
          description: Recorded periods, newest start first.
          items:
            $ref: '#/components/schemas/CyclePeriod'
        prediction:
          allOf:
            - $ref: '#/components/schemas/CyclePrediction'
          nullable: true
          description: '`null` until a period is recorded.'
    CyclePatch:
      type: object
      description: Fields to change; an absent field stays unchanged.
      properties:
        enabled:
          type: boolean
        usualLengthDays:
          type: integer
          format: int32
          minimum: 15
          maximum: 99
        usualPeriodDays:
          type: integer
          format: int32
          minimum: 1
          maximum: 14
        periodTagId:
          type: integer
          format: int64
          nullable: true
          x-go-type: nullable.Nullable[int64]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: An existing Tag; `null` clears it.
        preTagId:
          type: integer
          format: int64
          nullable: true
          x-go-type: nullable.Nullable[int64]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: An existing Tag; `null` clears it.
        preDays:
          type: integer
          format: int32
          minimum: 1
          maximum: 14
          nullable: true
          x-go-type: nullable.Nullable[int32]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: '`null` clears it.'
    CyclePeriod:
      type: object
      required: [id, startDate, endDate, createdAt, updatedAt]
      properties:
        id:
          type: integer
          format: int64
        startDate:
          $ref: '#/components/schemas/LocalDate'
        endDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: Last day of the period (LocalDate); `null` = not recorded.
        createdAt:
          type: integer
          format: int64
        updatedAt:
          type: integer
          format: int64
    CyclePeriodCreate:
      type: object
      required: [startDate]
      properties:
        startDate:
          $ref: '#/components/schemas/LocalDate'
        endDate:
          $ref: '#/components/schemas/LocalDate'
    CyclePeriodPatch:
      type: object
      description: Fields to change; an absent field stays unchanged.
      properties:
        startDate:
          $ref: '#/components/schemas/LocalDate'
        endDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          x-go-type: nullable.Nullable[string]
          x-go-type-import:
            path: github.com/oapi-codegen/nullable
          x-go-type-skip-optional-pointer: true
          description: LocalDate; `null` clears it.
    CyclePrediction:
      type: object
      required: [cycleLengthDays, periodDays, recordedCycles, bandDays, periods]
      properties:
        cycleLengthDays:
          type: integer
          format: int32
          description: The median of the last 3 to 6 cycle lengths, else the usual length.
        periodDays:
          type: integer
          format: int32
          description: The period length the prediction uses.
        recordedCycles:
          type: integer
          format: int32
          description: Recorded cycles of 99 days or less.
        bandDays:
          type: integer
          format: int32
          description: The band around a predicted start, 1 or 2 days; it gives no Tags.
        periods:
          type: array
          description: >-
            The next 3 predicted periods that end today or later, oldest
            first.
          items:
            $ref: '#/components/schemas/PredictedPeriod'
    PredictedPeriod:
      type: object
      required: [startDate, endDate]
      properties:
        startDate:
          $ref: '#/components/schemas/LocalDate'
        endDate:
          $ref: '#/components/schemas/LocalDate'
```

`CyclePrediction.periods` is option (b) of F-13 (settled, "Open decisions").

Block D/5 — props of `Tag` — append to its `properties`:

```yaml
        usedByCycle:
          type: boolean
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
          description: >-
            The Cycle mapping uses the Tag. Always sent; optional in the schema
            until the contract close lists it in `required`.
```

Block D/6 — insert into operation `deleteTag` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-29.`:

```yaml
        It is also cleared from the Cycle mapping.
```

#### Task 062 Part A

Block D/7 — props of `DayPlan` — append to its `properties`:

```yaml
        predictedTagIds:
          type: array
          description: >-
            The Tags of `dateTagIds` that only a predicted Cycle date gives, in
            name order. Always sent; optional in the schema until the contract
            close lists it in `required`.
          items:
            type: integer
            format: int64
          x-go-type-skip-optional-pointer: true
          x-omitempty: false
```

Block D/8 — insert into operation `getDayPlan` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25, P-29.`:

```yaml
        While the Cycle is on, recorded and predicted Cycle dates carry the
        mapped Tags too, and the mapped Tags bind their Tasks (P-23, P-29).
```

Block D/9 — insert into operation `buildPlanDraft` — before its `Rules:` line; that line becomes `Rules: P-23, P-24, P-25, P-29.`:

```yaml
        Suitability by Tags includes the Cycle Tags while the Cycle is on.
```

#### Task 062 Part B

Block D/10 — paths — append at the end of `paths:`:

```yaml
  /plan/conflicts:
    get:
      tags: [plan]
      operationId: listPlanConflicts
      summary: List the Conflicts
      description: >-
        Returns the Conflicts: Tasks that are not Completed, have a Plan date
        today or later and stopped suiting their Tags when the Cycle changed,
        by Plan date, then in Day plan order. A Conflict ends when the Task's
        Plan date or Tags change, when it suits its date again, when its Plan
        date passes or when it is Completed. `suggestedDate` is the nearest
        date from today that suits the Task, looking no further than the last
        predicted date; `cancelColumnId` is the leftmost Final column of the
        kind `cancellation` of its Project.
        Rules: P-29.
      responses:
        '200':
          description: The Conflicts.
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/PlanConflict'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '500':
          $ref: '#/components/responses/Internal'
```

Block D/11 — schemas — append at the end of `components/schemas`:

```yaml
    PlanConflict:
      type: object
      required:
        - taskId
        - title
        - projectId
        - projectName
        - projectColor
        - columnId
        - columnName
        - planDate
        - tagIds
        - suggestedDate
        - cancelColumnId
        - version
      properties:
        taskId:
          type: integer
          format: int64
        title:
          type: string
        projectId:
          type: integer
          format: int64
        projectName:
          type: string
        projectColor:
          $ref: '#/components/schemas/ProjectColor'
        columnId:
          type: integer
          format: int64
        columnName:
          type: string
        planDate:
          $ref: '#/components/schemas/LocalDate'
        tagIds:
          type: array
          description: The Task's Tags, in name order.
          items:
            type: integer
            format: int64
        suggestedDate:
          type: string
          pattern: '^\d{4}-\d{2}-\d{2}$'
          nullable: true
          description: The nearest suitable date (LocalDate); `null` = none up to the last predicted date.
        cancelColumnId:
          type: integer
          format: int64
          nullable: true
          description: The leftmost Final column of the kind `cancellation`; `null` = none.
        version:
          type: integer
          format: int64
```

Block D/12 — insert into operation `updateTask` — before its `Rules:` line; that line becomes `Rules: P-4, P-7, P-9, P-10, P-13, P-15, P-16.2, P-23, P-24, P-27, P-29.`:

```yaml
        A change of `planDate` or `tagIds` ends the Task's Conflict (P-29).
```

## Contract close

The contract close is one contract-only task after 062 and every web task of phases A–D. Its task file is written
together with the last web task of phase D and takes the next free task number then; until then this section is its
plan.

Goal: once the web tasks of every phase are done, the planned response fields of contract rule 3 become `required`
in the contract, and the web types stop treating them as optional. Besides the server tasks 051–062 it is the only
task that edits the spec, and it runs after every web task of the phases, so no web branch conflicts with a server
branch in `api/openapi.yaml` or in the embedded spec of `internal/apigen/apigen.gen.go`. Cites: A-7, contract rule 3,
ADR 0004.

Dependencies: 062 and every web task of phases A–D.

What changes (one Part, ≤ 15 hand-written files, ≈ 300 lines):

- Every property whose description says "Always sent; optional in the schema until the contract close lists it in
  `required`." or "Always sent (planned field, as `<field>`)." joins the `required` list of its schema, and that
  sentence becomes "Always sent.". These are, by schema:
  - `Settings`: `autoArchiveDays` (A/2), `dayCapacityMinutes` (C1/12), `telegramCaptureProjectId`,
    `telegramCaptureColumnId`, `reminderButtonsBefore`, `reminderButtonsDue` (T/2);
  - `Task`: `tagIds`, `importance`, `effectiveImportance` (B/5), `planDate` (C1/4), `recurrence` (P/2);
  - `Card`: `tagIds`, `effectiveImportance` (B/6), `planDate` (C1/5), `hasRecurrence` (P/3);
  - `Column`: `isPool` (C1/1), `finalKind` (E/2);
  - `Tag`: `dayRuleCount` (C1/14), `usedByCycle` (D/5);
  - `DayPlan`: `draft` (C2/4), `predictedTagIds` (D/7).
- The web fixtures that build these schemas as typed literals gain the fields; the worker lists the files from the
  `tsc -b` errors after the spec change. The `?? []` and `?? null` fallbacks that web code kept for these fields may
  go.
- Files: `api/openapi.yaml` (the `required` lists and the descriptions above), `web/src/**/*.test.ts(x)` fixtures.
  Generated: `internal/apigen/apigen.gen.go` (doc comments and the embedded spec only; the Go types have their final
  shape already), `web/src/api/gen/**`.

Acceptance criteria:

- AC-1: no property description in `api/openapi.yaml` says "until the contract close" or "planned field"; each
  property of the list above is in the `required` list of its schema. Oracle: contract rule 3, this section.
- AC-2: the diff of `internal/apigen/apigen.gen.go` changes only doc comments (the descriptions) and the embedded
  spec, no Go declaration: the Go shape is final from the start. Oracle: contract rule 3 (verified Go types).
- AC-3: `go tool task verify` passes with the unchanged server tests and the updated web fixtures. Oracle: the gate.

Verify: `go tool task gen:check`; `go tool task verify`.

## Open decisions

Rules that product.md does not settle. Each row gives the options and the one that the blocks above and the server
tasks use ("Used now"). On 2026-10-24 the Owner settled every row with its "Used now" option; F-8 keeps the text of
its result line **pending**. A row added later stays pending until the Owner decides, and a server task that relies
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
| F-8 | «Принять план» pressed when today's draft has no placed Task left or its date has passed (C2): P-16.4 has only «✅ План принят» | (a) a new result line whose text the Owner words (**pending**); (b) answer with no line and leave the buttons | (a); until the Owner gives the text, task 058 removes the buttons and adds no line. | settled: the Owner, 2026-10-24; the text of the line is still **pending** |
| F-9 | «Через 1 ч» pressed when the Deadline has lost its time or was removed after the message was sent (T) | (a) the Deadline becomes now + 1 h (timed), result line «➡️ Перенесено на <new Deadline>»; (b) no change, an «Уже выполнена»-style answer with a new text | (a): it uses only existing copy. Task 055. | settled: the Owner, 2026-10-24 |
| F-10 | Does a move into a Final column of the kind cancellation create the Recurrence copy (P, E)? The letter of P-6 (E) + P-27 says yes | (a) yes: cancelling one occurrence keeps the series; (b) no: cancelling ends the series | (a), the letter; the Owner clears the Recurrence to end a series. Tasks 057, 059. | settled: the Owner, 2026-10-24 |
| F-11 | Task 051 depends on 032–034 because P-1 says the phases come after them | (a) keep; (b) drop, so server work can start while 032 waits for its screenshots | (a) unless the Owner wants (b). | settled: P-1 says the phases come after 032–034; the Owner may drop the dependency |
| F-12 | An Owner-built Plan draft that places no Task (capacity 0, a full day, every candidate larger than the day) (C2). P-25 discards a draft "once no placed Task is left in it (each accepted or removed)" and P-24 says the draft lists a too-large Task with «Не помещается в день — разбейте задачу» | (a) keep it with its not-placed items until it is rebuilt, its date passes or its last item is removed; the "no placed Task left" discard applies to the accept or remove of the last placed item; the morning build still keeps no such draft; (b) do not keep it: the not-placed list is only in the `buildPlanDraft` answer and is gone on the next read | (a): the Owner sees why nothing was proposed and can «Убрать» the items; the parenthesis of P-25 ties the discard to the Owner handling items. Task 058 and block C2/2 (`buildPlanDraft`, `acceptPlanDraft`, `removePlanDraftItem`) use (a). | settled: the Owner, 2026-10-24 |
| F-13 | Which 3 cycles are predicted when the last recorded start is long ago (D). P-29 says only "predicts 3 cycles ahead" | (a) the 3 cycles after the last recorded start (k = 1..3), which can all lie before today after a gap in logging: no future date gets Cycle Tags and the move action of a Conflict finds no date; (b) keep stepping k until 3 predicted periods end today or later | (b): "ahead" reads as ahead of today, and the Conflict action needs a range that is not in the past. A period counts while its last day is today or later, so a predicted period under way today still gives today its Tags (a stricter "start on or after today" would drop it). Task 061 (the prediction) and `CyclePrediction.periods` in block D/4 use (b). | settled: the Owner, 2026-10-24 |
| F-14 | May a recorded period's end date lie in the future (D)? P-29 says only "each with an optional end date" | (a) no: start and end are today or earlier (`in_future`); a running period has no end yet and covers the period length of the prediction (`periodDays`: the usual duration until 3 cycles are recorded); (b) a future end date is allowed (the start stays today or earlier) | (a): logging, not planning; the end is added when the period ends. Task 061 and block D/2 (`createCyclePeriod`, `updateCyclePeriod`) use (a). | settled: the Owner, 2026-10-24 |
| F-15 | How the "Always sent" fields of contract rule 3 become `required` | (a) one contract-only change, the contract close, after 062 and the last web task of phase D; no web task edits the spec or a generated tree; (b) each phase's web task moves its fields, and each next server task depends on that web task (a strict server–web–server chain) | (a): with (b) as first written, a web branch and the next server branch both edit `api/openapi.yaml` and the embedded spec in `apigen.gen.go` (`embedded-spec: true`) and conflict for certain; (b) without the extra dependency is that conflict, with it the chain loses all parallel lanes. Contract rule 3 and "Contract close" use (a). | settled: planning decision Q41 (additive contract; the contract close) |

Server tasks and the decisions they rely on (all settled): 052 F-6; 055 F-9; 056 F-7; 057 F-1, F-10; 058 F-8, F-12; 059 F-10;
061 F-2, F-3, F-4, F-13, F-14; 062 F-5, F-13. Tasks 051, 053, 054 and 060 rely on none.
