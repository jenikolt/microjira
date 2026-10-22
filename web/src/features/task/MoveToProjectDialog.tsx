import { Button, Group, Modal, Select } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey, useGetBoard } from '../../api/gen/endpoints/board/board';
import {
  getListProjectsQueryKey,
  useListProjects,
} from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useMoveTaskToProject } from '../../api/gen/endpoints/tasks/tasks';
import { getGetTimesheetQueryKey } from '../../api/gen/endpoints/timesheet/timesheet';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useModalPresence } from '../../theme/motion';
import { defaultTargetColumnId, otherProjects } from './moveToProjectDefaults';

export interface MoveToProjectDialogProps {
  taskId: number;
  /** The Project the Task is in now; it is never a choice (P-14). */
  projectId: number;
  /** True when the Task is Completed, so the target prefers a Final column (P-14). */
  completed: boolean;
  onClose: () => void;
  /** The Task the move answered, so the caller can show it or write its cache. */
  onMoved?: (task: Task) => void;
}

/**
 * MoveToProjectDialog is the `task.moveToProjectTitle` dialog of P-14 and brief
 * 9.9: `task.project` of the other Projects and `task.column` of the target
 * Board. The Column default is `defaultTargetColumnId` and it follows the chosen
 * Project. `common.cancel` closes; the submit posts `moveTaskToProject` with
 * `{ taskId, data: { projectId, columnId } }`.
 *
 * The callers mount the dialog only while it is open, so no hidden instance runs
 * the two queries. On success the Task of the answer goes into its cache, the
 * Task change invalidates the Board of the old and the new Project, the Agenda,
 * the Project list and the whole Timesheet (P-9 rows show the Project of their
 * Task; A-14.3), and the dialog closes. A failure shows the `errors.<code>`
 * notification and keeps the dialog open; a 404 or a 409 also refetches the Task
 * and the Board the Owner is looking at, because the two of them are stale then.
 */
export function MoveToProjectDialog({
  taskId,
  projectId,
  completed,
  onClose,
  onMoved,
}: MoveToProjectDialogProps) {
  const queryClient = useQueryClient();
  const projects = useListProjects();
  const list = otherProjects(projects.data ?? [], projectId);
  const [targetProjectId, setTargetProjectId] = useState<number | null>(list[0]?.id ?? null);
  const [targetColumnId, setTargetColumnId] = useState<number | null>(null);
  const board = useGetBoard(targetProjectId ?? 0, {
    query: { enabled: targetProjectId !== null },
  });
  const columns = board.data?.columns ?? [];

  // The default of the Project field is its first entry (brief 9.9).
  useEffect(() => {
    if (targetProjectId === null && list.length > 0) {
      setTargetProjectId(list[0].id);
    }
  }, [list, targetProjectId]);

  // The Column field follows the target Board, so a changed Project gets its
  // own default (P-14). A Column the new Board does not hold is replaced.
  useEffect(() => {
    if (columns.length === 0) {
      return;
    }

    if (!columns.some((column) => column.id === targetColumnId)) {
      setTargetColumnId(defaultTargetColumnId(columns, completed));
    }
  }, [columns, completed, targetColumnId]);

  const move = useMoveTaskToProject({
    mutation: {
      onSuccess: (task) => {
        queryClient.setQueryData(getGetTaskQueryKey(task.id), task);

        for (const queryKey of [
          getGetBoardQueryKey(projectId),
          getGetBoardQueryKey(task.projectId),
          getGetAgendaQueryKey(),
          getListProjectsQueryKey(),
          getGetTimesheetQueryKey(),
        ]) {
          void queryClient.invalidateQueries({ queryKey });
        }

        onClose();
        onMoved?.(task);
      },
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });

        // The Task or its Board is not what the request saw (A-7): the two are
        // refetched, so the Owner works from the state the server holds.
        if (error instanceof ApiError && (error.status === 404 || error.status === 409)) {
          void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(taskId) });
          void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(projectId) });
        }
      },
    },
  });

  // Brief §16 (041): the dialog runs the Modal open and close paths; a done
  // move leaves at once.
  const presence = useModalPresence(onClose);
  const canMove = targetProjectId !== null && targetColumnId !== null && !move.isPending;

  function submit(): void {
    if (!canMove) {
      return;
    }

    move.mutate({
      taskId,
      data: { projectId: targetProjectId as number, columnId: targetColumnId as number },
    });
  }

  return (
    <Modal
      opened={presence.opened}
      onClose={presence.close}
      onExitTransitionEnd={presence.onExitTransitionEnd}
      size="md"
      title={t('task.moveToProjectTitle')}
    >
      <form
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <Select
          label={t('task.project')}
          data={list.map((project) => ({ value: String(project.id), label: project.name }))}
          value={targetProjectId === null ? null : String(targetProjectId)}
          allowDeselect={false}
          onChange={(value) => {
            // A new Project brings its own Column default (P-14).
            setTargetProjectId(value === null ? null : Number(value));
            setTargetColumnId(null);
          }}
        />
        <Select
          mt={12}
          label={t('task.column')}
          data={columns.map((column) => ({ value: String(column.id), label: column.name }))}
          value={targetColumnId === null ? null : String(targetColumnId)}
          allowDeselect={false}
          disabled={targetProjectId === null || board.isLoading}
          onChange={(value) => setTargetColumnId(value === null ? null : Number(value))}
        />
        <Group justify="flex-end" gap={8} mt={16}>
          <Button variant="default" onClick={presence.close}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" disabled={!canMove} loading={move.isPending}>
            {t('card.move')}
          </Button>
        </Group>
      </form>
    </Modal>
  );
}
