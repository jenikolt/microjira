import { ActionIcon, Burger, Button, Group } from '@mantine/core';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { NewTaskModal } from '../../features/task/NewTaskModal';
import { t } from '../../i18n/t';
import { useHotkey } from '../../lib/hotkeys';
import { MOBILE_QUERY, useIsMobile } from '../../lib/useIsMobile';
import { HeaderActionsSlot, HeaderTitleSlot } from './HeaderTitle';
import { ThemeControl } from './ThemeControl';

// 030 moved the constant into `lib/useIsMobile.ts`, where the mobile layout of
// the Board reads it too; it is re-exported so 003's imports keep working.
export { MOBILE_QUERY };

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
  const isMobile = useIsMobile();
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
        {/* brief 6.2: below 48em the new-Task button is a filled ActionIcon;
            014's dialog and the `N` key stay the same on both widths. */}
        {isMobile ? (
          <ActionIcon
            variant="filled"
            size={28}
            aria-label={t('task.newTask')}
            disabled={!hasProjects}
            onClick={() => setNewTaskOpened(true)}
          >
            <Plus size={16} />
          </ActionIcon>
        ) : (
          <Button
            leftSection={<Plus size={16} />}
            disabled={!hasProjects}
            onClick={() => setNewTaskOpened(true)}
          >
            {t('task.newTask')}
          </Button>
        )}
        {isMobile ? null : <ThemeControl />}
      </Group>
      {/* The dialog is mounted only while it is open: a closed one would read the
          Projects and the Board of a Project on every route. */}
      {newTaskOpened ? <NewTaskModal opened onClose={() => setNewTaskOpened(false)} /> : null}
    </Group>
  );
}
