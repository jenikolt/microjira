import {
  ActionIcon,
  Box,
  Button,
  Chip,
  Group,
  getDefaultZIndex,
  Input,
  Modal,
  Popover,
  Stack,
  TagsInput,
  Text,
  TextInput,
  Tooltip,
} from '@mantine/core';
import { DatePickerInput } from '@mantine/dates';
import { notifications } from '@mantine/notifications';
import { type QueryClient, useQueryClient } from '@tanstack/react-query';
import dayjs from 'dayjs';
import { Pencil, Plus, Trash } from 'lucide-react';
import { type KeyboardEvent, useState } from 'react';
import { errorMessage, fieldErrorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import {
  createDayRule,
  deleteDayRule,
  getListDayRulesQueryKey,
  updateDayRule,
  useListDayRules,
} from '../../api/gen/endpoints/day-rules/day-rules';
import {
  getGetSettingsQueryKey,
  updateSettings,
  useGetSettings,
} from '../../api/gen/endpoints/settings/settings';
import { createTag, getListTagsQueryKey, useListTags } from '../../api/gen/endpoints/tags/tags';
import type {
  DayRule,
  DayRuleCreate,
  DayRulePatch,
  FieldCode,
  IsoWeekday,
  Tag,
} from '../../api/gen/model';
import { ru } from '../../i18n/ru';
import { t } from '../../i18n/t';
import { calendarLabelFormats, formatDeadline, todayLocal } from '../../lib/dates';
import { formatDuration, parseDuration } from '../../lib/duration';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { stoppableProps, useRowActionsVisible } from '../time/TimeEntryRow';
import { invalidatePlanQueries } from './planCache';

/** The width of the duration fields (brief 9.17, 9.18). */
const DURATION_WIDTH = 160;

/** P-24: the Day capacity setting is 1 min to 24 h; a rule's own one may be 0. */
const MAX_CAPACITY = 1440;

/** The P-7 day-month form, the year only outside the current one; never `deadline.today`. */
function dayMonth(date: string, currentYear: number): string {
  const day = dayjs(date).locale('ru');
  return day.format(day.year() === currentYear ? 'D MMM' : 'D MMM YYYY');
}

/**
 * The date part of the details (brief 9.17): one date, a range as the
 * Timesheet week label, or `plan.openRange`.
 */
function rangeText(rule: DayRule, currentYear: number): string | null {
  return rule.startDate === null
    ? null
    : periodRangeText(rule.startDate, rule.endDate, currentYear);
}

/**
 * periodRangeText is a date range as the Timesheet week label, or
 * `plan.openRange` without an end (brief 9.17).
 */
export function periodRangeText(start: string, end: string | null, currentYear: number): string {
  if (end === null) {
    return t('plan.openRange', { date: dayMonth(start, currentYear) });
  }
  if (end === start) {
    return dayMonth(start, currentYear);
  }

  const first = dayjs(start);
  const last = dayjs(end);
  if (first.year() === last.year() && first.month() === last.month()) {
    return `${first.format('D')}–${dayMonth(end, currentYear)}`;
  }
  return `${dayMonth(start, currentYear)} – ${dayMonth(end, currentYear)}`;
}

/** The details of a rule row: weekdays, then the dates, then its own Day capacity, `plan.detailSeparator` between. */
function ruleDetails(rule: DayRule, currentYear: number): string {
  const parts: string[] = [];

  if (rule.weekdays.length > 0) {
    parts.push(
      rule.weekdays.map((day) => ru.plan.weekdayNames[day - 1]).join(t('plan.weekdaySeparator')),
    );
  }

  const range = rangeText(rule, currentYear);
  if (range !== null) {
    parts.push(range);
  }
  if (rule.capacityMinutes !== null) {
    parts.push(formatDuration(rule.capacityMinutes));
  }

  return parts.join(t('plan.detailSeparator'));
}

/**
 * The cache rule of a Day rule write: every Day plan, the Day rules and the
 * Tags (their `dayRuleCount`).
 */
function invalidateDayRules(queryClient: QueryClient): void {
  invalidatePlanQueries(queryClient);
  void queryClient.invalidateQueries({ queryKey: getListDayRulesQueryKey() });
  void queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
}

export interface DayRulesDialogProps {
  opened: boolean;
  onClose: () => void;
}

/**
 * DayRulesDialog is `plan.dayRules` of brief 9.17 (P-24, 12.1 #29) with the
 * Day rule editor of 9.18 over it: the Day capacity setting, the Day rules in
 * creation order with pencil and trash, `plan.rule`. No footer: every change
 * saves at once. The editor is a second Modal one layer up, with the only
 * overlay, so 9.17 stays visible under it: the stock `Modal.Stack` of Mantine
 * 9.7.2 hides the lower Modal (README §3).
 */
export function DayRulesDialog({ opened, onClose }: DayRulesDialogProps) {
  const tz = useOwnerTimeZone();
  const queryClient = useQueryClient();
  const settings = useGetSettings();
  const rules = useListDayRules({ query: { enabled: opened } });
  const tags = useListTags({ query: { enabled: opened } });
  const names = new Map((tags.data ?? []).map((tag) => [tag.id, tag.name]));
  const currentYear = dayjs(todayLocal(tz, Date.now())).year();
  const capacity = settings.data?.dayCapacityMinutes;
  /** The rule of the editor; `null` = a new rule. */
  const [editing, setEditing] = useState<DayRule | null>(null);
  const [editorOpened, setEditorOpened] = useState(false);

  const openEditor = (rule: DayRule | null) => {
    setEditing(rule);
    setEditorOpened(true);
  };

  const remove = (rule: DayRule) => {
    deleteDayRule(rule.id)
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => invalidateDayRules(queryClient));
  };

  return (
    <>
      <Modal
        opened={opened}
        onClose={onClose}
        size="md"
        title={t('plan.dayRules')}
        // While the editor is open it alone takes Esc, the focus and the overlay.
        closeOnEscape={!editorOpened}
        trapFocus={!editorOpened}
        withOverlay={!editorOpened}
      >
        <CapacityField key={capacity} capacity={capacity} />
        <Box mt={16}>
          {rules.data !== undefined && rules.data.length === 0 ? (
            <Text fz={12} lh="18px" c="dimmed">
              {t('plan.rulesEmpty')}
            </Text>
          ) : (
            (rules.data ?? []).map((rule) => (
              <RuleRow
                key={rule.id}
                name={names.get(rule.tagId) ?? ''}
                details={ruleDetails(rule, currentYear)}
                onEdit={() => openEditor(rule)}
                onDelete={() => remove(rule)}
              />
            ))
          )}
        </Box>
        <Button
          mt={8}
          size="compact-sm"
          variant="subtle"
          leftSection={<Plus size={14} />}
          onClick={() => openEditor(null)}
        >
          {t('plan.rule')}
        </Button>
      </Modal>
      <Modal
        opened={editorOpened}
        onClose={() => setEditorOpened(false)}
        size="md"
        centered
        zIndex={getDefaultZIndex('modal') + 1}
        title={editing === null ? t('plan.newRule') : t('plan.rule')}
      >
        <DayRuleEditor
          key={editing?.id ?? 'new'}
          rule={editing}
          tags={tags.data ?? []}
          capacity={capacity}
          onClose={() => setEditorOpened(false)}
        />
      </Modal>
    </>
  );
}

