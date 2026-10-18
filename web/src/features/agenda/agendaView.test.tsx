import { describe, expect, it } from 'vitest';
import type { AgendaItem } from '../../api/gen/model';
import { agendaDayLabel, groupUpcomingByDate } from './agendaView';

/** The reference `now` of the project: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** The Owner time zone every label of the Agenda reads (P-7, A-9). */
const TZ = 'Europe/Moscow';

/** agendaItem builds the smallest AgendaItem a view test needs. */
function agendaItem(date: string, title: string): AgendaItem {
  return {
    taskId: 1,
    title,
    projectId: 1,
    projectName: 'Дом',
    projectColor: 'teal',
    columnId: 1,
    columnName: 'Сделать',
    deadlineDate: date,
    deadlineTime: null,
    deadlineAt: NOW,
    estimateMinutes: null,
    spentMinutes: 0,
    hasFinalColumn: true,
    version: 1,
  };
}

describe('agendaView', () => {
  it('day labels', () => {
    // AC-7: tomorrow is the 004 string, any other day the 019 weekday date, and
    // the year appears only outside the current one.
    expect(agendaDayLabel('2026-10-15', TZ, NOW)).toBe('Завтра');
    expect(agendaDayLabel('2026-10-16', TZ, NOW)).toBe('Пт, 16 окт.');
    expect(agendaDayLabel('2026-10-19', TZ, NOW)).toBe('Пн, 19 окт.');
    expect(agendaDayLabel('2026-10-21', TZ, NOW)).toBe('Ср, 21 окт.');
    expect(agendaDayLabel('2027-01-04', TZ, NOW)).toBe('Пн, 4 янв. 2027');
  });

  it('groups upcoming items by date', () => {
    // AC-7: one group per consecutive run of dates, in API order; the rows of a
    // date keep the order the API sorted them into.
    const items = [
      agendaItem('2026-10-15', 'Написать ТЗ на лендинг'),
      agendaItem('2026-10-15', 'Купить продукты на неделю'),
      agendaItem('2026-10-16', 'Выбрать плитку для ванной'),
      agendaItem('2026-10-19', 'Разобрать балкон'),
      agendaItem('2026-10-19', 'Позвонить в банк'),
      agendaItem('2026-10-21', 'Настроить резервное копирование ноутбука'),
    ];

    const groups = groupUpcomingByDate(items);

    expect(groups.map((group) => group.date)).toEqual([
      '2026-10-15',
      '2026-10-16',
      '2026-10-19',
      '2026-10-21',
    ]);
    expect(groups[0].items.map((item) => item.title)).toEqual([
      'Написать ТЗ на лендинг',
      'Купить продукты на неделю',
    ]);
    expect(groups[3].items.map((item) => item.title)).toEqual([
      'Настроить резервное копирование ноутбука',
    ]);
    expect(groupUpcomingByDate([])).toEqual([]);
  });
});
