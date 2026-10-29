import {
  Box,
  Center,
  EmptyState,
  Group,
  Loader,
  SegmentedControl,
  SimpleGrid,
  Stack,
  Text,
} from '@mantine/core';
import { ChartColumn } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { useGetStatistics } from '../../api/gen/endpoints/statistics/statistics';
import { useListTags } from '../../api/gen/endpoints/tags/tags';
import type { Statistics, StatisticsPeriod } from '../../api/gen/model';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { t } from '../../i18n/t';
import { useIsDesktop } from '../../lib/useIsDesktop';
import classes from './Stats.module.css';

/** The list column of brief 10.8: 960 px inside the 24 px page padding, as the Agenda. */
const CONTENT_WIDTH = 1008;

const periods: { value: StatisticsPeriod; label: string }[] = [
  { value: 4, label: t('stats.weeks4') },
  { value: 8, label: t('stats.weeks8') },
  { value: 12, label: t('stats.weeks12') },
];

/**
 * StatsPage is `nav.stats` at `/stats` (P-28, brief 10.8): the period
 * `SegmentedControl` (`stats.weeks8` by default) and four Statistics blocks:
 * `stats.timeByTags` full width; `stats.completedPerWeek` and
 * `stats.completedLate` side by side; `stats.estimateAccuracy` under them on
 * the left. With no Time entry and no completion in the period the page shows
 * `stats.tooLittleData`. The charts of the blocks come with task 076 part C.
 */
export function StatsPage() {
  const isDesktop = useIsDesktop();
  const [period, setPeriod] = useState<StatisticsPeriod>(8);
  const stats = useGetStatistics({ weeks: period });
  // The series names come from the Tags and the Projects.
  const tags = useListTags();
  const projects = useListProjects();

  return (
    <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
      <HeaderTitle>
        <PageTitle>{t('nav.stats')}</PageTitle>
      </HeaderTitle>
      <SegmentedControl
        size="sm"
        fullWidth={!isDesktop}
        data={periods.map((item) => ({ value: String(item.value), label: item.label }))}
        value={String(period)}
        onChange={(value) => setPeriod(Number(value) as StatisticsPeriod)}
      />
      {stats.data === undefined || tags.data === undefined || projects.data === undefined ? (
        <Center mt={32}>
          <Loader size="sm" />
        </Center>
      ) : (
        <StatsBody stats={stats.data} />
      )}
    </Box>
  );
}

/** Everything under the toolbar: the blocks, or the `EmptyState` of too little data. */
function StatsBody({ stats }: { stats: Statistics }) {
  const spent = stats.tagSeries.some((series) => series.totalMinutes > 0);
  const completed = stats.weeks.some((week) => week.completedCount > 0);
  if (!spent && !completed) {
    return <EmptyState mt={64} icon={<ChartColumn size={24} />} title={t('stats.tooLittleData')} />;
  }

  return (
    <Stack gap={16} mt={16}>
      <StatsBlock title={t('stats.timeByTags')} empty={!spent} />
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing={16}>
        <StatsBlock title={t('stats.completedPerWeek')} empty={!completed} />
        <StatsBlock
          title={t('stats.completedLate')}
          empty={stats.weeks.every((week) => week.completedWithDeadlineCount === 0)}
        />
        <StatsBlock
          title={t('stats.estimateAccuracy')}
          empty={stats.months.every((month) => month.taskCount === 0)}
        />
      </SimpleGrid>
    </Stack>
  );
}

interface StatsBlockProps {
  title: string;
  action?: ReactNode;
  note?: string;
  /** No data in the period: the title stays and a text stands in for the chart. */
  empty: boolean;
  /** The chart of the block. */
  children?: ReactNode;
}

/** A Statistics block of brief 10.8: the glass of section 2, padding 16, the h3 title row. */
export function StatsBlock({ title, action, note, empty, children }: StatsBlockProps) {
  return (
    <Box className={`mj-glass ${classes.block}`}>
      <Group justify="space-between" wrap="nowrap" gap={8}>
        <Text component="h3" fz={14} lh="20px" fw={600} m={0}>
          {title}
        </Text>
        {action}
      </Group>
      {note === undefined ? null : (
        <Text fz={12} lh="18px" c="dimmed" mt={4}>
          {note}
        </Text>
      )}
      <Box mt={12}>
        {empty ? (
          <Center h={120}>
            <Text fz={12} lh="18px" c="dimmed">
              {t('stats.noData')}
            </Text>
          </Center>
        ) : (
          children
        )}
      </Box>
    </Box>
  );
}
