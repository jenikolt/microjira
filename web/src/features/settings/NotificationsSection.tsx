import { Box, Group, Select, Stack, Switch, Text, Title } from '@mantine/core';
import { TimeInput } from '@mantine/dates';
import { notifications } from '@mantine/notifications';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import type { Settings, SettingsPatch } from '../../api/gen/model';
import { ReminderLead } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useSaveSettings } from './useSaveSettings';

/** The local time form of A-7: a value off it never reaches updateSettings. */
const TIME_PATTERN = /^([01]\d|2[0-3]):[0-5]\d$/;

/** The Digest TimeInput and both Quiet hours TimeInputs (brief §10.5). */
const timeWidth = 120;

/** The lead Select of brief §10.5. */
const leadWidth = 200;

/** The lead options of P-16.2, in the order the frame shows them. */
function leadOptions(): { value: string; label: string }[] {
  return [
    { value: String(ReminderLead.Off), label: t('settings.notifications.leadOff') },
    { value: String(ReminderLead.Min15), label: t('settings.notifications.lead15') },
    { value: String(ReminderLead.Hour1), label: t('settings.notifications.lead60') },
    { value: String(ReminderLead.Hour3), label: t('settings.notifications.lead180') },
    { value: String(ReminderLead.Day1), label: t('settings.notifications.lead1440') },
  ];
}

/**
 * NotificationsSection is the notifications block of P-18: the global switch in
 * the section title row, the Digest time, the Reminder lead and the Quiet
 * hours. Every control saves its one field at once (P-16.2, brief §10.5); with
 * the global switch off the whole section except that switch is disabled.
 */
export function NotificationsSection({ settings }: { settings: Settings }) {
  const { save } = useSaveSettings();

  const [enabled, setEnabled] = useState(settings.notificationsEnabled);
  const [digestTime, setDigestTime] = useState(settings.digestTime);
  const [lead, setLead] = useState(String(settings.reminderLeadMinutes));
  const [quiet, setQuiet] = useState(settings.quietEnabled);
  const [quietFrom, setQuietFrom] = useState(settings.quietFrom);
  const [quietTo, setQuietTo] = useState(settings.quietTo);

  // A saved answer updates the settings cache, and the controls follow it. A
  // value the Owner has just changed stays until its own answer arrives.
  useEffect(() => setEnabled(settings.notificationsEnabled), [settings.notificationsEnabled]);
  useEffect(() => setDigestTime(settings.digestTime), [settings.digestTime]);
  useEffect(() => setLead(String(settings.reminderLeadMinutes)), [settings.reminderLeadMinutes]);
  useEffect(() => setQuiet(settings.quietEnabled), [settings.quietEnabled]);
  useEffect(() => setQuietFrom(settings.quietFrom), [settings.quietFrom]);
  useEffect(() => setQuietTo(settings.quietTo), [settings.quietTo]);

  /**
   * persist sends one field and restores the stored value when the API
   * rejects it (brief §10.5: no loading state, one red notification).
   */
  const persist = (patch: SettingsPatch, restore: () => void) => {
    save(patch).catch((failure: unknown) => {
      restore();
      notifications.show({ color: 'red', message: errorMessage(failure) });
    });
  };

  /**
   * commitTime sends a TimeInput on blur: a value that is empty or not `HH:mm`
   * is restored to the stored one and nothing is sent.
   */
  const commitTime = (
    value: string,
    stored: string,
    setValue: (next: string) => void,
    patch: (next: string) => SettingsPatch,
  ) => {
    if (!TIME_PATTERN.test(value) || value === stored) {
      setValue(stored);

      return;
    }

    persist(patch(value), () => setValue(stored));
  };

  return (
    <Box>
      <Group gap={12} align="center">
        <Title order={2}>{t('settings.notifications.title')}</Title>
        <Switch
          aria-label={t('settings.notifications.title')}
          checked={enabled}
          onChange={(event) => {
            const next = event.currentTarget.checked;
            setEnabled(next);
            persist({ notificationsEnabled: next }, () =>
              setEnabled(settings.notificationsEnabled),
            );
          }}
        />
      </Group>
      <Stack gap={12} mt={12}>
        <TimeInput
          label={t('settings.notifications.digestTime')}
          w={timeWidth}
          value={digestTime}
          disabled={!enabled}
          onChange={(event) => setDigestTime(event.currentTarget.value)}
          onBlur={() =>
            commitTime(digestTime, settings.digestTime, setDigestTime, (value) => ({
              digestTime: value,
            }))
          }
        />
        <Select
          label={t('settings.notifications.lead')}
          data={leadOptions()}
          value={lead}
          w={leadWidth}
          disabled={!enabled}
          allowDeselect={false}
          clearable={false}
          searchable={false}
          onChange={(value) => {
            if (value === null || value === lead) {
              return;
            }

            // The Select values are strings; the API takes the number of
            // minutes (brief §10.5).
            const minutes = Number(value) as ReminderLead;
            setLead(value);
            persist({ reminderLeadMinutes: minutes }, () =>
              setLead(String(settings.reminderLeadMinutes)),
            );
          }}
        />
        <Switch
          label={t('settings.notifications.quiet')}
          checked={quiet}
          disabled={!enabled}
          onChange={(event) => {
            const next = event.currentTarget.checked;
            setQuiet(next);
            persist({ quietEnabled: next }, () => setQuiet(settings.quietEnabled));
          }}
        />
        <Group gap={8} align="center">
          <Text size="sm">{t('settings.notifications.quietFrom')}</Text>
          <TimeInput
            aria-label={t('settings.notifications.quietFrom')}
            w={timeWidth}
            value={quietFrom}
            disabled={!enabled || !quiet}
            onChange={(event) => setQuietFrom(event.currentTarget.value)}
            onBlur={() =>
              commitTime(quietFrom, settings.quietFrom, setQuietFrom, (value) => ({
                quietFrom: value,
              }))
            }
          />
          <Text size="sm">{t('settings.notifications.quietTo')}</Text>
          <TimeInput
            aria-label={t('settings.notifications.quietTo')}
            w={timeWidth}
            value={quietTo}
            disabled={!enabled || !quiet}
            onChange={(event) => setQuietTo(event.currentTarget.value)}
            onBlur={() =>
              commitTime(quietTo, settings.quietTo, setQuietTo, (value) => ({
                quietTo: value,
              }))
            }
          />
        </Group>
      </Stack>
    </Box>
  );
}
