import { QueryClient } from '@tanstack/react-query';
import { ApiError } from './fetcher';

/**
 * createQueryClient builds the one QueryClient of the SPA with the A-14.1
 * retry rule: a network error retries twice, a 4xx never (the answer is not
 * going to change).
 */
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: (failureCount, error) =>
          failureCount < 2 &&
          !(error instanceof ApiError && error.status >= 400 && error.status < 500),
        refetchOnWindowFocus: true,
      },
    },
  });
}
