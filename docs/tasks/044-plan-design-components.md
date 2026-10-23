# 044 — Planning design: canvas rows and shared components

## Context

The planning session of 2026-10-23 added phases A, R, B, C1, T, P, C2, E and D (product.md P-1): auto-archive, Postpone from the web, Tags and Importance, the Day plan, Telegram capture and buttons, Recurrence, the Plan draft, Statistics and the Cycle. The documents are written (commit «docs: plan phases A–D»): CONTEXT.md, product.md P-23 to P-29 and the phase-marked changes, seed.md "Planning data", brief §5–§13, ADR 0006 and 0007. `design.pen` does not show any of it yet.

Tasks 044–050 draw it in Pencil, in the order of the planning decision Q31 (brief §13, "Pencil order"): first the shared components (this task), then the frames phase by phase (045–050), with an Owner review after each Part. The Owner decided on 2026-10-23 that this work is done through these task files.

This task changes no frame content: it opens the canvas rows for the new frames and builds every shared component the later tasks reuse, so that a component edit never has to happen after frames use it.

## Goal

The «Components / light» and «Components / dark» sheets hold every shared component of brief §13 "Pencil order", the sidebar shows «План» and «Статистика» on every frame, and the canvas has an empty row for every new frame ID.

## Dependencies

- The planning documents and the `/pencil-task` skill are on `main`. Check: `git show main:docs/design/brief.md | grep -c "14-plan-today"` prints a number above 0, and `git cat-file -e main:.claude/skills/pencil-task/fingerprint-disk.sh` exits 0.
- None of the tasks in the index.
- Needs the Pencil session of "Pencil session rules" below: work it with `/pencil-task` and the Owner, not in the DeepSeek autopilot or the pi loop.

## Pencil session rules (044–050)

Tasks 045–050 cite these rules; they hold for every Part.

1. Runner: the Claude Code skill `/pencil-task` (`.claude/skills/pencil-task/`), with the Owner in the session and the Owner's Pencil app open on this checkout's `docs/design/design.pen`. This session is the one exception to R14: it edits `design.pen` only through the Pencil MCP tools, reads it with the headless `pen` CLI (no `save()`) and copies it with `cp` (rule 4). Every `execute` passes the `filePath` that `get_app_state` showed for this checkout at skill step 2.5 (for the main checkout `/D:/repos/microjira/docs/design/design.pen`). `design_old.pen` and the Owner's working files stay closed. Run the shell lines of these rules and of Verify with the Bash tool (Git Bash) from the repo root.
2. Start check, before the first edit of each Part and after every reopen of the file. The reference blob is `git rev-parse HEAD:docs/design/design.pen`, or after a rule 4 save the blob of that backup:
   - (a) the disk equals the reference: `git hash-object docs/design/design.pen`;
   - (b) the editor equals the disk: the skill's `fingerprint.js` run through MCP `execute` prints the same `fingerprint` line as `sh .claude/skills/pencil-task/fingerprint-disk.sh`, which reads the saved file. Exit 2 of the script means the check did not run (tool error): show its output to the Owner and drop nothing. A (b) that fails right after a fresh open from disk is a tool mismatch, not unsaved work: stop and show both lines.
   A failed (a) means saved edits the reference lacks; a failed (b) means unsaved edits or a stale editor. Stop and let the Owner choose. Keep is allowed only for edits of this task: for (b), the `design.pen` tab shows its unsaved mark; `TakeScreenshot` the frames that differ for the Owner, then continue the Part from them. An editor that differs from the disk without an unsaved mark is stale (opened before a checkout): always drop it. To drop: the Owner closes the file without saving; then `git restore docs/design/design.pen` (only when (a) failed); then the Owner opens it again from disk, and the check runs again.
