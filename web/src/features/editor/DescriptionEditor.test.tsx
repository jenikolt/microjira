import { notifications } from '@mantine/notifications';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import type { MutableRefObject } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { getGetTaskQueryKey, useGetTask } from '../../api/gen/endpoints/tasks/tasks';
import type { ErrorCode, Problem, Task, TaskPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import { useTaskAutosave } from '../task/useTaskAutosave';
import { DescriptionEditor } from './DescriptionEditor';
import { clearDraft, readDraft, writeDraft } from './descriptionDraft';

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

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  mockMatchMedia((query) => query === '(min-width: 48em)');
  sessionStorage.clear();
});

afterEach(() => {
  sessionStorage.clear();
  vi.useRealTimers();
  notifications.clean();
});

describe('DescriptionEditor', () => {
  it('toolbar', async () => {
    serve();
    await renderEditor();

    // AC-3: the P-10 controls in the P-10 order, with Russian labels, and no image
    // upload before 017.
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
      'Отменить',
      'Вернуть',
    ]);
    expect(screen.queryByRole('button', { name: 'Вставить изображение' })).toBeNull();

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
});
