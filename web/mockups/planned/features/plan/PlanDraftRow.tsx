import { Box, Button, ColorSwatch, Group, Text, UnstyledButton } from '@mantine/core';
import { useHover } from '@mantine/hooks';
import { DeadlineChip } from '@product/features/board/DeadlineChip';
import {
  ProjectCell,
  TitleLine,
  WarningLine,
  WorkText,
  workView,
} from '@product/features/plan/DayPlanRow';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { projectColorVar } from '@product/theme/projectColor';
import dayjs from 'dayjs';
import type { PlanDraftItem } from '../../api/plan';
import { t } from '../../src/i18n/t';
import classes from './PlanDraft.module.css';

/** The width of the fixed cells of a desktop row (brief 10.7). */
const CHIP_WIDTH = 128;
const WORK_WIDTH = 96;

export interface PlanDraftRowProps {
  item: PlanDraftItem;
  /** Today in the Owner time zone: the year of «Не сделано 13 окт.» shows only when it differs. */
  today: string;
  /** Tag names by id, for «Тег дня: работа». */
  tagNames: Map<number, string>;
  /** Opens the Task modal through `?task=<id>` (P-15). */
  onOpen: (taskId: number) => void;
  onAccept: (item: PlanDraftItem) => void;
  onRemove: (item: PlanDraftItem) => void;
}

/**
 * PlanDraftRow is one Task of the Plan draft (P-25, brief 10.7; phase C2, task
 * 049): Project · Title · Deadline chip · reason chip · remaining work, then
 * «Принять» and «Убрать». A placed Task has the 2 px primary bar inside the
 * left edge; a Task larger than the whole Day capacity has no bar, the warning
 * line «Не помещается в день — разбейте задачу» and only «Убрать» (12.1 #24).
 */
export function PlanDraftRow({
  item,
  today,
  tagNames,
  onOpen,
  onAccept,
  onRemove,
}: PlanDraftRowProps) {
  const isDesktop = useIsDesktop();
  const { hovered, ref } = useHover<HTMLDivElement>();
  const warning = item.placed ? null : t('plan.warningTooLarge');

  const actions = (
    <Group gap={8} wrap="nowrap" style={{ flexShrink: 0 }}>
      {item.placed ? (
        <Button size="compact-sm" variant="default" onClick={() => onAccept(item)}>
          {t('plan.accept')}
        </Button>
      ) : null}
      <Button size="compact-sm" variant="subtle" onClick={() => onRemove(item)}>
        {t('plan.remove')}
      </Button>
    </Group>
  );

  const rowStyle = {
    position: 'relative' as const,
    borderBottom: '1px solid var(--mj-border)',
    background: hovered ? 'var(--mj-row-hover)' : undefined,
  };
  const bar = item.placed ? <span className={classes.bar} /> : null;

  if (isDesktop) {
    return (
      <Box
        ref={ref}
        data-testid="plan-draft-row"
        style={{
          ...rowStyle,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          height: warning === null ? 40 : 56,
          padding: '0 10px',
        }}
      >
        {bar}
        <UnstyledButton
          aria-label={item.title}
          onClick={() => onOpen(item.taskId)}
          style={{
            flex: 1,
            minWidth: 0,
            height: '100%',
            display: 'flex',
            alignItems: 'center',
            gap: 12,
            textAlign: 'left',
          }}
        >
          <ProjectCell task={item} />
          <Box style={{ flex: 1, minWidth: 0 }}>
            <TitleLine task={item} />
            {warning === null ? null : <WarningLine text={warning} />}
          </Box>
          <Box w={CHIP_WIDTH} style={{ flexShrink: 0 }}>
            <Chip item={item} />
          </Box>
          <Box w={CHIP_WIDTH} style={{ flexShrink: 0 }}>
            <ReasonChip item={item} today={today} tagNames={tagNames} />
          </Box>
          <Box w={WORK_WIDTH} style={{ flexShrink: 0 }}>
            <WorkText task={item} size="desktop" />
          </Box>
        </UnstyledButton>
        {actions}
      </Box>
    );
  }

  const reason = reasonView(item, today, tagNames);
  const meta = [
    item.deadlineDate === null ? null : <Chip key="chip" item={item} />,
    reason === null ? null : (
      <ReasonChip key="reason" item={item} today={today} tagNames={tagNames} />
    ),
    workView(item) === null ? null : <WorkText key="work" task={item} size="mobile" />,
  ].filter((part) => part !== null);

  return (
    <Box
      ref={ref}
      data-testid="plan-draft-row"
      style={{
        ...rowStyle,
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        gap: 2,
        minHeight: 56,
        padding: '8px 10px',
      }}
    >
      {bar}
      <UnstyledButton
        aria-label={item.title}
        onClick={() => onOpen(item.taskId)}
        style={{ display: 'flex', flexDirection: 'column', gap: 2, textAlign: 'left' }}
      >
        <TitleLine task={item} />
        <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
          <ColorSwatch size={8} color={projectColorVar(item.projectColor)} withShadow={false} />
          <Text fz={11} lh="16px" c="dimmed" truncate style={{ flexShrink: 0 }}>
            {item.projectName}
          </Text>
          {meta.map((part) => (
            <Group key={part.key} gap={6} wrap="nowrap" style={{ flexShrink: 0 }}>
              <Text fz={11} lh="16px" c="dimmed">
                ·
              </Text>
              {part}
            </Group>
          ))}
        </Group>
        {warning === null ? null : <WarningLine text={warning} />}
      </UnstyledButton>
      <Box mt={6}>{actions}</Box>
    </Box>
  );
}

