import { customFetch } from '@product/api/fetcher';
import type { Column, ProjectColor, Settings } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';
import type { Importance } from './tags';

/*
 * The planned Day plan API of phase C1 (ADR 0008, task 047): the types of the
 * `docs/spec/api-planned.md` blocks C1/9, C1/11, C1/12, C1/19 and C1/20 and
 * their queries, in the shape orval generates them. The web task of phase C1
 * gets them from `api/openapi.yaml` (`web/src/api/gen`) and drops this file.
 */

/** Block C1/11: an ISO weekday, 1 = Monday to 7 = Sunday. */
export type IsoWeekday = 1 | 2 | 3 | 4 | 5 | 6 | 7;

/** Block C1/11 `DayRule`. */
export interface DayRule {
  id: number;
  tagId: number;
  /** Ascending; empty = any weekday inside the range. */
  weekdays: IsoWeekday[];
  startDate: string | null;
  endDate: string | null;
  /** 0 to 1440; `null` = the setting applies. */
  capacityMinutes: number | null;
  createdAt: number;
  updatedAt: number;
}

/** Block C1/1: the planned field of `Column`. */
export type PlannedColumn = Column & {
  isPool?: boolean;
};

/** Blocks C1/4, C1/5, C1/6: the planned field of `Task`, `Card` and `TaskPatch`. */
export interface PlanDateField {
  /** LocalDate; `null` = not planned. */
  planDate?: string | null;
}

/** Block C1/12: the planned field of `Settings`. */
export type PlannedSettings = Settings & {
  dayCapacityMinutes?: number;
};

/** Block C1/20 `PlanWarnings`. */
export interface PlanWarnings {
  missingTagIds: number[];
  incompatibleTagIds: number[];
  afterDeadline: boolean;
  exceedsDayCapacity: boolean;
}

/** Block C1/20 `DayPlanTask`. */
export interface DayPlanTask {
  taskId: number;
  title: string;
  projectId: number;
  projectName: string;
  projectColor: ProjectColor;
  columnId: number;
  columnName: string;
  planDate: string;
  completedAt: number | null;
  deadlineDate: string | null;
  deadlineTime: string | null;
  deadlineAt: number | null;
  overdue: boolean;
  estimateMinutes: number | null;
  spentMinutes: number;
  /** Estimate − Spent time, not below 0; 30 without an Estimate. */
  workMinutes: number;
  /** `null` = no Slack (no Deadline, or Completed). */
  slackDays: number | null;
  effectiveImportance: Importance;
  tagIds: number[];
  warnings: PlanWarnings;
  version: number;
}

/** Block C1/20 `DayPlan`. */
export interface DayPlan {
  date: string;
  today: string;
  /** In name order. */
  dateTagIds: number[];
  dayCapacityMinutes: number;
  capacityTotalMinutes: number;
  planned: DayPlanTask[];
  notDone: DayPlanTask[];
}

/** Block C1/20 `PoolTask`. */
export interface PoolTask {
  taskId: number;
  title: string;
  projectId: number;
  projectName: string;
  projectColor: ProjectColor;
  columnId: number;
  columnName: string;
  deadlineDate: string | null;
  deadlineTime: string | null;
  deadlineAt: number | null;
  estimateMinutes: number | null;
  spentMinutes: number;
  effectiveImportance: Importance;
  tagIds: number[];
  version: number;
}

/** Block C1/20 `PlanTasksRequest`. */
export interface PlanTasksRequest {
  date: string;
  taskIds: number[];
}

export const getGetDayPlanQueryKey = (date: string) => ['/api/v1/plan', { date }] as const;

/** Block C1/19 `getDayPlan`. */
export const getDayPlan = (date: string, options?: RequestInit): Promise<DayPlan> =>
  customFetch<DayPlan>(`/api/v1/plan?date=${date}`, { ...options, method: 'GET' });

export function useGetDayPlan(date: string) {
  return useQuery({
    queryKey: getGetDayPlanQueryKey(date),
    queryFn: ({ signal }) => getDayPlan(date, { signal }),
  });
}

export const getListPoolTasksQueryKey = () => ['/api/v1/plan/pool'] as const;

/** Block C1/19 `listPoolTasks`. */
export const listPoolTasks = (options?: RequestInit): Promise<PoolTask[]> =>
  customFetch<PoolTask[]>('/api/v1/plan/pool', { ...options, method: 'GET' });

export function useListPoolTasks(options: { enabled?: boolean } = {}) {
  return useQuery({
    queryKey: getListPoolTasksQueryKey(),
    queryFn: ({ signal }) => listPoolTasks({ signal }),
    enabled: options.enabled ?? true,
  });
}

/** Block C1/19 `planTasks`. */
export const planTasks = (body: PlanTasksRequest): Promise<void> =>
  customFetch<void>('/api/v1/plan/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

export const getListDayRulesQueryKey = () => ['/api/v1/day-rules'] as const;

/** Block C1/9 `listDayRules`. */
export const listDayRules = (options?: RequestInit): Promise<DayRule[]> =>
  customFetch<DayRule[]>('/api/v1/day-rules', { ...options, method: 'GET' });

export function useListDayRules(options: { enabled?: boolean } = {}) {
  return useQuery({
    queryKey: getListDayRulesQueryKey(),
    queryFn: ({ signal }) => listDayRules({ signal }),
    enabled: options.enabled ?? true,
  });
}

/** Block C1/9 `deleteDayRule`. */
export const deleteDayRule = (ruleId: number): Promise<void> =>
  customFetch<void>(`/api/v1/day-rules/${ruleId}`, { method: 'DELETE' });
