# 003 — Web scaffold: Vite, React and the Mantine app shell

## Context

The SPA (A-1, A-14) needs a build, lint and test toolchain and the app frame that every UI task fills. 001 provides the repo skeleton: `Taskfile.yml` with Go-only `setup`, `lint`, `test`, `test:go:one`, `build`, `verify`; `.gitignore` (already lists `web/node_modules/`, `web/dist/`, `web/e2e/__screens__/`, `web/test-results/`); `.gitattributes`; `.editorconfig`. This task creates `web/` with every A-2 web package, the configs, the theme of brief §3, the dictionary helpers `t`, `format` and `plural`, the P-19 routes with placeholder pages, the app shell of brief §6 (sidebar, header with title and action slots, theme control, mobile drawer), the test harness, the A-14.9 Cyrillic check, and the web commands in `Taskfile.yml`. Later tasks build on it: 004 adds `lib/dates.ts` and `lib/duration.ts`; 005 embeds `web/dist` and adds `dev`; 006 the API client, MSW and `createQueryClient()`; 008 `/login` and the session guard; 009 the time-zone hint; 010 the Project list and the Board header title; 014 «Новая задача»; 023 the «Сроки» badge; 030 the mobile Board; 031 banners and error boundaries.

## Goal

`go tool task verify` builds, lints and tests a React 19 + Mantine 9 SPA that shows the brief §6 app frame on every P-19 route.

## Dependencies

- 001 is `done`. Assumed facts:
  - `Taskfile.yml` (version '3') has `setup`, `lint`, `test`, `test:go:one`, `build` and `verify` with Go commands only; `verify` runs `lint`, `test`, `build`.
  - `.gitignore` lists `web/node_modules/` and `web/dist/`; `.gitattributes` has `* text=auto eol=lf`.
- Machine: Node 24 and npm 11 on PATH (dev machine: Node 24.20.0, npm 11.19.0), network for `npm install`.
- If 001 used other task names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- npm project `web/`: `package.json` (engines, scripts, every web package of A-2 at its exact version), `package-lock.json`, `.npmrc`, `.node-version`.
- Configs: Vite 8 + React plugin with the A-4 dev proxy, TypeScript 6 (strict, three tsconfig files), PostCSS for Mantine, Biome 2, Vitest 5 + jsdom.
- `index.html` + `public/color-scheme.js` (A-14.1: color scheme without an inline script).
- Theme of brief §3.1–3.3 in `theme/theme.ts` and `theme/global.css`.
- i18n (A-14.4): `ru.ts`, `t.ts`, `plural.ts`.
- `main.tsx` with the A-14.1 provider tree; `router.tsx` with the P-19 routes (placeholders) and the not-found page (brief §10.6).
- App shell (brief §6): `AppLayout`, `AppHeader`, `Sidebar`, `ThemeControl`, header slots.
- Test harness (A-15) and the Cyrillic check (A-14.9) with tests.
- Taskfile tasks `setup:web`, `lint:web`, `test:web`, `test:web:one`, `build:web`, called from `setup`, `lint`, `test`, `build`.

## Out of scope

