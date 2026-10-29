import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem, ReminderButton, Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderWithProviders } from '../../test/render';
import { mockViewport } from '../../test/viewport';
import { ReminderButtonsField } from './ReminderButtonsField';

/** The P-26.3 button names, in the P-26.3 order. */
const ALL_NAMES = [
  'Готово',
  'На завтра',
  'Через 1 ч',
  'Через неделю',
  'Не напоминать',
  'В план на сегодня',
  'В следующую колонку',
  'Открыть',
];

/**
 * settingsWith builds the settings answer of one test: the seed Instance
 * (seed.md "Settings written by the command") with the P-16.3 defaults.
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
    telegramCaptureProjectId: 1,
    telegramCaptureColumnId: 1,
    reminderButtonsBefore: ['done', 'open'],
    reminderButtonsDue: ['done', 'tomorrow', 'open'],
    ...overrides,
  };
}

/** serve answers the settings and records every patch, which the server accepts. */
function serve(settings: Settings): SettingsPatch[] {
  const patches: SettingsPatch[] = [];
  let current = settings;

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(current)),
    http.patch('/api/v1/settings', async ({ request }) => {
      const patch = (await request.json()) as SettingsPatch;
      patches.push(patch);
      current = { ...current, ...patch };

      return HttpResponse.json(current);
    }),
  );

  return patches;
}

/** kind answers the block of one Reminder kind by its sub-label. */
async function kind(label: 'До срока' | 'Срок наступил'): Promise<HTMLElement> {
  const text = await screen.findByText(label);
  const block = text.parentElement;

  if (block === null) {
    throw new Error(`no block for ${label}`);
  }

  return block;
}

/** items answers the buttons of one kind in the order shown. */
function items(block: HTMLElement): string[] {
  return Array.from(block.querySelectorAll<HTMLElement>('[data-reminder-button]')).map(
    (item) => item.textContent ?? '',
  );
}

/** item answers the item of one button. */
function item(block: HTMLElement, button: ReminderButton): HTMLElement {
  const found = block.querySelector<HTMLElement>(`[data-reminder-button="${button}"]`);

  if (found === null) {
    throw new Error(`no item ${button}`);
  }

  return found;
}

/**
 * ReminderButtonsField is «Кнопки в напоминаниях» of P-26.3 (AC-4): per
 * Reminder kind the stored buttons in order, moves, removal and «Добавить
 * кнопку», each sending the whole new list at once.
 */
