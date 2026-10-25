import { routes as productRoutes } from '@product/router';
import { createBrowserRouter, type RouteObject } from 'react-router';
import { DayPlanPage } from '../features/plan/DayPlanPage';

/*
 * The planned routes (ADR 0008): the P-19 routes of `web/src/router.tsx` plus
 * the phase C1 page «План» at `/plan` (P-24, brief 10.7; task 047), placed
 * after the Agenda in the pathless error boundary of the shell pages.
 */

const planRoute: RouteObject = { path: 'plan', element: <DayPlanPage /> };

/** withPlanRoute copies the route tree and inserts `/plan` right after the index route. */
function withPlanRoute(list: RouteObject[]): RouteObject[] {
  return list.map((route) => {
    if (route.children === undefined) {
      return route;
    }

    const index = route.children.findIndex((child) => child.index === true);
    const children =
      index < 0
        ? withPlanRoute(route.children)
        : [...route.children.slice(0, index + 1), planRoute, ...route.children.slice(index + 1)];

    return { ...route, children } as RouteObject;
  });
}

export const routes: RouteObject[] = withPlanRoute(productRoutes);

export const router = createBrowserRouter(routes);
