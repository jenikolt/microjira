import {
  dayCapacitySetting,
  type PlanIds,
  planDates,
  plannedDayPlan,
  plannedDayRules,
  plannedDraft,
  plannedPool,
  poolColumns,
  seedToday,
} from './plan.ts';
import { plannedBody as recurrenceBody } from './recurrence.ts';
import { boardPath, plannedTags, plannedBody as tagsBody, taskPath } from './tags.ts';

/*
 * The planned data of every phase in one place for the fixture API (ADR 0008):
 * phase B (`./tags.ts`, task 046), phase C1 (`./plan.ts`, task 047), phase P
 * (`./recurrence.ts`, task 048) and phase C2 (`./plan.ts`, task 049). A frame
 * gets the planned data of the phases its `phases` hold, and no other.
 */

const settingsPath = '/api/v1/settings';

/**
 * plannedBody adds the planned fields of the frame's phases to a recorded JSON
 * answer: phase B the Tags and Importance; phase C1 the Day capacity setting,
 * `isPool` on every Column and `planDate` on every Card of a Board, and
 * `planDate` on a Task; phase P the Recurrence of a Card and a Task.
 */
export function plannedBody(phases: string[], path: string, body: unknown, _ids: PlanIds): unknown {
  const withTags = recurrenceBody(phases, path, tagsBody(phases, path, body));

  if (!phases.includes('C1') || typeof withTags !== 'object' || withTags === null) {
    return withTags;
  }

  if (path === settingsPath) {
    return { ...withTags, dayCapacityMinutes: dayCapacitySetting };
  }

  if (boardPath.test(path) && 'columns' in withTags && 'cards' in withTags) {
    const board = withTags as {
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

  if (taskPath.test(path) && 'title' in withTags && typeof withTags.title === 'string') {
    return { ...withTags, planDate: planDates[withTags.title] ?? null };
  }

  return withTags;
}

/**
 * plannedAnswer is the body of a planned request no Instance can record, or
 * `undefined`: phase B `listTags`; phase C1 `listTags` too (the Day plan shows
 * the Tags of a date), `getDayPlan`, `listPoolTasks` and `listDayRules`; phase
 * C2 `buildPlanDraft`, from the `date` of the request body.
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
