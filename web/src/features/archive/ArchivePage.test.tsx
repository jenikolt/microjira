import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ArchivedTask, ArchivePage as ArchivePageModel, Project } from '../../api/gen/model';
import { DESKTOP_QUERY } from '../../lib/useIsDesktop';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = new Date('2026-10-14T08:00:00Z');

/** The archived «Вызвать мастера по стиральной машине» of brief 10.3. */
const washer: ArchivedTask = {
  id: 5,
  title: 'Вызвать мастера по стиральной машине',
  // Sat 10 Oct 2026, 15:00 Europe/Moscow: the P-7 date is «10 окт.».
  completedAt: Date.parse('2026-10-10T12:00:00Z'),
  archivedAt: Date.parse('2026-10-12T09:00:00Z'),
  spentMinutes: 0,
  timeEntryCount: 0,
  attachmentCount: 0,
};

/** The second row of the first page; it holds Time entries and an Attachment. */
const curtains: ArchivedTask = {
  id: 6,
  title: 'Постирать шторы',
  completedAt: Date.parse('2026-10-11T12:00:00Z'),
  archivedAt: Date.parse('2026-10-12T08:00:00Z'),
  spentMinutes: 90,
  timeEntryCount: 2,
  attachmentCount: 1,
};

/** The Project of the Archive; the Owner time zone is Europe/Moscow (P-7). */
const home: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 0,
  createdAt: NOW.getTime(),
  updatedAt: NOW.getTime(),
};

const settings = {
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

/**
 * restoredTask is the full Task `restoreTask` answers with (P-13): a Task of
 * `home`, back on its Board. The answer carries `projectId`, which the archive
 * action uses to invalidate the views of the Project.
 */
const restoredTask = {
  id: washer.id,
  projectId: home.id,
  projectName: home.name,
  projectColor: home.color,
  columnId: 13,
  columnName: 'Готово',
  columnIsFinal: true,
  hasFinalColumn: true,
  position: 1,
  title: washer.title,
  description: '',
  deadlineDate: null,
  deadlineTime: null,
  deadlineAt: null,
  estimateMinutes: null,
  spentMinutes: 0,
  checklistTotal: 0,
  checklistDone: 0,
  attachmentCount: 0,
  timeEntryCount: 0,
  muted: false,
  completedAt: washer.completedAt,
  archivedAt: null,
  version: 2,
  createdAt: NOW.getTime(),
  updatedAt: NOW.getTime(),
};

/** What the handlers recorded: every list query and every write. */
interface Served {
  queries: URLSearchParams[];
  restores: number[];
  deletes: number[];
}

interface ServeOptions {
  /** The whole Archive: the handler pages it with the `cursor` of the request. */
  items?: ArchivedTask[];
  /** The page size the handler applies; 50 is the page size of P-13. */
  pageSize?: number;
}

/**
 * serve answers the Project, the settings and the Archive of `/projects/1/archive`;
 * the Archive handler pages its items the way listArchive does (P-13): the
 * `cursor` is the id of the last row of the previous page.
 */
function serve({ items = [washer], pageSize = 50 }: ServeOptions = {}): Served {
  const served: Served = { queries: [], restores: [], deletes: [] };

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/projects/1', () => HttpResponse.json(home)),
    http.get('/api/v1/projects/:projectId/archive', ({ request }) => {
      const query = new URL(request.url).searchParams;

      served.queries.push(query);

      const start = query.get('cursor') === null ? 0 : Number(query.get('cursor'));
      const page = items.slice(start, start + pageSize);
      const end = start + page.length;
      const answer: ArchivePageModel = {
        items: page,
        nextCursor: end < items.length ? String(end) : null,
      };

      return HttpResponse.json(answer);
    }),
    http.post('/api/v1/tasks/:taskId/restore', ({ params }) => {
      served.restores.push(Number(params.taskId));

      return HttpResponse.json({ ...restoredTask, id: Number(params.taskId) });
    }),
    http.delete('/api/v1/tasks/:taskId', ({ params }) => {
      served.deletes.push(Number(params.taskId));

      return new HttpResponse(null, { status: 204 });
    }),
  );

  return served;
}

/** The header title of the page, as the shell draws it. */
function title(): string {
  return screen.getByRole('heading', { level: 1 }).textContent ?? '';
}

/** The one Archive Table row of a Title; the tests render the desktop layout. */
function rowOf(titleText: string): HTMLElement {
  const row = screen.getByText(titleText).closest('tr');

  if (row === null) {
    throw new Error(`no Archive Table row holds the title ${titleText}`);
  }

  return row as HTMLElement;
}

beforeEach(() => {
  vi.setSystemTime(NOW);
  // The desktop layout of brief 10.3: the Table with its two row buttons. The
  // mobile row has its own test below (D9, Card.test.tsx does the same).
  mockMatchMedia((query) => query === DESKTOP_QUERY);
});

afterEach(() => {
  vi.useRealTimers();
  notifications.clean();
});

