import { describe, expect, it } from 'vitest';
import type { Board } from '../../api/gen/model';
import homeBoard from '../../test/fixtures/board-home.json';
import { type DueFilter, filterBoard, parseDue, parseTag } from './boardFilter';

/** The «Дом» Board of brief 7.7, its reference now and its Owner time zone. */
const board = homeBoard as unknown as Board;
const TZ = 'Europe/Moscow';
const NOW = 1791964800000;

/** The Titles one due filter leaves on the Board, in Board order. */
function visibleTitles(due: DueFilter): string[] {
  const { visibleIds } = filterBoard(board.cards, { searchIds: null, due, tz: TZ, now: NOW });

  return board.cards.filter((card) => visibleIds.has(card.id)).map((card) => card.title);
}

/** The «3 из 12» counts of one due filter: Column id → shown / total. */
function counts(due: DueFilter): [string, number, number][] {
  const result = filterBoard(board.cards, { searchIds: null, due, tz: TZ, now: NOW });

  return board.columns.map((column) => [
    column.name,
    result.shownByColumn.get(column.id) ?? 0,
    result.totalByColumn.get(column.id) ?? 0,
  ]);
}

describe('boardFilter', () => {
  it('matches each due filter on the seed Board', () => {
    // P-12: one chip at a time, on the Cards the Board already has.
    expect(visibleTitles('overdue')).toEqual(['Оплатить коммунальные услуги']);
    expect(visibleTitles('today')).toEqual(['Починить кран на кухне']);
    // «Неделя» is the «Сегодня» + «Скоро» window of P-8: today to today + 7.
    expect(visibleTitles('week')).toEqual([
      'Купить продукты на неделю',
      'Разобрать балкон',
      'Починить кран на кухне',
    ]);
    // «Без срока» is every Card without a Deadline, its Column apart.
    expect(visibleTitles('none')).toEqual(['Записаться к стоматологу']);

    // The counts of brief 7.2: a filtered-out Column keeps «0 из N».
    expect(counts('overdue')).toEqual([
      ['Сделать', 1, 4],
      ['В работе', 0, 1],
      ['Готово', 0, 1],
    ]);

    // Anything but the four values of P-12 is no filter.
    expect(parseDue('x')).toBeNull();
    expect(parseDue(null)).toBeNull();
    expect(parseDue('overdue')).toBe('overdue');
  });

  it('hides the Cards the search did not answer', () => {
    const result = filterBoard(board.cards, {
      searchIds: new Set([102, 105]),
      due: null,
      tz: TZ,
      now: NOW,
    });

    expect(
      board.cards.filter((card) => result.visibleIds.has(card.id)).map((card) => card.title),
    ).toEqual(['Купить продукты на неделю', 'Починить кран на кухне']);
    // «0 из 1» for a Column whose only Card the search hid.
    expect(result.shownByColumn.get(12)).toBe(1);
    expect(result.shownByColumn.get(13)).toBe(0);
    expect(result.totalByColumn.get(13)).toBe(1);

    // Both at once: the search answer and the chip must match (P-12).
    const both = filterBoard(board.cards, {
      searchIds: new Set([102, 105]),
      due: 'overdue',
      tz: TZ,
      now: NOW,
    });

    expect(board.cards.filter((card) => both.visibleIds.has(card.id))).toEqual([]);
  });

  it('AC-3 keeps the Cards of one Tag', () => {
    // seed.md "Card Tag chips (phase B)": the Tags of the «Дом» Cards, by the
    // seed Tag ids in name order (1 «выходной», 3 «дом», 4 «здоровье», 8 «тяжёлое»).
    const tagged: Record<number, number[]> = {
      101: [3],
      102: [3],
      103: [4],
      104: [1, 3, 8],
      105: [3],
      106: [3],
    };
    const cards = board.cards.map((card) => ({ ...card, tagIds: tagged[card.id] ?? [] }));
    const titles = (visibleIds: Set<number>) =>
      cards.filter((card) => visibleIds.has(card.id)).map((card) => card.title);

    // seed.md "Tag filter (phase B)": `?tag=<дом>` hides «Записаться к стоматологу» only.
    const home = filterBoard(cards, { searchIds: null, due: null, tagId: 3, tz: TZ, now: NOW });

    expect(titles(home.visibleIds)).toEqual([
      'Оплатить коммунальные услуги',
      'Купить продукты на неделю',
      'Разобрать балкон',
      'Починить кран на кухне',
      'Заменить лампочку в коридоре',
    ]);
    expect(board.columns.map((column) => [column.name, home.shownByColumn.get(column.id)])).toEqual(
      [
        ['Сделать', 3],
        ['В работе', 1],
        ['Готово', 1],
      ],
    );
    expect(home.totalByColumn.get(11)).toBe(4);

    // P-12: the Tag filter combines with one due chip; a Card must match both.
    const both = filterBoard(cards, {
      searchIds: null,
      due: 'overdue',
      tagId: 3,
      tz: TZ,
      now: NOW,
    });

    expect(titles(both.visibleIds)).toEqual(['Оплатить коммунальные услуги']);

    // A Card whose answer has no `tagIds` (contract rule 3) has no Tag.
    const untagged = filterBoard(board.cards, {
      searchIds: null,
      due: null,
      tagId: 3,
      tz: TZ,
      now: NOW,
    });

    expect(untagged.visibleIds.size).toBe(0);

    // `?tag=` takes a positive whole id; anything else is no Tag filter.
    expect(parseTag('3')).toBe(3);
    expect(parseTag(null)).toBeNull();
    expect(parseTag('0')).toBeNull();
    expect(parseTag('-2')).toBeNull();
    expect(parseTag('1.5')).toBeNull();
    expect(parseTag('дом')).toBeNull();
  });
});
