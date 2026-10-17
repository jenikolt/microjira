import { ApiError } from '../../api/fetcher';
import { t } from '../../i18n/t';

/**
 * The four image types P-11 accepts, in the order of the error message. The
 * server checks the real bytes; the client uses `file.type` only to spare an
 * upload it already knows the answer to.
 */
export const IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'] as const;

/** P-11: the largest file a client sends without asking the server. */
export const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

/** The two client-side refusals of `checkImageFile` (P-11). */
export type UploadErrorCode = 'unsupported' | 'tooBig';

/** UploadError is the refusal `checkImageFile` reports before any request. */
export class UploadError extends Error {
  readonly code: UploadErrorCode;

  constructor(code: UploadErrorCode) {
    super(code);
    this.name = 'UploadError';
    this.code = code;
  }
}

/**
 * checkImageFile is the client check of P-11: the type first, then the size.
 * `null` means the file may be uploaded.
 */
export function checkImageFile(file: File): UploadErrorCode | null {
  if (!(IMAGE_TYPES as readonly string[]).includes(file.type)) {
    return 'unsupported';
  }

  if (file.size > MAX_IMAGE_BYTES) {
    return 'tooBig';
  }

  return null;
}

/** A limiter runs at most `max` functions at once, in call order. */
export interface Limiter {
  run<T>(fn: () => Promise<T>): Promise<T>;
}

/**
 * createLimiter is the P-11 rule of at most three uploads at once (A-14.7): a
 * caller beyond the limit waits its turn in a FIFO queue.
 */
export function createLimiter(max: number): Limiter {
  let active = 0;
  const queue: (() => void)[] = [];

  function next(): void {
    if (active >= max || queue.length === 0) {
      return;
    }

    active += 1;
    const start = queue.shift();
    start?.();
  }

  return {
    run<T>(fn: () => Promise<T>): Promise<T> {
      return new Promise<T>((resolve, reject) => {
        queue.push(() => {
          fn()
            .then(resolve, reject)
            .finally(() => {
              active -= 1;
              next();
            });
        });
        next();
      });
    },
  };
}

/**
 * formatFileSize is the Attachment size of brief 12.2: whole KB below 1 MiB
 * (rounded, at least 1 and at most 1023), one decimal with a comma from 1 MiB.
 */
export function formatFileSize(bytes: number): string {
  if (bytes < 1024 * 1024) {
    const value = Math.min(1023, Math.max(1, Math.round(bytes / 1024)));

    return t('attachments.sizeKb', { value });
  }

  return t('attachments.sizeMb', { value: (bytes / 1048576).toFixed(1).replace('.', ',') });
}

/** toImageAlt is the Markdown alt of an uploaded image: no bracket or line break. */
export function toImageAlt(name: string): string {
  return name.replace(/[[\]]|\\/g, '').replace(/[\r\n]/g, '');
}

/**
 * uploadErrorMessage maps every upload failure to its P-11 text. A refusal of
 * `checkImageFile` carries its own code; of a Problem, the three upload codes
 * have the P-11 strings, the three named codes keep the 006 message and
 * everything else is the generic failure message of P-11.
 */
export function uploadErrorMessage(error: unknown): string {
  if (error instanceof UploadError) {
    return error.code === 'tooBig'
      ? t('attachments.errors.tooBig')
      : t('attachments.errors.unsupported');
  }

  if (error instanceof ApiError) {
    switch (error.code) {
      case 'payload_too_large':
        return t('attachments.errors.tooBig');
      case 'unsupported_media_type':
        return t('attachments.errors.unsupported');
      case 'image_too_large':
        return t('attachments.errors.imageTooLarge');
      case 'too_many_attachments':
      case 'task_archived':
      case 'not_found':
        return t(`errors.${error.code}`);
      default:
        return t('attachments.errors.failed');
    }
  }

  return t('attachments.errors.failed');
}
