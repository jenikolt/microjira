import { Box, CloseButton, Flex, Group, NavLink, Stack, Text } from '@mantine/core';
import { CalendarClock, LogOut, Settings, Timer } from 'lucide-react';
import { NavLink as RouterNavLink } from 'react-router';
import { AgendaBadge } from '../../features/agenda/AgendaBadge';
import { useLogoutAction } from '../../features/auth/session';
import { ProjectNavList } from '../../features/projects/ProjectNavList';
import { TimeZoneHint } from '../../features/settings/TimeZoneHint';
import { t } from '../../i18n/t';
import { ThemeControl } from './ThemeControl';

interface SidebarProps {
  inDrawer?: boolean;
  onNavigate?: () => void;
}

/** The navigation of brief §6.1; the drawer of §6.2 reuses it. */
export function Sidebar({ inDrawer = false, onNavigate }: SidebarProps) {
  const { logout } = useLogoutAction();

  return (
    <Flex direction="column" h="100%">
      <Flex h={48} px={16} align="center" wrap="nowrap">
        <Text fz="lg" lh="lg" fw={600}>
          {t('app.wordmark')}
        </Text>
        {inDrawer ? (
          <Group gap={4} ml="auto" wrap="nowrap">
            <ThemeControl />
            <CloseButton aria-label={t('common.close')} onClick={onNavigate} />
          </Group>
        ) : null}
      </Flex>

      <Box flex={1}>
        <Stack gap={2} px={8} pt={8}>
          <NavLink
            component={RouterNavLink}
            to="/"
            end
            onClick={onNavigate}
            label={t('nav.agenda')}
            leftSection={<CalendarClock size={16} />}
            rightSection={<AgendaBadge />}
          />
          <NavLink
            component={RouterNavLink}
            to="/time"
            onClick={onNavigate}
            label={t('nav.timesheet')}
            leftSection={<Timer size={16} />}
          />
          <ProjectNavList onNavigate={onNavigate} />
        </Stack>
      </Box>

      <Box p={8} style={{ borderTop: '1px solid var(--mj-border)' }}>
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
      </Box>
    </Flex>
  );
}
