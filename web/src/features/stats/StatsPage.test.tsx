import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Statistics, StatisticsWeek } from '../../api/gen/model';
import { routes } from '../../router';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** The Mondays of «8 недель» at the seed `now`: W35 … W42 (seed.md). */
const mondays = [
  '2026-08-24',
  '2026-08-31',
  '2026-09-07',
  '2026-09-14',
  '2026-09-21',
  '2026-09-28',
  '2026-10-05',
  '2026-10-12',
];

/** One week without a Time entry and without a completion. */
function emptyWeek(index: number, tags: number, projects: number): StatisticsWeek {
  return {
    week: `2026-W${35 + index}`,
    from: mondays[index],
    tagMinutes: Array<number>(tags).fill(0),
    projectMinutes: Array<number>(projects).fill(0),
    completedCount: 0,
    completedWithDeadlineCount: 0,
    completedLateCount: 0,
  };
}

/**
 * seed.md "Statistics (phase E)" for «8 недель»: the Tags «тяжёлое» (8),
 * «работа» (6), «дача» (2), «дом» (3); the Projects «Ремонт» (3), «Работа»
 * (2), «Дом» (1); W41 and W42 hold every value.
 */
const seedStatistics: Statistics = {
  period: 8,
  from: '2026-08-24',
  to: '2026-10-18',
  tagSeries: [
    { kind: 'tag', id: 8, totalMinutes: 630 },
    { kind: 'tag', id: 6, totalMinutes: 435 },
    { kind: 'tag', id: 2, totalMinutes: 300 },
    { kind: 'tag', id: 3, totalMinutes: 40 },
    { kind: 'other', id: null, totalMinutes: 0 },
    { kind: 'untagged', id: null, totalMinutes: 0 },
  ],
  projectSeries: [
    { kind: 'project', id: 3, totalMinutes: 630 },
    { kind: 'project', id: 2, totalMinutes: 435 },
    { kind: 'project', id: 1, totalMinutes: 40 },
    { kind: 'other', id: null, totalMinutes: 0 },
  ],
  weeks: mondays.map((_, index) => {
    const week = emptyWeek(index, 6, 4);
    if (index === 6) {
      return {
        ...week,
        tagMinutes: [450, 0, 120, 0, 0, 0],
        projectMinutes: [450, 0, 0, 0],
        completedCount: 3,
        completedWithDeadlineCount: 3,
      };
    }
    if (index === 7) {
      return {
        ...week,
        tagMinutes: [180, 435, 180, 40, 0, 0],
        projectMinutes: [180, 435, 40, 0],
        completedCount: 1,
        completedWithDeadlineCount: 1,
      };
    }
    return week;
  }),
  months: [
    { month: '2026-08', taskCount: 0, medianRatio: null },
    { month: '2026-09', taskCount: 0, medianRatio: null },
    { month: '2026-10', taskCount: 2, medianRatio: (10 / 15 + 330 / 300) / 2 },
  ],
};

/** A fresh Instance (frame 73): only «Другое» and «Без тегов», every value 0. */
const freshStatistics: Statistics = {
  ...seedStatistics,
  tagSeries: [
    { kind: 'other', id: null, totalMinutes: 0 },
    { kind: 'untagged', id: null, totalMinutes: 0 },
  ],
  projectSeries: [{ kind: 'other', id: null, totalMinutes: 0 }],
  weeks: mondays.map((_, index) => emptyWeek(index, 2, 1)),
  months: seedStatistics.months.map((month) => ({ ...month, taskCount: 0, medianRatio: null })),
};

/**
 * Spent time without a completion: Time entries in W42 only, no Task Completed
 * in a completion column, so three blocks have no data in the period.
 */
const spentOnly: Statistics = {
  ...seedStatistics,
  weeks: seedStatistics.weeks.map((week) => ({
    ...week,
    completedCount: 0,
    completedWithDeadlineCount: 0,
    completedLateCount: 0,
  })),
  months: freshStatistics.months,
};

const blockTitles = [
  'Время по тегам',
  'Выполнено за неделю',
  'Выполнено после срока',
  'Точность оценок',
];

