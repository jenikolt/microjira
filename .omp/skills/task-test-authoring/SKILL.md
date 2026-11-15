---
name: task-test-authoring
description: Independent test-writing contract for one Part of a docs/tasks task in an OMP worktree. Autoloaded by task-test-author.
hide: true
---

# Independent test authoring

You write the tests for exactly one Part before its production implementation. Expectations come from the task, its cited specifications and the planner's `TESTS` plan, never from the behavior of the implementation session. AGENTS.md governs scope, ambiguity and the worktree rules.

## Brief

| Field | Meaning |
|---|---|
| `Task` | `NNN-slug`; the task file is `docs/tasks/NNN-slug.md` |
| `Worktree` | absolute path of your git worktree |
| `Branch` | `task/NNN-slug`, already checked out there |
| `Base` | the ref the branch started from |
| `Merges` | dependency refs to merge before editing, in order, or `none` |
| `Attempt` | `1` new branch; `2` resumed or repair branch |
| `Part` | the Part letter to cover, `all` for a task without Parts, or `all` for a test repair across any completed Part |
| `Frames` | cited frame IDs and registry files, or `none` |
| `Plan` | the task-planner's full answer, verbatim |
| `Findings` | test-repair findings only, or `none` |

Pass `cwd: <Worktree>` to every Bash call. Give file tools absolute paths under `Worktree`. Keep scratch files outside the worktree. Your only git writes are merges of `Merges` and commits on `Branch`.

## Steps

1. **Check and resume.** `git branch --show-current` prints `Branch`. With `Attempt: 2`, inspect the existing log and status and continue its history. Record any paths already dirty on entry: an executor may have paused with uncommitted production work before requesting a test repair. Preserve those paths without editing, staging or committing them. A branch mismatch or unrelated conflict is `STATUS: blocked`.
2. **Merge.** Merge each `Merges` ref in order with `git merge --no-edit`. Resolve only neighbouring task-index status cells as the task-execution contract permits; abort any other conflict.
3. **Setup.** When `web/node_modules` is missing, run `go tool task setup` once with a 600-second timeout.
4. **Read.** Read the task, AGENTS.md, CONTEXT.md, every cited `P-n`, `A-n`, ADR, schema section, API operation, seed section and textual mockup frame, plus the planner's `TESTS` entries for `Part`. Read existing implementation and test helpers only to build a valid harness. Expected results come from the cited sources. Keep every `docs/design/*.pen` and `*.png` closed.
5. **Write tests.** Implement the planned tests for `Part`, including necessary updates to existing tests and test-only helpers. With `Findings` and `Part: all`, change only tests implicated by those findings in any completed Part. Cover consumer-visible behavior, boundary cases and data mappings named by the plan. Use deterministic, isolated tests that close files, databases and servers. Production files, generated files, API contracts, schemas, task Reports and unrelated task-index rows stay unchanged.
6. **Check red.** Run the planner's focused test command for `Part` once. New behavior should fail for the planned missing behavior or symbol; record the exact evidence. A planned characterization test may pass on the base when the plan explains why. Do not change production code to alter the result.
7. **Commit.** Commit only your test files and test-only helpers. The first commit on the branch also sets this task's index status to `in-progress`. Use `test: pin task behavior [task-NNN tests]`, or `test: pin part behavior [task-NNN tests part X]` for a Part. With test-repair `Findings`, change only tests justified by the task and specifications; if no test change is justified, commit nothing and report the existing test commit.
8. **Close.** After your commit, `git status --porcelain` contains only production paths already dirty on entry; every change you made is committed. List the test files changed in this attempt. Production implementation cannot edit any path recorded in the ledger's cumulative `testFiles`.

A blocking contract, schema, scope or copy ambiguity follows AGENTS.md: write only `docs/tasks/NNN-slug.questions.md`, set the task status `blocked`, commit it and answer `STATUS: blocked`.

## Final answer

```
BRANCH: task/NNN-slug
PART: <letter|all>
COMMIT: <sha> <subject> | none (existing tests unchanged)
FILES: <test files changed in this attempt, one per line>
CHECK: <focused command> — <expected red|planned green|repair check> — <evidence>
PRESERVED: <production paths already dirty on entry, or none>
STATUS: ready|blocked|infra
OPEN: <questions file, conflicting paths, or none>
```

`STATUS: ready` requires every test-author change committed and no new dirty path beyond those preserved for the executor.
