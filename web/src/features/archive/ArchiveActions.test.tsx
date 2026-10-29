import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, Settings, Task } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';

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

/** The «Дом» Board of brief 7.7: «Готово» is Final with one Completed Card. */
const home = homeBoard as unknown as Board;

/** Task 106 «Заменить лампочку в коридоре»: Completed, not Archived (P-6). */
const lamp: Task = {
  id: 106,
  projectId: 1,
  projectName: 'Дом',
  projectColor: 'teal',
  columnId: 13,
  columnName: 'Готово',
  columnIsFinal: true,
  hasFinalColumn: true,
  position: 0,
  title: 'Заменить лампочку в коридоре',
  description: '',
  deadlineDate: null,
  deadlineTime: null,
  deadlineAt: null,
  estimateMinutes: 15,
  spentMinutes: 10,
  checklistTotal: 0,
  checklistDone: 0,
  attachmentCount: 0,
  timeEntryCount: 0,
  muted: false,
  completedAt: 1791792000000,
  archivedAt: null,
  version: 2,
  createdAt: 1791100800000,
  updatedAt: 1791792000000,
  tagIds: [],
  importance: null,
  effectiveImportance: 'normal',
  planDate: null,
  recurrence: null,
};

/** Task 5 «Вызвать мастера по стиральной машине»: Archived (brief 8.5 row 4). */
const washer: Task = {
  ...lamp,
  id: 5,
  title: 'Вызвать мастера по стиральной машине',
  deadlineDate: '2026-10-10',
  deadlineTime: '12:00',
  deadlineAt: 1791622800000,
  estimateMinutes: null,
  spentMinutes: 0,
  completedAt: 1791622800000,
  archivedAt: 1791792000000,
  version: 3,
};

/** A Board whose Final column holds two Completed Cards (P-13: «Архивировать 2 задачи?»). */
function boardWithTwoFinalTasks(): Board {
  return {
    ...home,
    columns: home.columns.map((column) =>
      column.id === 13 ? { ...column, taskCount: 2, archivedCount: 0 } : column,
    ),
    cards: [
      ...home.cards,
      { ...home.cards[home.cards.length - 1], id: 107, title: 'Постирать шторы', position: 1 },
    ],
  };
}

/** A Board whose Final column holds no Task at all (the disabled menu item). */
function boardWithEmptyFinalColumn(): Board {
  return {
    ...home,
    columns: home.columns.map((column) =>
      column.id === 13 ? { ...column, taskCount: 0, archivedCount: 0 } : column,
    ),
    cards: home.cards.filter((card) => card.columnId !== 13),
  };
}

/** What `serve` recorded: every write the menus and the banner send. */
interface Served {
  archives: number[];
  restores: number[];
  archiveAlls: number[];
  setTask: (task: Task) => void;
}

/**
 * serve answers the Board route, the Owner time zone and the Task of the modal;
 * `task` is the mutable Task the archive and restore handlers answer with, so the
 * modal really switches between its editable and archived modes (P-13).
 */
function serve(board: Board = home, initial: Task = lamp): Served {
  const served: Served = { archives: [], restores: [], archiveAlls: [], setTask: () => {} };
  let current = initial;

  served.setTask = (task) => {
    current = task;
  };

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    // 031: the Archive page reads its Project for the title. An unhandled
    // request is a network error to the fetcher, which starts the offline probe
    // and its recovery refetch; the page needs a real answer (see the Report).
    http.get('/api/v1/projects/1', () =>
      HttpResponse.json({
        id: 1,
        name: 'Дом',
        description: '',
        color: 'teal',
        position: 0,
        overdueCount: 1,
        createdAt: 1791100800000,
        updatedAt: 1791100800000,
      }),
    ),
    http.get(boardPath, () => HttpResponse.json(board)),
    http.get('/api/v1/tasks/:taskId', () => HttpResponse.json(current)),
    http.post('/api/v1/tasks/:taskId/archive', ({ params }) => {
      const taskId = Number(params.taskId);

      served.archives.push(taskId);
      current = { ...current, archivedAt: NOW, version: current.version + 1 };

      return HttpResponse.json(current);
    }),
    http.post('/api/v1/tasks/:taskId/restore', ({ params }) => {
      const taskId = Number(params.taskId);

      served.restores.push(taskId);
      current = { ...current, archivedAt: null, version: current.version + 1 };

      return HttpResponse.json(current);
    }),
    http.post('/api/v1/columns/:columnId/archive-all', ({ params }) => {
      served.archiveAlls.push(Number(params.columnId));

      return HttpResponse.json({ archivedCount: 1 });
    }),
  );

  return served;
}

