short description to start in DESCRIPTION.md.


## Dialog
для экономии токенов используй английский язык везде где возможно, кроме общения со мной.
Для сложных текстовых объяснений давай ответ в стиле ASD-STE100 на 80%, на русском языке + ASCII графика.

## What microjira is

A self-hosted personal task tracker between a todo list and Jira, for one **Owner**. Projects are kanban Boards with Owner-defined Columns; Tasks carry a Markdown Description, image Attachments, a Deadline, an Estimate and Time entries; a Telegram Bot sends Reminders and a daily Digest. Go + SQLite server, React + Mantine SPA embedded in one binary, deployed on a home server or NAS.

## Where things are

- `CONTEXT.md` — the glossary. Use its terms in code, API, docs and commit messages; an _Avoid_ word never stands in for the term it is listed under (a Column is never a `status`, an Estimate never a `duration`).
- `docs/spec/product.md` — product rules `P-n`: read the sections a task cites before writing behavior or UI copy.
- `docs/spec/architecture.md` — technical conventions `A-n`, pinned versions (A-2), repo layout (A-3), commands (A-4).
- `docs/spec/data-model.md` — the schema; migrations copy its DDL verbatim.
- `api/openapi.yaml` — the API contract (ADR 0004); generated code comes from it.
- `docs/spec/seed.md` — the demo dataset shared by `microjira seed`, tests and mockups.
- `docs/design/` — `brief.md` (UI rules and tokens), `README.md` + `screens/*.png` (mockups from the Pencil session) for UI tasks.
- `docs/adr/` — decisions with trade-offs; read before changing anything they cover.
- `docs/tasks/README.md` — the task index: order, dependencies, status.
- `.pi/skills/autopilot/SKILL.md` — the task-list autopilot: the unattended form of "Working a task".

## Project status

Planning is complete; nothing is implemented yet. Work proceeds one task file at a time from `docs/tasks/`. Commands come from `Taskfile.yml` once task 001 lands: `go tool task --list` shows them, and `go tool task verify` is the gate for every task.

## Working a task

1. Pick the first task in `docs/tasks/README.md` with status `todo` whose dependencies are all `done`.
2. Create the branch `task/NNN-slug` from `main`; set the status to `in-progress`.
3. Read the task file, then every `P-n`, `A-n`, ADR, schema section, operation and design frame it cites.
4. Implement exactly the task's In scope; leave Out of scope untouched.
5. Run the task's Verify commands until all pass.
6. Append a `## Report` to the task file: what changed, Decisions (see Ambiguity), deviations, follow-ups, screenshots for visual criteria.
7. Commit with Conventional Commits plus the task id: `feat(board): reorder columns [task-012]`. Set the status to `review`. The Owner merges; leave merging, rebasing and pushing to the Owner.

A task file with a `## Parts` section is worked Part by Part, in order, on the same branch: steps 4–5 and one commit per Part (`[task-012 part A]`); the Report and the status `review` come after the last Part.

A task is done when the global Definition of Done and the task's own criteria both hold.

## Autopilot

`/autopilot [lanes]` runs "Working a task" unattended: it picks the next eligible task, implements it with the `microjira-worker` agent in a managed git worktree, has the read-only `microjira-reviewer` agent review the branch, and continues to the next task. The rules above do not change: the loop stops at status `review`, and merging, rebasing and pushing stay with the Owner. A dependency counts as satisfied when its status is `done` or its `task/NNN-slug` branch exists, so finished branches stack while they wait for the merge. Read `.pi/skills/autopilot/SKILL.md` before running or changing the loop.

## Definition of Done

- `go tool task verify` passes (from task 001 on).
- Every acceptance criterion is proven by an automated test, or by a screenshot named in the Report when the criterion is visual.
- Generated code is regenerated, not hand-edited (`internal/apigen`, `internal/db/store/*.sql.go`, `web/src/api/gen`).
- UI text lives only in `web/src/i18n/ru.ts`.
- Dependencies match architecture A-2 or the task file, at the exact pinned version.
- The Report is written and the status is `review`.

## Ambiguity

Stop and ask when a gap or conflict touches the API contract, the database schema, deleting data, UI copy, task scope, a dependency or version, or when two documents disagree. To ask: write `docs/tasks/NNN-slug.questions.md` (each question with the options you see and your recommendation), set the status to `blocked`, commit only that file.

For any other gap (internal names, file split, helper shape), choose the most conservative option consistent with the specs and record it under Decisions in the Report.

Budget: one commit holds at most about 15 hand-written files and 500 hand-written lines (generated code and lockfiles excluded). A larger task is already split into `## Parts` by its task file; work them without asking. Stop and propose a split only when the work needs more than 3 hand-written files beyond the task's Files table.

## Environment notes

- Dev machine: Ubuntu, bash. Run every command through `go tool task`; `make` is not used.
- Go: install Go 1.24+ from the go.dev tarball, not the apt `golang-go`. Keep `GOTOOLCHAIN=auto` (`go env -w GOTOOLCHAIN=auto` when the distro sets `local`); it downloads go1.27.2 on first use (network needed once). `go version` in the repo must print go1.27.2.
- Node: install Node 24 with fnm or nvm (from `web/.node-version` once task 003 creates it); the apt Node is too old for `engine-strict`.
- CGO stays off for builds. `go test -race` needs CGO and a C compiler (`build-essential`); run `CGO_ENABLED=1 go test -race ./...` by hand when useful. It is not part of `verify`.
- Tests close every DB handle, file and server in `t.Cleanup`. Linux does not catch a leaked handle, but Windows cannot delete open files: keep the code portable.
- `.gitattributes` enforces LF; set `core.autocrlf=input` (or `false`).
- Playwright Chromium needs system libraries once: `sudo npx playwright install-deps chromium` in `web/`. It needs sudo, so it stays out of `setup`.
- Docker Engine with Buildx; `docker version` must work without sudo (user in the `docker` group).
- The app must work over plain HTTP on a LAN address (ADR 0005): use only APIs available in non-secure browser contexts.
