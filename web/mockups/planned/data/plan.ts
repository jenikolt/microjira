import type { ProjectColor } from '@product/api/gen/model';
import type {
  DayPlan,
  DayPlanTask,
  DayRule,
  IsoWeekday,
  PlanConflict,
  PlanDraft,
  PlanDraftItem,
  PlanDraftReason,
  PoolTask,
} from '../api/plan.ts';
import { predictedDates } from './cycle.ts';
import { plannedTags, tagId, taskTagFields } from './tags.ts';

/*
 * The planned data of phase C1 (ADR 0008, task 047): seed.md "Planning data",
 * "Day rules (phase C1)", "Tasks (phases B, C1, P)" and the phase C1 lines of
 * "Expected derived values", as the server will send them once phase C1 is
 * built; (phase C2, task 049) the Plan drafts of "Expected derived values";
 * (phase D, task 050) the design-only Conflicts data of brief 10.7 (frame 19). The fixture API adds it to a frame whose `phases` hold `C1`
 * (`plannedBody`, `plannedAnswer` of `./index.ts`). Task, Project and Column
 * ids come from the recorded Instance, so the rows open the recorded Tasks.
 */

/** The ids of the recorded Instance (`ids.json`), by name. */
export interface PlanIds {
  projects: Record<string, number>;
  columns: Record<string, number>;
  tasks: Record<string, number>;
}

/** The seed `now` (brief §13): Wed 2026-10-14 11:00 Europe/Moscow. */
const seedNow = Date.UTC(2026, 9, 14, 8, 0);
const hour = 3_600_000;

/** D+0 of the seed `now` in the Owner time zone. */
export const seedToday = '2026-10-14';

/** «Время на задачи в день» (seed.md "Settings written by the command"). */
export const dayCapacitySetting = 240;

/** seed.md "Day rules (phase C1)", in creation order; D+2 – D+4 = 16–18 Oct. */
const ruleRows: {
  tag: string;
  weekdays: IsoWeekday[];
  startDate: string | null;
  endDate: string | null;
  capacityMinutes: number | null;
}[] = [
  {
    tag: 'работа',
    weekdays: [1, 2, 3, 4, 5],
    startDate: null,
    endDate: null,
    capacityMinutes: null,
  },
  { tag: 'выходной', weekdays: [6, 7], startDate: null, endDate: null, capacityMinutes: 120 },
  {
    tag: 'дача',
    weekdays: [],
    startDate: '2026-10-16',
    endDate: '2026-10-18',
    capacityMinutes: null,
  },
];

/** The `listDayRules` answer (block C1/9); the ids follow creation order (no seed value). */
export const plannedDayRules: DayRule[] = ruleRows.map((row, index) => ({
  id: index + 1,
  tagId: tagId(row.tag),
  weekdays: row.weekdays,
  startDate: row.startDate,
  endDate: row.endDate,
  capacityMinutes: row.capacityMinutes,
  createdAt: seedNow - 240 * hour,
  updatedAt: seedNow - 240 * hour,
}));

/** The ISO weekday of a local date. */
function weekday(date: string): IsoWeekday {
  const day = new Date(`${date}T00:00:00Z`).getUTCDay();
  return (day === 0 ? 7 : day) as IsoWeekday;
}

