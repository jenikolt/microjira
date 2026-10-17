import { useCallback } from 'react';
import { useSearchParams } from 'react-router';

/** The route state 015 reads to tell a Card click from a direct link (P-15). */
export interface TaskModalState {
  taskModal: true;
}

/**
 * useOpenTask writes `?task=<id>` into the URL of the current page (P-15): the
 * Task modal opens over the page and Browser Back closes it, because the write
 * is a push. The other parameters of the page stay as they are. 015 renders the
 * modal from the same parameter; 014 only writes it.
 */
export function useOpenTask(): (taskId: number) => void {
  const [, setSearchParams] = useSearchParams();

  return useCallback(
    (taskId: number) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous);
          next.set('task', String(taskId));
          return next;
        },
        { state: { taskModal: true } satisfies TaskModalState },
      );
    },
    [setSearchParams],
  );
}
