import {
  ActionIcon,
  Box,
  Button,
  Center,
  EmptyState,
  Group,
  Loader,
  Progress,
  Stack,
  Text,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { CalendarCog, CalendarDays, ChevronLeft, ChevronRight, ListPlus } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { planTasks, useGetDayPlan } from '../../api/gen/endpoints/plan/plan';
import { useListTags } from '../../api/gen/endpoints/tags/tags';
import { getGetTaskQueryKey, updateTask } from '../../api/gen/endpoints/tasks/tasks';
import type { DayPlan, DayPlanTask } from '../../api/gen/model';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { t } from '../../i18n/t';
import { addDays, formatDeadline, todayLocal } from '../../lib/dates';
import { formatDuration } from '../../lib/duration';
import { useIsDesktop } from '../../lib/useIsDesktop';
import tagClasses from '../board/Card.module.css';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { useOpenTask } from '../task/useOpenTask';
import { AddFromPoolDialog } from './AddFromPoolDialog';
import { DayPlanRow } from './DayPlanRow';
import { DayRulesDialog } from './DayRulesDialog';
import { invalidatePlanQueries } from './planCache';

/** The list column of brief 10.7: 960 px inside the 24 px page padding, as the Agenda. */
const CONTENT_WIDTH = 1008;

/**
 * usePlanWrite runs one Plan date write of the page (`planTasks`,
 * `updateTask`): an error shows the red notification of the Card menu, and
 * either way the cache rule of a Plan date write refetches every Day plan, the
 * pool, the Task and its Board. A 409 `task_archived` or a 404 thereby
 * refreshes the Day plan.
 */
function usePlanWrite() {
  const queryClient = useQueryClient();

  return (task: Pick<DayPlanTask, 'taskId' | 'projectId'>, write: () => Promise<unknown>) => {
    write()
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        invalidatePlanQueries(queryClient);
        void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(task.taskId) });
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(task.projectId) });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
      });
  };
}

/**
 * DayPlanPage is `nav.plan` at `/plan` (P-24, brief 10.7): one date at a
 * time, today first. The toolbar steps the date and opens `plan.dayRules`
 * (9.17). Under the day header with the date's Tags and the capacity bar come
 * `plan.notDone` (today only) and `plan.planned` with `plan.addFromPool`
 * (9.16); a date without any of them shows the `EmptyState`. The shown date is
 * page state; `getDayPlan` always gets it, today too.
 */
export function DayPlanPage() {
  const tz = useOwnerTimeZone();
  const today = todayLocal(tz, Date.now());
  const [date, setDate] = useState(today);
  const plan = useGetDayPlan({ date });
  const tags = useListTags();
  const names = new Map((tags.data ?? []).map((tag) => [tag.id, tag.name]));
  const openTask = useOpenTask();
  const [poolOpened, pool] = useDisclosure(false);
  const [rulesOpened, rules] = useDisclosure(false);
  const past = date < today;

  return (
    <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
      <HeaderTitle>
        <PageTitle>{t('nav.plan')}</PageTitle>
      </HeaderTitle>
      <DayToolbar
        label={formatDeadline(date, null, tz, Date.now())}
        onStep={(days) => setDate((current) => addDays(current, days))}
        onRules={rules.open}
      />
      {plan.data === undefined ? (
        <Center mt={32}>
          <Loader size="sm" />
        </Center>
      ) : (
        <DayPlanBody
          plan={plan.data}
          names={names}
          tz={tz}
          past={past}
          onOpen={openTask}
          onAddFromPool={pool.open}
        />
      )}
      <AddFromPoolDialog opened={poolOpened} onClose={pool.close} date={date} />
      <DayRulesDialog opened={rulesOpened} onClose={rules.close} />
    </Box>
  );
}

interface DayToolbarProps {
  label: string;
  onStep: (days: number) => void;
  onRules: () => void;
}

/**
 * The toolbar of brief 10.7, controls 36 px and 8 px apart as the Timesheet:
 * the previous day, the day label, the next day, then `plan.dayRules` at the
 * right; below 48em the Button takes a second row.
 */
function DayToolbar({ label, onStep, onRules }: DayToolbarProps) {
  const isDesktop = useIsDesktop();

  const stepper = (
    <>
      <ActionIcon size="input-sm" aria-label={t('plan.previousDay')} onClick={() => onStep(-1)}>
        <ChevronLeft size={16} />
      </ActionIcon>
      <Text
        fz={13}
        lh="20px"
        fw={600}
        ta="center"
        miw={120}
        style={{ fontVariantNumeric: 'tabular-nums', flex: isDesktop ? undefined : 1 }}
      >
        {label}
      </Text>
      <ActionIcon size="input-sm" aria-label={t('plan.nextDay')} onClick={() => onStep(1)}>
        <ChevronRight size={16} />
      </ActionIcon>
    </>
  );

  const buttons = (
    <Button
      size="sm"
      variant="default"
      leftSection={<CalendarCog size={16} />}
      onClick={onRules}
      flex={isDesktop ? undefined : 1}
    >
      {t('plan.dayRules')}
    </Button>
  );

  if (!isDesktop) {
    return (
      <Stack gap={8}>
        <Group gap={8} wrap="nowrap" align="center">
          {stepper}
        </Group>
        <Group gap={8} wrap="nowrap">
          {buttons}
        </Group>
      </Stack>
    );
  }

  return (
    <Group gap={8} wrap="nowrap" align="center">
      {stepper}
      <Box style={{ flex: 1 }} />
      {buttons}
    </Group>
  );
}

