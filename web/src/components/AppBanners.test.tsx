import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { delay, HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { customFetch } from '../api/fetcher';
import { getGetMetaQueryKey, getMeta } from '../api/gen/endpoints/meta/meta';
import type { ErrorCode, Meta, Problem } from '../api/gen/model';
import { resetNetworkState } from '../lib/network';
import { server } from '../test/msw/server';
import { renderWithProviders } from '../test/render';
import { AppBanners, isNewVersion, resetVersionState } from './AppBanners';

/** `reloadPage` reloads a real page; a test replaces it (jsdom cannot spy on `location.reload`). */
const reloadMock = vi.hoisted(() => vi.fn());

vi.mock('../lib/reload', () => ({ reloadPage: reloadMock }));

/** The answer of a healthy instance (P-19, P-18). */
const meta: Meta = { version: 'test', serverTime: 1791964800000 };

/** The RFC 9457 body of one error (A-7). */
function problem(code: ErrorCode, status: number): Problem {
  return { type: 'about:blank', title: code, status, code };
}

describe('AppBanners', () => {
  afterEach(() => {
    resetNetworkState();
    resetVersionState();
    vi.unstubAllEnvs();
    vi.useRealTimers();
    vi.clearAllMocks();
  });

  it('offline and online events toggle the banner', async () => {
    renderWithProviders(<AppBanners />);

    // A-14.1: `getMeta` answers, so no banner is shown before the browser goes offline.
    await waitFor(() => expect(screen.queryByText('Нет связи с сервером')).toBeNull());

    act(() => {
      window.dispatchEvent(new Event('offline'));
    });

    const banner = await screen.findByText('Нет связи с сервером');
    expect(banner).toBeInTheDocument();

    // brief 6.1: the light Alert of color red.
    const alert = screen.getByRole('alert');
    expect(alert).toHaveAttribute('data-variant', 'light');
    expect(alert.getAttribute('style') ?? '').toContain('red');

    act(() => {
      window.dispatchEvent(new Event('online'));
    });

    await waitFor(() => expect(screen.queryByText('Нет связи с сервером')).toBeNull());
  });

  it('a failed request shows the banner until the probe succeeds', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });

    let attempts = 0;
    let fail = true;

    server.use(
      http.get('/api/v1/meta', () => {
        attempts += 1;

        return fail ? HttpResponse.error() : HttpResponse.json(meta);
      }),
    );

    const { queryClient } = renderWithProviders(<AppBanners />);
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries');

    // AC-2: the component's own `getMeta` fails with a network error.
    expect(await screen.findByText('Нет связи с сервером')).toBeInTheDocument();

    // P-19: the probe asks at once, so the query and the first probe both failed.
    await waitFor(() => expect(attempts).toBe(2));

    // P-19: and then every 10 000 ms.
    await act(async () => {
      vi.advanceTimersByTime(10_000);
    });
    await waitFor(() => expect(attempts).toBe(3));

    // The next probe answers 200: the banner hides and active queries refetch once.
    fail = false;
    await act(async () => {
      vi.advanceTimersByTime(10_000);
    });
    await waitFor(() => expect(screen.queryByText('Нет связи с сервером')).toBeNull());

    expect(invalidate).toHaveBeenCalledTimes(1);
    expect(invalidate).toHaveBeenCalledWith({ refetchType: 'active' });
  });

  it('only network and gateway failures count', async () => {
    let metaHealthy = true;

    server.use(
      http.get('/api/v1/meta', () =>
        metaHealthy ? HttpResponse.json(meta) : HttpResponse.error(),
      ),
      http.get('/api/v1/probe/server-error', () =>
        HttpResponse.json(problem('internal', 500), { status: 500 }),
      ),
      http.get('/api/v1/probe/problem-gateway', () =>
        HttpResponse.json(problem('internal', 502), {
          status: 502,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      ),
      http.get(
        '/api/v1/probe/proxy-gateway',
        () =>
          new HttpResponse('<html>bad gateway</html>', {
            status: 503,
            headers: { 'Content-Type': 'text/html' },
          }),
      ),
      http.get('/api/v1/probe/slow', async () => {
        await delay(500);

        return HttpResponse.json({});
      }),
    );

    renderWithProviders(<AppBanners />);
    await waitFor(() => expect(screen.queryByText('Нет связи с сервером')).toBeNull());

    // A 500 is the server answering: it is not a network loss.
    await expect(customFetch('/api/v1/probe/server-error', { method: 'GET' })).rejects.toThrow();
    expect(screen.queryByText('Нет связи с сервером')).toBeNull();

    // A 502 with a Problem body is a real server behind a proxy.
    await expect(customFetch('/api/v1/probe/problem-gateway', { method: 'GET' })).rejects.toThrow();
    expect(screen.queryByText('Нет связи с сервером')).toBeNull();

    // A 503 without a Problem body is a reverse proxy without the server behind
    // it. The meta probe fails meanwhile, so the banner stays for this assertion.
    metaHealthy = false;
    await expect(customFetch('/api/v1/probe/proxy-gateway', { method: 'GET' })).rejects.toThrow();
    expect(await screen.findByText('Нет связи с сервером')).toBeInTheDocument();

    // A request the caller aborts is not a failure either.
    metaHealthy = true;
    await getMeta();
    await waitFor(() => expect(screen.queryByText('Нет связи с сервером')).toBeNull());

    const controller = new AbortController();
    const aborted = customFetch('/api/v1/probe/slow', { method: 'GET', signal: controller.signal });
    controller.abort();
    await expect(aborted).rejects.toThrow();
    expect(screen.queryByText('Нет связи с сервером')).toBeNull();
  });

  it('new version banner', async () => {
    // The rule itself (Contracts): only a known build version can be stale.
    expect(isNewVersion('v1', 'v2')).toBe(true);
    expect(isNewVersion('v1', 'v1')).toBe(false);
    expect(isNewVersion(null, 'v2')).toBe(false);
    expect(isNewVersion('v1', '')).toBe(false);

    vi.stubEnv('VITE_APP_VERSION', 'v1.0.0');
    server.use(http.get('/api/v1/meta', () => HttpResponse.json({ ...meta, version: 'v1.1.0' })));

    const user = userEvent.setup();
    const first = renderWithProviders(<AppBanners />);

    expect(await screen.findByText('Доступна новая версия')).toBeInTheDocument();

    const alert = screen.getByRole('alert');
    expect(alert).toHaveAttribute('data-variant', 'light');
    expect(alert.getAttribute('style') ?? '').toContain('blue');

    await user.click(screen.getByRole('button', { name: 'Обновить' }));
    expect(reloadMock).toHaveBeenCalledTimes(1);

    first.unmount();
    resetVersionState();

    // The same version as the build shows nothing.
    server.use(http.get('/api/v1/meta', () => HttpResponse.json({ ...meta, version: 'v1.0.0' })));

    renderWithProviders(<AppBanners />);
    await waitFor(() => expect(screen.queryByText('Доступна новая версия')).toBeNull());
  });

  it('first seen version without a build version', async () => {
    let version = 'v1';
    server.use(http.get('/api/v1/meta', () => HttpResponse.json({ ...meta, version })));

    const { queryClient } = renderWithProviders(<AppBanners />);
    await waitFor(() =>
      expect(queryClient.getQueryState(getGetMetaQueryKey())?.status).toBe('success'),
    );

    // The first answer of the page load is this build's version: no banner.
    expect(screen.queryByText('Доступна новая версия')).toBeNull();

    // A later answer brings another version: the banner shows.
    version = 'v2';
    await act(async () => {
      await queryClient.refetchQueries({ queryKey: getGetMetaQueryKey() });
    });

    expect(await screen.findByText('Доступна новая версия')).toBeInTheDocument();
  });

  it('both banners, offline first', async () => {
    vi.stubEnv('VITE_APP_VERSION', 'v1.0.0');
    server.use(http.get('/api/v1/meta', () => HttpResponse.json({ ...meta, version: 'v1.0.0' })));

    const healthy = renderWithProviders(<AppBanners />);
    await waitFor(() =>
      expect(healthy.queryClient.getQueryState(getGetMetaQueryKey())?.status).toBe('success'),
    );
    expect(document.documentElement.style.getPropertyValue('--mj-banner-height')).toBe('0px');

    healthy.unmount();
    resetVersionState();

    // Frames 91 and 92: one row is 36 px.
    server.use(http.get('/api/v1/meta', () => HttpResponse.json({ ...meta, version: 'v2.0.0' })));

    const stale = renderWithProviders(<AppBanners />);
    await screen.findByText('Доступна новая версия');
    expect(document.documentElement.style.getPropertyValue('--mj-banner-height')).toBe('36px');

    act(() => {
      window.dispatchEvent(new Event('offline'));
    });
    await screen.findByText('Нет связи с сервером');

    // brief 6.1: both at once — offline on top.
    const banners = screen.getAllByRole('alert');
    expect(banners).toHaveLength(2);
    expect(within(banners[0]).getByText('Нет связи с сервером')).toBeInTheDocument();
    expect(within(banners[1]).getByText('Доступна новая версия')).toBeInTheDocument();
    expect(document.documentElement.style.getPropertyValue('--mj-banner-height')).toBe('72px');

    stale.unmount();
    expect(document.documentElement.style.getPropertyValue('--mj-banner-height')).toBe('0px');
  });
});
