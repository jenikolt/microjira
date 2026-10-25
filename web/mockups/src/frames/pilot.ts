import type { FrameDef } from './types.ts';

/**
 * The pilot frames of task 044: brief §13 rows 01, 20 and 21; (phase B) 20 and
 * 21 of task 046; (phase C1) the Pool icon on 20 and 21 of task 047.
 */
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
    phases: ['B', 'C1'],
  },
  {
    id: '21-board-home',
    variants: ['D/L', 'M/L', 'M/D'],
    url: '/projects/<Дом>',
    instance: 'seed',
    phases: ['B', 'C1', 'P'],
  },
];
