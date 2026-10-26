import { defineConfig } from '@playwright/test';

/**
 * The e2e layer of A-15 (task 032): Chromium against the built binary, one
 * worker, no retries (a flow that fails twice is deleted or made
 * deterministic). `go tool task e2e` builds first; global setup starts the
 * Instances.
 */
export default defineConfig({
  testDir: './e2e',
  testMatch: '*.spec.ts',
  globalSetup: './e2e/global-setup.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: [['list']],
  outputDir: 'test-results',
  use: {
    browserName: 'chromium',
    locale: 'ru-RU',
    timezoneId: 'Europe/Moscow',
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
  },
});
