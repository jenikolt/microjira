import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { DayPlan } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import { AppLayout } from './AppLayout';
import { HeaderActions, HeaderTitle, PageTitle, type RouteHandle } from './HeaderTitle';

describe('AppLayout', () => {
  it('unknown path shows the not-found page', async () => {
    renderRoute('/nope');

    // 008: the route content mounts only after the guard checked the session.
    expect(await screen.findByText('Страница не найдена')).toBeInTheDocument();
    expect(screen.getByText('microjira')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
    expect(document.querySelectorAll('[aria-current="page"]')).toHaveLength(0);
  });

  it('static titles and active item', async () => {
    const agenda = renderRoute('/');
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Сроки');
    expect(screen.getByRole('link', { name: 'Сроки' })).toHaveAttribute('aria-current', 'page');
    agenda.unmount();

    const timesheet = renderRoute('/time');
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Журнал времени');
    expect(screen.getByRole('link', { name: 'Журнал времени' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(screen.getByRole('link', { name: 'Сроки' })).not.toHaveAttribute('aria-current');
    timesheet.unmount();

    const settings = renderRoute('/settings');
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Настройки');
    expect(screen.getByRole('link', { name: 'Настройки' })).toHaveAttribute('aria-current', 'page');
    settings.unmount();

    renderRoute('/projects/1');
    await screen.findByRole('link', { name: 'Сроки' });
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
    expect(document.querySelectorAll('[aria-current="page"]')).toHaveLength(0);
  });

  it('desktop header is glass only while the page is scrolled', async () => {
    renderRoute('/');
    await screen.findByRole('heading', { level: 1 });
    const header = document.querySelector('header') as HTMLElement;
    expect(header).not.toHaveClass('mj-glass');

    const scrollTo = (y: number) =>
      act(() => {
        Object.defineProperty(window, 'scrollY', { value: y, configurable: true });
        Object.defineProperty(window, 'pageYOffset', { value: y, configurable: true });
        window.dispatchEvent(new Event('scroll'));
      });

    scrollTo(120);
    await waitFor(() => expect(header).toHaveClass('mj-glass'));
    expect(header.style.getPropertyValue('--glass-fill')).toBe('var(--mantine-color-body)');
    expect(header.style.getPropertyValue('--glass-blur')).toBe('24px');
    expect(header.style.getPropertyValue('--glass-shadow')).toBe('none');

    scrollTo(0);
    await waitFor(() => expect(header).not.toHaveClass('mj-glass'));
    expect(header.style.getPropertyValue('--glass-fill')).toBe('');
  });

  it('sidebar items', async () => {
    renderRoute('/');
    const nav = await screen.findByRole('navigation');

    expect(within(nav).getByText('microjira')).toBeInTheDocument();
    expect(within(nav).getByText('Проекты')).toBeInTheDocument();
    // 010: «Проект» opens the create modal of P-2 instead of staying disabled.
    expect(within(nav).getByRole('button', { name: 'Проект' })).toBeEnabled();
    expect(within(nav).getByRole('button', { name: 'Выйти' })).toBeInTheDocument();
  });

  it('plan item', async () => {
    // An empty Day plan of whatever date the page asks for.
    server.use(
      http.get('/api/v1/plan', ({ request }) => {
        const date = new URL(request.url).searchParams.get('date') ?? '';
        const plan: DayPlan = {
          date,
          today: date,
          dateTagIds: [],
          dayCapacityMinutes: 240,
          capacityTotalMinutes: 0,
          planned: [],
          notDone: [],
          draft: null,
          predictedTagIds: [],
        };
        return HttpResponse.json(plan);
      }),
    );

    const agenda = renderRoute('/');
    const nav = await screen.findByRole('navigation');
    const links = within(nav)
      .getAllByRole('link')
      .map((link) => link.textContent);

    // AC-7: «План» right after «Сроки» (brief 6.1), without a Badge.
    expect(links.slice(0, 3)).toEqual(['Сроки', 'План', 'Журнал времени']);

    const plan = within(nav).getByRole('link', { name: 'План' });

    expect(plan).toHaveAttribute('href', '/plan');
    expect(plan.querySelector('.mantine-Badge-root')).toBeNull();
    expect(plan.querySelector('svg.lucide-calendar-days')).not.toBeNull();
    agenda.unmount();

    // Active on `/plan`, with the page title.
    renderRoute('/plan');
    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('План');
    expect(screen.getByRole('link', { name: 'План' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Сроки' })).not.toHaveAttribute('aria-current');
    expect(await screen.findByText('На этот день задач нет')).toBeInTheDocument();
  });

  it('theme menu sets and persists the color scheme', async () => {
    const user = userEvent.setup();
    renderRoute('/');
    const themeButton = await screen.findByRole('button', { name: 'Тема' });

    expect(screen.queryByRole('button', { name: 'Меню' })).toBeNull();

    await user.click(themeButton);
    await user.click(await screen.findByRole('menuitemradio', { name: 'Тёмная' }));

    expect(window.localStorage.getItem('mantine-color-scheme-value')).toBe('dark');
    expect(document.documentElement).toHaveAttribute('data-mantine-color-scheme', 'dark');
  });

  it('burger opens the drawer on mobile and navigation closes it', async () => {
    mockMatchMedia((query) => query.includes('max-width'));
    const user = userEvent.setup();
    const { router } = renderRoute('/');

    const burger = await screen.findByRole('button', { name: 'Меню' });

    expect(screen.queryByRole('button', { name: 'Тема' })).toBeNull();

    await user.click(burger);
    const drawer = await screen.findByRole('dialog');

    expect(within(drawer).getByRole('button', { name: 'Тема' })).toBeInTheDocument();
    expect(within(drawer).getByRole('button', { name: 'Закрыть' })).toBeInTheDocument();
    expect(within(drawer).getByRole('link', { name: 'Сроки' })).toBeInTheDocument();
    // AC-7: the Drawer holds the sidebar, «План» included.
    expect(within(drawer).getByRole('link', { name: 'План' })).toHaveAttribute('href', '/plan');
    expect(within(drawer).getByRole('link', { name: 'Настройки' })).toBeInTheDocument();

    await user.click(within(drawer).getByRole('link', { name: 'Журнал времени' }));

    expect(router.state.location.pathname).toBe('/time');
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  it('header slots', async () => {
    function CustomPage() {
      return (
        <>
          <HeaderTitle>
            <PageTitle>Дом</PageTitle>
          </HeaderTitle>
          <HeaderActions>
            <button type="button">Архив</button>
          </HeaderActions>
        </>
      );
    }

    renderRoute('/custom', {
      routes: [
        {
          element: <AppLayout />,
          children: [
            {
              path: '/custom',
              element: <CustomPage />,
              handle: { titleKey: 'nav.agenda' } satisfies RouteHandle,
            },
          ],
        },
      ],
    });

    const banner = screen.getByRole('banner');
    await waitFor(() =>
      expect(within(banner).getByRole('heading', { level: 1 })).toHaveTextContent('Дом'),
    );
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(within(banner).getByRole('button', { name: 'Архив' })).toBeInTheDocument();
  });
});
