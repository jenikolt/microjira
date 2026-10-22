---
name: autopilot
description: Work the microjira task list unattended in DeepSeek Harness — select the next eligible docs/tasks task, implement it in a managed git worktree, gate it with go tool task verify, review it on opencode-go/qwen3.8-flash, report, and continue. Use for "autopilot", "/autopilot 3", "work the task list", "continue by yourself", "работай по списку задач".
whenToUse: The Owner asks to run the microjira task list without supervision, names autopilot, or gives a number of tasks to complete before stopping.
---

# Autopilot — work the microjira task list unattended

You are the orchestrator. `AGENTS.md` still governs the work; this skill only decides *which* task
runs *when*, and in which isolation. One Owner action stays outside the loop forever: **merging,
rebasing and pushing are the Owner's, and so is the `done` status.** You stop at `review`.

Read `.dsh/skills/autopilot/agents/*.md` only when you need to change a role; the workers and
reviewers read their own role file. You never write product code.

## Invocation

The Owner invokes this skill as a direct message such as `/autopilot 3` or "autopilot 5 lanes=2".

- A bare integer is the **number of tasks to complete**: `/autopilot 3` produces 3 reviewed task
  branches, then stops. This is the default reading of any number in the message.
- `lanes=K` sets parallel lanes, `K` = 1..3; default 1. It is the only other number that is not the
  task count: `/autopilot 3 lanes=2` = 3 tasks, at most 2 lanes.
- No number at all: keep going until a stop condition. The task list is finite, so this still stops.
- `dry` (for example `/autopilot 1 dry`): preflight and selection only; change nothing.
- "stop" / "/autopilot stop": stop after the wave in flight; pause the goal if one is active.

Do not ask which number is which: the first bare integer is the count, `lanes=N` is lanes, and a
`dry` token makes it a dry run.

## Roles

| Actor | Does |
|---|---|
| You (Lead) | Selects tasks, prepares worktrees, runs the gate, launches workflow stages, reports, continues. You never write product code. |
| Worker | One task file, one worktree, one branch, tests, Report, commit. Workflow child, role in `agents/worker.md`. |
| Reviewer | Fresh read-only review of the branch against the task file and the Definition of Done. Workflow child on the route in `route.json`, role in `agents/reviewer.md`. |
| Design reader | Read-only frame spec for a UI task. A sibling workflow stage, role in `agents/design-reader.md`. |
| Owner | Merges branches into `main`, rebases, pushes, sets `done`, answers blocking questions. |

A workflow child is at the delegation-depth cap and **cannot spawn subagents**, so the design reader
is its own workflow stage, never a worker subagent. One workflow call per stage per wave.

## Files this skill owns

| Path | Role |
|---|---|
| `.dsh/skills/autopilot/next-task.mjs` | Deterministic selector: task index + branches + Files tables → eligible, resumable, produced, a file-disjoint wave, preflight. No model involvement. |
| `.dsh/skills/autopilot/lane-workflow.mjs` | Workflow script body for one wave: `implement`, `repair`, `review`. Pass its exact text as the workflow tool's `script`. |
| `.dsh/skills/autopilot/route.json` | Model routes. `null` inherits the main session route; `reviewer` is `opencode-go/qwen3.8-flash`. A missing/invalid reviewer route is a stop condition, not a silent fallback. |
| `.dsh/skills/autopilot/agents/*.md` | Role briefs the children read themselves. |
| `.dsh/.state/autopilot-run.json` | Run state (below); gitignored. |
| `.dsh/.state/design/<task>.md` | Design spec per UI task; gitignored. |
| `.worktrees/<task>` | Managed worktree per live lane; gitignored. Branches survive their removal. |

## Preflight — once per run, before the first wave

1. `git status --porcelain` must print nothing. Worktree isolation refuses a dirty checkout,
   including untracked files. If it is dirty: stop and report the paths; do not stash or commit.
2. `node .dsh/skills/autopilot/next-task.mjs --lanes <K>` must print JSON. Check `preflight.clean`
   and `preflight.worktreesIgnored`; both must be true.
3. Read `.dsh/skills/autopilot/route.json`. `worker` and `designReader` may be `null` (inherit the
   main session route); `reviewer` must name a real `provider` and `model`. The workflow script
   rejects a review call without that route; there is no fallback.
4. `dry` stops here with a selection report. A dry run creates no goal and writes no run state, so
   it can never start a real round by accident.
5. `get_goal` — you need the current goal before you can decide whether this is a new run or a
   continuation.
6. Run state: read `.dsh/.state/autopilot-run.json`. If it exists and its `goalId` equals the
   current goal's `id`, this is a continuation: reuse `accepted`/`parked` and do not re-baseline.
   Otherwise start a new run and write:

```json
{
  "runId": "<ISO timestamp>",
  "goalId": "<goal id, filled after step 7>",
  "target": 3,
  "lanes": 1,
  "baselineProduced": ["012-board-web"],
  "accepted": [],
  "parked": []
}
```