/** The QueryClients of the rendered apps; the teardown waits for them to go idle. */
const clients: QueryClient[] = [];

/** renderApp renders one P-19 route through 003's helper and remembers its client. */
function renderApp(path: string): ReturnType<typeof renderRoute> {
  const result = renderRoute(path);

  clients.push(result.queryClient);

  return result;
}

/**
 * settle waits until no request of the test is on the wire: an invalidated Board
 * that is still loading when the test ends is reported by MSW as an unhandled
 * abort, which would fail the whole web suite.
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

/** openCardMenu opens the ⋯menu of the Card with this Title (014). */
async function openCardMenu(user: ReturnType<typeof userEvent.setup>, title: string) {
  const titleNode = screen.getByText(title, { exact: true, selector: 'span' });
  const card = titleNode.closest('[role="button"]') as HTMLElement;

  await user.click(within(card).getByRole('button', { name: 'Действия' }));
}

/** openColumnMenu opens the ⋯menu of the Column with this name (012). */
async function openColumnMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  const region = screen.getByRole('region', { name });

  await user.click(within(region).getAllByRole('button', { name: 'Действия' })[0]);
}

/** The Task modal of `?task=`; the Deadline popover would be a second dialog. */
async function taskModal(): Promise<HTMLElement> {
  const modal = (await screen.findAllByRole('dialog')).find(
    (node) => node.getAttribute('aria-modal') === 'true',
  );

  if (modal === undefined) {
    throw new Error('the Task modal is not open');
  }

  return modal;
}

