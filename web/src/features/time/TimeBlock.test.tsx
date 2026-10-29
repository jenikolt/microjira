import { notifications } from '@mantine/notifications';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type {
  Board,
  Settings,
  Task,
  TaskPatch,
  TimeEntry,
  TimeEntryCreate,
  TimeEntryPatch,
} from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';
const taskPath = '/api/v1/tasks/105';
const listPath = '/api/v1/tasks/105/time-entries';
const entryPath = '/api/v1/time-entries/:entryId';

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

/** The empty «Дом» Board: the modal only needs the Project for its breadcrumb. */
const board: Board = {
  project: {
    id: 1,
    name: 'Дом',
    description: '',
    color: 'teal',
    position: 0,
    overdueCount: 0,
    createdAt: NOW,
    updatedAt: NOW,
  },
  columns: [
    {
      id: 11,
      projectId: 1,
      name: 'Сделать',
      isFinal: false,
      position: 0,
      taskCount: 1,
      archivedCount: 0,
      isPool: false,
      finalKind: null,
    },
  ],
  cards: [],
};

/** task105 is «Починить кран на кухне» with the «Время» values of brief 8.5 row 2. */
const task105: Task = {
  id: 105,
  projectId: 1,
  projectName: 'Дом',
  projectColor: 'teal',
  columnId: 11,
  columnName: 'Сделать',
  columnIsFinal: false,
  hasFinalColumn: true,
  position: 0,
  title: 'Починить кран на кухне',
  description: '',
  deadlineDate: null,
  deadlineTime: null,
  deadlineAt: null,
  estimateMinutes: 60,
  spentMinutes: 0,
  checklistTotal: 0,
  checklistDone: 0,
  attachmentCount: 0,
  timeEntryCount: 0,
  muted: false,
  completedAt: null,
  archivedAt: null,
  version: 1,
  createdAt: NOW,
  updatedAt: NOW,
  tagIds: [],
  importance: null,
  effectiveImportance: 'normal',
  planDate: null,
  recurrence: null,
};

/** The single Time entry of the fixture: yesterday, 45 minutes, «Структура». */
const entry45: TimeEntry = {
  id: 7,
  taskId: 105,
  workDate: '2026-10-13',
  minutes: 45,
  note: 'Структура',
  createdAt: NOW,
  updatedAt: NOW,
};

/** What `serveTimeBlock` records: every request the block sends. */
interface Served {
  patches: TaskPatch[];
  creates: TimeEntryCreate[];
  updates: TimeEntryPatch[];
  deletes: number[];
}

/** The dialog of the Task modal (only it carries `aria-modal`). */
function dialog(): HTMLElement {
  const modal = screen
    .getAllByRole('dialog')
    .find((node) => node.getAttribute('aria-modal') === 'true');

  if (modal === undefined) {
    throw new Error('the Task modal is not open');
  }

  return modal;
}

/** The dropdown of the delete confirm `Popover`; it lives in its own portal. */
function deletePopover(): HTMLElement {
  const dropdown = Array.from(
    document.querySelectorAll<HTMLElement>('.mantine-Popover-dropdown'),
  ).find((node) => node.textContent === 'Удалить запись?ОтменаУдалить');

  if (dropdown === undefined) {
    throw new Error('the delete confirm popover is not open');
  }

  return dropdown;
}

/**
 * The block this file tests: the one Stack of the modal that carries the
 * «Время» title. 021 puts a «Задача в архиве» banner with its own «Удалить» and
 * «Восстановить» buttons into the same dialog (P-13), so an assertion about the
 * actions of a Time entry row must be scoped to the block and not to the modal.
 */
function timeBlock(): HTMLElement {
  const block = within(dialog()).getByText('Время').closest('.mantine-Stack-root');

  if (block === null) {
    throw new Error('the Time block is not open');
  }

  return block as HTMLElement;
}

/** The inline edit row of a Time entry (brief 8.1). */
function editRow(): HTMLElement {
  return within(dialog()).getByTestId('time-entry-edit');
}

/** The add form of the Time block (brief 8.1). */
function addForm(): HTMLElement {
  return within(dialog()).getByTestId('time-entry-form');
}

/** The duration input of the add form. */
function formDuration(): HTMLInputElement {
  return within(addForm()).getByLabelText('Длительность');
}

/** The note input of the add form. */
function formNote(): HTMLInputElement {
  return within(addForm()).getByLabelText('Заметка');
}

