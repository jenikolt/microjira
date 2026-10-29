import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, MoveTaskRequest, Settings, TaskPatch } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import { applyMove } from './moveCard';

const boardPath = '/api/v1/projects/1/board';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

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

const home = homeBoard as unknown as Board;

const anchorLost = {
  type: 'about:blank',
  title: 'Conflict',
  status: 409,
  code: 'anchor_not_found',
};

/** One sent move: the Task id and the body of `moveTask` (API contract). */
interface SentMove {
  taskId: string;
  body: MoveTaskRequest;
}

/** serve answers the settings and the Board of a test; `board` lets a test vary it. */
function serve(board: () => Board, moves?: SentMove[]) {
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(board())),
    http.post('/api/v1/tasks/:taskId/move', async ({ request, params }) => {
      const body = (await request.json()) as MoveTaskRequest;
      const taskId = Number(params.taskId);

      moves?.push({ taskId: String(taskId), body });

      return HttpResponse.json(board().cards.find((card) => card.id === taskId));
    }),
  );
}

/** openCardMenu opens the ⋯ menu of the Card with this Title. */
async function openCardMenu(user: ReturnType<typeof userEvent.setup>, title: string) {
  const titleNode = screen.getByText(title, { exact: true, selector: 'span' });
  const card = titleNode.closest('[role="button"]') as HTMLElement;

  await user.click(within(card).getByRole('button', { name: 'Действия' }));
}

/** openMoveSubMenu opens the «Переместить» sub-menu of the open Card menu. */
async function openMoveSubMenu(user: ReturnType<typeof userEvent.setup>) {
  const item = await screen.findByRole('menuitem', { name: 'Переместить' });

  item.focus();
  await user.keyboard('{ArrowRight}');
}

/** columnCards lists the Card Titles of one Column, in the drawn order. */
function columnCards(name: string): string[] {
  const region = screen.getByRole('region', { name });

  return Array.from(region.querySelectorAll('span')).map((node) => node.textContent ?? '');
}

afterEach(() => {
  notifications.clean();
});

