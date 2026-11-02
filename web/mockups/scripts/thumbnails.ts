/**
 * The thumbnail cache of the mockup gallery (task 079): a Vite plugin of the
 * dev server (`go tool task mockups`) only. It captures frame variants through
 * the Frame capture module (`capture.ts`) in a headless Chromium against the
 * dev server's own URL and keeps one JPEG per variant in
 * `web/mockups/__thumbs__/` (git-ignored) with `index.json`. A thumbnail is
 * captured when the gallery finds it missing, when the viewer opens its
 * variant and on «Refresh thumbnails»; nothing checks staleness.
 *
 * Endpoints: `GET /__thumbs/index.json`, `GET /__thumbs/<frame name>.jpg`,
 * `POST /__thumbs/refresh` `{ names, force }`. HMR events: `mockups:thumb`
 * after each capture, `mockups:thumbs-queue` on each queue change.
 *
 * Playwright, the registry and the capture module load on the first job, so
 * `vite build` and the preview never load them.
 */
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import type { IncomingMessage, ServerResponse } from 'node:http';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { Browser } from '@playwright/test';
import type { Plugin, ViteDevServer } from 'vite';
import type * as RegistryModule from '../src/frames/registry.ts';
import type * as CaptureModule from './capture.ts';

/** The capture of one frame variant, as the index keeps it. */
export interface ThumbEntry {
  /** ISO time of the last successful capture; null while no file exists. */
  capturedAt: string | null;
  /** The problems of the last capture: `[mockups]` warnings, page errors, a failure. */
  problems: string[];
}

/** Frame name → its last capture. */
export type ThumbIndex = Record<string, ThumbEntry>;

/** `pending`: queued or running; `done` and `total` count since the queue was last idle. */
export interface QueueState {
  pending: number;
  done: number;
  total: number;
}

/** What a capture of one frame name returns. */
export interface ThumbCapture {
  image: Uint8Array;
  problems: string[];
}

export interface ThumbStoreOptions {
  /** The cache folder; created on the first write. */
  dir: string;
  /** Captures one frame name. A throw keeps the old file and records the problem. */
  capture: (name: string) => Promise<ThumbCapture>;
  /** Captures at a time; default 3. */
  concurrency?: number;
  now?: () => Date;
  onThumb?: (name: string, entry: ThumbEntry) => void;
  onQueue?: (state: QueueState) => void;
  /** One line per problem, for the terminal. */
  onProblem?: (line: string) => void;
  /** The queue ran empty. */
  onIdle?: () => void;
}

export interface ThumbStore {
  index(): ThumbIndex;
  state(): QueueState;
  /** The JPEG path of a frame name. */
  file(name: string): string;
  hasFile(name: string): boolean;
  /**
   * Queues each name; `force: false` queues only names without a file. A name
   * already queued or running is not queued twice. Returns the names queued.
   */
  refresh(names: string[], force: boolean): string[];
  /** Resolves when the queue is empty. */
  idle(): Promise<void>;
}

/** The index file of the cache folder. */
export const indexFile = 'index.json';

function isEntry(value: unknown): value is ThumbEntry {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const entry = value as Record<string, unknown>;
  return (
    (entry.capturedAt === null || typeof entry.capturedAt === 'string') &&
    Array.isArray(entry.problems) &&
    entry.problems.every((problem) => typeof problem === 'string')
  );
}

/**
 * readIndex reads `index.json` of `dir`. A missing or broken file is an empty
 * index; an entry whose JPEG is gone loses its capture time.
 */
export function readIndex(dir: string): ThumbIndex {
  let parsed: unknown;
  try {
    parsed = JSON.parse(readFileSync(resolve(dir, indexFile), 'utf8'));
  } catch {
    return {};
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    return {};
  }

  const index: ThumbIndex = {};
  for (const [name, value] of Object.entries(parsed)) {
    if (isEntry(value)) {
      const present = existsSync(resolve(dir, `${name}.jpg`));
      index[name] = { capturedAt: present ? value.capturedAt : null, problems: value.problems };
    }
  }
  return index;
}

export function writeIndex(dir: string, index: ThumbIndex): void {
  mkdirSync(dir, { recursive: true });
  writeFileSync(resolve(dir, indexFile), `${JSON.stringify(index, null, 2)}\n`);
}

