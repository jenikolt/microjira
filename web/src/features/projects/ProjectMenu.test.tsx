import { notifications } from '@mantine/notifications';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it } from 'vitest';
import type { Board, Project } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

/** The Project of the tests (P-2). */
const project: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 0,
  createdAt: 1,
  updatedAt: 1,
};

/** The Board the page header reads: `getBoard` carries the Project (011). */
const board: Board = { project, columns: [], cards: [] };

const notFound = {
  type: 'about:blank',
  title: 'Not Found',
  status: 404,
  code: 'not_found',
};

afterEach(() => {
  notifications.clean();
});

describe('ProjectMenu', () => {
  it('board header and not found', async () => {
    server.use(
      http.get('/api/v1/projects', () => HttpResponse.json([project])),
      http.get('/api/v1/projects/1/board', () => HttpResponse.json(board)),
      http.get('/api/v1/projects/99/board', () => HttpResponse.json(notFound, { status: 404 })),
    );

    const page = renderRoute('/projects/1');

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Дом');
    expect(screen.getByRole('button', { name: 'Действия' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /^Дом/ })).toHaveAttribute('aria-current', 'page');

    page.unmount();

    renderRoute('/projects/99');

    expect(await screen.findByText('Страница не найдена')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
  });

  it('project menu and delete', async () => {
    const user = userEvent.setup();
    let deleted = false;

    server.use(
      http.get('/api/v1/projects', () => HttpResponse.json(deleted ? [] : [project])),
      http.get('/api/v1/projects/1/board', () => HttpResponse.json(board)),
      http.delete('/api/v1/projects/1', () => {
        deleted = true;

        return new HttpResponse(null, { status: 204 });
      }),
      http.patch('/api/v1/projects/1', () => HttpResponse.json(project)),
    );

    const { router } = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // The three items of brief 9.5.
    await user.click(screen.getByRole('button', { name: 'Действия' }));

    expect(
      await screen.findByRole('menuitem', { name: 'Редактировать проект' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Архив' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Удалить проект' })).toBeInTheDocument();

    // «Редактировать проект» opens the modal in edit mode.
    await user.click(screen.getByRole('menuitem', { name: 'Редактировать проект' }));

    expect(await screen.findByText('Редактировать проект')).toBeInTheDocument();
    expect(screen.getByLabelText('Название')).toHaveValue('Дом');

    await user.click(screen.getByRole('button', { name: 'Отмена' }));

    // «Архив» opens the Archive of this Project (021 fills the page).
    await user.click(screen.getByRole('button', { name: 'Действия' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Архив' }));

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/projects/1/archive');
    });

    await user.click(screen.getByRole('link', { name: /^Дом/ }));

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/projects/1');
    });

    // «Удалить проект» asks for the exact name before it deletes (brief 9.7).
    await user.click(await screen.findByRole('button', { name: 'Действия' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Удалить проект' }));

    expect(await screen.findByText('Удалить проект?')).toBeInTheDocument();
    expect(
      screen.getByText('Проект, его задачи, записи времени и вложения будут удалены навсегда.'),
    ).toBeInTheDocument();

    const confirm = screen.getByRole('button', { name: 'Удалить' });

    expect(confirm).toBeDisabled();

    await user.type(screen.getByLabelText('Введите название проекта'), 'До');

    expect(confirm).toBeDisabled();

    await user.type(screen.getByLabelText('Введите название проекта'), 'м');
    await user.click(confirm);

    await waitFor(() => {
      expect(deleted).toBe(true);
    });
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/');
    });

    // The sidebar and the empty state follow the deletion.
    expect(await screen.findByText('Проектов пока нет')).toBeInTheDocument();
  });
});
