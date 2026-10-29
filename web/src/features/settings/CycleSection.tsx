import {
  ActionIcon,
  Box,
  Button,
  Group,
  Input,
  NumberInput,
  Stack,
  Switch,
  TagsInput,
  Text,
  Title,
  Tooltip,
} from '@mantine/core';
import { DatePickerInput } from '@mantine/dates';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Plus, Trash } from 'lucide-react';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import {
  createCyclePeriod,
  deleteCycleData,
  deleteCyclePeriod,
  getGetCycleQueryKey,
  updateCycle,
  updateCyclePeriod,
  useGetCycle,
} from '../../api/gen/endpoints/cycle/cycle';
import { getListTagsQueryKey, useListTags } from '../../api/gen/endpoints/tags/tags';
import type { Cycle, CyclePatch, CyclePeriod, Tag } from '../../api/gen/model';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format, t } from '../../i18n/t';
import { calendarLabelFormats, formatDeadline, todayLocal } from '../../lib/dates';
import { useIsTouchLayout } from '../../lib/useIsMobile';
import { periodRangeText } from '../plan/DayRulesDialog';
import { EditTimeEntryButton, stoppableProps, useRowActionsVisible } from '../time/TimeEntryRow';
import { useOwnerTimeZone } from './ownerTimeZone';

/** The widths of brief 10.5 `settings.cycle.title`. */
const LENGTH_WIDTH = 120;
const TAG_WIDTH = 200;
const DAYS_WIDTH = 80;
const DATE_WIDTH = 196;
/**
 * The stock field of a `TagsInput` keeps 100 px beside its pills, so at 200 px
 * one Tag pill would push it to a second line (README §3).
 */
const TAG_FIELD_MIN_WIDTH = 40;

/**
 * CycleSection is the Settings section `settings.cycle.title` of P-29 and
 * brief 10.5 (phase D): the switch `settings.cycle.enabled`, drawn as
 * `settings.notifications.quiet`; while it is on, the usual lengths,
 * `settings.cycle.dates` newest first, the Tag mapping; and, while any Cycle
 * data exists, `settings.cycle.deleteAll` with the confirm of
 * 9.21 (12.1 #28). Every field saves at once.
 */
export function CycleSection() {
  const cycle = useGetCycle();
  const tags = useListTags();

  if (cycle.data === undefined || tags.data === undefined) {
    return null;
  }

  return <CycleFields cycle={cycle.data} tags={tags.data} />;
}

function CycleFields({ cycle, tags }: { cycle: Cycle; tags: Tag[] }) {
  const queryClient = useQueryClient();
  const [enabled, setEnabled] = useState(cycle.enabled);

  useEffect(() => setEnabled(cycle.enabled), [cycle.enabled]);

  // The Tags section on the same page reads `usedByCycle` (P-23), so a Cycle
  // write refetches the Tags too.
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: getGetCycleQueryKey() });
    void queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
  };
  const fail = (failure: unknown) =>
    notifications.show({ color: 'red', message: errorMessage(failure) });
  const save = (patch: CyclePatch) => {
    updateCycle(patch).then(refresh, fail);
  };
  const hasData = cycle.periods.length > 0 || cycle.periodTagId !== null || cycle.preTagId !== null;

  function confirmDelete() {
    modals.openConfirmModal({
      size: 'sm',
      title: t('settings.cycle.deleteTitle'),
      children: (
        <Text fz="md" lh="md">
          {t('settings.cycle.deleteText')}
        </Text>
      ),
      labels: { confirm: t('common.delete'), cancel: t('common.cancel') },
      confirmProps: { color: 'red' },
      onConfirm: () => {
        deleteCycleData().then(refresh, fail);
      },
    });
  }

  return (
    <Box>
      <Title order={2}>{t('settings.cycle.title')}</Title>
      <Stack gap={12} mt={12}>
        <Switch
          label={t('settings.cycle.enabled')}
          checked={enabled}
          onChange={(event) => {
            const next = event.currentTarget.checked;
            setEnabled(next);
            save({ enabled: next });
          }}
        />
        {enabled ? (
          <>
            <Group gap={12} align="flex-start">
              <DaysInput
                label={t('settings.cycle.usualLength')}
                value={cycle.usualLengthDays}
                min={15}
                max={99}
                onCommit={(value) => save({ usualLengthDays: value })}
              />
              <DaysInput
                label={t('settings.cycle.usualPeriod')}
                value={cycle.usualPeriodDays}
                min={1}
                max={14}
                onCommit={(value) => save({ usualPeriodDays: value })}
              />
            </Group>
            <CycleDates periods={cycle.periods} onChange={refresh} onError={fail} />
            <TagMapping cycle={cycle} tags={tags} onSave={save} />
          </>
        ) : null}
        {hasData ? (
          <Button
            variant="default"
            w="fit-content"
            leftSection={<Trash size={16} />}
            vars={() => ({ root: { '--button-color': 'var(--mantine-color-red-text)' } })}
            onClick={confirmDelete}
          >
            {t('settings.cycle.deleteAll')}
          </Button>
        ) : null}
      </Stack>
    </Box>
  );
}

