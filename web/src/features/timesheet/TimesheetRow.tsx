import { Box, ColorSwatch, Group, Text, UnstyledButton } from '@mantine/core';
import { useHover } from '@mantine/hooks';
import type { TimesheetEntry } from '../../api/gen/model';
import { formatDuration } from '../../lib/duration';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { useOpenTask } from '../task/useOpenTask';

export interface TimesheetRowProps {
  entry: TimesheetEntry;
  /** The Owner time zone, so the inline edit of part D reads the P-9 dates (A-9). */
  tz: string;
}

/**
 * TimesheetRow is one row of the Timesheet (P-9, brief 10.4): on a desktop one
 * 40 px line with the Project, the Task Title, the duration and the note; below
 * 48em two 56 px lines. Only the Title is a button — its actions are siblings,
 * because a button may not wrap a button (brief §11) — and it opens the Task
 * modal through `?task=` (P-15), which keeps the shown week.
 */
export function TimesheetRow({ entry }: TimesheetRowProps) {
  const isDesktop = useIsDesktop();
  const { hovered, ref } = useHover<HTMLDivElement>();

  return (
    <Box
      ref={ref}
      data-testid="timesheet-row"
      style={{
        height: isDesktop ? 40 : 56,
        display: 'flex',
        flexDirection: isDesktop ? 'row' : 'column',
        alignItems: isDesktop ? 'center' : 'stretch',
        justifyContent: isDesktop ? undefined : 'center',
        gap: isDesktop ? 12 : 2,
        background: hovered ? 'var(--mj-row-hover)' : undefined,
        borderBottom: '1px solid var(--mj-border)',
      }}
    >
      {isDesktop ? (
        <>
          <ProjectCell entry={entry} width={120} />
          <TaskTitleButton entry={entry} />
          <DurationCell entry={entry} width={80} />
          <NoteCell entry={entry} width={240} />
        </>
      ) : (
        <>
          <Group gap={8} wrap="nowrap" align="center">
            <TaskTitleButton entry={entry} />
            <DurationCell entry={entry} />
          </Group>
          <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
            <ColorSwatch
              size={8}
              color={`var(--mantine-color-${entry.projectColor}-6)`}
              withShadow={false}
            />
            <Text fz={11} lh="16px" c="dimmed" truncate>
              {entry.note === '' ? entry.projectName : `${entry.projectName} · ${entry.note}`}
            </Text>
          </Group>
        </>
      )}
    </Box>
  );
}

/** The Project cell: the 010 color dot and the name, 12/18 dimmed (brief 10.4). */
function ProjectCell({ entry, width }: { entry: TimesheetEntry; width: number }) {
  return (
    <Group gap={6} wrap="nowrap" w={width} style={{ flexShrink: 0 }}>
      <ColorSwatch
        size={8}
        color={`var(--mantine-color-${entry.projectColor}-6)`}
        withShadow={false}
      />
      <Text fz={12} lh="18px" c="dimmed" truncate>
        {entry.projectName}
      </Text>
    </Group>
  );
}

/** The Task Title, the one button of the row: it opens the Task modal (P-15). */
function TaskTitleButton({ entry }: { entry: TimesheetEntry }) {
  const openTask = useOpenTask();

  return (
    <UnstyledButton
      onClick={() => openTask(entry.taskId)}
      style={{ flex: 1, minWidth: 0, textAlign: 'left' }}
    >
      <Text fz={13} lh="20px" fw={500} truncate>
        {entry.taskTitle}
      </Text>
    </UnstyledButton>
  );
}

/** The duration cell: 13/20 in its own column, right-aligned on a desktop. */
function DurationCell({ entry, width }: { entry: TimesheetEntry; width?: number }) {
  return (
    <Box w={width} style={{ flexShrink: 0 }}>
      <Text fz={13} lh="20px" ta={width === undefined ? undefined : 'right'}>
        {formatDuration(entry.minutes)}
      </Text>
    </Box>
  );
}

/** The note cell: 12/18 dimmed; a Time entry without a note leaves it empty. */
function NoteCell({ entry, width }: { entry: TimesheetEntry; width: number }) {
  return (
    <Box w={width} style={{ flexShrink: 0 }}>
      {entry.note === '' ? null : (
        <Text fz={12} lh="18px" c="dimmed" truncate>
          {entry.note}
        </Text>
      )}
    </Box>
  );
}
