import type { FrameDef, PlayStep } from './types.ts';

/** Eight characters, so the field shows the 8 masked dots of brief 10.1. */
const wrongPassword: PlayStep[] = [
  { action: 'type', target: { label: 'Пароль' }, text: 'qwerty12' },
  { action: 'click', target: { role: 'button', name: 'Войти' } },
];

/**
 * The login error frames of brief §13 (task 063): rows 02 and 03. The pilot
 * frame 01 stays in `pilot.ts`. The mockup has no throttle state, so only
 * frame 03 answers 429 (task 063, Notes).
 */
export const loginFrames: FrameDef[] = [
  {
    id: '02-login-error',
    variants: ['D/L'],
    url: '/login',
    instance: 'seed',
    overrides: [
      { method: 'POST', path: '/api/v1/auth/login', status: 401, code: 'invalid_password' },
    ],
    play: wrongPassword,
  },
  {
    id: '03-login-throttled',
    variants: ['D/L'],
    url: '/login',
    instance: 'seed',
    overrides: [
      {
        method: 'POST',
        path: '/api/v1/auth/login',
        status: 429,
        code: 'too_many_attempts',
        // brief 10.1: the mockup shows «Повторите через 12 мин.».
        retryAfterSeconds: 12 * 60,
      },
    ],
    play: wrongPassword,
  },
];