/**
 * CapacityField is `plan.dayCapacity` (brief 9.17): the P-9 duration, saved on
 * blur and Enter when it changed. 1 min to 24 h saves `dayCapacityMinutes`;
 * anything else shows `time.durationError` and saves nothing. The dialog
 * remounts it by `key` when the setting changes.
 */
function CapacityField({ capacity }: { capacity: number | undefined }) {
  const queryClient = useQueryClient();
  const [text, setText] = useState(capacity === undefined ? '' : formatDuration(capacity));
  const [invalid, setInvalid] = useState(false);

  const commit = () => {
    const minutes = parseDuration(text);

    if (minutes === null || minutes < 1 || minutes > MAX_CAPACITY) {
      setInvalid(true);
      return;
    }

    setInvalid(false);
    if (minutes === capacity) {
      setText(formatDuration(minutes));
      return;
    }

    updateSettings({ dayCapacityMinutes: minutes })
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetSettingsQueryKey() });
        invalidatePlanQueries(queryClient);
      });
  };

  return (
    <TextInput
      w={DURATION_WIDTH}
      label={t('plan.dayCapacity')}
      value={text}
      error={invalid ? t('time.durationError') : undefined}
      onChange={(event) => {
        setText(event.currentTarget.value);
        setInvalid(false);
      }}
      onBlur={commit}
      onKeyDown={(event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          commit();
        }
      }}
    />
  );
}