/** The Deadline chip of the Card (7.3); empty without a Deadline. */
function Chip({ item }: { item: PlanDraftItem }) {
  if (item.deadlineDate === null) {
    return null;
  }
  return (
    <DeadlineChip
      deadlineDate={item.deadlineDate}
      deadlineTime={item.deadlineTime}
      completedAt={null}
    />
  );
}

/**
 * reasonView is the one reason chip of P-25: «Не сделано 13 окт.» (the day-month
 * form of P-7, the year only when not the current one, never «Вчера»); the
 * Slack, with «Не успеть к сроку» below 0 and «Просрочена» for an Overdue Task,
 * both `missed`; «Высокая важность»; «Тег дня: работа»; `null` for none.
 */
function reasonView(
  item: PlanDraftItem,
  today: string,
  tagNames: Map<number, string>,
): { text: string; missed: boolean } | null {
  switch (item.reason) {
    case 'not_done': {
      if (item.reasonDate === null) {
        return null;
      }
      const day = dayjs.utc(item.reasonDate).locale('ru');
      const sameYear = day.year() === dayjs.utc(today).year();
      return {
        text: t('plan.reasonNotDone', { date: day.format(sameYear ? 'D MMM' : 'D MMM YYYY') }),
        missed: false,
      };
    }
    case 'slack':
      if (item.overdue) {
        return { text: t('plan.overdue'), missed: true };
      }
      if (item.slackDays === null) {
        return null;
      }
      return item.slackDays < 0
        ? { text: t('plan.slackMissed'), missed: true }
        : { text: t('plan.slack', { n: item.slackDays }), missed: false };
    case 'high_importance':
      return { text: t('card.highImportance'), missed: false };
    case 'day_tag':
      return item.reasonTagId === null
        ? null
        : {
            text: t('plan.reasonDayTag', { tag: tagNames.get(item.reasonTagId) ?? '' }),
            missed: false,
          };
    default:
      return null;
  }
}

function ReasonChip({
  item,
  today,
  tagNames,
}: {
  item: PlanDraftItem;
  today: string;
  tagNames: Map<number, string>;
}) {
  const view = reasonView(item, today, tagNames);
  if (view === null) {
    return null;
  }
  return (
    <span className={classes.reason} data-missed={view.missed || undefined}>
      {view.text}
    </span>
  );
}
