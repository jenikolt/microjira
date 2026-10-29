import {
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
import { planTasks, useGetDayPlan } from '@product/api/gen/endpoints/plan/plan';
import { useListTags } from '@product/api/gen/endpoints/tags/tags';
import { updateTask } from '@product/api/gen/endpoints/tasks/tasks';
import type { DayPlan, DayPlanTask } from '@product/api/gen/model';
import { HeaderTitle, PageTitle } from '@product/components/AppShell/HeaderTitle';
import tagClasses from '@product/features/board/Card.module.css';
import { AddFromPoolDialog } from '@product/features/plan/AddFromPoolDialog';
import {
  DayToolbar,
  PlanDraftGroup,
  PlanGroup,
  usePlanWrite,
} from '@product/features/plan/DayPlanPage';
import { DayPlanRow } from '@product/features/plan/DayPlanRow';
import { DayRulesDialog } from '@product/features/plan/DayRulesDialog';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { useOpenTask } from '@product/features/task/useOpenTask';
import { addDays, formatDeadline, todayLocal } from '@product/lib/dates';
import { formatDuration } from '@product/lib/duration';
import { CalendarDays, ListPlus, TriangleAlert } from 'lucide-react';
import { useState } from 'react';
import { type PlanConflict, useListPlanConflicts } from '../../../api/plan';
import { ConflictRow } from '../../../features/plan/ConflictRow';
import { t } from '../../i18n/t';

/*
 * The planned Day plan page (ADR 0008): the product page of `web/src` plus
 * (phase D, task 050) the Conflicts block and the predicted Cycle Tags of P-29
 * in the day header. The toolbar, the Plan draft block, the group and the Plan
 * date write come from the product module, and so do its other exports.
 */

export * from '@product/features/plan/DayPlanPage';

/** The planned field of `DayPlan`: the predicted Tags (D). */
type PlannedDayPlan = DayPlan & {
  predictedTagIds?: number[];
};

/** The list column of brief 10.7: 960 px inside the 24 px page padding, as the Agenda. */
const CONTENT_WIDTH = 1008;

/**
 * DayPlanPage is «План» at `/plan` (P-24, brief 10.7): one date at a time,
 * today first. The toolbar steps the date, builds the Plan draft of the date
 * (P-25) and opens «Правила дней» (9.17). Under the day header with the date's
 * Tags (phase D: and its predicted Cycle Tags) and the capacity bar come the
 * Conflicts on every date (phase D), the Plan draft, «Не сделано раньше (N)»
 * (today only) and «План (N)» with «Добавить из пула» (9.16); a date without
 * any of them shows the `EmptyState`. The shown date is page state;
 * `getDayPlan` always gets it, today too.
 */
export function DayPlanPage() {
  const tz = useOwnerTimeZone();
  const today = todayLocal(tz, Date.now());
  const [date, setDate] = useState(today);
  const plan = useGetDayPlan({ date });
  const conflicts = useListPlanConflicts();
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
        date={date}
        label={formatDeadline(date, null, tz, Date.now())}
        past={past}
        onStep={(days) => setDate((current) => addDays(current, days))}
        onRules={rules.open}
      />
      {plan.data === undefined || conflicts.data === undefined ? (
        <Center mt={32}>
          <Loader size="sm" />
        </Center>
      ) : (
        <DayPlanBody
          plan={plan.data}
          conflicts={conflicts.data}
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

interface DayPlanBodyProps {
  plan: PlannedDayPlan;
  /** Phase D: the Conflicts, shown on every date. */
  conflicts: PlanConflict[];
  names: Map<number, string>;
  tz: string;
  past: boolean;
  onOpen: (taskId: number) => void;
  onAddFromPool: () => void;
}

/** Everything under the toolbar: the day header, then the blocks or the empty state. */
function DayPlanBody({
  plan,
  conflicts,
  names,
  tz,
  past,
  onOpen,
  onAddFromPool,
}: DayPlanBodyProps) {
  const write = usePlanWrite();
  const toToday = (task: DayPlanTask) =>
    write(task, () => planTasks({ date: plan.today, taskIds: [task.taskId] }));
  const unplan = (task: DayPlanTask) =>
    write(task, () => updateTask(task.taskId, { version: task.version, planDate: null }));
  const draft = plan.draft ?? null;
  const empty =
    plan.planned.length === 0 &&
    plan.notDone.length === 0 &&
    draft === null &&
    conflicts.length === 0;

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
          {conflicts.length === 0 ? null : (
            <PlanGroup
              title={t('plan.conflicts', { n: conflicts.length })}
              icon={<TriangleAlert size={14} />}
              fill="var(--mantine-color-orange-light)"
              color="var(--mantine-color-orange-text)"
            >
              {conflicts.map((conflict) => (
                <ConflictRow
                  key={conflict.taskId}
                  conflict={conflict}
                  tagNames={names}
                  tz={tz}
                  onOpen={onOpen}
                  onMove={(row) =>
                    row.suggestedDate === null
                      ? undefined
                      : void planTasks({ date: row.suggestedDate, taskIds: [row.taskId] })
                  }
                  onToPool={() => undefined}
                  onCancel={() => undefined}
                />
              ))}
            </PlanGroup>
          )}
          {draft === null ? null : (
            <PlanDraftGroup draft={draft} today={plan.today} names={names} onOpen={onOpen} />
          )}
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
 * Tag chips (7.3) in name order, then (phase D) the predicted Cycle Tags as
 * «≈ нет сил», and the capacity «3 ч 30 мин из 4 ч», red over capacity; 8 px
 * under it the capacity bar as the Task modal bar (8.1), with the overrun
 * section in `--mj-overdue`.
 */
function DayHeader({ plan, names }: { plan: PlannedDayPlan; names: Map<number, string> }) {
  const predicted = plan.predictedTagIds ?? [];
  const own = plan.dateTagIds.filter((id) => !predicted.includes(id));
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
          {own.map((id) => (
            <span key={id} className={tagClasses.tag}>
              {names.get(id)}
            </span>
          ))}
          {predicted.map((id) => (
            <span key={id} className={tagClasses.tag}>
              {t('plan.predictedTag', { tag: names.get(id) ?? '' })}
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
