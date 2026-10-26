import { Box, Button, ColorSwatch, Group, Text, Tooltip, UnstyledButton } from '@mantine/core';
import { useHover } from '@mantine/hooks';
import { DeadlineChip } from '@product/features/board/DeadlineChip';
import { formatDeadline } from '@product/lib/dates';
import { formatDuration } from '@product/lib/duration';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { projectColorVar } from '@product/theme/projectColor';
import { ChevronsUp, CircleCheck, TriangleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import type { DayPlanTask } from '../../api/plan';
import { t } from '../../src/i18n/t';

/** The width of the fixed cells of a desktop row (brief 10.7). */
const PROJECT_WIDTH = 120;
const CHIP_WIDTH = 128;
const SLACK_WIDTH = 96;
const WORK_WIDTH = 96;
const PLAN_DATE_WIDTH = 96;

/**
 * The fields the shared cells read: a Day plan row (`DayPlanTask`) or a Plan
 * draft row (`PlanDraftItem`, phase C2), which has no `completedAt`.
 */
export type PlanRowTask = Pick<
  DayPlanTask,
  | 'title'
  | 'projectName'
  | 'projectColor'
  | 'effectiveImportance'
  | 'estimateMinutes'
  | 'workMinutes'
> & { completedAt?: number | null };

export interface DayPlanRowProps {
  task: DayPlanTask;
  /** `planned`: a row of «План (N)»; `notDone`: a row of «Не сделано раньше (N)». */
  kind: 'planned' | 'notDone';
  /** Tag names by id, for the warning line. */
  tagNames: Map<number, string>;
  /** The Owner time zone (A-9). */
  tz: string;
  /** Opens the Task modal through `?task=<id>` (P-15). */
  onOpen: (taskId: number) => void;
  onToToday?: (task: DayPlanTask) => void;
  onUnplan?: (task: DayPlanTask) => void;
}

/**
 * DayPlanRow is one row of the Day plan (P-24, brief 10.7, 12.1 #22): on a
 * desktop one 40 px line, 56 px with the warning line; below 48em two lines,
 * plus one for the warning line and one for the Buttons. A Completed row is
 * dimmed, with circle-check before the Title and no Slack, remaining work or
 * warning. The stretched Title button opens the Task modal; the Buttons of a
 * «Не сделано раньше» row sit outside it (brief §11).
 */
export function DayPlanRow({
  task,
  kind,
  tagNames,
  tz,
  onOpen,
  onToToday,
  onUnplan,
}: DayPlanRowProps) {
  const isDesktop = useIsDesktop();
  const { hovered, ref } = useHover<HTMLDivElement>();
  const completed = task.completedAt !== null;
  const warning = kind === 'planned' && !completed ? warningText(task, tagNames) : null;

  const actions =
    kind === 'notDone' ? (
      <Group gap={8} wrap="nowrap" style={{ flexShrink: 0 }}>
        <Button size="compact-sm" variant="default" onClick={() => onToToday?.(task)}>
          {t('plan.toToday')}
        </Button>
        <Button size="compact-sm" variant="subtle" onClick={() => onUnplan?.(task)}>
          {t('plan.unplan')}
        </Button>
      </Group>
    ) : null;

  const rowStyle = {
    borderBottom: '1px solid var(--mj-border)',
    background: hovered ? 'var(--mj-row-hover)' : undefined,
    opacity: completed ? 'var(--mj-completed-opacity)' : undefined,
  };

  if (isDesktop) {
    return (
      <Box
        ref={ref}
        data-testid="plan-row"
        style={{
          ...rowStyle,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          height: warning === null ? 40 : 56,
          padding: '0 10px',
        }}
      >
        <UnstyledButton
          aria-label={task.title}
          onClick={() => onOpen(task.taskId)}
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
          <ProjectCell task={task} />
          <Box style={{ flex: 1, minWidth: 0 }}>
            <TitleLine task={task} />
            {warning === null ? null : <WarningLine text={warning} />}
          </Box>
          {kind === 'notDone' ? (
            <Box w={PLAN_DATE_WIDTH} style={{ flexShrink: 0 }}>
              <Text fz={12} lh="18px" c="dimmed">
                {formatDeadline(task.planDate, null, tz, Date.now())}
              </Text>
            </Box>
          ) : null}
          <Box w={CHIP_WIDTH} style={{ flexShrink: 0 }}>
            <Chip task={task} />
          </Box>
          {kind === 'planned' ? (
            <>
              <Box w={SLACK_WIDTH} style={{ flexShrink: 0 }}>
                <SlackText task={task} size="desktop" />
              </Box>
              <Box w={WORK_WIDTH} style={{ flexShrink: 0 }}>
                <WorkText task={task} size="desktop" />
              </Box>
            </>
          ) : null}
        </UnstyledButton>
        {actions}
      </Box>
    );
  }

  const meta: ReactNode[] = [];
  if (kind === 'notDone') {
    meta.push(formatDeadline(task.planDate, null, tz, Date.now()));
  }
  if (task.deadlineDate !== null) {
    meta.push(<Chip key="chip" task={task} />);
  }
  if (kind === 'planned' && slackView(task) !== null) {
    meta.push(<SlackText key="slack" task={task} size="mobile" />);
  }
  if (kind === 'planned' && workView(task) !== null) {
    meta.push(<WorkText key="work" task={task} size="mobile" />);
  }

  return (
    <Box
      ref={ref}
      data-testid="plan-row"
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
      <UnstyledButton
        aria-label={task.title}
        onClick={() => onOpen(task.taskId)}
        style={{ display: 'flex', flexDirection: 'column', gap: 2, textAlign: 'left' }}
      >
        <TitleLine task={task} />
        <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
          <ColorSwatch size={8} color={projectColorVar(task.projectColor)} withShadow={false} />
          <Text fz={11} lh="16px" c="dimmed" truncate style={{ flexShrink: 0 }}>
            {task.projectName}
          </Text>
          {meta.map((item, index) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: the items have a fixed order.
            <Group key={index} gap={6} wrap="nowrap" style={{ flexShrink: 0 }}>
              <Text fz={11} lh="16px" c="dimmed">
                ·
              </Text>
              {typeof item === 'string' ? (
                <Text fz={11} lh="16px" c="dimmed">
                  {item}
                </Text>
              ) : (
                item
              )}
            </Group>
          ))}
        </Group>
        {warning === null ? null : <WarningLine text={warning} />}
      </UnstyledButton>
      {actions === null ? null : <Box mt={6}>{actions}</Box>}
    </Box>
  );
}

