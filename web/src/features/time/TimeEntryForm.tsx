import { Button, Group, Stack, Text, TextInput } from '@mantine/core';
import { DatePickerInput } from '@mantine/dates';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import type { TimeEntryCreate } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { calendarLabelFormats, formatDeadline, todayLocal } from '../../lib/dates';
import { formatDuration, parseDuration } from '../../lib/duration';
import { stoppableProps } from './TimeEntryRow';

/** The minute range of one Time entry (P-9). */
const MINUTES_MIN = 1;
const MINUTES_MAX = 1440;

/** The three duration presets of brief 8.1, in minutes. */
const DURATION_CHIPS = [15, 30, 60];

export interface TimeEntryFormProps {
  /** The Owner time zone: it decides "today" and how the date field reads. */
  tz: string;
  /** Creates the Time entry; the caller owns the mutation and its invalidation. */
  onCreate: (entry: TimeEntryCreate) => void;
  /** True while the create is on the wire, so the button shows its spinner. */
  loading?: boolean;
}

/**
 * TimeEntryForm is the add form of the Time block (`time.addTitle`, P-9, brief
 * 8.1): the date, defaulting to today in the Owner time zone and never later, the
 * duration with its three `+` chips that add to what is typed, the note, and the
 * filled button at the right. `Enter` in the duration or the note submits. The
 * duration must parse to 1–1440 minutes, else `time.durationError` shows and no
 * request is sent; a success clears the duration and the note and keeps the date.
 */
export function TimeEntryForm({ tz, onCreate, loading }: TimeEntryFormProps) {
  const today = todayLocal(tz, Date.now());
  const [workDate, setWorkDate] = useState<string | null>(today);
  const [duration, setDuration] = useState('');
  const [note, setNote] = useState('');
  const [error, setError] = useState<string | null>(null);

  function addMinutes(minutes: number): void {
    const current = parseDuration(duration) ?? 0;

    setError(null);
    setDuration(formatDuration(current + minutes));
  }

  function submit(event: React.FormEvent<HTMLFormElement>): void {
    event.preventDefault();

    const minutes = parseDuration(duration);

    if (minutes === null || minutes < MINUTES_MIN || minutes > MINUTES_MAX) {
      setError(t('time.durationError'));

      return;
    }

    onCreate({ workDate: workDate ?? today, minutes, note });

    setDuration('');
    setNote('');
    setError(null);
  }

  return (
    <form onSubmit={submit} data-testid="time-entry-form">
      <Stack gap={8} pt={4}>
        <Text fz="sm" lh="sm" fw={500}>
          {t('time.addTitle')}
        </Text>
        <Group gap={8} wrap="nowrap" align="flex-start">
          <DatePickerInput
            label={t('time.date')}
            w={140}
            size="xs"
            value={workDate}
            maxDate={today}
            clearable={false}
            valueFormatter={({ date }) =>
              date ? formatDeadline(String(date), null, tz, Date.now()) : ''
            }
            onChange={setWorkDate}
            {...calendarLabelFormats}
            {...stoppableProps}
          />
          <TextInput
            label={t('time.duration')}
            w={140}
            size="xs"
            placeholder={t('time.durationPlaceholder')}
            value={duration}
            error={error}
            onChange={(event) => {
              setDuration(event.currentTarget.value);
              setError(null);
            }}
            {...stoppableProps}
          />
        </Group>
        <Group gap={6} wrap="wrap">
          {DURATION_CHIPS.map((minutes) => (
            <Button
              key={minutes}
              size="compact-xs"
              variant="default"
              onClick={() => addMinutes(minutes)}
              {...stoppableProps}
            >
              {t('time.addChip', { value: formatDuration(minutes) })}
            </Button>
          ))}
        </Group>
        <TextInput
          label={t('time.note')}
          size="xs"
          maxLength={500}
          value={note}
          onChange={(event) => setNote(event.currentTarget.value)}
          {...stoppableProps}
        />
        <Group justify="flex-end">
          <Button
            type="submit"
            size="sm"
            leftSection={<Plus size={16} />}
            loading={loading}
            {...stoppableProps}
          >
            {t('time.add')}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
