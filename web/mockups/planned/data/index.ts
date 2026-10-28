import type { StatisticsPeriod } from '../api/stats.ts';
import { seedCycle } from './cycle.ts';
import {
  dayCapacitySetting,
  type PlanIds,
  planDates,
  plannedConflicts,
  plannedDayPlan,
  plannedDayRules,
  plannedDraft,
  plannedPool,
  poolColumns,
  seedToday,
} from './plan.ts';
import { plannedBody as recurrenceBody } from './recurrence.ts';
import { finalKind, plannedStatistics } from './stats.ts';
import { boardPath, plannedTags, taskPath } from './tags.ts';

/*
 * The planned data of every phase in one place for the fixture API (ADR 0008):
 * phase C1 (`./plan.ts`, task 047), phase P (`./recurrence.ts`, task 048),
 * phase C2 (`./plan.ts`) and phase E (`./stats.ts`, task 049); the seed Tags
 * of `./tags.ts` (task 046) for the phases that read them. A frame gets the
 * planned data of the phases its `phases` hold, and no other.
 */

const settingsPath = '/api/v1/settings';

/**
 * plannedBody adds the planned fields of the frame's phases to a recorded JSON
 * answer: phase C1 the Day capacity setting,
 * `isPool` on every Column and `planDate` on every Card of a Board, and
 * `planDate` on a Task; phase P the Recurrence of a Card and a Task; phase E
 * `finalKind` on every Column of a Board.
 */
export function plannedBody(phases: string[], path: string, body: unknown, _ids: PlanIds): unknown {
  const withKinds = kindBody(phases, path, body);
  const withRecurrence = recurrenceBody(phases, path, withKinds);

  if (!phases.includes('C1') || typeof withRecurrence !== 'object' || withRecurrence === null) {
    return withRecurrence;
  }

  if (path === settingsPath) {
    return { ...withRecurrence, dayCapacityMinutes: dayCapacitySetting };
  }

  if (boardPath.test(path) && 'columns' in withRecurrence && 'cards' in withRecurrence) {
    const board = withRecurrence as {
      project: { name: string };
      columns: { name: string }[];
      cards: { title: string }[];
    };
    return {
      ...board,
      columns: board.columns.map((column) => ({
        ...column,
        isPool: poolColumns.includes(`${board.project.name}/${column.name}`),
      })),
      cards: board.cards.map((card) => ({ ...card, planDate: planDates[card.title] ?? null })),
    };
  }

  if (
    taskPath.test(path) &&
    'title' in withRecurrence &&
    typeof withRecurrence.title === 'string'
  ) {
    return { ...withRecurrence, planDate: planDates[withRecurrence.title] ?? null };
  }

  return withRecurrence;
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
 * `undefined`: phase C1 `listTags` (the Day plan shows the Tags of a date),
 * `getDayPlan`, `listPoolTasks` and `listDayRules`; phase
 * C2 `buildPlanDraft`, from the `date` of the request body; phase E
 * `getStatistics` and `listTags` (the Tag series names); phase D `getCycle`
 * (the seed state for every frame), `listTags` and the Conflicts of frame 19
 * (phase C1 without D: none).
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

  const c1 = phases.includes('C1');
  const e = phases.includes('E');
  const d = phases.includes('D');

  if (path === '/api/v1/cycle') {
    return seedCycle;
  }

  if ((c1 || e || d) && path === '/api/v1/tags') {
    return plannedTags;
  }

  if (e && path === '/api/v1/statistics') {
    const weeks = Number(new URLSearchParams(query).get('weeks') ?? 8);
    return plannedStatistics((weeks === 4 || weeks === 12 ? weeks : 8) as StatisticsPeriod, ids);
  }

  if (!c1) {
    return undefined;
  }

  switch (path) {
    case '/api/v1/plan':
      return plannedDayPlan(new URLSearchParams(query).get('date') ?? seedToday, ids, d);
    case '/api/v1/plan/conflicts':
      return d ? plannedConflicts(ids) : [];
    case '/api/v1/plan/pool':
      return plannedPool(ids);
    case '/api/v1/day-rules':
      return plannedDayRules;
    default:
      return undefined;
  }
}
