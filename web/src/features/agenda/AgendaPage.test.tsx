import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import type { ReactNode } from 'react';
import { Route, Routes, useLocation } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import type { Agenda, AgendaItem, Project, Settings, Task, TaskPatch } from '../../api/gen/model';
import { Sidebar } from '../../components/AppShell/Sidebar';
import { server } from '../../test/msw/server';
import { renderWithProviders } from '../../test/render';
import { ProjectCreateDialogProvider } from '../projects/ProjectCreateDialog';
import { OwnerTimeZoneProvider } from '../settings/ownerTimeZone';
import { AgendaPage } from './AgendaPage';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** The Owner time zone every render reads (P-7, A-9). */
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

/** The three Projects of brief 10.2 with their sidebar colors (P-2). */
const home: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 1,
  createdAt: NOW,
  updatedAt: NOW,
};

const work: Project = {
  ...home,
  id: 2,
  name: 'Работа',
  color: 'blue',
  position: 1,
  overdueCount: 1,
};

const repair: Project = {
  ...home,
  id: 3,
  name: 'Ремонт',
  color: 'orange',
  position: 2,
  overdueCount: 1,
};

const projects: Project[] = [home, work, repair];

/** One row of the brief 10.2 Agenda table. */
interface FixtureRow {
  project: Project;
  taskId: number;
  title: string;
  column: string;
  date: string;
  time: string | null;
  spent: number;
  estimate: number | null;
  hasFinalColumn?: boolean;
}

/** toItem maps one fixture row to the AgendaItem the API answers. */
function toItem(row: FixtureRow): AgendaItem {
  return {
    taskId: row.taskId,
    title: row.title,
    projectId: row.project.id,
    projectName: row.project.name,
    projectColor: row.project.color,
    columnId: row.taskId * 10,
    columnName: row.column,
    deadlineDate: row.date,
    deadlineTime: row.time,
    deadlineAt: NOW,
    estimateMinutes: row.estimate,
    spentMinutes: row.spent,
    hasFinalColumn: row.hasFinalColumn ?? true,
    version: 3,
  };
}

/** The three groups of the brief 10.2 table, in the documented order. */
const overdueRows: FixtureRow[] = [
  {
    project: repair,
    taskId: 101,
    title: 'Купить краску',
    column: 'Закупка',
    date: '2026-10-11',
    time: null,
    spent: 0,
    estimate: null,
  },
  {
    project: work,
    taskId: 102,
    title: 'Обновить презентацию для клиента',
    column: 'На проверке',
    date: '2026-10-13',
    time: '15:00',
    spent: 180,
    estimate: 120,
  },
  {
    project: home,
    taskId: 103,
    title: 'Оплатить коммунальные услуги',
    column: 'Сделать',
    date: '2026-10-13',
    time: null,
    spent: 0,
    estimate: null,
  },
];

const todayRows: FixtureRow[] = [
  {
    project: home,
    taskId: 104,
    title: 'Починить кран на кухне',
    column: 'В работе',
    date: '2026-10-14',
    time: '18:00',
    spent: 30,
    estimate: 60,
  },
  {
    project: work,
    taskId: 105,
    title: 'Созвон с подрядчиком',
    column: 'Сделать',
    date: '2026-10-14',
    time: null,
    spent: 0,
    estimate: 30,
  },
];

