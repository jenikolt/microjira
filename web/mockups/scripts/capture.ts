/**
 * The Frame capture module (task 079): brings one frame variant to its
 * captured state in a Chromium of Playwright and takes the screenshot.
 * `mockups:shots` (`shots.ts`) and the thumbnail cache of the dev server
 * (`thumbnails.ts`) both capture through it, so a thumbnail shows the state of
 * the PNG. It writes no file: the caller decides where the image goes. Node
 * runs this file directly (type stripping) and Vite loads it in the dev server,
 * so it imports Playwright for its types only.
 */
import type { Browser, Locator, Page } from '@playwright/test';
import {
  defaultTimeZone,
  frameName,
  frameUrl,
  variantPlay,
  variantSpec,
} from '../src/frames/registry.ts';
import type { FrameDef, PlayStep, PlayTarget, VariantKey } from '../src/frames/types.ts';

/** The prefix of the fixture API warnings (`src/fixtures/api.ts`). */
const warningPrefix = '[mockups]';
/** The wait for `html[data-frame-ready]`; a cold dev server compiles the modules first. */
const readyTimeout = 30_000;
/** Menus and dialogs open with a spring (brief §16); they settle after the play steps. */
const playSettle = 600;
/** The settle after the full-page resize. */
const resizeSettle = 300;

export interface CaptureOptions {
  /** The image format: PNG, or JPEG with a quality of 0–100. */
  image: { type: 'png' } | { type: 'jpeg'; quality: number };
  /** A `fullPage` frame takes the height of its content; otherwise every frame takes its viewport. */
  fullPage: boolean;
}

export interface FrameCapture {
  /** The frame name `<ID> <D|M> <light|dark>`. */
  name: string;
  image: Buffer;
  /** `[mockups]` console warnings and page errors, each prefixed with the frame name. */
  problems: string[];
}

/** A capture that did not reach its screenshot; `problems` holds those logged before the failure. */
export class FrameCaptureError extends Error {
  readonly problems: string[];

  constructor(name: string, cause: unknown, problems: string[]) {
    super(`${name}: ${cause instanceof Error ? cause.message : String(cause)}`, { cause });
    this.name = 'FrameCaptureError';
    this.problems = problems;
  }
}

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

/** The play steps with real Playwright input: a hover holds CSS `:hover` during the capture. */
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

/**
 * captureFrame opens the variant `key` of `frame` from the mockup app at
 * `baseUrl` in its own browser context (viewport, color scheme, time zone of
 * the variant, locale `ru-RU`), waits for the frame to be ready, runs its play
 * steps, lets them settle and returns the screenshot. A timeout or a failed step
 * throws a FrameCaptureError whose message starts with the frame name.
 */
export async function captureFrame(
  browser: Browser,
  baseUrl: string,
  frame: FrameDef,
  key: VariantKey,
  options: CaptureOptions,
): Promise<FrameCapture> {
  const spec = variantSpec(key);
  const name = frameName(frame.id, key);
  const fullPage = options.fullPage && frame.fullPage === true;
  const problems: string[] = [];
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
    await page.waitForSelector('html[data-frame-ready]', { timeout: readyTimeout });

    const steps = variantPlay(frame, key);
    if (steps.length > 0) {
      await play(page, steps);
      await page.waitForTimeout(playSettle);
    }

    if (fullPage) {
      // A full-page frame is as tall as its content (brief §13 rows 80, 81):
      // the viewport takes the height of the rendered root, so fixed parts such
      // as the sidebar run the whole height too.
      const height = await page.evaluate(() =>
        Math.ceil(document.getElementById('root')?.getBoundingClientRect().height ?? 0),
      );
      if (height > 0 && height !== spec.height) {
        await page.setViewportSize({ width: spec.width, height });
        await page.waitForTimeout(resizeSettle);
      }
    }

    const image = await page.screenshot(
      options.image.type === 'jpeg'
        ? { type: 'jpeg', quality: options.image.quality, fullPage }
        : { type: 'png', fullPage },
    );

    return { name, image, problems };
  } catch (error) {
    throw new FrameCaptureError(name, error, problems);
  } finally {
    await context.close();
  }
}
