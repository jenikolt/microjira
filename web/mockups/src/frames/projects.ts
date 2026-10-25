import type { FrameDef } from './types.ts';

/** The Project dialog frames of brief §13 (task 063): rows 40 and 41. */
export const projectFrames: FrameDef[] = [
  {
    id: '40-project-new',
    variants: ['D/L'],
    url: '/',
    instance: 'seed',
    // «+ Проект» of the sidebar.
    play: [{ action: 'click', target: { role: 'button', name: 'Проект' } }],
  },
  {
    id: '41-project-delete',
    variants: ['D/L'],
    url: '/projects/<Ремонт>',
    instance: 'seed',
    play: [
      { action: 'click', target: { css: 'header button[aria-label="Действия"]' } },
      { action: 'click', target: { role: 'menuitem', name: 'Удалить проект' } },
    ],
  },
];
