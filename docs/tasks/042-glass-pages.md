# 042 — Glass pages: Agenda, Archive, Timesheet, Settings, Not found, banners

## Context

037–040 moved the tokens, the shell, the Board and the overlays to the glass design of `design.pen`. The list pages and Settings inherit most of it through the tokens, but their own rows, group headers, panels and empty states still have the flat v1 surfaces (brief §10, rewritten by 036). This task compares each remaining frame with the app and closes the gaps.

## Goal

Every frame of the README table that is not covered by 037–041 matches the app; after this task the whole frame set of `design.pen` is met.

## Dependencies

- 038, 039 and 040 are `review` or `done`.

## In scope

- Agenda: rows, group headers, row hover, empty states (10, 12, 13).
- Archive: table and mobile rows, empty state (60, 61).
- Timesheet: toolbar, group bars, rows, empty state (70, 71).
- Settings: sections and the Telegram states (80 desktop / mobile, light / dark; 81).
- Not found (90), banners (91, 92).
- Any residual gap found on a frame of 037–040 while comparing: fix it here and list it in the Report.

## Out of scope

- Behavior and copy. Motion (041).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/agenda/*`, `archive/*`, `timesheet/*`, `settings/*` | modify only the components whose surface differs from the frame | |
| `web/src/components/NotFoundPage.tsx`, `AppBanners.tsx` | modify only if needed | |

Expect more than 15 hand-written files only if many pages set their own surface; then split into Parts per page group and commit each Part (AGENTS.md budget).

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `10`, `12`, `13` Agenda frames match. | frame PNGs; screenshots |
| AC-2 | `60` (desktop, mobile), `61` Archive frames match. | frame PNGs; screenshots |
| AC-3 | `70` (desktop, mobile), `71` Timesheet frames match. | frame PNGs; screenshots |
| AC-4 | `80` (desktop / mobile × light / dark) and `81` Settings frames match. | frame PNGs; screenshots |
| AC-5 | `90`, `91`, `92` match. | frame PNGs; screenshots |
| Residual (037–040) | `30-board-column-delete`, `52-task-deadline-picker`, `58-task-move-project`, `59-task-new`: chevron-down Select, plain Switch thumb, dimmed placeholder. | frame PNGs; screenshots |
| AC-6 | All page tests pass unchanged; `go tool task verify` is green. | `go tool task verify` |

## Verify

```
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md. Screenshots in `docs/tasks/042-screens/` (seeded Instance).

## Notes for the worker

- 032 (`task screenshots`) can produce the comparison PNGs for every frame once it is done; until then take them by hand at 1440×900 and 390×844.

## Report

Method: every frame of AC-1–AC-5 was captured on a seeded Instance (`microjira seed`, 2026-10-22) at 1440×900 and 390×844, and placed side by side with its PNG (frame scaled to 1×). Positions were measured on the frame (logical px = PNG px / 2) and in the app. Frame 13 uses a fresh Instance without seed. Frame 12 is the seeded app with `getAgenda` answering three empty lists (route mock; it stands in for «Готово» on every row). Frame 81 shows each `TelegramStatus.state` through a mocked `getTelegram`. Frame 91 uses the browser offline; frame 92 uses a mocked `getMeta` with another version after a `visibilitychange`.

### What changed

Pages:

- **Archive (60, 61).**
  - The list column is 960 px wide inside the 24 px padding (`maw` 1008, as on the Agenda); before it was 912 px.
  - The header row and the rows are 40 px high, and the Table lines are `--mj-border`. The last row keeps its bottom line, which Mantine drops.
  - The date, Spent time and actions cells are 132 / 132 / 250 px (frame 60).
  - The Title button is a block, so the Title and the date sit on one line.
- **Timesheet (70, 71).**
  - The list column is 960 px wide (`maw` 1008).
  - Rows have the Agenda padding `0 4px 0 10px`, so the dot, the Title, the duration and the note line up with the frame and with the day header.
  - The first day group is 16 px under the week total, as the groups are apart.
- **Not found (90).** The EmptyState sits where the Agenda puts its own: `pt` 250, 96 on mobile. Before it was `30vh`, 20 px lower.

Residual gaps of 037–040, fixed in the theme (they also reach frames 30, 52, 58, 59):

- **Input placeholder:** `--mantine-color-placeholder` = dimmed, in both schemes. Frames 60, 61 and 80 draw «Поиск» in `#6E6E73`; Mantine's default is gray.5 `#ADB5BD`. `theme.test.ts` pins it.
- **Input description and error:** line height 16 px (the xs pair 11/16). Mantine's 1.2 packed the two-line «Адрес приложения» hint 6 px shorter, which moved every Settings section below it (frame 80).
- **Select chevron:** a Lucide `ChevronDown` 16. Mantine 9 draws an up-down pair; frames 30, 58, 59, 70, 71 and 80 draw chevron-down.
- **Switch thumb:** `withThumbIndicator: false`. Mantine 9 draws a dot inside the thumb; frames 52 and 80 draw a plain white thumb.

Frames that matched without a change: 10 (desktop, mobile, row hover), 12, 13, 61, 71, 80 (all four, after the theme fixes), 81, 91, 92.

### Decisions

1. **The list width is a local `CONTENT_WIDTH = 1008` in each page**, the pattern `AgendaPage.tsx` already uses. A shared module for three constants would be a new seam that the task does not ask for.
2. **The frame wins over the brief's "120 px" Archive cells.** Brief 10.3 says date 120 px and Spent time 120 px. Frame 60 measures 132 px between the column starts, so 120 px of content plus padding. The task's oracle is the frame.
3. **The QR block of 81 keeps the brief's size:** a 160 px QR in an 8 px white padding (brief 10.5). Frame 81 makes the whole square 160 px, but its QR is a placeholder pattern (README deviation 7).
4. **The theme fixes are app-wide** (Select chevron, Switch thumb, placeholder, description). Every frame that shows these controls draws them the same way, and brief §3.2 / §11 keep these controls in the theme (the 040 decision 3 pattern).

### Deviations

1. **The mobile Timesheet keeps the brief's 12 px.** Brief 10.4 says "The week total follows 12 px below"; frame 70 mobile draws 20 px there and 24 px before the first group. The code uses 12 px and 16 px, the same as desktop.
2. Seed dates are relative to 2026-10-22, so the shots show the week «19–25 окт.» and today's dates instead of the frames' 14 Oct data. «Последняя копия» shows the backup that the server made on its first start. The version is the build stamp. README deviations 11–13 apply (no window chrome, wallpaper and blur approximations). Screenshots are 1×.
3. The Telegram `linked` state of frame 80 comes from a mocked `getTelegram` (no fake Bot API in this run).

### Owner to decide

The brief and the frames disagree in three places, and I picked a side in each. The AGENTS.md rule is to ask, so these are open questions:

1. **Archive cells.** Brief 10.3 says date and Spent time are 120 px; frame 60 has 132 / 132 / 250. Now: the frame (Decision 2).
2. **QR block.** Brief 10.5: a 160 px QR plus 8 px padding (about 177 px in total); frame 81: a 160 px square. Now: the brief (Decision 3).
3. **Mobile Timesheet gaps.** Brief 10.4: 12 px; frame 70 mobile: 20 / 24 px. Now: the brief (Deviation 1).

### Follow-ups

1. Brief §15 should name the four Mantine 9.7.2 defaults this task overrides: the up-down Select chevron, the Switch thumb dot, the gray.5 placeholder and the 1.2 description line height.
2. Brief 10.2 / 10.6 say "centered at one third of the height". The Agenda (before this task) and now Not found use the frame's fixed `pt` 250, which is one third only at a 900 px viewport.
3. Brief §11 (Lists): the restored line under the last Archive row is an inline style per row. A `tr:last-of-type` rule in `global.css` would set it once.
4. Under machine load, `verify` failed on timing flakes, and each file then passed alone or on the next run: `ColumnDialogs > final flag change` (040 follow-up 2), `MoveToProjectDialog > completed task defaults…`, `NewTaskModal > defaults and create` and `ProjectNavList > lists projects…`. These tests wait with the default 1 s timeout.

### Review (two axes, sub-agents, 2026-10-22)

- **Fixed:**
  - Screenshots of the earlier frames reached by the theme fixes: `042-screens/30-board-column-delete`, `52-task-deadline-picker`, `58-task-move-project`, `59-task-new` (desktop light). They show the chevron-down Selects and the plain Switch thumb.
  - `ARCHIVE_COLUMN_WIDTHS` is `as const`.
- **Logged:** the three brief-vs-frame questions above, and Follow-ups 1–3.
- **Checked by the reviewer:**
  - The theme `rightSection` keeps the clear button of a clearable Select and the error color. It fixes the chevron at 16 px for every Select size; all Selects are size `sm`.
  - The measured positions agree with the frames within about 2 px.

### Acceptance criteria and oracles

| ID | Result | Oracle |
|---|---|---|
| AC-1 | `042-screens/10-agenda-default.desktop.light`, `.mobile.light`, `10-agenda-row-hover.desktop.light`, `12-agenda-empty.desktop.light`, `13-agenda-no-projects.desktop.light`: 32 px bars, 40 / 56 px rows, columns at 290 / 406 / 788 / 920 / 1060 px, list 960 px, EmptyState positions as the frames. | frame PNGs; screenshots |
| AC-2 | `60-archive-list.desktop.light`, `.mobile.light`, `61-archive-empty.desktop.light`: 40 px header and row, lines, columns at 274 / 720 / 852 px, actions right-aligned at 1202 px, dimmed placeholder. | frame PNGs; screenshots |
| AC-3 | `70-timesheet-week.desktop.light`, `.mobile.light`, `71-timesheet-empty.desktop.light`: toolbar, total, 32 px day bars 16 px apart, rows from x 274 / 406 px, chevron-down Select. Mobile gaps: Deviation 1. | frame PNGs; screenshots |
| AC-4 | `80-settings.{desktop,mobile}.{light,dark}` (full page) and `81-settings-telegram-{not_configured,token_invalid,none,pending,blocked}`: section positions equal to the frame after the description fix; plain Switch thumbs, chevron-down Selects. QR: Decision 3. | frame PNGs; screenshots |
| AC-5 | `90-not-found`, `91-banner-offline`, `92-banner-new-version` (desktop light). | frame PNGs; screenshots |
| AC-6 | All page tests pass unchanged; only `theme.test.ts` gains the placeholder pin. 61 / 61 web test files, 356 tests; `go tool task verify` is green. | `go tool task verify` |

### Owner decisions (2026-10-22)

The Owner accepted every open point as is:

1. Archive cells: frame 60 wins, 132 / 132 / 250 px (Decision 2).
2. QR block: brief 10.5 wins, a 160 px QR plus 8 px padding (Decision 3).
3. Mobile Timesheet: brief 10.4 wins, gaps 12 / 16 px (Deviation 1).
4. The app-wide theme fixes: Select chevron-down, plain Switch thumb, dimmed placeholder, 11/16 input descriptions (Decision 4).
5. `CONTENT_WIDTH = 1008` stays local in each list page (Decision 1), and Not found keeps the Agenda's fixed `pt` 250 (Follow-up 2).