describe('CardMenu', () => {
  it('move to another column', async () => {
    const user = userEvent.setup({ delay: null });
    const moves: SentMove[] = [];
    // The Board the handler answers with, so the move really reaches the screen.
    let served = home;
    // The answer of the move waits until the test has seen the optimistic Board.
    let release = () => {};
    const pending = new Promise<void>((resolve) => {
      release = resolve;
    });

    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settings)),
      http.get(boardPath, () => HttpResponse.json(served)),
      http.post('/api/v1/tasks/:taskId/move', async ({ request, params }) => {
        const body = (await request.json()) as MoveTaskRequest;
        const taskId = Number(params.taskId);

        moves.push({ taskId: String(taskId), body });
        await pending;

        served = applyMove(served, taskId, body, NOW);

        return HttpResponse.json(served.cards.find((card) => card.id === taskId));
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Купить продукты на неделю');
    await openMoveSubMenu(user);

    // The Project's Columns in Board order; the Card's own Column is disabled
    // and the names carry no icons (brief 9.3).
    expect(await screen.findByRole('menuitem', { name: 'Сделать' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'В работе' })).toBeEnabled();

    await user.click(screen.getByRole('menuitem', { name: 'Готово' }));

    // P-5: the Task goes to the end of the chosen Column.
    await waitFor(() => {
      expect(moves).toEqual([{ taskId: '102', body: { columnId: 13, placement: 'end' } }]);
    });

    // A-14.3: the Board shows the move before the server answers.
    expect(columnCards('Готово')).toContain('Купить продукты на неделю');
    expect(columnCards('Сделать')).not.toContain('Купить продукты на неделю');

    release();

    await waitFor(() => {
      expect(columnCards('Готово')).toContain('Купить продукты на неделю');
    });
    expect(columnCards('Сделать')).not.toContain('Купить продукты на неделю');
  });

  it('up and down', async () => {
    const user = userEvent.setup({ delay: null });
    const moves: SentMove[] = [];

    serve(() => home, moves);

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The first Card of «Сделать» cannot go up, the last cannot go down.
    await openCardMenu(user, 'Оплатить коммунальные услуги');
    expect(await screen.findByRole('menuitem', { name: 'Выше' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'Ниже' })).toBeEnabled();

    // «Ниже» on the first Card puts it after the second one (P-5).
    await user.click(screen.getByRole('menuitem', { name: 'Ниже' }));

    await waitFor(() => {
      expect(moves[0]).toEqual({
        taskId: '101',
        body: { columnId: 11, placement: 'after', afterTaskId: 102 },
      });
    });

    // «Ниже» on the last Card of the Column is off.
    await openCardMenu(user, 'Разобрать балкон');
    expect(await screen.findByRole('menuitem', { name: 'Ниже' })).toBeDisabled();
    expect(screen.getByRole('menuitem', { name: 'Выше' })).toBeEnabled();

    await user.keyboard('{Escape}');

    // «Выше» on the second Card takes the first place.
    await openCardMenu(user, 'Купить продукты на неделю');
    await user.click(await screen.findByRole('menuitem', { name: 'Выше' }));

    await waitFor(() => {
      expect(moves[1]).toEqual({ taskId: '102', body: { columnId: 11, placement: 'start' } });
    });
  });

  it('rollback on failed move', async () => {
    const user = userEvent.setup({ delay: null });

    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settings)),
      http.get(boardPath, () => HttpResponse.json(home)),
      http.post('/api/v1/tasks/:taskId/move', async () => {
        await new Promise((resolve) => setTimeout(resolve, 50));

        return HttpResponse.json(anchorLost, { status: 409 });
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Купить продукты на неделю');
    await openMoveSubMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Готово' }));

    // The optimistic Board has the Card in «Готово».
    expect(columnCards('Готово')).toContain('Купить продукты на неделю');

    // A failed move rolls the Card back and shows the one P-5 notification (D4).
    expect(await screen.findByText('Не удалось переместить задачу')).toBeInTheDocument();

    await waitFor(() => {
      expect(columnCards('Сделать')).toContain('Купить продукты на неделю');
    });
    expect(columnCards('Готово')).not.toContain('Купить продукты на неделю');
  });

  it('delete with confirm', async () => {
    const user = userEvent.setup({ delay: null });
    const deleted: string[] = [];

    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settings)),
      http.get(boardPath, () => HttpResponse.json(home)),
      http.delete('/api/v1/tasks/:taskId', ({ params }) => {
        deleted.push(String(params.taskId));

        return new HttpResponse(null, { status: 204 });
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // «Починить кран на кухне» holds one Time entry and one Attachment (seed).
    await openCardMenu(user, 'Починить кран на кухне');
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));

    expect(await screen.findByText('Удалить задачу?')).toBeInTheDocument();
    expect(
      screen.getByText('Записи времени (1) и вложения (1) тоже будут удалены.'),
    ).toBeInTheDocument();

    // Nothing is sent before the confirm of P-4.
    expect(deleted).toEqual([]);

    await user.click(screen.getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(deleted).toEqual(['105']);
    });

    // «Отмена» sends nothing.
    await openCardMenu(user, 'Заменить лампочку в коридоре');
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));
    await user.click(await screen.findByRole('button', { name: 'Отмена' }));

    expect(deleted).toEqual(['105']);
  });
});

const workBoardPath = '/api/v1/projects/2/board';

/**
 * The «Работа» Board of seed.md cut to «На проверке» and its Card «Обновить
 * презентацию для клиента»: Deadline D-1 15:00, so 2026-10-13 15:00 Moscow.
 */
