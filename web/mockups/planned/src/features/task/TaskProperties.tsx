import {
  Box,
  Button,
  Group,
  Popover,
  SegmentedControl,
  Select,
  Stack,
  Switch,
  TagsInput,
  Text,
} from '@mantine/core';
import { DatePicker, TimeInput } from '@mantine/dates';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { getGetAgendaQueryKey } from '@product/api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey, useGetBoard } from '@product/api/gen/endpoints/board/board';
import { getListProjectsQueryKey } from '@product/api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, moveTask } from '@product/api/gen/endpoints/tasks/tasks';
import { DEADLINE_TEXT_COLOR } from '@product/features/board/DeadlineChip';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { deadlinePresets } from '@product/features/task/deadlinePresets';
import { calendarLabelFormats, deadlineState, formatDeadline } from '@product/lib/dates';
import { useQueryClient } from '@tanstack/react-query';
import { Calendar, CalendarDays, Repeat, TriangleAlert } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import type { PlanDateField } from '../../../api/plan';
import type { Recurrence, RecurrenceField } from '../../../api/recurrence';
import {
  createTag,
  getListTagsQueryKey,
  type Importance,
  type PlannedTask,
  type PlannedTaskPatch,
  useListTags,
} from '../../../api/tags';
import { PlanPicker } from '../../../features/plan/PlanPicker';
import { RecurrencePicker, recurrenceLabel } from '../../../features/task/RecurrencePicker';
import { type MessageKey, t } from '../../i18n/t';
import type { TaskAutosave, TaskFieldsPatch } from './useTaskAutosave';

/*
 * The planned Task properties (ADR 0008): the product block of `web/src` plus
 * the phase B rows «Важность» and «Теги» of brief 8.1 and 8.8 (task 046),
 * between «Срок» and «Не напоминать», and the phase C1 row «План» of brief
 * 8.1 and 8.6 (task 047) before them, and the phase P row «Повтор» of brief
 * 8.1 and 8.7 (task 048) before «План». A Task without the planned fields shows no planned row (brief §14
 * rule 5).
 */

/** The `HH:mm` of a Time entry value that is complete enough to save (A-7). */
const TIME_PATTERN = /^([01]\d|2[0-3]):[0-5]\d$/;

/** The label column of a property row (brief 8.1). */
const LABEL_WIDTH = 104;

export interface TaskPropertiesProps {
  task: PlannedTask & PlanDateField & RecurrenceField;
  autosave: TaskAutosave;
}

/** One property row: 36 px, label 12/18 dimmed and 104 px, then the control. */
function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Group gap="sm" wrap="nowrap" h={36} align="center">
      <Box w={LABEL_WIDTH} style={{ flexShrink: 0 }}>
        <Text fz="sm" lh="sm" c="dimmed">
          {label}
        </Text>
      </Box>
      {children}
    </Group>
  );
}

/**
 * TaskProperties is the property block of the right pane (P-15, brief 8.1, 8.2):
 * `task.column` as a Select of the Board Columns that moves the Task,
 * `task.deadline` as a button with the Deadline in its state color and the P-7
 * popover, and `task.mute`. The move runs through `runExclusive`, so it never
 * races a save of the same Task (P-5, P-6). An Archived Task is read-only
 * (P-13): all three controls are disabled and the popover never opens.
 */
