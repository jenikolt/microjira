# Triage Labels

The skills speak in terms of five canonical triage roles. This file maps
those roles to this repo's tracker.

## This tracker has no label field

`docs/tasks/` is plain markdown. A task has no labels. The one state field a
task has is the `Status` cell of its row in the index table in
`docs/tasks/README.md`, and AGENTS.md fixes its values to `todo`,
`in-progress`, `review`, `blocked` and `done`.

Therefore a triage role is expressed as a status value, not as a label
string. Do not create a label and do not write a label name into a task
file.

| Role | Expression in this tracker | Meaning |
| --- | --- | --- |
| `needs-triage` | index row with status `todo`, no Dependencies satisfied yet | the Owner has not evaluated the issue |
| `needs-info` | index row with status `blocked` | waiting on the Owner for more information |
| `ready-for-agent` | index row with status `todo`, deps satisfied, spec complete | fully specified, ready for an AFK agent |
| `ready-for-human` | index row with status `review` | the branch exists and the Owner decides |
| `wontfix` | no index row and no file | will not be actioned |

`ready-for-human` is approximate: `review` says "the Owner acts next", not
"a human must implement this". The autopilot stops at `review` for the same
reason.

## When a skill asks for a role

- To set a role, set the corresponding `Status` cell in
  `docs/tasks/README.md`. Change nothing else in the row.
- To read a role, read that cell. A `todo` row tells you only that the task
  is not started; check its Dependencies to tell `needs-triage` from
  `ready-for-agent`.
- State roles come from the table above. `bug` and `enhancement` are
  categories, and a task file has no place for them: put the category in the
  task title or the Context section instead.
