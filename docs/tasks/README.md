# Tasks

Work one task at a time, as AGENTS.md "Working a task" says. Pick the first task below with status `todo` whose dependencies are all `done`. Create the branch `task/NNN-slug` from `main` and set the status to `in-progress`. Read the task file and every `P-n`, `A-n`, ADR, schema section, operation and design frame it cites. Then implement exactly its In scope. A task with a `## Parts` section is worked Part by Part, in order, without asking: `go tool task verify` is green at the end of every Part, and every Part is one commit (the task file names the commit message). Run the Verify commands, append the `## Report`, make the last commit and set the status to `review`. When a question blocks the task, write `NNN-slug.questions.md`, set the status to `blocked` and commit only that file. Status values are `todo`, `in-progress`, `review`, `blocked` and `done`. Only the Owner sets `done`, after the merge.

## Before task 001 (Owner)

- Run `git init -b main` and commit the planning documents. Task 001 needs a commit for `git describe`.
- Run the Pencil design session from `docs/design/brief.md` before the first UI task that cites frames. If the frames are missing when a UI task starts, the worker builds from the brief and says so in the Report.

## Index

"Depends on" lists only the direct dependencies from each file's Dependencies section; their own dependencies come with them. "Parts" is the number of rows in the file's `## Parts` table, or 1 when the file has none.

