/**
 * `go tool task mockups:shots` (task 044, ADR 0008): serves the static build of
 * the mockup app, captures every registered frame variant through the Frame
 * capture module (`capture.ts`: viewport, color scheme, time zone, play steps
 * with real input, settle delays) and writes `<ID> <D|M> <light|dark>.png` into
 * `web/mockups/__screens__/`. A fixture API warning or a page error fails the
 * run. Node runs this file directly (type stripping); build first.
 */
import { mkdirSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { type Browser, chromium } from '@playwright/test';
import { preview } from 'vite';
import { frames } from '../src/frames/registry.ts';
import { captureFrame } from './capture.ts';

const webDir = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const outDir = resolve(webDir, 'mockups/__screens__');

async function capture(browser: Browser, baseUrl: string, problems: string[]): Promise<number> {
  let count = 0;

  for (const frame of frames) {
    for (const key of frame.variants) {
      const shot = await captureFrame(browser, baseUrl, frame, key, {
        image: { type: 'png' },
        fullPage: true,
      });
      problems.push(...shot.problems);
      writeFileSync(resolve(outDir, `${shot.name}.png`), shot.image);
      count += 1;
      console.log(`  ${shot.name}.png`);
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
