import { isGatewayFailure, reportNetworkFailure, reportNetworkSuccess } from '../lib/network';
import type { ErrorCode, FieldCode, Problem } from './gen/model';

/**
 * The one error the SPA raises for a failed API call: the RFC 9457 Problem of
 * A-7 as a typed JavaScript error (A-14.4).
 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: ErrorCode;
  readonly fieldErrors: Partial<Record<string, FieldCode>>;
  readonly currentVersion?: number;
  readonly retryAfterSeconds?: number;
  readonly problem: Problem | null;

  constructor(
    status: number,
    code: ErrorCode,
    problem: Problem | null,
    retryAfterSeconds?: number,
  ) {
    super(`api ${status} ${code}`);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.fieldErrors = problem?.errors ?? {};
    this.currentVersion = problem?.currentVersion;
    this.retryAfterSeconds = retryAfterSeconds;
    this.problem = problem;
  }
}

/** The error type of one operation: the raw Problem stays reachable. */
export type ErrorType<E> = ApiError & { readonly problem: E | null };

/** The body type of one operation, for orval's generated signatures. */
export type BodyType<B> = B;

/** The one public operation: its 401 is a failed login, not an ended session (P-17). */
const loginUrl = '/api/v1/auth/login';

/** The reaction to an ended session; main.tsx registers the redirect to `/login`. */
let unauthorizedHandler: (() => void) | null = null;

/** setUnauthorizedHandler replaces the one 401 `unauthorized` reaction; `null` clears it. */
export function setUnauthorizedHandler(handler: (() => void) | null): void {
  unauthorizedHandler = handler;
}

/**
 * customFetch is the orval mutator of every generated call (A-7): it always
 * sends the session cookie, and it turns a Problem body into an ApiError. The
 * URL already carries the `/api/v1` base path of the spec.
 */
export async function customFetch<T>(url: string, options: RequestInit): Promise<T> {
  let response: Response;

  try {
    response = await fetch(url, { ...options, credentials: 'same-origin' });
  } catch (error) {
    // P-19: a request that fails without an abort means the server is unreachable.
    if (!isAbortedRequest(options, error)) {
      reportNetworkFailure();
    }

    throw error;
  }

  // P-19: a reverse proxy answer without the server behind it counts as a loss too.
  if (isGatewayFailure(response)) {
    reportNetworkFailure();
  } else {
    reportNetworkSuccess();
  }

  if (!response.ok) {
    const error = await toApiError(response);
    const fromLogin = url === loginUrl || url.startsWith(`${loginUrl}?`);

    if (error.status === 401 && error.code === 'unauthorized' && !fromLogin) {
      unauthorizedHandler?.();
    }

    throw error;
  }

  return (await readBody(response)) as T;
}

/**
 * isAbortedRequest tells an abort from a network failure (P-19): the signal is
 * already aborted, or the rejection is the DOMException named `AbortError`.
 */
function isAbortedRequest(options: RequestInit, error: unknown): boolean {
  if (options.signal?.aborted === true) {
    return true;
  }

  return (
    typeof error === 'object' &&
    error !== null &&
    'name' in error &&
    (error as { name: unknown }).name === 'AbortError'
  );
}

/** toApiError builds the ApiError of a response with a status of 4xx or 5xx. */
async function toApiError(response: Response): Promise<ApiError> {
  const problem = await readProblem(response);

  if (problem === null) {
    return new ApiError(response.status, 'internal', null, retryAfterSeconds(null, response));
  }

  const status = typeof problem.status === 'number' ? problem.status : response.status;

  return new ApiError(status, problem.code, problem, retryAfterSeconds(problem, response));
}

/**
 * retryAfterSeconds reads the wait time: the Problem field first, then the
 * `Retry-After` header of the login throttle (A-8), else nothing.
 */
function retryAfterSeconds(problem: Problem | null, response: Response): number | undefined {
  if (problem?.retryAfterSeconds != null) {
    return problem.retryAfterSeconds;
  }

  const header = response.headers.get('Retry-After');
  if (header === null) {
    return undefined;
  }

  const seconds = Number.parseInt(header, 10);

  return Number.isNaN(seconds) ? undefined : seconds;
}

/** readProblem returns the Problem of a response body, or null. */
async function readProblem(response: Response): Promise<Problem | null> {
  if (!(response.headers.get('Content-Type') ?? '').includes('json')) {
    return null;
  }

  let body: unknown;
  try {
    body = await response.json();
  } catch {
    return null;
  }

  if (typeof body !== 'object' || body === null || !('code' in body)) {
    return null;
  }

  const code: unknown = (body as { code: unknown }).code;

  return typeof code === 'string' ? (body as Problem) : null;
}

/**
 * readBody reads the answer of a successful call: nothing for 204 or an empty
 * body, JSON for a JSON media type, a Blob for everything else (an image
 * Attachment, or a backup archive).
 */
async function readBody(response: Response): Promise<unknown> {
  if (response.status === 204) {
    return undefined;
  }

  const contentType = response.headers.get('Content-Type') ?? '';

  if (contentType.includes('application/json')) {
    // Reading the text first keeps an empty body apart from `null`.
    const text = await response.text();

    return text === '' ? undefined : JSON.parse(text);
  }

  const blob = await response.blob();

  return blob.size === 0 ? undefined : blob;
}