interface DaysInputProps {
  label: string;
  value: number;
  min: number;
  max: number;
  onCommit: (value: number) => void;
}

/**
 * A day count of brief 10.5: a 120 px `NumberInput` with `settings.cycle.dayUnit` at the
 * right, saved on blur.
 */
function DaysInput({ label, value, min, max, onCommit }: DaysInputProps) {
  const [draft, setDraft] = useState<string | number>(value);

  useEffect(() => setDraft(value), [value]);

  return (
    <NumberInput
      label={label}
      value={draft}
      min={min}
      max={max}
      allowDecimal={false}
      allowNegative={false}
      clampBehavior="blur"
      rightSection={
        <Text fz="sm" c="dimmed">
          {t('settings.cycle.dayUnit')}
        </Text>
      }
      rightSectionPointerEvents="none"
      styles={{ wrapper: { width: LENGTH_WIDTH } }}
      onChange={setDraft}
      onBlur={() => {
        if (typeof draft === 'number' && draft !== value) {
          onCommit(draft);
        } else {
          setDraft(value);
        }
      }}
    />
  );
}

interface CycleDatesProps {
  periods: CyclePeriod[];
  onChange: () => void;
  onError: (failure: unknown) => void;
}

/**
 * `settings.cycle.dates` of brief 10.5: 32 px rows, newest first, each with
 * the period as the Timesheet week label and pencil and trash; under them
 * `settings.cycle.addStart` with a plus, which adds a row of `plan.start` and
 * `plan.end` saved once `plan.start` is set.
 */
function CycleDates({ periods, onChange, onError }: CycleDatesProps) {
  const [editing, setEditing] = useState<number | 'new' | null>(null);
  const done = () => {
    setEditing(null);
    onChange();
  };

  return (
    <Input.Wrapper label={t('settings.cycle.dates')}>
      <Stack gap={0} mt={4}>
        {editing === 'new' ? (
          <PeriodFields
            period={null}
            onSave={(start, end) =>
              createCyclePeriod({ startDate: start, ...(end === null ? {} : { endDate: end }) })
                .then(done)
                .catch(onError)
            }
            onCancel={() => setEditing(null)}
          />
        ) : null}
        {periods.map((period) =>
          editing === period.id ? (
            <PeriodFields
              key={period.id}
              period={period}
              onSave={(start, end) =>
                updateCyclePeriod(period.id, { startDate: start, endDate: end })
                  .then(done)
                  .catch(onError)
              }
              onCancel={() => setEditing(null)}
            />
          ) : (
            <PeriodRow
              key={period.id}
              period={period}
              onEdit={() => setEditing(period.id)}
              onDelete={() => deleteCyclePeriod(period.id).then(onChange, onError)}
            />
          ),
        )}
        <Button
          size="compact-sm"
          variant="subtle"
          w="fit-content"
          mt={4}
          leftSection={<Plus size={14} />}
          onClick={() => setEditing('new')}
        >
          {t('settings.cycle.addStart')}
        </Button>
      </Stack>
    </Input.Wrapper>
  );
}

interface PeriodRowProps {
  period: CyclePeriod;
  onEdit: () => void;
  onDelete: () => void;
}

/**
 * One recorded period as `periodRangeText` writes it (a range, or `plan.openRange`
 * without an end), pencil and trash as the Time entry rows.
 */
function PeriodRow({ period, onEdit, onDelete }: PeriodRowProps) {
  const tz = useOwnerTimeZone();
  const touch = useIsTouchLayout();
  const { ref, visible } = useRowActionsVisible<HTMLDivElement>();
  const currentYear = Number(todayLocal(tz, Date.now()).slice(0, 4));

  return (
    <Group ref={ref} h={32} gap={12} wrap="nowrap" data-cycle-period={period.startDate}>
      <Text fz={13} lh="20px" style={{ fontVariantNumeric: 'tabular-nums' }}>
        {periodRangeText(period.startDate, period.endDate, currentYear)}
      </Text>
      <Group
        gap={4}
        wrap="nowrap"
        style={{ opacity: visible || touch ? 1 : 0, transition: 'opacity 100ms' }}
      >
        <EditTimeEntryButton onClick={onEdit} />
        {/* No confirm: brief 10.5 gives the period row no delete question (README §3). */}
        <Tooltip label={t('common.delete')}>
          <ActionIcon
            size="sm"
            aria-label={t('common.delete')}
            onClick={onDelete}
            {...stoppableProps}
          >
            <Trash size={16} />
          </ActionIcon>
        </Tooltip>
      </Group>
    </Group>
  );
}

interface PeriodFieldsProps {
  period: CyclePeriod | null;
  onSave: (start: string, end: string | null) => void;
  onCancel: () => void;
}

/**
 * The inputs of a new or edited period (brief 10.5): `plan.start` (required)
 * and `plan.end` (optional) of 9.18, today or earlier (F-14); saved once
 * `plan.start` is set and on each later change.
 */
