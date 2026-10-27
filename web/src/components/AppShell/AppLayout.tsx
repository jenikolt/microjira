import { AppShell, Drawer, useMantineTheme } from '@mantine/core';
import { useDisclosure, useWindowScroll } from '@mantine/hooks';
import { Outlet } from 'react-router';
import {
  ProjectCreateDialogHost,
  ProjectCreateDialogProvider,
} from '../../features/projects/ProjectCreateDialog';
import { TaskModalHost } from '../../features/task/TaskModalHost';
import { useIsMobile } from '../../lib/useIsMobile';
import { type AppFrameSizes, HEADER_GLASS } from '../../theme/theme';
import { AppBanners } from '../AppBanners';
import { AppHeader } from './AppHeader';
import { HeaderSlotsProvider } from './HeaderTitle';
import { Sidebar } from './Sidebar';

/**
 * The app frame of brief §6: AppShell on desktop, a Drawer on mobile. The
 * navbar and the desktop header are transparent over the wallpaper; the glass
 * is the sidebar panel inside the navbar, the mobile header, the desktop header
 * while the page is scrolled, and the Drawer.
 */
export function AppLayout() {
  const [drawerOpened, { open: openDrawer, close: closeDrawer }] = useDisclosure(false);
  const isMobile = useIsMobile();
  const [scroll] = useWindowScroll();
  // Brief 6.1: transparent at scroll position 0, glass once the page is scrolled.
  const glassHeader = isMobile || scroll.y > 0;
  const { headerHeight, sidebarWidth, sidebarInset, drawerWidth }: AppFrameSizes =
    useMantineTheme().other;

  return (
    <ProjectCreateDialogProvider>
      <HeaderSlotsProvider>
        <AppShell
          layout="alt"
          // The desktop frames 10 and 20 inset the header by the sidebar gap, so
          // its row lines up with the top row of the floating panel.
          header={{ height: { base: headerHeight, sm: headerHeight + sidebarInset } }}
          navbar={{ width: sidebarWidth, breakpoint: 'sm', collapsed: { mobile: true } }}
          styles={{
            root: { '--app-shell-border-color': 'var(--mj-border)' },
            // Mobile: glass whose 1 px bottom border replaces the glass edge.
            header: glassHeader
              ? {
                  ...HEADER_GLASS,
                  border: 0,
                  borderBottom: '1px solid var(--mj-border)',
                  ...(isMobile ? {} : { paddingTop: sidebarInset }),
                }
              : { backgroundColor: 'transparent', paddingTop: sidebarInset },
            navbar: {
              backgroundColor: 'transparent',
              padding: sidebarInset,
              paddingInlineEnd: 0,
            },
          }}
        >
          <AppShell.Header className={glassHeader ? 'mj-glass' : undefined}>
            <AppHeader drawerOpened={drawerOpened} onOpenDrawer={openDrawer} />
          </AppShell.Header>
          <AppShell.Navbar withBorder={false}>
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
          styles={{ body: { height: '100%' } }}
        >
          <Sidebar inDrawer onNavigate={closeDrawer} />
        </Drawer>
      </HeaderSlotsProvider>
    </ProjectCreateDialogProvider>
  );
}
