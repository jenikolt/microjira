# 032 — E2E smoke flows and design screenshots

## Context

A-15 and A-4 define the last test layer: Playwright 1.64 (Chromium only) against the built binary on a fresh temp data dir after `microjira seed`, with the real server clock; smoke flows through the real UI; and a screenshot spec that captures the built frames listed in `docs/design/README.md` (equal to brief §13; planned rows of phases A–E are skipped until their phase is built) at 1440×900 and 390×844, light and dark, into `web/e2e/__screens__/` (git-ignored, no pixel diff in v1). Earlier tasks provide everything under test: 001 the `.gitignore` entries `web/e2e/__screens__/` and `web/test-results/` and the `setup` task; 003 the devDependency `@playwright/test` 1.64.0, `"type": "module"` in `web/package.json` and a Vitest `include` limited to `src/**` and `scripts/**`; 005 `go tool task build` (SPA embedded, `bin/microjira{{exeExt}}`); 028 `microjira seed` (docs/spec/seed.md); 008–027 every screen, operation and string the flows touch; 030 the mobile Board and touch menus; 031 the banners of frames 91–92 and `VITE_APP_VERSION` in `build`; 033 the trusted-IP rule of the login throttle; 044 the mockup app, whose `go tool task mockups:shots` writes the reference PNGs of the frames (ADR 0008). This task adds Chromium to `setup:web`, the Playwright config, a global setup that runs four server instances, four seam smoke flows, the frame manifest with a guard against the `docs/design/README.md` frame table (A-15), and the Taskfile tasks `e2e` and `screenshots`. The planning server tasks (051 on) wait for it (P-1).

## Goal

`go tool task e2e` proves the four cross-layer seams on the real binary, and `go tool task screenshots` writes one PNG per brief §13 frame variant.

## Dependencies

- 028, 026, 030 (plan) and 019, 022, 023, 027, 031, 033 are `done`; 019–031 are added because they own frames of the manifest (70–71, 58, 10–12, 80, 91–92), 033 because it changes frame 03. In practice every task 001–050 is done. Assumed facts:
  - 033: an IP that completed a login is trusted and never throttled; every other IP gets 5 failures per 15 minutes. All instances run on `127.0.0.1`, so an instance that global setup logs in can never show frame 03.
  - `go tool task build` writes `bin/microjira{{exeExt}}` (A-4, D11; `bin/microjira.exe` on Windows) with the SPA embedded and one version string in `-X main.version` and `VITE_APP_VERSION` (031).
  - `web/package.json` already has `@playwright/test` 1.64.0 as an exact devDependency and `"type": "module"` (003); `web/vitest.config.ts` includes only `src/**/*.test.{ts,tsx}` and `scripts/**/*.test.mjs` (003), so Vitest never runs `web/e2e/`.
  - `bin/microjira seed` with `MICROJIRA_DATA_DIR` and `MICROJIRA_PASSWORD` fills an empty database with docs/spec/seed.md, sets the Owner time zone to Europe/Moscow and refuses a non-empty one; `bin/microjira serve` reads the A-5 variables and answers `GET /healthz` with 200 once ready.
  - The first page load after login PATCHes a missing time zone and public URL from the browser (009).
  - Every ⋯ ActionIcon has `aria-label` and Tooltip «Действия» (D2, `common.actions`: Card, Column, Project, Agenda row, Archive mobile row, Task modal); only the mobile Burger is «Меню» (003); the header is the `banner` landmark and the sidebar the `navigation` landmark (Mantine `AppShell`). If an implementation differs, adapt the helpers below and record it.
  - Below 48em and under `(hover: none)` the Card ⋯ is always shown and lists the Columns inline (030); the mobile Board shows Column tabs (`role="tab"`).
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Chromium for `@playwright/test` 1.64.0 (installed by 003); `web/playwright.config.ts`.
- Global setup: four instances (`smoke` seeded, `screens` seeded, `fresh` empty, each logged in through the API; `throttle` empty and never logged in); teardown.
- Smoke spec with the four seam flows of the plan (a flow that a lower layer can prove is not an e2e test); screenshot spec driven by a typed frame manifest plus two guard tests.
- Taskfile: `e2e`, `screenshots`, Chromium in `setup:web`; README commands.

## Out of scope

