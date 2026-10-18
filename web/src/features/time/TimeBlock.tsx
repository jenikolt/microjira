import { Button, Group, Progress, Stack, Text, TextInput, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useRef, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { useListTimeEntries } from '../../api/gen/endpoints/time-entries/time-entries';
import type { Task, TimeEntryPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatDuration, parseDuration } from '../../lib/duration';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { progressView } from './spentEstimate';
import { TimeEntryForm } from './TimeEntryForm';
import { stoppableProps, TimeEntryRow } from './TimeEntryRow';
import { useTimeEntryMutations } from './useTimeEntryMutations';

/** The Estimate range of P-9: one minute to 999 hours. */
const ESTIMATE_MIN = 1;
const ESTIMATE_MAX = 59940;

/** The five Estimate presets of brief 8.1, in minutes. */
const ESTIMATE_CHIPS = [30, 60, 120, 240, 480];

export interface TimeBlockProps {
  task: Task;
  /** Saves the Estimate through the autosave engine of the modal (P-15). */
  onEstimateSave: (estimateMinutes: number | null) => void;
}

/**
 * TimeBlock is the Time block of the Task modal (P-9, brief 8.1): the Estimate
 * with its preset chips, the Spent time, the progress bar with the remaining or
 * the overrun caption, the list of Time entries with inline edit and delete, and
 * — from part D — the add form. An Archived Task is read-only: the input is
 * disabled, the preset buttons are hidden and no row shows an action.
 */
export function TimeBlock({ task, onEstimateSave }: TimeBlockProps) {
  const readOnly = task.archivedAt !== null;

  const progress = progressView(task.spentMinutes, task.estimateMinutes);

  return (
    <Stack gap={8}>
      <Title order={3}>{t('time.title')}</Title>
      <EstimateField task={task} readOnly={readOnly} onSave={onEstimateSave} />
      <Group gap={8} wrap="nowrap" align="center">
        <Text fz="sm" lh="sm" c="dimmed">
          {t('time.spent')}
        </Text>
        <Text fz="md" lh="md" fw={500}>
          {formatDuration(task.spentMinutes)}
        </Text>
      </Group>
      {progress === null ? null : (
        <Stack gap={4}>
          <Progress.Root size="sm" radius="xl">
            {progress.sections.map((section) => (
              <Progress.Section
                // The bar holds one or two sections: the primary one and, past
                // the Estimate, the `--mj-overdue` one for the rest (brief 8.1).
                key={`${section.value}-${section.overrun}`}
                value={section.value}
                color={section.overrun ? 'var(--mj-overdue)' : undefined}
              />
            ))}
          </Progress.Root>
          <Text
            fz="sm"
            lh="sm"
            c={progress.captionOverrun ? undefined : 'dimmed'}
            style={progress.captionOverrun ? { color: 'var(--mj-overdue)' } : undefined}
          >
            {progress.caption}
          </Text>
        </Stack>
      )}
      <TimeEntryList task={task} readOnly={readOnly} />
      {readOnly ? null : <AddTimeEntry task={task} />}
    </Stack>
  );
}

/**
 * AddTimeEntry is the add form of the Time block (`time.addTitle`, P-9, brief
 * 8.1), absent on an Archived Task. It creates through
 * `useTimeEntryMutations`, so a success refreshes the Task, its Board, the
 * Timesheet and the Agenda.
 */
function AddTimeEntry({ task }: { task: Task }) {
  const timeZone = useOwnerTimeZone();
  const { createEntry } = useTimeEntryMutations({
    taskId: task.id,
    projectId: task.projectId,
  });

  return (
    <TimeEntryForm
      tz={timeZone}
      onCreate={(entry) => createEntry({ taskId: task.id, data: entry })}
    />
  );
}

/**
 * TimeEntryList is the list of the Time entries of one Task (P-9): the API order,
 * one `TimeEntryRow` each, nothing while the request is pending and nothing plus
 * one notification when it fails. The rows write through
 * `useTimeEntryMutations`, which invalidates the Task, its Board, the Timesheet
 * and the Agenda (A-14.3).
 */
function TimeEntryList({ task, readOnly }: { task: Task; readOnly: boolean }) {
  const timeZone = useOwnerTimeZone();
  const list = useListTimeEntries(task.id);
  const { updateEntry, deleteEntry } = useTimeEntryMutations({
    taskId: task.id,
    projectId: task.projectId,
  });
  const reported = useRef(false);

  const failed = list.isError;

  // One notification per failure, not one per render.
  useEffect(() => {
    if (failed && !reported.current) {
      reported.current = true;
      notifications.show({ color: 'red', message: errorMessage(list.error) });
    }

    if (!failed) {
      reported.current = false;
    }
  }, [failed, list.error]);

  return (
    <Stack gap={0}>
      {(list.data ?? []).map((entry) => (
        <TimeEntryRow
          key={entry.id}
          entry={entry}
          tz={timeZone}
          readOnly={readOnly}
          onSave={(patch: TimeEntryPatch) => updateEntry({ entryId: entry.id, data: patch })}
          onDelete={() => deleteEntry({ entryId: entry.id })}
        />
      ))}
    </Stack>
  );
}

interface EstimateFieldProps {
  task: Task;
  readOnly: boolean;
  onSave: (estimateMinutes: number | null) => void;
}

/**
 * EstimateField is the Estimate input of the Time block with its five preset
 * buttons (P-9, brief 8.1). Blur or `Enter` parses the P-9 grammar and saves only
 * a value that differs; an empty input clears the Estimate and a rejected one
 * shows `time.durationError` and keeps the text. `Esc` restores the shown value.
 * While the input has the focus a refetch never replaces its text, and the error
 * of a rejected value survives the refetch that follows it (P-15).
 */
function EstimateField({ task, readOnly, onSave }: EstimateFieldProps) {
  const shown = task.estimateMinutes === null ? '' : formatDuration(task.estimateMinutes);
  const [text, setText] = useState(shown);
  const [error, setError] = useState<string | null>(null);
  const [focused, setFocused] = useState(false);

  // The text follows the Task whenever the Owner is not typing in it, which is
  // the P-15 rule. The comparison against the previous value keeps an error of a
  // rejected value alive: the effect runs again on that very render, and an
  // unconditional reset there would drop the message before it is painted.
  const [synced, setSynced] = useState(shown);

  useEffect(() => {
    if (focused || synced === shown) {
      return;
    }

    setSynced(shown);
    setText(shown);
    setError(null);
  }, [focused, shown, synced]);

  function focus(): void {
    setSynced(shown);
    setFocused(true);
  }

  function save(estimateMinutes: number | null): void {
    if (estimateMinutes === task.estimateMinutes) {
      return;
    }

    onSave(estimateMinutes);
  }

  /**
   * apply is one accepted value: the input shows it and it travels to the Task
   * only when it differs from the stored Estimate.
   */
  function apply(estimateMinutes: number | null): void {
    const next = estimateMinutes === null ? '' : formatDuration(estimateMinutes);

    setSynced(next);
    setText(next);
    setError(null);
    save(estimateMinutes);
  }

  function commit(): void {
    const trimmed = text.trim();

    if (trimmed === '') {
      apply(null);

      return;
    }

    const minutes = parseDuration(trimmed);

    if (minutes === null || minutes < ESTIMATE_MIN || minutes > ESTIMATE_MAX) {
      setError(t('time.durationError'));

      return;
    }

    apply(minutes);
  }

  return (
    <Stack gap={4}>
      <TextInput
        label={t('time.estimate')}
        value={text}
        error={error}
        disabled={readOnly}
        onChange={(event) => {
          setText(event.currentTarget.value);
          setError(null);
        }}
        onFocus={focus}
        onBlur={() => {
          setFocused(false);
          commit();
        }}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault();
            commit();
          }
          if (event.key === 'Escape') {
            event.preventDefault();
            setText(shown);
            setSynced(shown);
            setError(null);
          }
        }}
        {...stoppableProps}
      />
      {readOnly ? null : (
        <Group gap={6} wrap="wrap">
          {ESTIMATE_CHIPS.map((minutes) => (
            <Button
              key={minutes}
              size="compact-xs"
              variant="default"
              onClick={() => apply(minutes)}
              {...stoppableProps}
            >
              {formatDuration(minutes)}
            </Button>
          ))}
        </Group>
      )}
    </Stack>
  );
}
