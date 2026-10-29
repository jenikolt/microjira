import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type {
  Board,
  Column,
  MoveTaskToProjectRequest,
  Problem,
  Project,
  Settings,
  Task,
} from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute, renderWithProviders } from '../../test/render';
import { MoveToProjectDialog } from './MoveToProjectDialog';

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

/** One Project of the sidebar (P-2), in the seed order. */
function project(id: number, name: string, position: number, color: Project['color']): Project {
  return {
    id,
    name,
    description: '',
    color,
    position,
    overdueCount: 0,
    createdAt: 1,
    updatedAt: 1,
  };
}

/** One Column of a Board (P-3). */
function column(
  id: number,
  projectId: number,
  name: string,
  position: number,
  isFinal = false,
  isPool = false,
): Column {
  return {
    id,
    projectId,
    name,
    isFinal,
    position,
    taskCount: 0,
    archivedCount: 0,
    isPool,
    finalKind: isFinal ? (name === 'Отменено' ? 'cancellation' : 'completion') : null,
  };
}

const home = project(1, 'Дом', 0, 'teal');
const work = project(2, 'Работа', 1, 'blue');
const repair = project(3, 'Ремонт', 2, 'orange');

/** The three Projects of seed.md, in sidebar order. */
const projects: Project[] = [home, work, repair];

/** The six Columns of «Работа» (seed.md); «Готово» is the first Final column. */
const workColumns: Column[] = [
  column(21, 2, 'Бэклог', 0, false, true),
  column(22, 2, 'Сделать', 1),
  column(23, 2, 'В работе', 2),
  column(24, 2, 'На проверке', 3),
  column(25, 2, 'Готово', 4, true),
  column(26, 2, 'Отменено', 5, true),
];

/** The three Columns of «Дом» (seed.md); «Сделать» is the first one. */
const homeColumns: Column[] = [
  column(11, 1, 'Сделать', 0, false, true),
  column(12, 1, 'В работе', 1),
  column(13, 1, 'Готово', 2, true),
];

/** Task 204 «Написать ТЗ на лендинг» of seed.md, in «Работа» / «Сделать». */
const landing: Task = {
  id: 204,
  projectId: 2,
  projectName: 'Работа',
  projectColor: 'blue',
  columnId: 22,
  columnName: 'Сделать',
  columnIsFinal: false,
  hasFinalColumn: true,
  position: 1,
  title: 'Написать ТЗ на лендинг',
  description: '',
  deadlineDate: '2026-10-15',
  deadlineTime: '10:00',
  deadlineAt: 1792098000000,
  estimateMinutes: 180,
  spentMinutes: 45,
  checklistTotal: 0,
  checklistDone: 0,
  attachmentCount: 2,
  timeEntryCount: 1,
  muted: false,
  completedAt: null,
  archivedAt: null,
  version: 1,
  createdAt: 1791100800000,
  updatedAt: 1791100800000,
  tagIds: [],
  importance: null,
  effectiveImportance: 'normal',
  planDate: null,
  recurrence: null,
};

/** Task 204 made Archived (P-13), the state P-14 hides the item in. */
const archivedTask: Task = {
  ...landing,
  columnId: 25,
  columnName: 'Готово',
  columnIsFinal: true,
  position: 0,
  completedAt: 1791792000000,
  archivedAt: 1791878400000,
};

/** The Board of one Project with the Cards a menu test needs. */
function boardOf(item: Project, columns: Column[], tasks: Task[]): Board {
  return {
    project: item,
    columns,
    cards: tasks.map((task) => ({
      id: task.id,
      projectId: task.projectId,
      columnId: task.columnId,
      position: task.position,
      title: task.title,
      deadlineDate: task.deadlineDate,
      deadlineTime: task.deadlineTime,
      deadlineAt: task.deadlineAt,
      estimateMinutes: task.estimateMinutes,
      spentMinutes: task.spentMinutes,
      checklistTotal: task.checklistTotal,
      checklistDone: task.checklistDone,
      attachmentCount: task.attachmentCount,
      timeEntryCount: task.timeEntryCount,
      muted: task.muted,
      completedAt: task.completedAt,
      version: task.version,
      tagIds: task.tagIds,
      effectiveImportance: task.effectiveImportance,
      planDate: task.planDate,
      hasRecurrence: task.recurrence !== null,
    })),
  };
}

/** The RFC 9457 body of the 409 `task_archived` (A-7). */
const archivedProblem: Problem = {
  type: 'about:blank',
  title: 'Conflict',
  status: 409,
  code: 'task_archived',
};

