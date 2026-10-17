import { Burger, Button, Group } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { NewTaskModal } from '../../features/task/NewTaskModal';
import { t } from '../../i18n/t';
import { useHotkey } from '../../lib/hotkeys';
import { HeaderActionsSlot, HeaderTitleSlot } from './HeaderTitle';
import { ThemeControl } from './ThemeControl';

export const MOBILE_QUERY = '(max-width: 47.99em)';

interface AppHeaderProps {
  drawerOpened: boolean;
  onOpenDrawer: () => void;
}

/**
 * The one header row of brief §6.1 and §6.2: Burger, title slot, actions slot,
 * the `task.newTask` button, theme. The button needs at least one Project; the
 * same action sits on the `N` key (P-4, P-19), which is off while there is none.
 * 030 turns the button into an ActionIcon on mobile.
 */
export function AppHeader({ drawerOpened, onOpenDrawer }: AppHeaderProps) {
  const isMobile = useMediaQuery(MOBILE_QUERY, false, { getInitialValueInEffect: false });
  const projects = useListProjects();
  const [newTaskOpened, setNewTaskOpened] = useState(false);
  const hasProjects = (projects.data?.length ?? 0) > 0;

  useHotkey('KeyN', () => setNewTaskOpened(true), { enabled: hasProjects });

  return (
    <Group h="100%" gap={8} px={{ base: 8, sm: 16 }} wrap="nowrap">
      {isMobile ? (
        <Burger size="sm" aria-label={t('nav.menu')} opened={drawerOpened} onClick={onOpenDrawer} />
      ) : null}
      <HeaderTitleSlot />
      <Group gap={8} ml="auto" wrap="nowrap">
        <HeaderActionsSlot />
        <Button
          leftSection={<Plus size={16} />}
          disabled={!hasProjects}
          onClick={() => setNewTaskOpened(true)}
        >
          {t('task.newTask')}
        </Button>
        {isMobile ? null : <ThemeControl />}
      </Group>
      {/* The dialog is mounted only while it is open: a closed one would read the
          Projects and the Board of a Project on every route. */}
      {newTaskOpened ? <NewTaskModal opened onClose={() => setNewTaskOpened(false)} /> : null}
    </Group>
  );
}
