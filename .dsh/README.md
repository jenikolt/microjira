# DeepSeek Harness configuration for microjira

This directory is the DeepSeek Harness (DSH) home of the microjira agent workflow. It replaces the
pi-specific `.pi/agents`, `.pi/prompts` and `.pi/workflows` trees; `.pi/` is kept untouched for the
old pi runner until the Owner deletes it.

DSH finds a project skill at `<projectRoot>/.dsh/skills/<name>/SKILL.md` — no installer, no
registration, no per-profile change. The same mechanism that lists `code-review` lists `autopilot`.

## Run it

In a DSH session rooted at this repository:

```
/autopilot 3            # complete 3 reviewed task branches, then stop
/autopilot 5 lanes=2    # 5 tasks, at most 2 parallel lanes
/autopilot              # run until a stop condition (the task list is finite)
/autopilot 1 dry        # preflight + selection only, change nothing
/autopilot stop         # stop after the wave in flight
```

The number after `/autopilot` is the task count — this is the requested improvement over pi, where
the number selected parallel lanes. `lanes=K` is now the only lane switch. A model can also load the
skill with `skill("autopilot")` when the Owner describes the outcome instead of typing the slash
token.

**Never run the pi autopilot against the same checkout at the same time.** Both loops create
`task/NNN` refs and edit the task index. The pi loop is legacy: its `/autopilot 3` still means three
parallel lanes, not three tasks. Use a DSH session for autopilot work; read this directory, not
`.pi/`, when changing the loop.

## Layout

| Path | Purpose |
|---|---|
| `skills/autopilot/SKILL.md` | The loop contract: invocation, preflight, selection, worktrees, gate, review, repair, stop conditions, reporting. |
| `skills/autopilot/next-task.mjs` | Deterministic selector and wave planner (task index + branches + Files tables), plus preflight facts. |
| `skills/autopilot/lane-workflow.mjs` | DSH `workflow` script body for one wave: `implement` (design stage + worker), `repair`, `review`. |
| `skills/autopilot/agents/worker.md` | Writer role brief: one task, one worktree, tests, Report, commit. |
| `skills/autopilot/agents/reviewer.md` | Read-only reviewer role brief; returns `VERDICT: OK` or `VERDICT: BLOCKED`. |
| `skills/autopilot/agents/design-reader.md` | Read-only `design.pen` reader; turns frames into a text spec. |
| `skills/autopilot/route.json` | Model routes per role. `null` inherits the main session route. |
| `skills/autopilot/self-test.mjs` | Static + dry checks for this configuration (`node .dsh/skills/autopilot/self-test.mjs`). |
| `skills/deploy-vps/SKILL.md` | The VPS update contract: gate, SPA + linux build, pre-update backup, binary swap under systemd, health check and rollback. |
| `skills/deploy-vps/scripts/update-vps.sh` | The updater the skill runs (POSIX sh; Git Bash on Windows). |

Runtime scratch: `.worktrees/<task>` (managed git worktrees) and `.dsh/.state/` (run state, design
specs). Both are gitignored; branches outlive their worktree.

## Deploy the VPS Instance

The Instance on the Owner's VPS is a single binary under systemd, next to the Docker path of 029
(034). `/deploy-vps` or "обнови приложение на сервере" loads `skills/deploy-vps/SKILL.md`; the work
is one command from the repository root:

```sh
bash .dsh/skills/deploy-vps/scripts/update-vps.sh --dry-run   # checks and plan, no changes
bash .dsh/skills/deploy-vps/scripts/update-vps.sh             # verify, build, backup, deploy
```

The host comes from `MICROJIRA_VPS_HOST` or the gitignored `.tmp/vps_access.txt`; SSH key auth is
required. The script keeps the previous binary and data archives in
`/root/microjira-deploy-<timestamp>-pre-<oldversion>/` and rolls back automatically when `/healthz`
does not report the new version.

## Model routing

`route.json` is the DSH equivalent of pi's per-agent `model:` frontmatter:

```json
{
  "worker": null,
  "designReader": null,
  "reviewer": { "provider": "opencode-go", "model": "qwen3.8-flash" }
}
```

- `worker` and `designReader` inherit the main session route.
- `reviewer` runs on `opencode-go/qwen3.8-flash`, as in the pi setup.
- The route names are DSH routes from the active profile's `llm-pi-ai` provider configuration
  (`~/.dsh/profiles/<profile>/cordis.patch.yml`). Adding another provider or model there makes it
  usable here without touching the skill.
- A missing reviewer route stops preflight; there is no silent fallback.

## How a run works

1. The Lead runs the selector, prepares one worktree per lane, and creates (or reuses) the session
   goal so DSH continues the run across turns by itself.
2. One `workflow` call implements a wave: the design stage writes a text spec per UI task, then a
   worker implements the task in its worktree.
3. The Lead runs `go tool task verify` in each worktree — the gate is host-run, not worker prose.
4. A second `workflow` call reviews each branch on the reviewer route.
5. One bounded repair round, then accept (remove the worktree, keep the branch) or park (keep the
   worktree, record the reason).
6. A goal round continues with the next wave until the requested count or a documented stop.

## Improvements over the pi setup

- **Task count**: `/autopilot N` completes exactly N tasks and stops; lanes moved to `lanes=K`.
- **Deterministic scheduling**: the selector plans a file-disjoint wave, reads the task index from
  the task's own branch (so a branch that committed `review` is never re-run and a crashed branch is
  resumed), warns about overlaps with unmerged branches, and reports preflight problems as JSON.
- **Design isolation is explicit**: a workflow child cannot spawn subagents (DSH depth cap), so the
  design reader runs as a sibling stage and the worker receives a text spec. R14 still holds.
- **Reviewer model routing per call**: the workflow tool's `provider`/`model` options replace pi's
  agent frontmatter, and `route.json` is the single switch.
- **Gate trust**: the Lead runs and records `go tool task verify`; the reviewer receives the exit
  code and tail and is told to treat them as untrusted until they agree with the diff.
- **Crash recovery**: run state in `.dsh/.state/autopilot-run.json` plus resumable branches mean a
  killed session continues where it stopped instead of re-counting or re-branching.
- **Worktree hygiene**: `.worktrees/` is ignored, pruned before a wave, removed after accept, kept
  after a park; successful branches stay for the Owner to merge.
- **Self-test**: one Node command validates frontmatter, routes, selector output, ignore rules and
  workflow syntax with no model calls.

## Limits to know

- Workflow children run with the main session's tool set; `worker.md` and `reviewer.md` restrict
  them by instruction, not by a per-agent tool allowlist. The gate and the diff checks are the
  enforcement.
- The workflow tool has no per-agent timeout option; a child that dies returns a failed lane
  (`ok: false`), which the skill parks immediately with its worktree kept and no retry in the same
  run. Gate and review failures get one repair attempt instead.
- Parallel lanes are file-disjoint only for hand-written files in the task's `## Files` table.
  `web/src/i18n/ru.ts` is treated as soft-shared (reported, not serialized); everything else must be
  disjoint.
- DSH automatic continuation is armed only while the goal is active; after a session resume the
  Owner (or the next message) re-arms it with `/autopilot` and the saved run state is reused.
