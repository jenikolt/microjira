import { Box, Group, Stack, Text } from '@mantine/core';
import type { TimesheetDay } from '../../api/gen/model';
import { formatWeekdayDate } from '../../lib/dates';
import { formatDuration } from '../../lib/duration';
import { TimesheetRow } from './TimesheetRow';

export interface TimesheetDayGroupProps {
  day: TimesheetDay;
  /** The Owner time zone of every date and of the inline edit (A-9). */
  tz: string;
}

/**
 * TimesheetDayGroup is one day of the Timesheet (P-9, brief 10.4 and §10): a
 * 32 px header bar with the weekday date at the left and the day total at the
 * right, then the rows of that day in API order — oldest `createdAt` first. The
 * page renders a group only for a day that has entries (12.1 #6).
 */
export function TimesheetDayGroup({ day, tz }: TimesheetDayGroupProps) {
  return (
    <Box data-testid="timesheet-day">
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
          {formatWeekdayDate(day.date, tz, Date.now())}
        </Text>
        <Text fz={13} lh="20px" fw={600}>
          {formatDuration(day.totalMinutes)}
        </Text>
      </Group>
      <Stack gap={0}>
        {day.entries.map((entry) => (
          <TimesheetRow key={entry.id} entry={entry} tz={tz} />
        ))}
      </Stack>
    </Box>
  );
}
