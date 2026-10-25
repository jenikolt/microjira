import { delay, getResponse, HttpResponse, http } from 'msw';
import { plannedAnswer, plannedBody } from '../../planned/data/index.ts';
import type { Instance, RecordingRef, RequestOverride } from '../frames/types.ts';

/** One entry of `recorded/<instance>/index.json`, as the recorder writes it. */
interface Recording {
  method: string;
  path: string;
  query: string;
  status: number;
  contentType: string;
  /** The body file next to index.json; empty for an answer without a body. */
  file: string;
}

/** `recorded/<instance>/ids.json`: names → ids. */
export interface InstanceIds {
  projects: Record<string, number>;
  columns: Record<string, number>;
  tasks: Record<string, number>;
  attachments: Record<string, number>;
}

const recordedRoot = '../../fixtures/recorded/';

const indexFiles = import.meta.glob<Recording[]>('../../fixtures/recorded/*/index.json', {
  eager: true,
  import: 'default',
});

const idFiles = import.meta.glob<InstanceIds>('../../fixtures/recorded/*/ids.json', {
  eager: true,
  import: 'default',
});

/** Every recorded file as a URL; a body is fetched only when a frame asks for it. */
const bodyUrls = import.meta.glob<string>('../../fixtures/recorded/*/*', {
  eager: true,
  query: '?url',
  import: 'default',
});

/** The log prefix of every fixture API warning; `mockups:shots` fails on it. */
export const warningPrefix = '[mockups]';

export function instanceIds(instance: Instance): InstanceIds {
  const ids = idFiles[`${recordedRoot}${instance}/ids.json`];
  if (ids === undefined) {
    throw new Error(`no recorded instance ${instance}: run go tool task mockups:fixtures`);
  }
  return ids;
}

/** resolveApiNames replaces every `{kind:name}` placeholder of an API path with its id. */
export function resolveApiNames(value: string, ids: InstanceIds): string {
  return value.replace(
    /\{(project|column|task|attachment):([^}]+)\}/g,
    (match, kind: string, name: string) => {
      const table = {
        project: ids.projects,
        column: ids.columns,
        task: ids.tasks,
        attachment: ids.attachments,
      }[kind as 'project' | 'column' | 'task' | 'attachment'];
      const id = table[name];
      if (id === undefined) {
        throw new Error(`placeholder ${match}: no ${kind} named ${name}`);
      }
      return String(id);
    },
  );
}

/**
 * resolveRouteNames replaces every `<name>` of a frame URL with the id of the
 * Project, Task, Attachment or Column (`<Project/Column>`) of that name.
 */
export function resolveRouteNames(url: string, ids: InstanceIds): string {
  return url.replace(/<([^>]+)>/g, (match, name: string) => {
    const found = [ids.projects, ids.tasks, ids.attachments, ids.columns]
      .map((table) => table[name])
      .filter((id) => id !== undefined);
    if (found.length !== 1) {
      throw new Error(`route placeholder ${match}: ${found.length} names match`);
    }
    return String(found[0]);
  });
}

/** The query in one canonical order, so `a=1&b=2` and `b=2&a=1` are one key. */
function canonicalQuery(query: string): string {
  const params = new URLSearchParams(query);
  params.sort();
  return params.toString();
}

function findRecording(
  instance: Instance,
  method: string,
  path: string,
  query: string,
): Recording | undefined {
  const index = indexFiles[`${recordedRoot}${instance}/index.json`] ?? [];
  const key = canonicalQuery(query);
  return index.find(
    (entry) =>
      entry.method === method && entry.path === path && canonicalQuery(entry.query) === key,
  );
}

/** The default Problem `code` of an error status (A-7). */
function defaultCode(status: number): string {
  switch (status) {
    case 400:
      return 'validation_failed';
    case 401:
      return 'unauthorized';
    case 404:
      return 'not_found';
    case 409:
      return 'version_conflict';
    case 429:
      return 'too_many_attempts';
    default:
      return 'internal';
  }
}