- Pixel diff (A-15: none in v1) and CI configuration.
- Design-only frames `39-card-states` and `81-settings-telegram-states` (brief §13).
- A fake Telegram Bot API for the `linked` state of frame 80: brief §13 allows the real state, which is «Бот не настроен» without a token.
- E2E inside `verify` (A-4: `verify` = `gen:check`, `lint`, `test`, `build`).
- Planned frames (State starts with `(phase X)`: 14–18, 34–36, 45–48, 72–73, 82–83): the product has no phase yet, so `BUILT_PHASES` is empty; the web task of each phase adds its letter and its frames. Planned changes inside a v1 row (for example «(phase C1) sidebar» in 10) are not captured either: the real app shows its v1 state.
- The "both banners at once" state (031 Report): brief §6.1 gives the rule («offline on top»), but no frame of brief §13 draws it.
- The mockup app and `mockups:shots` (044): this task reads their output only as the AC-6 reference.
- Product fixes: a flow that fails because of a product bug is a question, not a fix here (see Notes).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/playwright.config.ts` | create | runner config |
| `web/e2e/instances.ts` | create | instances, ports, paths, password |
| `web/e2e/global-setup.ts` | create | start, seed, log in; teardown |
| `web/e2e/helpers.ts` | create | API helpers, locators, dates, paste |
| `web/e2e/smoke.spec.ts` | create | four seam flows |
| `web/e2e/frames.ts` | create | frame manifest (brief §13) |
| `web/e2e/screenshots.spec.ts` | create | guards + one test per frame variant |
| `Taskfile.yml` | modify | Part A: Chromium in `setup:web`, `e2e`; Part B: `screenshots` |
| `README.md` | modify | Part A: e2e command; Part B: screenshot command |

Generated (do not edit): none; no dependency is added (`@playwright/test` comes from 003). Screenshots and `web/test-results/` are git-ignored and never committed.

## Contracts

### API

Used through Playwright `APIRequestContext` with the instance's base URL and storage state (helpers); schemas in `api/openapi.yaml#/components/schemas/…`:

- `login` — `POST /api/v1/auth/login` `{ password }` → 204 + session cookie (P-17); global setup only.
- `listProjects` — `GET /api/v1/projects` → `Project[]`; find a Project by `name`.
- `getBoard` — `GET /api/v1/projects/{projectId}/board` → `Board`; Column ids by `name`, Task ids by Card `title`.
- `listArchive` — `GET /api/v1/projects/{projectId}/archive` → `ArchivePage`; Archived Task id by `items[].title`.
- `getTask` — `GET /api/v1/tasks/{taskId}` → `Task` (`version`, `deadlineDate`, `spentMinutes`, `completedAt`, `columnId`).
- `updateTask` — `PATCH /api/v1/tasks/{taskId}` `{ version, title }` → 200 (frame 54 "second tab").
- `getAgenda` — `GET /api/v1/agenda` → `Agenda`; `taskId` of every item of `overdue`, `today`, `upcoming`.
- `completeTask` — `POST /api/v1/tasks/{taskId}/complete` → 200 (frame 12), no body and no `Content-Type` (A-8).
- `listAttachments` — `GET /api/v1/tasks/{taskId}/attachments` → `Attachment[]`.
- `updateSettings` — `PATCH /api/v1/settings` `{ publicUrl }` (`SettingsPatch`) → 200 `Settings` (frame 80, A-15).

Any other status fails the helper with the status and body in the message.

### UI

**Instances** (`web/e2e/instances.ts`): `PASSWORD = 'e2e-password-1'`; `smoke` port 18480 (seeded, smoke flows), `screens` port 18481 (seeded, screenshots), `fresh` port 18482 (no seed: frames 01, 02 and 13), `throttle` port 18483 (no seed, no login, no storage state: frame 03 only; 033); `E2E_ROOT = path.join(os.tmpdir(), 'microjira-e2e')`; data dir `<E2E_ROOT>/<name>/data`, log `<E2E_ROOT>/<name>/server.log`, storage state `<E2E_ROOT>/<name>.auth.json`; `WEB_DIR` from `fileURLToPath(new URL('..', import.meta.url))`, `REPO_DIR` = its parent, `SCREENS_DIR = <WEB_DIR>/e2e/__screens__`; `binaryPath()` = `<REPO_DIR>/bin/microjira.exe` on `win32`, else `<REPO_DIR>/bin/microjira`; `baseURL(name)` = `http://127.0.0.1:<port>`.

**Global setup** (`export default async function globalSetup(config: FullConfig)`, returns the teardown function; Playwright 1.64 calls a returned function after all tests):

1. Remove `E2E_ROOT` and `SCREENS_DIR` (`fs.rmSync(…, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 })`), create both.
2. Missing `binaryPath()` → throw `run "go tool task e2e" (it builds bin/microjira first)`.
3. Environment per instance: `process.env` without every `MICROJIRA_*` variable, plus `MICROJIRA_DATA_DIR`, `MICROJIRA_LISTEN_ADDR=127.0.0.1:<port>`, `MICROJIRA_PASSWORD`, `MICROJIRA_LOG_LEVEL=warn`.
4. Seeded instances: `spawnSync(bin, ['seed'], { env, encoding: 'utf8' })`; a non-zero status throws with its stderr.
5. `spawn(bin, ['serve'], { env, stdio: ['ignore', log, log], windowsHide: true })`; poll `fetch('<baseURL>/healthz')` every 200 ms until 200, at most 20 s; an early exit or the timeout throws with the last 2 000 characters of the log.
6. Every instance except `throttle`: `request.newContext({ baseURL })`, `post('/api/v1/auth/login', { data: { password } })`, expect 204, `storageState({ path })`, `dispose()`.
7. On any error: kill the servers already started, then rethrow. Teardown: `child.kill()` for each, wait for `exit` (at most 10 s each), close the log handles, remove `E2E_ROOT` with the retry options of step 1.

