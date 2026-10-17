---
description: Run the microjira task-list autopilot (next eligible task, worktree worker, review, repeat)
argument-hint: "[parallel-lanes]"
---

Read `.pi/skills/autopilot/SKILL.md` in full and run it now for this repository.

**Legacy pi loop.** DeepSeek Harness is the primary runner: in `.dsh/skills/autopilot/SKILL.md` a
number is the number of tasks to complete. Here the number is the number of parallel lanes. Do not
run this loop and the DSH loop against the same checkout at the same time.

Wave size: ${1:-1}.

Start at the first eligible task in the task index and continue through waves with the minimum of
input from me, until a stop condition in the skill holds. Report one short line per task.