function problem(status: number, code: string, retryAfterSeconds?: number): Response {
  const headers: Record<string, string> = { 'Content-Type': 'application/problem+json' };
  const body: Record<string, unknown> = {
    type: 'about:blank',
    title: `mockup ${status}`,
    status,
    code,
  };

  // The login throttle sends the wait twice: in the Problem and as `Retry-After` (A-8).
  if (retryAfterSeconds !== undefined) {
    body.retryAfterSeconds = retryAfterSeconds;
    headers['Retry-After'] = String(retryAfterSeconds);
  }

  return HttpResponse.json(body, { status, headers });
}

/** True once `goOffline` ran: every later `fetch` of the frame page fails. */
let offline = false;

/**
 * goOffline turns the network off the way Playwright `setOffline` does (frame
 * 91): `navigator.onLine` reads false, the window gets the `offline` event, and
 * every later `fetch` rejects with the TypeError of a failed request.
 */
export function goOffline(): void {
  offline = true;
  Object.defineProperty(window.navigator, 'onLine', { configurable: true, get: () => false });
  window.dispatchEvent(new Event('offline'));
}

/** An Attachment URL of the API (`Attachment.url`, and the images of a Description). */
const attachmentUrl = /\/api\/v1\/attachments\/(\d+)/g;

/**
 * withAttachmentFiles points every Attachment URL of a JSON body at the
 * recorded image file of the instance (task 064). An `<img>` loads its `src`
 * without `fetch`, so the fixture API never sees that request; the recorded
 * file is a static asset of the mockup app instead.
 */
function withAttachmentFiles(instance: Instance, text: string): string {
  return text.replace(attachmentUrl, (match) => {
    const recording = findRecording(instance, 'GET', match, '');
    const url =
      recording === undefined
        ? undefined
        : bodyUrls[`${recordedRoot}${instance}/${recording.file}`];
    if (url === undefined) {
      console.warn(`${warningPrefix} no recording: GET ${match} (instance ${instance})`);
      return match;
    }
    return url;
  });
}

async function recordedResponse(
  instance: Instance,
  recording: Recording,
  status: number,
  realFetch: typeof fetch,
  phases: string[],
): Promise<Response> {
  if (recording.file === '' || status === 204) {
    return new HttpResponse(null, { status });
  }

  const url = bodyUrls[`${recordedRoot}${instance}/${recording.file}`];
  if (url === undefined) {
    throw new Error(`recorded body ${instance}/${recording.file} is missing`);
  }

  const headers = { 'Content-Type': recording.contentType };
  const answer = await realFetch(url);

  if (recording.file.endsWith('.json')) {
    const text = withAttachmentFiles(instance, await answer.text());
    const body = plannedBody(phases, recording.path, JSON.parse(text), instanceIds(instance));
    return new HttpResponse(JSON.stringify(body), { status, headers });
  }

  return new HttpResponse(await answer.arrayBuffer(), { status, headers });
}

export interface FixtureApiOptions {
  instance: Instance;
  overrides: RequestOverride[];
  /** The planned phases of the frame: their planned data joins the recorded answers. */
  phases: string[];
}

/**
 * installFixtureApi answers every `/api/*` request of the frame page from the
 * recorded files: `window.fetch` hands the request to MSW `getResponse` with
 * one handler, so no Service Worker is needed and a static build works over
 * plain HTTP (ADR 0005). A GET without a recording answers 404 with a Problem
 * and a console warning; a write is a no-op: the recorded GET of the same path
 * for PATCH and PUT, else 204. A frame with planned `phases` gets their planned
 * data (`web/mockups/planned/data/`) in the recorded JSON answers, and the
 * planned answers that no Instance can record (a planned POST such as
 * `buildPlanDraft` too).
 */
