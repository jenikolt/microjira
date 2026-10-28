import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type {
  Board,
  DayPlan,
  DayPlanTask,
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
});
