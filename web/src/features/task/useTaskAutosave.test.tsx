import { notifications } from '@mantine/notifications';
import { act, waitFor } from '@testing-library/react';
import { HttpResponse, http } from 'msw';
import { useEffect } from 'react';
import { afterEach, describe, expect, it } from 'vitest';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Task, TaskPatch } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { createTestQueryClient, renderWithProviders } from '../../test/render';
import { type TaskAutosave, useTaskAutosave } from './useTaskAutosave';

/** Task 105 of the seed: «Починить кран на кухне» of the Project «Дом» (brief 7.7). */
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
  archivedAt: null,
  version: 1,
  createdAt: 1791100800000,
  updatedAt: 1791100800000,
};

const patchUrl = '/api/v1/tasks/105';

/** Holds the engine of the rendered `Probe`, because the tests drive it by hand. */
function Probe({ task, onValue }: { task: Task; onValue: (value: TaskAutosave) => void }) {
  const value = useTaskAutosave(task);

  useEffect(() => {
    onValue(value);
  });

  return null;
}

/** A promise the test resolves by hand, so one request stays in flight. */
function deferred() {
  let resolve!: () => void;
  const promise = new Promise<void>((r) => {
    resolve = r;
  });

  return { promise, resolve };
}

/** renderProbe renders the engine over one Task and hands its API to the test. */
function renderProbe(task: Task = task105, cached: Task = task) {
  const queryClient = createTestQueryClient();
  queryClient.setQueryData(getGetTaskQueryKey(task.id), cached);
  let current: TaskAutosave | null = null;

  const result = renderWithProviders(
    <Probe
      task={task}
      onValue={(value) => {
        current = value;
      }}
    />,
    { queryClient },
  );

  return {
    ...result,
    api: (): TaskAutosave => {
      if (current === null) {
        throw new Error('the engine did not render');
      }

      return current;
    },
  };
}

afterEach(() => {
  notifications.clean();
});

describe('useTaskAutosave', () => {
  it('AC-7 merges queued patches', async () => {
    const bodies: TaskPatch[] = [];
    const gate = deferred();
    server.use(
      http.patch(patchUrl, async ({ request }) => {
        const body = (await request.json()) as TaskPatch;
        bodies.push(body);

        if (bodies.length === 1) {
          await gate.promise;
        }

        return HttpResponse.json({ ...task105, ...body, version: 2 });
      }),
    );

    const { api } = renderProbe();

    await act(async () => {
      void api().save({ title: 'Первое' });
    });

    await waitFor(() => {
      expect(bodies).toHaveLength(1);
    });

    // Both saves arrive while the first request is in flight: one next request.
    await act(async () => {
      void api().save({ description: 'Второе' });
      void api().save({ muted: true });
    });

    gate.resolve();

    await waitFor(() => {
      expect(bodies).toHaveLength(2);
    });
    expect(bodies[0]).toEqual({ title: 'Первое', version: 1 });
    expect(bodies[1]).toEqual({ description: 'Второе', muted: true, version: 2 });
  });

  it('AC-7 runExclusive waits for the queue', async () => {
    const order: string[] = [];
    const gate = deferred();
    server.use(
      http.patch(patchUrl, async ({ request }) => {
        const body = (await request.json()) as TaskPatch;
        order.push('save');

        if (order.length === 1) {
          await gate.promise;
        }

        return HttpResponse.json({ ...task105, ...body, version: 2 });
      }),
    );

    const { api } = renderProbe();

    await act(async () => {
      void api().save({ muted: true });
    });
    await waitFor(() => {
      expect(order).toEqual(['save']);
    });

    let exclusive: Promise<number> | null = null;
    await act(async () => {
      exclusive = api().runExclusive(async () => {
        order.push('exclusive');

        return 42;
      });
    });

    // The move waits: the save is still on the wire.
    expect(order).toEqual(['save']);

    const result = await act(async () => {
      gate.resolve();

      return exclusive;
    });

    expect(result).toBe(42);
    expect(order).toEqual(['save', 'exclusive']);
  });

  it('AC-7 baseVersion override', async () => {
    const bodies: TaskPatch[] = [];
    server.use(
      http.patch(patchUrl, async ({ request }) => {
        const body = (await request.json()) as TaskPatch;
        bodies.push(body);

        return HttpResponse.json({ ...task105, ...body, version: body.version + 1 });
      }),
    );

    // The cache holds version 2 while the engine was built for version 1 (016
    // restores a sessionStorage draft this way, so a stale draft conflicts).
    const { api } = renderProbe(task105, { ...task105, version: 2 });

    await act(async () => {
      await api().save({ title: 'Черновик' }, { baseVersion: 1 });
    });

    expect(bodies[0]).toEqual({ title: 'Черновик', version: 1 });

    // The next request without an override takes the newest version again.
    await act(async () => {
      await api().save({ muted: true });
    });

    expect(bodies[1]).toEqual({ muted: true, version: 2 });
  });
});
