import type { AgendaItem } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { addDays, formatWeekdayDate, todayLocal } from '../../lib/dates';

/** One upcoming day: the local date and its rows in API order (P-8, brief 10.2). */
export interface AgendaDayGroup {
  date: string;
  items: AgendaItem[];
}

/**
 * groupUpcomingByDate makes one group per consecutive run of `deadlineDate` in
 * the upcoming array (P-8, brief 10.2): the API already sorts the array by date,
 * so the runs keep the API order and no row moves. A group appears only where
 * the date changes; an empty array has no groups.
 */
export function groupUpcomingByDate(items: AgendaItem[]): AgendaDayGroup[] {
  const groups: AgendaDayGroup[] = [];

  for (const item of items) {
    const last = groups.at(-1);

    if (last !== undefined && last.date === item.deadlineDate) {
      last.items.push(item);
    } else {
      groups.push({ date: item.deadlineDate, items: [item] });
    }
  }

  return groups;
}

/**
 * agendaDayLabel is the sub-header of one upcoming day (P-8, brief 10.2): the
 * `dates.tomorrow` string for tomorrow, otherwise the 019 `formatWeekdayDate`
 * form "Fri, 16 Oct" (with the year when it is not the current one).
 */
export function agendaDayLabel(date: string, tz: string, now: number): string {
  if (date === addDays(todayLocal(tz, now), 1)) {
    return t('dates.tomorrow');
  }

  return formatWeekdayDate(date, tz, now);
}
