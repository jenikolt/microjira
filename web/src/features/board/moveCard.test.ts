import { describe, expect, it } from 'vitest';
import type { Board, Card, Column } from '../../api/gen/model';
import { applyMove, dropTarget, neighborMove } from './moveCard';

/** The moment a move into a Final column stamps into `completedAt`. */
const NOW = 1791964800000;

function column(id: number, name: string, position: number, isFinal: boolean): Column {
  return {
    id,
    projectId: 1,
    name,
    isFinal,
    position,
    taskCount: 0,
    archivedCount: 0,
    isPool: false,
    finalKind: isFinal ? 'completion' : null,
  };
}

function card(id: number, columnId: number, position: number, completedAt: number | null = null) {
  return {
    id,
    projectId: 1,
    columnId,
    position,
    title: `Task ${id}`,
    deadlineDate: null,
    deadlineTime: null,
    deadlineAt: null,
    estimateMinutes: null,
    spentMinutes: 0,
    checklistTotal: 0,
    checklistDone: 0,
    attachmentCount: 0,
    timeEntryCount: 0,
    muted: false,
    completedAt,
    version: 1,
    tagIds: [],
    effectiveImportance: 'normal' as const,
    planDate: null,
    hasRecurrence: false,
  };
}

/** A Board with three Columns: the last one is Final (P-6). */
function board(): Board {
  return {
    project: {
      id: 1,
      name: 'Home',
      description: '',
      color: 'teal',
      position: 0,
      overdueCount: 0,
      createdAt: 1,
      updatedAt: 1,
    },
    columns: [
      { ...column(11, 'Todo', 0, false), taskCount: 3 },
      { ...column(12, 'Doing', 1, false), taskCount: 1 },
      { ...column(13, 'Done', 2, true), taskCount: 1 },
    ],
    cards: [card(1, 11, 0), card(2, 11, 1), card(3, 11, 2), card(4, 12, 0), card(5, 13, 0, 1000)],
  };
}

/** The Card ids of one Column in Board order. */
function ids(moved: Board, columnId: number): number[] {
  return moved.cards.filter((item) => item.columnId === columnId).map((item) => item.id);
}

/** The Positions of one Column's Cards, renumbered from 0. */
function positions(moved: Board, columnId: number): number[] {
  return moved.cards.filter((item) => item.columnId === columnId).map((item) => item.position);
}

/** The Card with `id`, which the tests read after a move. */
function find(moved: Board, id: number): Card {
  return moved.cards.find((item) => item.id === id) as Card;
}

/** The Card counts of the Columns in Board order. */
function counts(moved: Board): number[] {
  return moved.columns.map((item) => item.taskCount);
}

