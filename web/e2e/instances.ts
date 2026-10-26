import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';

/**
 * The four server Instances of the e2e run (task 032, A-15): `smoke` (seeded,
 * smoke flows), `screens` (seeded, screenshots), `fresh` (no seed: frames 01,
 * 02 and 13) and `throttle` (no seed and never logged in: frame 03; a logged-in
 * IP is never throttled, task 033).
 */
export type InstanceName = 'smoke' | 'screens' | 'fresh' | 'throttle';

export interface InstanceSpec {
  name: InstanceName;
  port: number;
  /** `microjira seed` runs before `serve`. */
  seeded: boolean;
  /** Global setup logs in through the API and stores the session. */
  login: boolean;
}

/** The Owner password of every e2e Instance. */
export const PASSWORD = 'e2e-password-1';

export const INSTANCES: readonly InstanceSpec[] = [
  { name: 'smoke', port: 18480, seeded: true, login: true },
  { name: 'screens', port: 18481, seeded: true, login: true },
  { name: 'fresh', port: 18482, seeded: false, login: true },
  { name: 'throttle', port: 18483, seeded: false, login: false },
];

/** `web/`, from this file's URL (`web/package.json` has `"type": "module"`). */
export const WEB_DIR = fileURLToPath(new URL('..', import.meta.url));
export const REPO_DIR = path.dirname(path.resolve(WEB_DIR));
export const SCREENS_DIR = path.join(WEB_DIR, 'e2e', '__screens__');

/**
 * The temp root of the Instances: the git-ignored `tmp/` of the repo, not
 * `os.tmpdir()`. On the Windows dev machine `bin/microjira.exe` gets «Access is
 * denied» on every file it creates under `%TEMP%` (task 032, Report).
 */
export const E2E_ROOT = path.join(REPO_DIR, 'tmp', 'microjira-e2e');

export function instance(name: InstanceName): InstanceSpec {
  const spec = INSTANCES.find((candidate) => candidate.name === name);
  if (spec === undefined) {
    throw new Error(`unknown e2e instance ${name}`);
  }

  return spec;
}

/** `bin/microjira{{exeExt}}` of `go tool task build` (A-4). */
export function binaryPath(): string {
  const file = process.platform === 'win32' ? 'microjira.exe' : 'microjira';

  return path.join(REPO_DIR, 'bin', file);
}

export function baseURL(name: InstanceName): string {
  return `http://127.0.0.1:${instance(name).port}`;
}

export function dataDir(name: InstanceName): string {
  return path.join(E2E_ROOT, name, 'data');
}

export function logPath(name: InstanceName): string {
  return path.join(E2E_ROOT, name, 'server.log');
}

/** The storage state with the session cookie that global setup stored. */
export function authFile(name: InstanceName): string {
  return path.join(E2E_ROOT, `${name}.auth.json`);
}
