import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Board, Column, Project, Settings, SettingsPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderWithProviders } from '../../test/render';
import { mockViewport } from '../../test/viewport';
import { CaptureTargetField } from './CaptureTargetField';

/** project builds one Project of seed.md "Projects". */
function project(id: number, name: string, position: number): Project {
  return {
    id,
    name,
    description: '',
    color: 'teal',
    position,
    overdueCount: 0,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
  };
}

/** The Projects of seed.md, in sidebar order. */
const projects = [project(1, 'Дом', 0), project(2, 'Работа', 1), project(3, 'Ремонт', 2)];

/** column builds one Column; seed.md "Pool columns" marks the Pool ones. */
function column(id: number, projectId: number, name: string, position: number): Column {
  return {
    id,
    projectId,
    name,
    isFinal: name === 'Готово' || name === 'Отменено',
    position,
    taskCount: 0,
    archivedCount: 0,
    isPool: false,
    finalKind: name === 'Готово' ? 'completion' : name === 'Отменено' ? 'cancellation' : null,
  };
}

/** The Columns of each seed Board in Board order; «Ремонт» has no Pool column. */
const boards: Record<number, Column[]> = {
  1: [
    { ...column(11, 1, 'Сделать', 0), isPool: true },
    column(12, 1, 'В работе', 1),
    column(13, 1, 'Готово', 2),
  ],
  2: [
    { ...column(21, 2, 'Бэклог', 0), isPool: true },
    column(22, 2, 'Сделать', 1),
    column(23, 2, 'В работе', 2),
    column(24, 2, 'На проверке', 3),
    column(25, 2, 'Готово', 4),
    column(26, 2, 'Отменено', 5),
  ],
  3: [
    column(31, 3, 'Идеи', 0),
    column(32, 3, 'Закупка', 1),
    column(33, 3, 'Работы', 2),
    column(34, 3, 'Готово', 3),
  ],
};

/** The seed Settings (seed.md "Settings written by the command"): «Дом» · «Сделать». */
const seedSettings: Settings = {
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
  telegramCaptureColumnId: 11,
  reminderButtonsBefore: ['done', 'open'],
  reminderButtonsDue: ['done', 'tomorrow', 'open'],
  dayCapacityMinutes: 240,
};

/** serveSeed answers the settings, the Projects and the Boards, and records every patch. */
function serveSeed(columns: Record<number, Column[]> = boards): SettingsPatch[] {
  const patches: SettingsPatch[] = [];
  let current = seedSettings;

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(current)),
    http.get('/api/v1/projects', () => HttpResponse.json(projects)),
    http.get('/api/v1/projects/:projectId/board', ({ params }) => {
      const id = Number(params.projectId);
      const owner = projects.find((item) => item.id === id);

      if (owner === undefined) {
        return new HttpResponse(null, { status: 404 });
      }

      const board: Board = { project: owner, columns: columns[id] ?? [], cards: [] };

      return HttpResponse.json(board);
    }),
    http.patch('/api/v1/settings', async ({ request }) => {
      const patch = (await request.json()) as SettingsPatch;
      patches.push(patch);
      current = { ...current, ...patch };

      return HttpResponse.json(current);
    }),
  );

  return patches;
}

/** optionNames opens a Select and answers its options in order. */
async function optionNames(user: ReturnType<typeof userEvent.setup>, select: HTMLElement) {
  await user.click(select);
  const listbox = await screen.findByRole('listbox');
  const names = within(listbox)
    .getAllByRole('option')
    .map((option) => option.textContent);
  await user.keyboard('{Escape}');

  return names;
}

/**
 * CaptureTargetField is «Задачи из Telegram» of P-26.1 (AC-2): the Projects in
 * sidebar order, the Columns of the chosen one in Board order, and a pick that
 * saves the Column at once; the Project follows from the Column.
 */
