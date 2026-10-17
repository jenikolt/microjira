---
name: autopilot
description: Run the microjira task-list autopilot loop — pick the next eligible docs/tasks task, implement it with a worker in an isolated git worktree, review the branch, report, and continue with minimal Owner input. Use for "autopilot", "работай по списку задач", "продолжай сам", "next task", or any request to work the task list without supervision.
---

# Autopilot — work the microjira task list unattended

> **Legacy pi runner.** DeepSeek Harness runs the primary loop from
> `.dsh/skills/autopilot/SKILL.md`; there `/autopilot N` means N tasks to complete. In this pi loop
> the number still means parallel lanes. Never run this loop and the DSH loop against the same
> checkout at the same time: both create `task/NNN` refs and write the task index.

You are the orchestrator. `AGENTS.md` still governs the work; this skill only decides *which* task
runs *when*, and in which isolation. One owner action stays outside the loop forever: **merging,
rebasing and pushing are the Owner's, and so is the `done` status.** You stop at `review`.

## Roles

| Actor | Does |
|---|---|
| You (parent) | Selects tasks, launches one wave, reads results, reports to the Owner, continues. You never write product code. |
| `microjira-worker` | One task file, one managed worktree, one branch, tests, Report, commit. |
| `microjira-reviewer` | Fresh read-only review of that branch against the task file and the Definition of Done. |
| Owner | Merges branches into `main`, rebases, pushes, sets `done`, answers blocking questions. |

## Preflight — once per session, before the first launch

1. If the `subagent` tool is not active in this session (some models start with the
   `subagents_enable` loader only), call `subagents_enable({})` once.
2. Working tree must be clean. `git status --porcelain` prints nothing. Worktree isolation refuses
   to launch on a dirty checkout, including untracked files. If it is dirty: stop and report the
   paths; do not stash or commit anything yourself.
3. `node .pi/skills/autopilot/next-task.mjs --limit 1` runs and prints JSON.
4. Mission: `subagent({action:"mission.list"})`. If an open `microjira` goal mission exists, reuse
   its id. Otherwise create one:

```js
subagent({ action: "mission.create", options: { mission: {
  title: "microjira task list",
  objective: "Implement docs/tasks in dependency order on task branches; the Owner merges.",
  goal: true,
  budget: { tokens: 5000000 }
} } })
```

The goal mission makes an idle session continue: after each turn it sends one needs-attention notice
that names `state.nextReadyAction`. When that notice arrives, run the loop from step 1. The budget
only gates the notices; raise it with `mission.update` when the run is long.

## The loop

### 1. Select

```bash
node .pi/skills/autopilot/next-task.mjs
```

The script derives state from `docs/tasks/README.md` plus the `task/NNN-*` branches, so a branch that
waits for the Owner counts as produced and satisfies its dependents. It prints:

- `eligible` — `todo`, no branch of its own, every dependency produced or `done`. Order is the task
  index order. Use `base` and `merges` exactly as printed.
- `produced` — branch exists, waiting for the Owner.
- `waiting` — blocked only on unsatisfied dependencies.
- `blocked` — task file sets `blocked`; a `done` answer from the Owner is required.

Take the wave prefix: `eligible.slice(0, L)`.

### 2. Choose the wave size L

- Default `L = 1`. `AGENTS.md` works one task at a time; sequential is the safe default.
- The Owner may ask for parallel lanes (`/autopilot 3`, "параллельно по 2 задачи"). Then `L ≤ 3`.
- Parallel lanes must be file-disjoint in practice. Check the `Files` tables of the wave before
  launching. If two lanes touch the same file, cut the wave to the first lane.
- Each parallel writer commits only its own status cell in `docs/tasks/README.md`; that keeps the
  later merges clean.

### 3. Launch one wave

Exactly one workflow call per wave, always `async`:

```js
subagent({
  workflow: "./.pi/workflows/task-lane.js",
  async: true,
  args: {
    repo: "D:/repos/microjira",
    parallel: L,
    nextReadyAction: "<the task after this wave, or 'Owner: merge task/NNN-... then continue'>",
    lanes: [ { task: "001-repo-bootstrap", base: "refs/heads/main", merges: [], parts: 2, deps: [] } ]
  },
  options: { missionId: "<mission id>" }
})
```

The workflow gives every lane a managed worktree, runs `go tool task verify` inside it as the
acceptance gate, then reviews the branch. Then **yield**. The async completion wakes you; do not poll,
do not `bg_wait`, do not re-launch while the wave runs.

### 4. Read the result and act

The result has one row per lane: `task`, `branch`, `base`, `implOk`, `verdict`,
`implRunId`, `reviewRunId`, `implReport`, `reviewReport`, `error`.

- `implOk: true`, `verdict: "OK"` — accepted. Report one line (task, branch, verify, verdict).
- `implOk: true`, `verdict: "BLOCKED"` — read `reviewReport`, then resume **that lane's sole writer**
  once with the findings: `subagent({action:"resume", id:"<implRunId>", message:"<findings>"})`. When
  it finishes, re-review with a fresh `microjira-reviewer` child (`cwd: <repo>`, async, branch and
  base in the task text). If it is still BLOCKED, report to the Owner and park the lane; do not start
  a second writer on the same task.
- `implOk: false` — read the lane's status and transcript (`subagent({action:"status", id:"<implRunId>"})`).
  A code or test failure: relaunch that one lane with `attempt: 2` in its args and the same `base`.
  An infrastructure failure (worktree, provider, extension, child tooling): stop, preserve the
  worktrees, and report the exact failure and state.
- A lane whose child left `docs/tasks/NNN-slug.questions.md` and status `blocked` waits for the Owner.
  Report the questions file path; if another eligible task exists, keep going.

### 5. Continue

Report to the Owner in at most four lines, then start step 1 again in the same turn. Never wait for
the Owner between tasks unless a stop condition holds.

## Stop conditions

Stop the loop and report when any of these holds:

- `eligible` is empty: everything reachable is produced and waiting for the Owner.
- Two lanes in a row failed with `implOk: false`.
- A blocking decision needs the Owner and no independent eligible task is left.
- Five tasks are `produced` and unmerged: ask the Owner once whether to keep stacking.
- The Owner says stop, or the goal mission reports budget exhausted. On stop, write the summary and
  `subagent({action:"mission.close", options:{ missionId, missionStatus:"completed", summary }})`.

## Report shape

```
task 002 db-foundation  task/002-db-foundation  verify pass  review OK
task 003 web-scaffold   task/003-web-scaffold   verify pass  review BLOCKED (1 major) → fixing
waiting: task 005 (needs 002, 003)   owner: 3 branches unmerged
```

No transcripts, no diffs, no repeated task summaries.

## Never

- Never merge into `main`, never `git push`, never rebase a shared branch, never set `done`.
- Never skip `go tool task verify`; the gate is the acceptance, not the worker's prose.
- Never launch two writers for one task, and never a second writer inside a live lane's worktree.
- Never start another writer while worktree ownership of a failed lane is unclear: inspect first.
- Never widen task scope to make a gate pass. A scope problem is a report, not a fix.
