import type { DayPlan } from '@product/api/gen/model';
import { seedCycle } from './cycle.ts';
import { cycleDayPlan, type PlanIds, plannedConflicts } from './plan.ts';
import { plannedTags } from './tags.ts';

/*
 * The planned data of every phase in one place for the fixture API (ADR 0008):
 * phase D (`./plan.ts`, `./cycle.ts`, task 050); the seed Tags of `./tags.ts`
 * (task 046) for the phases that read them. Phase E is built (task 076): its
 * Statistics and Final column kinds come with the recordings.
 * A frame gets the planned data of the phases its `phases` hold, and no other.
 */

const dayPlanPath = '/api/v1/plan';

/**
 * plannedBody adds the planned fields of the frame's phases to a recorded JSON
 * answer: phase D the design-only Day plan of frame 19 on the recorded one. The
 * planning fields of task 047 come with the recordings (task 072), and so do
 * the Recurrence of phase P (task 074) and the Final column kind of phase E
 * (task 076).
 */
export function plannedBody(phases: string[], path: string, body: unknown, ids: PlanIds): unknown {
  if (phases.includes('D') && path === dayPlanPath) {
    return cycleDayPlan(body as DayPlan, ids);
  }

  return body;
}

/**
 * plannedAnswer is the body of a planned request no Instance can record, or
 * `undefined`: phase D `getCycle` (the seed state for every frame), `listTags`
 * and the Conflicts of frame 19, which the planned Day plan page asks on every
 * frame (without D: none). No planned answer reads the query any more.
 */
export function plannedAnswer(
  phases: string[],
  method: string,
  path: string,
  _query: string,
  ids: PlanIds,
): unknown {
  if (method !== 'GET') {
    return undefined;
  }

  const d = phases.includes('D');

  if (path === '/api/v1/cycle') {
    return seedCycle;
  }

  if (d && path === '/api/v1/tags') {
    return plannedTags;
  }

  if (path === '/api/v1/plan/conflicts') {
    return d ? plannedConflicts(ids) : [];
  }

  return undefined;
}
