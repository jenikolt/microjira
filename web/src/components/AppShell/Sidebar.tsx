import { Box, CloseButton, Flex, Group, NavLink, Stack, Text } from '@mantine/core';
import { CalendarClock, CalendarDays, ChartColumn, LogOut, Settings, Timer } from 'lucide-react';
import type { CSSProperties } from 'react';
import { NavLink as RouterNavLink } from 'react-router';
import { AgendaBadge } from '../../features/agenda/AgendaBadge';
import { useLogoutAction } from '../../features/auth/session';
import { ProjectNavList } from '../../features/projects/ProjectNavList';
import { TimeZoneHint } from '../../features/settings/TimeZoneHint';
import { t } from '../../i18n/t';
import { SIDEBAR_GLASS } from '../../theme/theme';
import { ThemeControl } from './ThemeControl';

interface SidebarProps {
  inDrawer?: boolean;
  onNavigate?: () => void;
}

/**
 * The navigation of brief §6.1, on desktop inside the floating glass panel; the
 * drawer of §6.2 reuses it, and there the Drawer itself is the panel.
 */
export function Sidebar({ inDrawer = false, onNavigate }: SidebarProps) {
  const { logout } = useLogoutAction();

  return (
    <Flex
      direction="column"
      h="100%"
      className={inDrawer ? undefined : 'mj-glass'}
      style={
        inDrawer
          ? undefined
          : ({ ...SIDEBAR_GLASS, borderRadius: 'var(--mantine-radius-xl)' } as CSSProperties)
      }
    >
      {/* Top row: 52 px on desktop; 48 px in the Drawer, where the theme
          control and the close button end it 8 px from the edge (frame 94). */}
      <Flex
        h={inDrawer ? 48 : 52}
        pl={16}
        pr={inDrawer ? 8 : 16}
        align="center"
        wrap="nowrap"
        flex="none"
      >
        <Text fz="lg" lh="lg" fw={600}>
          {t('app.wordmark')}
        </Text>
        {inDrawer ? (
          <Group gap={4} ml="auto" wrap="nowrap">
            <ThemeControl />
            <CloseButton size={28} aria-label={t('common.close')} onClick={onNavigate} />
          </Group>
        ) : null}
      </Flex>

      <Box flex={1}>
        <Stack gap={2} px={8}>
          <NavLink
            component={RouterNavLink}
            to="/"
            end
            onClick={onNavigate}
            label={t('nav.agenda')}
            leftSection={<CalendarClock size={16} />}
            rightSection={<AgendaBadge />}
          />
          {/* P-19, P-24: the Day plan, no Badge. */}
          <NavLink
            component={RouterNavLink}
            to="/plan"
            onClick={onNavigate}
            label={t('nav.plan')}
            leftSection={<CalendarDays size={16} />}
          />
          <NavLink
            component={RouterNavLink}
            to="/time"
            onClick={onNavigate}
            label={t('nav.timesheet')}
            leftSection={<Timer size={16} />}
          />
          {/* P-19, P-28: Statistics, no Badge. */}
          <NavLink
            component={RouterNavLink}
            to="/stats"
            onClick={onNavigate}
            label={t('nav.stats')}
            leftSection={<ChartColumn size={16} />}
          />
          <ProjectNavList onNavigate={onNavigate} />
        </Stack>
      </Box>

      <Stack gap={2} p={8} style={{ borderTop: '1px solid var(--mj-border)' }}>
        <TimeZoneHint />
        <NavLink
          component={RouterNavLink}
          to="/settings"
          onClick={onNavigate}
          label={t('nav.settings')}
          leftSection={<Settings size={16} />}
        />
        <NavLink
          component="button"
          type="button"
          onClick={() => {
            onNavigate?.();
            logout();
          }}
          label={t('nav.logout')}
          leftSection={<LogOut size={16} />}
        />
      </Stack>
    </Flex>
  );
}
