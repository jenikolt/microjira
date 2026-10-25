# 065 — The design process on mockups: documents, agents and tasks 045–050

## Context

ADR 0008 replaces the Pencil frames with the mockup app of 044. The documents, the agents and the planning design tasks still describe the Pencil process. AGENTS.md has R14 and the design reader. brief §13 and §14 have the Pencil order and the Pencil hand-back. `docs/design/README.md` names `design.pen` as the source. The Claude Code and DeepSeek runners have a design stage that reads `.pen` files. `/pencil-task` and the "Pencil session rules" are in the old 044, which 044 now replaces. Tasks 045–050 draw in `design.pen` and cite those rules. This task moves all of it to the mockup app, so that 045–050 can start.

The old 044 (planning design: canvas rows and shared components) built the shared components first, because a Pencil component edit after frames use it loses instance overrides. Code has no such risk, so its items move into the phase tasks that first show them (Part C).

## Goal

No live document, agent or task sends a worker to a `.pen` file. 045–050 draw their frames as planned overrides in the mockup app, and the Owner reviews them in the gallery.

## Dependencies

- 044 (the mockup app, its paths and commands).
- Worked in Claude Code with the Owner: Part B changes the runners themselves, so neither the task-orchestrator nor the DeepSeek autopilot runs this task.

## In scope

