import { t } from '../i18n/t';
import { ApiError } from './fetcher';
import type { FieldCode } from './gen/model';

/**
 * The Russian message of any error (A-14.4): the code of an ApiError, and the
 * one network message for everything else (P-19).
 */
export function errorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) {
    return t('errors.network');
  }

  if (error.code === 'too_many_attempts') {
    return t('errors.too_many_attempts', { n: retryAfterMinutes(error) });
  }

  return t(`errors.${error.code}`);
}

/** The Russian message of one field code of a validation failure. */
export function fieldErrorMessage(code: FieldCode): string {
  return t(`errors.field.${code}`);
}

/** Minutes to show for a throttled login; the answer is never below one (P-17). */
export function retryAfterMinutes(error: ApiError): number {
  return Math.max(1, Math.ceil((error.retryAfterSeconds ?? 60) / 60));
}
