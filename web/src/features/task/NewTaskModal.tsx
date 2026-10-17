import { Button, Group, Modal, Select, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { useMatch } from 'react-router';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey, useGetBoard } from '../../api/gen/endpoints/board/board';
import {
  getListProjectsQueryKey,
  useListProjects,
} from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useCreateTask } from '../../api/gen/endpoints/tasks/tasks';
import { t } from '../../i18n/t';
import { TITLE_MAX_LENGTH } from '../board/QuickAdd';
import { useOpenTask } from './useOpenTask';

interface NewTaskModalProps {
  opened: boolean;
  onClose: () => void;
}

/**
 * NewTaskModal is the `task.newTask` dialog of P-4 and brief 9.8:
 * `task.titleLabel`, `task.project` (the Project of the current route, else the
 * first one) and `task.column` (the first Column of the chosen Project, reset
 * when the Project changes). The Task goes to the end of that Column (P-4);
 * `common.create` stays off until a Title is typed. A created Task opens its
 * modal over the current page (P-15), and every Task change runs the cache rule
 * of A-14.3.
 */
export function NewTaskModal({ opened, onClose }: NewTaskModalProps) {
  const queryClient = useQueryClient();
  const openTask = useOpenTask();
  const route = useMatch({ path: '/projects/:projectId', end: false });
  const projects = useListProjects();
  const form = useForm({ initialValues: { title: '', projectId: '', columnId: '' } });

  const projectId = form.values.projectId === '' ? null : Number(form.values.projectId);
  const board = useGetBoard(projectId ?? 0, { query: { enabled: projectId !== null } });
  const columns = board.data?.columns ?? [];
  // The Project of the route when it is one of the Owner's Projects (9.8).
  const routeProjectId = Number(route?.params.projectId);
  const list = projects.data ?? [];

  const invalidate = (taskId: number, forProjectId: number | null) => {
    void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(taskId) });
    if (forProjectId !== null) {
      void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(forProjectId) });
    }
    void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
    void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
  };

  const create = useCreateTask({
    mutation: {
      onSuccess: (task, variables) => {
        invalidate(task.id, variables.data.projectId);
      },
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      },
    },
  });

  // The Project field starts on the Project of the route, else on the first one.
  useEffect(() => {
    if (form.values.projectId !== '' || list.length === 0) {
      return;
    }

    const current = list.find((project) => project.id === routeProjectId);

    form.setFieldValue('projectId', String(current?.id ?? list[0].id));
  }, [form, list, routeProjectId]);

  // The Column field follows the chosen Project: the first Column of its Board.
  useEffect(() => {
    if (columns.length === 0) {
      return;
    }

    if (!columns.some((column) => String(column.id) === form.values.columnId)) {
      form.setFieldValue('columnId', String(columns[0].id));
    }
  }, [columns, form]);

  const trimmed = form.values.title.trim();
  const canCreate = trimmed !== '' && form.values.columnId !== '' && projectId !== null;

  return (
    <Modal opened={opened} onClose={onClose} size="md" title={t('task.newTask')}>
      <form
        onSubmit={form.onSubmit(() => {
          if (!canCreate || create.isPending) {
            return;
          }

          create.mutate(
            {
              data: {
                projectId: projectId as number,
                columnId: Number(form.values.columnId),
                title: trimmed,
              },
            },
            {
              onSuccess: (task) => {
                onClose();
                form.reset();
                openTask(task.id);
              },
            },
          );
        })}
      >
        <TextInput
          label={t('task.titleLabel')}
          data-autofocus
          maxLength={TITLE_MAX_LENGTH}
          {...form.getInputProps('title')}
        />
        <Select
          mt={12}
          label={t('task.project')}
          data={list.map((project) => ({ value: String(project.id), label: project.name }))}
          allowDeselect={false}
          {...form.getInputProps('projectId')}
          onChange={(value) => {
            // A new Project brings its own first Column (9.8).
            form.setFieldValue('projectId', value ?? '');
            form.setFieldValue('columnId', '');
          }}
        />
        <Select
          mt={12}
          label={t('task.column')}
          data={columns.map((column) => ({ value: String(column.id), label: column.name }))}
          allowDeselect={false}
          disabled={projectId === null || board.isLoading}
          {...form.getInputProps('columnId')}
        />
        <Group justify="flex-end" gap={8} mt={16}>
          <Button variant="default" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" disabled={!canCreate} loading={create.isPending}>
            {t('common.create')}
          </Button>
        </Group>
      </form>
    </Modal>
  );
}