function errorProblems(name: string, error: unknown): string[] {
  const message = error instanceof Error ? error.message : String(error);
  const logged =
    typeof error === 'object' &&
    error !== null &&
    'problems' in error &&
    Array.isArray(error.problems)
      ? error.problems.filter((problem): problem is string => typeof problem === 'string')
      : [];
  return [...logged, message.startsWith(`${name}: `) ? message : `${name}: ${message}`];
}

/** createThumbStore is the cache folder, its index and the capture queue, without Chromium. */
export function createThumbStore(options: ThumbStoreOptions): ThumbStore {
  const { dir, capture } = options;
  const concurrency = options.concurrency ?? 3;
  const now = options.now ?? (() => new Date());
  const index = readIndex(dir);
  const queue: string[] = [];
  const running = new Set<string>();
  let done = 0;
  let total = 0;
  let waiters: (() => void)[] = [];

  const file = (name: string) => resolve(dir, `${name}.jpg`);
  const state = (): QueueState => ({ pending: queue.length + running.size, done, total });

  function finish(): void {
    options.onQueue?.(state());
    if (queue.length === 0 && running.size === 0) {
      const resolved = waiters;
      waiters = [];
      for (const wake of resolved) {
        wake();
      }
      options.onIdle?.();
    }
  }

  async function run(name: string): Promise<void> {
    let entry: ThumbEntry;
    try {
      const result = await capture(name);
      mkdirSync(dir, { recursive: true });
      writeFileSync(file(name), result.image);
      entry = { capturedAt: now().toISOString(), problems: result.problems };
    } catch (error) {
      entry = {
        capturedAt: index[name]?.capturedAt ?? null,
        problems: errorProblems(name, error),
      };
    }

    index[name] = entry;
    try {
      writeIndex(dir, index);
    } catch (error) {
      options.onProblem?.(`index.json: ${error instanceof Error ? error.message : String(error)}`);
    }
    for (const problem of entry.problems) {
      options.onProblem?.(problem);
    }
    options.onThumb?.(name, entry);

    running.delete(name);
    done += 1;
    pump();
    finish();
  }

  function pump(): void {
    while (running.size < concurrency && queue.length > 0) {
      const name = queue.shift() as string;
      running.add(name);
      void run(name);
    }
  }

  return {
    index: () => structuredClone(index),
    state,
    file,
    hasFile: (name) => existsSync(file(name)),
    refresh(names, force) {
      const queued: string[] = [];
      for (const name of names) {
        if (queue.includes(name) || running.has(name) || queued.includes(name)) {
          continue;
        }
        if (!force && existsSync(file(name))) {
          continue;
        }
        queued.push(name);
      }
      if (queued.length === 0) {
        return queued;
      }

      if (state().pending === 0) {
        done = 0;
        total = 0;
      }
      queue.push(...queued);
      total += queued.length;
      pump();
      options.onQueue?.(state());
      return queued;
    },
    idle() {
      if (state().pending === 0) {
        return Promise.resolve();
      }
      return new Promise((wake) => {
        waiters.push(wake);
      });
    },
  };
}

/** The checks of a `POST /__thumbs/refresh` body. */
export function parseRefresh(
  body: unknown,
  known: ReadonlySet<string>,
): { names: string[]; force: boolean } | { error: string } {
  if (typeof body !== 'object' || body === null) {
    return { error: 'the body is not a JSON object' };
  }
  const { names, force } = body as Record<string, unknown>;
  if (!Array.isArray(names) || !names.every((name) => typeof name === 'string')) {
    return { error: '`names` is not a list of frame names' };
  }
  if (typeof force !== 'boolean') {
    return { error: '`force` is not a boolean' };
  }
  const unknown = names.filter((name) => !known.has(name));
  if (unknown.length > 0) {
    return { error: `unknown frame names: ${unknown.join(', ')}` };
  }
  return { names, force };
}

/** The cache folder. */
export const thumbsDir = resolve(dirname(fileURLToPath(import.meta.url)), '../__thumbs__');
/** Chromium closes after this long without a job. */
const browserIdle = 60_000;
const jpegQuality = 80;
const route = '/__thumbs';

type Registry = typeof RegistryModule;
type Capture = typeof CaptureModule;

function send(res: ServerResponse, status: number, body: unknown): void {
  res.statusCode = status;
  res.setHeader('Content-Type', 'application/json');
  res.setHeader('Cache-Control', 'no-cache');
  res.end(JSON.stringify(body));
}

async function readBody(req: IncomingMessage): Promise<unknown> {
  const chunks: Buffer[] = [];
  for await (const chunk of req) {
    chunks.push(chunk as Buffer);
  }
  return JSON.parse(Buffer.concat(chunks).toString('utf8'));
}

