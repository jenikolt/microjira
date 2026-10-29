import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { PlanTasksRequest, PoolTask, Settings } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import { AddFromPoolDialog } from './AddFromPoolDialog';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const settings: Settings = {
  timeZone: 'Europe/Moscow',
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
};

/** One Pool Task; the fields a test does not name are those of a plain seed Task. */
function poolTask(fields: Partial<PoolTask> & Pick<PoolTask, 'taskId' | 'title'>): PoolTask {
  return {
    projectId: 1,
    projectName: 'Дом',
    projectColor: 'teal',
    columnId: 11,
    columnName: 'Сделать',
    deadlineDate: null,
    deadlineTime: null,
    deadlineAt: null,
    estimateMinutes: null,
    spentMinutes: 0,
    effectiveImportance: 'normal',
    tagIds: [],
    version: 1,
    ...fields,
  };
}

/**
 * seed.md "Pool columns (phase C1)": the five Pool Tasks without a Plan date,
 * in sidebar order and then Position.
 */
const seedPool: PoolTask[] = [
  poolTask({
    taskId: 101,
    title: 'Оплатить коммунальные услуги',
    deadlineDate: '2026-10-13',
    deadlineAt: Date.UTC(2026, 9, 13, 21),
  }),
  poolTask({
    taskId: 102,
    title: 'Купить продукты на неделю',
    deadlineDate: '2026-10-15',
    deadlineAt: Date.UTC(2026, 9, 15, 21),
  }),
  poolTask({
    taskId: 104,
    title: 'Разобрать балкон',
    deadlineDate: '2026-10-19',
    deadlineAt: Date.UTC(2026, 9, 19, 21),
  }),
  poolTask({
    taskId: 208,
    title:
      'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок',
    projectId: 2,
    projectName: 'Работа',
    projectColor: 'blue',
    columnId: 21,
    columnName: 'Бэклог',
  }),
  poolTask({
    taskId: 209,
    title: 'Настроить резервное копирование ноутбука',
    projectId: 2,
    projectName: 'Работа',
    projectColor: 'blue',
    columnId: 21,
    columnName: 'Бэклог',
    deadlineDate: '2026-10-21',
    deadlineAt: Date.UTC(2026, 9, 21, 21),
  }),
];

/** servePool answers the dialog with `pool` and records every `planTasks` body. */
function servePool(pool: PoolTask[]): PlanTasksRequest[] {
  const planned: PlanTasksRequest[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/plan/pool', () => HttpResponse.json(pool)),
    http.post('/api/v1/plan/tasks', async ({ request }) => {
      planned.push((await request.json()) as PlanTasksRequest);
      return new HttpResponse(null, { status: 204 });
    }),
  );

  return planned;
}

