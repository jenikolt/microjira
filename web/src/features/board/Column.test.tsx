import type { DragEndEvent } from '@dnd-kit/core';
import { notifications } from '@mantine/notifications';
import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import type { Board, Card, Column as ColumnModel, MoveColumnRequest } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import { useColumnDrag } from './BoardCanvas';
import classes from './board.module.css';
import { useColumnMutations } from './useColumnMutations';

const boardPath = '/api/v1/projects/1/board';

/** One Column of the Board; «Готово» is the Final one (P-3). */
function column(id: number, name: string, position: number, taskCount: number): ColumnModel {
  return {
    id,
    projectId: 1,
    name,
    isFinal: false,
    position,
    taskCount,
    archivedCount: 0,
    isPool: false,
    finalKind: null,
  };
}

/** One Card of the Board; 012 shows only its Title (brief 7.3). */
function card(id: number, columnId: number, position: number, title: string): Card {
  return {
    id,
    projectId: 1,
    columnId,
    position,
    title,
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
    completedAt: null,
    version: 1,
    tagIds: [],
    effectiveImportance: 'normal',
    planDate: null,
    hasRecurrence: false,
  };
}

/** The «Дом» Board of brief 7.7. */
const homeBoard: Board = {
  project: {
    id: 1,
    name: 'Дом',
    description: '',
    color: 'teal',
    position: 0,
    overdueCount: 0,
    createdAt: 1,
    updatedAt: 1,
  },
  columns: [
    column(11, 'Сделать', 0, 4),
    column(12, 'В работе', 1, 1),
    { ...column(13, 'Готово', 2, 1), isFinal: true, finalKind: 'completion', archivedCount: 1 },
  ],
  cards: [
    card(101, 11, 0, 'Оплатить коммунальные услуги'),
    card(102, 11, 1, 'Купить продукты на неделю'),
    card(105, 12, 0, 'Починить кран на кухне'),
    card(106, 13, 0, 'Заменить лампочку в коридоре'),
  ],
};

const nameTaken = {
  type: 'about:blank',
  title: 'Conflict',
  status: 409,
  code: 'name_taken',
};

const anchorLost = {
  type: 'about:blank',
  title: 'Conflict',
  status: 409,
  code: 'anchor_not_found',
};

/** Open the ⋯ menu of one Column by its name; the Card ⋯ buttons come after it. */
async function openMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  const region = screen.getByRole('region', { name });

  await user.click(within(region).getAllByRole('button', { name: 'Действия' })[0]);
}

/** The Column ids of the cached Board, in the order the canvas draws them. */
function columnIds(board: Board | undefined): number[] {
  return (board?.columns ?? []).map((item) => item.id);
}

/**
 * headerNames answers the visible header text of every Column, in canvas order:
 * the node the Owner reads, not the `aria-label` of the region.
 */
function headerNames(): string[] {
  return Array.from(document.querySelectorAll(`.${classes.columnName}`)).map(
    (node) => node.textContent ?? '',
  );
}

/** The visible header text of the one Column the region of `name` holds. */
function headerName(name: string): string | null {
  const region = screen.queryByRole('region', { name });

  return region?.querySelector(`.${classes.columnName}`)?.textContent ?? null;
}

afterEach(() => {
  notifications.clean();
});

