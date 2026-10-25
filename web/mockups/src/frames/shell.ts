import type { FrameDef } from './types.ts';

/** The app shell frames of brief §13 (task 063): rows 90 to 94. */
export const shellFrames: FrameDef[] = [
  {
    id: '90-not-found',
    variants: ['D/L'],
    url: '/nope',
    instance: 'seed',
  },
  {
    id: '91-banner-offline',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    network: 'offline',
  },
  {
    id: '92-banner-new-version',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    // The build carries the recorded version (`vite.mockups.config.ts`); the
    // server answers another one.
    overrides: [
      {
        method: 'GET',
        path: '/api/v1/meta',
        body: { serverTime: Date.UTC(2026, 9, 14, 8, 0, 0), version: 'next' },
      },
    ],
  },
  {
    id: '93-tz-hint',
    variants: ['D/L'],
    url: '/',
    instance: 'seed',
    timeZone: 'Europe/Berlin',
  },
  {
    id: '94-mobile-drawer',
    variants: ['M/L'],
    url: '/',
    instance: 'seed',
    play: [{ action: 'click', target: { role: 'button', name: 'Меню' } }],
  },
];