**Config** (`web/playwright.config.ts`, no Node API): `testDir: './e2e'`, `testMatch: '*.spec.ts'`, `globalSetup: './e2e/global-setup.ts'`, `fullyParallel: false`, `workers: 1`, `retries: 0`, `timeout: 60_000`, `expect: { timeout: 10_000 }`, `reporter: [['list']]`, `outputDir: 'test-results'`, `use: { browserName: 'chromium', locale: 'ru-RU', timezoneId: 'Europe/Moscow', viewport: { width: 1440, height: 900 }, trace: 'retain-on-failure' }`.

**Helpers** (`web/e2e/helpers.ts`): `apiFor(name)` returning `{ projectId(name), columnId(project, column), taskId(project, title), archivedTaskId(project, title), task(id), patchTask(id, body), patchSettings(body), agendaTaskIds(), completeTask(id), attachments(taskId), dispose() }` with type-only imports from `../src/api/gen/model`; `item(page, text)` = `page.getByText(text, { exact: true }).locator('xpath=ancestor::*[.//button[@aria-label="Действия"]][1]')` (the nearest Card, Column header or row that holds a ⋯, D2); `menuOf(scope)` = `scope.getByRole('button', { name: 'Действия' })`; `headerMenu(page)` = `page.getByRole('banner').getByRole('button', { name: 'Действия' })` (the Project ⋯); `burger(page)` = `page.getByRole('banner').getByRole('button', { name: 'Меню' })` (the mobile Burger, 003); `todayIn(tz)` = `new Intl.DateTimeFormat('en-CA', { timeZone: tz }).format(new Date())`; `addDays(date, n)` on `YYYY-MM-DD` via `Date.UTC`; `isoWeek(date)` → `YYYY-Www` (Notes); `PNG_1X1` = `'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=='` (a 1×1 PNG; Go sniffs `image/png`, `DecodeConfig` 1×1); `pasteImage(page)` dispatches on `.ProseMirror` a `ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true })` whose `DataTransfer` holds `new File([bytes], 'e2e.png', { type: 'image/png' })` built in the page from `PNG_1X1` with `atob`.

**Smoke flows** (`web/e2e/smoke.spec.ts`; `test.use({ baseURL: baseURL('smoke'), storageState: <smoke auth file> })`; the flows that need a Task use their own seed Task of «Дом», so the order does not matter):

| Test | Steps | Expect |
|---|---|---|
| "login redirects to /login and back" | own `describe` with `storageState: { cookies: [], origins: [] }`; goto `/`; fill label «Пароль» with `PASSWORD`; click «Войти» | first URL matches `/\/login\?next=/`; then URL is `<base>/` and heading «Сроки» is visible |
| "drag a Card into the Final column" | Board «Дом»; mouse down on the center of `item(page, 'Записаться к стоматологу')`, move 10 px (5 steps), move to the «Готово» header text center + 80 px down (20 steps), up | `expect.poll` on `getTask`: `columnId` = «Готово» id and `completedAt` not null |
| "paste an image into the Description" | open «Разобрать балкон»; click `.ProseMirror`; `pasteImage(page)` | `.ProseMirror img[src^="/api/v1/attachments/"]` visible; `expect.poll` `attachments(id).length` = 1 |
| "deep link /tasks/:id opens the modal" | goto `/tasks/<id of «Починить кран на кухне»>` | URL ends with `` `/projects/${homeId}?task=${id}` `` (`homeId` = id of «Дом»); the dialog shows «Починить кран на кухне» |

Six flows of the first draft moved to a lower layer (A-15): «create a Project» — `web/src/features/projects/ProjectModal.test.tsx`; «quick add keeps the input open» — `web/src/features/board/QuickAdd.test.tsx`; «set a Deadline preset» and «add a Time entry» — `web/src/features/task/TaskModal.test.tsx`; «archive and restore a Task» — the archive Go tests (021) and the Archive components; «complete a Task from the Agenda» — the `completeTask` Go tests and the Agenda components (023). Do not add them back: e2e covers seams, not logic.

**Frame manifest** (`web/e2e/frames.ts`): `type Variant = 'D/L' | 'D/D' | 'M/L' | 'M/D'`; `export const BUILT_PHASES: string[] = []` (A-15; the web task of phase X adds `'X'`); `interface Frame { id: string; variants: Variant[]; instance: 'screens' | 'fresh' | 'throttle'; auth: boolean; destructive?: true; fullPage?: true; timezoneId?: string; run(f: FrameRun): Promise<void> }` with `FrameRun = { page: Page; context: BrowserContext; api: Api; mobile: boolean }`. `run` navigates, acts and waits for the "Ready" locator to be visible. Default instance `screens` with `auth: true`; `<Дом>` = `api.projectId('Дом')`, `<T>` = `api.taskId(project, T)`. One entry per row, in brief §13 order:

