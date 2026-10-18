import { notifications } from '@mantine/notifications';
import { type QueryClient, useQueryClient } from '@tanstack/react-query';
import { TriangleAlert } from 'lucide-react';
import { createElement } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getListArchiveInfiniteQueryKey } from '../../api/gen/endpoints/archive/archive';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { useArchiveColumn } from '../../api/gen/endpoints/columns/columns';
import {
  getGetTaskQueryKey,
  useArchiveTask,
  useRestoreTask,
} from '../../api/gen/endpoints/tasks/tasks';
import { getGetTimesheetQueryKey } from '../../api/gen/endpoints/timesheet/timesheet';
import type { Task } from '../../api/gen/model';

/**
 * invalidateArchiveViews is the cache rule of an archive, a restore or an
 * archive-all (A-14.3): the Archived Task leaves or returns to the Board, the
 * Archive list of its Project changes, the Agenda never shows an Archived Task
 * (P-8, P-13), and a Timesheet row carries `taskArchived`, so its inline edit
 * follows (P-9). The Timesheet prefix is recorded here as 022 records it: the
 * plan lists Board, archive list and agenda only.
 */
export function invalidateArchiveViews(queryClient: QueryClient, projectId: number): void {
  for (const queryKey of [
    getGetBoardQueryKey(projectId),
    getListArchiveInfiniteQueryKey(projectId),
    getGetAgendaQueryKey(),
    getGetTimesheetQueryKey(),
  ]) {
    void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
  }
}

/** The one red notification of a failed archive, restore or archive-all (A-7). */
function reportFailure(error: unknown): void {
  notifications.show({
    color: 'red',
    icon: createElement(TriangleAlert, { size: 16 }),
    message: errorMessage(error),
  });
}

/** What both Task actions do with the Task the server answered (P-13). */
function useTaskAction(write: (taskId: number) => Promise<Task>) {
  const queryClient = useQueryClient();

  return (taskId: number): void => {
    void write(taskId)
      .then((task) => {
        queryClient.setQueryData(getGetTaskQueryKey(task.id), task);
        invalidateArchiveViews(queryClient, task.projectId);
      })
      .catch(reportFailure);
  };
}

/**
 * useArchiveTaskAction archives one Completed Task (P-13): the Card or the Task
 * modal calls it, the Task leaves the Board after the refetch, and no
 * notification follows a success.
 */
export function useArchiveTaskAction(): (taskId: number) => void {
  const { mutateAsync } = useArchiveTask();

  return useTaskAction((taskId) => mutateAsync({ taskId }));
}

/** useRestoreTaskAction brings one Archived Task back to its Column (P-13). */
export function useRestoreTaskAction(): (taskId: number) => void {
  const { mutateAsync } = useRestoreTask();

  return useTaskAction((taskId) => mutateAsync({ taskId }));
}

/**
 * useArchiveColumnAction archives every non-Archived Task of a Final column
 * (P-13): the answer is the count, so the hook invalidates the views of the
 * Project it was built for.
 */
export function useArchiveColumnAction(projectId: number): (columnId: number) => void {
  const queryClient = useQueryClient();
  const { mutate } = useArchiveColumn({
    mutation: {
      onSuccess: () => invalidateArchiveViews(queryClient, projectId),
      onError: reportFailure,
    },
  });

  return (columnId: number): void => {
    mutate({ columnId });
  };
}
