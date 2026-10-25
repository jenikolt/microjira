import type {
  FinalKind,
  Statistics,
  StatisticsPeriod,
  StatisticsSeries,
  StatisticsWeek,
} from '../api/stats.ts';
import type { PlanIds } from './plan.ts';
import { tagId } from './tags.ts';

/*
 * The planned data of phase E (ADR 0008, task 049): seed.md "Columns" (the
 * Final column kind) and the Statistics lines of "Expected derived values", as
 * the server will send them once phase E is built. The fixture API adds it to
 * a frame whose `phases` hold `E` (`plannedBody`, `plannedAnswer` of
 * `./index.ts`).
 */

/** The Final column of the kind cancellation, as `<Project>/<Column>` (seed.md "Columns"). */
const cancellationColumns = ['Работа/Отменено'];

/** finalKind is the kind of a seed Column: every other Final column is completion. */
export function finalKind(
  project: string,
  column: { name: string; isFinal: boolean },
): FinalKind | null {
  if (!column.isFinal) {
    return null;
  }
  return cancellationColumns.includes(`${project}/${column.name}`) ? 'cancellation' : 'completion';
}

/** The ISO week of the seed `now` (Wed 2026-10-14): 2026-W42, Monday 12 Oct. */
const currentWeek = 42;
const currentMonday = Date.UTC(2026, 9, 12);
const day = 86_400_000;

/**
 * seed.md "Statistics (phase E)": every Time entry and completion falls in W41
 * or W42. Tag series by Spent time in the period, most first: «тяжёлое»,
 * «работа», «дача», «дом»; Project series: «Ремонт», «Работа», «Дом».
 */
const tagTotals: [string, number[]][] = [
  ['тяжёлое', [450, 180]],
  ['работа', [0, 435]],
  ['дача', [120, 180]],
  ['дом', [0, 40]],
];
const projectTotals: [string, number[]][] = [
  ['Ремонт', [450, 180]],
  ['Работа', [0, 435]],
  ['Дом', [0, 40]],
];

/** W41 and W42: Tasks Completed in a completion column, with a Deadline, after it. */
const completions: Record<number, [number, number, number]> = {
  41: [3, 3, 0],
  42: [1, 1, 0],
};

/** October: «Заменить лампочку в коридоре» 10/15, «Демонтаж старой плитки» 330/300; median 0.88. */
const accuracy: Record<string, { taskCount: number; medianRatio: number }> = {
  '2026-10': { taskCount: 2, medianRatio: (10 / 15 + 330 / 300) / 2 },
};

function localDate(ms: number): string {
  return new Date(ms).toISOString().slice(0, 10);
}

/** The weekly values of one series list: W41 and W42 from the totals, 0 elsewhere. */
function weekValues(rows: [string, number[]][], week: number, extra: number): number[] {
  const index = week - 41;
  return [
    ...rows.map(([, values]) => (index >= 0 && index < values.length ? values[index] : 0)),
    ...Array<number>(extra).fill(0),
  ];
}

/**
 * The `getStatistics` answer (block E/9) of the last `weeks` ISO weeks at the
 * seed `now`. An Instance without Projects (frame 73, fresh) has no Time
 * entry and no completion: every value is 0, only `other` and `untagged` are
 * listed.
 */
export function plannedStatistics(weeks: StatisticsPeriod, ids: PlanIds): Statistics {
  const seeded = Object.keys(ids.projects).length > 0;
  const tags = seeded ? tagTotals : [];
  const projects = seeded ? projectTotals : [];
  const total = (values: number[]) => values.reduce((sum, value) => sum + value, 0);

  const tagSeries: StatisticsSeries[] = [
    ...tags.map(([name, values]) => ({
      kind: 'tag' as const,
      id: tagId(name),
      totalMinutes: total(values),
    })),
    { kind: 'other', id: null, totalMinutes: 0 },
    { kind: 'untagged', id: null, totalMinutes: 0 },
  ];
  const projectSeries: StatisticsSeries[] = [
    ...projects.map(([name, values]) => ({
      kind: 'project' as const,
      id: ids.projects[name] ?? null,
      totalMinutes: total(values),
    })),
    { kind: 'other', id: null, totalMinutes: 0 },
  ];

  const weekList: StatisticsWeek[] = Array.from({ length: weeks }, (_, index) => {
    const week = currentWeek - (weeks - 1) + index;
    const counts = (seeded ? completions[week] : undefined) ?? [0, 0, 0];
    return {
      week: `2026-W${String(week).padStart(2, '0')}`,
      from: localDate(currentMonday - (weeks - 1 - index) * 7 * day),
      tagMinutes: weekValues(tags, week, 2),
      projectMinutes: weekValues(projects, week, 1),
      completedCount: counts[0],
      completedWithDeadlineCount: counts[1],
      completedLateCount: counts[2],
    };
  });

  const from = weekList[0].from;
  const to = localDate(currentMonday + 6 * day);
  const months: string[] = [];
  for (let month = from.slice(0, 7); month <= to.slice(0, 7); ) {
    months.push(month);
    const [year, number] = month.split('-').map(Number);
    month = localDate(Date.UTC(year, number, 1)).slice(0, 7);
  }

  return {
    period: weeks,
    from,
    to,
    tagSeries,
    projectSeries,
    weeks: weekList,
    months: months.map((month) => {
      const value = seeded ? accuracy[month] : undefined;
      return {
        month,
        taskCount: value?.taskCount ?? 0,
        medianRatio: value?.medianRatio ?? null,
      };
    }),
  };
}