const upcomingRows: FixtureRow[] = [
  {
    project: work,
    taskId: 106,
    title: 'Написать ТЗ на лендинг',
    column: 'Сделать',
    date: '2026-10-15',
    time: '10:00',
    spent: 45,
    estimate: 180,
  },
  {
    project: home,
    taskId: 107,
    title: 'Купить продукты на неделю',
    column: 'Сделать',
    date: '2026-10-15',
    time: null,
    spent: 0,
    estimate: null,
  },
  {
    project: repair,
    taskId: 108,
    title: 'Выбрать плитку для ванной',
    column: 'Идеи',
    date: '2026-10-16',
    time: null,
    spent: 0,
    estimate: null,
  },
  {
    project: work,
    taskId: 109,
    title: 'Подготовить отчёт за квартал',
    column: 'В работе',
    date: '2026-10-17',
    time: '12:00',
    spent: 210,
    estimate: 360,
  },
  {
    project: repair,
    taskId: 110,
    title: 'Покрасить стены в спальне',
    column: 'Работы',
    date: '2026-10-18',
    time: null,
    spent: 300,
    estimate: 480,
  },
  {
    project: home,
    taskId: 111,
    title: 'Разобрать балкон',
    column: 'Сделать',
    date: '2026-10-19',
    time: null,
    spent: 0,
    estimate: 240,
  },
  {
    project: work,
    taskId: 112,
    title: 'Настроить резервное копирование ноутбука',
    column: 'Бэклог',
    date: '2026-10-21',
    time: null,
    spent: 0,
    estimate: 120,
  },
];

/** agendaOf builds the answer of the three groups of one fixture set. */
function agendaOf(overdue: FixtureRow[], today: FixtureRow[], upcoming: FixtureRow[]): Agenda {
  return {
    overdue: overdue.map(toItem),
    today: today.map(toItem),
    upcoming: upcoming.map(toItem),
    overdueTotal: overdue.length,
  };
}

/** The Agenda of brief 10.2 at the reference now. */
const briefAgenda = agendaOf(overdueRows, todayRows, upcomingRows);

/** An Agenda without any row (P-8 empty state). */
const emptyAgenda: Agenda = { overdue: [], today: [], upcoming: [], overdueTotal: 0 };

/** completedTaskOf builds the Task that POST /complete answers for one item. */
function completedTaskOf(item: AgendaItem): Task {
  return {
    id: item.taskId,
    projectId: item.projectId,
    projectName: item.projectName,
    projectColor: item.projectColor,
    columnId: item.columnId,
    columnName: 'Готово',
    columnIsFinal: true,
    hasFinalColumn: item.hasFinalColumn,
    position: 0,
    title: item.title,
    description: '',
    deadlineDate: item.deadlineDate,
    deadlineTime: item.deadlineTime,
    deadlineAt: item.deadlineAt,
    estimateMinutes: item.estimateMinutes,
    spentMinutes: item.spentMinutes,
    checklistTotal: 0,
    checklistDone: 0,
    attachmentCount: 0,
    timeEntryCount: 0,
    muted: false,
    completedAt: NOW,
    archivedAt: null,
    version: item.version + 1,
    createdAt: NOW,
    updatedAt: NOW,
    tagIds: [],
    importance: null,
    effectiveImportance: 'normal',
    planDate: null,
    recurrence: null,
  };
}

/** What one served page records: its Agenda reads and its completions. */
interface Served {
  agendaReads: number;
  completions: number[];
}

interface ServeOptions {
  agenda?: Agenda;
  projectList?: Project[];
  /** A Problem code the complete request answers with its 409 instead of a Task. */
  completeError?: 'no_final_column' | 'task_archived';
}

/**
 * serve answers the page with the Owner time zone, the Projects and the Agenda;
 * the complete action answers the Task or a 409 Problem. Every request is
 * recorded, so a test can prove the write and the refetch.
 */
function serve({
  agenda = briefAgenda,
  projectList = projects,
  completeError,
}: ServeOptions = {}): Served {
  const served: Served = { agendaReads: 0, completions: [] };
  const items = [...agenda.overdue, ...agenda.today, ...agenda.upcoming];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/projects', () => HttpResponse.json(projectList)),
    http.get('/api/v1/agenda', () => {
      served.agendaReads += 1;

      return HttpResponse.json(agenda);
    }),
    http.post('/api/v1/tasks/:taskId/complete', ({ params }) => {
      const taskId = Number(params.taskId);

      served.completions.push(taskId);

      if (completeError !== undefined) {
        return HttpResponse.json(
          { type: 'about:blank', title: 'Conflict', status: 409, code: completeError },
          { status: 409 },
        );
      }

      const item = items.find((candidate) => candidate.taskId === taskId);

      return item === undefined
        ? new HttpResponse(null, { status: 500 })
        : HttpResponse.json(completedTaskOf(item));
    }),
  );

  return served;
}

