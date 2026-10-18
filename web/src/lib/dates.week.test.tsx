import { describe, expect, it } from 'vitest';
import { formatWeekdayDate, formatWeekLabel, isValidIsoWeek, shiftWeek, weekRange } from './dates';

const MSK = 'Europe/Moscow';
const UTC = 'UTC';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const REF = Date.parse('2026-10-14T08:00:00Z');

describe('week label', () => {
  it('AC-7 formats the week of brief 10.4 and 12.1 #8', () => {
    expect([
      formatWeekLabel('2026-W42', MSK, REF),
      formatWeekLabel('2026-W43', MSK, REF),
      // Across months inside the current year, with spaces around the dash.
      formatWeekLabel('2026-W40', MSK, REF),
      // Another year: the year follows the last date.
      formatWeekLabel('2025-W42', MSK, REF),
      // Two years: each date carries the year it does not share with `now`.
      formatWeekLabel('2026-W53', MSK, REF),
      formatWeekLabel('2026-W01', MSK, REF),
    ]).toEqual([
      '12–18 окт.',
      '19–25 окт.',
      '28 сент. – 4 окт.',
      '13–19 окт. 2025',
      '28 дек. – 3 янв. 2027',
      '29 дек. 2025 – 4 янв.',
    ]);
  });

  it('AC-7 takes the current year from the Owner time zone', () => {
    // 21:30 UTC on 31 December 2026 is already 2027 in Moscow, so a week of
    // 2026 carries its year there and not in UTC.
    const newYear = Date.parse('2026-12-31T21:30:00Z');
    expect(formatWeekLabel('2026-W53', MSK, newYear)).toBe('28 дек. 2026 – 3 янв.');
    expect(formatWeekLabel('2026-W53', UTC, newYear)).toBe('28 дек. – 3 янв. 2027');
  });

  it('AC-7 reads the two ends of the week from weekRange', () => {
    for (const week of ['2025-W01', '2026-W01', '2026-W42', '2026-W53', '2027-W01']) {
      const { from, to } = weekRange(week, MSK);
      const label = formatWeekLabel(week, MSK, REF);
      expect(label).toContain(String(Number(from.slice(8, 10))));
      expect(label).toContain(String(Number(to.slice(8, 10))));
    }
  });
});

describe('weekday date', () => {
  it('AC-7 formats the day headers of brief 10.4', () => {
    expect([
      formatWeekdayDate('2026-10-12', MSK, REF),
      formatWeekdayDate('2026-10-13', MSK, REF),
      formatWeekdayDate('2026-10-14', MSK, REF),
      formatWeekdayDate('2026-10-18', MSK, REF),
    ]).toEqual(['Пн, 12 окт.', 'Вт, 13 окт.', 'Ср, 14 окт.', 'Вс, 18 окт.']);
  });

  it('AC-7 adds the year outside the current one', () => {
    expect(formatWeekdayDate('2025-10-13', MSK, REF)).toBe('Пн, 13 окт. 2025');
    expect(formatWeekdayDate('2027-01-04', MSK, REF)).toBe('Пн, 4 янв. 2027');
    expect(formatWeekdayDate('2026-01-01', MSK, REF)).toBe('Чт, 1 янв.');
  });

  it('AC-7 never says «Сегодня» or «Вчера»', () => {
    const today = formatWeekdayDate('2026-10-14', MSK, REF);
    expect(today).toBe('Ср, 14 окт.');
    expect(today).not.toContain('Сегодня');
    expect(formatWeekdayDate('2026-10-13', MSK, REF)).not.toContain('Вчера');
  });
});

describe('shift and validate weeks', () => {
  it('AC-7 shifts a week across a month and a year', () => {
    expect(shiftWeek('2026-W42', -1)).toBe('2026-W41');
    expect(shiftWeek('2026-W42', 1)).toBe('2026-W43');
    expect(shiftWeek('2026-W42', 0)).toBe('2026-W42');
    expect(shiftWeek('2026-W53', 1)).toBe('2027-W01');
    expect(shiftWeek('2027-W01', -1)).toBe('2026-W53');
    expect(shiftWeek('2026-W01', -1)).toBe('2025-W52');
    expect(shiftWeek('2026-W42', -4)).toBe('2026-W38');
    // 2025 has 52 ISO weeks, so a year later is the same week number.
    expect(shiftWeek('2025-W42', 52)).toBe('2026-W42');
  });

  it('AC-7 keeps a shift and its reverse on the same week', () => {
    let week = '2025-W52';
    for (let step = 0; step < 60; step += 1) {
      expect(shiftWeek(shiftWeek(week, 1), -1)).toBe(week);
      week = shiftWeek(week, 1);
    }
    expect(week).toBe('2027-W07');
  });

  it('AC-7 accepts a week the year has and rejects one it has not', () => {
    for (const week of ['2026-W42', '2026-W53', '2026-W01', '2020-W53', '2027-W01']) {
      expect(isValidIsoWeek(week)).toBe(true);
    }
    for (const week of ['2027-W53', '2026-W00', '2026-W54', '2026-42', '2026-W7', '', 'week']) {
      expect(isValidIsoWeek(week)).toBe(false);
    }
  });

  it('AC-7 validates exactly the weeks weekRange accepts', () => {
    for (const year of [2025, 2026, 2027]) {
      for (let number = 0; number <= 54; number += 1) {
        const week = `${year}-W${String(number).padStart(2, '0')}`;
        let accepted = true;
        try {
          weekRange(week, UTC);
        } catch {
          accepted = false;
        }
        expect(isValidIsoWeek(week)).toBe(accepted);
      }
    }
  });
});
