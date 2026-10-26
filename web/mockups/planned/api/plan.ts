import { customFetch } from '@product/api/fetcher';
import type { Column, ProjectColor, Settings } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';
import type { Importance } from './tags';

/*
 * The planned Day plan API of phase C1 (ADR 0008, task 047): the types of the
 * `docs/spec/api-planned.md` blocks C1/9, C1/11, C1/12, C1/19 and C1/20 and
 * their queries, in the shape orval generates them; (phase C2, task 049) the
 * Plan draft of blocks C2/2 to C2/4; (phase D, task 050) the predicted Tags
 * of block D/7 and the Conflicts of blocks D/10 and D/11. The web task of each phase gets them from
 * `api/openapi.yaml` (`web/src/api/gen`) and drops its part of this file.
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
  /** Block C2/4: the Plan draft of the date; `null` = none. */
  draft?: PlanDraft | null;
  /** Block D/7: the Tags of `dateTagIds` that only a predicted Cycle date gives, in name order. */
  predictedTagIds?: number[];
}

/** Block D/11 `PlanConflict`. */
export interface PlanConflict {
  taskId: number;
  title: string;
  projectId: number;
  projectName: string;
  projectColor: ProjectColor;
  columnId: number;
  columnName: string;
  planDate: string;
  /** In name order. */
  tagIds: number[];
  /** The nearest suitable date; `null` = none up to the last predicted date. */
  suggestedDate: string | null;
  /** The leftmost Final column of the kind `cancellation`; `null` = none. */
  cancelColumnId: number | null;
  version: number;
}

/** Block C2/3 `PlanDraftReason`: the one reason chip of a draft Task, the first that applies. */
export type PlanDraftReason = 'not_done' | 'slack' | 'high_importance' | 'day_tag' | 'none';

/** Block C2/3 `PlanDraftItem`. */
export interface PlanDraftItem {
  taskId: number;
  title: string;
  projectId: number;
  projectName: string;
  projectColor: ProjectColor;
  columnId: number;
  columnName: string;
  /** `false` = larger than the whole Day capacity: listed, never accepted. */
  placed: boolean;
  deadlineDate: string | null;
  deadlineTime: string | null;
  deadlineAt: number | null;
  overdue: boolean;
  estimateMinutes: number | null;
  spentMinutes: number;
  /** Remaining work, 30 without an Estimate. */
  workMinutes: number;
  /** `null` = no Deadline. */
  slackDays: number | null;
  effectiveImportance: Importance;
  tagIds: number[];
  reason: PlanDraftReason;
  /** The Plan date before today (`not_done`); else `null`. */
  reasonDate: string | null;
  /** The binding Tag the date carries (`day_tag`); else `null`. */
  reasonTagId: number | null;
  version: number;
}

/** Block C2/3 `PlanDraft`. */
export interface PlanDraft {
  date: string;
  /** In draft order, placed or not. */
  items: PlanDraftItem[];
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

/** Block C2/2 `buildPlanDraft`: the new Plan draft of a date, today or later. */
export const buildPlanDraft = (body: { date: string }): Promise<PlanDraft> =>
  customFetch<PlanDraft>('/api/v1/plan/drafts', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block C2/2 `acceptPlanDraft`: accepts every placed Task of the draft. */
export const acceptPlanDraft = (date: string): Promise<void> =>
  customFetch<void>(`/api/v1/plan/drafts/${date}/accept`, { method: 'POST' });

/** Block C2/2 `acceptPlanDraftItem`. */
export const acceptPlanDraftItem = (date: string, taskId: number): Promise<void> =>
  customFetch<void>(`/api/v1/plan/drafts/${date}/items/${taskId}/accept`, { method: 'POST' });

/** Block C2/2 `removePlanDraftItem`. */
export const removePlanDraftItem = (date: string, taskId: number): Promise<void> =>
  customFetch<void>(`/api/v1/plan/drafts/${date}/items/${taskId}`, { method: 'DELETE' });

export const getListPlanConflictsQueryKey = () => ['/api/v1/plan/conflicts'] as const;

/** Block D/10 `listPlanConflicts`. */
export const listPlanConflicts = (options?: RequestInit): Promise<PlanConflict[]> =>
  customFetch<PlanConflict[]>('/api/v1/plan/conflicts', { ...options, method: 'GET' });

export function useListPlanConflicts() {
  return useQuery({
    queryKey: getListPlanConflictsQueryKey(),
    queryFn: ({ signal }) => listPlanConflicts({ signal }),
  });
}
