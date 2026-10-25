import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { missingVersionMessage, writeStamp } from './write-version.mjs';

describe('writeStamp', () => {
  let dir;

  beforeEach(() => {
    dir = mkdtempSync(join(tmpdir(), 'write-version-'));
  });

  afterEach(() => {
    rmSync(dir, { recursive: true, force: true });
  });

  it('writes the trimmed value without a trailing newline', () => {
    expect(writeStamp(dir, '  a61ea07-dirty\n')).toBe('a61ea07-dirty');
    expect(readFileSync(join(dir, 'version.txt'), 'utf8')).toBe('a61ea07-dirty');
  });

  it('replaces an older stamp', () => {
    writeStamp(dir, 'de0a2b9-dirty');
    writeStamp(dir, 'a61ea07');
    expect(readFileSync(join(dir, 'version.txt'), 'utf8')).toBe('a61ea07');
  });

  it.each([undefined, '', '   \n'])('rejects %j and writes no file', (value) => {
    expect(() => writeStamp(dir, value)).toThrow(missingVersionMessage);
    expect(existsSync(join(dir, 'version.txt'))).toBe(false);
  });
});

describe('main', () => {
  it('fails with one stderr line when VITE_APP_VERSION is blank', () => {
    const script = join(dirname(fileURLToPath(import.meta.url)), 'write-version.mjs');
    const result = spawnSync(process.execPath, [script], {
      env: { ...process.env, VITE_APP_VERSION: ' ' },
      encoding: 'utf8',
    });
    expect(result.status).toBe(1);
    expect(result.stderr).toBe(`${missingVersionMessage}\n`);
  });
});