/** LocationProbe shows the URL the page is on, `?task=` included. */
function LocationProbe() {
  const location = useLocation();

  return <span data-testid="location">{`${location.pathname}${location.search}`}</span>;
}

/** The QueryClients of the rendered pages; the teardown waits for them to idle. */
const clients: QueryClient[] = [];

/**
 * renderPage renders a page inside the providers AppLayout owns: the Owner time
 * zone and the create-Project dialog (035). It records the client for `settle`.
 */
function renderPage(page: ReactNode) {
  const rendered = renderWithProviders(
    <OwnerTimeZoneProvider>
      <ProjectCreateDialogProvider>{page}</ProjectCreateDialogProvider>
    </OwnerTimeZoneProvider>,
    { route: '/' },
  );

  clients.push(rendered.queryClient);

  return rendered;
}

/** renderAgenda renders `/` with the probe. */
function renderAgenda() {
  return renderPage(
    <>
      <Routes>
        <Route path="/" element={<AgendaPage />} />
      </Routes>
      <LocationProbe />
    </>,
  );
}

/** The probe text: the path and the query string of the page. */
function location(): string {
  return screen.getByTestId('location').textContent ?? '';
}

/** The one button that opens the Task of one row (its aria-label is the Title). */
function rowOf(title: string): HTMLElement {
  const row = screen.getByRole('button', { name: title }).closest('[data-testid="agenda-row"]');

  if (row === null) {
    throw new Error(`no Agenda row holds the title ${title}`);
  }

  return row as HTMLElement;
}

/** The Titles of the rows of one group, in DOM order. */
function groupTitles(group: HTMLElement): string[] {
  return within(group)
    .getAllByTestId('agenda-row')
    .map((row) => within(row).getAllByRole('button')[0]?.getAttribute('aria-label') ?? '');
}

/**
 * settle waits until no request of the test is on the wire: an invalidated
 * Agenda that is still loading when the test ends is reported by MSW as an
 * unhandled abort, which would fail the whole web suite.
 */
async function settle(): Promise<void> {
  for (const client of clients) {
    await waitFor(() => {
      const fetching = client
        .getQueryCache()
        .getAll()
        .filter((query) => query.state.fetchStatus === 'fetching');

      expect(fetching.map((query) => query.queryKey)).toEqual([]);
    });
  }
}

