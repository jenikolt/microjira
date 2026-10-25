import type { FrameDef } from './types.ts';

/** The pilot frames of task 044: brief §13 rows 01, 20 and 21. */
export const pilotFrames: FrameDef[] = [
  {
    id: '01-login-default',
    variants: ['D/L', 'M/L'],
    url: '/login',
    instance: 'seed',
  },
  {
    id: '20-board-work',
    variants: ['D/L', 'D/D'],
    url: '/projects/<Работа>',
    instance: 'seed',
  },
  {
    id: '21-board-home',
    variants: ['D/L', 'M/L', 'M/D'],
    url: '/projects/<Дом>',
    instance: 'seed',
  },
];
