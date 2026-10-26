import { customFetch } from '@product/api/fetcher';
import { useQuery } from '@tanstack/react-query';

/*
 * The planned Cycle API of phase D (ADR 0008, task 050): the types of the
 * `docs/spec/api-planned.md` blocks D/2 and D/4 and their requests, in the
 * shape orval generates them. The web task of phase D gets them from
 * `api/openapi.yaml` (`web/src/api/gen`) and drops this file.
 */

/** Block D/4 `CyclePeriod`. */
export interface CyclePeriod {
  id: number;
  startDate: string;
  /** Last day of the period; `null` = not recorded. */
  endDate: string | null;
  createdAt: number;
  updatedAt: number;
}

/** Block D/4 `PredictedPeriod`. */
export interface PredictedPeriod {
  startDate: string;
  endDate: string;
}

/** Block D/4 `CyclePrediction`. */
export interface CyclePrediction {
  cycleLengthDays: number;
  periodDays: number;
  recordedCycles: number;
  /** The band around a predicted start, 1 or 2 days; it gives no Tags. */
  bandDays: number;
  /** The next 3 predicted periods that end today or later, oldest first. */
  periods: PredictedPeriod[];
}

/** Block D/4 `Cycle`. */
export interface Cycle {
  enabled: boolean;
  usualLengthDays: number;
  usualPeriodDays: number;
  periodTagId: number | null;
  preTagId: number | null;
  preDays: number | null;
  /** Newest start first. */
  periods: CyclePeriod[];
  /** `null` until a period is recorded. */
  prediction: CyclePrediction | null;
}

/** Block D/4 `CyclePatch`. */
export interface CyclePatch {
  enabled?: boolean;
  /** 15 to 99. */
  usualLengthDays?: number;
  /** 1 to 14. */
  usualPeriodDays?: number;
  periodTagId?: number | null;
  preTagId?: number | null;
  /** 1 to 14; `null` clears it. */
  preDays?: number | null;
}

/** Block D/4 `CyclePeriodCreate`. */
export interface CyclePeriodCreate {
  startDate: string;
  endDate?: string;
}

/** Block D/4 `CyclePeriodPatch`. */
export interface CyclePeriodPatch {
  startDate?: string;
  endDate?: string | null;
}

export const getGetCycleQueryKey = () => ['/api/v1/cycle'] as const;

/** Block D/2 `getCycle`. */
export const getCycle = (options?: RequestInit): Promise<Cycle> =>
  customFetch<Cycle>('/api/v1/cycle', { ...options, method: 'GET' });

export function useGetCycle() {
  return useQuery({
    queryKey: getGetCycleQueryKey(),
    queryFn: ({ signal }) => getCycle({ signal }),
  });
}

/** Block D/2 `updateCycle`. */
export const updateCycle = (body: CyclePatch): Promise<Cycle> =>
  customFetch<Cycle>('/api/v1/cycle', {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block D/2 `deleteCycleData`. */
export const deleteCycleData = (): Promise<void> =>
  customFetch<void>('/api/v1/cycle', { method: 'DELETE' });

/** Block D/2 `createCyclePeriod`. */
export const createCyclePeriod = (body: CyclePeriodCreate): Promise<CyclePeriod> =>
  customFetch<CyclePeriod>('/api/v1/cycle/periods', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block D/2 `updateCyclePeriod`. */
export const updateCyclePeriod = (periodId: number, body: CyclePeriodPatch): Promise<CyclePeriod> =>
  customFetch<CyclePeriod>(`/api/v1/cycle/periods/${periodId}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block D/2 `deleteCyclePeriod`. */
export const deleteCyclePeriod = (periodId: number): Promise<void> =>
  customFetch<void>(`/api/v1/cycle/periods/${periodId}`, { method: 'DELETE' });
