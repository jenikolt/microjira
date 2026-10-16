# 008 — Login page, session guard and logout (web)

## Context

P-17 sends the Owner to `/login` when there is no valid session and back to the page they wanted after login; A-14.2 puts the session check into a layout route. Earlier tasks provide: 003 `web/src/router.tsx` (data router for the P-19 routes, AppShell layout route, NotFound), `web/src/components/AppShell` with the sidebar item «Выйти» as a placeholder, the wordmark «microjira» in the dictionary, `t()`, `test/render.tsx`; 006 the generated hooks `useLogin`, `useLogout`, `useGetSession` (`web/src/api/gen/endpoints/auth/auth.ts`), `customFetch` and `ApiError` (`web/src/api/fetcher.ts`), `errorMessage` and `retryAfterMinutes` (`web/src/api/errors.ts`), the strings `errors.invalid_password` and `errors.too_many_attempts`, the MSW server (`web/src/test/msw/server.ts`) and its `defaultHandlers` array (`web/src/test/msw/handlers.ts`, empty); 007 the server side (cookie session, 401 `unauthorized`, 401 `invalid_password`, 429 with `retryAfterSeconds`). This task adds the `/login` page, the `RequireSession` layout guard, safe `next` handling, a 401 hook in `customFetch` and the working «Выйти». Later: 009 adds the Owner time-zone provider and the first-login bootstrap inside the guard and «Выйти на всех устройствах» (it reuses `afterLogout`); 016 keeps unsaved Description text across this redirect; 031 adds the offline banner.

## Goal

An Owner without a session lands on `/login`, logs in, returns to the requested page, and can log out from the sidebar.

## Dependencies

- 007 is `done` (and 006, 003 through it). Assumed facts:
  - `router.tsx` exports the router object made by `createBrowserRouter` (A-14.1 `RouterProvider`); routes other than `/login` are children of one AppShell layout route.
  - `ApiError` has `status`, `code`, `retryAfterSeconds`; `retryAfterMinutes(error)` rounds up to whole minutes (minimum 1); `errorMessage(error)` maps any error to a Russian message.
  - `web/src/test/render.tsx` (003, A-15): `renderRoute(path, { routes?, queryClient? })` renders the real app routes in `createMemoryRouter` inside Mantine (`env="test"`), `ModalsProvider`, `Notifications` and a fresh `QueryClient` (`retry: false`), and returns `{ router, queryClient, ... }`; `renderWithProviders(ui, { route })` does the same with a `MemoryRouter`. MSW starts in `web/src/test/setup.ts` with `onUnhandledRequest: 'error'`; `server.resetHandlers()` keeps `defaultHandlers`.
  - 003's `web/src/components/AppShell/AppLayout.test.tsx` renders the real routes with `renderRoute`; once the guard exists, those renders call `GET /api/v1/auth/session`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- Route `/login` with `LoginPage` (brief §10.1), outside the AppShell.
- Layout guard `RequireSession` around the AppShell layout route (A-14.2).
- `safeNext` / `loginPath` (same-origin path rule).
- `setUnauthorizedHandler` in `customFetch`: any 401 `unauthorized` (not the login call) sends the Owner to `/login?next=…`.
- Sidebar and drawer «Выйти» → `logout` → `/login`.

## Out of scope

