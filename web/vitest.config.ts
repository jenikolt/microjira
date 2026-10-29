import { defineConfig, mergeConfig } from 'vitest/config';
import viteConfig from './vite.config.ts';

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      include: [
        'src/**/*.test.{ts,tsx}',
        'scripts/**/*.test.mjs',
        // 044: the guard tests of the mockup app (planned overrides, frame registry).
        'mockups/src/**/*.test.{ts,tsx}',
        // 079: the thumbnail queue and index of the mockup dev server.
        'mockups/scripts/**/*.test.ts',
      ],
      env: { TZ: 'UTC' },
      // Two tests sit at the 5 s default on this dev machine and fail from suite load alone
      // (SettingsPage "saves the address on blur", ProjectNavList"/SettingsPage"/ProjectsHome
      // find-by timeouts): vitest spawns one worker per file, ~2 s each. The 20 s cap removes
      // that flake without changing isolation.
      testTimeout: 20000,
    },
  }),
);
