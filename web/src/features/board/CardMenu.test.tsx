import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import type { Board, MoveTaskRequest, Settings } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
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