/** The Project cell: the 010 color dot and the one-line name, 12/18 dimmed. */
export function ProjectCell({ task }: { task: Pick<PlanRowTask, 'projectName' | 'projectColor'> }) {
  return (
    <Group gap={8} wrap="nowrap" w={PROJECT_WIDTH} style={{ flexShrink: 0 }}>
      <ColorSwatch size={8} color={projectColorVar(task.projectColor)} withShadow={false} />
      <Text fz={12} lh="18px" c="dimmed" truncate>
        {task.projectName}
      </Text>
    </Group>
  );
}

/**
 * The Title line: circle-check 14 `--mj-final` before a Completed Title, and
 * the Importance icon of 7.3 6 px after the Title of a high Importance Task.
 */
export function TitleLine({ task }: { task: PlanRowTask }) {
  return (
    <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
      {task.completedAt == null ? null : (
        <CircleCheck size={14} color="var(--mj-final)" style={{ flexShrink: 0 }} />
      )}
      <Text fz={13} lh="20px" fw={500} truncate>
        {task.title}
      </Text>
      {task.effectiveImportance === 'high' ? (
        <Tooltip label={t('card.highImportance')}>
          <span
            role="img"
            aria-label={t('card.highImportance')}
            style={{ display: 'inline-flex', flexShrink: 0, color: 'var(--mantine-color-text)' }}
          >
            <ChevronsUp size={12} />
          </span>
        </Tooltip>
      ) : null}
    </Group>
  );
}

