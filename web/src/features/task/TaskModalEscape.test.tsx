import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, Settings, Task, TaskPatch } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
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

/** Task 105 «Починить кран на кухне» of seed row 5 (8.5 row 2), as 015 builds it. */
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

/** serveModal answers the page of the Task modal and records every save. */
function serveModal(initial: Task = task105): { bodies: TaskPatch[] } {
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

  return { bodies };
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

/** settle waits until no request of the test is on the wire (see `TaskModal.test.tsx`). */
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
});

describe('TaskModal escape', () => {
  it('esc closes the modal', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1?task=105');

    await screen.findByRole('dialog');

    // AC-12: the close button holds the focus and `Esc` removes `?task=`.
    within(dialog()).getByRole('button', { name: 'Закрыть' }).focus();
    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');
  });

  it('esc closes only the popover', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');

    await screen.findByRole('dialog');

    // AC-12: the innermost layer — the «Срок» popover — owns the key.
    await user.click(within(dialog()).getByRole('button', { name: 'Сегодня, 18:00' }));
    expect(await screen.findByText('Октябрь 2026')).toBeInTheDocument();

    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(screen.queryByText('Октябрь 2026')).toBeNull();
    });
    expect(dialog()).toBeInTheDocument();
  });

  it('esc cancels the title edit first', async () => {
    const served = serveModal();
    const user = userEvent.setup({ delay: null });
    const { router } = renderApp('/projects/1?task=105');

    await screen.findByRole('dialog');

    await user.click(titleElement());
    const input = screen.getByLabelText('Название');
    await user.clear(input);
    await user.type(input, 'Другое');
    await user.keyboard('{Escape}');

    // AC-12: the Title is restored, nothing is sent and the modal stays.
    await waitFor(() => {
      expect(screen.queryByLabelText('Название')).toBeNull();
    });
    expect(dialog()).toBeInTheDocument();
    expect(titleElement()).toBeInTheDocument();
    expect(served.bodies).toHaveLength(0);

    // A second `Esc` closes the modal.
    await user.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(router.state.location.search).toBe('');
  });

  it('esc in the editor keeps the modal', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');

    await screen.findByRole('dialog');

    const editor = within(dialog())
      .getAllByRole('textbox')
      .find((node) => node.getAttribute('contenteditable') === 'true');

    if (editor === undefined) {
      throw new Error('the Description editor is not in the modal');
    }

    editor.focus();
    expect(editor).toHaveFocus();

    // AC-12: the editor keeps `Esc` (P-19) and gives the focus up after it.
    await user.keyboard('{Escape}');

    expect(dialog()).toBeInTheDocument();
    await waitFor(() => {
      expect(editor).not.toHaveFocus();
    });
  });

  it('esc closes only the stacked confirm', async () => {
    serveModal();
    const user = userEvent.setup({ delay: null });
    renderApp('/projects/1?task=105');

    await screen.findByRole('dialog');

    await user.click(within(dialog()).getByRole('button', { name: 'Действия' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить' }));
    expect(await screen.findByText('Удалить задачу?')).toBeInTheDocument();

    // AC-12: the confirm is outside the modal root, so it closes alone.
    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(screen.queryByText('Удалить задачу?')).toBeNull();
    });
    expect(dialog()).toBeInTheDocument();
  });
});
