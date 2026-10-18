/**
 * The drop rule of a Board Card (P-5, A-14.8): `previewOrder` is the Board the
 * canvas draws while a Card is in the air, `dropMove` turns that preview into
 * the move the API takes, and a real keyboard drop over another Column must
 * send the move of that Column. The last assertion is the regression proof of
 * the cross-Column drop bug, which sent a same-Column move (or none) instead.
 */
import { notifications } from '@mantine/notifications';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Board, Card, Column, MoveTaskRequest, Project } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderRoute } from '../../test/render';
import cardClasses from './Card.module.css';
import { dropMove, previewOrder } from './moveCard';

const boardPath = '/api/v1/projects/1/board';

/** The Project of the fixture Board. */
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

/** One Column of the fixture Board. */
function column(id: number, name: string, position: number, taskCount: number): Column {
  return { id, projectId: 1, name, isFinal: false, position, taskCount, archivedCount: 0 };
}

/** One Card of the fixture Board; the fixture shows only its Title. */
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
  };
}

/** The Board under test: «Сделать» with two Cards and «В работе» with one. */
const board: Board = {
  project,
  columns: [column(11, 'Сделать', 0, 2), column(12, 'В работе', 1, 1)],
  cards: [
    card(101, 11, 0, 'Оплатить коммунальные услуги'),
    card(102, 11, 1, 'Купить продукты на неделю'),
    card(105, 12, 0, 'Починить кран на кухне'),
  ],
};

/** The Board after 101 took the first place of «В работе» (P-5). */
const movedBoard: Board = {
  project,
  columns: [column(11, 'Сделать', 0, 1), column(12, 'В работе', 1, 2)],
  cards: [
    card(102, 11, 0, 'Купить продукты на неделю'),
    card(101, 12, 0, 'Оплатить коммунальные услуги'),
    card(105, 12, 1, 'Починить кран на кухне'),
  ],
};

/** cardOf is one Card of the fixture Board; a missing one is a broken test. */
function cardOf(id: number): Card {
  const found = board.cards.find((item) => item.id === id);

  if (found === undefined) {
    throw new Error(`no Card ${id} in the fixture`);
  }

  return found;
}

/** cardNode is the Card element the Owner sees under a Title (brief 7.3). */
function cardNode(title: string): HTMLElement {
  const titleNode = screen.getByText(title, { selector: `.${cardClasses.cardTitle}` });

  return titleNode.closest('[role="button"]') as HTMLElement;
}

/** cardTitles lists the Card Titles of one Column in the drawn order. */
function cardTitles(name: string): string[] {
  const region = screen.getByRole('region', { name });

  return Array.from(region.querySelectorAll(`.${cardClasses.cardTitle}`)).map(
    (node) => node.textContent ?? '',
  );
}

/** The stubbed layout of the Board: 300 px Columns 12 px apart, stacked Cards. */
const COLUMN_WIDTH = 300;
const COLUMN_GAP = 12;
const CARD_WIDTH = 276;
const CARD_HEIGHT = 60;
const CARD_GAP = 6;
const CARD_TOP = 40;

/**
 * stubBoardGeometry gives every Column and Card a real box. jsdom answers 0x0
 * for every element, and dnd-kit picks the next droppable by the distance
 * between rects, so without boxes the keyboard move of a Card never leaves its
 * own Column. The drag overlay copy stands outside the Columns, so it borrows
 * the box of the Card in the air: dnd-kit measures the drag through it.
 */
function stubBoardGeometry(): void {
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ): DOMRect {
    const node = this.matches(`.${cardClasses.card}[data-overlay]`)
      ? (document.querySelector(`.${cardClasses.card}[data-dragging]`) ?? this)
      : this;
    const region = node.closest('section[aria-label]');

    if (region === null) {
      return new DOMRect();
    }

    const left =
      Array.from(document.querySelectorAll('section[aria-label]')).indexOf(region) *
      (COLUMN_WIDTH + COLUMN_GAP);
    const index = Array.from(region.querySelectorAll(`.${cardClasses.card}`)).indexOf(node);

    if (index === -1) {
      return new DOMRect(left, 0, COLUMN_WIDTH, 600);
    }

    return new DOMRect(
      left + (COLUMN_WIDTH - CARD_WIDTH) / 2,
      CARD_TOP + index * (CARD_HEIGHT + CARD_GAP),
      CARD_WIDTH,
      CARD_HEIGHT,
    );
  });
}

afterEach(() => {
  vi.restoreAllMocks();
  notifications.clean();
});

