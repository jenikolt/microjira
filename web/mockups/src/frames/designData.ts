import type { Cycle } from '../../../src/api/gen/model';
import { tagId } from '../../planned/data/tags.ts';

/*
 * The design-only data of the frames (brief §13 «design-only»; ADR 0008). The
 * seed has no Cycle data (P-22, P-29), so no Instance records it: frame 85
 * shows the data of brief 10.5 through an override. This file holds plain
 * data, so the Node screenshot script can read the registry that imports it.
 */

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
