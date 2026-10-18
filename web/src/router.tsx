import { createBrowserRouter, type RouteObject } from 'react-router';
import { AppLayout } from './components/AppShell/AppLayout';
import type { RouteHandle } from './components/AppShell/HeaderTitle';
import { NotFoundPage } from './components/NotFoundPage';
import { PlaceholderPage } from './components/PlaceholderPage';
import { LoginPage } from './features/auth/LoginPage';
import { RequireSession } from './features/auth/RequireSession';
import { BoardPage } from './features/board/BoardPage';
import { ProjectsHome } from './features/projects/ProjectsHome';
import { SettingsPage } from './features/settings/SettingsPage';
import { TaskRedirectPage } from './features/task/TaskRedirectPage';
import { TimesheetPage } from './features/timesheet/TimesheetPage';

/** The P-19 routes; later tasks replace the placeholder elements and keep the `handle`. */
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  {
    element: <RequireSession />,
    children: [
      {
        element: <AppLayout />,
        children: [
          {
            index: true,
            element: <ProjectsHome />,
            handle: { titleKey: 'nav.agenda' } satisfies RouteHandle,
          },
          { path: 'projects/:projectId', element: <BoardPage /> },
          { path: 'projects/:projectId/archive', element: <PlaceholderPage /> },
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
];

export const router = createBrowserRouter(routes);
