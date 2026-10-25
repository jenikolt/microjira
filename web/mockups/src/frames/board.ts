import type { FrameDef } from './types.ts';

const workBoard = '/api/v1/projects/{project:Работа}/board';

/**
 * The Board frames of brief §13 (task 063): rows 22 to 27 and the design-only
 * sheet 39. The pilot frames 20 and 21 stay in `pilot.ts`.
 */
export const boardFrames: FrameDef[] = [
  {
    id: '22-board-renovation',
    variants: ['D/L'],
    url: '/projects/<Ремонт>',
    instance: 'seed',
  },
  {
    id: '23-board-filter-overdue',
    variants: ['D/L'],
    url: '/projects/<Дом>?due=overdue',
    instance: 'seed',
  },
  {
    id: '24-board-search-empty',
    variants: ['D/L'],
    url: '/projects/<Дом>?q=пылесос',
    instance: 'seed',
  },
  {
    id: '25-board-loading',
    variants: ['D/L'],
    url: '/projects/<Работа>',
    instance: 'seed',
    overrides: [{ method: 'GET', path: workBoard, delay: 'infinite' }],
  },
  {
    id: '26-board-error',
    variants: ['D/L'],
    url: '/projects/<Работа>',
    instance: 'seed',
    overrides: [{ method: 'GET', path: workBoard, status: 500 }],
  },
  {
    id: '27-board-quick-add',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    // The quick add Button is the only Mantine Button of the Column section.
    play: [
      { action: 'click', target: { css: 'section[aria-label="Сделать"] .mantine-Button-root' } },
    ],
  },
  {
    id: '39-card-states',
    variants: ['D/L', 'D/D'],
    url: '/',
    instance: 'seed',
    element: () => import('./CardStatesSheet.tsx'),
    // The sheet focuses the focus Card and marks the drag placeholder itself.
    play: [{ action: 'hover', target: { css: '[data-sheet-state="hover"] > [role="button"]' } }],
  },
];
