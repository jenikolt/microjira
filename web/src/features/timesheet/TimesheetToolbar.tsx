import type { ComboboxItem } from '@mantine/core';
import { ActionIcon, Box, Button, ColorSwatch, Group, Select, Stack, Text } from '@mantine/core';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import type { Project } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatWeekLabel, type IsoWeek, shiftWeek } from '../../lib/dates';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { projectColorVar } from '../../theme/projectColor';

/** The value of the Project filter while every Project is shown (P-9). */
export const ALL_PROJECTS = 'all';

export interface TimesheetToolbarProps {
  week: IsoWeek;
  /** The Owner time zone: the week label reads in it (A-9). */
  tz: string;
  currentWeek: IsoWeek;
  isCurrentWeek: boolean;
  onWeekChange: (week: IsoWeek) => void;
  /** Every Project in sidebar order, for the filter (010). */
  projects: Project[];
  projectId: string;
  onProjectChange: (projectId: string) => void;
}

/**
 * TimesheetToolbar is the toolbar of `/time` (P-9, brief 10.4): the two chevrons
 * around the week label, the `timesheet.thisWeek` button — disabled while the
 * current week is shown — and the Project filter. Below 48em the filter takes its
 * own full-width line under the week controls (brief 10.4, mobile).
 */
export function TimesheetToolbar({
  week,
  tz,
  currentWeek,
  isCurrentWeek,
  onWeekChange,
  projects,
  projectId,
  onProjectChange,
}: TimesheetToolbarProps) {
  const isDesktop = useIsDesktop();

  const controls = (flexible: boolean) => (
    <WeekControls
      week={week}
      tz={tz}
      currentWeek={currentWeek}
      isCurrentWeek={isCurrentWeek}
      onWeekChange={onWeekChange}
      flexible={flexible}
    />
  );

  if (!isDesktop) {
    return (
      <Stack gap={8}>
        <Group gap={8} wrap="nowrap" align="center">
          {controls(true)}
        </Group>
        <ProjectFilter
          projects={projects}
          projectId={projectId}
          onProjectChange={onProjectChange}
          width="100%"
        />
      </Stack>
    );
  }

  return (
    <Group gap={8} wrap="nowrap" align="center">
      {controls(false)}
      <Box style={{ flex: 1 }} />
      <ProjectFilter
        projects={projects}
        projectId={projectId}
        onProjectChange={onProjectChange}
        width={200}
      />
    </Group>
  );
}

interface WeekControlsProps {
  week: IsoWeek;
  tz: string;
  currentWeek: IsoWeek;
  isCurrentWeek: boolean;
  onWeekChange: (week: IsoWeek) => void;
  /** Below 48em the label takes the room that is left and centers itself. */
  flexible: boolean;
}

/** The four controls of the week: two chevrons, the label and the this-week button. */
function WeekControls({
  week,
  tz,
  currentWeek,
  isCurrentWeek,
  onWeekChange,
  flexible,
}: WeekControlsProps) {
  return (
    <>
      <ActionIcon
        size="input-sm"
        aria-label={t('timesheet.previousWeek')}
        onClick={() => onWeekChange(shiftWeek(week, -1))}
      >
        <ChevronLeft size={16} />
      </ActionIcon>
      <Text
        fz={13}
        lh="20px"
        fw={600}
        ta="center"
        miw={120}
        style={{ fontVariantNumeric: 'tabular-nums', flex: flexible ? 1 : undefined }}
      >
        {formatWeekLabel(week, tz, Date.now())}
      </Text>
      <ActionIcon
        size="input-sm"
        aria-label={t('timesheet.nextWeek')}
        onClick={() => onWeekChange(shiftWeek(week, 1))}
      >
        <ChevronRight size={16} />
      </ActionIcon>
      <Button
        size="sm"
        variant="default"
        disabled={isCurrentWeek}
        onClick={() => onWeekChange(currentWeek)}
      >
        {t('timesheet.thisWeek')}
      </Button>
    </>
  );
}

interface ProjectFilterProps {
  projects: Project[];
  projectId: string;
  onProjectChange: (projectId: string) => void;
  width: number | string;
}

/**
 * ProjectFilter is the all-Projects Select of P-9 (`timesheet.allProjects`): the
 * first option shows every Project, then one option per Project in sidebar order
 * with its color dot (brief 10.4, 010).
 */
function ProjectFilter({ projects, projectId, onProjectChange, width }: ProjectFilterProps) {
  return (
    <Select
      w={width}
      allowDeselect={false}
      aria-label={t('timesheet.allProjects')}
      data={[
        { value: ALL_PROJECTS, label: t('timesheet.allProjects') },
        ...projects.map((project) => ({ value: String(project.id), label: project.name })),
      ]}
      value={projectId}
      onChange={(value) => onProjectChange(value ?? ALL_PROJECTS)}
      renderOption={({ option }) => <ProjectOption option={option} projects={projects} />}
    />
  );
}

/** One option of the filter: the color dot of its Project before the name. */
function ProjectOption({ option, projects }: { option: ComboboxItem; projects: Project[] }) {
  const project = projects.find((item) => String(item.id) === option.value);

  return (
    <Group gap={8} wrap="nowrap">
      {project === undefined ? null : (
        <ColorSwatch size={8} color={projectColorVar(project.color)} withShadow={false} />
      )}
      <span>{option.label}</span>
    </Group>
  );
}
