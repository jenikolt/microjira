import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { type ReactNode, useState } from 'react';
import { useLocation } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Agenda, Board, Project, Settings, Timesheet } from '../../api/gen/model';
import { AppLayout } from '../../components/AppShell/AppLayout';
import { AgendaPage } from '../../features/agenda/AgendaPage';
import { BoardPage } from '../../features/board/BoardPage';
import { MobileBoardSearch } from '../../features/board/MobileBoardSearch';
import { OwnerTimeZoneProvider } from '../../features/settings/ownerTimeZone';
import { TimesheetPage } from '../../features/timesheet/TimesheetPage';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { renderRoute, renderWithProviders } from '../../test/render';
import { mockViewport } from '../../test/viewport';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

const boardPath = '/api/v1/projects/1/board';
const searchPath = '/api/v1/projects/1/search';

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

/** The «Дом» Project of brief 7.7, as the sidebar lists it (P-2). */
const project: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 1,
  createdAt: 1791100800000,
  updatedAt: 1791100800000,
};

/** The «Дом» Board of brief 7.7 (the 014 fixture). */
const home = homeBoard as unknown as Board;

/** The empty Agenda of `/` (P-8), so the Burger is the only «Меню» of the test. */
const emptyAgenda: Agenda = { overdue: [], today: [], upcoming: [], overdueTotal: 0 };

/** An empty week of `/time` (P-9), so the page renders without entries. */
const emptyTimesheet: Timesheet = {
  week: '2026-W42',
  from: '2026-10-12',
  to: '2026-10-18',
  totalMinutes: 0,
  days: [],
};

/** LocationProbe prints the location, so a test reads the path and `?q=`. */
function LocationProbe() {
  const location = useLocation();

  return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
}

/** A page of the test with the Owner time zone and the location probe around it. */
function page(element: ReactNode) {
  return (
    <OwnerTimeZoneProvider>
      {element}
      <LocationProbe />
    </OwnerTimeZoneProvider>
  );
}

/**
 * The routes under test: the app shell of 003 with the Board, `/` and `/time`.
 * They are the routes 003's own tests render, so the header slots, the sidebar
 * and the Drawer come from the layout and the pages bring their own data.
 */
const routes = [
  {
    element: <AppLayout />,
    children: [
      { index: true, element: page(<AgendaPage />), handle: { titleKey: 'nav.agenda' } },
      { path: 'projects/:projectId', element: page(<BoardPage />) },
      { path: 'time', element: page(<TimesheetPage />), handle: { titleKey: 'nav.timesheet' } },
    ],
  },
];

/** location reads the path and query the app is on. */
function location(): string {
  return screen.getByTestId('location').textContent ?? '';
}

/** queryParam reads one parameter of the current URL. */
function queryParam(name: string): string | null {
  return new URLSearchParams(location().split('?')[1] ?? '').get(name);
}

/** The ids the search answers per query: the «Дом» Tasks of brief 7.7. */
const ANSWERS: Record<string, number[]> = { кран: [105] };

/** serveSearch serves the settings, the Board and `searchTasks`. */
function serveSearch(): string[] {
  const queries: string[] = [];

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(home)),
    http.get(searchPath, ({ request }) => {
      const q = new URL(request.url).searchParams.get('q') ?? '';

      queries.push(q);

      return HttpResponse.json({ taskIds: ANSWERS[q] ?? [] });
    }),
  );

  return queries;
}

/** The header search ActionIcon of brief 6.2. */
function searchIcon(): HTMLElement {
  return within(screen.getByRole('banner')).getByRole('button', { name: 'Поиск' });
}

afterEach(() => {
  notifications.clean();
});

