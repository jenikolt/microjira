import { BarChart, type BarChartSeries } from '@mantine/charts';
import { Box, Group, Stack, Text } from '@mantine/core';
import classes from '@product/features/stats/Stats.module.css';
import type { ReactNode } from 'react';
import { type BarShapeProps, Rectangle } from 'recharts';
import '@mantine/charts/styles.css';

/** One series of a Statistics chart: its data key, its color variable and its name. */
export interface StatsSeries {
  key: string;
  color: string;
  name: string;
}

/** One bar position: `key` is the week or month, the other fields the series values. */
export type StatsRow = { key: string } & Record<string, string | number | null>;

/** The tick of a recharts axis, as it hands it to a custom tick element. */
interface AxisTickProps {
  x?: number | string;
  y?: number | string;
  payload?: { value: string };
}

export interface StatsChartProps {
  rows: StatsRow[];
  series: StatsSeries[];
  /** «Время по тегам»: one stack per week. */
  stacked?: boolean;
  height: number;
  /** The y ticks from 0; the last one is the top of the axis. */
  ticks: number[];
  formatY: (value: number) => string;
  /** The x tick label of a row key. */
  formatX: (key: string) => string;
  /** «Точность оценок»: a second tick line under the label, or `null`. */
  subTick?: (key: string) => string | null;
  /** The tooltip lines of one row key. */
  tooltip: (key: string) => ReactNode;
}

const tickStyle = { fontSize: 11, fill: 'currentColor' };

/**
 * StatsChart is one `BarChart` of brief 10.8: bars at most 24 px wide with a
 * top end radius of 4 (in a stack only the top segment, the segments 2 px
 * apart by a `--mj-card-bg` stroke), horizontal grid lines only, solid 1 px
 * `--mj-border`, axis ticks 11 dimmed in tabular figures, and the tooltip on
 * the chart tooltip glass (section 2) on hover and keyboard focus of a bar.
 */
export function StatsChart({
  rows,
  series,
  stacked = false,
  height,
  ticks,
  formatY,
  formatX,
  subTick,
  tooltip,
}: StatsChartProps) {
  const chartSeries: BarChartSeries[] = series.map((item) => ({
    name: item.key,
    color: item.color,
    label: item.name,
  }));

  /** The topmost series with a value in the row: only its segment is rounded. */
  const topOf = (row: StatsRow | undefined) =>
    [...series].reverse().find((item) => Number(row?.[item.key] ?? 0) > 0)?.key;

  const monthTick = ({ x, y, payload }: AxisTickProps) => {
    const key = payload?.value ?? '';
    const second = subTick?.(key) ?? null;
    return (
      <g transform={`translate(${x ?? 0},${y ?? 0})`}>
        <text textAnchor="middle" dy={14} {...tickStyle}>
          {formatX(key)}
        </text>
        {second === null ? null : (
          <text textAnchor="middle" dy={30} {...tickStyle}>
            {second}
          </text>
        )}
      </g>
    );
  };

  return (
    <BarChart
      className={classes.chart}
      h={height}
      data={rows}
      dataKey="key"
      series={chartSeries}
      type={stacked ? 'stacked' : 'default'}
      maxBarWidth={24}
      gridAxis="x"
      tickLine="none"
      strokeDasharray="none"
      gridColor="var(--mj-border)"
      textColor="dimmed"
      valueFormatter={formatY}
      yAxisProps={{
        domain: [0, ticks[ticks.length - 1]],
        ticks,
        interval: 0,
        allowDecimals: false,
        width: 48,
        tick: { ...tickStyle, transform: 'translate(-6, 0)' },
      }}
      xAxisProps={
        subTick === undefined
          ? { tickFormatter: formatX, tick: { ...tickStyle, transform: 'translate(0, 6)' } }
          : { tick: monthTick, height: 40, interval: 0 }
      }
      barProps={
        stacked
          ? (item) => ({
              stroke: 'var(--mj-card-bg)',
              strokeWidth: 2,
              strokeOpacity: 1,
              shape: (props: BarShapeProps) => (
                <Rectangle
                  {...props}
                  radius={topOf(props.payload as StatsRow) === item.name ? [4, 4, 0, 0] : 0}
                />
              ),
            })
          : { radius: [4, 4, 0, 0] }
      }
      tooltipProps={{
        content: ({ active, label }) =>
          active && label !== undefined ? (
            <Stack gap={2} className={`mj-glass ${classes.tooltip}`}>
              {tooltip(String(label))}
            </Stack>
          ) : null,
      }}
    />
  );
}

/** One tooltip line: an optional series square, the name and the value. */
export function TooltipLine({
  color,
  name,
  value,
}: {
  color?: string;
  name?: string;
  value: string;
}) {
  return (
    <Group gap={6} wrap="nowrap">
      {color === undefined ? null : (
        <span className={classes.swatch} style={{ background: color }} />
      )}
      {name === undefined ? null : <Text inherit>{name}</Text>}
      <Text
        inherit
        c={name === undefined ? undefined : 'dimmed'}
        ml={name === undefined ? 0 : 'auto'}
      >
        {value}
      </Text>
    </Group>
  );
}

/** The legend of «Время по тегам»: every shown series with its total (12/18, P-9). */
export function StatsLegend({
  items,
}: {
  items: { key: string; color: string; name: string; total: string }[];
}) {
  return (
    <Box className={classes.legend}>
      {items.map((item) => (
        <Group key={item.key} gap={6} wrap="nowrap" align="center">
          <span className={classes.swatch} style={{ background: item.color }} />
          <Text fz={12} lh="18px">
            {item.name}
          </Text>
          <Text fz={12} lh="18px" c="dimmed" style={{ fontVariantNumeric: 'tabular-nums' }}>
            {item.total}
          </Text>
        </Group>
      ))}
    </Box>
  );
}