| # | Task | Depends on | Parts | Status | Summary |
|---|---|---|---|---|---|
| 001 | [Repo bootstrap and Go server shell](001-repo-bootstrap.md) | — | 2 | done | Repo, Taskfile, tooling, config, clock; `serve` with `/healthz`, JSON 404 Problems, access log, graceful shutdown. |
| 002 | [Database foundation](002-db-foundation.md) | 001 | 2 | done | Data-dir lock and write check, embedded migrations, `settings` row, database health in `/healthz`. |
| 003 | [Web scaffold: Vite, React and the Mantine app shell](003-web-scaffold.md) | 001 | 3 | done | React 19 + Mantine 9 SPA with the brief §6 app frame on every P-19 route; lint, tests, render helper. |
| 004 | [Date and duration helpers for the web client](004-web-time-libs.md) | 003 | 1 | done | `dates.ts` and `duration.ts`: P-7, P-9, A-9 rules as pure, time-zone-independent functions. |
| 005 | [Embedded SPA and dev mode](005-spa-embed.md) | 002, 003 | 1 | done | One binary serves the SPA with A-7 cache headers and `index.html` fallback; `task dev` runs air + Vite. |
| 006 | [Contract-first API pipeline](006-api-pipeline.md) | 002, 003 | 3 | done | Generated, validated Go and TypeScript code for every operation; one Problem ↔ `ApiError` error format. |
| 007 | [Password login, sessions and request hardening](007-auth-backend.md) | 006 | 3 | done | Owner password login, sessions, CSRF, brute-force and header protection per A-8, on HTTP and behind HTTPS. |
| 008 | [Login page, session guard and logout (web)](008-auth-web.md) | 007 | 1 | done | `/login`, redirect back to the requested page, logout from the sidebar. |
| 009 | [Settings: general, security, about; Owner time zone](009-settings-general.md) | 008 | 3 | done | Owner time zone and public URL stored and editable; one Go place for local dates and Deadline moments. |
| 010 | [Projects](010-projects.md) | 009 | 4 | done | Create, edit, reorder and delete Projects; open a Board from the sidebar. |
| 011 | [Columns API and Board read](011-columns-backend.md) | 010 | 3 | done | `getBoard`; add, rename, reorder, delete and mark Final Columns, Completed state per P-6. |
| 012 | [Board page and Column management (web)](012-board-web.md) | 011 | 3 | done | Board page with Columns and Column management; owns the one `DndContext`. |
| 013 | [Tasks API](013-tasks-backend.md) | 011 | 4 | done | Create, read, edit, move, complete and delete Tasks with Positions, Deadline moments and version checks. |
| 014 | [Cards on the Board](014-cards-web.md) | 004, 012, 013 | 2 | done | Full Cards, quick add, create dialog, `N`; move and delete through the ⋯ menu and drag & drop. |
| 015 | [Task modal](015-task-modal-web.md) | 014 | 2 | done | Task modal with autosaving fields that survive refetches and report version conflicts. |
| 016 | [Description editor](016-description-editor.md) | 015 | 2 | done | WYSIWYG Description editor; Markdown survives load → save without loss. |
| 017 | [Attachments](017-attachments.md) | 016 | 4 | done | Add, view and delete image Attachments; uploaded images inline in the Description. |
| 018 | [Time entries and Spent time](018-time-entries.md) | 004, 015 | 4 | done | Estimate and Time entries in the Task modal; Spent time / Estimate on every Card per P-9. |
| 019 | [Timesheet](019-timesheet.md) | 018 | 4 | done | `/time`: Time entries week by week, Project filter, inline edit and delete, open the Task. |
| 020 | [Board search and due filters](020-board-search.md) | 014 | 3 | done | Server text search and one client due filter chip on the Board, both kept in the URL. |
| 021 | [Archive](021-archive.md) | 015, 017, 018, 020 | 3 | done | Archive Completed Tasks one by one or per Final column; browse, search, restore, delete, read-only view. |
| 022 | [Move a Task to another Project](022-move-to-project.md) | 015, 017, 018 | 2 | done | Move a non-Archived Task to the end of a chosen Column of another Project. |
| 023 | [Agenda](023-agenda.md) | 018, 019 | 2 | done | `/`: upcoming and overdue Deadlines across Projects, open or complete a Task, Overdue total in the sidebar. |
| 024 | [Telegram Bot and linking](024-telegram-link.md) | 009 | 5 | done | Link a Telegram chat from Settings, all Bot states, test message, unlink. |
| 025 | [Reminders and Digest](025-reminders.md) | 013, 024 | 5 | done | Each Reminder and the daily Digest sent at most once, on time, per A-10; notification settings. |
| 026 | [Bot buttons «Готово» and «На завтра»](026-bot-buttons.md) | 025 | 2 | done | Complete or postpone a Task from the Linked chat; the result shows in the message. |
| 027 | [Backups](027-backups.md) | 017 | 4 | done | Daily database copy at 03:00 Owner time (7 kept); full tar archive from the CLI and from Settings. |
| 028 | [Demo data (`microjira seed`)](028-seed.md) | 017, 018, 019, 021, 023 | 2 | done | `microjira seed` fills an empty database with the seed.md dataset; a test proves its derived values. |
| 029 | [Docker image, compose example and deploy guide](029-docker.md) | 005, 027, 028 | 1 | done | linux/amd64 + linux/arm64 image per A-16 that becomes healthy; compose example and deploy guide. |
| 030 | [Mobile Board and header](030-mobile-board.md) | 014, 015, 017, 018, 020, 028 | 2 | done | Below 48em: one Column at a time, Card moves through the ⋯ menu, compact header. |
| 031 | [App resilience: banners, error boundary, Esc and Ctrl+Enter](031-app-resilience.md) | 008, 016, 018, 028 | 2 | done | Offline and new-version banners, crash screen, one `Esc` and `Ctrl+Enter` rule everywhere. |
| 032 | [E2E smoke flows and design screenshots](032-e2e-screenshots.md) | 019, 022, 023, 026, 027, 028, 030, 031 | 2 | todo | `task e2e` proves the four cross-layer seams on the real binary; `task screenshots` writes one PNG per brief §13 frame variant. |
| 033 | [Login throttle: no global lockout for the Owner](033-login-throttle-lockout.md) | 007 | 1 | done | An IP that completed a login is never throttled; unknown IPs keep 5 per 15 min and the global 30 per 15 min. |
| 034 | [VPS binary deploy and the SPA build-stamp guard](034-vps-binary-deploy.md) | 001, 005, 029, 031 | 1 | done | `task build:linux` rebuilds the SPA before the cross-compile; a binary whose embedded SPA stamp differs from its version refuses to start; README VPS guide. |
| 035 | [Mobile Drawer unmounts the create-Project dialog](035-mobile-project-dialog.md) | 010, 030 | 1 | done | Below 48em the Drawer closes and unmounts the create `ProjectModal`; hoist the dialog out of the Drawer subtree. |
| 036 | [Adopt the glass design in the design documents](036-glass-design-adoption.md) | — | 2 | done | `design.pen` is now the glass design (flat v1 kept as `design_old.pen`); R14 covers every `*.pen`; brief §2/§3/§6/§7 + Motion section and README tokens describe glass; `motion` in A-2; 60 PNGs re-exported. Worked with the Owner in a Pencil session, not by the autopilot. |
| 037 | [Glass tokens, wallpaper and the login page](037-glass-tokens-login.md) | 036 | 1 | done | Glass `--mj-*` tokens, Apple palettes, radius scale, wallpaper, shared glass class, one Project color helper; `/login` matches 01–03. |
| 038 | [Glass app shell: floating sidebar, header, mobile header and Drawer](038-glass-app-shell.md) | 037 | 1 | done | Floating glass sidebar, transparent header, glass mobile header and Drawer; no traffic lights. |
| 039 | [Glass Board: Columns, Cards, filter chips, ghost column](039-glass-board.md) | 037 | 1 | done | Glass Cards in every state, translucent Columns, pill chips; Board frames 20–27 and 39 match. |
| 040 | [Glass overlays: Menus, Popovers, dialogs and the Task modal](040-glass-overlays.md) | 037 | 1 | done | Theme-level glass for every Menu, Popover and Modal; frames 11, 28–33, 40–41, 50–59 match. |
| 041 | [Motion: springs and transitions of the glass design](041-motion.md) | 036, 039, 040 | 1 | done | `motion` springs for Modal, Drawer, Menu, hover/press and Card drag; reduced motion = 120 ms crossfade. |
| 042 | [Glass pages: Agenda, Archive, Timesheet, Settings, Not found, banners](042-glass-pages.md) | 038, 039, 040 | 1 | done | The remaining frames (10–13, 60–92) match; residual gaps of 037–040 closed. |
| 043 | [A dragged Card vanishes when its target Column has no other Card](043-card-drag-empty-column.md) | 014, 039, 041 | 1 | done | `previewOrder` keeps the Card when the target Column is empty: the only Card of a Column and a drag into an empty Column work again. |
| 044 | [Mockup app: recorded fixtures, frames, gallery and screenshots](044-mockup-app.md) | — | 3 | in-progress | (ADR 0008) `web/mockups/`: real pages on recorded seed fixtures at the seed `now`, frame registry, planned overrides, gallery of every variant, `mockups:shots`; pilot frames 01, 20, 21. |
| 045 | [Planning design: auto-archive and Postpone from the web](045-plan-design-archive-postpone.md) | 063, 064, 065 | 2 | todo | Phase A (80 «Архив», 48) and phase R (11, 29, 35) frames. Pencil session with the Owner, not the autopilot. |
| 046 | [Planning design: Tags and Importance](046-plan-design-tags.md) | 045 | 2 | todo | Phase B: Tag rows and Importance on 20–22 and 39, Tag filter 34; Task modal 45 and the four new rows of 50; Settings «Теги», 82, 83. Pencil session with the Owner, not the autopilot. |
| 047 | [Planning design: the Day plan and Pool columns](047-plan-design-day-plan.md) | 046 | 2 | todo | Phase C1: the Plan page 14, 15, 17, 18; Pool icon on 20 and 21; menus 28, 29, 36; Plan picker 46. Pencil session with the Owner, not the autopilot. |
| 048 | [Planning design: Telegram settings and Recurrence](048-plan-design-telegram-recurrence.md) | 047 | 2 | todo | Phase T: Telegram additions in 80 and 84; phase P: 47 and `repeat` on 21 and 39. Pencil session with the Owner, not the autopilot. |
| 049 | [Planning design: the Plan draft and Statistics](049-plan-design-draft-stats.md) | 048 | 2 | todo | Phase C2: 16; phase E: 72, 73 and the Final kinds in 28. Pencil session with the Owner, not the autopilot. |
| 050 | [Planning design: the Cycle and Conflicts, closing check](050-plan-design-cycle.md) | 049 | 1 | todo | Phase D: 19, 85 and «Цикл» in 80; every §13 variant on the canvas and in the README. Pencil session with the Owner, not the autopilot. |
| 051 | [Auto-archive](051-auto-archive.md) | 021, 028, 032, 033, 034 | 2 | todo | (phase A) `autoArchiveDays` setting, the midnight loop, the P-15 order in the contract. |
| 052 | [Tags and Importance on the server](052-tags-server.md) | 051 | 3 | todo | (phase B) Tag CRUD, Task Tags and Importance, effective Importance, seed Tags. |
| 053 | [Pool columns, Plan date and Day rules](053-day-plan-data.md) | 052 | 2 | todo | (phase C1) Pool flag, Plan date, Day capacity setting, Day rule CRUD. |
| 054 | [The Day plan read and its Digest section](054-day-plan-read.md) | 053 | 3 | todo | (phase C1) Pure planning rules, `getDayPlan`, `listPoolTasks`, `planTasks`, Digest «План на сегодня», seed C1. |
| 055 | [Reminder buttons from the settings](055-reminder-buttons.md) | 054 | 3 | todo | (phase T) Capture target and button settings, keyboards 2 per row, five new Bot buttons. |
| 056 | [Telegram quick capture and `/today`](056-quick-capture-today.md) | 055 | 2 | todo | (phase T) Text from the Linked chat creates a Task; `/today` lists. |
| 057 | [Recurrence on the server](057-recurrence-server.md) | 056 | 4 | todo | (phase P) Recurrence field, next Deadline, the one copy on every completion path, seed. |
| 058 | [The Plan draft on the server](058-plan-draft-server.md) | 057 | 3 | todo | (phase C2) Pure draft, draft storage and operations, morning draft, Digest and «Принять план». |
| 059 | [Final column kind](059-final-kind.md) | 058 | 2 | todo | (phase E) `finalKind`, the done action to the kind completion, Bot line, seed. |
| 060 | [Statistics on the server](060-statistics-server.md) | 059 | 2 | todo | (phase E) Pure aggregation and `getStatistics`. |
| 061 | [Cycle data and prediction](061-cycle-data.md) | 060 | 2 | todo | (phase D) Pure prediction, Cycle storage and API, delete with VACUUM, README. |
| 062 | [Cycle Tags in planning and Conflicts](062-cycle-conflicts.md) | 061 | 3 | todo | (phase D) Cycle Tags on dates, `predictedTagIds`, Conflict detection and ending, `listPlanConflicts`, Digest line. |
| 063 | [Mockups of the v1 frames: login, Agenda, shell states, Board, menus and Project dialogs](063-mockups-v1-shell-board.md) | 044 | 3 | todo | (ADR 0008) Frames 02–41 and 90–94 in the mockup app: scenario instances, route overrides, `play` steps, the sheet 39. |
| 064 | [Mockups of the v1 frames: Task modal, Archive, Timesheet and Settings](064-mockups-v1-task-pages.md) | 044 | 2 | todo | (ADR 0008) Frames 50–81 in the mockup app: Attachments, the conflict scenario, Settings with `linked`, the sheet 81. |
| 065 | [The design process on mockups: documents, agents and tasks 045–050](065-design-process-mockups.md) | 044 | 3 | todo | (ADR 0008) AGENTS.md, brief §13–§14 with the Mockup session rules, design README; the design reader and `/pencil-task` renamed to `/design-mockup-task` and rewritten; 045–050 rewritten with the items of the old 044. Claude Code with the Owner. |

