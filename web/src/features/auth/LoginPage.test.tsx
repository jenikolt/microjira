import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import type { SessionRouter } from './session';

const next = '/login?next=%2Fprojects%2F1%3Ftask%3D5';

/** The path and query of a router, which is what a test compares. */
function locationOf(router: SessionRouter): string {
  return router.state.location.pathname + router.state.location.search;
}

/** A login answer with one Problem body. */
function problem(status: number, code: Problem['code']): HttpResponse<Problem> {
  const body: Problem = {
    type: 'about:blank',
    title: 'Error',
    status,
    code,
    ...(status === 429 ? { retryAfterSeconds: 661 } : {}),
  };

  return HttpResponse.json<Problem>(body, { status });
}

describe('LoginPage', () => {
  it('logs in and returns to next', async () => {
    const user = userEvent.setup();
    const bodies: unknown[] = [];
    server.use(
      http.post('/api/v1/auth/login', async ({ request }) => {
        bodies.push(await request.json());

        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { router } = renderRoute(next);

    await user.type(screen.getByLabelText('Пароль'), 'right horse{Enter}');

    await waitFor(() => expect(locationOf(router)).toBe('/projects/1?task=5'));
    expect(bodies).toEqual([{ password: 'right horse' }]);
  });

  it('unsafe next goes home', async () => {
    const user = userEvent.setup();
    server.use(http.post('/api/v1/auth/login', () => new HttpResponse(null, { status: 204 })));
    const { router } = renderRoute('/login?next=//evil.com');

    await user.type(screen.getByLabelText('Пароль'), 'right horse{Enter}');

    await waitFor(() => expect(locationOf(router)).toBe('/'));
  });

  it('wrong password', async () => {
    const user = userEvent.setup();
    server.use(http.post('/api/v1/auth/login', () => problem(401, 'invalid_password')));
    const { router } = renderRoute('/login');

    await user.type(screen.getByLabelText('Пароль'), 'wrong{Enter}');

    expect(await screen.findByText('Неверный пароль')).toBeInTheDocument();
    expect(document.querySelector('.mantine-InputWrapper-error')).not.toBeNull();
    expect(locationOf(router)).toBe('/login');
  });

  it('throttled', async () => {
    const user = userEvent.setup();
    server.use(http.post('/api/v1/auth/login', () => problem(429, 'too_many_attempts')));
    renderRoute('/login');

    await user.type(screen.getByLabelText('Пароль'), 'wrong{Enter}');

    expect(
      await screen.findByText('Слишком много попыток. Повторите через 12 мин.'),
    ).toBeInTheDocument();
  });

  it('server error', async () => {
    const user = userEvent.setup();
    server.use(http.post('/api/v1/auth/login', () => problem(500, 'internal')));
    renderRoute('/login');

    await user.type(screen.getByLabelText('Пароль'), 'wrong{Enter}');

    expect(await screen.findByText('Ошибка сервера')).toBeInTheDocument();
  });

  it('empty password sends nothing', async () => {
    const user = userEvent.setup();
    let requests = 0;
    server.use(
      http.post('/api/v1/auth/login', () => {
        requests += 1;

        return problem(401, 'invalid_password');
      }),
    );
    renderRoute('/login');

    await user.type(screen.getByLabelText('Пароль'), '{Enter}');

    expect(requests).toBe(0);
    expect(document.querySelector('.mantine-InputWrapper-error')).toBeNull();
  });
});
