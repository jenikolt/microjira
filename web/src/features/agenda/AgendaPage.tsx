import { Box, EmptyState, Skeleton, Stack, Text } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { CalendarCheck } from 'lucide-react';
import { type ReactNode, useEffect, useRef } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey, useGetAgenda } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import {
  getListProjectsQueryKey,
  useListProjects,
} from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useCompleteTask } from '../../api/gen/endpoints/tasks/tasks';
import type { AgendaItem } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { NoProjectsState } from '../projects/NoProjectsState';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { useOpenTask } from '../task/useOpenTask';
import { AgendaRow } from './AgendaRow';
import { agendaDayLabel, groupUpcomingByDate } from './agendaView';

/** The Agenda follows the clock while it stays open (task 023 decision). */
const REFETCH_INTERVAL = 60_000;

/**
 * The list column is 960 px wide inside the 24 px page padding of brief 10.2 and
 * design frame 10 (240 + 24 … 240 + 24 + 960 = 1224).
 */
const CONTENT_WIDTH = 1008;

/**
 * AgendaPage is `/` (P-8, brief 10.2): every Task with a Deadline that is
 * neither Completed nor Archived, from all Projects, in the overdue group, the
 * today group and the upcoming group with its day sub-headers. A row opens the
 * Task modal through `?task=<id>`; its ⋯ completes the Task. An Instance
 * without a Project shows the P-2 empty state instead, and a page whose three
 * groups are empty shows the P-8 empty state.
 */
export function AgendaPage() {
  const tz = useOwnerTimeZone();
  const projects = useListProjects();
  const agenda = useGetAgenda({ query: { refetchInterval: REFETCH_INTERVAL } });
  const openTask = useOpenTask();
  const queryClient = useQueryClient();
  const reported = useRef(false);

  // The P-6/P-8 done action: the Task moves to the end of its leftmost Final
  // column. The caches follow A-14.3 with no optimistic update; a failed write
  // shows its message and rereads the Agenda (for example after task_archived).
  const complete = useCompleteTask({
    mutation: {
      onSuccess: (task) => {
        queryClient.setQueryData(getGetTaskQueryKey(task.id), task);
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(task.projectId) });
        void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
      },
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
      },
    },
  });

  const failed = agenda.isError;

  // One notification per failed read, not one per render (P-19).
  useEffect(() => {
    if (failed && !reported.current) {
      reported.current = true;
      notifications.show({ color: 'red', message: errorMessage(agenda.error) });
    }

    if (!failed) {
      reported.current = false;
    }
  }, [failed, agenda.error]);

  // P-2: an Instance without a Project has nothing to show on the Agenda, so
  // the way to the first Project replaces the page.
  if (projects.data !== undefined && projects.data.length === 0) {
    return <NoProjectsState />;
  }

  if (agenda.data === undefined) {
    if (failed) {
      return null;
    }

    return (
      <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
        <Stack gap={8}>
          <Skeleton height={40} />
          <Skeleton height={40} />
          <Skeleton height={40} />
        </Stack>
      </Box>
    );
  }

  const { overdue, today, upcoming } = agenda.data;

  if (overdue.length === 0 && today.length === 0 && upcoming.length === 0) {
    return (
      <Box pt={{ base: 96, sm: 250 }} style={{ display: 'flex', justifyContent: 'center' }}>
        <EmptyState icon={<CalendarCheck size={24} />} title={t('agenda.empty')} />
      </Box>
    );
  }

  const onDone = (item: AgendaItem) => complete.mutate({ taskId: item.taskId });

  return (
    <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
      <Stack gap={16}>
        <AgendaGroup name={t('agenda.group.overdue')} items={overdue}>
          {overdue.map((item) => (
            <AgendaRow key={item.taskId} item={item} onOpen={openTask} onDone={onDone} />
          ))}
        </AgendaGroup>
        <AgendaGroup name={t('agenda.group.today')} items={today}>
          {today.map((item) => (
            <AgendaRow key={item.taskId} item={item} onOpen={openTask} onDone={onDone} />
          ))}
        </AgendaGroup>
        <AgendaGroup name={t('agenda.group.upcoming')} items={upcoming}>
          {groupUpcomingByDate(upcoming).map((day) => (
            <Box key={day.date}>
              <Box
                data-testid="agenda-day"
                h={28}
                px={10}
                style={{ display: 'flex', alignItems: 'center' }}
              >
                <Text fz={12} lh="18px" fw={500} c="dimmed">
                  {agendaDayLabel(day.date, tz, Date.now())}
                </Text>
              </Box>
              {day.items.map((item) => (
                <AgendaRow key={item.taskId} item={item} onOpen={openTask} onDone={onDone} />
              ))}
            </Box>
          ))}
        </AgendaGroup>
      </Stack>
    </Box>
  );
}

interface AgendaGroupProps {
  name: string;
  items: AgendaItem[];
  children: ReactNode;
}

/**
 * AgendaGroup is one group of the Agenda (brief 10.2 and §10): a 32 px header
 * bar with the name (13/20 600) and the count (12/18 dimmed, tabular figures),
 * then its rows or day sub-headers with no gap between them. A group without
 * items is not rendered at all, so the count is never 0.
 */
function AgendaGroup({ name, items, children }: AgendaGroupProps) {
  return (
    <Box data-testid="agenda-group">
      <Box
        h={32}
        px={10}
        bg="var(--mj-column-bg)"
        bdrs="sm"
        style={{ display: 'flex', alignItems: 'center', gap: 6 }}
      >
        <Text data-testid="agenda-group-name" fz={13} lh="20px" fw={600}>
          {name}
        </Text>
        <Text
          data-testid="agenda-group-count"
          fz={12}
          lh="18px"
          c="dimmed"
          style={{ fontVariantNumeric: 'tabular-nums' }}
        >
          {items.length}
        </Text>
      </Box>
      {children}
    </Box>
  );
}
