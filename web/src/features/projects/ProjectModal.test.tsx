import { notifications } from '@mantine/notifications';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { renderRoute, renderWithProviders } from '../../test/render';
import { ProjectModal } from './ProjectModal';

/** The Project the edit tests start from. */
const project: Project = {
  id: 1,
  name: 'Дом',
  description: 'Квартира',
  color: 'teal',
  position: 0,
  overdueCount: 0,
  createdAt: 1,
  updatedAt: 1,
};

/** The Problem of A-7, with the code and the field errors a test needs. */
function problem(status: number, code: string, errors?: Record<string, string>) {
  return HttpResponse.json(
    { type: 'about:blank', title: 'Test', status, code, errors },
    { status },
  );
}

afterEach(() => {
  notifications.clean();
});

describe('ProjectModal', () => {
  it('creates a project', async () => {
    const user = userEvent.setup();
    const posted: unknown[] = [];

    server.use(
      http.post('/api/v1/projects', async ({ request }) => {
        posted.push(await request.json());

        return HttpResponse.json({ ...project, id: 7, name: 'Дом' }, { status: 201 });
      }),
      http.get('/api/v1/projects/7', () => HttpResponse.json({ ...project, id: 7 })),
    );

    const { router } = renderRoute('/');

    await user.click(await screen.findByRole('button', { name: 'Проект' }));

    expect(await screen.findByText('Новый проект')).toBeInTheDocument();

    const submit = screen.getByRole('button', { name: 'Создать' });

    // The blue swatch is the default of P-2, and an empty name keeps the action
    // button disabled without showing an error (brief 9.1).
    expect(screen.getByRole('button', { name: 'Синий' })).toHaveAttribute('aria-pressed', 'true');
    expect(submit).toBeDisabled();
    expect(screen.getByLabelText('Название')).toHaveFocus();

    await user.type(screen.getByLabelText('Название'), '  Дом  ');

    expect(submit).toBeEnabled();

    await user.click(submit);

    await waitFor(() => {
      expect(posted).toEqual([{ name: 'Дом', description: '', color: 'blue' }]);
    });
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/projects/7');
    });
  });

  it('validates and shows server errors', async () => {
    const user = userEvent.setup();
    const posted: unknown[] = [];

    server.use(
      http.post('/api/v1/projects', async ({ request }) => {
        posted.push(await request.json());

        if (posted.length === 1) {
          return problem(409, 'name_taken');
        }

        return problem(400, 'validation_failed', { name: 'too_long' });
      }),
    );

    renderRoute('/');

    await user.click(await screen.findByRole('button', { name: 'Проект' }));

    const name = screen.getByLabelText('Название');

    await user.type(name, 'Работа');
    await user.click(screen.getByRole('button', { name: 'Создать' }));

    // 409 name_taken stays in the form (brief 9.6, 12.2).
    expect(await screen.findByText('Проект с таким названием уже есть')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Создать' }));

    // A 400 with `errors.name = too_long` becomes the field message of A-7.
    expect(await screen.findByText('Слишком длинное значение')).toBeInTheDocument();
    expect(posted).toHaveLength(2);

    await user.clear(name);
    await user.type(name, 'Д'.repeat(61));
    await user.click(screen.getByRole('button', { name: 'Создать' }));

    expect(await screen.findByText('Слишком длинное значение')).toBeInTheDocument();
    expect(posted).toHaveLength(2);
  }, 20000);

  it('edits a project', async () => {
    const user = userEvent.setup();
    const patches: unknown[] = [];
    const onClose = vi.fn();

    server.use(
      http.patch('/api/v1/projects/1', async ({ request }) => {
        patches.push(await request.json());

        return HttpResponse.json({ ...project, description: 'Ремонт' });
      }),
      http.get('/api/v1/projects/1', () => HttpResponse.json(project)),
    );

    renderWithProviders(<ProjectModal opened onClose={onClose} project={project} />);

    expect(await screen.findByText('Редактировать проект')).toBeInTheDocument();
    expect(screen.getByLabelText('Название')).toHaveValue('Дом');
    expect(screen.getByLabelText('Описание')).toHaveValue('Квартира');
    expect(screen.getByRole('button', { name: 'Бирюзовый' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );

    await user.clear(screen.getByLabelText('Описание'));
    await user.type(screen.getByLabelText('Описание'), 'Ремонт');
    await user.click(screen.getByRole('button', { name: 'Сохранить' }));

    // Only the changed field travels (P-2, A-7).
    await waitFor(() => {
      expect(patches).toEqual([{ description: 'Ремонт' }]);
    });
    await waitFor(() => {
      expect(onClose).toHaveBeenCalled();
    });
  });

  it('no projects state', async () => {
    const user = userEvent.setup();

    renderRoute('/');

    expect(await screen.findByText('Проектов пока нет')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Создать проект' }));

    expect(await screen.findByText('Новый проект')).toBeInTheDocument();
  });
});
