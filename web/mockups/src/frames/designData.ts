import type {
  Cycle,
  DayPlan,
  DayPlanTask,
  Importance,
  PlanConflict,
  PoolTask,
  ProjectColor,
  Tag,
} from '../../../src/api/gen/model';

/*
 * The design-only data of the frames (brief §13 «design-only»; ADR 0008). The
 * seed has no Cycle data (P-22, P-29), so no Instance records it: frame 85
 * shows the Cycle of brief 10.5 through an override, and frame 19 the
 * Conflicts data of brief 10.7, built on the recorded seed answers. The seed
 * Tags below serve the frames that name a Tag (`tagId`). This file holds plain
 * data, so the Node screenshot script can read the registry that imports it.
 */

/** The seed `now` (brief §13): Wed 2026-10-14 11:00 Europe/Moscow. */
const seedNow = Date.UTC(2026, 9, 14, 8, 0);
const hour = 3_600_000;

/** D+0 of the seed `now` in the Owner time zone. */
const seedToday = '2026-10-14';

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
    throw new Error(`no seed Tag named ${name}`);
  }
  return index + 1;
}

/** The seed Tags as `listTags` sends them (block B/2), `taskCount` from the Tasks. */
const seedTags: Tag[] = tagRows.map((row, index) => ({
  id: index + 1,
  name: row.name,
  defaultImportance: row.defaultImportance,
  incompatibleTagIds: row.incompatible.map(tagId),
  taskCount: Object.values(taskRows).filter((task) => task.tags.includes(row.name)).length,
  dayRuleCount: row.dayRuleCount,
  usedByCycle: false,
  createdAt: seedNow,
  updatedAt: seedNow,
}));

const rank: Record<Importance, number> = { low: 0, normal: 1, high: 2 };

/**
 * The Tag fields of one Task (blocks B/5, B/6): effective Importance = the
 * Task value, else the highest default Importance of its Tags, else normal (P-23).
 */
