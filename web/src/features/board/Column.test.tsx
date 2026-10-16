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
import { useColumnMutations } from './useColumnMutations';

const boardPath = '/api/v1/projects/1/board';

/** One Column of the Board; «Готово» is the Final one (P-3). */
function column(id: number, name: string, position: number, taskCount: number): ColumnModel {
  return { id, projectId: 1, name, isFinal: false, position, taskCount, archivedCount: 0 };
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
    { ...column(13, 'Готово', 2, 1), isFinal: true, archivedCount: 1 },
  ],
  cards: [
    card(101, 11, 0, 'Оплатить коммунальные услуги'),
    card(102, 11, 1, 'Купить продукты на неделю'),
    card(105, 12, 0, 'Починить кран на кухне'),
    card(106, 13, 0, 'Заменить лампочку в коридоре'),
  ],
};

const anchorLost = {
  type: 'about:blank',
  title: 'Conflict',
  status: 409,
  code: 'anchor_not_found',
};

/** A Column patch answer: the same Column with the new name. */
function renamed(columnId: number, name: string): ColumnModel {
  const source = homeBoard.columns.find((item) => item.id === columnId) as ColumnModel;

  return { ...source, name };
}

/** Open the ⋯ menu of one Column by its name. */
async function openMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  const region = screen.getByRole('region', { name });

  await user.click(within(region).getByRole('button', { name: 'Действия' }));
}

/** The Column ids of the cached Board, in the order the canvas draws them. */
function columnIds(board: Board | undefined): number[] {
  return (board?.columns ?? []).map((item) => item.id);
}

/** The Column names of the Board as the canvas draws them. */
function columnNames(): string[] {
  return screen.queryAllByRole('region').map((region) => region.getAttribute('aria-label') ?? '');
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
    // Project ⋯ of the page header.
    for (const region of screen.getAllByRole('region')) {
      expect(within(region).getByRole('button', { name: 'Действия' })).toBeInTheDocument();
    }
    expect(screen.getAllByRole('button', { name: 'Действия' })).toHaveLength(4);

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

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.patch('/api/v1/columns/:columnId', async ({ request, params }) => {
        const body = (await request.json()) as { name: string };
        const columnId = String(params.columnId);

        patched.push({ columnId, body });

        if (body.name === 'В работе') {
          return HttpResponse.json(
            { type: 'about:blank', title: 'Conflict', status: 409, code: 'name_taken' },
            { status: 409 },
          );
        }

        return HttpResponse.json(renamed(Number(columnId), body.name));
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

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

    // A new name is sent with its space and closes the input.
    await user.type(screen.getByLabelText('Переименовать'), 'На проверке');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(patched).toEqual([{ columnId: '11', body: { name: 'На проверке' } }]);
    });
    await waitFor(() => {
      expect(screen.queryByLabelText('Переименовать')).toBeNull();
    });
    expect(columnNames()).toContain('Сделать');

    // An unchanged name leaves the input without a request.
    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));
    await user.keyboard('{Enter}');

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(patched).toHaveLength(1);

    // Esc restores the name; a blur on an empty value does the same.
    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Переименовать' }));
    await user.type(screen.getByLabelText('Переименовать'), 'X');
    await user.keyboard('{Escape}');

    expect(screen.queryByLabelText('Переименовать')).toBeNull();
    expect(columnNames()).toContain('Сделать');
    expect(patched).toHaveLength(1);

    // A used name stays in the input under its error (D4, brief 7.2).
    await openMenu(user, 'Сделать');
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

    // The Column keeps its stored name and the input stays open.
    expect(columnNames()).toContain('Сделать');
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
      expect(columnNames()).toEqual(['Сделать', 'В работе', 'Готово']);
    });
  });
});
