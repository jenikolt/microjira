---
name: design-mockup-task
description: Work one planning design task (045–050) in the mockup app with the Owner, Part by Part, each Part gated by the Owner's review in the gallery. Invoke as /skill:design-mockup-task [NNN].
disable-model-invocation: true
---

# design-mockup-task

Works one of the planning design tasks 045–050 (`docs/tasks/README.md`, phase 8) in the mockup app `web/mockups/` (ADR 0008), with the Owner in the session. Three sources, one job each:

- the task file: what to draw (In scope, Steps, Acceptance criteria, Verify, Notes for the worker);
- brief §14, "Mockup session rules": how a frame is built, reviewed and approved. "Rule N" below is its rule N;
- this skill: the order of work around them.

How the mockup app works (gallery, frame page, fixtures, "Add a frame", planned overrides, screenshots): the root `README.md`, section «Макеты». Run every shell line with the Bash tool from the repo root, passing `cwd` explicitly.

Task argument: the number after `/skill:design-mockup-task`; empty means step 1 picks the task.

## 1. Pick the task

- Status of a task: from the index on its own branch (`git branch --list "task/NNN-*"`, then `git show <branch>:docs/tasks/README.md`); a task without a branch has the status of the index on `main`.
- With an argument: that task. Without one: walk 045–050 in order and take the first one that is `in-progress` or `todo`.
- Every dependency of the task is `done`, or has a branch whose status is `review`. Otherwise stop and tell the Owner which task or merge blocks.
- `git worktree list` shows no worktree on `task/NNN-*`; otherwise stop: the branch is held elsewhere.

Done when you can name the task, its branch `task/NNN-<file slug>`, and whether it is resumed (the branch exists) or new.

## 2. Prepare the branch

1. `git status --porcelain` prints nothing. On a resumed task's branch it may also show its own `in-progress` line in `docs/tasks/README.md`; go on. Anything else: stop and ask.
2. The ref to check out:
   - resumed task: its branch;
   - new task: its base. That is `main` when every dependency is merged (`git merge-base --is-ancestor <dep branch> main` exits 0) or its branch is deleted; else (exit 1) the dependency's branch.
3. Check out `<ref>`; a new task then runs `git switch -c task/NNN-<slug>` and sets its status to `in-progress` in `docs/tasks/README.md`.
4. When `web/node_modules` is missing, run `go tool task setup` once.

Done when the task branch is checked out.

## 3. Find the Part

- The Parts and their commit messages are the task's `## Parts` table; a task without Parts (050) has one Part, its commit named in its Steps.
- A Part is done when its commit is on the branch: `git log --oneline main.. --grep "task-NNN part X"` (050: `--grep "task-050"`). Start at the first Part without one. When every Part has its commit, the task waits for the Owner's merge: say so and stop; a change the Owner asks for now goes into a fix commit on this branch only after the Owner agrees.
- Read the task file, brief §14, and every brief section, P-n, seed.md section, `docs/spec/api-planned.md` block and ADR that the Part's Steps or the task's Notes for the worker name. Read the registry entries (`web/mockups/src/frames/`) and the planned overrides (`web/mockups/planned/`) of every frame the Part changes.

Done when you can name the Part, its In scope items, its frames with their variants, its acceptance criteria and its commit message.

## 4. Work the Part

For each Part, in order:

1. Start `go tool task mockups` in the background and keep it running for the Part; the Owner opens `http://localhost:5174`. Then the start check (rule 2).
2. Build the Part's In scope items in the order of its Steps, under rules 3–8: planned overrides, registry entries with their README §1 rows, requests and `go tool task mockups:fixtures` when a frame needs a new recording.
3. A closing check that the task names for this Part runs here, before the review.
4. Gate (rule 9).
5. Review gate (rule 10). With the PNG list, name the **pending** strings and values these frames show: the approval covers them (rule 11). A change request returns to item 2.
6. Documents after the approval: rule 11, plus any edit the task names for this Part.
7. Run the task's Verify commands.
8. Last Part only: do section 5 now, so this commit carries the Report and the status.
9. Commit (rule 12) with the Part's message and the approval facts in the body.

Done when the Part's commit is on the branch and `git status --porcelain` prints nothing.

## 5. Close the task

Before the last Part's commit:

- Append `## Report` to the task file, built from the Part commit bodies (`git log --format=%B main.. --grep "task-NNN"`) and this Part: what changed per Part with its commit; Decisions (the Owner's choices in review); Deviations from the task file, plus the README §3 entries added (rule 7); Follow-ups, among them every planned override that the web task of the phase moves into the product; for every acceptance criterion its oracle and evidence (the Owner's approval with its date and commit, Verify output). Name the review PNG paths; they stay git-ignored.
- Set the status to `review` in `docs/tasks/README.md`.

Done when the Report names an oracle for every acceptance criterion and the status is `review`. Then tell the Owner the branch, the commits and any open question. The next task starts only on the Owner's word; it stacks on this branch (step 2).

## Stop and ask the Owner

The Owner is in the session: ask in the chat; a `questions.md` file is for unattended runs. Ask when:

- the start check fails (rule 2);
- a frame needs a change under `web/src/`, in the API or in the seed (rule 4);
- a planned override would change a v1 frame (rule 5);
- a string is in neither product.md nor brief §12.2 (rule 7; a missing value is no stop: rule 7 gives the conservative choice);
- two documents disagree.
