# 036 — Adopt the glass design in the design documents

## Context

On 2026-10-22 the Owner drew a second visual direction in Pencil, «macOS glass», and made it the design source: `docs/design/design.pen` is now the glass design, and the flat v1 design is kept as `docs/design/design_old.pen`. `design_experiment2.pen` is the working copy the glass design was drawn in, byte-identical to `design.pen` on 2026-10-22. The glass file has the same frames as v1 (brief §13, same IDs and names) plus one new sheet, «Motion / macOS glass». The screens keep their layout and copy; the look changes:

- every surface is translucent glass over a wallpaper: `backdrop-filter: blur(30–40px) saturate(180%)` over a translucent token fill, a 1 px inner edge `glass-edge` and a soft `glass-shadow`;
- the wallpaper is a 3×3 mesh gradient of `wall.1`…`wall.9` behind the whole app;
- Apple system colors replace the Mantine palette (primary `#007AFF` / `#0A84FF`, red `#FF3B30`, orange `#FF9500`, green `#34C759`; the Project dots too, with their own dark values);
- radius scale 2/4/6/8/12 → 4/6/8/10/14; Cards radius 10 with two shadows; Columns radius 12; filter chips are pills (radius 14);
- the desktop sidebar floats: 8 px inset from the window edges, radius 14, blur 30, shadow; the header is transparent with a 1 px bottom border;
- Menus, Popovers and Modals: `dropdown-bg` / body fill, blur 40, shadow `0 24 60 glass-shadow`, radius 10–14;
- motion (the new sheet): `spring.snappy` (response 0.30 s, damping 0.86) for press, hover, Switch, Chip; `spring.smooth` (0.45 s, 1.0) for Modal, Drawer, Task modal; `ease.out` 180 ms `cubic-bezier(.2,.8,.2,1)` for Menu, Popover, Tooltip; `ease.inOut` 240 ms `cubic-bezier(.4,0,.2,1)` for Column reorder and layout shifts; `fade` 120 ms linear for the overlay dim and for every transform under `prefers-reduced-motion`. The sheet draws four sequences: Modal opens, Card drag, Menu pops, Hover & press.

This contradicts brief §2 («flat, minimal decoration», «No shadows on Cards, Columns, sidebar or header», «Mantine components look like stock Mantine»), §3 (tokens), §14 (rules) and the README token table. Tasks 037–042 build the glass UI; this task makes the documents say what they will be checked against. The design reader and every path in AGENTS.md, `.dsh/` and `.pi/` already name `design.pen`, so they keep working without a path change.

Owner decisions of 2026-10-22 (from the planning session):

- D1. `design.pen` is the glass design and the only design source. `design_old.pen` holds the flat v1 design as history. `design_experiment2.pen` and `design_experiment2.pre-mac.pen.bak` are the Owner's working files; this task does not touch or delete them.
- D2. Motion uses the `motion` library (real springs), a new pinned web dependency.
- D3. The macOS «traffic lights» in the sidebar top row are dropped: fake window controls on a web page mislead. The other window chrome of the frames (12 px outer radius, `window-stroke`) is mockup decoration too; the app has neither.

## Goal

Every document a UI worker reads — brief, design README, frame PNGs and the R14 rule — describes the glass design, so 037–042 have an oracle.

## Dependencies

- The Owner committed the glass `design.pen` and `design_old.pen`. Check: `git hash-object docs/design/design.pen` differs from `git hash-object docs/design/design_old.pen`, and `design_old.pen` equals the v1 blob `f22f7d2`.
- None of the tasks in the index. Planning only; no code changes.
- Needs a session with the Pencil app (Pencil MCP `execute` / `Export`) for the PNG export and for reading exact values: work it interactively with the Owner, not in the DeepSeek autopilot (its worker cannot open `.pen` files or PNGs).

## In scope

- Part A — rules and dependency: widen R14 from `design.pen` to every `docs/design/*.pen` (the folder now holds three `.pen` files); `.gitattributes` for every `.pen`; the README source line; add `motion` to A-2.
- Part B — brief and README: rewrite brief §2, §3, §6.1 (sidebar top row and frame), §7.2–7.3 (Column and Card surfaces), §14 rules, §15 notes; add a Motion section; update the README token table, canvas layout and deviations; re-export the 60 PNGs from `design.pen`.

## Out of scope

