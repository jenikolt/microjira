import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { useLocation } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, Settings } from '../../api/gen/model';
import { AppLayout } from '../../components/AppShell/AppLayout';
import homeBoard from '../../test/fixtures/board-home.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import { OwnerTimeZoneProvider } from '../settings/ownerTimeZone';
import { BoardPage } from './BoardPage';

const boardPath = '/api/v1/projects/1/board';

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
};

/** The «Дом» Board of brief 7.7 with its reference now (2026-10-14T08:00:00Z). */
const board = homeBoard as unknown as Board;

/** LocationProbe prints the location, so a test reads `?q=` and `?due=`. */
function LocationProbe() {
  const location = useLocation();

  return <div data-testid="location">{`${location.pathname}${location.search}`}</div>;
}

/** The route under test: the app layout with the Board inside the zone provider. */
const routes = [
  {
    element: <AppLayout />,
    children: [
      {
        path: '/projects/:projectId',
        element: (
          <OwnerTimeZoneProvider>
            <BoardPage />
            <LocationProbe />
          </OwnerTimeZoneProvider>
        ),
      },
    ],
  },
];

/** serveBoard answers the settings and the «Дом» Board (P-3, P-9). */
function serveBoard(): void {
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(board)),
  );
}

/** location reads the path and query the app is on. */
function location(): string {
  return screen.getByTestId('location').textContent ?? '';
}

/** The count of one Column header, «4» or «1 из 4» (brief 7.2). */
function columnCount(name: string): number | string {
  return (
    within(screen.getByRole('region', { name })).getByText(/^(\d+|\d+ из \d+)$/).textContent ?? ''
  );
}

/**
 * sortables are the elements carrying the dnd-kit attributes: every Column
 * header and every Card (A-14.8). Their `aria-disabled` is what AC-9 reads.
 */
function sortables(container: HTMLElement): HTMLElement[] {
  return Array.from(container.querySelectorAll<HTMLElement>('[aria-roledescription="sortable"]'));
}

/** disabledFlags is the `aria-disabled` of every sortable element. */
function disabledFlags(container: HTMLElement): (string | null)[] {
  return sortables(container).map((node) => node.getAttribute('aria-disabled'));
}

afterEach(() => {
  notifications.clean();
  vi.useRealTimers();
});

describe('BoardSearch', () => {
  // The reference now of the Board frames (brief 7.7): only `Date` is mocked,
  // the debounce of the search field stays on real timers.
  beforeEach(() => {
    vi.setSystemTime(new Date('2026-10-14T08:00:00Z'));
  });

  it('one chip at a time and a second click clears it', async () => {
    const user = userEvent.setup();

    serveBoard();
    renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // A click on «Просрочено» puts the filter into the URL (P-12).
    await user.click(screen.getByRole('radio', { name: 'Просрочено' }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1?due=overdue');
    });
    expect(screen.getByRole('radio', { name: 'Просрочено' })).toBeChecked();

    // A click on the checked chip clears it: Chip.Group never clears itself.
    await user.click(screen.getByRole('radio', { name: 'Просрочено' }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1');
    });
    expect(screen.getByRole('radio', { name: 'Просрочено' })).not.toBeChecked();

    // One chip at a time: «Сегодня» replaces «Просрочено».
    await user.click(screen.getByRole('radio', { name: 'Просрочено' }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1?due=overdue');
    });

    await user.click(screen.getByRole('radio', { name: 'Сегодня' }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1?due=today');
    });
    expect(screen.getByRole('radio', { name: 'Сегодня' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Просрочено' })).not.toBeChecked();
  });

  it('column headers show filtered counts', async () => {
    serveBoard();
    renderRoute('/projects/1?due=overdue', { routes });

    await screen.findByRole('heading', { level: 1 });

    // brief 7.2 with frame 23: «1 из 4» and «0 из 1» for the empty Columns,
    // which keep their header, their count and their quick add.
    expect(columnCount('Сделать')).toBe('1 из 4');
    expect(columnCount('В работе')).toBe('0 из 1');
    expect(columnCount('Готово')).toBe('0 из 1');

    const regions = screen.getAllByRole('region');

    expect(within(regions[0]).getByText('Оплатить коммунальные услуги')).toBeInTheDocument();
    expect(within(regions[1]).queryByText('Починить кран на кухне')).toBeNull();
    expect(within(regions[1]).getByRole('button', { name: 'Добавить задачу' })).toBeInTheDocument();
  });

  it('filter disables drag and drop and shows the hint', async () => {
    const user = userEvent.setup();

    // A desktop viewport: the hint and drag & drop belong to it (014, brief 7.1).
    mockMatchMedia((query) => query.includes('min-width: 48em'));

    serveBoard();

    const { container } = renderRoute('/projects/1', { routes });

    await screen.findByRole('heading', { level: 1 });

    // No filter: every Column header and every Card is draggable.
    expect(sortables(container)).toHaveLength(board.columns.length + board.cards.length);
    expect(disabledFlags(container)).toEqual(Array(sortables(container).length).fill('false'));
    expect(screen.queryByText('Сбросьте фильтр, чтобы перетаскивать задачи')).toBeNull();

    await user.click(screen.getByRole('radio', { name: 'Просрочено' }));

    await waitFor(() => {
      expect(location()).toBe('/projects/1?due=overdue');
    });

    // P-5: with a filter active drag & drop is off and the hint says so.
    expect(screen.getByText('Сбросьте фильтр, чтобы перетаскивать задачи')).toBeInTheDocument();
    expect(disabledFlags(container)).toEqual(Array(sortables(container).length).fill('true'));

    // The Card ⋯ menu still works: only the drag is off (brief 7.5).
    expect(screen.getAllByRole('button', { name: 'Действия' }).length).toBeGreaterThan(0);
  });
});
