import { screen, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import { RequireSession } from '../auth/RequireSession';
import { browserTimeZone, useOwnerTimeZone } from './ownerTimeZone';

/** settingsWith builds the settings answer of one test on top of a set Instance. */
function settingsWith(overrides: Partial<Settings> = {}): Settings {
  return {
    timeZone: 'UTC',
    publicUrl: 'http://localhost:3000',
    notificationsEnabled: true,
    digestTime: '09:00',
    reminderLeadMinutes: 60,
    quietEnabled: true,
    quietFrom: '23:00',
    quietTo: '08:00',
    lastBackupAt: null,
    autoArchiveDays: 7,
    dayCapacityMinutes: 240,
    telegramCaptureProjectId: null,
    telegramCaptureColumnId: null,
    reminderButtonsBefore: [],
    reminderButtonsDue: [],
    ...overrides,
  };
}

/**
 * records every updateSettings body of one test and answers the merged row; the
 * returned array is the evidence of the first-login bootstrap (P-7, P-18).
 */
function recordPatches(settings: Settings): SettingsPatch[] {
  const patches: SettingsPatch[] = [];

  server.use(
    http.patch('/api/v1/settings', async ({ request }) => {
      const patch = (await request.json()) as SettingsPatch;
      patches.push(patch);

      return HttpResponse.json({ ...settings, ...patch });
    }),
  );

  return patches;
}

/** mockBrowserTimeZone makes this browser report zone, whatever TZ the runner has. */
function mockBrowserTimeZone(zone: string): void {
  const real = new Intl.DateTimeFormat().resolvedOptions();

  vi.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
    ...real,
    timeZone: zone,
  });
}

/** ZoneProbe shows the zone the guard publishes (P-7). */
function ZoneProbe() {
  return <span data-testid="owner-zone">{useOwnerTimeZone()}</span>;
}

/** probeRoutes is the smallest app behind the session guard. */
const probeRoutes = [
  {
    element: <RequireSession />,
    children: [{ path: '/probe', element: <ZoneProbe /> }],
  },
];

afterEach(() => {
  vi.restoreAllMocks();
});

describe('OwnerTimeZoneProvider', () => {
  it('provides the owner zone', async () => {
    server.use(
      http.get('/api/v1/settings', () =>
        HttpResponse.json(settingsWith({ timeZone: 'Europe/Moscow' })),
      ),
    );

    renderRoute('/probe', { routes: probeRoutes });

    await waitFor(() =>
      expect(screen.getByTestId('owner-zone')).toHaveTextContent('Europe/Moscow'),
    );
  });

  it('browserTimeZone reads the browser', () => {
    mockBrowserTimeZone('Europe/Berlin');

    expect(browserTimeZone()).toBe('Europe/Berlin');
  });

  it('bootstraps missing settings once', async () => {
    mockBrowserTimeZone('Europe/Berlin');
    const settings = settingsWith({ timeZone: null, publicUrl: null });
    server.use(http.get('/api/v1/settings', () => HttpResponse.json(settings)));

    const patches = recordPatches(settings);

    renderRoute('/probe', { routes: probeRoutes });

    await waitFor(() => expect(patches).toHaveLength(1));
    expect(patches[0]).toEqual({
      timeZone: 'Europe/Berlin',
      publicUrl: 'http://localhost:3000',
    });
  });

  it('patches only missing fields', async () => {
    mockBrowserTimeZone('Europe/Berlin');
    const settings = settingsWith({ timeZone: null });
    server.use(http.get('/api/v1/settings', () => HttpResponse.json(settings)));

    const patches = recordPatches(settings);

    renderRoute('/probe', { routes: probeRoutes });

    await waitFor(() => expect(patches).toHaveLength(1));
    expect(patches[0]).toEqual({ timeZone: 'Europe/Berlin' });
  });

  it('no bootstrap when set', async () => {
    mockBrowserTimeZone('Europe/Berlin');
    const patches = recordPatches(settingsWith());

    renderRoute('/probe', { routes: probeRoutes });

    await waitFor(() => expect(screen.getByTestId('owner-zone')).toHaveTextContent('UTC'));
    expect(patches).toHaveLength(0);
  });

  it('hint only when zones differ', async () => {
    mockBrowserTimeZone('Europe/Berlin');
    server.use(
      http.get('/api/v1/settings', () =>
        HttpResponse.json(settingsWith({ timeZone: 'Europe/Moscow' })),
      ),
    );

    const berlin = renderRoute('/time');

    expect(await screen.findByText('Время показано в поясе Europe/Moscow')).toBeInTheDocument();
    berlin.unmount();

    server.use(
      http.get('/api/v1/settings', () =>
        HttpResponse.json(settingsWith({ timeZone: 'Europe/Berlin' })),
      ),
    );

    renderRoute('/time');

    await screen.findByRole('heading', { level: 1 });
    expect(screen.queryByText(/Время показано в поясе/)).toBeNull();
  });
});
