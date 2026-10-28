import { Box, Button, ColorSwatch, Group, Text, UnstyledButton } from '@mantine/core';
import { useHover } from '@mantine/hooks';
import { useGetDayPlan } from '@product/api/gen/endpoints/plan/plan';
import { ProjectCell, WarningLine, warningText } from '@product/features/plan/DayPlanRow';
import { formatDeadline } from '@product/lib/dates';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { projectColorVar } from '@product/theme/projectColor';
import type { PlanConflict } from '../../api/plan';
import { t } from '../../src/i18n/t';

/** The Plan date cell of a desktop row (brief 10.7). */
const PLAN_DATE_WIDTH = 96;

export interface ConflictRowProps {
  conflict: PlanConflict;
  /** Tag names by id, for the warning line. */
  tagNames: Map<number, string>;
  /** The Owner time zone (A-9). */
  tz: string;
  /** Opens the Task modal through `?task=<id>` (P-15). */
  onOpen: (taskId: number) => void;
  onMove: (conflict: PlanConflict) => void;
  onToPool: (conflict: PlanConflict) => void;
  onCancel: (conflict: PlanConflict) => void;
}

/**
 * ConflictRow is one row of «Конфликты (N)» (P-29, brief 10.7; phase D): the
 * Project, the Title with the warning line of its Day plan row, the Plan date,
 * then «Перенести на …» (hidden without a suitable date), «Вернуть в пул» and
 * «Отменить» (hidden without a cancellation column). On a desktop one 56 px
 * line; below 48em the Title, the meta line, the warning line and the Buttons.
 */
export function ConflictRow({
  conflict,
  tagNames,
  tz,
  onOpen,
  onMove,
  onToPool,
  onCancel,
}: ConflictRowProps) {
  const isDesktop = useIsDesktop();
  const { hovered, ref } = useHover<HTMLDivElement>();
  // PlanConflict carries no warnings: the Day plan of its date holds them (P-24).
  const day = useGetDayPlan({ date: conflict.planDate });
  const row = day.data?.planned.find((task) => task.taskId === conflict.taskId);
  const warning = row === undefined ? null : warningText(row, tagNames);
  const planDate = formatDeadline(conflict.planDate, null, tz, Date.now());

  const actions = (
    <Group gap={8} wrap="nowrap" style={{ flexShrink: 0 }}>
      {conflict.suggestedDate === null ? null : (
        <Button size="compact-sm" variant="default" onClick={() => onMove(conflict)}>
          {t('plan.moveTo', {
            date: lowerFirst(formatDeadline(conflict.suggestedDate, null, tz, Date.now())),
          })}
        </Button>
      )}
      <Button size="compact-sm" variant="subtle" onClick={() => onToPool(conflict)}>
        {t('plan.toPool')}
      </Button>
      {conflict.cancelColumnId === null ? null : (
        <Button size="compact-sm" variant="subtle" onClick={() => onCancel(conflict)}>
          {t('plan.cancelTask')}
        </Button>
      )}
    </Group>
  );

  const rowStyle = {
    borderBottom: '1px solid var(--mj-border)',
    background: hovered ? 'var(--mj-row-hover)' : undefined,
  };

  const title = (
    <Text fz={13} lh="20px" fw={500} truncate>
      {conflict.title}
    </Text>
  );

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
          aria-label={conflict.title}
          onClick={() => onOpen(conflict.taskId)}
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
          <ProjectCell task={conflict} />
          <Box style={{ flex: 1, minWidth: 0 }}>
            {title}
            {warning === null ? null : <WarningLine text={warning} />}
          </Box>
          <Box w={PLAN_DATE_WIDTH} style={{ flexShrink: 0 }}>
            <Text fz={12} lh="18px" c="dimmed">
              {planDate}
            </Text>
          </Box>
        </UnstyledButton>
        {actions}
      </Box>
    );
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
        aria-label={conflict.title}
        onClick={() => onOpen(conflict.taskId)}
        style={{ display: 'flex', flexDirection: 'column', gap: 2, textAlign: 'left' }}
      >
        {title}
        <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
          <ColorSwatch size={8} color={projectColorVar(conflict.projectColor)} withShadow={false} />
          <Text fz={11} lh="16px" c="dimmed" truncate>
            {conflict.projectName} · {planDate}
          </Text>
        </Group>
        {warning === null ? null : <WarningLine text={warning} />}
      </UnstyledButton>
      <Box mt={6}>{actions}</Box>
    </Box>
  );
}

/** P-29: the date of «Перенести на …» as in P-7, in lower case («Перенести на завтра»). */
function lowerFirst(value: string): string {
  return value.charAt(0).toLocaleLowerCase('ru') + value.slice(1);
}
