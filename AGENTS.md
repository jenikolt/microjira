Short project description: `DESCRIPTION.md`.


## Dialog
для экономии токенов используй английский язык везде где возможно, кроме общения со мной.
Для сложных текстовых объяснений давай ответ в стиле ASD-STE100 на 80%, на русском языке + ASCII графика.

## What microjira is

A self-hosted personal task tracker between a todo list and Jira, for one **Owner**. Projects are kanban Boards with Owner-defined Columns; Tasks carry a Markdown Description, image Attachments, a Deadline, an Estimate and Time entries; a Telegram Bot sends Reminders and a daily Digest. Go + SQLite server, React + Mantine SPA embedded in one binary, deployed on a home server or NAS.

## Where things are

- `README.md` — the Owner-facing guide: prerequisites, `task dev`, production build, Docker deploy (`Dockerfile`, `compose.example.yaml`), backup and restore, environment variables.
- `CONTEXT.md` — the glossary. Use its terms in code, API, docs and commit messages; an _Avoid_ word never stands in for the term it is listed under (a Column is never a `status`, an Estimate never a `duration`).
- `docs/spec/product.md` — product rules `P-n`: read the sections a task cites before writing behavior or UI copy.
- `docs/spec/architecture.md` — technical conventions `A-n`, pinned versions (A-2), repo layout (A-3), commands (A-4).
- `docs/spec/data-model.md` — the schema; migrations copy its DDL verbatim.
- `api/openapi.yaml` — the API contract (ADR 0004); generated code comes from it.
- `docs/spec/api-planned.md` — the planned API of phases A–D as OpenAPI blocks per server task Part (051–062), the contract rules that keep the web build green, and the open decisions; a server task moves its blocks into `api/openapi.yaml` and implements them in the same commit.
- `docs/spec/seed.md` — the demo dataset shared by `microjira seed`, tests and mockups.
- `docs/design/` — `brief.md` (UI rules and tokens) and `README.md` (the frame table) for UI tasks. The repo keeps no PNG of the mockups: a design reader exports a frame into its runner's git-ignored state folder when it needs a picture. The Pencil source `design.pen` (the glass design) is read only by the read-only design reader (R14): `microjira-design-reader` in the pi setup, `agents/design-reader.md` under `.dsh/skills/autopilot/` in DeepSeek Harness, `.claude/agents/design-reader.md` in Claude Code; only a `/pencil-task` session edits it (044 rule 1). `design_old.pen` is the flat v1 design, kept as history; the other `.pen` files are the Owner's working files. R14 covers every `docs/design/*.pen`.
- `docs/adr/` — decisions with trade-offs; read before changing anything they cover.
- `docs/tasks/README.md` — the task index: order, dependencies, status. Acceptance screenshots go to the git-ignored per-task folder `docs/tasks/NNN-screens/` and are never committed.
- `.agents/skills/` + `skills-lock.json` — third-party skills vendored into the repo; the lockfile records the source and hash of each skill installed through it (`pen-design/` is vendored without a lock entry).
- `.dsh/skills/autopilot/SKILL.md` — the task-list autopilot for DeepSeek Harness: the unattended form of "Working a task". `.dsh/README.md` maps the directory. The old pi runner keeps its own copy at `.pi/skills/autopilot/SKILL.md`.
- `.claude/skills/pencil-task/` — `/pencil-task`, the Claude Code skill for the planning design tasks 044–050: one task in `design.pen` with the Owner, Part by Part, each Part gated by the Owner's review. Its session is the one R14 exception (044 rule 1); each task branches from the previous task's branch while that one waits in `review` (`docs/tasks/README.md`, phase 8).
- `.claude/agents/` — the Claude Code task agents. `task-orchestrator` runs a task list (`claude --agent task-orchestrator`) with its selector `.claude/scripts/next-task.mjs`; `task-executor` (routine tasks) and `task-executor-complex` (complex tasks and repairs) share the preloaded contract `.claude/skills/task-execution/`; `test-runner` runs the gate, `task-reviewer` reviews a branch, `code-scout` searches code and docs, `design-reader` reads frames (R14).
- `.dsh/skills/deploy-vps/` — the VPS update skill and `scripts/update-vps.sh`: gate, SPA + linux/amd64 build from one version string, pre-update backup, binary swap under systemd, health check and rollback. The host and credentials stay out of the repo (`.tmp/vps_access.txt` is gitignored).

## Project status

v1 is built: tasks 001–031 and 035–042 in `docs/tasks/` are `done` and merged into `main`. Open tasks and their status live only in `docs/tasks/README.md`; this file does not repeat them. Commands come from `Taskfile.yml`: `go tool task --list` shows them, and `go tool task verify` is the gate for every task.

## Working a task

1. Pick the first task in `docs/tasks/README.md` with status `todo` whose dependencies are all `done`.
2. Create the branch `task/NNN-slug` from `main`; set the status to `in-progress`.
3. Read the task file, then every `P-n`, `A-n`, ADR, schema section, operation and design frame it cites. A design frame is read through the read-only design reader; the frame spec reaches the worker as text (in the autopilot, `.dsh/.state/design/<task>.md`). Never open any `docs/design/*.pen`, `design.pen` included (R14; the one exception is a `/pencil-task` session). `brief.md` and the `README.md` frame table are text and are yours to read; a route that cannot take image content must not read a `*.png`.
4. Implement exactly the task's In scope; leave Out of scope untouched.
5. Run the task's Verify commands until all pass.
6. Append a `## Report` to the task file: what changed, Decisions (see Ambiguity), deviations, follow-ups, the oracle behind every acceptance criterion, screenshots for visual criteria.
7. Commit with Conventional Commits plus the task id: `feat(board): reorder columns [task-012]`. Set the status to `review`. The Owner merges; leave merging, rebasing and pushing to the Owner.

