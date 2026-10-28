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
import { errorMessage } from '@product/api/errors';
import { getGetAgendaQueryKey } from '@product/api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '@product/api/gen/endpoints/board/board';
import {
  getGetDayPlanQueryKey,
  planTasks,
  useGetDayPlan,
} from '@product/api/gen/endpoints/plan/plan';
import { useListTags } from '@product/api/gen/endpoints/tags/tags';
import { getGetTaskQueryKey, updateTask } from '@product/api/gen/endpoints/tasks/tasks';
import type { DayPlan, DayPlanTask } from '@product/api/gen/model';
import { HeaderTitle, PageTitle } from '@product/components/AppShell/HeaderTitle';
import tagClasses from '@product/features/board/Card.module.css';
import { DayPlanRow } from '@product/features/plan/DayPlanRow';
import { invalidatePlanQueries } from '@product/features/plan/planCache';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { useOpenTask } from '@product/features/task/useOpenTask';
import { addDays, formatDeadline, todayLocal } from '@product/lib/dates';
import { formatDuration } from '@product/lib/duration';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { useQueryClient } from '@tanstack/react-query';
import {
  CalendarCog,
  CalendarDays,
  CheckCheck,
  ChevronLeft,
  ChevronRight,
  ListPlus,
  Sparkles,
  TriangleAlert,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import {
  acceptPlanDraft,
  acceptPlanDraftItem,
  buildPlanDraft,
  type PlanConflict,
  type PlanDraft,
  removePlanDraftItem,
  useListPlanConflicts,
} from '../../../api/plan';
import { AddFromPoolDialog } from '../../../features/plan/AddFromPoolDialog';
import { ConflictRow } from '../../../features/plan/ConflictRow';
import { DayRulesDialog } from '../../../features/plan/DayRulesDialog';
import { PlanDraftRow } from '../../../features/plan/PlanDraftRow';
import { t } from '../../i18n/t';

/*
 * The planned Day plan page (ADR 0008): the product page of `web/src` plus
 * (phase C2, task 049) «Предложить план» and the Plan draft block of P-25, and
 * (phase D, task 050) the Conflicts block and the predicted Cycle Tags of P-29
 * in the day header.
 */

/** The planned fields of `DayPlan`: the Plan draft (C2) and the predicted Tags (D). */
type PlannedDayPlan = DayPlan & {
  draft?: PlanDraft | null;
  predictedTagIds?: number[];
};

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
 * DayPlanPage is «План» at `/plan` (P-24, brief 10.7): one date at a time,
 * today first. The toolbar steps the date and opens «Правила дней» (9.17);
 * (phase C2) «Предложить план» builds the Plan draft of the date (P-25).
 * Under the day header with the date's Tags (phase D: and its predicted Cycle
 * Tags) and the capacity bar come the Conflicts on every date (phase D), the
 * Plan draft (phase C2), «Не сделано раньше (N)» (today only) and «План (N)»
 * with «Добавить из пула» (9.16); a date without any of them shows the
 * `EmptyState`. The shown date is page state; `getDayPlan` always gets it,
 * today too.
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
  const queryClient = useQueryClient();
  const [poolOpened, pool] = useDisclosure(false);
  const [rulesOpened, rules] = useDisclosure(false);
  const past = date < today;

  // The answer is the new draft of the date, so it goes straight into the Day plan.
  const suggest = async () => {
    const draft: PlanDraft | undefined = await buildPlanDraft({ date });
    if (draft !== undefined) {
      queryClient.setQueryData<PlannedDayPlan>(getGetDayPlanQueryKey({ date }), (current) =>
        current === undefined ? current : { ...current, draft },
      );
    }
  };

  return (
    <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
      <HeaderTitle>
        <PageTitle>{t('nav.plan')}</PageTitle>
      </HeaderTitle>
      <DayToolbar
        label={formatDeadline(date, null, tz, Date.now())}
        past={past}
        onStep={(days) => setDate((current) => addDays(current, days))}
        onSuggest={() => void suggest()}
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

interface DayToolbarProps {
  label: string;
  past: boolean;
  onStep: (days: number) => void;
  onSuggest: () => void;
  onRules: () => void;
}

/**
 * The toolbar of brief 10.7, controls 36 px and 8 px apart as the Timesheet:
 * «‹», the day label, «›», then «Предложить план» and «Правила дней» at the
 * right; below 48em the two Buttons take a second row, half width each.
 */
function DayToolbar({ label, past, onStep, onSuggest, onRules }: DayToolbarProps) {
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
      {/* Phase C2 (P-25): builds the Plan draft of the date; disabled on a past date. */}
      <Button
        size="sm"
        variant="default"
        leftSection={<Sparkles size={16} />}
        disabled={past}
        onClick={onSuggest}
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

interface PlanDraftGroupProps {
  draft: PlanDraft;
  today: string;
  names: Map<number, string>;
  onOpen: (taskId: number) => void;
}

/**
 * The Plan draft block of brief 10.7 (phase C2, P-25): the header bar on the
 * light primary fill with sparkles and «Предложенный план», «Принять всё» at
 * the right; the draft Tasks in draft order, or «Нечего предложить».
 */
function PlanDraftGroup({ draft, today, names, onOpen }: PlanDraftGroupProps) {
  return (
    <PlanGroup
      title={t('plan.draft')}
      icon={<Sparkles size={14} color="var(--mantine-primary-color-filled)" />}
      fill="var(--mantine-color-blue-light)"
      action={
        <Button
          size="compact-sm"
          variant="filled"
          leftSection={<CheckCheck size={14} />}
          onClick={() => void acceptPlanDraft(draft.date)}
        >
          {t('plan.acceptAll')}
        </Button>
      }
    >
      {draft.items.length === 0 ? (
        <Text h={40} px={10} fz={12} lh="40px" c="dimmed">
          {t('plan.draftEmpty')}
        </Text>
      ) : (
        draft.items.map((item) => (
          <PlanDraftRow
            key={item.taskId}
            item={item}
            today={today}
            tagNames={names}
            onOpen={onOpen}
            onAccept={(row) => void acceptPlanDraftItem(draft.date, row.taskId)}
            onRemove={(row) => void removePlanDraftItem(draft.date, row.taskId)}
          />
        ))
      )}
    </PlanGroup>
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