describe('CaptureTargetField', () => {
  it('shows the stored target and saves nothing on the first render', async () => {
    const user = userEvent.setup();
    const patches = serveSeed();

    renderWithProviders(<CaptureTargetField />);

    expect(await screen.findByText('Задачи из Telegram')).toBeInTheDocument();

    const projectSelect = screen.getByRole('combobox', { name: 'Проект' });
    const columnSelect = screen.getByRole('combobox', { name: 'Колонка' });

    await waitFor(() => expect(projectSelect).toHaveValue('Дом'));
    await waitFor(() => expect(columnSelect).toHaveValue('Сделать'));

    expect(await optionNames(user, projectSelect)).toEqual(['Дом', 'Работа', 'Ремонт']);
    expect(await optionNames(user, columnSelect)).toEqual(['Сделать', 'В работе', 'Готово']);

    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(patches).toEqual([]);
  });

  it('saves the Pool column, else the first Column, of a picked Project', async () => {
    const user = userEvent.setup();
    const patches = serveSeed();

    renderWithProviders(<CaptureTargetField />);

    const projectSelect = await screen.findByRole('combobox', { name: 'Проект' });
    const columnSelect = screen.getByRole('combobox', { name: 'Колонка' });
    await waitFor(() => expect(columnSelect).toHaveValue('Сделать'));

    // «Работа»: its Pool column «Бэклог».
    await user.click(projectSelect);
    await user.click(await screen.findByRole('option', { name: 'Работа' }));

    await waitFor(() => expect(patches).toEqual([{ telegramCaptureColumnId: 21 }]));
    await waitFor(() => expect(columnSelect).toHaveValue('Бэклог'));
    expect(await optionNames(user, columnSelect)).toEqual([
      'Бэклог',
      'Сделать',
      'В работе',
      'На проверке',
      'Готово',
      'Отменено',
    ]);

    // «Ремонт» has no Pool column: its first Column «Идеи».
    await user.click(projectSelect);
    await user.click(await screen.findByRole('option', { name: 'Ремонт' }));

    await waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ telegramCaptureColumnId: 31 });
    await waitFor(() => expect(columnSelect).toHaveValue('Идеи'));

    // A Column pick sends its id.
    await user.click(columnSelect);
    await user.click(await screen.findByRole('option', { name: 'Закупка' }));

    await waitFor(() => expect(patches).toHaveLength(3));
    expect(patches[2]).toEqual({ telegramCaptureColumnId: 32 });
    expect(columnSelect).toHaveValue('Закупка');

    // The chosen Column sends nothing.
    await user.click(columnSelect);
    await user.click(await screen.findByRole('option', { name: 'Закупка' }));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(patches).toHaveLength(3);
  });

  it('reads the Pool column by its flag, not by its place', async () => {
    const user = userEvent.setup();
    // «Бэклог» moved right of «Сделать»: still the Pool column of «Работа».
    const [backlog, todo, ...rest] = boards[2] ?? [];
    const patches = serveSeed({
      ...boards,
      2: [todo, backlog, ...rest].filter((item) => item !== undefined),
    });

    renderWithProviders(<CaptureTargetField />);

    const projectSelect = await screen.findByRole('combobox', { name: 'Проект' });
    await waitFor(() =>
      expect(screen.getByRole('combobox', { name: 'Колонка' })).toHaveValue('Сделать'),
    );

    await user.click(projectSelect);
    await user.click(await screen.findByRole('option', { name: 'Работа' }));

    await waitFor(() => expect(patches).toEqual([{ telegramCaptureColumnId: 21 }]));
  });

  it('stacks the two Selects at full width below 48em', async () => {
    serveSeed();
    mockViewport('mobile');

    renderWithProviders(<CaptureTargetField />);

    const projectSelect = await screen.findByRole('combobox', { name: 'Проект' });
    const root = projectSelect.closest<HTMLElement>('.mantine-Select-root');
    const row = root?.parentElement;

    expect(row).toHaveStyle({ flexDirection: 'column' });
    expect(root).toHaveStyle({ width: '100%' });
  });

  it('puts the Selects side by side at 196 px on desktop', async () => {
    serveSeed();

    renderWithProviders(<CaptureTargetField />);

    const projectSelect = await screen.findByRole('combobox', { name: 'Проект' });
    const root = projectSelect.closest<HTMLElement>('.mantine-Select-root');

    expect(root?.parentElement).toHaveStyle({ flexDirection: 'row' });
    // Mantine writes 196 px as rem.
    expect(root).toHaveStyle({ width: 'calc(12.25rem * var(--mantine-scale))' });
  });
});
