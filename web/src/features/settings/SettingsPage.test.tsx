import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem, Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import type { SessionRouter } from '../auth/session';

/** The path and query of a router, which is what a test compares. */
function locationOf(router: SessionRouter): string {
  return router.state.location.pathname + router.state.location.search;
}

/** settingsWith builds the settings answer of one test on top of a set Instance. */
function settingsWith(overrides: Partial<Settings> = {}): Settings {
  return {
    timeZone: 'Europe/Moscow',
    publicUrl: 'http://192.168.1.10:8080',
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

/** serveSettings answers getSettings with one row. */
function serveSettings(settings: Settings): void {
  server.use(http.get('/api/v1/settings', () => HttpResponse.json(settings)));
}

/**
 * applyPatch is the server side of PATCH /settings as the page sees it: the
 * merge of A-7 plus the trailing-slash rule of the public URL.
 */
function applyPatch(settings: Settings, patch: SettingsPatch): Settings {
  const merged: Settings = { ...settings, ...patch };

  if (patch.publicUrl !== undefined && patch.publicUrl !== null) {
    merged.publicUrl = patch.publicUrl.trim().replace(/\/+$/, '');
  }

  return merged;
}

/** records every updateSettings body of one test. */
function recordPatches(settings: Settings): SettingsPatch[] {
  const patches: SettingsPatch[] = [];

  server.use(
    http.patch('/api/v1/settings', async ({ request }) => {
      const patch = (await request.json()) as SettingsPatch;
      patches.push(patch);

      return HttpResponse.json(applyPatch(settings, patch));
    }),
  );

  return patches;
}

describe('SettingsPage', () => {
  it('shows general, security and about', async () => {
    serveSettings(settingsWith());
    server.use(
      http.get('/api/v1/meta', () =>
        HttpResponse.json({ version: '1.2.3', serverTime: 1791964800000 }),
      ),
    );

    renderRoute('/settings');

    expect(await screen.findByRole('combobox', { name: 'Часовой пояс' })).toHaveValue(
      'Europe/Moscow',
    );
    expect(screen.getByRole('textbox', { name: 'Адрес приложения' })).toHaveValue(
      'http://192.168.1.10:8080',
    );
    expect(
      screen.getByText(
        'Этот адрес открывается из Telegram. Телефон должен иметь доступ к нему (LAN или VPN).',
      ),
    ).toBeInTheDocument();

    for (const title of ['Общие', 'Безопасность', 'О программе']) {
      expect(screen.getByRole('heading', { level: 2, name: title })).toBeInTheDocument();
    }

    expect(screen.getByRole('button', { name: 'Выйти на всех устройствах' })).toBeInTheDocument();
    expect(await screen.findByText('Версия 1.2.3')).toBeInTheDocument();
  });

  it('saves the time zone', async () => {
    const user = userEvent.setup();
    const settings = settingsWith();
    serveSettings(settings);

    const patches = recordPatches(settings);

    renderRoute('/settings');

    const select = await screen.findByRole('combobox', { name: 'Часовой пояс' });

    await user.click(select);
    await user.clear(select);
    await user.type(select, 'Asia/Tokyo');
    await user.click(await screen.findByRole('option', { name: 'Asia/Tokyo' }));

    await waitFor(() => expect(patches).toEqual([{ timeZone: 'Asia/Tokyo' }]));
    expect(select).toHaveValue('Asia/Tokyo');
  });

  it('saves the address on blur', async () => {
    const user = userEvent.setup();
    const settings = settingsWith();
    serveSettings(settings);

    const patches = recordPatches(settings);

    renderRoute('/settings');

    const address = await screen.findByRole('textbox', { name: 'Адрес приложения' });

    await user.clear(address);
    await user.type(address, ' http://nas.local:8080/ ');
    await user.tab();

    await waitFor(() => expect(patches).toEqual([{ publicUrl: 'http://nas.local:8080/' }]));
    await waitFor(() => expect(address).toHaveValue('http://nas.local:8080'));
  }, 20000);

  it('shows the address error', async () => {
    const user = userEvent.setup();
    serveSettings(settingsWith());

    const problem: Problem = {
      type: 'about:blank',
      title: 'Bad Request',
      status: 400,
      code: 'validation_failed',
      errors: { publicUrl: 'invalid_format' },
    };

    server.use(
      http.patch('/api/v1/settings', () =>
        HttpResponse.json(problem, {
          status: 400,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      ),
    );

    renderRoute('/settings');

    const address = await screen.findByRole('textbox', { name: 'Адрес приложения' });

    await user.clear(address);
    await user.type(address, 'ftp://x');
    await user.tab();

    expect(await screen.findByText('Неверный формат')).toBeInTheDocument();
  });

  it('empty address restores', async () => {
    const user = userEvent.setup();
    const settings = settingsWith();
    serveSettings(settings);

    const patches = recordPatches(settings);

    renderRoute('/settings');

    const address = await screen.findByRole('textbox', { name: 'Адрес приложения' });

    await user.clear(address);
    await user.tab();

    await waitFor(() => expect(address).toHaveValue('http://192.168.1.10:8080'));
    expect(patches).toHaveLength(0);
  });

  it('logs out everywhere', async () => {
    const user = userEvent.setup();
    serveSettings(settingsWith());

    let loggedOut = 0;
    server.use(
      http.post('/api/v1/auth/logout-all', () => {
        loggedOut += 1;

        return new HttpResponse(null, { status: 204 });
      }),
    );

    const { router } = renderRoute('/settings');

    await user.click(await screen.findByRole('button', { name: 'Выйти на всех устройствах' }));

    await waitFor(() => expect(locationOf(router)).toBe('/login'));
    expect(loggedOut).toBe(1);
  });
});