/**
 * thumbnails is the Vite plugin of the thumbnail cache, for the dev server only
 * (`vite build` and `vite preview` leave it out, so `/__thumbs/*` answers 404
 * there).
 */
export function thumbnails(): Plugin {
  return {
    name: 'microjira-mockup-thumbnails',
    apply: (_config, env) => env.command === 'serve' && env.isPreview !== true,
    configureServer(server: ViteDevServer) {
      let browser: Promise<Browser> | null = null;
      let idleTimer: ReturnType<typeof setTimeout> | undefined;

      const registry = () => server.ssrLoadModule('/src/frames/registry.ts') as Promise<Registry>;
      const captureModule = () => server.ssrLoadModule('/scripts/capture.ts') as Promise<Capture>;

      async function closeBrowser(): Promise<void> {
        clearTimeout(idleTimer);
        const current = browser;
        browser = null;
        if (current !== null) {
          await (await current.catch(() => null))?.close();
        }
      }

      function launch(): Promise<Browser> {
        clearTimeout(idleTimer);
        if (browser === null) {
          const launching = import('@playwright/test').then(({ chromium }) => chromium.launch());
          launching.catch(() => {
            if (browser === launching) {
              browser = null;
            }
          });
          browser = launching;
        }
        return browser;
      }

      const store = createThumbStore({
        dir: thumbsDir,
        async capture(name) {
          const [{ frames, frameName }, { captureFrame }, chromium] = await Promise.all([
            registry(),
            captureModule(),
            launch(),
          ]);
          const target = frames
            .flatMap((frame) => frame.variants.map((key) => ({ frame, key })))
            .find(({ frame, key }) => frameName(frame.id, key) === name);
          if (target === undefined) {
            throw new Error(`${name}: not in the registry`);
          }
          const baseUrl = server.resolvedUrls?.local[0];
          if (baseUrl === undefined) {
            throw new Error(`${name}: the dev server has no local URL`);
          }
          const result = await captureFrame(chromium, baseUrl, target.frame, target.key, {
            image: { type: 'jpeg', quality: jpegQuality },
            fullPage: false,
          });
          return { image: result.image, problems: result.problems };
        },
        onThumb: (name, entry) => server.ws.send('mockups:thumb', { name, ...entry }),
        onQueue: (state) => server.ws.send('mockups:thumbs-queue', state),
        onProblem: (line) => server.config.logger.warn(`[thumbnails] ${line}`),
        onIdle() {
          clearTimeout(idleTimer);
          idleTimer = setTimeout(() => void closeBrowser(), browserIdle);
        },
      });

      server.httpServer?.once('close', () => void closeBrowser());

      server.middlewares.use(route, (req, res, next) => {
        const path = (req.url ?? '/').split('?', 1)[0] ?? '/';

        if (req.method === 'GET' && path === `/${indexFile}`) {
          send(res, 200, { thumbs: store.index(), queue: store.state() });
          return;
        }

        if (req.method === 'GET' && path.endsWith('.jpg')) {
          let name: string;
          try {
            name = decodeURIComponent(path.slice(1, -'.jpg'.length));
          } catch {
            name = '';
          }
          // Answer at once: a missing file is a 404, never a wait for its capture,
          // so the images never hold the browser's connections to this host.
          if (name === '' || /[/\\]|\.\./.test(name) || !store.hasFile(name)) {
            res.statusCode = 404;
            res.end();
            return;
          }
          res.statusCode = 200;
          res.setHeader('Content-Type', 'image/jpeg');
          res.setHeader('Cache-Control', 'no-cache');
          res.end(readFileSync(store.file(name)));
          return;
        }

        if (req.method === 'POST' && path === '/refresh') {
          void (async () => {
            try {
              const [body, { frames, frameName }] = await Promise.all([readBody(req), registry()]);
              const known = new Set(
                frames.flatMap((frame) => frame.variants.map((key) => frameName(frame.id, key))),
              );
              const parsed = parseRefresh(body, known);
              if ('error' in parsed) {
                send(res, 400, { error: parsed.error });
                return;
              }
              const queued = store.refresh(parsed.names, parsed.force);
              send(res, 200, { queued, queue: store.state() });
            } catch (error) {
              send(res, 400, { error: error instanceof Error ? error.message : String(error) });
            }
          })();
          return;
        }

        next();
      });
    },
  };
}
