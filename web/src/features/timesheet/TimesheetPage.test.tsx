import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { Route, Routes, useLocation } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project, Settings, Timesheet, TimesheetEntry } from '../../api/gen/model';
import { addDays, weekRange } from '../../lib/dates';
import { server } from '../../test/msw/server';
import { renderWithProviders } from '../../test/render';
import { OwnerTimeZoneProvider } from '../settings/ownerTimeZone';
import { TimesheetPage } from './TimesheetPage';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** The three Projects of brief 10.4 with their sidebar colors (P-2). */
const home: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 0,
  createdAt: NOW,
  updatedAt: NOW,
};

const work: Project = { ...home, id: 2, name: 'Работа', color: 'blue', position: 1 };
const repair: Project = { ...home, id: 3, name: 'Ремонт', color: 'orange', position: 2 };

const projects: Project[] = [home, work, repair];

/** The Owner time zone every render reads (P-7, A-9). */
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
};

/** One row of the brief 10.4 Table: Project · Title · duration · note. */
interface FixtureRow {
  project: Project;
  taskId: number;
  title: string;
  date: string;
  minutes: number;
  note: string;
  archived?: boolean;
}

/** The Table of brief 10.4 in its written order, which is the row order (P-9). */
const week42Rows: FixtureRow[] = [
  {
    project: home,
    taskId: 101,
    title: 'Заменить лампочку в коридоре',
    date: '2026-10-12',
    minutes: 10,
    note: '',
  },
  {
    project: work,
    taskId: 103,
    title: 'Обновить презентацию для клиента',
    date: '2026-10-12',
    minutes: 120,
    note: '',
  },
  {
    project: repair,
    taskId: 106,
    title: 'Покрасить стены в спальне',
    date: '2026-10-12',
    minutes: 180,
    note: 'Первый слой',
  },
  {
    project: work,
    taskId: 104,
    title: 'Написать ТЗ на лендинг',
    date: '2026-10-13',
    minutes: 45,
    note: 'Структура',
  },
  {
    project: work,
    taskId: 105,
    title: 'Подготовить отчёт за квартал',
    date: '2026-10-13',
    minutes: 120,
    note: 'Собрал данные',
  },
  {
    project: work,
    taskId: 103,
    title: 'Обновить презентацию для клиента',
    date: '2026-10-13',
    minutes: 60,
    note: 'Правки',
  },
  {
    project: home,
    taskId: 102,
    title: 'Починить кран на кухне',
    date: '2026-10-14',
    minutes: 30,
    note: 'Купил картридж',
  },
  {
    project: work,
    taskId: 105,
    title: 'Подготовить отчёт за квартал',
    date: '2026-10-14',
    minutes: 90,
    note: 'Черновик',
  },
];

/** toEntry maps one fixture row to the TimesheetEntry the API answers. */
function toEntry(row: FixtureRow, index: number): TimesheetEntry {
  return {
    id: index + 1,
    taskId: row.taskId,
    taskTitle: row.title,
    taskArchived: row.archived ?? false,
    projectId: row.project.id,
    projectName: row.project.name,
    projectColor: row.project.color,
    workDate: row.date,
    minutes: row.minutes,
    note: row.note,
  };
}

const week42Entries: TimesheetEntry[] = week42Rows.map(toEntry);

/**
 * timesheetOf builds the answer of one week: 7 days Monday first, the entries
 * that fall on each date in their given order, and both totals (P-9).
 */
function timesheetOf(week: string, entries: TimesheetEntry[]): Timesheet {
  const { from } = weekRange(week, 'UTC');
  const days = Array.from({ length: 7 }, (_, index) => {
    const date = addDays(from, index);
    const ofDay = entries.filter((entry) => entry.workDate === date);

    return {
      date,
      entries: ofDay,
      totalMinutes: ofDay.reduce((sum, entry) => sum + entry.minutes, 0),
    };
  });

  return {
    week,
    from,
    to: addDays(from, 6),
    totalMinutes: days.reduce((sum, day) => sum + day.totalMinutes, 0),
    days,
  };
}

/** What `serve` records: the query string of every Timesheet request. */
interface Served {
  urls: string[];
}

