import type { FrameDef } from './types.ts';

/** The ⋯ row of «Купить краску»: the row is the one whose open button carries the Title. */
const paintRow = '[data-testid="agenda-row"]:has(button[aria-label="Купить краску"])';

/** The Agenda frames of brief §13 (task 063): rows 10 to 13. */
export const agendaFrames: FrameDef[] = [
  {
    id: '10-agenda-default',
    variants: ['D/L', 'M/L'],
    url: '/',
    instance: 'seed',
  },
  {
    id: '11-agenda-row-menu',
    variants: ['D/L'],
    url: '/',
    instance: 'seed',
    phases: ['R'],
    // The hover keeps the row in its hover state under `mockups:shots`; the
    // live frame shows the open menu that the click reaches.
    play: [
      { action: 'hover', target: { css: paintRow } },
      { action: 'click', target: { css: `${paintRow} button[aria-label="Действия"]` } },
    ],
  },
  {
    id: '12-agenda-empty',
    variants: ['D/L'],
    url: '/',
    // seed, then «Готово» on every Agenda Task (`requests.json`).
    instance: 'agenda-completed',
  },
  {
    id: '13-agenda-no-projects',
    variants: ['D/L'],
    url: '/',
    instance: 'fresh',
  },
];
