import { designCycle } from './designData.ts';
import type { FrameDef, RequestOverride } from './types.ts';

/**
 * The frame 84 base: the `settings-linked` Settings answer as recorded
 * (`fixtures/recorded/settings-linked/get_settings.json`), which the frame 84
 * override replaces as a whole body. The fixture API answers a body or a
 * recording, never a merge of both, so the base repeats the recording.
 */
const frame84Base = {
  autoArchiveDays: 7,
  dayCapacityMinutes: 240,
  digestTime: '09:00',
  lastBackupAt: 1791936000000,
  notificationsEnabled: true,
  publicUrl: 'http://192.168.1.10:8080',
  quietEnabled: true,
  quietFrom: '23:00',
  quietTo: '08:00',
  reminderButtonsBefore: ['done', 'open'],
  reminderButtonsDue: ['done', 'tomorrow', 'open'],
  reminderLeadMinutes: 60,
  telegramCaptureColumnId: 1,
  telegramCaptureProjectId: 1,
  timeZone: 'Europe/Moscow',
};

/**
 * The Column Select of «Задачи из Telegram» (task 073) reads the «Дом» Board,
 * which the `settings-linked` Instance does not record; the seed one has the
 * same Columns.
 */
const homeBoard: RequestOverride = {
  path: '/api/v1/projects/{project:Дом}/board',
  recording: { instance: 'seed', path: '/api/v1/projects/{project:Дом}/board' },
};

/**
 * The Settings frames of brief §13 (rows 80–88), task 064 Part B; «Архив» in
 * 80 (task 045, built by 070); (phase B) 80, 82 and 83 of task 046; the
 * Telegram settings in 80 and 84 (task 048, built by 073); (phase D) 80 and 85
 * of task 050, built by 077. The Tag dialogs 82
 * and 83 open over the page of frame 80. The page reads the Cycle off and empty, the
 * seed state, from the `settings-linked` recording (task 077).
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
    phases: ['D', 'M'],
    overrides: [homeBoard],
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
    phases: ['D'],
    overrides: [homeBoard],
    play: [{ action: 'click', target: { role: 'button', name: 'нет сил' } }],
  },
  {
    // Phase B (brief 9.20): the trash of «работа», a Tag of 6 Tasks and
    // 1 Day rule (task 047, built by 072).
    id: '83-settings-tag-delete',
    variants: ['D/L'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
    phases: ['D'],
    overrides: [homeBoard],
    play: [
      { action: 'hover', target: { css: '[data-tag-row="работа"]' } },
      { action: 'click', target: { css: '[data-tag-row="работа"] button[aria-label="Удалить"]' } },
    ],
  },
  {
    // Design-only sheet (task 048, built by 073): the Telegram section of the Linked chat with
    // the frame 84 data of brief 10.5, three buttons «До срока» and six
    // «Срок наступил».
    id: '84-settings-bot-buttons',
    variants: ['D/L'],
    url: '/',
    instance: 'settings-linked',
    element: () => import('./BotButtonsSheet.tsx'),
    fullPage: true,
    overrides: [
      {
        path: '/api/v1/settings',
        body: {
          ...frame84Base,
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
  {
    // Phase M (brief 9.22): «Создать токен» clicked and «Cursor» typed.
    id: '86-settings-agent-token-new',
    variants: ['D/L'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
    phases: ['M'],
    overrides: [homeBoard],
    play: [
      { action: 'click', target: { role: 'button', name: 'Создать токен' } },
      { action: 'type', target: { label: 'Название' }, text: 'Cursor' },
    ],
  },
  {
    // Phase M (brief 9.23): the design-only value of frame 87.
    id: '87-settings-agent-token-created',
    variants: ['D/L', 'M/L'],
    url: '/settings',
    instance: 'settings-linked',
    element: () => import('./AgentTokenCreatedSheet.tsx'),
    fullPage: true,
    phases: ['M'],
    overrides: [homeBoard],
  },
  {
    // Phase M (brief 9.24): the trash of «Codex» opens the revoke confirm.
    id: '88-settings-agent-token-revoke',
    variants: ['D/L'],
    url: '/settings',
    instance: 'settings-linked',
    fullPage: true,
    phases: ['M'],
    overrides: [homeBoard],
    play: [
      { action: 'hover', target: { css: '[data-agent-row="Codex"]' } },
      {
        action: 'click',
        target: { css: '[data-agent-row="Codex"] button[aria-label="Отозвать"]' },
      },
    ],
  },
];
