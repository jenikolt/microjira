import { Box, Button, Center, EmptyState, Group, Loader, Stack, Text } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { RotateCw, Timer } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { useGetTimesheet } from '../../api/gen/endpoints/timesheet/timesheet';
import type { TimesheetDay } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatDuration } from '../../lib/duration';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { TimesheetDayGroup } from './TimesheetDayGroup';
import { ALL_PROJECTS, TimesheetToolbar } from './TimesheetToolbar';
import { useTimesheetWeek } from './useTimesheetWeek';

/**
 * The list column is 960 px wide inside the 24 px page padding of brief §10
 * and design frame 70 (240 + 24 … 240 + 24 + 960 = 1224), as on the Agenda.
 */
const CONTENT_WIDTH = 1008;

/**
 * TimesheetPage is `/time` (P-9, brief 10.4): one ISO week Monday to Sunday in
 * the Owner time zone, the Time entries of every Project or of one, a group per
 * day that has entries, the week total, and the states of P-19 — loading, a
 * failed read with `common.retry`, and `timesheet.empty` for a week without
 * entries. The page title comes from the route's `titleKey` (003, brief 6.1); the
 * page mounts no `HeaderTitle`.
 */
export function TimesheetPage() {
  const tz = useOwnerTimeZone();
  const { week, currentWeek, isCurrentWeek, goToWeek } = useTimesheetWeek(tz);
  const [projectId, setProjectId] = useState<string>(ALL_PROJECTS);
  const projects = useListProjects();
  const sheet = useGetTimesheet(
    projectId === ALL_PROJECTS ? { week } : { week, projectId: Number(projectId) },
  );
  const reported = useRef(false);

  const failed = sheet.isError;

  // One notification per failure, not one per render (P-19).
  useEffect(() => {
    if (failed && !reported.current) {
      reported.current = true;
      notifications.show({ color: 'red', message: errorMessage(sheet.error) });
    }

    if (!failed) {
      reported.current = false;
    }
  }, [failed, sheet.error]);

  const toolbar = (
    <TimesheetToolbar
      week={week}
      tz={tz}
      currentWeek={currentWeek}
      isCurrentWeek={isCurrentWeek}
      onWeekChange={goToWeek}
      projects={projects.data ?? []}
      projectId={projectId}
      onProjectChange={setProjectId}
    />
  );

  return (
    <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
      {toolbar}
      <TimesheetBody sheet={sheet.data} failed={failed} tz={tz} onRetry={sheet.refetch} />
    </Box>
  );
}

interface TimesheetBodyProps {
  sheet: { days: TimesheetDay[]; totalMinutes: number } | undefined;
  failed: boolean;
  tz: string;
  onRetry: () => void;
}

/**
 * TimesheetBody is everything under the toolbar: a `Loader` while the week is on
 * its way, the `common.retry` button after a failed read (P-19), the empty state
 * of a week without entries, or the week total and the day groups (brief 10.4).
 */
function TimesheetBody({ sheet, failed, tz, onRetry }: TimesheetBodyProps) {
  if (sheet === undefined) {
    return failed ? (
      <Center mt={32}>
        <Button
          variant="default"
          size="sm"
          leftSection={<RotateCw size={16} />}
          onClick={() => void onRetry()}
        >
          {t('common.retry')}
        </Button>
      </Center>
    ) : (
      <Center mt={32}>
        <Loader size="sm" />
      </Center>
    );
  }

  // Days without Time entries are hidden; a week where every day is empty has
  // no total either (12.1 #6, brief 10.4).
  if (sheet.days.every((day) => day.entries.length === 0)) {
    return <EmptyState mt={64} icon={<Timer size={24} />} title={t('timesheet.empty')} />;
  }

  return (
    <>
      <Group gap={8} align="baseline" mt={12}>
        <Text fz={12} lh="18px" c="dimmed">
          {t('timesheet.weekTotal')}
        </Text>
        <Text fz={15} lh="22px" fw={600}>
          {formatDuration(sheet.totalMinutes)}
        </Text>
      </Group>
      {/* Frame 70: the first day group sits 16 px under the week total, as groups do. */}
      <Stack gap={16} mt={16}>
        {sheet.days
          .filter((day) => day.entries.length > 0)
          .map((day) => (
            <TimesheetDayGroup key={day.date} day={day} tz={tz} />
          ))}
      </Stack>
    </>
  );
}