/** serveStatistics answers `getStatistics` and records the `weeks` of every request. */
function serveStatistics(body: Statistics): (string | null)[] {
  const weeks: (string | null)[] = [];

  server.use(
    http.get('/api/v1/statistics', ({ request }) => {
      weeks.push(new URL(request.url).searchParams.get('weeks'));
      return HttpResponse.json(body);
    }),
  );

  return weeks;
}

/** The h3 title of every Statistics block, in page order. */
function titles(): string[] {
  return screen.queryAllByRole('heading', { level: 3 }).map((node) => node.textContent ?? '');
}

/** The block of one title: the surface around its h3. */
function block(title: string): HTMLElement {
  const heading = screen.getByRole('heading', { level: 3, name: title });
  const surface = heading.closest<HTMLElement>('.mj-glass');

  if (surface === null) {
    throw new Error(`no block ${title}`);
  }

  return surface;
}

const clients: QueryClient[] = [];

function renderStats() {
  const result = renderRoute('/stats');
  clients.push(result.queryClient);
  return result;
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  // A refetch still on the wire when the test ends is an unhandled abort.
  for (const client of clients) {
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
  }
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('StatsPage', () => {
  it('sidebar item and lazy route', async () => {
    serveStatistics(seedStatistics);

    renderStats();

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Статистика');

    // AC-5 (P-19, brief 6.1): «Статистика» right after «Журнал времени», active on `/stats`.
    const names = screen.getAllByRole('link').map((link) => link.textContent ?? '');
    const timesheet = names.indexOf('Журнал времени');

    expect(timesheet).toBeGreaterThanOrEqual(0);
    expect(names[timesheet + 1]).toBe('Статистика');
    expect(screen.getByRole('link', { name: 'Статистика' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(screen.getByRole('link', { name: 'Журнал времени' })).not.toHaveAttribute(
      'aria-current',
    );

    // AC-5 (brief 10.8): the route loads its page module lazily.
    const shell = routes[1].children?.[0].children?.[0].children ?? [];
    const stats = shell.find((route) => route.path === 'stats');

    expect(stats?.lazy).toBeTypeOf('function');
    expect(stats?.element).toBeUndefined();
    expect(stats?.Component).toBeUndefined();
  });

  it('period switch', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    const weeks = serveStatistics(seedStatistics);

    renderStats();

    await screen.findByRole('heading', { level: 3, name: 'Время по тегам' });

    // AC-5: «8 недель» is the default and sends `weeks=8`.
    expect(screen.getByRole('radio', { name: '8 недель' })).toBeChecked();
    expect(weeks).toEqual(['8']);

    await user.click(screen.getByRole('radio', { name: '4 недели' }));

    await waitFor(() => {
      expect(weeks).toEqual(['8', '4']);
    });
    expect(screen.getByRole('radio', { name: '4 недели' })).toBeChecked();

    await user.click(screen.getByRole('radio', { name: '12 недель' }));

    await waitFor(() => {
      expect(weeks).toEqual(['8', '4', '12']);
    });
  });

  it('blocks with and without data', async () => {
    serveStatistics(spentOnly);

    renderStats();

    await screen.findByRole('heading', { level: 3, name: 'Время по тегам' });

    // AC-6 (brief 10.8): every block keeps its title in the layout order.
    expect(titles()).toEqual(blockTitles);

    // A block without data in the period shows the text in place of its chart.
    expect(within(block('Время по тегам')).queryByText('Нет данных за этот период')).toBeNull();
    for (const title of blockTitles.slice(1)) {
      expect(within(block(title)).getByText('Нет данных за этот период')).toBeVisible();
    }
    expect(screen.queryByText('Пока мало данных')).toBeNull();
  });

  it('too little data', async () => {
    serveStatistics(freshStatistics);

    renderStats();

    // AC-6 (frame 73, 12.1 #25): no Time entry and no completion in the period.
    expect(await screen.findByText('Пока мало данных')).toBeVisible();
    expect(titles()).toEqual([]);
    expect(screen.queryByText('Нет данных за этот период')).toBeNull();

    // The toolbar stays.
    expect(screen.getByRole('radio', { name: '8 недель' })).toBeChecked();
  });
});