/** What `serve` tells the test: the request bodies the dialog sent. */
interface Served {
  sent: MoveTaskToProjectRequest[];
}

/** serveMove answers the Projects, the Boards of the dialog and the move itself. */
function serveMove(overrides: { move?: () => Response; projects?: Project[] } = {}): Served {
  const sent: MoveTaskToProjectRequest[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/projects', () => HttpResponse.json(overrides.projects ?? projects)),
    http.get('/api/v1/projects/1/board', () => HttpResponse.json(boardOf(home, homeColumns, []))),
    http.get('/api/v1/projects/2/board', () =>
      HttpResponse.json(boardOf(work, workColumns, [landing])),
    ),
    http.get('/api/v1/projects/3/board', () =>
      HttpResponse.json(boardOf(repair, [column(31, 3, 'Идеи', 0)], [])),
    ),
    http.get('/api/v1/tasks/204', () => HttpResponse.json(landing)),
    http.post('/api/v1/tasks/:taskId/move-to-project', async ({ request }) => {
      sent.push((await request.json()) as MoveTaskToProjectRequest);

      if (overrides.move !== undefined) {
        return overrides.move();
      }

      return HttpResponse.json({ ...landing, projectId: 1, projectName: 'Дом', columnId: 11 });
    }),
  );

  return { sent };
}

/** A `Response` of one Problem with its status. */
function problemResponse(problem: Problem, status: number): Response {
  return HttpResponse.json(problem, { status }) as unknown as Response;
}

/** renderDialog mounts the dialog alone, the way a menu owner mounts it (9.9). */
function renderDialog(props: Partial<Parameters<typeof MoveToProjectDialog>[0]> = {}) {
  const onClose = vi.fn();
  const onMoved = vi.fn();

  const view = renderWithProviders(
    <MoveToProjectDialog
      taskId={204}
      projectId={2}
      completed={false}
      onClose={onClose}
      onMoved={onMoved}
      {...props}
    />,
  );

  return { ...view, onClose, onMoved };
}

afterEach(() => {
  notifications.clean();
});

