# 044 — Mockup app: recorded fixtures, frames, gallery and screenshots

## Context

ADR 0008 (2026-10-25) moves the frames of brief §13 out of `docs/design/design.pen` and into a mockup app in `web/mockups/`. The mockup app renders the real pages and components of `web/src` with the real theme, against a fixture API, at the seed `now` (Wed 2026-10-14 11:00 Europe/Moscow), with no server. The Owner reviews frames in a gallery that shows every frame variant at once, in the order of brief §13.

This task builds the mockup app and proves it on three pilot frames. Tasks 063 and 064 add the other v1 frames. Tasks 045–050 add the planning frames as planned overrides, and 065 moves the design documents and the agents to the new process.

The fixtures are recorded, not written by hand. The Go test harness of `internal/httpapi` (`newTestAPI`, fake clock at the seed `now`; `seed_test.go`) already seeds the seed.md dataset and serves it through the real router. A recorder test with a build tag reads a request list and writes each answer to a JSON file. So every derived value on a frame (counts, badges, Spent time, the Agenda groups, the Timesheet totals) comes from the server code and equals seed.md "Expected derived values".

## Goal

`go tool task mockups` opens a gallery that shows frames 01, 20 and 21 in all their brief §13 variants from recorded seed data. A click opens a live frame. `go tool task mockups:shots` writes one PNG per frame variant into a git-ignored folder.

## Dependencies

- ADR 0008 is on `main`.
- None of the tasks in the index: v1 (001–043) is built. 032 is independent; its screenshot spec captures the real app, this task the mockups.
- No Pencil session: this task opens no `.pen` file and needs no design reader. Its Files table names no `web/src/` path, so the runners start no design step.

## In scope

- Part A — recorded fixtures:
  - the request list `web/mockups/fixtures/requests.json`: per entry an instance (`seed` or `fresh`), a method `GET`, a path with name placeholders (`{project:Работа}`, `{task:Написать ТЗ на лендинг}`, `{attachment:макет-лендинга.png}`) and a query;
  - the recorder `internal/httpapi/mockfixtures_test.go` (build tag `mockfixtures`): for each instance it builds the `newTestAPI` harness (`fresh`: no seed; `seed`: `seed.Run` at the harness clock), resolves the placeholders by name through the API, sends each request and writes the answer (status, `Content-Type`, body) under `web/mockups/fixtures/recorded/<instance>/`. Binary bodies (Attachment files and thumbnails) go into their own files. It also writes `ids.json`: names → ids of Projects, Columns, Tasks and Attachments;
  - `go tool task mockups:fixtures` runs the recorder; the recorded folder is generated (never hand-edited).
  - The request list of this Part covers the pilot frames: session, meta, settings, the Telegram status, projects, the Agenda (the sidebar badges), the «Работа» and «Дом» Boards. It may cover more.
- Part B — mockup runtime:
  - `web/vite.mockups.config.ts` (root `web/mockups`, port 5174, build output `web/mockups/dist/`), `web/tsconfig.mockups.json` referenced from `web/tsconfig.json`, so `tsc -b` and Biome cover the mockups;
  - the frame page `frame.html`: the providers of `web/src/main.tsx` (theme, `cssVariablesResolver`, reduced motion, dates, notifications, modals, a fresh `QueryClient`) and `createMemoryRouter(routes, { initialEntries: [frameUrl] })` with `routes` from `web/src/router.tsx`;
  - the fixture API: `window.fetch` in the frame page answers `/api/v1/*` through MSW `getResponse` (msw 3.0.3, A-2) from the recorded files of the frame's instance. There is no Service Worker, so a static build works over plain HTTP (ADR 0005). A request without a recording answers 404 with a Problem body and a console warning that names the request. A write answers as a no-op: 204, or the recorded GET of the same resource;
  - the clock: from the page load, `Date` runs from the seed `now`;
  - the browser time zone of the frame is Europe/Moscow, unless the frame sets another one (frame 93 in 063);
  - the color scheme of the variant (light or dark) with the theme control on «Авто» (brief §13);
  - the frame registry `web/mockups/src/frames/`: one typed entry per frame ID with its variants, its URL with name placeholders (`/projects/<Работа>`), its instance, per-request overrides (status, delay, another recording) and optional `play` steps that reach the state (click, hover, type) after the first render;
  - planned overrides: a file at `web/mockups/planned/src/<path>` replaces `web/src/<path>` in the mockup build only; inside it, `@product/<path>` imports the original module. A guard test fails when an override does not export every name of the module it replaces. This Part adds no override;
  - the pilot frames in the registry: 01-login-default (D/L, M/L), 20-board-work (D/L, D/D), 21-board-home (D/L, M/L, M/D).
