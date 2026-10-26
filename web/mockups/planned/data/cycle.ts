import type { Cycle } from '../api/cycle.ts';
import { tagId } from './tags.ts';

/*
 * The planned data of phase D (ADR 0008, task 050). The seed has no Cycle
 * data (P-22, P-29), so phase D has no seed data of its own: its planned data
 * is the design-only data of brief 10.5 (frame 85) and 10.7 (frame 19), which
 * only those two frames show. The Settings frames answer `getCycle` with
 * `seedCycle` through an override instead.
 */

/** The Cycle of a fresh or seeded Instance (frame 80): off, no data, the F-2 defaults. */
export const seedCycle: Cycle = {
  enabled: false,
  usualLengthDays: 28,
  usualPeriodDays: 5,
  periodTagId: null,
  preTagId: null,
  preDays: null,
  periods: [],
  prediction: null,
};

/** The recorded periods of frame 85 (brief 10.5), newest first. */
const periodRows: [string, string][] = [
  ['2026-09-16', '2026-09-19'],
  ['2026-08-19', '2026-08-22'],
  ['2026-07-22', '2026-07-25'],
];

/**
 * The Cycle of frame 85 (brief 10.5), also behind frame 19: on, «Обычная длина
 * цикла» 28, «Обычная длительность» 4, three periods 28 days apart, «нет сил»
 * on period days, no «За N дней до начала» Tag. Two recorded cycles are fewer
 * than 3, so the prediction uses the usual values: 14–17 Oct, then every 28
 * days. Both cycles are 28 days long, so the band is ±1 day (P-29).
 */
export const designCycle: Cycle = {
  enabled: true,
  usualLengthDays: 28,
  usualPeriodDays: 4,
  periodTagId: tagId('нет сил'),
  preTagId: null,
  preDays: null,
  periods: periodRows.map(([startDate, endDate], index) => ({
    id: periodRows.length - index,
    startDate,
    endDate,
    createdAt: Date.parse(`${startDate}T09:00:00Z`),
    updatedAt: Date.parse(`${startDate}T09:00:00Z`),
  })),
  prediction: {
    cycleLengthDays: 28,
    periodDays: 4,
    recordedCycles: 2,
    bandDays: 1,
    periods: [
      { startDate: '2026-10-14', endDate: '2026-10-17' },
      { startDate: '2026-11-11', endDate: '2026-11-14' },
      { startDate: '2026-12-09', endDate: '2026-12-12' },
    ],
  },
};

/** The dates of the first predicted period that carry the Tag «нет сил» (D+0 to D+3). */
export const predictedDates = ['2026-10-14', '2026-10-15', '2026-10-16', '2026-10-17'];