/** The Day rules that cover a date (P-24). */
function coveringRules(date: string): DayRule[] {
  return plannedDayRules.filter((rule) => {
    const inRange =
      rule.startDate === null ||
      (date >= rule.startDate && (rule.endDate === null || date <= rule.endDate));
    const onWeekday = rule.weekdays.length === 0 || rule.weekdays.includes(weekday(date));
    return inRange && onWeekday;
  });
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

/** The Plan date of each seed Task, by Title; a Task not listed has none. */
export const planDates: Record<string, string> = Object.fromEntries(
  plannedRows.map((row) => [row.title, row.planDate as string]),
);

/** The Pool columns of seed.md "Columns", as `<Project>/<Column>` names. */
export const poolColumns = ['Дом/Сделать', 'Работа/Бэклог'];

function lookup(table: Record<string, number>, name: string): number {
  const id = table[name];
  if (id === undefined) {
    throw new Error(`no recorded id for ${name}`);
  }
  return id;
}

/** The `PoolTask` fields of one row (block C1/20). */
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

/** The `listPoolTasks` answer (block C1/19). */
export function plannedPool(ids: PlanIds): PoolTask[] {
  return poolRows.map((row) => poolTask(row, ids));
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
function cycleTagIds(title: string): number[] {
  const ids = [...taskTagFields(title).tagIds, ...(conflictExtraTags[title] ?? []).map(tagId)];
  return [...new Set(ids)].sort((a, b) => a - b);
}

/** Two Tags are incompatible when either lists the other (P-23). */
function incompatible(a: number, b: number): boolean {
  const first = plannedTags[a - 1];
  const second = plannedTags[b - 1];
  return (
    (first?.incompatibleTagIds.includes(b) ?? false) ||
    (second?.incompatibleTagIds.includes(a) ?? false)
  );
}

/**
 * The `getDayPlan` answer of one date (block C1/19): the Tags and the Day
 * capacity of its Day rules, its planned Tasks and, on today, the Tasks not
 * done on an earlier Plan date. With `cycle` (phase D, frame 19) the dates of
 * the predicted period also carry «нет сил» (block D/7), the design-only Plan
 * dates join, and a row gets the warnings of P-24 «План позже срока» and
 * «Несовместимо с тегом дня».
 */
export function plannedDayPlan(date: string, ids: PlanIds, cycle = false): DayPlan {
  const rules = coveringRules(date);
  const own = rules
    .map((rule) => rule.capacityMinutes)
    .filter((value): value is number => value !== null);
  const predicted = cycle && predictedDates.includes(date) ? [tagId('нет сил')] : [];
  const dateTagIds = [...new Set([...rules.map((rule) => rule.tagId), ...predicted])].sort(
    (a, b) => a - b,
  );
  const rows = cycle ? cycleRows() : plannedRows;
  const toTask = (row: PlanTaskRow): DayPlanTask => {
    const task = dayPlanTask(row, ids);
    if (!cycle) {
      return task;
    }
    const tagIds = cycleTagIds(row.title);
    const deadlineAt = task.deadlineAt;
    return {
      ...task,
      tagIds,
      overdue: task.completedAt === null && deadlineAt !== null && deadlineAt <= seedNow,
      warnings: {
        ...task.warnings,
        afterDeadline: row.deadlineDate !== null && task.planDate > row.deadlineDate,
        incompatibleTagIds: dateTagIds.filter((dateTag) =>
          tagIds.some((taskTag) => incompatible(taskTag, dateTag)),
        ),
      },
    };
  };
  const planned = rows.filter((row) => row.planDate === date).map(toTask);
  const notDone =
    date === seedToday
      ? rows
          .filter(
            (row) =>
              row.planDate !== null && row.planDate < seedToday && row.completedHoursAgo === null,
          )
          .map(toTask)
      : [];

  return {
    date,
    today: seedToday,
    dateTagIds,
    dayCapacityMinutes: own.length > 0 ? Math.min(...own) : dayCapacitySetting,
    capacityTotalMinutes: planned
      .filter((task) => task.completedAt === null)
      .reduce((sum, task) => sum + task.workMinutes, 0),
    planned,
    notDone,
    draft: null,
    predictedTagIds: predicted,
  };
}

/**
 * The `listPlanConflicts` answer of frame 19 (block D/11, brief 10.7): the two
 * Tasks the predicted «нет сил» no longer suits, by Plan date. «Разобрать
 * входящую почту…» suits 19 Oct first (18 Oct has no «работа»); «Покрасить
 * стены в спальне» suits 18 Oct, a band day without Tags (Q34). «Ремонт» has
 * no cancellation column.
 */
export function plannedConflicts(ids: PlanIds): PlanConflict[] {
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

/** One Task of a seed Plan draft: its Title, the Slack for its order and its reason chip. */
interface DraftRow {
  title: string;
  slackDays: number | null;
  reason: PlanDraftReason;
  reasonDate?: string;
  reasonTag?: string;
}

/**
 * seed.md "Plan draft (phase C2)": the Tasks of «Предложить план» on D+1 and
 * on D+0, in draft order, every one placed. «Оплатить коммунальные услуги» is
 * Overdue: Slack 0 for the order, «Просрочена» in place of it (P-24). The
 * other Slack values are the reason chips of seed.md.
 */
const draftRows: Record<string, DraftRow[]> = {
  '2026-10-15': [
    {
      title: 'Записаться к стоматологу',
      slackDays: null,
      reason: 'not_done',
      reasonDate: '2026-10-13',
    },
    { title: 'Оплатить коммунальные услуги', slackDays: 0, reason: 'slack' },
    { title: 'Купить продукты на неделю', slackDays: 2, reason: 'slack' },
    { title: 'Настроить резервное копирование ноутбука', slackDays: 7, reason: 'slack' },
    {
      title:
        'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок',
      slackDays: null,
      reason: 'day_tag',
      reasonTag: 'работа',
    },
  ],
  [seedToday]: [
    {
      title: 'Записаться к стоматологу',
      slackDays: null,
      reason: 'not_done',
      reasonDate: '2026-10-13',
    },
  ],
};

/** The `PlanDraftItem` fields of one draft row (block C2/3). */
function draftItem(row: DraftRow, ids: PlanIds): PlanDraftItem {
  const task = [...plannedRows, ...poolRows].find((candidate) => candidate.title === row.title);
  if (task === undefined) {
    throw new Error(`no seed row for ${row.title}`);
  }
  const deadlineAt =
    task.deadlineDate === null ? null : moscowMoment(task.deadlineDate, task.deadlineTime);
  return {
    ...poolTask(task, ids),
    placed: true,
    overdue: deadlineAt !== null && deadlineAt <= seedNow,
    workMinutes:
      task.estimateMinutes === null ? 30 : Math.max(task.estimateMinutes - task.spentMinutes, 0),
    slackDays: row.slackDays,
    reason: row.reason,
    reasonDate: row.reasonDate ?? null,
    reasonTagId: row.reasonTag === undefined ? null : tagId(row.reasonTag),
  };
}

/**
 * The `buildPlanDraft` answer of one date (block C2/2): the seed drafts of D+0
 * and D+1; seed.md derives no other date, so another date gets `undefined`
 * and the fixture API answers 204.
 */
export function plannedDraft(date: string, ids: PlanIds): PlanDraft | undefined {
  const rows = draftRows[date];
  return rows === undefined ? undefined : { date, items: rows.map((row) => draftItem(row, ids)) };
}
