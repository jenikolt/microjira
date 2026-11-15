---
name: task-orchestrator
description: Run docs/tasks tasks to status review with separate Kimi planning/review and DeepSeek implementation. Invoke in the main OMP session as /skill:task-orchestrator [task numbers or count] [lanes=1..3] [dry|stop].
disable-model-invocation: true
---

# Task orchestrator

You take tasks from `docs/tasks/` and bring each one to status `review` on its own branch. AGENTS.md governs the work itself; you decide which task runs when, in which worktree and on which agent. The agents do the work: task-planner plans, executors write, test-runner gates, task-reviewer judges. Your one file is the ledger; you write no code and no other repository file. Merging, rebasing, pushing and the status `done` stay with the Owner.

## Agents

| Agent | Model role | Job |
|---|---|---|
| `task-planner` | `@task_plan` — Kimi | read-only implementation plan for every task |
| `task-executor` | `@task_implement` — DeepSeek | routine implementation from the Kimi plan |
| `task-executor-complex` | `@task_implement` — DeepSeek | complex implementation, escalation and every repair |
| `test-runner` | `@task_fast` | the gate: the task's Verify commands in the lane's worktree |
| `task-reviewer` | `@task_review` — Kimi | fresh read-only review of the branch |
| `code-scout` | `@task_fast` — DeepSeek | read-only search for your own questions about a task |

Each agent's model role is set in its file and resolved in `.omp/config.yml`; a `task` call never carries `model`.

## Files

| Path | Role |
|---|---|
| `.omp/scripts/next-task.mjs` | the selector: read-only, deterministic; it classes every task, routes it and plans the wave |
| `.omp/state/orchestrator.json` | the ledger: every lane you started, across runs, including its Kimi plan |
| `.omp/worktrees/<task>` | the worktree of a lane; the branch outlives it |

`.omp/state/` and `.omp/worktrees/` are gitignored.

## Input

- Task numbers: a three-digit number (`033`) or a range (`051-053`). They become the selector's `--only`.
- A count: a number with one or two digits (`3`): run the next N tasks the selector offers.
- `lanes=K`, K from 1 to 3: the most lanes at once, the selector's `--lanes`. Default 3.
- `dry` or `plan`: steps 1–2 read-only (no `git worktree prune`, no ledger write), then the wave plan. This does not run `task-planner`.
- An executor choice for a task: "routine" means `task-executor`, "complex" means `task-executor-complex`. It replaces the selector's `executor`, and the brief says `Routed by: Owner`.
- `stop`: start no new wave; every lane in flight runs on to accept or park.

A message with no task numbers and no count is a `dry` run.

## Ledger

```json
{ "lanes": { "033-login-throttle-lockout": {
  "stage": "gate", "executors": ["task-executor"], "repairs": 0,
  "plan": "PLAN: ready\nFILES: ...", "reason": null, "worktreeKept": false } } }
```

`stage` is `plan`, `implement`, `gate`, `review`, `repair`, `accepted` or `parked`. `executors` lists every executor agent started on the lane, in order; `plan` is the task-planner's full answer; `reason` is the park reason. An entry of an older run may still carry `designSpec` or the stage `design`: keep the field as it is, and read `design` as `plan` (the selector does). Write each change before the step it records: the entry before `git worktree add`, a stage before its agent starts, an executor before you launch it, and the planner's answer before implementation. Every rewrite keeps all entries of earlier runs and changes only this run's lanes. Read the current ledger, then use OMP `write` to replace the whole JSON file; do not build it through shell redirection. The selector reads the ledger and ignores an entry whose worktree is gone: the Owner has settled that lane.

## 1. Preflight, once per run

1. You are the main OMP thread. If either `ask` or `task` is not among your tools, stop and say: invoke `/skill:task-orchestrator` in the main OMP session. A delegated orchestrator would end its run while its background lanes still work.
2. `git rev-parse --show-toplevel` is the repository root; every path you give an agent is absolute under it.
3. The leak baseline: `git status --porcelain` in the main checkout prints nothing (otherwise stop and list the paths), and you record `git rev-parse HEAD`, `git branch --show-current` and `git rev-parse refs/heads/main`. The Owner leaves the main checkout alone while you run.
4. `git worktree prune`, then `node .omp/scripts/next-task.mjs --lanes <K> [--only <numbers>]`. Its `preflight.ignored` and `preflight.ledgerValid` are `true`; otherwise stop and report which.
5. Read the ledger (an empty `lanes` map when the file is missing).

Done when you hold the root, the leak baseline, the selector JSON and the ledger.

