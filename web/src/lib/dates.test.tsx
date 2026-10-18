import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import {
  addDays,
  calendarLabelFormats,
  capitalizeFirst,
  deadlineMoment,
  deadlineState,
  formatDeadline,
  formatMoment,
  formatMomentDate,
  isoWeek,
  type LocalDate,
  type LocalTime,
  todayLocal,
  weekRange,
} from './dates';

const MSK = 'Europe/Moscow';
const BER = 'Europe/Berlin';
const UTC = 'UTC';
const REF = Date.parse('2026-10-14T08:00:00Z');

/** AC-1: the Berlin DST gap (2026-03-29) and overlap (2026-10-25) cases; local time → instant. */
const BERLIN_DST: [LocalDate, LocalTime | null, number][] = [
  // Gap: 02:00–03:00 does not exist, so the time moves forward by the gap.
  ['2026-03-29', '02:30', Date.parse('2026-03-29T01:30:00Z')],
  ['2026-03-29', '02:00', Date.parse('2026-03-29T01:00:00Z')],
  ['2026-03-29', '03:00', Date.parse('2026-03-29T01:00:00Z')],
  ['2026-03-28', null, Date.parse('2026-03-28T23:00:00Z')],
  // Overlap: 02:00–03:00 happens twice, so the earlier moment wins.
  ['2026-10-25', '02:30', Date.parse('2026-10-25T00:30:00Z')],
  ['2026-10-25', '02:00', Date.parse('2026-10-25T00:00:00Z')],
  ['2026-10-25', '03:00', Date.parse('2026-10-25T02:00:00Z')],
  ['2026-10-24', null, Date.parse('2026-10-24T22:00:00Z')],
  ['2026-10-25', null, Date.parse('2026-10-25T23:00:00Z')],
];

describe('addDays and todayLocal', () => {
  it('moves a local date over month and year ends', () => {
    expect(addDays('2026-10-14', 0)).toBe('2026-10-14');
    expect(addDays('2026-10-14', 1)).toBe('2026-10-15');
    expect(addDays('2026-10-14', -1)).toBe('2026-10-13');
    expect(addDays('2026-12-31', 1)).toBe('2027-01-01');
    expect(addDays('2027-01-01', -1)).toBe('2026-12-31');
  });

  it('reads today in the given zone', () => {
    expect(todayLocal(MSK, REF)).toBe('2026-10-14');
    expect(todayLocal(UTC, REF)).toBe('2026-10-14');
    expect(todayLocal(MSK, Date.parse('2026-10-14T20:59:00Z'))).toBe('2026-10-14');
    expect(todayLocal(MSK, Date.parse('2026-10-14T21:00:00Z'))).toBe('2026-10-15');
  });
});

describe('deadlineMoment', () => {
  it('AC-1 keeps the local time in Moscow and UTC', () => {
    expect([
      deadlineMoment('2026-10-14', '18:00', MSK),
      deadlineMoment('2026-10-14', null, MSK),
      deadlineMoment('2026-12-31', null, MSK),
      deadlineMoment('2026-10-14', '18:00', UTC),
    ]).toEqual([
      Date.parse('2026-10-14T15:00:00Z'),
      Date.parse('2026-10-14T21:00:00Z'),
      Date.parse('2026-12-31T21:00:00Z'),
      Date.parse('2026-10-14T18:00:00Z'),
    ]);
  });

  it('AC-1 follows the Berlin offsets in summer and winter', () => {
    expect([
      deadlineMoment('2026-07-01', '12:00', BER),
      deadlineMoment('2026-01-15', '12:00', BER),
    ]).toEqual([Date.parse('2026-07-01T10:00:00Z'), Date.parse('2026-01-15T11:00:00Z')]);
  });

  it('AC-1 keeps the Berlin DST gap and overlap cases on the local wall clock', () => {
    expect(BERLIN_DST).toHaveLength(9);
    for (const [date, time, moment] of BERLIN_DST) {
      expect(deadlineMoment(date, time, BER)).toBe(moment);
    }
  });
});

