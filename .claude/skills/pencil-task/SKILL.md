---
name: pencil-task
description: Work one planning design task (044–050) in design.pen with the Owner, Part by Part, each Part gated by the Owner's review.
disable-model-invocation: true
argument-hint: "[NNN]"
arguments: [task]
---

# pencil-task

Works one of the planning design tasks 044–050 (`docs/tasks/README.md`, phase 8) in `docs/design/design.pen` through the Pencil MCP server, with the Owner in the session. Three sources, one job each:

- the task file: what to draw (In scope, Steps, Acceptance criteria, Verify, Notes for the worker);
- "Pencil session rules" in `docs/tasks/044-plan-design-components.md`: how to edit `design.pen` safely. "Rule N" below is its rule N. Rule 1 makes this session the one R14 exception of AGENTS.md;
- this skill: the order of work around them.

Task argument: $task (empty: step 1 picks the task).

Helpers in this folder: `fingerprint.js` (a read-only `execute` snippet) and `fingerprint-disk.sh` (the same snippet on the saved file), used by rule 2(b).

## 1. Pick the task

- Status of a task: from the index on its own branch (`git branch --list "task/NNN-*"`, then `git show <branch>:docs/tasks/README.md`); a task without a branch has the status of the index on `main`.
- With an argument: that task. Without one: walk 044–050 in order and take the first one that is `in-progress` or `todo`.
- The task before it is `done`, or it has a branch whose status is `review`. 044 instead needs the planning documents and this skill on `main` (its Dependencies section has the check). Otherwise stop and tell the Owner which task or merge blocks.
- `git worktree list` shows no worktree on `task/NNN-*`; otherwise stop: the branch is held elsewhere.

Done when you can name the task, its branch `task/NNN-<file slug>`, and whether it is resumed (the branch exists) or new.

## 2. Prepare the branch and the editor

The Pencil app edits this checkout's file. A checkout that changes `design.pen` pulls it out from under the open editor, and the next Ctrl+S would write the stale editor state over the branch. So:

1. `git status` is clean. On a resumed task's branch it may also show its own `in-progress` line in `docs/tasks/README.md` and a saved `docs/design/design.pen` from an earlier session; go on, and the rule 2 check of 4.1 settles that file with the Owner. Anything else: stop and ask.
2. The ref to check out:
   - resumed task: its branch;
   - new task: its base. That is `main` for 044, and for later tasks when the dependency's branch is merged (`git merge-base --is-ancestor <dep branch> main` exits 0) or deleted; else (exit 1) the dependency's branch.
3. When `<ref>` is not the branch you are on, compare `git rev-parse <ref>:docs/design/design.pen` with `git hash-object docs/design/design.pen` before the checkout. When they differ:
   1. the Owner closes `design.pen` in Pencil. If Pencil asks to save, the Owner cancels and you stop: the editor holds unsaved edits (rule 2);
   2. the Owner confirms that no `design.pen` tab is open (`get_app_state` shows only the active tab, so it cannot prove this); then check out `<ref>`;
   3. the Owner opens `<repo>/docs/design/design.pen` again from disk.
   When they are equal, no reopen is needed.
4. Check out `<ref>`; a new task then runs `git switch -c task/NNN-<slug>` and sets its status to `in-progress` in `docs/tasks/README.md`.
5. `get_app_state` shows this checkout's `design.pen` as the active editor; keep that path as the `filePath` of every `execute` (rule 1). Load the Pencil MCP instructions (`read_skill`, then `read_skill({path: "execute.md"})`) before the first `execute`.

Done when the task branch is checked out and `get_app_state` shows this checkout's `design.pen`.

## 3. Find the Part

- The Parts and their commit messages are the task's `## Parts` table; 050 has one Part, its commit named in its Steps.
- A Part is done when its commit is on the branch: `git log --oneline main.. --grep "task-NNN part X"` (050: `--grep "task-050"`). Start at the first Part without one. When every Part has its commit, the task waits for the Owner's merge: say so and stop; a change the Owner asks for now goes into a fix commit on this branch only after the Owner agrees.
- Read the task file, the 044 rules, and every brief section, P-n, seed.md section and ADR that the Part's Steps or the task's Notes for the worker name.

Done when you can name the Part, its In scope items, its acceptance criteria and its commit message.

## 4. Work the Part

For each Part, in order:

1. `get_app_state` still shows this checkout's `design.pen` as the active editor; then the start check (rule 2). In a resumed Part, also list the root frames with `Get`: a `placeholder: true` frame, or a frame that this Part creates (new in its In scope) and that already exists, is earlier work; show it to the Owner and let the Owner keep or drop it, as rule 2 says.
2. Draw the Part's In scope items in the order of its Steps, under rules 4–9.
3. 050 only: its canvas closing check (Step 4) runs here, before the review.
4. Review gate (rule 10). With the PNG list, name the **pending** strings and values these frames show: the approval covers them (rule 11). A change request returns to item 2.
5. The Owner saves (rule 3).
6. Documents: rule 11, plus any edit the task names for this Part (049 Part A: P-20; 050: its documents closing check, Step 6).
7. Run the task's Verify commands (`mkdir -p` the `.dsh/.state/design/NNN` folder first). The headless export writes the PNG.
8. Last Part only: do section 5 now, so this commit carries the Report and the status.
9. Commit (rule 12) with the Part's message and its Report facts in the body.

Done when the Part's commit is on the branch and `git status` is clean.

## 5. Close the task

Before the last Part's commit:

- Append `## Report` to the task file, built from the Part commit bodies (`git log --format=%B main.. --grep "task-NNN"`) and this Part: what changed per Part with its start and end blobs; Decisions (the Owner's choices in review, for example the 044 Importance icon); Deviations from the task file, plus the README §3 entries added (rule 8); Follow-ups; for every acceptance criterion its oracle and evidence (the Owner's approval with its date, `Get` or `GetVariables` output where the criterion asks for it, Verify output). Name the review PNG paths; they stay git-ignored.
- Set the status to `review` in `docs/tasks/README.md`.

Done when the Report names an oracle for every acceptance criterion and the status is `review`. Then tell the Owner the branch, the commits and any open question. The next task starts only on the Owner's word; it stacks on this branch (step 2).

## Stop and ask the Owner

The Owner is in the session: ask in the chat; a `questions.md` file is for unattended runs. Ask when:

- a start check fails, or `get_app_state` shows another file;
- a component needs a change the task does not name (rule 4 holds first);
- a string is in neither product.md nor brief §12.2 (rule 8; a missing value is no stop: rule 8 gives the conservative choice);
- two documents disagree.
