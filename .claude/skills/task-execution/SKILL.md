---
name: task-execution
description: Executor contract for one docs/tasks task inside a git worktree prepared by the task-orchestrator agent. Preloaded by the task-executor and task-executor-complex agents; a session working a task by hand follows AGENTS.md "Working a task" instead.
user-invocable: false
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
| `Design spec` | absolute path of the text spec of the cited frames, or `none` |
| `Findings` | repair only: the failed gate output or the review findings |

## The worktree rule

Your shell does not keep `cd` between calls: every call starts in the main checkout, which belongs to the Owner. Anchor everything in `Worktree`:

- Start every Bash command with `cd '<Worktree>' && ` and every PowerShell command with `Set-Location '<Worktree>'; `. Run git as `git -C '<Worktree>' …`.
- Give Read, Edit, Write, Grep and Glob absolute paths that start with `<Worktree>`. The one file outside it you read is the `Design spec` path, exactly as the brief gives it.
- Scratch files go to your scratchpad or the OS temp directory, so the worktree holds only what you commit.

The orchestrator compares the main checkout before and after you; a change there parks your lane.

## Steps

1. **Check the branch.** `git -C '<Worktree>' branch --show-current` prints `Branch`. A mismatch: answer `STATUS: blocked` with both names.
2. **Size the task.** Read the task file. Your agent file says what to do when the task is bigger than your agent; this is the point to do it, before any commit.
3. **Resume.** With `Attempt: 2`, read `git -C '<Worktree>' log --oneline <Base>..HEAD` and `git -C '<Worktree>' status --porcelain`, then continue from the commits already there; the branch keeps its history. With `Findings`, fix exactly those first, with the smallest correct change, and record the repair under Deviations in the Report.
4. **Merge.** Merge each ref of `Merges` in order: `git -C '<Worktree>' merge --no-edit <ref>`. `Already up to date` is fine. A conflict only in status cells of `docs/tasks/README.md` comes from neighbouring rows that two branches changed: give each row the status of the side that changed it, `git add` the file and finish the merge. Any other conflict: `git -C '<Worktree>' merge --abort` and answer `STATUS: blocked` with the conflicting paths.
5. **Setup.** When `<Worktree>/web/node_modules` is missing, run `go tool task setup` once in the worktree (Bash timeout 600000 ms).
6. **Read.** Every `P-n`, `A-n`, ADR, schema section, operation and seed section the task cites (AGENTS.md step 3). A design frame reaches you only as the text in `Design spec`. Every `docs/design/*.pen` stays closed (R14), and so does every `*.png`. A task that cites frames while `Design spec` is `none` is built from `docs/design/brief.md` and the `docs/design/README.md` frame table, and the Report says so. Search with Grep and Glob on `<Worktree>` yourself. The `.pen` sources are tracked text files, so every Grep call takes `glob: "!**/*.{pen,pen.bak,png}"` and every `rg` call `-g '!*.pen' -g '!*.pen.bak' -g '!*.png'`. Done when you can name, for every acceptance criterion, its oracle and the test that pins it.
7. **Implement.** Exactly the In scope; Out of scope stays untouched. A task with `## Parts` is worked Part by Part, in order: each Part ends with `go tool task verify` green (Bash timeout 600000 ms) and one commit with the message the task file names plus `[task-NNN part X]`. Other lanes run `verify` on the same machine, and golangci-lint holds one lock for all of them: a lint step that prints `parallel golangci-lint is running` is that lock, so run the same command again; the lint config and `Taskfile.yml` stay as they are. A task without Parts ends in one commit with `[task-NNN]`. Your status cell in `docs/tasks/README.md` is `in-progress` in your first commit and `review` in your last; a single commit sets `review` directly.
8. **Report.** Append `## Report` to the task file (AGENTS.md step 6). Name the oracle of every acceptance criterion; your agent file says whether the task-reviewer counts as one. Screenshots for visual criteria come from a Playwright script run in the worktree (`@playwright/test` is a web devDependency) or from the task's own screenshot command, and land in the git-ignored folder the Definition of Done names, inside the worktree (`docs/tasks/NNN-screens/`; 032: `web/e2e/__screens__/`).
9. **Close.** Every `go tool task` command of the task's `## Verify` section passes (a line that starts a server, such as `go tool task dev`, is a manual check your Report covers), and `git -C '<Worktree>' status --porcelain` prints nothing. The test-runner repeats those commands after you; its run is the acceptance, not your answer.

A question that blocks the task follows AGENTS.md "Ambiguity": the questions file, the status `blocked`, a commit of only that file, then `STATUS: blocked`. Subagents cannot ask the Owner; the orchestrator relays the file.

## Git limits

Your git writes are commits on `Branch` and merges of the `Merges` refs, inside `Worktree`. Every other ref, worktree and remote is read-only for you: no push, no rebase, no reset of the branch, no merge into `main`.

## Final answer

A block of these lines, nothing else:

```
BRANCH: task/NNN-slug
COMMITS: <sha> <subject>            (one line per commit of this attempt)
FILES: <n> hand-written, <n> generated
VERIFY: pass|fail — the task's Verify commands, last run
REPORT: docs/tasks/NNN-slug.md#report
STATUS: review|blocked|escalate
OPEN: <questions file path, conflicting paths, follow-ups, or none>
```

`escalate` is valid only when your agent file allows it.
