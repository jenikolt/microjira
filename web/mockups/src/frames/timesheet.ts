import type { FrameDef } from './types.ts';

/** The Timesheet frames of brief §13 (rows 70, 71), task 064 Part B. */
export const timesheetFrames: FrameDef[] = [
  {
    id: '70-timesheet-week',
    variants: ['D/L', 'M/L'],
    url: '/time?week=2026-W42',
    instance: 'seed',
  },
  {
    id: '71-timesheet-empty',
    variants: ['D/L'],
    url: '/time?week=2026-W43',
    instance: 'seed',
  },
];
