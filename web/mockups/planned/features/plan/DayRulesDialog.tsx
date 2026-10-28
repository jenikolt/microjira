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
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { stoppableProps, useRowActionsVisible } from '@product/features/time/TimeEntryRow';
import { calendarLabelFormats, formatDeadline, todayLocal } from '@product/lib/dates';
import { formatDuration } from '@product/lib/duration';
import dayjs from 'dayjs';
import { Pencil, Plus, Trash } from 'lucide-react';
import { useState } from 'react';
import {
  type DayRule,
  deleteDayRule,
  type IsoWeekday,
  type PlannedSettings,
  useListDayRules,
} from '../../api/plan';
import { type Tag, tagNames, useListTags } from '../../api/tags';
import { ru } from '../../src/i18n/ru';
import { t } from '../../src/i18n/t';

/** The width of the duration fields (brief 9.17, 9.18). */
const DURATION_WIDTH = 160;

/** The P-7 day-month form, the year only outside the current one; never «Сегодня». */
function dayMonth(date: string, currentYear: number): string {
  const day = dayjs(date).locale('ru');
  return day.format(day.year() === currentYear ? 'D MMM' : 'D MMM YYYY');
}

/**
 * The date part of the details (brief 9.17): one date, a range as the
 * Timesheet week label («16–18 окт.», «28 сент. – 4 окт.»), or «с 16 окт.».
 */
function rangeText(rule: DayRule, currentYear: number): string | null {
  return rule.startDate === null
    ? null
    : periodRangeText(rule.startDate, rule.endDate, currentYear);
}

/**
 * periodRangeText is a date range as the Timesheet week label, or «с 16 окт.»
 * without an end (brief 9.17); (phase D) also a Cycle date row (brief 10.5).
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

/** The details of a rule row: weekdays, then the dates, then its own Day capacity, « · » between. */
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

export interface DayRulesDialogProps {
  opened: boolean;
  onClose: () => void;
}

/**
 * DayRulesDialog is «Правила дней» of brief 9.17 (P-24, 12.1 #29) with the Day
 * rule editor of 9.18 over it: the Day capacity setting, the Day rules in
 * creation order with pencil and trash, «+ Правило дня». No footer: every
 * change saves at once. The editor is a second Modal one layer up, with the
 * only overlay, so 9.17 stays visible under it: the stock `Modal.Stack` of
 * Mantine 9.7.2 hides the lower Modal (README §3).
 */
export function DayRulesDialog({ opened, onClose }: DayRulesDialogProps) {
  const tz = useOwnerTimeZone();
  const settings = useGetSettings();
  const rules = useListDayRules({ enabled: opened });
  const tags = useListTags({ query: { enabled: opened } });
  const names = tagNames(tags.data);
  const currentYear = dayjs(todayLocal(tz, Date.now())).year();
  const capacity = (settings.data as PlannedSettings | undefined)?.dayCapacityMinutes;
  /** The rule of the editor; `null` = a new rule. */
  const [editing, setEditing] = useState<DayRule | null>(null);
  const [editorOpened, setEditorOpened] = useState(false);

  const openEditor = (rule: DayRule | null) => {
    setEditing(rule);
    setEditorOpened(true);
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
        <TextInput
          w={DURATION_WIDTH}
          label={t('plan.dayCapacity')}
          key={capacity}
          defaultValue={capacity === undefined ? '' : formatDuration(capacity)}
        />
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
                onDelete={() => void deleteDayRule(rule.id)}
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

interface DayRuleEditorProps {
  rule: DayRule | null;
  tags: Tag[];
  /** The Day capacity setting: the placeholder of «Своё время на задачи». */
  capacity: number | undefined;
  onClose: () => void;
}

/**
 * DayRuleEditor is the body of brief 9.18: «Тег» (one Tag; Enter creates a new
 * one, 12.1 #19), «Дни недели», «Начало» and «Конец», «Своё время на задачи»,
 * and the footer, whose save stays disabled until the Tag and a weekday or
 * «Начало» are set (P-24).
 */
function DayRuleEditor({ rule, tags, capacity, onClose }: DayRuleEditorProps) {
  const tagName = tags.find((tag) => tag.id === rule?.tagId)?.name;
  const [tag, setTag] = useState<string[]>(tagName === undefined ? [] : [tagName]);
  const [weekdays, setWeekdays] = useState<string[]>((rule?.weekdays ?? []).map(String));
  const [start, setStart] = useState<string | null>(rule?.startDate ?? null);
  const [end, setEnd] = useState<string | null>(rule?.endDate ?? null);
  const [own, setOwn] = useState(
    rule?.capacityMinutes == null ? '' : formatDuration(rule.capacityMinutes),
  );
  const ready = tag.length === 1 && (weekdays.length > 0 || start !== null);
  const tz = useOwnerTimeZone();
  // The P-7 display, as the «Дата» of a Time entry (brief 9.18).
  const formatDate = ({ date }: { date: unknown }) =>
    date ? formatDeadline(String(date), null, tz, Date.now()) : '';

  return (
    <Stack gap={16}>
      <TagsInput
        label={t('plan.ruleTag')}
        required
        maxTags={1}
        data={tags.map((item) => item.name)}
        value={tag}
        onChange={setTag}
      />
      <Input.Wrapper label={t('plan.weekdays')}>
        <Chip.Group multiple value={weekdays} onChange={setWeekdays}>
          <Group gap={6} mt={4}>
            {ru.plan.weekdayNames.map((label, index) => (
              <Chip key={label} size="sm" value={String((index + 1) as IsoWeekday)}>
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
          onChange={(value) => {
            setStart(value);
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
          onChange={setEnd}
          {...calendarLabelFormats}
        />
      </Group>
      <TextInput
        w={DURATION_WIDTH}
        label={t('plan.ownCapacity')}
        placeholder={capacity === undefined ? undefined : formatDuration(capacity)}
        value={own}
        onChange={(event) => setOwn(event.currentTarget.value)}
      />
      <Group justify="flex-end" gap={8}>
        <Button variant="default" onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button disabled={!ready} onClick={onClose}>
          {rule === null ? t('common.create') : t('common.save')}
        </Button>
      </Group>
    </Stack>
  );
}
