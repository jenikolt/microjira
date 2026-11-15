---
name: task-execution
description: Executor contract for one docs/tasks task inside a git worktree prepared by the OMP task orchestrator. Autoloaded by the task-executor and task-executor-complex agents; a session working a task by hand follows AGENTS.md "Working a task" instead.
hide: true
---

# Task execution in a worktree

You implement exactly one task from `docs/tasks/`. AGENTS.md governs the work: "Working a task" steps 3–7, "Definition of Done", "Ambiguity" and the budget. This contract adds what changes when an orchestrator prepared the branch and the worktree for you. The worktree, its branch and its commits are yours alone.

## Brief

Your prompt carries these fields:

| Field | Meaning |
|---|---|
| `Task` | `NNN-slug`; the task file is `docs/tasks/NNN-slug.md` |
| `Worktree` | absolute path of your git worktree |
| `Branch` | `task/NNN-slug`, already checked out in the worktree |
| `Base` | the ref the branch started from |
| `Merges` | refs to merge before any edit, in order, or `none` |
| `Attempt` | `1` new branch; `2` the branch has earlier commits (resume or repair) |
| `Routed by` | `rules` (the orchestrator's routing) or `Owner` (the Owner chose your agent) |
| `Frames` | the brief §13 IDs of the frames the task cites, each with the registry file under `web/mockups/src/frames/` that holds it, or `none` |
| `Plan` | the Kimi task-planner's full answer; follow its production-file and generation order |
| `Part` | the Part letter to implement, `all` for a task without Parts, or `all` for a repair across any completed Part |
| `Tests` | the independent test-author's answer for this Part, verbatim |
| `Test files` | cumulative test files owned by the test-author sessions; every one is read-only for you |
| `Findings` | repair only: the failed gate output or the review findings |

## The worktree rule

OMP does not keep `cd` between Bash calls: every call starts in the main checkout, which belongs to the Owner. Anchor everything in `Worktree`:

- Pass `cwd: <Worktree>` to every Bash call. Run git as `git -C '<Worktree>' …`.
- Give Read, Edit, Write, Grep and Glob absolute paths that start with `<Worktree>`.
- Scratch files go to your scratchpad or the OS temp directory, so the worktree holds only what you commit.

The orchestrator compares the main checkout before and after you; a change there parks your lane.

## Steps

1. **Check the branch.** `git -C '<Worktree>' branch --show-current` prints `Branch`. A mismatch: answer `STATUS: blocked` with both names.
2. **Size the task.** Read the task file. Your agent file says what to do when the task is bigger than your agent; this is the point to do it, before any commit.
3. **Resume.** With `Attempt: 2`, read `git -C '<Worktree>' log --oneline <Base>..HEAD` and `git -C '<Worktree>' status --porcelain`, then continue from the commits already there; the branch keeps its history. With `Findings`, fix exactly those first, with the smallest correct change, and record the repair under Deviations in the Report.
4. **Merge.** Merge each ref of `Merges` in order: `git -C '<Worktree>' merge --no-edit <ref>`. `Already up to date` is fine. A conflict only in status cells of `docs/tasks/README.md` comes from neighbouring rows that two branches changed: give each row the status of the side that changed it, `git add` the file and finish the merge. Any other conflict: `git -C '<Worktree>' merge --abort` and answer `STATUS: blocked` with the conflicting paths.
5. **Setup.** When `<Worktree>/web/node_modules` is missing, run `go tool task setup` once in the worktree (Bash timeout 600 seconds).
6. **Read.** Every `P-n`, `A-n`, ADR, schema section, operation and seed section the task cites (AGENTS.md step 3). A frame of `Frames` is read as text in the worktree: its entry in the registry file the brief names, and the planned overrides under `web/mockups/planned/` that replace the product modules it renders (AGENTS.md step 3). A frame without a registry entry is built from `docs/design/brief.md` and the `docs/design/README.md` frame table, and the Report says so. Every `docs/design/*.pen` stays closed (R14), and so does every `*.png`. Search with Grep and Glob on `<Worktree>` yourself. The `.pen` sources are tracked text files, so every OMP `grep` path appends `;!**/*.{pen,pen.bak,png}` and every `rg` call takes `-g '!*.pen' -g '!*.pen.bak' -g '!*.png'`. Done when you can name, for every acceptance criterion, its oracle and the test that pins it.
7. **Implement.** Exactly the In scope, the brief's `Plan` and the requested `Part`; Out of scope stays untouched. With `Findings` and `Part: all`, fix only those findings in any completed Part. Do not redesign the plan: a conflict with the task or specifications follows AGENTS.md "Ambiguity". The independent test author's commit already contains this Part's tests. Every file in `Test files` and every other test file is read-only for you, including during repair. If a test is defective or missing, answer `STATUS: tests` with the precise finding instead of editing it. Each Part ends with `go tool task verify` green (Bash timeout 600 seconds) and one production commit with the message the task file names plus `[task-NNN part X]`. A task without Parts ends in one production commit with `[task-NNN]`. The test author's first commit has already set the index status `in-progress`; your last commit sets `review`. For a non-final Part, answer `STATUS: in-progress` so the next Part receives a fresh test-author session.
8. **Report.** On the final implementation Part and every repair, append or update `## Report` in the task file (AGENTS.md step 6). Name the oracle of every acceptance criterion; your agent file says whether the task-reviewer counts as one. Screenshots for visual criteria come from a Playwright script run in the worktree (`@playwright/test` is a web devDependency) or from the task's own screenshot command, and land in the git-ignored folder the Definition of Done names, inside the worktree (`docs/tasks/NNN-screens/`; 032: `web/e2e/__screens__/`; `go tool task mockups:shots`: `web/mockups/__screens__/`).
9. **Close.** For `STATUS: review` or `in-progress`, every `go tool task` command of the task's `## Verify` section passes (a line that starts a server, such as `go tool task dev`, is a manual check your Report covers), and `git -C '<Worktree>' status --porcelain` prints nothing. The test-runner repeats those commands after the final Part; its run is the acceptance, not your answer. For `STATUS: tests`, leave every test path untouched and report the precise finding; your uncommitted production paths may remain for the independent test author to preserve and for the next executor session to resume.

A question that blocks the task follows AGENTS.md "Ambiguity": the questions file, the status `blocked`, a commit of only that file, then `STATUS: blocked`. Subagents cannot ask the Owner; the orchestrator relays the file.

## Git limits

Your git writes are commits on `Branch` and merges of the `Merges` refs, inside `Worktree`. Every other ref, worktree and remote is read-only for you: no push, no rebase, no reset of the branch, no merge into `main`.

## Final answer

A block of these lines, nothing else:

```
BRANCH: task/NNN-slug
PART: <letter|all>
COMMITS: <sha> <subject>            (one production commit of this attempt)
FILES: <n> hand-written, <n> generated
VERIFY: pass|fail — the task's Verify commands, last run
REPORT: docs/tasks/NNN-slug.md#report | pending (non-final Part)
STATUS: review|in-progress|tests|blocked|escalate
OPEN: <test finding, questions file path, conflicting paths, follow-ups, or none>
```

`escalate` is valid only when your agent file allows it.
