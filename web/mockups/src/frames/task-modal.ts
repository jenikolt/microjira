import type { FrameDef, PlayStep } from './types.ts';

/** The route of frames 50 and 54–58: the «Работа» Board with the Task modal on top. */
const landingUrl = '/projects/<Работа>?task=<Написать ТЗ на лендинг>';

/** The route of frames 51 and 52. */
const faucetUrl = '/projects/<Дом>?task=<Починить кран на кухне>';

/**
 * The ⋯ of the Task modal header. The Board under the modal has ⋯ buttons with
 * the same name on every Card, so the step looks inside the modal only.
 */
const openModalMenu: PlayStep = {
  action: 'click',
  target: { css: '[data-mj-task-modal] button[aria-label="Действия"]' },
};

/** The Task of frame 48 in an API path: the Completed «Заменить лампочку в коридоре» of «Дом». */
const lampTask = '{task:Заменить лампочку в коридоре}';

/**
 * The Task modal frames of brief §13 (rows 48, 50–59): task 064 Part A, and
 * (phase A) 48 of task 045.
 */
export const taskModalFrames: FrameDef[] = [
  {
    // Phase A (brief 8.9): the modal loads the seed Task; the one save of the
    // play steps meets the 409 `task_archived` that the `task-archived`
    // Instance recorded (the second tab of brief §13 archived the Task), and
    // from then on the Task reads Archived, as after an auto-archive.
    id: '48-task-auto-archived',
    variants: ['D/L'],
    url: '/projects/<Дом>?task=<Заменить лампочку в коридоре>',
    instance: 'seed',
    phases: ['A'],
    overrides: [
      {
        method: 'PATCH',
        path: `/api/v1/tasks/${lampTask}`,
        recording: {
          instance: 'task-archived',
          method: 'PATCH',
          path: `/api/v1/tasks/${lampTask}`,
        },
      },
      {
        method: 'GET',
        path: `/api/v1/tasks/${lampTask}`,
        after: { method: 'PATCH', path: `/api/v1/tasks/${lampTask}` },
        recording: { instance: 'task-archived', path: `/api/v1/tasks/${lampTask}` },
      },
    ],
    play: [
      { action: 'click', target: { css: '[data-mj-task-modal] [data-field="title"]' } },
      { action: 'type', target: { label: 'Название' }, text: ' (v2)' },
      { action: 'press', target: { label: 'Название' }, key: 'Enter' },
    ],
  },
  {
    id: '50-task-modal',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    url: landingUrl,
    instance: 'seed',
  },
  {
    id: '51-task-modal-checklist',
    variants: ['D/L'],
    url: faucetUrl,
    instance: 'seed',
  },
  {
    id: '52-task-deadline-picker',
    variants: ['D/L'],
    url: faucetUrl,
    instance: 'seed',
    play: [{ action: 'click', target: { role: 'button', name: 'Сегодня, 18:00' } }],
  },
  {
    id: '53-task-overrun',
    variants: ['D/L'],
    url: '/projects/<Работа>?task=<Обновить презентацию для клиента>',
    instance: 'seed',
  },
  {
    // The modal loads the seed version; the one save of the play steps meets the
    // 409 that the `task-conflict` Instance recorded after its own save of
    // «Написать ТЗ на лендинг (v2)» (the second tab of brief §13).
    id: '54-task-conflict',
    variants: ['D/L'],
    url: landingUrl,
    instance: 'seed',
    overrides: [
      {
        method: 'PATCH',
        path: '/api/v1/tasks/{task:Написать ТЗ на лендинг}',
        recording: {
          instance: 'task-conflict',
          method: 'PATCH',
          path: '/api/v1/tasks/{task:Написать ТЗ на лендинг (v2)}',
        },
      },
    ],
    play: [
      { action: 'click', target: { css: '[data-mj-task-modal] [data-field="title"]' } },
      { action: 'type', target: { label: 'Название' }, text: ' для акции' },
      { action: 'press', target: { label: 'Название' }, key: 'Enter' },
    ],
  },
  {
    id: '55-task-archived',
    variants: ['D/L'],
    url: '/projects/<Дом>/archive?task=<Вызвать мастера по стиральной машине>',
    instance: 'seed',
  },
  {
    id: '56-task-lightbox',
    variants: ['D/L'],
    url: landingUrl,
    instance: 'seed',
    play: [{ action: 'click', target: { role: 'button', name: 'макет-лендинга.png' } }],
  },
  {
    id: '57-task-delete',
    variants: ['D/L'],
    url: landingUrl,
    instance: 'seed',
    play: [openModalMenu, { action: 'click', target: { role: 'menuitem', name: 'Удалить' } }],
  },
  {
    id: '58-task-move-project',
    variants: ['D/L'],
    url: landingUrl,
    instance: 'seed',
    play: [
      openModalMenu,
      { action: 'click', target: { role: 'menuitem', name: 'Переместить в проект…' } },
    ],
  },
  {
    id: '59-task-new',
    variants: ['D/L'],
    url: '/projects/<Работа>',
    instance: 'seed',
    play: [{ action: 'click', target: { role: 'button', name: 'Новая задача' } }],
  },
];