- Settings page and «Выйти на всех устройствах» — 009.
- Owner time-zone context and first-login bootstrap — 009.
- Keeping unsaved Description text across the redirect — 016.
- Offline / new-version banners — 031.
- An automatic redirect away from `/login` for a logged-in Owner (no spec asks for it).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/features/auth/LoginPage.tsx` | create | `/login` page |
| `web/src/features/auth/RequireSession.tsx` | create | layout guard |
| `web/src/features/auth/next.ts` | create | `safeNext`, `loginPath` |
| `web/src/features/auth/session.ts` | create | `redirectToLogin`, `afterLogout`, `useLogoutAction` («Выйти» behavior) |
| `web/src/features/auth/next.test.ts` | create | unit tests |
| `web/src/features/auth/LoginPage.test.tsx` | create | page tests (MSW) |
| `web/src/features/auth/RequireSession.test.tsx` | create | guard and redirect tests |
| `web/src/features/auth/logout.test.tsx` | create | «Выйти» tests |
| `web/src/api/fetcher.ts` | modify | `setUnauthorizedHandler` |
| `web/src/api/fetcher.test.ts` | modify | 401 hook tests |
| `web/src/router.tsx` | modify | `/login` route, guard |
| `web/src/main.tsx` | modify | register the 401 handler |
| `web/src/components/AppShell/Sidebar.tsx` | modify | «Выйти» calls `useLogoutAction().logout` |
| `web/src/i18n/ru.ts` | modify | login strings |
| `web/src/test/msw/handlers.ts` | modify | default `getSession` handler (200) |

Generated (do not edit): none new (hooks come from 006).

## Contracts

### API

Used, not changed (`api/openapi.yaml`, tag `auth`):

- `login` — `POST /api/v1/auth/login` with `{ password }` (`useLogin`, variables `{ data: { password } }`): 204 → logged in; 401 `invalid_password`; 429 `too_many_attempts` with `retryAfterSeconds`; 400 when empty (never sent: the page does not submit an empty field).
- `getSession` — `GET /api/v1/auth/session` (`useGetSession`): 200 → valid session; 401 `unauthorized` → no session.
- `logout` — `POST /api/v1/auth/logout` (`useLogout`): 204; 401 when the session already ended.

### Database

None.

### UI

Routes (P-19): `/login` (public, no AppShell); every other route, NotFound included, renders inside `RequireSession` → AppShell layout route.

Frames (brief §13): `01-login-default` (D/L, M/L), `02-login-error` (D/L), `03-login-throttled` (D/L).

Strings (add to `web/src/i18n/ru.ts`; reuse existing keys where noted):

| Key | String | Source |
|---|---|---|
| `login.password` | «Пароль» | P-17 |
| `login.submit` | «Войти» | P-17 |
| `errors.invalid_password` (006, reuse) | «Неверный пароль» | P-17 |
| `errors.too_many_attempts` (006, reuse) | «Слишком много попыток. Повторите через {n} мин.» | P-17 |
| 003's wordmark key (reuse) | «microjira» | brief §6.1 |
| 003's «Выйти» key (reuse) | «Выйти» | P-17, P-19 |

`LoginPage` (brief §10.1, component map: `Paper withBorder`, `PasswordInput`, `Button`):

- Full-height Mantine `Center` (`mih="100dvh"`, `px={16}`), body background; inside a `Paper withBorder` with `w="100%"`, `maw={360}`, `radius="lg"` (8 px), `p={24}`, `bg="var(--mj-card-bg)"` (Paper's default border color equals `--mj-border` in both themes). Vertically centered on desktop and mobile.
- Content: wordmark `Text` 15/22 600 (`fz="lg"`, `lh="lg"`, `fw={600}`, `ta="center"`); 16 px gap; `PasswordInput` label «Пароль», `autoFocus`, `autoComplete="current-password"`; 12 px gap; `Button` type `submit`, `fullWidth`, variant filled, label «Войти», `loading` while the mutation is pending.
- Form: `@mantine/form` `useForm({ initialValues: { password: '' } })`. Submit with an empty value (`''`, no trimming: a password may contain spaces) → no request, no message (**decision**: no approved copy for it).
- Success → `queryClient.clear()`, then `navigate(safeNext(searchParams.get('next')), { replace: true })`.
- Errors as the `PasswordInput` error (11/16, brief §3.1): `invalid_password` → `t('errors.invalid_password')`; `too_many_attempts` → `t('errors.too_many_attempts', { n: retryAfterMinutes(error) })` (12 for 661 s); anything else → `errorMessage(error)`. The typed value stays; the error clears when the value changes (Mantine form default).
- States: default (frame 01), pending (button loading), wrong password (frame 02), throttled (frame 03).

`RequireSession` (A-14.2): `useGetSession()` with the 006 default query options (focus refetch on).

- Error is an `ApiError` with status 401 → `<Navigate to={loginPath(location)} replace />`.
- Pending (no data yet) → render nothing.
- Success → `<Outlet />`.
- Any other error (network, 500) → `<Outlet />` (**decision**: pages show their own errors; 031 adds the offline banner).

`next.ts`:

- `safeNext(raw: string | null): string` returns `raw` only when all hold, else `'/'`: starts with `/` but not `//`; contains no `\`; contains no character below U+0020 and no U+007F; `new URL(raw, window.location.origin).origin === window.location.origin`; its pathname is not `/login`.
- `loginPath(loc: { pathname: string; search: string }): string` → `'/login'` when `loc.pathname === '/login'`, else `` `/login?next=${encodeURIComponent(loc.pathname + loc.search)}` ``.

