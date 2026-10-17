import { describe, expect, it } from 'vitest';
import { t } from '../../i18n/t';
import { deadlinePresets } from './deadlinePresets';

const MSK = 'Europe/Moscow';
/** The reference moment of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const WED = Date.parse('2026-10-14T08:00:00Z');

describe('deadlinePresets', () => {
  it('AC-12 preset dates', () => {
    // The visible text of every preset comes from the dictionary (A-14.4).
    expect(deadlinePresets(MSK, WED)).toEqual([
      { value: '2026-10-14', label: t('dates.today') },
      { value: '2026-10-15', label: t('dates.tomorrow') },
      { value: '2026-10-19', label: t('deadline.nextMonday') },
      { value: '2026-10-21', label: t('deadline.inWeek') },
      { value: null, label: t('deadline.clear') },
    ]);
  });

  it('AC-12 a Monday preset moves the Deadline a whole week forward', () => {
    const monday = Date.parse('2026-10-19T08:00:00Z');

    expect(deadlinePresets(MSK, monday)[2]).toEqual({
      value: '2026-10-26',
      label: t('deadline.nextMonday'),
    });
    // The other presets stay relative to the day itself.
    expect(deadlinePresets(MSK, monday)[3].value).toBe('2026-10-26');
  });

  it('AC-12 today comes from the Owner time zone', () => {
    const late = Date.parse('2026-10-14T21:30:00Z');

    expect(deadlinePresets(MSK, late)[0].value).toBe('2026-10-15');
    expect(deadlinePresets('UTC', late)[0].value).toBe('2026-10-14');
  });
});
