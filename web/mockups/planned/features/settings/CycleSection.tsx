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
import { errorMessage } from '@product/api/errors';
import { periodRangeText } from '@product/features/plan/DayRulesDialog';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import {
  EditTimeEntryButton,
  stoppableProps,
  useRowActionsVisible,
} from '@product/features/time/TimeEntryRow';
import { plural } from '@product/i18n/plural';
import { calendarLabelFormats, formatDeadline, todayLocal } from '@product/lib/dates';
import { useIsTouchLayout } from '@product/lib/useIsMobile';
import { useQueryClient } from '@tanstack/react-query';
import { Plus, Trash } from 'lucide-react';
import { useEffect, useState } from 'react';
import {
  type Cycle,
  type CyclePatch,
  type CyclePeriod,
  createCyclePeriod,
  deleteCycleData,
  deleteCyclePeriod,
  getGetCycleQueryKey,
  updateCycle,
  updateCyclePeriod,
  useGetCycle,
} from '../../api/cycle';
import { type Tag, useListTags } from '../../api/tags';
import { ru } from '../../src/i18n/ru';
import { format, t } from '../../src/i18n/t';

/** The widths of brief 10.5 «Цикл». */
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
 * CycleSection is the Settings section «Цикл» of P-29 and brief 10.5 (phase D,
 * task 050): the switch «Учитывать цикл», drawn as «Тихие часы»; while it is
 * on, the usual lengths, «Даты цикла» newest first, the Tag mapping; and,
 * while any Cycle data exists, «Удалить все данные цикла» with the confirm of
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

  const refresh = () => void queryClient.invalidateQueries({ queryKey: getGetCycleQueryKey() });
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

/** A day count of brief 10.5: a 120 px `NumberInput` with «д» at the right, saved on blur. */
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
 * «Даты цикла» of brief 10.5: 32 px rows, newest first, each with the period
 * as the Timesheet week label and pencil and trash; under them «+ Начало
 * цикла», which adds a row of «Начало» and «Конец» saved once «Начало» is set.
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

/** One recorded period: «16–19 сент.» or «с 16 сент.», pencil and trash as the Time entry rows. */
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
 * The inputs of a new or edited period (brief 10.5): «Начало» (required) and
 * «Конец» (optional) of 9.18, today or earlier (F-14); saved once «Начало» is
 * set and on each later change.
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
 * The Tag mapping of P-29 and brief 10.5: «Дни менструации → тег …» and
 * «За N дней до начала → тег …», N in its one/few/many form (the letter N
 * while empty), each with one Tag; a new name creates a Tag on Enter (12.1 #19).
 */
function TagMapping({ cycle, tags, onSave }: TagMappingProps) {
  const names = tags.map((tag) => tag.name);
  const nameOf = (id: number | null) =>
    id === null ? [] : tags.filter((tag) => tag.id === id).map((tag) => tag.name);
  const [periodTag, setPeriodTag] = useState(nameOf(cycle.periodTagId));
  const [preTag, setPreTag] = useState(nameOf(cycle.preTagId));
  const [preDays, setPreDays] = useState<string | number>(cycle.preDays ?? '');
  const forms = ru.settings.cycle.preTag;
  const preLabel =
    typeof preDays === 'number'
      ? format(plural(preDays, forms), { n: preDays })
      : format(forms[2], { n: 'N' });
  // The id of a chosen name; a name without a Tag is sent once the Tag exists.
  const idOf = (value: string[]) => tags.find((tag) => tag.name === value[0])?.id ?? null;

  return (
    <>
      <TagsInput
        label={t('settings.cycle.periodTag')}
        maxTags={1}
        data={names}
        value={periodTag}
        styles={{ wrapper: { width: TAG_WIDTH }, inputField: { minWidth: TAG_FIELD_MIN_WIDTH } }}
        onChange={(value) => {
          setPeriodTag(value);
          onSave({ periodTagId: idOf(value) });
        }}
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
            onChange={(value) => {
              setPreTag(value);
              onSave({ preTagId: idOf(value) });
            }}
          />
        </Group>
      </Input.Wrapper>
    </>
  );
}
