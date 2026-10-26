# 078 — Contract close: the planned response fields become required

## Context

Contract rule 3 of `docs/spec/api-planned.md` kept every property that phases A–D added to an existing schema out of `required`. Web tests build `Settings`, `Task`, `Card`, `Column`, `Tag` and `DayPlan` as typed literals, and a new required field would fail `tsc -b` on every web branch. Each such property carries `x-omitempty: false` (plus `x-go-type-skip-optional-pointer: true` when it is not nullable). So the server always sends it, and its Go type is already final. Its description says "Always sent; optional in the schema until the contract close lists it in `required`.", or "Always sent (planned field, as `<field>`)." when it follows another planned field. Web code read these fields as optional (`?? []`, `?? null`).

The section "Contract close" of `docs/spec/api-planned.md` plans this task. It is a contract-only change after 062 and after every web task of phases A–D (069–077). Open decision F-15 (a), settled by planning decision Q41, chose it: with one change at the end, no web branch and server branch both edit `api/openapi.yaml` or the embedded spec in `internal/apigen/apigen.gen.go`. That section says the task file is written together with the last web task of phase D (077) and takes the next free number. This is that file. Apart from the server tasks 051–062, it is the only task that edits the spec. Cites: A-7 (contract evolution), contract rule 3, ADR 0004.

## Goal

The planned response fields of phases A–D are `required` in the contract, and the web types and code treat them as always present.

## Dependencies

- 062 and 077 are `done`, or their branches exist (AGENTS.md "Autopilot"). Through 077, every web task of phases A–D is done: 069, 070, 071, 072, 073, 074, 075, 076, 077. Assumed facts:
  - `api/openapi.yaml` holds every block of `docs/spec/api-planned.md`; there each block is only its heading and a "Moved into `api/openapi.yaml` by task NNN Part X." line.
  - `go tool task gen` regenerates `internal/apigen/apigen.gen.go` (oapi-codegen, `embedded-spec: true`) and `web/src/api/gen/**` (orval).
  - No file under `web/mockups/planned/` exists (077 AC-8).
- If a field of the list below is missing from `api/openapi.yaml`, or its description has neither sentence, stop and ask: the contract and api-planned.md disagree (AGENTS.md, Ambiguity).

## In scope

- Move every property of the list below into the `required` list of its schema. Its description sentence becomes "Always sent.".
- Regenerate the Go and TypeScript code.
- Add the new fields to the web typed literals that `tsc -b` then rejects: test fixtures under `web/src/**`, and frame data under `web/mockups/src/**` when typed by a generated model.
- Drop the `?? []` and `?? null` fallbacks that web code kept for these fields.
- The status marks of the contract close in `docs/spec/api-planned.md` and `docs/spec/architecture.md`.

The properties, by schema (`docs/spec/api-planned.md`, "Contract close"):

| Schema | Properties | Blocks |
|---|---|---|
| `Settings` | `autoArchiveDays`; `dayCapacityMinutes`; `telegramCaptureProjectId`, `telegramCaptureColumnId`, `reminderButtonsBefore`, `reminderButtonsDue` | A/2; C1/12; T/2 |
| `Task` | `tagIds`, `importance`, `effectiveImportance`; `planDate`; `recurrence` | B/5; C1/4; P/2 |
| `Card` | `tagIds`, `effectiveImportance`; `planDate`; `hasRecurrence` | B/6; C1/5; P/3 |
| `Column` | `isPool`; `finalKind` | C1/1; E/2 |
| `Tag` | `dayRuleCount`; `usedByCycle` | C1/14; D/5 |
| `DayPlan` | `draft`; `predictedTagIds` | C2/4; D/7 |

## Out of scope

- Any Go declaration change. The Go shape is final from the start: `TagIds []int64 json:"tagIds"`, `PlanDate *string json:"planDate"`, `IsPool bool json:"isPool"`, `EffectiveImportance Importance` (contract rule 3, verified). A Go type change means a field did not follow rule 3: stop and ask.
- A new operation, schema, field, error code or behavior.
- Request schemas (`SettingsPatch`, `TaskPatch`, `ColumnPatch` …): their planned fields stay optional (contract rule 2).
- Brand-new schemas of phases A–D (`DayRule`, `PlanConflict`, `Cycle` …): they list every property in `required` already.
- Contract rule 3 and the "Open decisions" rows of `api-planned.md`: they stay as the history of the phases.

## Files

| Path | Action | Purpose |
|---|---|---|
| `api/openapi.yaml` | modify | the `required` lists and the description sentences of the 21 properties |
| `web/src/**/*.test.ts(x)` and their fixture helpers | modify | the new fields in typed literals; the worker lists the files from the `tsc -b` errors |
| `web/mockups/src/**` | modify if needed | the same, for frame data typed by a generated model |
| `web/src/**` (product code) | modify | the `?? []` and `?? null` fallbacks of these fields removed |
| `docs/spec/api-planned.md` | modify | the section "Contract close" reduced to its heading and one "Done by task 078" line |
| `docs/spec/architecture.md` | modify | the A-7 contract evolution bullet: the close is built |

