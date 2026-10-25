# 063 — Mockups of the v1 frames: login, Agenda, shell states, Board, menus and Project dialogs

## Context

044 built the mockup app (ADR 0008) and three pilot frames: 01-login-default, 20-board-work and 21-board-home. This task registers the other v1 frames of brief §13 from 02 to 41 and from 90 to 94, so the gallery shows the app as built before the planning frames (045–050) change it. 064 registers the Task modal, Archive, Timesheet and Settings frames.

A v1 frame is the real page with recorded data, so drawing it means a registry entry plus what the entry needs to reach its state: recorded requests, a recorded scenario instance, a per-request override or `play` steps. The «How to reach» column of brief §13 says how; the mockup reaches the same state without a server.

## Goal

The gallery shows every v1 frame of brief §13 from 02 to 41 and from 90 to 94 in its variants, and each one matches its §13 row.

## Dependencies

- 044 (mockup app, recorder, registry, gallery, screenshots).

## In scope

- Part A — login, Agenda and the shell states: 02-login-error, 03-login-throttled, 10-agenda-default, 11-agenda-row-menu, 12-agenda-empty, 13-agenda-no-projects, 90-not-found, 91-banner-offline, 92-banner-new-version, 93-tz-hint, 94-mobile-drawer.
- Part B — Boards: 22-board-renovation, 23-board-filter-overdue, 24-board-search-empty, 25-board-loading, 26-board-error, 27-board-quick-add, and the design-only sheet 39-card-states (D/L, D/D): a registry entry with its own element that lays out the Card component of `web/src/features/board/` in the four Column panels of its §13 row.
- Part C — Board menus and Project dialogs: 28-board-column-menu, 29-board-card-menu, 30-board-column-delete, 31-board-final-confirm, 32-board-archive-all, 33-board-project-menu, 40-project-new, 41-project-delete.
- The recorder gains what these frames need:
  - requests: the «Ремонт» Board, the search and the filter queries, the Archive counts that the dialogs show;
  - scenario instances: an instance has optional setup steps that run after the seed, through the API. 12 needs `seed` plus «Готово» on every Agenda Task. A scenario never changes `seed` itself.
- Per-request overrides where §13 uses a Playwright route: 03 answers 429 with `Retry-After` for 12 min; 25 delays `getBoard` without end; 26 answers 500; 91 fails every request after the first render with a network error; 92 answers `getMeta` with another version.

## Out of scope

