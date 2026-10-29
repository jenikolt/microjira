import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, Settings, Task } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import { mockViewport } from '../../test/viewport';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';
const taskPath = '/api/v1/tasks/105';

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

/** The Task modal of the app, which carries `aria-modal` (brief 8.2). */
function dialog(): HTMLElement {
  const modal = screen
    .getAllByRole('dialog')
    .find((node) => node.getAttribute('aria-modal') === 'true');

  if (modal === undefined) {
    throw new Error('the Task modal is not open');
  }

  return modal;
}

/** block is one titled block of the Task modal (brief 8.1, 8.3). */
function block(name: string): HTMLElement {
  const found = screen.getByText(name, { selector: 'h3' });

  return found.closest('div') as HTMLElement;
}

/** serveModal answers the page of the Task modal: the zone, the Board, the Task. */
function serveModal(): void {
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(home)),
    http.get(taskPath, () => HttpResponse.json(task105)),
  );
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
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
});

/** before answers whether `first` comes before `second` in the document. */
function isBefore(first: Node, second: Node): boolean {
  return (first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
}

describe('TaskModalMobile', () => {
  it('full screen below 48em', async () => {
    mockViewport('mobile');
    serveModal();

    renderApp('/projects/1?task=105');

    // AC-11: below 48em the modal is full screen (P-15, brief 8.3).
    const modal = await screen.findByRole('dialog');

    expect(modal).toHaveAttribute('data-full-screen', 'true');
    expect(dialog()).toBeInTheDocument();

    const close = within(dialog()).getByRole('button', { name: 'Закрыть' });

    expect(close).toBeInTheDocument();
    expect(within(dialog()).getByText('Сохранено')).toBeInTheDocument();
  });

  it('not full screen at desktop width', async () => {
    mockViewport('desktop');
    serveModal();

    renderApp('/projects/1?task=105');

    // AC-11: at 48em and up the modal keeps its dialog size (brief 8.1).
    const modal = await screen.findByRole('dialog');

    expect(modal).not.toHaveAttribute('data-full-screen');
  });

  it('mobile block order', async () => {
    mockViewport('mobile');
    serveModal();

    renderApp('/projects/1?task=105');

    const modal = await screen.findByRole('dialog');

    // AC-11, brief 8.3: Title; «Колонка», «Срок», «Не напоминать»; Description;
    // «Время»; «Вложения»; «Создана». The Title is the inline-edit button.
    const title = within(modal).getByRole('button', { name: 'Починить кран на кухне' });
    const column = within(modal).getByRole('combobox', { name: 'Колонка' });
    const deadline = within(modal).getByRole('button', { name: 'Сегодня, 18:00' });
    const mute = within(modal).getByRole('switch', { name: 'Не напоминать' });
    const description = within(modal)
      .getAllByRole('textbox')
      .find((node) => node.getAttribute('contenteditable') === 'true');
    const created = within(modal).getByText('Создана');

    if (description === undefined) {
      throw new Error('the Description editor is not in the modal');
    }

    expect(isBefore(title, column)).toBe(true);
    expect(isBefore(column, deadline)).toBe(true);
    expect(isBefore(deadline, mute)).toBe(true);
    expect(isBefore(mute, description)).toBe(true);
    expect(isBefore(description, block('Время'))).toBe(true);
    expect(isBefore(block('Время'), block('Вложения'))).toBe(true);
    expect(isBefore(block('Вложения'), created)).toBe(true);
    expect(isBefore(created, within(modal).getByText('4 окт.'))).toBe(true);
  });
});
