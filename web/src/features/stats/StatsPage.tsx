import {
  Box,
  Center,
  EmptyState,
  Group,
  Loader,
  SegmentedControl,
  SimpleGrid,
  Stack,
  Switch,
  Text,
} from '@mantine/core';
import dayjs from 'dayjs';
import { ChartColumn } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { useGetStatistics } from '../../api/gen/endpoints/statistics/statistics';
import { useListTags } from '../../api/gen/endpoints/tags/tags';
import type {
  Project,
  Statistics,
  StatisticsPeriod,
  StatisticsSeries,
  Tag,
} from '../../api/gen/model';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format, t } from '../../i18n/t';
import { capitalizeFirst, formatWeekLabel, todayLocal } from '../../lib/dates';
import { formatDuration } from '../../lib/duration';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { projectColorVar } from '../../theme/projectColor';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import classes from './Stats.module.css';
import {
  StatsChart,
  StatsLegend,
  type StatsRow,
  type StatsSeries,
  TooltipLine,
} from './StatsChart';

/** The list column of brief 10.8: 960 px inside the 24 px page padding, as the Agenda. */
const CONTENT_WIDTH = 1008;

const periods: { value: StatisticsPeriod; label: string }[] = [
  { value: 4, label: t('stats.weeks4') },
  { value: 8, label: t('stats.weeks8') },
  { value: 12, label: t('stats.weeks12') },
];

/** One shown series of `stats.timeByTags`, with its weekly values. */
interface TimeSeries extends StatsSeries {
  total: number;
  values: number[];
}

/**
 * StatsPage is `nav.stats` at `/stats` (P-28, brief 10.8): the period
 * `SegmentedControl` (`stats.weeks8` by default) and four Statistics blocks:
 * `stats.timeByTags` full width with `stats.byProjects`, the note, the stacked
 * chart and the legend; `stats.completedPerWeek` and `stats.completedLate`
 * side by side; `stats.estimateAccuracy` under them on the left. With no Time
 * entry and no completion in the period the page shows `stats.tooLittleData`.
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
        <StatsBody stats={stats.data} tags={tags.data} projects={projects.data} />
      )}
    </Box>
  );
}

/** Everything under the toolbar: the blocks, or the `EmptyState` of too little data. */
interface StatsBodyProps {
  stats: Statistics;
  tags: Tag[];
  projects: Project[];
}

