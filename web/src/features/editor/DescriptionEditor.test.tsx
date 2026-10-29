import { notifications } from '@mantine/notifications';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import type { MutableRefObject } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/fetcher';
import { getGetTaskQueryKey, useGetTask } from '../../api/gen/endpoints/tasks/tasks';
import type { Attachment, ErrorCode, Problem, Task, TaskPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import { MAX_IMAGE_BYTES } from '../attachments/uploadRules';
import { useTaskAutosave } from '../task/useTaskAutosave';
import { DescriptionEditor } from './DescriptionEditor';
import { clearDraft, readDraft, writeDraft } from './descriptionDraft';

/**
 * uploadMock replaces the generated `uploadAttachment` in these tests only: the
 * limiter and the cache writes of `useAttachmentUpload` stay the real code, and
 * no multipart body crosses jsdom (see `serveUploads`).
 */
const uploadMock = vi.hoisted(() => vi.fn());

vi.mock('../../api/gen/endpoints/attachments/attachments', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('../../api/gen/endpoints/attachments/attachments')>();

  return { ...actual, uploadAttachment: uploadMock };
});

const taskPath = '/api/v1/tasks/105';

/** Seed Description B of «Починить кран на кухне» (seed.md). */
const SEED_B =
  'Капает кран на кухне, нужен новый картридж 35 мм.\n\n- [x] Купить картридж\n- [ ] Перекрыть воду\n- [ ] Заменить картридж';

/** Task 105 as 015 builds it, with the Description and version of the test's choice. */
function task105(description: string = SEED_B, version = 1): Task {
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
    description,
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
    version,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
    tagIds: [],
    importance: null,
    effectiveImportance: 'normal',
    planDate: null,
    recurrence: null,
  };
}

/** The RFC 9457 body of one error (A-7). */
function problem(code: ErrorCode, status: number, extra: Partial<Problem> = {}): Problem {
  return { type: 'about:blank', title: code, status, code, ...extra };
}

/** What `serve` offers the test: the PATCH bodies, the server Task and its answer. */
interface Served {
  bodies: TaskPatch[];
  setTask: (task: Task) => void;
  /** The next PATCH answers this Problem instead of saving. */
  failWith: (problem: Problem | null) => void;
  /** The next PATCH waits on the wire until `release()`. */
  release: () => void;
}

/**
 * serve answers `getTask` and `updateTask` the way the server does: every PATCH lands
 * in `bodies`, merges into the Task and raises its `version` (013).
 */
function serve(initial: Task = task105(), { hold = false } = {}): Served {
  let current = initial;
  let failure: Problem | null = null;
  let release: () => void = () => {};
  const bodies: TaskPatch[] = [];
  const gate = hold
    ? new Promise<void>((resolve) => {
        release = resolve;
      })
    : Promise.resolve();

  server.use(
    http.get(taskPath, () => HttpResponse.json(current)),
    http.patch(taskPath, async ({ request }) => {
      const body = (await request.json()) as TaskPatch;
      bodies.push(body);
      await gate;

      if (failure !== null) {
        return HttpResponse.json(failure, { status: failure.status ?? 500 });
      }

      current = { ...current, ...body, version: current.version + 1 };

      return HttpResponse.json(current);
    }),
  );

  return {
    bodies,
    setTask: (task) => {
      current = task;
    },
    failWith: (next) => {
      failure = next;
    },
    release: () => {
      release();
    },
  };
}

const noop = (): void => {};

interface HarnessProps {
  flushRef?: MutableRefObject<(() => void) | null>;
  onEditingChange?: (editing: boolean) => void;
}

/** Editor mounts `DescriptionEditor` on a Task with 015's autosave engine. */
function Editor({ task, ...props }: { task: Task } & HarnessProps) {
  const autosave = useTaskAutosave(task);

  return (
    <DescriptionEditor
      task={task}
      autosave={autosave}
      onEditingChange={props.onEditingChange ?? noop}
      flushRef={props.flushRef}
    />
  );
}

/** Harness is the Description editor of Task 105, loaded the way the Task modal does. */
function Harness(props: HarnessProps) {
  const query = useGetTask(105);

  return query.data === undefined ? null : <Editor task={query.data} {...props} />;
}

/** renderEditor opens the editor of Task 105 and returns its content element. */
async function renderEditor(props: HarnessProps = {}) {
  const result = renderWithProviders(<Harness {...props} />, { route: '/projects/1?task=105' });
  const content = await screen.findByRole('textbox');

  return { ...result, content };
}