3. Pencil MCP reads and writes the open editor, not the disk. At the end of each Part the Owner saves (Ctrl+S). The save holds when the blob differs from the Part's start blob and check 2(b) passes again: `fingerprint.js` hashes every property of every node and every variable, so the disk then holds the approved editor state. Make no edit after that check; a change request after it reopens the review (rule 10).
4. Components: never re-parent a node inside a reusable component (`Move` to another parent): every instance loses its overrides of the moved nodes (incident of 2026-10-13), and Undo does not bring them back. `Replace` of a component child gives new ids and does the same. Change a component with `Update` (properties, `enabled`) and `Insert`. `Insert` appends at the end of the parent; to place a new part elsewhere, call `Move(newId, undefined, index)` in the same `execute`, right after its `Insert` and before any instance overrides it. This reorder of a node inserted a moment ago is the only `Move` inside a component; check it with screenshots of two frames that use the component, before and after. A new part that most instances do not show goes in with `enabled: false`; the instances that show it enable it through an override. Before a structural component edit with unsaved work earlier in the Part: the Owner saves, check 2(b) passes, and you copy the file to `.dsh/.state/design/NNN-part-X-step-N.pen` (`mkdir -p` first; `cp`, no reading) and say its blob in the chat: it is the reference of rule 2 from now on. To restore: the Owner closes the file without saving; you copy the backup back; the Owner opens it again from disk; rule 2 runs.
5. Root frames are repositioned with `Update(id, {x, y})`: they are not inside a component. `Move` changes the parent or the order, not the place on the canvas.
6. A new or changed root frame gets `placeholder: true` while you draw it and loses it as soon as it is drawn, before the review of rule 10. A change request may set it again.
7. Names and canvas: frame `<ID> <D|M> <light|dark>` (brief §13). One row per ID in §13 order; the columns are D light, D dark, M light, M dark, at the x of the existing four-variant rows (read them from row 50 with `Get`). At least 200 px between a frame and the next row.
8. Content comes only from brief.md, product.md and seed.md (brief §14 rules), at the seed `now` Wed 2026-10-14 11:00 Europe/Moscow. A value the brief lacks: choose the most conservative one, draw it, record it with its reason in README §3 "Deviations", and tell the Owner. A string that is in neither product.md nor brief §12.2 is not drawn; ask the Owner.
9. Variants: only those of the §13 Variants column. A dark variant uses the same components with the dark variables.
10. Review: at the end of each Part, check every new or changed frame variant (and, in this task, the component sheets) yourself with `TakeScreenshot` against its brief §13 row and the seed values. Then `Export` them as PNG into the absolute folder `<repo>/docs/tasks/NNN-screens/part-<X>/` (`<repo>` = `git rev-parse --show-toplevel`, for example `D:/repos/microjira`, never the `/D:/…` form of `get_app_state`; 050: `<repo>/docs/tasks/050-screens/`), which git ignores. `Export` names each file `<nodeId>.png`: give the Owner each frame name with its absolute file path; the Owner may also look at the frames in the open Pencil app. Change what the Owner asks and export again; the Part ends with the Owner's explicit approval. No PNG goes into the repo.
11. After the approval:
    - brief: remove the **pending** marks of the values and strings that the Part's phases own and that the Owner approved (sections 5 to 10, rows of 12.1 and 12.2 with those phase marks; a mark inside a section whose heading carries the phase counts too). Under 12.2 add one line «Approved by the Owner on <date> (task NNN part X): …», as the Q37 line (050: «(task 050)»). A value the Owner changed goes into the brief with the change.
    - README: §1 gets a row for every new frame and updated Files, Components and Icons for every changed one (brief §14 format); §2 gets every new Pencil variable; §3 gets the deviations.
12. Commit per Part: `design.pen`, `docs/design/README.md`, `docs/design/brief.md` and any other file the task names for that Part (049 Part A: product.md). The first Part also carries the index status `in-progress`; the last Part carries the task file with its Report and the index status `review`. The commit body records the Part's Report facts: `Start blob:`, `End blob:`, `Approved by the Owner:` (date), `Decisions:` and `PNG:` (the paths). Message `docs(design): <what> [task-NNN part X]`; 050, which has one Part, uses `[task-050]`.

## In scope

- Part A — canvas, shell, Board and Task modal components.
- Part B — page components and the chart variables.

## Out of scope

- Any frame content beyond the sidebar items: Tag rows, icons and new rows appear on frames in 045–050.
- Anything under `web/`, `api/`, `internal/`; product.md, seed.md, data-model.md.
- `design_old.pen` and the Owner's working `.pen` files.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/design.pen` | modify | canvas rows, components, variables |
| `docs/design/README.md` | modify | §1 canvas line if the layout note changes, §2 chart variables, §3 deviations |
| `docs/design/brief.md` | modify | the Importance icon choice (§5, 7.3); approved marks (rule 11) |
| `docs/tasks/044-plan-design-components.md` | modify | Report |
| `docs/tasks/README.md` | modify | status |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — canvas, shell, Board, Task modal | 1–6 | AC-1–AC-5 | 3 (+ `design.pen`) |
| B — page components, chart variables | 7–11 | AC-6–AC-8 | 4 (+ `design.pen`) |

Commits: `docs(design): canvas rows and shell, Card and Task modal components for planning [task-044 part A]`, `docs(design): Day plan, Telegram and Statistics components [task-044 part B]`.

## Steps