beforeEach(() => {
  // The Task modal of P-15 is the desktop one in every test of this file
  // (brief 8.1/8.3); the dialog itself is the same at both sizes.
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

describe('MoveToProjectDialog', () => {
  it('defaults to the first other project and its first column', async () => {
    const user = userEvent.setup({ delay: null });

    serveMove();

    renderDialog();

    const dialog = await screen.findByRole('dialog');

    // AC-8 and frame 58: the title, «Проект» «Дом» and «Колонка» «Сделать».
    expect(within(dialog).getByText('Переместить в проект')).toBeInTheDocument();

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toHaveValue('Дом');
    });

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Сделать');
    });

    // «Работа» itself is never a choice (P-14).
    await user.click(within(dialog).getByRole('combobox', { name: 'Проект' }));

    expect(await screen.findByRole('option', { name: 'Ремонт' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'Работа' })).toBeNull();

    // The footer of brief 9.9.
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeEnabled();
    expect(within(dialog).getByRole('button', { name: 'Переместить' })).toBeEnabled();
  });

  it('completed task defaults to the first final column', async () => {
    const user = userEvent.setup({ delay: null });

    serveMove();

    // The dialog of a Completed Task of «Дом»: the first other Project is
    // «Работа», whose first Final column is «Готово» (P-14, P-16.4).
    renderDialog({ projectId: 1, completed: true });

    const dialog = await screen.findByRole('dialog');

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Готово');
    });

    // Another Project resets «Колонка» to the default of that Project.
    await user.click(within(dialog).getByRole('combobox', { name: 'Проект' }));
    await user.click(await screen.findByRole('option', { name: 'Ремонт' }));

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Идеи');
    });

    // A Project without a Final column keeps the first Column for a Completed
    // Task: «Дом» has «Готово», «Ремонт» here has none.
    await user.click(within(dialog).getByRole('combobox', { name: 'Проект' }));
    await user.click(await screen.findByRole('option', { name: 'Работа' }));

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Готово');
    });
  });

  it('submits and closes', async () => {
    const user = userEvent.setup({ delay: null });
    const { sent } = serveMove();
    const { onClose, onMoved } = renderDialog();

    const dialog = await screen.findByRole('dialog');

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Сделать');
    });

    await user.click(within(dialog).getByRole('button', { name: 'Переместить' }));

    // The body of P-14: the Project and the Column of the frame, both as ids.
    await waitFor(() => {
      expect(sent).toEqual([{ projectId: 1, columnId: 11 }]);
    });

    expect(onClose).toHaveBeenCalledTimes(1);
    expect(onMoved).toHaveBeenCalledWith(expect.objectContaining({ id: 204, projectId: 1 }));
  });

  it('error keeps the dialog open', async () => {
    const user = userEvent.setup({ delay: null });

    serveMove({ move: () => problemResponse(archivedProblem, 409) });

    const { onClose, onMoved } = renderDialog();

    const dialog = await screen.findByRole('dialog');

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Сделать');
    });

    await user.click(within(dialog).getByRole('button', { name: 'Переместить' }));

    // The 006 message for the code (D4): the dialog stays open.
    expect(await screen.findByText('Задача в архиве')).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
    expect(onMoved).not.toHaveBeenCalled();
    expect(screen.getByRole('dialog')).toBeInTheDocument();

    // «Отмена» closes it.
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));

    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('menu entries', async () => {
    const user = userEvent.setup({ delay: null });

    serveMove();

    const view = renderRoute('/projects/2');

    await waitFor(() => {
      expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Работа');
    });

    // The Card ⋯ menu of brief 9.3: the item of P-14, enabled, after «Ниже»;
    // the Card has a Deadline, so «Перенести срок» of P-7 follows «Открыть» (069),
    // then «В план…» of P-24 (072).
    await openCardMenu(user, 'Написать ТЗ на лендинг');

    const menuItems = await screen.findAllByRole('menuitem');

    expect(menuItems.map((node) => node.textContent)).toEqual([
      'Открыть',
      'Перенести срок',
      'В план…',
      'Переместить',
      'Выше',
      'Ниже',
      'Переместить в проект…',
      'Удалить',
    ]);

    const item = screen.getByRole('menuitem', { name: 'Переместить в проект…' });

    expect(item).toBeEnabled();

    await user.click(item);

    const dialog = await screen.findByRole('dialog');

    expect(within(dialog).getByText('Переместить в проект')).toBeInTheDocument();
    expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toHaveValue('Дом');

    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));

    // One Project only: the item is off (brief 9.1).
    server.use(http.get('/api/v1/projects', () => HttpResponse.json([work])));
    await view.queryClient.refetchQueries();

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    await openCardMenu(user, 'Написать ТЗ на лендинг');

    expect(await screen.findByRole('menuitem', { name: 'Переместить в проект…' })).toBeDisabled();
  });

  it('task modal menu hides the item for an archived task', async () => {
    const user = userEvent.setup({ delay: null });

    serveMove();

    const view = renderRoute('/projects/2?task=204');

    await waitFor(() => {
      expect(view.router.state.location.search).toBe('?task=204');
    });

    // The Task modal of P-15 over the Board; it is the only dialog of the page.
    const taskModal = await screen.findByRole('dialog');

    // P-14: the item of the Task modal ⋯ menu is there for a live Task.
    await openTaskMenu(user, taskModal);

    await user.keyboard('{Escape}');

    // An Archived Task cannot be moved, so the item is not rendered at all.
    server.use(http.get('/api/v1/tasks/204', () => HttpResponse.json(archivedTask)));
    await view.queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(204) });

    // The header of the open modal shows the Completed state of the answer, so
    // the render below really is the Archived Task.
    await waitFor(() => {
      expect(within(taskModal).getByText('Выполнена')).toBeInTheDocument();
    });

    await openTaskMenu(user, taskModal);

    expect(screen.queryByRole('menuitem', { name: 'Переместить в проект…' })).toBeNull();
    expect(screen.getByRole('menuitem', { name: 'Удалить' })).toBeInTheDocument();
  });
});

/** openTaskMenu opens the ⋯ menu of the Task modal header (brief 8.1). */
async function openTaskMenu(user: ReturnType<typeof userEvent.setup>, modal: HTMLElement) {
  await user.click(within(modal).getByRole('button', { name: 'Действия' }));
}

/** openCardMenu opens the ⋯ menu of the Card with this Title. */
async function openCardMenu(user: ReturnType<typeof userEvent.setup>, title: string) {
  const titleNode = screen.getByText(title, { exact: true, selector: 'span' });
  const card = titleNode.closest('[role="button"]') as HTMLElement;

  await user.click(within(card).getByRole('button', { name: 'Действия' }));
}
