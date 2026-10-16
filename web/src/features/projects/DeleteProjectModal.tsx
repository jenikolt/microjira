import { Button, Group, Modal, Stack, Text, TextInput } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useDeleteProject,
} from '../../api/gen/endpoints/projects/projects';
import type { Project } from '../../api/gen/model';
import { t } from '../../i18n/t';

interface DeleteProjectModalProps {
  opened: boolean;
  onClose: () => void;
  project: Project;
}

/**
 * DeleteProjectModal is the confirm dialog of P-2 (brief 9.7): the Project and
 * everything under it go for good, so the Owner has to type its name first.
 */
export function DeleteProjectModal({ opened, onClose, project }: DeleteProjectModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} size="sm" title={t('projects.deleteTitle')}>
      <DeleteProjectForm key={project.id} project={project} onClose={onClose} />
    </Modal>
  );
}

interface DeleteProjectFormProps {
  project: Project;
  onClose: () => void;
}

/** The body of DeleteProjectModal: the text, the typed name and the two buttons. */
function DeleteProjectForm({ project, onClose }: DeleteProjectFormProps) {
  const [typed, setTyped] = useState('');

  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { pathname } = useLocation();

  const remove = useDeleteProject();

  async function confirm() {
    try {
      await remove.mutateAsync({ projectId: project.id });
    } catch (failure) {
      notifications.show({ color: 'red', message: errorMessage(failure) });

      return;
    }

    // The Project and its Board are gone; the sidebar and the Agenda refetch
    // without them (A-14.3).
    queryClient.removeQueries({ queryKey: getGetProjectQueryKey(project.id) });
    queryClient.removeQueries({ queryKey: getGetBoardQueryKey(project.id) });

    await queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
    void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });

    onClose();

    if (pathname.startsWith(`/projects/${project.id}`)) {
      void navigate('/');
    }
  }

  return (
    <Stack gap={12}>
      <Text size="sm">{t('projects.deleteText')}</Text>
      <TextInput
        label={t('projects.deleteConfirmLabel')}
        placeholder={project.name}
        value={typed}
        onChange={(event) => setTyped(event.currentTarget.value)}
      />
      <Group justify="flex-end" gap={8}>
        <Button variant="default" onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button
          color="red"
          loading={remove.isPending}
          disabled={typed.trim() !== project.name}
          onClick={() => void confirm()}
        >
          {t('common.delete')}
        </Button>
      </Group>
    </Stack>
  );
}