`fetcher.ts`: `export function setUnauthorizedHandler(handler: (() => void) | null): void`. In `customFetch`, after building an `ApiError` with `status === 401` and `code === 'unauthorized'`, call the handler unless `url` is `/api/v1/auth/login`; then throw as before.

`session.ts`: `redirectToLogin(router: Pick<typeof router, 'state' | 'navigate'>): void` → `const loc = router.state.location; if (loc.pathname !== '/login') void router.navigate(loginPath(loc), { replace: true });`. `afterLogout(queryClient: QueryClient, navigate: NavigateFunction): void` → `queryClient.clear(); navigate('/login', { replace: true });`. `main.tsx` calls `setUnauthorizedHandler(() => redirectToLogin(router))` before rendering.

`useLogoutAction(): { logout: () => void; pending: boolean }` (also in `session.ts`) wraps `useLogout`: success, or an `ApiError` with status 401 → `afterLogout`; any other error → `notifications.show({ color: 'red', message: errorMessage(error) })` and stay. The sidebar item «Выйти» (desktop navbar and mobile drawer, brief §6.1, Lucide `LogOut` 16 dimmed) calls `logout`; the drawer closes on tap as 003 does for other items.

## Steps

1. Add `login.password` and `login.submit` to `web/src/i18n/ru.ts`.
2. Create `web/src/features/auth/next.ts` with `safeNext` and `loginPath`.
3. Create `web/src/features/auth/next.test.ts` with the cases of AC-1; run Verify line 1.
4. In `web/src/api/fetcher.ts`, add `setUnauthorizedHandler` and the call in `customFetch`.
5. In `web/src/api/fetcher.test.ts`, add the tests of AC-6; run Verify line 2.
6. Create `web/src/features/auth/session.ts` with `redirectToLogin` and `afterLogout`.
7. Create `web/src/features/auth/RequireSession.tsx`.
8. Create `web/src/features/auth/LoginPage.tsx`.
9. In `web/src/router.tsx`, add the top-level route `{ path: '/login', element: <LoginPage /> }` and wrap 003's AppShell layout route in `{ element: <RequireSession />, children: [ … ] }`.
10. In `web/src/main.tsx`, call `setUnauthorizedHandler(() => redirectToLogin(router))` before `createRoot(...).render`.
11. Add `useLogoutAction` to `web/src/features/auth/session.ts`; in `web/src/components/AppShell/Sidebar.tsx`, replace the «Выйти» placeholder with `useLogoutAction().logout`.
12. In `web/src/test/msw/handlers.ts`, add to `defaultHandlers` the handler `http.get('/api/v1/auth/session', () => HttpResponse.json({ authenticated: true }))`, so every route test (003's `AppLayout.test.tsx` included) renders behind the guard. Run Verify line 6.
13. Create `web/src/features/auth/LoginPage.test.tsx`, `web/src/features/auth/RequireSession.test.tsx` and `web/src/features/auth/logout.test.tsx` with the tests named in the acceptance criteria. Use MSW handlers (`http.post('/api/v1/auth/login', …)`, `http.get('/api/v1/auth/session', …)`, `http.post('/api/v1/auth/logout', …)`) and 003's `renderRoute(path)` with the real routes (D9: no per-test provider wrapping); assert the location through the returned `router.state.location` (`pathname + search`). A test that needs a 401 session overrides the default handler with `server.use(...)`.
14. Run Verify lines 3–5, then `go tool task verify`; with `go tool task dev`, take the screenshots of AC-8; write the Report.

## Acceptance criteria

- AC-1: `safeNext`: `/projects/1?task=5` and `/` are kept; `null`, `''`, `projects`, `//evil.com`, `/\evil.com`, `https://evil.com`, `/\t/evil.com` and `/login?next=/x` give `/`. `loginPath({ pathname: '/projects/1', search: '?task=5' })` → `/login?next=%2Fprojects%2F1%3Ftask%3D5`; `loginPath({ pathname: '/login', search: '' })` → `/login`. Proof: `web/src/features/auth/next.test.ts` "keeps same-origin paths", "rejects unsafe next", "builds the login path".
- AC-2: at `/projects/1?task=5`, `getSession` 401 → location `/login?next=%2Fprojects%2F1%3Ftask%3D5`; with 200 the page content renders and no redirect happens. Proof: `web/src/features/auth/RequireSession.test.tsx` "redirects to login with next", "renders the page with a session".
- AC-3: on `/login?next=%2Fprojects%2F1%3Ftask%3D5`, typing a password and pressing Enter posts `{"password":"…"}` and, after 204, lands on `/projects/1?task=5`; with `next=//evil.com` it lands on `/`. Proof: `web/src/features/auth/LoginPage.test.tsx` "logs in and returns to next", "unsafe next goes home".
- AC-4: 401 `invalid_password` shows «Неверный пароль»; 429 with `retryAfterSeconds: 661` shows «Слишком много попыток. Повторите через 12 мин.»; a 500 shows the 006 message for `internal`; an empty field sends no request. Proof: `LoginPage.test.tsx` "wrong password", "throttled", "server error", "empty password sends nothing".
- AC-5: «Выйти» posts `logout` and lands on `/login`; a 401 answer also lands on `/login`; a 500 shows a notification and keeps the page. Proof: `web/src/features/auth/logout.test.tsx` "logs out", "expired session still logs out", "server error keeps the page".
- AC-6: `customFetch` calls the registered handler for a 401 `unauthorized` and throws the `ApiError`; it does not call it for 401 `invalid_password` from `/api/v1/auth/login`; `redirectToLogin` on a memory router at `/time?week=2026-W42` navigates to `/login?next=%2Ftime%3Fweek%3D2026-W42` and does nothing on `/login`. Proof: `web/src/api/fetcher.test.ts` "401 calls the unauthorized handler", "login 401 does not"; `RequireSession.test.tsx` "redirectToLogin keeps next".
- AC-7: no Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9). Proof: `go tool task lint` (part of verify).
- AC-8 (visual): the Report contains screenshots matching frames `01-login-default` (desktop light and mobile light), `02-login-error` and `03-login-throttled` (desktop light; the throttled state after six wrong passwords).

