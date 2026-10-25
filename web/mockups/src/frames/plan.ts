import type { FrameDef } from './types.ts';

/**
 * The Day plan frames of brief §13 (phase C1, task 047): rows 14, 15, 17 and
 * 18 at `/plan`, on the planned data of `web/mockups/planned/data/plan.ts`.
 * Row 14 also shows the phase C2 Button «Предложить план»; row 16 (phase C2,
 * task 049) the Plan draft it builds on D+1.
 */
export const planFrames: FrameDef[] = [
  {
    id: '14-plan-today',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    url: '/plan',
    instance: 'seed',
    phases: ['C1', 'C2'],
  },
  {
    id: '15-plan-empty',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    phases: ['C1'],
    play: [{ action: 'click', target: { role: 'button', name: 'Следующий день' } }],
  },
  {
    id: '16-plan-draft',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    phases: ['C1', 'C2'],
    play: [
      { action: 'click', target: { role: 'button', name: 'Следующий день' } },
      { action: 'click', target: { role: 'button', name: 'Предложить план' } },
    ],
  },
  {
    id: '17-plan-add-pool',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    phases: ['C1'],
    play: [
      { action: 'click', target: { role: 'button', name: 'Добавить из пула' } },
      { action: 'click', target: { role: 'checkbox', name: 'Разобрать балкон' } },
      {
        action: 'click',
        target: { role: 'checkbox', name: 'Настроить резервное копирование ноутбука' },
      },
    ],
  },
  {
    id: '18-plan-day-rules',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    phases: ['C1'],
    // The pencil of a rule row is the «Изменить» ActionIcon; three rows have one.
    // The hover waits for the rules and shows the pencil, as a pointer does.
    play: [
      { action: 'click', target: { role: 'button', name: 'Правила дней' } },
      { action: 'hover', target: { text: 'выходной' } },
      {
        action: 'click',
        target: { css: '[data-day-rule="выходной"] button[aria-label="Изменить"]' },
      },
    ],
  },
];
