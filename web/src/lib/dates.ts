import dayjs from 'dayjs';
import 'dayjs/locale/ru';
import customParseFormat from 'dayjs/plugin/customParseFormat';
import isoWeekPlugin from 'dayjs/plugin/isoWeek';
import timezone from 'dayjs/plugin/timezone';
import utc from 'dayjs/plugin/utc';
import { t } from '../i18n/t';

dayjs.extend(utc);
dayjs.extend(timezone);
dayjs.extend(isoWeekPlugin);
dayjs.extend(customParseFormat);

/** Local date in the Owner time zone: `YYYY-MM-DD`. */
export type LocalDate = string;
/** Local time in the Owner time zone: `HH:mm`. */
export type LocalTime = string;
/** ISO week: `YYYY-Www`. */
export type IsoWeek = string;
export type DeadlineState = 'overdue' | 'today' | 'none' | 'completed';

export interface DeadlineFields {
  deadlineDate: LocalDate | null;
  deadlineTime: LocalTime | null;
  completedAt: number | null;
}

const DAY = 24 * 60 * 60 * 1000;
const MINUTE = 60 * 1000;
const ISO_WEEK_PATTERN = /^(\d{4})-W(\d{2})$/;

const formatters = new Map<string, Intl.DateTimeFormat>();

function partsFormatter(tz: string): Intl.DateTimeFormat {
  const cached = formatters.get(tz);
  if (cached !== undefined) {
    return cached;
  }
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone: tz,
    hourCycle: 'h23',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
  formatters.set(tz, formatter);
  return formatter;
}

/** The wall clock of an instant in `tz`, as UTC-based ms. */
function wallClock(instant: number, tz: string): number {
  const parts: Record<string, number> = {};
  for (const part of partsFormatter(tz).formatToParts(instant)) {
    if (part.type !== 'literal') {
      parts[part.type] = Number(part.value);
    }
  }
  return Date.UTC(parts.year, parts.month - 1, parts.day, parts.hour, parts.minute, parts.second);
}

/** The offset of `tz` at an instant, in minutes (east of UTC is positive). */
function zoneOffset(instant: number, tz: string): number {
  const floored = Math.floor(instant / 1000) * 1000;
  return Math.round((wallClock(floored, tz) - floored) / MINUTE);
}

export function addDays(date: LocalDate, days: number): LocalDate {
  return dayjs.utc(date).add(days, 'day').format('YYYY-MM-DD');
}

export function todayLocal(tz: string, now: number): LocalDate {
  return dayjs.utc(wallClock(now, tz)).format('YYYY-MM-DD');
}

/** The absolute moment of a Deadline (P-7, A-9); date-only means 00:00 of the next day. */
export function deadlineMoment(date: LocalDate, time: LocalTime | null, tz: string): number {
  const [year, month, day] = date.split('-').map(Number);
  let local: number;
  if (time === null) {
    local = Date.UTC(year, month - 1, day + 1, 0, 0);
  } else {
    const [hour, minute] = time.split(':').map(Number);
    local = Date.UTC(year, month - 1, day, hour, minute);
  }
  const before = zoneOffset(local - DAY, tz) * MINUTE;
  const after = zoneOffset(local + DAY, tz) * MINUTE;
  const kept: number[] = [];
  for (const offset of [before, after]) {
    const candidate = local - offset;
    if (wallClock(candidate, tz) === local) {
      kept.push(candidate);
    }
  }
  if (kept.length === 0) {
    return local - before;
  }
  return Math.min(...kept);
}

export function deadlineState(card: DeadlineFields, tz: string, now: number): DeadlineState {
  if (card.completedAt !== null) {
    return 'completed';
  }
  if (card.deadlineDate === null) {
    return 'none';
  }
  if (deadlineMoment(card.deadlineDate, card.deadlineTime, tz) <= now) {
    return 'overdue';
  }
  if (card.deadlineDate === todayLocal(tz, now)) {
    return 'today';
  }
  return 'none';
}

export function formatDeadline(
  date: LocalDate,
  time: LocalTime | null,
  tz: string,
  now: number,
): string {
  const today = todayLocal(tz, now);
  let label: string;
  if (date === today) {
    label = t('dates.today');
  } else if (date === addDays(today, 1)) {
    label = t('dates.tomorrow');
  } else if (date === addDays(today, -1)) {
    label = t('dates.yesterday');
  } else {
    const day = dayjs.utc(date);
    const sameYear = day.year() === dayjs.utc(today).year();
    label = day.locale('ru').format(sameYear ? 'D MMM' : 'D MMM YYYY');
  }
  return time === null ? label : `${label}, ${time}`;
}

/**
 * The P-7 display of an absolute moment: its local date in the Owner time zone
 * through `formatDeadline`. The Task modal shows its `task.createdAt` and
 * `task.completedAt` rows this way, so every date of the app goes through one
 * place (A-14.5).
 */
export function formatMomentDate(ms: number, tz: string, now: number): string {
  return formatDeadline(todayLocal(tz, ms), null, tz, now);
}

/**
 * capitalizeFirst makes the first character upper-case: dayjs locale `ru` gives
 * the lower-case month names and weekdays of P-7, and P-20 wants sentence case.
 */
export function capitalizeFirst(value: string): string {
  return value === '' ? '' : value.charAt(0).toUpperCase() + value.slice(1);
}

/**
 * calendarLabelFormats is the date-picker copy of brief 8.2 (P-20): dayjs locale
 * `ru` gives lower-case month titles and weekdays, so both formats capitalize
 * the first letter (the month title of the Task modal calendar, and the weekday
 * row). The Deadline popover spreads it; 018 spreads it into its
 * `DatePickerInput`s too.
 */
export const calendarLabelFormats = {
  monthLabelFormat: (date: string) => capitalizeFirst(dayjs(date).locale('ru').format('MMMM YYYY')),
  weekdayFormat: (date: string) => capitalizeFirst(dayjs(date).locale('ru').format('dd')),
};

export function isoWeek(date: LocalDate): IsoWeek {
  const day = dayjs.utc(date);
  return `${day.isoWeekYear()}-W${String(day.isoWeek()).padStart(2, '0')}`;
}

export function weekRange(week: IsoWeek, _tz: string): { from: LocalDate; to: LocalDate } {
  const message = `invalid ISO week: ${week}`;
  const match = ISO_WEEK_PATTERN.exec(week);
  if (match === null) {
    throw new RangeError(message);
  }
  const year = Number(match[1]);
  const number = Number(match[2]);
  const lastWeek = dayjs.utc(`${year}-12-28`).isoWeek();
  if (number < 1 || number > lastWeek) {
    throw new RangeError(message);
  }
  const jan4 = dayjs.utc(`${year}-01-04`);
  const from = jan4
    .startOf('isoWeek')
    .add(number - 1, 'week')
    .format('YYYY-MM-DD');
  return { from, to: addDays(from, 6) };
}
