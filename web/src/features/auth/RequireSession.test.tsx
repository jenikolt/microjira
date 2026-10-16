import { screen, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import { redirectToLogin, type SessionRouter } from './session';

const noSession: Problem = {
  type: 'about:blank',
  title: 'Unauthorized',
  status: 401,
  code: 'unauthorized',
};

/** The path and query of a router, which is what a test compares. */
function locationOf(router: SessionRouter): string {
  return router.state.location.pathname + router.state.location.search;
}

describe('RequireSession', () => {
  it('redirects to login with next', async () => {
    server.use(
      http.get('/api/v1/auth/session', () => HttpResponse.json(noSession, { status: 401 })),
    );
    const { router } = renderRoute('/projects/1?task=5');

    await waitFor(() => expect(locationOf(router)).toBe('/login?next=%2Fprojects%2F1%3Ftask%3D5'));
  });

  it('renders the page with a session', async () => {
    const { router } = renderRoute('/time');

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Журнал времени');
    expect(locationOf(router)).toBe('/time');
  });

  it('redirectToLogin keeps next', async () => {
    const { router } = renderRoute('/time?week=2026-W42');

    redirectToLogin(router);

    await waitFor(() => expect(locationOf(router)).toBe('/login?next=%2Ftime%3Fweek%3D2026-W42'));
  });

  it('redirectToLogin does nothing on login', async () => {
    const { router } = renderRoute('/login');

    redirectToLogin(router);

    await screen.findByRole('button', { name: 'Войти' });
    expect(locationOf(router)).toBe('/login');
  });
});