describe('Column', () => {
  it('menu items and disabled states', async () => {
    const user = userEvent.setup();

    server.use(http.get(boardPath, () => HttpResponse.json(homeBoard)));

    const page = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // Every Column header has the ⋯ of brief 9.2 (D2): three Columns plus the
    // four Card ⋯ of 014 plus the Project ⋯ of the page header.
    for (const region of screen.getAllByRole('region')) {
      expect(within(region).getAllByRole('button', { name: 'Действия' })[0]).toBeInTheDocument();
    }
    expect(screen.getAllByRole('button', { name: 'Действия' })).toHaveLength(8);

    await openMenu(user, 'Сделать');

    expect(await screen.findByRole('menuitem', { name: 'Сдвинуть влево' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть вправо' })).toBeEnabled();
    expect(screen.getByRole('menuitemcheckbox', { name: 'Финальная колонка' })).toHaveAttribute(
      'aria-checked',
      'false',
    );

    await user.keyboard('{Escape}');

    // «Готово» is Final, so the check is on and the right move is off.
    await openMenu(user, 'Готово');

    expect(
      await screen.findByRole('menuitemcheckbox', { name: 'Финальная колонка' }),
    ).toHaveAttribute('aria-checked', 'true');
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть вправо' })).toBeDisabled();

    await user.keyboard('{Escape}');

    page.unmount();

    // «Удалить» is disabled on the only Column of a Project (P-3).
    server.use(
      http.get('/api/v1/projects/2/board', () =>
        HttpResponse.json({
          ...homeBoard,
          project: { ...homeBoard.project, id: 2 },
          columns: [column(21, 'Сделать', 0, 0)],
          cards: [],
        }),
      ),
    );

    renderRoute('/projects/2');

    await screen.findByRole('heading', { level: 1 });
    await openMenu(user, 'Сделать');

    expect(await screen.findByRole('menuitem', { name: 'Удалить' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть влево' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'Сдвинуть вправо' })).toBeDisabled();
  });

  it('inline rename', async () => {
    const user = userEvent.setup();
    const patched: { columnId: string; body: unknown }[] = [];
    // The Board the handler answers with, so a rename really reaches the screen.
    let served: Board = homeBoard;

    server.use(
      http.get(boardPath, () => HttpResponse.json(served)),
      http.patch('/api/v1/columns/:columnId', async ({ request, params }) => {
        const body = (await request.json()) as { name: string };
        const columnId = Number(params.columnId);

        patched.push({ columnId: String(columnId), body });

        if (body.name === 'В работе') {
          return HttpResponse.json(nameTaken, { status: 409 });
        }

        served = {
          ...served,
          columns: served.columns.map((item) =>
            item.id === columnId ? { ...item, name: body.name } : item,
          ),
        };

        return HttpResponse.json(served.columns.find((item) => item.id === columnId));
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    expect(headerName('Сделать')).toBe('Сделать');

    // «Переименовать» puts the name into an input (brief 7.2).
    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));

    const input = screen.getByLabelText('Переименовать');

    expect(input).toHaveValue('Сделать');

    // Enter with an empty value does nothing.
    await user.clear(input);
    await user.keyboard('{Enter}');

    expect(patched).toEqual([]);
    expect(screen.getByLabelText('Переименовать')).toBeInTheDocument();

    // A new name is sent with its space and reaches the header text.
    await user.type(screen.getByLabelText('Переименовать'), 'На проверке');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(patched).toEqual([{ columnId: '11', body: { name: 'На проверке' } }]);
    });
    await waitFor(() => {
      expect(headerName('На проверке')).toBe('На проверке');
    });

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(headerNames()).toEqual(['На проверке', 'В работе', 'Готово']);

    // An unchanged name leaves the input without a request.
    await openMenu(user, 'На проверке');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));
    await user.keyboard('{Enter}');

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(patched).toHaveLength(1);
    expect(headerName('На проверке')).toBe('На проверке');

    // Esc restores the stored name; it never leaves the typed one on the screen.
    await openMenu(user, 'На проверке');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));
    await user.type(screen.getByLabelText('Переименовать'), 'X');
    await user.keyboard('{Escape}');

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(headerName('На проверке')).toBe('На проверке');
    expect(headerNames()).toEqual(['На проверке', 'В работе', 'Готово']);
    expect(patched).toHaveLength(1);

    // A used name stays in the input under its error (D4, brief 7.2).
    await openMenu(user, 'На проверке');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));
    await user.clear(screen.getByLabelText('Переименовать'));
    await user.type(screen.getByLabelText('Переименовать'), 'В работе');
    await user.keyboard('{Enter}');

    expect(await screen.findByText('Колонка с таким названием уже есть')).toBeInTheDocument();
    expect(screen.getByLabelText('Переименовать')).toHaveValue('В работе');
    expect(patched).toEqual([
      { columnId: '11', body: { name: 'На проверке' } },
      { columnId: '11', body: { name: 'В работе' } },
    ]);

    // The Column keeps its stored name, and the failed input closes on Esc.
    await user.keyboard('{Escape}');

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(headerName('На проверке')).toBe('На проверке');
  });

  it('sends the drop of a column drag', async () => {
    const moves: { columnId: string; body: MoveColumnRequest }[] = [];

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.post('/api/v1/columns/:columnId/move', async ({ request, params }) => {
        moves.push({
          columnId: String(params.columnId),
          body: (await request.json()) as MoveColumnRequest,
        });

        return HttpResponse.json(homeBoard.columns);
      }),
    );

    const { queryClient } = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The very handler `BoardCanvas` hands to `onDragEnd` of the Board
    // `DndContext` (D10): a drop of «Сделать» on «В работе».
    const { result } = renderHook(() => useColumnDrag(homeBoard), {
      wrapper: ({ children }) => (
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      ),
    });

    await act(async () => {
      result.current({
        active: { id: 'column-11' },
        over: { id: 'column-12' },
      } as unknown as DragEndEvent);
    });

    await waitFor(() => {
      expect(moves).toEqual([{ columnId: '11', body: { placement: 'after', afterColumnId: 12 } }]);
    });

    // A drop that changes nothing sends nothing (010's `computeMove`).
    await act(async () => {
      result.current({
        active: { id: 'column-11' },
        over: { id: 'column-11' },
      } as unknown as DragEndEvent);
    });

    expect(moves).toHaveLength(1);
  });

  it('move left and right', async () => {
    const user = userEvent.setup();
    const moves: { columnId: string; body: MoveColumnRequest }[] = [];

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.post('/api/v1/columns/:columnId/move', async ({ request, params }) => {
        const body = (await request.json()) as MoveColumnRequest;
        const columnId = String(params.columnId);

        moves.push({ columnId, body });

        // The server answers every Column in the new order (011).
        const moved = homeBoard.columns.find((item) => String(item.id) === columnId) as ColumnModel;
        const rest = homeBoard.columns.filter((item) => String(item.id) !== columnId);
        const order =
          body.placement === 'after'
            ? rest.flatMap((item) => (item.id === body.afterColumnId ? [item, moved] : [item]))
            : body.placement === 'start'
              ? [moved, ...rest]
              : [...rest, moved];

        return HttpResponse.json(order.map((item, index) => ({ ...item, position: index })));
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // «Сдвинуть вправо» on «Сделать» puts it after «В работе».
    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Сдвинуть вправо' }));

    await waitFor(() => {
      expect(moves).toEqual([{ columnId: '11', body: { placement: 'after', afterColumnId: 12 } }]);
    });

    // «Сдвинуть влево» on «В работе» takes the first place.
    await openMenu(user, 'В работе');
    await user.click(await screen.findByRole('menuitem', { name: 'Сдвинуть влево' }));

    await waitFor(() => {
      expect(moves[1]).toEqual({ columnId: '12', body: { placement: 'start' } });
    });
  });

  it('rolls back a failed drag move', async () => {
    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.post('/api/v1/columns/:columnId/move', async () => {
        await new Promise((resolve) => setTimeout(resolve, 50));

        return HttpResponse.json(anchorLost, { status: 409 });
      }),
    );

    const { queryClient } = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The header is the sortable activator of the Board `DndContext` (D10): the
    // drag path of `onDragEnd` sends the same request this test rolls back.
    const header = within(screen.getByRole('region', { name: 'Сделать' }))
      .getAllByRole('button', { name: 'Действия' })[0]
      .closest('[aria-roledescription="sortable"]');

    expect(header).not.toBeNull();
    expect(header).toHaveAttribute('aria-roledescription', 'sortable');

    // The instructions node of dnd-kit; its wording is not our copy (ru.ts).
    const instructions = document.getElementById(header?.getAttribute('aria-describedby') ?? '');

    expect(instructions).not.toBeNull();
    expect(instructions?.textContent?.trim()).not.toBe('');

    const { result } = renderHook(() => useColumnMutations(1), {
      wrapper: ({ children }) => (
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      ),
    });

    await act(async () => {
      // The drop of a drag: «Сделать» lands after «В работе» (D10, A-14.8).
      result.current.moveColumnOptimistic(11, { placement: 'after', afterColumnId: 12 });
    });

    // The cache holds the new order while the request runs (A-14.3).
    expect(columnIds(queryClient.getQueryData<Board>(getGetBoardQueryKey(1)))).toEqual([
      12, 11, 13,
    ]);

    // The 409 restores the order it found and shows the P-5 message (D4).
    expect(await screen.findByText('Не удалось переместить задачу')).toBeInTheDocument();

    await waitFor(() => {
      expect(columnIds(queryClient.getQueryData<Board>(getGetBoardQueryKey(1)))).toEqual([
        11, 12, 13,
      ]);
    });
    await waitFor(() => {
      expect(headerNames()).toEqual(['Сделать', 'В работе', 'Готово']);
    });
  });
});

