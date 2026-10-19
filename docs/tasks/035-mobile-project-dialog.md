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