- `lib/dates.ts`, `lib/duration.ts` and their strings — 004.
- Embedding `web/dist` in the binary, Taskfile `dev`, `.air.toml` — 005.
- `orval.config.ts`, `src/api/*`, generated client, MSW server, `createQueryClient()` with the A-14.1 retry rule, `errors.*` strings, Biome exclusion of `src/api/gen`, Taskfile `gen` — 006.
- `/login` route and page, session guard, the «Выйти» action — 008.
- Time-zone hint, Owner time-zone context, Settings page — 009.
- Project items, «+ Проект» modal, Board page title — 010; «Сроки» badge — 023.
- «Новая задача» and `N`, `lib/hotkeys.ts`, `useIsDesktop` — 014; header search — 020; Task modal and `/tasks/:taskId` resolver — 015.
- `@mantine/tiptap/styles.css` import and editor CSS — 016; mobile Board — 030; banners, error boundaries, `Ctrl+Enter` — 031.
- `npx playwright install chromium` in `setup`, Playwright config — 032.
- `web/src/App.tsx` (A-3) — not created; `main.tsx` holds the provider tree. Record this under Decisions.

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/package.json` | create | engines, scripts, dependencies |
| `web/.npmrc`, `web/.node-version` | create | npm settings, Node 24.21.0 |
| `web/index.html` | create | entry HTML |
| `web/public/color-scheme.js` | create | sets `data-mantine-color-scheme` before React loads |
| `web/vite.config.ts`, `web/vitest.config.ts` | create | build, dev server, tests |
| `web/tsconfig.json`, `web/tsconfig.app.json`, `web/tsconfig.node.json` | create | TypeScript |
| `web/postcss.config.cjs`, `web/biome.json` | create | Mantine PostCSS, lint and format |
| `web/scripts/check-cyrillic.mjs`, `web/scripts/check-cyrillic.test.mjs` | create | A-14.9 check and its test |
| `web/src/main.tsx`, `web/src/router.tsx` | create | providers, routes |
| `web/src/theme/theme.ts`, `web/src/theme/global.css`, `web/src/theme/theme.test.ts` | create | theme and its test |
| `web/src/i18n/ru.ts`, `web/src/i18n/t.ts`, `web/src/i18n/plural.ts`, `web/src/i18n/i18n.test.tsx` | create | dictionary and helpers |
| `web/src/components/AppShell/AppLayout.tsx` | create | layout route element (AppShell, Drawer) |
| `web/src/components/AppShell/AppHeader.tsx` | create | "the header file": Burger, title slot, actions slot, theme control |
| `web/src/components/AppShell/HeaderTitle.tsx` | create | header slots and `PageTitle` |
| `web/src/components/AppShell/Sidebar.tsx` | create | "the sidebar file": navbar and drawer content |
| `web/src/components/AppShell/ThemeControl.tsx` | create | theme menu |
| `web/src/components/AppShell/AppLayout.test.tsx` | create | shell tests |
| `web/src/components/PlaceholderPage.tsx`, `web/src/components/NotFoundPage.tsx` | create | placeholder, brief §10.6 |
| `web/src/test/setup.ts`, `web/src/test/matchMedia.ts`, `web/src/test/render.tsx` | create | test harness |
| `Taskfile.yml` | modify | web tasks |

Generated (do not edit): `web/package-lock.json` (npm).

## Contracts

### API

No HTTP operation. These interfaces are contracts for later tasks; keep the names.

npm scripts in `web/package.json`: `dev` = `vite`; `build` = `vite build`; `test` = `vitest run`; `lint` = `biome ci .`; `typecheck` = `tsc -b`; `check:cyrillic` = `node scripts/check-cyrillic.mjs`; `gen` = `orval --config ./orval.config.ts` (006 adds the config; do not run it here).

i18n (A-14.4):

- `ru.ts`: `export const ru = { … } as const; export type Dictionary = typeof ru;`. Leaves are strings with optional `{name}` placeholders, or `[one, few, many]` tuples for plural forms.
- `t.ts`: `export type MessageKey` = union of the dotted paths of string leaves (tuples excluded); `export function format(template: string, params?: Record<string, string | number>): string` replaces each `{name}` with `String(params[name])` and leaves a placeholder without a param unchanged; `export function t(key: MessageKey, params?: Record<string, string | number>): string` = `format(<leaf>, params)`; a path that does not end at a string throws `Error('i18n: missing key <key>')`.
- `plural.ts`: `export type PluralForms = readonly [one: string, few: string, many: string]`; `export function plural(n: number, forms: PluralForms): string` with one module-level `new Intl.PluralRules('ru')`: `one` → `forms[0]`, `few` → `forms[1]`, every other category → `forms[2]`. A plural phrase is `format(plural(n, ru.<path>), { n })`.

Header slots (`web/src/components/AppShell/HeaderTitle.tsx`):

- `HeaderSlotsProvider` (AppLayout) keeps the title node, the actions node and the number of mounted `HeaderTitle`s. `HeaderTitleSlot` and `HeaderActionsSlot` are rendered by `AppHeader`. `HeaderTitle({ children })` and `HeaderActions({ children })` render `children` into the slots with `createPortal`; `HeaderTitle` registers itself in an effect (count +1, cleanup −1).
- `PageTitle({ children })` = Mantine `Title order={1}`, `fz={{ base: 16, sm: 20 }}`, `lh={{ base: '24px', sm: '28px' }}`, `lineClamp={1}` (brief §4, 6.2).
- `export interface RouteHandle { titleKey?: MessageKey }`. Static title: `HeaderTitleSlot` takes `titleKey` from the deepest `useMatches()` entry whose `handle.titleKey` is set and renders `<PageTitle>{t(titleKey)}</PageTitle>` while no `HeaderTitle` is mounted. Pages with data titles (Board, Archive) use `HeaderTitle`. A task that replaces a placeholder element keeps the route's `handle`.

Router: `router.tsx` exports `routes: RouteObject[]` and `router = createBrowserRouter(routes)` (module level; 008 types its helpers with `typeof router`).

Test harness (A-15):

- `test/matchMedia.ts`: `export function mockMatchMedia(matches: (query: string) => boolean = () => false): void` redefines `window.matchMedia` (`Object.defineProperty`, writable, configurable) as a `vi.fn` returning `{ matches: matches(query), media: query, onchange: null, addListener, removeListener, addEventListener, removeEventListener, dispatchEvent }` (each a `vi.fn()`).
- `test/setup.ts`: `import '@testing-library/jest-dom/vitest'`; the Mantine Vitest guide mocks (`getComputedStyle` wrapper, `scrollIntoView`, `document.fonts`, `ResizeObserver`); `mockMatchMedia()` at load; `afterEach`: `cleanup()`, `window.localStorage.clear()`, `mockMatchMedia()`; `export { mockMatchMedia }`.
- `test/render.tsx`: `createTestQueryClient()` (queries and mutations `retry: false`); `renderWithProviders(ui, { route = '/', queryClient } = {})` wraps `ui` in a `MemoryRouter`; `renderRoute(path, { routes = <app routes>, queryClient } = {})` renders `createMemoryRouter(routes, { initialEntries: [path] })` and returns `{ router, queryClient, ...renderResult }`; both use `Providers` = `MantineProvider` (`theme`, `cssVariablesResolver`, `defaultColorScheme="auto"`, `env="test"`) > `DatesProvider` (`{ locale: 'ru', firstDayOfWeek: 1 }`) > `Notifications` + `ModalsProvider` > `QueryClientProvider`; re-exports `mockMatchMedia`.

Taskfile (all new tasks `dir: web` with a `desc`): `setup:web` → `npm ci`; `lint:web` → `npm run lint`, `npm run typecheck`, `npm run check:cyrillic`; `test:web` → `npm run test`; `test:web:one` → `requires: { vars: [FILE] }`, `npx vitest run {{.FILE}}`; `build:web` → `npm run build`. Existing tasks gain, in `cmds` order: `setup` → `task: setup:web` after `go mod download`; `lint` → `task: lint:web` after the Go lint; `test` → `task: test:web` after the Go tests; `build` → `task: build:web` as the first command (005 relies on this order).

### UI

Routes (P-19): one pathless layout route `{ element: <AppLayout />, children }`:

| Child | Element | `handle.titleKey` | Replaced by |
|---|---|---|---|
| `index: true` (`/`) | `PlaceholderPage` | `nav.agenda` | 010 (empty state), 023 |
| `projects/:projectId` | `PlaceholderPage` | — | 010, 012 |
| `projects/:projectId/archive` | `PlaceholderPage` | — | 021 |
| `time` | `PlaceholderPage` | `nav.timesheet` | 019 |
| `settings` | `PlaceholderPage` | `nav.settings` | 009 |
| `tasks/:taskId` | `PlaceholderPage` | — | 015 |
| `*` | `NotFoundPage` | — | — |

`/login` comes with 008 (outside the layout); until then it shows the not-found page.

Frames (brief §13): `90-not-found` (D/L) and `94-mobile-drawer` (M/L). Expected gaps until later tasks: no Project items, no badges, no time-zone hint, no «Новая задача».

Components (brief §6; Lucide icons 16 px, brief §5):

- `AppLayout`: `AppShell layout="alt"`, `header={{ height: 48 }}`, `navbar={{ width: 240, breakpoint: 'sm', collapsed: { mobile: true } }}`; `AppShell.Header` → `AppHeader`; `AppShell.Navbar` (`bg="var(--mj-sidebar-bg)"`, Mantine's 1 px border) → `<Sidebar />`; `AppShell.Main` → `<Outlet />`; Mantine `Drawer` (`position="left"`, `size={280}`, `padding={0}`, `withCloseButton={false}`, `styles={{ content: { backgroundColor: 'var(--mj-sidebar-bg)' } }}`) → `<Sidebar inDrawer onNavigate={close} />`; open state from `useDisclosure`.
- `AppHeader` (props `drawerOpened`, `onOpenDrawer`): `export const MOBILE_QUERY = '(max-width: 47.99em)'`; `isMobile = useMediaQuery(MOBILE_QUERY, false, { getInitialValueInEffect: false })`. One row, full height, 8 px gaps, padding 0 16 (mobile 0 8). Left: on mobile `Burger` (size sm, aria-label «Меню») → `onOpenDrawer`; then `HeaderTitleSlot`. Right: `HeaderActionsSlot`, then `ThemeControl` on desktop only (brief 6.2 moves it into the drawer).
- `Sidebar` (props `inDrawer?: boolean`, `onNavigate?: () => void`), a full-height column:
  - Top row 48 px, 16 px left padding: wordmark «microjira» (`Text fz="lg" lh="lg" fw={600}` = 15/22 600). With `inDrawer`: at the right `ThemeControl` and Mantine `CloseButton` (aria-label «Закрыть») → `onNavigate`.
  - Items: Mantine `NavLink` with `component={RouterNavLink}` (`import { NavLink as RouterNavLink } from 'react-router'`; it sets `aria-current="page"`), 8 px side inset, 2 px apart, each `onClick={onNavigate}`: «Сроки» `to="/"` `end` (`CalendarClock`), «Журнал времени» `to="/time"` (`Timer`).
  - Projects block (010 replaces both lines with its `ProjectNavList`): label «Проекты» (`Text` 11/16 500 dimmed, 24 px high, 16 px above, 8 px inset), then `NavLink component="button"` «Проект» (`Plus`, `c="dimmed"`, `disabled`, `aria-disabled`).
  - Bottom block (1 px top border `var(--mj-border)`, padding 8): «Настройки» `to="/settings"` (`Settings`); `NavLink component="button"` «Выйти» (`LogOut`, no handler until 008).
- `ThemeControl` (brief 6.1): `ActionIcon` size 28, aria-label and `Tooltip` «Тема», icon by mode `SunMoon` / `Sun` / `Moon`; `Menu` width 160, `position="bottom-end"`, `Menu.RadioGroup` with `value` = `useMantineColorScheme().colorScheme` and `onChange` → `setColorScheme`; three `Menu.RadioItem` (`closeMenuOnClick`) «Авто», «Светлая», «Тёмная», each label = its icon (16, dimmed) + text in a `Group gap={8}`.
- `NotFoundPage` (brief §10.6): Mantine `EmptyState`, `icon={<FileQuestionMark size={24} />}`, title «Страница не найдена», no button, `pt="30vh"`.
- `PlaceholderPage`: renders nothing.

Strings (add to `web/src/i18n/ru.ts`):

| Key | String | Source |
|---|---|---|
| `app.wordmark` | «microjira» | brief §6.1 |
| `nav.agenda` | «Сроки» | P-8, P-19 |
| `nav.timesheet` | «Журнал времени» | P-9, P-19 |
| `nav.projects` | «Проекты» | brief §12.2 |
| `nav.newProject` | «Проект» | P-2 «+ Проект» (plus icon + text, brief §1) |
| `nav.settings` | «Настройки» | P-19 |
| `nav.logout` | «Выйти» | P-17, P-19 |
| `nav.menu` | «Меню» | brief §12.2 |
| `theme.label` | «Тема» | brief §12.2 |
| `theme.auto`, `theme.light`, `theme.dark` | «Авто», «Светлая», «Тёмная» | P-19 |
| `common.close` | «Закрыть» | brief §12.2 |
| `notFound.title` | «Страница не найдена» | P-19 |

States: desktop (≥ 48em): navbar, theme control in the header, no Burger. Mobile: navbar hidden (AppShell CSS), Burger, theme control only in the Drawer; a link click navigates and closes the Drawer. Active item (`aria-current="page"`): «Сроки» only on `/`, «Журнал времени» on `/time`, «Настройки» on `/settings`, none elsewhere. Theme: «Авто» by default; Mantine's localStorage manager stores the choice under `mantine-color-scheme-value`; `color-scheme.js` applies it before React renders.

Theme (`theme.ts`, brief §3, §15): `export const theme = createTheme({...})` with every key of the §3.1 token table (sizes through `rem()`), `other` = §3.3 with numbers in px, except `cardPadding: '8px 10px'` (a string), plus `pagePadding: 24` and `pagePaddingMobile: 16` for "24 (mobile 16)", and the §3.1 component overrides:

- `InputWrapper` vars → `{ label: {}, description: { '--input-description-size': 'var(--mantine-font-size-xs)' }, error: { '--input-error-size': 'var(--mantine-font-size-xs)' }, success: {} }`.
- `NavLink`: `classNames: { root: 'mj-nav', section: 'mj-nav-section' }`; `styles`: root `{ padding: '6px 8px', borderRadius: 'var(--mantine-radius-md)' }`, label `{ fontSize: 'var(--mantine-font-size-md)', lineHeight: 'var(--mantine-line-height-md)', fontWeight: 500 }`; vars for every NavLink `{ root: { '--nl-bg': 'var(--mj-active)', '--nl-hover': 'var(--mj-active)', '--nl-color': 'var(--mantine-color-text)' }, children: {} }` (Mantine reads them only on the active item).
- `Modal` `styles.title` 16 px / 24 px / 600; `EmptyState` vars `{ root: { '--empty-state-indicator-size': rem(24) } }`.
- `ActionIcon`: `defaultProps: { variant: 'subtle' }`; vars `--ai-color`, `--ai-hover`, `--ai-hover-color` of §3.1 when `props.variant === 'subtle'` and `props.color === undefined`, else `{ root: {} }`.
- `RichTextEditor` as a plain object (do not import `@mantine/tiptap` in `theme.ts`): `classNames: { control: 'mj-rte-control' }`, `styles: { control: { minWidth: rem(26), height: rem(26), '--control-icon-size': rem(16) }, toolbar: { columnGap: rem(8) } }`.
- `export const cssVariablesResolver: CSSVariablesResolver` → `{ variables: {}, light, dark }` with every `--mj-*` row of brief §3.2 (16 rows), values copied from its Light and Dark columns.

`global.css`: first `@import '@fontsource-variable/inter';`; the two NavLink rules of §3.1 verbatim; `.mj-nav-section { color: var(--mantine-color-dimmed); }` and `.mj-nav:is([data-active], [aria-current='page']) .mj-nav-section { color: var(--mantine-color-text); }` (brief §5, 6.1: dimmed icons, active icon in text color); `.mj-rte-control:not([data-active], :hover) { color: var(--mantine-color-dimmed); }` (§3.1); `@mixin smaller-than $mantine-breakpoint-sm { .mantine-Input-input { font-size: rem(16px); } }` (§3.1 mobile decision).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — tooling | 1–15 | AC-11 | 15 |
| B — i18n and theme | 16–24 | AC-1–AC-4 | 12 |
| C — app shell | 25–32 | AC-5–AC-10, AC-12 | 11 |

- After A: `web/` installs, lints, type-checks, builds a blank page under a bare `MantineProvider`, and runs the Cyrillic check and its test; the Taskfile web tasks run inside `setup`, `lint`, `test`, `build`; verify is green.
- After B: the dictionary, `t`, `format`, `plural`, the theme, `global.css` (through PostCSS) and the test setup exist and are tested; the blank page uses the theme; verify is green.
- After C: the full provider tree, the P-19 routes, the app shell, the not-found page and `render.tsx` work and are tested; screenshots taken; verify is green.

Part A has no `src/test/setup.ts` yet (Step 18 adds it and `setupFiles`) and no PostCSS config (Step 16), so it stays within 15 files.

## Steps

Part A — tooling.

1. Create `web/.npmrc` with the two lines `save-exact=true` and `engine-strict=true`, and `web/.node-version` with `24.21.0`.
2. Create `web/package.json`: `"name": "microjira-web"`, `"private": true`, `"version": "0.0.0"`, `"type": "module"`, `"engines": { "node": ">=24.12 <25" }` and the scripts of Contracts → API.
3. In `web/`, install the runtime packages (A-2): `npm install --save-exact react@19.3.0 react-dom@19.3.0 react-router@8.4.0 @mantine/core@9.7.2 @mantine/hooks@9.7.2 @mantine/dates@9.7.2 @mantine/notifications@9.7.2 @mantine/modals@9.7.2 @mantine/form@9.7.2 @mantine/tiptap@9.7.2 @tiptap/core@3.31.4 @tiptap/pm@3.31.4 @tiptap/react@3.31.4 @tiptap/starter-kit@3.31.4 @tiptap/extension-link@3.31.4 @tiptap/extension-list@3.31.4 @tiptap/extension-table@3.31.4 @tiptap/extension-image@3.31.4 @tiptap/extensions@3.31.4 @tiptap/markdown@3.31.4 @tanstack/react-query@5.104.2 @dnd-kit/core@6.3.1 @dnd-kit/sortable@10.0.0 @dnd-kit/utilities@3.2.2 dayjs@1.11.23 lucide-react@1.55.0 @fontsource-variable/inter@5.3.0 react-qr-code@2.2.0`.
4. In `web/`, install the dev packages: `npm install --save-exact --save-dev typescript@6.0.3 vite@8.3.4 @vitejs/plugin-react@6.1.2 @types/react@19.3.0 @types/react-dom@19.3.0 postcss@8.5.30 postcss-preset-mantine@1.18.0 postcss-simple-vars@7.0.1 @biomejs/biome@2.5.15 vitest@5.0.4 jsdom@30.1.2 @testing-library/react@16.3.3 @testing-library/dom@10.4.2 @testing-library/user-event@14.6.7 @testing-library/jest-dom@7.0.1 msw@3.0.3 orval@8.41.0 @playwright/test@1.64.0`.
5. Create the tsconfig files. `web/tsconfig.json`: `{ "files": [], "references": [{ "path": "./tsconfig.app.json" }, { "path": "./tsconfig.node.json" }] }`. Shared `compilerOptions` of both others: `"target": "es2023"`, `"skipLibCheck": true`, `"allowImportingTsExtensions": true`, `"verbatimModuleSyntax": true`, `"moduleDetection": "force"`, `"noEmit": true`, `"strict": true`, `"noUnusedLocals": true`, `"noUnusedParameters": true`, `"erasableSyntaxOnly": true`, `"noFallthroughCasesInSwitch": true`. `web/tsconfig.app.json` adds `"tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo"`, `"lib": ["ES2023", "DOM"]`, `"module": "esnext"`, `"moduleResolution": "bundler"`, `"types": ["vite/client"]`, `"allowArbitraryExtensions": true`, `"jsx": "react-jsx"`, and `"include": ["src"]`. `web/tsconfig.node.json` adds `"tsBuildInfoFile": "./node_modules/.tmp/tsconfig.node.tsbuildinfo"`, `"lib": ["ES2023"]`, `"module": "nodenext"`, `"types": []`, and `"include": ["vite.config.ts", "vitest.config.ts"]`.
6. Create `web/vite.config.ts`: `defineConfig({ plugins: [react()], server: { port: 5173, strictPort: true, proxy: { '/api': { target: 'http://localhost:8080', changeOrigin: false } } } })` (imports `react` from `@vitejs/plugin-react`, `defineConfig` from `vite`).
7. Create `web/vitest.config.ts`: `mergeConfig(viteConfig, defineConfig({ test: { environment: 'jsdom', include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.mjs'], env: { TZ: 'UTC' } } }))` with `defineConfig`, `mergeConfig` from `vitest/config` and `import viteConfig from './vite.config.ts'` (Step 18 adds `setupFiles`).
8. Create `web/biome.json`:

   ```json
   {
     "$schema": "https://biomejs.dev/schemas/2.5.15/schema.json",
     "vcs": { "enabled": false },
     "files": { "ignoreUnknown": true, "includes": ["**", "!dist", "!package-lock.json"] },
     "formatter": { "enabled": true, "indentStyle": "space", "indentWidth": 2, "lineWidth": 100 },
     "linter": {
       "enabled": true,
       "rules": {
         "preset": "recommended",
         "suspicious": { "noUnknownAtRules": { "level": "error", "options": { "ignore": ["mixin"] } } }
       }
     },
     "javascript": { "formatter": { "quoteStyle": "single" } },
     "assist": { "enabled": true, "actions": { "source": { "organizeImports": "on" } } }
   }
   ```

9. Create `web/index.html`: `<!doctype html>`, `<html lang="ru">`; in `<head>`: `<meta charset="UTF-8" />`, `<meta name="viewport" content="width=device-width, initial-scale=1.0" />`, `<link rel="icon" href="data:," />`, `<title>microjira</title>`, `<script src="/color-scheme.js"></script>`; in `<body>`: `<div id="root"></div>` and `<script type="module" src="/src/main.tsx"></script>`. No other script.
10. Create `web/public/color-scheme.js` (A-14.1; the logic of Mantine's `ColorSchemeScript` with default `auto`):

    ```js
    (() => {
      try {
        const stored = window.localStorage.getItem('mantine-color-scheme-value');
        const colorScheme =
          stored === 'light' || stored === 'dark' || stored === 'auto' ? stored : 'auto';
        const resolved =
          colorScheme !== 'auto'
            ? colorScheme
            : window.matchMedia('(prefers-color-scheme: dark)').matches
              ? 'dark'
              : 'light';
        document.documentElement.setAttribute('data-mantine-color-scheme', resolved);
      } catch {
        // Storage or matchMedia is unavailable: MantineProvider sets the attribute after load.
      }
    })();
    ```

11. Create a bare `web/src/main.tsx`: imports `@mantine/core/styles.css`; renders into `#root` (throw `Error('#root is missing in index.html')` when absent) `StrictMode` > `MantineProvider defaultColorScheme="auto"` with `null` children. Steps 21 and 28 extend it.
12. Create `web/scripts/check-cyrillic.mjs`: export `isChecked(relPath)` (true for `src/**/*.ts` and `src/**/*.tsx`, except paths under `src/i18n/` and names ending in `.test.tsx`; paths use `/`) and `findViolations(relPath, text)` (one `{ path, line, column }` per line with a character matching `/\p{Script=Cyrillic}/u`, 1-based); when run as the main module (`import.meta.url === pathToFileURL(process.argv[1]).href`), walk `web/src`, print `<path>:<line>:<column>: Cyrillic outside src/i18n (A-14.9)` per violation to stderr and exit 1 if any, else exit 0.
13. Create `web/scripts/check-cyrillic.test.mjs` with the tests of AC-11.
14. In `Taskfile.yml`, add the web tasks and calls of Contracts → API.
15. In `web/`, run `npx biome check --write .`; run the Part A lines of Verify until they pass; commit Part A (`feat(web): web toolchain and Cyrillic check [task-003]`).

Part B — i18n and theme.

16. Create `web/postcss.config.cjs`: `module.exports = { plugins: { 'postcss-preset-mantine': {}, 'postcss-simple-vars': { variables: { 'mantine-breakpoint-xs': '36em', 'mantine-breakpoint-sm': '48em', 'mantine-breakpoint-md': '62em', 'mantine-breakpoint-lg': '75em', 'mantine-breakpoint-xl': '88em' } } } };`.
17. Create `web/src/i18n/ru.ts` with every string of Contracts → UI, and `web/src/i18n/t.ts` and `web/src/i18n/plural.ts` as in Contracts → API.
18. Create `web/src/test/matchMedia.ts` and `web/src/test/setup.ts` as in Contracts → API; add `setupFiles: ['./src/test/setup.ts']` to `test` in `web/vitest.config.ts`.
19. Create `web/src/theme/theme.ts` as in Contracts → UI.
20. Create `web/src/theme/global.css` as in Contracts → UI.
21. In `web/src/main.tsx`, make the style imports `@mantine/core/styles.css`, `@mantine/dates/styles.css`, `@mantine/notifications/styles.css`, `./theme/global.css` (in this order) and pass `theme` and `cssVariablesResolver` to `MantineProvider` (`vite build` now runs `global.css` through PostCSS).
22. Create `web/src/i18n/i18n.test.tsx` with the tests of AC-1 and AC-2.
23. Create `web/src/theme/theme.test.ts` with the tests of AC-3 and AC-4 (import `../../index.html?raw` and `../../public/color-scheme.js?raw`; run the script with `new Function(source)()`).
24. In `web/`, run `npx biome check --write .`; run the Part B lines of Verify until they pass; commit Part B (`feat(web): dictionary, plural and theme [task-003]`).

Part C — app shell.

25. Create `HeaderTitle.tsx`, `ThemeControl.tsx`, `Sidebar.tsx`, `AppHeader.tsx`, `AppLayout.tsx` in `web/src/components/AppShell/` as in Contracts.
26. Create `web/src/components/PlaceholderPage.tsx` and `web/src/components/NotFoundPage.tsx`.
27. Create `web/src/router.tsx` with the route table of Contracts → UI (static titles through `handle`).
28. Complete `web/src/main.tsx`: add `import 'dayjs/locale/ru'`; `const queryClient = new QueryClient({ defaultOptions: { queries: { refetchOnWindowFocus: true } } })` (006 swaps in `createQueryClient()`); the tree becomes `StrictMode` > `MantineProvider` (`theme`, `cssVariablesResolver`, `defaultColorScheme="auto"`; no `ColorSchemeScript`) > `DatesProvider settings={{ locale: 'ru', firstDayOfWeek: 1 }}` > `Notifications` + `ModalsProvider` > `QueryClientProvider` > `RouterProvider router={router}`.
29. Create `web/src/test/render.tsx` as in Contracts → API.
30. Create `web/src/components/AppShell/AppLayout.test.tsx` with the tests of AC-5 to AC-10 (`renderRoute`, `userEvent`; for the header-slot case pass a custom `routes` array with `AppLayout` and one child route).
31. In `web/`, run `npx biome check --write .`; run the Part C lines of Verify until they pass.
32. Take the screenshots of AC-12 with `npm run dev` in `web/` (no API is called yet; hand-entered state only, no seed); write the Report; commit Part C with the Report (`feat(web): app shell and routes [task-003]`).

## Acceptance criteria

- AC-1: `plural(n, ['задача', 'задачи', 'задач'])` gives «задача» for 1, 21; «задачи» for 2, 22; «задач» for 0, 5, 11, 25, 111. Proof: `web/src/i18n/i18n.test.tsx` "plural picks the Russian form".
- AC-2: `t('nav.agenda')` → «Сроки»; `format('{shown} из {total}', { shown: 3, total: 12 })` → «3 из 12»; `format('{a} {b}', { a: 1 })` → «1 {b}»; `t('nav' as MessageKey)` throws. Proof: `i18n.test.tsx` "t and format".
- AC-3: `cssVariablesResolver(mergeMantineTheme(DEFAULT_THEME, theme))` (both exported by `@mantine/core`) gives the same 16 `--mj-*` keys in `light` and `dark`, `--mj-overdue` `#fa5252` / `#ff6b6b`, `--mj-overdue-bg` dark `rgba(255, 107, 107, 0.15)`, `--mj-card-hover` dark `#3b3b3b`; `theme.other.sidebarWidth` is 240 and `theme.defaultRadius` is `'md'`. Proof: `web/src/theme/theme.test.ts` "app color variables".
- AC-4: `index.html` contains `<script src="/color-scheme.js"></script>` and no `<script>` without `src`; the script sets `data-mantine-color-scheme="dark"` when storage holds `dark`, and `light` when storage is empty and `matchMedia` matches nothing. Proof: `theme.test.ts` "color scheme without inline script".
- AC-5: `/nope` shows «Страница не найдена» inside the shell with no `h1` and no element with `aria-current="page"`. Proof: `web/src/components/AppShell/AppLayout.test.tsx` "unknown path shows the not-found page".
- AC-6: `/`, `/time`, `/settings` show the `h1` «Сроки», «Журнал времени», «Настройки» and the link of the same name has `aria-current="page"`; `/projects/1` has no `h1`. Proof: `AppLayout.test.tsx` "static titles and active item".
- AC-7: the navbar shows «microjira», «Проекты», the button «Проект» with `aria-disabled="true"` and the button «Выйти». Proof: `AppLayout.test.tsx` "sidebar items".
- AC-8: on desktop there is no «Меню» button; «Тема» → «Тёмная» stores `dark` under `mantine-color-scheme-value` and sets `data-mantine-color-scheme="dark"` on `<html>`. Proof: `AppLayout.test.tsx` "theme menu sets and persists the color scheme".
- AC-9: with `mockMatchMedia((q) => q.includes('max-width'))` the header has «Меню» and no «Тема»; «Меню» opens the Drawer (`role="dialog"`) with «Тема», «Закрыть» and the links; a click on «Журнал времени» goes to `/time` and closes the Drawer. Proof: `AppLayout.test.tsx` "burger opens the drawer on mobile and navigation closes it".
- AC-10: a route with `handle.titleKey` whose element mounts `HeaderTitle` and `HeaderActions` shows only the `HeaderTitle` heading, and the action renders inside `role="banner"`. Proof: `AppLayout.test.tsx` "header slots".
- AC-11: `isChecked` and `findViolations` follow A-14.9 (`.test.ts` is checked, `.test.tsx` and `src/i18n/` are not; line and column are 1-based). Proof: `web/scripts/check-cyrillic.test.mjs` "selects files per A-14.9", "reports line and column".
- AC-12 (visual): the Report contains screenshots matching `90-not-found` (1440×900, light, `/nope`) and `94-mobile-drawer` (390×844, light, `/`, Burger tapped), allowing the gaps listed under Frames.

## Verify

After Part A:

```
go tool task test:web:one FILE=scripts/check-cyrillic.test.mjs
go tool task lint
go tool task build
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/i18n/i18n.test.tsx
go tool task test:web:one FILE=src/theme/theme.test.ts
go tool task build
go tool task verify
```

After Part C:

```
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task test:web:one FILE=scripts/check-cyrillic.test.mjs
go tool task lint
go tool task build
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `web/package.json` lists every web package of A-2 at its exact version (no `^` or `~`), `package-lock.json` is committed, and `npm ci` in a clean `web/` succeeds.
- `index.html` has no inline script (A-8 CSP); `web/dist` is not committed.
- `go tool task --list` shows the five web tasks with a `desc`.
- Every UI string comes from `ru.ts`; `npm run check:cyrillic` passes.

## Notes for the worker

- The task is above one commit budget, so it runs as the three Parts of `## Parts` (planner decision D1): work them in order without asking, one commit each, `go tool task verify` green after each. Part A's `main.tsx` is a bare `MantineProvider`; Parts B and C extend it.
- Install exactly the commands of Steps 3–4: every A-2 web package lands now, so later tasks import without installing (their `npm install` lines become no-ops). The set was installed together on Node 24.20 without peer conflicts. `npm install typescript` without a version gets 7.x; A-2 pins 6.0.3.
- Node 24.20.0 on the dev machine satisfies `engines`; keep `.node-version` at 24.21.0 (A-2, Docker).
- No `@types/node` (not in A-2): `tsconfig.node.json` has `"types": []`, and `process` is not typed in `src/`. Tests change env vars with `vi.stubEnv`.
- Mantine `vars` resolvers must return every selector key of the component (`InputWrapper`: `label`, `description`, `error`, `success`; `NavLink`: `root`, `children`), or `tsc` fails.
- Mantine 9.7.2: `Menu.RadioItem` has no `leftSection` (icon goes into the label); radio items keep the menu open unless `closeMenuOnClick`; `NavLink disabled` only sets `data-disabled` (add `aria-disabled`); NavLink CSS treats `[aria-current='page']` as active, so react-router's `NavLink` drives the active style; `env="test"` turns off Mantine portals and transitions, while the header slots use React `createPortal` and still work in tests.
- React Router 8.4.0: import everything from `react-router` (`createBrowserRouter`, `createMemoryRouter`, `RouterProvider`, `MemoryRouter`, `NavLink`, `Outlet`, `useMatches`); `useMatches` needs a data router, so render the shell with `renderRoute`, not `renderWithProviders`.
- jsdom ignores CSS media queries: the header shows Burger or theme control from `useMediaQuery` (JS) so tests can switch with `mockMatchMedia`; `getInitialValueInEffect: false` avoids a desktop flash on phones.
- Biome 2.5.15: `biome ci` fails on any formatting difference, CRLF included; run `npx biome check --write .` before it. `@mixin` needs the `noUnknownAtRules` ignore. `public/` files are copied as-is and linted: modern syntax, no `var` inside `try`.
- `vite build` warns about a chunk above 500 kB: expected, not an error; no code splitting in this task.
- `test.env.TZ = 'UTC'` pins the runtime time zone of every test file (004 relies on it). Do not use the `@vitest-environment node` docblock: `setup.ts` needs `window`.
- `?raw` imports of `index.html` and `public/color-scheme.js` work in Vitest and are typed by `vite/client`.
- Windows: npm scripts run in `cmd.exe` (no `rm -rf`, no `VAR=x cmd`); run everything through `go tool task`. Task finds `npm` and `npx` on Windows (checked with go-task v3.54.0).
- Do not add data fetching, the session guard, Project items, «Новая задача» or banners here.

## Report

All three Parts are in. `go tool task verify` is green after each Part (lint: Go + Biome + `tsc -b` + Cyrillic
check; test: Go + Vitest; build: `vite build` then `go build`).

### What changed

Part A — tooling (commit `feat(web): web toolchain and Cyrillic check [task-003]`, 15 hand-written files, 343 lines):

- `web/.npmrc` (`save-exact=true`, `engine-strict=true`), `web/.node-version` (24.21.0), `web/package.json` (name,
  `private`, `type: module`, `engines.node` `>=24.12 <25`, the seven scripts of Contracts → API),
  `web/package-lock.json` (generated by npm, committed).
- Every A-2 web package at its exact version (`save-exact`), runtime and dev, in one install each; no `^`/`~`.
- Configs: `web/vite.config.ts` (React plugin, port 5173 `strictPort`, `/api` → `http://localhost:8080`,
  `changeOrigin: false`), `web/vitest.config.ts` (jsdom, `src/**/*.test.{ts,tsx}` + `scripts/**/*.test.mjs`,
  `env.TZ = UTC`), `web/tsconfig.json` + `tsconfig.app.json` + `tsconfig.node.json`, `web/biome.json`,
  `web/postcss.config.cjs` (preset-mantine, simple-vars with the five breakpoints).
- `web/index.html` (no inline script, `<script src="/color-scheme.js">`) and `web/public/color-scheme.js` (A-14.1).
- `web/scripts/check-cyrillic.mjs` (`isChecked`, `findViolations`, CLI walk of `web/src`) and its test.
- `Taskfile.yml`: `setup:web`, `lint:web`, `test:web`, `test:web:one`, `build:web` (all `dir: web` with a `desc`),
  called from `setup` (after `go mod download`), `lint` (after the Go lint), `test` (after the Go tests) and `build`
  (`build:web` first, 005 relies on the order). `go tool task --list` shows all five.
- `web/src/main.tsx` as a bare `MantineProvider defaultColorScheme="auto"` with `null` children.

Part B — i18n and theme (commit `feat(web): dictionary, plural and theme [task-003]`, 12 files, 496 lines):

- `web/src/i18n/ru.ts` (the 14 keys of Contracts → UI, `as const`, `export type Dictionary = typeof ru`),
  `web/src/i18n/t.ts` (`MessageKey` = dotted paths of string leaves, tuples excluded; `format`; `t` that throws
  `i18n: missing key <key>`), `web/src/i18n/plural.ts` (`PluralForms`, one module-level `Intl.PluralRules('ru')`).
- `web/src/theme/theme.ts`: every §3.1 token (sizes through `rem()`), `other` = §3.3 with `cardPadding` as a string
  plus `pagePadding` 24 / `pagePaddingMobile` 16, the six component overrides, and `cssVariablesResolver` with the
  16 `--mj-*` rows of §3.2 in `light` and `dark`.
- `web/src/theme/global.css`: fontsource import, the two §3.1 NavLink rules, the dimmed/active section colors of
  §5/6.1, the RTE control rule, and the §3.1 mobile input rule through `@mixin smaller-than` (PostCSS turns it into
  `@media (width<=47.9938em)`).
- Test harness A-15: `web/src/test/matchMedia.ts` (`mockMatchMedia`) and `web/src/test/setup.ts` (jest-dom,
  `getComputedStyle`, `scrollIntoView`, `document.fonts`, `ResizeObserver`, `mockMatchMedia()` at load, `afterEach`
  `cleanup` + `localStorage.clear` + fresh `matchMedia`); `vitest.config.ts` gains `setupFiles`.
- Tests: `web/src/i18n/i18n.test.tsx` (AC-1, AC-2), `web/src/theme/theme.test.ts` (AC-3, AC-4).
- `web/src/main.tsx` adds `@mantine/dates` and `@mantine/notifications` styles and `./theme/global.css` in the order
  of Step 21 and passes `theme` and `cssVariablesResolver`.

Part C — app shell (commit `feat(web): app shell and routes [task-003]`, 12 files, 581 lines):

- `web/src/components/AppShell/HeaderTitle.tsx`: `RouteHandle`, `HeaderSlotsProvider` (title/actions DOM targets and
  the mounted-`HeaderTitle` count), `HeaderTitle`, `HeaderActions` (both `createPortal`), `HeaderTitleSlot`,
  `HeaderActionsSlot`, `PageTitle`.
- `web/src/components/AppShell/AppHeader.tsx` (`MOBILE_QUERY` `(max-width: 47.99em)`, `useMediaQuery`, one row,
  8 px gaps, padding 0 16 / 0 8, Burger on mobile, theme control on desktop),
  `ThemeControl.tsx` (ActionIcon 28 + Tooltip + `Menu` 160 + `Menu.RadioGroup`),
  `Sidebar.tsx` (`inDrawer?`, `onNavigate?`, wordmark row 48, items, «Проекты» label, disabled «Проект», bottom block),
  `AppLayout.tsx` (AppShell `layout="alt"` + Drawer).
- `web/src/components/PlaceholderPage.tsx`, `web/src/components/NotFoundPage.tsx`,
  `web/src/router.tsx` (`routes` + `router`), the full provider tree in `web/src/main.tsx`.
- `web/src/test/render.tsx` (`createTestQueryClient`, `renderWithProviders`, `renderRoute`, re-exported
  `mockMatchMedia`) and `web/src/components/AppShell/AppLayout.test.tsx` (AC-5–AC-10).

### Acceptance criteria

| AC | Proof |
|---|---|
| AC-1 | `web/src/i18n/i18n.test.tsx` › "plural picks the Russian form" (1, 21 / 2, 22 / 0, 5, 11, 25, 111) |
| AC-2 | `web/src/i18n/i18n.test.tsx` › "t and format" (`nav.agenda`, `{shown} из {total}`, a missing param, `nav` throws) |
| AC-3 | `web/src/theme/theme.test.ts` › "app color variables" (16 keys in both schemes, `--mj-overdue`, `--mj-overdue-bg`, `--mj-card-hover`, `other.sidebarWidth`, `defaultRadius`) |
| AC-4 | `web/src/theme/theme.test.ts` › "color scheme without inline script" (`index.html` script tag, every `<script>` has `src`, the script runs with `dark`/`light`/`auto` + `prefers-color-scheme`) |
| AC-5 | `AppLayout.test.tsx` › "unknown path shows the not-found page" |
| AC-6 | `AppLayout.test.tsx` › "static titles and active item" (`/`, `/time`, `/settings`, `/projects/1`) |
| AC-7 | `AppLayout.test.tsx` › "sidebar items" |
| AC-8 | `AppLayout.test.tsx` › "theme menu sets and persists the color scheme" |
| AC-9 | `AppLayout.test.tsx` › "burger opens the drawer on mobile and navigation closes it" |
| AC-10 | `AppLayout.test.tsx` › "header slots" |
| AC-11 | `web/scripts/check-cyrillic.test.mjs` › "selects files per A-14.9", "reports line and column" |
| AC-12 | committed screenshots below (`90-not-found` 1440×900 light `/nope`, `94-mobile-drawer` 390×844 light `/` with the Burger tapped) |

`go tool task verify` and the Part Verify lines were run after every Part; the last run is green with 14 web tests in
4 files and `0 issues` from golangci-lint.

### Verification

`go tool task verify` in this worktree at `1a971d7` on the clean tree, exit code 0:

```
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [lint:web] npm run lint

> microjira-web@0.0.0 lint
> biome ci .

Checked 32 files in 13ms. No fixes applied.
task: [lint:web] npm run typecheck

> microjira-web@0.0.0 typecheck
> tsc -b

task: [lint:web] npm run check:cyrillic

> microjira-web@0.0.0 check:cyrillic
> node scripts/check-cyrillic.mjs

task: [test] go test ./...
ok  	microjira/cmd/microjira	(cached)
ok  	microjira/internal/app	(cached)
ok  	microjira/internal/clock	(cached)
ok  	microjira/internal/config	(cached)
task: [test:web] npm run test

> microjira-web@0.0.0 test
> vitest run

 RUN  v5.0.4 D:/repos/worktrees/microjira/pi-worktree-61825afc-387d-4592-b39b-202c9596eb5f-s0-0/web

 Test Files  4 passed (4)
      Tests  14 passed (14)
   Duration  2.09s (environment 47%, import 25%, tests 16%, setup 10%, transform 1%)

task: [build:web] npm run build

> microjira-web@0.0.0 build
> vite build

vite v8.3.4 building client environment for production...
transforming...
✓ 3032 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                                              0.47 kB │ gzip:   0.29 kB
dist/assets/inter-vietnamese-wght-normal-CBcvBZtf.woff2     10.25 kB
dist/assets/inter-greek-ext-wght-normal-DlzME5K_.woff2      11.23 kB
dist/assets/inter-cyrillic-wght-normal-DqGufNeO.woff2       18.74 kB
dist/assets/inter-greek-wght-normal-CkhJZR-_.woff2          18.99 kB
dist/assets/inter-cyrillic-ext-wght-normal-BOeWTOD4.woff2   25.96 kB
dist/assets/inter-latin-wght-normal-Dx4kXJAl.woff2          48.25 kB
dist/assets/inter-latin-ext-wght-normal-DO1Apj_S.woff2      85.06 kB
dist/assets/index-BjSeG9-6.css                             278.48 kB │ gzip:  40.20 kB
dist/assets/index-BR2eWdG8.js                              640.74 kB │ gzip: 198.03 kB

[plugin builtin:vite-reporter]
(!) Some chunks are larger than 500 kB after minification. Consider:
- Using dynamic import() to code-split the application
- Use build.rolldownOptions.output.codeSplitting to improve chunking: https://rolldown.rs/reference/OutputOptions.codeSplitting
- Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.
✓ built in 315ms
task: [build] go build -trimpath -ldflags "-X main.version=1a971d7" -o bin/microjira.exe ./cmd/microjira
```

The stamp `-X main.version=1a971d7` reads the tip sha and has no `-dirty` suffix, so this is the run on the committed
tree (the earlier paste was captured before `fcee4a6` existed). Neither review-fix pass changed a dictionary string,
so the 14 web tests in 4 files and the four Go test packages stay as they were.

### Review fixes (`fix(web): address review findings [task-003]`)

1. `web/src/i18n/t.ts` no longer declares a local `PluralForms`; it imports the type from `./plural`.
2. `MessagePaths` gained an array branch (`Part[K] extends readonly unknown[] ? never`) after the `string` and
   `PluralForms` branches. Proven with a throwaway, uncommitted `src/tmp-messagekey-check.ts` against a temporary
   two-element tuple leaf in `ru.ts`: `MessageKey = 'duration.hourUnits.0'` compiled with the old `MessagePaths`
   (`error TS2578: Unused '@ts-expect-error' directive`) and fails to compile with the new one, while the plain string
   leaf `duration.hours` stays assignable. The scratch file and the temporary `ru.ts` edit were removed before commit.
3. `router.tsx` applies the type: each `handle` literal is `{ … } satisfies RouteHandle`, so a mistyped `titleKey` is a
   `tsc -b` error instead of a runtime `i18n: missing key` throw.
4. `AppLayout.tsx` reads `headerHeight`, `sidebarWidth` and `drawerWidth` from `useMantineTheme().other`, so §3.3 in
   `theme.ts` is the single source; the rendered sizes are unchanged (`theme.test.ts` still asserts
   `other.sidebarWidth === 240`).
5. Both AC-12 screenshots are committed under `docs/tasks/003-screens/` (see Screenshots), because
   `web/e2e/__screens__/` is git-ignored and unreadable after a merge.

### Decisions

- **D1 — `vars` are resolver functions, not objects.** Mantine 9 `useStyles` calls `theme.components[n].vars(...)`
  unconditionally, so an object literal made every `NavLink`, `EmptyState` and `InputWrapper` throw
  `theme.components[n]?.vars is not a function`; this appeared in Part C, when the first `NavLink` rendered. The three
  overrides now return the same per-selector objects from a function (`vars: () => ({ label: {}, description: … })`),
  with every selector key of the component (the Note for the worker asked for exactly that).
- **D2 — typed `ActionIcon` vars parameters.** `strict` reports TS7006 for a function in the `any` position of
  `components`, so the resolver is `(_theme: MantineTheme, props: ActionIconProps)`.
- **D3 — the Drawer body needs a height.** Mantine's `Drawer` body is `display: block; height: auto`, so `Sidebar`'s
  `h="100%"` did not resolve and «Настройки»/«Выйти» sat right under the items instead of the drawer bottom (brief
  6.2/6.1). The Drawer keeps the contract's `content` background and adds `body: { height: '100%' }`. The screenshot
  proves it.
- **D4 — `HeaderTitle` is a bare slot; the page provides `PageTitle`.** 010 ("renders into the header via 003's
  `HeaderTitle`: `PageTitle` with the Project name, then `ProjectMenu` 4 px after it") and 021 (breadcrumb "all inside
  the 20/28 600 title") both pass their own nodes, so `HeaderTitle` portals `children` unchanged and `PageTitle` stays
  exported for the pages. The AC-10 test mounts `<HeaderTitle><PageTitle>Дом</PageTitle></HeaderTitle>`.
- **D5 — the slots are React portals into DOM targets kept by `HeaderSlotsProvider`** (not Mantine portals), so
  `env="test"` does not affect them and the title/action land inside `role="banner"`.
- **D6 — `check-cyrillic.mjs` resolves `web/` inside `main()`.** Vitest rewrites `import.meta.url` to a non-file URL,
  so `fileURLToPath` at module load threw `The URL must be of scheme file`; the walk path is computed only when the
  script runs as the main module.
- **D7 — comments count as Cyrillic for A-14.9.** `ThemeControl.tsx`'s doc comment named the three theme strings in
  Russian and failed `check:cyrillic`; it is ASCII now. `ru.ts` and `*.test.tsx` keep the strings.
- **D8 — screenshots without a committed Playwright config.** 032 owns `playwright.config.ts` and
  `npx playwright install chromium`. AC-12 used `npm run dev` plus a throwaway script in the OS temp directory that
  drives the installed Chrome 155 (`channel: 'chrome'`); nothing was added to `web/` for it.
- **D9 — the color-scheme harness passes fake `window` and `document` objects.** Step 23 says to run the extracted
  inline script with `new Function(source)()`; `theme.test.ts` instead calls
  `new Function('window', 'document', colorSchemeScript)(sandboxWindow, { documentElement })`, with a stub `localStorage`,
  a stub `matchMedia` and a capturing `setAttribute`. The four cases (stored `dark`, `light`, `auto` + dark preference,
  empty storage) then run against the objects the test owns and not against the real `jsdom` globals.

### Deviations from the task file

1. **No file outside the Files table.** 35 hand-written files were created or modified (`Taskfile.yml` + `web/**`),
   every one of them named in the table, plus the generated `web/package-lock.json`. `web/src/App.tsx` is not created,
   as Out of scope says: `main.tsx` holds the provider tree.
2. **Part A/B `verify` was green at their commits**, but the `vars` form (D1) was only fixed in Part C, because no
   Part B test renders a Mantine component. The final tree is the one to review.
3. **The screenshot script binds Vite to `127.0.0.1`.** In this MSYS2 shell Vite's default `localhost` bound to `[::1]`
   only, and the local curl could not reach it; `--host 127.0.0.1` was used for the capture. This is a shell/network
   detail, not a change to `web/`.
4. **Part C is 12 hand-written files and ~581 hand-written lines**, against the Parts table's 11 files and AGENTS.md's
   "at most about 500 hand-written lines" per commit. The extra file is the `theme.ts` `vars` fix (D1), which could not
   land in Part B because no Part B test renders a Mantine component.
5. **AC-12 screenshots live in `docs/tasks/003-screens/`.** A-3 has no directory for proof images, so each task commits
   its screenshots under `docs/tasks/NNN-screens/`; later tasks follow the same `docs/tasks/NNN-screens/` convention.

### Follow-ups

- The frames have the expected gaps of Frames: no Project items, no badges, no time-zone hint, no «Новая задача».
  In addition the Agenda main area is empty on `/`, because 023 replaces `PlaceholderPage` there.
- `npm ci` prints `1 package has install scripts not yet covered by allowScripts: esbuild@0.28.2 (postinstall)`.
  The install is complete and `vite build` works (`@esbuild/win32-x64` ships the binary); on a machine where it fails,
  run `npm install-scripts approve esbuild`.
- The machine runs Node 24.20.0 while `.node-version` (A-2, Docker) says 24.21.0; `engines` accepts both.
- `vite build` warns about a chunk above 500 kB (expected, no code splitting in this task).

### Screenshots (AC-12)

Both files below are committed to the repository under `docs/tasks/003-screens/`; `web/e2e/__screens__/` is git-ignored
(A-15/032), so the copies in `docs/tasks/003-screens/` under the same names are the proof that survives a merge.

- `90-not-found` — `docs/tasks/003-screens/90-not-found.desktop.light.png` (1440×900, light, `/nope`): sidebar, header
  with the theme control only, `EmptyState` «Страница не найдена» with the file-question-mark icon, no page title and no
  active item. Matches `docs/design/screens/90-not-found.desktop.light.png`.
- `94-mobile-drawer` — `docs/tasks/003-screens/94-mobile-drawer.mobile.light.png` (390×844, light, `/`, Burger tapped):
  drawer 280 px over the scrim, wordmark, theme control, close button, «Сроки» active, «Журнал времени», «Проекты»,
  the disabled «Проект», then «Настройки»/«Выйти» at the bottom. Matches
  `docs/design/screens/94-mobile-drawer.mobile.light.png`.