/**
 * serveTimeBlock answers the page of the Task modal with the Owner time zone, the
 * Board, the Task and its Time entries, and records every write. `current` is
 * what `getTask` and the PATCH answer.
 */
function serveTimeBlock(initial: Task = task105, entries: TimeEntry[] = [entry45]): Served {
  let current = initial;
  const patches: TaskPatch[] = [];
  const creates: TimeEntryCreate[] = [];
  const updates: TimeEntryPatch[] = [];
  const deletes: number[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(board)),
    http.get(taskPath, () => HttpResponse.json(current)),
    http.get(listPath, () => HttpResponse.json(entries)),
    http.post(listPath, async ({ request }) => {
      const body = (await request.json()) as TimeEntryCreate;
      creates.push(body);

      return HttpResponse.json(
        {
          id: 8,
          taskId: 105,
          workDate: body.workDate,
          minutes: body.minutes,
          note: body.note ?? '',
          createdAt: NOW,
          updatedAt: NOW,
        },
        { status: 201 },
      );
    }),
    http.patch(taskPath, async ({ request }) => {
      const body = (await request.json()) as TaskPatch;
      patches.push(body);
      current = { ...current, ...body, version: current.version + 1 };

      return HttpResponse.json(current);
    }),
    http.patch(entryPath, async ({ request, params }) => {
      const body = (await request.json()) as TimeEntryPatch;
      updates.push(body);

      return HttpResponse.json({ ...entry45, id: Number(params.entryId), ...body });
    }),
    http.delete(entryPath, ({ params }) => {
      deletes.push(Number(params.entryId));

      return new HttpResponse(null, { status: 204 });
    }),
  );

  return { patches, creates, updates, deletes };
}

/** openModal renders the modal of Task 105 and waits for its Time block. */
async function openModal(path = '/projects/1?task=105'): Promise<void> {
  const result = renderRoute(path);
  clients.push(result.queryClient);

  await screen.findByRole('dialog');
  await within(dialog()).findByText('Время');
}

/** The QueryClients of the rendered apps; the teardown waits for them to go idle. */
const clients: QueryClient[] = [];