describe('MobileShell', () => {
  beforeEach(() => {
    vi.setSystemTime(NOW);
    mockViewport('mobile');
    server.use(
      http.get('/api/v1/settings', () => HttpResponse.json(settings)),
      http.get('/api/v1/projects', () => HttpResponse.json([project])),
      http.get('/api/v1/agenda', () => HttpResponse.json(emptyAgenda)),
      http.get('/api/v1/timesheet', () => HttpResponse.json(emptyTimesheet)),
      http.get(boardPath, () => HttpResponse.json(home)),
    );
  });

  it('mobile header search', async () => {
    const user = userEvent.setup({ delay: null });
    const queries = serveSearch();

    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // AC-8: the header carries the ActionIcon and no search textbox.
    expect(searchIcon()).toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Поиск' })).toBeNull();

    // A tap opens a focused full-width field with the x of `common.close`.
    await user.click(searchIcon());

    const field = screen.getByRole('textbox', { name: 'Поиск' });

    expect(field).toHaveFocus();
    expect(screen.getByRole('button', { name: 'Закрыть' })).toBeInTheDocument();

    // Typing «кран» writes `?q=` and hides the other Cards (P-12). The matching
    // Card is in «В работе», so its tab shows the filtered count (brief 7.6).
    await user.type(field, 'кран');

    await waitFor(() => {
      expect(queryParam('q')).toBe('кран');
    });
    await waitFor(() => {
      expect(queries).toContain('кран');
    });
    await waitFor(() => {
      expect(screen.getAllByRole('tab')[0].textContent).toBe('Сделать0 из 4');
    });
    expect(screen.getAllByRole('tab')[1].textContent).toBe('В работе1 из 1');
    expect(screen.queryByText('Оплатить коммунальные услуги')).toBeNull();

    await user.click(screen.getAllByRole('tab')[1]);

    expect(screen.getByText('Починить кран на кухне')).toBeInTheDocument();

    // «Закрыть» drops `?q=` and closes the overlay.
    await user.click(screen.getByRole('button', { name: 'Закрыть' }));

    await waitFor(() => {
      expect(queryParam('q')).toBeNull();
    });
    expect(await screen.findByText('Починить кран на кухне')).toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Поиск' })).toBeNull();
    expect(searchIcon()).toBeInTheDocument();
  });

  it('mobile header search closes on Escape', async () => {
    const user = userEvent.setup({ delay: null });

    serveSearch();
    renderRoute('/projects/1', { routes });
    await screen.findByRole('heading', { level: 1 });

    await user.click(searchIcon());

    const field = screen.getByRole('textbox', { name: 'Поиск' });

    await user.type(field, 'кран');

    await waitFor(() => {
      expect(queryParam('q')).toBe('кран');
    });

    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(queryParam('q')).toBeNull();
    });
    expect(screen.queryByRole('textbox', { name: 'Поиск' })).toBeNull();
    expect(await screen.findByText('Оплатить коммунальные услуги')).toBeInTheDocument();
  });

  it('mobile header search opens on a query in the URL', async () => {
    serveSearch();

    renderRoute('/projects/1?q=кран', { routes });

    await screen.findByRole('heading', { level: 1 });

    // A `?q=` on load shows the open field with its text (brief 6.2).
    expect(screen.getByRole('textbox', { name: 'Поиск' })).toHaveValue('кран');
    await waitFor(() => {
      expect(screen.getAllByRole('tab')[0].textContent).toBe('Сделать0 из 4');
    });

    await userEvent.setup({ delay: null }).click(screen.getAllByRole('tab')[1]);

    expect(screen.getByText('Починить кран на кухне')).toBeInTheDocument();
  });

  it('compact header', async () => {
    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    const banner = screen.getByRole('banner');
    const newTask = within(banner).getByRole('button', { name: 'Новая задача' });

    // AC-9: «Новая задача» is a button with no text content (brief 6.2).
    expect(newTask).toHaveTextContent('');
    expect(newTask.querySelector('svg')).not.toBeNull();

    // 003 renders the theme control on desktop only; it lives in the Drawer.
    expect(within(banner).queryByRole('button', { name: 'Тема' })).toBeNull();
    expect(within(banner).getByRole('button', { name: 'Меню' })).toBeInTheDocument();
  });

  it('drawer navigation closes it', async () => {
    const user = userEvent.setup({ delay: null });

    renderRoute('/', { routes });

    await screen.findByRole('heading', { level: 1 });

    // AC-10: the Burger is the only «Меню» of the header.
    const banner = screen.getByRole('banner');

    expect(within(banner).getAllByRole('button', { name: 'Меню' })).toHaveLength(1);

    await user.click(within(banner).getByRole('button', { name: 'Меню' }));

    const drawer = await screen.findByRole('dialog');

    // 94-mobile-drawer: the wordmark, the theme control and the items of 6.1.
    // The Project item carries its red Overdue badge in its accessible name.
    expect(within(drawer).getByText('microjira')).toBeInTheDocument();
    expect(within(drawer).getByRole('button', { name: 'Тема' })).toBeInTheDocument();
    expect(within(drawer).getByRole('link', { name: 'Сроки' })).toBeInTheDocument();
    expect(within(drawer).getByRole('link', { name: 'Журнал времени' })).toBeInTheDocument();

    const homeItem = within(drawer).getByRole('link', { name: /^Дом/ });

    expect(homeItem).toHaveTextContent('Дом1');

    // dnd-kit: below 48em a Project item is not draggable (A-14.8).
    expect(homeItem).toHaveAttribute('aria-disabled', 'true');

    // A tap on an item navigates and closes the Drawer (brief 6.2).
    await user.click(within(drawer).getByRole('link', { name: 'Журнал времени' }));

    await waitFor(() => {
      expect(location()).toBe('/time');
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    // Reopened, the Project item opens its Board and closes the Drawer too.
    await user.click(within(banner).getByRole('button', { name: 'Меню' }));

    const again = await screen.findByRole('dialog');

    await user.click(within(again).getByRole('link', { name: /^Дом/ }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1');
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
  });
});

/**
 * SearchHarness drives `MobileBoardSearch` the way 020's hook does: `value` is
 * the text of the field (`inputValue`), `onClear` drops it, and the two buttons
 * write a text from outside — the debounced `?q=` sync that runs after the
 * Owner closed the overlay.
 */
function SearchHarness() {
  const [value, setValue] = useState('');

  return (
    <>
      <MobileBoardSearch value={value} onChange={setValue} onClear={() => setValue('')} />
      <button type="button" onClick={() => setValue('кран')}>
        {'write кран'}
      </button>
      <button type="button" onClick={() => setValue('плитка')}>
        {'write плитка'}
      </button>
    </>
  );
}

describe('MobileBoardSearch', () => {
  it('stays closed when the cleared query is written back', async () => {
    const user = userEvent.setup({ delay: null });

    renderWithProviders(<SearchHarness />, { route: '/projects/1' });

    // The icon opens the field, typing writes it, «Закрыть» clears and closes.
    await user.click(screen.getByRole('button', { name: 'Поиск' }));
    await user.type(screen.getByRole('textbox', { name: 'Поиск' }), 'кран');
    await user.click(screen.getByRole('button', { name: 'Закрыть' }));

    expect(screen.queryByRole('textbox', { name: 'Поиск' })).toBeNull();

    // 020 writes the cleared query back from its debounced `?q=`: a text the
    // field already showed never reopens it — «Закрыть» stays the Owner's
    // decision (brief 6.2, AC-8).
    await user.click(screen.getByRole('button', { name: 'write кран' }));

    expect(screen.queryByRole('textbox', { name: 'Поиск' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Поиск' })).toBeInTheDocument();

    // A query the closed field never showed still opens it, so a filtered Board
    // is never hidden behind the icon (P-12).
    await user.click(screen.getByRole('button', { name: 'write плитка' }));

    expect(screen.getByRole('textbox', { name: 'Поиск' })).toHaveValue('плитка');
  });
});
