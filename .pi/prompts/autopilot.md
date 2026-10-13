---
description: Run the microjira task-list autopilot (next eligible task, worktree worker, review, repeat)
argument-hint: "[parallel-lanes]"
---

Read `.pi/skills/autopilot/SKILL.md` in full and run it now for this repository.

Wave size: ${1:-1}.

Start at the first eligible task in the task index and continue through waves with the minimum of
input from me, until a stop condition in the skill holds. Report one short line per task.
