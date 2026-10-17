import { Button, TextInput } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useCreateTask } from '../../api/gen/endpoints/tasks/tasks';
import { t } from '../../i18n/t';

/** How long a Title may be (P-4). */
export const TITLE_MAX_LENGTH = 200;

interface QuickAddProps {
  projectId: number;
  columnId: number;
}

/**
 * QuickAdd is the `board.addTask` button at the end of a Column (P-4, brief
 * 7.2): it opens an inline Title input; Enter creates the Task at the end of the
 * Column and keeps the input open for the next one, Esc closes it. The input
 * never goes away on a failure — the typed Title stays, with the notification of
 * the error code (D4). The Task is created with the same cache rule as every
 * other Task change (A-14.3).
 */
export function QuickAdd({ projectId, columnId }: QuickAddProps) {
  const queryClient = useQueryClient();
  const [opened, setOpened] = useState(false);
  const [title, setTitle] = useState('');

  const create = useCreateTask({
    mutation: {
      onSuccess: (task) => {
        void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(task.id) });
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(projectId) });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
      },
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      },
    },
  });

  function close() {
    setOpened(false);
    setTitle('');
  }

  /** Enter: an empty Title sends nothing, otherwise the Task goes to the end. */
  function submit() {
    const trimmed = title.trim();

    // A second Enter while the first request is in the air is ignored.
    if (trimmed === '' || create.isPending) {
      return;
    }

    create.mutate(
      { data: { projectId, columnId, title: trimmed } },
      { onSuccess: () => setTitle('') },
    );
  }

  if (!opened) {
    return (
      <Button
        variant="subtle"
        color="gray"
        size="compact-sm"
        fullWidth
        justify="flex-start"
        leftSection={<Plus size={14} />}
        vars={() => ({
          root: {
            '--button-color': 'var(--mantine-color-dimmed)',
            '--button-hover': 'var(--mj-hover)',
          },
        })}
        onClick={() => setOpened(true)}
      >
        {t('board.addTask')}
      </Button>
    );
  }

  return (
    <TextInput
      size="sm"
      placeholder={t('task.titleLabel')}
      maxLength={TITLE_MAX_LENGTH}
      value={title}
      autoFocus
      onChange={(event) => setTitle(event.currentTarget.value)}
      onKeyDown={(event) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          submit();
        }

        if (event.key === 'Escape') {
          event.preventDefault();
          close();
        }
      }}
      onBlur={() => {
        // A blur with an empty input closes it; with a Title it stays open, so a
        // click on a Card does not throw the typed text away (decision).
        if (title.trim() === '') {
          close();
        }
      }}
    />
  );
}
