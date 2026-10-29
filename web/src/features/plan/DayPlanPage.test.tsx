import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type {
  Board,
  BuildPlanDraftRequest,
  DayPlan,
  DayPlanTask,
  MoveTaskRequest,
  PlanConflict,
  PlanDraft,
  PlanDraftItem,
  PlanTasksRequest,
  PoolTask,
  Settings,
  Tag,
  Task,
  TaskPatch,
} from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;
const HOUR = 3_600_000;

const settings: Settings = {
  timeZone: 'Europe/Moscow',
  publicUrl: 'http://localhost:3000',
  notificationsEnabled: true,
  digestTime: '09:00',
  reminderLeadMinutes: 60,
  quietEnabled: true,
  quietFrom: '23:00',
  quietTo: '08:00',
  lastBackupAt: null,
  autoArchiveDays: 7,
  dayCapacityMinutes: 240,
  telegramCaptureProjectId: null,
  telegramCaptureColumnId: null,
  reminderButtonsBefore: [],
  reminderButtonsDue: [],
};

/** seed.md "Tags (phase B)", ids in name order: «дом» 3, «здоровье» 4, «работа» 6. */
const tags = seedTags as unknown as Tag[];
const HOME = 3;
const HEALTH = 4;
const WORK = 6;

const noWarnings = {
  missingTagIds: [],
  incompatibleTagIds: [],
  afterDeadline: false,
  exceedsDayCapacity: false,
};

/** One Day plan row; the fields a test does not name are those of a plain seed Task. */
function row(fields: Partial<DayPlanTask> & Pick<DayPlanTask, 'taskId' | 'title'>): DayPlanTask {
  return {
    projectId: 1,
    projectName: 'Дом',
    projectColor: 'teal',
    columnId: 12,
    columnName: 'В работе',
    planDate: '2026-10-14',
    completedAt: null,
    deadlineDate: null,
    deadlineTime: null,
    deadlineAt: null,
    overdue: false,
    estimateMinutes: null,
    spentMinutes: 0,
    workMinutes: 30,
    slackDays: null,
    effectiveImportance: 'normal',
    tagIds: [],
    warnings: noWarnings,
    version: 1,
    ...fields,
  };
}

/**
 * seed.md "Tasks (phases B, C1, P)", "Projects" and "Expected derived values"
 * (Today's Day plan, Slack): the rows of D-1 and D+0.
 */
const dentist = row({
  taskId: 103,
  title: 'Записаться к стоматологу',
  columnId: 11,
  columnName: 'Сделать',
  planDate: '2026-10-13',
  effectiveImportance: 'high',
  tagIds: [HEALTH],
});

const report = row({
  taskId: 212,
  title: 'Подготовить отчёт за квартал',
  projectId: 2,
  projectName: 'Работа',
  projectColor: 'blue',
  columnId: 23,
  deadlineDate: '2026-10-17',
  deadlineTime: '12:00',
  deadlineAt: Date.UTC(2026, 9, 17, 9),
  estimateMinutes: 360,
  spentMinutes: 210,
  workMinutes: 150,
  slackDays: 3,
  effectiveImportance: 'high',
  tagIds: [WORK],
});

const faucet = row({
  taskId: 105,
  title: 'Починить кран на кухне',
  deadlineDate: '2026-10-14',
  deadlineTime: '18:00',
  deadlineAt: 1791990000000,
  estimateMinutes: 60,
  spentMinutes: 30,
  workMinutes: 30,
  slackDays: 0,
  tagIds: [HOME],
});

const tiles = row({
  taskId: 301,
  title: 'Выбрать плитку для ванной',
  projectId: 3,
  projectName: 'Ремонт',
  projectColor: 'orange',
  columnId: 31,
  columnName: 'Идеи',
  deadlineDate: '2026-10-16',
  deadlineAt: Date.UTC(2026, 9, 16, 21),
  workMinutes: 30,
  slackDays: 3,
});

const lamp = row({
  taskId: 106,
  title: 'Заменить лампочку в коридоре',
  columnId: 13,
  columnName: 'Готово',
  completedAt: NOW - 48 * HOUR,
  deadlineDate: '2026-10-12',
  deadlineAt: Date.UTC(2026, 9, 12, 21),
  estimateMinutes: 15,
  spentMinutes: 10,
  workMinutes: 5,
  effectiveImportance: 'low',
  tagIds: [HOME],
});

/** D+0: «работа», 4 ч, 2 ч 30 мин + 30 мин + 30 мин; the Completed lamp adds nothing. */
const todayPlan: DayPlan = {
  date: '2026-10-14',
  today: '2026-10-14',
  dateTagIds: [WORK],
  dayCapacityMinutes: 240,
  capacityTotalMinutes: 210,
  planned: [report, faucet, tiles, lamp],
  notDone: [dentist],
  draft: null,
  predictedTagIds: [],
};

