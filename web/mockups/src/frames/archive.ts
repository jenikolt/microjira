import type { FrameDef } from './types.ts';

/** The Archive frames of brief §13 (rows 60, 61), task 064 Part B. */
export const archiveFrames: FrameDef[] = [
  {
    id: '60-archive-list',
    variants: ['D/L', 'M/L'],
    url: '/projects/<Дом>/archive',
    instance: 'seed',
  },
  {
    id: '61-archive-empty',
    variants: ['D/L'],
    url: '/projects/<Работа>/archive',
    instance: 'seed',
  },
];