`target: null` means "until a stop condition". `baselineProduced` is the task names from the
selector's `produced` list at the start; `accepted` is what this run has finished; `parked` records
blocked or failed lanes with a reason.

A task that is `produced` now, was **not** in `baselineProduced`, and is in neither `accepted` nor
`parked` crashed between implement and review. Those are `pendingReview` lanes: review them before
starting new work (step 1), so no branch is silently stranded at `review` without a verdict.

7. Goal: if the current goal is an active autopilot goal (its objective names the autopilot and its
   `id` matches the run state), keep it; if it is `active` but disarmed (the normal state after a
   session resume), call `update_goal` with action `resume` to re-arm continuation — the Owner's
   message asking to continue is the direct request that allows it. If an active goal exists but is
   not an autopilot goal, stop and ask the Owner to complete or clear it — never run under someone
   else's goal. Otherwise `create_goal` with an objective that includes the early stops — for
   example "Run the microjira autopilot loop: produce at most 3 reviewed task branches, stopping
   for any documented stop condition" — and `max_goal_rounds` = `max(4, min(64, 2 * target + 2))`,
   or 64 when target is null. Store its `id` as `goalId` in the run state. The goal is what makes
   the session continue by itself between waves; a completed goal stops it.
8. `git worktree prune`; then remove leftover `.worktrees/<task>` directories from a killed wave
   with `git worktree remove --force <path>` — only when their task is in neither this wave nor
   `state.parked`, whose worktrees are kept for the Owner.

## The loop — one wave per turn

### 1. Select

```bash
node .dsh/skills/autopilot/next-task.mjs --lanes <K>
```

Stop when `accepted.length >= target` (when target is a number). Build the wave:

1. `pendingReview` first: `produced` entries with `status: "review"` that are not in
   `baselineProduced`, `accepted` or `parked`. Mark each `pendingReview: true`; they skip the
   implement stage and go straight to the gate and the review.
2. Then the printed `wave`: it is already file-disjoint, resumable lanes first.

Keep the union to `lanes=K` lanes and **drop every lane whose task number is already in `accepted`
or `parked`** — this run's own output must never re-enter the queue. Cap the union to
`target - accepted.length` when a number is set. If the union is empty, stop: everything reachable
is produced and waiting for the Owner.

The selector reads the task index from the task's **branch** when a branch exists, so a worker that
committed `review` on `task/NNN` is classified `produced` (not re-run), and a branch that never
reached `review` is `resumable`. A branch that its own index marks `blocked` is not in the wave.

A lane has: `task`, `branch`, `worktree`, `base`, `merges`, `parts`, `deps`, `files`, `design`,
`frames`, `resume`. `resumable` and `pendingReview` lanes are crashed attempts: they are finished
before new work starts. Pass `attempt: 2` for a lane with `resume: true` (its branch already exists)
and `attempt: 1` for a fresh branch.

### 2. Prepare worktrees — one `pwsh` call

For every lane, remove a stale directory first (`git worktree remove --force .worktrees/<task>` when
it exists) — **never for a parked task**, whose worktree is kept for the Owner. Then:

```powershell
# new task
git worktree add -b task/<task> .worktrees/<task> <base>
# resumable or pendingReview task (branch already exists)
git worktree add .worktrees/<task> task/<task>
```

`<base>` and `merges` are exact refs from the selector. Report a failed `git worktree` call as an
infrastructure failure for that lane and drop the lane from the wave; do not run it in the main
checkout.

### 3. Implement — one workflow call, skipped when every lane is `pendingReview`

Read `.dsh/skills/autopilot/lane-workflow.mjs` and pass its exact text as `script`:

```js
workflow({
  meta: {
    name: "autopilot-implement",
    description: "Implement a microjira task wave",
    phases: [{ title: "design" }, { title: "implement" }]
  },
  args: {
    stage: "implement",
    repo: "<absolute repo root>",
    roleDir: "<absolute repo root>/.dsh/skills/autopilot/agents",
    route: <contents of route.json>,
    lanes: [ { task, branch, worktree, base, merges, parts, deps, design, frames, attempt } ]
    // only lanes that are not pendingReview
  }
})
```

`roleDir` is absolute because a worker changes its working directory into a worktree whose branch
may predate the `.dsh/` configuration; the workflow script also absolutizes `worktree` and the
design-spec path from `repo`. The workflow runs the design stage (when `design` is true) and then
the worker for each lane, in parallel and independently. Each lane returns
`{ task, ok, output, error }`; `output` is the worker's final block.

A lane with `ok: false` (dead child, provider error, no output) is **parked immediately**: copy its
`error` into `state.parked`, keep its worktree, and do not gate, review or retry it in this run.
Only a gate or review failure gets the one repair pass in step 6.

### 4. Gate — one `pwsh` call per lane