- Any change under `web/` (037–042).
- Editing a `.pen` file. If a frame is wrong, record it as a README deviation and tell the Owner; the Owner edits the design.
- Frame IDs, routes, states, copy and seed data: they do not change. A copy difference found in the glass frames is a deviation, not new copy.
- `design_old.pen`, `design_experiment2.pen`, the `.bak` file: not touched, not deleted (D1).
- The design reader recipes (`.dsh/skills/autopilot/agents/design-reader.md`, `.pi/agents/microjira-design-reader.md`): they already read `design.pen`. Change only a sentence that calls the design flat.

## Files

| Path | Action | Purpose |
|---|---|---|
| `AGENTS.md` | modify | step 3 and "Where things are": R14 covers every `docs/design/*.pen`; `design_old.pen` is the v1 history |
| `.dsh/skills/autopilot/agents/worker.md`, `reviewer.md`, `SKILL.md` | modify | the R14 rule names `docs/design/*.pen` |
| `.pi/agents/microjira-worker.md`, `.pi/workflows/task-lane.js` | modify | same for the legacy pi setup |
| `.gitattributes` | modify | `docs/design/*.pen text eol=lf` replaces the `design.pen` line |
| `docs/spec/architecture.md` | modify | A-2: `motion` row |
| `docs/design/brief.md` | modify | Part B sections |
| `docs/design/README.md` | modify | source line, canvas layout (+ Motion sheet), token table, deviations |
| `docs/design/screens/*.png` | regenerate | 60 files, same names, exported from `design.pen` |

Part A touches 8 hand-written files of small edits; Part B 2 hand-written files plus 60 exported PNGs.

## Contracts

### Design source and R14

- The design source for UI work is `docs/design/design.pen` (glass). `design_old.pen` is "flat v1, history"; the README says so in one line. The other `.pen` files are the Owner's working files.
- R14 reads: workers never open any `docs/design/*.pen`; the design reader reads `design.pen`.
- The frame naming stays `<ID> <D|M> <light|dark>`; the PNG names stay `screens/<ID>.<desktop|mobile>.<light|dark>.png`, so 032 and the A-15 screenshot spec keep working.

### Dependency (A-2)

- `motion` **13.5.1**, the last release of the 13 line (2026-10-02). The 14 line shipped 11 releases between 2026-10-02 and 2026-10-22 and has no release older than two weeks except 14.0.0. Peer range `react ^18 || ^19` covers React 19.3.0. The Owner confirms or changes this version before 041 starts.
- Usage rule for A-14: `motion` animates `transform` and `opacity` only; `backdrop-filter` stays static (60 fps on a LAN-served page, the sheet note). Prefer `LazyMotion` + `m` to keep the bundle small.

### Brief changes (Part B)

- §2 Style: replace "flat" with the glass rules — glass surfaces (sidebar, Card, Menu, Popover, Modal, Drawer, login panel, mobile header) = translucent fill + `backdrop-filter` + `glass-edge` + `glass-shadow`; Columns are a translucent fill without blur or shadow; the header is transparent; colors still show state only. Keep the density, drag-source and keyboard rules unchanged.
- §3.1 / §3.2: the values of the Pencil variables of `design.pen` (read them with `GetVariables()`): radius scale, the new and the changed `--mj-*` colors, `--mantine-color-body`, text, dimmed, bright, anchor, primary. New variables `--mj-glass-edge`, `--mj-glass-shadow`, `--mj-wall-1`…`--mj-wall-9`, `--mj-dot-<color>` (eight Project colors, light and dark). Decide in the brief how Mantine gets the Apple colors: a custom `colors.blue` (and red, orange, green when a Mantine component reads them, e.g. the red Badge) tuple whose primary shades equal the design values, plus the filled-hover values from `primary-hover`; "Palettes: Mantine defaults" goes away.
- A fallback rule: where `backdrop-filter` is not supported (`@supports not (backdrop-filter: blur(1px))`), glass surfaces use an opaque fill of the same hue. Plain HTTP is fine (ADR 0005): `backdrop-filter` needs no secure context.
- Wallpaper: CSS cannot draw a mesh gradient; the brief sets the approximation (layered `radial-gradient`s of `wall.1`…`wall.9` on a 3×3 grid, fixed to the viewport, on `body`).
- §6.1: the floating sidebar (8 px inset, radius 14, width 232 + 8 gutter so the main area still starts at 240), no traffic lights (D3), the transparent header.
- New section "Motion": the five tokens, the four sequences of the Motion sheet with their numbers, and the reduced-motion rule (every transform becomes a 120 ms crossfade).
- §14 rules: "custom styling exists only on the Board, Column and Card" becomes "glass styling on the surfaces of §2 through shared tokens and classes; Mantine component structure stays stock".
- Every value the frames show and the brief did not have before (Card shadows, Column radius 12, chip radius 14, Modal radius 14, …) gets into the brief or the README; the design reader can always fall back to the `.pen`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — rules and dependency | 1–4 | AC-1–AC-3 | 8 |
| B — brief, README, PNGs | 5–9 | AC-4–AC-7 | 2 (+60 PNGs) |

