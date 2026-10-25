import type { FrameDef, RequestOverride } from './types.ts';

/**
 * Phase A (api-planned.md A/2): the recorded settings plus the planned
 * `autoArchiveDays`, the P-13 default «Через 7 дней». No method: the no-op
 * save of the Settings page answers the same body.
 */
const plannedSettings: RequestOverride = {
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
};

/**
 * The Settings frames of brief §13 (rows 80–83), task 064 Part B; (phase A) 80
 * of task 045; (phase B) 80, 82 and 83 of task 046. The Tag dialogs 82 and 83
 * open over the page of frame 80.
 */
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
    phases: ['A', 'B'],
    overrides: [plannedSettings],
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
  {
    // Phase B (brief 9.19): the row of «нет сил» clicked. Full page as 80:
    // the click would scroll the page under the transparent header (task 066).
    id: '82-settings-tag-edit',
    variants: ['D/L'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
    phases: ['A', 'B'],
    overrides: [plannedSettings],
    play: [{ action: 'click', target: { role: 'button', name: 'нет сил' } }],
  },
  {
    // Phase B (brief 9.20): the trash of «работа», a Tag of 6 Tasks and
    // (phase C1) 1 Day rule.
    id: '83-settings-tag-delete',
    variants: ['D/L'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
    phases: ['A', 'B'],
    overrides: [plannedSettings],
    play: [
      { action: 'hover', target: { css: '[data-tag-row="работа"]' } },
      { action: 'click', target: { css: '[data-tag-row="работа"] button[aria-label="Удалить"]' } },
    ],
  },
];
