import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem, Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

/** The description of brief 10.5 under the auto-archive Select. */
const DESCRIPTION =
  'Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.';

/**
 * settingsWith builds the settings answer of one test: the Instance of
 * seed.md "Settings written by the command", with auto-archive after 7 days.
 */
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
    ...overrides,
  };
}

/** serveSettings answers getSettings with one row. */
function serveSettings(settings: Settings): void {
  server.use(http.get('/api/v1/settings', () => HttpResponse.json(settings)));
}

/** precedes is true when `first` comes before `second` in the document. */
function precedes(first: Node, second: Node): boolean {
  return (first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
}

/** renderSection opens the Settings page and returns the auto-archive Select. */
async function renderSection(settings: Settings): Promise<HTMLElement> {
  serveSettings(settings);
  renderRoute('/settings');

  await screen.findByRole('heading', { level: 2, name: 'Архив' });

  return screen.getByRole('combobox', { name: 'Архивировать выполненные задачи' });
}

/**
 * ArchiveSection is the Settings section «Архив» of P-13 and P-18 (AC-2): one
 * Select with the five P-13 options that saves at once and shows the stored
 * value again when the save is rejected.
 */
describe('ArchiveSection', () => {
  it('comes after «Уведомления» and shows the stored value', async () => {
    const user = userEvent.setup();
    const select = await renderSection(settingsWith());

    // P-18 order: «Уведомления», then «Архив», then «Резервные копии».
    const archive = screen.getByRole('heading', { level: 2, name: 'Архив' });
    const notifications = screen.getByRole('heading', { level: 2, name: 'Уведомления' });
    const backup = screen.getByRole('heading', { level: 2, name: 'Резервные копии' });

    expect(precedes(notifications, archive)).toBe(true);
    expect(precedes(archive, backup)).toBe(true);

    // seed.md: the command writes 7 days.
    expect(select).toHaveValue('Через 7 дней');

    // Brief 10.5: the description sits under the input.
    const description = screen.getByText(DESCRIPTION);

    expect(precedes(select, description)).toBe(true);
    expect(select).toHaveAccessibleDescription(DESCRIPTION);

    // P-13: the five options in this order.
    await user.click(select);
    const listbox = await screen.findByRole('listbox');

    expect(
      within(listbox)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['Никогда', 'Через 3 дня', 'Через 7 дней', 'Через 14 дней', 'Через 30 дней']);
  });

  it('saves a pick at once', async () => {
    const user = userEvent.setup();
    const patches: SettingsPatch[] = [];
    let current = settingsWith();

    server.use(
      http.patch('/api/v1/settings', async ({ request }) => {
        const patch = (await request.json()) as SettingsPatch;
        patches.push(patch);
        current = { ...current, ...patch };

        return HttpResponse.json(current);
      }),
    );

    const select = await renderSection(current);

    // The selected option sends nothing.
    await user.click(select);
    await user.click(await screen.findByRole('option', { name: 'Через 7 дней' }));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(patches).toEqual([]);

    await user.click(select);
    await user.click(await screen.findByRole('option', { name: 'Через 14 дней' }));

    await waitFor(() => expect(patches).toEqual([{ autoArchiveDays: 14 }]));
    expect(select).toHaveValue('Через 14 дней');

    await user.click(select);
    await user.click(await screen.findByRole('option', { name: 'Никогда' }));

    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ autoArchiveDays: 0 });
    expect(select).toHaveValue('Никогда');
  });

  it('shows the error and the stored value after a rejected save', async () => {
    const user = userEvent.setup();
    const problem: Problem = {
      type: 'about:blank',
      title: 'Bad Request',
      status: 400,
      code: 'validation_failed',
    };
    let sent: SettingsPatch | null = null;

    server.use(
      http.patch('/api/v1/settings', async ({ request }) => {
        sent = (await request.json()) as SettingsPatch;

        return HttpResponse.json(problem, {
          status: 400,
          headers: { 'Content-Type': 'application/problem+json' },
        });
      }),
    );

    const select = await renderSection(settingsWith());

    await user.click(select);
    await user.click(await screen.findByRole('option', { name: 'Через 30 дней' }));

    expect(await screen.findByText('Проверьте введённые данные')).toBeInTheDocument();
    expect(sent).toEqual({ autoArchiveDays: 30 });
    await waitFor(() => expect(select).toHaveValue('Через 7 дней'));
  });

  it('shows an empty Select while the field is missing', async () => {
    const settings = settingsWith();
    delete settings.autoArchiveDays;

    const select = await renderSection(settings);

    expect(select).toHaveValue('');
  });
});