## Verify

```
go tool task test:web:one FILE=src/features/auth/next.test.ts
go tool task test:web:one FILE=src/api/fetcher.test.ts
go tool task test:web:one FILE=src/features/auth/RequireSession.test.tsx
go tool task test:web:one FILE=src/features/auth/LoginPage.test.tsx
go tool task test:web:one FILE=src/features/auth/logout.test.tsx
go tool task test:web:one FILE=src/components/AppShell/AppLayout.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- Every route except `/login` requires a session; a 401 anywhere returns the Owner to the same page after login.
- 003's `AppLayout.test.tsx` still passes behind the guard.
- `next` never leaves the origin.
- Every string of this task comes from `ru.ts`.

## Notes for the worker

- File count is at the 15-file limit (that is why `useLogoutAction` lives in `session.ts`); keep each file small (the page is about 80 lines, the guard about 25). The task stays one commit, no Parts.
- Without the default `getSession` handler, `onUnhandledRequest: 'error'` fails the session request in 003's `AppLayout.test.tsx`: the guard renders nothing while pending, so those tests break in verify.
- Open redirects: browsers treat `/\evil.com` like `//evil.com` and strip tabs and newlines inside URLs; that is why `safeNext` rejects backslashes and control characters before the origin check.
- React Router 8.4.0: import everything from `react-router` (no `react-router-dom`); `Navigate`, `Outlet`, `useLocation`, `useNavigate`, `useSearchParams`, `createMemoryRouter`, `RouterProvider` exist there.
- TanStack Query 5: after a failed background refetch the query keeps its old `data` and also has `error`; check the 401 error before checking `data`.
- `queryClient.clear()` after login and logout drops cached data of the previous session (projects, settings); the guard then fetches the session again.
- The session cookie is `HttpOnly`: the SPA never reads it; it only reacts to 401 answers.
- On plain HTTP the app runs in a non-secure context (ADR 0005): do not use `crypto.randomUUID` or the Clipboard API.
- Files with Russian text in tests end in `.test.tsx` (A-14.9); `next.test.ts` has no Cyrillic.
- Do not add a settings page, a time-zone context, banners or an "already logged in" redirect here.