| ID | Variants | Route | Actions before the screenshot | Ready |
|---|---|---|---|---|
| 01-login-default | D/L, M/L | `fresh`, no auth: `/login` | — | button «Войти» |
| 02-login-error | D/L | `fresh`, no auth: `/login` | fill «Пароль» `wrong-password`, click «Войти» | «Неверный пароль» |
| 03-login-throttled | D/L | `throttle`, no auth: `/login` | repeat at most 6 times: fill `wrong-password`, click «Войти», wait for an error text; stop when it starts with «Слишком много попыток» | text `/^Слишком много попыток/` |
| 10-agenda-default | D/L, M/L | `/` | — | «Купить краску» |
| 11-agenda-row-menu | D/L | `/` | hover `item(page, 'Купить краску')` (A-15 hover state), click its `menuOf` | menuitem «Готово» |
| 12-agenda-empty | D/L | `/`, `destructive` | before goto: `completeTask` for every `agendaTaskIds()` | «Ближайших сроков нет» |
| 13-agenda-no-projects | D/L | `fresh`, auth: `/` | — | «Проектов пока нет» |
| 20-board-work | D/L, D/D | `/projects/<Работа>` | — | «Подготовить отчёт за квартал» |
| 21-board-home | D/L, M/L, M/D | `/projects/<Дом>` | — | desktop «Починить кран на кухне»; mobile tab `/^Сделать/` with `aria-selected="true"` and «Разобрать балкон» |
| 22-board-renovation | D/L | `/projects/<Ремонт>` | — | «Демонтаж старой плитки» |
| 23-board-filter-overdue | D/L | `/projects/<Дом>?due=overdue` | — | «Сбросьте фильтр, чтобы перетаскивать задачи» |
| 24-board-search-empty | D/L | `/projects/<Дом>?q=пылесос` | — | «Ничего не найдено» |
| 25-board-loading | D/L | `/projects/<Работа>` | before goto: `page.route('**/api/v1/projects/*/board')` waits on a promise released after the screenshot, then `route.continue()` | first `.mantine-Skeleton-root` |
| 26-board-error | D/L | `/projects/<Работа>` | before goto: that route answers `route.fulfill({ status: 500, contentType: 'application/problem+json', body: '{"type":"about:blank","title":"Internal Server Error","status":500,"code":"internal"}' })` | «Не удалось загрузить доску» (timeout 20 s) |
| 27-board-quick-add | D/L | `/projects/<Дом>` | click the first «Добавить задачу» | focused input with placeholder «Название» |
| 28-board-column-menu | D/L | `/projects/<Дом>` | ⋯ of `item(page, 'Готово')` | menuitem «Переименовать» |
| 29-board-card-menu | D/L, M/L | `/projects/<Работа>` | desktop: hover `item(…, 'Написать ТЗ на лендинг')`, its ⋯, hover menuitem «Переместить»; mobile: tap tab `/^Сделать/`, tap the Card's ⋯ | menuitem «Бэклог» (mobile also text «Переместить») |
| 30-board-column-delete | D/L | `/projects/<Дом>` | ⋯ of «Сделать», menuitem «Удалить» | «Удалить колонку?» |
| 31-board-final-confirm | D/L | `/projects/<Дом>` | ⋯ of «Готово», menuitemcheckbox «Финальная колонка» | button «Подтвердить» |
| 32-board-archive-all | D/L | `/projects/<Дом>` | ⋯ of «Готово», menuitem «Архивировать все» | «Архивировать 1 задачу?» |
| 33-board-project-menu | D/L | `/projects/<Дом>` | `headerMenu(page)` | menuitem «Редактировать проект» |
| 40-project-new | D/L | `/` | in `navigation` click «Проект» (exact) | dialog «Новый проект» |
| 41-project-delete | D/L | `/projects/<Ремонт>` | `headerMenu(page)`, menuitem «Удалить проект» | dialog «Удалить проект?» |
| 50-task-modal | D/L, D/D, M/L, M/D | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | — | «Осталось 2 ч 15 мин» and the first `.ProseMirror img` |
| 51-task-modal-checklist | D/L | `/projects/<Дом>?task=<Починить кран на кухне>` | — | «Купить картридж» |
| 52-task-deadline-picker | D/L | as 51 | click the dialog button whose name contains «Сегодня, 18:00» | «Указать время» |
| 53-task-overrun | D/L | `/projects/<Работа>?task=<Обновить презентацию для клиента>` | — | «Перерасход 1 ч» |
| 54-task-conflict | D/L | as 50, `destructive` | after load: `task(id)`, then `patchTask(id, { version, title: 'Написать ТЗ на лендинг (v2)' })`; in the page click the Title, select all (`ControlOrMeta+A`), type `Написать ТЗ на лендинг для акции`, press Enter | «Задача изменена в другом окне» |
| 55-task-archived | D/L | `/projects/<Дом>/archive?task=<archived «Вызвать мастера по стиральной машине»>` | — | «Задача в архиве» |
| 56-task-lightbox | D/L | as 50 | click the thumbnail of the Attachments panel item «макет-лендинга.png»: `dialog.getByText('макет-лендинга.png', { exact: true }).locator('xpath=ancestor::*[.//img][1]').locator('img')` (the file name is text only in the panel) | dialog named «макет-лендинга.png» |
| 57-task-delete | D/L | as 50 | `menuOf(page.getByRole('dialog'))` (Task modal header ⋯ «Действия»), menuitem «Удалить» | «Удалить задачу?» |
| 58-task-move-project | D/L | as 50 | `menuOf(page.getByRole('dialog'))`, menuitem «Переместить в проект…» | dialog «Переместить в проект» |
| 59-task-new | D/L | `/projects/<Работа>` | button «Новая задача» in `banner` | dialog «Новая задача» |
| 60-archive-list | D/L, M/L | `/projects/<Дом>/archive` | — | «Вызвать мастера по стиральной машине» |
| 61-archive-empty | D/L | `/projects/<Работа>/archive` | — | «В архиве пусто» |
| 70-timesheet-week | D/L, M/L | `/time` (the current week; brief `2026-W42` is the reference-now week) | — | «Итого за неделю» |
| 71-timesheet-empty | D/L | `/time?week=<isoWeek(addDays(todayIn('Europe/Moscow'), 7))>` | — | «За эту неделю записей нет» |
| 80-settings | D/L, D/D, M/L, M/D | `/settings`, `fullPage` | before goto: `patchSettings({ publicUrl: 'http://192.168.1.10:8080' })` (A-15); «Последняя копия: нет» is the expected difference from the mockup (no backup is placed) | «О программе» |
| 90-not-found | D/L | `/nope` | — | «Страница не найдена» |
| 91-banner-offline | D/L | `/projects/<Дом>` | wait for «Починить кран на кухне»; `context.setOffline(true)`; `page.evaluate(() => window.dispatchEvent(new Event('offline')))` | «Нет связи с сервером» |
| 92-banner-new-version | D/L | `/projects/<Дом>` | before goto: `page.route('**/api/v1/meta')` → `route.fulfill({ json: { version: 'e2e-new-version', serverTime: Date.now() } })` | «Доступна новая версия» |
| 93-tz-hint | D/L | `/`, `timezoneId: 'Europe/Berlin'` | — | «Время показано в поясе Europe/Moscow» |
| 94-mobile-drawer | M/L | `/` | `burger(page)` (the Burger «Меню») | «Журнал времени» inside `[role="dialog"]` |

