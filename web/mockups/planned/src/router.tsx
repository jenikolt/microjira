import { routes as productRoutes } from '@product/router';
import { createBrowserRouter, type RouteObject } from 'react-router';
import { DayPlanPage } from '../features/plan/DayPlanPage';

/*
 * The planned routes (ADR 0008): the P-19 routes of `web/src/router.tsx` plus
 * the phase C1 page «План» at `/plan` (P-24, brief 10.7; task 047) and the
 * phase E page «Статистика» at `/stats` (P-28, brief 10.8; task 049), placed
 * after the Agenda in the pathless error boundary of the shell pages. `/stats`
 * loads lazily with its chart packages (brief §11).
 */

const plannedRoutes: RouteObject[] = [
  { path: 'plan', element: <DayPlanPage /> },
  {
    path: 'stats',
    // The first render of a lazy route waits for its module; nothing shows meanwhile.
    HydrateFallback: () => null,
    lazy: async () => {
      const { StatsPage } = await import('../features/stats/StatsPage');
      return { Component: StatsPage };
    },
  },
];

/** withPlanRoute copies the route tree and inserts the planned pages right after the index route. */
function withPlanRoute(list: RouteObject[]): RouteObject[] {
  return list.map((route) => {
    if (route.children === undefined) {
      return route;
    }

    const index = route.children.findIndex((child) => child.index === true);
    const children =
      index < 0
        ? withPlanRoute(route.children)
        : [
            ...route.children.slice(0, index + 1),
            ...plannedRoutes,
            ...route.children.slice(index + 1),
          ];

    return { ...route, children } as RouteObject;
  });
}

export const routes: RouteObject[] = withPlanRoute(productRoutes);

export const router = createBrowserRouter(routes);
