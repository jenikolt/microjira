import { useCallback } from 'react';
import { useSearchParams } from 'react-router';
import { type DueFilter, parseDue } from './boardFilter';

export interface BoardFilter {
  /** The due chip of `?due=`, or null while no chip is checked. */
  due: DueFilter | null;
  /** setDue writes or deletes `?due=`, keeping every other parameter. */
  setDue: (value: DueFilter | null) => void;
  /** True while a search or a due chip narrows the Board (P-5, P-12). */
  filterActive: boolean;
  /** The ids the server search answered; null = no search, or none yet. */
  searchIds: Set<number> | null;
}

/**
 * useBoardFilter owns the Board filter state of P-12 in the URL: `?due=` today,
 * `?q=` in 020 step 18. Every write replaces the current history entry, so Back
 * still closes the Task modal first (P-15), and keeps the other parameters —
 * `task` included.
 */
export function useBoardFilter(_projectId: number): BoardFilter {
  const [searchParams, setSearchParams] = useSearchParams();
  const due = parseDue(searchParams.get('due'));

  const setDue = useCallback(
    (value: DueFilter | null) => {
      setSearchParams(
        (prev) => {
          if (value === null) {
            prev.delete('due');
          } else {
            prev.set('due', value);
          }

          return prev;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  // The server search arrives in 020 step 18; until then no Card is hidden.
  const searchIds: Set<number> | null = null;

  return { due, setDue, filterActive: due !== null, searchIds };
}
