import type { FrameDef } from './types.ts';

/** The Settings frames of brief §13 (rows 80, 81), task 064 Part B; (phase A) 80 of task 045. */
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
    phases: ['A'],
    overrides: [
      {
        // Phase A (api-planned.md A/2): the recorded settings plus the planned
        // `autoArchiveDays`, the P-13 default «Через 7 дней». No method: the
        // no-op save of the Settings page answers the same body.
        path: '/api/v1/settings',
        body: {
          digestTime: '09:00',
          lastBackupAt: 1791936000000,
          notificationsEnabled: true,
          publicUrl: 'http://192.168.1.10:8080',
          quietEnabled: true,
          quietFrom: '23:00',
          quietTo: '08:00',
          reminderLeadMinutes: 60,
          timeZone: 'Europe/Moscow',
          autoArchiveDays: 7,
        },
      },
    ],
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