/** D+1 «Завтра»: empty, «работа», 4 ч. */
const tomorrowPlan: DayPlan = {
  ...todayPlan,
  date: '2026-10-15',
  capacityTotalMinutes: 0,
  planned: [],
  notDone: [],
};

/** D-1 «Вчера»: «Записаться к стоматологу», no «Не сделано раньше» on a past date. */
const yesterdayPlan: DayPlan = {
  ...todayPlan,
  date: '2026-10-13',
  capacityTotalMinutes: 30,
  planned: [dentist],
  notDone: [],
};

interface Served {
  /** The `date` of every `getDayPlan` request, in order. */
  dates: string[];
  planned: PlanTasksRequest[];
  patches: { taskId: number; body: TaskPatch }[];
}

/** servePlan answers the page: the Owner zone, the seed Tags and one Day plan per date. */
function servePlan(plans: DayPlan[]): Served {
  const served: Served = { dates: [], planned: [], patches: [] };

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/tags', () => HttpResponse.json(tags)),
    http.get('/api/v1/plan', ({ request }) => {
      const date = new URL(request.url).searchParams.get('date') ?? '';
      served.dates.push(date);
      const plan = plans.find((item) => item.date === date);

      return plan === undefined
        ? HttpResponse.json(
            { type: 'about:blank', title: 'Bad', status: 400, code: 'validation_failed' },
            { status: 400 },
          )
        : HttpResponse.json(plan);
    }),
    http.post('/api/v1/plan/tasks', async ({ request }) => {
      served.planned.push((await request.json()) as PlanTasksRequest);
      return new HttpResponse(null, { status: 204 });
    }),
    http.patch('/api/v1/tasks/:taskId', async ({ request, params }) => {
      const body = (await request.json()) as TaskPatch;
      served.patches.push({ taskId: Number(params.taskId), body });
      return HttpResponse.json({ id: Number(params.taskId), ...body });
    }),
  );

  return served;
}

/** The rows of one group of the page, by the start of its header title. */
function groupRows(title: string): HTMLElement[] {
  const group = screen
    .getAllByTestId('plan-group')
    .find((node) => node.textContent?.startsWith(title));

  if (group === undefined) {
    throw new Error(`no group ${title}`);
  }

  return within(group).queryAllByTestId('plan-row');
}

/** The Title of a row: the accessible name of its stretched button. */
function rowTitle(node: HTMLElement): string {
  return within(node).getAllByRole('button')[0].getAttribute('aria-label') ?? '';
}

const clients: QueryClient[] = [];

