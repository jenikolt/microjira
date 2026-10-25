import type { Recurrence } from '../api/recurrence.ts';
import { boardPath, taskPath } from './tags.ts';

/*
 * The planned data of phase P (ADR 0008, task 048): seed.md "Tasks (phases B,
 * C1, P)", the Recurrence column, as the server will send it once phase P is
 * built. The fixture API adds it to the recorded answers of a frame whose
 * `phases` hold `P` (`plannedBody`).
 */

/** The Recurrence of each Task, by Title; a Task not listed has none. */
const recurrences: Record<string, Recurrence> = {
  'Оплатить коммунальные услуги': { kind: 'monthly', weekdays: [], intervalDays: null },
};

/**
 * plannedBody adds the phase P fields to a recorded JSON answer:
 * `hasRecurrence` on every Card of a Board (block P/3) and `recurrence` on a
 * Task (block P/2). Other answers stay as recorded.
 */
export function plannedBody(phases: string[], path: string, body: unknown): unknown {
  if (!phases.includes('P') || typeof body !== 'object' || body === null) {
    return body;
  }

  if (boardPath.test(path) && 'cards' in body && Array.isArray(body.cards)) {
    return {
      ...body,
      cards: body.cards.map((card: { title: string }) => ({
        ...card,
        hasRecurrence: card.title in recurrences,
      })),
    };
  }

  if (taskPath.test(path) && 'title' in body && typeof body.title === 'string') {
    return { ...body, recurrence: recurrences[body.title] ?? null };
  }

  return body;
}