## Phases

The phases group the tasks by topic. The order of work comes from the Index and the dependencies: for example, 024 can start as soon as 009 is `done`.

- **Phase 0 — Foundation (001–006):** repo, server shell, database, web scaffold, time helpers, embedded SPA, API pipeline.
- **Phase 1 — Access and settings (007–009):** login and sessions, login page, general settings and the Owner time zone.
- **Phase 2 — Projects, Board, Tasks (010–023):** Projects, Columns, Board, Tasks, Cards, Task modal, Description, Attachments, Time entries, Timesheet, search, Archive, move to another Project, Agenda.
- **Phase 3 — Telegram (024–026):** Bot linking, Reminders and Digest, Bot buttons.
- **Phase 4 — Ops and quality (027–032):** Backups, seed, Docker, mobile Board, app resilience, E2E and screenshots.
- **Phase 5 — Hardening after the first deployment (033–035):** the login throttle must not let a stranger lock the Owner out; a binary deploy must not ship a SPA from another version; the mobile Drawer must not unmount the create-Project dialog.
- **Phase 6 — Glass redesign (036–042):** the Owner's «macOS glass» direction (`docs/design/design.pen`, 2026-10-22) replaces the flat v1 look: documents first (036), then tokens (037), and in parallel the shell (038), the Board (039) and the overlays (040); motion (041) and the remaining pages (042) close it. Behavior, API, schema and copy do not change. 032 captures frames, so run it after 042 if its screenshots must show the glass look.
- **Phase 7 — Fixes found in use (043–):** a dragged Card must not vanish when its target Column has no other Card.
- **Phase 8 — Planning design (044–050, 063–065):** since 2026-10-25 (ADR 0008) the frames are pages of the mockup app in `web/mockups/`, not `design.pen`: the mockup app (044), the v1 frames in it (063, 064, in parallel), then the documents, the agents and 045–050 moved to it (065). The rest of this paragraph is the Pencil plan of 2026-10-23, which 065 rewrites: the planning session of 2026-10-23 (product.md P-1, phases A–D) drawn in `design.pen`: shared components first (044), then the frames in phase order A → R → B → C1 → T → P → C2 → E → D, each Part reviewed by the Owner. Every task needs the Pencil app and the Owner: work it in Claude Code with `/pencil-task` (`.claude/skills/pencil-task/`), never in the DeepSeek autopilot or the pi loop, whose workers open no `.pen` (R14). A task of 044–050 may start while the task before it is in `review` on its branch: it branches from that branch until the Owner merges it, and the Owner merges the branches in order. The server tasks of the phases (phase 9) need no design frame; the web task of a phase is written once its design is approved.
- **Phase 9 — Planning server (051–062):** the server part of phases A–D (product.md P-1) in phase order A → B → C1 → T → P → C2 → E → D; phase R is web-only and has no server task. The tasks form one chain: every task except 056 edits `api/openapi.yaml`, every task edits generated code (`internal/apigen`, `internal/db/store`), and the chain orders the migrations 00009–00016. 051 depends on 032–034 because P-1 builds the phases after them (the Owner may drop that dependency: F-11). Each task moves its blocks from `docs/spec/api-planned.md` into `api/openapi.yaml`. No task depends on the design tasks 044–050. The web task of a phase is written after its design is approved; it edits no spec and no generated tree, so it can run beside the next server task. The Owner settled the open decisions of these tasks on 2026-10-24 (`docs/spec/api-planned.md`, "Open decisions"); a decision added later stops the task that relies on it until the Owner settles it. The contract close follows the last web task of phase D (`docs/spec/api-planned.md`, "Contract close"). These tasks work with the DeepSeek autopilot like phases 0–7, with one rule: a blocked task keeps its `task/NNN` branch, and `next-task.mjs` counts an existing branch as a satisfied dependency whatever its status, so the next task would start on top of unfinished work; a task count (`/autopilot N`) does not stop this, because a blocked task is not a completed one. When a task of the phase does block, answer its questions file before the next autopilot run.
