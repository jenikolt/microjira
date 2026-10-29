import { notifications } from '@mantine/notifications';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Board, Card, Column, Project, Settings, Tag } from '../../api/gen/model';
import seedHomeBoard from '../../test/fixtures/board-home.json';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import classes from './board.module.css';
import cardClasses from './Card.module.css';

const boardPath = '/api/v1/projects/1/board';

/** The Project «Дом» of brief 7.7. */
const home: Project = {
  id: 1,
  name: 'Дом',
  description: '',
  color: 'teal',
  position: 0,
  overdueCount: 0,
  createdAt: 1,
  updatedAt: 1,
};

/** One Column of the Board; the counts are what the header shows. */
function column(id: number, name: string, position: number, taskCount: number): Column {
  return {
    id,
    projectId: 1,
    name,
    isFinal: false,
    position,
    taskCount,
    archivedCount: 0,
    isPool: false,
    finalKind: null,
  };
}

/** One Card of the Board; 012 shows only its Title (brief 7.3). */
function card(id: number, columnId: number, position: number, title: string): Card {
  return {
    id,
    projectId: 1,
    columnId,
    position,
    title,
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
    version: 1,
    tagIds: [],
    effectiveImportance: 'normal',
    planDate: null,
    hasRecurrence: false,
  };
}

/** The «Дом» Board of brief 7.7: 4 + 1 Cards and the Final «Готово» with 1 more. */
const homeBoard: Board = {
  project: home,
  columns: [
    column(11, 'Сделать', 0, 4),
    column(12, 'В работе', 1, 1),
    { ...column(13, 'Готово', 2, 1), isFinal: true, finalKind: 'completion', archivedCount: 1 },
  ],
  cards: [
    card(101, 11, 0, 'Оплатить коммунальные услуги'),
    card(102, 11, 1, 'Купить продукты на неделю'),
    card(103, 11, 2, 'Записаться к стоматологу'),
    card(104, 11, 3, 'Разобрать балкон'),
    card(105, 12, 0, 'Починить кран на кухне'),
    card(106, 13, 0, 'Заменить лампочку в коридоре'),
  ],
};

/** The Board of a Project that reached the 20-Column limit of P-3. */
const fullBoard: Board = {
  project: home,
  columns: Array.from({ length: 20 }, (_, index) =>
    column(100 + index, `Колонка ${index}`, index, 0),
  ),
  cards: [],
};

/** The Mantine notification of one red failure; the file asserts it once. */
const internalProblem = {
  type: 'about:blank',
  title: 'Internal',
  status: 500,
  code: 'internal',
};

/** Tile Card Titles of one Column in the order the canvas draws them. */
function cardTitles(region: HTMLElement): string[] {
  return Array.from(region.querySelectorAll(`.${cardClasses.cardTitle}`)).map(
    (node) => node.textContent ?? '',
  );
}

/** The input of the Tag filter (brief 7.1); its dropdown carries the same label. */
function tagInput(): HTMLElement {
  const input = screen
    .getAllByLabelText('Фильтр по тегу')
    .find((node) => node instanceof HTMLInputElement);

  if (input === undefined) {
    throw new Error('no Tag filter input');
  }

  return input;
}

afterEach(() => {
  notifications.clean();
});