- Part C — gallery and screenshots:
  - the gallery `index.html`: one row per frame ID in brief §13 order; the columns D light, D dark, M light, M dark; each cell a scaled iframe of `frame.html` at the variant viewport (1440×900 or 390×844); an empty cell for a variant the frame does not have. Iframes load lazily as they scroll into view. A zoom control and a filter by ID prefix or phase letter; the frame name `<ID> <D|M> <light|dark>` under each cell. A click opens the frame viewer: the live frame in an iframe of the variant size, with a link to the next and the previous frame;
  - `go tool task mockups` (Vite dev server), `go tool task mockups:build` (static build), `go tool task mockups:shots` (Playwright 1.64 over the static build: one PNG per registered frame variant, `<ID> <D|M> <light|dark>.png`, into `web/mockups/__screens__/`; `play` steps run first; a hover step holds the hover during the capture);
  - `.gitignore`: `web/mockups/dist/`, `web/mockups/__screens__/`;
  - a guard test: every registry ID is in the `docs/design/README.md` frame table, in its order, with only the variants of its Files column;
  - A-3 (layout) and A-4 (commands) rows; a README section «Макеты» for the Owner: how to open the gallery, how to build it, where the screenshots go.

## Out of scope

- Any file under `web/src/`: the mockup app adapts through its own config, the fixture API and planned overrides. A product change that a frame needs is a question to the Owner.
- The other v1 frames (063, 064) and every planning frame (045–050).
- `docs/design/`, AGENTS.md and the agents (065). The `.pen` files stay untouched.
- Pixel diffs.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/mockups/fixtures/requests.json` | create | Part A: the request list |
| `internal/httpapi/mockfixtures_test.go` | create | Part A: the recorder (build tag `mockfixtures`) |
| `web/mockups/fixtures/recorded/**` | generate | Part A: recorded answers and `ids.json` |
| `Taskfile.yml` | modify | Part A: `mockups:fixtures`; Part C: `mockups`, `mockups:build`, `mockups:shots` |
| `web/vite.mockups.config.ts` | create | Part B: Vite config, planned override resolver |
| `web/tsconfig.json`, `web/tsconfig.mockups.json` | modify, create | Part B: typecheck of the mockups |
| `web/mockups/frame.html`, `web/mockups/src/frame/*.tsx` | create | Part B: the frame page |
| `web/mockups/src/fixtures/*.ts` | create | Part B: the fixture API, clock, time zone |
| `web/mockups/src/frames/*.ts` | create | Part B: the registry and the pilot frames |
| `web/mockups/src/planned.test.ts` | create | Part B: the override guard |
| `web/mockups/index.html`, `web/mockups/src/gallery/*.tsx` | create | Part C: the gallery and the frame viewer |
| `web/mockups/scripts/shots.ts` | create | Part C: the screenshot command |
| `web/mockups/src/frames/registry.test.ts` | create | Part C: the README guard |
| `.gitignore`, `docs/spec/architecture.md`, `README.md` | modify | Part C: ignores, A-3, A-4, the Owner guide |

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — recorded fixtures | 1–3 | AC-1, AC-2 | 3 (+ recorded files) |
| B — mockup runtime | 4–7 | AC-3–AC-6 | about 12 |
| C — gallery and screenshots | 8–11 | AC-7–AC-10 | about 9 |

Commits: `feat(mockups): recorded seed fixtures [task-044 part A]`, `feat(mockups): frame page, fixture API and pilot frames [task-044 part B]`, `feat(mockups): gallery and screenshots [task-044 part C]`.

## Steps

1. Read ADR 0008, A-14, A-15, brief §13 (rows 01, 20, 21 and the notes above the table), seed.md, `internal/httpapi/seed_test.go` and the harness it uses.
2. Write the request list and the recorder; run `go tool task mockups:fixtures`.
3. Check the recorded «Работа» Board and the Agenda against seed.md "Expected derived values"; commit Part A.
4. Vite config, tsconfig, frame page with the product providers and the memory router.
5. Fixture API, clock, time zone, color scheme.
6. Registry with the three pilot frames; planned override resolver and its guard test.
7. Open each pilot variant in a browser and compare it with its brief §13 row; commit Part B.
8. Gallery and frame viewer.
9. `mockups:build` and `mockups:shots`; the README guard test.
10. `.gitignore`, A-3, A-4, README «Макеты».
11. Screenshots of the gallery and of each pilot variant into `docs/tasks/044-screens/`; Report; commit Part C, status `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `go tool task mockups:fixtures` writes the recorded files; running it twice changes no file. | Verify commands; `git status` |
| AC-2 | The recorded «Работа» and «Дом» Boards and the Agenda equal seed.md "Expected derived values" (Column counts, Spent time / Estimate, badges). | seed.md |
| AC-3 | Every pilot variant renders without a request warning in the console and shows the brief §13 "Shows" text of its row. | brief §13 rows 01, 20, 21; the Owner |
| AC-4 | Dark variants use the dark theme values with the theme control on «Авто»; mobile variants show the mobile layout (21 M/L: tabs «Сделать 4», «В работе 1», «Готово 1»). | brief §13; the Owner |
| AC-5 | The Agenda and Card dates of the pilot frames read as at the seed `now`, whatever the date and time zone of the viewer's machine. | seed.md; the Owner |
| AC-6 | A test override (created and removed inside the guard test) replaces its product module in the mockup build, and the guard fails for an override with a missing export. | `planned.test.ts` |
| AC-7 | The gallery shows rows 01, 20, 21 with their variants in the right columns and empty cells elsewhere; a click opens the live frame at its viewport size. | screenshot of the gallery; the Owner |
| AC-8 | `go tool task mockups:shots` writes exactly 7 PNGs, named `<ID> <D\|M> <light\|dark>.png`. | Verify commands |
| AC-9 | `web/dist` after `go tool task build` contains no mockup module, and no file under `web/src/` imports from `web/mockups/`. | `grep` over `web/dist` and `web/src` (Report) |
| AC-10 | The static build opens from a plain-HTTP LAN address (no secure context) and shows the same frames. | the Owner |

## Verify

```
go tool task mockups:fixtures
git status --short web/mockups/fixtures/recorded
go tool task verify
go tool task mockups:shots
```

## Definition of Done

Global DoD in AGENTS.md. The recorded fixtures are generated: regenerated, never hand-edited. No dependency is added (msw, Playwright and Vite are in A-2). Screenshots stay git-ignored (`docs/tasks/044-screens/`, `web/mockups/__screens__/`).

## Notes for the worker

- The Cyrillic rule (A-14.9) checks only `web/src/`. Frame entries may hold seed names (`<Работа>`), which are data, not UI text. The gallery's own labels are English developer text, not product copy.
- MSW 3 exports `getResponse` from `msw`; it runs handlers against a `Request` without a worker. If it does not fit, wrap the product fetch in the frame page and record the choice under Decisions; never alias `web/src/api/fetcher.ts`.
- The app reads the browser time zone for the sidebar hint (frame 93). Set it for the frame page only, not for the gallery.
- Keep the request list small: a frame task adds the requests its frames need.

## Report

### What changed

- Part A (`b5e5a80`): the request list `web/mockups/fixtures/requests.json` covers session, meta, settings, Telegram status, projects, Agenda and the «Работа» and «Дом» Boards for the `seed` instance, plus the same six basics for `fresh`. The recorder `internal/httpapi/mockfixtures_test.go` (build tag `mockfixtures`) starts `newTestAPI` per instance. For `seed` it also runs `seed.Run` at the harness clock. It then reads every name through the API (Projects, Columns as `Project/Column`, Cards, Archived Tasks with paging, Attachments) and resolves `{kind:name}` placeholders. Into `recorded/<instance>/` it writes:
  - `index.json`: method, resolved path, query, status, Content-Type, body file;
  - one body file per answer: JSON indented, any other body byte for byte;
  - `ids.json`.
  It clears the recorded folder first, so a removed request leaves no stale file. New task: `go tool task mockups:fixtures`.
- Part B (`e00cbb3`):
  - `web/vite.mockups.config.ts`: root `web/mockups`, `base: './'`, port 5174, output `web/mockups/dist/`. It exports the planned override resolver `plannedOverrides`; `@product/<path>` reaches the original module. `web/tsconfig.mockups.json` is referenced from `web/tsconfig.json`.
  - The frame page `frame.html` → `src/frame/main.tsx` installs the clock, the time zone, the color scheme and the fixture API, and only then loads `FrameApp.tsx`. `FrameApp.tsx` has the `main.tsx` providers with a fresh `createQueryClient()`, `createMemoryRouter(routes, { initialEntries: [frameUrl] })`, `setUnauthorizedHandler` and `installSubmitShortcut`.
  - The fixture API (`src/fixtures/api.ts`): `window.fetch` sends same-origin `/api/*` requests to MSW `getResponse`, with one `http.all` handler over the recorded files. A GET without a recording answers a 404 Problem and logs the warning `[mockups] no recording: …`. PATCH/PUT answer the recorded GET of the same path; other writes answer 204. Per-request overrides set the status, the Problem code, a delay (ms or `infinite`) or another recording.
  - The registry `src/frames/` (types, `pilot.ts`, `registry.ts`) holds the pilot frames. Play steps (`src/frame/play.ts`) run in the page with Testing Library + user-event. The page sets `<html data-frame-ready>` once the frame is idle.
  - Guard test: `src/planned.test.ts`.
- Part C:
  - The gallery (`index.html`, `src/gallery/`): rows in registry order; columns D light / D dark / M light / M dark; empty cells; lazy iframes (IntersectionObserver); a zoom slider; a filter by ID prefix or phase letter; the caption `<ID> <D|M> <light|dark>`.
  - The frame viewer `#/view/<ID>/<slug>`: previous/next links and the ←/→ keys.
  - Tasks `mockups`, `mockups:build`, `mockups:shots`. `web/mockups/scripts/shots.ts` runs on Node 24 type stripping: `vite preview` on 5175, then one Chromium context per variant with its viewport, `colorScheme` and `timezoneId`, and the play steps through Playwright. It fails on any `[mockups]` warning or page error.
  - The guard test `src/frames/registry.test.ts`; `.gitignore`; A-3 (tree + two rules); A-4 (four rows); the README section «Макеты».

### Decisions

- Recorded folder layout: `index.json` plus one body file per request (`get_projects_2_board.json`, `get_timesheet__week-2026-W42.json`); `ids.json` per instance (`recorded/<instance>/ids.json`).
- Placeholders: a frame URL uses `<name>`, looked up across Projects, Tasks, Attachments and Columns, and a name must match exactly one. Override and recording paths use the `requests.json` form `{kind:name}`.
- Clock: `Date` is replaced by a constructor that shifts `new Date()` and `Date.now()` by the seed `now` (08:00 UTC) minus the page load time. A Date built from a value is untouched.
- Time zone: `Intl.DateTimeFormat` and `Date#toLocale*String` use the frame zone when the call gives no `timeZone` option. Date's local getters keep the machine zone, because the product formats every date through `Intl` with the Owner zone (A-14.5). `mockups:shots` also sets the Playwright `timezoneId`.
- Color scheme: a fake `matchMedia('(prefers-color-scheme: …)')` and an in-memory `MantineColorSchemeManager`. Every frame starts on «Авто». The gallery iframes share one localStorage, so the in-memory manager keeps them from changing each other's scheme.
- Importing `routes` from `web/src/router.tsx` also creates the product's browser router (a module side effect). The frame renders only the memory router, and `web/src` stays untouched.
- The planned override guard uses the TypeScript checker (`getExportsOfModule`), so type exports count too. The build half of AC-6 runs a real `vite build` of a temp entry with `plannedOverrides()`, before and after it writes the test override `planned/src/lib/duration.ts`.
- The registry guard treats `design-only` rows (39, 81) as "any variant", because their Files column names none. 063 and 065 settle those rows.
- The gallery and viewer chrome use inline styles and English labels: developer text, not product copy. Zoom and filter are kept in localStorage inside try/catch.
- Three hand-written files are outside the Files table, within the AGENTS.md limit of 3:
  - `web/biome.json`: excludes `mockups/dist` and the generated `mockups/fixtures/recorded`;
  - `web/vitest.config.ts`: adds `mockups/src/**/*.test.{ts,tsx}`, so the guard tests run in `verify`;
  - `web/mockups/src/frame/play.ts`: the play runner, a `.ts` file next to the `*.tsx` files of `frame/`.
- No dependency was added.

### Deviations

- None from In scope. The request list has no Attachment request: the pilots need none, and the task says to keep the list small. The recorder's binary path and its `{task:…}` / `{attachment:…}` placeholders were tested once with temporary entries, which were then removed and the folder recorded again:
  - `/tasks/{task:Написать ТЗ на лендинг}/attachments`;
  - `/attachments/{attachment:макет-лендинга.png}`, which wrote a 1200×800 PNG body file;
  - `timesheet?week=2026-W42`.

### Follow-ups

- Brief §13 row 20 says "four full Columns, «Готово» cut at the right edge". At 1440×900 the product shows three full Columns and cuts «На проверке» (sidebar 240 + 16 px, Columns 300 + 12 px each). The real app does the same, so this is a brief/product question for the Owner, not a mockup defect.
- On the first page load after a fresh `go tool task mockups`, Vite can answer 504 "Outdated Optimize Dep" once while it pre-bundles. The page reloads by itself, and the static build does not have this.

### Acceptance criteria and oracles

| AC | Oracle and evidence |
|---|---|
| AC-1 | Verify commands + `git status`. Two runs of `go tool task mockups:fixtures` gave the same SHA-1 for every file in `recorded/`, and `git status --short web/mockups/fixtures/recorded` is empty after a re-run on the committed tree. |
| AC-2 | seed.md "Expected derived values" and its project tables, compared with the recorded files. «Работа»: Бэклог 2, Сделать 2, В работе 1, На проверке 1, Готово 1 (Final), Отменено 1 (Final); «Обновить презентацию для клиента» 180/120; «Написать ТЗ на лендинг» 2 Attachments. «Дом»: Сделать 4, В работе 1, Готово 1 (Final, archivedCount 1); «Купить продукты на неделю» 2/5; «Починить кран на кухне» 1/3, 30/60, 1 Attachment. Agenda: overdueTotal 3; overdue «Купить краску», «Обновить презентацию для клиента», «Оплатить коммунальные услуги»; today «Починить кран на кухне» 18:00 and «Созвон с подрядчиком»; upcoming the seven rows D+1…D+7 in seed.md order. Each Project has overdueCount 1. |
| AC-3 | Brief §13 rows 01, 20, 21; the Owner. `mockups:shots` fails on any `[mockups]` warning, and it passed with 7 frame variants. Screens: `01-login-default D light.png` / `M light.png` (10.1 panel); `20-board-work D light.png` / `D dark.png` (title «Работа» + ⋯, search, «Новая задача», 3-line clamp, Board cut at the right edge); `21-board-home D light.png` (ghost «+ Колонка»). |
| AC-4 | Brief §13; the Owner. D/D and M/D have `data-mantine-color-scheme` = `dark`, with the theme control on «Авто» (sun-moon). `21-board-home M light.png` shows the tabs «Сделать 4», «В работе 1», «Готово 1» (check), «+ Колонка», and «Сделать» shown. |
| AC-5 | seed.md (D-1 = «Вчера», D+1 = «Завтра», D+5 = «19 окт.»); the Owner. The machine date was 2026-10-25. Playwright runs with `timezoneId` unset, `Pacific/Kiritimati` (UTC+14) and `America/Los_Angeles` gave the same text on all 7 variants: «Вчера, 15:00», «Сегодня, 18:00», «Завтра, 10:00», «19 окт.», and no sidebar zone hint. |
| AC-6 | `web/mockups/src/planned.test.ts`, 3 tests in `verify`. Without an override the build has no marker. With `planned/src/lib/duration.ts` the build has the marker and the original `formatDuration` through `@product/`. An override with only the marker is reported missing `formatDuration` and `parseDuration`. The test override is created and removed inside the test. |
| AC-7 | Screenshot `docs/tasks/044-screens/gallery.png`: rows 01, 20, 21, with empty cells exactly at 01 D/D and M/D, 20 M/L and M/D, 21 D/D. Screenshot `viewer-20-board-work-D-dark.png`: a click opened `#/view/20-board-work/d-dark`, an iframe of 1440×900. The Owner. |
| AC-8 | Verify commands: `go tool task mockups:shots` wrote exactly 7 PNGs into `web/mockups/__screens__/`: `01-login-default D light.png`, `01-login-default M light.png`, `20-board-work D light.png`, `20-board-work D dark.png`, `21-board-home D light.png`, `21-board-home M light.png`, `21-board-home M dark.png`. |
| AC-9 | `grep` after `go tool task build`: `grep -rlE "frameReady\|\[mockups\]\|installFixtureApi\|mockups/\|planned-override\|getResponse" web/dist` finds no file; `grep -rnE "from ['\"][./]*.*mockups" web/src` finds nothing. |
| AC-10 | `vite preview` of `web/mockups/dist` on `0.0.0.0`, opened at `http://172.19.0.1:5176/`: `window.isSecureContext` was false in the gallery and in the frame, all 7 iframes reached `data-frame-ready`, and the console had no warning or error (the run that took `gallery.png`). The Owner confirms on the real LAN host. |

Screenshots (git-ignored, in this worktree): `docs/tasks/044-screens/` (`gallery.png`, `viewer-20-board-work-D-dark.png` and the 7 variant PNGs); `web/mockups/__screens__/` (the same 7).

The Design spec was `none`: the pilot frames come from the brief §13 rows and the `docs/design/README.md` frame table, as the task says. No `.pen` file was opened.
