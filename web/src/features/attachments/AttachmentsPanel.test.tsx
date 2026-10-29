// AttachmentsPanel.test.tsx proves the «Вложения» panel of P-11 (AC-14, AC-18)
// through 003's render helper: the grid with names and sizes, «Добавить» that
// leaves the Description alone, the delete popover with the P-11 text and its
// flush, the lightbox and the read-only Archived Task, plus the 100 cap and the
// one-notification-per-file rule.
import { notifications } from '@mantine/notifications';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useGetTask } from '../../api/gen/endpoints/tasks/tasks';
import type { Attachment, ErrorCode, Problem, Task, TaskPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import { useTaskAutosave } from '../task/useTaskAutosave';
import { AttachmentsPanel } from './AttachmentsPanel';

const taskPath = '/api/v1/tasks/105';
const attachmentsPath = '/api/v1/tasks/105/attachments';

/** task105 is the Task of the modal in test form (015's fixture). */
function task105({
  attachmentCount = 0,
  archivedAt = null,
}: {
  attachmentCount?: number;
  archivedAt?: number | null;
} = {}): Task {
  return {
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
    attachmentCount,
    timeEntryCount: 1,
    muted: false,
    completedAt: archivedAt === null ? null : archivedAt,
    archivedAt,
    version: 1,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
    tagIds: [],
    importance: null,
    effectiveImportance: 'normal',
    planDate: null,
    recurrence: null,
  };
}

/** attachment is one row of `listAttachments` with the fields the panel shows. */
function attachment(
  id: number,
  fileName: string,
  sizeBytes: number,
  usedInDescription = false,
): Attachment {
  return {
    id,
    taskId: 105,
    fileName,
    contentType: 'image/png',
    sizeBytes,
    width: 140,
    height: 93,
    url: `/api/v1/attachments/${id}`,
    usedInDescription,
    createdAt: 1791100800000,
  };
}

/** The RFC 9457 body of one error (A-7). */
function problem(code: ErrorCode, status: number): Problem {
  return { type: 'about:blank', title: code, status, code };
}

/** What `serve` offers the test: the requests that arrived, in order. */
interface Served {
  events: string[];
  patches: TaskPatch[];
  posts: string[];
  deletes: number[];
}

/**
 * serve answers the page of the panel: the Task, its Attachments, the Description
 * saves, the uploads and the delete. Every mutation answers the way the server
 * does, so the panel's cache writes are the real ones.
 */
function serve({
  initialList = [],
  initialTask = task105(),
}: {
  initialList?: Attachment[];
  initialTask?: Task;
} = {}): Served {
  let task = initialTask;
  let list = initialList;
  const events: string[] = [];
  const patches: TaskPatch[] = [];
  const posts: string[] = [];
  const deletes: number[] = [];

  server.use(
    http.get(taskPath, () => HttpResponse.json(task)),
    http.get(attachmentsPath, () => HttpResponse.json(list)),
    http.patch(taskPath, async ({ request }) => {
      const body = (await request.json()) as TaskPatch;
      patches.push(body);
      task = { ...task, ...body, version: task.version + 1 };
      events.push('patch');

      return HttpResponse.json(task);
    }),
    http.post(attachmentsPath, () => {
      const created = attachment(42 + posts.length, 'новое.png', 1024);
      posts.push(created.url);
      list = [...list, created];
      events.push('post');

      return HttpResponse.json(created, { status: 201 });
    }),
    http.delete('/api/v1/attachments/:attachmentId', ({ params }) => {
      const id = Number(params.attachmentId);
      deletes.push(id);
      list = list.filter((item) => item.id !== id);
      task = { ...task, attachmentCount: list.length, version: task.version + 1 };
      events.push('delete');

      return HttpResponse.json(task);
    }),
  );

  return { events, patches, posts, deletes };
}

/**
 * Harness mounts the panel of Task 105 with 015's autosave engine and shows the
 * Task version the cache holds, so a test can see the cache write.
 */
function Harness({ task, flushDescription }: { task: Task; flushDescription: () => void }) {
  const autosave = useTaskAutosave(task);
  const query = useGetTask(105);
  const loaded = query.data ?? task;

  return (
    <>
      <span data-testid="version">{loaded.version}</span>
      <AttachmentsPanel task={loaded} autosave={autosave} flushDescription={flushDescription} />
    </>
  );
}

/** The hidden `input[type=file]` of the `FileButton` behind «Добавить». */
function uploadInput(container: HTMLElement): HTMLInputElement {
  const input = container.querySelector<HTMLInputElement>('input[type="file"]');
  if (input === null) {
    throw new Error('the add input is missing');
  }

  return input;
}

/** The open delete popover, which is not a dialog (brief 9.14). */
function popover(): HTMLElement {
  const element = document.querySelector<HTMLElement>('.mantine-Popover-dropdown');
  if (element === null) {
    throw new Error('the delete popover is missing');
  }

  return element;
}

beforeEach(() => {
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(() => {
  notifications.clean();
});

describe('AttachmentsPanel', () => {
  it('lists and adds', async () => {
    const served = serve({
      initialList: [
        attachment(1, 'макет-лендинга.png', 32 * 1024),
        attachment(2, 'схема.png', 28 * 1024),
      ],
    });
    const { container } = renderWithProviders(
      <Harness task={task105({ attachmentCount: 2 })} flushDescription={vi.fn()} />,
    );

    // AC-14: every file name and its size from brief 12.2.
    expect(await screen.findByText('макет-лендинга.png')).toBeVisible();
    expect(screen.getByText('схема.png')).toBeVisible();
    expect(screen.getByText('32 КБ')).toBeVisible();
    expect(screen.getByText('28 КБ')).toBeVisible();

    // AC-14: «Добавить» posts the file and does not touch the Description.
    fireEvent.change(uploadInput(container), {
      target: { files: [new File([new Uint8Array(8)], 'новое.png', { type: 'image/png' })] },
    });

    await waitFor(() => {
      expect(served.posts).toHaveLength(1);
    });
    expect(await screen.findByText('новое.png')).toBeVisible();
    expect(served.patches).toHaveLength(0);
  });

  it('delete with popover', async () => {
    const served = serve({ initialList: [attachment(42, 'кран.png', 24 * 1024, true)] });
    const flush = vi.fn(() => {
      served.events.push('flush');
    });
    const user = userEvent.setup();

    renderWithProviders(
      <Harness task={task105({ attachmentCount: 1 })} flushDescription={flush} />,
    );

    await screen.findByText('кран.png');
    await user.click(screen.getByRole('button', { name: 'Удалить' }));

    // AC-14: the P-11 sentence shows for an image the Description uses.
    expect(await screen.findByText('Удалить вложение?')).toBeVisible();
    expect(
      screen.getByText('Изображение используется в описании и будет удалено оттуда'),
    ).toBeVisible();

    await user.click(within(popover()).getByRole('button', { name: 'Удалить' }));

    // AC-14: the pending Description is flushed, then the DELETE goes out.
    await waitFor(() => {
      expect(served.deletes).toEqual([42]);
    });
    expect(flush).toHaveBeenCalledTimes(1);
    expect(served.events.slice(0, 2)).toEqual(['flush', 'delete']);

    // AC-14: the answer is written into the Task cache (P-15 sync).
    await waitFor(() => {
      expect(screen.getByTestId('version')).toHaveTextContent('2');
    });
    await waitFor(() => {
      expect(screen.queryByText('кран.png')).toBeNull();
    });
  });

  it('lightbox', async () => {
    serve({ initialList: [attachment(42, 'макет-лендинга.png', 32 * 1024)] });
    renderWithProviders(
      <Harness task={task105({ attachmentCount: 1 })} flushDescription={vi.fn()} />,
    );

    await screen.findByText('макет-лендинга.png');
    fireEvent.click(screen.getByRole('button', { name: 'макет-лендинга.png' }));

    // AC-14: the lightbox is titled with the file name and shows its image.
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('макет-лендинга.png')).toBeVisible();
    expect(within(dialog).getByRole('img')).toHaveAttribute('src', '/api/v1/attachments/42');
    expect(within(dialog).getByRole('button', { name: 'Закрыть' })).toBeVisible();
  });

  it('archived is read-only', async () => {
    const archived = task105({ attachmentCount: 1, archivedAt: 1791100800000 });
    serve({ initialList: [attachment(42, 'кран.png', 24 * 1024)], initialTask: archived });

    renderWithProviders(<Harness task={archived} flushDescription={vi.fn()} />);

    // AC-14: P-13 makes the panel read-only: the title stays, the actions go.
    expect(await screen.findByText('Вложения')).toBeVisible();
    expect(await screen.findByText('кран.png')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Добавить' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Удалить' })).toBeNull();
  });

  it('add disabled at 100', async () => {
    serve({ initialTask: task105({ attachmentCount: 100 }) });
    renderWithProviders(
      <Harness task={task105({ attachmentCount: 100 })} flushDescription={vi.fn()} />,
    );

    // AC-18: P-11 caps a Task at 100 Attachments.
    expect(await screen.findByRole('button', { name: 'Добавить' })).toBeDisabled();
  });

  it('add errors', async () => {
    serve();
    server.use(
      http.post(attachmentsPath, () =>
        HttpResponse.json(problem('payload_too_large', 413), { status: 413 }),
      ),
    );

    const { container } = renderWithProviders(
      <Harness task={task105()} flushDescription={vi.fn()} />,
    );

    fireEvent.change(uploadInput(container), {
      target: {
        files: [
          new File([new Uint8Array(8)], 'a.png', { type: 'image/png' }),
          new File([new Uint8Array(8)], 'b.png', { type: 'image/png' }),
        ],
      },
    });

    // AC-18: one red notification per failed file.
    await waitFor(() => {
      expect(screen.getAllByText('Файл больше 10 МБ')).toHaveLength(2);
    });
  });
});
