import { Button, EmptyState } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { FolderPlus, Plus } from 'lucide-react';
import { t } from '../../i18n/t';
import { ProjectModal } from './ProjectModal';

/**
 * NoProjectsState is the P-2 empty state of an Instance without a Project
 * (brief 10, frame 13): the way to the first Project is the button below the
 * title. 023 reuses it inside the Agenda page.
 */
export function NoProjectsState() {
  const [opened, { open, close }] = useDisclosure(false);

  return (
    <>
      <EmptyState
        pt={{ base: 96, sm: 236 }}
        icon={<FolderPlus size={24} />}
        title={t('projects.empty')}
      >
        <Button leftSection={<Plus size={16} />} onClick={open}>
          {t('projects.createProject')}
        </Button>
      </EmptyState>
      <ProjectModal opened={opened} onClose={close} />
    </>
  );
}
