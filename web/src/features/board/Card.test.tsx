import { notifications } from '@mantine/notifications';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Board, Card, Settings, Tag, Task } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import cardClasses from './Card.module.css';

const boardPath = '/api/v1/projects/1/board';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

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

/** The «Дом» Board of step 10: the seed rows 1-6 at the reference now. */
const home = homeBoard as unknown as Board;

/** The Task of a Card of the fixture, as `getTask` answers it (P-15). */
function taskOf(board: Board, cardId: string): Task {
  const card = board.cards.find((item) => item.id === Number(cardId));
  if (card === undefined) {
    throw new Error(`no Card ${cardId}`);
  }
  const column = board.columns.find((item) => item.id === card.columnId);

  return {
    ...card,
    projectName: board.project.name,
    projectColor: board.project.color,
    columnName: column?.name ?? '',
    columnIsFinal: column?.isFinal ?? false,
    hasFinalColumn: board.columns.some((item) => item.isFinal),
    description: '',
    archivedAt: null,
    createdAt: card.version,
    updatedAt: card.version,
    importance: null,
    recurrence: null,
  };
}

/** serveBoard answers the Owner time zone of the fixture, the Board and one Task. */
function serveBoard(board: Board = home) {
  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get(boardPath, () => HttpResponse.json(board)),
    // 015 opens the Task modal of `?task=` from any page, so the Card click needs it.
    http.get('/api/v1/tasks/:taskId', ({ params }) =>
      HttpResponse.json(taskOf(board, String(params.taskId))),
    ),
  );
}

/** cardNode is the Card element the Owner sees under a Title (brief 7.3). */
function cardNode(title: string): HTMLElement {
  const titleNode = screen.getByText(title, { selector: `.${cardClasses.cardTitle}` });

  return titleNode.closest(`.${cardClasses.card}`) as HTMLElement;
}

/** chip is the Deadline chip of one Card. */
function chip(title: string): HTMLElement {
  return cardNode(title).querySelector(`.${cardClasses.chip}`) as HTMLElement;
}

/** metaItems is the meta row of one Card in the order of brief 7.3. */
function metaItems(title: string): (string | null)[] {
  return Array.from(cardNode(title).querySelectorAll(`.${cardClasses.meta} > *`)).map(
    (node) => node.textContent,
  );
}

/** timeItem is the Spent time / Estimate item (brief 7.3 item 4) of one Card. */
function timeItem(title: string): HTMLElement {
  const item = Array.from(
    cardNode(title).querySelectorAll<HTMLElement>(`.${cardClasses.meta} > *`),
  ).find(
    (node) => node.querySelector('svg') !== null && node.textContent?.includes(' / ') === true,
  );

  if (item === undefined) {
    throw new Error(`no Spent time / Estimate item on the Card ${title}`);
  }

  return item;
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
});

afterEach(() => {
  vi.useRealTimers();
  notifications.clean();
});