describe('previewOrder', () => {
  it('puts the Card into the hovered Column and carries its columnId', () => {
    const preview = previewOrder(board.cards, 101, 12, 0, board.columns);

    // The Card is out of «Сделать» and first in «В работе».
    expect(preview.filter((item) => item.columnId === 11).map((item) => item.id)).toEqual([102]);
    expect(preview.filter((item) => item.columnId === 12).map((item) => item.id)).toEqual([
      101, 105,
    ]);
    // Its own columnId follows the move: the canvas draws each Card under the
    // Column of its columnId, and a stale one leaves it in the old Column.
    expect(preview.find((item) => item.id === 101)?.columnId).toBe(12);

    // `index` is the place in the target Column, not the end of it.
    const last = previewOrder(board.cards, 101, 12, 1, board.columns);

    expect(last.filter((item) => item.columnId === 12).map((item) => item.id)).toEqual([105, 101]);
  });
});

describe('dropMove', () => {
  it('sends a cross-Column drop that lands after the Card above it', () => {
    // The Board the canvas drew while 101 hovered the second place of «В работе».
    const preview = [cardOf(102), cardOf(105), { ...cardOf(101), columnId: 12 }];

    expect(dropMove(board.cards, preview, 101, 12)).toEqual({
      columnId: 12,
      placement: 'after',
      afterTaskId: 105,
    });
  });

  it('sends placement start when the Card lands first in the target Column', () => {
    const preview = [cardOf(102), { ...cardOf(101), columnId: 12 }, cardOf(105)];

    expect(dropMove(board.cards, preview, 101, 12)).toEqual({ columnId: 12, placement: 'start' });
  });

  it('still sends a same-Column reorder', () => {
    // The preview of dragging 101 over the Card below it inside «Сделать».
    const preview = [cardOf(102), cardOf(101), cardOf(105)];

    expect(dropMove(board.cards, preview, 101, 11)).toEqual({
      columnId: 11,
      placement: 'after',
      afterTaskId: 102,
    });
  });

  it('answers null when the drop changes nothing or the Card is gone', () => {
    // The same Column and the same place send no request (P-5).
    expect(dropMove(board.cards, board.cards, 101, 11)).toBeNull();
    expect(dropMove(board.cards, board.cards, 999, 11)).toBeNull();
  });
});

describe('BoardCanvas card drop', () => {
  it('a keyboard drop over another Column sends the move of that Column', async () => {
    const user = userEvent.setup({ delay: null });
    const moves: { taskId: string; body: MoveTaskRequest }[] = [];
    let served = board;

    // The Board is above 48em, so its Cards drag (P-19).
    mockMatchMedia((query) => query === '(min-width: 48em)');
    stubBoardGeometry();
    server.use(
      http.get(boardPath, () => HttpResponse.json(served)),
      http.post('/api/v1/tasks/:taskId/move', async ({ request, params }) => {
        const body = (await request.json()) as MoveTaskRequest;
        const taskId = Number(params.taskId);

        moves.push({ taskId: String(taskId), body });
        served = movedBoard;

        return HttpResponse.json(movedBoard.cards.find((item) => item.id === taskId));
      }),
    );

    renderRoute('/projects/1');

    await screen.findByRole('heading', { level: 1 });

    // Space picks the first Card of «Сделать» up (A-14.8).
    cardNode('Оплатить коммунальные услуги').focus();
    await user.keyboard(' ');

    await waitFor(() => {
      expect(document.querySelector(`.${cardClasses.card}[data-dragging]`)).not.toBeNull();
    });

    // ArrowRight moves it over the first Card of «В работе»: the canvas
    // previews the Card in the target Column before the drop.
    await user.keyboard('{ArrowRight}');

    await waitFor(() => {
      expect(cardTitles('В работе')).toEqual([
        'Оплатить коммунальные услуги',
        'Починить кран на кухне',
      ]);
    });
    expect(cardTitles('Сделать')).toEqual(['Купить продукты на неделю']);

    // Space drops it: the move names the hovered Column, not the source one.
    await user.keyboard(' ');

    await waitFor(() => {
      expect(moves).toEqual([{ taskId: '101', body: { columnId: 12, placement: 'start' } }]);
    });

    // The Card stays in «В работе» and no failure is shown (D4).
    await waitFor(() => {
      expect(cardTitles('В работе')).toEqual([
        'Оплатить коммунальные услуги',
        'Починить кран на кухне',
      ]);
    });
    expect(cardTitles('Сделать')).toEqual(['Купить продукты на неделю']);
    expect(screen.queryByText('Не удалось переместить задачу')).toBeNull();
  });
});
