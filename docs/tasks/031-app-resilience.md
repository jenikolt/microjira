# 031 — App resilience: banners, error boundary, Esc and Ctrl+Enter

## Context

P-19 asks for two banners under the header («Нет связи с сервером» on network loss, with unsaved edits kept; «Доступна новая версия» with «Обновить») and for two shortcuts: `Esc` closes a modal, `Ctrl+Enter` submits the focused form; brief 6.1 fixes the banner look and brief 9.1 applies both keys to every dialog. Earlier tasks provide the frame: 003 the AppShell layout `web/src/components/AppShell/AppLayout.tsx`, `web/src/router.tsx` (already exports `routes` and `router`), `web/src/main.tsx`, `t()`, the test render helpers `renderWithProviders` and `renderRoute` in `web/src/test/render.tsx`, `mockMatchMedia`, and the Taskfile task `build:web` (`npm run build`, the first command of `build`); 001 the top-level Taskfile var `VERSION` (`git describe --tags --always --dirty`, D11) that `build` passes to `-X main.version=` (005, A-4); 006 `customFetch` in `web/src/api/fetcher.ts` and `getMeta`, `useGetMeta`, `getGetMetaQueryKey` in `web/src/api/gen/endpoints/meta/meta.ts`; 008 the session guard and the fetcher-level 401 redirect; 012 the Board page height rule in `web/src/features/board/board.module.css`; 015 `web/src/features/task/TaskModal.tsx`; 016 the Description editor; 018 the Estimate and Time entry fields with their own `Esc` handlers; 028 `microjira seed` for the AC-13 screenshots. Mantine 9.7.2 gives every open `Modal` its own window `keydown` listener in the capture phase (checked in `ModalBase/use-modal.mjs`), so today one `Esc` inside a Popover, a stacked confirm or an inline edit of the Task modal closes the Task modal too; this task replaces that with one "innermost layer" rule. Task 032 later captures frames 91 and 92 in the screenshot spec.

## Goal

The app shows when the server is unreachable or newer, never shows a raw crash screen, and handles `Esc` and `Ctrl+Enter` by one rule everywhere.

## Dependencies

- 008, 016, 018 and 028 are `done` (through them also 015, 014, 012, 009, 006, 005, 003, 001). 016: the `Esc` rule is tested on the Task modal and its editor; 018: the Estimate and Time entry `Esc` handlers the rule relies on; 028: the seeded Board «Дом» for the AC-13 screenshots. Assumed facts:
  - `customFetch<T>(url, options)` (006) calls `fetch` once per request with `credentials: 'same-origin'` and throws `ApiError` for Problem responses; a 401 outside `login` redirects to `/login?next=…` (008).
  - `web/src/components/AppShell/AppLayout.tsx` (003) renders `AppShell.Header`, `AppShell.Navbar` and `AppShell.Main` with the page `<Outlet />`; `router.tsx` exports `routes: RouteObject[]` and `router = createBrowserRouter(routes)`; `main.tsx` renders the A-14.1 providers and `<RouterProvider>`; `web/src/test/render.tsx` wraps in `MantineProvider env="test"` + `ModalsProvider` + `<Notifications />` + a fresh `QueryClient` (`retry: false`) and a router (D9, A-15): `renderWithProviders(ui)` with a `MemoryRouter`, `renderRoute(path, { routes })` with `createMemoryRouter`. Tests add no own providers.
  - Taskfile (001, 003, 005): top-level var `VERSION`; `build` runs `task: build:web` (`npm run build` in `web/`) first, then `go build … -ldflags "-X main.version={{.VERSION}}" -o bin/microjira{{exeExt}}`.
  - 012: the Board page container has `height: calc(100dvh - 48px)` in `board.module.css`.
  - 015: `TaskModal` (`web/src/features/task/TaskModal.tsx`) is a Mantine `Modal` with `onClose={closeTask}` (removes `?task=`) and `fullScreen={!useIsDesktop()}`; `TaskModal` passes `closeOnEscape={!fieldEditing}`, where `fieldEditing` is TaskModal state set by the `onEditingChange` prop of `TitleField` and `DescriptionEditor` (015, 016); `TitleField.tsx` turns the Title into an input on click, saves on blur and Enter, on `Esc` restores the Title, and its input carries `data-mantine-stop-propagation="true"` (as do the 016 editor and the 018 inputs); «Срок» is a Button that opens a Mantine `Popover` with `trapFocus`; the header ⋯ (`aria-label` and Tooltip «Действия», `common.actions`, D2) holds «Удалить», which calls 014's `openDeleteTaskConfirm` (`modals.openConfirmModal`, title «Удалить задачу?»); the close button has `aria-label` «Закрыть». `closeOnEscape={!fieldEditing}` cannot tell an open Popover, Menu or stacked confirm from the modal itself, which is why this task turns `closeOnEscape` off and owns the `Esc` rule.
  - 016: the editor root is the ProseMirror element with `contenteditable="true"` inside the Task modal.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Network state store, reporting from `customFetch`, recovery probe, offline banner (brief 6.1).
- New-version banner with the version rule below; `VITE_APP_VERSION` from the Taskfile `build` task.
- Route-level and app-level error boundaries with a fallback «Что-то пошло не так» + «Обновить» (brief §12.2, D4).
- `Ctrl+Enter` helper for forms and dialogs.
- `Esc` rule for the Task modal; `Esc` cancels the Title inline edit.

## Out of scope

