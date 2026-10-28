import type { QueryClient } from '@tanstack/react-query';
import { getGetDayPlanQueryKey, getListPoolTasksQueryKey } from '../../api/gen/endpoints/plan/plan';

/**
 * invalidatePlanQueries is the cache rule of a Plan date write (`updateTask`,
 * `planTasks`): every Day plan, because the old and the new date both change,
 * and the pool of `plan.addFromPool`. The caller invalidates the Task and its
 * Board itself, as every Task write does (A-14.3).
 */
export function invalidatePlanQueries(queryClient: QueryClient): void {
  // `getDayPlan` keys are `['/api/v1/plan', {date}]`: the bare path is their prefix.
  for (const queryKey of [getGetDayPlanQueryKey(), getListPoolTasksQueryKey()]) {
    // A refetch already on the wire stays: two writes in a row must not cancel it.
    void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
  }
}
