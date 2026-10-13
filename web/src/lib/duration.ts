import { ru } from '../i18n/ru';
import { t } from '../i18n/t';

const HOUR_UNITS = `(?:${ru.duration.hourUnits.join('|')})`;
const MINUTE_UNITS = `(?:${ru.duration.minuteUnits.join('|')})`;

const MINUTES_ONLY = /^\d+$/;
const HOURS_AND_MINUTES = /^(\d+):([0-5]\d)$/;
const DECIMAL_HOURS = new RegExp(String.raw`^(\d+)[.,](\d+)\s*${HOUR_UNITS}$`);
const UNITS = new RegExp(String.raw`^(?:(\d+)\s*${HOUR_UNITS})?\s*(?:(\d+)\s*${MINUTE_UNITS})?$`);

/** Parses the P-9 duration grammar into whole minutes; `null` when the input does not match. */
export function parseDuration(input: string): number | null {
  const text = input.trim().toLowerCase();
  if (text === '') {
    return null;
  }
  const minutes = MINUTES_ONLY.exec(text);
  if (minutes !== null) {
    return Number(minutes[0]);
  }
  const clock = HOURS_AND_MINUTES.exec(text);
  if (clock !== null) {
    return Number(clock[1]) * 60 + Number(clock[2]);
  }
  const decimal = DECIMAL_HOURS.exec(text);
  if (decimal !== null) {
    return Math.round(Number(`${decimal[1]}.${decimal[2]}`) * 60);
  }
  const units = UNITS.exec(text);
  if (units !== null && (units[1] !== undefined || units[2] !== undefined)) {
    return Number(units[1] ?? 0) * 60 + Number(units[2] ?? 0);
  }
  return null;
}

/** Formats whole minutes as P-9 text; hours may exceed 24 and no days are used. */
export function formatDuration(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (hours === 0) {
    return t('duration.minutes', { n: rest });
  }
  if (rest === 0) {
    return t('duration.hours', { n: hours });
  }
  return `${t('duration.hours', { n: hours })} ${t('duration.minutes', { n: rest })}`;
}