describe('deadlineState', () => {
  const state = (
    deadlineDate: string | null,
    deadlineTime: string | null,
    completedAt: number | null = null,
  ) => deadlineState({ deadlineDate, deadlineTime, completedAt }, MSK, REF);

  it('AC-2 marks a passed Deadline as overdue', () => {
    expect([
      state('2026-10-13', null),
      state('2026-10-13', '15:00'),
      state('2026-10-11', null),
      state('2026-10-14', '10:00'),
      state('2026-10-14', '11:00'),
    ]).toEqual(['overdue', 'overdue', 'overdue', 'overdue', 'overdue']);
  });

  it('AC-2 marks the Deadline of today as today', () => {
    expect([state('2026-10-14', '18:00'), state('2026-10-14', null)]).toEqual(['today', 'today']);
  });

  it('AC-2 marks a later Deadline and no Deadline as none', () => {
    expect([state('2026-10-15', '10:00'), state('2026-10-15', null), state(null, null)]).toEqual([
      'none',
      'none',
      'none',
    ]);
  });

  it('AC-2 marks a completed Task as completed, with or without a Deadline', () => {
    expect([state('2026-10-12', null, 1), state(null, null, 1)]).toEqual([
      'completed',
      'completed',
    ]);
  });

  it('AC-2 turns a date-only Deadline of today overdue at 00:00 of the next day', () => {
    const card = { deadlineDate: '2026-10-14', deadlineTime: null, completedAt: null };
    expect(deadlineState(card, MSK, Date.parse('2026-10-14T20:59:00Z'))).toBe('today');
    expect(deadlineState(card, MSK, Date.parse('2026-10-14T21:00:00Z'))).toBe('overdue');
  });
});

describe('formatDeadline', () => {
  it('AC-3 names today, tomorrow and yesterday, and formats the other dates', () => {
    expect([
      formatDeadline('2026-10-14', null, MSK, REF),
      formatDeadline('2026-10-14', '18:00', MSK, REF),
      formatDeadline('2026-10-15', '10:00', MSK, REF),
      formatDeadline('2026-10-15', null, MSK, REF),
      formatDeadline('2026-10-13', null, MSK, REF),
      formatDeadline('2026-10-13', '15:00', MSK, REF),
      formatDeadline('2026-10-16', null, MSK, REF),
      formatDeadline('2026-10-17', '12:00', MSK, REF),
      formatDeadline('2026-09-28', null, MSK, REF),
      formatDeadline('2025-10-20', null, MSK, REF),
      formatDeadline('2027-01-05', '09:30', MSK, REF),
    ]).toEqual([
      'Сегодня',
      'Сегодня, 18:00',
      'Завтра, 10:00',
      'Завтра',
      'Вчера',
      'Вчера, 15:00',
      '16 окт.',
      '17 окт., 12:00',
      '28 сент.',
      '20 окт. 2025',
      '5 янв. 2027, 09:30',
    ]);
  });

  it('AC-4 formatDeadline month abbreviations', () => {
    const now = Date.parse('2026-10-01T09:00:00Z');
    const labels = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12].map((month) =>
      formatDeadline(`2026-${String(month).padStart(2, '0')}-15`, null, MSK, now),
    );
    expect(labels).toEqual([
      '15 янв.',
      '15 февр.',
      '15 мар.',
      '15 апр.',
      '15 мая',
      '15 июня',
      '15 июля',
      '15 авг.',
      '15 сент.',
      '15 окт.',
      '15 нояб.',
      '15 дек.',
    ]);
  });
});

describe('formatMomentDate', () => {
  it('AC-1 shows the local date of the moment in the Owner time zone', () => {
    // The seed `createdAt` of brief 12.1 #12: 2026-10-04 in Moscow.
    expect(formatMomentDate(1791100800000, MSK, REF)).toBe('4 окт.');
    // The same moment is still 4 Oct in Berlin and 4 Oct in UTC.
    expect(formatMomentDate(1791100800000, BER, REF)).toBe('4 окт.');
    expect(formatMomentDate(1791100800000, UTC, REF)).toBe('4 окт.');
    // A moment late in the UTC day belongs to the next Moscow date.
    expect(formatMomentDate(Date.parse('2026-10-13T21:30:00Z'), MSK, REF)).toBe('Сегодня');
    expect(formatMomentDate(Date.parse('2026-10-13T21:30:00Z'), UTC, REF)).toBe('Вчера');
    // The year of another year is shown (P-7).
    expect(formatMomentDate(Date.parse('2025-10-04T09:00:00Z'), MSK, REF)).toBe('4 окт. 2025');
  });
});

describe('formatMoment', () => {
  it('AC-14 shows the local date and time of the moment', () => {
    expect(formatMoment(Date.parse('2026-10-14T00:00:00Z'), MSK, REF)).toBe('Сегодня, 03:00');
    expect(formatMoment(Date.parse('2026-10-13T00:00:00Z'), MSK, REF)).toBe('Вчера, 03:00');
    expect(formatMoment(Date.parse('2026-10-12T00:00:00Z'), MSK, REF)).toBe('12 окт., 03:00');
  });

  it('AC-14 ignores the runtime time zone', () => {
    vi.stubEnv('TZ', 'America/New_York');

    try {
      expect(formatMoment(Date.parse('2026-10-14T00:00:00Z'), MSK, REF)).toBe('Сегодня, 03:00');
      expect(formatMoment(Date.parse('2026-10-13T00:00:00Z'), MSK, REF)).toBe('Вчера, 03:00');
      expect(formatMoment(Date.parse('2026-10-12T00:00:00Z'), MSK, REF)).toBe('12 окт., 03:00');
    } finally {
      vi.unstubAllEnvs();
    }
  });
});

