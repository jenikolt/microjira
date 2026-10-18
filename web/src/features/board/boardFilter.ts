import type { Card } from '../../api/gen/model';
import { addDays, deadlineState, todayLocal } from '../../lib/dates';

/** The one due filter of P-12; it lives in `?due=`. */
export type DueFilter = 'overdue' | 'today' | 'week' | 'none';

/** The four chips of the toolbar, left to right (brief 7.1). */
export const DUE_FILTERS: DueFilter[] = ['overdue', 'today', 'week', 'none'];

/** parseDue reads `?due=`; anything but the four values of P-12 is no filter. */
export function parseDue(value: string | null): DueFilter | null {
  return DUE_FILTERS.find((due) => due === value) ?? null;
}

/**
 * matchesDue is the client-side due filter of P-12 (brief 7.1). It runs on the
 * Cards the Board already has, so it never calls the server:
 *
 * - `overdue`: the Deadline has passed (P-7);
 * - `today`: the Deadline is later today;
 * - `week`: the Deadline is today or the next seven days and the Task is
 *   neither Completed nor Overdue — the Today + Soon window of P-8;
 * - `none`: the Task has no Deadline at all, in any Column.
 */
export function matchesDue(card: Card, due: DueFilter, tz: string, now: number): boolean {
  if (due === 'none') {
    return card.deadlineDate === null;
  }

  if (card.deadlineDate === null) {
    return false;
  }

  const state = deadlineState(card, tz, now);

  if (due === 'overdue') {
    return state === 'overdue';
  }

  if (due === 'today') {
    return state === 'today';
  }

  if (state === 'completed' || state === 'overdue') {
    return false;
  }

  const today = todayLocal(tz, now);

  // A local date compares as the string it is (P-7).
  return today <= card.deadlineDate && card.deadlineDate <= addDays(today, 7);
}

/** What the canvas needs while a search or a filter hides Cards (brief 7.2). */
export interface BoardFilterResult {
  /** The ids of the visible Cards. */
  visibleIds: Set<number>;
  /** The visible Cards of one Column. */
  shownByColumn: Map<number, number>;
  /** Every Card of one Column, visible or not. */
  totalByColumn: Map<number, number>;
}

export interface BoardFilterOptions {
  /** The ids the server search answered; `null` = no search, or none yet. */
  searchIds: Set<number> | null;
  /** The due chip of `?due=`; `null` = no filter. */
  due: DueFilter | null;
  /** The Owner time zone every Deadline is read in (P-7, A-9). */
  tz: string;
  /** The moment the due filter is measured at. */
  now: number;
}

/**
 * filterBoard is the whole client-side filtering of the Board (P-12): a Card is
 * visible when the server search holds its id (or no search answers yet) and the
 * due chip matches it (or no chip is checked). The counts are per Column, so a
 * header reads "shown of total" (brief 7.2) and a filtered-out Column keeps its
 * header, its count and its quick add.
 */
export function filterBoard(cards: Card[], options: BoardFilterOptions): BoardFilterResult {
  const { searchIds, due, tz, now } = options;
  const visibleIds = new Set<number>();
  const shownByColumn = new Map<number, number>();
  const totalByColumn = new Map<number, number>();

  for (const card of cards) {
    totalByColumn.set(card.columnId, (totalByColumn.get(card.columnId) ?? 0) + 1);

    // A Column with Cards always has a shown count, zero included.
    if (!shownByColumn.has(card.columnId)) {
      shownByColumn.set(card.columnId, 0);
    }

    const matched = searchIds === null || searchIds.has(card.id);

    if (!matched || (due !== null && !matchesDue(card, due, tz, now))) {
      continue;
    }

    visibleIds.add(card.id);
    shownByColumn.set(card.columnId, (shownByColumn.get(card.columnId) ?? 0) + 1);
  }

  return { visibleIds, shownByColumn, totalByColumn };
}
