import { type ChildProcess, spawn, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { type FullConfig, request } from '@playwright/test';
import {
  authFile,
  baseURL,
  binaryPath,
  dataDir,
  E2E_ROOT,
  INSTANCES,
  type InstanceSpec,
  logPath,
  PASSWORD,
  SCREENS_DIR,
} from './instances';

/** The retry options of every recursive remove: Windows holds a file for a moment after a kill. */
const REMOVE = { recursive: true, force: true, maxRetries: 10, retryDelay: 200 } as const;
const HEALTH_POLL_MS = 200;
const HEALTH_TIMEOUT_MS = 20_000;
const EXIT_TIMEOUT_MS = 10_000;

interface Running {
  spec: InstanceSpec;
  child: ChildProcess;
  log: number;
  exited: boolean;
}

/**
 * The environment of one Instance: no `MICROJIRA_*` variable of the developer
 * shell (a real Telegram token would start a second poller, A-11), plus the
 * e2e ones.
 */
function instanceEnv(spec: InstanceSpec): NodeJS.ProcessEnv {
  const env: NodeJS.ProcessEnv = {};
  for (const [key, value] of Object.entries(process.env)) {
    if (!key.toUpperCase().startsWith('MICROJIRA_')) {
      env[key] = value;
    }
  }

  env.MICROJIRA_DATA_DIR = dataDir(spec.name);
  env.MICROJIRA_LISTEN_ADDR = `127.0.0.1:${spec.port}`;
  env.MICROJIRA_PASSWORD = PASSWORD;
  env.MICROJIRA_LOG_LEVEL = 'warn';

  return env;
}

function logTail(spec: InstanceSpec): string {
  try {
    return fs.readFileSync(logPath(spec.name), 'utf8').slice(-2_000);
  } catch {
    return '(no log)';
  }
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function waitHealthy(running: Running): Promise<void> {
  const deadline = Date.now() + HEALTH_TIMEOUT_MS;
  const url = `${baseURL(running.spec.name)}/healthz`;

  while (Date.now() < deadline) {
    if (running.exited) {
      throw new Error(`e2e instance ${running.spec.name} exited early:\n${logTail(running.spec)}`);
    }

    try {
      const response = await fetch(url);
      if (response.status === 200) {
        return;
      }
    } catch {
      // Not listening yet.
    }

    await sleep(HEALTH_POLL_MS);
  }

  throw new Error(
    `e2e instance ${running.spec.name} not healthy after ${HEALTH_TIMEOUT_MS} ms:\n${logTail(running.spec)}`,
  );
}

function start(spec: InstanceSpec, bin: string): Running {
  const env = instanceEnv(spec);
  fs.mkdirSync(dataDir(spec.name), { recursive: true });

  if (spec.seeded) {
    const result = spawnSync(bin, ['seed'], { env, encoding: 'utf8', windowsHide: true });
    if (result.status !== 0) {
      throw new Error(
        `microjira seed (${spec.name}) exited ${result.status}: ${result.stderr || result.error?.message}`,
      );
    }
  }

  const log = fs.openSync(logPath(spec.name), 'a');
  const child = spawn(bin, ['serve'], { env, stdio: ['ignore', log, log], windowsHide: true });
  const running: Running = { spec, child, log, exited: false };
  child.on('exit', () => {
    running.exited = true;
  });

  return running;
}

async function stop(running: Running): Promise<void> {
  if (!running.exited) {
    const exited = new Promise<void>((resolve) => {
      running.child.once('exit', () => resolve());
    });
    running.child.kill();
    await Promise.race([exited, sleep(EXIT_TIMEOUT_MS)]);
  }

  try {
    fs.closeSync(running.log);
  } catch {
    // Already closed.
  }
}

async function login(spec: InstanceSpec): Promise<void> {
  const context = await request.newContext({ baseURL: baseURL(spec.name) });
  try {
    const response = await context.post('/api/v1/auth/login', { data: { password: PASSWORD } });
    if (response.status() !== 204) {
      throw new Error(`login on ${spec.name}: ${response.status()} ${await response.text()}`);
    }

    await context.storageState({ path: authFile(spec.name) });
  } finally {
    await context.dispose();
  }
}

/**
 * Global setup of the e2e run (task 032): starts the four Instances from the
 * built binary on fresh temp data dirs, seeds two of them and stores a
 * logged-in session for every Instance except `throttle`. The returned
 * function is the teardown (Playwright 1.64).
 */
export default async function globalSetup(_config: FullConfig): Promise<() => Promise<void>> {
  fs.rmSync(E2E_ROOT, REMOVE);
  fs.rmSync(SCREENS_DIR, REMOVE);
  fs.mkdirSync(E2E_ROOT, { recursive: true });
  fs.mkdirSync(SCREENS_DIR, { recursive: true });

  const bin = binaryPath();
  if (!fs.existsSync(bin)) {
    throw new Error('run "go tool task e2e" (it builds bin/microjira first)');
  }

  const started: Running[] = [];

  async function teardown(): Promise<void> {
    await Promise.all(started.map(stop));
    fs.rmSync(E2E_ROOT, REMOVE);
  }

  try {
    for (const spec of INSTANCES) {
      fs.mkdirSync(path.dirname(logPath(spec.name)), { recursive: true });
      const running = start(spec, bin);
      started.push(running);
      await waitHealthy(running);

      if (spec.login) {
        await login(spec);
      }
    }
  } catch (error) {
    await Promise.all(started.map(stop));
    throw error;
  }

  return teardown;
}