/**
 * settle waits until no request of the test is on the wire: an invalidated Board
 * or Timesheet that is still loading when the test ends is reported by MSW as an
 * unhandled abort, which would fail the whole web suite.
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
  vi.setSystemTime(new Date(NOW));
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  await settle();
  clients.length = 0;
  vi.useRealTimers();
  notifications.clean();
});

describe('TimeBlock', () => {
  it('lists the entries in API order', async () => {
    serveTimeBlock();

    await openModal();

    // P-7 date display: 13 October is «Вчера» at the reference now.
    expect(within(dialog()).getByText('Вчера')).toBeInTheDocument();
    expect(within(dialog()).getByText('45 мин')).toBeInTheDocument();
    expect(within(dialog()).getByText('Структура')).toBeInTheDocument();
  });

  it('estimate field', async () => {
    const served = serveTimeBlock();
    const user = userEvent.setup({ delay: null });

    await openModal();

    const input = within(dialog()).getByLabelText('Оценка');

    expect(input).toHaveValue('1 ч');

    // AC-12: a chip saves at once, with no blur and no Enter.
    await user.click(within(dialog()).getByRole('button', { name: '2 ч' }));

    await waitFor(() => {
      expect(served.patches).toEqual([{ estimateMinutes: 120, version: 1 }]);
    });

    // The five presets of brief 8.1 are actions, not toggles.
    for (const label of ['30 мин', '1 ч', '2 ч', '4 ч', '8 ч']) {
      expect(within(dialog()).getByRole('button', { name: label })).toBeInTheDocument();
    }

    // A rejected value shows the P-9 error and sends nothing.
    await user.clear(input);
    await user.type(input, '1000ч');
    await user.tab();

    expect(await within(dialog()).findByText('Введите время, например 1ч 30м')).toBeInTheDocument();
    expect(served.patches).toHaveLength(1);

    // An emptied field clears the Estimate that is set.
    await user.clear(input);
    await user.tab();

    await waitFor(() => {
      expect(served.patches).toHaveLength(2);
    });
    expect(served.patches[1]).toEqual({ estimateMinutes: null, version: 2 });
    expect(within(dialog()).queryByText('Введите время, например 1ч 30м')).toBeNull();
  });

  it('empty estimate field sends nothing', async () => {
    // A Task without an Estimate: emptying the field is no change at all (P-9).
    const served = serveTimeBlock({ ...task105, estimateMinutes: null, spentMinutes: 45 });
    const user = userEvent.setup({ delay: null });

    await openModal();

    const input = within(dialog()).getByLabelText('Оценка');

    expect(input).toHaveValue('');

    await user.click(input);
    await user.tab();

    expect(served.patches).toHaveLength(0);

    // Spent time without an Estimate: no bar at all (brief 7.4 row 3).
    expect(within(dialog()).queryByRole('progressbar')).toBeNull();
    expect(within(dialog()).getByText('Затрачено')).toBeInTheDocument();
  });

  it('progress bar and caption', async () => {
    // brief 8.5 row 1: «3 ч» / «45 мин» / 25 % / «Осталось 2 ч 15 мин».
    serveTimeBlock({ ...task105, estimateMinutes: 180, spentMinutes: 45 });

    await openModal();

    const bar = await within(dialog()).findByRole('progressbar');

    expect(bar).toHaveAttribute('aria-valuenow', '25');
    expect(within(dialog()).getByText('Осталось 2 ч 15 мин')).toBeInTheDocument();
  });

  it('overrun bar and caption', async () => {
    // Frame 53 and brief 8.5 row 3: «2 ч» / «3 ч», 67 % primary + 33 % red, and a
    // red «Перерасход 1 ч» under the bar.
    serveTimeBlock({ ...task105, estimateMinutes: 120, spentMinutes: 180 });

    await openModal();

    const sections = await within(dialog()).findAllByRole('progressbar');

    expect(sections).toHaveLength(2);
    expect(sections[0]).toHaveAttribute('aria-valuenow', '66.66666666666666');
    expect(sections[1]).toHaveAttribute('aria-valuenow', '33.33333333333334');
    expect(sections[1].style.getPropertyValue('--progress-section-color')).toBe(
      'var(--mj-overdue)',
    );

    const caption = within(dialog()).getByText('Перерасход 1 ч');

    expect(caption.style.color).toBe('var(--mj-overdue)');
  });

  it('edits and deletes an entry', async () => {
    // AC-11: the pencil turns the row into fields, Enter saves only what changed
    // and the trash asks before it deletes.
    const served = serveTimeBlock();
    const user = userEvent.setup({ delay: null });

    await openModal();

    await user.click(within(dialog()).getByRole('button', { name: 'Изменить' }));

    const duration = within(editRow()).getByLabelText('Длительность');

    expect(duration).toHaveValue('45 мин');

    // A rejected duration keeps the row open and sends nothing.
    await user.clear(duration);
    await user.type(duration, 'abc');
    await user.keyboard('{Enter}');

    expect(
      await within(editRow()).findByText('Введите время, например 1ч 30м'),
    ).toBeInTheDocument();
    expect(served.updates).toHaveLength(0);

    // AC-11: «2ч» + Enter sends `{minutes: 120}` and nothing else.
    await user.clear(duration);
    await user.type(duration, '2ч');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(served.updates).toEqual([{ minutes: 120 }]);
    });
    expect(within(dialog()).queryByTestId('time-entry-edit')).toBeNull();

    // AC-11: Esc restores the row without a request.
    await user.click(within(dialog()).getByRole('button', { name: 'Изменить' }));
    await user.clear(within(editRow()).getByLabelText('Длительность'));
    await user.type(within(editRow()).getByLabelText('Длительность'), '9ч');
    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(within(dialog()).queryByTestId('time-entry-edit')).toBeNull();
    });
    expect(served.updates).toHaveLength(1);
    expect(dialog()).toBeInTheDocument();

    // AC-11: the popover deletes only after «Удалить». It renders in a portal of
    // its own, so the queries go through that dropdown.
    await user.click(within(dialog()).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(deletePopover()).toBeInTheDocument();
    });
    expect(served.deletes).toHaveLength(0);

    await user.click(within(deletePopover()).getByRole('button', { name: 'Отмена' }));

    expect(served.deletes).toHaveLength(0);
    await waitFor(() => {
      expect(
        Array.from(document.querySelectorAll('.mantine-Popover-dropdown')).some(
          (node) => node.textContent === 'Удалить запись?ОтменаУдалить',
        ),
      ).toBe(false);
    });

    await user.click(within(dialog()).getByRole('button', { name: 'Удалить' }));
    await waitFor(() => {
      expect(deletePopover()).toBeInTheDocument();
    });

    await user.click(within(deletePopover()).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(served.deletes).toEqual([7]);
    });
  });

  it('leaves a changed note alone until Enter', async () => {
    // AC-11: only the changed field travels, so a note edit sends `{note}` alone.
    const served = serveTimeBlock();
    const user = userEvent.setup({ delay: null });

    await openModal();

    await user.click(within(dialog()).getByRole('button', { name: 'Изменить' }));

    const note = within(editRow()).getByLabelText('Заметка');

    await user.clear(note);
    await user.type(note, 'Черновик');
    await user.keyboard('{Enter}');

    await waitFor(() => {
      expect(served.updates).toEqual([{ note: 'Черновик' }]);
    });
  });

  it('archived task is read-only', async () => {
    // AC-12: brief 8.5 row 4 — the Estimate input is disabled, the preset buttons
    // are hidden and no row of an Archived Task carries an action.
    serveTimeBlock({ ...task105, completedAt: NOW, archivedAt: NOW });
    const user = userEvent.setup({ delay: null });

    await openModal();

    expect(within(dialog()).getByLabelText('Оценка')).toBeDisabled();

    for (const label of ['30 мин', '1 ч', '2 ч', '4 ч', '8 ч']) {
      expect(within(dialog()).queryByRole('button', { name: label })).toBeNull();
    }

    expect(within(timeBlock()).queryByRole('button', { name: 'Изменить' })).toBeNull();
    expect(within(timeBlock()).queryByRole('button', { name: 'Удалить' })).toBeNull();

    // The rest of the block is still there and still readable.
    expect(within(dialog()).getByText('Затрачено')).toBeInTheDocument();
    expect(within(dialog()).getByText('Вчера')).toBeInTheDocument();

    // Clicking the disabled input writes nothing.
    await user.click(within(dialog()).getByLabelText('Оценка'));

    expect(within(dialog()).queryByRole('button', { name: '2 ч' })).toBeNull();
  });

  it('lists and adds entries', async () => {
    // AC-13: the API order with «Вчера», the two chips that add up, and the
    // create that posts the date, the minutes and the note and clears the fields.
    const served = serveTimeBlock();
    const user = userEvent.setup({ delay: null });

    await openModal();

    const block = dialog();

    expect(within(block).getByText('Вчера')).toBeInTheDocument();

    // The date defaults to today in the Owner time zone, which P-7 shows as
    // «Сегодня».
    expect(within(addForm()).getByRole('button', { name: 'Дата' })).toHaveTextContent('Сегодня');

    // AC-13: «+15 мин» then «+1 ч» adds up to «1 ч 15 мин».
    await user.click(within(block).getByRole('button', { name: '+15 мин' }));
    expect(formDuration()).toHaveValue('15 мин');

    await user.click(within(block).getByRole('button', { name: '+1 ч' }));
    expect(formDuration()).toHaveValue('1 ч 15 мин');

    await user.type(formNote(), 'Черновик');
    await user.click(within(addForm()).getByRole('button', { name: 'Добавить' }));

    await waitFor(() => {
      expect(served.creates).toEqual([{ workDate: '2026-10-14', minutes: 75, note: 'Черновик' }]);
    });

    // The duration and the note are cleared; the date stays.
    await waitFor(() => {
      expect(formDuration()).toHaveValue('');
    });
    expect(formNote()).toHaveValue('');
    expect(within(addForm()).getByRole('button', { name: 'Дата' })).toHaveTextContent('Сегодня');
  });

  it('rejects invalid durations', async () => {
    // AC-14: the P-9 message of every value the grammar or the range rejects, and
    // no request at all.
    const served = serveTimeBlock();
    const user = userEvent.setup({ delay: null });

    await openModal();

    for (const value of ['0', 'abc', '25ч']) {
      await user.clear(formDuration());
      await user.type(formDuration(), value);
      await user.click(within(addForm()).getByRole('button', { name: 'Добавить' }));

      expect(
        await within(addForm()).findByText('Введите время, например 1ч 30м'),
      ).toBeInTheDocument();
    }

    // An empty duration is no request either.
    await user.clear(formDuration());
    await user.click(within(addForm()).getByRole('button', { name: 'Добавить' }));

    expect(served.creates).toHaveLength(0);
  });

  it('archived task has no form', async () => {
    // AC-12: brief 8.1 — an Archived Task has no add form at all.
    serveTimeBlock({ ...task105, completedAt: NOW, archivedAt: NOW });

    await openModal();

    expect(within(dialog()).queryByText('Добавить время')).toBeNull();
    expect(within(dialog()).queryByTestId('time-entry-form')).toBeNull();
  });
});
