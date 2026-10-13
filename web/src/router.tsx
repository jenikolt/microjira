import { createBrowserRouter, type RouteObject } from 'react-router';
import { AppLayout } from './components/AppShell/AppLayout';
import { NotFoundPage } from './components/NotFoundPage';
import { PlaceholderPage } from './components/PlaceholderPage';

/** The P-19 routes; later tasks replace the placeholder elements and keep the `handle`. */
export const routes: RouteObject[] = [
  {
    element: <AppLayout />,
    children: [
      { index: true, element: <PlaceholderPage />, handle: { titleKey: 'nav.agenda' } },
      { path: 'projects/:projectId', element: <PlaceholderPage /> },
      { path: 'projects/:projectId/archive', element: <PlaceholderPage /> },
      { path: 'time', element: <PlaceholderPage />, handle: { titleKey: 'nav.timesheet' } },
      { path: 'settings', element: <PlaceholderPage />, handle: { titleKey: 'nav.settings' } },
      { path: 'tasks/:taskId', element: <PlaceholderPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
];

export const router = createBrowserRouter(routes);