A task file with a `## Parts` section is worked Part by Part, in order, on the same branch: steps 4–5 and one commit per Part (`[task-012 part A]`); the Report and the status `review` come after the last Part.

A task is done when the global Definition of Done and the task's own criteria both hold.

## Autopilot

Runner rule: **DeepSeek Harness is the primary autopilot; the pi loop under `.pi/` is legacy and the two loops must never run against the same checkout at the same time** — both create `task/NNN` refs and write the task index. DeepSeek Harness runs the loop as `/autopilot [count] [lanes=K]` (or the `autopilot` skill): a bare number is the number of tasks to complete before it stops, `lanes=K` (1–3) sets parallel lanes, and no number means "run until a stop condition". It picks eligible tasks, prepares one managed git worktree per lane, implements each task with a worker, runs `go tool task verify` itself as the gate, has a read-only reviewer on `opencode-go/qwen3.8-flash` review the branch, allows one repair round, and continues. The rules above do not change: the loop stops at status `review`, and merging, rebasing and pushing stay with the Owner. A dependency counts as satisfied when its status is `done` or its `task/NNN-slug` branch exists, so finished branches stack while they wait for the merge. Read `.dsh/skills/autopilot/SKILL.md` before running or changing the loop; `.dsh/README.md` maps the configuration. The pi runner keeps its own copy with lane-only semantics at `.pi/skills/autopilot/SKILL.md`.

## Claude Code runner

`claude --agent task-orchestrator` (main thread only) runs a list of tasks with the agents in `.claude/agents/` and the selector `.claude/scripts/next-task.mjs`; worktrees live in `.claude/worktrees/<task>`, state in `.claude/state/`. It stops every task at status `review`; merging, rebasing, pushing and `done` stay with the Owner. A dependency counts as satisfied when it is `done`, or when its branch says `review` and no parked or unfinished lane of the orchestrator holds it. Every runner creates `task/NNN` refs and writes the task index, so start it only while no other runner works this checkout. Read `.claude/agents/task-orchestrator.md` before running or changing it.

## Definition of Done

- `go tool task verify` passes (from task 001 on).
- Every acceptance criterion is proven by an oracle independent of the implementation session: the generated validator and `api/openapi.yaml`, the schema of `docs/spec/data-model.md`, the derived values of `docs/spec/seed.md`, a design frame, the reviewer on a different model, or the Owner. The Report names the oracle of every criterion.
- A test written together with the code is regression proof, not acceptance proof. Write it where it pins behavior, an edge case or a data mapping; it never stands in for the oracle.
- A visual criterion is proven by a screenshot named in the Report. Screenshots stay git-ignored (`docs/tasks/NNN-screens/`; 032: `web/e2e/__screens__/`): they live in the task's checkout until the Owner's review, and `design.pen` stays the lasting reference.
- Generated code is regenerated, not hand-edited (`internal/apigen`, `internal/db/store/*.sql.go`, `web/src/api/gen`).
- UI text lives only in `web/src/i18n/ru.ts`.
- Dependencies match architecture A-2 or the task file, at the exact pinned version.
- The Report is written and the status is `review`.

## Ambiguity

Stop and ask when a gap or conflict touches the API contract, the database schema, deleting data, UI copy, task scope, a dependency or version, or when two documents disagree. To ask: write `docs/tasks/NNN-slug.questions.md` (each question with the options you see and your recommendation), set the status to `blocked`, commit only that file.

For any other gap (internal names, file split, helper shape), choose the most conservative option consistent with the specs and record it under Decisions in the Report.

Budget: one commit holds at most about 15 hand-written files and 500 hand-written lines (generated code and lockfiles excluded). A larger task is already split into `## Parts` by its task file; work them without asking. Stop and propose a split only when the work needs more than 3 hand-written files beyond the task's Files table.

## Environment notes

- Agent runners: DeepSeek Harness is the primary one; it discovers the project skill from `.dsh/skills/`. The old pi setup under `.pi/` is kept for reference. Autopilot worktrees live in `.worktrees/<task>` and its run state in `.dsh/.state/`; both are gitignored.
- Claude Code reads `.claude/agents/` and `.claude/skills/`; the task-orchestrator keeps worktrees in `.claude/worktrees/<task>` and state in `.claude/state/`, both gitignored.
- Dev machine: Windows 11, PowerShell and Git Bash. Run every command through `go tool task`; it behaves the same in both shells. `make` is not installed.
- Local Go is 1.24; `GOTOOLCHAIN=auto` downloads go1.27.2 on first use (network needed once). Node 24 for `web/` (`web/.node-version`); the web tasks call npm, not pnpm.
- No C compiler: CGO stays off, so `go test -race` cannot run locally — use a container (`docker` is installed); the repo has no CI.
- Close every DB handle, file and server before a test ends (`t.Cleanup` or `defer`); Windows cannot delete open files.
- `.gitattributes` enforces LF; the machine has `core.autocrlf=true`.
- The app must work over plain HTTP on a LAN address (ADR 0005): use only APIs available in non-secure browser contexts.
