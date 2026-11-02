import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import {
  createThumbStore,
  indexFile,
  parseRefresh,
  readIndex,
  type ThumbCapture,
  writeIndex,
} from './thumbnails.ts';

/** A capture that waits until the test releases it. */
function gate() {
  const calls: { name: string; release: (result?: ThumbCapture | Error) => void }[] = [];
  const capture = (name: string) =>
    new Promise<ThumbCapture>((done, fail) => {
      calls.push({
        name,
        release: (result) => {
          if (result instanceof Error) {
            fail(result);
          } else {
            done(result ?? { image: new TextEncoder().encode(`jpeg ${name}`), problems: [] });
          }
        },
      });
    });
  return { calls, capture };
}

const at = new Date('2026-10-30T09:15:00.000Z');

let dir: string;

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), 'mj-thumbs-'));
});

afterEach(() => {
  rmSync(dir, { recursive: true, force: true });
});

describe('createThumbStore', () => {
  it('runs at most three captures at a time and writes each file and the index', async () => {
    const { calls, capture } = gate();
    const store = createThumbStore({ dir, capture, now: () => at });

    expect(store.refresh(['a D light', 'b D light', 'c D light', 'd D light'], false)).toEqual([
      'a D light',
      'b D light',
      'c D light',
      'd D light',
    ]);
    expect(calls.map((call) => call.name)).toEqual(['a D light', 'b D light', 'c D light']);
    expect(store.state()).toEqual({ pending: 4, done: 0, total: 4 });

    calls[0]?.release();
    await tick();
    expect(calls.map((call) => call.name)).toContain('d D light');
    expect(store.state()).toEqual({ pending: 3, done: 1, total: 4 });

    for (const call of calls.slice(1)) {
      call.release();
    }
    await store.idle();

    expect(store.state()).toEqual({ pending: 0, done: 4, total: 4 });
    expect(readFileSync(join(dir, 'a D light.jpg'), 'utf8')).toBe('jpeg a D light');
    expect(readIndex(dir)['d D light']).toEqual({
      capturedAt: '2026-10-30T09:15:00.000Z',
      problems: [],
    });
  });

  it('does not queue a name twice while it is queued or running', async () => {
    const { calls, capture } = gate();
    const store = createThumbStore({ dir, capture, concurrency: 1 });

    expect(store.refresh(['a D light', 'b D light', 'a D light'], true)).toEqual([
      'a D light',
      'b D light',
    ]);
    // a is running, b is queued.
    expect(store.refresh(['a D light', 'b D light', 'c D light'], true)).toEqual(['c D light']);
    expect(store.state()).toEqual({ pending: 3, done: 0, total: 3 });

    while (calls.some((call) => call !== undefined) && store.state().pending > 0) {
      const next = calls.shift();
      next?.release();
      await tick();
    }
    await store.idle();
    expect(store.state()).toEqual({ pending: 0, done: 3, total: 3 });
  });

  it('queues only names without a file unless forced', async () => {
    writeFileSync(join(dir, 'a D light.jpg'), 'old');
    const { calls, capture } = gate();
    const store = createThumbStore({ dir, capture });

    expect(store.refresh(['a D light', 'b D light'], false)).toEqual(['b D light']);
    calls[0]?.release();
    await store.idle();

    expect(store.refresh(['a D light', 'b D light'], false)).toEqual([]);
    expect(store.refresh(['a D light'], true)).toEqual(['a D light']);
    // A new run counts from zero.
    expect(store.state()).toEqual({ pending: 1, done: 0, total: 1 });
    calls[1]?.release();
    await store.idle();
    expect(readFileSync(join(dir, 'a D light.jpg'), 'utf8')).toBe('jpeg a D light');
  });

  it('keeps the old file on a failure, records the problem and continues', async () => {
    writeFileSync(join(dir, 'a D light.jpg'), 'old');
    writeIndex(dir, { 'a D light': { capturedAt: '2026-10-29T08:00:00.000Z', problems: [] } });
    const lines: string[] = [];
    const thumbs: string[] = [];
    const { calls, capture } = gate();
    const store = createThumbStore({
      dir,
      capture,
      onProblem: (line) => lines.push(line),
      onThumb: (name) => thumbs.push(name),
    });

    store.refresh(['a D light', 'b D light'], true);
    const failure = Object.assign(new Error('a D light: Timeout 30000ms exceeded'), {
      problems: ['a D light: [mockups] no recording for GET /api/v1/tags'],
    });
    calls[0]?.release(failure);
    calls[1]?.release({
      image: new TextEncoder().encode('b'),
      problems: ['b D light: page error boom'],
    });
    await store.idle();

    expect(readFileSync(join(dir, 'a D light.jpg'), 'utf8')).toBe('old');
    expect(store.index()['a D light']).toEqual({
      capturedAt: '2026-10-29T08:00:00.000Z',
      problems: [
        'a D light: [mockups] no recording for GET /api/v1/tags',
        'a D light: Timeout 30000ms exceeded',
      ],
    });
    expect(store.index()['b D light']?.problems).toEqual(['b D light: page error boom']);
    expect(lines).toEqual([
      'a D light: [mockups] no recording for GET /api/v1/tags',
      'a D light: Timeout 30000ms exceeded',
      'b D light: page error boom',
    ]);
    expect(thumbs).toEqual(['a D light', 'b D light']);
    expect(store.state()).toEqual({ pending: 0, done: 2, total: 2 });
  });

  it('records a failure without an old file as not captured', async () => {
    const { calls, capture } = gate();
    const store = createThumbStore({ dir, capture });

    store.refresh(['a D light'], false);
    calls[0]?.release(new Error('boom'));
    await store.idle();

    expect(store.index()['a D light']).toEqual({
      capturedAt: null,
      problems: ['a D light: boom'],
    });
    expect(existsSync(join(dir, 'a D light.jpg'))).toBe(false);
  });

  it('reports each queue change and the idle queue', async () => {
    const states: string[] = [];
    let idle = 0;
    const { calls, capture } = gate();
    const store = createThumbStore({
      dir,
      capture,
      onQueue: (state) => states.push(`${state.done}/${state.total}`),
      onIdle: () => {
        idle += 1;
      },
    });

    store.refresh(['a D light', 'b D light'], false);
    calls[0]?.release();
    calls[1]?.release();
    await store.idle();

    expect(states).toEqual(['0/2', '1/2', '2/2']);
    expect(idle).toBe(1);
  });
});

