import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { TriangleAlert } from 'lucide-react';
import { createElement } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import {
  getListTimeEntriesQueryKey,
  useCreateTimeEntry,
  useDeleteTimeEntry,
  useUpdateTimeEntry,
} from '../../api/gen/endpoints/time-entries/time-entries';
import { getGetTimesheetQueryKey } from '../../api/gen/endpoints/timesheet/timesheet';
import type { TimeEntryCreate, TimeEntryPatch } from '../../api/gen/model';

export interface TimeEntryMutationsOptions {
  /** The Task the Time entry belongs to; its own cache and its Board follow it. */
  taskId: number;
  /** The Project of that Task, so the Board is invalidated (A-14.3). */
  projectId: number;
}

export interface TimeEntryMutations {
  createEntry: ReturnType<typeof useCreateTimeEntry>['mutate'];
  updateEntry: ReturnType<typeof useUpdateTimeEntry>['mutate'];
  deleteEntry: ReturnType<typeof useDeleteTimeEntry>['mutate'];
}

/**
 * useTimeEntryMutations is the one write path of a Time entry (P-9, A-14.3): the
 * create, update and delete of the generated client, each of which invalidates
 * the Task's Time entries, the Task, its Board, the Timesheet (every week, since
 * the key is a prefix) and the Agenda — the four views that show Spent time —
 * and reports a failure as a red notification with the message of its code.
 * 019 reuses the three mutations for the Timesheet page.
 *
 * The caller passes its own `onSuccess` to each `mutate` call; orval runs both.
 */
export function useTimeEntryMutations({
  taskId,
  projectId,
}: TimeEntryMutationsOptions): TimeEntryMutations {
  const queryClient = useQueryClient();

  function invalidate(): void {
    for (const queryKey of [
      getListTimeEntriesQueryKey(taskId),
      getGetTaskQueryKey(taskId),
      getGetBoardQueryKey(projectId),
      getGetTimesheetQueryKey(),
      getGetAgendaQueryKey(),
    ]) {
      void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
    }
  }

  /** The one failure reaction: the 006 message of the code, as everywhere else. */
  function onError(error: unknown): void {
    notifications.show({
      color: 'red',
      icon: createElement(TriangleAlert, { size: 16 }),
      message: errorMessage(error),
    });
  }

  const create = useCreateTimeEntry({
    mutation: { onSuccess: invalidate, onError: (error) => onError(error) },
  });
  const update = useUpdateTimeEntry({
    mutation: { onSuccess: invalidate, onError: (error) => onError(error) },
  });
  const remove = useDeleteTimeEntry({
    mutation: { onSuccess: invalidate, onError: (error) => onError(error) },
  });

  return {
    createEntry: (variables: { taskId: number; data: TimeEntryCreate }, options) =>
      create.mutate(variables, options),
    updateEntry: (variables: { entryId: number; data: TimeEntryPatch }, options) =>
      update.mutate(variables, options),
    deleteEntry: (variables: { entryId: number }, options) => remove.mutate(variables, options),
  };
}