function renderPlan() {
  const result = renderRoute('/plan');
  clients.push(result.queryClient);
  return result;
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  // A refetch still on the wire when the test ends is an unhandled abort.
  for (const client of clients) {
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
  }
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('DayPlanPage', () => {
  it('shows the day plan of today', async () => {
    const served = servePlan([todayPlan]);

    renderPlan();

    // AC-8: the day label, the date Tag and the capacity of seed.md.
    expect(await screen.findByText('3 ч 30 мин из 4 ч')).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('План');
    expect(screen.getByText('Сегодня')).toBeInTheDocument();
    expect(screen.getByText('работа', { selector: 'span' })).toBeInTheDocument();
    expect(served.dates).toEqual(['2026-10-14']);

    // «Не сделано раньше (1)»: the Plan date «Вчера» and both Buttons.
    const notDone = groupRows('Не сделано раньше (1)');

    expect(notDone.map(rowTitle)).toEqual(['Записаться к стоматологу']);
    expect(within(notDone[0]).getByText('Вчера')).toBeInTheDocument();
    expect(within(notDone[0]).getByRole('button', { name: 'На сегодня' })).toBeInTheDocument();
    expect(within(notDone[0]).getByRole('button', { name: 'Убрать из плана' })).toBeInTheDocument();

    // «План (4)» in Day plan order, with the Slack and the remaining work.
    const planned = groupRows('План (4)');

    expect(planned.map(rowTitle)).toEqual([
      'Подготовить отчёт за квартал',
      'Починить кран на кухне',
      'Выбрать плитку для ванной',
      'Заменить лампочку в коридоре',
    ]);
    expect(within(planned[0]).getByText('Запас 3 д')).toBeInTheDocument();
    expect(within(planned[0]).getByText('2 ч 30 мин')).toBeInTheDocument();
    expect(within(planned[1]).getByText('Запас 0 д')).toBeInTheDocument();
    expect(within(planned[1]).getByText('30 мин')).toBeInTheDocument();
    expect(within(planned[2]).getByText('Запас 3 д')).toBeInTheDocument();
    expect(within(planned[2]).getByText('без оценки')).toBeInTheDocument();

    // The Completed lamp: dimmed, circle-check, no Slack and no remaining work.
    expect(planned[3].style.opacity).toBe('var(--mj-completed-opacity)');
    expect(planned[3].querySelector('svg.lucide-circle-check')).not.toBeNull();
    expect(within(planned[3]).queryByText(/^Запас/)).toBeNull();
    expect(within(planned[3]).queryByText(/мин$/)).toBeNull();

    // No warning line on any row (seed.md).
    expect(document.querySelector('[data-testid="plan-row"] svg.lucide-triangle-alert')).toBeNull();
  });

  it('steps to tomorrow and yesterday', async () => {
    const user = userEvent.setup({ delay: null });
    const served = servePlan([todayPlan, tomorrowPlan, yesterdayPlan]);

    renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    // AC-9: «Завтра» is empty, with «Добавить из пула» in the empty state.
    await user.click(screen.getByRole('button', { name: 'Следующий день' }));

    expect(await screen.findByText('На этот день задач нет')).toBeInTheDocument();
    expect(screen.getByText('Завтра')).toBeInTheDocument();
    expect(screen.getByText('работа', { selector: 'span' })).toBeInTheDocument();
    expect(screen.getByText('0 мин из 4 ч')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Добавить из пула' })).toBeEnabled();

    // Back to today, then once more: «Вчера» shows its plan without
    // «Не сделано раньше», and a past date takes no Task from the pool.
    await user.click(screen.getByRole('button', { name: 'Предыдущий день' }));
    await screen.findByText('3 ч 30 мин из 4 ч');
    await user.click(screen.getByRole('button', { name: 'Предыдущий день' }));

    expect(await screen.findByText('30 мин из 4 ч')).toBeInTheDocument();
    expect(screen.getByText('Вчера')).toBeInTheDocument();
    expect(groupRows('План (1)').map(rowTitle)).toEqual(['Записаться к стоматологу']);
    expect(screen.queryByText(/^Не сделано раньше/)).toBeNull();
    expect(screen.getByRole('button', { name: 'Добавить из пула' })).toBeDisabled();

    // `getDayPlan` always carries the shown date, today too; back on today the
    // page refetches it.
    expect(served.dates).toEqual(['2026-10-14', '2026-10-15', '2026-10-14', '2026-10-13']);
  });

  it('plans a not-done task for today and unplans it', async () => {
    const user = userEvent.setup({ delay: null });
    const served = servePlan([todayPlan]);

    renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    // AC-10: «На сегодня» plans the Task on today; the Day plan refetches.
    const [notDone] = groupRows('Не сделано раньше (1)');

    await user.click(within(notDone).getByRole('button', { name: 'На сегодня' }));

    await waitFor(() => {
      expect(served.planned).toEqual([{ date: '2026-10-14', taskIds: [103] }]);
    });
    await waitFor(() => {
      expect(served.dates).toHaveLength(2);
    });

    // «Убрать из плана» clears the Plan date with the row `version` (A-7).
    await user.click(within(notDone).getByRole('button', { name: 'Убрать из плана' }));

    await waitFor(() => {
      expect(served.patches).toEqual([{ taskId: 103, body: { version: 1, planDate: null } }]);
    });
    await waitFor(() => {
      expect(served.dates).toHaveLength(3);
    });
  });

  it('adds tasks from the pool from both buttons', async () => {
    const user = userEvent.setup({ delay: null });
    const served = servePlan([todayPlan, tomorrowPlan]);
    // seed.md "Pool columns (phase C1)": one of the five Pool Tasks is enough here.
    const balcony: PoolTask = {
      taskId: 104,
      title: 'Разобрать балкон',
      projectId: 1,
      projectName: 'Дом',
      projectColor: 'teal',
      columnId: 11,
      columnName: 'Сделать',
      deadlineDate: '2026-10-19',
      deadlineTime: null,
      deadlineAt: Date.UTC(2026, 9, 19, 21),
      estimateMinutes: null,
      spentMinutes: 0,
      effectiveImportance: 'normal',
      tagIds: [1, HOME, 8],
      version: 1,
    };

    server.use(http.get('/api/v1/plan/pool', () => HttpResponse.json([balcony])));

    renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    // The Button of «План (4)» opens the dialog for today.
    await user.click(screen.getByRole('button', { name: 'Добавить из пула' }));
    let dialog = await screen.findByRole('dialog', { name: 'Добавить из пула' });

    await user.click(await within(dialog).findByRole('checkbox', { name: 'Разобрать балкон' }));
    await user.click(within(dialog).getByRole('button', { name: 'Добавить' }));

    await waitFor(() => {
      expect(served.planned).toEqual([{ date: '2026-10-14', taskIds: [104] }]);
    });
    await waitFor(() => {
      expect(served.dates).toEqual(['2026-10-14', '2026-10-14']);
    });

    // The Button of the empty state on «Завтра» opens it for the shown date.
    await user.click(screen.getByRole('button', { name: 'Следующий день' }));
    await screen.findByText('На этот день задач нет');
    await user.click(screen.getByRole('button', { name: 'Добавить из пула' }));
    dialog = await screen.findByRole('dialog', { name: 'Добавить из пула' });

    await user.click(await within(dialog).findByRole('checkbox', { name: 'Разобрать балкон' }));
    await user.click(within(dialog).getByRole('button', { name: 'Добавить' }));

    await waitFor(() => {
      expect(served.planned).toEqual([
        { date: '2026-10-14', taskIds: [104] },
        { date: '2026-10-15', taskIds: [104] },
      ]);
    });
  });

  it('opens the day rules', async () => {
    const user = userEvent.setup({ delay: null });
    servePlan([todayPlan]);
    server.use(http.get('/api/v1/day-rules', () => HttpResponse.json([])));

    renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    // brief 9.17: the toolbar Button opens «Правила дней».
    await user.click(screen.getByRole('button', { name: 'Правила дней' }));

    const dialog = await screen.findByRole('dialog', { name: 'Правила дней' });

    expect(await within(dialog).findByText('Правил пока нет')).toBeInTheDocument();
  });

  it('a failed write shows the error and refreshes the day plan', async () => {
    const user = userEvent.setup({ delay: null });
    const served = servePlan([todayPlan]);

    server.use(
      http.patch('/api/v1/tasks/:taskId', () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Conflict', status: 409, code: 'task_archived' },
          { status: 409 },
        ),
      ),
    );

    renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    const [notDone] = groupRows('Не сделано раньше (1)');

    await user.click(within(notDone).getByRole('button', { name: 'Убрать из плана' }));

    expect(await screen.findByText('Задача в архиве')).toBeInTheDocument();
    await waitFor(() => {
      expect(served.dates).toHaveLength(2);
    });
  });

  it('a row click opens the task modal', async () => {
    const user = userEvent.setup({ delay: null });
    servePlan([todayPlan]);

    const faucetTask: Task = {
      id: 105,
      projectId: 1,
      projectName: 'Дом',
      projectColor: 'teal',
      columnId: 12,
      columnName: 'В работе',
      columnIsFinal: false,
      hasFinalColumn: true,
      position: 0,
      title: 'Починить кран на кухне',
      description: '',
      deadlineDate: '2026-10-14',
      deadlineTime: '18:00',
      deadlineAt: 1791990000000,
      estimateMinutes: 60,
      spentMinutes: 30,
      checklistTotal: 0,
      checklistDone: 0,
      attachmentCount: 0,
      timeEntryCount: 0,
      muted: false,
      completedAt: null,
      archivedAt: null,
      planDate: '2026-10-14',
      version: 1,
      createdAt: 1791100800000,
      updatedAt: 1791100800000,
      tagIds: [],
      importance: null,
      effectiveImportance: 'normal',
      recurrence: null,
    };

    server.use(
      http.get('/api/v1/tasks/105', () => HttpResponse.json(faucetTask)),
      http.get('/api/v1/projects/1/board', () => HttpResponse.json(homeBoard as unknown as Board)),
    );

    const { router } = renderPlan();
    await screen.findByText('3 ч 30 мин из 4 ч');

    // AC-10: the stretched Title button of a row opens its Task (P-15).
    await user.click(screen.getByRole('button', { name: 'Починить кран на кухне' }));

    expect(router.state.location.pathname).toBe('/plan');
    expect(router.state.location.search).toBe('?task=105');
    expect(await screen.findByRole('dialog')).toBeInTheDocument();
  });

  it('joins the warnings and marks an over-capacity date', async () => {
    // A typed Day plan of no seed date: the four P-24 warnings on one row,
    // and 5 ч of work on a 4 ч date.
    const warned = row({
      taskId: 104,
      title: 'Разобрать балкон',
      estimateMinutes: 300,
      workMinutes: 300,
      tagIds: [1, HOME, 8],
      warnings: {
        afterDeadline: true,
        missingTagIds: [1],
        incompatibleTagIds: [5, WORK],
        exceedsDayCapacity: true,
      },
    });
    servePlan([
      {
        ...todayPlan,
        capacityTotalMinutes: 300,
        planned: [warned],
        notDone: [],
      },
    ]);

    renderPlan();

    // AC-10: the texts of P-24 in the order of `warningText`, joined with « · ».
    const capacity = await screen.findByText('5 ч из 4 ч');

    expect(
      screen.getByText(
        'План позже срока · Не подходит по тегам: выходной · Несовместимо с тегом дня: нет сил, работа · Не помещается в день — разбейте задачу',
      ),
    ).toBeInTheDocument();
    expect(groupRows('План (1)')[0].style.height).toBe('56px');

    // Over capacity: the text in `--mj-overdue` and the overrun section of the bar.
    expect(capacity.style.color).toBe('var(--mj-overdue)');

    const sections = document.querySelectorAll('.mantine-Progress-section');

    expect(sections).toHaveLength(2);
    const style = (index: number, name: string) =>
      (sections[index] as HTMLElement).style.getPropertyValue(name);

    expect(style(0, '--progress-section-size')).toBe('80%');
    expect(style(1, '--progress-section-size')).toBe('20%');
    expect(style(1, '--progress-section-color')).toBe('var(--mj-overdue)');
  });

  describe('the Plan draft', () => {
    /** One draft item; the fields a test does not name are those of a plain seed Task. */
    function draftItem(
      fields: Partial<PlanDraftItem> & Pick<PlanDraftItem, 'taskId' | 'title'>,
    ): PlanDraftItem {
      return {
        projectId: 1,
        projectName: 'Дом',
        projectColor: 'teal',
        columnId: 11,
        columnName: 'Сделать',
        placed: true,
        deadlineDate: null,
        deadlineTime: null,
        deadlineAt: null,
        overdue: false,
        estimateMinutes: null,
        spentMinutes: 0,
        workMinutes: 30,
        slackDays: null,
        effectiveImportance: 'normal',
        tagIds: [],
        reason: 'none',
        reasonDate: null,
        reasonTagId: null,
        version: 1,
        ...fields,
      };
    }

    /** seed.md "Plan draft (phase C2)": the first two Tasks of the D+1 draft. */
    const dentistItem = draftItem({
      taskId: 103,
      title: 'Записаться к стоматологу',
      effectiveImportance: 'high',
      tagIds: [HEALTH],
      reason: 'not_done',
      reasonDate: '2026-10-13',
    });
    const utilitiesItem = draftItem({
      taskId: 101,
      title: 'Оплатить коммунальные услуги',
      deadlineDate: '2026-10-13',
      deadlineAt: Date.UTC(2026, 9, 13, 21),
      overdue: true,
      slackDays: 0,
      reason: 'slack',
    });
    const tooLarge = draftItem({
      taskId: 104,
      title: 'Разобрать балкон',
      placed: false,
      estimateMinutes: 300,
      workMinutes: 300,
    });

    interface DraftServed {
      builds: BuildPlanDraftRequest[];
      /** `METHOD path` of every accept and remove, in order. */
      writes: string[];
    }

    /** serveDraft answers the four draft calls; `build` is the answer of `buildPlanDraft`. */
    function serveDraft(build: (date: string) => PlanDraft, status = 204): DraftServed {
      const served: DraftServed = { builds: [], writes: [] };
      const write = (request: Request) => {
        served.writes.push(`${request.method} ${new URL(request.url).pathname}`);
        return status === 204
          ? new HttpResponse(null, { status: 204 })
          : HttpResponse.json(
              { type: 'about:blank', title: 'Not found', status, code: 'not_found' },
              { status },
            );
      };

      server.use(
        http.post('/api/v1/plan/drafts', async ({ request }) => {
          const body = (await request.json()) as BuildPlanDraftRequest;
          served.builds.push(body);
          return HttpResponse.json(build(body.date));
        }),
        http.post('/api/v1/plan/drafts/:date/accept', ({ request }) => write(request)),
        http.post('/api/v1/plan/drafts/:date/items/:taskId/accept', ({ request }) =>
          write(request),
        ),
        http.delete('/api/v1/plan/drafts/:date/items/:taskId', ({ request }) => write(request)),
        http.get('/api/v1/plan/pool', () => HttpResponse.json([])),
      );

      return served;
    }

    /** The draft block: its header bar and rows. */
    function draftGroup(): HTMLElement {
      const group = screen
        .getAllByTestId('plan-group')
        .find((node) => node.textContent?.startsWith('Предложенный план'));

      if (group === undefined) {
        throw new Error('no draft group');
      }

      return group;
    }

    function draftTitles(): string[] {
      return within(draftGroup()).queryAllByTestId('plan-draft-row').map(rowTitle);
    }

    it('builds the draft of the shown date without a refetch', async () => {
      const user = userEvent.setup({ delay: null });
      const served = servePlan([todayPlan, tomorrowPlan]);
      const draft = serveDraft((date) => ({ date, items: [dentistItem, utilitiesItem] }));

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');
      await user.click(screen.getByRole('button', { name: 'Следующий день' }));
      await screen.findByText('На этот день задач нет');

      // AC-2: the shown date goes to `buildPlanDraft`; the answer is the block.
      await user.click(screen.getByRole('button', { name: 'Предложить план' }));

      await waitFor(() => {
        expect(draftTitles()).toEqual(['Записаться к стоматологу', 'Оплатить коммунальные услуги']);
      });
      expect(draft.builds).toEqual([{ date: '2026-10-15' }]);
      expect(within(draftGroup()).getByText('Не сделано 13 окт.')).toBeInTheDocument();
      expect(within(draftGroup()).getByText('Просрочена')).toBeInTheDocument();
      // «План (0)» stays with the draft, and the date is not fetched again.
      expect(groupRows('План (0)')).toEqual([]);
      expect(served.dates).toEqual(['2026-10-14', '2026-10-15']);
    });

    it('is disabled on a past date', async () => {
      const user = userEvent.setup({ delay: null });
      servePlan([todayPlan, yesterdayPlan]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      expect(screen.getByRole('button', { name: 'Предложить план' })).toBeEnabled();

      await user.click(screen.getByRole('button', { name: 'Предыдущий день' }));
      await screen.findByText('30 мин из 4 ч');

      expect(screen.getByRole('button', { name: 'Предложить план' })).toBeDisabled();
    });

    it('shows the morning draft of today without a press', async () => {
      servePlan([{ ...todayPlan, draft: { date: '2026-10-14', items: [utilitiesItem] } }]);
      const draft = serveDraft((date) => ({ date, items: [] }));

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      // AC-2: the block sits before «Не сделано раньше» (brief 10.7).
      expect(draftTitles()).toEqual(['Оплатить коммунальные услуги']);
      expect(
        screen.getAllByTestId('plan-group').map((node) => node.textContent?.split(' ')[0]),
      ).toEqual(['Предложенный', 'Не', 'План']);
      expect(draft.builds).toEqual([]);
    });

    it('accepts all, accepts one and removes one', async () => {
      const user = userEvent.setup({ delay: null });
      const served = servePlan([
        { ...todayPlan, draft: { date: '2026-10-14', items: [dentistItem, utilitiesItem] } },
      ]);
      const draft = serveDraft((date) => ({ date, items: [] }));

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      // AC-5: each call names the draft date; the Day plan is fetched again after each.
      await user.click(screen.getByRole('button', { name: 'Принять всё' }));
      await waitFor(() => {
        expect(served.dates).toHaveLength(2);
      });

      const [first, second] = within(draftGroup()).getAllByTestId('plan-draft-row');

      await user.click(within(first).getByRole('button', { name: 'Принять' }));
      await waitFor(() => {
        expect(served.dates).toHaveLength(3);
      });
      await user.click(within(second).getByRole('button', { name: 'Убрать' }));
      await waitFor(() => {
        expect(served.dates).toHaveLength(4);
      });

      expect(draft.writes).toEqual([
        'POST /api/v1/plan/drafts/2026-10-14/accept',
        'POST /api/v1/plan/drafts/2026-10-14/items/103/accept',
        'DELETE /api/v1/plan/drafts/2026-10-14/items/101',
      ]);
    });

    it('a gone draft shows the error and refreshes the day plan', async () => {
      const user = userEvent.setup({ delay: null });
      const served = servePlan([
        { ...todayPlan, draft: { date: '2026-10-14', items: [dentistItem] } },
      ]);
      serveDraft((date) => ({ date, items: [] }), 404);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      const [row] = within(draftGroup()).getAllByTestId('plan-draft-row');

      // AC-5: P-25, a discarded draft answers 404.
      await user.click(within(row).getByRole('button', { name: 'Принять' }));

      expect(await screen.findByText('Не найдено')).toBeInTheDocument();
      await waitFor(() => {
        expect(served.dates).toHaveLength(2);
      });
    });

    it('shows «Нечего предложить» and disables «Принять всё» without a placed task', async () => {
      const user = userEvent.setup({ delay: null });
      servePlan([todayPlan, tomorrowPlan]);
      serveDraft((date) => ({ date, items: [] }));

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');
      await user.click(screen.getByRole('button', { name: 'Следующий день' }));
      await screen.findByText('На этот день задач нет');
      await user.click(screen.getByRole('button', { name: 'Предложить план' }));

      // AC-6: the header bar and one line.
      expect(await screen.findByText('Нечего предложить')).toBeInTheDocument();
      expect(draftTitles()).toEqual([]);
      expect(within(draftGroup()).getByRole('button', { name: 'Принять всё' })).toBeDisabled();
    });

    it('disables «Принять всё» when no task is placed', async () => {
      servePlan([{ ...todayPlan, draft: { date: '2026-10-14', items: [tooLarge] } }]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      expect(draftTitles()).toEqual(['Разобрать балкон']);
      expect(within(draftGroup()).getByRole('button', { name: 'Принять всё' })).toBeDisabled();
    });
  });

  describe('the Conflicts and the predicted Tags', () => {
    /** seed.md "Tags (phase B)": «дача» 2, «нет сил» 5, «тяжёлое» 8. */
    const COUNTRY = 2;
    const NO_ENERGY = 5;
    const HEAVY = 8;

    /** The Inbox Title of seed.md, the longest one. */
    const MAIL =
      'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок';

    /**
     * The Conflicts of frame 19 (brief 10.7): the Inbox Task on D+1 with the
     * extra Tag «тяжёлое», suiting 19 Oct first, with a cancellation column;
     * the paint Task on D+2, suiting 18 Oct, in «Ремонт» without one.
     */
    const mailConflict: PlanConflict = {
      taskId: 220,
      title: MAIL,
      projectId: 2,
      projectName: 'Работа',
      projectColor: 'blue',
      columnId: 21,
      columnName: 'Бэклог',
      planDate: '2026-10-15',
      tagIds: [WORK, HEAVY],
      suggestedDate: '2026-10-19',
      cancelColumnId: 25,
      version: 3,
    };
    const paintConflict: PlanConflict = {
      taskId: 302,
      title: 'Покрасить стены в спальне',
      projectId: 3,
      projectName: 'Ремонт',
      projectColor: 'orange',
      columnId: 32,
      columnName: 'Работы',
      planDate: '2026-10-16',
      tagIds: [COUNTRY, HEAVY],
      suggestedDate: '2026-10-18',
      cancelColumnId: null,
      version: 1,
    };

    /** D+1 of frame 19: «нет сил» predicted, the Inbox row warned against it. */
    const mailPlan: DayPlan = {
      ...tomorrowPlan,
      dateTagIds: [NO_ENERGY, WORK],
      predictedTagIds: [NO_ENERGY],
      capacityTotalMinutes: 30,
      planned: [
        row({
          taskId: 220,
          title: MAIL,
          projectId: 2,
          projectName: 'Работа',
          projectColor: 'blue',
          columnId: 21,
          columnName: 'Бэклог',
          planDate: '2026-10-15',
          tagIds: [WORK, HEAVY],
          warnings: { ...noWarnings, incompatibleTagIds: [NO_ENERGY] },
          version: 3,
        }),
      ],
    };

    /** D+2 of frame 19: the paint row without a warning of its own here. */
    const paintPlan: DayPlan = {
      ...tomorrowPlan,
      date: '2026-10-16',
      dateTagIds: [NO_ENERGY],
      predictedTagIds: [NO_ENERGY],
      planned: [],
    };

    interface ConflictServed {
      /** The number of `listPlanConflicts` requests. */
      lists: number;
      moves: { taskId: number; body: MoveTaskRequest }[];
    }

    /** serveConflicts answers `listPlanConflicts` and records `moveTask`. */
    function serveConflicts(conflicts: PlanConflict[]): ConflictServed {
      const served: ConflictServed = { lists: 0, moves: [] };

      server.use(
        http.get('/api/v1/plan/conflicts', () => {
          served.lists += 1;
          return HttpResponse.json(conflicts);
        }),
        http.post('/api/v1/tasks/:taskId/move', async ({ request, params }) => {
          served.moves.push({
            taskId: Number(params.taskId),
            body: (await request.json()) as MoveTaskRequest,
          });
          return HttpResponse.json({ id: Number(params.taskId) });
        }),
        http.get('/api/v1/plan/pool', () => HttpResponse.json([])),
      );

      return served;
    }

    /** The titles of the groups of the page, in order. */
    function groupTitles(): string[] {
      return screen
        .getAllByTestId('plan-group')
        .map((node) => node.querySelector('p')?.textContent ?? '');
    }

    it('lists the conflicts first, with their actions', async () => {
      servePlan([todayPlan, mailPlan, paintPlan]);
      serveConflicts([mailConflict, paintConflict]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      // AC-6: «Конфликты (2)» is the first block, before «Не сделано раньше (1)».
      expect(groupTitles()).toEqual(['Конфликты (2)', 'Не сделано раньше (1)', 'План (4)']);

      const [mail, paint] = groupRows('Конфликты (2)');

      expect([mail, paint].map(rowTitle)).toEqual([MAIL, 'Покрасить стены в спальне']);

      // The Inbox row: «Завтра», the warning of its Day plan row and three actions.
      expect(within(mail).getByText('Завтра')).toBeInTheDocument();
      expect(
        await within(mail).findByText('Несовместимо с тегом дня: нет сил'),
      ).toBeInTheDocument();
      expect(
        within(mail).getByRole('button', { name: 'Перенести на 19 окт.' }),
      ).toBeInTheDocument();
      expect(within(mail).getByRole('button', { name: 'Вернуть в пул' })).toBeInTheDocument();
      expect(within(mail).getByRole('button', { name: 'Отменить' })).toBeInTheDocument();

      // The paint row: «16 окт.», no cancellation column, so no «Отменить».
      expect(within(paint).getByText('16 окт.')).toBeInTheDocument();
      expect(
        within(paint).getByRole('button', { name: 'Перенести на 18 окт.' }),
      ).toBeInTheDocument();
      expect(within(paint).getByRole('button', { name: 'Вернуть в пул' })).toBeInTheDocument();
      expect(within(paint).queryByRole('button', { name: 'Отменить' })).toBeNull();
    });

    it('moves, returns to the pool and cancels with the 062 operations', async () => {
      const user = userEvent.setup({ delay: null });
      const served = servePlan([todayPlan, mailPlan, paintPlan]);
      const conflicts = serveConflicts([mailConflict, paintConflict]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      const todayFetches = () => served.dates.filter((date) => date === '2026-10-14').length;
      const [mail, paint] = groupRows('Конфликты (2)');

      // «Перенести на 19 окт.»: `updateTask` with the suggested date and the Conflict `version`.
      await user.click(within(mail).getByRole('button', { name: 'Перенести на 19 окт.' }));

      await waitFor(() => {
        expect(served.patches).toEqual([
          { taskId: 220, body: { version: 3, planDate: '2026-10-19' } },
        ]);
      });
      await waitFor(() => {
        expect(conflicts.lists).toBe(2);
      });
      await waitFor(() => {
        expect(todayFetches()).toBe(2);
      });

      // «Вернуть в пул»: `updateTask` with no Plan date.
      await user.click(within(paint).getByRole('button', { name: 'Вернуть в пул' }));

      await waitFor(() => {
        expect(served.patches[1]).toEqual({ taskId: 302, body: { version: 1, planDate: null } });
      });
      await waitFor(() => {
        expect(conflicts.lists).toBe(3);
      });
      await waitFor(() => {
        expect(todayFetches()).toBe(3);
      });

      // «Отменить»: `moveTask` to the end of the cancellation column.
      await user.click(within(mail).getByRole('button', { name: 'Отменить' }));

      await waitFor(() => {
        expect(conflicts.moves).toEqual([
          { taskId: 220, body: { columnId: 25, placement: 'end' } },
        ]);
      });
      await waitFor(() => {
        expect(conflicts.lists).toBe(4);
      });
      await waitFor(() => {
        expect(todayFetches()).toBe(4);
      });
      expect(served.patches).toHaveLength(2);
    });

    it('a failed action shows the error and refreshes the conflicts', async () => {
      const user = userEvent.setup({ delay: null });
      servePlan([todayPlan, mailPlan]);
      const conflicts = serveConflicts([mailConflict]);

      server.use(
        http.patch('/api/v1/tasks/:taskId', () =>
          HttpResponse.json(
            { type: 'about:blank', title: 'Conflict', status: 409, code: 'version_conflict' },
            { status: 409 },
          ),
        ),
      );

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      const [mail] = groupRows('Конфликты (1)');

      await user.click(within(mail).getByRole('button', { name: 'Вернуть в пул' }));

      // A 409 shows the notification of the Card menu and refetches; no retry.
      expect(await screen.findByText('Задача изменена в другом окне')).toBeInTheDocument();
      await waitFor(() => {
        expect(conflicts.lists).toBe(2);
      });
    });

    it('hides «Перенести на …» without a suitable date, and the block without a conflict', async () => {
      servePlan([todayPlan, mailPlan]);
      serveConflicts([{ ...mailConflict, suggestedDate: null }]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      const [mail] = groupRows('Конфликты (1)');

      expect(within(mail).queryByRole('button', { name: /^Перенести на/ })).toBeNull();
      expect(within(mail).getByRole('button', { name: 'Вернуть в пул' })).toBeInTheDocument();
    });

    it('shows no block without a conflict', async () => {
      servePlan([todayPlan]);
      serveConflicts([]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      expect(groupTitles()).toEqual(['Не сделано раньше (1)', 'План (4)']);
      expect(screen.queryByText(/^Конфликты/)).toBeNull();
    });

    it('marks the predicted tags of the day header', async () => {
      servePlan([{ ...todayPlan, dateTagIds: [NO_ENERGY, WORK], predictedTagIds: [NO_ENERGY] }]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      // AC-7: the date's own Tags, then each predicted Tag as «≈ <tag>».
      const work = screen.getByText('работа', { selector: 'span' });
      const predicted = screen.getByText('≈ нет сил', { selector: 'span' });

      expect(
        (work.compareDocumentPosition(predicted) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0,
      ).toBe(true);
      expect(screen.queryByText('нет сил', { selector: 'span' })).toBeNull();
    });

    it('shows the date tags as before without predicted tags', async () => {
      servePlan([{ ...todayPlan, dateTagIds: [NO_ENERGY, WORK], predictedTagIds: [] }]);

      renderPlan();
      await screen.findByText('3 ч 30 мин из 4 ч');

      // AC-7: `[]` (and a missing field, as `todayPlan`) marks nothing.
      expect(screen.getByText('нет сил', { selector: 'span' })).toBeInTheDocument();
      expect(screen.getByText('работа', { selector: 'span' })).toBeInTheDocument();
      expect(screen.queryByText(/^≈/)).toBeNull();
    });
  });
});
