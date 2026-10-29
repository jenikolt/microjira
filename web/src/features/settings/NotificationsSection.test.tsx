import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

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

/** records every updateSettings patch of one test and answers the merge. */
function recordPatches(settings: Settings): SettingsPatch[] {
  const patches: SettingsPatch[] = [];
  let current = settings;

  server.use(
    http.patch('/api/v1/settings', async ({ request }) => {
      const patch = (await request.json()) as SettingsPatch;
      patches.push(patch);
      current = { ...current, ...patch };

      return HttpResponse.json(current);
    }),
  );

  return patches;
}

/** renderSection opens the Settings page and returns the «Уведомления» controls. */
async function renderSection(settings: Settings): Promise<{
  patches: SettingsPatch[];
  digest: HTMLElement;
  lead: HTMLElement;
  global: HTMLElement;
  quiet: HTMLElement;
  from: HTMLElement;
  to: HTMLElement;
}> {
  serveSettings(settings);
  const patches = recordPatches(settings);

  renderRoute('/settings');

  const heading = await screen.findByRole('heading', { level: 2, name: 'Уведомления' });
  const telegram = screen.getByRole('heading', { level: 2, name: 'Telegram' });

  // P-18 order: the section sits after «Telegram».
  expect(telegram.compareDocumentPosition(heading) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();

  return {
    patches,
    digest: screen.getByLabelText('Время дайджеста'),
    lead: screen.getByRole('combobox', { name: 'Напоминать до срока' }),
    global: screen.getByRole('switch', { name: 'Уведомления' }),
    quiet: screen.getByRole('switch', { name: 'Тихие часы' }),
    from: screen.getByLabelText('с'),
    to: screen.getByLabelText('до'),
  };
}

/**
 * NotificationsSection shows the notification settings of P-16.2 and saves each
 * control on its own (AC-13): the global switch disables the section, and the
 * lead Select ignores a click on its selected option.
 */
describe('NotificationsSection', () => {
  it('saves each control', async () => {
    const user = userEvent.setup();
    const { patches, digest, lead, global, quiet, from, to } = await renderSection(settingsWith());

    // The section shows the stored values.
    expect(global).toBeChecked();
    expect(digest).toHaveValue('09:00');
    expect(lead).toHaveValue('1 ч');
    expect(quiet).toBeChecked();
    expect(from).toHaveValue('23:00');
    expect(to).toHaveValue('08:00');

    // The global switch saves its field and disables the rest of the section.
    await user.click(global);
    await waitFor(() => expect(patches).toEqual([{ notificationsEnabled: false }]));
    expect(global).not.toBeChecked();
    expect(digest).toBeDisabled();
    expect(lead).toBeDisabled();
    expect(quiet).toBeDisabled();
    expect(from).toBeDisabled();
    expect(to).toBeDisabled();

    await user.click(global);
    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ notificationsEnabled: true });
    expect(digest).not.toBeDisabled();

    // Quiet hours off disables only its two TimeInputs.
    await user.click(quiet);
    await waitFor(() => expect(patches).toHaveLength(3));
    expect(patches[2]).toEqual({ quietEnabled: false });
    expect(from).toBeDisabled();
    expect(to).toBeDisabled();
    expect(digest).not.toBeDisabled();

    await user.click(quiet);
    await waitFor(() => expect(patches).toHaveLength(4));
    expect(patches[3]).toEqual({ quietEnabled: true });

    // A click on the selected option of the Select sends nothing.
    await user.click(lead);
    await user.click(await screen.findByRole('option', { name: '1 ч' }));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(patches).toHaveLength(4);

    // «3 ч» sends the number of minutes.
    await user.click(lead);
    await user.click(await screen.findByRole('option', { name: '3 ч' }));
    await waitFor(() => expect(patches).toHaveLength(5));
    expect(patches[4]).toEqual({ reminderLeadMinutes: 180 });
    expect(lead).toHaveValue('3 ч');
  });

  it('time inputs and quiet range', async () => {
    const user = userEvent.setup();
    const { patches, digest, quiet, from, to } = await renderSection(settingsWith());

    // An emptied TimeInput is restored to the stored value and sends nothing.
    fireEvent.change(digest, { target: { value: '' } });
    fireEvent.blur(digest);
    await waitFor(() => expect(digest).toHaveValue('09:00'));
    expect(patches).toHaveLength(0);

    // A valid value sends on blur.
    fireEvent.change(digest, { target: { value: '08:30' } });
    fireEvent.blur(digest);
    await waitFor(() => expect(patches).toEqual([{ digestTime: '08:30' }]));
    await waitFor(() => expect(digest).toHaveValue('08:30'));

    // The quiet range is disabled while «Тихие часы» is off.
    expect(from).not.toBeDisabled();
    expect(to).not.toBeDisabled();

    await user.click(quiet);
    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ quietEnabled: false });
    expect(from).toBeDisabled();
    expect(to).toBeDisabled();

    await user.click(quiet);
    await waitFor(() => expect(patches).toHaveLength(3));
    expect(patches[2]).toEqual({ quietEnabled: true });
    expect(from).not.toBeDisabled();

    // «с» saves on blur too.
    fireEvent.change(from, { target: { value: '23:30' } });
    fireEvent.blur(from);
    await waitFor(() => expect(patches).toHaveLength(4));
    expect(patches[3]).toEqual({ quietFrom: '23:30' });
    await waitFor(() => expect(from).toHaveValue('23:30'));
  });
});
