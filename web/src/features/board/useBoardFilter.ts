import { useDebouncedValue } from '@mantine/hooks';
import { keepPreviousData } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useSearchParams } from 'react-router';
import { useSearchTasks } from '../../api/gen/endpoints/board/board';
import { type DueFilter, parseDue, parseTag } from './boardFilter';

/** The contract limit of `q` (P-12, api/openapi.yaml). */
export const QUERY_MAX_LENGTH = 200;

/** The pause before a typed query reaches the URL and the server (P-12). */
const QUERY_DEBOUNCE_MS = 300;

export interface BoardFilter {
  /** The text of the header search field. */
  inputValue: string;
  /** setInputValue writes the field; the debounced value goes to `?q=`. */
  setInputValue: (value: string) => void;
  /** clearSearch empties the field and drops `?q=` at once. */
  clearSearch: () => void;
  /** The applied query of `?q=`, cut to the contract limit. */
  q: string;
  /** The due chip of `?due=`, or null while no chip is checked. */
  due: DueFilter | null;
  /** setDue writes or deletes `?due=`, keeping every other parameter. */
  setDue: (value: DueFilter | null) => void;
  /** The Tag of `?tag=`, or null while no Tag is chosen. */
  tagId: number | null;
  /** setTag writes or deletes `?tag=`, keeping every other parameter. */
  setTag: (value: number | null) => void;
  /** True while a search, a due chip or the Tag filter narrows the Board (P-5, P-12). */
  filterActive: boolean;
  /** The ids the server search answered; null = no search, no answer yet, error. */
  searchIds: Set<number> | null;
  /** The failure of the last search, or null. */
  searchError: unknown;
  /** refetchSearch re-runs the search of the current `q`; a no-op without one. */
  refetchSearch: () => void;
}

/**
 * useBoardFilter owns the Board search and filter state of P-12 in the URL:
 * `?q=` (server search, debounced), `?due=` (client due chip) and `?tag=`
 * (client Tag filter; it narrows the Board like a due chip). Every write
 * replaces the current history entry, so Back still closes the Task modal first
 * (P-15), and keeps the other parameters — `task` included.
 *
 * The search always answers ids; the Board hides the other Cards. Until the
 * first answer arrives `searchIds` is null, so no Card flashes away, and a
 * later answer keeps the previous ids while the next one loads.
 */
export function useBoardFilter(projectId: number): BoardFilter {
  const [searchParams, setSearchParams] = useSearchParams();
  const q = (searchParams.get('q') ?? '').slice(0, QUERY_MAX_LENGTH);
  const due = parseDue(searchParams.get('due'));
  const tagId = parseTag(searchParams.get('tag'));

  // The field follows `?q=`, and follows the new URL when another Board opens:
  // a Project is another search (P-2). Typing never overwrites the field from
  // the URL, so the debounce below is what writes it back.
  const [input, setInput] = useState({ projectId, value: q });

  if (input.projectId !== projectId) {
    setInput({ projectId, value: q });
  }

  const inputValue = input.value;
  const [debounced] = useDebouncedValue(inputValue, QUERY_DEBOUNCE_MS);

  useEffect(() => {
    const trimmed = debounced.trim().slice(0, QUERY_MAX_LENGTH);

    if (trimmed === q) {
      return;
    }

    setSearchParams(
      (prev) => {
        if (trimmed === '') {
          prev.delete('q');
        } else {
          prev.set('q', trimmed);
        }

        return prev;
      },
      { replace: true },
    );
  }, [debounced, q, setSearchParams]);

  const setInputValue = useCallback((value: string) => {
    setInput((prev) => ({ ...prev, value }));
  }, []);

  const clearSearch = useCallback(() => {
    setInput((prev) => ({ ...prev, value: '' }));
    setSearchParams(
      (prev) => {
        prev.delete('q');

        return prev;
      },
      { replace: true },
    );
  }, [setSearchParams]);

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

  const search = useSearchTasks(
    projectId,
    { q },
    { query: { enabled: q !== '', placeholderData: keepPreviousData } },
  );

  const searchIds = useMemo(() => {
    if (q === '' || search.error !== null || search.data === undefined) {
      return null;
    }

    return new Set(search.data.taskIds);
  }, [q, search.error, search.data]);

  // The latest search, read without a dependency: the refetch of the hook is
  // stable, so the Board effect that calls it runs on a Board change alone.
  const latest = useRef({ q, refetch: search.refetch });
  latest.current = { q, refetch: search.refetch };

  const refetchSearch = useCallback(() => {
    if (latest.current.q === '') {
      return;
    }

    void latest.current.refetch();
  }, []);

  return {
    inputValue,
    setInputValue,
    clearSearch,
    q,
    due,
    setDue,
    tagId,
    setTag,
    filterActive: q !== '' || due !== null || tagId !== null,
    searchIds,
    searchError: search.error,
    refetchSearch,
  };
}