function StatsBody({ stats, tags, projects }: StatsBodyProps) {
  const isDesktop = useIsDesktop();
  const tz = useOwnerTimeZone();
  const now = Date.now();
  const [byProjects, setByProjects] = useState(false);

  const spent = stats.tagSeries.some((series) => series.totalMinutes > 0);
  const completed = stats.weeks.some((week) => week.completedCount > 0);
  if (!spent && !completed) {
    return <EmptyState mt={64} icon={<ChartColumn size={24} />} title={t('stats.tooLittleData')} />;
  }

  const currentYear = dayjs.utc(todayLocal(tz, now)).year();
  const weekTick = (key: string) => {
    const monday = stats.weeks.find((week) => week.week === key)?.from ?? key;
    const date = dayjs.utc(monday).locale('ru');
    return date.format(date.year() === currentYear ? 'D MMM' : 'D MMM YYYY');
  };
  const weekLabel = (key: string) => formatWeekLabel(key, tz, now);

  const timeSeries = byProjects
    ? projectTimeSeries(stats, projects)
    : tagTimeSeries(stats, new Map(tags.map((tag) => [tag.id, tag.name])));
  const timeRows: StatsRow[] = stats.weeks.map((week, index) => ({
    key: week.week,
    ...Object.fromEntries(timeSeries.map((series) => [series.key, series.values[index]])),
  }));
  const maxStack = Math.max(
    0,
    ...stats.weeks.map((_, index) =>
      timeSeries.reduce((sum, series) => sum + series.values[index], 0),
    ),
  );

  const doneRows: StatsRow[] = stats.weeks.map((week) => ({
    key: week.week,
    done: week.completedCount,
  }));
  const lateRows: StatsRow[] = stats.weeks.map((week) => ({
    key: week.week,
    late:
      week.completedWithDeadlineCount === 0
        ? null
        : Math.round((week.completedLateCount / week.completedWithDeadlineCount) * 100),
  }));
  const monthRows: StatsRow[] = stats.months.map((month) => ({
    key: month.month,
    ratio: month.medianRatio === null ? null : Math.round(month.medianRatio * 100),
  }));
  const monthLabel = (key: string) => {
    const date = dayjs.utc(`${key}-01`).locale('ru');
    return capitalizeFirst(date.format(date.year() === currentYear ? 'MMMM' : 'MMMM YYYY'));
  };
  const monthCount = (key: string) => {
    const count = stats.months.find((month) => month.month === key)?.taskCount ?? 0;
    return count === 0 ? null : format(plural(count, ru.stats.taskCount), { n: count });
  };

  const percent = (value: number) => t('stats.percent', { n: value });
  const bigHeight = isDesktop ? 220 : 200;
  const smallHeight = isDesktop ? 180 : 160;
  const single = (key: string): StatsSeries[] => [{ key, color: 'var(--mj-chart-1)', name: key }];

  return (
    <Stack gap={16} mt={16}>
      <StatsBlock
        title={t('stats.timeByTags')}
        action={
          <Switch
            size="sm"
            label={t('stats.byProjects')}
            checked={byProjects}
            onChange={(event) => setByProjects(event.currentTarget.checked)}
          />
        }
        note={byProjects ? undefined : t('stats.multiTagNote')}
        empty={timeSeries.length === 0}
      >
        <StatsChart
          rows={timeRows}
          series={timeSeries}
          stacked
          height={bigHeight}
          ticks={hourTicks(maxStack)}
          formatY={formatDuration}
          formatX={weekTick}
          tooltip={(key) => {
            const index = stats.weeks.findIndex((week) => week.week === key);
            return (
              <>
                <TooltipLine value={weekLabel(key)} />
                {[...timeSeries]
                  .reverse()
                  .filter((series) => series.values[index] > 0)
                  .map((series) => (
                    <TooltipLine
                      key={series.key}
                      color={series.color}
                      name={series.name}
                      value={formatDuration(series.values[index])}
                    />
                  ))}
              </>
            );
          }}
        />
        <StatsLegend
          items={timeSeries.map((series) => ({
            key: series.key,
            color: series.color,
            name: series.name,
            total: formatDuration(series.total),
          }))}
        />
      </StatsBlock>
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing={16}>
        <StatsBlock title={t('stats.completedPerWeek')} empty={!completed}>
          <StatsChart
            rows={doneRows}
            series={single('done')}
            height={smallHeight}
            ticks={countTicks(Math.max(0, ...doneRows.map((row) => Number(row.done))))}
            formatY={String}
            formatX={weekTick}
            tooltip={(key) => (
              <>
                <TooltipLine value={weekLabel(key)} />
                <TooltipLine
                  value={String(stats.weeks.find((week) => week.week === key)?.completedCount ?? 0)}
                />
              </>
            )}
          />
        </StatsBlock>
        <StatsBlock
          title={t('stats.completedLate')}
          empty={stats.weeks.every((week) => week.completedWithDeadlineCount === 0)}
        >
          <StatsChart
            rows={lateRows}
            series={single('late')}
            height={smallHeight}
            ticks={[0, 50, 100]}
            formatY={percent}
            formatX={weekTick}
            tooltip={(key) => {
              const week = stats.weeks.find((item) => item.week === key);
              return (
                <>
                  <TooltipLine value={weekLabel(key)} />
                  {week === undefined || week.completedWithDeadlineCount === 0 ? null : (
                    <TooltipLine
                      value={t('board.filter.countOf', {
                        shown: week.completedLateCount,
                        total: week.completedWithDeadlineCount,
                      })}
                    />
                  )}
                </>
              );
            }}
          />
        </StatsBlock>
        <StatsBlock
          title={t('stats.estimateAccuracy')}
          empty={stats.months.every((month) => month.taskCount === 0)}
        >
          <StatsChart
            rows={monthRows}
            series={single('ratio')}
            height={smallHeight}
            ticks={percentTicks(Math.max(0, ...monthRows.map((row) => Number(row.ratio ?? 0))))}
            formatY={percent}
            formatX={monthLabel}
            subTick={monthCount}
            tooltip={(key) => {
              const row = monthRows.find((item) => item.key === key);
              const count = monthCount(key);
              return (
                <>
                  <TooltipLine value={monthLabel(key)} />
                  {row?.ratio == null ? null : <TooltipLine value={percent(Number(row.ratio))} />}
                  {count === null ? null : <TooltipLine value={count} />}
                </>
              );
            }}
          />
        </StatsBlock>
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
  children: ReactNode;
}

/** A Statistics block of brief 10.8: the glass of section 2, padding 16, the h3 title row. */
function StatsBlock({ title, action, note, empty, children }: StatsBlockProps) {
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

/** The weekly values of the series at `index` of `stats.weeks`. */
function seriesValues(stats: Statistics, field: 'tagMinutes' | 'projectMinutes', index: number) {
  return stats.weeks.map((week) => week[field][index] ?? 0);
}

/**
 * The Tag series of 12.1 #25, from the bottom up: the Tags by Spent time, most
 * first, in `--mj-chart-1` … `-6` by that position, then `stats.other`
 * and `stats.untagged`; a series with 0 in the period is left out.
 */
function tagTimeSeries(stats: Statistics, names: Map<number, string>): TimeSeries[] {
  let position = 0;
  return stats.tagSeries.flatMap((series: StatisticsSeries, index) => {
    if (series.kind === 'tag') {
      position += 1;
    }
    if (series.totalMinutes === 0) {
      return [];
    }
    const name =
      series.kind === 'tag'
        ? (names.get(series.id ?? 0) ?? '')
        : series.kind === 'other'
          ? t('stats.other')
          : t('stats.untagged');
    const color =
      series.kind === 'tag'
        ? `var(--mj-chart-${position})`
        : series.kind === 'other'
          ? 'var(--mj-chart-other)'
          : 'var(--mj-chart-none)';
    return [
      {
        key: `s${index}`,
        name,
        color,
        total: series.totalMinutes,
        values: seriesValues(stats, 'tagMinutes', index),
      },
    ];
  });
}

/**
 * `stats.byProjects` (12.1 #25): the Projects from the bottom up in sidebar
 * order, each in its dot color, then `stats.other`; no `stats.untagged`.
 */
function projectTimeSeries(stats: Statistics, projects: Project[]): TimeSeries[] {
  const order = (id: number | null) => projects.findIndex((project) => project.id === id);
  return stats.projectSeries
    .map((series, index) => ({ series, index }))
    .filter(({ series }) => series.totalMinutes > 0)
    .sort((a, b) => {
      if (a.series.kind !== b.series.kind) {
        return a.series.kind === 'project' ? -1 : 1;
      }
      return order(a.series.id) - order(b.series.id);
    })
    .map(({ series, index }) => {
      const project = projects.find((item) => item.id === series.id);
      return {
        key: `p${index}`,
        name: series.kind === 'project' ? (project?.name ?? '') : t('stats.other'),
        color:
          series.kind === 'project' && project !== undefined
            ? projectColorVar(project.color)
            : 'var(--mj-chart-other)',
        total: series.totalMinutes,
        values: seriesValues(stats, 'projectMinutes', index),
      };
    });
}

/** Four steps of whole hours (1, 2, 4, 8 … h) up to the highest stack: 0–16 h ticks every 4 h (10.8). */
function hourTicks(max: number): number[] {
  let step = 60;
  while (step * 4 < max) {
    step *= 2;
  }
  return [0, 1, 2, 3, 4].map((n) => n * step);
}

/** Four steps of whole Tasks up to the highest bar: 0–4 for the seed (10.8). */
function countTicks(max: number): number[] {
  const step = Math.max(1, Math.ceil(max / 4));
  return [0, 1, 2, 3, 4].map((n) => n * step);
}

/** 0, 50 and 100 %, and on in steps of 50 while a month is above 100 %. */
function percentTicks(max: number): number[] {
  const top = Math.max(100, Math.ceil(max / 50) * 50);
  return Array.from({ length: top / 50 + 1 }, (_, n) => n * 50);
}