describe('ReminderButtonsField', () => {
  it('shows each stored list in order, two per row', async () => {
    serve(settingsWith());

    renderWithProviders(<ReminderButtonsField />);

    expect(await screen.findByText('Кнопки в напоминаниях')).toBeInTheDocument();
    expect(screen.getByText('До 6 кнопок, по две в ряд')).toBeInTheDocument();

    const before = await kind('До срока');
    const due = await kind('Срок наступил');

    // P-16.3: the defaults.
    expect(items(before)).toEqual(['Готово', 'Открыть']);
    expect(items(due)).toEqual(['Готово', 'На завтра', 'Открыть']);

    const grid = item(before, 'done').parentElement;
    expect(grid?.className).toContain('mantine-SimpleGrid-root');
    expect(grid).toHaveStyle({ width: 'calc(30rem * var(--mantine-scale))' });
    expect(document.documentElement.innerHTML).toMatch(/--sg-cols:\s*2/);
  });

  it('shows one button per row below 48em', async () => {
    serve(settingsWith());
    mockViewport('mobile');

    renderWithProviders(<ReminderButtonsField />);

    const before = await kind('До срока');
    const grid = item(before, 'done').parentElement;

    expect(grid).toHaveStyle({ width: '100%' });
    expect(document.documentElement.innerHTML).toMatch(/--sg-cols:\s*1/);
    expect(document.documentElement.innerHTML).not.toMatch(/--sg-cols:\s*2/);
  });

  it('disables the outer arrows and sends the moved list', async () => {
    const user = userEvent.setup();
    const patches = serve(settingsWith());

    renderWithProviders(<ReminderButtonsField />);

    const due = await kind('Срок наступил');
    const first = item(due, 'done');
    const last = item(due, 'open');

    expect(within(first).getByRole('button', { name: 'Сдвинуть влево' })).toBeDisabled();
    expect(within(first).getByRole('button', { name: 'Сдвинуть вправо' })).toBeEnabled();
    expect(within(last).getByRole('button', { name: 'Сдвинуть вправо' })).toBeDisabled();
    expect(within(last).getByRole('button', { name: 'Сдвинуть влево' })).toBeEnabled();

    await user.click(within(first).getByRole('button', { name: 'Сдвинуть вправо' }));

    await waitFor(() =>
      expect(patches).toEqual([{ reminderButtonsDue: ['tomorrow', 'done', 'open'] }]),
    );
    expect(items(due)).toEqual(['На завтра', 'Готово', 'Открыть']);

    await user.click(within(item(due, 'open')).getByRole('button', { name: 'Сдвинуть влево' }));

    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ reminderButtonsDue: ['tomorrow', 'open', 'done'] });
  });

  it('removes a button and allows an empty list', async () => {
    const user = userEvent.setup();
    const patches = serve(settingsWith());

    renderWithProviders(<ReminderButtonsField />);

    const before = await kind('До срока');

    await user.click(within(item(before, 'done')).getByRole('button', { name: 'Убрать' }));

    await waitFor(() => expect(patches).toEqual([{ reminderButtonsBefore: ['open'] }]));

    await user.click(within(item(before, 'open')).getByRole('button', { name: 'Убрать' }));

    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ reminderButtonsBefore: [] });
    expect(items(before)).toEqual([]);

    // The empty list offers every button again.
    await user.click(within(before).getByRole('combobox', { name: 'Добавить кнопку' }));
    const listbox = await screen.findByRole('listbox');

    expect(
      within(listbox)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(ALL_NAMES);
  });

  it('offers the buttons not chosen yet in P-26.3 order and adds the pick at the end', async () => {
    const user = userEvent.setup();
    const patches = serve(settingsWith());

    renderWithProviders(<ReminderButtonsField />);

    const before = await kind('До срока');

    await user.click(within(before).getByRole('combobox', { name: 'Добавить кнопку' }));
    const listbox = await screen.findByRole('listbox');

    expect(
      within(listbox)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(ALL_NAMES.filter((name) => name !== 'Готово' && name !== 'Открыть'));

    await user.click(within(listbox).getByRole('option', { name: 'Через 1 ч' }));

    await waitFor(() =>
      expect(patches).toEqual([{ reminderButtonsBefore: ['done', 'open', 'plus_hour'] }]),
    );
    expect(items(before)).toEqual(['Готово', 'Открыть', 'Через 1 ч']);
  });

  it('hides «Добавить кнопку» at six buttons', async () => {
    const user = userEvent.setup();
    const patches = serve(
      settingsWith({
        reminderButtonsBefore: ['done', 'tomorrow', 'plus_hour', 'week', 'mute'],
        reminderButtonsDue: ['done', 'tomorrow', 'plus_hour', 'plan_today', 'next_column', 'open'],
      }),
    );

    renderWithProviders(<ReminderButtonsField />);

    const before = await kind('До срока');
    const due = await kind('Срок наступил');

    expect(within(due).queryByRole('combobox', { name: 'Добавить кнопку' })).toBeNull();

    // The sixth button hides the Select of its kind.
    await user.click(within(before).getByRole('combobox', { name: 'Добавить кнопку' }));
    await user.click(await screen.findByRole('option', { name: 'Открыть' }));

    await waitFor(() =>
      expect(patches).toEqual([
        { reminderButtonsBefore: ['done', 'tomorrow', 'plus_hour', 'week', 'mute', 'open'] },
      ]),
    );
    expect(within(before).queryByRole('combobox', { name: 'Добавить кнопку' })).toBeNull();
  });

  it('shows the error and the stored list again after a rejected save', async () => {
    const user = userEvent.setup();
    const problem: Problem = {
      type: 'about:blank',
      title: 'Bad Request',
      status: 400,
      code: 'validation_failed',
    };
    let sent: SettingsPatch | null = null;

    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settingsWith())),
      http.patch('/api/v1/settings', async ({ request }) => {
        sent = (await request.json()) as SettingsPatch;

        return HttpResponse.json(problem, {
          status: 400,
          headers: { 'Content-Type': 'application/problem+json' },
        });
      }),
    );

    renderWithProviders(<ReminderButtonsField />);

    const due = await kind('Срок наступил');

    await user.click(within(item(due, 'tomorrow')).getByRole('button', { name: 'Убрать' }));

    expect(await screen.findByText('Проверьте введённые данные')).toBeInTheDocument();
    expect(sent).toEqual({ reminderButtonsDue: ['done', 'open'] });
    await waitFor(() => expect(items(due)).toEqual(['Готово', 'На завтра', 'Открыть']));
  });

  it('reads missing lists as empty', async () => {
    const settings = settingsWith();
    delete settings.reminderButtonsBefore;
    delete settings.reminderButtonsDue;
    serve(settings);

    renderWithProviders(<ReminderButtonsField />);

    expect(items(await kind('До срока'))).toEqual([]);
    expect(items(await kind('Срок наступил'))).toEqual([]);
  });
});
