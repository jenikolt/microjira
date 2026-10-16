import { describe, expect, it } from 'vitest';
import { ApiError } from './fetcher';
import { createQueryClient } from './queryClient';

/** retry runs the default retry rule of the SPA (A-14.1). */
function retry(failureCount: number, error: Error): boolean {
  const value = createQueryClient().getDefaultOptions().queries?.retry;

  if (typeof value !== 'function') {
    throw new Error('the default retry is not a function');
  }

  return value(failureCount, error);
}

describe('createQueryClient', () => {
  it('retry rules', () => {
    const notFound = new ApiError(404, 'not_found', null);
    const network = new TypeError('failed to fetch');

    expect(retry(0, notFound)).toBe(false);
    expect(retry(0, network)).toBe(true);
    expect(retry(1, network)).toBe(true);
    expect(retry(2, network)).toBe(false);
  });

  it('refetches on window focus', () => {
    expect(createQueryClient().getDefaultOptions().queries?.refetchOnWindowFocus).toBe(true);
  });
});
