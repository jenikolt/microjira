import {
  dayCapacitySetting,
  type PlanIds,
  plannedDayPlan,
  plannedDayRules,
  plannedPool,
  seedToday,
} from './plan.ts';
import { plannedTags, plannedBody as tagsBody } from './tags.ts';

/*
 * The planned data of every phase in one place for the fixture API (ADR 0008):
 * phase B (`./tags.ts`, task 046) and phase C1 (`./plan.ts`, task 047). A frame
 * gets the planned data of the phases its `phases` hold, and no other.
 */

const settingsPath = '/api/v1/settings';

/**
 * plannedBody adds the planned fields of the frame's phases to a recorded JSON
 * answer: phase B the Tags and Importance, phase C1 the Day capacity setting.
 */
export function plannedBody(phases: string[], path: string, body: unknown, _ids: PlanIds): unknown {
  const withTags = tagsBody(phases, path, body);

  if (!phases.includes('C1') || typeof withTags !== 'object' || withTags === null) {
    return withTags;
  }

  if (path === settingsPath) {
    return { ...withTags, dayCapacityMinutes: dayCapacitySetting };
  }

  return withTags;
}

/**
 * plannedAnswer is the body of a planned GET no Instance can record, or
 * `undefined`: phase B `listTags`; phase C1 `listTags` too (the Day plan shows
 * the Tags of a date), `getDayPlan`, `listPoolTasks` and `listDayRules`.
 */
export function plannedAnswer(
  phases: string[],
  method: string,
  path: string,
  query: string,
  ids: PlanIds,
): unknown {
  if (method !== 'GET') {
    return undefined;
  }

  const c1 = phases.includes('C1');

  if ((phases.includes('B') || c1) && path === '/api/v1/tags') {
    return plannedTags;
  }

  if (!c1) {
    return undefined;
  }

  switch (path) {
    case '/api/v1/plan':
      return plannedDayPlan(new URLSearchParams(query).get('date') ?? seedToday, ids);
    case '/api/v1/plan/pool':
      return plannedPool(ids);
    case '/api/v1/day-rules':
      return plannedDayRules;
    default:
      return undefined;
  }
}
