import type { DatePickerPreset } from '@mantine/dates';
import dayjs from 'dayjs';
import { t } from '../../i18n/t';
import { addDays, type LocalDate, todayLocal } from '../../lib/dates';

/**
 * nextMonday is the first Monday after `date` (P-7: a Monday itself gives the
 * next one, so the preset always moves the Deadline forward).
 */
function nextMonday(date: LocalDate): LocalDate {
  const weekday = dayjs.utc(date).isoWeekday();

  return addDays(date, weekday === 1 ? 7 : 8 - weekday);
}

/**
 * deadlinePresets is the preset list of the Deadline popover (P-7, brief 8.2):
 * today, tomorrow, the next Monday, a week from today, and one entry that
 * clears the Deadline (`null`). The values are local dates of the Owner time
 * zone, so the labels come from the dictionary.
 */
export function deadlinePresets(tz: string, now: number): DatePickerPreset<'default'>[] {
  const today = todayLocal(tz, now);

  return [
    { value: today, label: t('dates.today') },
    { value: addDays(today, 1), label: t('dates.tomorrow') },
    { value: nextMonday(today), label: t('deadline.nextMonday') },
    { value: addDays(today, 7), label: t('deadline.inWeek') },
    { value: null, label: t('deadline.clear') },
  ];
}
