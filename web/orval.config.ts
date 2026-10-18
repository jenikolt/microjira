import { defineConfig } from 'orval';

export default defineConfig({
  microjira: {
    input: '../api/openapi.yaml',
    output: {
      mode: 'tags-split',
      target: 'src/api/gen/endpoints',
      schemas: 'src/api/gen/model',
      client: 'react-query',
      httpClient: 'fetch',
      baseUrl: { getBaseUrlFromSpecification: true },
      clean: true,
      override: {
        mutator: { path: 'src/api/fetcher.ts', name: 'customFetch' },
        fetch: { includeHttpResponseReturnType: false },
        query: { version: 5 },
        // The Archive pages by `nextCursor` (P-13): one infinite hook whose
        // page parameter is the `cursor` query string (021).
        operations: {
          listArchive: {
            query: { useQuery: true, useInfinite: true, useInfiniteQueryParam: 'cursor' },
          },
        },
      },
    },
  },
});