- Any file under `web/src/`. When the real page differs from its §13 row, the frame shows the page as it is: record the difference under Follow-ups as a product bug and tell the Owner. Never change the frame to hide it.
- Planning additions on these frames (phases A–D: 045–050).
- The Task modal, Archive, Timesheet and Settings frames (064).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/fixtures/requests.json` | modify | requests and scenario instances of the Parts |
| `internal/httpapi/mockfixtures_test.go` | modify | Part A: scenario setup steps |
| `web/mockups/fixtures/recorded/**` | generate | recorded answers |
| `web/mockups/src/frames/login.ts`, `agenda.ts`, `shell.ts` | create or modify | Part A entries |
| `web/mockups/src/frames/board.ts`, `web/mockups/src/frames/CardStatesSheet.tsx` | create or modify | Part B entries, sheet 39 |
| `web/mockups/src/frames/board-menus.ts`, `projects.ts` | create | Part C entries |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — login, Agenda, shell states | 1–3 | AC-1–AC-3, AC-6 | about 5 |
| B — Boards and sheet 39 | 4–5 | AC-1, AC-4, AC-6 | about 3 |
| C — Board menus, Project dialogs | 6–7 | AC-1, AC-5, AC-6 | about 3 |

Commits: `feat(mockups): login, Agenda and shell frames [task-063 part A]`, `feat(mockups): Board frames and the Card states sheet [task-063 part B]`, `feat(mockups): Board menus and Project dialogs [task-063 part C]`.

## Steps

1. Read brief §13 (the notes and the rows of this task), §6, §9, §10.1, §10.2, §10.6, §7, and seed.md.
2. Part A: scenario instances in the recorder, the requests, the entries, the overrides.
3. Check each Part A variant in the gallery against its §13 row; screenshots (`go tool task mockups:shots`) into `docs/tasks/063-screens/part-A/`; commit Part A.
4. Part B: the Board requests and entries, the overrides of 25 and 26, sheet 39.
5. Check, screenshots into `part-B/`, commit Part B.
6. Part C: the `play` steps of the menus and dialogs.
7. Check, screenshots into `part-C/`, Report, commit Part C, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | Each frame of the Part shows the "Shows" text of its brief §13 row with the seed values, in exactly the variants of its Files column (`docs/design/README.md`). | brief §13 and seed.md; the Owner in the gallery |
| AC-2 | 12 and 13 come from recorded instances (Agenda done, fresh), not from edited JSON: `requests.json` names their setup, and `mockups:fixtures` reproduces them. | Verify commands; `git status` |
| AC-3 | 91, 92 and 93 show their banner or hint over a working page; 94 shows the Drawer over the Agenda at 390×844. | brief §13 rows 91–94; the Owner |
| AC-4 | 39 shows the four panels with the Cards of its §13 row in the listed order, light and dark, without captions. | brief §13 row 39, §7.3; the Owner |
| AC-5 | The menus and dialogs of Part C open from `play` steps alone, and their screenshots show the hovered or open item of the row. | brief §13 rows 28–41; screenshots |
| AC-6 | No frame logs a request warning; the registry guard of 044 passes. | browser console; `go tool task verify` |

## Verify

```
go tool task mockups:fixtures
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. Recorded files are generated. Screenshots stay git-ignored.

## Notes for the worker

- The v1 frames show v1: the planned additions in the §13 rows (marked with phase letters) come with 045–050.
- A state that Playwright reaches by hover (the row of 11) shows in the screenshot; the live frame shows the nearest state that a click reaches.
- Brief §13 row 03 says the throttle blocks later logins; the mockup has no throttle state, so only frame 03 gets the 429 override.

## Report

### What changed

- Part A (`efd207d`): frames 02, 03, 10–13 and 90–94 (`frames/login.ts`, `agenda.ts`, `shell.ts`).
  - `requests.json` now declares its instances (`instances`: `name`, `seed`, optional `setup`). The recorder runs each `setup` step through the API after the seed and stops on any answer other than 2xx.
  - The new instance `agenda-completed` is the seed, then `POST /tasks/{id}/complete` for each of the 12 Agenda Tasks of seed.md. Its six reads are recorded (the Agenda comes back empty and every `overdueCount` is 0).
  - `RequestOverride` gains `body` (a JSON answer; frame 92 uses it for another `getMeta` version) and `retryAfterSeconds`. With `retryAfterSeconds`, a 429 carries the wait in the Problem and in `Retry-After`, as A-8 says (frame 03: 720 s, which shows «12 мин.»).
  - `FrameDef.network: 'offline'` (frame 91): when the first render has settled, `navigator.onLine` reads false, the window gets the `offline` event, and every later `fetch` rejects with a TypeError. This is what Playwright `setOffline` does.
  - `vite.mockups.config.ts` defines `VITE_APP_VERSION` as the version of the recorded `seed/get_meta.json`. Only 92 shows the new-version banner, whatever the build environment holds.
- Part B (`0036a24`): frames 22–27 and the design-only sheet 39 (`frames/board.ts`, `frames/CardStatesSheet.tsx`).
  - New recordings: the «Ремонт» Board and the «Дом» search `q=пылесос`.
  - 25 delays `getBoard` without end; 26 answers it with 500. 27 clicks the quick add Button of «Сделать».
  - `FrameDef.element` is a lazy import of a sheet component. The frame page renders it in the product providers and in a memory router, in place of the product routes.
  - The sheet lays out the product `Card` with seed Cards from the three recorded Boards, in the §13 order, on four 300 px panels. The `hover` Card gets its state from a real Playwright hover (play step). The `focus` Card gets `focus()` without a pointer press, so `:focus-visible` holds. The drag placeholder gets `data-dragging`, and its `overlay` copy sits 16 px right of it and 16 px below.
- Part C: frames 28–33, 40 and 41 (`frames/board-menus.ts`, `frames/projects.ts`).
  - A `PlayStep` takes `device: 'D' | 'M'`. `registry.variantPlay` picks the steps of a variant for the frame page and for `mockups:shots`, so 29 taps «Сделать 2» on mobile only and hovers «Переместить» on desktop only.
  - A click takes `force` (see Follow-ups).
- `README.md` describes instances, setup steps, `body`, `retryAfterSeconds`, `network`, `element`, `device` and `force`.

### Decisions

- The design spec is `none`. The frames come from brief §13, §6, §7, §9, §10 and the `docs/design/README.md` frame table, as the task-execution contract says.
- Instances are a list in `requests.json`. A `setup` step is a raw API call (`method`, `path` with placeholders, optional `body`), so the file names the setup of 12 call by call (AC-2). The placeholder names resolve before the first step.
- Frame 91 goes offline at frame level, not through a per-request override. A failed request alone shows no banner: nothing on the «Дом» Board requests again within seconds. The `offline` event with `navigator.onLine` false is the trigger that `setOffline` gives a real page.
- Frame 92 needs a build version: without one, the first `getMeta` answer is taken as the build version (AppBanners), and no banner can show. The define reads the recorded version, so no hand-copied constant can drift.
- Every list is sorted by ID in `registry.ts`. The two-digit prefix follows the frame table order, and `registry.test.ts` still checks that order. The pilot entries stay in `pilot.ts`.
- Play targets that the product leaves without a unique name are CSS:
  - the ⋯ in the header of a Column: `section[aria-label=<Column>] > [role=button] …`;
  - the ⋯ of «Написать ТЗ на лендинг», which is the second Card of «Работа» / «Сделать»;
  - the ⋯ of the Project, under `header`;
  - the quick add of «Сделать», which is the only `.mantine-Button-root` in its section;
  - the row of «Купить краску», through `:has()`.
- In the screenshot of 11, the hovered ⋯ shows its own Tooltip «Действия» next to the menu. The real page does the same, so the frame keeps it.

### Deviations

- **Budget overrun, Owner decision needed.** The branch changes 8 hand-written files that the Files table does not list. The AGENTS.md budget allows at most 3 such files before a split is proposed, so this exceeds it by 5. The executor did not stop to propose a split. The 8 files:
  1. `web/mockups/src/frames/types.ts`
  2. `web/mockups/src/frames/registry.ts`
  3. `web/mockups/src/fixtures/api.ts`
  4. `web/mockups/src/frame/FrameApp.tsx`
  5. `web/mockups/src/frame/main.tsx`
  6. `web/mockups/scripts/shots.ts`
  7. `web/vite.mockups.config.ts`
  8. `README.md`

  Why: the In scope asks for the overrides of 03, 25, 26, 91 and 92, scenario instances and a sheet with its own element; the 044 types and fixture API supported none of these. Together these 8 files add 187 lines and remove 40. Each commit stays within 15 files and 500 hand-written lines. To accept, the Owner merges as is; to reject, the Owner asks for a split of the infrastructure changes into a separate task.
- Repair (review finding): CONTEXT.md lists "done" as an _Avoid_ word for Completed, so the scenario instance `agenda-done` is renamed `agenda-completed` in `requests.json`, `frames/types.ts`, `frames/agenda.ts` and `README.md`. The recorded folder is regenerated by `go tool task mockups:fixtures`; the old `recorded/agenda-done/` is gone. The In scope and AC-2 wording "Agenda done" stays as the Owner wrote it.

### Follow-ups (product, for the Owner)

- Row 22: brief §13 says the ghost column is cut at the right edge with 48 px visible. At 1440×900 the product shows three full Columns of «Ремонт» and cuts «Готово» at x 1192–1440; the ghost column is off screen. The cause is the one 044 found for row 20: sidebar 240 + 16 px, Columns 300 + 12 px.
- Mobile Card: when drag & drop is off (below 48em, or while a filter is active), dnd-kit sets `aria-disabled="true"` on the Card root. A screen reader then reads an enabled Card and its ⋯ as disabled, and Playwright refuses to click the ⋯. Frame 29 M/L clicks it with `force` for now.

### Acceptance criteria and oracles

| ID | Oracle | Evidence |
|---|---|---|
| AC-1 | Brief §13 rows 02–41 and 90–94 with seed.md (Agenda data 10.2, Boards 7.7); the Owner in the gallery | DOM text of every variant checked against its row: 02 «Неверный пароль»; 03 «…через 12 мин.»; 10 the 10.2 table, «Сроки» 3, each Project 1; 12 «Ближайших сроков нет», no badges; 13 «Проектов пока нет», «Создать проект», no Projects, «Новая задача» disabled; 23 «1 из 4», «0 из 1», «0 из 1», the hint; 24 «пылесос», the hint, «Ничего не найдено»; 25 10 Skeletons (title, 3 names, 3+2+1 Cards); 26 «Не удалось загрузить доску», «Повторить»; 27 «Название» focused in «Сделать»; 28–33, 40, 41 the items, checks, disabled items and dialog text of 9.2, 9.3, 9.5–9.7, 9.10, 9.11, 9.13 (the full lists are under Screenshots). Variants: the Files column, checked by `registry.test.ts`. |
| AC-2 | `go tool task mockups:fixtures` and `git status` | `requests.json` names `agenda-completed` with its 12 complete calls. 13 uses `fresh`. A second recording run leaves `git status` clean. |
| AC-3 | Brief §13 rows 91–94; the Owner | 91: `role=alert` «Нет связи с сервером» above the «Дом» Board, which keeps its Cards. 92: «Доступна новая версия» + «Обновить» above the Board. 93: «Время показано в поясе Europe/Moscow» on the Agenda in Europe/Berlin. 94: the Drawer dialog at 390×844 with the wordmark, «Тема», «Закрыть» and the 6.1 items. |
| AC-4 | Brief §13 row 39 and §7.3; the Owner | Four panels at x 22, 334, 646 and 958 (300 px, 12 px apart, 16 px page padding), 4+4+4+2 Cards in the listed order. The `:hover`, `:focus-visible` and `data-dragging` states measured in D/L and D/D. The copy is offset +16/+16 with the 1.03 scale and 2° tilt. No caption. |
| AC-5 | Brief §13 rows 28–41; screenshots | Every menu and dialog opens from `play` steps alone under `mockups:shots`. 29 D/L shows «Переместить» hovered with its sub-menu; 29 M/L shows the tab «Сделать 2» selected and the inline list. |
| AC-6 | `mockups:shots` (fails on any `[mockups]` warning or page error); `go tool task verify` | Both passed: 36 frame variants, no warning; the registry guard of 044 passes. |

### Screenshots

`go tool task mockups:shots` writes them; copies are in the git-ignored `docs/tasks/063-screens/`:

- `part-A/`:
  - `02-login-error D light.png`, `03-login-throttled D light.png`
  - `10-agenda-default D light.png`, `10-agenda-default M light.png`
  - `11-agenda-row-menu D light.png`, `12-agenda-empty D light.png`, `13-agenda-no-projects D light.png`
  - `90-not-found D light.png`, `91-banner-offline D light.png`, `92-banner-new-version D light.png`, `93-tz-hint D light.png`
  - `94-mobile-drawer M light.png`
- `part-B/`:
  - `22-board-renovation D light.png`, `23-board-filter-overdue D light.png`, `24-board-search-empty D light.png`
  - `25-board-loading D light.png`, `26-board-error D light.png`, `27-board-quick-add D light.png`
  - `39-card-states D light.png`, `39-card-states D dark.png`
- `part-C/`:
  - `28-board-column-menu D light.png`, `29-board-card-menu D light.png`, `29-board-card-menu M light.png`
  - `30-board-column-delete D light.png`, `31-board-final-confirm D light.png`, `32-board-archive-all D light.png`
  - `33-board-project-menu D light.png`, `40-project-new D light.png`, `41-project-delete D light.png`

The executor checked these states through the DOM text and the computed states of each variant. It did not open the PNGs, which the task-execution contract keeps closed. The Owner's look in the gallery is the visual acceptance.