**Screenshot spec** (`web/e2e/screenshots.spec.ts`), tests in this order:

1. "manifest matches docs/design/README.md" (A-15): read `<REPO_DIR>/docs/design/README.md`, take its frame table (`| ID | Files | Route + query | State | …`), skip rows whose Route + query or State cell says `design-only`, skip rows whose State cell starts with `(phase X)` (trimmed; `X` is the text up to `)`) unless `X` is in `BUILT_PHASES`, and map each `<ID>.<desktop|mobile>.<light|dark>.png` name in the Files cell to a variant (`desktop.light` D/L, `desktop.dark` D/D, `mobile.light` M/L, `mobile.dark` M/D). Expect the same ids and variants as `FRAMES` (order ignored); the failure message names missing and extra ids. If `docs/design/README.md` is missing or has no such table, stop and write `docs/tasks/032-e2e-screenshots.questions.md` (AGENTS.md, Ambiguity).
2. One test per frame and variant, named `` `${id} ${variant}` ``: non-destructive frames in manifest order, then `54-task-conflict`, then `12-agenda-empty`. Each opens `browser.newContext({ baseURL, storageState (auth only), locale: 'ru-RU', timezoneId: frame.timezoneId ?? 'Europe/Moscow', colorScheme: light|dark, viewport })` with desktop `{ width: 1440, height: 900 }` or mobile `{ width: 390, height: 844 }, isMobile: true, hasTouch: true`; runs `frame.run`; waits 300 ms; `page.screenshot({ path: <SCREENS_DIR>/<id>.<desktop|mobile>.<light|dark>.png, fullPage: frame.fullPage ?? false, animations: 'disabled', caret: 'hide' })`; closes the context in `finally`.
3. "every frame file exists": the `.png` names in `SCREENS_DIR` equal the 57 expected names.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — runner and smoke | 1–9 | AC-2 | 7 |
| B — screenshots | 10–15 | AC-1, AC-3–AC-6 | 4 |

- After A: `go tool task e2e` builds the binary, starts the four instances and passes the four smoke flows; `go tool task verify` is green.
- After B: `go tool task screenshots` writes the 57 PNG files and `go tool task e2e` runs smoke flows and screenshots; `go tool task verify` is green; the Report is written.

## Steps