describe('readIndex', () => {
  it('reads an empty index from a missing or broken file', () => {
    expect(readIndex(join(dir, 'missing'))).toEqual({});
    writeFileSync(join(dir, indexFile), '{ not json');
    expect(readIndex(dir)).toEqual({});
  });

  it('survives a restart and drops the capture time of a deleted file', () => {
    writeFileSync(join(dir, 'a D light.jpg'), 'a');
    writeIndex(dir, {
      'a D light': { capturedAt: '2026-10-30T09:15:00.000Z', problems: [] },
      'b D light': { capturedAt: '2026-10-30T09:16:00.000Z', problems: ['b D light: x'] },
      broken: { capturedAt: 5, problems: [] } as never,
    });

    expect(readIndex(dir)).toEqual({
      'a D light': { capturedAt: '2026-10-30T09:15:00.000Z', problems: [] },
      'b D light': { capturedAt: null, problems: ['b D light: x'] },
    });
  });
});

describe('parseRefresh', () => {
  const known = new Set(['a D light', 'a D dark']);

  it('accepts known names and a force flag', () => {
    expect(parseRefresh({ names: ['a D dark'], force: true }, known)).toEqual({
      names: ['a D dark'],
      force: true,
    });
  });

  it('rejects unknown names and a wrong body', () => {
    expect(parseRefresh({ names: ['z M light'], force: false }, known)).toEqual({
      error: 'unknown frame names: z M light',
    });
    expect('error' in parseRefresh({ names: 'a D dark', force: false }, known)).toBe(true);
    expect('error' in parseRefresh({ names: [], force: 'yes' }, known)).toBe(true);
    expect('error' in parseRefresh(null, known)).toBe(true);
  });
});

/** Lets the settled captures run their bookkeeping. */
function tick(): Promise<void> {
  return new Promise((done) => setTimeout(done, 0));
}