interface DayPlanBodyProps {
  plan: DayPlan;
  names: Map<number, string>;
  tz: string;
  past: boolean;
  onOpen: (taskId: number) => void;
  onAddFromPool: () => void;
}

/** Everything under the toolbar: the day header, then the blocks or the empty state. */
function DayPlanBody({ plan, names, tz, past, onOpen, onAddFromPool }: DayPlanBodyProps) {
  const write = usePlanWrite();
  const toToday = (task: DayPlanTask) =>
    write(task, () => planTasks({ date: plan.today, taskIds: [task.taskId] }));
  const unplan = (task: DayPlanTask) =>
    write(task, () => updateTask(task.taskId, { version: task.version, planDate: null }));
  const empty = plan.planned.length === 0 && plan.notDone.length === 0;

  return (
    <>
      <DayHeader plan={plan} names={names} />
      {empty ? (
        <EmptyState mt={64} icon={<CalendarDays size={24} />} title={t('plan.empty')}>
          {past ? null : (
            <EmptyState.Actions>
              <Button
                variant="default"
                leftSection={<ListPlus size={16} />}
                onClick={onAddFromPool}
              >
                {t('plan.addFromPool')}
              </Button>
            </EmptyState.Actions>
          )}
        </EmptyState>
      ) : (
        <Stack gap={16} mt={16}>
          {plan.notDone.length === 0 ? null : (
            <PlanGroup title={t('plan.notDone', { n: plan.notDone.length })}>
              {plan.notDone.map((task) => (
                <DayPlanRow
                  key={task.taskId}
                  task={task}
                  kind="notDone"
                  tagNames={names}
                  tz={tz}
                  onOpen={onOpen}
                  onToToday={toToday}
                  onUnplan={unplan}
                />
              ))}
            </PlanGroup>
          )}
          <PlanGroup
            title={t('plan.planned', { n: plan.planned.length })}
            action={
              <Button
                size="compact-sm"
                variant="subtle"
                leftSection={<ListPlus size={14} />}
                disabled={past}
                onClick={onAddFromPool}
              >
                {t('plan.addFromPool')}
              </Button>
            }
          >
            {plan.planned.map((task) => (
              <DayPlanRow
                key={task.taskId}
                task={task}
                kind="planned"
                tagNames={names}
                tz={tz}
                onOpen={onOpen}
              />
            ))}
          </PlanGroup>
        </Stack>
      )}
    </>
  );
}

/**
 * The day header of brief 10.7, 12 px under the toolbar: the date's Tags as
 * Tag chips (7.3) in name order and the capacity `plan.capacity`, red over
 * capacity; 8 px under it the capacity bar as the Task modal bar (8.1), with
 * the overrun section in `--mj-overdue`.
 */
function DayHeader({ plan, names }: { plan: DayPlan; names: Map<number, string> }) {
  const total = plan.capacityTotalMinutes;
  const capacity = plan.dayCapacityMinutes;
  const over = total > capacity;
  const sections =
    capacity === 0
      ? []
      : over
        ? [
            { value: (capacity / total) * 100, overrun: false },
            { value: ((total - capacity) / total) * 100, overrun: true },
          ]
        : [{ value: (total / capacity) * 100, overrun: false }];

  return (
    <Box mt={12}>
      <Group h={28} gap={8} wrap="nowrap" align="center">
        <Group gap={4} wrap="nowrap" style={{ flex: 1, minWidth: 0 }}>
          {plan.dateTagIds.map((id) => (
            <span key={id} className={tagClasses.tag}>
              {names.get(id)}
            </span>
          ))}
        </Group>
        <Text
          fz={13}
          lh="20px"
          fw={500}
          style={{
            fontVariantNumeric: 'tabular-nums',
            color: over ? 'var(--mj-overdue)' : undefined,
          }}
        >
          {t('plan.capacity', {
            total: formatDuration(total),
            capacity: formatDuration(capacity),
          })}
        </Text>
      </Group>
      <Progress.Root size="sm" radius="xl" mt={8}>
        {sections.map((section) => (
          <Progress.Section
            key={`${section.value}-${section.overrun}`}
            value={section.value}
            color={section.overrun ? 'var(--mj-overdue)' : undefined}
          />
        ))}
      </Progress.Root>
    </Box>
  );
}

interface PlanGroupProps {
  title: string;
  /** An icon before the title. */
  icon?: ReactNode;
  /** The header bar fill; default `--mj-column-bg`. */
  fill?: string;
  /** The color of the icon and the title; default the text color. */
  color?: string;
  action?: ReactNode;
  children: ReactNode;
}

/** A group of brief §10: the 32 px header bar with its title and an optional Button at the right. */
function PlanGroup({ title, icon, fill, color, action, children }: PlanGroupProps) {
  return (
    <Box data-testid="plan-group">
      <Group
        h={32}
        px={10}
        gap={8}
        wrap="nowrap"
        justify="space-between"
        bg={fill ?? 'var(--mj-column-bg)'}
        bdrs="sm"
      >
        <Group gap={6} wrap="nowrap" align="center" style={{ color }}>
          {icon}
          <Text fz={13} lh="20px" fw={600} c={color === undefined ? undefined : 'inherit'}>
            {title}
          </Text>
        </Group>
        {action}
      </Group>
      {children}
    </Box>
  );
}