1. In `web/`: `npx playwright install chromium` (the package itself is 003's devDependency).
2. In `Taskfile.yml`: add `npx playwright install chromium` after `npm ci` in `setup:web` (`setup` calls it; A-4); add `e2e` (`dir: web`; cmds `- task: build`, `- npx playwright test`).
3. Create `web/e2e/instances.ts`.
4. Create `web/e2e/global-setup.ts`.
5. Create `web/playwright.config.ts`.
6. Create `web/e2e/helpers.ts`.
7. Create `web/e2e/smoke.spec.ts`.
8. Run `go tool task e2e` until the smoke flows pass.
9. In `README.md` (development section), add `go tool task e2e` (build, then every Playwright spec; run `go tool task setup` once for Chromium); run the Part A Verify lines.
10. In `Taskfile.yml`, add `screenshots` (`dir: web`; cmds `- task: build`, `- npx playwright test e2e/screenshots.spec.ts`).
11. Create `web/e2e/frames.ts`.
12. Create `web/e2e/screenshots.spec.ts`.
13. Run `go tool task screenshots` until every test passes; look at each PNG once.
14. In `README.md`, add `go tool task screenshots` (only the screenshots, into `web/e2e/__screens__/`).
15. Run the Part B Verify lines (they prove AC-1 and AC-3–AC-5); write the Report with the screenshots of AC-6.

## Acceptance criteria

- AC-1: global setup starts `smoke`, `screens`, `fresh` and `throttle` from `binaryPath()` (`bin/microjira{{exeExt}}`) on fresh temp data dirs (`smoke` and `screens` seeded) and stores a logged-in session for each except `throttle`. Proof: `web/e2e/smoke.spec.ts` "drag a Card into the Final column" (`smoke` session), `web/e2e/screenshots.spec.ts` "10-agenda-default D/L" (`screens` session, seed data), "13-agenda-no-projects D/L" (`fresh` session, no seed) and "03-login-throttled D/L" (`throttle`, an IP that never logged in).
- AC-2: the four smoke flows pass. Proof: `web/e2e/smoke.spec.ts` "login redirects to /login and back", "drag a Card into the Final column", "paste an image into the Description", "deep link /tasks/:id opens the modal".
- AC-3: the manifest has exactly the frames and variants of the `docs/design/README.md` frame table without the design-only rows and the planned rows of phases outside `BUILT_PHASES` (empty here: 43 frames, 57 variants; the table also has 16 planned frames with 21 variants and 5 design-only rows). Proof: `web/e2e/screenshots.spec.ts` "manifest matches docs/design/README.md".
- AC-4: each of the 57 frame variants is captured after its Ready locator is visible. Proof: the tests `"<ID> <variant>"` in `screenshots.spec.ts`.
- AC-5: `web/e2e/__screens__/` holds exactly the 57 files `<ID>.<desktop|mobile>.<light|dark>.png`. Proof: `screenshots.spec.ts` "every frame file exists".
- AC-6 (visual): the Report contains `20-board-work.desktop.dark.png`, `21-board-home.mobile.light.png`, `29-board-card-menu.mobile.light.png`, `50-task-modal.mobile.dark.png`, `80-settings.desktop.light.png` and `92-banner-new-version.desktop.light.png` from `web/e2e/__screens__/`, each next to its mockup `<ID> <D|M> <light|dark>.png` from `go tool task mockups:shots` (`web/mockups/__screens__/`, ADR 0008), taken at the same commit. The mockup shows the seed `now` (2026-10-14 11:00) and the real app the run date: dates differ, layout must not.

## Verify

After Part A:

```
go tool task setup
go tool task e2e
go tool task verify
```

After Part B:

```
go tool task screenshots
go tool task e2e
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `@playwright/test` is still exactly `1.64.0` in `web/package.json` (devDependencies) and `web/package-lock.json` (003); no package is added.
- After `go tool task e2e` no `microjira` process is left and `<os.tmpdir()>/microjira-e2e` is gone (the Report says how it was checked, for example `Get-Process microjira`).
- `go tool task e2e` and `go tool task screenshots` pass in PowerShell on the Windows dev machine.
- `go tool task e2e` runs the four smoke flows, and the whole e2e run stays under 5 minutes.
- No screenshot, storage state or `test-results` file is committed.

## Notes for the worker

- The task is above one commit budget (9 hand-written files but about 900 lines), so it runs in the two Parts above, one commit each, without asking (D1).
- The smoke suite has four flows on purpose (A-15): one per seam that no lower layer reaches. Do not add a flow for behavior that a Go test or a component test proves. A flow that fails twice in a row is deleted or made deterministic; the suite stays under 5 minutes.
- Spec decisions taken here (record them): A-4 makes `e2e` run `build` before Playwright, so global setup does not build (the plan said it would); the screenshot spec captures the variants listed in the Files column of `docs/design/README.md` (A-15; brief §14 makes that table equal to §13: 57 files without the design-only rows); four instances instead of one, because the login throttle (A-8: 5 failures per IP in 15 minutes, in memory) and frames 12 and 54 change server state, and because a logged-in IP is never throttled (033), so frame 03 needs an instance that nobody logs in to.
- Windows: `binaryPath()` adds `.exe` on `win32` (`build` writes `bin/microjira{{exeExt}}`, A-4). `child.kill()` is `TerminateProcess` there (no graceful shutdown; the data is temporary). Deleting the temp root can fail for a moment after the kill: keep `maxRetries`.
- Clean environment: a developer shell may hold a real `MICROJIRA_TELEGRAM_TOKEN`; a second poller on the same token makes Telegram answer 409 to the real Instance (A-11). Removing every `MICROJIRA_*` variable before adding the e2e ones prevents it.
- No `@types/node` in A-2: do not add `e2e/` to any tsconfig; Playwright transpiles the files itself and Biome still lints them (`npx biome check --write e2e playwright.config.ts` formats them). `playwright.config.ts` uses no Node API, so it also passes `tsc -b` if a 003 tsconfig picks it up. `web/e2e/**` is outside `web/src`, so Russian locators are allowed there (A-14.9).
- Real clock: dates on the screenshots are relative to the run, not to the mockup reference 2026-10-14; frame 03 shows the real `retryAfterSeconds` in minutes (about 15, the mockup shows 12).
- `isoWeek(date)`: take the UTC date, `dow = getUTCDay() || 7`, move to Thursday with `+ (4 - dow)` days, `year` = that Thursday's UTC year, `week = 1 + Math.floor((thursday - Date.UTC(year, 0, 1)) / 604_800_000)`, format `` `${year}-W${String(week).padStart(2, '0')}` ``.
- Playwright 1.64: a function returned by `globalSetup` runs as the teardown (checked in the package source); `hasTouch: true` makes `(hover: none)` match in Chromium, which turns on the 030 touch menus; `colorScheme` drives Mantine «Авто»; `reporter: [['list']]` creates no `playwright-report/`; `route.fulfill({ json })` sets `application/json`.
- dnd-kit's `PointerSensor` needs real intermediate moves: use `page.mouse` with `steps`, not `locator.dragTo` without them.
- The paste flow uses a synthetic `ClipboardEvent`; never use `navigator.clipboard` (A-8).
- Ports 18480–18483 must be free; a running `go tool task dev` does not use them.
- `import.meta.url` works because `web/package.json` has `"type": "module"` (003).
- Every ⋯ is «Действия» (D2); «Меню» is only the mobile Burger. Never locate a ⋯ by «Меню».
- Vitest stays off `web/e2e/`: 003's `include` lists only `src/**` and `scripts/**`; do not edit `web/vitest.config.ts`.
- When a flow fails because the product misbehaves, do not change product code here: write `docs/tasks/032-e2e-screenshots.questions.md` with the failing flow, the observed behavior and the rule it breaks (AGENTS.md, Ambiguity: task scope).
- Another agent may append frames to brief §13 and `docs/design/README.md`; a planned row (`(phase X)`) is skipped by the guard, any other new row fails it until it is added to `frames.ts` with its variants. Never rename a frame id.
- The frame registry `web/mockups/src/frames/` (044) holds a route and play steps for every frame. Read it for the reach steps, but do not import it: it targets the fixture API, and `frames.ts` drives the real binary.

## Report

### What changed

- Part A (`329b0cf`): `Taskfile.yml` (`setup:web` runs `npx playwright install chromium` after `npm ci`; new `e2e`), `web/playwright.config.ts`, `web/e2e/instances.ts`, `web/e2e/global-setup.ts`, `web/e2e/helpers.ts`, `web/e2e/smoke.spec.ts`, `README.md` (section «E2E»), `web/biome.json` (ignores `test-results`).
- Part B: `Taskfile.yml` (`screenshots`), `web/e2e/frames.ts` (43 frames, 57 variants, `BUILT_PHASES = []`), `web/e2e/screenshots.spec.ts` (guard, 57 captures, file guard), `README.md` (`screenshots`).
- No product code, no generated code, no dependency. `@playwright/test` stays `1.64.0` in `web/package.json` and `web/package-lock.json`.

### Decisions

- Spec decisions of the Notes, taken as written: `e2e` runs `build` before Playwright, so global setup does not build; the screenshot spec captures the variants of the `docs/design/README.md` Files column; four Instances (`smoke`, `screens`, `fresh`, `throttle`).
- `apiFor(name)` is synchronous: it opens its `APIRequestContext` lazily on the first call and takes Project names (`columnId('Дом', 'Готово')`). `dispose()` closes it.
- `FrameRun` has one more member, `afterShot(fn)`: frame 25 releases its held `getBoard` request after the screenshot, before the context closes (the task text: "a promise released after the screenshot").
- The Files cell of `docs/design/README.md` lists `desktop.light, mobile.light`, not full `<ID>.….png` names, so the guard reads every `(desktop|mobile).(light|dark)` token of the cell. A row is design-only when its Route + query or State cell says `design-only` (19, 39, 81, 84, 85).
- Ready locators take the first match (`locator.first()`), because some texts show twice (for example the Title on the Board and in the modal).
- Frame 03 waits for the response of each login attempt and stops at the first 429 (the 6th attempt on this run).
- A full-page frame (80) first sets the viewport height to the content height, as `mockups:shots` does, then captures with `fullPage: true`. Without this the fixed sidebar and the wallpaper stopped at 900 px.
- `web/biome.json` ignores `test-results`: Playwright writes `test-results/.last-run.json`, and `biome ci .` failed on its format (`lint:web` of `verify`). One hand-written file beyond the Files table.

### Deviations

- `E2E_ROOT` is `<repo>/tmp/microjira-e2e` (the git-ignored `tmp/`), not `<os.tmpdir()>/microjira-e2e`. On this Windows dev machine `bin/microjira.exe` gets «Access is denied» on every file it creates under `%TEMP%` (`checkWritable`, `os.CreateTemp`), also outside the agent sandbox; `bash touch` and Node can write there, and the same binary seeds a data dir inside the repo. The DoD check "the temp root is gone" applies to `tmp/microjira-e2e`.

### Follow-ups

- A-15 says «Последняя копия» reads «нет» on a fresh Instance. On a run after 03:00 the daily backup catches up at start (`internal/backup/daily.go`), so frame 80 shows «сегодня, HH:MM». The capture is correct; the A-15 sentence holds only before 03:00. Proposal: the Owner updates A-15.
- The Owner may move `E2E_ROOT` back to `os.tmpdir()` if the «Access is denied» is local to this machine (antivirus or policy).

### Acceptance criteria and oracles

| AC | Proof (test) | Oracle |
|---|---|---|
| AC-1 | `smoke.spec.ts` "drag a Card into the Final column" (`smoke` session); `screenshots.spec.ts` "10-agenda-default D/L" (`screens`, seed data), "13-agenda-no-projects D/L" (`fresh`, no seed), "03-login-throttled D/L" (`throttle`, 429 after 5 failures) | `docs/spec/seed.md` (the seed Projects, Columns and Agenda rows the captures show; the empty Instance shows «Проектов пока нет»); `api/openapi.yaml` (`login` 204 + cookie, `getTask`); the throttle rule of A-8 and task 033 |
| AC-2 | `smoke.spec.ts`: "login redirects to /login and back", "drag a Card into the Final column", "paste an image into the Description", "deep link /tasks/:id opens the modal" | `docs/spec/seed.md` (the Tasks «Записаться к стоматологу», «Разобрать балкон», «Починить кран на кухне» of «Дом», «Готово» Final); `api/openapi.yaml` (`getTask` `columnId`/`completedAt`, `listAttachments`, `/api/v1/attachments/{id}` URL); P-15/P-17 routes of `docs/spec/product.md` |
| AC-3 | `screenshots.spec.ts` "manifest matches docs/design/README.md" | the `docs/design/README.md` frame table (43 built frames, 57 variants; 16 planned and 5 design-only rows skipped) |
| AC-4 | the 57 tests `"<ID> <variant>"` of `screenshots.spec.ts` | the Ready texts are the UI copy of `web/src/i18n/ru.ts` and the seed titles of `docs/spec/seed.md`; the frame states of brief §13 |
| AC-5 | `screenshots.spec.ts` "every frame file exists" (57 files) | the `docs/design/README.md` Files column |
| AC-6 | screenshots below | the mockup frames of `web/mockups/src/frames/` approved by the Owner (tasks 044–050), captured by `go tool task mockups:shots`; the Owner |

### Screenshots (AC-6)

Taken in this worktree on 2026-10-26 by `go tool task screenshots` (real app, `web/e2e/__screens__/`) and `go tool task mockups:shots` (mockup, `web/mockups/__screens__/`); the branch does not change `web/mockups/` or `web/src`, so both render the sources of `main` `a75cb5c`.

| Real app | Mockup | Difference |
|---|---|---|
| `20-board-work.desktop.dark.png` | `20-board-work D dark.png` | layout equal; the mockup draws planned phases B and C1 (Tag rows, «Все теги», Pool icon, sidebar «План», «Статистика»), dates differ |
| `21-board-home.mobile.light.png` | `21-board-home M light.png` | layout and tab «Сделать 4» equal; mockup has the phase B/C1/P marks |
| `29-board-card-menu.mobile.light.png` | `29-board-card-menu M light.png` | equal menu, inline Columns under «Переместить», tooltip «Действия»; mockup adds phase R/C1 items |
| `50-task-modal.mobile.dark.png` | `50-task-modal M dark.png` | equal full-screen modal; mockup adds the rows «Повтор», «План», «Важность», «Теги» (phases P, C1, B) |
| `80-settings.desktop.light.png` | `80-settings D light.png` | equal sections; real: «Бот не настроен» (no token, brief §13 allows it), «Последняя копия: сегодня, …» (see Follow-ups); mockup adds phases T, B, A, D sections |
| `92-banner-new-version.desktop.light.png` | `92-banner-new-version D light.png` | equal banner and Board; only dates and the planned sidebar items differ |

All 57 PNG files were looked at once; none shows a broken layout.

### Definition of Done checks

- `go tool task setup`, `go tool task e2e` (63 passed, 1 min 9 s) and `go tool task screenshots` (59 passed, 1 min 6 s) pass in PowerShell; `go tool task verify` passes.
- After `go tool task e2e`: `Get-Process microjira` finds no process and `Test-Path tmp/microjira-e2e` is `False`.
- `git status --porcelain` is empty after the runs: no screenshot, storage state or `test-results` file is committed.
