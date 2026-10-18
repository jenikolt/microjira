import { useCallback } from 'react';
import { useSearchParams } from 'react-router';
import { type IsoWeek, isoWeek, isValidIsoWeek, todayLocal } from '../../lib/dates';

export interface TimesheetWeek {
  /** The week the page shows: `?week=` when it is a real week, else the current one. */
  week: IsoWeek;
  /** The week that holds today in the Owner time zone. */
  currentWeek: IsoWeek;
  isCurrentWeek: boolean;
  goToWeek: (week: IsoWeek) => void;
}

/**
 * useTimesheetWeek is the `?week=YYYY-Www` state of `/time` (P-9, brief 10.4): an
 * absent or invalid parameter falls back to the current week of the Owner time
 * zone, and an invalid one is ignored without rewriting the URL. `goToWeek`
 * writes the parameter as a push, so Browser Back returns to the week before and
 * every other parameter of the URL stays (P-15 keeps `?task=` that way).
 */
export function useTimesheetWeek(tz: string): TimesheetWeek {
  const [searchParams, setSearchParams] = useSearchParams();
  const currentWeek = isoWeek(todayLocal(tz, Date.now()));
  const requested = searchParams.get('week');
  const week = requested !== null && isValidIsoWeek(requested) ? requested : currentWeek;

  const goToWeek = useCallback(
    (next: IsoWeek) => {
      setSearchParams((previous) => {
        previous.set('week', next);

        return previous;
      });
    },
    [setSearchParams],
  );

  return { week, currentWeek, isCurrentWeek: week === currentWeek, goToWeek };
}
