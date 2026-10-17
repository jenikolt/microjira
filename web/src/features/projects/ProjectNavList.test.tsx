import { notifications } from '@mantine/notifications';
import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import type { Board, Project } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';
import { useMoveProjectOptimistic } from './reorder';

/** The three Projects of P-2's sidebar; only two of them are Overdue. */
const projects: Project[] = [
  {
    id: 1,
    name: 'Дом',
    description: '',
    color: 'teal',
    position: 0,
    overdueCount: 1,
    createdAt: 1,
    updatedAt: 1,
  },
  {
    id: 2,
    name: 'Работа',
    description: '',
    color: 'blue',
    position: 1,
    overdueCount: 0,
    createdAt: 1,
    updatedAt: 1,
  },
  {
    id: 3,
    name: 'Ремонт',
    description: '',
    color: 'orange',
    position: 2,
    overdueCount: 12,
    createdAt: 1,
    updatedAt: 1,
  },
];

/** The list every test of this file starts from. */
function serveProjects(): void {
  server.use(http.get('/api/v1/projects', () => HttpResponse.json(projects)));
}

/** The Board of one Project: its header title comes from `getBoard` (011). */
function serveBoard(projectId: number): void {
  const project = projects.find((item) => item.id === projectId) as Project;
  const board: Board = { project, columns: [], cards: [] };

  server.use(http.get(`/api/v1/projects/${projectId}/board`, () => HttpResponse.json(board)));
}

/** The order of the Project links as the sidebar draws them. */
function projectLinks(): string[] {
  return screen
    .queryAllByRole('link', { name: /^(Дом|Работа|Ремонт)/ })
    .map((link) => link.textContent?.replace(/\d+$/, '') ?? '');
}

afterEach(() => {
  notifications.clean();
});

describe('ProjectNavList', () => {
  it('lists projects with badges and active state', async () => {
    serveProjects();
    serveBoard(2);

    const board = renderRoute('/projects/2');

    // 1 s is the testing-library default and flakes on this loaded machine (see the 20 s
    // vitest testTimeout); the assertion itself is unchanged.
    const work = await screen.findByRole('link', { name: /^Работа/ }, { timeout: 5000 });

    expect(projectLinks()).toEqual(['Дом', 'Работа', 'Ремонт']);
    expect(work).toHaveAttribute('aria-current', 'page');

    // A badge only for an Overdue Project (P-2).
    expect(within(screen.getByRole('link', { name: /^Дом/ })).getByText('1')).toBeInTheDocument();
    expect(
      within(screen.getByRole('link', { name: /^Ремонт/ })).getByText('12'),
    ).toBeInTheDocument();
    expect(within(work).queryByText('0')).toBeNull();

    board.unmount();

    // The link has no `end`, so it stays active on the Archive of its Project.
    renderRoute('/projects/2/archive');

    expect(await screen.findByRole('link', { name: /^Работа/ })).toHaveAttribute(
      'aria-current',
      'page',
    );
  });

  it('enter opens the project', async () => {
    serveProjects();
    serveBoard(1);

    const user = userEvent.setup();
    const { router } = renderRoute('/');

    const home = await screen.findByRole('link', { name: /^Дом/ });

    act(() => home.focus());
    await user.keyboard('{Enter}');

    // Enter follows the link: it never starts a drag (A-14.8).
    expect(router.state.location.pathname).toBe('/projects/1');
  });

  it('rolls back a failed move', async () => {
    const conflict = {
      type: 'about:blank',
      title: 'Conflict',
      status: 409,
      code: 'anchor_not_found',
    };

    server.use(
      http.get('/api/v1/projects', () => HttpResponse.json(projects)),
      http.post('/api/v1/projects/:projectId/move', async () => {
        await new Promise((resolve) => setTimeout(resolve, 50));

        return HttpResponse.json(conflict, { status: 409 });
      }),
    );

    const { queryClient } = renderRoute('/');

    await screen.findByRole('link', { name: /^Дом/ });

    const { result } = renderHook(() => useMoveProjectOptimistic(), {
      wrapper: ({ children }) => (
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      ),
    });

    await act(async () => {
      result.current.move(1, { placement: 'after', afterProjectId: 2 });
    });

    // The cache holds the new order while the request runs (A-14.3).
    expect(ids(queryClient.getQueryData(getListProjectsQueryKey()))).toEqual([2, 1, 3]);

    // The 409 restores the order it found and shows the A-7 message.
    expect(await screen.findByText('Порядок изменился, повторите действие')).toBeInTheDocument();

    await waitFor(() => {
      expect(ids(queryClient.getQueryData(getListProjectsQueryKey()))).toEqual([1, 2, 3]);
    });
    await waitFor(() => {
      expect(projectLinks()).toEqual(['Дом', 'Работа', 'Ремонт']);
    });
  });

  it('reports a list failure', async () => {
    server.use(
      http.get('/api/v1/projects', () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Internal', status: 500, code: 'internal' },
          { status: 500 },
        ),
      ),
    );

    renderRoute('/');

    expect(await screen.findByText('Ошибка сервера')).toBeInTheDocument();
    expect(projectLinks()).toEqual([]);
    expect(screen.getByText('Проекты')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Проект' })).toBeInTheDocument();
  });
});

/** ids answers the ids of a cached list. */
function ids(list: Project[] | undefined): number[] {
  return (list ?? []).map((project) => project.id);
}