/**
 * serve answers the page with the Owner time zone, the three Projects and the
 * week it asks for; `entries` is the whole dataset, so a request for another
 * week answers 7 empty days.
 */
function serve(entries: TimesheetEntry[] = week42Entries): Served {
  const urls: string[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/projects', () => HttpResponse.json(projects)),
    http.get('/api/v1/timesheet', ({ request }) => {
      const url = new URL(request.url);
      const week = url.searchParams.get('week') ?? '2026-W42';
      const projectId = url.searchParams.get('projectId');
      const kept =
        projectId === null
          ? entries
          : entries.filter((entry) => entry.projectId === Number(projectId));

      urls.push(url.search);

      return HttpResponse.json(timesheetOf(week, kept));
    }),
  );

  return { urls };
}

/** LocationProbe shows the URL the page is on, `?task=` and `?week=` included. */
function LocationProbe() {
  const location = useLocation();

  return <span data-testid="location">{`${location.pathname}${location.search}`}</span>;
}

/** The QueryClients of the rendered pages; the teardown waits for them to idle. */
const clients: QueryClient[] = [];

/** renderTimesheet renders `/time` with the Owner time zone and the probe. */
function renderTimesheet(route = '/time?week=2026-W42') {
  const rendered = renderWithProviders(
    <OwnerTimeZoneProvider>
      <Routes>
        <Route path="/time" element={<TimesheetPage />} />
      </Routes>
      <LocationProbe />
    </OwnerTimeZoneProvider>,
    { route },
  );

  clients.push(rendered.queryClient);

  return rendered;
}

/** The probe text: the path and the query string of the page. */
function location(): string {
  return screen.getByTestId('location').textContent ?? '';
}

/** The Project filter of the toolbar: the Select input (brief 10.4). */
function projectFilter(): HTMLInputElement {
  return screen.getByRole('combobox', { name: 'Все проекты' });
}

/** The Title of every row of one day group, in DOM order. */
function dayTitles(day: HTMLElement): string[] {
  return within(day)
    .getAllByTestId('timesheet-row')
    .map((row) => within(row).getAllByRole('button')[0].textContent ?? '');
}

/**
 * settle waits until no request of the test is on the wire: an invalidated
 * Timesheet that is still loading when the test ends is reported by MSW as an
 * unhandled abort, which would fail the whole web suite.
 */
async function settle(): Promise<void> {
  for (const client of clients) {
    await waitFor(() => {
      const fetching = client
        .getQueryCache()
        .getAll()
        .filter((query) => query.state.fetchStatus === 'fetching');

      expect(fetching.map((query) => query.queryKey)).toEqual([]);
    });
  }
}