interface RuleRowProps {
  name: string;
  details: string;
  onEdit: () => void;
  onDelete: () => void;
}

/**
 * One Day rule: Tag name · details · pencil and trash, shown on hover and
 * focus-within on a desktop and always on a touch layout, as the Time entry rows.
 */
function RuleRow({ name, details, onEdit, onDelete }: RuleRowProps) {
  const { ref, visible } = useRowActionsVisible<HTMLDivElement>();
  const [confirming, setConfirming] = useState(false);

  return (
    <Group
      ref={ref}
      data-day-rule={name}
      h={40}
      gap={12}
      wrap="nowrap"
      style={{ borderBottom: '1px solid var(--mj-border)' }}
    >
      <Text fz={13} lh="20px" fw={500} w={120} truncate style={{ flexShrink: 0 }}>
        {name}
      </Text>
      <Text fz={12} lh="18px" c="dimmed" truncate style={{ flex: 1, minWidth: 0 }}>
        {details}
      </Text>
      <Group
        gap={4}
        wrap="nowrap"
        style={{ opacity: visible || confirming ? 1 : 0, transition: 'opacity 100ms' }}
      >
        <Tooltip label={t('time.edit')}>
          <ActionIcon size="sm" aria-label={t('time.edit')} onClick={onEdit}>
            <Pencil size={16} />
          </ActionIcon>
        </Tooltip>
        <Popover opened={confirming} onChange={setConfirming} position="bottom-end" trapFocus>
          <Popover.Target>
            <Tooltip label={t('common.delete')}>
              <ActionIcon
                size="sm"
                aria-label={t('common.delete')}
                onClick={() => setConfirming((open) => !open)}
                {...stoppableProps}
              >
                <Trash size={16} />
              </ActionIcon>
            </Tooltip>
          </Popover.Target>
          <Popover.Dropdown>
            <Stack gap="xs">
              <Text fz="sm" lh="sm">
                {t('plan.deleteRule')}
              </Text>
              <Group gap="xs" wrap="nowrap" justify="flex-end">
                <Button size="compact-sm" variant="default" onClick={() => setConfirming(false)}>
                  {t('common.cancel')}
                </Button>
                <Button
                  size="compact-sm"
                  color="red"
                  onClick={() => {
                    setConfirming(false);
                    onDelete();
                  }}
                >
                  {t('common.delete')}
                </Button>
              </Group>
            </Stack>
          </Popover.Dropdown>
        </Popover>
      </Group>
    </Group>
  );
}

/** The fields of the editor that a 400 answer can name. */
type RuleField = 'tagId' | 'weekdays' | 'startDate' | 'endDate' | 'capacityMinutes';

const RULE_FIELDS: RuleField[] = ['tagId', 'weekdays', 'startDate', 'endDate', 'capacityMinutes'];