function taskTagFields(title: string): {
  tagIds: number[];
  importance: Importance | null;
  effectiveImportance: Importance;
} {
  const row = taskRows[title] ?? { tags: [], importance: null };
  const defaults = row.tags
    .map((name) => seedTags[tagId(name) - 1]?.defaultImportance ?? null)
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

/** The recorded periods of frame 85 (brief 10.5), newest first. */
const periodRows: [string, string][] = [
  ['2026-09-16', '2026-09-19'],
  ['2026-08-19', '2026-08-22'],
  ['2026-07-22', '2026-07-25'],
];

/**
 * The Cycle of frame 85 (brief 10.5), also behind frame 19: on, «Обычная длина
 * цикла» 28, «Обычная длительность» 4, three periods 28 days apart, «нет сил»
 * on period days, no «За N дней до начала» Tag. Two recorded cycles are fewer
 * than 3, so the prediction uses the usual values: 14–17 Oct, then every 28
 * days. Both cycles are 28 days long, so the band is ±1 day (P-29).
 */
export const designCycle: Cycle = {
  enabled: true,
  usualLengthDays: 28,
  usualPeriodDays: 4,
  periodTagId: tagId('нет сил'),
  preTagId: null,
  preDays: null,
  periods: periodRows.map(([startDate, endDate], index) => ({
    id: periodRows.length - index,
    startDate,
    endDate,
    createdAt: Date.parse(`${startDate}T09:00:00Z`),
    updatedAt: Date.parse(`${startDate}T09:00:00Z`),
  })),
  prediction: {
    cycleLengthDays: 28,
    periodDays: 4,
    recordedCycles: 2,
    bandDays: 1,
    periods: [
      { startDate: '2026-10-14', endDate: '2026-10-17' },
      { startDate: '2026-11-11', endDate: '2026-11-14' },
      { startDate: '2026-12-09', endDate: '2026-12-12' },
    ],
  },
};

/**
 * The dates of the first predicted period of `designCycle` that carry the Tag
 * «нет сил» (D+0 to D+3).
 */
const predictedDates = ['2026-10-14', '2026-10-15', '2026-10-16', '2026-10-17'];

/** The ids of the recorded Instance (`ids.json`), by name. */
export interface PlanIds {
  projects: Record<string, number>;
  columns: Record<string, number>;
  tasks: Record<string, number>;
}

/** The end of a local date or its local time in Europe/Moscow (UTC+3), Unix ms. */
function moscowMoment(date: string, time: string | null): number {
  const [year, month, day] = date.split('-').map(Number);
  if (time === null) {
    return Date.UTC(year, month - 1, day + 1) - 3 * hour;
  }
  const [h, m] = time.split(':').map(Number);
  return Date.UTC(year, month - 1, day, h, m) - 3 * hour;
}

/** One seed Task of the frame 19 rows, by name. */
interface PlanTaskRow {
  title: string;
  project: string;
  color: ProjectColor;
  column: string;
  deadlineDate: string | null;
  deadlineTime: string | null;
  estimateMinutes: number | null;
  spentMinutes: number;
  /** Hours before the seed `now`; `null` = not Completed. */
  completedHoursAgo: number | null;
  planDate: string | null;
  /** seed.md "Slack (phase C1)"; `null` = no Slack. */
  slackDays: number | null;
}

/**
 * The seed Tasks with a Plan date (seed.md "Tasks (phases B, C1, P)"), in the
 * Day plan order that seed.md "Today's Day plan" gives, with the Deadline,
 * Estimate and Spent time of seed.md "Projects".
 */
const plannedRows: PlanTaskRow[] = [
  {
    title: 'Записаться к стоматологу',
    project: 'Дом',
    color: 'teal',
    column: 'Сделать',
    deadlineDate: null,
    deadlineTime: null,
    estimateMinutes: null,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: '2026-10-13',
    slackDays: null,
  },
  {
    title: 'Подготовить отчёт за квартал',
    project: 'Работа',
    color: 'blue',
    column: 'В работе',
    deadlineDate: '2026-10-17',
    deadlineTime: '12:00',
    estimateMinutes: 360,
    spentMinutes: 210,
    completedHoursAgo: null,
    planDate: seedToday,
    slackDays: 3,
  },
  {
    title: 'Починить кран на кухне',
    project: 'Дом',
    color: 'teal',
    column: 'В работе',
    deadlineDate: '2026-10-14',
    deadlineTime: '18:00',
    estimateMinutes: 60,
    spentMinutes: 30,
    completedHoursAgo: null,
    planDate: seedToday,
    slackDays: 0,
  },
  {
    title: 'Выбрать плитку для ванной',
    project: 'Ремонт',
    color: 'orange',
    column: 'Идеи',
    deadlineDate: '2026-10-16',
    deadlineTime: null,
    estimateMinutes: null,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: seedToday,
    slackDays: 3,
  },
  {
    title: 'Заменить лампочку в коридоре',
    project: 'Дом',
    color: 'teal',
    column: 'Готово',
    deadlineDate: '2026-10-12',
    deadlineTime: null,
    estimateMinutes: 15,
    spentMinutes: 10,
    completedHoursAgo: 48,
    planDate: seedToday,
    slackDays: null,
  },
  {
    title: 'Покрасить стены в спальне',
    project: 'Ремонт',
    color: 'orange',
    column: 'Работы',
    deadlineDate: '2026-10-18',
    deadlineTime: null,
    estimateMinutes: 480,
    spentMinutes: 300,
    completedHoursAgo: null,
    planDate: '2026-10-16',
    slackDays: 4,
  },
];

/**
 * The Tasks of the Pool columns without a Plan date, in sidebar order and then
 * Position (seed.md "Pool columns"): 3 of «Дом» / «Сделать», 2 of «Работа» /
 * «Бэклог».
 */
const poolRows: PlanTaskRow[] = [
  {
    title: 'Оплатить коммунальные услуги',
    project: 'Дом',
    color: 'teal',
    column: 'Сделать',
    deadlineDate: '2026-10-13',
    deadlineTime: null,
    estimateMinutes: null,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: null,
    slackDays: null,
  },
  {
    title: 'Купить продукты на неделю',
    project: 'Дом',
    color: 'teal',
    column: 'Сделать',
    deadlineDate: '2026-10-15',
    deadlineTime: null,
    estimateMinutes: null,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: null,
    slackDays: null,
  },
  {
    title: 'Разобрать балкон',
    project: 'Дом',
    color: 'teal',
    column: 'Сделать',
    deadlineDate: '2026-10-19',
    deadlineTime: null,
    estimateMinutes: 240,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: null,
    slackDays: null,
  },
  {
    title:
      'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок',
    project: 'Работа',
    color: 'blue',
    column: 'Бэклог',
    deadlineDate: null,
    deadlineTime: null,
    estimateMinutes: null,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: null,
    slackDays: null,
  },
  {
    title: 'Настроить резервное копирование ноутбука',
    project: 'Работа',
    color: 'blue',
    column: 'Бэклог',
    deadlineDate: '2026-10-21',
    deadlineTime: null,
    estimateMinutes: 120,
    spentMinutes: 0,
    completedHoursAgo: null,
    planDate: null,
    slackDays: null,
  },
];

function lookup(table: Record<string, number>, name: string): number {
  const id = table[name];
  if (id === undefined) {
    throw new Error(`no recorded id for ${name}`);
  }
  return id;
}

/** The `PoolTask` fields of one row. */
function poolTask(row: PlanTaskRow, ids: PlanIds): PoolTask {
  const { tagIds, effectiveImportance } = taskTagFields(row.title);
  return {
    taskId: lookup(ids.tasks, row.title),
    title: row.title,
    projectId: lookup(ids.projects, row.project),
    projectName: row.project,
    projectColor: row.color,
    columnId: lookup(ids.columns, `${row.project}/${row.column}`),
    columnName: row.column,
    deadlineDate: row.deadlineDate,
    deadlineTime: row.deadlineTime,
    deadlineAt: row.deadlineDate === null ? null : moscowMoment(row.deadlineDate, row.deadlineTime),
    estimateMinutes: row.estimateMinutes,
    spentMinutes: row.spentMinutes,
    effectiveImportance,
    tagIds,
    version: 1,
  };
}

/** The `DayPlanTask` fields of one row; no seed row has a warning (seed.md "Today's Day plan"). */
function dayPlanTask(row: PlanTaskRow, ids: PlanIds): DayPlanTask {
  const work =
    row.estimateMinutes === null ? 30 : Math.max(row.estimateMinutes - row.spentMinutes, 0);
  return {
    ...poolTask(row, ids),
    planDate: row.planDate as string,
    completedAt: row.completedHoursAgo === null ? null : seedNow - row.completedHoursAgo * hour,
    overdue: false,
    workMinutes: work,
    slackDays: row.slackDays,
    warnings: {
      missingTagIds: [],
      incompatibleTagIds: [],
      afterDeadline: false,
      exceedsDayCapacity: false,
    },
  };
}

/**
 * The design-only Plan dates of frame 19 (brief 10.7, "Conflicts data"):
 * «Оплатить коммунальные услуги» on D+0, after its Deadline; «Разобрать
 * входящую почту…» on D+1 with the extra Tag «тяжёлое».
 */
const conflictPlanDates: Record<string, string> = {
  'Оплатить коммунальные услуги': seedToday,
  'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок':
    '2026-10-15',
};
const conflictExtraTags: Record<string, string[]> = {
  'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок':
    ['тяжёлое'],
};

/**
 * The «План» order of frame 19 (brief 10.7): the seed rows with «Оплатить
 * коммунальные услуги» after «Подготовить отчёт за квартал».
 */
function cycleRows(): PlanTaskRow[] {
  const rows = plannedRows.map((row) => ({ ...row }));
  for (const [title, planDate] of Object.entries(conflictPlanDates)) {
    const pool = poolRows.find((row) => row.title === title);
    if (pool === undefined) {
      continue;
    }
    const row = { ...pool, planDate, slackDays: pool.deadlineDate === null ? null : 0 };
    const after = rows.findIndex((item) => item.title === 'Подготовить отчёт за квартал');
    rows.splice(planDate === seedToday ? after + 1 : rows.length, 0, row);
  }
  return rows;
}

/** The Tags of a row in frame 19: the seed Tags plus the design-only ones, in name order. */
function cycleTagIds(title: string, seedTagIds = taskTagFields(title).tagIds): number[] {
  const ids = [...seedTagIds, ...(conflictExtraTags[title] ?? []).map(tagId)];
  return [...new Set(ids)].sort((a, b) => a - b);
}

/** Two Tags are incompatible when either lists the other (P-23). */
function incompatible(a: number, b: number): boolean {
  const first = seedTags[a - 1];
  const second = seedTags[b - 1];
  return (
    (first?.incompatibleTagIds.includes(b) ?? false) ||
    (second?.incompatibleTagIds.includes(a) ?? false)
  );
}

/**
 * cycleDayPlan is the Day plan of frame 19 (phase D, brief 10.7), built on the
 * recorded `getDayPlan` answer of its date (a frame 19 override): the dates of
 * the predicted period also carry «нет сил» (block D/7), the design-only Plan
 * dates join «План», and a row gets the warnings of P-24 «План позже срока»
 * and «Несовместимо с тегом дня».
 */
export function cycleDayPlan(recorded: DayPlan, ids: PlanIds): DayPlan {
  const { date } = recorded;
  const predicted = predictedDates.includes(date) ? [tagId('нет сил')] : [];
  const dateTagIds = [...new Set([...recorded.dateTagIds, ...predicted])].sort((a, b) => a - b);
  const toTask = (task: DayPlanTask): DayPlanTask => {
    const tagIds = cycleTagIds(task.title, task.tagIds);
    const deadlineAt = task.deadlineAt;
    return {
      ...task,
      tagIds,
      overdue: task.completedAt === null && deadlineAt !== null && deadlineAt <= seedNow,
      warnings: {
        ...task.warnings,
        afterDeadline: task.deadlineDate !== null && task.planDate > task.deadlineDate,
        incompatibleTagIds: dateTagIds.filter((dateTag) =>
          tagIds.some((taskTag) => incompatible(taskTag, dateTag)),
        ),
      },
    };
  };
  const planned = [...recorded.planned];
  for (const [title, planDate] of Object.entries(conflictPlanDates)) {
    const pool = poolRows.find((row) => row.title === title);
    if (pool === undefined || planDate !== date) {
      continue;
    }
    const row = { ...pool, planDate, slackDays: pool.deadlineDate === null ? null : 0 };
    const after = planned.findIndex((task) => task.title === 'Подготовить отчёт за квартал');
    planned.splice(after < 0 ? planned.length : after + 1, 0, dayPlanTask(row, ids));
  }
  const tasks = planned.map(toTask);

  return {
    ...recorded,
    dateTagIds,
    capacityTotalMinutes: tasks
      .filter((task) => task.completedAt === null)
      .reduce((sum, task) => sum + task.workMinutes, 0),
    planned: tasks,
    notDone: recorded.notDone.map(toTask),
    predictedTagIds: predicted,
  };
}

/**
 * The `listPlanConflicts` answer of frame 19 (block D/11, brief 10.7), built
 * from the ids of the recorded Instance (a frame 19 override): the two
 * Tasks the predicted «нет сил» no longer suits, by Plan date. «Разобрать
 * входящую почту…» suits 19 Oct first (18 Oct has no «работа»); «Покрасить
 * стены в спальне» suits 18 Oct, a band day without Tags (Q34). «Ремонт» has
 * no cancellation column.
 */
export function designConflicts(ids: PlanIds): PlanConflict[] {
  const conflicts: { title: string; suggestedDate: string; cancel: string | null }[] = [
    {
      title:
        'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок',
      suggestedDate: '2026-10-19',
      cancel: 'Работа/Отменено',
    },
    { title: 'Покрасить стены в спальне', suggestedDate: '2026-10-18', cancel: null },
  ];
  const rows = cycleRows();

  return conflicts.map(({ title, suggestedDate, cancel }) => {
    const row = rows.find((item) => item.title === title);
    if (row === undefined || row.planDate === null) {
      throw new Error(`no planned row for ${title}`);
    }
    return {
      taskId: lookup(ids.tasks, title),
      title,
      projectId: lookup(ids.projects, row.project),
      projectName: row.project,
      projectColor: row.color,
      columnId: lookup(ids.columns, `${row.project}/${row.column}`),
      columnName: row.column,
      planDate: row.planDate,
      tagIds: cycleTagIds(title),
      suggestedDate,
      cancelColumnId: cancel === null ? null : lookup(ids.columns, cancel),
      version: 1,
    };
  });
}