1. Run the start check (rule 2). Read the root frames with `Get` (names, x, y, height) and the components of both sheets. At the time of writing (2026-10-23) the main components were: Sidebar `AtsOB`, NavItem `JwRYD`, Card `N4cpbW`, ColumnHeader `YYM1q`, MenuItem `yD0ku`, MenuDropdown `J4c22`, Button/filled `V6yKOY`; check them, the ids may have changed.
2. Canvas: open one empty row for each new ID of brief §13, in §13 order: 14–19 after 13, 34–36 after 33, 45–48 after 41, 72–73 after 71, 82–85 after 81. Shift the later root frames down with `Update(id, {y})` (rule 5); the component sheets and the Motion sheet stay where they are. Keep the 200 px gap of rule 7; the 80 row grows in 045–050, so leave room under it.
3. Sidebar (brief 6.1, P-19): insert the NavItems «План» (calendar-days) after «Сроки» and «Статистика» (chart-column) after «Журнал времени», no Badge. Check every frame that shows the sidebar or the mobile Drawer: 10–13, 20–33, 40, 41, 60, 61, 70, 71, 80, 90–94 and the Task modal frames over a Board. A frame whose sidebar is not an instance gets the two items by hand. The active state for 14 and 72 comes with those frames.
4. Card (brief 7.3, 12.1 #17), every new part `enabled: false` (rule 4):
   - the Importance icon before meta item 1 (12 px, text color); pick the icon with the Owner (chevrons-up is the proposal of brief §5) and write the choice into brief §5 and 7.3;
   - the Recurrence icon `repeat` 12 between meta items 4 and 5;
   - the Tag row under the meta row: Tag chips (18 px pill, padding 0 6, 11/16) and the «+N» chip, up to 3 + «+N».
   Check that no existing Board frame changes (rule 4): screenshot 20 and 39 before and after.
5. Column header and mobile tab (7.2, 7.6): the Pool icon `inbox` 14 dimmed in the place of the Final icon, `enabled: false`.
6. Task modal rows (8.1): «Повтор», «План», «Важность», «Теги» as row components in the style of the existing «Срок» row (Button rows with repeat 16 and calendar-days 16; `SegmentedControl` xs full width; `TagsInput` with the Pill override of 3.1). Inputs not yet on the sheets: `SegmentedControl` (xs, sm), `TagsInput`, `MultiSelect`, `NumberInput`, `Radio` (vertical group), `Chip` multiple (weekday chips), light and dark. Show the sheets to the Owner (rule 10), then do rule 11 and commit Part A.
7. Start check (rule 2). Variables: `--mj-chart-1` … `--mj-chart-6`, `--mj-chart-other`, `--mj-chart-none` with the light and dark values of brief 3.2.
8. Group header bars (10.7): the existing neutral bar plus the light-variant fills `--mantine-color-blue-light` (Plan draft, sparkles 14 primary) and `--mantine-color-orange-light` (Conflicts, triangle-alert 14).
9. Day plan parts (10.7): the day header with Tag chips and the capacity bar (`Progress.Root`) and «3 ч 30 мин из 4 ч»; the desktop row (40 px) and the row with a warning line (56 px); the Completed row; the mobile two-line row; the reason chip (Tag chip shape on `--mantine-color-blue-light`) and its overdue form.
10. Settings parts (10.5): the bot button item of «Кнопки в напоминаниях» (label with arrow-left, arrow-right and x ActionIcons, 14 dimmed) and the Tag row of «Теги» (name, details, trash).
11. Statistics parts (10.8, brief §2 Statistics block glass): the block with its title row and `Switch` «По проектам»; a stacked bar chart (bars at most 24 px wide, top radius 4, horizontal grid lines only, solid 1 px `--mj-border`, axis ticks 11/16 dimmed); the legend; the tooltip. Show the sheets (rule 10), rule 11, write the Report, commit Part B, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Every new ID of brief §13 (14–19, 34–36, 45–48, 72–73, 82–85) has an empty row in §13 order; no two root frames overlap. | root frame list (`Get`: name, x, y, height) pasted into the Report |
| AC-2 | Every frame with the sidebar or the Drawer shows «Сроки», «План», «Журнал времени», «Статистика» in the 6.1 order. | the Owner, from screenshots of 10, 21 M/L, 80 D/D and 94 |
| AC-3 | The Card, Column header and mobile tab have the new parts, disabled; frames 20 and 39 look the same as before. | the Owner, from before/after screenshots |
| AC-4 | Both component sheets hold the Part A components of brief §13 "Pencil order", light and dark. | the Owner, from sheet screenshots |
| AC-5 | The Importance icon is chosen and brief §5 and 7.3 name it without **pending**. | the Owner |
| AC-6 | The chart variables equal brief 3.2, light and dark; README §2 lists them. | `GetVariables()` output in the Report |
| AC-7 | Both component sheets hold the Part B components. | the Owner, from sheet screenshots |
| AC-8 | `design.pen` on disk holds the work: its blob differs from the start blob, and a headless export of the light component sheet succeeds. | Verify commands |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen
printf '%s\n' "execute({ input: 'Export([\"<sheet node id>\"], \"png\", \".dsh/.state/design/044\", {scale:1})' })" "exit()" | pen interactive --out .dsh/.state/design/044/scratch.pen --in docs/design/design.pen
```

Without `save()` the `--out` file is never written and `design.pen` stays untouched.

## Definition of Done

Global DoD in AGENTS.md. No code, no generated file, no dependency. Every acceptance criterion names its oracle in the Report; the screenshots stay out of the repo (rule 10).

## Notes for the worker

- The task is worked with the Owner present; each Part ends with the Owner's approval, so "stop and ask" questions go to the Owner in the session, not to a `questions.md` file.
- Read brief §2 (glass surfaces), §3 (tokens), §5 (icons), §6.1, §7.2, §7.3, §7.6, §8.1, §10.5, §10.7, §10.8 and §11 "Planned rows" before you draw.
- The Pencil Lucide set may lack an icon of brief §5 (as `clock`, README deviation 2): use the nearest one and record it in README §3.
