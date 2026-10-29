import { notifications } from '@mantine/notifications';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import type {
  Board,
  Card,
  ColumnCreate,
  Column as ColumnModel,
  MoveColumnRequest,
  MoveTaskRequest,
  Settings,
  Task,
  TaskCreate,
} from '../../api/gen/model';
import { AppLayout } from '../../components/AppShell/AppLayout';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import { mockViewport } from '../../test/viewport';
import { OwnerTimeZoneProvider } from '../settings/ownerTimeZone';
import { BoardPage } from './BoardPage';
import classes from './board.module.css';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';
const columnsPath = '/api/v1/projects/1/columns';
const moveColumnPath = '/api/v1/columns/:columnId/move';
const tasksPath = '/api/v1/tasks';

/** The Owner time zone of the Board frames (brief 7.7). */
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

/** The «Дом» Board of brief 7.7 with its four Cards in «Сделать». */
const home = homeBoard as unknown as Board;

/** The route under test: the app shell with the Board inside the zone provider. */
const routes = [
  {
    element: <AppLayout />,
    children: [
      {
        path: '/projects/:projectId',
        element: (
          <OwnerTimeZoneProvider>
            <BoardPage />
          </OwnerTimeZoneProvider>
        ),
      },
    ],
  },
];

/**
 * serveBoard answers the settings and the Board the handler of the test returns.
 * `board` answers the current Board, so a test that changes it changes the
 * answer; `null` stands for a Board that is gone (404, P-19).
 */
function serveBoard(board: () => Board | null = () => home): void {
  // MSW answers from the first matching handler, so a test that varies the
  // Board replaces the default one of `beforeEach` instead of stacking on it.
  server.resetHandlers();
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => {
      const current = board();

      if (current === null) {
        return HttpResponse.json(
          { type: 'about:blank', title: 'Gone', status: 404, code: 'not_found' },
          { status: 404 },
        );
      }

      return HttpResponse.json(current);
    }),
  );
}

/** One Column built from a Column of the fixture, for a Board with 20 of them. */
function columnLike(source: ColumnModel, id: number, name: string, position: number): ColumnModel {
  return { ...source, id, name, position, taskCount: 0, archivedCount: 0 };
}

/** A Board of 20 Columns, for the `board.column.add` limit of P-3. */
function twentyColumns(): Board {
  const [first, ...rest] = home.columns;
  const extra = Array.from({ length: 17 }, (_, index) =>
    columnLike(first, 200 + index, `Колонка ${index + 4}`, index + 3),
  );

  return { ...home, columns: [first, ...rest, ...extra] };
}

/** A Board that has lost these Columns, with their Cards (AC-5). */
function withoutColumns(columnIds: number[]): Board {
  const gone = new Set(columnIds);

  return {
    ...home,
    columns: home.columns.filter((column) => !gone.has(column.id)),
    cards: home.cards.filter((card) => !gone.has(card.columnId)),
  };
}

/** tabs lists the Column tab row of brief 7.6 in Board order. */
function tabs(): string[] {
  return screen.getAllByRole('tab').map((tab) => tab.textContent ?? '');
}

/** selectedTab answers the tab the Board shows. */
function selectedTab(): string {
  return screen.getByRole('tab', { selected: true }).textContent ?? '';
}

/** openColumnMenu opens the ⋯ «Действия» of the shown Column's header (brief 7.6). */
async function openColumnMenu(user: ReturnType<typeof userEvent.setup>, columnName: string) {
  const region = screen.getByRole('region', { name: columnName });
  // Every Card ⋯ is «Действия» too, so the header one is found by its box.
  const header = region.querySelector(`.${classes.columnHeader}`) as HTMLElement;

  await user.click(within(header).getByRole('button', { name: 'Действия' }));
}

/** openCardMenu opens the ⋯ «Действия» of the Card with this Title (brief 9.3). */
async function openCardMenu(user: ReturnType<typeof userEvent.setup>, title: string) {
  const titleNode = screen.getByText(title, { exact: true, selector: 'span' });
  const card = titleNode.closest('[role="button"]') as HTMLElement;

  await user.click(within(card).getByRole('button', { name: 'Действия' }));
}

