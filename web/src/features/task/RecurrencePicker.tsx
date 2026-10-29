import { Chip, Group, NumberInput, Radio, Stack } from '@mantine/core';
import { useState } from 'react';
import type { IsoWeekday, Recurrence, RecurrenceKind } from '../../api/gen/model';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format, t } from '../../i18n/t';

/*
 * The `task.recurrence` picker (P-27, brief 8.7): the Task modal row
 * `task.recurrence` shows it in a Popover.
 */

/** The `Radio` value of `task.noRecurrence`; the other values are the `RecurrenceKind`s. */
const NONE = 'none';

/** P-27: the N of `task.recurrenceAfter`, 1 to 365 (block P/1). */
const MIN_DAYS = 1;
const MAX_DAYS = 365;

/** brief 8.7: the N field, 120 px. */
const daysWidth = 120;

/** The weekdays of P-24, Monday first: `plan.weekdayNames` by ISO number. */
const WEEKDAYS: IsoWeekday[] = [1, 2, 3, 4, 5, 6, 7];

/** afterCompletionLabel is `task.recurrenceAfter` with N in its one/few/many form. */
function afterCompletionLabel(days: number): string {
  return format(plural(days, ru.task.recurrenceAfter), { n: days });
}

/**
 * recurrenceLabel is the text of the `task.recurrence` row (brief 8.1): the
 * rule label, or `task.noRecurrence` without a Recurrence.
 */
export function recurrenceLabel(recurrence: Recurrence | null): string {
  if (recurrence === null) {
    return t('task.noRecurrence');
  }

  switch (recurrence.kind) {
    case 'daily':
      return t('task.recurrenceDaily');
    case 'weekdays':
      return t('task.recurrenceWeekdays');
    case 'monthly':
      return t('task.recurrenceMonthly');
    default:
      return afterCompletionLabel(recurrence.intervalDays ?? MIN_DAYS);
  }
}

export interface RecurrencePickerProps {
  value: Recurrence | null;
  /** Saves a new Recurrence; `null` clears it. */
  onChange: (recurrence: Recurrence | null) => void;
}

/**
 * RecurrencePicker is the body of the `task.recurrence` popover (brief 8.7):
 * the five rules as a vertical `Radio.Group`, the weekday Chips under
 * `task.recurrenceWeekdays` and the N field under `task.recurrenceAfter` while
 * they are checked. Each change saves at once; `task.recurrenceWeekdays` saves
 * once a weekday is checked, and until then the Task keeps its old rule
 * (12.1 #27).
 */
export function RecurrencePicker({ value, onChange }: RecurrencePickerProps) {
  const [kind, setKind] = useState<RecurrenceKind | typeof NONE>(value?.kind ?? NONE);
  const [weekdays, setWeekdays] = useState<IsoWeekday[]>(value?.weekdays ?? []);
  // 12.1 #27: N starts at 1.
  const [days, setDays] = useState(value?.intervalDays ?? MIN_DAYS);

  function pick(next: RecurrenceKind | typeof NONE): void {
    setKind(next);

    switch (next) {
      case NONE:
        onChange(null);
        break;
      case 'weekdays':
        if (weekdays.length > 0) {
          onChange({ kind: next, weekdays, intervalDays: null });
        }
        break;
      case 'after_completion':
        onChange({ kind: next, weekdays: [], intervalDays: days });
        break;
      default:
        onChange({ kind: next, weekdays: [], intervalDays: null });
    }
  }

  return (
    <Radio.Group value={kind} onChange={(next) => pick(next as RecurrenceKind | typeof NONE)}>
      <Stack gap={10}>
        <Radio value={NONE} label={t('task.noRecurrence')} />
        <Radio value="daily" label={t('task.recurrenceDaily')} />
        <Radio value="weekdays" label={t('task.recurrenceWeekdays')} />
        {kind === 'weekdays' ? (
          <Chip.Group
            multiple
            value={weekdays.map(String)}
            onChange={(values) => {
              const next = values.map(Number).sort((a, b) => a - b) as IsoWeekday[];
              setWeekdays(next);

              if (next.length > 0) {
                onChange({ kind: 'weekdays', weekdays: next, intervalDays: null });
              }
            }}
          >
            <Group gap={4} mt={-2}>
              {WEEKDAYS.map((day) => (
                <Chip
                  key={day}
                  value={String(day)}
                  size="xs"
                  // brief 8.7: padding 0 8 instead of 0 16, so seven fit in 264 px.
                  styles={{ label: { paddingInline: 8 } }}
                >
                  {ru.plan.weekdayNames[day - 1]}
                </Chip>
              ))}
            </Group>
          </Chip.Group>
        ) : null}
        <Radio value="monthly" label={t('task.recurrenceMonthly')} />
        <Radio value="after_completion" label={afterCompletionLabel(days)} />
        {kind === 'after_completion' ? (
          <NumberInput
            w={daysWidth}
            mt={-2}
            aria-label={t('task.recurrenceDays')}
            min={MIN_DAYS}
            max={MAX_DAYS}
            allowDecimal={false}
            allowNegative={false}
            clampBehavior="strict"
            value={days}
            onChange={(next) => {
              if (typeof next !== 'number' || next < MIN_DAYS) {
                return;
              }

              setDays(next);
              onChange({ kind: 'after_completion', weekdays: [], intervalDays: next });
            }}
          />
        ) : null}
      </Stack>
    </Radio.Group>
  );
}
