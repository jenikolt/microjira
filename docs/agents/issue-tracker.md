# Issue tracker: local markdown in `docs/tasks/`

Issues for this repo are task files in `docs/tasks/`. The repo has no git
remote, so there is no GitHub and no GitLab tracker.

## Conventions

- One issue per file: `docs/tasks/NNN-slug.md`. `NNN` is three digits and
  continues from the highest existing number.
- The file body is the spec: Context, Goal, Dependencies, In scope,
  Out of scope, Verify. AGENTS.md "Working a task" defines these sections.
- Status is NOT in the file. Status is the `Status` cell of the row in the
  index table in `docs/tasks/README.md`. The allowed values are `todo`,
  `in-progress`, `review`, `blocked` and `done`. Only the Owner sets `done`.
- Every new file gets an index row:
  `| NNN | [Title](NNN-slug.md) | deps | parts | todo | Summary |`.
- A blocking question is a sibling file `NNN-slug.questions.md`. Set the
  index row status to `blocked` and commit only the questions file.
- Work notes append as a `## Report` heading at the end of the task file.
- One branch per task: `task/NNN-slug`. Merging, rebasing and pushing stay
  with the Owner.
- The autopilot is the consumer of this index: it takes the first row with
  status `todo` whose dependencies are all satisfied. A dependency counts as
  satisfied when its status is `done` or its `task/NNN-slug` branch exists.

## When a skill says "publish to the issue tracker"

Create `docs/tasks/NNN-slug.md` with the next free number. Copy the section
structure of an existing task file and add the index row with status `todo`.

## When a skill says "fetch the relevant ticket"

Read the file at the given path. A bare number `NNN` resolves to the single
matching `docs/tasks/NNN-*.md`. The status of that ticket is the `Status`
cell of its row in `docs/tasks/README.md`.

## Do not

- Do not add new work to an existing task's In scope. Write a new task file.
- Do not invent status values. The five above are the complete set.
- Do not renumber or reorder rows in `docs/tasks/README.md`.
