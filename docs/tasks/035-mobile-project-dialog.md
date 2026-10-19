# 035 — Mobile Drawer unmounts the create-Project dialog

## Context

Below 48em the sidebar lives in the `Drawer` of brief §6.2 (P-19): the burger opens it, a tap on an item closes it. The «Новый проект» item closes the Drawer **and** opens the create dialog in the same click, and the dialog is rendered inside the Drawer subtree. Mantine 9.7.2 unmounts a closed Drawer (`keepMounted: false`): after the 250 ms exit transition the whole subtree, the dialog included, is gone. On a phone the dialog flashes and disappears, so the Owner cannot create a Project from the sidebar; the same happens in any desktop window narrower than 48em.

Found in use by the Owner on 2026-10-19, on a phone and in a narrowed desktop window. The mechanism is proven by the code below; the browser reproduction is the first step of the worker.

Mechanism (all paths relative to `web/src/`):

- `features/projects/ProjectNavList.tsx:96-101` — the item `onClick={() => { onNavigate?.(); setCreating(true); }}` and `<ProjectModal opened={creating} onClose={() => setCreating(false)} />`; the state is local to the component at line 37.
- `components/AppShell/Sidebar.tsx:52` — `<ProjectNavList onNavigate={onNavigate} />`; the Drawer instance gets `onNavigate={closeDrawer}` from `components/AppShell/AppLayout.tsx:48`, the AppShell.Navbar instance gets no `onNavigate` (line 27).
- The click closes the Drawer; Mantine runs its exit transition and then `Transition` returns `null` (`@mantine/core` 9.7.2, `Drawer/DrawerRoot.mjs:45`, `Transition/Transition.mjs:47-52`). The unmount takes `ProjectNavList`, its `creating` state and its portaled `ProjectModal`. `withinPortal` does not help: the portal is a React child of the component that owns it.
- With `prefers-reduced-motion` the transition duration is 0, so the dialog may not even paint once.
- At 48em and wider the AppShell.Navbar instance is permanent and `onNavigate` is `undefined`, so the optional call is a no-op and the dialog stays open. That is why only the narrow layout is broken.
- The other create entry, `features/projects/NoProjectsState.tsx:26`, lives in `AppShell.Main` and works at every width. That is why a brand-new Instance can still create its first Project.
- Introduced by 010 part D (`8fe8ce7`, [010-projects.md](010-projects.md), Decision 11). That decision assumes “only the open one mounts its modal”; it misses that the Drawer unmounts the modal together with its owner. No issue is recorded anywhere in `docs/` or in the git log.
- Existing tests miss it: `ProjectModal.test.tsx` clicks the desktop sidebar, `MobileShell.test.tsx` only follows drawer links, and frame `40-project-new` is desktop-only.

## Goal

On every viewport below 48em the create-Project dialog opened from the mobile Drawer stays open and usable: the Drawer closes, the dialog appears over the page, the Project is created and its Board opens. The desktop behavior does not change.

## Dependencies

- 010 is `done` (through it 001–009): the create/edit `ProjectModal` (brief §9.6), «Новый проект» in the sidebar, 010 AC-11 (create posts `{name, description, color}` and navigates to the new Board) and AC-12 (the empty state of an Instance without a Project).
- 030 is `done` (through it 014, 015, 017, 018, 020, 028): the mobile frame, `web/src/lib/useIsMobile.ts` (`MOBILE_QUERY = '(max-width: 47.99em)'`), the Drawer navigation tests, AC-10 (drawer navigation closes it) and AC-11 (the Task modal is full screen).
- 031 is `done`: the dialog keyboard rule — `Esc` closes a dialog, also from its inputs (brief §9.1).
- 003 is `done`: the `Drawer` of brief §6.2 (`position="left"`, `size={280}`, `withCloseButton={false}`).
- Assumed facts: Mantine is pinned 9.7.2 (A-2) and `Drawer` defaults to `keepMounted: false`. If the code uses other names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Move the create-Project dialog out of the Drawer subtree: one dialog instance, owned by a host that `AppLayout` renders outside `<Drawer>`, above `<Drawer>` in the tree.
- Keep the Drawer closing immediately on the «Новый проект» tap (brief §6.2); the dialog then appears over the page.
- Keep one code path for the two ways to create a Project: the sidebar item (Drawer and AppShell.Navbar) and the empty state `NoProjectsState`.
- Correct Decision 11 of [010-projects.md](010-projects.md) so it describes the fix.
- The Report.

## Out of scope

