import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactNode } from 'react';
import { Link, Outlet, type RouteObject } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { routes } from '../router';
import { renderRoute, renderWithProviders } from '../test/render';
import { AppErrorBoundary, RouteErrorBoundary } from './ErrorFallback';

/** `reloadPage` reloads a real page; a test replaces it (jsdom cannot spy on `location.reload`). */
const reloadMock = vi.hoisted(() => vi.fn());

vi.mock('../lib/reload', () => ({ reloadPage: reloadMock }));

/** A page that throws while rendering: the route boundary must catch it. */
function ThrowingPage(): ReactNode {
  throw new Error('boom');
}

function NextPage() {
  return <div>Следующая страница</div>;
}

/** The shell around the pages: it must stay on screen after a page error. */
function TestLayout() {
  return (
    <div>
      <span>Оболочка</span>
      <Link to="/next">Дальше</Link>
      <Outlet />
    </div>
  );
}

/**
 * The production shape of the router (031, Contracts): a layout route and one
 * pathless route that owns the error boundary of the pages below it.
 */
const testRoutes: RouteObject[] = [
  {
    element: <TestLayout />,
    children: [
      {
        ErrorBoundary: RouteErrorBoundary,
        children: [
          { path: '/', element: <ThrowingPage /> },
          { path: '/next', element: <NextPage /> },
        ],
      },
    ],
  },
];

/** React logs every caught error; the tests assert the fallback, not the log. */
let consoleError: ReturnType<typeof vi.spyOn>;

afterEach(() => {
  consoleError?.mockRestore();
  vi.clearAllMocks();
});

describe('ErrorFallback', () => {
  it('route error keeps the layout and resets on navigation', async () => {
    consoleError = vi.spyOn(console, 'error').mockImplementation(() => {});

    const user = userEvent.setup();
    renderRoute('/', { routes: testRoutes });

    // AC-7: the fallback renders inside the layout, which keeps its text.
    const title = await screen.findByText('Что-то пошло не так');
    expect(screen.getByText('Оболочка')).toBeInTheDocument();

    const reload = screen.getByRole('button', { name: 'Обновить' });
    expect(reload).toBeInTheDocument();
    // The title sits above the button (brief 12.2).
    expect(title.compareDocumentPosition(reload) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();

    await user.click(reload);
    expect(reloadMock).toHaveBeenCalledTimes(1);

    // AC-7: a layout link renders the next page and clears the error.
    await user.click(screen.getByRole('link', { name: 'Дальше' }));

    expect(await screen.findByText('Следующая страница')).toBeInTheDocument();
    expect(screen.queryByText('Что-то пошло не так')).toBeNull();

    // One log line per caught route error (Contracts).
    expect(consoleError).toHaveBeenCalledWith('[microjira] route error', expect.anything());
  });

  it('routes carry the error boundary', () => {
    // AC-8: every top-level route has a boundary of its own.
    expect(routes.length).toBeGreaterThan(0);

    for (const route of routes) {
      expect(route.ErrorBoundary).toBe(RouteErrorBoundary);
    }

    const shell = routes[1];
    expect(shell.ErrorBoundary).toBe(RouteErrorBoundary);

    const layout = shell.children?.[0];
    expect(layout?.ErrorBoundary).toBe(RouteErrorBoundary);

    // The pages of the shell sit under one pathless boundary, so the layout stays.
    expect(layout?.children).toHaveLength(1);

    const pathless = layout?.children?.[0];
    expect(pathless?.ErrorBoundary).toBe(RouteErrorBoundary);
    expect(pathless?.path).toBeUndefined();
    expect(pathless?.children?.length).toBeGreaterThan(0);
  });

  it('app boundary catches errors outside the router', async () => {
    consoleError = vi.spyOn(console, 'error').mockImplementation(() => {});

    renderWithProviders(
      <AppErrorBoundary>
        <ThrowingPage />
      </AppErrorBoundary>,
    );

    // AC-9: the same fallback outside the router.
    const title = await screen.findByText('Что-то пошло не так');
    const reload = screen.getByRole('button', { name: 'Обновить' });

    expect(title).toBeVisible();
    expect(reload).toBeVisible();
    expect(within(document.body).getByText('Что-то пошло не так')).toBeInTheDocument();

    expect(consoleError).toHaveBeenCalledWith(
      '[microjira] app error',
      expect.anything(),
      expect.anything(),
    );
  });
});
