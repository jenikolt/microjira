import { createBrowserRouter, type RouteObject } from 'react-router';
import { AppLayout } from './components/AppShell/AppLayout';
import type { RouteHandle } from './components/AppShell/HeaderTitle';
import { RouteErrorBoundary } from './components/ErrorFallback';
import { NotFoundPage } from './components/NotFoundPage';
import { AgendaPage } from './features/agenda/AgendaPage';
import { ArchivePage } from './features/archive/ArchivePage';
import { LoginPage } from './features/auth/LoginPage';
import { RequireSession } from './features/auth/RequireSession';
import { BoardPage } from './features/board/BoardPage';
import { DayPlanPage } from './features/plan/DayPlanPage';
import { SettingsPage } from './features/settings/SettingsPage';
import { TaskRedirectPage } from './features/task/TaskRedirectPage';
import { TimesheetPage } from './features/timesheet/TimesheetPage';

/**
 * The P-19 routes; later tasks replace the placeholder elements and keep the
 * `handle`. 031 adds an error boundary to every top-level route and puts the
 * pages of the shell under one pathless boundary, so a page that throws keeps
 * the header and the sidebar and the next navigation clears the error.
 */
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage />, ErrorBoundary: RouteErrorBoundary },
  {
    element: <RequireSession />,
    ErrorBoundary: RouteErrorBoundary,
    children: [
      {
        element: <AppLayout />,
        ErrorBoundary: RouteErrorBoundary,
        children: [
          {
            ErrorBoundary: RouteErrorBoundary,
            children: [
              {
                index: true,
                element: <AgendaPage />,
                handle: { titleKey: 'nav.agenda' } satisfies RouteHandle,
              },
              {
                // P-28, brief 10.8 and 11: `nav.stats` loads lazily with its
                // chart packages; the first render waits for the module, and
                // nothing shows meanwhile.
                path: 'stats',
                HydrateFallback: () => null,
                lazy: async () => {
                  const { StatsPage } = await import('./features/stats/StatsPage');
                  return { Component: StatsPage };
                },
              },
              { path: 'plan', element: <DayPlanPage /> },
              { path: 'projects/:projectId', element: <BoardPage /> },
              { path: 'projects/:projectId/archive', element: <ArchivePage /> },
              {
                path: 'time',
                element: <TimesheetPage />,
                handle: { titleKey: 'nav.timesheet' } satisfies RouteHandle,
              },
              {
                path: 'settings',
                element: <SettingsPage />,
                handle: { titleKey: 'nav.settings' } satisfies RouteHandle,
              },
              { path: 'tasks/:taskId', element: <TaskRedirectPage /> },
              { path: '*', element: <NotFoundPage /> },
            ],
          },
        ],
      },
    ],
  },
];

export const router = createBrowserRouter(routes);
