import { ru as productRu } from '@product/i18n/ru';

/**
 * The planned dictionary (ADR 0008): the product dictionary plus the strings of
 * the planned phases, in the mockup build only. Each phase task adds its keys
 * here; the web task of the phase moves them into `web/src/i18n/ru.ts`.
 */
export const ru = {
  ...productRu,
  plan: {
    ...productRu.plan,
    // Phase D (P-29, brief 10.7): the predicted Tags and the Conflicts block.
    predictedTag: '≈ {tag}',
    conflicts: 'Конфликты ({n})',
    moveTo: 'Перенести на {date}',
    toPool: 'Вернуть в пул',
    cancelTask: 'Отменить',
  },
} as const;

export type Dictionary = typeof ru;