describe('ArchivePage', () => {
  it('lists archived tasks with date and spent time', async () => {
    // AC-8: the title «Дом / Архив», the Project a link to its Board, and the
    // seed row «Вызвать мастера по стиральной машине» · «10 окт.» · «—».
    serve();

    renderRoute('/projects/1/archive');

    expect(await screen.findByText('Вызвать мастера по стиральной машине')).toBeInTheDocument();
    expect(title()).toBe('Дом / Архив');

    const link = screen.getByRole('link', { name: 'Дом' });

    expect(link).toHaveAttribute('href', '/projects/1');
    expect(
      within(rowOf('Вызвать мастера по стиральной машине')).getByText('10 окт.'),
    ).toBeInTheDocument();
    expect(
      within(rowOf('Вызвать мастера по стиральной машине')).getByText('—'),
    ).toBeInTheDocument();
    expect(screen.getByText('Название')).toBeInTheDocument();
    expect(screen.getByText('Выполнена')).toBeInTheDocument();
    expect(screen.getByText('Затрачено')).toBeInTheDocument();
  });

  it('formats spent time of a row with time entries', async () => {
    serve({ items: [washer, curtains] });

    renderRoute('/projects/1/archive');

    await screen.findByText('Постирать шторы');

    const row = within(rowOf('Постирать шторы'));

    expect(row.getByText('1 ч 30 мин')).toBeInTheDocument();
    expect(row.getByText('11 окт.')).toBeInTheDocument();
  });

  it('show more loads the next page', async () => {
    // AC-9: a first page with a `nextCursor` shows «Показать ещё», the click
    // appends the second page, and the button is gone on the last page.
    const items = [washer, curtains, { ...curtains, id: 7, title: 'Заменить лампочку в коридоре' }];
    const served = serve({ items, pageSize: 2 });
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1/archive');

    expect(await screen.findByText('Постирать шторы')).toBeInTheDocument();
    expect(screen.queryByText('Заменить лампочку в коридоре')).toBeNull();

    await user.click(screen.getByRole('button', { name: 'Показать ещё' }));

    expect(await screen.findByText('Заменить лампочку в коридоре')).toBeInTheDocument();
    expect(screen.getByText('Вызвать мастера по стиральной машине')).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Показать ещё' })).toBeNull();
    });

    expect(served.queries.map((query) => query.get('cursor'))).toEqual([null, '2']);
  });

  it('search sends the trimmed q after 300 ms', async () => {
    // AC-9: « кран » reaches the server as `q=кран`, once, and never with its
    // spaces (P-13: the client trims).
    const served = serve({ items: [{ ...washer, title: 'Починить кран на кухне' }] });
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1/archive');

    await screen.findByText('Починить кран на кухне');

    const field = screen.getByRole('textbox', { name: 'Поиск' });

    await user.type(field, ' кран ');

    await waitFor(() => {
      expect(served.queries.some((query) => query.get('q') === 'кран')).toBe(true);
    });

    expect(served.queries.every((query) => query.get('q') !== ' кран ')).toBe(true);
    expect(served.queries.filter((query) => query.get('q') !== null)).toHaveLength(1);
  });

  it('restore and delete', async () => {
    // AC-10: «Восстановить» posts restoreTask and refetches the list; «Удалить»
    // asks the P-4 question and sends DELETE only after the confirm.
    const served = serve({ items: [washer, curtains] });
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1/archive');

    await screen.findByText('Постирать шторы');

    const row = within(rowOf('Постирать шторы'));

    await user.click(row.getByRole('button', { name: 'Восстановить' }));

    await waitFor(() => {
      expect(served.restores).toEqual([6]);
    });

    // The list is refetched after the restore (A-14.3).
    await waitFor(() => {
      expect(served.queries.length).toBeGreaterThan(1);
    });

    await user.click(row.getByRole('button', { name: 'Удалить' }));

    expect(await screen.findByText('Удалить задачу?')).toBeInTheDocument();
    expect(
      screen.getByText('Записи времени (2) и вложения (1) тоже будут удалены.'),
    ).toBeInTheDocument();

    // Nothing is sent before the confirm of P-4.
    expect(served.deletes).toEqual([]);

    const dialog = within(await screen.findByRole('dialog'));

    await user.click(dialog.getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(served.deletes).toEqual([6]);
    });
  });

  it('row click opens the task modal', async () => {
    // AC-10: a click on the row and Enter on its Title button both set
    // `?task=<id>` (P-15), which the Task modal host reads.
    serve();
    const user = userEvent.setup({ delay: null });

    const { router } = renderRoute('/projects/1/archive');

    await screen.findByText('Вызвать мастера по стиральной машине');

    await user.click(rowOf('Вызвать мастера по стиральной машине'));

    await waitFor(() => {
      expect(router.state.location.search).toBe('?task=5');
    });

    router.navigate('/projects/1/archive');
    await waitFor(() => {
      expect(router.state.location.search).toBe('');
    });

    const titleButton = screen.getByRole('button', {
      name: 'Вызвать мастера по стиральной машине',
    });

    titleButton.focus();
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(router.state.location.search).toBe('?task=5');
    });
  });

  it('empty states', async () => {
    // AC-11: no row at all shows «В архиве пусто»; a search without a match
    // shows «Ничего не найдено» (the P-12 string reused).
    serve({ items: [] });
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1/archive');

    expect(await screen.findByText('В архиве пусто')).toBeInTheDocument();

    await user.type(screen.getByRole('textbox', { name: 'Поиск' }), 'кран');

    expect(await screen.findByText('Ничего не найдено')).toBeInTheDocument();
    expect(screen.queryByText('В архиве пусто')).toBeNull();
  });

  it('mobile row holds both actions in its menu', async () => {
    // Brief 10.3, frame 60 M: below 48em a row is two lines with one ⋯ whose
    // menu holds «Восстановить» and «Удалить» (D2: «Действия»).
    mockMatchMedia();
    serve();
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1/archive');

    await screen.findByText('Вызвать мастера по стиральной машине');

    expect(screen.queryByRole('table')).toBeNull();

    await user.click(screen.getByRole('button', { name: 'Действия' }));

    const menu = await screen.findByRole('menu');

    expect(within(menu).getByRole('menuitem', { name: 'Восстановить' })).toBeInTheDocument();

    await user.click(within(menu).getByRole('menuitem', { name: 'Удалить' }));

    expect(await screen.findByText('Удалить задачу?')).toBeInTheDocument();
  });
});
