import { Burger, Group } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { t } from '../../i18n/t';
import { HeaderActionsSlot, HeaderTitleSlot } from './HeaderTitle';
import { ThemeControl } from './ThemeControl';

export const MOBILE_QUERY = '(max-width: 47.99em)';

interface AppHeaderProps {
  drawerOpened: boolean;
  onOpenDrawer: () => void;
}

/** The one header row of brief §6.1 and §6.2: Burger, title slot, actions slot, theme. */
export function AppHeader({ drawerOpened, onOpenDrawer }: AppHeaderProps) {
  const isMobile = useMediaQuery(MOBILE_QUERY, false, { getInitialValueInEffect: false });

  return (
    <Group h="100%" gap={8} px={{ base: 8, sm: 16 }} wrap="nowrap">
      {isMobile ? (
        <Burger size="sm" aria-label={t('nav.menu')} opened={drawerOpened} onClick={onOpenDrawer} />
      ) : null}
      <HeaderTitleSlot />
      <Group gap={8} ml="auto" wrap="nowrap">
        <HeaderActionsSlot />
        {isMobile ? null : <ThemeControl />}
      </Group>
    </Group>
  );
}
