import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type {
  Board,
  ErrorCode,
  MoveTaskRequest,
  Problem,
  Settings,
  Tag,
  TagCreate,
  Task,
  TaskPatch,
} from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';
const taskPath = '/api/v1/tasks/105';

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

/** The «Дом» Board of brief 7.7 (the 014 fixture), with Task 105 in «В работе». */
const home = homeBoard as unknown as Board;

/** Task 105 «Починить кран на кухне» of seed row 5, built from Card 105 (8.5 row 2). */
const task105: Task = {
  id: 105,
  projectId: 1,
  projectName: 'Дом',
  projectColor: 'teal',
  columnId: 12,
  columnName: 'В работе',
  columnIsFinal: false,
  hasFinalColumn: true,
  position: 0,
  title: 'Починить кран на кухне',
  description: 'Капает кран на кухне, нужен новый картридж 35 мм.',
  deadlineDate: '2026-10-14',
  deadlineTime: '18:00',
  deadlineAt: 1791990000000,
  estimateMinutes: 60,
  spentMinutes: 30,
  checklistTotal: 3,
  checklistDone: 1,
  attachmentCount: 1,
  timeEntryCount: 1,
  muted: false,
  completedAt: null,
  archivedAt: null,
  version: 1,
  createdAt: 1791100800000,
  updatedAt: 1791100800000,
  tagIds: [],
  importance: null,
  effectiveImportance: 'normal',
  planDate: null,
  recurrence: null,
};

/** The RFC 9457 body of one error (A-7). */
function problem(code: ErrorCode, status: number, extra: Partial<Problem> = {}): Problem {
  return { type: 'about:blank', title: code, status, code, ...extra };
}

/** What `serveModal` tells the test: the request bodies and the server Task. */
interface Served {
  bodies: TaskPatch[];
  setTask: (task: Task) => void;
}

/**
 * serveModal answers the page of the Task modal: the Owner time zone, the Board
 * behind it and the Task itself. `patch` is the one writer, so every save of the
 * test lands in `bodies` and answers the changed Task.
 */
function serveModal(initial: Task = task105): Served {
  let current = initial;
  const bodies: TaskPatch[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(home)),
    http.get(taskPath, () => HttpResponse.json(current)),
    http.patch(taskPath, async ({ request }) => {
      const body = (await request.json()) as TaskPatch;
      bodies.push(body);
      current = { ...current, ...body, version: current.version + 1 };

      return HttpResponse.json(current);
    }),
  );

  return {
    bodies,
    setTask: (task) => {
      current = task;
    },
  };
}

/** A promise the test resolves by hand, so one answer stays on the wire. */
function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>((r) => {
    resolve = r;
  });

  return { promise, resolve };
}

/**
 * The dialog of the Task modal. The Deadline popover is a modal dialog too, so
 * the Task modal is the one that carries `aria-modal` (brief 8.2).
 */
function dialog(): HTMLElement {
  const modal = screen
    .getAllByRole('dialog')
    .find((node) => node.getAttribute('aria-modal') === 'true');

  if (modal === undefined) {
    throw new Error('the Task modal is not open');
  }

  return modal;
}

const movePath = '/api/v1/tasks/105/move';

/** The breadcrumb of the modal header, «Project / Column» (P-15, brief 8.1). */
function breadcrumb(): string {
  return dialog().querySelector('.mantine-Breadcrumbs-root')?.textContent ?? '';
}

