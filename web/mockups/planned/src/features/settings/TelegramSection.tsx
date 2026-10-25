import { ActionIcon, Box, Input, Select, SimpleGrid, Stack, Text } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { useGetBoard } from '@product/api/gen/endpoints/board/board';
import { useListProjects } from '@product/api/gen/endpoints/projects/projects';
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import { useGetTelegramStatus } from '@product/api/gen/endpoints/telegram/telegram';
import type { Settings, SettingsPatch } from '@product/api/gen/model';
import { TelegramSection as ProductTelegramSection } from '@product/features/settings/TelegramSection';
import { useSaveSettings } from '@product/features/settings/useSaveSettings';
import { useIsMobile } from '@product/lib/useIsMobile';
import { ArrowLeft, ArrowRight, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { t } from '../../i18n/t';

/*
 * The planned Telegram section (ADR 0008): the product section of `web/src`
 * and, in the `linked` state only (brief 12.1 #20), the phase T settings of
 * P-26.1 and P-26.3 (task 048), 16 px under the actions.
 */

/** api-planned.md block T/1: a Reminder button of P-26.3, in the P-26.3 order. */
const REMINDER_BUTTONS = [
  'done',
  'tomorrow',
  'plus_hour',
  'week',
  'mute',
  'plan_today',
  'next_column',
  'open',
] as const;
type ReminderButton = (typeof REMINDER_BUTTONS)[number];

/** api-planned.md blocks T/2 and T/3: the quick capture target and the Reminder buttons. */
type PlannedSettings = Settings & {
  telegramCaptureProjectId?: number | null;
  telegramCaptureColumnId?: number | null;
  reminderButtonsBefore?: ReminderButton[];
  reminderButtonsDue?: ReminderButton[];
};
type PlannedSettingsPatch = SettingsPatch & {
  telegramCaptureColumnId?: number | null;
  reminderButtonsBefore?: ReminderButton[];
  reminderButtonsDue?: ReminderButton[];
};

/** P-26.3: at most 6 buttons per Reminder kind. */
const MAX_BUTTONS = 6;
/** brief 10.5: the capture Selects and the add Select; the button grid. */
const selectWidth = 196;
// brief 10.5 gave 400; the Owner widened it to 480 in the 048 review, so the
// longest P-26.3 name «В следующую колонку» fits its 236 px item.
const gridWidth = 480;

/**
 * TelegramSection is the Telegram block of P-18: the product section, plus
 * «Задачи из Telegram» and «Кнопки в напоминаниях» while a chat is Linked.
 */
export function TelegramSection() {
  const status = useGetTelegramStatus();

  return (
    <Box>
      <ProductTelegramSection />
      {status.data?.state === 'linked' ? <TelegramAdditions /> : null}
    </Box>
  );
}

/** The phase T settings of brief 10.5, 16 px apart; each change saves at once. */
function TelegramAdditions() {
  const { data } = useGetSettings();

  if (data === undefined) {
    return null;
  }

  const settings = data as PlannedSettings;

  return (
    <Stack gap={16} mt={16}>
      <CaptureTarget settings={settings} />
      <Input.Wrapper
        label={t('settings.telegram.reminderButtons')}
        description={t('settings.telegram.reminderButtonsHelp')}
      >
        <Stack gap={12} mt={8}>
          <ButtonList
            label={t('settings.telegram.before')}
            stored={settings.reminderButtonsBefore ?? []}
            patch={(buttons) => ({ reminderButtonsBefore: buttons })}
          />
          <ButtonList
            label={t('settings.telegram.due')}
            stored={settings.reminderButtonsDue ?? []}
            patch={(buttons) => ({ reminderButtonsDue: buttons })}
          />
        </Stack>
      </Input.Wrapper>
    </Stack>
  );
}

/**
 * CaptureTarget is «Задачи из Telegram» of P-26.1: a Project, then a Column of
 * its Board. A new Project takes its Pool column, else its first Column.
 */
function CaptureTarget({ settings }: { settings: PlannedSettings }) {
  const mobile = useIsMobile();
  const { save } = useSaveSettings();
  const projects = useListProjects();
  const [projectId, setProjectId] = useState(settings.telegramCaptureProjectId ?? null);
  const [columnId, setColumnId] = useState(settings.telegramCaptureColumnId ?? null);
  const board = useGetBoard(projectId ?? 0, { query: { enabled: projectId !== null } });
  const columns = board.data?.columns ?? [];

  useEffect(() => {
    if (columns.length === 0 || columns.some((column) => column.id === columnId)) {
      return;
    }

    const pool = columns.find((column) => (column as { pool?: boolean }).pool === true);
    choose((pool ?? columns[0]).id);
  });

  function choose(id: number) {
    const patch: PlannedSettingsPatch = { telegramCaptureColumnId: id };
    setColumnId(id);
    save(patch).catch((failure: unknown) => {
      notifications.show({ color: 'red', message: errorMessage(failure) });
    });
  }

  const width = mobile ? '100%' : selectWidth;

  return (
    <Input.Wrapper label={t('settings.telegram.capture')}>
      <Box mt={4} style={{ display: 'flex', flexDirection: mobile ? 'column' : 'row', gap: 8 }}>
        <Select
          aria-label={t('task.project')}
          w={width}
          data={(projects.data ?? []).map((project) => ({
            value: String(project.id),
            label: project.name,
          }))}
          value={projectId === null ? null : String(projectId)}
          allowDeselect={false}
          onChange={(value) => {
            if (value !== null && Number(value) !== projectId) {
              setProjectId(Number(value));
            }
          }}
        />
        <Select
          aria-label={t('task.column')}
          w={width}
          data={columns.map((column) => ({ value: String(column.id), label: column.name }))}
          value={columnId === null ? null : String(columnId)}
          allowDeselect={false}
          onChange={(value) => {
            if (value !== null && Number(value) !== columnId) {
              choose(Number(value));
            }
          }}
        />
      </Box>
    </Input.Wrapper>
  );
}

interface ButtonListProps {
  /** The sub-label: «До срока» or «Срок наступил». */
  label: string;
  stored: ReminderButton[];
  patch: (buttons: ReminderButton[]) => PlannedSettingsPatch;
}

/**
 * ButtonList is the buttons of one Reminder kind (P-26.3, brief 10.5): a grid
 * in the order the Bot shows them, two per row (desktop), and «Добавить кнопку»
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