export function installFixtureApi({ instance, overrides, phases }: FixtureApiOptions): void {
  const realFetch = window.fetch.bind(window);
  const ids = instanceIds(instance);

  const resolvedOverrides = overrides.map((override) => ({
    ...override,
    path: resolveApiNames(override.path, ids),
    after:
      override.after === undefined
        ? undefined
        : { ...override.after, path: resolveApiNames(override.after.path, ids) },
  }));

  /** Every `METHOD path` the frame page has sent, for the `after` of an override. */
  const sent = new Set<string>();

  function wasSent(after: { method?: string; path: string }): boolean {
    return after.method === undefined
      ? [...sent].some((entry) => entry.endsWith(` ${after.path}`))
      : sent.has(`${after.method} ${after.path}`);
  }

  function matchOverride(method: string, path: string, query: string) {
    return resolvedOverrides.find(
      (override) =>
        (override.method === undefined || override.method === method) &&
        override.path === path &&
        (override.query === undefined ||
          canonicalQuery(override.query) === canonicalQuery(query)) &&
        (override.after === undefined || wasSent(override.after)),
    );
  }

  function findRef(ref: RecordingRef): [Instance, Recording | undefined] {
    const refInstance = ref.instance ?? instance;
    const refIds = instanceIds(refInstance);
    return [
      refInstance,
      findRecording(
        refInstance,
        ref.method ?? 'GET',
        resolveApiNames(ref.path, refIds),
        ref.query === undefined ? '' : resolveApiNames(ref.query, refIds),
      ),
    ];
  }

  const handler = http.all('/api/*', async ({ request }) => {
    const url = new URL(request.url);
    const method = request.method.toUpperCase();
    const path = url.pathname;
    const query = url.search.replace(/^\?/, '');
    const override = matchOverride(method, path, query);
    sent.add(`${method} ${path}`);

    if (override?.delay !== undefined) {
      await delay(override.delay);
    }

    if (override?.recording !== undefined) {
      const [refInstance, recording] = findRef(override.recording);
      if (recording === undefined) {
        console.warn(
          `${warningPrefix} override of ${method} ${url.pathname}${url.search}: no recording`,
        );
        return problem(404, 'not_found');
      }
      return recordedResponse(
        refInstance,
        recording,
        override.status ?? recording.status,
        realFetch,
        phases,
      );
    }

    if (override?.body !== undefined) {
      return HttpResponse.json(override.body as Record<string, unknown>, {
        status: override.status ?? 200,
      });
    }

    if (override?.status !== undefined && override.status >= 400) {
      return problem(
        override.status,
        override.code ?? defaultCode(override.status),
        override.retryAfterSeconds,
      );
    }

    if (method === 'GET' || method === 'HEAD') {
      const recording = findRecording(instance, 'GET', path, query);
      const planned =
        recording === undefined ? plannedAnswer(phases, 'GET', path, query, ids) : undefined;
      if (planned !== undefined) {
        return HttpResponse.json(planned as Record<string, unknown>);
      }
      if (recording === undefined) {
        console.warn(
          `${warningPrefix} no recording: ${method} ${url.pathname}${url.search} (instance ${instance})`,
        );
        return problem(404, 'not_found');
      }
      return recordedResponse(
        instance,
        recording,
        override?.status ?? recording.status,
        realFetch,
        phases,
      );
    }

    if (method === 'PATCH' || method === 'PUT') {
      const recording = findRecording(instance, 'GET', path, '');
      if (recording !== undefined) {
        return recordedResponse(instance, recording, override?.status ?? 200, realFetch, phases);
      }
    }

    if (method === 'POST') {
      const body = await request.json().catch(() => undefined);
      const planned = plannedAnswer(phases, method, path, query, ids, body);
      if (planned !== undefined) {
        return HttpResponse.json(planned as Record<string, unknown>);
      }
    }

    return new HttpResponse(null, { status: override?.status ?? 204 });
  });

  window.fetch = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    if (offline) {
      throw new TypeError('Failed to fetch');
    }

    const request = new Request(input, init);
    const url = new URL(request.url);

    if (url.origin !== window.location.origin || !url.pathname.startsWith('/api/')) {
      return realFetch(input, init);
    }

    const response = await getResponse([handler], request);
    if (response === undefined) {
      console.warn(`${warningPrefix} no handler: ${request.method} ${url.pathname}${url.search}`);
      return problem(404, 'not_found');
    }

    return response;
  };
}