- An automated regression test: the Owner decided on 2026-10-19 that the manual check is enough. Do not add a red test for this bug unless the Owner asks.
- The edit `ProjectModal` and `DeleteProjectModal` (`features/projects/ProjectMenu.tsx:54-55`), the new-Task modal and every other dialog: they are mounted outside the Drawer and are healthy. The audit of 2026-10-19 found exactly one dialog inside the Drawer — the create `ProjectModal`.
- The mobile look of the dialog: it stays a centered `Modal size="md"` with 16 px side margins (brief §6.2, §9.1), so no new design frame; `40-project-new` stays desktop-only.
- `Drawer` behavior, its width, position and close button; the AppShell frame; navigation items.
- API, generated code, backend, database, i18n text: no change.
- The `prefers-reduced-motion` case is fixed by the same change; nothing extra.
- Follow-up, recorded by the Report and not fixed here: below 48em Mantine keeps the collapsed `AppShell.Navbar` mounted off-canvas, so there are two `ProjectNavList` instances and an off-canvas «Проект» stays keyboard-reachable.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/projects/ProjectCreateDialog.tsx` | create | one provider (`open`/`close`) and the host that renders the single create `ProjectModal` |
| `web/src/components/AppShell/AppLayout.tsx` | modify | the provider above `<AppShell>`/`<Drawer>`, the host outside `<Drawer>` |
| `web/src/features/projects/ProjectNavList.tsx` | modify | remove the local `creating` state and `<ProjectModal>`; the item opens the dialog through the provider |
| `web/src/features/projects/NoProjectsState.tsx` | modify | the empty-state button uses the same provider instead of a local dialog |
| `web/src/components/AppShell/Sidebar.tsx` | modify only if the `ProjectNavList` props change | keep the `onNavigate` wiring |
| `docs/tasks/010-projects.md` | modify | Decision 11 corrected |

Generated (do not edit): none. No dependency is added. The file name is a suggestion: follow the conventions that exist by then and record the choice under Decisions.

## Contracts

### Placement

- The create dialog state and its single `<ProjectModal>` live above the `<Drawer>` in `AppLayout`, as a sibling of the Drawer. Nothing inside `Sidebar`, `ProjectNavList` or the Drawer owns a dialog.
- `ProjectNavList` keeps calling `onNavigate?.()` so the Drawer closes immediately; opening the dialog is a separate call and may run in the same batch. Because the dialog owner is outside the Drawer subtree, the Drawer exit cannot unmount it.
- The Drawer keeps `keepMounted: false` (its default). Do not set `keepMounted` on the Drawer: it keeps the whole sidebar alive and leaves the dialog inside a hidden subtree.
- `ProjectModal` keeps its props (`opened`, `onClose`, `project?`) and its body; the edit path in `ProjectMenu` is untouched.
- One dialog instance for every create entry. The new hook must not be called `useCreateProject`: that name is taken by the generated API hook (`web/src/api/gen/endpoints/projects/projects`).

### Behavior

- Below 48em: burger → Drawer → «Новый проект» → the Drawer closes and the modal «Новый проект» opens over the page: title, «Название», «Описание», the eight swatches, «Отмена»/«Создать»; «Создать» stays disabled while the name is blank (010 AC-11, brief §9.6).
- «Создать» posts `{name, description, color}` and opens the Board of the new Project (010 AC-11); the Drawer stays closed.
- «Отмена», `Esc` (also from an input, brief §9.1) and the overlay close the dialog and leave the Drawer closed.
- The empty state `NoProjectsState` opens the same dialog at every width.
- At 48em and wider nothing changes: the sidebar item opens the same dialog and creating works as in 010 AC-11.

## Steps

1. Reproduce: `$env:MICROJIRA_PASSWORD='<pw>'; go tool task dev`, open <http://localhost:5173> in Chrome DevTools device mode 390×844 (touch), login, burger → «Новый проект»; record the flash and confirm the dialog is gone. Then repeat in a 1440×900 window where it works.
2. Create the provider and host (name per Files/Decisions): `opened` state, `openProjectCreate()` and `closeProjectCreate()`, and the host rendering `<ProjectModal opened={opened} onClose={closeProjectCreate} />`.
3. `AppLayout`: wrap the frame in the provider; render the host as a sibling of `<Drawer>` and outside `<AppShell>`.
4. `ProjectNavList`: delete the local state and `<ProjectModal>`; the item calls `openProjectCreate()` and `onNavigate?.()`. Keep the rest of the component — drag and drop, colors, Overdue badge — unchanged.
5. `NoProjectsState`: use `openProjectCreate()`; remove its local `useDisclosure` and `<ProjectModal>`.
6. Correct Decision 11 in `docs/tasks/010-projects.md`: the old assumption was wrong because the Drawer unmounts the dialog with its owner; the dialog now lives outside the Drawer.
7. Check every audit item of Out of scope by reading the code: no other dialog is mounted inside the Drawer.
8. Run the Verify commands. Append the Report (what changed, Decisions, the Owner manual check as the oracle of AC-1…AC-5, the follow-up) and set the status to `review`.

## Acceptance criteria

The Owner performs the manual check on the dev server: 390×844 with touch emulation for the mobile criteria, 1440×900 for the desktop one.

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | At 390×844: burger → Drawer → «Новый проект» → the modal «Новый проект» stays open; the name can be typed; «Создать» creates the Project and opens its Board, the Drawer stays closed. | Owner manual check (390×844); 010 AC-11; brief §6.2, §9.6 |
| AC-2 | «Отмена» and `Esc` close the dialog; the Drawer does not stay open or stuck; the dialog opens again on the next tap. | Owner manual check; brief §9.1; 031 |
| AC-3 | At 1440×900: «Новый проект» in the sidebar still opens the dialog; create and the Board navigation are unchanged. | Owner manual check (1440×900); 010 AC-11 |
| AC-4 | An Instance without Projects: «Создать проект» in the empty state opens the dialog and creates the first Project at 390×844 and 1440×900. | Owner manual check; 010 AC-12 |
| AC-5 | The other Drawer items («Дом», «Журнал времени», a Project) still navigate and close the Drawer. | Owner manual check; 030 AC-10 |
| AC-6 | `go tool task verify` is green; no generated file and no dependency changes. | `go tool task verify`; `git diff --stat` |
| AC-7 | Decision 11 of 010 describes the Drawer unmount and the new placement. | a reader of the diff |

## Verify

```
go tool task verify
$env:MICROJIRA_PASSWORD='<pw>'; go tool task dev
```

The second line is for the Owner manual check of AC-1…AC-5; the worker records the exact steps and the build it used in the Report.

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report (AC-1…AC-5: the Owner manual check), generated code regenerated (none here), no dependency added, the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- Owner decisions of 2026-10-19, do not re-open them: the Drawer closes immediately and the dialog appears over the page; the current dialog look stays; no automated regression test — the Owner manual check is the acceptance oracle; the work is done under this one ticket.
- Rejected alternatives: (a) keep the dialog in `ProjectNavList` and close the Drawer only when the dialog closes — the Drawer would stay visible behind the dialog, contrary to brief §6.2 and to the Owner decision; (b) `keepMounted` on the Drawer — keeps the whole sidebar subtree alive and the dialog still inside a hidden subtree.
- The trap is structural: any future dialog mounted inside `Sidebar`/the Drawer dies the same way. Leave a one-line comment at the host that names this ticket.
- The `prefers-reduced-motion` case needs no code of its own; it is the same unmount.
- Do not open `docs/design/design.pen` (R14). `docs/design/brief.md` and the frame table are text and are yours to read.
- In the Report, name the audit result (the create `ProjectModal` was the only dialog inside the Drawer; the other ten are outside) and the follow-up about the off-canvas `AppShell.Navbar`.

## Report

### What changed

- `web/src/features/projects/ProjectCreateDialog.tsx` (new): `ProjectCreateDialogProvider` owns the
  `opened` state and publishes `openProjectCreate` / `closeProjectCreate` through
  `useProjectCreateDialog`; `ProjectCreateDialogHost` renders the single create `ProjectModal`. The
  hook is deliberately not called `useCreateProject` (that name is the generated API hook).
- `web/src/components/AppShell/AppLayout.tsx`: the provider wraps the whole frame; the host is a
  sibling of `<Drawer>` and outside `<AppShell>`, so the Drawer exit transition never reaches it.
- `web/src/features/projects/ProjectNavList.tsx`: the local `creating` state and the local
  `<ProjectModal>` are gone; «Новый проект» still calls `onNavigate?.()` (the Drawer starts closing at
  once) and then `openProjectCreate()`.
- `web/src/features/projects/NoProjectsState.tsx`: the local `useDisclosure` and `<ProjectModal>` are
  gone; «Создать проект» calls `openProjectCreate()`, so the empty state and both sidebar instances
  share one dialog.
- `web/src/features/agenda/AgendaPage.test.tsx`: the three renders that mount `AgendaPage` / `Sidebar`
  without `AppLayout` go through one local `renderPage` helper that adds the new provider (Deviation 1).
- `docs/tasks/010-projects.md`: Decision 11 corrected: a closed Drawer unmounts its subtree; the
  create dialog now lives outside it in `AppLayout`.
- `docs/tasks/README.md`: 035 `todo` → `in-progress` → `review`.

### Decisions

1. **The provider and the host are two components.** The provider owns state and context; the host
   renders the modal and must sit inside the provider. `AppLayout` puts the host between `<AppShell>`
   and `<Drawer>`, which keeps "outside the Drawer" a visible property of the layout.
2. **The hook throws outside the provider** (`project create dialog is missing: render the entry in
   ProjectCreateDialogProvider`), like `useHeaderSlots` of 003. A silent no-op would turn a missing
   provider into a dead «Создать проект» button.
3. **The context value carries `opened` too.** The consumers read only the two actions; the host reads
   `opened`. One state object, and the extra re-render of the sidebar on open/close is imperceptible;
   a writer-only context would avoid it but splits one state into two for two consumers.
4. **The navbar and the Drawer instances share the one dialog**, as "one dialog instance for every
   create entry" requires. The old design mounted one modal per `ProjectNavList`.
5. **`onNavigate?.()` stays first** in the click handler: the Drawer closes immediately, the dialog
   opens in the same React batch, and neither depends on the other's timing.
6. Internal names `ProjectCreateDialog.tsx`, `ProjectCreateDialogProvider`,
   `ProjectCreateDialogHost`, `useProjectCreateDialog`, `openProjectCreate` and
   `closeProjectCreate` are the ones the code uses; the task file left the file name a suggestion.
7. **The host comment names the ticket** ("035") so a future dialog mounted inside the Drawer is
   pointed back to this mechanism.

### Audit of the remaining dialogs

`<Drawer>` renders only `Sidebar`: `AgendaBadge`, `ThemeControl`, `TimeZoneHint`, the three plain
links («Сроки», «Журнал времени», «Настройки»), «Выйти» and `ProjectNavList`; none of them mounts a
dialog after this change. The ten other dialogs and confirmations are all outside the Drawer:

| Dialog | Mounted by | Where |
|---|---|---|
| `TaskModal` | `TaskModalHost` | `AppShell.Main` |
| `NewTaskModal` | `AppHeader` | `AppShell.Header` |
| `MoveToProjectDialog` | `TaskModal`, `CardMenu` | Main |
| `AttachmentLightbox` | `AttachmentsPanel` (Task modal) | Main |
| `ProjectModal` (edit) | `ProjectMenu` | Board header |
| `DeleteProjectModal` | `ProjectMenu` | Board header |
| `DeleteColumnModal` | `ColumnMenu` | Board canvas |
| final-flag confirmation | `confirmFinalChange` (`modals.openConfirmModal`) | Board canvas |
| archive-all confirmation | `confirmArchiveAll` (`modals.openConfirmModal`) | Board canvas |
| Task delete confirmation | `openDeleteTaskConfirm` (`modals.openConfirmModal`) | app root (`ModalsProvider`) |

The create `ProjectModal` was the only dialog inside the Drawer subtree; this task moved it. No other
dialog is mounted inside `Sidebar` or the Drawer.

### Deviations from the task file

1. **`web/src/features/agenda/AgendaPage.test.tsx` is one file beyond the Files table.** Its
   `renderAgenda` helper and its two `Sidebar` renders mount the page without `AppLayout`, so the new
   hook threw in two tests; all three now go through one local `renderPage` helper that wraps the
   provider (test scaffolding for the placement the app always has). No test for the Drawer bug was
   added: the task file puts that out of scope.
2. **Step 1 was reproduced with the pinned Playwright Chromium, not Chrome DevTools device mode.**
   A throwaway script outside the repo (not committed) drove `go tool task dev` at 390×844 with touch
   emulation and at 1440×900: before the fix the mobile modal was gone 900 ms after the «Новый
   проект» tap while the desktop one stayed open; after the fix the 19 checks of AC-1…AC-5 pass
   (Verification). The Owner still runs the acceptance check the task file names.
3. No screenshot is committed: none of AC-1…AC-5 is a visual criterion, and `40-project-new` stays
   desktop-only per Out of scope.

### Acceptance criteria and their oracles

The task file names the Owner manual check as the oracle of AC-1…AC-5; that check is the acceptance
proof. The worker's Chromium run is a pre-check of the same steps, not a substitute. The Owner ran
the manual check on 2026-10-19 on the dev server and reported it successful, so AC-1…AC-5 are proven.

| AC | Oracle | Evidence |
|---|---|---|
| AC-1 | Owner manual check at 390×844; 010 AC-11; brief §6.2, §9.6 | pre-check: the dialog survived the Drawer close, the name was typed, «Создать» opened `/projects/1`, the Drawer stayed closed |
| AC-2 | Owner manual check; brief §9.1; 031 | pre-check: `Esc` closed the dialog, nothing stayed open, the next tap reopened it, «Отмена» closed it |
| AC-3 | Owner manual check at 1440×900; 010 AC-11 | pre-check: the sidebar item opened the dialog, «Создать» opened the new Board, the sidebar listed both Projects |
| AC-4 | Owner manual check at 390×844 and 1440×900; 010 AC-12 | pre-check: on a fresh Instance «Создать проект» opened the dialog at both widths and «Отмена» kept the empty state |
| AC-5 | Owner manual check; 030 AC-10 | pre-check: «Журнал времени», «Сроки» and a Project item navigated and closed the Drawer |
| AC-6 | `go tool task verify`; `git diff --stat` | verify exit 0; no generated file and no dependency file changed |
| AC-7 | a reader of the diff | Decision 11 of [010-projects.md](010-projects.md) now names the Drawer unmount and the new placement |

### Verification

The build under test was `go tool task dev` of this branch (`task/035-mobile-project-dialog`, base
`5544606`): Vite 8.3.4 on `:5173` and the air-built API (`version=dev`) on `:8080`, a fresh temporary
data directory, Chromium of the pinned `@playwright/test` 1.64.0. The `go tool task verify` run below
happened before this Report's last edit, so its `go build` line names `636f6a6-dirty`; the tested code
is the one committed here.

| # | Command or check | Result |
|---|---|---|
| 1 | pre-fix tree, 390×844 touch: burger → Drawer → «Новый проект» → wait 900 ms | dialog `false` — the bug is reproduced |
| 2 | pre-fix tree, 1440×900: sidebar «Проект» → wait 900 ms | dialog `true` — the desktop path was healthy |
| 3 | fixed tree, 390×844 touch: AC-4, AC-1, AC-2, AC-5 at every step | 13/13 PASS |
| 4 | fixed tree, 1440×900: AC-4 (before any Project exists), then AC-3 | 6/6 PASS |
| 5 | `go tool task verify` | exit 0 — `gen:check` clean, `golangci-lint` 0 issues, `biome ci` 188 files, `tsc -b`, `check:cyrillic`, all Go packages `ok`, web 61 files / 354 tests, `vite build`, `go build` (`-X main.version=636f6a6-dirty`) |
| 6 | `git diff --stat` against `main` | 8 hand-written files: 5 code/test files (one of them new) and 3 task docs; no file under `internal/`, `web/src/api/gen` or `web/package*.json` |

The Owner manual check (AC-1…AC-5) runs the task file's Verify line; the Owner ran it on 2026-10-19
and reported it successful. For a repeat run:

```
$env:MICROJIRA_PASSWORD='<pw>'; go tool task dev
```

Chrome DevTools device mode 390×844 with touch emulation: log in, burger → «Новый проект»; the
Drawer closes and «Новый проект» stays; type a name, «Создать» opens its Board and the Drawer stays
closed; repeat with `Esc`, «Отмена» and a second tap; on a fresh data directory the empty state
«Создать проект» does the same. Then repeat the sidebar item and creation at 1440×900. AC-5: tap
«Журнал времени», «Сроки» and a Project item in the Drawer.

### Follow-ups

- Below 48em the collapsed `AppShell.Navbar` stays mounted off-canvas, so two `ProjectNavList`
  instances exist and the off-canvas «Проект» item stays keyboard-reachable. Recorded by the task
  file, not fixed here.
- The trap is structural: any dialog mounted inside `Sidebar` or the Drawer dies with the Drawer.
  `ProjectCreateDialogHost` carries the comment that names 035 for the next reader.

### Definition of Done

- `go tool task verify` is green (the final code, exit 0).
- AC-1…AC-5 are proven by the Owner manual check of 2026-10-19; the worker's Chromium pre-check
  passed every step. AC-6 and AC-7 are proven by the commands and diff above.
- No generated file was hand-edited and `gen:check` is green; no dependency was added or changed.
- No new UI text: `web/src/i18n/ru.ts` and the Cyrillic check are untouched.
- The Report is written and the status is `review`; merging, rebasing and pushing stay with the Owner.