describe('BoardPage', () => {
  it('renders columns and cards', async () => {
    const user = userEvent.setup();

    server.use(http.get(boardPath, () => HttpResponse.json(homeBoard)));

    renderRoute('/projects/1');

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Дом');

    // The Project ⋯ sits in the page header, next to the title (010).
    const header = document.querySelector('header') as HTMLElement;

    expect(within(header).getByRole('button', { name: 'Действия' })).toBeInTheDocument();

    // Columns in Board order with the count of P-3 (brief 7.2).
    const regions = screen.getAllByRole('region');

    expect(regions.map((region) => region.getAttribute('aria-label'))).toEqual([
      'Сделать',
      'В работе',
      'Готово',
    ]);
    expect(regions.map((region) => within(region).getByText(/^\d+$/).textContent ?? '')).toEqual([
      '4',
      '1',
      '1',
    ]);

    // The Final icon is on «Готово» alone and carries the P-3 tooltip.
    expect(regions[0].querySelector(`.${classes.finalIcon}`)).toBeNull();
    expect(regions[1].querySelector(`.${classes.finalIcon}`)).toBeNull();

    const finalIcon = regions[2].querySelector(`.${classes.finalIcon} svg`);

    expect(finalIcon).not.toBeNull();

    await user.hover(finalIcon as Element);

    expect(await screen.findByRole('tooltip')).toHaveTextContent(
      'Задачи в этой колонке считаются выполненными',
    );

    // Cards show their Title and keep the order of the API.
    expect(cardTitles(regions[0])).toEqual([
      'Оплатить коммунальные услуги',
      'Купить продукты на неделю',
      'Записаться к стоматологу',
      'Разобрать балкон',
    ]);
    expect(cardTitles(regions[1])).toEqual(['Починить кран на кухне']);
    expect(cardTitles(regions[2])).toEqual(['Заменить лампочку в коридоре']);

    // The ghost column closes the row (P-3, brief 7.2).
    expect(screen.getByRole('button', { name: 'Колонка' })).toBeInTheDocument();
  });

  it('loading skeleton', async () => {
    // A `getBoard` that stays pending until the test releases it.
    let release = () => {};
    const pending = new Promise<void>((resolve) => {
      release = resolve;
    });

    server.use(
      http.get(boardPath, async () => {
        await pending;

        return HttpResponse.json(homeBoard);
      }),
    );

    const { container } = renderRoute('/projects/1');

    // Three Column shells of 300 px with a name skeleton and 3, 2, 1 Cards.
    await waitFor(() => {
      expect(container.querySelectorAll(`.${classes.skeletonColumn}`)).toHaveLength(3);
    });

    const shells = Array.from(container.querySelectorAll(`.${classes.skeletonColumn}`));

    expect(
      shells.map((shell) => shell.querySelectorAll('.mantine-Skeleton-root').length - 1),
    ).toEqual([3, 2, 1]);
    expect(
      shells.reduce(
        (total, shell) => total + shell.querySelectorAll('.mantine-Skeleton-root').length - 1,
        0,
      ),
    ).toBe(6);

    // No Project ⋯, no count, no ghost column (brief 7.5).
    expect(screen.queryByRole('button', { name: 'Действия' })).toBeNull();
    expect(screen.queryByRole('region')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Колонка' })).toBeNull();

    // The Board arrives and replaces the shells.
    await act(async () => {
      release();
    });

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Дом');
    expect(container.querySelectorAll(`.${classes.skeletonColumn}`)).toHaveLength(0);
  });

  it('error state and retry', async () => {
    const user = userEvent.setup();
    let broken = true;

    server.use(
      http.get(boardPath, () =>
        broken ? HttpResponse.json(internalProblem, { status: 500 }) : HttpResponse.json(homeBoard),
      ),
    );

    renderRoute('/projects/1');

    // P-19: the error state has no title, no Project ⋯ and no canvas.
    expect(await screen.findByText('Не удалось загрузить доску')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Действия' })).toBeNull();
    expect(screen.queryByRole('region')).toBeNull();

    broken = false;

    await user.click(screen.getByRole('button', { name: 'Повторить' }));

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Дом');
    expect(screen.queryByText('Не удалось загрузить доску')).toBeNull();
    expect(screen.getAllByRole('region')).toHaveLength(3);
  });

  it('unknown project', async () => {
    server.use(
      http.get(boardPath, () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Not Found', status: 404, code: 'not_found' },
          { status: 404 },
        ),
      ),
    );

    renderRoute('/projects/1');

    expect(await screen.findByText('Страница не найдена')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
  });

  it('ghost column adds a column', async () => {
    const user = userEvent.setup();
    const sent: { name: string }[] = [];
    const stored: string[] = [];
    const taken = {
      type: 'about:blank',
      title: 'Conflict',
      status: 409,
      code: 'name_taken',
    };

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.post('/api/v1/projects/1/columns', async ({ request }) => {
        const body = (await request.json()) as { name: string };

        sent.push(body);

        if (stored.includes(body.name)) {
          return HttpResponse.json(taken, { status: 409 });
        }

        stored.push(body.name);

        return HttpResponse.json(column(14, body.name, 3, 0), { status: 201 });
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // Enter on an empty input sends nothing and keeps the input open.
    await user.click(screen.getByRole('button', { name: 'Колонка' }));
    await user.keyboard('{Enter}');

    expect(sent).toEqual([]);
    expect(screen.getByPlaceholderText('Название')).toBeInTheDocument();

    // Enter with a name adds the Column and closes the input.
    await user.type(screen.getByPlaceholderText('Название'), 'Идеи');
    await user.keyboard('{Enter}');

    expect(sent).toEqual([{ name: 'Идеи' }]);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Колонка' })).toBeInTheDocument();
    });

    // A used name stays in the input under its error (D4, brief 7.2).
    await user.click(screen.getByRole('button', { name: 'Колонка' }));
    await user.type(screen.getByPlaceholderText('Название'), 'Идеи');
    await user.keyboard('{Enter}');

    expect(await screen.findByText('Колонка с таким названием уже есть')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Название')).toHaveValue('Идеи');
    expect(sent).toEqual([{ name: 'Идеи' }, { name: 'Идеи' }]);

    // Esc closes the input and sends nothing.
    await user.keyboard('{Escape}');

    expect(screen.queryByPlaceholderText('Название')).toBeNull();
    expect(screen.getByRole('button', { name: 'Колонка' })).toBeInTheDocument();
    expect(sent).toHaveLength(2);
  });

  it('hides the ghost column at 20 columns', async () => {
    server.use(http.get(boardPath, () => HttpResponse.json(fullBoard)));

    renderRoute('/projects/1');

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent('Дом');
    expect(screen.getAllByRole('region')).toHaveLength(20);
    expect(screen.queryByRole('button', { name: 'Колонка' })).toBeNull();
  });

  it('AC-3 Tag filter', async () => {
    // The reference now of the Board frames (brief 7.7); only `Date` is mocked.
    vi.setSystemTime(new Date('2026-10-14T08:00:00Z'));

    try {
      const user = userEvent.setup();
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
      // seed.md "Card Tag chips (phase B)" on the «Дом» Board, by the seed Tag
      // ids in name order (1 «выходной», 3 «дом», 4 «здоровье», 8 «тяжёлое»).
      const tagged: Record<number, number[]> = {
        101: [3],
        102: [3],
        103: [4],
        104: [1, 3, 8],
        105: [3],
        106: [3],
      };
      const seedBoard = seedHomeBoard as unknown as Board;
      const board: Board = {
        ...seedBoard,
        cards: seedBoard.cards.map((item) => ({ ...item, tagIds: tagged[item.id] ?? [] })),
      };

      server.use(
        http.get('/api/v1/settings', () => HttpResponse.json(settings)),
        http.get(boardPath, () => HttpResponse.json(board)),
        http.get('/api/v1/tags', () => HttpResponse.json(seedTags as Tag[])),
      );

      // A desktop viewport: the drag & drop hint belongs to it (brief 7.1).
      mockMatchMedia((query) => query.includes('min-width: 48em'));

      const { router } = renderRoute('/projects/1?tag=3');
      const count = (name: string) =>
        screen.getByRole('region', { name }).querySelector(`.${classes.columnCount}`)?.textContent;
      const visible = () =>
        Array.from(document.querySelectorAll(`.${cardClasses.cardTitle}`)).map(
          (node) => node.textContent,
        );

      await screen.findByRole('heading', { level: 1 });

      // seed.md "Tag filter (phase B)": «3 из 4» without «Записаться к стоматологу».
      await waitFor(() => {
        expect(count('Сделать')).toBe('3 из 4');
      });
      expect(count('В работе')).toBe('1 из 1');
      expect(count('Готово')).toBe('1 из 1');
      expect(visible()).not.toContain('Записаться к стоматологу');
      expect(visible()).toContain('Разобрать балкон');
      // P-5: a narrowed Board turns drag & drop off and says so (brief 7.1).
      expect(screen.getByText('Сбросьте фильтр, чтобы перетаскивать задачи')).toBeInTheDocument();

      const tagFilter = tagInput();

      await waitFor(() => {
        expect(tagFilter).toHaveValue('дом');
      });

      // P-12: one due chip on top; only the Cards that match both show.
      await user.click(screen.getByText('Просрочено'));

      await waitFor(() => {
        expect(visible()).toEqual(['Оплатить коммунальные услуги']);
      });
      expect(new URLSearchParams(router.state.location.search).get('due')).toBe('overdue');
      expect(new URLSearchParams(router.state.location.search).get('tag')).toBe('3');

      // Clearing the Tag filter removes `?tag=` and keeps `?due=`.
      const clear = tagFilter.closest('.mantine-Select-root')?.querySelector('button');

      if (!(clear instanceof HTMLElement)) {
        throw new Error('the Tag filter has no clear button');
      }

      await user.click(clear);

      await waitFor(() => {
        expect(router.state.location.search).toBe('?due=overdue');
      });
      expect(count('Сделать')).toBe('1 из 4');
      expect(tagFilter).toHaveValue('');
    } finally {
      vi.useRealTimers();
    }
  });

  it('Tag filter picks one Tag from the list', async () => {
    const user = userEvent.setup();

    server.use(
      http.get(boardPath, () => HttpResponse.json(homeBoard)),
      http.get('/api/v1/tags', () => HttpResponse.json(seedTags as Tag[])),
    );

    const { router } = renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // brief 7.1: «Все теги» until a Tag is chosen; the options are the Tags in name order.
    const tagFilter = tagInput();

    expect(tagFilter).toHaveAttribute('placeholder', 'Все теги');

    await user.click(tagFilter);

    const options = await screen.findAllByRole('option');

    expect(options.map((option) => option.textContent)).toEqual([
      'выходной',
      'дача',
      'дом',
      'здоровье',
      'нет сил',
      'работа',
      'спорт',
      'тяжёлое',
    ]);

    await user.click(screen.getByRole('option', { name: 'здоровье' }));

    await waitFor(() => {
      expect(router.state.location.search).toBe('?tag=4');
    });
    // No Card of this Board has the Tag: the nothing-found state of brief 7.5.
    expect(await screen.findByText('Ничего не найдено')).toBeInTheDocument();
  });
});