const work: Board = {
  project: { ...home.project, id: 2, name: 'Работа', color: 'blue', position: 1 },
  columns: [
    {
      id: 24,
      projectId: 2,
      name: 'На проверке',
      isFinal: false,
      position: 3,
      taskCount: 1,
      archivedCount: 0,
      isPool: false,
      finalKind: null,
    },
  ],
  cards: [
    {
      ...home.cards[4],
      id: 206,
      projectId: 2,
      columnId: 24,
      title: 'Обновить презентацию для клиента',
      deadlineDate: '2026-10-13',
      deadlineTime: '15:00',
      deadlineAt: 1791892800000,
      estimateMinutes: 120,
      spentMinutes: 180,
      checklistTotal: 0,
      checklistDone: 0,
      attachmentCount: 0,
      timeEntryCount: 2,
      version: 4,
    },
  ],
};

/** One sent update: the Task id and the body of `updateTask` (API contract). */
interface SentUpdate {
  taskId: number;
  body: TaskPatch;
}

/** servePostpone answers the settings and one Board; every `updateTask` lands in the list. */
function servePostpone(path: string, board: Board): SentUpdate[] {
  const updates: SentUpdate[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(path, () => HttpResponse.json(board)),
    http.patch('/api/v1/tasks/:taskId', async ({ request, params }) => {
      const body = (await request.json()) as TaskPatch;
      const taskId = Number(params.taskId);

      updates.push({ taskId, body });

      return HttpResponse.json({ ...board.cards.find((card) => card.id === taskId), ...body });
    }),
  );

  return updates;
}

/** menuItems lists the names of the items of the open menu, in DOM order. */
function menuItems(): string[] {
  return screen.getAllByRole('menuitem').map((item) => item.textContent ?? '');
}

describe('CardMenu postpone', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    vi.setSystemTime(NOW);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('shows postpone after open for a card with a deadline', async () => {
    const user = userEvent.setup({ delay: null });

    servePostpone(boardPath, home);
    renderRoute('/projects/1');
    await screen.findByRole('heading', { level: 1 });

    // AC-2: a Card with a Deadline that is not Completed (P-7, brief 9.3).
    await openCardMenu(user, 'Оплатить коммунальные услуги');
    await screen.findByRole('menuitem', { name: 'Открыть' });
    expect(menuItems().slice(0, 4)).toEqual([
      'Открыть',
      'Перенести срок',
      'В план…',
      'Переместить',
    ]);
    await user.keyboard('{Escape}');

    // No Deadline: no item.
    await openCardMenu(user, 'Записаться к стоматологу');
    await screen.findByRole('menuitem', { name: 'Открыть' });
    expect(screen.queryByRole('menuitem', { name: 'Перенести срок' })).toBeNull();
    await user.keyboard('{Escape}');

    // A Completed Card with a Deadline: no item.
    await openCardMenu(user, 'Заменить лампочку в коридоре');
    await screen.findByRole('menuitem', { name: 'Открыть' });
    expect(screen.queryByRole('menuitem', { name: 'Перенести срок' })).toBeNull();
  });

  it('a pick sends the new date with the kept time', async () => {
    const user = userEvent.setup({ delay: null });
    const updates = servePostpone(workBoardPath, work);

    renderRoute('/projects/2');
    await screen.findByRole('heading', { level: 1 });

    // AC-2: tomorrow, the next Monday and today + 7 from Wed 2026-10-14 (P-7).
    for (const name of ['На завтра', 'На понедельник', 'Через неделю']) {
      await openCardMenu(user, 'Обновить презентацию для клиента');
      (await screen.findByRole('menuitem', { name: 'Перенести срок' })).focus();
      await user.keyboard('{ArrowRight}');
      await user.click(await screen.findByRole('menuitem', { name }));
    }

    await waitFor(() => {
      expect(updates).toEqual([
        { taskId: 206, body: { version: 4, deadlineDate: '2026-10-15', deadlineTime: '15:00' } },
        { taskId: 206, body: { version: 4, deadlineDate: '2026-10-19', deadlineTime: '15:00' } },
        { taskId: 206, body: { version: 4, deadlineDate: '2026-10-21', deadlineTime: '15:00' } },
      ]);
    });
  });

  it('lists the targets inline on a touch layout', async () => {
    const user = userEvent.setup({ delay: null });
    // Above 48em but `(hover: none)`: a touch layout of brief 9.3, 9.15.
    mockMatchMedia((query) => query.includes('min-width') || query.includes('hover: none'));

    const updates = servePostpone(boardPath, home);
    renderRoute('/projects/1');
    await screen.findByRole('heading', { level: 1 });

    await openCardMenu(user, 'Оплатить коммунальные услуги');
    await screen.findByRole('menuitem', { name: 'Открыть' });

    // The label «Перенести срок», then the three items inline above «В план…»
    // and the Columns of «Переместить».
    expect(screen.getByText('Перенести срок')).toBeInTheDocument();
    expect(menuItems().slice(0, 6)).toEqual([
      'Открыть',
      'На завтра',
      'На понедельник',
      'Через неделю',
      'В план…',
      'Сделать',
    ]);

    await user.click(screen.getByRole('menuitem', { name: 'Через неделю' }));

    await waitFor(() => {
      expect(updates).toEqual([
        { taskId: 101, body: { version: 1, deadlineDate: '2026-10-21', deadlineTime: null } },
      ]);
    });
  });
});