describe('applyMove', () => {
  it('reorders and renumbers within one Column', () => {
    const moved = applyMove(board(), 1, { columnId: 11, placement: 'after', afterTaskId: 3 }, NOW);

    expect(ids(moved, 11)).toEqual([2, 3, 1]);
    expect(positions(moved, 11)).toEqual([0, 1, 2]);
    expect(ids(moved, 12)).toEqual([4]);
    expect(counts(moved)).toEqual([3, 1, 1]);
    expect(find(moved, 1).completedAt).toBeNull();
  });

  it('moves to the start of another Column and counts both Columns', () => {
    const moved = applyMove(board(), 2, { columnId: 12, placement: 'start' }, NOW);

    expect(ids(moved, 12)).toEqual([2, 4]);
    expect(positions(moved, 12)).toEqual([0, 1]);
    expect(ids(moved, 11)).toEqual([1, 3]);
    expect(positions(moved, 11)).toEqual([0, 1]);
    expect(counts(moved)).toEqual([2, 2, 1]);
  });

  it('moves to the end of another Column', () => {
    const moved = applyMove(board(), 1, { columnId: 12, placement: 'end' }, NOW);

    expect(ids(moved, 12)).toEqual([4, 1]);
    expect(counts(moved)).toEqual([2, 2, 1]);
  });

  it('sets completedAt on the way into a Final column (P-6)', () => {
    const moved = applyMove(board(), 3, { columnId: 13, placement: 'end' }, NOW);

    expect(find(moved, 3).completedAt).toBe(NOW);
    expect(find(moved, 5).completedAt).toBe(1000);
    expect(ids(moved, 13)).toEqual([5, 3]);
    expect(ids(moved, 11)).toEqual([1, 2]);
    expect(counts(moved)).toEqual([2, 1, 2]);
  });

  it('keeps completedAt between two Final columns', () => {
    const twoFinals: Board = {
      ...board(),
      columns: [...board().columns, { ...column(14, 'Cancelled', 3, true), taskCount: 0 }],
    };
    const moved = applyMove(twoFinals, 5, { columnId: 14, placement: 'start' }, NOW);

    expect(find(moved, 5).completedAt).toBe(1000);
    expect(counts(moved)).toEqual([3, 1, 0, 1]);
  });

  it('clears completedAt on the way out of the Final columns', () => {
    const moved = applyMove(board(), 5, { columnId: 11, placement: 'start' }, NOW);

    expect(find(moved, 5).completedAt).toBeNull();
    expect(ids(moved, 11)).toEqual([5, 1, 2, 3]);
    expect(counts(moved)).toEqual([4, 1, 0]);
  });

  it('returns the Board unchanged for an unknown anchor', () => {
    const unchanged = board();
    const moved = applyMove(
      unchanged,
      1,
      { columnId: 11, placement: 'after', afterTaskId: 99 },
      NOW,
    );

    expect(moved).toBe(unchanged);
  });

  it('returns the Board unchanged for an unknown Card', () => {
    const unchanged = board();

    expect(applyMove(unchanged, 99, { columnId: 12, placement: 'end' }, NOW)).toBe(unchanged);
  });

  it('keeps cards ordered by Column Position, then Task Position', () => {
    const moved = applyMove(board(), 1, { columnId: 12, placement: 'end' }, NOW);

    expect(moved.cards.map((item) => `${item.columnId}:${item.position}:${item.id}`)).toEqual([
      '11:0:2',
      '11:1:3',
      '12:0:4',
      '12:1:1',
      '13:0:5',
    ]);
  });
});

describe('neighborMove', () => {
  const order = [1, 2, 3];

  it('gives start for the second Card (up)', () => {
    expect(neighborMove(order, 2, 11, 'up')).toEqual({ columnId: 11, placement: 'start' });
  });

  it('gives after the Card two places up', () => {
    expect(neighborMove(order, 3, 11, 'up')).toEqual({
      columnId: 11,
      placement: 'after',
      afterTaskId: 1,
    });
  });

  it('gives after the Card below (down)', () => {
    expect(neighborMove(order, 1, 11, 'down')).toEqual({
      columnId: 11,
      placement: 'after',
      afterTaskId: 2,
    });
  });

  it('gives null at the top and at the bottom of the Column', () => {
    expect(neighborMove(order, 1, 11, 'up')).toBeNull();
    expect(neighborMove(order, 3, 11, 'down')).toBeNull();
  });

  it('gives null for a Card of another Column', () => {
    expect(neighborMove(order, 99, 11, 'up')).toBeNull();
  });
});

describe('dropTarget', () => {
  it('gives start for the first place', () => {
    expect(dropTarget([3, 1, 2], 3, 11)).toEqual({ columnId: 11, placement: 'start' });
  });

  it('gives after the Card above for every other place', () => {
    expect(dropTarget([3, 1, 2], 1, 11)).toEqual({
      columnId: 11,
      placement: 'after',
      afterTaskId: 3,
    });
  });

  it('gives after the last Card for the last place', () => {
    expect(dropTarget([3, 1, 2], 2, 11)).toEqual({
      columnId: 11,
      placement: 'after',
      afterTaskId: 1,
    });
  });

  it('gives start for a Card that is not in the order', () => {
    expect(dropTarget([3, 1, 2], 99, 12)).toEqual({ columnId: 12, placement: 'start' });
  });
});
