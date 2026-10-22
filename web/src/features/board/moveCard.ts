import type { Board, Card, Column, Placement } from '../../api/gen/model';

/** Where a Card goes: first, last, or right after the Card `afterTaskId` (P-5). */
export interface MoveTarget {
  columnId: number;
  placement: Placement;
  afterTaskId?: number;
}

/** The two moves the Card ⋯ menu offers inside its own Column (P-5). */
export type NeighborDirection = 'up' | 'down';

/**
 * applyMove writes one move into a Board the way the server writes it (P-5,
 * P-6): the Card leaves its Column, enters the target at the placement, both
 * Columns are renumbered from 0, `taskCount` follows a Column change and
 * `completedAt` follows the Final flag of the target Column. An unknown anchor
 * answers the Board unchanged; the server's 409 `anchor_not_found` then
 * restores it anyway. `board.cards` stays ordered by Column Position, then by
 * Task Position (Board schema).
 */
export function applyMove(board: Board, taskId: number, target: MoveTarget, now: number): Board {
  const moved = board.cards.find((card) => card.id === taskId);

  if (moved === undefined) {
    return board;
  }

  const byColumn = new Map<number, Card[]>();
  for (const card of board.cards) {
    const list = byColumn.get(card.columnId);
    if (list === undefined) {
      byColumn.set(card.columnId, [card]);
    } else {
      list.push(card);
    }
  }

  const source = byColumn.get(moved.columnId) ?? [];
  const sameColumn = moved.columnId === target.columnId;
  const rest = source.filter((card) => card.id !== taskId);
  const targetCards = sameColumn ? rest : (byColumn.get(target.columnId) ?? []);

  const index = insertIndex(targetCards, target);

  if (index === null) {
    return board;
  }

  const placed: Card = {
    ...moved,
    columnId: target.columnId,
    completedAt: completedAt(board, moved, target.columnId, now),
  };
  const entering = [...targetCards.slice(0, index), placed, ...targetCards.slice(index)];

  byColumn.set(target.columnId, entering);
  if (!sameColumn) {
    byColumn.set(moved.columnId, rest);
  }

  const cards = board.columns.flatMap((column) =>
    (byColumn.get(column.id) ?? []).map((card, position) => ({ ...card, position })),
  );
  const changed = moved.columnId !== target.columnId;
  const columns = board.columns.map((column) => {
    if (!changed) {
      return column;
    }
    if (column.id === moved.columnId) {
      return { ...column, taskCount: Math.max(0, column.taskCount - 1) };
    }
    if (column.id === target.columnId) {
      return { ...column, taskCount: column.taskCount + 1 };
    }
    return column;
  });

  return { ...board, columns, cards };
}

/**
 * completedAt is the P-6 rule of a move: entering a Final column sets the
 * moment, a move between two Final columns keeps it, and leaving the Final
 * columns clears it.
 */
function completedAt(board: Board, moved: Card, columnId: number, now: number): number | null {
  const sourceFinal =
    board.columns.find((column) => column.id === moved.columnId)?.isFinal ?? false;
  const targetFinal = board.columns.find((column) => column.id === columnId)?.isFinal ?? false;

  if (targetFinal) {
    return sourceFinal ? moved.completedAt : now;
  }

  return null;
}

/** insertIndex answers the place the placement asks for, or null for an unknown anchor. */
function insertIndex(cards: Card[], target: MoveTarget): number | null {
  if (target.placement === 'start') {
    return 0;
  }

  if (target.placement === 'end') {
    return cards.length;
  }

  const anchor = cards.findIndex((card) => card.id === target.afterTaskId);

  return anchor === -1 ? null : anchor + 1;
}

/**
 * neighborMove is the up and the down item of the Card ⋯ menu (P-5, brief 9.3):
 * the move that puts the Card one place up or down inside its own Column, or
 * null at the top and the bottom of it.
 */
export function neighborMove(
  columnCardIds: number[],
  taskId: number,
  columnId: number,
  direction: NeighborDirection,
): MoveTarget | null {
  const index = columnCardIds.indexOf(taskId);

  if (index === -1) {
    return null;
  }

  if (direction === 'up') {
    if (index === 0) {
      return null;
    }
    if (index === 1) {
      return { columnId, placement: 'start' };
    }
    return { columnId, placement: 'after', afterTaskId: columnCardIds[index - 2] };
  }

  if (index === columnCardIds.length - 1) {
    return null;
  }

  return { columnId, placement: 'after', afterTaskId: columnCardIds[index + 1] };
}

/**
 * dropTarget turns the order of a Column after a drop into the move the API
 * takes (P-5): first place is `start`, every other place is `after` the Card
 * above it. `order` holds the Card ids of the target Column, `taskId` included.
 */
export function dropTarget(order: number[], taskId: number, columnId: number): MoveTarget {
  const index = order.indexOf(taskId);

  if (index <= 0) {
    return { columnId, placement: 'start' };
  }

  return { columnId, placement: 'after', afterTaskId: order[index - 1] };
}

/**
 * previewOrder is the Board the canvas draws while a Card is in the air (P-5,
 * brief 7.3): the Card leaves its Column and enters `columnId` at `index`. Its
 * own `columnId` follows the move, because the canvas draws each Card under the
 * Column of its `columnId`; a stale one would leave the Card in its old Column.
 * A target Column with no other Card gets its Card array here, or the Card
 * would be lost: the only Card of a Column and a drag over an empty Column.
 */
export function previewOrder(
  cards: Card[],
  cardId: number,
  columnId: number,
  index: number,
  columns: Column[],
): Card[] {
  const moved = cards.find((card) => card.id === cardId);

  if (moved === undefined) {
    return cards;
  }

  const byColumn = groupCards(cards.filter((card) => card.id !== cardId));
  const list = byColumn.get(columnId) ?? [];

  byColumn.set(columnId, list);
  list.splice(Math.min(Math.max(index, 0), list.length), 0, { ...moved, columnId });

  return flatten(byColumn, columns);
}

/**
 * dropMove is the move of a finished Card drag (P-5, A-14.8): the order of the
 * target Column comes from the Board the canvas drew while the Card was in the
 * air (`final`), so the Card lands where its placeholder stood. `null` answers
 * a Card that is gone and a drop that keeps both the Column and the index,
 * which sends no request (P-5).
 */
export function dropMove(
  board: Card[],
  final: Card[],
  taskId: number,
  columnId: number,
): MoveTarget | null {
  const order = final.filter((card) => card.columnId === columnId).map((card) => card.id);
  const index = order.indexOf(taskId);
  const moved = board.find((card) => card.id === taskId);

  if (moved === undefined || index === -1) {
    return null;
  }

  const before = board.filter((card) => card.columnId === moved.columnId).map((card) => card.id);

  if (columnId === moved.columnId && index === before.indexOf(taskId)) {
    return null;
  }

  return dropTarget(order, taskId, columnId);
}

/** groupCards groups the Cards of the Board by Column and keeps the API order. */
export function groupCards(cards: Card[]): Map<number, Card[]> {
  const byColumn = new Map<number, Card[]>();

  for (const card of cards) {
    const list = byColumn.get(card.columnId);

    if (list === undefined) {
      byColumn.set(card.columnId, [card]);
    } else {
      list.push(card);
    }
  }

  return byColumn;
}

/** flatten puts the Columns in Board order, each with its own Cards in order. */
function flatten(byColumn: Map<number, Card[]>, columns: Column[]): Card[] {
  return columns.flatMap((column) => byColumn.get(column.id) ?? []);
}
