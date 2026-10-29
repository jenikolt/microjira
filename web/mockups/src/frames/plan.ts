import type { DayPlan } from '../../../src/api/gen/model';
import { cycleDayPlan, designConflicts } from './designData.ts';
import type { FrameDef, RequestOverride } from './types.ts';

/**
 * The design-only data of frame 19 (brief 10.7, `./designData.ts`): the Day
 * plan of each date the page asks for (D+0, and D+1 and D+2 for the warning
 * line of a Conflict row) built on its seed recording, and the two Conflicts.
 */
const conflictOverrides: RequestOverride[] = [
  ...['2026-10-14', '2026-10-15', '2026-10-16'].map(
    (date): RequestOverride => ({
      path: '/api/v1/plan',
      query: `date=${date}`,
      transform: (recorded, ids) => cycleDayPlan(recorded as DayPlan, ids),
    }),
  ),
  { path: '/api/v1/plan/conflicts', transform: (_recorded, ids) => designConflicts(ids) },
];

/**
 * The Day plan frames of brief §13 (task 047, built by 072): rows 14, 15, 17
 * and 18 at `/plan`, on the recorded seed answers. Row 14 also shows the
 * Button «Предложить план»; row 16 (task 049, built by 075) the Plan draft it
 * builds on D+1, which the `plan-draft` Instance recorded; row 19 (phase D,
 * task 050, built by 077) the Conflicts block on the design-only data of
 * brief 10.7, which its overrides give `/plan`.
 */
export const planFrames: FrameDef[] = [
  {
    id: '14-plan-today',
    variants: ['D/L', 'D/D', 'M/L', 'M/D'],
    url: '/plan',
    instance: 'seed',
  },
  {
    id: '15-plan-empty',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    play: [{ action: 'click', target: { role: 'button', name: 'Следующий день' } }],
  },
  {
    // The draft is stored, so the `plan-draft` Instance records the build;
    // the seed Day plan of D+1 stays without a draft.
    id: '16-plan-draft',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    overrides: [
      {
        method: 'POST',
        path: '/api/v1/plan/drafts',
        recording: { instance: 'plan-draft', method: 'POST', path: '/api/v1/plan/drafts' },
      },
    ],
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
  {
    // Design-only (brief §13): the Cycle of frame 85 predicts «нет сил» on
    // 14–17 Oct, and two planned Tasks no longer suit their dates.
    id: '19-plan-conflicts',
    variants: ['D/L'],
    url: '/plan',
    instance: 'seed',
    phases: ['D'],
    overrides: conflictOverrides,
  },
];
