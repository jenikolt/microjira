import { customFetch } from '@product/api/fetcher';
import type { Column } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';

/*
 * The planned Statistics API of phase E (ADR 0008, task 049): the types of the
 * `docs/spec/api-planned.md` blocks E/1, E/2, E/3, E/9 and E/10 and their
 * query, in the shape orval generates them. The web task of phase E gets them
 * from `api/openapi.yaml` (`web/src/api/gen`) and drops this file.
 */

/** Block E/1 `FinalKind`: both kinds make a Task Completed; only `completion` counts in Statistics. */
export type FinalKind = 'completion' | 'cancellation';

/** Blocks E/2, E/3: the planned field of `Column` and `ColumnPatch`. */
export type FinalKindColumn = Column & {
  /** `null` when the Column is not Final. */
  finalKind?: FinalKind | null;
};

/** Block E/10 `StatisticsPeriod`: the number of ISO weeks. */
export type StatisticsPeriod = 4 | 8 | 12;

/** Block E/10 `StatisticsSeriesKind`. */
export type StatisticsSeriesKind = 'tag' | 'project' | 'other' | 'untagged';

/** Block E/10 `StatisticsSeries`. */
export interface StatisticsSeries {
  kind: StatisticsSeriesKind;
  /** The Tag or Project id; `null` for `other` and `untagged`. */
  id: number | null;
  totalMinutes: number;
}

/** Block E/10 `StatisticsWeek`. */
export interface StatisticsWeek {
  /** IsoWeek `YYYY-Www`. */
  week: string;
  /** The Monday (LocalDate). */
  from: string;
  /** One value per `tagSeries` item, in the same order. */
  tagMinutes: number[];
  /** One value per `projectSeries` item, in the same order. */
  projectMinutes: number[];
  completedCount: number;
  completedWithDeadlineCount: number;
  completedLateCount: number;
}

/** Block E/10 `StatisticsMonth`. */
export interface StatisticsMonth {
  /** `YYYY-MM`. */
  month: string;
  taskCount: number;
  /** `null` when no Task counts. */
  medianRatio: number | null;
}

/** Block E/10 `Statistics`. */
export interface Statistics {
  period: StatisticsPeriod;
  from: string;
  to: string;
  /** Up to 6 `tag` series, most first, then `other` and `untagged`. */
  tagSeries: StatisticsSeries[];
  /** Up to 6 `project` series, most first, then `other`. */
  projectSeries: StatisticsSeries[];
  /** Oldest first. */
  weeks: StatisticsWeek[];
  /** Every calendar month that overlaps the period, oldest first. */
  months: StatisticsMonth[];
}

export const getGetStatisticsQueryKey = (weeks: StatisticsPeriod) =>
  ['/api/v1/statistics', { weeks }] as const;

/** Block E/9 `getStatistics`. */
export const getStatistics = (
  weeks: StatisticsPeriod,
  options?: RequestInit,
): Promise<Statistics> =>
  customFetch<Statistics>(`/api/v1/statistics?weeks=${weeks}`, { ...options, method: 'GET' });

export function useGetStatistics(weeks: StatisticsPeriod) {
  return useQuery({
    queryKey: getGetStatisticsQueryKey(weeks),
    queryFn: ({ signal }) => getStatistics(weeks, { signal }),
  });
}
