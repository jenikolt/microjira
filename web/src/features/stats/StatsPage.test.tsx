import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project, Statistics, StatisticsWeek, Tag } from '../../api/gen/model';
import { routes } from '../../router';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import classes from './Stats.module.css';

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

/** The seed Tags of the series (seed.md "Tags"), with the ids of the recording. */
function tag(id: number, name: string): Tag {
  return {
    id,
    name,
    defaultImportance: null,
    incompatibleTagIds: [],
    taskCount: 0,
    createdAt: NOW,
    updatedAt: NOW,
    dayRuleCount: 0,
    usedByCycle: false,
  };
}

const seedTags: Tag[] = [tag(2, 'дача'), tag(3, 'дом'), tag(6, 'работа'), tag(8, 'тяжёлое')];

/** The seed Projects in sidebar order (seed.md): «Дом», «Работа», «Ремонт». */
function project(id: number, name: string, color: Project['color'], position: number): Project {
  return {
    id,
    name,
    description: '',
    color,
    position,
    overdueCount: 0,
    createdAt: NOW,
    updatedAt: NOW,
  };
}

const seedProjects: Project[] = [
  project(1, 'Дом', 'teal', 0),
  project(2, 'Работа', 'blue', 1),
  project(3, 'Ремонт', 'orange', 2),
];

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
  // recharts measures its container; jsdom lays nothing out.
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
    x: 0,
    y: 0,
    top: 0,
    left: 0,
    right: 900,
    bottom: 220,
    width: 900,
    height: 220,
    toJSON: () => ({}),
  });
  server.use(
    http.get('/api/v1/tags', () => HttpResponse.json(seedTags)),
    http.get('/api/v1/projects', () => HttpResponse.json(seedProjects)),
  );
});

afterEach(async () => {
  // A refetch still on the wire when the test ends is an unhandled abort.
  for (const client of clients) {
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
  }
  clients.length = 0;
  vi.restoreAllMocks();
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

  it('time chart ticks and legend', async () => {
    serveStatistics(seedStatistics);

    renderStats();

    const time = await screen.findByRole('heading', { level: 3, name: 'Время по тегам' });
    const surface = block('Время по тегам');

    expect(time).toBeVisible();
    expect(
      within(surface).getByText('Задача с несколькими тегами учитывается целиком в каждом теге'),
    ).toBeVisible();

    // AC-8 (P-9, brief 10.8): the legend totals in the duration form, most first;
    // «Другое» and «Без тегов» have 0 in the period and are left out.
    expect(legend(surface)).toEqual([
      ['тяжёлое', '10 ч 30 мин', 'var(--mj-chart-1)'],
      ['работа', '7 ч 15 мин', 'var(--mj-chart-2)'],
      ['дача', '5 ч', 'var(--mj-chart-3)'],
      ['дом', '40 мин', 'var(--mj-chart-4)'],
    ]);

    // AC-8: the y ticks of the stack (0–16 ч, every 4 ч) in the duration form.
    await waitFor(() => {
      expect(axisTicks(surface, 'yAxis')).toEqual(['0 мин', '4 ч', '8 ч', '12 ч', '16 ч']);
    });

    // Brief 10.8: the x ticks are the Mondays in the day-month form.
    expect(axisTicks(surface, 'xAxis')).toContain('12 окт.');
    expect(axisTicks(surface, 'xAxis')).not.toContain('Сегодня');

    // The series of the chart are the shown ones only.
    expect(surface.querySelectorAll('.recharts-bar')).toHaveLength(4);
  });

  it('by projects', async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });

    // «Другое» holds 30 мин of other Projects and «Без тегов» 30 мин as well.
    serveStatistics({
      ...seedStatistics,
      tagSeries: seedStatistics.tagSeries.map((series) =>
        series.kind === 'untagged' ? { ...series, totalMinutes: 30 } : series,
      ),
      projectSeries: seedStatistics.projectSeries.map((series) =>
        series.kind === 'other' ? { ...series, totalMinutes: 30 } : series,
      ),
      weeks: seedStatistics.weeks.map((week, index) =>
        index === 7
          ? { ...week, tagMinutes: [180, 435, 180, 40, 0, 30], projectMinutes: [180, 435, 40, 30] }
          : week,
      ),
    });

    renderStats();

    await screen.findByRole('heading', { level: 3, name: 'Время по тегам' });

    const surface = block('Время по тегам');

    expect(legend(surface).map(([name]) => name)).toEqual([
      'тяжёлое',
      'работа',
      'дача',
      'дом',
      'Без тегов',
    ]);
    expect(legend(surface)[4][2]).toBe('var(--mj-chart-none)');

    await user.click(within(surface).getByRole('switch', { name: 'По проектам' }));

    // AC-9 (12.1 #25): the Projects from the bottom up in sidebar order, each in
    // its dot color, then «Другое»; no «Без тегов» and no note.
    await waitFor(() => {
      expect(legend(surface)).toEqual([
        ['Дом', '40 мин', 'var(--mj-dot-teal)'],
        ['Работа', '7 ч 15 мин', 'var(--mj-dot-blue)'],
        ['Ремонт', '10 ч 30 мин', 'var(--mj-dot-orange)'],
        ['Другое', '30 мин', 'var(--mj-chart-other)'],
      ]);
    });
    expect(
      within(surface).queryByText('Задача с несколькими тегами учитывается целиком в каждом теге'),
    ).toBeNull();
    expect(surface.querySelectorAll('.recharts-bar')).toHaveLength(4);
  });
});

/** The legend items of a block: the name, the total and the swatch color. */
function legend(surface: HTMLElement): [string, string, string][] {
  const node = surface.querySelector(`.${classes.legend}`);

  return Array.from(node?.children ?? []).map((item) => {
    const texts = Array.from(item.querySelectorAll('p')).map((text) => text.textContent ?? '');
    const swatch = item.querySelector<HTMLElement>(`.${classes.swatch}`);

    return [texts[0] ?? '', texts[1] ?? '', swatch?.style.background ?? ''];
  });
}

/**
 * The tick labels of one recharts axis of a block. Without a layout recharts
 * breaks a label into one `tspan` per word; the words join back with a space.
 */
function axisTicks(surface: HTMLElement, axis: 'xAxis' | 'yAxis'): string[] {
  return Array.from(
    surface.querySelectorAll(`.recharts-${axis}-tick-labels .recharts-cartesian-axis-tick-value`),
  ).map((node) =>
    Array.from(node.querySelectorAll('tspan'))
      .map((word) => word.textContent ?? '')
      .join(' '),
  );
}