/** The Title element of the modal in its plain-text state (brief 8.1). */
function titleElement(name = 'Починить кран на кухне'): HTMLElement {
  return within(dialog()).getByRole('button', { name });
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

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('TaskModal', () => {
  it('opens from the task param', async () => {
    serveModal();

    const { router } = renderApp('/projects/1?task=105');
    const modal = await screen.findByRole('dialog');

    // AC-1: the breadcrumb «Дом / В работе», the Title, «Сохранено», «Создана» «4 окт.».
    expect(breadcrumb()).toContain('Дом');
    expect(breadcrumb()).toContain('В работе');
    expect(within(modal).getByRole('button', { name: 'Починить кран на кухне' })).toBeVisible();
    expect(within(modal).getByText('Сохранено')).toBeInTheDocument();
    expect(within(modal).getByText('Создана')).toBeInTheDocument();
    expect(within(modal).getByText('4 окт.')).toBeInTheDocument();
    expect(router.state.location.search).toBe('?task=105');
  });

  it('not found', async () => {
    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settings)),
      http.get(boardPath, () => HttpResponse.json(home)),
      http.get('/api/v1/tasks/999', () =>
        HttpResponse.json(problem('not_found', 404), { status: 404 }),
      ),
    );

    const { router } = renderApp('/projects/1?task=999');

    expect(await screen.findByText('Задача не найдена')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => {
      expect(router.state.location.search).toBe('');
    });

    // An id that is not a positive integer is invalid without a request.
    await act(async () => {
      await router.navigate('/projects/1?task=abc');
    });
    expect(await screen.findAllByText('Задача не найдена')).not.toHaveLength(0);
    await waitFor(() => {
      expect(router.state.location.search).toBe('');
    });
  });

  it('back closes the modal', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1');

    await screen.findByRole('heading', { level: 1 });
    await user.click(screen.getByRole('button', { name: /Починить кран на кухне/ }));
    await screen.findByRole('dialog');
    expect(router.state.location.search).toBe('?task=105');

    // AC-2: Browser Back removes `task` and the dialog.
    await act(async () => {
      await router.navigate(-1);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');

    // The close button is the same way back after a Card click.
    await user.click(screen.getByRole('button', { name: /Починить кран на кухне/ }));
    await screen.findByRole('dialog');
    await user.click(within(dialog()).getByRole('button', { name: 'Закрыть' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');
  });

  it('title edit', async () => {
    const served = serveModal();
    const gate = deferred();
    // The gate keeps the first answer on the wire, so «Сохранение…» is visible.
    server.use(
      http.patch(taskPath, async ({ request }) => {
        const body = (await request.json()) as TaskPatch;
        served.bodies.push(body);

        if (served.bodies.length === 1) {
          await gate.promise;
        }

        return HttpResponse.json({ ...task105, ...body, version: 2 });
      }),
    );

    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-3: Enter sends `{title: 'Новый', version: 1}` with «Сохранение…», then «Сохранено».
    await user.click(titleElement());
    const input = screen.getByLabelText('Название');
    await user.clear(input);
    await user.type(input, 'Новый');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(served.bodies).toEqual([{ title: 'Новый', version: 1 }]);
    });
    expect(screen.getByText('Сохранение…')).toBeInTheDocument();

    gate.resolve();
    await waitFor(() => {
      expect(screen.getByText('Сохранено')).toBeInTheDocument();
    });
    expect(titleElement('Новый')).toBeInTheDocument();

    // Spaces only send nothing and leave the server Title in place.
    await user.click(titleElement('Новый'));
    await user.clear(screen.getByLabelText('Название'));
    await user.type(screen.getByLabelText('Название'), '   ');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(screen.queryByLabelText('Название')).toBeNull();
    });
    expect(served.bodies).toHaveLength(1);
    expect(titleElement('Новый')).toBeInTheDocument();

    // `Esc` restores the Title and keeps the dialog open; the next `Esc` closes it.
    await user.click(titleElement('Новый'));
    await user.clear(screen.getByLabelText('Название'));
    await user.type(screen.getByLabelText('Название'), 'Другое');
    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(screen.queryByLabelText('Название')).toBeNull();
    });
    expect(dialog()).toBeInTheDocument();
    expect(titleElement('Новый')).toBeInTheDocument();
    expect(served.bodies).toHaveLength(1);

    await user.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');
  });

  it('version conflict', async () => {
    const served = serveModal();
    server.use(
      http.patch(taskPath, async ({ request }) => {
        served.bodies.push((await request.json()) as TaskPatch);

        return HttpResponse.json(problem('version_conflict', 409, { currentVersion: 2 }), {
          status: 409,
        });
      }),
    );

    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    await user.click(titleElement());
    const input = screen.getByLabelText('Название');
    await user.clear(input);
    await user.type(input, 'Другое имя');
    await user.keyboard('{Enter}');

    // AC-4: the Alert, «Не сохранено» and no «Повторить».
    expect(await screen.findByText('Задача изменена в другом окне')).toBeInTheDocument();
    expect(screen.getByText('Не сохранено')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Повторить' })).toBeNull();

    // «Перезаписать» resends the same Title with the version of the server.
    await user.click(screen.getByRole('button', { name: 'Перезаписать' }));
    await waitFor(() => {
      expect(served.bodies).toHaveLength(2);
    });
    expect(served.bodies[0]).toEqual({ title: 'Другое имя', version: 1 });
    expect(served.bodies[1]).toEqual({ title: 'Другое имя', version: 2 });
    expect(await screen.findByText('Задача изменена в другом окне')).toBeInTheDocument();

    // «Загрузить новую версию» drops the conflict patch and shows the server Title.
    served.setTask({ ...task105, title: 'Имя из другого окна', version: 2 });
    await user.click(screen.getByRole('button', { name: 'Загрузить новую версию' }));

    await waitFor(() => {
      expect(screen.queryByText('Задача изменена в другом окне')).toBeNull();
    });
    expect(
      await within(dialog()).findByRole('button', { name: 'Имя из другого окна' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Сохранено')).toBeInTheDocument();
  });

  it('refetch keeps the focused draft', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    const { queryClient } = renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    await user.click(titleElement());
    await user.clear(screen.getByLabelText('Название'));
    await user.type(screen.getByLabelText('Название'), 'Черновик');

    // AC-5: a refetch with another Title leaves the focused input alone.
    server.use(
      http.get(taskPath, () => HttpResponse.json({ ...task105, title: 'С другого окна' })),
    );
    await act(async () => {
      await queryClient.refetchQueries({ queryKey: getGetTaskQueryKey(105) });
    });
    expect(screen.getByLabelText('Название')).toHaveValue('Черновик');

    // Blur without leaving a change: the new server Title shows, nothing is sent.
    await user.clear(screen.getByLabelText('Название'));
    await user.type(screen.getByLabelText('Название'), 'Починить кран на кухне');
    await user.tab();

    await waitFor(() => {
      expect(titleElement('С другого окна')).toBeInTheDocument();
    });
  });

  it('retry after error', async () => {
    const served = serveModal();
    let fail = true;
    server.use(
      http.patch(taskPath, async ({ request }) => {
        const body = (await request.json()) as TaskPatch;
        served.bodies.push(body);

        if (fail) {
          fail = false;

          return HttpResponse.json(problem('internal', 500), { status: 500 });
        }

        return HttpResponse.json({ ...task105, ...body, version: 2 });
      }),
    );

    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    await user.click(titleElement());
    const input = screen.getByLabelText('Название');
    await user.clear(input);
    await user.type(input, 'Ещё раз');
    await user.keyboard('{Enter}');

    // AC-6: «Не сохранено» with «Повторить», and the 006 message of the failure.
    expect(await screen.findByText('Не сохранено')).toBeInTheDocument();
    expect(await screen.findByText('Ошибка сервера')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Повторить' }));
    await waitFor(() => {
      expect(screen.getByText('Сохранено')).toBeInTheDocument();
    });
    expect(served.bodies).toHaveLength(2);
    expect(served.bodies[1]).toEqual(served.bodies[0]);
  });

  it('save on a Task archived meanwhile', async () => {
    const served = serveModal();
    server.use(
      http.patch(taskPath, async ({ request }) => {
        served.bodies.push((await request.json()) as TaskPatch);
        // Another tab archived the Task: the server answers `task_archived`
        // before it checks `version` (block A/6) and the Task reads Archived.
        served.setTask({ ...task105, completedAt: NOW, archivedAt: NOW, version: 2 });

        return HttpResponse.json(problem('task_archived', 409), {
          status: 409,
          headers: { 'Content-Type': 'application/problem+json' },
        });
      }),
    );

    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    await user.click(titleElement());
    const input = screen.getByLabelText('Название');
    await user.clear(input);
    await user.type(input, 'Другое имя');
    await user.keyboard('{Enter}');

    // P-15, brief 8.9: the red notification, then the Archived view of 8.1.
    expect(
      await screen.findByText('Задача ушла в архив. Изменения не сохранены.'),
    ).toBeInTheDocument();
    expect(await within(dialog()).findByText('Задача в архиве')).toBeInTheDocument();
    expect(within(dialog()).getByRole('button', { name: 'Восстановить' })).toBeInTheDocument();

    // The patch is dropped: the server Title, no indicator, no conflict alert.
    expect(within(dialog()).getByText('Починить кран на кухне')).toBeInTheDocument();
    expect(screen.queryByText('Не сохранено')).toBeNull();
    expect(screen.queryByText('Сохранено')).toBeNull();
    expect(screen.queryByText('Задача изменена в другом окне')).toBeNull();
    expect(served.bodies).toEqual([{ title: 'Другое имя', version: 1 }]);
  });

  it('description debounce and flush on close', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // 016: the Description is the WYSIWYG editor; it types without a mouse, because
    // jsdom has no layout for ProseMirror's coordinate lookups. 018 adds the
    // Estimate input, which is the second textbox of the modal, so the query takes
    // the contenteditable editor of Tiptap.
    const description = within(dialog())
      .getAllByRole('textbox')
      .find((node) => {
        return node.getAttribute('contenteditable') === 'true';
      });

    if (description === undefined) {
      throw new Error('the Description editor is not in the modal');
    }
    description.focus();
    await user.keyboard('{Control>}a{/Control}');
    await user.keyboard('Новое');

    // AC-8: nothing is sent before the debounce has passed.
    expect(served.bodies).toHaveLength(0);
    await act(async () => {
      vi.advanceTimersByTime(1100);
    });
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(served.bodies[0]).toEqual({ description: 'Новое', version: 1 });

    // AC-8: `Esc` while the Description has focus keeps the dialog open. 031's
    // rule also gives the focus up, so the next text goes back into the editor.
    await user.keyboard('{Escape}');
    expect(dialog()).toBeInTheDocument();

    // AC-8: closing the dialog before the debounce sends the text at once.
    description.focus();
    await user.keyboard('{Control>}a{/Control}');
    await user.keyboard('Новое описание');
    fireEvent.click(within(dialog()).getByRole('button', { name: 'Закрыть' }));

    await waitFor(() => {
      expect(served.bodies).toHaveLength(2);
    });
    expect(served.bodies[1]).toEqual({ description: 'Новое описание', version: 2 });
    expect(router.state.location.search).toBe('');
  });

  it('task link redirect', async () => {
    serveModal();
    const { router } = renderApp('/tasks/105');

    await screen.findByRole('dialog');
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/projects/1');
    });
    expect(router.state.location.search).toBe('?task=105');

    server.use(
      http.get('/api/v1/tasks/999', () =>
        HttpResponse.json(problem('not_found', 404), { status: 404 }),
      ),
    );
    await act(async () => {
      await router.navigate('/tasks/999');
    });

    expect(await screen.findAllByText('Задача не найдена')).not.toHaveLength(0);
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/');
    });
  });

  it('delete closes the modal', async () => {
    serveModal();
    let deleted = 0;
    server.use(
      http.delete(taskPath, () => {
        deleted += 1;

        return new HttpResponse(null, { status: 204 });
      }),
    );

    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-10: the ⋯ has the accessible name «Действия»; «Удалить» asks the P-4 question.
    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));

    expect(await screen.findByText('Удалить задачу?')).toBeInTheDocument();
    expect(
      screen.getByText('Записи времени (1) и вложения (1) тоже будут удалены.'),
    ).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(deleted).toBe(1);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');
  });

  it('archive menu item is completed only', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    const { queryClient } = renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // P-13, brief 8.1: a Task that is neither Completed nor Archived has no
    // «В архив» item — the server answers 409 `task_not_completed` for it.
    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    expect(await screen.findByRole('menuitem', { name: 'Удалить' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'В архив' })).toBeNull();

    // The same Task once Completed: the item is offered above «Удалить».
    served.setTask({ ...task105, completedAt: NOW });
    await act(async () => {
      await queryClient.refetchQueries({ queryKey: getGetTaskQueryKey(105) });
    });

    expect(await screen.findByRole('menuitem', { name: 'В архив' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Удалить' })).toBeInTheDocument();
  });

  it('column select moves to the end', async () => {
    serveModal();
    const moves: MoveTaskRequest[] = [];
    // A refused move first: the Select must show the server value again.
    server.use(
      http.post(movePath, () =>
        HttpResponse.json(problem('anchor_not_found', 409), { status: 409 }),
      ),
    );

    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    const select = within(dialog()).getByRole('combobox', { name: 'Колонка' });
    await user.click(select);
    await user.click(await screen.findByRole('option', { name: 'Сделать' }));

    expect(await screen.findByText('Не удалось переместить задачу')).toBeInTheDocument();
    expect(within(dialog()).getByRole('combobox', { name: 'Колонка' })).toHaveValue('В работе');

    // AC-11: «Готово» moves the Task to the end of that Column.
    server.use(
      http.post(movePath, async ({ request }) => {
        moves.push((await request.json()) as MoveTaskRequest);

        return HttpResponse.json({
          ...task105,
          columnId: 13,
          columnName: 'Готово',
          position: 1,
          version: 2,
        });
      }),
    );

    await user.click(within(dialog()).getByRole('combobox', { name: 'Колонка' }));
    await user.click(await screen.findByRole('option', { name: 'Готово' }));

    await waitFor(() => {
      expect(moves).toEqual([{ columnId: 13, placement: 'end' }]);
    });
    await waitFor(() => {
      expect(breadcrumb()).toContain('Готово');
    });
    expect(within(dialog()).getByRole('combobox', { name: 'Колонка' })).toHaveValue('Готово');
  });

  it('deadline popover', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-13: the «Срок» button reads «Сегодня, 18:00» in the Due today color.
    const deadlineButton = within(dialog()).getByRole('button', { name: 'Сегодня, 18:00' });
    expect(deadlineButton.style.color).toBe('var(--mj-due-today)');

    await user.click(deadlineButton);

    // AC-13: the month title and the weekday row are sentence case (brief 8.2).
    expect(await screen.findByText('Октябрь 2026')).toBeInTheDocument();
    expect(screen.getByText('Пн')).toBeInTheDocument();

    // Each change saves at once: «Завтра» is a whole PATCH, there is no OK button.
    await user.click(screen.getByRole('button', { name: 'Завтра' }));
    await waitFor(() => {
      expect(served.bodies[0]).toEqual({ deadlineDate: '2026-10-15', version: 1 });
    });

    // The switch off clears the time (P-7); on, it only enables the input.
    await user.click(screen.getByRole('switch', { name: 'Указать время' }));
    await waitFor(() => {
      expect(served.bodies[1]).toEqual({ deadlineTime: null, version: 2 });
    });

    await user.click(screen.getByRole('switch', { name: 'Указать время' }));

    const time = document.querySelector('input[type="time"]') as HTMLInputElement;
    fireEvent.change(time, { target: { value: '18:30' } });
    await waitFor(() => {
      expect(served.bodies[2]).toEqual({ deadlineTime: '18:30', version: 3 });
    });

    // «Убрать» clears the whole Deadline.
    await user.click(screen.getByRole('button', { name: 'Убрать' }));
    await waitFor(() => {
      expect(served.bodies[3]).toEqual({ deadlineDate: null, version: 4 });
    });
    expect(within(dialog()).getByRole('button', { name: 'Без срока' })).toBeInTheDocument();
  });

  it('plan row', async () => {
    // seed.md "Tasks (phases B, C1, P)": a Task without a Plan date, as
    // «Написать ТЗ на лендинг».
    const served = serveModal({ ...task105, planDate: null });
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-5: «План» reads «Не запланирована» (brief 8.1).
    const row = within(dialog()).getByRole('button', { name: 'Не запланирована' });

    await user.click(row);

    // brief 8.6: a pick saves at once through the autosave and closes the popover.
    await user.click(await screen.findByRole('button', { name: 'Сегодня' }));
    await waitFor(() => {
      expect(served.bodies).toEqual([{ planDate: '2026-10-14', version: 1 }]);
    });
    expect(await within(dialog()).findByRole('button', { name: 'Сегодня' })).toBeInTheDocument();

    // The next pick sends the `version` the modal holds after the first save.
    await user.click(within(dialog()).getByRole('button', { name: 'Сегодня' }));
    await user.click(await screen.findByRole('button', { name: 'Понедельник' }));
    await waitFor(() => {
      expect(served.bodies[1]).toEqual({ planDate: '2026-10-19', version: 2 });
    });
    expect(await within(dialog()).findByRole('button', { name: '19 окт.' })).toBeInTheDocument();
  });

  it.each([
    ['planned today', { ...task105, planDate: '2026-10-14' }, false],
    ['Archived', { ...task105, planDate: '2026-10-14', completedAt: NOW, archivedAt: NOW }, true],
  ])('plan row of a Task %s', async (_name, task, disabled) => {
    serveModal(task);
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-5: «Починить кран на кухне» is planned on D+0, «Сегодня» (seed.md); an
    // Archived Task shows the row read-only like «Срок» (P-13).
    const row = within(dialog()).getByRole('button', { name: 'Сегодня' });

    expect(row).toHaveTextContent('Сегодня');
    if (disabled) {
      expect(row).toBeDisabled();
      expect(within(dialog()).getByRole('button', { name: 'Сегодня, 18:00' })).toBeDisabled();
    } else {
      expect(row).toBeEnabled();
    }
  });

  describe('Recurrence row (P-27)', () => {
    /** seed.md "Tasks (phases B, C1, P)": «Оплатить коммунальные услуги» repeats every month. */
    const utilities: Task = {
      ...task105,
      title: 'Оплатить коммунальные услуги',
      recurrence: { kind: 'monthly', weekdays: [], intervalDays: null },
    };

    /** The property row (brief 8.1) that holds one control of the modal. */
    function propertyRow(control: HTMLElement): HTMLElement {
      return control.closest('.mantine-Group-root') as HTMLElement;
    }

    it('AC-4 the row after «Срок» reads the rule and saves a change', async () => {
      const served = serveModal(utilities);
      const user = userEvent.setup({ delay: null });
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      // brief 8.1: «Повтор» right after «Срок», a Button with the rule label.
      const button = within(dialog()).getByRole('button', { name: 'Каждый месяц' });
      const row = propertyRow(button);

      expect(row).toHaveTextContent(/^ПовторКаждый месяц$/);
      expect(propertyRow(within(dialog()).getByRole('button', { name: 'Сегодня, 18:00' }))).toBe(
        row.previousElementSibling,
      );
      expect(button).toBeEnabled();

      // brief 8.7: the popover checks the rule; «Без повтора» clears it at once.
      await user.click(button);

      expect(await screen.findByRole('radio', { name: 'Каждый месяц' })).toBeChecked();

      await user.click(screen.getByRole('radio', { name: 'Без повтора' }));
      await waitFor(() => {
        expect(served.bodies).toEqual([{ recurrence: null, version: 1 }]);
      });
      expect(
        await within(dialog()).findByRole('button', { name: 'Без повтора' }),
      ).toBeInTheDocument();
    });

    it('AC-4 a Task without a Recurrence reads «Без повтора»', async () => {
      serveModal({ ...task105, recurrence: null });
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      const button = within(dialog()).getByRole('button', { name: 'Без повтора' });

      expect(propertyRow(button)).toHaveTextContent(/^ПовторБез повтора$/);
      expect(button).toBeEnabled();
    });

    it('AC-4 an Archived Task shows the row disabled', async () => {
      serveModal({ ...utilities, completedAt: NOW, archivedAt: NOW });
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      // P-13: an Archived Task is read-only, like «Срок».
      expect(within(dialog()).getByRole('button', { name: 'Каждый месяц' })).toBeDisabled();
    });
  });

  it('mute switch', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    const mute = within(dialog()).getByRole('switch', { name: 'Не напоминать' });
    expect(mute).not.toBeChecked();

    // AC-14: one PATCH with `muted`, and the switch stays on.
    await user.click(mute);

    await waitFor(() => {
      expect(served.bodies).toEqual([{ muted: true, version: 1 }]);
    });
    expect(within(dialog()).getByRole('switch', { name: 'Не напоминать' })).toBeChecked();
  });

  it('postpone comes first and keeps the time', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-4: «Перенести срок» is the first item of the ⋯ (P-15, brief 8.1).
    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    await screen.findByRole('menuitem', { name: 'Удалить' });
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Перенести срок',
      'Переместить в проект…',
      'Удалить',
    ]);

    // P-7: «На понедельник» from Wed 2026-10-14 is 2026-10-19, at the kept 18:00.
    screen.getByRole('menuitem', { name: 'Перенести срок' }).focus();
    await user.keyboard('{ArrowRight}');
    await user.click(await screen.findByRole('menuitem', { name: 'На понедельник' }));

    await waitFor(() => {
      expect(served.bodies).toEqual([
        { deadlineDate: '2026-10-19', deadlineTime: '18:00', version: 1 },
      ]);
    });
    expect(
      await within(dialog()).findByRole('button', { name: '19 окт., 18:00' }),
    ).toBeInTheDocument();

    // The next pick sends the `version` the modal holds after the first save.
    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    screen.getByRole('menuitem', { name: 'Перенести срок' }).focus();
    await user.keyboard('{ArrowRight}');
    await user.click(await screen.findByRole('menuitem', { name: 'На завтра' }));

    await waitFor(() => {
      expect(served.bodies[1]).toEqual({
        deadlineDate: '2026-10-15',
        deadlineTime: '18:00',
        version: 2,
      });
    });
  });

  it.each([
    [
      'without a Deadline',
      { ...task105, deadlineDate: null, deadlineTime: null, deadlineAt: null },
    ],
    ['Completed', { ...task105, completedAt: NOW }],
    ['Archived', { ...task105, completedAt: NOW, archivedAt: NOW }],
  ])('no postpone for a Task %s', async (_name, task) => {
    serveModal(task);
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');
    await screen.findByRole('dialog');

    // AC-4: only a Task with a Deadline that is neither Completed nor Archived.
    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    await screen.findByRole('menuitem', { name: 'Удалить' });
    expect(screen.queryByRole('menuitem', { name: 'Перенести срок' })).toBeNull();
  });

  describe('Importance and Tags (P-23)', () => {
    /**
     * The seed Tags of seed.md "Tags (phase B)", ids in name order (6 «работа»),
     * plus the Tags this test creates; `createTag` answers the next id.
     */
    function serveTags(): TagCreate[] {
      const created: TagCreate[] = [];
      const tags: Tag[] = [...(seedTags as Tag[])];

      server.use(
        http.get('/api/v1/tags', () => HttpResponse.json(tags)),
        http.post('/api/v1/tags', async ({ request }) => {
          const body = (await request.json()) as TagCreate;
          const tag: Tag = {
            id: tags.length + 1,
            name: body.name,
            defaultImportance: null,
            incompatibleTagIds: [],
            taskCount: 0,
            createdAt: NOW,
            updatedAt: NOW,
            dayRuleCount: 0,
            usedByCycle: false,
          };

          created.push(body);
          tags.push(tag);

          return HttpResponse.json(tag, { status: 201 });
        }),
      );

      return created;
    }

    /** One seed Task with its phase B values, on the place of Task 105. */
    function seedTask(title: string, importance: Task['importance'], tagIds: number[]): Task {
      return { ...task105, title, importance, tagIds };
    }

    /** The «Важность» option of the modal that is checked. */
    function checkedImportance(): string | undefined {
      return within(dialog())
        .getAllByRole('radio')
        .find((radio) => (radio as HTMLInputElement).checked)
        ?.closest('.mantine-SegmentedControl-control')?.textContent;
    }

    it('AC-4 importance segmented control', async () => {
      serveTags();
      const user = userEvent.setup({ delay: null });

      // seed.md "Importance (phase B)": the Task values of the three seed Tasks.
      for (const [title, importance, label] of [
        ['Подготовить отчёт за квартал', 'high', 'Высокая'],
        ['Заменить лампочку в коридоре', 'low', 'Низкая'],
        ['Написать ТЗ на лендинг', null, 'По тегам'],
      ] as const) {
        serveModal(seedTask(title, importance, [6]));
        const { unmount } = renderApp('/projects/1?task=105');
        await screen.findByRole('dialog');

        await waitFor(() => {
          expect(checkedImportance()).toBe(label);
        });
        await settle();
        unmount();
      }

      // brief 8.1: the four values in order; each change saves at once.
      const served = serveModal(seedTask('Подготовить отчёт за квартал', 'high', [6]));
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      const group = within(dialog());

      expect(
        group
          .getAllByRole('radio')
          .map((radio) => radio.closest('.mantine-SegmentedControl-control')?.textContent),
      ).toEqual(['По тегам', 'Низкая', 'Обычная', 'Высокая']);

      // «По тегам» is `null`: the Task inherits from its Tags again.
      await user.click(group.getByRole('radio', { name: 'По тегам' }));
      await waitFor(() => {
        expect(served.bodies).toEqual([{ importance: null, version: 1 }]);
      });

      await user.click(group.getByRole('radio', { name: 'Высокая' }));
      await waitFor(() => {
        expect(served.bodies[1]).toEqual({ importance: 'high', version: 2 });
      });
    });

    it('AC-4 archived Task shows both rows disabled', async () => {
      serveTags();
      serveModal({ ...seedTask('Заменить лампочку в коридоре', 'low', [3]), archivedAt: NOW });
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      // P-13: an Archived Task is read-only.
      for (const radio of within(dialog()).getAllByRole('radio')) {
        expect(radio).toBeDisabled();
      }
      expect(within(dialog()).getByRole('combobox', { name: 'Теги' })).toBeDisabled();
    });

    it('AC-5 tags input suggests, attaches and creates', async () => {
      const created = serveTags();
      const served = serveModal(seedTask('Написать ТЗ на лендинг', null, [6]));
      const user = userEvent.setup({ delay: null });
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      const input = within(dialog()).getByRole('combobox', { name: 'Теги' });

      // The attached «работа» is a pill; the suggestions are the other Tags.
      await waitFor(() => {
        expect(within(dialog()).getByText('работа')).toBeInTheDocument();
      });

      // brief 8.8, frame 45: «д» suggests these four Tags, in name order.
      await user.click(input);
      await user.type(input, 'д');

      await waitFor(() => {
        expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
          'выходной',
          'дача',
          'дом',
          'здоровье',
        ]);
      });

      // Enter on a known name in another case attaches the Tag: no `createTag`.
      await user.clear(input);
      await user.type(input, 'Дом{Enter}');

      await waitFor(() => {
        expect(served.bodies).toEqual([{ tagIds: [6, 3], version: 1 }]);
      });
      expect(created).toEqual([]);

      // Enter on a new name creates the Tag first, then saves old and new ids.
      await user.type(input, 'отпуск{Enter}');

      await waitFor(() => {
        expect(served.bodies[1]).toEqual({ tagIds: [6, 3, 9], version: 2 });
      });
      expect(created).toEqual([{ name: 'отпуск' }]);
      await waitFor(() => {
        expect(within(dialog()).getByText('отпуск')).toBeInTheDocument();
      });

      // P-23: a name has at most 40 characters; a longer one sends nothing.
      await user.type(input, `${'я'.repeat(41)}{Enter}`);

      expect(await within(dialog()).findByText('Слишком длинное значение')).toBeInTheDocument();
      expect(served.bodies).toHaveLength(2);
      expect(created).toHaveLength(1);
    });

    it('AC-5 at most 10 tags', async () => {
      const tags: Tag[] = Array.from({ length: 11 }, (_, index) => ({
        id: index + 1,
        name: `tag ${String(index + 1).padStart(2, '0')}`,
        defaultImportance: null,
        incompatibleTagIds: [],
        taskCount: 0,
        createdAt: NOW,
        updatedAt: NOW,
        dayRuleCount: 0,
        usedByCycle: false,
      }));

      server.use(http.get('/api/v1/tags', () => HttpResponse.json(tags)));
      serveModal(seedTask('Написать ТЗ на лендинг', null, [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
      renderApp('/projects/1?task=105');
      await screen.findByRole('dialog');

      // P-23: a Task has at most 10 Tags (brief 8.8).
      expect(await within(dialog()).findByText('Не больше 10 тегов')).toBeInTheDocument();
    });
  });
});