beforeEach(() => {
  vi.setSystemTime(new Date(NOW));
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('AgendaPage', () => {
  it('renders groups with counts and day sub-headers', async () => {
    // AC-8: the three group bars with their counts in brief 10.2 order, the six
    // upcoming day sub-headers and the rows in API order.
    serve();

    renderAgenda();

    const groups = await screen.findAllByTestId('agenda-group');

    expect(groups).toHaveLength(3);

    expect(within(groups[0]).getByTestId('agenda-group-name')).toHaveTextContent('Просрочено');
    expect(within(groups[0]).getByTestId('agenda-group-count')).toHaveTextContent('3');
    expect(within(groups[1]).getByTestId('agenda-group-name')).toHaveTextContent('Сегодня');
    expect(within(groups[1]).getByTestId('agenda-group-count')).toHaveTextContent('2');
    expect(within(groups[2]).getByTestId('agenda-group-name')).toHaveTextContent('Скоро');
    expect(within(groups[2]).getByTestId('agenda-group-count')).toHaveTextContent('7');

    expect(
      within(groups[2])
        .getAllByTestId('agenda-day')
        .map((day) => day.textContent),
    ).toEqual([
      'Завтра',
      'Пт, 16 окт.',
      'Сб, 17 окт.',
      'Вс, 18 окт.',
      'Пн, 19 окт.',
      'Ср, 21 окт.',
    ]);

    expect(groupTitles(groups[0])).toEqual([
      'Купить краску',
      'Обновить презентацию для клиента',
      'Оплатить коммунальные услуги',
    ]);
    expect(groupTitles(groups[1])).toEqual(['Починить кран на кухне', 'Созвон с подрядчиком']);
    expect(groupTitles(groups[2])).toEqual([
      'Написать ТЗ на лендинг',
      'Купить продукты на неделю',
      'Выбрать плитку для ванной',
      'Подготовить отчёт за квартал',
      'Покрасить стены в спальне',
      'Разобрать балкон',
      'Настроить резервное копирование ноутбука',
    ]);
  });

  it('row content and click', async () => {
    // AC-9: the row of brief 10.2 shows Project, Column, the P-7 Deadline and
    // the overrun Spent time / Estimate in the Overdue color; a click sets
    // `?task=<id>` (P-15).
    serve();

    renderAgenda();

    await screen.findAllByTestId('agenda-group');

    const user = userEvent.setup({ delay: null });
    const row = rowOf('Обновить презентацию для клиента');

    expect(within(row).getByText('Работа')).toBeInTheDocument();
    // The two middle dots are part of the Column text of a mobile row (brief 10.2).
    expect(within(row).getByText(/На проверке/)).toBeInTheDocument();
    expect(within(row).getByText('Вчера, 15:00')).toBeInTheDocument();

    const time = within(row).getByText('3 ч / 2 ч');

    expect(time).toBeInTheDocument();
    expect(time.style.color).toBe('var(--mj-overdue)');

    await user.click(within(row).getByRole('button', { name: 'Обновить презентацию для клиента' }));

    await waitFor(() => {
      expect(location()).toBe('/?task=102');
    });
  });

  it('done completes the task', async () => {
    // AC-10: the row ⋯ opens the menu of brief 9.4, «Готово» posts the complete
    // request and the Agenda is read again (A-14.3, no optimistic update).
    const served = serve();

    renderAgenda();

    await screen.findAllByTestId('agenda-group');

    const user = userEvent.setup({ delay: null });
    const reads = served.agendaReads;

    await user.click(
      within(rowOf('Обновить презентацию для клиента')).getByRole('button', { name: 'Действия' }),
    );
    await user.click(await screen.findByRole('menuitem', { name: 'Готово' }));

    await waitFor(() => {
      expect(served.completions).toEqual([102]);
    });
    await waitFor(() => {
      expect(served.agendaReads).toBeGreaterThan(reads);
    });
    expect(location()).toBe('/');
  });

  it('every row has the menu', async () => {
    // 069 AC-3: «Перенести срок» applies to every Agenda Task, so every row
    // shows the ⋯ (P-8, brief 9.4, 12.1 #16).
    serve();

    renderAgenda();

    const rows = await screen.findAllByTestId('agenda-row');

    expect(rows).toHaveLength(12);
    for (const row of rows) {
      expect(within(row).getByRole('button', { name: 'Действия' })).toBeInTheDocument();
    }
  });

  it('postpone without a final column', async () => {
    // 069 AC-3: a Project without a Final column has no done action, but the
    // row keeps the ⋯ with «Перенести срок» (brief 9.4, 12.1 #16).
    serve({
      agenda: agendaOf(
        [
          {
            project: repair,
            taskId: 101,
            title: 'Купить краску',
            column: 'Закупка',
            date: '2026-10-11',
            time: null,
            spent: 0,
            estimate: null,
            hasFinalColumn: false,
          },
        ],
        [],
        [],
      ),
    });

    renderAgenda();

    await screen.findAllByTestId('agenda-group');

    const user = userEvent.setup({ delay: null });

    await user.click(within(rowOf('Купить краску')).getByRole('button', { name: 'Действия' }));

    expect(await screen.findByRole('menuitem', { name: 'Перенести срок' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'Готово' })).toBeNull();
  });

  it('postpone keeps the time', async () => {
    // P-7, brief 9.15: «На завтра» from Wed 2026-10-14 sends 2026-10-15 with the
    // kept 15:00 and the row `version`; the Agenda is read again.
    const served = serve();
    const updates: { taskId: number; body: TaskPatch }[] = [];

    server.use(
      http.patch('/api/v1/tasks/:taskId', async ({ request, params }) => {
        const body = (await request.json()) as TaskPatch;
        const taskId = Number(params.taskId);
        const item = briefAgenda.overdue.find((candidate) => candidate.taskId === taskId);

        updates.push({ taskId, body });

        return item === undefined
          ? new HttpResponse(null, { status: 500 })
          : HttpResponse.json({ ...completedTaskOf(item), completedAt: null, ...body });
      }),
    );

    renderAgenda();

    await screen.findAllByTestId('agenda-group');

    const user = userEvent.setup({ delay: null });
    const reads = served.agendaReads;

    await user.click(
      within(rowOf('Обновить презентацию для клиента')).getByRole('button', { name: 'Действия' }),
    );
    (await screen.findByRole('menuitem', { name: 'Перенести срок' })).focus();
    await user.keyboard('{ArrowRight}');
    await user.click(await screen.findByRole('menuitem', { name: 'На завтра' }));

    await waitFor(() => {
      expect(updates).toEqual([
        { taskId: 102, body: { version: 3, deadlineDate: '2026-10-15', deadlineTime: '15:00' } },
      ]);
    });
    await waitFor(() => {
      expect(served.agendaReads).toBeGreaterThan(reads);
    });
  });

  it('no_final_column error', async () => {
    // AC-10: a 409 no_final_column of the write shows the errors.no_final_column
    // text of the dictionary (A-14.4).
    serve({ completeError: 'no_final_column' });

    renderAgenda();

    await screen.findAllByTestId('agenda-group');

    const user = userEvent.setup({ delay: null });

    await user.click(
      within(rowOf('Обновить презентацию для клиента')).getByRole('button', { name: 'Действия' }),
    );
    await user.click(await screen.findByRole('menuitem', { name: 'Готово' }));

    expect(await screen.findByText('В проекте нет финальной колонки')).toBeInTheDocument();
  });

  it('empty and no-projects states', async () => {
    // AC-11: three empty groups show «Ближайших сроков нет»; an Instance without
    // a Project shows the P-2 empty state and its «Создать проект» button instead.
    serve({ agenda: emptyAgenda });

    const empty = renderAgenda();

    expect(await screen.findByText('Ближайших сроков нет')).toBeInTheDocument();
    expect(screen.queryAllByTestId('agenda-group')).toHaveLength(0);

    empty.unmount();

    serve({ projectList: [] });

    renderAgenda();

    expect(await screen.findByText('Проектов пока нет')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Создать проект' })).toBeInTheDocument();
    expect(screen.queryAllByTestId('agenda-group')).toHaveLength(0);
  });
});

describe('AgendaBadge', () => {
  it('sidebar badge', async () => {
    // AC-12: the total Overdue count of the sidebar «Сроки» item is a red Badge,
    // and 0 renders nothing (P-8, brief 6.1).
    serve({ agenda: { ...emptyAgenda, overdueTotal: 3 } });

    const shown = renderPage(<Sidebar />);

    const link = await screen.findByRole('link', { name: /Сроки/ });

    await waitFor(() => {
      expect(shown.queryClient.getQueryData(getGetAgendaQueryKey())).toBeDefined();
    });

    expect(within(link).getByText('3')).toBeInTheDocument();

    shown.unmount();

    serve({ agenda: { ...emptyAgenda, overdueTotal: 0 } });

    const hidden = renderPage(<Sidebar />);

    await screen.findByRole('link', { name: 'Сроки' });
    await waitFor(() => {
      expect(hidden.queryClient.getQueryData(getGetAgendaQueryKey())).toBeDefined();
    });

    expect(within(screen.getByRole('link', { name: 'Сроки' })).queryByText(/\d/)).toBeNull();
  });
});
