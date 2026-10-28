import { customFetch } from '@product/api/fetcher';
import type { ProjectColor } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';
import type { Importance } from './tags';

/*
 * The planned Day plan API (ADR 0008): (phase C2, task 049) the Plan draft of
 * the `docs/spec/api-planned.md` blocks C2/2 to C2/4 and (phase D, task 050)
 * the Conflicts of blocks D/10 and D/11, in the shape orval generates them.
 * The web task of each phase gets them from `api/openapi.yaml`
 * (`web/src/api/gen`) and drops its part of this file; the Day plan, the pool
 * and the Day rules are built (task 072).
 */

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