- Docker builds already pass `VITE_APP_VERSION` (029: `RUN VITE_APP_VERSION=$VERSION npm run build`); the `Dockerfile` is not changed and there is no follow-up.
- Mobile search overlay and its `Esc` — done in 030.
- Frames 91 and 92 in the screenshot spec — 032.
- Any offline queue or automatic retry of failed saves: the 015 «Повторить» stays the retry path (no task adds one in v1).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/lib/network.ts` | create | network state store |
| `web/src/lib/reload.ts` | create | `reloadPage()`, mockable in tests |
| `web/src/api/fetcher.ts` | modify | report network failures and successes |
| `web/src/vite-env.d.ts` | create | type `import.meta.env.VITE_APP_VERSION` |
| `web/src/components/AppBanners.tsx` | create | banners, version rule, recovery probe |
| `web/src/components/AppShell/AppLayout.tsx` | modify | `<AppBanners />` above the `<Outlet />` |
| `web/src/features/board/board.module.css` | modify | Board height minus the banners |
| `Taskfile.yml` | modify | `VITE_APP_VERSION` for `build:web` |
| `web/src/components/ErrorFallback.tsx` | create | `ErrorFallback`, `RouteErrorBoundary`, `AppErrorBoundary` |
| `web/src/router.tsx` | modify | error boundaries |
| `web/src/main.tsx` | modify | `AppErrorBoundary`, `installSubmitShortcut(window)` |
| `web/src/lib/submitShortcut.ts` | create | `Ctrl+Enter` |
| `web/src/features/task/useTaskModalEscape.ts` | create | `Esc` rule of the Task modal |
| `web/src/features/task/TaskModal.tsx` | modify | marker, `closeOnEscape={false}`, hook |
| `web/src/features/task/TitleField.tsx` | modify only if its `Esc` does not follow the Title rule | Title `Esc` |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/components/AppBanners.test.tsx` | create | network and version banners |
| `web/src/components/ErrorFallback.test.tsx` | create | boundaries |
| `web/src/lib/submitShortcut.test.tsx` | create | `Ctrl+Enter` |
| `web/src/features/task/TaskModalEscape.test.tsx` | create | `Esc` in the Task modal |

Generated (do not edit): none. No dependency is added.

## Contracts

### API

`getMeta` — `GET /api/v1/meta` (P-18, P-19). Response `api/openapi.yaml#/components/schemas/Meta` (`version`, `serverTime`). 401 `unauthorized` (008 redirects), 500 `internal`. Used by the new-version banner (`useGetMeta`) and the recovery probe (plain `getMeta()`). No other operation, no contract change.

### UI

No new route. Frames (brief §13): `91-banner-offline`, `92-banner-new-version`.

Strings (add to `ru.ts`; reuse an existing key with the same text and meaning):

| Key | String | Source |
|---|---|---|
| `app.offline` | «Нет связи с сервером» | P-19 |
| `app.newVersion` | «Доступна новая версия» | P-19 |
| `common.reload` | «Обновить» | P-19 |
| `app.crashed` | «Что-то пошло не так» | brief §12.2 (D4) |

**Network state** (`web/src/lib/network.ts`):