For every prepared lane that is not parked (implemented and `pendingReview`), in its worktree:

```powershell
Push-Location .worktrees/<task>
go tool task verify
$gate = $LASTEXITCODE
git status --porcelain
git log --oneline <base>..HEAD
Pop-Location
"EXIT=$gate"
```

Use a timeout of at least 1 800 000 ms per lane. Keep the exit code, the last ~80 output lines and
whether the worktree is clean. If the executor turns the command into a background job on timeout,
collect it with `job_output` and use that result instead of treating it as a failure.
`git status --porcelain` must be empty; a dirty worktree is a failed lane even when verify is green.
A failed gate gets one repair attempt (step 6) before the lane is parked.

### 5. Review — one workflow call

```js
workflow({
  meta: {
    name: "autopilot-review",
    description: "Review a microjira task wave",
    phases: [{ title: "review" }]
  },
  args: {
    stage: "review",
    repo: "<absolute repo root>",
    roleDir: "<absolute repo root>/.dsh/skills/autopilot/agents",
    route: <route.json>,
    lanes: [ { task, branch, worktree, base,
               gate: { exitCode, clean, tail }, implSummary } ]
  }
})
```

Every lane with a green gate goes here, including `pendingReview` lanes whose `implSummary` is the
earlier worker block or `"(pending review from a crashed run)"`.

Each lane returns `{ task, verdict, review, error }`. The reviewer runs on the `reviewer` route from
`route.json` (`opencode-go/qwen3.8-flash`) and reads the branch with git plumbing from the main
checkout. It never runs tests — the gate evidence is in its brief.

### 6. Repair — at most once per lane per wave

For a lane that failed the gate or came back `VERDICT: BLOCKED`, run **one** more workflow call with
`stage: "repair"` (same script, `meta.name: "autopilot-repair"`, `meta.phases: [{ title: "repair" }]`),
the same lane plus `attempt: 2` and `findings` (the gate tail or the review text).
Then repeat the gate and a **fresh** review. If the repair lane returns `ok: false` or the second
verdict is still BLOCKED, park it. Never start a second writer on the same task without the first
one's commits already on the branch.

### 7. Accept and clean

- `VERDICT: OK` and a green gate: remove the worktree (`git worktree remove .worktrees/<task>`), keep
  the branch, and append `{ task, branch, at }` to `accepted` in the run state.
- Parked: keep its worktree for inspection, append `{ task, reason }` to `parked`. A questions file
  (`docs/tasks/<task>.questions.md`) means the Owner must answer; report its path.
- Write `.dsh/.state/autopilot-run.json` before reporting. Recompute nothing from memory.

### 8. Report and continue

Report one line per task and one counts line (shape below), then:

- Target reached or a stop condition: write the final summary and `update_goal` **complete** (the
  objective includes the documented stops, so this is an honest completion, not a pretend success).
  The one exception is an explicit Owner "stop": `update_goal` **pause** instead, because the work
  is not finished.
- Otherwise end the turn. The active goal starts the next round; do not busy-loop. If the goal tool
  is unavailable in this deployment, start the next wave in the same turn instead.

## Stop conditions

Stop the loop and report when any of these holds:

- `accepted.length` reached the requested count.
- The wave is empty: every reachable task is `review` and waiting for the Owner.
- Two lanes in a row failed with `ok: false` (infrastructure: worktree, gate crash, credential).
- A blocking decision needs the Owner and no independent eligible task is left.
- Five or more branches accepted **by this run** are still unmerged: ask the Owner once whether to
  keep stacking — only when `target` is null. A numeric target is a promise to finish that many, so
  the unmerged backlog is reported, never a reason to stop short. Branches from earlier runs that
  are already waiting for the Owner do not count.
- The Owner says stop, or `get_goal` shows `roundsStarted >= maxGoalRounds`.
- On stop: goal complete (when the objective is met or a documented stop was reached) or pause
  (only on an explicit Owner "stop"), then the final summary.

## Report shape

```
task 017 attachments      task/017-attachments  verify pass  review OK      accepted 1/3
task 018 time-entries     task/018-time-entries verify fail  repair 1/1      parked (gate)
waiting: task 019 (needs 018)   produced unmerged: 6   worktrees: 1 parked
```

No transcripts, no diffs, no repeated task summaries.

## Never

- Never merge into `main`, never `git push`, never rebase a shared branch, never set `done`.
- Never skip `go tool task verify`; the gate is the acceptance, not the worker's prose.
- Never launch two writers for one task, and never a second writer inside a live lane's worktree.
- Never let a worker open any `docs/design/*.pen` (`design.pen` included), read `*.png` bytes, or skip the design stage: the
  worker gets a text spec, nothing else (R14).
- Never start another writer while worktree ownership of a failed lane is unclear: inspect first.
- Never widen task scope to make a gate pass. A scope problem is a report, not a fix.
- Never change `route.json` mid-run to make a stuck lane pass.
