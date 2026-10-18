// uploadRules.test.tsx proves the client rules of P-11 (AC-11): the type and
// size check, the three-at-a-time limiter, the size format, the alt and every
// upload message. The file is .tsx only because the task file names it so.
import { describe, expect, it } from 'vitest';
import { ApiError } from '../../api/fetcher';
import {
  checkImageFile,
  createLimiter,
  formatFileSize,
  MAX_IMAGE_BYTES,
  toImageAlt,
  UploadError,
  uploadErrorMessage,
} from './uploadRules';

/** file builds a File of the given type and size without allocating the bytes. */
function file(type: string, size = 16): File {
  return new File([new Uint8Array(size)], 'image.png', { type });
}

/** flush runs the microtask chain of the limiter: task, then, finally, next. */
async function flush(): Promise<void> {
  for (let turn = 0; turn < 5; turn += 1) {
    await Promise.resolve();
  }
}

describe('uploadRules', () => {
  it('checks the type before the size', () => {
    for (const type of ['image/png', 'image/jpeg', 'image/gif', 'image/webp']) {
      expect(checkImageFile(file(type, 1024))).toBeNull();
      expect(checkImageFile(file(type, MAX_IMAGE_BYTES))).toBeNull();
    }

    expect(checkImageFile(file('image/bmp'))).toBe('unsupported');
    expect(checkImageFile(file('text/plain'))).toBe('unsupported');
    expect(checkImageFile(file(''))).toBe('unsupported');
    expect(checkImageFile(file('image/png', MAX_IMAGE_BYTES + 1))).toBe('tooBig');
    expect(checkImageFile(file('text/plain', MAX_IMAGE_BYTES + 1))).toBe('unsupported');
  });

  it('runs at most three uploads at once', async () => {
    const limiter = createLimiter(3);
    const gates: (() => void)[] = [];
    const started: number[] = [];
    let running = 0;
    let peak = 0;

    const uploads = Array.from({ length: 6 }, (_, index) =>
      limiter.run(async () => {
        started.push(index);
        running += 1;
        peak = Math.max(peak, running);

        await new Promise<void>((resolve) => {
          gates.push(resolve);
        });

        running -= 1;

        return index;
      }),
    );

    await flush();

    expect(started).toEqual([0, 1, 2]);
    expect(peak).toBe(3);

    gates.shift()?.();
    await flush();

    expect(started).toEqual([0, 1, 2, 3]);

    // Release every remaining gate as its request reaches the limiter.
    for (let released = 1; released < 6; released += 1) {
      while (gates.length === 0) {
        await flush();
      }

      gates.shift()?.();
      await flush();
    }

    await Promise.all(uploads);

    expect(started).toHaveLength(6);
    expect(peak).toBeLessThanOrEqual(3);
  });

  it('formats the size of brief 12.2', () => {
    expect(formatFileSize(24576)).toBe('24 КБ');
    expect(formatFileSize(1258291)).toBe('1,2 МБ');
    expect(formatFileSize(0)).toBe('1 КБ');
    expect(formatFileSize(524288)).toBe('512 КБ');
    expect(formatFileSize(1048576)).toBe('1,0 МБ');
    expect(formatFileSize(10 * 1024 * 1024)).toBe('10,0 МБ');
  });

  it('removes the characters a Markdown alt cannot carry', () => {
    expect(toImageAlt('a[1].png')).toBe('a1.png');
    expect(toImageAlt('a\\b]c.png')).toBe('abc.png');
    expect(toImageAlt('a\nb\rc.png')).toBe('abc.png');
    expect(toImageAlt('кран.png')).toBe('кран.png');
  });

  it('maps every upload error to its message', () => {
    expect(uploadErrorMessage(new UploadError('tooBig'))).toBe('Файл больше 10 МБ');
    expect(uploadErrorMessage(new UploadError('unsupported'))).toBe(
      'Формат не поддерживается. Можно PNG, JPEG, GIF, WebP',
    );

    expect(uploadErrorMessage(new ApiError(413, 'payload_too_large', null))).toBe(
      'Файл больше 10 МБ',
    );
    expect(uploadErrorMessage(new ApiError(415, 'unsupported_media_type', null))).toBe(
      'Формат не поддерживается. Можно PNG, JPEG, GIF, WebP',
    );
    expect(uploadErrorMessage(new ApiError(422, 'image_too_large', null))).toBe(
      'Изображение слишком большое',
    );
    expect(uploadErrorMessage(new ApiError(409, 'too_many_attachments', null))).toBe(
      'Не больше 100 вложений',
    );
    expect(uploadErrorMessage(new ApiError(409, 'task_archived', null))).toBe('Задача в архиве');
    expect(uploadErrorMessage(new ApiError(404, 'not_found', null))).toBe('Не найдено');
    expect(uploadErrorMessage(new ApiError(500, 'internal', null))).toBe(
      'Не удалось загрузить изображение',
    );
    expect(uploadErrorMessage(new Error('network'))).toBe('Не удалось загрузить изображение');
  });
});