- `type NetworkState = { browserOffline: boolean; serverUnreachable: boolean }`; initial `browserOffline = navigator.onLine === false`, `serverUnreachable = false`.
- Window `offline` → `browserOffline = true`; `online` → `false`. The two listeners are added on the first `subscribeNetwork` call.
- `reportNetworkFailure()` → `serverUnreachable = true`; `reportNetworkSuccess()` → `false`. A change replaces the state object and notifies the listeners; a call that changes nothing notifies nobody.
- Exports: `getNetworkState()`, `subscribeNetwork(listener: () => void): () => void`, `reportNetworkFailure()`, `reportNetworkSuccess()`, `useNetworkState()` (`useSyncExternalStore(subscribeNetwork, getNetworkState)`), `isGatewayFailure(res: Response): boolean` (status 502, 503 or 504 and a `Content-Type` that does not contain `application/problem+json`: a reverse proxy without the server), `resetNetworkState()` (tests: initial state, window listeners removed).
- `customFetch`: when `fetch` rejects and the request was not aborted (`options.signal?.aborted` is false and the error's `name` is not `AbortError`), call `reportNetworkFailure()`; always rethrow. When a response arrives: `isGatewayFailure(res)` ? `reportNetworkFailure()` : `reportNetworkSuccess()`; then the 006 handling runs unchanged.

**Version rule** (`AppBanners.tsx`):

- `buildVersion(): string | null` = `import.meta.env.VITE_APP_VERSION` trimmed; `null` when absent or empty.
- `expected` = `buildVersion()` ?? `firstSeenVersion`, a module variable (not React state) that `AppBanners` sets during render when it is `null` and `meta` is defined, so the first successful `getMeta` answer of this page load fills it. The SPA is embedded in the binary that answers, so the first answer is the build version when the build carries none (`go tool task dev`, a Docker image).
- `isNewVersion(expected: string | null, server: string): boolean` = `expected !== null && server !== '' && server !== expected`.
- `resetVersionState()` clears `firstSeenVersion` (tests).
- Query: `useGetMeta({ query: { refetchInterval: 300_000 } })`; the default `staleTime` 0 lets window focus refetch it (A-14.1).

**`AppBanners`** (brief 6.1): the first child of `AppShell.Main`, above the page, full width of the main area (not over the sidebar), pushing the page down.

- Offline banner when `browserOffline || serverUnreachable`: Mantine `Alert` variant light, color red, radius 0, `mih={36}`, `py={8}` `px={16}`, `icon` Lucide `TriangleAlert` 16, text 12/18 500 «Нет связи с сервером».
- New-version banner when `isNewVersion(expected, meta.version)`: `Alert` variant light, color blue, the same box, `icon` Lucide `Info` 16, «Доступна новая версия», and at the right end Button «Обновить» (size compact-sm, filled, `leftSection` Lucide `RefreshCw` 16) → `reloadPage()`.
- Both shown: offline first. An effect sets `--mj-banner-height` on `document.documentElement.style` to `` `${36 * shownCount}px` `` (`0px` with none, and on unmount).
- Recovery probe: while `serverUnreachable && !browserOffline`, call `getMeta()` at once and then every 10 000 ms, each with `.catch(() => undefined)` (the fetcher reports the outcome). When `serverUnreachable` turns from `true` to `false`, call `queryClient.invalidateQueries({ refetchType: 'active' })` once.
- `board.module.css` (012 page rule): `height: calc(100dvh - 48px - var(--mj-banner-height, 0px))`.

**Error boundaries** (`ErrorFallback.tsx`):

- `ErrorFallback`: Mantine `EmptyState` placed like the not-found page (brief 10.6, centered at one third of the height); `icon` Lucide `TriangleAlert` 24 dimmed; title `t('app.crashed')` «Что-то пошло не так» (brief §12.2, D4), no description; below it `EmptyState.Actions` with Button «Обновить» (variant default, `leftSection` `RefreshCw` 16) → `reloadPage()`.
- `RouteErrorBoundary`: the React Router `ErrorBoundary` component; `const error = useRouteError()`; one `console.error('[microjira] route error', error)` in an effect; renders `ErrorFallback`.
- `AppErrorBoundary`: class component with `getDerivedStateFromError` and `componentDidCatch(error, info)` → `console.error('[microjira] app error', error, info.componentStack)`; renders `ErrorFallback` after an error, else `children`.
- Router: every top-level route object gets `ErrorBoundary: RouteErrorBoundary`; the children of the AppShell layout route move into one pathless child `{ ErrorBoundary: RouteErrorBoundary, children: [...] }`, so a page error keeps the header and sidebar and the next navigation clears it. `router.tsx` keeps exporting the array as `routes` (003).

**`Ctrl+Enter`** (`submitShortcut.ts`, P-19, brief 9.1): `installSubmitShortcut(win: Window): () => void` adds one `keydown` listener (bubble phase) that calls `handleSubmitShortcut(event: KeyboardEvent): boolean` and returns the remover.

1. Act only when `(ctrlKey || metaKey) && !altKey && key === 'Enter' && !isComposing && !defaultPrevented`.
2. Target inside `[contenteditable="true"], [contenteditable=""]` → nothing (the editor keeps Tiptap's `Mod-Enter` hard break; P-19 "ignored in the editor").
3. Target inside a `form`: if its first `button[type="submit"]` is disabled (`disabled`, `aria-disabled="true"`, `data-disabled` or `data-loading`) → nothing; else `preventDefault()` and `form.requestSubmit(submitter ?? undefined)`.
4. Else, the target's closest `.mantine-Modal-content` that is not inside `[data-mj-task-modal]`: its last `button`; when it exists, is not disabled (same test) and is not the Modal close button (`.mantine-Modal-close`) → `preventDefault()` and `click()` (brief 9.1: the action is the last footer button of every dialog, `modals.openConfirmModal` included).
5. Else nothing (Drawer, Popover confirms, pages, the Task modal).

**`Esc`** (`useTaskModalEscape(opened: boolean, onClose: () => void)`, P-15, P-19): `TaskModal` passes `closeOnEscape={false}` and `data-mj-task-modal="true"` to its Mantine `Modal` (the prop lands on the Modal root, which holds overlay and content). While `opened`, a window `keydown` listener in the capture phase decides:

1. Act only on `key === 'Escape' && !isComposing`. `root` = `document.querySelector('[data-mj-task-modal]')`; `content` = the first `[role="dialog"][aria-modal="true"]` inside `root`.
2. Target `document.body` or `document.documentElement` → `onClose()`.
3. Target outside `root` → nothing: a portaled layer closes itself (confirm, «Переместить в проект…» dialog, lightbox, Popover, Menu).
4. Target's closest `[role="dialog"], [role="menu"], [role="listbox"]` exists and is not `content` → nothing (the same layers when portals are off, as under `MantineProvider env="test"`).
5. Target inside `[aria-expanded="true"]`, or inside `[data-mantine-stop-propagation="true"]` and not a text entry (rule 6) → nothing (an open Select or Menu, the trigger of an open dropdown, Menu items).
6. Target is a text entry: inside `[contenteditable="true"], [contenteditable=""]`, a `textarea` that is not `readOnly`, or an `input` that is not `readOnly` and whose `type` is not `checkbox`, `radio`, `button`, `submit`, `reset`, `range`, `color`, `file`, `image` or `hidden` → do not close (P-19: ignored in inputs and in the editor); `setTimeout(…, 0)`, then `blur()` the target if it still has focus. Rule 6 applies even when the text entry or its ancestor carries `data-mantine-stop-propagation` (015 Title, 016 editor, 018 fields). The field's own React `Esc` handler has run by then (Estimate restores and Time entry edit cancels, 018; Title cancels, below); the next `Esc` closes the modal.
7. Otherwise `onClose()`.

Title inline edit (015): `Esc` restores `task.title`, leaves edit mode and sends nothing; a blur after that sends nothing because the trimmed value equals `task.title`. All other dialogs keep Mantine's default: `Esc` closes them, also from their inputs (brief 9.1).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — network, version, error boundary | 1–15 | AC-1–AC-9, AC-13 | 14 |
| B — keyboard | 16–22 | AC-10–AC-12 | 7 |

- After A: the offline and new-version banners work, `build` passes one version to the binary and the SPA, page and app errors show «Что-то пошло не так» with «Обновить»; the AC-13 screenshots are taken; `go tool task verify` is green.
- After B: `Ctrl+Enter` submits forms and dialogs, and `Esc` follows the innermost-layer rule in the Task modal; `go tool task verify` is green; the Report is written.

## Steps

1. Add the strings to `web/src/i18n/ru.ts`.
2. Create `web/src/lib/reload.ts`: `export function reloadPage(): void { window.location.reload(); }`.
3. Create `web/src/lib/network.ts` as in Contracts.
4. In `web/src/api/fetcher.ts`, wrap the `fetch` call as in Contracts; keep the 006 and 008 behavior unchanged.
5. Create `web/src/vite-env.d.ts` with `/// <reference types="vite/client" />` and `interface ImportMetaEnv { readonly VITE_APP_VERSION?: string }`.
6. Create `web/src/components/AppBanners.tsx` exporting `AppBanners`, `buildVersion`, `isNewVersion`, `resetVersionState`.
7. In `web/src/components/AppShell/AppLayout.tsx`, render `<AppBanners />` as the first child of `AppShell.Main`, before the `<Outlet />`.
8. In `web/src/features/board/board.module.css`, change the page height rule as in Contracts.
9. In `Taskfile.yml`, give `build:web` (003; it runs `npm run build`) `env: { VITE_APP_VERSION: "{{.VERSION}}" }` using the top-level `VERSION` var (001, D11); do not change `build` otherwise.
10. Create `web/src/components/AppBanners.test.tsx` with the tests of AC-1–AC-6: MSW handler for `GET /api/v1/meta`, `vi.useFakeTimers({ shouldAdvanceTime: true })` for the probe, `vi.stubEnv('VITE_APP_VERSION', …)` / `vi.unstubAllEnvs()`, `vi.mock('../lib/reload')`, `resetNetworkState()` and `resetVersionState()` in `afterEach`; render through 003's helpers (no own providers, D9).
11. Create `web/src/components/ErrorFallback.tsx` with the three components.
12. In `web/src/router.tsx`, add the error boundaries as in Contracts (the `routes` export stays).
13. In `web/src/main.tsx`, wrap `<RouterProvider>` in `<AppErrorBoundary>` inside the providers.
14. Create `web/src/components/ErrorFallback.test.tsx` with the tests of AC-7–AC-9: use 003's `renderRoute(path, { routes: [...] })` from `web/src/test/render.tsx` with a test route array (a layout route + a throwing page + a second page; no own providers); for AC-8 import `routes` from `web/src/router.tsx`; silence `console.error` with `vi.spyOn`.
15. Run the Part A Verify lines; take the screenshots of AC-13.
16. Create `web/src/lib/submitShortcut.ts` with `installSubmitShortcut` and `handleSubmitShortcut`.
17. In `web/src/main.tsx`, call `installSubmitShortcut(window)` once before `createRoot(…).render(…)`.
18. Create `web/src/lib/submitShortcut.test.tsx` with the tests of AC-10 and AC-11 (`renderWithProviders`; the confirm through `modals.openConfirmModal`, D9).
19. Create `web/src/features/task/useTaskModalEscape.ts` with the hook and an exported pure `isTextEntry(el: Element): boolean`.
20. In `web/src/features/task/TaskModal.tsx`, replace 015's `closeOnEscape={!fieldEditing}` with `closeOnEscape={false}`, add `data-mj-task-modal="true"` to the `Modal` and call `useTaskModalEscape(opened, closeTask)` with the Modal's own `opened` and `onClose` handler; the `fieldEditing` state and the `onEditingChange` props may stay or be removed (record which under Decisions). In `web/src/features/task/TitleField.tsx`, check the Title rule (015 already restores on `Esc` and saves nothing for an unchanged value); change it only where it differs.
21. Create `web/src/features/task/TaskModalEscape.test.tsx` with the tests of AC-12 (the 015 TaskModal test handlers and render setup; open «Удалить» through the header ⋯ «Действия»).
22. Run the Part B Verify lines; write the Report (Decisions, the AC-13 screenshots).

## Acceptance criteria

- AC-1: a window `offline` event shows «Нет связи с сервером» (red `Alert`); `online` hides it while the server state is fine. Proof: `web/src/components/AppBanners.test.tsx` "offline and online events toggle the banner".
- AC-2: a request that fails with a network error (`HttpResponse.error()`) shows the banner; the probe calls `getMeta` at once and every 10 s; after the first 200 the banner hides and active queries refetch once. Proof: `AppBanners.test.tsx` "a failed request shows the banner until the probe succeeds".
- AC-3: a 503 with `text/html` shows the banner; a 500 and a 502 with `application/problem+json` and an aborted request do not. Proof: `AppBanners.test.tsx` "only network and gateway failures count".
- AC-4: `isNewVersion`: (`v1`, `v2`) → true; (`v1`, `v1`), (`null`, `v2`), (`v1`, `''`) → false. With `VITE_APP_VERSION=v1.0.0` and `getMeta` → `v1.1.0` the blue banner «Доступна новая версия» shows and «Обновить» calls `reloadPage`; with `v1.0.0` it does not. Proof: `AppBanners.test.tsx` "new version banner".
- AC-5: without `VITE_APP_VERSION`, a first `getMeta` answer `v1` shows nothing and a later answer `v2` (refetch) shows the banner. Proof: `AppBanners.test.tsx` "first seen version without a build version".
- AC-6: with both banners the offline one comes first and `--mj-banner-height` is `72px`; with none it is `0px`. Proof: `AppBanners.test.tsx` "both banners, offline first".
- AC-7: a page that throws renders `ErrorFallback` inside the layout (the layout text stays): «Что-то пошло не так» is visible above «Обновить»; «Обновить» calls `reloadPage`; a click on a layout link renders the next page. Proof: `web/src/components/ErrorFallback.test.tsx` "route error keeps the layout and resets on navigation".
- AC-8: every object of the exported `routes` array has `ErrorBoundary === RouteErrorBoundary`, and the layout route's only child is pathless with the same `ErrorBoundary`. Proof: `ErrorFallback.test.tsx` "routes carry the error boundary".
- AC-9: `AppErrorBoundary` renders `ErrorFallback` when a child throws: «Что-то пошло не так» and «Обновить» are visible. Proof: `ErrorFallback.test.tsx` "app boundary catches errors outside the router".
- AC-10: `Ctrl+Enter` and `Meta+Enter` in a `textarea` of a form submit it once; nothing happens with a disabled submit button, inside `[contenteditable="true"]` or while `isComposing`. Proof: `web/src/lib/submitShortcut.test.tsx` "submits the form that holds the focus", "ignores the editor, IME and a disabled submit".
- AC-11: in a `modals.openConfirmModal` dialog with focus on «Отмена», `Ctrl+Enter` calls `onConfirm`; nothing is clicked inside a `Modal` with `data-mj-task-modal`, inside a `Drawer`, or inside a `Popover`. Proof: `submitShortcut.test.tsx` "confirms a dialog without a form", "never clicks in the Task modal, a Drawer or a Popover".
- AC-12: in the Task modal: `Esc` on the close button closes it (`?task=` removed); `Esc` inside the open «Срок» popover closes only the popover; `Esc` in the Title edit restores the Title, sends no `updateTask` and keeps the modal, and a second `Esc` closes it; `Esc` in the editor keeps the modal and moves focus out of the editor; `Esc` in the «Удалить задачу?» confirm closes only the confirm. Proof: `web/src/features/task/TaskModalEscape.test.tsx` "esc closes the modal", "esc closes only the popover", "esc cancels the title edit first", "esc in the editor keeps the modal", "esc closes only the stacked confirm".
- AC-13 (visual): the Report contains desktop light screenshots matching frames `91-banner-offline` (Board «Дом» on a seeded Instance, `microjira seed`, 028; DevTools network "Offline") and `92-banner-new-version` (built binary, DevTools "Override content" of `/api/v1/meta` with another `version`).

## Verify

After Part A:

```
go tool task test:web:one FILE=src/components/AppBanners.test.tsx
go tool task test:web:one FILE=src/components/ErrorFallback.test.tsx
go tool task build
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/lib/submitShortcut.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModalEscape.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `go tool task build` passes the same version string to `-X main.version=` and to `VITE_APP_VERSION`; the Report quotes the changed `Taskfile.yml` lines.
- The 006, 008, 012, 015, 016 and 018 tests pass; a test that relied on `Esc` closing the Task modal from a text field or the editor is updated to the new rule and listed in the Report.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).

## Notes for the worker

- The task is above one commit budget (20 hand-written files, about 650 lines), so it runs in the two Parts above, one commit each, without asking (D1). `main.tsx` changes in both Parts.
- Mantine 9.7.2 facts (read in the package source): `useModal` registers `useWindowEvent('keydown', …, { capture: true })` per open Modal and skips it only when `closeOnEscape` is false or the target has `data-mantine-stop-propagation="true"`; Combobox inputs set that attribute while their dropdown is open and Menu items always do; Popover closes through `onKeyDownCapture` on its dropdown; `OptionalPortal` renders inline when `env === 'test'`; `data-*` props of `Modal` reach the root `Box`; Modal and Drawer content have `role="dialog"` and `aria-modal="true"`, Popover dropdowns `role="dialog"` without `aria-modal`; static class names (`mantine-Modal-content`, `mantine-Modal-close`) are on by default.
- Because the Task modal listener runs in the capture phase, it cannot see a later `preventDefault()`; decide from the target only, as the rule says. React handlers run after it, so the field's own `Esc` logic still runs before the scheduled blur.
- jsdom: `HTMLElement.isContentEditable` is not implemented (use the `contenteditable` attribute selector); `window.location.reload` cannot be spied on (hence `reload.ts` and `vi.mock`); `HTMLFormElement.requestSubmit` exists. user-event: `await user.keyboard('{Control>}{Enter}{/Control}')`.
- MSW 3: `HttpResponse.error()` makes `fetch` reject like a network failure; `delay()` plus an `AbortController` gives an aborted request.
- TanStack Query 5.104.2 pauses queries and mutations while `onlineManager` reports offline and resumes them on `online`; do not add global `onError` handlers that navigate or reset state: P-19 keeps unsaved edits, and 015/016 already keep them in their fields and drafts.
- `navigator.onLine` is not a secure-context API (A-8, ADR 0005); never use `navigator.clipboard` or `crypto.randomUUID`.
- The `routes` export must not change the route paths; 008's `next` handling and 003's not-found route stay as they are.
- P-19 lists `Esc` and `Ctrl+Enter` among shortcuts "ignored in inputs and in the editor". This task reads it as: `Esc` never closes the Task modal from a text field or the editor, `Ctrl+Enter` never acts in the editor, and dialog forms (brief 9.1) react to both keys from their inputs. Record this under Decisions.
- Do not touch the Dockerfile, the mobile search, the screenshot spec or 015's autosave retry.

## Report

### What changed

**Part A — network, version, error boundary** (`4f77bff`)

- `web/src/lib/network.ts` (new): the store of P-19 — `getNetworkState()`,
  `subscribeNetwork()` (the two window `offline`/`online` listeners arrive on the first call),
  `reportNetworkFailure()` / `reportNetworkSuccess()` (a no-op call notifies nobody),
  `useNetworkState()` (`useSyncExternalStore`), `isGatewayFailure()` (502/503/504 without
  `application/problem+json`) and `resetNetworkState()`.
- `web/src/api/fetcher.ts`: a rejected `fetch` that was not aborted reports a network failure and is
  rethrown; any arriving response reports success, except a gateway failure, which reports a loss.
  The 006 Problem parsing and the 008 401 redirect are untouched.
- `web/src/lib/reload.ts` (new): `reloadPage()`, the one indirection a test can mock (jsdom cannot spy
  on `window.location.reload`).
- `web/src/vite-env.d.ts` (new): `VITE_APP_VERSION?: string` on `ImportMetaEnv`.
- `web/src/components/AppBanners.tsx` (new): the two alerts of brief §6.1, the version rule
  (`buildVersion`, `firstSeenVersion`, `isNewVersion`, `resetVersionState`), the 10 s recovery probe
  with `getMeta()`, the one `invalidateQueries({ refetchType: 'active' })` on recovery, and the
  `--mj-banner-height` effect.
- `web/src/components/AppShell/AppLayout.tsx`: `<AppBanners />` is the first child of
  `AppShell.Main`, above the page and under the header.
- `web/src/features/board/board.module.css`: `height: calc(100dvh - 48px - var(--mj-banner-height, 0px))`.
- `Taskfile.yml`: `build:web` gets the version of the binary:

  ```yaml
    build:web:
      desc: Build the SPA into web/dist
      dir: web
      env:
        # 031: the SPA carries the same version string as `-X main.version` (005, D11).
        VITE_APP_VERSION: '{{.VERSION}}'
      cmds:
        - npm run build
  ```

  `go tool task build` prints `-X main.version=7aee6e0-dirty`, `bin/microjira.exe version` answers
  `7aee6e0-dirty`, and the string is in `web/dist/assets/index-*.js`.
- `web/src/components/ErrorFallback.tsx` (new): `ErrorFallback` (the `EmptyState` of brief §10.6 with
  `app.crashed` and `common.reload`), `RouteErrorBoundary` (`useRouteError` + one log line) and
  `AppErrorBoundary` (`getDerivedStateFromError` + `componentDidCatch` log).
- `web/src/router.tsx`: every top-level route and the AppShell route carry `ErrorBoundary`, and the
  pages of the shell moved into one pathless child that carries it too; the `routes` export and every
  path are unchanged.
- `web/src/main.tsx`: `<RouterProvider>` is wrapped in `<AppErrorBoundary>` inside the providers.
- `web/src/i18n/ru.ts`: `app.offline`, `app.newVersion`, `app.crashed`, `common.reload`.

**Part B — keyboard** (this Part's commit: `feat(web): one Esc rule and Ctrl+Enter everywhere [task-031 part B]`)

- `web/src/lib/submitShortcut.ts` (new): `handleSubmitShortcut()` in the contract's five steps and
  `installSubmitShortcut(win)` (one bubble-phase listener, returns the remover).
- `web/src/main.tsx`: `installSubmitShortcut(window)` once before `createRoot(…).render(…)`.
- `web/src/features/task/useTaskModalEscape.ts` (new): the exported pure `isTextEntry(el)` and
  `useTaskModalEscape(opened, onClose)` — a capture-phase window listener that decides from the
  target only, in the contract's order (no focus → close; outside the modal root → nothing; another
  dialog/menu/listbox → nothing; an open dropdown trigger → nothing; a text entry → keep the modal
  and give the focus up; otherwise → close).
- `web/src/features/task/TaskModal.tsx`: `closeOnEscape={false}`, `data-mj-task-modal="true"` and
  `useTaskModalEscape(true, onClose)`. The `fieldEditing` value is gone; the two `useState` setters
  stay so `TitleField` (015) and `DescriptionEditor` (016) keep passing `onEditingChange` unchanged.
  `TitleField` itself needed no change: `Esc` already restores the Title, and a blur after that
  sends nothing because the trimmed value equals `task.title`.
- Tests: `web/src/components/AppBanners.test.tsx` (6), `web/src/components/ErrorFallback.test.tsx`
  (3), `web/src/lib/submitShortcut.test.tsx` (4), `web/src/features/task/TaskModalEscape.test.tsx` (5).

### Decisions

1. **`Esc` never closes the Task modal from a text entry; it gives the focus up.** This is the task
   file's reading of P-19 (Notes for the worker): the modal stays, the field's own React `Esc`
   handler runs first (018 Estimate and Time entry edit, 015 Title), and the next `Esc` closes.
   `Ctrl+Enter` likewise never acts in the editor and does act in dialog forms.
2. **The version banner uses `py={4}`, not the offline banner's `py={8}`.** Frames 91/92 fix one row
   at 36 px, and the stock `Alert` root carries a 1 px transparent border: 4 + 26 (the `compact-sm`
   Button) + 4 + 2 = 36. With `py={8}` the row is 42 px, which would also contradict
   `--mj-banner-height` (`36 * shownCount`) and make the Board 6 px taller than its box. Measured in
   the live DOM: banner `y=48 h=36`, button `y=53 h=26`.
3. **Icon colours follow the design spec**: `var(--mj-overdue)` for the offline triangle and
   `--mantine-color-blue-6` for the version `Info`; the box stays the stock `variant="light"` fill
   (red-1 `#ffe3e3`, blue-1 `#d0ebff`), which README §3 deviation 4 makes the code value.
4. **`useTaskModalEscape(true, onClose)`** is called with the literal `opened` of the `Modal` in
   `TaskModal`, because that component is mounted only while a Task is resolved and its Modal is
   always `opened`.
5. **The AppShell layout route also carries `ErrorBoundary`.** The contract asks for the top-level
   routes and the pathless child; one more keeps an error thrown by the layout itself inside the
   shell instead of replacing the whole page.
6. **An aborted request is `options.signal?.aborted === true` or an error named `AbortError`** — the
   two forms `fetch` produces in a browser and in jsdom.
7. **The `Esc` rule is applied in the contract's order, not in the cheapest order**: a text entry is
   recognised before `data-mantine-stop-propagation` is consulted, so 015's Title input, 016's editor
   and 018's fields behave the same whether or not they carry the attribute.
8. Internal names: `AppBanners`, `ErrorFallback`, `RouteErrorBoundary`, `AppErrorBoundary`,
   `handleSubmitShortcut`, `installSubmitShortcut`, `useTaskModalEscape`, `isTextEntry`,
   `buildVersion`, `isNewVersion`, `resetVersionState`, `getNetworkState`, `subscribeNetwork`,
   `reportNetworkFailure`, `reportNetworkSuccess`, `useNetworkState`, `isGatewayFailure`,
   `resetNetworkState` are the names the code uses, as the Contracts wrote them.

### Deviations from the task file

1. **`web/src/features/archive/ArchiveActions.test.tsx` (021) gained a `GET /api/v1/projects/1`
   handler.** `ArchivePage` has always read its Project for the title, and this test answered that
   request with an unhandled one, which MSW passes to the real network and which fails. The fetcher
   now reports such a failure as "server unreachable"; the recovery probe then succeeded and
   validated every active query, which made the failing query fail again — a refetch loop the test's
   `settle()` saw as never-ending. The handler is the missing piece of the test's own fixture, not a
   change of the tested behavior; it is one file beyond the task's Files table.
2. **`web/src/features/task/TaskModal.test.tsx` (015) "description debounce and flush on close" was
   updated to the new `Esc` rule.** It typed into the editor after `Esc`; rule 6 now blurs the
   editor, so the test returns to the editor and retypes the Description before closing the modal.
   The asserted bodies are unchanged: `{description: 'Новое', version: 1}` after the debounce and
   `{description: 'Новое описание', version: 2}` on close. No other 006/008/012/015/016/018 test
   changed.
3. **The version banner's block padding** (Decision 2) reads "the same box" of brief §6.1 as the
   same 36 px row, not the same 8 px block padding, because a 26 px button cannot fit in it.

### Follow-ups

- 032 captures frames 91 and 92 in `e2e/screenshots.spec.ts`; the two PNGs below then become history,
  as the 003/019 screenshots did. 032 should also decide on the "both banners at once" state: brief
  §6.1 line 265 gives the rule («offline on top»), and no frame draws it.
- The recovery probe refetches the active queries once per `serverUnreachable` transition, as the
  contract asks. In a browser a network-level failure affects the whole origin, so a state that
  answers `/api/v1/meta` but fails another request at the network level cannot occur; the MSW-only
  loop of Deviation 1 is the only way to see it. A future task that wants a guard could ignore a
  failure of a query that is already in error.
- No offline queue and no automatic retry of failed saves, as the task file's Out of scope says;
  015's «Повторить» stays the retry path.

### Acceptance criteria and their oracles

| AC | Oracle (independent of this session) | Evidence |
|---|---|---|
| AC-1 | P-19, brief §6.1 line 263, frame `91-banner-offline` | `AppBanners.test.tsx` "offline and online events toggle the banner" (red light `Alert`) |
| AC-2 | P-19 (network loss + banner), the task Contracts (probe, 10 s, one refetch) | `AppBanners.test.tsx` "a failed request shows the banner until the probe succeeds" (2 attempts at once, a third after 10 s, one `invalidateQueries({refetchType:'active'})`) |
| AC-3 | the task Contracts (`isGatewayFailure`), A-7 (Problem body) | `AppBanners.test.tsx` "only network and gateway failures count" (500 no, 502 + Problem no, 503 + `text/html` yes, abort no) |
| AC-4 | P-19 ("New server version"), the task Contracts (version rule), frame `92-banner-new-version` | `AppBanners.test.tsx` "new version banner" (`isNewVersion` matrix, blue banner, «Обновить» → `reloadPage`, same version → nothing) |
| AC-5 | the task Contracts (`firstSeenVersion`) | `AppBanners.test.tsx` "first seen version without a build version" |
| AC-6 | brief §6.1 line 265 (offline on top), the task Contracts (`36 * shownCount`) | `AppBanners.test.tsx` "both banners, offline first" (`0px`, `36px`, `72px`, `0px` on unmount) |
| AC-7 | brief §10.6 (placement) and §12.2 (copy), the design spec's EmptyState mapping | `ErrorFallback.test.tsx` "route error keeps the layout and resets on navigation" |
| AC-8 | the task Contracts (router shape) | `ErrorFallback.test.tsx` "routes carry the error boundary" |
| AC-9 | brief §12.2, D4 | `ErrorFallback.test.tsx` "app boundary catches errors outside the router" |
| AC-10 | P-19, brief §9.1 (footer action) | `submitShortcut.test.tsx` "submits the form that holds the focus", "ignores the editor, IME and a disabled submit" |
| AC-11 | P-19, brief §9.1, the task Contracts (rule 4) | `submitShortcut.test.tsx` "confirms a dialog without a form", "never clicks in the Task modal, a Drawer or a Popover" |
| AC-12 | P-15, P-19, the Mantine 9.7.2 facts of the task file, the design spec (no frame: behaviour) | `TaskModalEscape.test.tsx` "esc closes the modal", "esc closes only the popover", "esc cancels the title edit first", "esc in the editor keeps the modal", "esc closes only the stacked confirm" |
| AC-13 | the design frames `91-banner-offline` / `92-banner-new-version` (design spec, `docs/design/README.md` §1) | the two committed PNGs below and the measured DOM facts |

### Screenshots (AC-13)

`docs/tasks/031-screens/`, captured from this branch's production build (`go tool task build` →
`bin/microjira.exe`, version `7aee6e0-dirty`) on a seeded Instance (`microjira seed`, 028; temp
`MICROJIRA_DATA_DIR`, `127.0.0.1:8123`), Chromium of the pinned `@playwright/test` 1.64.0 at
1440×900, `colorScheme: 'light'`, `locale: 'ru-RU'`, `timezoneId: 'Europe/Moscow'`, by a throwaway
script in `.dsh/.state/scratch/031/` (outside the worktree, not committed).

| Frame | File | Measured against the frame |
|---|---|---|
| `91-banner-offline` D/L | `docs/tasks/031-screens/91-banner-offline.desktop.light.png` | 1440×900 RGB; header 1200×48 at x240, title «Дом»; banner x240 y48 **w1200 h36** (DevTools network off), fill `#ffe3e3` (stock `variant="light"` red-1, README §3 dev. 4), `triangle-alert` 16×16, text 12/18 500 at y57 (centre 66 = the row centre); Board «Дом» below: toolbar with «Просрочено / Сегодня / Неделя / Без срока», Columns «Сделать», «В работе», «Готово», ghost column |
| `92-banner-new-version` D/L | `docs/tasks/031-screens/92-banner-new-version.desktop.light.png` | same page with `/api/v1/meta` overridden to `version: "v1.1.0"` (the SPA's build version is `7aee6e0-dirty`); banner x240 y48 **w1200 h36**, fill `#d0ebff` (blue-1), `info` 16 blue-6; filled `compact-sm` «Обновить» with `refresh-cw` 99×26 at x1324 y53 (right edge 1423 = 1440 − 16 − 1 px border, centre 66), `--mj-banner-height` `36px` |

Both screenshots show the banner pushing the page down, not covering it; `--mj-banner-height` is
`36px` in both states (checked in the live DOM at capture time). A dark or mobile variant does not
exist for either frame (README §1 lines 54–55; the design spec says so explicitly).

### Verification

| # | Command | Result |
|---|---|---|
| 1 | `go tool task test:web:one FILE=src/components/AppBanners.test.tsx` | pass — 6 tests |
| 2 | `go tool task test:web:one FILE=src/components/ErrorFallback.test.tsx` | pass — 3 tests |
| 3 | `go tool task build` | pass — `-X main.version=7aee6e0-dirty`; the same string in `web/dist/assets/index-*.js` |
| 4 | `go tool task test:web:one FILE=src/lib/submitShortcut.test.tsx` | pass — 4 tests |
| 5 | `go tool task test:web:one FILE=src/features/task/TaskModalEscape.test.tsx` | pass — 5 tests |
| 6 | `go tool task verify` (after Part A, then after Part B) | pass both times — `gen:check` clean, `golangci-lint` 0 issues, `biome ci` 179 files, `tsc -b`, `check:cyrillic`, all Go packages `ok`, web 57 files / **328 tests**, `vite build` and `go build` ok |

### Definition of Done

- `go tool task verify` is green (run twice, once per Part; exit 0 each time).
- The same version string reaches `-X main.version=` and `VITE_APP_VERSION`: the screenshot build
  answered `7aee6e0-dirty` from `bin/microjira.exe version` and carried the same string in
  `web/dist/assets/index-*.js`, and any build of this branch answers its own
  `git describe --tags --always --dirty` value in both places; the `Taskfile.yml` lines are quoted
  above.
- The 006, 008, 012, 015, 016 and 018 tests pass; the 015 test that relied on the editor keeping the
  focus after `Esc` is updated to the new rule (Deviation 2), and the 021 `ArchiveActions` fixture
  gained the Project handler (Deviation 1) — both listed above.
- The only new UI strings are in `web/src/i18n/ru.ts`; `check:cyrillic` passes, so no Cyrillic is in
  `web/src/**/*.{ts,tsx}` outside `i18n/` and `*.test.tsx`.
- Generated code untouched: `gen:check` is green, no file under `internal/apigen`,
  `internal/db/store` or `web/src/api/gen` changed.
- No dependency was added or upgraded; `web/package.json` and `web/package-lock.json` are unchanged.
- Every acceptance criterion is listed with its oracle and the test that proves it; AC-13 is proven
  by the two committed PNGs above.

