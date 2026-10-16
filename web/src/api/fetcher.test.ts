import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import { server } from '../test/msw/server';
import { ApiError, customFetch, setUnauthorizedHandler } from './fetcher';
import type { Meta, Problem } from './gen/model';

const meta: Meta = { version: 'test', serverTime: 1791964800000 };

/** fetchError runs a call that must fail and returns its ApiError. */
async function fetchError(url: string, options: RequestInit): Promise<ApiError> {
  const error = await customFetch(url, options).then(
    () => undefined,
    (reason: unknown) => reason,
  );

  if (!(error instanceof ApiError)) {
    throw new Error(`expected an ApiError, got ${String(error)}`);
  }

  return error;
}

describe('customFetch', () => {
  it('returns data', async () => {
    server.use(http.get('/api/v1/meta', () => HttpResponse.json(meta)));

    await expect(customFetch<Meta>('/api/v1/meta', { method: 'GET' })).resolves.toEqual(meta);
  });

  it('returns nothing for 204 and for an empty body', async () => {
    server.use(
      http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })),
      http.get('/api/v1/agenda', () => new HttpResponse('', { status: 200 })),
    );

    await expect(customFetch('/api/v1/auth/logout', { method: 'POST' })).resolves.toBeUndefined();
    await expect(customFetch('/api/v1/agenda', { method: 'GET' })).resolves.toBeUndefined();
  });

  it('parses problems', async () => {
    const problem: Problem = {
      type: 'about:blank',
      title: 'Bad Request',
      status: 400,
      code: 'validation_failed',
      errors: { name: 'required' },
    };
    server.use(http.post('/api/v1/projects', () => HttpResponse.json(problem, { status: 400 })));

    const error = await fetchError('/api/v1/projects', { method: 'POST' });

    expect(error).toBeInstanceOf(ApiError);
    expect(error.status).toBe(400);
    expect(error.code).toBe('validation_failed');
    expect(error.fieldErrors).toEqual({ name: 'required' });
  });

  it('reads the current version of a conflict', async () => {
    const problem: Problem = {
      type: 'about:blank',
      title: 'Conflict',
      status: 409,
      code: 'version_conflict',
      currentVersion: 7,
    };
    server.use(http.patch('/api/v1/tasks/1', () => HttpResponse.json(problem, { status: 409 })));

    const error = await fetchError('/api/v1/tasks/1', { method: 'PATCH' });

    expect(error.code).toBe('version_conflict');
    expect(error.currentVersion).toBe(7);
  });

  it('reads retry after', async () => {
    const problem: Problem = {
      type: 'about:blank',
      title: 'Too Many Requests',
      status: 429,
      code: 'too_many_attempts',
      retryAfterSeconds: 661,
    };
    server.use(
      http.post('/api/v1/auth/login', () => HttpResponse.json(problem, { status: 429 })),
      http.post('/api/v1/auth/logout', () =>
        HttpResponse.json(
          { ...problem, retryAfterSeconds: undefined },
          {
            status: 429,
            headers: { 'Retry-After': '120' },
          },
        ),
      ),
    );

    const fromBody = await fetchError('/api/v1/auth/login', { method: 'POST' });
    expect(fromBody.code).toBe('too_many_attempts');
    expect(fromBody.retryAfterSeconds).toBe(661);

    const fromHeader = await fetchError('/api/v1/auth/logout', { method: 'POST' });
    expect(fromHeader.retryAfterSeconds).toBe(120);
  });

  it('non-problem error', async () => {
    server.use(
      http.get(
        '/api/v1/meta',
        () =>
          new HttpResponse('<html>bad gateway</html>', {
            status: 502,
            headers: { 'Content-Type': 'text/html' },
          }),
      ),
    );

    const error = await fetchError('/api/v1/meta', { method: 'GET' });

    expect(error.status).toBe(502);
    expect(error.code).toBe('internal');
    expect(error.problem).toBeNull();
    expect(error.fieldErrors).toEqual({});
  });

  it('sends same-origin credentials', async () => {
    const seen: { request?: Request } = {};
    server.use(
      http.get('/api/v1/meta', ({ request }) => {
        seen.request = request;

        return HttpResponse.json(meta);
      }),
    );

    await customFetch<Meta>('/api/v1/meta', { method: 'GET' });

    expect(new URL(seen.request?.url ?? '').pathname).toBe('/api/v1/meta');
    expect(seen.request?.credentials).toBe('same-origin');
  });

  it('401 calls the unauthorized handler', async () => {
    const problem: Problem = {
      type: 'about:blank',
      title: 'Unauthorized',
      status: 401,
      code: 'unauthorized',
    };
    let called = 0;
    setUnauthorizedHandler(() => {
      called += 1;
    });
    server.use(http.get('/api/v1/agenda', () => HttpResponse.json(problem, { status: 401 })));

    try {
      const error = await fetchError('/api/v1/agenda', { method: 'GET' });

      expect(error.status).toBe(401);
      expect(error.code).toBe('unauthorized');
      expect(called).toBe(1);
    } finally {
      setUnauthorizedHandler(null);
    }
  });

  it('login 401 does not', async () => {
    const problem: Problem = {
      type: 'about:blank',
      title: 'Unauthorized',
      status: 401,
      code: 'invalid_password',
    };
    let called = 0;
    setUnauthorizedHandler(() => {
      called += 1;
    });
    server.use(http.post('/api/v1/auth/login', () => HttpResponse.json(problem, { status: 401 })));

    try {
      const error = await fetchError('/api/v1/auth/login', { method: 'POST' });

      expect(error.code).toBe('invalid_password');
      expect(called).toBe(0);
    } finally {
      setUnauthorizedHandler(null);
    }
  });

  it('network error is not an ApiError', async () => {
    server.use(http.get('/api/v1/meta', () => HttpResponse.error()));

    const error = await customFetch('/api/v1/meta', { method: 'GET' }).then(
      () => undefined,
      (reason: unknown) => reason,
    );

    expect(error).not.toBeInstanceOf(ApiError);
    expect(error).toBeInstanceOf(TypeError);
  });
});