export function TaskProperties({ task, autosave }: TaskPropertiesProps) {
  const queryClient = useQueryClient();
  const timeZone = useOwnerTimeZone();
  const archived = task.archivedAt !== null;
  // The Columns come from the Board the page already loaded; the modal does not
  // start a second Board request of its own (`refetchOnMount: false`), and every
  // Task write invalidates the key anyway (A-14.3).
  const board = useGetBoard(task.projectId, { query: { refetchOnMount: false } });
  const now = Date.now();
  const columns = board.data?.columns ?? [];
  const state = deadlineState(task, timeZone, now);
  const [popoverOpen, setPopoverOpen] = useState(false);
  // The switch only enables the time input; the time itself is the saved value.
  const [timeOn, setTimeOn] = useState(task.deadlineTime !== null);

  useEffect(() => {
    if (task.deadlineDate === null) {
      setTimeOn(false);
    }
  }, [task.deadlineDate]);

  /** The cache rule of a move (A-14.3); a failure keeps the server value. */
  function afterMove(): void {
    for (const queryKey of [
      getGetBoardQueryKey(task.projectId),
      getGetAgendaQueryKey(),
      getListProjectsQueryKey(),
    ]) {
      void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
    }
  }

  async function moveTo(columnId: number): Promise<void> {
    try {
      const moved = await autosave.runExclusive(() =>
        moveTask(task.id, { columnId, placement: 'end' }),
      );
      queryClient.setQueryData(getGetTaskQueryKey(task.id), moved);
      afterMove();
    } catch {
      // The notification of a failed move of P-5 / brief 7.5, as on the Board.
      notifications.show({
        color: 'red',
        icon: <TriangleAlert size={16} />,
        message: t('board.moveFailed'),
      });
    }
  }

  return (
    <Stack gap={0}>
      <Row label={t('task.column')}>
        <Select
          style={{ flex: 1 }}
          aria-label={t('task.column')}
          allowDeselect={false}
          disabled={archived || board.data === undefined}
          value={String(task.columnId)}
          data={columns.map((column) => ({ value: String(column.id), label: column.name }))}
          onChange={(value) => {
            if (value !== null) {
              void moveTo(Number(value));
            }
          }}
        />
      </Row>
      <Row label={t('task.deadline')}>
        <Popover
          position="bottom-end"
          offset={8}
          opened={popoverOpen}
          onChange={setPopoverOpen}
          trapFocus
        >
          <Popover.Target>
            <Button
              style={{ flex: 1, color: DEADLINE_TEXT_COLOR[state] }}
              variant="default"
              justify="flex-start"
              leftSection={<Calendar size={16} />}
              disabled={archived}
              onClick={() => setPopoverOpen((open) => !open)}
            >
              {task.deadlineDate === null
                ? t('task.noDeadline')
                : formatDeadline(task.deadlineDate, task.deadlineTime, timeZone, now)}
            </Button>
          </Popover.Target>
          <Popover.Dropdown>
            <Stack gap="sm">
              <DatePicker
                value={task.deadlineDate}
                presets={deadlinePresets(timeZone, now)}
                {...calendarLabelFormats}
                onChange={(value) => {
                  void autosave.save({ deadlineDate: value });
                }}
              />
              <Group gap="sm" wrap="nowrap" align="center">
                <Switch
                  label={t('deadline.withTime')}
                  checked={timeOn}
                  disabled={task.deadlineDate === null}
                  onChange={(event) => {
                    const on = event.currentTarget.checked;
                    setTimeOn(on);

                    if (!on) {
                      void autosave.save({ deadlineTime: null });
                    }
                  }}
                />
                <TimeInput
                  w={120}
                  aria-label={t('deadline.withTime')}
                  value={task.deadlineTime ?? ''}
                  disabled={!timeOn}
                  onChange={(event) => {
                    const value = event.currentTarget.value;

                    if (TIME_PATTERN.test(value)) {
                      void autosave.save({ deadlineTime: value });
                    }
                  }}
                />
              </Group>
            </Stack>
          </Popover.Dropdown>
        </Popover>
      </Row>
      {task.recurrence === undefined ? null : (
        <RecurrenceRow
          recurrence={task.recurrence}
          archived={archived}
          onChange={(recurrence) => {
            void autosave.save({ recurrence } as TaskFieldsPatch);
          }}
        />
      )}
      {task.planDate === undefined ? null : (
        <PlanRow
          planDate={task.planDate}
          archived={archived}
          onPick={(planDate) => {
            void autosave.save({ planDate } as TaskFieldsPatch);
          }}
        />
      )}
      {task.tagIds === undefined ? null : (
        <TagRows task={task} archived={archived} autosave={autosave} />
      )}
      <Row label={t('task.mute')}>
        <Box style={{ flex: 1 }} />
        <Switch
          aria-label={t('task.mute')}
          checked={task.muted}
          disabled={archived}
          onChange={(event) => {
            void autosave.save({ muted: event.currentTarget.checked });
          }}
        />
      </Row>
    </Stack>
  );
}

interface RecurrenceRowProps {
  recurrence: Recurrence | null;
  archived: boolean;
  onChange: (recurrence: Recurrence | null) => void;
}

/** brief 8.7: the «Повтор» popover is 288 px wide. */
const RECURRENCE_POPOVER_WIDTH = 288;

/**
 * RecurrenceRow is the phase P row «Повтор» of brief 8.1: a Button like «Срок»
 * with the rule label, or `task.noRecurrence` without a Recurrence. The
 * «Повтор» popover of 8.7 stays open while the Owner picks.
 */
function RecurrenceRow({ recurrence, archived, onChange }: RecurrenceRowProps) {
  const [open, setOpen] = useState(false);

  return (
    <Row label={t('task.recurrence')}>
      <Popover
        position="bottom-end"
        offset={8}
        width={RECURRENCE_POPOVER_WIDTH}
        opened={open}
        onChange={setOpen}
        trapFocus
      >
        <Popover.Target>
          <Button
            style={{ flex: 1 }}
            variant="default"
            justify="flex-start"
            leftSection={<Repeat size={16} />}
            disabled={archived}
            onClick={() => setOpen((value) => !value)}
          >
            {recurrenceLabel(recurrence)}
          </Button>
        </Popover.Target>
        <Popover.Dropdown p={12}>
          <RecurrencePicker value={recurrence} onChange={onChange} />
        </Popover.Dropdown>
      </Popover>
    </Row>
  );
}

interface PlanRowProps {
  planDate: string | null;
  archived: boolean;
  onPick: (planDate: string | null) => void;
}

/**
 * PlanRow is the phase C1 row «План» of brief 8.1: a Button like «Срок» with
 * the Plan date in the P-7 date display and in text color, because a Plan
 * date has no state colors; without one `task.notPlanned`. The «План» popover
 * of 8.6 saves a pick at once and closes.
 */