/**
 * seed.md "Pool columns (phase C1)": «Сделать» of «Дом» is the Pool column;
 * «Готово» stays the Final one. The Pool flag is optional until the contract
 * close, so every Column carries it here as the server sends it.
 */
const poolHome: Board = {
  ...homeBoard,
  columns: homeBoard.columns.map((item) => ({ ...item, isPool: item.name === 'Сделать' })),
};

/** seed.md «Работа»: «Бэклог» is the Pool column, «Готово» and «Отменено» are Final. */
const poolWork: Board = {
  project: { ...homeBoard.project, id: 2, name: 'Работа', color: 'blue', position: 1 },
  columns: [
    { ...column(21, 'Бэклог', 0, 2), projectId: 2, isPool: true },
    { ...column(22, 'Сделать', 1, 2), projectId: 2, isPool: false },
    { ...column(23, 'В работе', 2, 1), projectId: 2, isPool: false },
    { ...column(24, 'На проверке', 3, 1), projectId: 2, isPool: false },
    {
      ...column(25, 'Готово', 4, 1),
      projectId: 2,
      isFinal: true,
      isPool: false,
      finalKind: 'completion',
    },
    {
      ...column(26, 'Отменено', 5, 1),
      projectId: 2,
      isFinal: true,
      isPool: false,
      finalKind: 'cancellation',
    },
  ],
  cards: [],
};