describe('capitalizeFirst and calendarLabelFormats', () => {
  it('AC-12 capitalizeFirst upper-cases the first character only', () => {
    expect(capitalizeFirst('октябрь 2026')).toBe('Октябрь 2026');
    expect(capitalizeFirst('пн')).toBe('Пн');
    expect(capitalizeFirst('Пн')).toBe('Пн');
    expect(capitalizeFirst('')).toBe('');
  });

  it('AC-12 calendarLabelFormats names the month and the weekdays', () => {
    expect(calendarLabelFormats.monthLabelFormat('2026-10-01')).toBe('Октябрь 2026');
    expect(calendarLabelFormats.weekdayFormat('2026-10-19')).toBe('Пн');
    expect(calendarLabelFormats.weekdayFormat('2026-10-25')).toBe('Вс');
  });
});

describe('uses the Owner time zone', () => {
  it('AC-5 decides today and the relative labels in the given zone', () => {
    const late = Date.parse('2026-10-14T21:30:00Z');
    expect(todayLocal(MSK, late)).toBe('2026-10-15');
    expect(todayLocal(UTC, late)).toBe('2026-10-14');
    expect(formatDeadline('2026-10-15', null, MSK, Date.parse('2026-10-14T20:30:00Z'))).toBe(
      'Завтра',
    );
    expect(formatDeadline('2026-10-15', null, MSK, late)).toBe('Сегодня');
  });

  it('AC-5 keeps the year out of the next day', () => {
    const newYear = Date.parse('2026-12-31T09:00:00Z');
    expect(formatDeadline('2027-01-01', null, MSK, newYear)).toBe('Завтра');
    expect(formatDeadline('2027-01-02', null, MSK, newYear)).toBe('2 янв. 2027');
  });
});

describe('ISO weeks', () => {
  it('AC-6 isoWeek numbers the day by its ISO week', () => {
    expect([
      isoWeek('2026-10-14'),
      isoWeek('2026-10-12'),
      isoWeek('2026-10-18'),
      isoWeek('2026-10-19'),
      isoWeek('2026-01-01'),
      isoWeek('2025-12-29'),
      isoWeek('2027-01-01'),
      isoWeek('2027-01-04'),
      isoWeek('2021-01-03'),
      isoWeek('2024-12-30'),
    ]).toEqual([
      '2026-W42',
      '2026-W42',
      '2026-W42',
      '2026-W43',
      '2026-W01',
      '2026-W01',
      '2026-W53',
      '2027-W01',
      '2020-W53',
      '2025-W01',
    ]);
  });

  it('AC-6 weekRange gives the Monday and the Sunday of a week', () => {
    expect(weekRange('2026-W42', MSK)).toEqual({ from: '2026-10-12', to: '2026-10-18' });
    expect(weekRange('2026-W43', MSK)).toEqual({ from: '2026-10-19', to: '2026-10-25' });
    expect(weekRange('2026-W01', MSK)).toEqual({ from: '2025-12-29', to: '2026-01-04' });
    expect(weekRange('2026-W53', MSK)).toEqual({ from: '2026-12-28', to: '2027-01-03' });
  });

  it('AC-6 weekRange rejects a week that no year has', () => {
    for (const week of ['2027-W53', '2026-W00', '2026-W54', '2026-42', '']) {
      expect(() => weekRange(week, MSK)).toThrow(RangeError);
      expect(() => weekRange(week, MSK)).toThrow(`invalid ISO week: ${week}`);
    }
  });

  it('AC-6 keeps every Monday of two years on its own week', () => {
    let monday = '2025-12-29';
    let checked = 0;
    while (monday <= '2027-12-27') {
      expect(weekRange(isoWeek(monday), MSK).from).toBe(monday);
      monday = addDays(monday, 7);
      checked += 1;
    }
    expect(checked).toBe(105);
  });
});

describe('does not depend on the runtime time zone', () => {
  beforeAll(() => {
    vi.stubEnv('TZ', 'America/New_York');
  });

  afterAll(() => {
    vi.unstubAllEnvs();
  });

  it('runs with the runtime zone set to America/New_York', () => {
    expect(new Date(2026, 0, 1).getTimezoneOffset()).toBe(300);
  });

  it('AC-7 gives the same results as under UTC', () => {
    for (const [date, time, moment] of BERLIN_DST) {
      expect(deadlineMoment(date, time, BER)).toBe(moment);
    }
    expect(todayLocal(MSK, Date.parse('2026-10-14T21:30:00Z'))).toBe('2026-10-15');
    expect(formatDeadline('2026-10-13', '15:00', MSK, REF)).toBe('Вчера, 15:00');
    expect(isoWeek('2027-01-01')).toBe('2026-W53');
    expect(weekRange('2026-W42', MSK)).toEqual({ from: '2026-10-12', to: '2026-10-18' });
  });
});
