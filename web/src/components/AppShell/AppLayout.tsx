import { AppShell, Drawer, useMantineTheme } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { Outlet } from 'react-router';
import {
  ProjectCreateDialogHost,
  ProjectCreateDialogProvider,
} from '../../features/projects/ProjectCreateDialog';
import { TaskModalHost } from '../../features/task/TaskModalHost';
import type { AppFrameSizes } from '../../theme/theme';
import { AppBanners } from '../AppBanners';
import { AppHeader } from './AppHeader';
import { HeaderSlotsProvider } from './HeaderTitle';
import { Sidebar } from './Sidebar';

/** The app frame of brief §6: AppShell on desktop, a Drawer on mobile. */
export function AppLayout() {
  const [drawerOpened, { open: openDrawer, close: closeDrawer }] = useDisclosure(false);
  const { headerHeight, sidebarWidth, drawerWidth }: AppFrameSizes = useMantineTheme().other;

  return (
    <ProjectCreateDialogProvider>
      <HeaderSlotsProvider>
        <AppShell
          layout="alt"
          header={{ height: headerHeight }}
          navbar={{ width: sidebarWidth, breakpoint: 'sm', collapsed: { mobile: true } }}
        >
          <AppShell.Header>
            <AppHeader drawerOpened={drawerOpened} onOpenDrawer={openDrawer} />
          </AppShell.Header>
          <AppShell.Navbar bg="var(--mj-sidebar-bg)">
            <Sidebar />
          </AppShell.Navbar>
          <AppShell.Main>
            <AppBanners />
            <Outlet />
            <TaskModalHost />
          </AppShell.Main>
        </AppShell>

        {/* 035: outside the Drawer, so its exit transition cannot unmount the dialog. */}
        <ProjectCreateDialogHost />

        <Drawer
          opened={drawerOpened}
          onClose={closeDrawer}
          position="left"
          size={drawerWidth}
          padding={0}
          withCloseButton={false}
          styles={{
            content: { backgroundColor: 'var(--mj-sidebar-bg)' },
            body: { height: '100%' },
          }}
        >
          <Sidebar inDrawer onNavigate={closeDrawer} />
        </Drawer>
      </HeaderSlotsProvider>
    </ProjectCreateDialogProvider>
  );
}