/** typeInto replaces the whole Description with `text`; no mouse, jsdom has no layout. */
async function typeInto(content: HTMLElement, text: string): Promise<void> {
  const user = userEvent.setup({ delay: null });
  content.focus();
  await user.keyboard('{Control>}a{/Control}');
  await user.keyboard(text);
}

/** past waits out the 1 s debounce of P-15 inside `act`. */
async function past(): Promise<void> {
  await act(async () => {
    vi.advanceTimersByTime(1100);
  });
}

/** The toolbar of the editor: Mantine's `mantine-RichTextEditor-toolbar` (A-14.10). */
function toolbar(): HTMLElement {
  const element = document.querySelector<HTMLElement>('.mantine-RichTextEditor-toolbar');
  if (element === null) {
    throw new Error('the editor toolbar is missing');
  }

  return element;
}

/** The hidden `input[type=file]` of the `RichTextEditor.ImageUpload` control. */
function uploadInput(): HTMLInputElement {
  const input = toolbar().querySelector<HTMLInputElement>('input[type="file"]');
  if (input === null) {
    throw new Error('the image upload input is missing');
  }

  return input;
}

/** png returns one File the P-11 client checks accept. */
function png(name = 'кран.png', bytes = 8): File {
  return new File([new Uint8Array(bytes)], name, { type: 'image/png' });
}

/** choose puts files into the upload control the way the OS dialog does. */
function choose(...files: File[]): void {
  fireEvent.change(uploadInput(), { target: { files } });
}

/** What `serveUploads` offers: every posted file, the gates and the peak. */
interface ServedUploads {
  names: string[];
  gates: (() => void)[];
  peak: () => number;
}

/**
 * serveUploads answers the generated `uploadAttachment` with a new Attachment
 * per call, so a test can watch the three-at-a-time limiter without a real
 * multipart body: jsdom aborts a FormData request whose MSW handler answers
 * late (Premature close), and the limiter is what AC-12 checks here. The HTTP
 * path itself is covered by internal/httpapi.
 */
function serveUploads({
  hold = false,
  failure = null,
}: {
  hold?: boolean;
  failure?: Problem | null;
} = {}): ServedUploads {
  const names: string[] = [];
  const gates: (() => void)[] = [];
  let active = 0;
  let peak = 0;
  let nextId = 42;

  uploadMock.mockImplementation(async (taskId: number, body: { file: File }) => {
    names.push(body.file.name);
    active += 1;
    peak = Math.max(peak, active);

    if (hold) {
      await new Promise<void>((resolve) => {
        gates.push(resolve);
      });
    }

    active -= 1;

    if (failure !== null) {
      throw new ApiError(failure.status ?? 500, failure.code, failure);
    }

    const id = nextId;
    nextId += 1;

    return {
      id,
      taskId,
      fileName: body.file.name,
      contentType: 'image/png',
      sizeBytes: body.file.size,
      width: 1,
      height: 1,
      url: `/api/v1/attachments/${id}`,
      usedInDescription: false,
      createdAt: 1791100800000,
    } satisfies Attachment;
  });

  return { names, gates, peak: () => peak };
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  mockMatchMedia((query) => query === '(min-width: 48em)');
  sessionStorage.clear();
  uploadMock.mockReset();
  // jsdom has no object URLs; the upload extension creates a blob preview.
  vi.stubGlobal(
    'URL',
    Object.assign(class extends URL {}, {
      createObjectURL: vi.fn(() => 'blob:test'),
      revokeObjectURL: vi.fn(),
    }),
  );
});

afterEach(() => {
  sessionStorage.clear();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  notifications.clean();
});

