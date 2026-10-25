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
import { HeaderTitle, PageTitle } from '@product/components/AppShell/HeaderTitle';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { useOpenTask } from '@product/features/task/useOpenTask';
import { addDays, formatDeadline, todayLocal } from '@product/lib/dates';
import { formatDuration } from '@product/lib/duration';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import {
  CalendarCog,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  ListPlus,
  Sparkles,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { type DayPlan, planTasks, useGetDayPlan } from '../../api/plan';
import { tagNames, useListTags } from '../../api/tags';
import tagClasses from '../../src/features/board/CardTags.module.css';
import { t } from '../../src/i18n/t';
import { AddFromPoolDialog } from './AddFromPoolDialog';
import { DayPlanRow } from './DayPlanRow';
import { DayRulesDialog } from './DayRulesDialog';

/** The list column of brief 10.7: 960 px inside the 24 px page padding, as the Agenda. */
const CONTENT_WIDTH = 1008;

/**
 * DayPlanPage is «План» at `/plan` (P-24, brief 10.7; phase C1, task 047): one
 * date at a time, today first. The toolbar steps the date and opens
 * «Правила дней» (9.17); (phase C2) «Предложить план» is drawn here and does
 * nothing yet. Under the day header with the date's Tags and the capacity bar
 * come «Не сделано раньше (N)» (today only) and «План (N)» with
 * «Добавить из пула» (9.16); a date without Tasks shows the `EmptyState`.
 */
export function DayPlanPage() {
  const tz = useOwnerTimeZone();
  const today = todayLocal(tz, Date.now());
  const [date, setDate] = useState(today);
  const plan = useGetDayPlan(date);
  const tags = useListTags();
  const names = tagNames(tags.data);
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
        past={past}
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
  past: boolean;
  onStep: (days: number) => void;
  onRules: () => void;
}

/**
 * The toolbar of brief 10.7, controls 36 px and 8 px apart as the Timesheet:
 * «‹», the day label, «›», then «Предложить план» and «Правила дней» at the
 * right; below 48em the two Buttons take a second row, half width each.
 */
function DayToolbar({ label, past, onStep, onRules }: DayToolbarProps) {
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
    <>
      {/* Phase C2 (P-25): drawn with C1, as brief §13 row 14 says; disabled on a past date. */}
      <Button
        size="sm"
        variant="default"
        leftSection={<Sparkles size={16} />}
        disabled={past}
        flex={isDesktop ? undefined : 1}
      >
        {t('plan.suggest')}
      </Button>
      <Button
        size="sm"
        variant="default"
        leftSection={<CalendarCog size={16} />}
        onClick={onRules}
        flex={isDesktop ? undefined : 1}
      >
        {t('plan.dayRules')}
      </Button>
    </>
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
  const toToday = (taskIds: number[]) => void planTasks({ date: plan.today, taskIds });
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
                  onToToday={(row) => toToday([row.taskId])}
                  onUnplan={() => undefined}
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
 * Tag chips (7.3) in name order and the capacity «3 ч 30 мин из 4 ч», red over
 * capacity; 8 px under it the capacity bar as the Task modal bar (8.1).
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
  action?: ReactNode;
  children: ReactNode;
}

/** A group of brief §10: the 32 px header bar with its title and an optional Button at the right. */
function PlanGroup({ title, action, children }: PlanGroupProps) {
  return (
    <Box data-testid="plan-group">
      <Group
        h={32}
        px={10}
        gap={8}
        wrap="nowrap"
        justify="space-between"
        bg="var(--mj-column-bg)"
        bdrs="sm"
      >
        <Text fz={13} lh="20px" fw={600}>
          {title}
        </Text>
        {action}
      </Group>
      {children}
    </Box>
  );
}