/**
 * The Column count of the mobile Column header. brief 7.6 puts the count on the
 * tab only, so this reads the hidden `columnCount` node and answers '' when the
 * header has none — which is what AC-2 asserts.
 */
function headerCount(columnName: string): string {
  const region = screen.getByRole('region', { name: columnName });

  return region.querySelector(`.${classes.columnCount}`)?.textContent ?? '';
}

/**
 * inlineColumnItems lists the Column items of the card ⋯ menu that sit in the
 * dropdown of «Переместить», in the drawn order (brief 9.3). Both layouts carry
 * the Columns — the desktop one inside its own sub-dropdown — so the helper
 * walks down from the `Menu.Label` the inline list of the touch layout follows.
 */
function inlineColumnItems(): string[] {
  const label = Array.from(document.querySelectorAll<HTMLElement>('.mantine-Menu-label')).find(
    (node) => node.textContent === 'Переместить',
  );
  const after = label?.nextElementSibling;

  if (after === undefined || after === null) {
    return [];
  }

  const items: string[] = [];

  // The inline list of brief 9.3: the `Menu.Item`s straight after the label
  // that carry a name only — «Выше» and the items below it have an icon.
  for (let node: Element | null = after; node !== null; node = node.nextElementSibling) {
    if (!node.hasAttribute('data-menu-item')) {
      break;
    }

    if (node.querySelector('.mantine-Menu-itemSection') !== null) {
      break;
    }

    items.push(node.textContent ?? '');
  }

  return items;
}

/** addColumnButton answers the «+ Колонка» item of the mobile tab row, if any. */
function addColumnButton(): HTMLElement | null {
  const item = document.querySelector(`.${classes.mobileTabAdd}`);

  return item instanceof HTMLElement ? item : null;
}

afterEach(() => {
  notifications.clean();
  vi.useRealTimers();
});