describe('DescriptionEditor', () => {
  it('toolbar', async () => {
    serve();
    await renderEditor();

    // AC-3: the P-10 controls in the P-10 order, with Russian labels, and the
    // P-11 image upload after the table one (017).
    const labels = within(toolbar())
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label'));

    expect(labels).toEqual([
      'Жирный',
      'Курсив',
      'Зачёркнутый',
      'Код',
      'Заголовок 1',
      'Заголовок 2',
      'Заголовок 3',
      'Маркированный список',
      'Нумерованный список',
      'Чек-лист',
      'Цитата',
      'Блок кода',
      'Ссылка',
      'Вставить таблицу',
      'Вставить изображение',
      'Отменить',
      'Вернуть',
    ]);

    // AC-3: each cell of the size grid is named «Вставить таблицу {c} × {r}».
    const user = userEvent.setup({ delay: null });
    await user.click(within(toolbar()).getByRole('button', { name: 'Вставить таблицу' }));

    expect(await screen.findByRole('button', { name: 'Вставить таблицу 2 × 3' })).toBeVisible();
  });

  it('raw html as text', async () => {
    serve(task105('a <b>bold</b> c'));
    const { content } = await renderEditor();

    // AC-4: recognized HTML never becomes rich text (P-10).
    expect(content.textContent).toContain('<b>bold</b>');
    expect(content.querySelector('strong')).toBeNull();
  });

  it('safe links', async () => {
    serve(task105('[x](https://example.com) и [bad](javascript:alert(1))'));
    const open = vi.spyOn(window, 'open').mockImplementation(() => null);
    const { content } = await renderEditor();

    // AC-5: `target` and `rel` of a P-10 link, and what a click does.
    const [safe, bad] = content.querySelectorAll('a');
    expect(safe).toHaveAttribute('href', 'https://example.com');
    expect(safe).toHaveAttribute('target', '_blank');
    expect(safe).toHaveAttribute('rel', 'noopener noreferrer');

    fireEvent.click(safe as HTMLAnchorElement);
    expect(open.mock.calls).toEqual([['https://example.com', '_blank', 'noopener,noreferrer']]);

    // AC-5: a disallowed scheme renders inert and opens nothing.
    expect(bad).toHaveAttribute('href', '');
    fireEvent.click(bad as HTMLAnchorElement);
    expect(open).toHaveBeenCalledTimes(1);
    open.mockRestore();
  });

  it('debounced save and flush on close', async () => {
    const served = serve();
    const { content, unmount } = await renderEditor();

    // AC-6: nothing before 1000 ms, one PATCH with the new Description at 1000 ms.
    await typeInto(content, 'Новое');
    expect(served.bodies).toHaveLength(0);
    await past();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(served.bodies[0]).toEqual({ description: 'Новое', version: 1 });

    // AC-6: closing the modal with a pending change sends it at once.
    await typeInto(content, 'Ещё');
    unmount();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(2);
    });
    expect(served.bodies[1]).toEqual({ description: 'Ещё', version: 2 });
  });

  it('unchanged document saves nothing', async () => {
    const served = serve();
    const { content } = await renderEditor();

    // AC-6: focus, blur and the debounce leave an untouched Description alone.
    content.focus();
    content.blur();
    await past();
    expect(served.bodies).toHaveLength(0);
  });

  it('checklist toggle saves', async () => {
    const served = serve();
    const { content } = await renderEditor();

    // AC-7: the checkbox of «Перекрыть воду» in seed Description B (P-10).
    const box = within(content).getByRole('checkbox', {
      name: 'Task item checkbox for Перекрыть воду',
    });
    fireEvent.click(box);
    await past();

    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(served.bodies[0]?.description).toContain('- [x] Перекрыть воду');
  });

  it('server sync respects focus', async () => {
    const served = serve();
    const { content, queryClient } = await renderEditor();

    // AC-8: a refetched Description does not replace the text the Owner is editing.
    content.focus();
    await past();
    served.setTask(task105('Текст из другого окна', 2));
    await act(async () => {
      await queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(105) });
    });
    expect(content.textContent).toContain('Капает кран на кухне');

    // AC-8: once nothing is being typed, the server Description wins (P-15).
    content.blur();
    served.setTask(task105('Текст после фокуса', 3));
    await act(async () => {
      await queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(105) });
    });
    await waitFor(() => {
      expect(content.textContent).toContain('Текст после фокуса');
    });
  });

  it('draft restore keeps base version', async () => {
    const served = serve(task105(SEED_B, 2));
    served.failWith(problem('version_conflict', 409, { currentVersion: 2 }));
    writeDraft(105, { markdown: 'черновик', baseVersion: 1 });
    const { content } = await renderEditor();

    // AC-9: the draft is shown and sent with the version it was edited against.
    expect(content.textContent).toContain('черновик');
    await waitFor(() => {
      expect(served.bodies).toEqual([{ description: 'черновик', version: 1 }]);
    });
  });

  it('draft cleared after save', async () => {
    const served = serve(task105(), { hold: true });
    const { content } = await renderEditor();

    // AC-10: the text waits in sessionStorage while the answer is on the wire.
    await typeInto(content, 'Черновик описания');
    await past();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(readDraft(105)).toEqual({ markdown: 'Черновик описания', baseVersion: 1 });

    // AC-10: once the server holds it, the draft is gone.
    await act(async () => {
      served.release();
    });
    await waitFor(() => {
      expect(readDraft(105)).toBeNull();
    });
  });

  it('draft survives 401', async () => {
    const served = serve();
    served.failWith(problem('unauthorized', 401));
    const { content } = await renderEditor();

    // AC-11: the session ended; the text stays in the draft for the login redirect (P-17).
    await typeInto(content, 'Не потерять');
    await past();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(readDraft(105)?.markdown).toBe('Не потерять');
    clearDraft(105);
  });

  it('image upload', async () => {
    const served = serve();
    const uploads = serveUploads();
    await renderEditor();

    // AC-12: the toolbar control posts the file and inserts the Attachment URL.
    choose(png());

    await waitFor(() => {
      expect(uploads.names).toEqual(['кран.png']);
    });
    await past();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });
    expect(served.bodies[0]?.description).toContain('![кран.png](/api/v1/attachments/42)');
  });

  it('pending upload is not saved', async () => {
    const served = serve();
    const uploads = serveUploads({ hold: true });
    await renderEditor();

    // AC-12: the blob preview is not Markdown, so a save while the upload is on
    // the wire never carries `blob:`.
    choose(png());
    await waitFor(() => {
      expect(uploads.names).toHaveLength(1);
    });
    await past();

    for (const body of served.bodies) {
      expect(body.description ?? '').not.toContain('blob:');
    }

    // AC-12: once the server answered, the Description holds the URL.
    await act(async () => {
      uploads.gates.shift()?.();
    });
    await past();
    await waitFor(() => {
      expect(served.bodies.at(-1)?.description).toContain('![кран.png](/api/v1/attachments/42)');
    });

    for (const body of served.bodies) {
      expect(body.description ?? '').not.toContain('blob:');
    }
  });

  it('three parallel uploads', async () => {
    const served = serve();
    const uploads = serveUploads({ hold: true });
    await renderEditor();

    // AC-12: six files of one choice run three at a time, in order.
    choose(png('1.png'), png('2.png'), png('3.png'), png('4.png'), png('5.png'), png('6.png'));

    await waitFor(() => {
      expect(uploads.names).toHaveLength(3);
    });
    expect(uploads.peak()).toBe(3);

    for (let released = 0; released < 6; released += 1) {
      await waitFor(() => {
        expect(uploads.gates.length).toBeGreaterThan(0);
      });
      await act(async () => {
        uploads.gates.shift()?.();
      });
    }

    await waitFor(() => {
      expect(uploads.names).toHaveLength(6);
    });
    expect(uploads.peak()).toBeLessThanOrEqual(3);

    await past();
    await waitFor(() => {
      expect(served.bodies.length).toBeGreaterThan(0);
    });
  });

  it('same image twice', async () => {
    const served = serve();
    const uploads = serveUploads();
    await renderEditor();

    // P-11: pasting the same image twice creates two Attachments.
    choose(png());
    await waitFor(() => {
      expect(uploads.names).toHaveLength(1);
    });
    choose(png());
    await waitFor(() => {
      expect(uploads.names).toHaveLength(2);
    });

    await past();
    await waitFor(() => {
      expect(served.bodies).toHaveLength(1);
    });

    const images = (served.bodies[0]?.description ?? '').match(/!\[кран\.png\]/g) ?? [];
    expect(images).toHaveLength(2);
  });

  it('upload errors', async () => {
    serve();
    const uploads = serveUploads({ failure: problem('unsupported_media_type', 415) });
    await renderEditor();

    // AC-13: the client refuses an 11 MB file and sends nothing.
    choose(png('большой.png', MAX_IMAGE_BYTES + 1));
    expect(await screen.findByText('Файл больше 10 МБ')).toBeVisible();
    expect(uploads.names).toHaveLength(0);

    // AC-13: a 415 answer shows the P-11 text and the placeholder goes in 3 s.
    choose(png());
    expect(
      await screen.findByText('Формат не поддерживается. Можно PNG, JPEG, GIF, WebP'),
    ).toBeVisible();

    expect(document.querySelector('[data-upload-error]')).not.toBeNull();

    await act(async () => {
      vi.advanceTimersByTime(3100);
    });

    await waitFor(() => {
      expect(document.querySelector('[data-upload-error]')).toBeNull();
    });

    await past();
  });

  it('image control disabled at 100', async () => {
    serve({ ...task105(), attachmentCount: 100 });
    await renderEditor();

    // AC-17: P-11 caps a Task at 100 Attachments.
    expect(screen.getByRole('button', { name: 'Вставить изображение' })).toBeDisabled();
  });
});