Generated (do not edit): `internal/apigen/apigen.gen.go` (doc comments and the embedded spec only), `web/src/api/gen/**`.

Budget: one Part, ≤ 15 hand-written files, ≈ 300 lines ("Contract close"). If the `tsc -b` errors name more than 15 hand-written files, stop and propose a split (AGENTS.md, Ambiguity: budget). For example, Part A could hold the spec and the fixtures, and Part B the fallbacks.

## Steps

1. Run `rg -U -n "until\s+the\s+contract\s+close|planned\s+field,\s+as" api/openapi.yaml`. The YAML folds a description over lines, so a one-line `grep` misses some matches. The matches must be exactly the 21 properties of the table, one each. Otherwise stop and ask.
2. In `api/openapi.yaml`, add each property to the `required` list of its schema, keeping the order of the `properties`, and replace its sentence with "Always sent.". Change nothing else in the property: `x-omitempty: false` and `x-go-type-skip-optional-pointer: true` stay.
3. Run `go tool task gen`. Then check the diff of `internal/apigen/apigen.gen.go`: every changed line is a `//` doc comment or a line of the embedded spec (`swaggerSpec`). Any other line means stop and ask.
4. Run `go tool task lint`. For each `tsc -b` error, add the missing field to the typed literal. Use the seed value where the fixture copies seed data, else the neutral value: `[]`, `null`, `false`, `"normal"` for `effectiveImportance`, `7` for `autoArchiveDays`, `240` for `dayCapacityMinutes`, `[]` for the button lists.
5. Remove the fallbacks for these fields from product code: `grep -rn "?? \[\]\|?? null\|?? false" web/src --include=*.ts --include=*.tsx`, then keep only the hits on the 21 fields. A fallback on another field stays.
6. In `docs/spec/api-planned.md`, replace the body of "## Contract close" with one line: "Done by task 078: the planned response fields are `required` in `api/openapi.yaml`." Keep the heading, as a moved block keeps its heading.
7. In `docs/spec/architecture.md` A-7, append one sentence after "The contract close (`api-planned.md`, "Contract close") lists these properties after the last web task of phase D.": "Built: task 078." Leave the other sentences of the bullet: they describe how phases A–D worked.
8. Run Verify and write the Report.

Commit: `feat(api): list the planned response fields as required [task-078]`.

## Acceptance criteria

- AC-1: no property description in `api/openapi.yaml` says "until the contract close" or "planned field", and each property of the In scope table is in the `required` list of its schema. Oracle: contract rule 3 and "Contract close" in `docs/spec/api-planned.md`. Proof: the `rg -U` of step 1 prints nothing; the reviewer checks the 21 `required` entries against the table.
- AC-2: the diff of `internal/apigen/apigen.gen.go` changes only doc comments and the embedded spec, no Go declaration. Oracle: contract rule 3 (verified Go types). Proof: step 3; the reviewer reads the diff.
- AC-3: `go tool task verify` passes. The server tests are unchanged and the web fixtures are updated. Oracle: the gate. Proof: Verify output.
- AC-4: in `web/src/api/gen`, the 21 properties are no longer optional (`?:`), and no product code applies a `?? []`, `?? null` or `?? false` fallback to one of them. Oracle: contract rule 3 ("Web code reads a planned field as optional until the contract close"). Proof: `git diff web/src/api/gen` and the `grep` of step 5 in the Report.
- AC-5: `go tool task mockups:shots` writes the same PNGs before and after the change, byte-identical (`sha256sum`): the contract change alters no frame. Oracle: ADR 0008 (the approved frames). Proof: the hash comparison in the Report (`docs/tasks/078-screens/before/`, `after/`, git-ignored).

## Verify

```
go tool task gen:check
go tool task verify
go tool task mockups:shots
rg -U -n "until\s+the\s+contract\s+close|planned\s+field" api/openapi.yaml
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- No Go file except the generated `internal/apigen/apigen.gen.go` changed; no file under `internal/` changed by hand.
- No Cyrillic in `api/openapi.yaml` (contract rule 6; `npm run check:cyrillic` runs in verify).
- The Report lists the web files changed for `tsc -b` and for the fallbacks.

## Notes for the worker

- This is the only task besides 051–062 that edits the spec, and it runs after every web task, so no other branch is expected to touch `api/openapi.yaml`. If the branch start shows a spec edit of another open branch, stop and ask before you merge or rebase. Merging, rebasing and pushing stay with the Owner.
- `importance` (Task) and `telegramCaptureProjectId`, `telegramCaptureColumnId` (Settings), `planDate`, `recurrence`, `finalKind` and `draft` are nullable. Required means present, not non-null. Keep `nullable: true`.
- Do not reorder `properties` or reformat the YAML. The diff of `api/openapi.yaml` holds only the `required` lines and the 21 description sentences.
