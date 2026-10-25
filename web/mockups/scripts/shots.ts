/**
 * `go tool task mockups:shots` (task 044, ADR 0008): serves the static build of
 * the mockup app, opens every registered frame variant in Chromium at its
 * viewport, color scheme and time zone, runs its play steps with real input (a
 * hover stays during the capture) and writes `<ID> <D|M> <light|dark>.png` into
 * `web/mockups/__screens__/`. A fixture API warning or a page error fails the
 * run. Node runs this file directly (type stripping); build first.
 */
import { mkdirSync, readdirSync, rmSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { type Browser, chromium, type Locator, type Page } from '@playwright/test';
import { preview } from 'vite';
import {
  defaultTimeZone,
  frameName,
  frames,
  frameUrl,
  variantPlay,
  variantSpec,
} from '../src/frames/registry.ts';
import type { PlayStep, PlayTarget } from '../src/frames/types.ts';

const webDir = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const outDir = resolve(webDir, 'mockups/__screens__');
/** The prefix of the fixture API warnings (`src/fixtures/api.ts`). */
const warningPrefix = '[mockups]';

function locate(page: Page, target: PlayTarget): Locator {
  if ('role' in target) {
    return page.getByRole(target.role as Parameters<Page['getByRole']>[0], {
      name: target.name,
      exact: true,
    });
  }
  if ('text' in target) {
    return page.getByText(target.text, { exact: true });
  }
  if ('label' in target) {
    return page.getByLabel(target.label, { exact: true });
  }
  return page.locator(target.css);
}

async function play(page: Page, steps: PlayStep[]): Promise<void> {
  for (const step of steps) {
    const element = locate(page, step.target);

    switch (step.action) {
      case 'click':
        await element.click({ force: step.force === true });
        break;
      case 'hover':
        await element.hover();
        break;
      case 'type':
        await element.pressSequentially(step.text);
        break;
      case 'press':
        await element.press(step.key);
        break;
    }
  }
}

async function capture(browser: Browser, baseUrl: string, problems: string[]): Promise<number> {
  let count = 0;

  for (const frame of frames) {
    for (const key of frame.variants) {
      const spec = variantSpec(key);
      const name = frameName(frame.id, key);
      const context = await browser.newContext({
        viewport: { width: spec.width, height: spec.height },
        deviceScaleFactor: 1,
        colorScheme: spec.scheme,
        timezoneId: frame.timeZone ?? defaultTimeZone,
        locale: 'ru-RU',
      });

      try {
        const page = await context.newPage();

        page.on('console', (message) => {
          if (message.text().startsWith(warningPrefix)) {
            problems.push(`${name}: ${message.text()}`);
          }
        });
        page.on('pageerror', (error) => problems.push(`${name}: page error ${error.message}`));

        await page.goto(new URL(frameUrl(frame.id, key, { play: false }), baseUrl).toString());
        await page.waitForSelector('html[data-frame-ready]', { timeout: 30_000 });

        const steps = variantPlay(frame, key);
        if (steps.length > 0) {
          await play(page, steps);
          // Menus and dialogs open with a spring (brief §16); let them settle.
          await page.waitForTimeout(600);
        }

        if (frame.fullPage === true) {
          // A full-page frame is as tall as its content (brief §13 rows 80,
          // 81): the viewport takes the height of the rendered root, so fixed
          // parts such as the sidebar run the whole height too.
          const height = await page.evaluate(() =>
            Math.ceil(document.getElementById('root')?.getBoundingClientRect().height ?? 0),
          );
          if (height > 0 && height !== spec.height) {
            await page.setViewportSize({ width: spec.width, height });
            await page.waitForTimeout(300);
          }
        }

        await page.screenshot({
          path: resolve(outDir, `${name}.png`),
          fullPage: frame.fullPage === true,
        });
        count += 1;
        console.log(`  ${name}.png`);
      } finally {
        await context.close();
      }
    }
  }

  return count;
}

async function main(): Promise<void> {
  rmSync(outDir, { recursive: true, force: true });
  mkdirSync(outDir, { recursive: true });

  const server = await preview({
    configFile: resolve(webDir, 'vite.mockups.config.ts'),
    logLevel: 'warn',
    // Another port than `go tool task mockups`, which may be running.
    preview: { port: 5175, strictPort: false, open: false },
  });
  const baseUrl = server.resolvedUrls?.local[0];
  if (baseUrl === undefined) {
    throw new Error('vite preview has no local URL');
  }

  const browser = await chromium.launch();
  const problems: string[] = [];

  try {
    const count = await capture(browser, baseUrl, problems);
    const written = readdirSync(outDir).filter((file) => file.endsWith('.png')).length;
    console.log(`${written} screenshots in ${outDir} (${count} frame variants registered)`);
  } finally {
    await browser.close();
    await server.close();
  }

  if (problems.length > 0) {
    console.error(problems.join('\n'));
    process.exitCode = 1;
  }
}

await main();
