import {
  type BoardFilterResult,
  type BoardFilterOptions as ProductBoardFilterOptions,
  filterBoard as productFilterBoard,
} from '@product/features/board/boardFilter';
import type { PlannedCard } from '../../../api/tags';

/*
 * The planned Board filter (ADR 0008): the product filter of `web/src` plus
 * the phase B Tag filter of P-12 (task 046): one Tag at a time, combinable
 * with one due chip; a Card matches when it has that Tag.
 */

export * from '@product/features/board/boardFilter';

export interface BoardFilterOptions extends ProductBoardFilterOptions {
  /** Phase B: the Tag of `?tag=`; `null` = no Tag filter. */
  tagId?: number | null;
}

/** parseTag reads `?tag=`: a positive whole id, else no Tag filter. */
export function parseTag(value: string | null): number | null {
  const id = Number(value);

  return value !== null && Number.isInteger(id) && id > 0 ? id : null;
}

/**
 * filterBoard is the product filter with the Tag filter of phase B: a Card
 * without the Tag counts in its Column total but is not visible.
 */
export function filterBoard(cards: PlannedCard[], options: BoardFilterOptions): BoardFilterResult {
  const result = productFilterBoard(cards, options);
  const { tagId = null } = options;

  if (tagId === null) {
    return result;
  }

  for (const card of cards) {
    if (result.visibleIds.has(card.id) && !(card.tagIds ?? []).includes(tagId)) {
      result.visibleIds.delete(card.id);
      result.shownByColumn.set(card.columnId, (result.shownByColumn.get(card.columnId) ?? 1) - 1);
    }
  }

  return result;
}
