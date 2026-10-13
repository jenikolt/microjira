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