describe('Card', () => {
  it('deadline chip states', async () => {
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // P-7 and brief 7.3: the text and the state of every seed Deadline.
    expect(chip('Оплатить коммунальные услуги').textContent).toBe('Вчера');
    expect(chip('Оплатить коммунальные услуги')).toHaveAttribute('data-state', 'overdue');
    expect(chip('Оплатить коммунальные услуги').style.color).toBe('var(--mj-overdue)');

    expect(chip('Купить продукты на неделю').textContent).toBe('Завтра');
    expect(chip('Купить продукты на неделю')).toHaveAttribute('data-state', 'none');
    expect(chip('Купить продукты на неделю').style.color).toBe('var(--mantine-color-text)');

    expect(chip('Разобрать балкон').textContent).toBe('19 окт.');
    expect(chip('Разобрать балкон')).toHaveAttribute('data-state', 'none');

    expect(chip('Починить кран на кухне').textContent).toBe('Сегодня, 18:00');
    expect(chip('Починить кран на кухне')).toHaveAttribute('data-state', 'today');
    expect(chip('Починить кран на кухне').style.color).toBe('var(--mj-due-today)');

    expect(chip('Заменить лампочку в коридоре').textContent).toBe('12 окт.');
    expect(chip('Заменить лампочку в коридоре')).toHaveAttribute('data-state', 'completed');
    expect(chip('Заменить лампочку в коридоре').style.color).toBe('var(--mantine-color-dimmed)');
  });

  it('meta row items', async () => {
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // Deadline and Checklist: «2/5» is checked / total (P-4, brief 7.3 item 2).
    expect(metaItems('Купить продукты на неделю')).toEqual(['Завтра', '2/5']);

    // Deadline, Checklist, Attachments and the Spent time / Estimate item in the
    // fixed order of brief 7.3.
    expect(metaItems('Починить кран на кухне')).toEqual([
      'Сегодня, 18:00',
      '1/3',
      '1',
      '30 мин / 1 ч',
    ]);

    // A Card with no meta item renders no meta row at all.
    expect(cardNode('Записаться к стоматологу').querySelector(`.${cardClasses.meta}`)).toBeNull();
  });

  it('spent time and estimate item', async () => {
    // AC-10: the item of brief 7.4 on the Cards of the «Дом» fixture — the zero
    // rule, a plain Estimate, an overrun and a Completed overrun.
    serveBoard({
      ...home,
      cards: home.cards.map((card: Card) => {
        if (card.id === 104) {
          return { ...card, spentMinutes: 0, estimateMinutes: 240 };
        }
        if (card.id === 105) {
          return { ...card, spentMinutes: 180, estimateMinutes: 120 };
        }
        if (card.id === 106) {
          return { ...card, spentMinutes: 330, estimateMinutes: 300 };
        }
        return card;
      }),
    });

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // brief 12.1 #1: «0 мин / 4 ч» in the default color, not red.
    const zero = timeItem('Разобрать балкон');

    expect(zero.textContent).toBe('0 мин / 4 ч');
    expect(zero.style.color).toBe('');
    expect(zero.querySelector('svg')).not.toBeNull();

    // P-9: past the Estimate both the icon and the text turn `--mj-overdue`.
    const overrun = timeItem('Починить кран на кухне');

    expect(overrun.textContent).toBe('3 ч / 2 ч');
    expect(overrun.style.color).toBe('var(--mj-overdue)');

    // A Completed Card keeps that red under its 0.6 opacity (brief 12.1 #5).
    const completed = cardNode('Заменить лампочку в коридоре');

    expect(completed).toHaveAttribute('data-completed', 'true');

    const completedTime = timeItem('Заменить лампочку в коридоре');

    expect(completedTime.textContent).toBe('5 ч 30 мин / 5 ч');
    expect(completedTime.style.color).toBe('var(--mj-overdue)');
  });

  it('time item alone still renders the meta row', async () => {
    // AC-10: brief 7.3 renders the meta row when it holds at least one item, and
    // item 4 counts. «Записаться к стоматологу» has no Deadline, no Checklist and
    // no Attachment in the fixture.
    serveBoard({
      ...home,
      cards: home.cards.map((card: Card) =>
        card.id === 103 ? { ...card, estimateMinutes: 60, spentMinutes: 45 } : card,
      ),
    });

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    expect(metaItems('Записаться к стоматологу')).toEqual(['45 мин / 1 ч']);
    expect(timeItem('Записаться к стоматологу').style.color).toBe('');
  });

  it('completed card', async () => {
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const completed = cardNode('Заменить лампочку в коридоре');

    // P-6: the Card is dimmed (`data-completed`) and carries the check icon.
    expect(completed).toHaveAttribute('data-completed', 'true');
    expect(completed.querySelector(`.${cardClasses.cardCheck}`)).not.toBeNull();

    expect(cardNode('Разобрать балкон')).not.toHaveAttribute('data-completed');
    expect(cardNode('Разобрать балкон').querySelector(`.${cardClasses.cardCheck}`)).toBeNull();
  });

  it('muted icon', async () => {
    // The seed «Дом» Board holds no Muted Task; «Купить краску» («Ремонт») has
    // the flag (seed.md), so this test mutes one Card of the Board.
    serveBoard({
      ...home,
      cards: home.cards.map((card: Card) => (card.id === 101 ? { ...card, muted: true } : card)),
    });

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const icon = within(cardNode('Оплатить коммунальные услуги')).getByRole('img', {
      name: 'Не напоминать',
    });

    expect(icon).toBeInTheDocument();
    expect(cardNode('Записаться к стоматологу').querySelector('[role="img"]')).toBeNull();
  });

  it('opens the task', async () => {
    const user = userEvent.setup({ delay: null });

    serveBoard();

    // `due` is the Board filter of P-12 (020), so this test keeps a parameter
    // of its own next to `task`.
    const { router } = renderRoute('/projects/1?view=board');

    await screen.findByRole('heading', { level: 1 });

    // The ⋯ of a Card is the one ⋯ of the app (D2, brief 12.2).
    expect(
      within(cardNode('Разобрать балкон')).getByRole('button', { name: 'Действия' }),
    ).toBeInTheDocument();

    // A click opens the Task and keeps the other parameters of the page (P-15).
    await user.click(cardNode('Разобрать балкон'));

    expect(router.state.location.search).toContain('task=104');
    expect(router.state.location.search).toContain('view=board');

    // Enter on the focused Card does the same.
    cardNode('Записаться к стоматологу').focus();
    await user.keyboard('{Enter}');

    expect(router.state.location.search).toContain('task=103');
    expect(router.state.location.search).toContain('view=board');

    // The ⋯ only opens its menu: it never opens the Task as well.
    await user.click(
      within(cardNode('Купить продукты на неделю')).getByRole('button', { name: 'Действия' }),
    );

    expect(router.state.location.search).toContain('task=103');
    expect(router.state.location.search).not.toContain('task=102');
  });

  it('drag disabled on mobile', async () => {
    // The default `matchMedia` of the test setup matches nothing: the Board is
    // below 48em, and there a Card moves through its ⋯ menu only (P-19).
    mockMatchMedia();
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const cards = document.querySelectorAll(`.${cardClasses.card}`);

    expect(cards.length).toBeGreaterThan(0);

    for (const card of cards) {
      expect(card).toHaveAttribute('aria-disabled', 'true');
      expect(card).toHaveAttribute('aria-roledescription', 'sortable');
    }
  });

  it('space picks the card up and escape drops it', async () => {
    const user = userEvent.setup({ delay: null });

    mockMatchMedia((query) => query === '(min-width: 48em)');
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    cardNode('Разобрать балкон').focus();
    await user.keyboard(' ');

    // The Card is the activator of the one Board `DndContext` (D10): Space
    // reaches dnd-kit's `KeyboardSensor` and not only the `Enter` of `open`, so
    // the place turns into the dashed placeholder and the copy flies.
    await waitFor(() => {
      expect(document.querySelector(`.${cardClasses.card}[data-dragging]`)).not.toBeNull();
    });
    expect(document.querySelector(`.${cardClasses.card}[data-overlay]`)).not.toBeNull();

    await user.keyboard('{Escape}');

    await waitFor(() => {
      expect(document.querySelector(`.${cardClasses.card}[data-dragging]`)).toBeNull();
    });
    expect(document.querySelector(`.${cardClasses.card}[data-overlay]`)).toBeNull();
  });

  it('drag enabled on desktop', async () => {
    mockMatchMedia((query) => query === '(min-width: 48em)');
    serveBoard();

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const card = cardNode('Разобрать балкон');

    expect(card).toHaveAttribute('aria-disabled', 'false');
    expect(card).toHaveAttribute('aria-roledescription', 'sortable');
  });

  it('AC-2 Tag row and Importance icon', async () => {
    const user = userEvent.setup();

    // The seed Tags (seed.md "Tags (phase B)"): ids in name order, so 1
    // «выходной», 2 «дача», 3 «дом», 4 «здоровье», 7 «спорт», 8 «тяжёлое».
    server.use(http.get('/api/v1/tags', () => HttpResponse.json(seedTags as Tag[])));
    serveBoard({
      ...home,
      cards: home.cards.map((card: Card): Card => {
        switch (card.id) {
          // Five Tags: three chips, then «+2».
          case 104:
            return { ...card, tagIds: [1, 2, 3, 7, 8], effectiveImportance: 'normal' };
          // A high Importance and no other meta item: the icon is the meta row.
          case 103:
            return { ...card, tagIds: [4], effectiveImportance: 'high' };
          // A high Importance goes first in the meta row.
          case 105:
            return { ...card, tagIds: [3], effectiveImportance: 'high' };
          // No Tags and a low Importance: no Tag row and no icon.
          case 102:
            return { ...card, tagIds: [], effectiveImportance: 'low' };
          // 101 keeps the fixture: no Tags and a normal Importance.
          default:
            return card;
        }
      }),
    });

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const tagRow = (title: string) => cardNode(title).querySelector(`.${cardClasses.tags}`);
    const chips = (title: string) =>
      Array.from(tagRow(title)?.querySelectorAll(`.${cardClasses.tag}`) ?? []).map(
        (node) => node.textContent,
      );

    // P-23, brief 7.3: three chips in name order, then «+N».
    await waitFor(() => {
      expect(chips('Разобрать балкон')).toEqual(['выходной', 'дача', 'дом', '+2']);
    });

    // The «+N» Tooltip lists the other names, comma-separated.
    await user.hover(within(tagRow('Разобрать балкон') as HTMLElement).getByText('+2'));

    expect(await screen.findByText('спорт, тяжёлое')).toBeInTheDocument();

    // The Tag row comes after the meta row (4 px), or after the Title (6 px).
    expect(tagRow('Разобрать балкон')).toHaveAttribute('data-after-meta', 'true');

    // A Card without Tags shows no Tag row; nor does a Card without the field.
    expect(tagRow('Купить продукты на неделю')).toBeNull();
    expect(tagRow('Оплатить коммунальные услуги')).toBeNull();

    // The chevrons-up icon only for a high effective Importance, first in the meta row.
    const icon = within(cardNode('Починить кран на кухне')).getByRole('img', {
      name: 'Высокая важность',
    });

    expect(
      cardNode('Починить кран на кухне').querySelector(`.${cardClasses.meta}`)?.firstChild,
    ).toBe(icon);
    expect(icon).toHaveClass(cardClasses.importance);
    expect(metaItems('Починить кран на кухне')).toEqual([
      '',
      'Сегодня, 18:00',
      '1/3',
      '1',
      '30 мин / 1 ч',
    ]);

    // A Card whose only meta item is the icon still renders its meta row.
    expect(
      within(cardNode('Записаться к стоматологу')).getByRole('img', { name: 'Высокая важность' }),
    ).toBeInTheDocument();
    expect(chips('Записаться к стоматологу')).toEqual(['здоровье']);

    // low, normal and an absent value show nothing; the meta rows stay as before.
    for (const title of [
      'Купить продукты на неделю',
      'Разобрать балкон',
      'Оплатить коммунальные услуги',
    ]) {
      expect(within(cardNode(title)).queryByRole('img', { name: 'Высокая важность' })).toBeNull();
    }
    expect(metaItems('Купить продукты на неделю')).toEqual(['Завтра', '2/5']);
    expect(metaItems('Оплатить коммунальные услуги')).toEqual(['Вчера']);
  });

  it('AC-2 Recurrence icon', async () => {
    const user = userEvent.setup();

    // seed.md "Tasks (phases B, C1, P)": «Оплатить коммунальные услуги» repeats
    // «Каждый месяц». The test also mutes it and gives it a Spent time and an
    // Estimate, so the icon sits between items 4 and 5 of brief 7.3.
    serveBoard({
      ...home,
      cards: home.cards.map((card: Card): Card => {
        switch (card.id) {
          case 101:
            return {
              ...card,
              hasRecurrence: true,
              muted: true,
              spentMinutes: 30,
              estimateMinutes: 60,
            };
          // A Task with a Recurrence and no other meta item still gets the row.
          case 103:
            return { ...card, hasRecurrence: true };
          case 102:
            return { ...card, hasRecurrence: false };
          // 104 keeps the fixture: no Recurrence.
          default:
            return card;
        }
      }),
    });

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    const card = cardNode('Оплатить коммунальные услуги');
    const icon = within(card).getByRole('img', { name: 'Повтор' });
    const items = Array.from(card.querySelectorAll(`.${cardClasses.meta} > *`));
    const time = timeItem('Оплатить коммунальные услуги');
    const muted = within(card).getByRole('img', { name: 'Не напоминать' });

    // P-4 (P), brief 7.3: icon only, dimmed like every meta item, after the
    // Spent time / Estimate item and before the Muted icon.
    expect(icon).toHaveClass(cardClasses.metaItem);
    expect(icon.textContent).toBe('');
    expect(icon.querySelector('svg')).not.toBeNull();
    expect(items.indexOf(icon)).toBe(items.indexOf(time) + 1);
    expect(items.indexOf(muted)).toBe(items.indexOf(icon) + 1);

    // The Tooltip says «Повтор».
    await user.hover(icon);

    expect(await screen.findByText('Повтор')).toBeInTheDocument();

    // The icon alone renders the meta row.
    expect(
      within(cardNode('Записаться к стоматологу')).getByRole('img', { name: 'Повтор' }),
    ).toBeInTheDocument();

    // `false` and a missing field show no icon.
    expect(
      within(cardNode('Купить продукты на неделю')).queryByRole('img', { name: 'Повтор' }),
    ).toBeNull();
    expect(within(cardNode('Разобрать балкон')).queryByRole('img', { name: 'Повтор' })).toBeNull();
  });
});