/** The Deadline chip of the Card (7.3); grey on a Completed Task; empty without a Deadline. */
function Chip({ task }: { task: DayPlanTask }) {
  if (task.deadlineDate === null) {
    return null;
  }
  return (
    <DeadlineChip
      deadlineDate={task.deadlineDate}
      deadlineTime={task.deadlineTime}
      completedAt={task.completedAt}
    />
  );
}

/**
 * slackView is the Slack of P-24: «Запас 3 д» dimmed; «Не успеть к сроку»
 * below 0 and «Просрочена» for an Overdue Task, both `missed`; `null` without
 * a Deadline or on a Completed Task.
 */
function slackView(task: DayPlanTask): { text: string; missed: boolean } | null {
  if (task.completedAt !== null || task.deadlineDate === null || task.slackDays === null) {
    return null;
  }
  if (task.overdue) {
    return { text: t('plan.overdue'), missed: true };
  }
  if (task.slackDays < 0) {
    return { text: t('plan.slackMissed'), missed: true };
  }
  return { text: t('plan.slack', { n: task.slackDays }), missed: false };
}

/** workView is the remaining work: «2 ч 30 мин», «без оценки» without an Estimate; `null` when Completed. */
export function workView(task: PlanRowTask): string | null {
  if (task.completedAt != null) {
    return null;
  }
  return task.estimateMinutes === null ? t('plan.noEstimate') : formatDuration(task.workMinutes);
}

function SlackText({ task, size }: { task: DayPlanTask; size: 'desktop' | 'mobile' }) {
  const view = slackView(task);
  if (view === null) {
    return null;
  }

  return (
    <Text
      fz={size === 'desktop' ? 12 : 11}
      lh={size === 'desktop' ? '18px' : '16px'}
      c={view.missed ? undefined : 'dimmed'}
      style={view.missed ? { color: 'var(--mj-overdue)' } : undefined}
    >
      {view.text}
    </Text>
  );
}

export function WorkText({ task, size }: { task: PlanRowTask; size: 'desktop' | 'mobile' }) {
  const view = workView(task);
  if (view === null) {
    return null;
  }

  return (
    <Text
      fz={size === 'desktop' ? 12 : 11}
      lh={size === 'desktop' ? '18px' : '16px'}
      c="dimmed"
      ta={size === 'desktop' ? 'right' : undefined}
      style={{ fontVariantNumeric: 'tabular-nums' }}
    >
      {view}
    </Text>
  );
}

/** The warning line of P-24: triangle-alert 12 and the texts joined with « · ». */
export function WarningLine({ text }: { text: string }) {
  return (
    <Group
      gap={4}
      wrap="nowrap"
      align="center"
      style={{ color: 'var(--mantine-color-orange-text)', minWidth: 0 }}
    >
      <TriangleAlert size={12} style={{ flexShrink: 0 }} />
      <Text fz={12} lh="18px" c="inherit" truncate>
        {text}
      </Text>
    </Group>
  );
}

/**
 * The P-24 warning texts of a row in their order, or `null` when the date suits
 * the Task; (phase D) a Conflict row reads the warnings of its Day plan row.
 */
export function warningText(
  task: Pick<DayPlanTask, 'warnings'>,
  tagNames: Map<number, string>,
): string | null {
  const names = (ids: number[]) =>
    ids
      .map((id) => tagNames.get(id))
      .filter((name) => name !== undefined)
      .join(', ');
  const parts: string[] = [];

  if (task.warnings.afterDeadline) {
    parts.push(t('plan.warningAfterDeadline'));
  }
  if (task.warnings.missingTagIds.length > 0) {
    parts.push(t('plan.warningMissingTags', { tags: names(task.warnings.missingTagIds) }));
  }
  if (task.warnings.incompatibleTagIds.length > 0) {
    parts.push(t('plan.warningIncompatible', { tags: names(task.warnings.incompatibleTagIds) }));
  }
  if (task.warnings.exceedsDayCapacity) {
    parts.push(t('plan.warningTooLarge'));
  }

  return parts.length === 0 ? null : parts.join(t('plan.warningSeparator'));
}
