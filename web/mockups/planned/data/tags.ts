import type { Importance, Tag } from '../api/tags.ts';

/*
 * The planned data of phase B (ADR 0008, task 046): seed.md "Planning data",
 * "Tags (phase B)" and "Tasks (phases B, C1, P)", as the server will send it
 * once phase B is built. The fixture API adds it to the recorded answers of a
 * frame whose `phases` hold `B` (`plannedBody`, `plannedAnswer`). This file
 * holds plain data, so the Node screenshot script can read the registry that
 * imports `tagId`.
 */

/** The seed `now` (brief §13): Wed 2026-10-14 11:00 Europe/Moscow. */
const seedNow = Date.UTC(2026, 9, 14, 8, 0);

/** seed.md "Tags (phase B)", in name order; the ids follow that order (no seed value). */
const tagRows: {
  name: string;
  defaultImportance: Importance | null;
  incompatible: string[];
  dayRuleCount: number;
}[] = [
  { name: 'выходной', defaultImportance: null, incompatible: [], dayRuleCount: 1 },
  { name: 'дача', defaultImportance: null, incompatible: [], dayRuleCount: 1 },
  { name: 'дом', defaultImportance: null, incompatible: [], dayRuleCount: 0 },
  { name: 'здоровье', defaultImportance: 'high', incompatible: [], dayRuleCount: 0 },
  { name: 'нет сил', defaultImportance: null, incompatible: ['спорт', 'тяжёлое'], dayRuleCount: 0 },
  { name: 'работа', defaultImportance: null, incompatible: [], dayRuleCount: 1 },
  { name: 'спорт', defaultImportance: null, incompatible: [], dayRuleCount: 0 },
  { name: 'тяжёлое', defaultImportance: null, incompatible: [], dayRuleCount: 0 },
];

/**
 * seed.md "Tasks (phases B, C1, P)": the Tags and the own Importance of each
 * Task, by Title. A Task not listed has no Tags and «По тегам».
 */
const taskRows: Record<string, { tags: string[]; importance: Importance | null }> = {
  'Оплатить коммунальные услуги': { tags: ['дом'], importance: null },
  'Купить продукты на неделю': { tags: ['дом'], importance: null },
  'Записаться к стоматологу': { tags: ['здоровье'], importance: null },
  'Разобрать балкон': { tags: ['выходной', 'дом', 'тяжёлое'], importance: null },
  'Починить кран на кухне': { tags: ['дом'], importance: null },
  'Заменить лампочку в коридоре': { tags: ['дом'], importance: 'low' },
  'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок':
    { tags: ['работа'], importance: null },
  'Созвон с подрядчиком': { tags: ['работа'], importance: null },
  'Написать ТЗ на лендинг': { tags: ['работа'], importance: null },
  'Подготовить отчёт за квартал': { tags: ['работа'], importance: 'high' },
  'Обновить презентацию для клиента': { tags: ['работа'], importance: 'high' },
  'Перейти на новую CRM': { tags: ['работа'], importance: null },
  'Покрасить стены в спальне': { tags: ['дача', 'тяжёлое'], importance: null },
  'Демонтаж старой плитки': { tags: ['тяжёлое'], importance: null },
};

/** tagId answers the id of a seed Tag by name (frame 34: `?tag=<дом>`). */
export function tagId(name: string): number {
  const index = tagRows.findIndex((row) => row.name === name);
  if (index < 0) {
    throw new Error(`no planned Tag named ${name}`);
  }
  return index + 1;
}

/** The `listTags` answer (block B/2): every Tag in name order, `taskCount` from the Tasks. */
export const plannedTags: Tag[] = tagRows.map((row, index) => ({
  id: index + 1,
  name: row.name,
  defaultImportance: row.defaultImportance,
  incompatibleTagIds: row.incompatible.map(tagId),
  taskCount: Object.values(taskRows).filter((task) => task.tags.includes(row.name)).length,
  dayRuleCount: row.dayRuleCount,
  createdAt: seedNow,
  updatedAt: seedNow,
}));

const rank: Record<Importance, number> = { low: 0, normal: 1, high: 2 };

/**
 * The planned fields of one Task (blocks B/5, B/6): effective Importance = the
 * Task value, else the highest default Importance of its Tags, else normal (P-23).
 */
export function taskTagFields(title: string): {
  tagIds: number[];
  importance: Importance | null;
  effectiveImportance: Importance;
} {
  const row = taskRows[title] ?? { tags: [], importance: null };
  const defaults = row.tags
    .map((name) => plannedTags[tagId(name) - 1]?.defaultImportance ?? null)
    .filter((value): value is Importance => value !== null);
  const inherited = defaults.reduce<Importance | null>(
    (best, value) => (best === null || rank[value] > rank[best] ? value : best),
    null,
  );

  return {
    tagIds: row.tags.map(tagId),
    importance: row.importance,
    effectiveImportance: row.importance ?? inherited ?? 'normal',
  };
}

export const boardPath = /^\/api\/v1\/projects\/\d+\/board$/;
export const taskPath = /^\/api\/v1\/tasks\/\d+$/;

/**
 * plannedBody adds the phase B fields to a recorded JSON answer: `tagIds` and
 * `effectiveImportance` on every Card of a Board, `tagIds`, `importance` and
 * `effectiveImportance` on a Task. Other answers stay as recorded.
 */
export function plannedBody(phases: string[], path: string, body: unknown): unknown {
  if (!phases.includes('B') || typeof body !== 'object' || body === null) {
    return body;
  }

  if (boardPath.test(path) && 'cards' in body && Array.isArray(body.cards)) {
    return {
      ...body,
      cards: body.cards.map((card: { title: string }) => {
        const { tagIds, effectiveImportance } = taskTagFields(card.title);
        return { ...card, tagIds, effectiveImportance };
      }),
    };
  }

  if (taskPath.test(path) && 'title' in body && typeof body.title === 'string') {
    return { ...body, ...taskTagFields(body.title) };
  }

  return body;
}

/** plannedAnswer is the body of a planned GET no Instance can record, or `undefined`. */
export function plannedAnswer(phases: string[], method: string, path: string): unknown {
  if (phases.includes('B') && method === 'GET' && path === '/api/v1/tags') {
    return plannedTags;
  }

  return undefined;
}
