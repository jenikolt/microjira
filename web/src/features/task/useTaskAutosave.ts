import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { TriangleAlert } from 'lucide-react';
import { createElement, useEffect, useReducer, useRef, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, updateTask } from '../../api/gen/endpoints/tasks/tasks';
import type { Task, TaskPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { invalidatePlanQueries } from '../plan/planCache';

/** The fields a field of the Task modal may change; the engine adds `version`. */
export type TaskFieldsPatch = Omit<TaskPatch, 'version'>;

/** The three indicator texts of P-15: `task.saving`, `task.saved`, `task.notSaved`. */
export type TaskSaveStatus = 'saved' | 'saving' | 'error';

/**
 * The four fields the engine writes into the Task cache before the answer
 * (Contracts → `useTaskAutosave`). `title` and `description` are never written
 * early: their fields keep the draft of the Owner.
 */
const OPTIMISTIC_FIELDS: readonly (keyof TaskFieldsPatch)[] = [
  'muted',
  'deadlineDate',
  'deadlineTime',
  'estimateMinutes',
];

interface AutosaveQueue {
  /** Patches waiting for a request; later keys of the same field win. */
  pending: TaskFieldsPatch | null;
  /** The patch on the wire, so `isFieldPending` knows about it. */
  inFlight: TaskFieldsPatch | null;
  /** The failed patch of a 409 `version_conflict`, kept until it is resolved. */
  conflictPatch: TaskFieldsPatch | null;
  /** The `currentVersion` of that Problem, used by `overwrite`. */
  conflictVersion: number | null;
  /** The `version` the next request must send instead of the cache value (016). */
  baseVersion: number | undefined;
  /** `runExclusive` holds the queue: new saves wait. */
  exclusive: boolean;
  /** A failure stopped the loop; `retry` or `overwrite` starts it again. */
  halted: boolean;
  waiters: (() => void)[];
}

function hasField(patch: TaskFieldsPatch | null, field: keyof TaskFieldsPatch): boolean {
  return patch !== null && Object.hasOwn(patch, field);
}

/** Later keys win; `null` of a nullable field is a value like any other. */
function mergePatch(
  first: TaskFieldsPatch | null,
  second: TaskFieldsPatch | null,
): TaskFieldsPatch | null {
  if (first === null) {
    return second;
  }
  if (second === null) {
    return first;
  }
  return { ...first, ...second };
}

/**
 * useTaskAutosave is the one save engine of the Task modal (P-15, P-4, P-7, A-7):
 * every field of the modal calls `save`, the engine merges the calls into one
 * request at a time, writes the answer into the Task cache and reports the state
 * in the header. It calls the generated `updateTask` function and writes through
 * `queryClient`, so a save that started before the modal closed still lands
 * (TanStack Query 5 drops the callbacks of `mutate()` after unmount). 016, 017
 * and 018 type their props with the exported `TaskAutosave` type.
 *
 * `runExclusive(fn)` is the way a move or a delete of an Attachment takes the
 * queue, so it never races a save. The Column move of 015 uses it; 017 uses it for
 * `deleteAttachment`; 018 calls `save` for the Estimate.
 */
export function useTaskAutosave(task: Task) {
  const queryClient = useQueryClient();
  const taskId = task.id;
  const taskKey = getGetTaskQueryKey(taskId);
  const [status, setStatus] = useState<TaskSaveStatus>('saved');
  const [conflict, setConflict] = useState(false);
  const [reloadCount, setReloadCount] = useState(0);
  // `isFieldPending` reads refs, so a queue change asks React for a render.
  const [, refresh] = useReducer((count: number) => count + 1, 0);
  const mounted = useRef(true);
  const drainPromise = useRef<Promise<void> | null>(null);
  const queue = useRef<AutosaveQueue>({
    pending: null,
    inFlight: null,
    conflictPatch: null,
    conflictVersion: null,
    baseVersion: undefined,
    exclusive: false,
    halted: false,
    waiters: [],
  });

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  /** The `version` of the request that starts now: the newest one the cache holds (A-7). */
  function cacheVersion(): number {
    return queryClient.getQueryData<Task>(taskKey)?.version ?? task.version;
  }

  /**
   * The cache rule of a Task write (A-14.3), after the answer is in the cache.
   * `cancelRefetch: false` keeps a refetch that is already on the wire: two saves
   * in a row must not cancel the Board request the first one started.
   */
  function invalidateTask(projectId: number): void {
    for (const queryKey of [
      getGetBoardQueryKey(projectId),
      getGetAgendaQueryKey(),
      getListProjectsQueryKey(),
    ]) {
      void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
    }
    // A Day plan row shows the Title, the Plan date and the Time fields of its Task.
    invalidatePlanQueries(queryClient);
  }

  /** The optimistic merge of the four fields of `OPTIMISTIC_FIELDS`. */
  function applyOptimistic(patch: TaskFieldsPatch): void {
    const early = Object.fromEntries(
      Object.entries(patch).filter(([field]) =>
        OPTIMISTIC_FIELDS.includes(field as keyof TaskFieldsPatch),
      ),
    );

    if (Object.keys(early).length === 0) {
      return;
    }

    queryClient.setQueryData<Task>(taskKey, (previous) =>
      previous === undefined
        ? previous
        : {
            ...previous,
            ...early,
            // `deadlineDate: null` clears the time too (Contracts → updateTask).
            ...(patch.deadlineDate === null ? { deadlineTime: null } : {}),
          },
    );
  }

  /** The state after a failed request: a notification and the patch kept for `retry`. */
  function handleFailure(error: unknown, failed: TaskFieldsPatch): void {
    const q = queue.current;
    void queryClient.invalidateQueries({ queryKey: taskKey }, { cancelRefetch: false });
    q.halted = true;

    if (error instanceof ApiError && error.code === 'version_conflict') {
      q.conflictPatch = mergePatch(failed, q.pending);
      q.conflictVersion = error.currentVersion ?? null;
      q.pending = null;
      q.baseVersion = undefined;
      if (mounted.current) {
        setConflict(true);
        setStatus('error');
      }
      return;
    }

    // P-15, brief 8.9: a save on a Task archived meanwhile is not applied. The
    // server answers `task_archived` before it checks `version` (block A/6).
    // The patch is dropped, the refetch above brings the Archived Task, and
    // the modal shows its read-only view without an indicator.
    if (error instanceof ApiError && error.code === 'task_archived') {
      q.pending = null;
      q.baseVersion = undefined;
      q.halted = false;
      notifications.show({
        color: 'red',
        icon: createElement(TriangleAlert, { size: 16 }),
        message: t('task.archivedMeanwhile'),
      });
      return;
    }

    q.pending = mergePatch(failed, q.pending);
    notifications.show({
      color: 'red',
      icon: createElement(TriangleAlert, { size: 16 }),
      message: errorMessage(error),
    });
    if (mounted.current) {
      setStatus('error');
    }
  }

  /** One request loop: send the pending patch, merge what arrived while it flew. */
  async function loop(): Promise<void> {
    const q = queue.current;
    if (mounted.current) {
      setStatus('saving');
    }

    try {
      while (q.pending !== null && !q.halted) {
        const patch = q.pending;
        const version = q.baseVersion ?? cacheVersion();
        q.pending = null;
        q.baseVersion = undefined;
        q.inFlight = patch;
        refresh();

        try {
          const saved = await updateTask(taskId, { ...patch, version });
          queryClient.setQueryData(taskKey, saved);
          invalidateTask(saved.projectId);
        } catch (error) {
          handleFailure(error, patch);
        } finally {
          q.inFlight = null;
          refresh();
        }
      }

      if (!q.halted && mounted.current) {
        setStatus('saved');
      }
    } finally {
      const waiters = q.waiters;
      q.waiters = [];
      for (const resolve of waiters) {
        resolve();
      }
    }
  }

  function drain(): Promise<void> {
    if (drainPromise.current !== null) {
      return drainPromise.current;
    }

    const running = loop();
    drainPromise.current = running;
    void running.finally(() => {
      drainPromise.current = null;
    });

    return running;
  }

  function save(patch: TaskFieldsPatch, opts?: { baseVersion?: number }): Promise<void> {
    const q = queue.current;
    q.pending = mergePatch(q.pending, patch);
    q.baseVersion = opts?.baseVersion ?? q.baseVersion;
    q.halted = false;
    applyOptimistic(patch);
    refresh();

    // A conflict and `runExclusive` both hold the queue: the patch waits.
    if (q.exclusive || q.conflictPatch !== null) {
      return new Promise<void>((resolve) => {
        q.waiters.push(resolve);
      });
    }

    return drain();
  }

  /** Retry resends the failed patch merged with anything pending, newest `version` (P-15). */
  function retry(): void {
    const q = queue.current;

    if (q.conflictPatch !== null || q.pending === null) {
      return;
    }

    q.halted = false;
    void drain();
  }

  /** Overwrite resends the conflict patch with the `version` of the server (P-15). */
  function overwrite(): void {
    const q = queue.current;

    if (q.conflictPatch === null) {
      return;
    }

    q.pending = mergePatch(q.conflictPatch, q.pending);
    q.baseVersion = q.conflictVersion ?? cacheVersion();
    q.conflictPatch = null;
    q.conflictVersion = null;
    q.halted = false;
    if (mounted.current) {
      setConflict(false);
    }
    refresh();
    void drain();
  }

  /** Load latest drops the conflict patch and shows the Task of the server (P-15). */
  function reloadLatest(): void {
    const q = queue.current;
    q.conflictPatch = null;
    q.conflictVersion = null;
    q.halted = false;
    if (mounted.current) {
      setConflict(false);
      setStatus('saved');
      setReloadCount((count) => count + 1);
    }
    void queryClient.refetchQueries({ queryKey: taskKey }, { cancelRefetch: false });
  }

  /**
   * runExclusive waits until nothing is in flight or pending, runs `fn` while
   * new saves wait, and resumes the queue. Errors reject the promise, so the
   * caller shows the notification (the Column move of 015, `deleteAttachment` of 017).
   */
  async function runExclusive<T>(fn: () => Promise<T>): Promise<T> {
    const q = queue.current;
    q.exclusive = true;
    if (mounted.current) {
      setStatus('saving');
    }

    try {
      while (drainPromise.current !== null) {
        await drainPromise.current;
      }
      while (q.pending !== null && !q.halted) {
        await drain();
      }
      return await fn();
    } finally {
      q.exclusive = false;

      if (q.pending === null && !q.halted && mounted.current) {
        setStatus('saved');
      } else if (q.pending !== null && !q.halted) {
        void drain();
      }
    }
  }

  /** True while `field` is pending, on the wire, or part of a conflict patch. */
  function isFieldPending(field: keyof TaskFieldsPatch): boolean {
    const q = queue.current;
    return (
      hasField(q.pending, field) || hasField(q.inFlight, field) || hasField(q.conflictPatch, field)
    );
  }

  return {
    status,
    conflict,
    reloadCount,
    save,
    retry,
    reloadLatest,
    overwrite,
    runExclusive,
    isFieldPending,
  };
}

/** What every field of the Task modal receives from `TaskModal` (016, 017, 018). */
export type TaskAutosave = ReturnType<typeof useTaskAutosave>;