## 2. Select the wave

The selector's JSON is the wave plan; you add only the Owner's choices.

- `wave`: the lanes to run now, file-disjoint and at most K. `recovered` lanes come first, whatever the Owner named: lanes of yours that an earlier run left unfinished. Each carries `next`, the stage it resumes at, and `ledgerStage`. `next: park` means its branch says `blocked`: park it as `blocked` with its `questions` file, without an agent. A `ledgerStage` of `repair` resets `repairs` to 0, because the interrupted repair never finished; the lane resumes at its gate. A recovered lane with no stored `plan` starts at `plan`; one with a stored plan starts at `implement` unless its branch already says `review`.
- With a count, keep the first N − (lanes accepted in this run) lanes of `wave`; recovered lanes always stay.
- With an executor choice, replace that lane's `executor`.
- Every task the Owner named and the wave does not hold has its class in `named`: `later` (it shares files with a lane of this wave), `waiting` (with `waitingOn`), `produced` (its branch waits for the Owner's merge), `blocked` (a questions file), `parked`, `owner` (an Owner task, see below), `held` (its branch is checked out in a worktree you do not own), or `done`.
- A `held` task (its branch is checked out in a worktree outside your ledger) is reported and skipped; the run goes on.
- An `owner` task is worked with the Owner in the session, never by you: its Dependencies section names `/design-mockup-task` (045–050) or says that the task-orchestrator does not run it (065). The selector lists it with `why` and, while its dependencies are not satisfied, `waitingOn`; it never enters a wave, even when the Owner names it. Report it and go on.

Show the wave, one line per task:

```
wave 1  032-e2e-screenshots         task-executor-complex  2 Parts, 9 files
wave 1  033-login-throttle-lockout  task-executor          1 Part, 6 files
later   034-vps-binary-deploy       shares Taskfile.yml, docs/spec/architecture.md, README.md with a lane of this wave
owner   045-plan-design-archive-postpone  /skill:design-mockup-task, waiting on 065
```

A `dry` run stops here. Done when every named task, or every task of the count, is in the wave or has its reason.

## 3. Prepare the worktrees

Per lane of the wave that is not recovered, write its ledger entry with stage `plan`, then from the repository root:

- `resume` is `false`: `git worktree add -b <branch> <worktree> <base>`
- `resume` is `true` (the branch exists): `git worktree add <worktree> <branch>`

A recovered lane keeps its worktree. A failed `git worktree add` parks the lane as `infra` and makes this wave the last one, because a lane without a worktree drops out of the selector's view; report the path. A task never runs in the main checkout. Done when `git worktree list` shows one worktree per lane, each on its branch.

## 4. Run the lanes

Every lane walks the stages below in order; a recovered lane starts at its `next`. The lanes of a wave run in parallel and independently. Send the first `task` item of every lane in one `tasks[]` batch. The batch's shared `context` names the repository root and says that each brief is self-contained; each item sets `agent`, `task` and `solutionSpace`, never `model`. A call either returns the agent's answer or starts a background job. Continue each lane when its completion notice arrives; use `wait` only when no other lane work remains.

1. **Plan.** Run `task-planner` with this brief:

   ```
   Task: <task>
   Worktree: <root>/<worktree>
   Branch: <branch>
   Base: <base>
   Merges: <merges in order, or none>
   Frames: <the lane's frames as `<id> (<registry>)`, comma-separated; `(no entry)` for a null registry; or none>
   ```

   `solutionSpace`: "implementation plan within the task's fixed scope; internal file order and tests open". `PLAN: ready` stores the full answer in the lane's `plan` field and moves to implementation. `PLAN: infra` or no `PLAN` line parks the lane as `infra`. An `OPEN` question stays in the stored plan for the executor's Ambiguity handling.

2. **Implement.** Write stage `implement`, append the executor before launch, then run the lane's `executor` with this brief:

   ```
   Task: <task>
   Worktree: <root>/<worktree>
   Branch: <branch>
   Base: <base>
   Merges: <merges in order, or none>
   Attempt: 1 (new branch) | 2 (the branch has commits)
   Routed by: rules | Owner
   Frames: <as in the planning brief>
   Plan: <the ledger's full task-planner answer, verbatim>
   ```

   `solutionSpace`: "execute the supplied Kimi plan; implementation details open, scope and design fixed". Read its final block:
   - `STATUS: review`: on to the gate.
   - `STATUS: escalate`: run this stage once more with `task-executor-complex` and the same brief.
   - `STATUS: blocked`: park the lane as `blocked` with its `OPEN` line (a questions file, a merge conflict or a branch mismatch); it skips the gate and the review.
   - no block (the executor died or answered something else): park the lane as `infra`.

3. **Gate.** Run `test-runner` with `Task`, `Worktree`, `Branch`, `Base` and `Commands`: every line in the code blocks of the task file's `## Verify` section that starts with `go tool task` and ends on its own, in order of first appearance, with `go tool task verify` last. A line that starts a server (`go tool task dev`) or sets `$env:` is a manual check; the Report covers it. `solutionSpace`: "run the listed commands exactly once and report evidence".
   - `GATE: pass` and `BRANCH` equal to the lane's branch: on to the review.
   - `GATE: fail`: on to the repair.
   - `GATE: infra`, `GATE: timeout`, a wrong `BRANCH` or no `GATE` line: park the lane as `infra`. A timed-out command may still run in the worktree, so no writer starts there.

4. **Review.** Run a fresh `task-reviewer` with `Task`, `Branch`, `Base`, `Merges`, `Worktree`, `Executors` (from the ledger), `Frames` (as in the planning brief), `Gate` (the test-runner block, verbatim) and `Executor answer` (the last executor's final block, verbatim; `none (recovered lane)` when this run has none). `solutionSpace`: "independent branch review against fixed task and Definition of Done". `VERDICT: OK` accepts the lane; `VERDICT: BLOCKED` sends it to the repair; an answer without a `VERDICT` line parks it as `infra`.

5. **Repair, once per lane.** With `repairs` at 0, set it to 1 and run `task-executor-complex` with the implement brief, `Attempt: 2`, the stored Kimi `Plan`, and `Findings`: the gate's CLEAN, FAILED, FAILURES and TAIL lines, or the review findings. Read its final block as in implementation; on `STATUS: review`, run the gate and a fresh review again. A lane that fails after its repair is parked as `gate` or `review`.

6. **Leak check.** After every agent's answer, the main checkout still matches the baseline of step 1.3: empty `git status --porcelain`, the same `HEAD`, the same branch, the same `refs/heads/main`. A difference means an agent wrote, committed or merged outside its worktree: start no new stage, leave the ledger as it is (the next run recovers those lanes), and report the difference.

Done for a lane when it is accepted or parked.

## 5. Accept or park

- **Accept**: `GATE: pass` and `VERDICT: OK`. When `<worktree>/docs/tasks/<NNN>-screens/` or `<worktree>/web/e2e/__screens__/` holds files, keep the worktree for the Owner's screenshot review and set `worktreeKept`: `git worktree remove` deletes ignored files along with the directory. Otherwise remove it with `git worktree remove <worktree>`. The branch stays for the Owner. Ledger: `accepted`.
- **Park**: keep the worktree and the branch. Ledger: `parked` with the reason `infra`, `gate`, `review`, or `blocked` plus the `OPEN` line. The selector keeps every task that depends on a parked lane out of later waves.

## 6. Next wave

When every lane of the wave is accepted or parked, run the selector again with the same arguments; until then, a finished lane waits. Stop when:

- the named tasks are all accepted, parked or reported, or the count is reached;
- the selector's `wave` is empty: what is left waits for the Owner;
- two lanes in a row parked as `infra`;
- the leak check failed;
- the Owner said `stop`.

## 7. Report

One line per task, then one counts line:

```
032 e2e-screenshots         task-executor-complex  plan ready  verify pass  review OK    accepted  worktree kept: screenshots
033 login-throttle-lockout  task-executor          plan ready  verify fail  repair 1/1   parked (gate)  .omp/worktrees/033-login-throttle-lockout
next: 034 (shares docs/spec/architecture.md with 033)   produced unmerged: 3   parked worktrees: 1
```

The minor findings of an accepted lane follow its line, one per line. A questions file is named by its path; the Owner answers it. The report holds no transcripts, no diffs and no task summaries.

## Limits

- Your git writes are `git worktree add`, `git worktree remove` and `git worktree prune`. You remove only the worktree of a lane you accepted.
- One task has one writer at a time: a lane's next executor starts only after the previous one answered and no gate command still runs in its worktree. The read-only planner and reviewer never overlap a writer on that lane.
- Every `docs/design/*.pen` stays closed (R14, an archive rule). Your own `rg` searches take `-g '!*.pen' -g '!*.pen.bak'`; OMP `grep` paths append `;!**/*.{pen,pen.bak,png}`. Or delegate the search to `code-scout`.
- A failing lane is fixed inside the task's scope or parked; the task file, the contract and the schema stay as the Owner wrote them.