- Part A — documents:
  - AGENTS.md: "Where things are" (`docs/design/`: the brief, the frame table and the `.pen` archive; `web/mockups/`: the frames; no design reader), "Working a task" step 3 (a frame is read from the registry and its planned overrides; a picture comes from `mockups:shots`), the Definition of Done (the oracle "a design frame" becomes "a mockup frame approved by the Owner at a commit"; the recorded fixtures join the generated trees), R14 as an archive rule: no session opens a `.pen` file.
  - brief.md: the intro (readers and marks), the R14 convention, §13 (notes above the table: the mockup order replaces the Pencil order; "design-only" rows are registry entries with their own element), §14 rewritten as "Mockup app and hand-back", with the "Mockup session rules" that 045–050 cite: start check (`git status` clean, the gallery runs), planned overrides only under `web/mockups/planned/`, content only from brief, product.md and seed.md at the seed `now` (the old rule 8), variants only of the §13 Variants column, review in the gallery with screenshots of every new or changed variant, the approval marks (the old rule 11), one commit per Part with the Owner's approval date in the body.
  - `docs/design/README.md`: the header (source = the mockup app; `design.pen`, `design_old.pen` and the Owner's working files are history), §1 (the Files column lists the variants a frame has; the row of a frame stays where it is), §2 (the table becomes the theme reference: the Pencil column is renamed and kept as a name), §3 (Pencil-only deviations 2, 3, 6, 8, 12 and 13 are marked as history with ADR 0008; each keeps its number).
  - `docs/tasks/README.md`: phase 8 text; the note "Run the Pencil design session" under "Before task 001" becomes history.
- Part B — agents and runners:
  - Claude Code: rename `.claude/skills/pencil-task/` to `.claude/skills/design-mockup-task/` (`git mv`, so its history stays) and rewrite its `SKILL.md`; delete its `fingerprint.js`, `fingerprint-disk.sh` and `.claude/agents/design-reader.md`. The skill keeps the order of work of the old `/pencil-task` (pick the task, branch, find the Part, draw, review gate, approval, documents, Verify, commit, close) without the editor and blob checks. Remove the design stage from `task-orchestrator.md` and `.claude/scripts/next-task.mjs`: a UI task's brief names the registry entries and planned overrides of its frames instead of a design spec. Update `task-execution`, `task-reviewer` and `code-scout`.
  - DeepSeek Harness: remove the design stage from `.dsh/skills/autopilot/` (`SKILL.md`, `lane-workflow.mjs`, `agents/design-reader.md`, `agents/worker.md`, `agents/reviewer.md`, `self-test.mjs`) and update `.dsh/README.md`. `self-test.mjs` passes.
  - `.pi/` is legacy: AGENTS.md says that its design reader is retired; its files stay unchanged.
- Part C — tasks 045–050:
  - each task keeps its frames, its Parts and its acceptance criteria. It changes its medium: Dependencies (063, 064, 065 for 045; the previous phase task for the others), Files (planned overrides, registry entries and planned fixtures under `web/mockups/planned/`; brief and README as before), Steps (the brief §14 session rules), Verify (`go tool task verify`, `go tool task mockups:shots`), Out of scope (no file under `web/src/`), and the status note at the top is removed;
  - the items of the old 044 go to the task whose phase first shows them: 046 (B) — the Card Tag row with Tag chips and «+N», the Importance icon on the Card (chosen with the Owner; brief §5 and 7.3 name it), the Task modal rows «Важность» and «Теги», the Settings Tag row of «Теги»; 047 (C1) — the sidebar item «План», the Pool icon in the Column header and the mobile tab, the Task modal row «План», the Day plan parts of 10.7 (day header with the capacity bar, the desktop and the warning row, the Completed row, the mobile row); 048 (T, P) — the bot button item of «Кнопки в напоминаниях», the Recurrence icon on the Card, the Task modal row «Повтор»; 049 (C2, E) — the sidebar item «Статистика», the Plan draft group bar and the reason chip, the chart variables `--mj-chart-1` … `--mj-chart-6`, `--mj-chart-other`, `--mj-chart-none` of brief 3.2 in a planned theme override, the Statistics block, chart, legend and tooltip of 10.8; 050 (D) — the Conflicts group bar. Mantine inputs (`SegmentedControl`, `TagsInput`, `MultiSelect`, `NumberInput`, `Radio`, `Chip`) need no sheet: the frames use them stock;
  - every frame of the planning in brief §13 has a registry entry by the end of its task; a frame that one task adds and a later task changes (80, 29, 50) is changed through the same override.
  - `docs/tasks/README.md`: the rows of 045–050 (Depends on, summaries) follow the files.

## Out of scope

- `web/`, `api/`, `internal/`: no code changes.
- The `.pen` files (archive) and `.agents/skills/pen-design/` (a vendored skill: removing it is a follow-up for the Owner).
- product.md, seed.md, data-model.md, api-planned.md.

## Files

| Path | Action | Purpose |
|---|---|---|
| `AGENTS.md` | modify | Part A |
| `docs/design/brief.md`, `docs/design/README.md` | modify | Part A |
| `docs/tasks/README.md` | modify | Part A: phase 8; Part C: rows 045–050 |
| `.claude/skills/pencil-task/` → `.claude/skills/design-mockup-task/` | rename, rewrite `SKILL.md`, delete the fingerprint helpers | Part B |
| `.claude/agents/design-reader.md` | delete | Part B |
| `.claude/agents/task-orchestrator.md`, `task-reviewer.md`, `code-scout.md`, `.claude/skills/task-execution/SKILL.md`, `.claude/scripts/next-task.mjs` | modify | Part B |
| `.dsh/skills/autopilot/**`, `.dsh/README.md` | modify, delete `agents/design-reader.md` | Part B |
| `docs/tasks/045-…` to `docs/tasks/050-…` | modify | Part C |
| `docs/tasks/065-design-process-mockups.md` | modify | Report |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — documents | 1–2 | AC-1, AC-2 | 4 |
| B — agents and runners | 3–4 | AC-3, AC-4 | about 13 |
| C — tasks 045–050 | 5–6 | AC-5, AC-6 | 7 |

Commits: `docs: the design process on the mockup app [task-065 part A]`, `chore(agents): retire the design reader, /pencil-task becomes /design-mockup-task [task-065 part B]`, `docs(tasks): planning design tasks on the mockup app [task-065 part C]`.

## Steps

1. Read ADR 0008, the old 044 (`git show ea4557d:docs/tasks/044-plan-design-components.md`), 044, brief §13 and §14, `docs/design/README.md`, AGENTS.md.
2. Part A edits; show the new brief §14 to the Owner; commit Part A.
3. Part B edits; run `node .dsh/skills/autopilot/self-test.mjs` and `node .claude/scripts/next-task.mjs` (it lists 045 as blocked by its dependencies, and no task as "pencil").
4. Commit Part B.
5. Part C: rewrite 045–050; show the item distribution of the old 044 to the Owner.
6. Report, commit Part C, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `grep -rn "design reader\|design-reader\|pencil-task" AGENTS.md docs/design docs/tasks/README.md` finds only history lines (marked with ADR 0008). | grep output in the Report |
| AC-2 | brief §14 holds the "Mockup session rules"; every old Pencil rule is kept, adapted or named as dropped with its reason. | the Owner |
| AC-3 | No file under `.claude/` or `.dsh/` starts a design stage or opens a `.pen` file; the DeepSeek self-test passes. | grep output; `self-test.mjs` |
| AC-4 | `/design-mockup-task` names the order of work of the old `/pencil-task` without editor checks. | the Owner |
| AC-5 | Every item of the old 044 In scope is in exactly one of 046–050, or named as not needed (stock Mantine inputs, canvas rows). | the Report table; the Owner |
| AC-6 | 045–050 cite no `design.pen`, no Pencil rule and no `pen` command; their frames and acceptance criteria are those of the old files. | `git diff` of 045–050; the Owner |

## Verify

```
go tool task verify
node .dsh/skills/autopilot/self-test.mjs
node .claude/scripts/next-task.mjs
```

## Definition of Done

Global DoD in AGENTS.md. No code.

## Notes for the worker

- Done tasks (001–043) are history: they keep their Pencil text.
- `next-task.mjs` reads frame IDs from the `docs/design/README.md` table; keep the table format, so the frame IDs of a UI task still come through.