/** The P-9 own Day capacity: empty = none (`null`), else 0 to 24 h; `undefined` = invalid. */
function parseOwnCapacity(text: string): number | null | undefined {
  if (text.trim() === '') {
    return null;
  }

  const minutes = parseDuration(text);

  return minutes === null || minutes > MAX_CAPACITY ? undefined : minutes;
}

/** The weekdays of the Chips, ascending. */
function weekdayValues(values: string[]): IsoWeekday[] {
  return values.map(Number).sort((a, b) => a - b);
}

interface DayRuleEditorProps {
  rule: DayRule | null;
  tags: Tag[];
  /** The Day capacity setting: the placeholder of `plan.ownCapacity`. */
  capacity: number | undefined;
  onClose: () => void;
}

/**
 * DayRuleEditor is the body of brief 9.18: `plan.ruleTag` (one Tag; Enter on a
 * new name creates it, 12.1 #19), `plan.weekdays`, `plan.start` and
 * `plan.end`, `plan.ownCapacity`, and the footer, whose save stays disabled
 * until the Tag and a weekday or `plan.start` are set (P-24). A new rule sends
 * `createDayRule`; an edited one `updateDayRule` with the changed fields only
 * (A-7). A 400 shows its field errors; a success closes the editor.
 */
function DayRuleEditor({ rule, tags, capacity, onClose }: DayRuleEditorProps) {
  const queryClient = useQueryClient();
  const tagName = tags.find((tag) => tag.id === rule?.tagId)?.name;
  const [tag, setTag] = useState<{ id: number; name: string } | null>(
    rule === null || tagName === undefined ? null : { id: rule.tagId, name: tagName },
  );
  const [weekdays, setWeekdays] = useState<string[]>((rule?.weekdays ?? []).map(String));
  const [start, setStart] = useState<string | null>(rule?.startDate ?? null);
  const [end, setEnd] = useState<string | null>(rule?.endDate ?? null);
  const [own, setOwn] = useState(
    rule?.capacityMinutes == null ? '' : formatDuration(rule.capacityMinutes),
  );
  const [errors, setErrors] = useState<Partial<Record<RuleField, string>>>({});
  const [pending, setPending] = useState(false);
  const ready = tag !== null && (weekdays.length > 0 || start !== null) && !pending;
  const tz = useOwnerTimeZone();
  // The P-7 display, as the date of a Time entry (brief 9.18).
  const formatDate = ({ date }: { date: unknown }) =>
    date ? formatDeadline(String(date), null, tz, Date.now()) : '';

  const clearError = (field: RuleField) =>
    setErrors((current) => ({ ...current, [field]: undefined }));

  /** A picked name selects its Tag; a name of no Tag (ignoring case) creates it. */
  const pickTag = async (values: string[]) => {
    clearError('tagId');
    const name = values[0]?.trim();

    if (name === undefined || name === '') {
      setTag(null);
      return;
    }

    const known = tags.find((item) => item.name.toLowerCase() === name.toLowerCase());

    if (known !== undefined) {
      setTag({ id: known.id, name: known.name });
      return;
    }

    try {
      const created = await createTag({ name });
      setTag({ id: created.id, name: created.name });
      void queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
    } catch (failure) {
      if (failure instanceof ApiError && failure.code === 'name_taken') {
        setErrors((current) => ({ ...current, tagId: t('settings.tags.nameTaken') }));
      } else if (failure instanceof ApiError && failure.fieldErrors.name !== undefined) {
        setErrors((current) => ({
          ...current,
          tagId: fieldErrorMessage(failure.fieldErrors.name as FieldCode),
        }));
      } else {
        notifications.show({ color: 'red', message: errorMessage(failure) });
      }
    }
  };

  const submit = async () => {
    const ownMinutes = parseOwnCapacity(own);

    if (tag === null) {
      return;
    }
    if (ownMinutes === undefined) {
      setErrors((current) => ({ ...current, capacityMinutes: t('time.durationError') }));
      return;
    }

    const days = weekdayValues(weekdays);
    setPending(true);

    try {
      if (rule === null) {
        const body: DayRuleCreate = { tagId: tag.id };
        if (days.length > 0) {
          body.weekdays = days;
        }
        if (start !== null) {
          body.startDate = start;
        }
        if (end !== null) {
          body.endDate = end;
        }
        if (ownMinutes !== null) {
          body.capacityMinutes = ownMinutes;
        }
        await createDayRule(body);
      } else {
        const patch: DayRulePatch = {};
        if (tag.id !== rule.tagId) {
          patch.tagId = tag.id;
        }
        if (days.join() !== rule.weekdays.join()) {
          patch.weekdays = days;
        }
        if (start !== rule.startDate) {
          patch.startDate = start;
        }
        if (end !== rule.endDate) {
          patch.endDate = end;
        }
        if (ownMinutes !== rule.capacityMinutes) {
          patch.capacityMinutes = ownMinutes;
        }
        if (Object.keys(patch).length > 0) {
          await updateDayRule(rule.id, patch);
        }
      }
      invalidateDayRules(queryClient);
      onClose();
    } catch (failure) {
      const fields =
        failure instanceof ApiError
          ? RULE_FIELDS.filter((field) => failure.fieldErrors[field] !== undefined)
          : [];

      if (failure instanceof ApiError && fields.length > 0) {
        setErrors(
          Object.fromEntries(
            fields.map((field) => [
              field,
              fieldErrorMessage(failure.fieldErrors[field] as FieldCode),
            ]),
          ),
        );
      } else {
        notifications.show({ color: 'red', message: errorMessage(failure) });
      }
    } finally {
      setPending(false);
    }
  };

  return (
    <Stack gap={16}>
      <TagsInput
        label={t('plan.ruleTag')}
        required
        maxTags={1}
        data={tags.map((item) => item.name)}
        value={tag === null ? [] : [tag.name]}
        error={errors.tagId}
        onChange={(values) => void pickTag(values)}
      />
      <Input.Wrapper label={t('plan.weekdays')} error={errors.weekdays}>
        <Chip.Group
          multiple
          value={weekdays}
          onChange={(values) => {
            setWeekdays(values);
            clearError('weekdays');
          }}
        >
          <Group gap={6} mt={4}>
            {ru.plan.weekdayNames.map((label, index) => (
              <Chip key={label} size="sm" value={String(index + 1)}>
                {label}
              </Chip>
            ))}
          </Group>
        </Chip.Group>
      </Input.Wrapper>
      <Group gap={12} wrap="wrap" align="flex-start">
        <DatePickerInput
          w={{ base: '100%', sm: 196 }}
          label={t('plan.start')}
          clearable
          valueFormatter={formatDate}
          value={start}
          error={errors.startDate}
          onChange={(value) => {
            setStart(value);
            clearError('startDate');
            if (value === null) {
              setEnd(null);
            }
          }}
          {...calendarLabelFormats}
        />
        <DatePickerInput
          w={{ base: '100%', sm: 196 }}
          label={t('plan.end')}
          placeholder={t('plan.noEnd')}
          clearable
          disabled={start === null}
          minDate={start ?? undefined}
          valueFormatter={formatDate}
          value={end}
          error={errors.endDate}
          onChange={(value) => {
            setEnd(value);
            clearError('endDate');
          }}
          {...calendarLabelFormats}
        />
      </Group>
      <TextInput
        w={DURATION_WIDTH}
        label={t('plan.ownCapacity')}
        placeholder={capacity === undefined ? undefined : formatDuration(capacity)}
        value={own}
        error={errors.capacityMinutes}
        onChange={(event) => {
          setOwn(event.currentTarget.value);
          clearError('capacityMinutes');
        }}
      />
      <Group justify="flex-end" gap={8}>
        <Button variant="default" onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button disabled={!ready} loading={pending} onClick={() => void submit()}>
          {rule === null ? t('common.create') : t('common.save')}
        </Button>
      </Group>
    </Stack>
  );
}
