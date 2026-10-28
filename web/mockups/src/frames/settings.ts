import { designCycle } from '../../planned/data/cycle.ts';
import type { FrameDef, RequestOverride } from './types.ts';

/**
 * The recorded settings plus the planned fields: (phase T, T/2) the quick
 * capture target «Дом» · «Сделать» (P-26.1) and the P-16.3 Reminder buttons
 * (P-26.3). `autoArchiveDays`, the P-13 default «Через 7 дней», is a built
 * field (task 070); it stays here because this override replaces the whole
 * Settings answer, until task 073 replaces it with the recorded one.
 */
const plannedBody = {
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
  telegramCaptureProjectId: 1,
  telegramCaptureColumnId: 1,
  reminderButtonsBefore: ['done', 'open'],
  reminderButtonsDue: ['done', 'tomorrow', 'open'],
};

/** No method: the no-op save of the Settings page answers the same body. */
const plannedSettings: RequestOverride = { path: '/api/v1/settings', body: plannedBody };

/**
 * Phase T: the Column Select of «Задачи из Telegram» reads the «Дом» Board,
 * which the `settings-linked` Instance does not record; the seed one has the
 * same Columns.
 */
const homeBoard: RequestOverride = {
  path: '/api/v1/projects/{project:Дом}/board',
  recording: { instance: 'seed', path: '/api/v1/projects/{project:Дом}/board' },
};

/**
 * The Settings frames of brief §13 (rows 80–85), task 064 Part B; «Архив» in
 * 80 (task 045, built by 070); (phase B) 80, 82 and 83 of task 046; (phase T)
 * 80 and 84 of task 048; (phase D) 80 and 85 of task 050. The Tag dialogs 82
 * and 83 open over the page of frame 80. The page reads the Cycle off and empty, the
 * seed state, from the phase D planned data.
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
    phases: ['B', 'T', 'D'],
    overrides: [plannedSettings, homeBoard],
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
    phases: ['B', 'T', 'D'],
    overrides: [plannedSettings, homeBoard],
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
    phases: ['B', 'T', 'D'],
    overrides: [plannedSettings, homeBoard],
    play: [
      { action: 'hover', target: { css: '[data-tag-row="работа"]' } },
      { action: 'click', target: { css: '[data-tag-row="работа"] button[aria-label="Удалить"]' } },
    ],
  },
  {
    // Phase T, design-only sheet: the Telegram section of the Linked chat with
    // the frame 84 data of brief 10.5, three buttons «До срока» and six
    // «Срок наступил».
    id: '84-settings-bot-buttons',
    variants: ['D/L'],
    url: '/',
    instance: 'settings-linked',
    element: () => import('./BotButtonsSheet.tsx'),
    fullPage: true,
    phases: ['T'],
    overrides: [
      {
        path: '/api/v1/settings',
        body: {
          ...plannedBody,
          reminderButtonsBefore: ['done', 'plus_hour', 'open'],
          reminderButtonsDue: [
            'done',
            'tomorrow',
            'plus_hour',
            'plan_today',
            'next_column',
            'open',
          ],
        },
      },
      homeBoard,
    ],
  },
  {
    // Phase D, design-only sheet: the «Цикл» section on, with the frame 85
    // data of brief 10.5; the Tag mapping reads the seed Tags.
    id: '85-settings-cycle',
    variants: ['D/L'],
    url: '/',
    instance: 'seed',
    element: () => import('./CycleSheet.tsx'),
    fullPage: true,
    phases: ['D'],
    overrides: [{ path: '/api/v1/cycle', body: designCycle }],
  },
];
