import {
  ActionIcon,
  Group,
  type MantineColorScheme,
  Menu,
  Tooltip,
  useMantineColorScheme,
} from '@mantine/core';
import { Moon, Sun, SunMoon } from 'lucide-react';
import { t } from '../../i18n/t';

const modes = [
  { value: 'auto', labelKey: 'theme.auto', Icon: SunMoon },
  { value: 'light', labelKey: 'theme.light', Icon: Sun },
  { value: 'dark', labelKey: 'theme.dark', Icon: Moon },
] as const;

/** The theme menu of brief §6.1: auto, light and dark. */
export function ThemeControl() {
  const { colorScheme, setColorScheme } = useMantineColorScheme();
  const ModeIcon = modes.find((mode) => mode.value === colorScheme)?.Icon ?? SunMoon;

  return (
    <Menu width={160} position="bottom-end">
      <Menu.Target>
        <Tooltip label={t('theme.label')}>
          <ActionIcon size={28} aria-label={t('theme.label')}>
            <ModeIcon size={16} />
          </ActionIcon>
        </Tooltip>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.RadioGroup
          value={colorScheme}
          onChange={(value) => setColorScheme(value as MantineColorScheme)}
        >
          {modes.map(({ value, labelKey, Icon }) => (
            <Menu.RadioItem key={value} value={value} closeMenuOnClick>
              <Group gap={8}>
                <Icon size={16} color="var(--mantine-color-dimmed)" />
                {t(labelKey)}
              </Group>
            </Menu.RadioItem>
          ))}
        </Menu.RadioGroup>
      </Menu.Dropdown>
    </Menu>
  );
}
