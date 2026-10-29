import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import type { Board, Card, Settings, TaskCreate } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

const boardPath = '/api/v1/projects/1/board';
const tasksPath = '/api/v1/tasks';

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

/** A Card of a Task that quick add just created. */
function createdCard(id: number, body: TaskCreate): Card {
  return {
    id,
    projectId: body.projectId,
    columnId: body.columnId,
    position: 99,
    title: body.title,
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

/** serveQuickAdd answers the Board and records every `createTask` body. */
function serveQuickAdd(sent: TaskCreate[]): () => Board {
  let board = home;

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(board)),
    http.post(tasksPath, async ({ request }) => {
      const body = (await request.json()) as TaskCreate;

      sent.push(body);
      board = {
        ...board,
        columns: board.columns.map((column) =>
          column.id === body.columnId ? { ...column, taskCount: column.taskCount + 1 } : column,
        ),
        cards: [...board.cards, createdCard(900 + sent.length, body)],
      };

      return HttpResponse.json({ id: 900 + sent.length });
    }),
  );

  return () => board;
}

/** The quick add of one Column by its name (P-4, brief 7.2). */
function quickAdd(name: string): HTMLElement {
  return within(screen.getByRole('region', { name })).getByRole('button', {
    name: 'Добавить задачу',
  });
}

/** The open inline Title input of one Column. */
function titleInput(name: string): HTMLElement {
  return within(screen.getByRole('region', { name })).getByPlaceholderText('Название');
}

afterEach(() => {
  notifications.clean();
});

describe('QuickAdd', () => {
  it('creates tasks and stays open', async () => {
    const user = userEvent.setup({ delay: null });
    const sent: TaskCreate[] = [];

    serveQuickAdd(sent);

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await user.click(quickAdd('Сделать'));

    // The Title is trimmed before it is sent (P-4).
    await user.type(titleInput('Сделать'), '  Молоко  ');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(sent).toEqual([{ projectId: 1, columnId: 11, title: 'Молоко' }]);
    });

    // The input stays open and empty for the next Task (P-4).
    expect(titleInput('Сделать')).toHaveValue('');

    // The Board is refetched: the Task shows at the end of the Column.
    expect(await screen.findByText('Молоко')).toBeInTheDocument();
  });

  it('ignores empty title', async () => {
    const user = userEvent.setup({ delay: null });
    const sent: TaskCreate[] = [];

    serveQuickAdd(sent);

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await user.click(quickAdd('В работе'));
    await user.type(titleInput('В работе'), '   ');
    await user.keyboard('{Enter}');

    // An empty Title sends nothing and keeps the input open.
    expect(sent).toEqual([]);
    expect(titleInput('В работе')).toHaveValue('   ');
  });

  it('escape closes', async () => {
    const user = userEvent.setup({ delay: null });
    const sent: TaskCreate[] = [];

    serveQuickAdd(sent);

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    await user.click(quickAdd('В работе'));
    await user.type(titleInput('В работе'), 'Купить картридж');
    await user.keyboard('{Escape}');

    // Esc closes the input and clears the typed Title.
    expect(
      within(screen.getByRole('region', { name: 'В работе' })).queryByPlaceholderText('Название'),
    ).toBeNull();

    await user.click(quickAdd('В работе'));

    expect(titleInput('В работе')).toHaveValue('');
    expect(sent).toEqual([]);
  });
});
