import type { FrameDef } from './types.ts';

/**
 * The Statistics frames of brief §13 (phase E, task 049): rows 72 and 73 at
 * `/stats`, on the planned data of `web/mockups/planned/data/stats.ts`.
 */
export const statsFrames: FrameDef[] = [
  {
    id: '72-stats-default',
    variants: ['D/L', 'D/D', 'M/L'],
    url: '/stats',
    instance: 'seed',
    // The four blocks are taller than 900 px: the capture takes the content height, as 80.
    fullPage: true,
    phases: ['E'],
  },
  {
    id: '73-stats-empty',
    variants: ['D/L'],
    url: '/stats',
    instance: 'fresh',
    phases: ['E'],
  },
];