describe('Pool column', () => {
  it('shows the pool icon with its tooltip on the pool column only', async () => {
    const user = userEvent.setup();

    server.use(
      http.get(boardPath, () => HttpResponse.json(poolHome)),
      http.get('/api/v1/projects/2/board', () => HttpResponse.json(poolWork)),
    );

    const page = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // AC-2: the `inbox` icon of P-3 on «Сделать» of «Дом» and on no other Column.
    const withIcon = screen
      .getAllByRole('region')
      .filter((region) => region.querySelector(`.${classes.poolIcon} svg.lucide-inbox`) !== null)
      .map((region) => region.getAttribute('aria-label'));

    expect(withIcon).toEqual(['Сделать']);

    const icon = screen
      .getByRole('region', { name: 'Сделать' })
      .querySelector(`.${classes.poolIcon} svg`);

    await user.hover(icon as Element);

    expect(await screen.findByRole('tooltip')).toHaveTextContent(
      'Задачи из этой колонки предлагаются для плана',
    );

    // «Бэклог» of «Работа» is the other Pool column of the seed.
    await act(async () => {
      await page.router.navigate('/projects/2');
    });
    await waitFor(() => {
      expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Работа');
    });

    const workIcons = screen
      .getAllByRole('region')
      .filter((region) => region.querySelector(`.${classes.poolIcon}`) !== null)
      .map((region) => region.getAttribute('aria-label'));

    expect(workIcons).toEqual(['Бэклог']);
  });

  it('menu pool item', async () => {
    const user = userEvent.setup();
    const patches: { columnId: number; body: unknown }[] = [];

    server.use(
      http.get(boardPath, () => HttpResponse.json(poolHome)),
      http.patch('/api/v1/columns/:columnId', async ({ request, params }) => {
        const body = await request.json();
        const columnId = Number(params.columnId);

        patches.push({ columnId, body });

        return HttpResponse.json({
          ...poolHome.columns.find((item) => item.id === columnId),
          isPool: true,
        });
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // AC-3: the Pool column is never Final, so «Финальная колонка» is off there.
    await openMenu(user, 'Сделать');

    expect(
      await screen.findByRole('menuitemcheckbox', { name: 'Финальная колонка' }),
    ).toBeDisabled();
    expect(screen.getByRole('menuitemcheckbox', { name: 'Пул для плана' })).toHaveAttribute(
      'aria-checked',
      'true',
    );
    await user.keyboard('{Escape}');

    // A Final column is never the Pool column.
    await openMenu(user, 'Готово');

    expect(await screen.findByRole('menuitemcheckbox', { name: 'Пул для плана' })).toBeDisabled();
    await user.keyboard('{Escape}');

    // P-3: a check moves the flag at once, without a dialog; the server moves
    // it off the other Column, so the request carries only the flag.
    await openMenu(user, 'В работе');

    const pool = await screen.findByRole('menuitemcheckbox', { name: 'Пул для плана' });

    expect(pool).toHaveAttribute('aria-checked', 'false');
    expect(screen.getByRole('menuitemcheckbox', { name: 'Финальная колонка' })).toBeEnabled();

    await user.click(pool);

    await waitFor(() => {
      expect(patches).toEqual([{ columnId: 12, body: { isPool: true } }]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

/**
 * seed.md "Columns": «Готово» of «Работа» is a Final column of the kind
 * completion, «Отменено» of the kind cancellation; every other Column is not
 * Final and carries `null`.
 */
const kindWork: Board = {
  ...poolWork,
  columns: poolWork.columns.map((item) => ({
    ...item,
    finalKind: item.isFinal ? (item.name === 'Отменено' ? 'cancellation' : 'completion') : null,
  })),
};

describe('Final column kind', () => {
  it('menu kind items', async () => {
    const user = userEvent.setup();
    const patches: { columnId: number; body: unknown }[] = [];

    server.use(
      http.get('/api/v1/projects/2/board', () => HttpResponse.json(kindWork)),
      http.patch('/api/v1/columns/:columnId', async ({ request, params }) => {
        const body = await request.json();
        const columnId = Number(params.columnId);

        patches.push({ columnId, body });

        return HttpResponse.json({
          ...kindWork.columns.find((item) => item.id === columnId),
          finalKind: 'completion',
        });
      }),
    );

    renderRoute('/projects/2');

    await screen.findByRole('heading', { level: 1 });

    // AC-2: a Column that is not Final shows no kind item.
    await openMenu(user, 'Сделать');

    expect(
      await screen.findByRole('menuitemcheckbox', { name: 'Финальная колонка' }),
    ).toBeVisible();
    expect(screen.queryByRole('menuitemradio')).toBeNull();
    await user.keyboard('{Escape}');

    // AC-2: «Отменено» of «Работа» is of the kind cancellation, checked.
    await openMenu(user, 'Отменено');

    const cancellation = await screen.findByRole('menuitemradio', { name: 'Отменено' });
    const completion = screen.getByRole('menuitemradio', { name: 'Выполнено' });

    expect(cancellation).toHaveAttribute('aria-checked', 'true');
    expect(completion).toHaveAttribute('aria-checked', 'false');

    // P-6: a change applies at once, without a dialog.
    await user.click(completion);

    await waitFor(() => {
      expect(patches).toEqual([{ columnId: 26, body: { finalKind: 'completion' } }]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