describe('CardMenu plan', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    vi.setSystemTime(NOW);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  /** pickPlan opens «В план…» of the Card and clicks a preset of the «План» Modal. */
  async function pickPlan(user: ReturnType<typeof userEvent.setup>, title: string, preset: string) {
    await openCardMenu(user, title);
    await user.click(await screen.findByRole('menuitem', { name: 'В план…' }));

    const dialog = await screen.findByRole('dialog', { name: 'План' });

    await user.click(within(dialog).getByRole('button', { name: preset }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'План' })).toBeNull();
    });
  }

  it('plans a card from its menu', async () => {
    const user = userEvent.setup({ delay: null });
    const updates = servePostpone(boardPath, home);

    renderRoute('/projects/1');
    await screen.findByRole('heading', { level: 1 });

    // AC-4: every Card has the item, a Completed one too (P-24, brief 9.3).
    await openCardMenu(user, 'Заменить лампочку в коридоре');
    await user.click(await screen.findByRole('menuitem', { name: 'В план…' }));

    // brief 8.6: the presets without «Через неделю»; a Plan date set by hand
    // is today or later, so 13 Oct is off and 14 Oct is on (P-24).
    const dialog = await screen.findByRole('dialog', { name: 'План' });

    for (const name of ['Сегодня', 'Завтра', 'Понедельник', 'Убрать']) {
      expect(within(dialog).getByRole('button', { name })).toBeInTheDocument();
    }
    expect(within(dialog).queryByRole('button', { name: 'Через неделю' })).toBeNull();
    expect(within(dialog).getByRole('button', { name: /^13 \S+ 2026$/ })).toHaveAttribute(
      'data-disabled',
    );
    expect(within(dialog).getByRole('button', { name: /^14 \S+ 2026$/ })).not.toHaveAttribute(
      'data-disabled',
    );

    await user.click(within(dialog).getByRole('button', { name: 'Сегодня' }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'План' })).toBeNull();
    });

    await pickPlan(user, 'Оплатить коммунальные услуги', 'Понедельник');
    await pickPlan(user, 'Записаться к стоматологу', 'Убрать');

    await waitFor(() => {
      expect(updates).toEqual([
        { taskId: 106, body: { version: 1, planDate: '2026-10-14' } },
        { taskId: 101, body: { version: 1, planDate: '2026-10-19' } },
        { taskId: 103, body: { version: 1, planDate: null } },
      ]);
    });
  });
});
