import { describe, expect, it } from 'vitest';
import { computeMove } from './reorder';

describe('computeMove', () => {
  it('computes placements', () => {
    const ids = [1, 2, 3];

    // A drop that changes nothing, and ids the list does not know.
    expect(computeMove(ids, 1, 1)).toBeNull();
    expect(computeMove(ids, 9, 1)).toBeNull();
    expect(computeMove(ids, 1, 9)).toBeNull();

    // The first place is `start`.
    expect(computeMove(ids, 2, 1)).toEqual({ order: [2, 1, 3], placement: 'start' });
    expect(computeMove(ids, 3, 1)).toEqual({ order: [3, 1, 2], placement: 'start' });

    // Every other place is `after` the id that now stands in front of the item.
    expect(computeMove(ids, 1, 2)).toEqual({ order: [2, 1, 3], placement: 'after', afterId: 2 });
    expect(computeMove(ids, 1, 3)).toEqual({ order: [2, 3, 1], placement: 'after', afterId: 3 });
    expect(computeMove(ids, 3, 2)).toEqual({ order: [1, 3, 2], placement: 'after', afterId: 1 });
  });

  it('keeps the given order', () => {
    const ids = [1, 2, 3];

    computeMove(ids, 3, 1);

    expect(ids).toEqual([1, 2, 3]);
  });
});
