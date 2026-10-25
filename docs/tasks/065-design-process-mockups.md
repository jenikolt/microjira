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

## Report

### What changed

- Part A (`533e28c`, plus the Owner's change request in `8bd575c`):
  - AGENTS.md: `web/mockups/` added to "Where things are". Step 3 reads a frame from the registry and its planned overrides. R14 is now an archive rule, and the design reader is retired (the `.pi/` copy is legacy and unchanged). `/design-mockup-task` is named. The DoD oracle is now "a mockup frame approved by the Owner at a commit", and the recorded fixtures are listed with the generated trees.
  - brief: the intro, the R14 convention and the §13 notes changed. "Mockup order" replaces the Pencil order, and a design-only row is a registry entry with `element`. §14 is now "Mockup app and hand-back" with the 12 "Mockup session rules". On the Owner's request, the map of the old Pencil rules was removed from §14.
  - design README: the source is the mockup app; the `.pen` files are an archive; §1 has a note on the Files column; §2 is the theme reference (the column `Name`); §3 marks deviations 2, 3, 6, 8, 12 and 13 as history (ADR 0008).
  - tasks README: phase 8 is rewritten, and the Pencil note under "Before task 001" is marked as history.
- Part B (`82f9b99`):
  - Claude Code:
    - `.claude/skills/pencil-task/` is now `.claude/skills/design-mockup-task/` (`git mv`), with a rewritten `SKILL.md` on brief §14. The fingerprint helpers and `.claude/agents/design-reader.md` are deleted.
    - The orchestrator has no design stage. A UI lane's brief carries `Frames`: brief §13 IDs, each with its registry file. `task-execution`, `task-reviewer` and `code-scout` read frames as text from the mockup app.
    - `next-task.mjs` lists Owner tasks under `owner` and never offers them. A legacy ledger stage `design` resumes at `implement`.
  - DeepSeek Harness: no design stage, no `designReader` route, and `agents/design-reader.md` is deleted. Its selector has the same `owner` class, and `self-test.mjs` checks it. `.dsh/README.md` is updated.
- Part C (this commit):
  - 045–050 are rewritten for the mockup app:
    - Dependencies name `/design-mockup-task`.
    - Files name planned overrides, registry entries and planned data.
    - Steps cite the brief §14 rules.
    - Verify is `go tool task verify` and `go tool task mockups:shots`.
    - Out of scope has no file under `web/src/`.
    - The status notes are removed.
  - The items of the old 044 are distributed (table below).
  - The rows of 045–050 in `docs/tasks/README.md` follow the files.

### Items of the old 044 (`git show ea4557d:docs/tasks/044-plan-design-components.md`)

| Old 044 item | Now |
|---|---|
| Canvas rows for the new IDs | not needed: the registry order is checked against README §1 (`registry.test.ts`, brief §14 rule 6) |
| «Components / light» and «Components / dark» sheets | not needed: no component sheets (brief §14, build order 2) |
| Sidebar item «План» | 047 Part A (AC-9) |
| Sidebar item «Статистика» | 049 Part B (AC-7) |
| Card Tag row: Tag chips and «+N» | 046 Part A |
| Card Importance icon, chosen with the Owner; brief §5 and 7.3 name it | 046 Part A (AC-8) |
| Card Recurrence icon `repeat` | 048 Part B |
| Pool icon in the Column header and the mobile tab | 047 Part B |
| Task modal rows «Важность», «Теги» | 046 Part B |
| Task modal row «План» | 047 Part B (AC-10) |
| Task modal row «Повтор» | 048 Part B (AC-6) |
| Day plan parts of 10.7: day header with the capacity bar, desktop row, warning row, Completed row, mobile row | 047 Part A |
| Plan draft group bar (blue-light) and the reason chip with its overdue form | 049 Part A |
| Conflicts group bar (orange-light) | 050 |
| Bot button item of «Кнопки в напоминаниях» | 048 Part A |
| Tag row of «Теги» in Settings | 046 Part B |
| Chart variables `--mj-chart-*` (brief 3.2), in a planned theme override | 049 Part B (AC-8) |
| Statistics block, chart, legend, tooltip (10.8) | 049 Part B |
| `SegmentedControl`, `TagsInput`, `MultiSelect`, `NumberInput`, `Radio`, `Chip` | not needed: stock Mantine |

### Decisions

- An Owner task is recognized by its `## Dependencies` section. The section names `/design-mockup-task`, or it mentions the task-orchestrator (DeepSeek: also the autopilot). A Files table that names a `docs/design/*.pen` also counts. Both selectors list such a task under `owner` and never offer it.
- The Task modal rows of 50 follow the distribution: 046 adds «Важность» and «Теги», 047 adds «План», 048 adds «Повтор», all through the one Task modal override (brief §14 rule 3). So 046 AC-4 now names two rows, and 047 AC-10 and 048 AC-6 are new.
- Four acceptance criteria of the old 044 move with their items: 046 AC-8 (Importance icon), 047 AC-9 and 049 AC-7 (sidebar items), and 049 AC-8 (chart variables).
- Some acceptance criteria changed only their medium. "The saved `design.pen` exports frame N headless" became "the registry has N with its §13 variants and `mockups:shots` writes its PNGs".
- The commit messages of 045–050 now use `feat(mockups):`, because each Part commits code (overrides and registry entries).
- 045 is now the first group of the planning design. Its Context and Goal say so.
- The orchestrator brief field `Design spec` is now `Frames`. The selector finds the registry file of each frame with `git grep "id: '"` on `main`.

### Deviations

- Part A:
  - The AGENTS.md DoD line on `ru.ts` also says that pending strings of a planned frame live in a planned override of it (ADR 0008).
  - On the Owner's change request, the old Pencil rule map and the history text were removed (`8bd575c`).
- Part B:
  - 17 hand-written files instead of about 13.
  - `task-executor.md` and `task-executor-complex.md` are outside the Files table. Their oracle text "a design frame spec" became "a mockup frame approved by the Owner at a commit".
  - The DeepSeek selector also has the `owner` class (the brief named only the Claude selector), because AGENTS.md says 045–050 never run in the autopilot. The Owner accepted it.
  - git records the skill as delete + add, not as a rename, because `SKILL.md` was rewritten.
- Part C: none.

### Follow-ups

- `.agents/skills/pen-design/` (a vendored Pencil skill) is still in the repo: removing it is for the Owner.
- `.pi/` still has its design reader (legacy, unchanged by scope).
- Brief sections outside the intro, §13 and §14 still name Pencil limits as reasons, for example "Pencil has no dashed stroke" in §2, 10.7 and 10.8. The values stay valid.
- 049: `@mantine/charts` and `recharts` have no A-2 pin (brief 12.3). 049 asks the Owner before its Part B.
- The orchestrator ledger on the main checkout holds 065 at the old stage `design`. The new selector reads it as `implement`, and lists 065 under `owner`.

### Acceptance criteria

| ID | Oracle | Evidence |
|---|---|---|
| AC-1 | grep output | `grep -rn "design reader\|design-reader\|pencil-task" AGENTS.md docs/design docs/tasks/README.md` (`.pen`, `.pen.bak` and `.png` excluded) finds 2 lines, both marked ADR 0008: `AGENTS.md:29` ("The design reader is retired (ADR 0008)") and `docs/tasks/README.md:80` (the 065 summary). |
| AC-2 | the Owner | The Owner reviewed brief §14 after Part A. After the change request (`8bd575c`), the Owner approved Part A and §14 on 2026-10-25. |
| AC-3 | grep output; `self-test.mjs` | `git grep -n -i -E "design.?reader\|designReader\|design stage\|design spec\|designSpec\|\.state/design\|fingerprint\|mcp__pencil__\|get_app_state\|pen interactive\|pencil-task" -- .claude .dsh` finds one line: `task-orchestrator.md:55`, which reads an old ledger stage `design` as `implement`. Every `.pen` hit under `.claude/` and `.dsh/` is a ban, a search exclusion or the selector hold-back. `node .dsh/skills/autopilot/self-test.mjs`: 10/10 PASS. |
| AC-4 | the Owner | The Owner accepted Part B and its choices on 2026-10-25. |
| AC-5 | the table above; the Owner | Every item of the old 044 In scope and Steps is in exactly one of 046–050, or named as not needed. The Owner reviews the table at this commit. |
| AC-6 | `git diff` of 045–050; the Owner | `git diff --stat main -- docs/tasks/045…050`: 6 files, 155 insertions, 141 deletions. `grep -E "design\.pen\|pencil\|pen interactive\|hash-object\|044 rule\|Export\("` in 045–050 finds nothing. Frame IDs per file are unchanged, except that 047 and 048 add 50 for their rows. AC counts (old → new): 045 5→5, 046 7→8, 047 8→10, 048 5→6, 049 6→8, 050 6→6; the changes are listed under Decisions. |

Verify, last run: `go tool task verify` passed, `node .dsh/skills/autopilot/self-test.mjs` passed, and `node .claude/scripts/next-task.mjs` exits 0. The selector output has no `pencil` key. 045–050 and 065 are under `owner`, and 045 carries `waitingOn` 063, 064 and 065. The DeepSeek selector run on this branch lists 045–050 as "worked with the Owner: /design-mockup-task".