function PlanRow({ planDate, archived, onPick }: PlanRowProps) {
  const timeZone = useOwnerTimeZone();
  const [open, setOpen] = useState(false);

  return (
    <Row label={t('task.plan')}>
      <Popover position="bottom-end" offset={8} opened={open} onChange={setOpen} trapFocus>
        <Popover.Target>
          <Button
            style={{ flex: 1 }}
            variant="default"
            justify="flex-start"
            leftSection={<CalendarDays size={16} />}
            disabled={archived}
            onClick={() => setOpen((value) => !value)}
          >
            {planDate === null
              ? t('task.notPlanned')
              : formatDeadline(planDate, null, timeZone, Date.now())}
          </Button>
        </Popover.Target>
        <Popover.Dropdown>
          <PlanPicker
            value={planDate}
            onPick={(value) => {
              setOpen(false);
              onPick(value);
            }}
          />
        </Popover.Dropdown>
      </Popover>
    </Row>
  );
}

/** The «Важность» value `null` of P-23 («По тегам») in the SegmentedControl. */
const INHERIT = 'inherit';

/** P-23: the four values of «Важность», in the order of brief 8.1. */
const IMPORTANCE_OPTIONS: { value: Importance | typeof INHERIT; label: MessageKey }[] = [
  { value: INHERIT, label: 'task.importanceInherit' },
  { value: 'low', label: 'task.importanceLow' },
  { value: 'normal', label: 'task.importanceNormal' },
  { value: 'high', label: 'task.importanceHigh' },
];

/** P-23: a Task has at most 10 Tags; a Tag name has at most 40 characters. */
const MAX_TAGS = 10;
const TAG_NAME_MAX_LENGTH = 40;

interface TagRowsProps {
  task: PlannedTask;
  archived: boolean;
  autosave: TaskAutosave;
}

/**
 * TagRows are the phase B rows of brief 8.1: «Важность», its label on its own
 * 24 px line over a full-width `SegmentedControl`, and «Теги», a `TagsInput`
 * with the Tags not attached yet as suggestions (8.8). Each change saves at
 * once; a new name creates the Tag first (P-23). Neither field is guarded by
 * `version` (api-planned.md B/8).
 */
function TagRows({ task, archived, autosave }: TagRowsProps) {
  const queryClient = useQueryClient();
  const tags = useListTags();
  const all = tags.data ?? [];
  const attached = (task.tagIds ?? [])
    .map((id) => all.find((tag) => tag.id === id)?.name)
    .filter((name) => name !== undefined);
  const [tooLong, setTooLong] = useState(false);

  function save(patch: Omit<PlannedTaskPatch, 'version'>): void {
    void autosave.save(patch as TaskFieldsPatch);
  }

  async function changeTags(names: string[]): Promise<void> {
    const fresh = names.find((name) => name.trim().length > TAG_NAME_MAX_LENGTH);
    setTooLong(fresh !== undefined);

    if (fresh !== undefined) {
      return;
    }

    const ids: number[] = [];

    for (const name of names) {
      const known = all.find((tag) => tag.name.toLowerCase() === name.trim().toLowerCase());

      if (known !== undefined) {
        ids.push(known.id);
        continue;
      }

      try {
        ids.push((await createTag({ name: name.trim() })).id);
      } catch (failure) {
        notifications.show({ color: 'red', message: errorMessage(failure) });

        return;
      }
    }

    void queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
    save({ tagIds: ids });
  }

  const error = tooLong
    ? t('errors.field.too_long')
    : attached.length >= MAX_TAGS
      ? t('task.tooManyTags')
      : undefined;

  return (
    <>
      <Box>
        <Group h={24} align="center">
          <Text fz="sm" lh="sm" c="dimmed">
            {t('task.importance')}
          </Text>
        </Group>
        <SegmentedControl
          size="xs"
          fullWidth
          disabled={archived}
          aria-label={t('task.importance')}
          value={task.importance ?? INHERIT}
          data={IMPORTANCE_OPTIONS.map((option) => ({
            value: option.value,
            label: t(option.label),
          }))}
          onChange={(value) => {
            save({ importance: value === INHERIT ? null : (value as Importance) });
          }}
        />
      </Box>
      {/* 8 px under the SegmentedControl: the TagsInput border would touch it. */}
      <Group gap="sm" wrap="nowrap" mih={36} mt={8} align="flex-start">
        <Box w={LABEL_WIDTH} pt={9} style={{ flexShrink: 0 }}>
          <Text fz="sm" lh="sm" c="dimmed">
            {t('task.tags')}
          </Text>
        </Box>
        <TagsInput
          style={{ flex: 1, minWidth: 0 }}
          aria-label={t('task.tags')}
          placeholder={attached.length === 0 ? t('task.addTag') : undefined}
          disabled={archived}
          maxTags={MAX_TAGS}
          acceptValueOnBlur={false}
          value={attached}
          data={all.filter((tag) => !attached.includes(tag.name)).map((tag) => tag.name)}
          error={error}
          onChange={(names) => {
            void changeTags(names);
          }}
        />
      </Group>
    </>
  );
}
