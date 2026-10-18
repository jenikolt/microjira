import {
  ActionIcon,
  Box,
  Button,
  Group,
  Popover,
  Stack,
  Text,
  TextInput,
  Tooltip,
} from '@mantine/core';
import { DatePickerInput } from '@mantine/dates';
import { useFocusWithin, useHover, useMediaQuery, useMergedRef } from '@mantine/hooks';
import { Pencil, Trash } from 'lucide-react';
import { type RefCallback, useEffect, useState } from 'react';
import type { TimeEntry, TimeEntryPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { calendarLabelFormats, formatDeadline, todayLocal } from '../../lib/dates';
import { formatDuration, parseDuration } from '../../lib/duration';

/** The minute range of one Time entry (P-9). */
const MINUTES_MIN = 1;
const MINUTES_MAX = 1440;

/**
 * stoppableProps keeps `Escape` inside the field that has its own meaning for it.
 * The Task modal of Mantine 9.7.2 closes on a `keydown` listener on the window in
 * the capture phase, so `event.stopPropagation()` cannot reach it; the attribute
 * is the documented way and P-19 gives `Esc` in an input no "close modal" role.
 */
export const stoppableProps = { 'data-mantine-stop-propagation': 'true' } as const;

export interface RowActionsVisible<T extends HTMLElement> {
  ref: RefCallback<T | null>;
  visible: boolean;
}

/**
 * useRowActionsVisible is the visibility rule of the row actions of brief 7.3 and
 * 8.1: on a pointer device they show while the row is hovered or holds the focus,
 * and on a touch layout they are always shown, because there is no hover there.
 */
export function useRowActionsVisible<T extends HTMLElement>(): RowActionsVisible<T> {
  const { hovered, ref: hoverRef } = useHover<T>();
  const { focused, ref: focusRef } = useFocusWithin<T>();
  const merged = useMergedRef(hoverRef, focusRef);
  const noHover = useMediaQuery('(hover: none)');

  return { ref: merged, visible: hovered || focused || noHover === true };
}

export interface TimeEntryRowProps {
  entry: TimeEntry;
  /** The Owner time zone, so the row date reads as P-7 does everywhere (A-9). */
  tz: string;
  /** An Archived Task is read-only: no action at all (P-13, brief 8.1). */
  readOnly: boolean;
  onSave: (patch: TimeEntryPatch) => void;
  onDelete: () => void;
}

/**
 * TimeEntryRow is one row of the "Time entries" list of the Time block (P-9,
 * brief 8.1): 32 px, the date 12/18 dimmed in 64 px, the duration 13/20 500 in
 * 72 px and the note in the rest with an ellipsis. The pencil turns the row into
 * `TimeEntryEditFields`; the trash asks in a `Popover` first. The actions are
 * invisible until the row is hovered or holds the focus, and always visible on a
 * touch layout. 019 renders the same row in the Timesheet.
 */
export function TimeEntryRow({ entry, tz, readOnly, onSave, onDelete }: TimeEntryRowProps) {
  const { ref, visible } = useRowActionsVisible<HTMLDivElement>();
  const [editing, setEditing] = useState(false);

  if (editing) {
    return (
      <TimeEntryEditFields
        entry={{ workDate: entry.workDate, minutes: entry.minutes, note: entry.note }}
        tz={tz}
        onSave={(patch) => {
          setEditing(false);
          onSave(patch);
        }}
        onCancel={() => setEditing(false)}
      />
    );
  }

  return (
    <Group ref={ref} gap="sm" wrap="nowrap" h={32} align="center">
      <Box w={64} style={{ flexShrink: 0 }}>
        <Text fz="sm" lh="sm" c="dimmed">
          {formatDeadline(entry.workDate, null, tz, Date.now())}
        </Text>
      </Box>
      <Box w={72} style={{ flexShrink: 0 }}>
        <Text fz="md" lh="md" fw={500}>
          {formatDuration(entry.minutes)}
        </Text>
      </Box>
      <Text fz="md" lh="md" style={{ flex: 1, minWidth: 0 }} truncate>
        {entry.note}
      </Text>
      {readOnly ? null : (
        <Group
          gap={4}
          wrap="nowrap"
          style={{ opacity: visible ? 1 : 0, transition: 'opacity 100ms' }}
        >
          <EditTimeEntryButton onClick={() => setEditing(true)} />
          <DeleteTimeEntryButton onConfirm={onDelete} />
        </Group>
      )}
    </Group>
  );
}

export interface EditTimeEntryButtonProps {
  onClick: () => void;
  disabled?: boolean;
}

/** The pencil of a Time entry row (brief 12.2: tooltip and aria-label `time.edit`). */
export function EditTimeEntryButton({ onClick, disabled }: EditTimeEntryButtonProps) {
  return (
    <Tooltip label={t('time.edit')}>
      <ActionIcon
        size="sm"
        aria-label={t('time.edit')}
        disabled={disabled}
        onClick={onClick}
        {...stoppableProps}
      >
        <Pencil size={16} />
      </ActionIcon>
    </Tooltip>
  );
}

export interface DeleteTimeEntryButtonProps {
  onConfirm: () => void;
  disabled?: boolean;
  loading?: boolean;
}

/**
 * DeleteTimeEntryButton is the trash of a Time entry row: it opens the confirm
 * `Popover` of brief 8.1 and 9.14 — `time.deleteConfirm` with `common.cancel` and
 * a red `common.delete` — and deletes only after that button.
 */
export function DeleteTimeEntryButton({
  onConfirm,
  disabled,
  loading,
}: DeleteTimeEntryButtonProps) {
  const [opened, setOpened] = useState(false);

  return (
    <Popover opened={opened} onChange={setOpened} position="bottom-end" trapFocus>
      <Popover.Target>
        <Tooltip label={t('common.delete')}>
          <ActionIcon
            size="sm"
            aria-label={t('common.delete')}
            disabled={disabled}
            onClick={() => setOpened((open) => !open)}
            {...stoppableProps}
          >
            <Trash size={16} />
          </ActionIcon>
        </Tooltip>
      </Popover.Target>
      <Popover.Dropdown>
        <Stack gap="xs">
          <Text fz="sm" lh="sm">
            {t('time.deleteConfirm')}
          </Text>
          <Group gap="xs" wrap="nowrap" justify="flex-end">
            <Button
              size="compact-sm"
              variant="default"
              onClick={() => setOpened(false)}
              {...stoppableProps}
            >
              {t('common.cancel')}
            </Button>
            <Button
              size="compact-sm"
              color="red"
              loading={loading}
              onClick={() => {
                setOpened(false);
                onConfirm();
              }}
              {...stoppableProps}
            >
              {t('common.delete')}
            </Button>
          </Group>
        </Stack>
      </Popover.Dropdown>
    </Popover>
  );
}

export interface TimeEntryEditFieldsProps {
  entry: { workDate: string; minutes: number; note: string };
  tz: string;
  /** Only the changed fields; no change at all cancels instead (brief 8.1). */
  onSave: (patch: TimeEntryPatch) => void;
  onCancel: () => void;
}

/**
 * TimeEntryEditFields is the inline edit of one Time entry (brief 8.1): the date,
 * the duration and the note in one 32 px row. `Enter` in the duration or the note
 * saves the fields that changed and cancels when none did; `Esc` cancels. A
 * duration the P-9 grammar rejects shows `time.durationError` and stays open. 019
 * reuses it for the Timesheet rows.
 */
export function TimeEntryEditFields({ entry, tz, onSave, onCancel }: TimeEntryEditFieldsProps) {
  const [workDate, setWorkDate] = useState<string | null>(entry.workDate);
  const [duration, setDuration] = useState(formatDuration(entry.minutes));
  const [note, setNote] = useState(entry.note);
  const [error, setError] = useState<string | null>(null);

  // A refetch that brings another value of this entry restarts the draft.
  useEffect(() => {
    setWorkDate(entry.workDate);
    setDuration(formatDuration(entry.minutes));
    setNote(entry.note);
  }, [entry.workDate, entry.minutes, entry.note]);

  function submit(): void {
    const minutes = parseDuration(duration);

    if (minutes === null || minutes < MINUTES_MIN || minutes > MINUTES_MAX) {
      setError(t('time.durationError'));

      return;
    }

    const patch: TimeEntryPatch = {};

    if (workDate !== null && workDate !== entry.workDate) {
      patch.workDate = workDate;
    }
    if (minutes !== entry.minutes) {
      patch.minutes = minutes;
    }
    if (note !== entry.note) {
      patch.note = note;
    }

    if (Object.keys(patch).length === 0) {
      onCancel();

      return;
    }

    onSave(patch);
  }

  /** Enter saves from the duration and the note; the date picker keeps its own. */
  function keyDown(event: React.KeyboardEvent<HTMLElement>): void {
    if (event.key === 'Enter') {
      event.preventDefault();
      submit();
    }
    if (event.key === 'Escape') {
      event.preventDefault();
      onCancel();
    }
  }

  return (
    <Group gap="sm" wrap="nowrap" align="flex-start" data-testid="time-entry-edit">
      <DatePickerInput
        size="xs"
        w={120}
        aria-label={t('time.date')}
        maxDate={todayLocal(tz, Date.now())}
        value={workDate}
        onChange={setWorkDate}
        onKeyDown={keyDown}
        {...calendarLabelFormats}
        {...stoppableProps}
      />
      <TextInput
        size="xs"
        w={90}
        aria-label={t('time.duration')}
        value={duration}
        error={error}
        autoFocus
        onChange={(event) => {
          setDuration(event.currentTarget.value);
          setError(null);
        }}
        onKeyDown={keyDown}
        {...stoppableProps}
      />
      <TextInput
        size="xs"
        style={{ flex: 1 }}
        aria-label={t('time.note')}
        maxLength={500}
        value={note}
        onChange={(event) => setNote(event.currentTarget.value)}
        onKeyDown={keyDown}
        {...stoppableProps}
      />
    </Group>
  );
}
