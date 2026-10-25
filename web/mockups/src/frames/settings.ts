import type { FrameDef } from './types.ts';

/** The Settings frames of brief §13 (rows 80, 81), task 064 Part B. */
export const settingsFrames: FrameDef[] = [
  {
    // The `settings-linked` Instance holds what row 80 asks for: the Linked
    // chat of the fake Bot API, «Адрес приложения» written through the
    // Settings API and the daily copy of 03:00 today.
    id: '80-settings',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
  },
  {
    // Design-only sheet: the Telegram section of the product five times, each
    // fed by the status one Instance recorded. The `pending` section shows its
    // button and QR once «Подключить Telegram» answers a deep link; the code of
    // a real link is random, so the mockup answers the MOCKCODE link of §10.5.
    id: '81-settings-telegram-states',
    variants: ['D/L'],
    url: '/',
    instance: 'seed',
    element: () => import('./TelegramStatesSheet.tsx'),
    fullPage: true,
    overrides: [
      {
        method: 'POST',
        path: '/api/v1/telegram/link',
        body: {
          deepLink: 'https://t.me/microjira_home_bot?start=MOCKCODE',
          expiresAt: 1791965700000,
        },
      },
    ],
    play: [{ action: 'click', target: { css: '[data-telegram-state="pending"] button' } }],
  },
];
