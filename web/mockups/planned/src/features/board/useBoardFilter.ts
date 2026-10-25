import {
  type BoardFilter as ProductBoardFilter,
  useBoardFilter as useProductBoardFilter,
} from '@product/features/board/useBoardFilter';
import { useCallback } from 'react';
import { useSearchParams } from 'react-router';
import { parseTag } from './boardFilter';

/*
 * The planned Board filter state (ADR 0008): the product hook of `web/src`
 * plus the phase B Tag filter of P-12 (task 046) in `?tag=<id>`.
 */

export { QUERY_MAX_LENGTH } from '@product/features/board/useBoardFilter';

export interface BoardFilter extends ProductBoardFilter {
  /** Phase B: the Tag of `?tag=`, or null while no Tag is chosen. */
  tagId: number | null;
  /** setTag writes or deletes `?tag=`, keeping every other parameter. */
  setTag: (value: number | null) => void;
}

/**
 * useBoardFilter is the product hook with `?tag=`: the Tag filter narrows the
 * Board like a due chip, so it counts for `filterActive` (P-5, P-12).
 */
export function useBoardFilter(projectId: number): BoardFilter {
  const filter = useProductBoardFilter(projectId);
  const [searchParams, setSearchParams] = useSearchParams();
  const tagId = parseTag(searchParams.get('tag'));

  const setTag = useCallback(
    (value: number | null) => {
      setSearchParams(
        (prev) => {
          if (value === null) {
            prev.delete('tag');
          } else {
            prev.set('tag', String(value));
          }

          return prev;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  return { ...filter, tagId, setTag, filterActive: filter.filterActive || tagId !== null };
}
