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
      },
    },
  },
});