Commits: `docs(design): R14 covers every pen file; motion in A-2 [task-036 part A]`, `docs(design): glass theme brief, tokens and frames [task-036 part B]`.

## Steps

1. Check the dependency hashes (`design.pen` ≠ `design_old.pen`, `design_old.pen` = `f22f7d2`); stop and ask the Owner if not.
2. Widen the R14 rule in the Part A files; keep every other word of those files.
3. Run the autopilot self-test (`.dsh/skills/autopilot/self-test.mjs`, the command its header names); it checks that the worker role mentions `design.pen`, so keep that name in the rule text.
4. Update `.gitattributes`; add the `motion` row to A-2. Commit Part A.
5. In Pencil, read `GetVariables()`, the components (`Card`, `Sidebar`, `Header`, `MenuDropdown`, `MobileHeader`, `FilterChip`, `Button/*`) and the Motion sheet; write their values into brief §2, §3, §6.1, §7.2–7.3 and the new Motion section.
6. Update `docs/design/README.md`: source line (+ `design_old.pen` = v1 history), canvas layout (+ «Motion / macOS glass» at the right of the component sheets), token table, deviations (traffic lights dropped; window chrome is mockup only; mesh gradient approximation; the PNGs show `blur` only approximately).
7. Export the 60 frame variants listed in the README frame table at 2× and save them under their existing names (Pencil `Export` writes `<nodeId>.png`; rename by the frame name).
8. Check every frame of the table against its PNG name: 60 files, no extra, no missing.
9. Write the Report; commit Part B; status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | R14 in AGENTS.md, `.dsh/` and `.pi/` forbids workers every `docs/design/*.pen`; the README names `design.pen` as the source and `design_old.pen` as v1 history. | `rg "\.pen" AGENTS.md .dsh .pi docs/design/README.md`; reviewer on a different model |
| AC-2 | The autopilot self-test passes. | `self-test.mjs` |
| AC-3 | A-2 lists `motion` with an exact version. | a reader of the diff; the Owner confirms the version |
| AC-4 | Brief §3 and the README token table equal the variables of `design.pen`, light and dark. | Pencil `GetVariables()` output pasted into the Report |
| AC-5 | Brief §2 no longer says "no shadows" / "flat"; it states the glass rules, the fallback, the wallpaper and the dropped traffic lights. | the Owner |
| AC-6 | The brief has a Motion section with the five tokens and four sequences of the Motion sheet. | the «Motion / macOS glass» sheet of `design.pen` |
| AC-7 | `docs/design/screens/` holds 60 PNGs, one per README variant, exported from `design.pen`. | file list vs the README frame table; the Owner opens three PNGs |

## Verify

```
go tool task verify
git hash-object docs/design/design.pen docs/design/design_old.pen
ls docs/design/screens | wc -l
```

## Definition of Done

Global DoD in AGENTS.md. No code, no generated file; one dependency row added to A-2 (installed by 041, not here).

## Notes for the worker

- Pencil files are read only through the Pencil MCP tools (`execute` with `Get`/`GetVariables`, `TakeScreenshot`, `Export`); never with a text reader. Open `design.pen`, not the experiment copy: the two are equal today, but only `design.pen` is the source.
- Pencil MCP reads the open editor, not the disk. Before you export, check that the editor has no unsaved changes (compare `git hash-object` before and after a save).
- Do not Move nodes inside Pencil components: re-parenting wipes instance overrides, and there is no disk backup. This task reads only.
- The Card drag sequence of the Motion sheet shows `tilt 2°` and `shadow 40`; the drag placeholder of brief §7.3 still holds; write both.
