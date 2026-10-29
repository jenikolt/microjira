import { notifications } from '@mantine/notifications';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import type { Board, Column, Project, Settings, TaskCreate } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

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

/** One Project of the sidebar (P-2), in the order `listProjects` answers. */
function project(id: number, name: string, position: number): Project {
  return {
    id,
    name,
    description: '',
    color: 'blue',
    position,
    overdueCount: 0,
    createdAt: 1,
    updatedAt: 1,
  };
}

function column(id: number, projectId: number, name: string, position: number): Column {
  return {
    id,
    projectId,
    name,
    isFinal: false,
    position,
    taskCount: 0,
    archivedCount: 0,
    isPool: false,
    finalKind: null,
  };
}

/** The two Projects of the dialog, in sidebar order. */
const projects = [project(1, 'Дом', 0), project(2, 'Работа', 1)];

/** The «Работа» board of brief 7.7: its first Column is «Бэклог». */
const work: Board = {
  project: projects[1],
  columns: [column(21, 2, 'Бэклог', 0), column(22, 2, 'Сделать', 1), column(23, 2, 'Готово', 2)],
  cards: [],
};

/** The key event of AC-13: the physical key N in the Russian layout. */
function pressN(init: KeyboardEventInit = {}, target: Element = document.body): boolean {
  return fireEvent.keyDown(target, { code: 'KeyN', key: 'т', ...init });
}

/** serveProjects answers both Board routes and records every `createTask` body. */
function serveProjects(sent: TaskCreate[]) {
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/projects', () => HttpResponse.json(projects)),
    http.get('/api/v1/projects/1/board', () => HttpResponse.json(home)),
    http.get('/api/v1/projects/2/board', () => HttpResponse.json(work)),
    http.post('/api/v1/tasks', async ({ request }) => {
      sent.push((await request.json()) as TaskCreate);

      return HttpResponse.json({ id: 777 }, { status: 201 });
    }),
  );
}

afterEach(() => {
  notifications.clean();
});

describe('NewTaskModal', () => {
  it('defaults and create', async () => {
    const user = userEvent.setup({ delay: null });
    const sent: TaskCreate[] = [];

    serveProjects(sent);

    const { router } = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The header button of brief 6.1 opens the dialog.
    await user.click(screen.getByRole('button', { name: 'Новая задача' }));

    const dialog = await screen.findByRole('dialog');

    expect(within(dialog).getByText('Новая задача')).toBeInTheDocument();

    // The defaults are the Project of the route and its first Column (9.8).
    expect(within(dialog).getByRole('combobox', { name: 'Проект' })).toHaveValue('Дом');
    expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Сделать');

    // «Создать» stays off until a Title is typed (9.1).
    expect(within(dialog).getByRole('button', { name: 'Создать' })).toBeDisabled();
    expect(within(dialog).getByRole('button', { name: 'Отмена' })).toBeEnabled();

    // Another Project brings its own first Column.
    await user.click(within(dialog).getByRole('combobox', { name: 'Проект' }));
    await user.click(await screen.findByRole('option', { name: 'Работа' }));

    await waitFor(() => {
      expect(within(dialog).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Бэклог');
    });

    // Back to «Дом», then create.
    await user.click(within(dialog).getByRole('combobox', { name: 'Проект' }));
    await user.click(await screen.findByRole('option', { name: 'Дом' }));
    await user.type(within(dialog).getByRole('textbox', { name: 'Название' }), 'Позвонить в ЖЭК');

    const createButton = within(dialog).getByRole('button', { name: 'Создать' });

    expect(createButton).toBeEnabled();

    await user.click(createButton);

    await waitFor(() => {
      expect(sent).toEqual([{ projectId: 1, columnId: 11, title: 'Позвонить в ЖЭК' }]);
    });

    // Success closes the dialog and opens the new Task over the page (P-15).
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toContain('task=777');
  }, 20000);

  it('N shortcut', async () => {
    const user = userEvent.setup({ delay: null });
    const sent: TaskCreate[] = [];

    serveProjects(sent);

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The physical key: `code` is `KeyN` on every layout (P-19).
    pressN();

    expect(await screen.findByRole('dialog')).toBeInTheDocument();

    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    // Inside an input the shortcut does nothing.
    const region = screen.getByRole('region', { name: 'В работе' });

    await user.click(within(region).getByRole('button', { name: 'Добавить задачу' }));

    const input = within(region).getByPlaceholderText('Название');

    input.focus();
    pressN({}, input);

    expect(screen.queryByRole('dialog')).toBeNull();

    // With Ctrl it does nothing either, and the plain key opens it again.
    pressN({ ctrlKey: true });

    expect(screen.queryByRole('dialog')).toBeNull();

    pressN();

    expect(await screen.findByRole('dialog')).toBeInTheDocument();
  });

  it('needs at least one project', async () => {
    // The default handler of the test setup answers an empty Project list.
    renderRoute('/');

    await screen.findByRole('heading', { level: 1 });

    const header = document.querySelector('header') as HTMLElement;

    expect(within(header).getByRole('button', { name: 'Новая задача' })).toBeDisabled();

    pressN();

    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
