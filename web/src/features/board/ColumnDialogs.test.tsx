import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import type { Board, Card, Column as ColumnModel } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

const boardPath = '/api/v1/projects/1/board';

/** One Column of the Board; «Готово» is Final (P-3). */
function column(
  id: number,
  name: string,
  position: number,
  taskCount: number,
  archivedCount = 0,
  isFinal = false,
): ColumnModel {
  return {
    id,
    projectId: 1,
    name,
    isFinal,
    position,
    taskCount,
    archivedCount,
    isPool: false,
    finalKind: isFinal ? 'completion' : null,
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

const project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal' as const,
  position: 0,
  overdueCount: 0,
  createdAt: 1,
  updatedAt: 1,
};

/** The «Дом» Board of brief 7.7: «Сделать» holds 4 Tasks, «Готово» one more. */
const homeBoard: Board = {
  project,
  columns: [
    column(11, 'Сделать', 0, 4),
    column(12, 'В работе', 1, 1),
    column(13, 'Готово', 2, 1, 1, true),
  ],
  cards: [
    card(101, 11, 0, 'Оплатить коммунальные услуги'),
    card(105, 12, 0, 'Починить кран на кухне'),
    card(106, 13, 0, 'Заменить лампочку в коридоре'),
  ],
};

/** A Board whose Columns hold no Task at all: both changes apply at once. */
const emptyBoard: Board = {
  project,
  columns: [column(21, 'Сделать', 0, 0), column(22, 'Готово', 1, 0, 0, true)],
  cards: [],
};

/** Open the ⋯ menu of one Column by its name; the Card ⋯ buttons come after it. */
async function openMenu(user: ReturnType<typeof userEvent.setup>, name: string) {
  const region = screen.getByRole('region', { name });

  await user.click(within(region).getAllByRole('button', { name: 'Действия' })[0]);
}

afterEach(() => {
  notifications.clean();
});

describe('ColumnDialogs', () => {
  it('final flag change', async () => {
    const user = userEvent.setup();
    const patched: { columnId: string; body: { isFinal?: boolean } }[] = [];

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.patch('/api/v1/columns/:columnId', async ({ request, params }) => {
        const body = (await request.json()) as { isFinal?: boolean };
        const columnId = String(params.columnId);

        patched.push({ columnId, body });

        return HttpResponse.json({
          ...(homeBoard.columns.find((item) => String(item.id) === columnId) as ColumnModel),
          isFinal: body.isFinal ?? false,
        });
      }),
    );

    const page = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // «Готово» holds 1 Task and 1 Archived Task: the dialog counts both.
    await openMenu(user, 'Готово');
    await user.click(await screen.findByRole('menuitemcheckbox', { name: 'Финальная колонка' }));

    const dialog = await screen.findByRole('dialog');

    expect(within(dialog).getByText('Финальная колонка')).toBeInTheDocument();
    expect(
      within(dialog).getByText(
        '2 задачи перестанут быть выполненными, из них 1 вернётся из архива',
      ),
    ).toBeInTheDocument();
    expect(patched).toEqual([]);

    await user.click(within(dialog).getByRole('button', { name: 'Подтвердить' }));

    await waitFor(() => {
      expect(patched).toEqual([{ columnId: '13', body: { isFinal: false } }]);
    });

    page.unmount();

    // A Column without Tasks changes at once, with no dialog (P-6).
    server.use(http.get(boardPath, () => HttpResponse.json(emptyBoard)));

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitemcheckbox', { name: 'Финальная колонка' }));

    expect(screen.queryByRole('dialog')).toBeNull();

    await waitFor(() => {
      expect(patched[1]).toEqual({ columnId: '21', body: { isFinal: true } });
    });
  });

  it('delete column', async () => {
    const user = userEvent.setup();
    const deleted: { columnId: string; target: string | null }[] = [];

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.delete('/api/v1/columns/:columnId', ({ request, params }) => {
        deleted.push({
          columnId: String(params.columnId),
          target: new URL(request.url).searchParams.get('targetColumnId'),
        });

        return new HttpResponse(null, { status: 204 });
      }),
    );

    const page = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // «Сделать» holds Tasks, so the dialog asks for their new Column (P-3).
    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));

    const dialog = await screen.findByRole('dialog');

    expect(within(dialog).getByText('Удалить колонку?')).toBeInTheDocument();
    expect(within(dialog).getByText('Перенести 4 задачи в:')).toBeInTheDocument();

    // The first other Column of the Board is the default target.
    const select = within(dialog).getByRole('combobox', { name: 'Перенести 4 задачи в:' });

    expect(select).toHaveValue('В работе');
    expect(deleted).toEqual([]);

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(deleted).toEqual([{ columnId: '11', target: '12' }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    page.unmount();

    // An empty Column is deleted at once, with no dialog (P-3).
    server.use(http.get(boardPath, () => HttpResponse.json(emptyBoard)));

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openMenu(user, 'Сделать');
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));

    expect(screen.queryByRole('dialog')).toBeNull();

    await waitFor(() => {
      expect(deleted[1]).toEqual({ columnId: '21', target: null });
    });
  });
});
