import fs from 'node:fs';
import path from 'node:path';
import { expect, test } from '@playwright/test';
import { BUILT_PHASES, FRAMES, type Frame, type Variant } from './frames';
import { type Api, apiFor } from './helpers';
import { authFile, baseURL, REPO_DIR, SCREENS_DIR } from './instances';

/**
 * The screenshot spec of A-15 (task 032): captures, not assertions. A guard
 * keeps the manifest equal to the `docs/design/README.md` frame table, one
 * test captures each frame variant into `web/e2e/__screens__/`, and a last
 * guard checks the file set.
 */

const FILE_VARIANT: Record<string, Variant> = {
  'desktop.light': 'D/L',
  'desktop.dark': 'D/D',
  'mobile.light': 'M/L',
  'mobile.dark': 'M/D',
};

function fileName(id: string, variant: Variant): string {
  const device = variant.startsWith('D') ? 'desktop' : 'mobile';
  const scheme = variant.endsWith('L') ? 'light' : 'dark';

  return `${id}.${device}.${scheme}.png`;
}

/** `id variant` keys of the frame table rows the product has built. */
function tableKeys(): string[] | null {
  const file = path.join(REPO_DIR, 'docs', 'design', 'README.md');
  if (!fs.existsSync(file)) {
    return null;
  }

  const lines = fs.readFileSync(file, 'utf8').split(/\r?\n/);
  const header = lines.findIndex((line) =>
    /^\|\s*ID\s*\|\s*Files\s*\|\s*Route \+ query\s*\|\s*State\s*\|/.test(line),
  );
  if (header < 0) {
    return null;
  }

  const keys: string[] = [];
  // header, then the `|---|` row, then the frame rows up to the first non-table line.
  for (const line of lines.slice(header + 2)) {
    if (!line.startsWith('|')) {
      break;
    }

    const [, id, files, route, state] = line.split('|').map((cell) => cell.trim());
    if (route.includes('design-only') || state.includes('design-only')) {
      continue;
    }

    const planned = /^\(phase ([^)]*)\)/.exec(state);
    if (planned !== null && !BUILT_PHASES.includes(planned[1])) {
      continue;
    }

    for (const [match] of files.matchAll(/(desktop|mobile)\.(light|dark)/g)) {
      keys.push(`${id} ${FILE_VARIANT[match]}`);
    }
  }

  return keys;
}

function manifestKeys(): string[] {
  return FRAMES.flatMap((frame) => frame.variants.map((variant) => `${frame.id} ${variant}`));
}

test('manifest matches docs/design/README.md', () => {
  const table = tableKeys();
  if (table === null) {
    throw new Error(
      'docs/design/README.md has no frame table: write docs/tasks/032-e2e-screenshots.questions.md (AGENTS.md, Ambiguity)',
    );
  }

  const manifest = manifestKeys();
  const missing = table.filter((key) => !manifest.includes(key));
  const extra = manifest.filter((key) => !table.includes(key));
  expect({ missing, extra }, 'frames.ts against the docs/design/README.md frame table').toEqual({
    missing: [],
    extra: [],
  });
  expect(manifest.length).toBe(table.length);
});

const apis = new Map<Frame['instance'], Api>();

function apiOf(frame: Frame): Api {
  let api = apis.get(frame.instance);
  if (api === undefined) {
    api = apiFor(frame.instance);
    apis.set(frame.instance, api);
  }

  return api;
}

test.afterAll(async () => {
  for (const api of apis.values()) {
    await api.dispose();
  }
  apis.clear();
});

/** Non-destructive frames in manifest order, then 54, then 12 (both change server state). */
const ORDER = [
  ...FRAMES.filter((frame) => frame.destructive !== true),
  ...['54-task-conflict', '12-agenda-empty'].map((id) => {
    const frame = FRAMES.find((candidate) => candidate.id === id);
    if (frame === undefined) {
      throw new Error(`no frame ${id}`);
    }
    return frame;
  }),
];

for (const frame of ORDER) {
  for (const variant of frame.variants) {
    test(`${frame.id} ${variant}`, async ({ browser }) => {
      const mobile = variant.startsWith('M');
      const context = await browser.newContext({
        baseURL: baseURL(frame.instance),
        storageState: frame.auth ? authFile(frame.instance) : undefined,
        locale: 'ru-RU',
        timezoneId: frame.timezoneId ?? 'Europe/Moscow',
        colorScheme: variant.endsWith('L') ? 'light' : 'dark',
        ...(mobile
          ? { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true }
          : { viewport: { width: 1440, height: 900 } }),
      });
      const after: Array<() => void> = [];

      try {
        const page = await context.newPage();
        await frame.run({
          page,
          context,
          api: apiOf(frame),
          mobile,
          afterShot: (fn) => after.push(fn),
        });
        if (frame.fullPage === true) {
          // As `mockups:shots`: the viewport takes the content height, so the
          // fixed sidebar and the wallpaper run the whole page, not 900 px.
          const height = await page.evaluate(() => document.documentElement.scrollHeight);
          const viewport = page.viewportSize();
          if (viewport !== null && height > viewport.height) {
            await page.setViewportSize({ width: viewport.width, height });
          }
        }
        await page.waitForTimeout(300);
        await page.screenshot({
          path: path.join(SCREENS_DIR, fileName(frame.id, variant)),
          fullPage: frame.fullPage ?? false,
          animations: 'disabled',
          caret: 'hide',
        });
      } finally {
        for (const fn of after) {
          fn();
        }
        await context.close();
      }
    });
  }
}

test('every frame file exists', () => {
  const expected = FRAMES.flatMap((frame) =>
    frame.variants.map((variant) => fileName(frame.id, variant)),
  ).sort();
  const written = fs
    .readdirSync(SCREENS_DIR)
    .filter((file) => file.endsWith('.png'))
    .sort();

  expect(written).toEqual(expected);
  expect(written).toHaveLength(57);
});
