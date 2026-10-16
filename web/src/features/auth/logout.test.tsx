import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import type { SessionRouter } from './session';

/** The path and query of a router, which is what a test compares. */
function locationOf(router: SessionRouter): string {
  return router.state.location.pathname + router.state.location.search;
}

/** A logout answer with one Problem body. */
function problem(status: number, code: Problem['code']): HttpResponse<Problem> {
  return HttpResponse.json<Problem>(
    { type: 'about:blank', title: 'Error', status, code },
    { status },
  );
}

/** Tap «Выйти» in the sidebar once the guard has rendered the shell. */
async function clickLogout(): Promise<void> {
  const user = userEvent.setup();
  const nav = await screen.findByRole('navigation');

  await user.click(within(nav).getByRole('button', { name: 'Выйти' }));
}

describe('Sidebar «Выйти»', () => {
  it('logs out', async () => {
    server.use(http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })));
    const { router } = renderRoute('/');

    await clickLogout();

    await waitFor(() => expect(locationOf(router)).toBe('/login'));
  });

  it('expired session still logs out', async () => {
    server.use(http.post('/api/v1/auth/logout', () => problem(401, 'unauthorized')));
    const { router } = renderRoute('/');

    await clickLogout();

    await waitFor(() => expect(locationOf(router)).toBe('/login'));
  });

  it('server error keeps the page', async () => {
    server.use(http.post('/api/v1/auth/logout', () => problem(500, 'internal')));
    const { router } = renderRoute('/');

    await clickLogout();

    expect(await screen.findByText('Ошибка сервера')).toBeInTheDocument();
    expect(locationOf(router)).toBe('/');
  });
});
