import { customFetch } from '@product/api/fetcher';
import type { ProjectColor } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';

/*
 * The planned Day plan API (ADR 0008): (phase D, task 050) the Conflicts of
 * the `docs/spec/api-planned.md` blocks D/10 and D/11, in the shape orval
 * generates them. The web task of phase D gets them from `api/openapi.yaml`
 * (`web/src/api/gen`) and drops this file; the Day plan, the pool and the Day
 * rules (task 072) and the Plan draft (task 075) are built.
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
