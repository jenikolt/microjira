import { ActionIcon, Box, Input, Select, SimpleGrid, Stack, Text } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { ArrowLeft, ArrowRight, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { useGetSettings } from '../../api/gen/endpoints/settings/settings';
import { ReminderButton, type SettingsPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useIsMobile } from '../../lib/useIsMobile';
import { useSaveSettings } from './useSaveSettings';

/** The Reminder buttons in the P-26.3 order, the order of the add Select. */
const REMINDER_BUTTONS: readonly ReminderButton[] = [
  ReminderButton.done,
  ReminderButton.tomorrow,
  ReminderButton.plus_hour,
  ReminderButton.week,
  ReminderButton.mute,
  ReminderButton.plan_today,
  ReminderButton.next_column,
  ReminderButton.open,
];

/** P-26.3: at most 6 buttons per Reminder kind. */
const MAX_BUTTONS = 6;
/** brief 10.5: the add Select; the button grid. */
const selectWidth = 196;
// brief 10.5 gave 400; the Owner widened it to 480 in the 048 review, so the
// longest P-26.3 name (`next_column`) fits its 236 px item.
const gridWidth = 480;

/**
 * ReminderButtonsField is the Reminder button setting of P-26.3 in the Telegram
 * section (P-18), `settings.telegram.reminderButtons`: one list per Reminder
 * kind, before and due, each saved at once.
 */
export function ReminderButtonsField() {
  const { data } = useGetSettings();

  if (data === undefined) {
    return null;
  }

  return (
    <Input.Wrapper
      label={t('settings.telegram.reminderButtons')}
      description={t('settings.telegram.reminderButtonsHelp')}
    >
      <Stack gap={12} mt={8}>
        <ButtonList
          label={t('settings.telegram.before')}
          stored={data.reminderButtonsBefore ?? []}
          patch={(buttons) => ({ reminderButtonsBefore: buttons })}
        />
        <ButtonList
          label={t('settings.telegram.due')}
          stored={data.reminderButtonsDue ?? []}
          patch={(buttons) => ({ reminderButtonsDue: buttons })}
        />
      </Stack>
    </Input.Wrapper>
  );
}

interface ButtonListProps {
  /** The sub-label of the Reminder kind: `settings.telegram.before` or `due`. */
  label: string;
  stored: ReminderButton[];
  patch: (buttons: ReminderButton[]) => SettingsPatch;
}

/**
 * ButtonList is the buttons of one Reminder kind (P-26.3, brief 10.5): a grid
 * in the order the Bot shows them, two per row (desktop), and the add Select
 * with the buttons not chosen yet, hidden at six.
 */
function ButtonList({ label, stored, patch }: ButtonListProps) {
  const mobile = useIsMobile();
  const { save } = useSaveSettings();
  const [buttons, setButtons] = useState(stored);
  const storedKey = stored.join();

  // biome-ignore lint/correctness/useExhaustiveDependencies: the stored list changes with its key.
  useEffect(() => setButtons(stored), [storedKey]);

  function change(next: ReminderButton[]) {
    setButtons(next);
    save(patch(next)).catch((failure: unknown) => {
      setButtons(stored);
      notifications.show({ color: 'red', message: errorMessage(failure) });
    });
  }

  function move(index: number, by: -1 | 1) {
    const next = [...buttons];
    [next[index], next[index + by]] = [next[index + by], next[index]];
    change(next);
  }

  const rest = REMINDER_BUTTONS.filter((button) => !buttons.includes(button));

  return (
    <Box>
      <Text fz={12} lh="18px" fw={500} c="dimmed" mb={4}>
        {label}
      </Text>
      <SimpleGrid
        cols={mobile ? 1 : 2}
        spacing={8}
        verticalSpacing={8}
        w={mobile ? '100%' : gridWidth}
      >
        {buttons.map((button, index) => (
          <Box
            key={button}
            data-reminder-button={button}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 4,
              height: 36,
              padding: '0 4px 0 12px',
              background: 'var(--mj-input-bg)',
              border: '1px solid var(--mj-input-border)',
              borderRadius: 10,
            }}
          >
            <Text fz={12} lh="18px" truncate style={{ flex: 1, minWidth: 0 }}>
              {t(`settings.telegram.button.${button}`)}
            </Text>
            <ActionIcon
              size="sm"
              aria-label={t('board.column.moveLeft')}
              disabled={index === 0}
              onClick={() => move(index, -1)}
            >
              <ArrowLeft size={14} />
            </ActionIcon>
            <ActionIcon
              size="sm"
              aria-label={t('board.column.moveRight')}
              disabled={index === buttons.length - 1}
              onClick={() => move(index, 1)}
            >
              <ArrowRight size={14} />
            </ActionIcon>
            <ActionIcon
              size="sm"
              aria-label={t('deadline.clear')}
              onClick={() => change(buttons.filter((other) => other !== button))}
            >
              <X size={14} />
            </ActionIcon>
          </Box>
        ))}
      </SimpleGrid>
      {buttons.length >= MAX_BUTTONS ? null : (
        <Select
          mt={8}
          w={mobile ? '100%' : selectWidth}
          placeholder={t('settings.telegram.addButton')}
          aria-label={t('settings.telegram.addButton')}
          data={rest.map((button) => ({
            value: button,
            label: t(`settings.telegram.button.${button}`),
          }))}
          value={null}
          onChange={(value) => {
            if (value !== null) {
              change([...buttons, value as ReminderButton]);
            }
          }}
        />
      )}
    </Box>
  );
}