/** The Titles of the shown rows, by the accessible names of their Checkboxes. */
function rowTitles(): string[] {
  return within(screen.getByRole('dialog'))
    .queryAllByRole('checkbox')
    .map((box) => box.getAttribute('aria-label') ?? '');
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(() => {
  vi.useRealTimers();
});

describe('AddFromPoolDialog', () => {
  it('lists the pool and searches it', async () => {
    const user = userEvent.setup({ delay: null });
    servePool(seedPool);

    renderWithProviders(<AddFromPoolDialog opened onClose={vi.fn()} date="2026-10-15" />);

    // AC-12: the five Pool Tasks in seed order, each with «Проект · Колонка».
    await screen.findByRole('checkbox', { name: 'Разобрать балкон' });
    const dialog = screen.getByRole('dialog', { name: 'Добавить из пула' });

    expect(rowTitles()).toEqual(seedPool.map((task) => task.title));
    expect(within(dialog).getAllByText('Дом · Сделать')).toHaveLength(3);
    expect(within(dialog).getAllByText('Работа · Бэклог')).toHaveLength(2);
    expect(within(dialog).getByRole('button', { name: 'Добавить' })).toBeDisabled();

    // A click anywhere on the row checks it and enables «Добавить».
    await user.click(within(dialog).getByText('Купить продукты на неделю'));

    expect(
      within(dialog).getByRole('checkbox', { name: 'Купить продукты на неделю' }),
    ).toBeChecked();
    expect(within(dialog).getByRole('button', { name: 'Добавить' })).toBeEnabled();

    // The search «балк» leaves «Разобрать балкон».
    const search = within(dialog).getByRole('textbox', { name: 'Поиск' });

    await user.type(search, 'балк');
    expect(rowTitles()).toEqual(['Разобрать балкон']);

    // No match: «Ничего не найдено».
    await user.clear(search);
    await user.type(search, 'пылесос');
    expect(rowTitles()).toEqual([]);
    expect(within(dialog).getByText('Ничего не найдено')).toBeInTheDocument();
  });

  it('search ignores case and reads yo as ye', async () => {
    const user = userEvent.setup({ delay: null });
    // A typed Pool Task of no seed row: a Title with «ё».
    servePool([...seedPool, poolTask({ taskId: 110, title: 'Купить тёплый плед' })]);

    renderWithProviders(<AddFromPoolDialog opened onClose={vi.fn()} date="2026-10-15" />);
    await screen.findByRole('checkbox', { name: 'Разобрать балкон' });

    const search = screen.getByRole('textbox', { name: 'Поиск' });

    await user.type(search, 'ТЕПЛЫЙ');
    expect(rowTitles()).toEqual(['Купить тёплый плед']);

    await user.clear(search);
    await user.type(search, 'Тёпл');
    expect(rowTitles()).toEqual(['Купить тёплый плед']);
  });

  it('adds the checked tasks to the shown date', async () => {
    const user = userEvent.setup({ delay: null });
    const planned = servePool(seedPool);
    const onClose = vi.fn();

    renderWithProviders(<AddFromPoolDialog opened onClose={onClose} date="2026-10-15" />);
    await screen.findByRole('checkbox', { name: 'Разобрать балкон' });

    // AC-13: both checked Tasks go to «Завтра» in one `planTasks`, and the dialog closes.
    await user.click(screen.getByRole('checkbox', { name: 'Разобрать балкон' }));
    await user.click(
      screen.getByRole('checkbox', { name: 'Настроить резервное копирование ноутбука' }),
    );
    await user.click(screen.getByRole('button', { name: 'Добавить' }));

    expect(onClose).toHaveBeenCalledTimes(1);
    await waitFor(() => {
      expect(planned).toEqual([{ date: '2026-10-15', taskIds: [104, 209] }]);
    });
  });

  it('closing clears the search and the checks', async () => {
    const user = userEvent.setup({ delay: null });
    servePool(seedPool);

    /** The page side: a Button opens the dialog, its close hides it. */
    function Harness() {
      const [opened, setOpened] = useState(true);
      return (
        <>
          <button type="button" onClick={() => setOpened(true)}>
            open
          </button>
          <AddFromPoolDialog opened={opened} onClose={() => setOpened(false)} date="2026-10-15" />
        </>
      );
    }

    renderWithProviders(<Harness />);
    await screen.findByRole('checkbox', { name: 'Разобрать балкон' });

    await user.click(screen.getByRole('checkbox', { name: 'Разобрать балкон' }));
    await user.type(screen.getByRole('textbox', { name: 'Поиск' }), 'балк');
    await user.click(screen.getByRole('button', { name: 'Отмена' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    await user.click(screen.getByRole('button', { name: 'open' }));

    expect(await screen.findByRole('textbox', { name: 'Поиск' })).toHaveValue('');
    expect(rowTitles()).toEqual(seedPool.map((task) => task.title));
    expect(screen.getByRole('checkbox', { name: 'Разобрать балкон' })).not.toBeChecked();
    expect(screen.getByRole('button', { name: 'Добавить' })).toBeDisabled();
  });

  it('shows an empty pool', async () => {
    servePool([]);

    renderWithProviders(<AddFromPoolDialog opened onClose={vi.fn()} date="2026-10-15" />);

    // AC-13: no Pool Task at all.
    expect(await screen.findByText('В пулах нет задач')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Добавить' })).toBeDisabled();
  });
});