function PeriodFields({ period, onSave, onCancel }: PeriodFieldsProps) {
  const tz = useOwnerTimeZone();
  const today = todayLocal(tz, Date.now());
  const [start, setStart] = useState<string | null>(period?.startDate ?? null);
  const [end, setEnd] = useState<string | null>(period?.endDate ?? null);
  const formatDate = ({ date }: { date: unknown }) =>
    date ? formatDeadline(String(date), null, tz, Date.now()) : '';

  return (
    <Group gap={12} wrap="wrap" align="flex-start" py={4}>
      <DatePickerInput
        w={{ base: '100%', sm: DATE_WIDTH }}
        label={t('plan.start')}
        required
        maxDate={today}
        valueFormatter={formatDate}
        value={start}
        onChange={(value) => {
          setStart(value);
          if (value === null) {
            onCancel();
          } else {
            onSave(value, end);
          }
        }}
        {...calendarLabelFormats}
      />
      <DatePickerInput
        w={{ base: '100%', sm: DATE_WIDTH }}
        label={t('plan.end')}
        placeholder={t('plan.noEnd')}
        clearable
        disabled={start === null}
        minDate={start ?? undefined}
        maxDate={today}
        valueFormatter={formatDate}
        value={end}
        onChange={(value) => {
          setEnd(value);
          if (start !== null) {
            onSave(start, value);
          }
        }}
        {...calendarLabelFormats}
      />
    </Group>
  );
}

interface TagMappingProps {
  cycle: Cycle;
  tags: Tag[];
  onSave: (patch: CyclePatch) => void;
}

/**
 * The Tag mapping of P-29 and brief 10.5: `settings.cycle.periodTag` and
 * `settings.cycle.preTag`, N in its one/few/many form (the letter N
 * while empty), each with one existing Tag. A name that matches no Tag
 * (ignoring case) is not taken: P-23 lets only the Task modal create a Tag,
 * and 12.1 #19 waits for the Owner (brief 12.3, Open).
 */
function TagMapping({ cycle, tags, onSave }: TagMappingProps) {
  const names = tags.map((tag) => tag.name);
  const nameOf = (id: number | null) =>
    id === null ? [] : tags.filter((tag) => tag.id === id).map((tag) => tag.name);
  const [periodTag, setPeriodTag] = useState(nameOf(cycle.periodTagId));
  const [preTag, setPreTag] = useState(nameOf(cycle.preTagId));
  const [preDays, setPreDays] = useState<string | number>(cycle.preDays ?? '');

  // A Tag delete in the Tags section clears the mapping on the server (P-23);
  // the refetched Cycle then empties the field.
  useEffect(() => {
    const names = (id: number | null) => tags.filter((tag) => tag.id === id).map((tag) => tag.name);

    setPeriodTag(names(cycle.periodTagId));
    setPreTag(names(cycle.preTagId));
  }, [cycle.periodTagId, cycle.preTagId, tags]);
  const forms = ru.settings.cycle.preTag;
  const preLabel =
    typeof preDays === 'number'
      ? format(plural(preDays, forms), { n: preDays })
      : format(forms[2], { n: 'N' });
  /**
   * choose saves the field value: none clears the mapping, an existing Tag
   * (ignoring case) is shown by its own name and saved by id, and a new name
   * changes nothing and sends nothing.
   */
  const choose = (
    value: string[],
    show: (names: string[]) => void,
    field: 'periodTagId' | 'preTagId',
  ) => {
    const name = value[0];

    if (name === undefined) {
      show([]);
      onSave({ [field]: null });

      return;
    }

    const tag = tags.find((item) => item.name.toLowerCase() === name.trim().toLowerCase());

    if (tag !== undefined) {
      show([tag.name]);
      onSave({ [field]: tag.id });
    }
  };

  return (
    <>
      <TagsInput
        label={t('settings.cycle.periodTag')}
        maxTags={1}
        data={names}
        value={periodTag}
        styles={{ wrapper: { width: TAG_WIDTH }, inputField: { minWidth: TAG_FIELD_MIN_WIDTH } }}
        onChange={(value) => choose(value, setPeriodTag, 'periodTagId')}
      />
      <Input.Wrapper label={preLabel}>
        <Group gap={8} wrap="nowrap" align="flex-start" mt={4}>
          <NumberInput
            w={DAYS_WIDTH}
            aria-label={t('task.recurrenceDays')}
            value={preDays}
            min={1}
            max={14}
            allowDecimal={false}
            allowNegative={false}
            clampBehavior="blur"
            onChange={setPreDays}
            onBlur={() => onSave({ preDays: typeof preDays === 'number' ? preDays : null })}
          />
          <TagsInput
            w={TAG_WIDTH}
            aria-label={preLabel}
            styles={{ inputField: { minWidth: TAG_FIELD_MIN_WIDTH } }}
            maxTags={1}
            data={names}
            value={preTag}
            onChange={(value) => choose(value, setPreTag, 'preTagId')}
          />
        </Group>
      </Input.Wrapper>
    </>
  );
}