beforeEach(() => {
  vi.setSystemTime(new Date(NOW));
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('ArchiveActions', () => {
  it('card menu archives completed cards only', async () => {
    // AC-12: «В архив» appears for a Completed Card and nowhere else, and the
    // click posts archiveTask (P-5, P-13).
    const served = serve();
    const user = userEvent.setup({ delay: null });

    renderApp('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Заменить лампочку в коридоре');
    await user.click(await screen.findByRole('menuitem', { name: 'В архив' }));

    await waitFor(() => {
      expect(served.archives).toEqual([106]);
    });

    // A Card that is not Completed keeps the menu without the archive item.
    await openCardMenu(user, 'Оплатить коммунальные услуги');
    expect(await screen.findByRole('menuitem', { name: 'Удалить' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'В архив' })).toBeNull();
  });

  it('archive all with confirm', async () => {
    // AC-13: the item exists for a Final column only, is disabled without a
    // Task, and its confirm names the count before anything is sent (P-13).
    const two = serve(boardWithTwoFinalTasks());
    const user = userEvent.setup({ delay: null });

    const first = renderApp('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openColumnMenu(user, 'Сделать');
    await screen.findByRole('menuitem', { name: 'Переименовать' });
    expect(screen.queryByRole('menuitem', { name: 'Архивировать все' })).toBeNull();

    await user.keyboard('{Escape}');

    await openColumnMenu(user, 'Готово');

    const item = await screen.findByRole('menuitem', { name: 'Архивировать все' });

    expect(item).toBeEnabled();

    await user.click(item);

    expect(await screen.findByText('Архивировать 2 задачи?')).toBeInTheDocument();
    expect(two.archiveAlls).toEqual([]);

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'В архив' }));

    await waitFor(() => {
      expect(two.archiveAlls).toEqual([13]);
    });

    first.unmount();

    // A Final column without a Task cannot archive anything.
    serve(boardWithEmptyFinalColumn());

    renderApp('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openColumnMenu(user, 'Готово');
    expect(await screen.findByRole('menuitem', { name: 'Архивировать все' })).toBeDisabled();
  });

  it('archived task modal is read-only', async () => {
    // AC-14: the banner, the plain-text Title, the disabled controls, no editor
    // toolbar, no «Добавить», no autosave indicator and only «Удалить» (P-13).
    serve(home, washer);

    const user = userEvent.setup({ delay: null });

    renderApp('/projects/1/archive?task=5');

    const modal = await taskModal();

    expect(await within(modal).findByText('Задача в архиве')).toBeInTheDocument();
    expect(within(modal).getByText('Вызвать мастера по стиральной машине')).toBeInTheDocument();
    expect(
      within(modal).queryByRole('button', { name: 'Вызвать мастера по стиральной машине' }),
    ).toBeNull();
    expect(within(modal).getByRole('combobox', { name: 'Колонка' })).toBeDisabled();
    expect(within(modal).getByRole('switch', { name: 'Не напоминать' })).toBeDisabled();

    // «Срок» keeps the grey Deadline and cannot open its popover (brief 8.1).
    const deadline = within(modal).getByRole('button', { name: /10 окт/ });

    expect(deadline).toBeDisabled();

    expect(document.querySelector('.mantine-RichTextEditor-toolbar')).toBeNull();
    expect(within(modal).queryByRole('button', { name: 'Добавить' })).toBeNull();
    expect(within(modal).queryByText('Сохранено')).toBeNull();

    await user.click(within(modal).getByRole('button', { name: 'Действия' }));

    expect(await screen.findByRole('menuitem', { name: 'Удалить' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'В архив' })).toBeNull();
  });

  it('restore from the banner', async () => {
    // AC-14: «Восстановить» posts restoreTask and the modal becomes editable
    // from the Task the server answers (P-13).
    const served = serve(home, washer);
    const user = userEvent.setup({ delay: null });

    renderApp('/projects/1/archive?task=5');

    const modal = await taskModal();

    await within(modal).findByText('Задача в архиве');
    await user.click(within(modal).getByRole('button', { name: 'Восстановить' }));

    await waitFor(() => {
      expect(served.restores).toEqual([5]);
    });

    await waitFor(() => {
      expect(within(modal).getByRole('combobox', { name: 'Колонка' })).toBeEnabled();
    });

    expect(within(modal).queryByText('Задача в архиве')).toBeNull();
    expect(
      within(modal).getByRole('button', { name: 'Вызвать мастера по стиральной машине' }),
    ).toBeInTheDocument();
  });

  it('modal menu never opens with a divider', async () => {
    // The task file's Menus rule: a group's divider belongs to the items that
    // are really there, so it is never the first item, never the last and never
    // doubled. After the Owner's merge 022's move item is first, then «В архив»
    // on a Completed Task, and one divider closes that group before «Удалить».
    serve(home, lamp);

    const user = userEvent.setup({ delay: null });

    renderApp('/projects/1?task=106');

    const modal = await taskModal();

    await within(modal).findByText('Сохранено');
    await user.click(within(modal).getByRole('button', { name: 'Действия' }));

    const archive = await screen.findByRole('menuitem', { name: 'В архив' });
    const move = screen.getByRole('menuitem', { name: 'Переместить в проект…' });
    const dropdown = archive.closest('[data-menu-dropdown]') as HTMLElement;
    // The dropdown also holds the initial-focus placeholder; the rows are the
    // menu items and the dividers only.
    const rows = Array.from(dropdown.children).filter(
      (child) => child.getAttribute('role') !== 'presentation',
    );
    const isItem = (row: Element) => row.hasAttribute('data-menu-item');

    expect(rows[0]).toBe(move);
    expect(rows[1]).toBe(archive);
    expect(rows[rows.length - 1]).toBe(screen.getByRole('menuitem', { name: 'Удалить' }));
    expect(rows.some((row) => !isItem(row))).toBe(true);
    expect(
      rows.every(
        (row, index) =>
          isItem(row) ||
          (index > 0 &&
            index < rows.length - 1 &&
            isItem(rows[index - 1]) &&
            isItem(rows[index + 1])),
      ),
    ).toBe(true);
  });

  it('modal menu archives a completed task', async () => {
    // AC-14: the ⋯item of a Completed Task posts archiveTask and the modal
    // switches to the archived mode of P-13.
    const served = serve(home, lamp);
    const user = userEvent.setup({ delay: null });

    renderApp('/projects/1?task=106');

    const modal = await taskModal();

    await within(modal).findByText('Сохранено');
    await user.click(within(modal).getByRole('button', { name: 'Действия' }));
    await user.click(await screen.findByRole('menuitem', { name: 'В архив' }));

    await waitFor(() => {
      expect(served.archives).toEqual([106]);
    });

    expect(await within(modal).findByText('Задача в архиве')).toBeInTheDocument();
    expect(within(modal).queryByText('Сохранено')).toBeNull();
  });
});