describe('MobileBoard', () => {
  beforeEach(() => {
    vi.setSystemTime(NOW);
    mockViewport('mobile');
    serveBoard();
  });

  it('shows one column with scrollable tabs', async () => {
    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // AC-1: the three tabs of brief 7.6 in Board order, then «+ Колонка».
    expect(tabs()).toEqual(['Сделать4', 'В работе1', 'Готово1']);

    // The Final icon of «Готово» is the only one (P-3, brief 7.2).
    const [make, doing, done] = screen.getAllByRole('tab');

    expect(make.querySelector('[aria-hidden="true"]')).toBeNull();
    expect(doing.querySelector('[aria-hidden="true"]')).toBeNull();
    expect(done.querySelector('[aria-hidden="true"]')).not.toBeNull();

    // brief 7.6 runs the name and the count together in the drawing; the
    // accessible name separates them, so a screen reader does not say
    // «Сделать4» (P-19).
    expect(make).toHaveAccessibleName('Сделать 4');
    expect(done).toHaveAccessibleName('Готово 1');

    // The add-Column item sits next to the tab list, never inside it (brief
    // 7.6): a non-tab element inside `role="tablist"` breaks the tab pattern.
    const tablist = screen.getByRole('tablist');

    expect(tablist.textContent).toBe('Сделать4В работе1Готово1');
    expect(screen.getByRole('button', { name: 'Колонка' })).toBeInTheDocument();

    // «Сделать» is shown (brief 7.6), with its four Cards and its quick add.
    expect(selectedTab()).toBe('Сделать4');
    const region = screen.getByRole('region', { name: 'Сделать' });

    for (const title of [
      'Оплатить коммунальные услуги',
      'Купить продукты на неделю',
      'Записаться к стоматологу',
      'Разобрать балкон',
    ]) {
      expect(within(region).getByText(title)).toBeInTheDocument();
    }
    expect(within(region).getByRole('button', { name: 'Добавить задачу' })).toBeInTheDocument();

    // No ghost column and no second Column: one Column at a time (P-19).
    expect(screen.queryByText('Починить кран на кухне')).toBeNull();
    expect(screen.getAllByRole('region')).toHaveLength(1);
  });

  it('shows the pool icon on the tab of the pool column', async () => {
    // seed.md "Pool columns (phase C1)": «Сделать» of «Дом» is the Pool column.
    serveBoard(() => ({
      ...home,
      columns: home.columns.map((item) => ({ ...item, isPool: item.name === 'Сделать' })),
    }));
    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // AC-2: the `inbox` icon of brief 7.6 on «Сделать 4» only; it is
    // `aria-hidden`, so the accessible name stays the name and the count.
    const [make, doing, done] = screen.getAllByRole('tab');

    expect(make).toHaveAccessibleName('Сделать 4');
    expect(make.querySelector('svg.lucide-inbox[aria-hidden="true"]')).not.toBeNull();
    expect(doing.querySelector('svg.lucide-inbox')).toBeNull();
    expect(done.querySelector('svg.lucide-inbox')).toBeNull();
    expect(done.querySelector('svg.lucide-circle-check')).not.toBeNull();
  });

  it('switches the shown column', async () => {
    const user = userEvent.setup({ delay: null });

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    await user.click(screen.getByRole('tab', { name: 'В работе 1' }));

    // AC-2: only the one Card of «В работе», under its 36 px header row.
    expect(selectedTab()).toBe('В работе1');
    const region = screen.getByRole('region', { name: 'В работе' });

    expect(within(region).getByText('Починить кран на кухне')).toBeInTheDocument();
    expect(within(region).queryByText('Оплатить коммунальные услуги')).toBeNull();

    // The header carries the 012 ⋯ menu and no count (it lives on the tab).
    const header = region.querySelector(`.${classes.columnHeader}`) as HTMLElement;

    expect(within(header).getByRole('button', { name: 'Действия' })).toBeInTheDocument();
    expect(headerCount('В работе')).toBe('');

    await openColumnMenu(user, 'В работе');
    expect(await screen.findByRole('menuitem', { name: 'Переименовать' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть влево' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть вправо' })).toBeInTheDocument();
  });

  it('quick add uses the shown column', async () => {
    const user = userEvent.setup({ delay: null });
    const created: TaskCreate[] = [];

    server.use(
      http.post(tasksPath, async ({ request }) => {
        const body = (await request.json()) as TaskCreate;
        created.push(body);

        return HttpResponse.json(
          { id: 999, projectId: 1, columnId: body.columnId, title: body.title } as Task,
          { status: 201 },
        );
      }),
    );

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    await user.click(screen.getByRole('tab', { name: 'В работе 1' }));

    const region = screen.getByRole('region', { name: 'В работе' });
    await user.click(within(region).getByRole('button', { name: 'Добавить задачу' }));
    await user.type(screen.getByPlaceholderText('Название'), 'Позвонить сантехнику{Enter}');

    // AC-3: the Task goes to the shown Column (P-4): 12 is «В работе».
    await waitFor(() => {
      expect(created).toEqual([{ projectId: 1, columnId: 12, title: 'Позвонить сантехнику' }]);
    });
  });

  it('adds a column from the tab row', async () => {
    const user = userEvent.setup({ delay: null });
    const created: ColumnCreate[] = [];
    let answer: 'created' | 'taken' = 'created';
    let sent = 0;

    server.use(
      http.post(columnsPath, async ({ request }) => {
        const body = (await request.json()) as ColumnCreate;
        created.push(body);
        sent += 1;

        if (answer === 'taken') {
          return HttpResponse.json(
            { type: 'about:blank', title: 'Conflict', status: 409, code: 'name_taken' },
            { status: 409 },
          );
        }

        return HttpResponse.json(
          {
            id: 14,
            projectId: 1,
            name: body.name,
            isFinal: false,
            position: 3,
            taskCount: 0,
            archivedCount: 0,
            isPool: false,
            finalKind: null,
          } satisfies ColumnModel,
          { status: 201 },
        );
      }),
      http.get(boardPath, () =>
        HttpResponse.json(
          answer === 'created' && sent > 0
            ? {
                ...home,
                columns: [
                  ...home.columns,
                  columnLike(home.columns[0], 14, created[0]?.name ?? 'Идеи', 3),
                ],
              }
            : home,
        ),
      ),
    );

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    // AC-4: Enter in the tab input sends `{name}` and selects the new tab.
    await user.click(screen.getByRole('button', { name: 'Колонка' }));

    const input = screen.getByPlaceholderText('Название');

    await user.type(input, 'Идеи');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(created).toEqual([{ name: 'Идеи' }]);
    });
    expect(await screen.findByRole('tab', { name: 'Идеи 0' })).toBeInTheDocument();
    expect(selectedTab()).toBe('Идеи0');
    expect(screen.getByRole('region', { name: 'Идеи' })).toBeInTheDocument();

    // AC-4: a 409 keeps the input open with its text and shows the D4 error.
    answer = 'taken';
    await user.click(screen.getByRole('button', { name: 'Колонка' }));
    const refused = screen.getByPlaceholderText('Название');

    await user.type(refused, 'Сделать');
    await user.keyboard('{Enter}');

    expect(await screen.findByText('Колонка с таким названием уже есть')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Сделать');

    // AC-4: Esc closes the input without a request.
    const before = created.length;

    await user.keyboard('{Escape}');

    expect(screen.queryByPlaceholderText('Название')).toBeNull();
    expect(screen.getByRole('button', { name: 'Колонка' })).toBeInTheDocument();
    expect(created).toHaveLength(before);
  });

  it('hides the column tab at 20 columns', async () => {
    serveBoard(twentyColumns);

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    // P-3: the 20-Column limit hides «+ Колонка», the tabs stay.
    const tablist = screen.getByRole('tablist');

    expect(tablist.children).toHaveLength(20);
    expect(addColumnButton()).toBeNull();
  });

  it('selection survives moves and deletes', async () => {
    const user = userEvent.setup({ delay: null });
    const moved: MoveColumnRequest[] = [];
    let board: Board = home;

    // `serveBoard` reads the current Board on every request, so the answers of
    // this test follow the variable as the test changes it.
    serveBoard(() => board);
    server.use(
      http.post(moveColumnPath, async ({ request, params }) => {
        const body = (await request.json()) as MoveColumnRequest;
        const id = Number(params.columnId);

        moved.push(body);
        board = movedBoard(board, id, body);

        // The API contract of `moveColumn`: all Columns of the Project by
        // Position after the move, not the Column that was moved.
        return HttpResponse.json(board.columns);
      }),
    );

    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // A tap selects «Сделать», which is already the first Column (brief 7.6).
    await user.click(screen.getByRole('tab', { name: 'Сделать 4' }));
    expect(selectedTab()).toBe('Сделать4');

    // AC-5: «Сделать» stays the shown Column after «Сдвинуть вправо».
    await openColumnMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Сдвинуть вправо' }));

    await waitFor(() => {
      expect(moved).toEqual([{ placement: 'after', afterColumnId: 12 }]);
    });
    await waitFor(() => {
      expect(tabs()).toEqual(['В работе1', 'Сделать4', 'Готово1']);
    });
    expect(selectedTab()).toBe('Сделать4');
    expect(screen.getByRole('region', { name: 'Сделать' })).toBeInTheDocument();
  });

  it('falls back to the first column when the shown one is gone', async () => {
    const user = userEvent.setup({ delay: null });
    // The Columns the Board has lost, as the answers of a delete add up.
    const gone: number[] = [];

    serveBoard(() => withoutColumns(gone));

    const rendered = renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // «В работе» is shown after a tap, «Готово» after a second one.
    await user.click(screen.getByRole('tab', { name: 'В работе 1' }));
    expect(selectedTab()).toBe('В работе1');

    await user.click(screen.getByRole('tab', { name: 'Готово 1' }));
    expect(selectedTab()).toBe('Готово1');

    // AC-5: the shown Column disappears from the Board data — the first one
    // shows instead (a deleted Column, brief 7.6).
    gone.push(13);
    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: getGetBoardQueryKey(1) });
    });

    await waitFor(() => {
      expect(tabs()).toEqual(['Сделать4', 'В работе1']);
    });
    expect(selectedTab()).toBe('Сделать4');
    expect(screen.getByRole('region', { name: 'Сделать' })).toBeInTheDocument();

    // The shown Column itself goes away: the first of what is left shows.
    gone.push(11);
    await act(async () => {
      await rendered.queryClient.refetchQueries({ queryKey: getGetBoardQueryKey(1) });
    });

    await waitFor(() => {
      expect(tabs()).toEqual(['В работе1']);
    });
    expect(selectedTab()).toBe('В работе1');
  });

  it('tabs show filtered counts', async () => {
    renderRoute('/projects/1?due=overdue', { routes });

    await screen.findByRole('heading', { level: 1 });

    // AC-6 with frame 23: «1 из 4», «0 из 1», «0 из 1» (P-3, P-12).
    expect(tabs()).toEqual(['Сделать1 из 4', 'В работе0 из 1', 'Готово0 из 1']);

    const region = screen.getByRole('region', { name: 'Сделать' });

    expect(within(region).getByText('Оплатить коммунальные услуги')).toBeInTheDocument();
    expect(within(region).queryByText('Купить продукты на неделю')).toBeNull();
    expect(within(region).getByRole('button', { name: 'Добавить задачу' })).toBeInTheDocument();

    // brief 7.6: the drag & drop hint never shows on mobile.
    expect(screen.queryByText('Сбросьте фильтр, чтобы перетаскивать задачи')).toBeNull();
  });

  it('card menu lists columns inline on touch layouts', async () => {
    const user = userEvent.setup({ delay: null });
    const moves: MoveTaskRequest[] = [];

    server.use(
      http.post('/api/v1/tasks/:taskId/move', async ({ request }) => {
        const body = (await request.json()) as MoveTaskRequest;

        moves.push(body);

        return HttpResponse.json(home.cards.find((card) => card.id === 102) as Card);
      }),
    );

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    // AC-7: below 48em the ⋯ of a Card lists the Columns inline (brief 9.3):
    // a plain label in the dropdown, not a `Menu.Sub` trigger.
    await openCardMenu(user, 'Купить продукты на неделю');

    expect(inlineColumnItems()).toEqual(['Сделать', 'В работе', 'Готово']);
    expect(screen.queryByRole('menuitem', { name: 'Переместить' })).toBeNull();

    const items = [
      screen.getByRole('menuitem', { name: 'Сделать' }),
      screen.getByRole('menuitem', { name: 'В работе' }),
      screen.getByRole('menuitem', { name: 'Готово' }),
    ];

    // The Card's own Column is disabled (P-5).
    expect(items[0]).toHaveAttribute('data-disabled');
    expect(items[1]).not.toHaveAttribute('data-disabled');

    await user.click(items[2]);

    await waitFor(() => {
      expect(moves).toEqual([{ columnId: 13, placement: 'end' }]);
    });
  });

  it('card menu keeps the sub-menu on a hovering desktop', async () => {
    const user = userEvent.setup({ delay: null });
    // A viewport that is 48em up and can hover: only the min-width query matches.
    mockViewport('desktop');

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Купить продукты на неделю');

    // brief 9.3: the desktop menu keeps `Menu.Sub`; the Columns are in its own
    // closed dropdown, so none of them follows the label directly.
    expect(screen.getByRole('menuitem', { name: 'Переместить' })).toHaveAttribute(
      'data-sub-menu-item',
    );
    expect(inlineColumnItems()).toEqual([]);
    // The dropdown of the sub-menu is closed, so its items are inaccessible.
    expect(screen.queryByRole('menuitem', { name: 'Готово' })).toBeNull();
  });

  it('card menu lists columns inline on a tablet', async () => {
    const user = userEvent.setup({ delay: null });
    // Above 48em but `(hover: none)`: a touch layout of brief 9.3.
    mockMatchMedia((query) => query.includes('min-width') || query.includes('hover: none'));

    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Купить продукты на неделю');

    expect(inlineColumnItems()).toEqual(['Сделать', 'В работе', 'Готово']);
    expect(screen.queryByRole('menuitem', { name: 'Переместить' })).toBeNull();
  });
});

/** movedBoard writes one Column move into the Board the way the server writes it. */
function movedBoard(board: Board, columnId: number, request: MoveColumnRequest): Board {
  const moved = board.columns.find((column) => column.id === columnId);

  if (moved === undefined) {
    return board;
  }

  const rest = board.columns.filter((column) => column.id !== columnId);
  const anchor = rest.findIndex((column) => column.id === request.afterColumnId);

  if (anchor === -1) {
    return board;
  }

  const order = [...rest];

  order.splice(anchor + 1, 0, moved);

  return {
    ...board,
    columns: order.map((column, position) => ({ ...column, position })),
    cards: order.flatMap((column) => board.cards.filter((card) => card.columnId === column.id)),
  };
}
