import type { DayPlan } from '@product/api/gen/model';
import type { StatisticsPeriod } from '../api/stats.ts';
import { seedCycle } from './cycle.ts';
import { cycleDayPlan, type PlanIds, plannedConflicts, plannedDraft } from './plan.ts';
import { plannedBody as recurrenceBody } from './recurrence.ts';
import { finalKind, plannedStatistics } from './stats.ts';
import { boardPath, plannedTags } from './tags.ts';

/*
 * The planned data of every phase in one place for the fixture API (ADR 0008):
 * phase P (`./recurrence.ts`, task 048), phase C2 (`./plan.ts`) and phase E
 * (`./stats.ts`, task 049), phase D (`./plan.ts`, `./cycle.ts`, task 050); the seed Tags
 * of `./tags.ts` (task 046) for the phases that read them. A frame gets the
 * planned data of the phases its `phases` hold, and no other.
 */

const dayPlanPath = '/api/v1/plan';

/**
 * plannedBody adds the planned fields of the frame's phases to a recorded JSON
 * answer: phase P the Recurrence of a Card and a Task; phase E `finalKind` on
 * every Column of a Board; phase D the design-only Day plan of frame 19 on the
 * recorded one. The planning fields of task 047 come with the recordings
 * (task 072).
 */
export function plannedBody(phases: string[], path: string, body: unknown, ids: PlanIds): unknown {
  if (phases.includes('D') && path === dayPlanPath) {
    return cycleDayPlan(body as DayPlan, ids);
  }

  const withKinds = kindBody(phases, path, body);
  return recurrenceBody(phases, path, withKinds);
}

/** Phase E (block E/2): the kind of each Final column of a recorded Board, `null` elsewhere. */
function kindBody(phases: string[], path: string, body: unknown): unknown {
  if (!phases.includes('E') || !boardPath.test(path) || typeof body !== 'object' || body === null) {
    return body;
  }
  if (!('columns' in body) || !('project' in body)) {
    return body;
  }
  const board = body as {
    project: { name: string };
    columns: { name: string; isFinal: boolean }[];
  };
  return {
    ...board,
    columns: board.columns.map((column) => ({
      ...column,
      finalKind: finalKind(board.project.name, column),
    })),
  };
}

/**
 * plannedAnswer is the body of a planned request no Instance can record, or
 * `undefined`: phase C2 `buildPlanDraft`, from the `date` of the request
 * body; phase E `getStatistics` and `listTags` (the Tag series names); phase
 * D `getCycle` (the seed state for every frame), `listTags` and the Conflicts
 * of frame 19, which the planned Day plan page asks on every frame (without
 * D: none).
 */
export function plannedAnswer(
  phases: string[],
  method: string,
  path: string,
  query: string,
  ids: PlanIds,
  body?: unknown,
): unknown {
  if (method === 'POST' && path === '/api/v1/plan/drafts' && phases.includes('C2')) {
    const date = (body as { date?: unknown } | undefined)?.date;
    return typeof date === 'string' ? plannedDraft(date, ids) : undefined;
  }

  if (method !== 'GET') {
    return undefined;
  }

  const e = phases.includes('E');
  const d = phases.includes('D');

  if (path === '/api/v1/cycle') {
    return seedCycle;
  }

  if ((e || d) && path === '/api/v1/tags') {
    return plannedTags;
  }

  if (e && path === '/api/v1/statistics') {
    const weeks = Number(new URLSearchParams(query).get('weeks') ?? 8);
    return plannedStatistics((weeks === 4 || weeks === 12 ? weeks : 8) as StatisticsPeriod, ids);
  }

  if (path === '/api/v1/plan/conflicts') {
    return d ? plannedConflicts(ids) : [];
  }

  return undefined;
}
