import { describe, expect, it } from 'vitest';
import { errorMessage, fieldErrorMessage, retryAfterMinutes } from './errors';
import { ApiError } from './fetcher';
import { ErrorCode, FieldCode, type Problem } from './gen/model';

/** apiError builds the ApiError of one code, as customFetch would. */
function apiError(code: ErrorCode, retryAfterSeconds?: number): ApiError {
  const problem: Problem = { type: 'about:blank', title: 'Error', status: 400, code };
  if (retryAfterSeconds !== undefined) {
    problem.retryAfterSeconds = retryAfterSeconds;
  }

  return new ApiError(problem.status, code, problem, retryAfterSeconds);
}

describe('errorMessage', () => {
  it('every code has a message', () => {
    for (const code of Object.values(ErrorCode)) {
      expect(errorMessage(apiError(code)), code).not.toBe('');
    }
  });

  it('every field code has a message', () => {
    for (const code of Object.values(FieldCode)) {
      expect(fieldErrorMessage(code), code).not.toBe('');
    }
  });

  it('throttle minutes', () => {
    const error = apiError('too_many_attempts', 661);

    expect(retryAfterMinutes(error)).toBe(12);
    expect(errorMessage(error)).toBe('Слишком много попыток. Повторите через 12 мин.');
  });

  it('throttle minutes without an answer', () => {
    expect(retryAfterMinutes(apiError('too_many_attempts'))).toBe(1);
  });

  it('network message', () => {
    expect(errorMessage(new TypeError('failed to fetch'))).toBe('Нет связи с сервером');
  });
});