beforeEach(() => {
  vi.setSystemTime(new Date(NOW));
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('TimesheetPage', () => {
  it('renders the week with day groups and totals', async () => {
    // AC-8: the week label, the week total and one group per day that has
    // entries, with the fixture rows in fixture order.
    serve();

    renderTimesheet();

    expect(await screen.findByText('12–18 окт.')).toBeInTheDocument();
    expect(await screen.findByText('Итого за неделю')).toBeInTheDocument();
    expect(screen.getByText('10 ч 55 мин')).toBeInTheDocument();

    const days = await screen.findAllByTestId('timesheet-day');

    expect(days).toHaveLength(3);

    expect(within(days[0]).getByText('Пн, 12 окт.')).toBeInTheDocument();
    expect(within(days[0]).getByText('5 ч 10 мин')).toBeInTheDocument();
    expect(within(days[1]).getByText('Вт, 13 окт.')).toBeInTheDocument();
    expect(within(days[1]).getByText('3 ч 45 мин')).toBeInTheDocument();
    expect(within(days[2]).getByText('Ср, 14 окт.')).toBeInTheDocument();
    expect(within(days[2]).getByText('2 ч')).toBeInTheDocument();

    // A day without Time entries has no group at all (12.1 #6).
    expect(screen.queryByText('Чт, 15 окт.')).toBeNull();
    expect(screen.queryByText('Вс, 18 окт.')).toBeNull();

    expect(dayTitles(days[0])).toEqual([
      'Заменить лампочку в коридоре',
      'Обновить презентацию для клиента',
      'Покрасить стены в спальне',
    ]);
    expect(dayTitles(days[1])).toEqual([
      'Написать ТЗ на лендинг',
      'Подготовить отчёт за квартал',
      'Обновить презентацию для клиента',
    ]);
    expect(dayTitles(days[2])).toEqual(['Починить кран на кухне', 'Подготовить отчёт за квартал']);

    // The reference week is the current one, so «Эта неделя» is disabled.
    expect(screen.getByRole('button', { name: 'Эта неделя' })).toBeDisabled();
  });

  it('navigates between weeks', async () => {
    // AC-9: «‹» writes the week before into the URL and requests it, «Эта
    // неделя» comes back, and a page without `?week=` asks for the current one.
    const served = serve();
    const user = userEvent.setup({ delay: null });

    const first = renderTimesheet();

    await screen.findByText('12–18 окт.');

    await user.click(screen.getByRole('button', { name: 'Предыдущая неделя' }));

    await waitFor(() => {
      expect(location()).toBe('/time?week=2026-W41');
    });
    expect(await screen.findByText('5–11 окт.')).toBeInTheDocument();
    expect(served.urls.at(-1)).toContain('week=2026-W41');

    const thisWeek = screen.getByRole('button', { name: 'Эта неделя' });

    expect(thisWeek).toBeEnabled();

    await user.click(thisWeek);

    await waitFor(() => {
      expect(location()).toBe('/time?week=2026-W42');
    });
    expect(await screen.findByText('12–18 окт.')).toBeInTheDocument();

    // A page without the parameter shows the current week of the Owner zone.
    first.unmount();

    renderTimesheet('/time');

    await waitFor(() => {
      expect(served.urls.at(-1)).toContain('week=2026-W42');
    });
    expect(await screen.findByText('12–18 окт.')).toBeInTheDocument();
    expect(location()).toBe('/time');
  });

  it('shows the empty state for a week without entries', async () => {
    // AC-10: the toolbar stays, the week label follows the URL and the week
    // total is absent (brief 10.4).
    serve();

    renderTimesheet('/time?week=2026-W43');

    expect(await screen.findByText('19–25 окт.')).toBeInTheDocument();
    expect(await screen.findByText('За эту неделю записей нет')).toBeInTheDocument();

    expect(screen.getByRole('button', { name: 'Предыдущая неделя' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Следующая неделя' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Эта неделя' })).toBeEnabled();
    expect(projectFilter()).toBeInTheDocument();

    expect(screen.queryByText('Итого за неделю')).toBeNull();
    expect(screen.queryAllByTestId('timesheet-day')).toHaveLength(0);
  });

  it('filters by project', async () => {
    // AC-11: the filter starts on «Все проекты» and asks the API for one
    // `projectId`; the sidebar order of 010 fills the options.
    const served = serve();
    const user = userEvent.setup({ delay: null });

    renderTimesheet();

    await screen.findByText('12–18 окт.');
    await screen.findByText('Итого за неделю');

    expect(projectFilter()).toHaveValue('Все проекты');
    expect(served.urls.at(-1)).toBe('?week=2026-W42');

    await user.click(projectFilter());

    for (const name of ['Все проекты', 'Дом', 'Работа', 'Ремонт']) {
      expect(await screen.findByRole('option', { name })).toBeInTheDocument();
    }

    await user.click(screen.getByRole('option', { name: 'Работа' }));

    await waitFor(() => {
      expect(served.urls.at(-1)).toBe('?week=2026-W42&projectId=2');
    });

    // Only the entries of «Работа» are left, with their own total.
    await waitFor(() => {
      expect(screen.getAllByTestId('timesheet-row')).toHaveLength(5);
    });
    expect(screen.getByText('7 ч 15 мин')).toBeInTheDocument();
    expect(projectFilter()).toHaveValue('Работа');
  });

  it('opens the Task modal from a row title', async () => {
    // AC-12: only the Title is a button, and it keeps the shown week (P-15).
    serve();

    renderTimesheet();

    await screen.findByText('Итого за неделю');

    const user = userEvent.setup({ delay: null });

    await user.click(screen.getByRole('button', { name: 'Написать ТЗ на лендинг' }));

    await waitFor(() => {
      expect(location()).toBe('/time?week=2026-W42&task=104');
    });
  });
});