## Report

One commit, no Parts. `go tool task verify` is green on this tree (gen:check clean, golangci-lint `0 issues`,
Biome `53 files`, `tsc -b` clean, Cyrillic check clean, Go tests ok, Vitest `13 files / 71 tests passed`,
`vite build` + `go build -tags embedspa,timetzdata`).

### What changed

Hand-written: 16 files (15 from the Files table plus 003's `AppLayout.test.tsx`, see Decisions) — 465 new lines in
`web/src/features/auth/*` and 135 added lines in the seven modified files; no generated file was touched
(`gen:check` clean).

- `web/src/i18n/ru.ts`: `login.password` «Пароль», `login.submit` «Войти» (the wordmark and «Выйти» keys of 003 are
  reused unchanged; `errors.invalid_password` and `errors.too_many_attempts` come from 006).
- `web/src/features/auth/next.ts`: `safeNext` and `loginPath` exactly as Contracts → UI say, plus
  `hasControlCharacter` (see Decisions).
- `web/src/features/auth/session.ts`: `redirectToLogin(router)`, `afterLogout(queryClient, navigate)`,
  `useLogoutAction()` and the `SessionRouter` type.
- `web/src/features/auth/RequireSession.tsx`: `useGetSession()`; 401 → `<Navigate to={loginPath(location)} replace />`;
  pending → `null`; a session or any other error → `<Outlet />`.
- `web/src/features/auth/LoginPage.tsx`: brief §10.1 — `Center mih="100dvh" px={16}` + `Paper withBorder maw={360}
  radius="lg" p={24} bg="var(--mj-card-bg)"`, wordmark 15/22 600 centered, `PasswordInput` («Пароль», autofocus,
  `autoComplete="current-password"`), `Button type="submit" fullWidth loading`. `@mantine/form`, empty value → no
  request and no message, success → `queryClient.clear()` + `navigate(safeNext(...), { replace: true })`, failures →
  the field error.
- `web/src/api/fetcher.ts`: `setUnauthorizedHandler` plus the call in `customFetch` for a 401 `unauthorized` that is
  not the login call.
- `web/src/router.tsx`: `{ path: '/login', element: <LoginPage /> }` next to the app route, and 003's AppShell layout
  route (NotFound included) wrapped in `{ element: <RequireSession />, children: […] }`.
- `web/src/main.tsx`: `setUnauthorizedHandler(() => redirectToLogin(router))` before the render.
- `web/src/components/AppShell/Sidebar.tsx`: the «Выйти» `NavLink` (desktop navbar and drawer) calls
  `useLogoutAction().logout` and closes the drawer through the existing `onNavigate`.
- `web/src/test/msw/handlers.ts`: the default `GET /api/v1/auth/session` → 200 handler.
- Tests: `next.test.ts`, `RequireSession.test.tsx`, `LoginPage.test.tsx`, `logout.test.tsx` (new),
  `fetcher.test.ts` (AC-6 cases), `AppLayout.test.tsx` (awaits, see Decisions).
- `docs/tasks/008-screens/*.png`: the four screenshots of AC-8.

### Decisions

1. **003's `AppLayout.test.tsx` awaits the guard (16th file, beyond the Files table).** The task file's step 12 and
   its Notes claim that the default `getSession` handler alone keeps 003's test green. That does not hold: MSW answers
   asynchronously, and 003's test bodies are synchronous, so with the guard in place the five shell tests find an empty
   document (`Tests 5 failed | 1 passed`). Choices were: render the children while the session is pending (breaks the
   explicit rule "Pending (no data yet) → render nothing"), pre-seed the session in `test/render.tsx` (makes every
   route test a fake logged-in app and hides the guard), or let the affected lookups await the shell. I kept the guard
   as specified and made the five lookups await it: the assertions themselves are unchanged (`getBy` → `await
   findBy` on the same element, with each negative check now running after the shell exists, so it is stronger, not
   weaker). 010 already modifies this file for its own reasons; 009's pending `OwnerTimeZoneProvider` will need the
   same treatment only if it goes in front of the page content.
2. `customFetch` recognises the login call by its exact URL (`url === loginUrl` or the same path with a query) instead
   of comparing raw strings, and calls the handler only for `status === 401 && code === 'unauthorized'`: a login 401
   is `invalid_password`, and both guards are in place so a failed login can never bounce the Owner to `/login`.
3. `safeNext` uses `hasControlCharacter` (a code-point loop) instead of a character-class regex: Biome 2.5.15's
   `suspicious/noControlCharactersInRegex` rejects `[\u0000-\u001f\u007f]` outright. Same rule, same order (backslash
   and control characters before the origin check, so `//evil.com`, `/\evil.com` and `/<TAB>/evil.com` all give `/`).
4. `redirectToLogin` takes `SessionRouter = Pick<typeof router, 'state' | 'navigate'>` with a **type-only** import of
   `router.tsx`, so `router → LoginPage → session.ts` has no runtime cycle. The task file's `Pick<typeof router, …>`
   is kept as named.
5. `afterLogout` types its first parameter as the real `QueryClient` (not a structural `{ clear }`), and the login
   page maps the two P-17 codes with its own `passwordError` helper before falling back to 006's `errorMessage`, as
   Contracts → UI spells the mapping out.
6. The sidebar item keeps 003's markup (Lucide `LogOut` 16 without an inline color): the dimming comes from the
   existing `.mj-nav-section` rule in `theme/global.css`, which is also what dims every other sidebar item.

### Deviations from the task file

- Step 12's premise is wrong (see Decisions 1); the default handler was still added as asked, and 003's test needed
  the awaits above.
- The design frames came from `docs/design/screens/*.png` and `docs/design/README.md` (both readable by a worker, R14)
  plus brief §10.1: this worker cannot start the `microjira-design-reader` agent, so no frame spec from that agent is
  cited. The comparison below is against the PNGs themselves.
- No `useLogoutAction` test asserts the `pending` flag; nothing in the acceptance criteria asks for it.

### Acceptance criteria

| AC | Proof |
|---|---|
| AC-1 | `web/src/features/auth/next.test.ts` › "keeps same-origin paths", "rejects unsafe next" (8 values: `null`, `''`, `projects`, `//evil.com`, `/\evil.com`, `https://evil.com`, `/<TAB>/evil.com`, `/login?next=/x`), "builds the login path" |
| AC-2 | `RequireSession.test.tsx` › "redirects to login with next" (`/projects/1?task=5` → `/login?next=%2Fprojects%2F1%3Ftask%3D5`), "renders the page with a session" (`/time` keeps its location, h1 «Журнал времени») |
| AC-3 | `LoginPage.test.tsx` › "logs in and returns to next" (POST body `{"password":"right horse"}`, then `/projects/1?task=5`), "unsafe next goes home" |
| AC-4 | `LoginPage.test.tsx` › "wrong password" («Неверный пароль» + the error element), "throttled" (`retryAfterSeconds: 661` → «Слишком много попыток. Повторите через 12 мин.»), "server error" (500 `internal` → «Ошибка сервера»), "empty password sends nothing" (0 requests, no error element) |
| AC-5 | `logout.test.tsx` › "logs out" (204 → `/login`), "expired session still logs out" (401 → `/login`), "server error keeps the page" (500 → notification «Ошибка сервера», location `/`) |
| AC-6 | `fetcher.test.ts` › "401 calls the unauthorized handler", "login 401 does not"; `RequireSession.test.tsx` › "redirectToLogin keeps next" (memory router at `/time?week=2026-W42` → `/login?next=%2Ftime%3Fweek%3D2026-W42`), "redirectToLogin does nothing on login" |
| AC-7 | `go tool task lint` › `npm run check:cyrillic` reports nothing (it flagged two of my doc comments first; they no longer hold Cyrillic) |
| AC-8 | the four screenshots below |

### Screenshots (AC-8)

Captured on this branch's binary: `npm run build` + `go build -tags embedspa,timetzdata`, then
`bin/microjira.exe serve` on `127.0.0.1:8099` with a temp `MICROJIRA_DATA_DIR` and `MICROJIRA_PASSWORD`, Chromium
(Playwright 1.64 from `web/node_modules`, `colorScheme: 'light'`), the viewports of A-15.

| Frame | File | Compared with the frame |
|---|---|---|
| `01-login-default` D/L | `docs/tasks/008-screens/01-login-default.desktop.light.png` | panel 360 × ~195 centered on 1440×900, `microjira` 15/22 600 centered, «Пароль», focused input with the eye, filled «Войти» — matches; the mockup's panel sits ~26 px below the exact centre (drawn by hand) |
| `01-login-default` M/L | `docs/tasks/008-screens/01-login-default.mobile.light.png` | 390×844, panel across the width minus 16 px, 24 px padding, centered vertically — matches |
| `02-login-error` D/L | `docs/tasks/008-screens/02-login-error.desktop.light.png` | 8 masked dots kept in the field, red input border, red «Неверный пароль» 11/16 under it, button unmoved — matches |
| `03-login-throttled` D/L | `docs/tasks/008-screens/03-login-throttled.desktop.light.png` | same as 02 with «Слишком много попыток. Повторите через 12 мин.»; the real 429 of the server after five failures (the frame's N is what the window has left, so the three-minute pause before the sixth attempt makes it 12) |

Live check of the same build through Playwright, after logging in and out against the real server:

```
no session: http://127.0.0.1:8099/login?next=%2Ftime%3Fweek%3D2026-W42
after login: http://127.0.0.1:8099/time?week=2026-W42
page title: Журнал времени
after logout: http://127.0.0.1:8099/login
```

That run also proves the round trip of P-17 (the guard's 401 keeps `next`, login returns to it) and the sidebar
«Выйти» against the real API, which no unit test covers.

### Verification

`go tool task verify` on this tree before the commit, exit code 0:

```
task: [gen:check] … git diff --exit-code --stat -- internal/apigen internal/db/store web/src/api/gen
task: [gen:check] … test -z "$(… git ls-files --others --exclude-standard -- internal/apigen internal/db/store web/src/api/gen)"
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [lint:web] biome ci . -> Checked 53 files in 19ms. No fixes applied.
task: [lint:web] tsc -b  (clean)
task: [lint:web] node scripts/check-cyrillic.mjs  (clean)
task: [test] go test ./...  (all packages ok)
task: [test:web] vitest run -> Test Files 13 passed (13), Tests 71 passed (71)
task: [build:web] vite build -> built in 369ms
task: [build] go build -tags embedspa,timetzdata …
```

Every Verify line of the task file was also run on its own while the file it names was written
(`next.test.ts` 3, `fetcher.test.ts` 10, `RequireSession.test.tsx` 4, `LoginPage.test.tsx` 6, `logout.test.tsx` 3,
`AppLayout.test.tsx` 6 tests, all passing).

### Follow-ups

- 009 adds its own pending gate inside the guard (`OwnerTimeZoneProvider`) and another default handler; its Plan says
  003's tests then pass unchanged, which will not hold for the same reason as Decisions 1.
- No test covers the `main.tsx` wiring line `setUnauthorizedHandler(() => redirectToLogin(router))`; the live run
  above exercises the guard's own path, and both lead to the same URL.
- The screenshots live under `docs/tasks/008-screens/`; 032 replaces them with `task screenshots` output in
  `web/e2e/__screens__/` (git-ignored) for every frame of brief §13.

