import { existsSync, readFileSync } from 'node:fs';
import { dirname, isAbsolute, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig, normalizePath, type Plugin } from 'vite';
import { thumbnails } from './mockups/scripts/thumbnails.ts';

/**
 * The mockup app (task 044, ADR 0008): its own root, entries and build, so
 * `web/dist` never holds mockup code. `go tool task mockups` serves it on 5174,
 * `mockups:build` writes `web/mockups/dist/`.
 */

const webDir = dirname(fileURLToPath(import.meta.url));

/** The product sources. */
export const srcDir = resolve(webDir, 'src');
/** The mockup app root. */
export const mockupsDir = resolve(webDir, 'mockups');
/** `planned/src/<path>` replaces `src/<path>` in the mockup build only. */
export const plannedDir = resolve(mockupsDir, 'planned/src');

/** Inside an override, `@product/<path>` imports the original `src/<path>`. */
const productPrefix = '@product/';

export interface PlannedOverridesOptions {
  srcDir: string;
  plannedDir: string;
}

/**
 * plannedOverrides is the planned override resolver: an import that resolves
 * to `src/<path>` resolves to `planned/src/<path>` when that file exists. The
 * prefix `@product/` always reaches the original module, so an override can
 * re-export it and add the planned UI. Overrides reach their product siblings
 * through `@product/` too.
 */
export function plannedOverrides(
  options: PlannedOverridesOptions = { srcDir, plannedDir },
): Plugin {
  return {
    name: 'microjira-planned-overrides',
    enforce: 'pre',
    async resolveId(source, importer, resolveOptions) {
      if (source.startsWith(productPrefix)) {
        const target = resolve(options.srcDir, source.slice(productPrefix.length));
        return this.resolve(normalizePath(target), importer, { ...resolveOptions, skipSelf: true });
      }

      if (importer === undefined || source.startsWith('\0')) {
        return null;
      }

      const resolved = await this.resolve(source, importer, { ...resolveOptions, skipSelf: true });
      if (resolved === null || resolved.external) {
        return resolved;
      }

      const [file, query = ''] = resolved.id.split('?', 2);
      const inSrc = relative(options.srcDir, file);
      if (inSrc.startsWith('..') || isAbsolute(inSrc)) {
        return resolved;
      }

      const override = resolve(options.plannedDir, inSrc);
      if (!existsSync(override)) {
        return resolved;
      }

      return normalizePath(override) + (query === '' ? '' : `?${query}`);
    },
  };
}

/**
 * recordedVersion is the `getMeta` version of the recorded seed instance. The
 * mockup build carries it as its own `VITE_APP_VERSION`, so the new-version
 * banner (P-19) shows only on a frame whose override answers another version
 * (frame 92), whatever the environment of the build says.
 */
function recordedVersion(): string {
  const file = resolve(mockupsDir, 'fixtures/recorded/seed/get_meta.json');
  if (!existsSync(file)) {
    return '';
  }
  const meta = JSON.parse(readFileSync(file, 'utf8')) as { version?: unknown };
  return typeof meta.version === 'string' ? meta.version : '';
}

export default defineConfig({
  root: mockupsDir,
  define: { 'import.meta.env.VITE_APP_VERSION': JSON.stringify(recordedVersion()) },
  // Relative asset URLs: the static build opens from any folder of any host (ADR 0005).
  base: './',
  publicDir: false,
  // thumbnails: the dev server only (task 079); the build and the preview leave it out.
  plugins: [plannedOverrides(), react(), thumbnails()],
  css: { postcss: webDir },
  server: {
    port: 5174,
    strictPort: true,
    fs: { allow: [webDir] },
  },
  preview: {
    port: 5174,
    strictPort: true,
  },
  build: {
    outDir: resolve(mockupsDir, 'dist'),
    emptyOutDir: true,
    chunkSizeWarningLimit: 4000,
    rolldownOptions: {
      input: {
        index: resolve(mockupsDir, 'index.html'),
        frame: resolve(mockupsDir, 'frame.html'),
      },
    },
  },
});
